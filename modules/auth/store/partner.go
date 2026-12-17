package store

// Wave-5 partner persistence: hosted partner entry (OTP challenges, login
// handoffs, workspace discovery), public partner signup sessions and the
// durable signup aggregate, partner admin invites/memberships, partner
// onboarding draft rows, and partner customer continuity operations.
//
// Conventions match lookup.go / wave2.go: every query lives in the
// repository layer, SELECTs alias to exact Go field names where struct
// scanning is used, nullable scalars are COALESCEd, and authority-bearing
// values (partner, tenant, membership) are resolved from exact host rows,
// token-context subjects, or locked membership rows — never from
// client-supplied payload fields.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PartnerEntryPartner is the partner/application identity resolved from an
// exact registered partner entry or partner admin host.
type PartnerEntryPartner struct {
	ID              string
	Slug            string
	Name            string
	BaseDomain      string
	ApplicationID   string
	ApplicationSlug string
	BillingTenantID string
	AdminClientID   string
	Audience        string
	Branding        map[string]any
}

// PartnerEntryWorkspace is one active customer workspace discovered for a
// verified partner-entry email address.
type PartnerEntryWorkspace struct {
	TenantID string
	Name     string
	Slug     string
	Host     string
	ClientID string
}

// PartnerEntryChallenge is the persisted OTP challenge. Only the keyed
// HMAC code/email digests and the authenticated email ciphertext persist.
type PartnerEntryChallenge struct {
	ID              string
	PartnerID       string
	EntryHost       string
	EmailHash       string
	EmailCiphertext []byte
	EncryptionKeyID string
	CodeHash        string
	Status          string
	Purpose         string
	AttemptCount    int
	ExpiresAt       time.Time
	VerifiedAt      *time.Time
	ConsumedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// PartnerLoginHandoff is the single-use, exact-host login handoff.
type PartnerLoginHandoff struct {
	ID               string
	ChallengeID      string
	PartnerID        string
	CustomerTenantID string
	CustomerHost     string
	TokenHash        string
	Status           string
	ExpiresAt        time.Time
	ConsumedAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// PartnerSignupSession is the 15-minute host-bound public signup session.
type PartnerSignupSession struct {
	ID              string
	ChallengeID     string
	PartnerID       string
	EntryHost       string
	EmailCiphertext []byte
	TokenHash       string
	Status          string
	ExpiresAt       time.Time
	ConsumedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// PartnerPublicSignup is the durable public signup aggregate.
type PartnerPublicSignup struct {
	ID                   string
	PartnerID            string
	EntryHost            string
	SignupSessionID      string
	IdempotencyKey       string
	OfferVersionRef      string
	CustomerName         string
	CustomerCode         string
	AdministratorName    string
	BrandingJSON         string
	BillingEnrollmentRef string
	Status               string
	CustomerURL          string
	CheckoutJSON         string
	FailureCode          string
	RequestDigest        string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// PartnerAdminInvite is one partner administrator invitation row.
type PartnerAdminInvite struct {
	ID            string
	PartnerID     string
	Email         string
	Role          string
	TokenHash     string
	Status        string
	InvitedBy     string
	AcceptedBy    string
	ExpiresAt     time.Time
	AcceptedAt    *time.Time
	RevokedAt     *time.Time
	RevokedBy     string
	RevokedReason string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PartnerAdminMembership is one partner membership row.
type PartnerAdminMembership struct {
	ID            string
	PartnerID     string
	PrincipalType string
	PrincipalID   string
	Email         string
	Role          string
	Status        string
	CreatedAt     time.Time
	ActivatedAt   *time.Time
	RevokedAt     *time.Time
	RevokedReason string
}

// PartnerAdminPartner is the partner registry projection used by admin
// scoping and invite creation.
type PartnerAdminPartner struct {
	ID          string
	Name        string
	Slug        string
	Status      string
	BrandConfig map[string]any
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PartnerOnboardingDraftRow is the onboarding run record created from an
// operator draft.
type PartnerOnboardingDraftRow struct {
	ID            string
	PartnerID     string
	ActorID       string
	Status        string
	Version       int
	RequestDigest string
	Draft         map[string]any
	Readiness     map[string]any
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PartnerContinuityReceipt is the immutable outcome of a continuity command.
type PartnerContinuityReceipt struct {
	CommandID    string
	CustomerRef  string
	Status       string
	PartnerRef   string
	SalesBlocked bool
	EvidenceRef  string
	Replay       bool
	Digest       string
}

// PartnerContinuityEvidence is the owner-authoritative continuity proof.
type PartnerContinuityEvidence struct {
	ReceiptID        string
	CustomerRef      string
	Action           string
	SourcePartnerRef string
	TargetPartnerRef string
	Status           string
	EvidenceRef      string
	Digest           string
	CommittedAt      string
}

func partnerUUIDLike(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

func decodePartnerJSON(raw string) map[string]any {
	out := map[string]any{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

// ResolvePartnerEntryHost resolves an exact active customer_web partner
// entry host to its active partner + application identity. The legacy
// base-domain projection strips the leading "app." prefix; the domain row
// itself still matches the exact normalized request host.
func (s *Store) ResolvePartnerEntryHost(ctx context.Context, q Querier, host string) (*PartnerEntryPartner, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	base := strings.TrimPrefix(host, "app.")
	if base == host || base == "" || !strings.HasPrefix(host, "app.") {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT p.id::text AS "ID", p.slug AS "Slug", p.name AS "Name",
		COALESCE(p.brand_config_json::text, '{}') AS "BrandingJSON",
		app.id::text AS "ApplicationID", app.slug AS "ApplicationSlug",
		COALESCE((SELECT t.id::text FROM auth.tenants t
			WHERE t.id = p.signup_billing_tenant_id AND t.app_id = app.id
			AND t.partner_id = p.id AND t.active = true AND t.deleted_at IS NULL), '') AS "BillingTenantID"
		FROM auth.app_identity_domains d
		JOIN auth.app_identities ai ON ai.id = d.app_identity_id
			AND ai.application_id = d.application_id AND ai.status = 'ready'
		JOIN auth.applications app ON app.id = d.application_id AND app.status = 'active'
		JOIN auth.partners p ON p.id = app.partner_id AND p.status = 'active'
		WHERE d.surface_key = 'customer_web' AND d.status = 'active' AND lower(d.hostname) = $1`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerEntryPartner
	var brandingJSON string
	if err := rows.Scan(&out.ID, &out.Slug, &out.Name, &brandingJSON,
		&out.ApplicationID, &out.ApplicationSlug, &out.BillingTenantID); err != nil {
		return nil, err
	}
	out.BaseDomain = base
	out.Branding = decodePartnerJSON(brandingJSON)
	return &out, rows.Err()
}

// ResolvePartnerAdminHost resolves an exact active admin_web partner entry
// host to its active partner + application identity.
func (s *Store) ResolvePartnerAdminHost(ctx context.Context, q Querier, host string) (*PartnerEntryPartner, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	if !strings.HasPrefix(host, "admin.") {
		return nil, nil
	}
	base := strings.TrimPrefix(host, "admin.")
	if base == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT p.id::text AS "ID", p.slug AS "Slug", p.name AS "Name",
		COALESCE(p.brand_config_json::text, '{}') AS "BrandingJSON",
		app.id::text AS "ApplicationID", app.slug AS "ApplicationSlug",
		ai.admin_web_client_id::text AS "AdminClientID",
		COALESCE(ai.audience, '') AS "Audience",
		COALESCE((SELECT t.id::text FROM auth.tenants t
			WHERE t.id = p.signup_billing_tenant_id AND t.app_id = app.id
			AND t.partner_id = p.id AND t.active = true AND t.deleted_at IS NULL), '') AS "BillingTenantID"
		FROM auth.app_identity_domains d
		JOIN auth.app_identities ai ON ai.id = d.app_identity_id
			AND ai.application_id = d.application_id AND ai.status = 'ready'
		JOIN auth.applications app ON app.id = d.application_id AND app.status = 'active'
		JOIN auth.partners p ON p.id = app.partner_id AND p.status = 'active'
		WHERE d.surface_key = 'admin_web' AND d.status = 'active' AND lower(d.hostname) = $1`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerEntryPartner
	var brandingJSON string
	if err := rows.Scan(&out.ID, &out.Slug, &out.Name, &brandingJSON,
		&out.ApplicationID, &out.ApplicationSlug, &out.AdminClientID, &out.Audience, &out.BillingTenantID); err != nil {
		return nil, err
	}
	out.BaseDomain = base
	out.Branding = decodePartnerJSON(brandingJSON)
	return &out, rows.Err()
}

// CountPartnerEntryChallenges counts challenges for one partner + email
// purpose hash created at or after since (rate limit window).
func (s *Store) CountPartnerEntryChallenges(ctx context.Context, q Querier, partnerID, emailHash string, since time.Time) (int64, error) {
	if !partnerUUIDLike(partnerID) {
		return 0, nil
	}
	var count int64
	err := q.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_entry_challenges
		WHERE partner_id = $1::uuid AND email_hash = $2 AND created_at >= $3`,
		partnerID, emailHash, since).Scan(&count)
	return count, err
}

// ReplacePartnerEntryChallenge expires any live active challenge for the
// exact partner + email hash (the partial unique active index requires the
// prior row to leave active first), then inserts the new active challenge.
func (s *Store) ReplacePartnerEntryChallenge(ctx context.Context, ex Querier, in PartnerEntryChallenge, now time.Time) error {
	if !partnerUUIDLike(in.PartnerID) || !partnerUUIDLike(in.ID) {
		return errors.New("store: partner entry challenge requires uuid ids")
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.partner_entry_challenges
		SET status = 'expired', updated_at = $3
		WHERE partner_id = $1::uuid AND email_hash = $2 AND status = 'active'`,
		in.PartnerID, in.EmailHash, now); err != nil {
		return err
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.partner_entry_challenges
		(id, partner_id, entry_host, email_hash, email_ciphertext, encryption_key_id,
		 code_hash, status, purpose, attempt_count, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, 'active', $8, 0, $9, $10, $10)`,
		in.ID, in.PartnerID, in.EntryHost, in.EmailHash, in.EmailCiphertext,
		orDefaultPartner(in.EncryptionKeyID, "verification-secret-v1"),
		in.CodeHash, in.Purpose, in.ExpiresAt, now)
	return err
}

func orDefaultPartner(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

// LoadPartnerEntryChallengeForUpdate locks one challenge row by id. A
// missing or malformed id returns (nil, nil).
func (s *Store) LoadPartnerEntryChallengeForUpdate(ctx context.Context, q Querier, id string) (*PartnerEntryChallenge, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text, partner_id::text, entry_host, email_hash,
		email_ciphertext, encryption_key_id, code_hash, status, purpose,
		attempt_count, expires_at, verified_at, consumed_at, created_at, updated_at
		FROM auth.partner_entry_challenges WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var ch PartnerEntryChallenge
	if err := rows.Scan(&ch.ID, &ch.PartnerID, &ch.EntryHost, &ch.EmailHash,
		&ch.EmailCiphertext, &ch.EncryptionKeyID, &ch.CodeHash, &ch.Status,
		&ch.Purpose, &ch.AttemptCount, &ch.ExpiresAt, &ch.VerifiedAt,
		&ch.ConsumedAt, &ch.CreatedAt, &ch.UpdatedAt); err != nil {
		return nil, err
	}
	return &ch, rows.Err()
}

// RecordPartnerEntryChallengeAttempt persists a failed verification attempt
// and locks the challenge once the attempt budget is exhausted.
func (s *Store) RecordPartnerEntryChallengeAttempt(ctx context.Context, ex Querier, id string, attempts int, locked bool, now time.Time) error {
	status := "active"
	if locked {
		status = "locked"
	}
	_, err := ex.Exec(ctx, `UPDATE auth.partner_entry_challenges
		SET attempt_count = $2, status = $3, updated_at = $4
		WHERE id = $1::uuid`, id, attempts, status, now)
	return err
}

// MarkPartnerEntryChallengeVerified transitions an active challenge to
// verified and stamps verified_at.
func (s *Store) MarkPartnerEntryChallengeVerified(ctx context.Context, ex Querier, id string, now time.Time) (bool, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_entry_challenges
		SET status = 'verified', verified_at = $2, updated_at = $2
		WHERE id = $1::uuid AND status = 'active'`, id, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ListPartnerEntryWorkspaces lists active customer workspaces belonging to
// partnerID where the verified email identifier's account holds an active
// tenant membership. Predicates mirror the legacy discovery query: verified
// email identifier, active live accounts, active live memberships, active
// tenant with partner_id, active live application sharing the account realm,
// active primary tenant domain, and first enabled client (optional).
func (s *Store) ListPartnerEntryWorkspaces(ctx context.Context, q Querier, partnerID, identifierHash string) ([]PartnerEntryWorkspace, error) {
	partnerID = strings.TrimSpace(partnerID)
	identifierHash = strings.TrimSpace(identifierHash)
	if !partnerUUIDLike(partnerID) || identifierHash == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT DISTINCT t.id::text AS tenant_id, t.name, t.slug, td.host,
		COALESCE(c.id::text, '') AS client_id
		FROM auth.account_identifiers identifier
		JOIN auth.accounts account ON account.id = identifier.account_id
			AND account.realm_id = identifier.realm_id
			AND account.status = 'active' AND account.deleted_at IS NULL
		JOIN auth.tenant_memberships membership ON membership.account_id = account.id
			AND membership.status = 'active' AND membership.deleted_at IS NULL
		JOIN auth.tenants t ON t.id = membership.tenant_id
			AND t.active = true AND t.partner_id = $1::uuid
		JOIN auth.applications app ON app.id = t.app_id AND app.realm_id = account.realm_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.tenant_domains td ON td.tenant_ref_id = t.id
			AND td.status = 'active' AND td.is_primary = true
		LEFT JOIN LATERAL (
			SELECT id FROM auth.clients WHERE application_id = t.app_id AND disabled = false
			ORDER BY created_at, id LIMIT 1
		) c ON true
		WHERE identifier.identifier_type = 'email' AND identifier.normalized_hash = $2
			AND identifier.status = 'verified' AND identifier.deleted_at IS NULL
		ORDER BY t.name, t.slug`, partnerID, identifierHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PartnerEntryWorkspace, 0, 2)
	for rows.Next() {
		var row PartnerEntryWorkspace
		if err := rows.Scan(&row.TenantID, &row.Name, &row.Slug, &row.Host, &row.ClientID); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// CreatePartnerLoginHandoff consumes the verified challenge and inserts the
// active handoff in the same transaction. Returns false when the challenge
// is no longer verified/unexpired (callers fail closed as challenge_used).
func (s *Store) CreatePartnerLoginHandoff(ctx context.Context, ex Querier, in PartnerLoginHandoff, now time.Time) (bool, error) {
	if !partnerUUIDLike(in.ID) || !partnerUUIDLike(in.ChallengeID) || !partnerUUIDLike(in.PartnerID) || !partnerUUIDLike(in.CustomerTenantID) {
		return false, errors.New("store: partner login handoff requires uuid ids")
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_entry_challenges
		SET status = 'consumed', consumed_at = $3, updated_at = $3
		WHERE id = $1::uuid AND partner_id = $2::uuid AND status = 'verified' AND expires_at > $3`,
		in.ChallengeID, in.PartnerID, now)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() != 1 {
		return false, nil
	}
	if _, err := ex.Exec(ctx, `INSERT INTO auth.partner_login_handoffs
		(id, challenge_id, partner_id, customer_tenant_id, customer_host, token_hash, status, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, 'active', $7, $8, $8)`,
		in.ID, in.ChallengeID, in.PartnerID, in.CustomerTenantID, in.CustomerHost,
		in.TokenHash, in.ExpiresAt, now); err != nil {
		return false, err
	}
	if err := convergePartnerTenantHostCallbacks(ctx, ex, in.CustomerTenantID, in.CustomerHost, "partner-entry-handoff", now); err != nil {
		return false, err
	}
	return true, nil
}

// convergePartnerTenantHostCallbacks registers the exact tenant-host OAuth
// callback on the tenant application's browser clients. The host always
// comes from a verified primary tenant domain selected server-side, never
// from client-supplied input. Idempotent; no-op when the tenant has no
// matching browser clients.
func convergePartnerTenantHostCallbacks(ctx context.Context, ex Querier, tenantID, host, actor string, now time.Time) error {
	host = strings.ToLower(strings.TrimSpace(host))
	if !partnerUUIDLike(tenantID) || host == "" || strings.ContainsAny(host, "/:@?#\\") {
		return nil
	}
	var applicationID, appSlug string
	err := ex.QueryRow(ctx, `SELECT a.id::text, lower(a.slug)
		FROM auth.applications a JOIN auth.tenants t ON t.app_id = a.id
		WHERE t.id = $1::uuid AND t.deleted_at IS NULL
		AND a.status = 'active' AND a.deleted_at IS NULL`, tenantID).Scan(&applicationID, &appSlug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	rows, err := ex.Query(ctx, `SELECT id::text FROM auth.clients
		WHERE application_id = $1::uuid AND disabled = false
		AND (lower(name) = $2 OR lower(name) = $3)
		ORDER BY created_at, id`, applicationID, appSlug+":customer-web", appSlug+":admin-web")
	if err != nil {
		return err
	}
	clientIDs := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		clientIDs = append(clientIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(clientIDs) == 0 {
		return nil
	}
	uris := []string{"https://" + host + "/oauth/callback"}
	if partnerLocalDevelopmentEnvironment() {
		uris = append(uris, "http://"+host+":3000/oauth/callback")
	}
	for _, clientID := range clientIDs {
		for _, uri := range uris {
			if _, err := ex.Exec(ctx, `INSERT INTO auth.client_redirect_uris
				(id, application_id, client_id, redirect_uri, uri_type, status, created_at, updated_at, created_by)
				VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3, 'callback', 'active', $4, $4, $5)
				ON CONFLICT DO NOTHING`, applicationID, clientID, uri, now, actor); err != nil {
				return err
			}
		}
		if _, err := ex.Exec(ctx, `UPDATE auth.clients SET redirect_uris = COALESCE((
			SELECT string_agg(redirect_uri, ', ' ORDER BY redirect_uri)
			FROM auth.client_redirect_uris
			WHERE application_id = $1::uuid AND client_id = $2::uuid AND status = 'active'
		), ''), updated_at = $3, updated_by = $4
		WHERE application_id = $1::uuid AND id = $2::uuid`, applicationID, clientID, now, actor); err != nil {
			return err
		}
	}
	return nil
}

func partnerLocalDevelopmentEnvironment() bool {
	environment := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if environment == "" {
		environment = strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOY_ENV")))
	}
	switch environment {
	case "dev", "development", "local":
		return true
	default:
		return false
	}
}

// ConsumePartnerLoginHandoff locks the handoff matching the exact token hash
// and exact normalized customer host, verifies it is active and unexpired,
// loads its challenge, and marks it consumed. Returns (nil, nil, nil) when
// no usable handoff exists (fail closed).
func (s *Store) ConsumePartnerLoginHandoff(ctx context.Context, ex Querier, tokenHash, host string, now time.Time) (*PartnerEntryChallenge, *PartnerLoginHandoff, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	if strings.TrimSpace(tokenHash) == "" || host == "" {
		return nil, nil, nil
	}
	rows, err := ex.Query(ctx, `SELECT id::text, challenge_id::text, partner_id::text,
		customer_tenant_id::text, customer_host, token_hash, status, expires_at,
		consumed_at, created_at, updated_at
		FROM auth.partner_login_handoffs
		WHERE token_hash = $1 AND lower(customer_host) = $2
		FOR UPDATE`, tokenHash, host)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, nil, rows.Err()
	}
	var handoff PartnerLoginHandoff
	if err := rows.Scan(&handoff.ID, &handoff.ChallengeID, &handoff.PartnerID,
		&handoff.CustomerTenantID, &handoff.CustomerHost, &handoff.TokenHash,
		&handoff.Status, &handoff.ExpiresAt, &handoff.ConsumedAt,
		&handoff.CreatedAt, &handoff.UpdatedAt); err != nil {
		return nil, nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows.Close()
	if handoff.Status != "active" || !handoff.ExpiresAt.After(now) {
		return nil, nil, nil
	}
	challengeRows, err := ex.Query(ctx, `SELECT id::text, partner_id::text, entry_host, email_hash,
		email_ciphertext, encryption_key_id, code_hash, status, purpose,
		attempt_count, expires_at, verified_at, consumed_at, created_at, updated_at
		FROM auth.partner_entry_challenges WHERE id = $1::uuid`, handoff.ChallengeID)
	if err != nil {
		return nil, nil, err
	}
	defer challengeRows.Close()
	if !challengeRows.Next() {
		return nil, nil, challengeRows.Err()
	}
	var ch PartnerEntryChallenge
	if err := challengeRows.Scan(&ch.ID, &ch.PartnerID, &ch.EntryHost, &ch.EmailHash,
		&ch.EmailCiphertext, &ch.EncryptionKeyID, &ch.CodeHash, &ch.Status,
		&ch.Purpose, &ch.AttemptCount, &ch.ExpiresAt, &ch.VerifiedAt,
		&ch.ConsumedAt, &ch.CreatedAt, &ch.UpdatedAt); err != nil {
		return nil, nil, err
	}
	if err := challengeRows.Err(); err != nil {
		return nil, nil, err
	}
	challengeRows.Close()
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_login_handoffs
		SET status = 'consumed', consumed_at = $2, updated_at = $2
		WHERE id = $1::uuid AND status = 'active'`, handoff.ID, now)
	if err != nil {
		return nil, nil, err
	}
	if tag.RowsAffected() != 1 {
		return nil, nil, nil
	}
	handoff.Status = "consumed"
	handoff.ConsumedAt = &now
	handoff.UpdatedAt = now
	return &ch, &handoff, nil
}

// CreatePartnerSignupSession consumes the verified signup challenge guarded
// by partner + entry host and inserts the active signup session in one
// transaction. Returns false when the challenge is no longer usable.
func (s *Store) CreatePartnerSignupSession(ctx context.Context, ex Querier, in PartnerSignupSession, now time.Time) (bool, error) {
	if !partnerUUIDLike(in.ID) || !partnerUUIDLike(in.ChallengeID) || !partnerUUIDLike(in.PartnerID) {
		return false, errors.New("store: partner signup session requires uuid ids")
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_entry_challenges
		SET status = 'consumed', consumed_at = $4, updated_at = $4
		WHERE id = $1::uuid AND partner_id = $2::uuid AND entry_host = $3
		AND status = 'verified' AND expires_at > $4`,
		in.ChallengeID, in.PartnerID, in.EntryHost, now)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() != 1 {
		return false, nil
	}
	_, err = ex.Exec(ctx, `INSERT INTO auth.partner_signup_sessions
		(id, challenge_id, partner_id, entry_host, email_ciphertext, token_hash,
		 status, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, 'active', $7, $8, $8)`,
		in.ID, in.ChallengeID, in.PartnerID, in.EntryHost, in.EmailCiphertext,
		in.TokenHash, in.ExpiresAt, now)
	return err == nil, err
}

// LoadPartnerSignupSession resolves a host-bound signup session by token
// hash. Consumed sessions remain loadable until expiry so idempotent
// signup replays can compare the request digest without re-verifying email.
func (s *Store) LoadPartnerSignupSession(ctx context.Context, q Querier, tokenHash, host, partnerID string, now time.Time) (*PartnerSignupSession, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	if strings.TrimSpace(tokenHash) == "" || host == "" || !partnerUUIDLike(partnerID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text, challenge_id::text, partner_id::text,
		entry_host, email_ciphertext, token_hash, status, expires_at,
		consumed_at, created_at, updated_at
		FROM auth.partner_signup_sessions
		WHERE token_hash = $1 AND lower(entry_host) = $2 AND partner_id = $3::uuid
		AND status IN ('active', 'consumed') AND expires_at > $4`, tokenHash, host, partnerID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerSignupSession
	if err := rows.Scan(&out.ID, &out.ChallengeID, &out.PartnerID, &out.EntryHost,
		&out.EmailCiphertext, &out.TokenHash, &out.Status, &out.ExpiresAt,
		&out.ConsumedAt, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

func scanPartnerPublicSignup(rows pgx.Rows) (*PartnerPublicSignup, error) {
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerPublicSignup
	if err := rows.Scan(&out.ID, &out.PartnerID, &out.EntryHost, &out.SignupSessionID,
		&out.IdempotencyKey, &out.OfferVersionRef, &out.CustomerName, &out.CustomerCode,
		&out.AdministratorName, &out.BrandingJSON, &out.BillingEnrollmentRef,
		&out.Status, &out.CustomerURL, &out.CheckoutJSON, &out.FailureCode,
		&out.RequestDigest, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &out, nil
}

const partnerPublicSignupSelect = `SELECT id::text, partner_id::text, entry_host,
	signup_session_id::text, idempotency_key, offer_version_ref::text,
	customer_name, customer_code, administrator_name, COALESCE(branding_json::text, '{}'),
	COALESCE(billing_enrollment_ref, ''), status, COALESCE(customer_url, ''),
	COALESCE(checkout_json::text, '{}'), COALESCE(failure_code, ''),
	COALESCE(request_digest, ''), created_at, updated_at
	FROM auth.partner_public_signups`

// LoadPartnerPublicSignupByIdempotency resolves an existing signup by its
// partner-scoped idempotency key, or nil when absent.
func (s *Store) LoadPartnerPublicSignupByIdempotency(ctx context.Context, q Querier, partnerID, idempotencyKey string) (*PartnerPublicSignup, error) {
	if !partnerUUIDLike(partnerID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, partnerPublicSignupSelect+
		` WHERE partner_id = $1::uuid AND idempotency_key = $2`, partnerID, idempotencyKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPartnerPublicSignup(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// CreatePartnerPublicSignup consumes the active signup session guarded by
// partner + entry host and inserts a submitted signup. If the session was
// already consumed (or the idempotency key raced), the existing row for the
// partner-scoped idempotency key is returned with created=false. A unique
// customer-code violation is returned as *pgconn.PgError (SQLSTATE 23505).
func (s *Store) CreatePartnerPublicSignup(ctx context.Context, ex Querier, in PartnerPublicSignup, idempotencyKey string, now time.Time) (*PartnerPublicSignup, bool, error) {
	if !partnerUUIDLike(in.ID) || !partnerUUIDLike(in.PartnerID) || !partnerUUIDLike(in.SignupSessionID) || !partnerUUIDLike(in.OfferVersionRef) {
		return nil, false, errors.New("store: partner public signup requires uuid identities")
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_signup_sessions
		SET status = 'consumed', consumed_at = $4, updated_at = $4
		WHERE id = $1::uuid AND partner_id = $2::uuid AND entry_host = $3
		AND status = 'active' AND expires_at > $4`,
		in.SignupSessionID, in.PartnerID, in.EntryHost, now)
	if err != nil {
		return nil, false, err
	}
	if tag.RowsAffected() != 1 {
		existing, err := s.LoadPartnerPublicSignupByIdempotency(ctx, ex, in.PartnerID, idempotencyKey)
		if err != nil {
			return nil, false, err
		}
		if existing == nil {
			return nil, false, nil
		}
		return existing, false, nil
	}
	tag, err = ex.Exec(ctx, `INSERT INTO auth.partner_public_signups
		(id, partner_id, entry_host, signup_session_id, idempotency_key,
		 offer_version_ref, customer_name, customer_code, administrator_name,
		 branding_json, status, request_digest, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4::uuid, $5, $6::uuid, $7, $8, $9,
		 CAST($10 AS jsonb), 'submitted', $11, $12, $12)
		ON CONFLICT (partner_id, idempotency_key) DO NOTHING`,
		in.ID, in.PartnerID, in.EntryHost, in.SignupSessionID, idempotencyKey,
		in.OfferVersionRef, in.CustomerName, in.CustomerCode, in.AdministratorName,
		in.BrandingJSON, in.RequestDigest, now)
	if err != nil {
		return nil, false, err
	}
	if tag.RowsAffected() == 0 {
		existing, err := s.LoadPartnerPublicSignupByIdempotency(ctx, ex, in.PartnerID, idempotencyKey)
		if err != nil {
			return nil, false, err
		}
		if existing == nil {
			return nil, false, nil
		}
		return existing, false, nil
	}
	out := in
	out.Status = "submitted"
	out.CreatedAt = now
	out.UpdatedAt = now
	return &out, true, nil
}

// GetPartnerPublicSignup resolves one signup scoped to exact partner + host.
func (s *Store) GetPartnerPublicSignup(ctx context.Context, q Querier, id, partnerID, host string) (*PartnerPublicSignup, error) {
	id, partnerID = strings.TrimSpace(id), strings.TrimSpace(partnerID)
	host = strings.ToLower(strings.TrimSpace(host))
	if !partnerUUIDLike(id) || !partnerUUIDLike(partnerID) || host == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, partnerPublicSignupSelect+
		` WHERE id = $1::uuid AND partner_id = $2::uuid AND lower(entry_host) = $3`,
		id, partnerID, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPartnerPublicSignup(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// UpdatePartnerSignupEnrollment records the enrollment outcome only while
// the signup is still submitted (legacy single-transition guard).
func (s *Store) UpdatePartnerSignupEnrollment(ctx context.Context, ex Querier, id, enrollmentRef, status, checkoutJSON string, now time.Time) error {
	if !partnerUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_public_signups
		SET billing_enrollment_ref = $2, status = $3, checkout_json = CAST($4 AS jsonb), updated_at = $5
		WHERE id = $1::uuid AND status = 'submitted'`,
		id, enrollmentRef, status, checkoutJSON, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// HasVerifiedPartnerSignup proves the exact partner verified the hashed
// address through a signup-purpose challenge whose session created the
// exact public signup customer code.
func (s *Store) HasVerifiedPartnerSignup(ctx context.Context, q Querier, partnerID, customerCode, emailHash string, since time.Time) (bool, error) {
	partnerID = strings.TrimSpace(partnerID)
	customerCode = strings.TrimSpace(customerCode)
	emailHash = strings.TrimSpace(emailHash)
	if !partnerUUIDLike(partnerID) || customerCode == "" || emailHash == "" || since.IsZero() {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.partner_public_signups ps
		JOIN auth.partner_signup_sessions ss ON ss.id = ps.signup_session_id AND ss.partner_id = ps.partner_id
		JOIN auth.partner_entry_challenges ch ON ch.id = ss.challenge_id AND ch.partner_id = ps.partner_id
		WHERE ps.partner_id = $1::uuid AND ps.customer_code = $2 AND ch.email_hash = $3
		AND ch.purpose = 'signup' AND ch.status IN ('verified', 'consumed') AND ch.created_at >= $4
	)`, partnerID, customerCode, emailHash, since).Scan(&ok)
	return ok, err
}

// --- Partner admin invites & memberships ---

func scanPartnerAdminInvite(rows pgx.Rows) (*PartnerAdminInvite, error) {
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerAdminInvite
	if err := rows.Scan(&out.ID, &out.PartnerID, &out.Email, &out.Role, &out.TokenHash,
		&out.Status, &out.InvitedBy, &out.AcceptedBy, &out.ExpiresAt, &out.AcceptedAt,
		&out.RevokedAt, &out.RevokedBy, &out.RevokedReason, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &out, nil
}

const partnerAdminInviteSelect = `SELECT id::text, partner_id::text, email, role, token_hash,
	status, invited_by, COALESCE(accepted_by, ''), expires_at, accepted_at, revoked_at,
	COALESCE(revoked_by, ''), COALESCE(revoked_reason, ''), created_at, updated_at
	FROM auth.partner_admin_invites`

// CreatePartnerAdminInvite inserts one pending invite.
func (s *Store) CreatePartnerAdminInvite(ctx context.Context, ex Querier, in PartnerAdminInvite, now time.Time) error {
	if !partnerUUIDLike(in.ID) || !partnerUUIDLike(in.PartnerID) {
		return errors.New("store: partner admin invite requires uuid ids")
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.partner_admin_invites
		(id, partner_id, email, role, token_hash, status, invited_by, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, 'pending', $6, $7, $8, $8)`,
		in.ID, in.PartnerID, strings.ToLower(strings.TrimSpace(in.Email)), in.Role,
		in.TokenHash, in.InvitedBy, in.ExpiresAt, now)
	return err
}

// LoadPartnerAdminInviteByTokenHashForUpdate locks an invite by token hash.
func (s *Store) LoadPartnerAdminInviteByTokenHashForUpdate(ctx context.Context, q Querier, tokenHash string) (*PartnerAdminInvite, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, partnerAdminInviteSelect+` WHERE token_hash = $1 FOR UPDATE`, tokenHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPartnerAdminInvite(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// LoadPartnerAdminInviteByIDForUpdate locks an invite by id.
func (s *Store) LoadPartnerAdminInviteByIDForUpdate(ctx context.Context, q Querier, id string) (*PartnerAdminInvite, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, partnerAdminInviteSelect+` WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPartnerAdminInvite(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// ListPartnerAdminInvites returns invites scoped to the provided partner IDs
// (nil/empty lists all for platform scope).
func (s *Store) ListPartnerAdminInvitesScoped(ctx context.Context, q Querier, partnerIDs []string) ([]PartnerAdminInvite, error) {
	sql := partnerAdminInviteSelect
	args := []any{}
	if len(partnerIDs) > 0 {
		sql += ` WHERE partner_id::text = ANY($1)`
		args = append(args, partnerIDs)
	}
	sql += ` ORDER BY created_at DESC`
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PartnerAdminInvite{}
	for rows.Next() {
		var item PartnerAdminInvite
		if err := rows.Scan(&item.ID, &item.PartnerID, &item.Email, &item.Role, &item.TokenHash,
			&item.Status, &item.InvitedBy, &item.AcceptedBy, &item.ExpiresAt, &item.AcceptedAt,
			&item.RevokedAt, &item.RevokedBy, &item.RevokedReason, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// AcceptPartnerAdminInvite transitions a pending invite to accepted.
func (s *Store) AcceptPartnerAdminInvite(ctx context.Context, ex Querier, id, acceptedBy string, now time.Time) error {
	if !partnerUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_admin_invites
		SET status = 'accepted', accepted_by = $2, accepted_at = $3, updated_at = $3
		WHERE id = $1::uuid AND status = 'pending'`, id, strings.TrimSpace(acceptedBy), now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// RevokePartnerAdminInvite transitions a pending invite to revoked.
func (s *Store) RevokePartnerAdminInvite(ctx context.Context, ex Querier, id, actorID, reason string, now time.Time) error {
	if !partnerUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_admin_invites
		SET status = 'revoked', revoked_at = $2, revoked_by = $3, revoked_reason = $4, updated_at = $2
		WHERE id = $1::uuid AND status = 'pending'`, id, now, strings.TrimSpace(actorID), strings.TrimSpace(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// PartnerAdminAccountHasVerifiedEmail reports whether accountID holds a
// verified live email identifier matching identifierHash in its own realm.
// The account must be an active, non-deleted human account.
func (s *Store) PartnerAdminAccountHasVerifiedEmail(ctx context.Context, q Querier, accountID, identifierHash string) (bool, error) {
	accountID, identifierHash = strings.TrimSpace(accountID), strings.TrimSpace(identifierHash)
	if !partnerUUIDLike(accountID) || identifierHash == "" {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.account_identifiers identifier
		JOIN auth.accounts account ON account.id = identifier.account_id
			AND account.realm_id = identifier.realm_id
			AND account.principal_type = 'human' AND account.status = 'active' AND account.deleted_at IS NULL
		WHERE identifier.account_id = $1::uuid AND identifier.identifier_type = 'email'
		AND identifier.normalized_hash = $2 AND identifier.status = 'verified'
		AND identifier.deleted_at IS NULL
	)`, accountID, identifierHash).Scan(&ok)
	return ok, err
}

// UpsertPartnerAdminMembership reactivates an existing non-active membership
// for (partner, principal_type, principal_id) when no active row exists, or
// inserts a new active membership. Returns the live active row.
func (s *Store) UpsertPartnerAdminMembership(ctx context.Context, ex Querier, partnerID, principalType, principalID, email, role, actorID string, now time.Time) (*PartnerAdminMembership, error) {
	partnerID, principalID = strings.TrimSpace(partnerID), strings.TrimSpace(principalID)
	principalType = strings.TrimSpace(principalType)
	email = strings.ToLower(strings.TrimSpace(email))
	role = strings.TrimSpace(role)
	if !partnerUUIDLike(partnerID) || !partnerUUIDLike(principalID) {
		return nil, errors.New("store: partner membership requires uuid identities")
	}
	if principalType != "user" && principalType != "service_client" {
		return nil, errors.New("store: unsupported partner membership principal type")
	}
	var existingActive int64
	if err := ex.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_memberships
		WHERE partner_id = $1::uuid AND principal_type = $2 AND principal_id = $3::uuid AND status = 'active'`,
		partnerID, principalType, principalID).Scan(&existingActive); err != nil {
		return nil, err
	}
	if existingActive == 0 {
		if _, err := ex.Exec(ctx, `UPDATE auth.partner_memberships
			SET status = 'active', email = $4, role = $5, activated_at = $6,
				revoked_at = NULL, revoked_by = NULL, revoked_reason = NULL, updated_at = $6, updated_by = $7
			WHERE partner_id = $1::uuid AND principal_type = $2 AND principal_id = $3::uuid
			AND status <> 'active'`,
			partnerID, principalType, principalID, email, role, now, strings.TrimSpace(actorID)); err != nil {
			return nil, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.partner_memberships
			(id, partner_id, principal_type, principal_id, email, role, status,
			 created_at, updated_at, activated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3, $4::uuid, $5, $6, 'active', $7, $7, $7, $8, $8)
			ON CONFLICT DO NOTHING`,
			strings.TrimSpace(mustPartnerUUIDv7(now)), partnerID, principalType, principalID,
			email, role, now, strings.TrimSpace(actorID)); err != nil {
			return nil, err
		}
	}
	rows, err := ex.Query(ctx, `SELECT id::text, partner_id::text, principal_type, principal_id::text,
		COALESCE(email, ''), role, status, created_at, activated_at, revoked_at, COALESCE(revoked_reason, '')
		FROM auth.partner_memberships
		WHERE partner_id = $1::uuid AND principal_type = $2 AND principal_id = $3::uuid AND status = 'active'
		ORDER BY created_at DESC LIMIT 1`, partnerID, principalType, principalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, errors.New("store: partner membership not created")
	}
	var out PartnerAdminMembership
	if err := rows.Scan(&out.ID, &out.PartnerID, &out.PrincipalType, &out.PrincipalID,
		&out.Email, &out.Role, &out.Status, &out.CreatedAt, &out.ActivatedAt,
		&out.RevokedAt, &out.RevokedReason); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

// ListActivePartnerMembershipIDs returns active partner membership partner
// IDs for a principal (user/account principal types accepted for carried
// account rows). Callers resolve missing/ambiguous scope from this list.
func (s *Store) ListActivePartnerMembershipIDs(ctx context.Context, q Querier, principalID string) ([]string, error) {
	principalID = strings.TrimSpace(principalID)
	if !partnerUUIDLike(principalID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT DISTINCT pm.partner_id::text
		FROM auth.partner_memberships pm
		JOIN auth.partners p ON p.id = pm.partner_id AND p.status = 'active'
		WHERE pm.principal_id = $1::uuid AND pm.principal_type IN ('user', 'account')
		AND pm.status = 'active' AND pm.revoked_at IS NULL
		ORDER BY pm.partner_id::text`, principalID)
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

// PartnerAdminHasActiveMembership reports whether principalID holds an
// active membership in an active partner.
func (s *Store) PartnerAdminHasActiveMembership(ctx context.Context, q Querier, partnerID, principalID string) (bool, error) {
	partnerID, principalID = strings.TrimSpace(partnerID), strings.TrimSpace(principalID)
	if !partnerUUIDLike(partnerID) || !partnerUUIDLike(principalID) {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.partner_memberships pm
		JOIN auth.partners p ON p.id = pm.partner_id AND p.status = 'active'
		WHERE pm.partner_id = $1::uuid AND pm.principal_id = $2::uuid
		AND pm.principal_type IN ('user', 'account')
		AND pm.status = 'active' AND pm.revoked_at IS NULL
	)`, partnerID, principalID).Scan(&ok)
	return ok, err
}

// LoadPartnerAdminPartner resolves one partner registry row.
func (s *Store) LoadPartnerAdminPartner(ctx context.Context, q Querier, partnerID string) (*PartnerAdminPartner, error) {
	partnerID = strings.TrimSpace(partnerID)
	if !partnerUUIDLike(partnerID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text, name, slug, status,
		COALESCE(brand_config_json::text, '{}'), created_at, updated_at
		FROM auth.partners WHERE id = $1::uuid`, partnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerAdminPartner
	var brandJSON string
	if err := rows.Scan(&out.ID, &out.Name, &out.Slug, &out.Status, &brandJSON, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	out.BrandConfig = decodePartnerJSON(brandJSON)
	return &out, rows.Err()
}

// ListPartnerAdminPartners lists partner registry rows, optionally scoped.
func (s *Store) ListPartnerAdminPartners(ctx context.Context, q Querier, partnerIDs []string) ([]PartnerAdminPartner, error) {
	sql := `SELECT id::text, name, slug, status, COALESCE(brand_config_json::text, '{}'), created_at, updated_at
		FROM auth.partners`
	args := []any{}
	if len(partnerIDs) > 0 {
		sql += ` WHERE id::text = ANY($1)`
		args = append(args, partnerIDs)
	}
	sql += ` ORDER BY name ASC, created_at ASC`
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PartnerAdminPartner{}
	for rows.Next() {
		var item PartnerAdminPartner
		var brandJSON string
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Status, &brandJSON, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.BrandConfig = decodePartnerJSON(brandJSON)
		out = append(out, item)
	}
	return out, rows.Err()
}

// LoadPartnerAdminMembershipForUpdate locks a membership row by id.
func (s *Store) LoadPartnerAdminMembershipForUpdate(ctx context.Context, q Querier, id string) (*PartnerAdminMembership, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text, partner_id::text, principal_type, principal_id::text,
		COALESCE(email, ''), role, status, created_at, activated_at, revoked_at, COALESCE(revoked_reason, '')
		FROM auth.partner_memberships WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerAdminMembership
	if err := rows.Scan(&out.ID, &out.PartnerID, &out.PrincipalType, &out.PrincipalID,
		&out.Email, &out.Role, &out.Status, &out.CreatedAt, &out.ActivatedAt,
		&out.RevokedAt, &out.RevokedReason); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

// RevokePartnerAdminMembership revokes one membership.
func (s *Store) RevokePartnerAdminMembership(ctx context.Context, ex Querier, id, actorID, reason string, now time.Time) error {
	if !partnerUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_memberships
		SET status = 'revoked', revoked_at = $2, revoked_by = $3, revoked_reason = $4, updated_at = $2, updated_by = $3
		WHERE id = $1::uuid`, id, now, strings.TrimSpace(actorID), strings.TrimSpace(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// --- Partner onboarding draft ---

// CreatePartnerOnboardingDraft inserts the partner registry row (status
// onboarding) and its draft onboarding run atomically. A duplicate partner
// slug surfaces as a unique violation.
func (s *Store) CreatePartnerOnboardingDraft(ctx context.Context, ex Querier, run PartnerOnboardingDraftRow, name, slug, actorID string, now time.Time) error {
	if !partnerUUIDLike(run.ID) || !partnerUUIDLike(run.PartnerID) {
		return errors.New("store: partner onboarding requires uuid ids")
	}
	draftJSON, err := json.Marshal(run.Draft)
	if err != nil {
		return err
	}
	readinessJSON, err := json.Marshal(run.Readiness)
	if err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `INSERT INTO auth.partners
		(id, name, slug, status, brand_config_json, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2, $3, 'onboarding', '{}'::jsonb, $4, $4, $5, $5)`,
		run.PartnerID, name, slug, now, actorID); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `INSERT INTO auth.partner_onboarding_runs
		(id, partner_id, actor_id, status, version, request_digest, draft_json, readiness_json,
		 created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, CAST($7 AS jsonb), CAST($8 AS jsonb), $9, $9, $3, $3)`,
		run.ID, run.PartnerID, run.ActorID, run.Status, run.Version, run.RequestDigest,
		string(draftJSON), string(readinessJSON), now); err != nil {
		return err
	}
	return nil
}

// --- Partner customer continuity ---

// VerifyPartnerCustomerContinuity builds the immutable canonical continuity
// evidence for (tenant, partner, receipt/command).
func (s *Store) VerifyPartnerCustomerContinuity(ctx context.Context, q Querier, tenantID, partnerID, receiptID string) (*PartnerContinuityEvidence, error) {
	if !partnerUUIDLike(tenantID) || !partnerUUIDLike(partnerID) || !partnerUUIDLike(receiptID) {
		return nil, pgx.ErrNoRows
	}
	var row struct {
		ReceiptID, CustomerRef, Action, SourcePartnerRef, TargetPartnerRef, Status, EvidenceRef string
		CommittedAt                                                                             time.Time
	}
	rows, err := q.Query(ctx, `SELECT command_id::text, tenant_id::text, action, partner_id::text,
		resulting_partner_id::text, resulting_status, evidence_ref, created_at
		FROM auth.partner_customer_continuity_operations
		WHERE tenant_id = $1::uuid AND partner_id = $2::uuid AND command_id = $3::uuid`,
		tenantID, partnerID, receiptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, pgx.ErrNoRows
	}
	if err := rows.Scan(&row.ReceiptID, &row.CustomerRef, &row.Action, &row.SourcePartnerRef,
		&row.TargetPartnerRef, &row.Status, &row.EvidenceRef, &row.CommittedAt); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	committed := row.CommittedAt.UTC().Format(time.RFC3339Nano)
	canonical := struct {
		ReceiptID, CustomerRef, Action, SourcePartnerRef, TargetPartnerRef, Status, EvidenceRef, CommittedAt string
	}{row.ReceiptID, row.CustomerRef, row.Action, row.SourcePartnerRef, row.TargetPartnerRef, row.Status, row.EvidenceRef, committed}
	raw, err := json.Marshal(canonical)
	if err != nil {
		return nil, err
	}
	digest := partnerSHA256Hex(raw)
	return &PartnerContinuityEvidence{
		ReceiptID: row.ReceiptID, CustomerRef: row.CustomerRef, Action: row.Action,
		SourcePartnerRef: row.SourcePartnerRef, TargetPartnerRef: row.TargetPartnerRef,
		Status: row.Status, EvidenceRef: row.EvidenceRef, Digest: digest, CommittedAt: committed,
	}, nil
}

// ApplyPartnerCustomerContinuity applies one idempotent, partner-scoped
// customer continuity command inside the caller's transaction. The tenant
// row is locked and must belong to the exact source partner.
func (s *Store) ApplyPartnerCustomerContinuity(ctx context.Context, ex Querier, partnerID, actorID, commandID, customerRef, action, targetPartnerRef, evidenceRef, reason string, now time.Time) (*PartnerContinuityReceipt, error) {
	partnerID, actorID = strings.TrimSpace(partnerID), strings.TrimSpace(actorID)
	commandID, customerRef = strings.TrimSpace(commandID), strings.TrimSpace(customerRef)
	targetPartnerRef = strings.TrimSpace(targetPartnerRef)
	evidenceRef, reason = strings.TrimSpace(evidenceRef), strings.TrimSpace(reason)
	if !partnerUUIDLike(partnerID) || !partnerUUIDLike(commandID) || !partnerUUIDLike(customerRef) {
		return nil, errors.New("store: continuity requires uuid partner, command, and customer refs")
	}
	// Idempotent replay: same partner + command_id returns the persisted
	// receipt and never re-applies tenant mutations.
	rows, err := ex.Query(ctx, `SELECT command_id::text, tenant_id::text, resulting_status,
		resulting_partner_id::text, sales_blocked, evidence_ref
		FROM auth.partner_customer_continuity_operations
		WHERE partner_id = $1::uuid AND command_id = $2::uuid`, partnerID, commandID)
	if err != nil {
		return nil, err
	}
	if rows.Next() {
		var replay PartnerContinuityReceipt
		if err := rows.Scan(&replay.CommandID, &replay.CustomerRef, &replay.Status,
			&replay.PartnerRef, &replay.SalesBlocked, &replay.EvidenceRef); err != nil {
			rows.Close()
			return nil, err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		replay.Replay = true
		return &replay, nil
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	tenantRows, err := ex.Query(ctx, `SELECT id::text, partner_id::text, access_state, sales_blocked
		FROM auth.tenants WHERE id = $1::uuid AND partner_id = $2::uuid FOR UPDATE`,
		customerRef, partnerID)
	if err != nil {
		return nil, err
	}
	if !tenantRows.Next() {
		err := tenantRows.Err()
		tenantRows.Close()
		if err == nil {
			err = pgx.ErrNoRows
		}
		return nil, err
	}
	var tenantID, tenantPartnerID, accessState string
	var salesBlocked bool
	if err := tenantRows.Scan(&tenantID, &tenantPartnerID, &accessState, &salesBlocked); err != nil {
		tenantRows.Close()
		return nil, err
	}
	if err := tenantRows.Err(); err != nil {
		tenantRows.Close()
		return nil, err
	}
	tenantRows.Close()
	status, resultingPartner, blocked := accessState, tenantPartnerID, salesBlocked
	switch action {
	case "suspend":
		status = "suspended"
	case "reactivate":
		status = "active"
		blocked = false
	case "terminate":
		status = "terminated"
		blocked = true
	case "transfer":
		resultingPartner = targetPartnerRef
		if !partnerUUIDLike(resultingPartner) {
			return nil, errors.New("store: continuity transfer requires target partner uuid")
		}
		status = "active"
	default:
		return nil, errors.New("store: unsupported continuity action")
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.tenants
		SET partner_id = $1::uuid, access_state = $2, sales_blocked = $3, updated_at = $4, updated_by = $5
		WHERE id = $6::uuid AND partner_id = $7::uuid`,
		resultingPartner, status, blocked, now, actorID, tenantID, partnerID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() != 1 {
		return nil, errors.New("store: partner customer changed concurrently")
	}
	_, err = ex.Exec(ctx, `INSERT INTO auth.partner_customer_continuity_operations
		(id, tenant_id, partner_id, command_id, action, target_partner_id, evidence_ref, reason,
		 resulting_status, resulting_partner_id, sales_blocked, created_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, NULLIF($6, '')::uuid, $7, $8,
		 $9, $10::uuid, $11, $12, $13, $13)`,
		mustPartnerUUIDv7(now), tenantID, partnerID, commandID, action, targetPartnerRef,
		evidenceRef, reason, status, resultingPartner, blocked, actorID, now)
	if err != nil {
		return nil, err
	}
	return &PartnerContinuityReceipt{
		CommandID: commandID, CustomerRef: tenantID, Status: status,
		PartnerRef: resultingPartner, SalesBlocked: blocked, EvidenceRef: evidenceRef,
	}, nil
}

// partnerSHA256Hex is a tiny local helper for receipt digests.
func partnerSHA256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// PartnerUniqueViolationConstraint returns the constraint name for a
// PostgreSQL unique violation (SQLSTATE 23505), or empty otherwise.
func PartnerUniqueViolationConstraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName
	}
	return ""
}

func partnerNewUUIDv7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", fmt.Errorf("store: partner uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func mustPartnerUUIDv7(now time.Time) string {
	id, err := partnerNewUUIDv7(now)
	if err != nil {
		return "00000000-0000-7000-8000-000000000000"
	}
	return id
}
