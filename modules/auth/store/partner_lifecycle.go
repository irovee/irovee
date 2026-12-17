package store

// Partner onboarding lifecycle persistence and partner-admin identity /
// membership provisioning. All SQL remains in the repository layer; the
// ceremony package performs validation and state decisions through these
// methods. Authority-bearing identities (partner, application, realm,
// account) are resolved from exact owner rows, never payload fields.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	// ErrPartnerWorkspaceModeDefaultMissing reports a single-tenant partner
	// application without a configured default workspace.
	ErrPartnerWorkspaceModeDefaultMissing = errors.New("store: single-tenant partner application has no default workspace")
	// ErrPartnerWorkspaceModeDefaultMismatch reports a default workspace that
	// does not belong to the partner application.
	ErrPartnerWorkspaceModeDefaultMismatch = errors.New("store: partner default workspace does not belong to the application")
	// ErrPartnerRealmActorIdentityMissing reports an accepting account without
	// a live verified email identifier matching the invite.
	ErrPartnerRealmActorIdentityMissing = errors.New("store: inviting account has no verified matching identity")
)

// PartnerOnboardingRunRow is the complete persisted onboarding run row.
type PartnerOnboardingRunRow struct {
	ID                  string
	PartnerID           string
	ActorID             string
	Status              string
	Version             int
	RequestDigest       string
	Draft               map[string]any
	Readiness           map[string]any
	OnboardingJourneyID string
	WorkflowInstanceID  string
	ApplicationID       string
	SiteID              string
	FailureCode         string
	FailureMessage      string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

const partnerOnboardingRunSelect = `SELECT id::text, partner_id::text, actor_id, status,
	version, request_digest, COALESCE(draft_json::text, '{}'),
	COALESCE(readiness_json::text, '{}'), COALESCE(onboarding_journey_id::text, ''),
	COALESCE(workflow_instance_id::text, ''), COALESCE(application_id::text, ''),
	COALESCE(site_id::text, ''), COALESCE(failure_code, ''), COALESCE(failure_message, ''),
	created_at, updated_at
	FROM auth.partner_onboarding_runs`

func scanPartnerOnboardingRun(rows pgx.Rows) (*PartnerOnboardingRunRow, error) {
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, pgx.ErrNoRows
	}
	var row PartnerOnboardingRunRow
	var draftJSON, readinessJSON string
	if err := rows.Scan(&row.ID, &row.PartnerID, &row.ActorID, &row.Status,
		&row.Version, &row.RequestDigest, &draftJSON, &readinessJSON,
		&row.OnboardingJourneyID, &row.WorkflowInstanceID, &row.ApplicationID,
		&row.SiteID, &row.FailureCode, &row.FailureMessage,
		&row.CreatedAt, &row.UpdatedAt); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	row.Draft = decodePartnerJSON(draftJSON)
	row.Readiness = decodePartnerJSON(readinessJSON)
	return &row, nil
}

// LoadPartnerOnboardingRun resolves one onboarding run by id, or nil when
// absent/malformed.
func (s *Store) LoadPartnerOnboardingRun(ctx context.Context, q Querier, id string) (*PartnerOnboardingRunRow, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, partnerOnboardingRunSelect+` WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPartnerOnboardingRun(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// LoadPartnerOnboardingRunForUpdate locks one onboarding run by id, or nil
// when absent/malformed.
func (s *Store) LoadPartnerOnboardingRunForUpdate(ctx context.Context, q Querier, id string) (*PartnerOnboardingRunRow, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, partnerOnboardingRunSelect+` WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPartnerOnboardingRun(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// ListPartnerOnboardingRunRows lists every onboarding run newest first.
func (s *Store) ListPartnerOnboardingRunRows(ctx context.Context, q Querier) ([]PartnerOnboardingRunRow, error) {
	rows, err := q.Query(ctx, partnerOnboardingRunSelect+` ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PartnerOnboardingRunRow{}
	for rows.Next() {
		var row PartnerOnboardingRunRow
		var draftJSON, readinessJSON string
		if err := rows.Scan(&row.ID, &row.PartnerID, &row.ActorID, &row.Status,
			&row.Version, &row.RequestDigest, &draftJSON, &readinessJSON,
			&row.OnboardingJourneyID, &row.WorkflowInstanceID, &row.ApplicationID,
			&row.SiteID, &row.FailureCode, &row.FailureMessage,
			&row.CreatedAt, &row.UpdatedAt); err != nil {
			return nil, err
		}
		row.Draft = decodePartnerJSON(draftJSON)
		row.Readiness = decodePartnerJSON(readinessJSON)
		out = append(out, row)
	}
	return out, rows.Err()
}

// UpdatePartnerOnboardingDraft replaces the canonical draft/digest only while
// the run is still editable (draft or rejected) and the expected version
// matches. Policy/status predicates are additionally checked by the caller;
// the version guard is repeated here to fail closed under races.
func (s *Store) UpdatePartnerOnboardingDraft(ctx context.Context, ex Querier, id string, expectedVersion int, draft map[string]any, digest, actorID string, now time.Time) (bool, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return false, errors.New("store: partner onboarding draft requires uuid id")
	}
	raw, err := json.Marshal(draft)
	if err != nil {
		return false, err
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_onboarding_runs
		SET draft_json = CAST($2 AS jsonb), request_digest = $3, version = version + 1,
			updated_at = $4, updated_by = $5
		WHERE id = $1::uuid AND version = $6 AND status IN ('draft', 'rejected')`,
		id, string(raw), digest, now, actorID, expectedVersion)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// TransitionPartnerOnboardingRun applies one optimistic-concurrency state
// transition, replacing readiness and failure fields atomically.
func (s *Store) TransitionPartnerOnboardingRun(ctx context.Context, ex Querier, id string, expectedVersion int, status, failureCode, failureMessage string, readiness map[string]any, actorID string, now time.Time) (bool, error) {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return false, errors.New("store: partner onboarding transition requires uuid id")
	}
	raw, err := json.Marshal(readiness)
	if err != nil {
		return false, err
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partner_onboarding_runs
		SET status = $2, failure_code = $3, failure_message = $4,
			readiness_json = CAST($5 AS jsonb), version = version + 1,
			updated_at = $6, updated_by = $7
		WHERE id = $1::uuid AND version = $8`,
		id, status, failureCode, failureMessage, string(raw), now, actorID, expectedVersion)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// AttachPartnerOnboardingResourceRefs records resolved workflow/application/
// site references attached to a run without changing the optimistic version
// (matching the legacy attach semantics).
func (s *Store) AttachPartnerOnboardingResourceRefs(ctx context.Context, ex Querier, id, workflowInstanceID, applicationID, siteID, actorID string, now time.Time) error {
	id = strings.TrimSpace(id)
	if !partnerUUIDLike(id) {
		return errors.New("store: partner onboarding refs require uuid id")
	}
	workflowInstanceID = strings.TrimSpace(workflowInstanceID)
	applicationID = strings.TrimSpace(applicationID)
	siteID = strings.TrimSpace(siteID)
	if workflowInstanceID == "" && applicationID == "" && siteID == "" {
		return nil
	}
	if workflowInstanceID != "" && !partnerUUIDLike(workflowInstanceID) {
		return errors.New("store: partner onboarding workflow reference must be uuid")
	}
	if applicationID != "" && !partnerUUIDLike(applicationID) {
		return errors.New("store: partner onboarding application reference must be uuid")
	}
	if siteID != "" && !partnerUUIDLike(siteID) {
		return errors.New("store: partner onboarding site reference must be uuid")
	}
	_, err := ex.Exec(ctx, `UPDATE auth.partner_onboarding_runs
		SET workflow_instance_id = COALESCE(NULLIF($2, '')::uuid, workflow_instance_id),
			application_id = COALESCE(NULLIF($3, '')::uuid, application_id),
			site_id = COALESCE(NULLIF($4, '')::uuid, site_id),
			updated_at = $5, updated_by = $6
		WHERE id = $1::uuid`,
		id, workflowInstanceID, applicationID, siteID, now, actorID)
	return err
}

// UpdatePartnerOnboardingPartnerStatus updates the partner registry status
// owned by an onboarding transition.
func (s *Store) UpdatePartnerOnboardingPartnerStatus(ctx context.Context, ex Querier, partnerID, status, actorID string, now time.Time) error {
	partnerID = strings.TrimSpace(partnerID)
	if !partnerUUIDLike(partnerID) {
		return errors.New("store: partner status update requires uuid partner")
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.partners
		SET status = $2, updated_at = $3, updated_by = $4
		WHERE id = $1::uuid`, partnerID, status, now, actorID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// PartnerAdminApplication is the partner application/realm projection used
// by invite acceptance identity provisioning.
type PartnerAdminApplication struct {
	ID              string
	RealmID         string
	WorkspaceMode   string
	DefaultTenantID string
}

// ResolvePartnerAdminApplication resolves the first live application owned
// by an active/onboarding partner (ordered by creation to match legacy).
func (s *Store) ResolvePartnerAdminApplication(ctx context.Context, q Querier, partnerID string) (*PartnerAdminApplication, error) {
	partnerID = strings.TrimSpace(partnerID)
	if !partnerUUIDLike(partnerID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT app.id::text, app.realm_id::text,
		COALESCE(app.workspace_mode, 'multitenant'),
		COALESCE(app.default_tenant_id::text, '')
		FROM auth.applications app
		JOIN auth.partners p ON p.id = app.partner_id
			AND p.id = $1::uuid AND p.status IN ('onboarding', 'active')
		WHERE app.partner_id = $1::uuid AND app.status IN ('provisioning', 'active')
			AND app.deleted_at IS NULL
		ORDER BY app.created_at, app.id LIMIT 1`, partnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PartnerAdminApplication
	if err := rows.Scan(&out.ID, &out.RealmID, &out.WorkspaceMode, &out.DefaultTenantID); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

// EnsurePartnerRealmAccount provisions (or reuses) a human login identity in
// the partner application's realm for the invited email, copying the
// verified email identifier and password credential from the accepting
// actor's own account. Mirrors the legacy partner admin invite acceptance
// behavior; idempotent by (realm, email hash) lookup under an advisory lock.
// Returns (accountID, created, error). A nil result with pgx.ErrNoRows means
// the partner has no live application; actor identity absence returns
// pgx.ErrNoRows as well so callers can fail closed with the invite email
// mismatch error.
func (s *Store) EnsurePartnerRealmAccount(ctx context.Context, ex Querier, partnerID, email, identifierHash, actorID string, now time.Time) (string, bool, error) {
	partnerID = strings.TrimSpace(partnerID)
	email = strings.ToLower(strings.TrimSpace(email))
	identifierHash = strings.TrimSpace(identifierHash)
	actorID = strings.TrimSpace(actorID)
	if !partnerUUIDLike(partnerID) || !partnerUUIDLike(actorID) || email == "" || identifierHash == "" {
		return "", false, errors.New("store: partner realm identity requires partner, actor, email, and identifier")
	}
	app, err := s.ResolvePartnerAdminApplication(ctx, ex, partnerID)
	if err != nil {
		return "", false, err
	}
	if app == nil {
		return "", false, pgx.ErrNoRows
	}
	if _, err := ex.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"partner-realm-account:"+app.RealmID+":"+identifierHash); err != nil {
		return "", false, err
	}
	// Existing account in the partner realm (human, live identifier).
	existingRows, err := ex.Query(ctx, `SELECT account.id::text
		FROM auth.account_identifiers identifier
		JOIN auth.accounts account ON account.id = identifier.account_id
			AND account.realm_id = identifier.realm_id
			AND account.principal_type = 'human' AND account.deleted_at IS NULL
		WHERE identifier.realm_id = $1::uuid AND identifier.identifier_type = 'email'
			AND identifier.normalized_hash = $2
			AND identifier.status IN ('verified', 'pending') AND identifier.deleted_at IS NULL
		ORDER BY identifier.created_at, identifier.id LIMIT 1`, app.RealmID, identifierHash)
	if err != nil {
		return "", false, err
	}
	if existingRows.Next() {
		var existing string
		if err := existingRows.Scan(&existing); err != nil {
			existingRows.Close()
			return "", false, err
		}
		if err := existingRows.Err(); err != nil {
			existingRows.Close()
			return "", false, err
		}
		existingRows.Close()
		if strings.TrimSpace(existing) != "" {
			return strings.TrimSpace(existing), false, nil
		}
	} else if err := existingRows.Err(); err != nil {
		existingRows.Close()
		return "", false, err
	} else {
		existingRows.Close()
	}
	// Load the accepting actor's verified identity and password credential.
	actorRows, err := ex.Query(ctx, `SELECT account.id::text,
		COALESCE(account.display_name_encrypted, ''),
		identifier.id::text, COALESCE(identifier.display_value_encrypted, ''),
		COALESCE(authenticator.id::text, ''), COALESCE(authenticator.secret_hash, ''),
		COALESCE(authenticator.profile_version, '')
		FROM auth.accounts account
		JOIN auth.account_identifiers identifier ON identifier.account_id = account.id
			AND identifier.identifier_type = 'email' AND identifier.normalized_hash = $2
			AND identifier.status = 'verified' AND identifier.deleted_at IS NULL
		LEFT JOIN auth.authenticators authenticator ON authenticator.account_id = account.id
			AND authenticator.realm_id = account.realm_id
			AND authenticator.authenticator_type = 'password'
			AND authenticator.status = 'active' AND authenticator.deleted_at IS NULL
		WHERE account.id = $1::uuid AND account.principal_type = 'human'
			AND account.status = 'active' AND account.deleted_at IS NULL
		ORDER BY identifier.created_at, authenticator.created_at DESC LIMIT 1`,
		actorID, identifierHash)
	if err != nil {
		return "", false, err
	}
	if !actorRows.Next() {
		err := actorRows.Err()
		actorRows.Close()
		if err == nil {
			err = ErrPartnerRealmActorIdentityMissing
		}
		return "", false, err
	}
	var actorAccountID, displayName, actorIdentifierID, emailCiphertext string
	var authenticatorID, passwordHash, profileVersion string
	if err := actorRows.Scan(&actorAccountID, &displayName, &actorIdentifierID,
		&emailCiphertext, &authenticatorID, &passwordHash, &profileVersion); err != nil {
		actorRows.Close()
		return "", false, err
	}
	if err := actorRows.Err(); err != nil {
		actorRows.Close()
		return "", false, err
	}
	actorRows.Close()
	realmAccountID, err := partnerNewUUIDv7(now)
	if err != nil {
		return "", false, err
	}
	if _, err := ex.Exec(ctx, `INSERT INTO auth.accounts
		(id, realm_id, principal_type, status, display_name_encrypted,
		 authorization_version, security_version, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'human', 'active', NULLIF($3, ''),
		 1, 1, $4, $4, $5::uuid, $5::uuid)`,
		realmAccountID, app.RealmID, displayName, now, actorID); err != nil {
		return "", false, err
	}
	identifierID, err := partnerNewUUIDv7(now)
	if err != nil {
		return "", false, err
	}
	if _, err := ex.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash,
		 display_value_encrypted, status, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, $5, 'verified',
		 $6, $6, $7::uuid, $7::uuid)`,
		identifierID, realmAccountID, app.RealmID, identifierHash,
		emailCiphertext, now, actorID); err != nil {
		return "", false, err
	}
	if strings.TrimSpace(passwordHash) != "" {
		profile := strings.TrimSpace(profileVersion)
		if profile == "" {
			profile = "argon2id-v1"
		}
		authenticatorNewID, err := partnerNewUUIDv7(now)
		if err != nil {
			return "", false, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.authenticators
			(id, account_id, realm_id, authenticator_type, secret_hash,
			 profile_version, status, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'password', $4, $5, 'active',
			 $6, $6, $7::uuid, $7::uuid)`,
			authenticatorNewID, realmAccountID, app.RealmID, passwordHash,
			profile, now, actorID); err != nil {
			return "", false, err
		}
	}
	_ = actorAccountID
	_ = actorIdentifierID
	_ = authenticatorID
	return realmAccountID, true, nil
}

// EnsurePartnerAppAdministratorAccess binds an accepted partner administrator
// to the partner's application, activating/reactivating the application
// membership, the application itself, its realm, and pending application
// invitations, and activating the default workspace for single-tenant apps.
// Returns the application IDs that flipped provisioning -> active.
func (s *Store) EnsurePartnerAppAdministratorAccess(ctx context.Context, ex Querier, partnerID, accountID, actorID string, now time.Time) ([]string, error) {
	partnerID = strings.TrimSpace(partnerID)
	accountID = strings.TrimSpace(accountID)
	actorID = strings.TrimSpace(actorID)
	if !partnerUUIDLike(partnerID) || !partnerUUIDLike(accountID) || !partnerUUIDLike(actorID) {
		return nil, errors.New("store: partner application access requires partner, account, and actor")
	}
	app, err := s.ResolvePartnerAdminApplication(ctx, ex, partnerID)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, pgx.ErrNoRows
	}
	if _, err := ex.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		app.ID+":"+accountID); err != nil {
		return nil, err
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.application_memberships
		SET status = 'active', accepted_at = COALESCE(accepted_at, $3),
			membership_version = membership_version + 1,
			updated_at = $3, updated_by = $4::uuid
		WHERE application_id = $1::uuid AND account_id = $2::uuid
			AND deleted_at IS NULL AND status IN ('invited', 'active', 'suspended')`,
		app.ID, accountID, now, actorID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		membershipID, err := partnerNewUUIDv7(now)
		if err != nil {
			return nil, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.application_memberships
			(id, application_id, account_id, status, membership_version,
			 accepted_at, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', 1, $4, $4, $4, $5::uuid, $5::uuid)`,
			membershipID, app.ID, accountID, now, actorID); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(app.WorkspaceMode) == "singletenant" {
		defaultTenantID := strings.TrimSpace(app.DefaultTenantID)
		if defaultTenantID == "" || !partnerUUIDLike(defaultTenantID) {
			return nil, ErrPartnerWorkspaceModeDefaultMissing
		}
		tenantTag, err := ex.Exec(ctx, `UPDATE auth.tenants
			SET active = true, updated_at = $3, updated_by = $4
			WHERE id = $1::uuid AND app_id = $2::uuid`,
			defaultTenantID, app.ID, now, actorID)
		if err != nil {
			return nil, err
		}
		if tenantTag.RowsAffected() != 1 {
			return nil, ErrPartnerWorkspaceModeDefaultMismatch
		}
	}
	activated := []string{}
	appTag, err := ex.Exec(ctx, `UPDATE auth.applications
		SET status = 'active', updated_at = $2, updated_by = $3::uuid
		WHERE id = $1::uuid AND status = 'provisioning'`,
		app.ID, now, actorID)
	if err != nil {
		return nil, err
	}
	if appTag.RowsAffected() == 1 {
		activated = append(activated, app.ID)
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.identity_realms
		SET status = 'active', updated_at = $2, updated_by = $3::uuid
		WHERE id IN (SELECT realm_id FROM auth.applications WHERE id = $1::uuid)
			AND status = 'provisioning'`, app.ID, now, actorID); err != nil {
		return nil, err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.membership_invitations invitation
		SET status = 'accepted', accepted_by_account_id = $1::uuid,
			accepted_at = $2, updated_at = $2, updated_by = $3::uuid
		FROM auth.account_identifiers identifier
		WHERE invitation.application_id = $4::uuid
			AND invitation.target_type = 'application' AND invitation.status = 'pending'
			AND invitation.identifier_hash = identifier.normalized_hash
			AND identifier.account_id = $1::uuid
			AND identifier.realm_id = invitation.realm_id
			AND identifier.identifier_type = 'email'
			AND identifier.status = 'verified' AND identifier.deleted_at IS NULL
			AND invitation.deleted_at IS NULL`,
		accountID, now, actorID, app.ID); err != nil {
		return nil, err
	}
	return activated, nil
}
