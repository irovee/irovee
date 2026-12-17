package store

// Federation ceremony one-time state persistence backed by
// auth.authentication_challenges. State rows are located by HMAC digest of
// the raw state value, carry sealed JSON material owned by the ceremony, and
// are consumed exactly once with expiry enforced atomically. No raw state,
// nonce, or PKCE verifier is persisted in plaintext.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func icUUIDLike(value string) bool { return padminUUIDLike(value) }

var (
	ErrFederationStateNotFound = errors.New("store: federation state not found")
	ErrFederationStateConsumed = errors.New("store: federation state already consumed")
)

// FederationStateRecord is one authentication_challenges federation row.
type FederationStateRecord struct {
	ID                string
	RealmID           string
	ApplicationID     string
	SubjectRef        string
	BindingDigest     string
	EncryptedMaterial string
	Status            string
	ExpiresAt         time.Time
	ConsumedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// FederationStateInsert carries the minted id and digests for state insert.
type FederationStateInsert struct {
	ID                string
	RealmID           string
	ApplicationID     string
	ConnectionID      string
	StateHash         string
	BindingDigest     string
	EncryptedMaterial string
	ExpiresAt         time.Time
	Now               time.Time
}

// FederationRepository owns federation ceremony state SQL.
type FederationRepository struct {
	pool *pgxpool.Pool
}

// NewFederationRepository builds the repository from shared store.
func NewFederationRepository(st *Store) *FederationRepository {
	if st == nil {
		return nil
	}
	return &FederationRepository{pool: st.Pool()}
}

func (r *FederationRepository) querier(q Querier) Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.pool
}

// InsertFederationState stores one pending one-time federation state row.
func (r *FederationRepository) InsertFederationState(ctx context.Context, q Querier, in FederationStateInsert) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.ID) || !icUUIDLike(in.RealmID) ||
		!icUUIDLike(in.ApplicationID) || !icUUIDLike(in.ConnectionID) {
		return errors.New("store: federation state requires uuid ids")
	}
	if strings.TrimSpace(in.StateHash) == "" || strings.TrimSpace(in.EncryptedMaterial) == "" {
		return errors.New("store: federation state requires hash and sealed material")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if !in.ExpiresAt.After(now) {
		return errors.New("store: federation state expiry must be in the future")
	}
	_, err := q.Exec(ctx, `INSERT INTO auth.authentication_challenges
		(id, created_by, updated_by, realm_id, application_id, account_id,
		 purpose, ceremony_kind, challenge_hash, subject_ref, binding_digest,
		 encrypted_material, status, attempt_count, expires_at, created_at, updated_at)
		VALUES ($1::uuid, 'federation', 'federation', $2::uuid, $3::uuid, NULL,
		 'login', 'federation', $4, $5, $6, $7, 'pending', 0, $8, $9, $9)`,
		in.ID, in.RealmID, in.ApplicationID, in.StateHash, in.ConnectionID,
		in.BindingDigest, in.EncryptedMaterial, in.ExpiresAt, now)
	if err != nil {
		return fmt.Errorf("store: insert federation state: %w", err)
	}
	return nil
}

// LockFederationStateByHash locks one federation state row by digest.
func (r *FederationRepository) LockFederationStateByHash(ctx context.Context, q Querier, stateHash string) (*FederationStateRecord, error) {
	q = r.querier(q)
	if q == nil || strings.TrimSpace(stateHash) == "" {
		return nil, nil
	}
	var out FederationStateRecord
	err := q.QueryRow(ctx, `SELECT id::text, realm_id::text, application_id::text,
		COALESCE(subject_ref, ''), COALESCE(binding_digest, ''),
		COALESCE(encrypted_material, ''), status, expires_at, consumed_at,
		created_at, updated_at
		FROM auth.authentication_challenges
		WHERE ceremony_kind = 'federation' AND challenge_hash = $1
			AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC LIMIT 1
		FOR UPDATE`, stateHash).Scan(
		&out.ID, &out.RealmID, &out.ApplicationID, &out.SubjectRef,
		&out.BindingDigest, &out.EncryptedMaterial, &out.Status,
		&out.ExpiresAt, &out.ConsumedAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFederationStateNotFound
		}
		return nil, err
	}
	return &out, nil
}

// ConsumeFederationState atomically consumes one pending unexpired state.
func (r *FederationRepository) ConsumeFederationState(ctx context.Context, q Querier, id string, now time.Time) error {
	q = r.querier(q)
	if !icUUIDLike(id) {
		return ErrFederationStateNotFound
	}
	tag, err := q.Exec(ctx, `UPDATE auth.authentication_challenges
		SET status = 'consumed', consumed_at = $2, updated_at = $2
		WHERE id = $1::uuid AND ceremony_kind = 'federation'
			AND status = 'pending' AND expires_at > $2 AND deleted_at IS NULL`,
		id, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrFederationStateConsumed
	}
	return nil
}
