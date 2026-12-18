package store

// SAML assertion replay persistence backed by auth.authentication_challenges.
// A consumed assertion ID is stored only as a purpose-bound HMAC digest and is
// inserted inside the caller's linking/session transaction so a replayed
// assertion fails closed even when it is presented under a fresh request
// state.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrSAMLAssertionReplay reports that an assertion replay marker already
// exists for the exact realm/connection/assertion digest.
var ErrSAMLAssertionReplay = errors.New("store: saml assertion replay detected")

// SAMLAssertionReplayInsert carries the minted id and digests for one
// single-use SAML assertion marker.
type SAMLAssertionReplayInsert struct {
	ID            string
	RealmID       string
	ApplicationID string
	ConnectionID  string
	ReplayHash    string
	ExpiresAt     time.Time
	Now           time.Time
}

// SAMLRepository owns SAML replay SQL helpers.
type SAMLRepository struct {
	pool *pgxpool.Pool
}

// NewSAMLRepository builds the repository from the shared store.
func NewSAMLRepository(st *Store) *SAMLRepository {
	if st == nil {
		return nil
	}
	return &SAMLRepository{pool: st.Pool()}
}

func (r *SAMLRepository) querier(q Querier) Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.pool
}

// InsertSAMLAssertionReplay records one consumed assertion digest. The
// challenge hash unique index makes concurrent replay attempts fail with
// ErrSAMLAssertionReplay.
func (r *SAMLRepository) InsertSAMLAssertionReplay(ctx context.Context, q Querier, in SAMLAssertionReplayInsert) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.ID) || !icUUIDLike(in.RealmID) ||
		!icUUIDLike(in.ApplicationID) || !icUUIDLike(in.ConnectionID) {
		return errors.New("store: saml assertion replay requires uuid ids")
	}
	if strings.TrimSpace(in.ReplayHash) == "" {
		return errors.New("store: saml assertion replay requires hash")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if !in.ExpiresAt.After(now) {
		return errors.New("store: saml assertion replay expiry must be in the future")
	}
	_, err := q.Exec(ctx, `INSERT INTO auth.authentication_challenges
		(id, created_by, updated_by, realm_id, application_id, account_id,
		 purpose, ceremony_kind, challenge_hash, subject_ref, binding_digest,
		 encrypted_material, status, attempt_count, expires_at, consumed_at,
		 created_at, updated_at)
		VALUES ($1::uuid, 'federation-saml', 'federation-saml', $2::uuid, $3::uuid, NULL,
		 'login', 'saml', $4, $5, NULL, NULL, 'consumed', 0, $6, $7, $7, $7)`,
		in.ID, in.RealmID, in.ApplicationID, in.ReplayHash, in.ConnectionID,
		in.ExpiresAt, now)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrSAMLAssertionReplay
		}
		return err
	}
	return nil
}
