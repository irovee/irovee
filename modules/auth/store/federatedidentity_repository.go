package store

// Federated identity persistence and account-link/JIT repository helpers.
// Upstream provider subjects are stored only as purpose-bound hashes; links
// are unique within an exact (realm, connection, subject hash) tuple and are
// created only after verified-identifier and explicit membership checks in
// the federation ceremony. All SQL lives here; ceremony code never issues
// queries directly.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	federatedidentitydef "github.com/irovee/irovee/modules/auth/domain/federatedidentity"
)

var (
	ErrFederatedIdentityConflict = errors.New("store: federated identity already exists")
	ErrFederatedIdentityNotFound = errors.New("store: federated identity not found")
)

// FederationJITAccountInput describes one just-in-time provisioned realm
// account with its verified email identifier and explicit memberships.
type FederationJITAccountInput struct {
	AccountID                  string
	IdentifierID               string
	ApplicationMembershipID    string
	TenantMembershipID         string
	RealmID                    string
	ApplicationID              string
	TenantID                   string
	Email                      string
	EmailNormalizedHash        string
	DisplayNameEncrypted       string
	EmailDisplayValueEncrypted string
	ActorID                    string
	Now                        time.Time
}

// FederatedIdentityRepository owns federated_identities and link/JIT SQL.
type FederatedIdentityRepository struct {
	pool *pgxpool.Pool
}

// NewFederatedIdentityRepository builds the repository from shared store.
func NewFederatedIdentityRepository(st *Store) *FederatedIdentityRepository {
	if st == nil {
		return nil
	}
	return &FederatedIdentityRepository{pool: st.Pool()}
}

func (r *FederatedIdentityRepository) querier(q Querier) Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.pool
}

// LockFederationLink takes a transaction advisory lock for one logical key
// so concurrent callback/JIT replays converge on one link/account.
func (r *FederatedIdentityRepository) LockFederationLink(ctx context.Context, q Querier, key string) error {
	q = r.querier(q)
	if q == nil {
		return errors.New("store: federation repository is not configured")
	}
	if strings.TrimSpace(key) == "" {
		return errors.New("store: federation lock key is required")
	}
	_, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key)
	return err
}

// LookupFederatedIdentityLoose loads a non-deleted federated identity for
// the exact (realm, connection, subject hash) including non-active statuses so
// callers can fail closed on suspended/unlinked links.
func (r *FederatedIdentityRepository) LookupFederatedIdentityLoose(ctx context.Context, q Querier, realmID, connectionID, subjectHash string, forUpdate bool) (*federatedidentitydef.FederatedIdentity, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(realmID) || !icUUIDLike(connectionID) || strings.TrimSpace(subjectHash) == "" {
		return nil, nil
	}
	sql := `SELECT id::text AS "ID", account_id::text AS "AccountID",
		connection_id::text AS "ConnectionID", COALESCE(status,'') AS "Status",
		provider_subject_hash AS "ProviderSubjectHash", realm_id::text AS "RealmID",
		last_authenticated_at AS "LastAuthenticatedAt", deleted_at AS "DeletedAt",
		COALESCE(created_by::text,'') AS "CreatedBy", COALESCE(updated_by::text,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.federated_identities
		WHERE realm_id = $1::uuid AND connection_id = $2::uuid
			AND provider_subject_hash = $3 AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC LIMIT 1`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	rows, err := q.Query(ctx, sql, realmID, connectionID, subjectHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[federatedidentitydef.FederatedIdentity])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// InsertFederatedIdentity inserts one immutable upstream subject binding.
// Callers lock the logical link key first and check existing rows.
func (r *FederatedIdentityRepository) InsertFederatedIdentity(ctx context.Context, q Querier, rec *federatedidentitydef.FederatedIdentity) error {
	q = r.querier(q)
	if q == nil || rec == nil {
		return errors.New("store: federated identity and querier are required")
	}
	if !icUUIDLike(rec.ID) || !icUUIDLike(rec.AccountID) || !icUUIDLike(rec.ConnectionID) ||
		!icUUIDLike(rec.RealmID) || !icUUIDLike(rec.CreatedBy) || !icUUIDLike(rec.UpdatedBy) {
		return errors.New("store: federated identity requires uuid ids")
	}
	if strings.TrimSpace(rec.ProviderSubjectHash) == "" {
		return errors.New("store: federated identity requires subject hash")
	}
	status := strings.TrimSpace(rec.Status)
	if status == "" {
		status = "active"
	}
	var existing int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.federated_identities
		WHERE realm_id = $1::uuid AND connection_id = $2::uuid
			AND provider_subject_hash = $3 AND deleted_at IS NULL LIMIT 1`,
		rec.RealmID, rec.ConnectionID, rec.ProviderSubjectHash).Scan(&existing)
	if err == nil {
		return ErrFederatedIdentityConflict
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = q.Exec(ctx, `INSERT INTO auth.federated_identities
		(id, account_id, connection_id, last_authenticated_at,
		 provider_subject_hash, realm_id, status, created_by, updated_by,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6::uuid, $7,
		 $8::uuid, $9::uuid, $10, $10)`,
		rec.ID, rec.AccountID, rec.ConnectionID, rec.LastAuthenticatedAt,
		rec.ProviderSubjectHash, rec.RealmID, status,
		rec.CreatedBy, rec.UpdatedBy, rec.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrFederatedIdentityConflict
		}
		return fmt.Errorf("store: insert federated identity: %w", err)
	}
	return nil
}

// MarkFederatedIdentityAuthenticated stamps last use on an active link.
func (r *FederatedIdentityRepository) MarkFederatedIdentityAuthenticated(ctx context.Context, q Querier, id, actorID string, now time.Time) error {
	q = r.querier(q)
	tag, err := q.Exec(ctx, `UPDATE auth.federated_identities SET
		last_authenticated_at = $2, updated_at = $2, updated_by = $3::uuid
		WHERE id = $1::uuid AND status = 'active' AND deleted_at IS NULL`,
		id, now, actorID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrFederatedIdentityNotFound
	}
	return nil
}

// LookupActiveAccountIDsByVerifiedEmail returns active human realm accounts
// with a verified email identifier matching the normalized hash. The caller
// fails closed when more than one account matches.
func (r *FederatedIdentityRepository) LookupActiveAccountIDsByVerifiedEmail(ctx context.Context, q Querier, realmID, emailHash string) ([]string, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(realmID) || strings.TrimSpace(emailHash) == "" {
		return []string{}, nil
	}
	rows, err := q.Query(ctx, `SELECT ai.account_id::text
		FROM auth.account_identifiers ai
		JOIN auth.accounts a ON a.id = ai.account_id
			AND a.realm_id = ai.realm_id AND a.deleted_at IS NULL
			AND a.principal_type = 'human' AND a.status = 'active'
		WHERE ai.realm_id = $1::uuid AND ai.identifier_type = 'email'
			AND ai.normalized_hash = $2 AND ai.status = 'verified'
			AND ai.deleted_at IS NULL
		ORDER BY ai.created_at ASC, ai.id ASC LIMIT 3`, realmID, emailHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// InsertFederationJITAccount creates a new realm account with a verified
// email identifier and explicit application/tenant memberships in the
// caller transaction. The caller holds the realm+email advisory lock.
func (r *FederatedIdentityRepository) InsertFederationJITAccount(ctx context.Context, q Querier, in FederationJITAccountInput) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.AccountID) || !icUUIDLike(in.IdentifierID) ||
		!icUUIDLike(in.RealmID) || !icUUIDLike(in.ApplicationID) ||
		strings.TrimSpace(in.Email) == "" || strings.TrimSpace(in.EmailNormalizedHash) == "" {
		return errors.New("store: federation jit account requires ids, realm, application, and email")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.accounts
		(id, realm_id, principal_type, status, display_name_encrypted,
		 authorization_version, security_version, created_at, updated_at,
		 created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'human', 'active', NULLIF($3, ''),
		 1, 1, $4, $4, $1::uuid, $1::uuid)`,
		in.AccountID, in.RealmID, strings.TrimSpace(in.DisplayNameEncrypted), now); err != nil {
		return fmt.Errorf("store: insert federation account: %w", err)
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash,
		 display_value_encrypted, status, verified_at, created_at, updated_at,
		 created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, $5, 'verified',
		 $6, $6, $6, $2::uuid, $2::uuid)`,
		in.IdentifierID, in.AccountID, in.RealmID, in.EmailNormalizedHash,
		in.EmailDisplayValueEncrypted, now); err != nil {
		return fmt.Errorf("store: insert federation email identifier: %w", err)
	}
	if in.ApplicationMembershipID != "" && icUUIDLike(in.ApplicationID) {
		if !icUUIDLike(in.ApplicationMembershipID) {
			return errors.New("store: federation application membership id is invalid")
		}
		if _, err := q.Exec(ctx, `INSERT INTO auth.application_memberships
			(id, application_id, account_id, status, membership_version,
			 accepted_at, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', 1, $4, $4, $4,
			 $3::uuid, $3::uuid)`,
			in.ApplicationMembershipID, in.ApplicationID, in.AccountID, now); err != nil {
			return fmt.Errorf("store: insert federation application membership: %w", err)
		}
	}
	if strings.TrimSpace(in.TenantID) != "" && in.TenantMembershipID != "" {
		if !icUUIDLike(in.TenantID) || !icUUIDLike(in.TenantMembershipID) {
			return errors.New("store: federation tenant membership id is invalid")
		}
		if _, err := q.Exec(ctx, `INSERT INTO auth.tenant_memberships
			(id, tenant_id, account_id, status, membership_version,
			 accepted_at, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', 1, $4, $4, $4,
			 $3::uuid, $3::uuid)`,
			in.TenantMembershipID, in.TenantID, in.AccountID, now); err != nil {
			return fmt.Errorf("store: insert federation tenant membership: %w", err)
		}
	}
	return nil
}
