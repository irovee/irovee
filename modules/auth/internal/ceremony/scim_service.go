package ceremony

// SCIM 2.0 inbound provisioning service.
//
// SCIM never authenticates a human, never issues sessions or tokens, and never
// accepts tenant/realm/application authority from payloads or query strings.
// Every request authenticates a connection-bound provisioning credential
// against an active identity_connections row (hash stored in
// auth.scim_connection_configs or resolved from identity_connections.secret_ref)
// and derives realm/application/tenant scope exclusively from that row.
//
// Mutation authority is limited to the configured tenant/realm/group
// projection. Group-to-role mapping policy is validated and guarded against
// implicit privilege elevation; no role assignments are written by SCIM.
// Deprovisioning revokes linked identities/sessions/refresh tokens/managed
// memberships and records append-only audit/outbox evidence.

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	scimDefaultMaxBodyBytes     int64 = 64 << 10
	scimHardMaxBodyBytes        int64 = 1 << 20
	scimDefaultMaxPageSize            = 100
	scimHardMaxPageSize               = 200
	scimMaxStartIndex                 = 1_000_000
	scimDefaultMaxFilterLength        = 512
	scimHardMaxFilterLength           = 2048
	scimMaxEmailsPerUser              = 10
	scimMaxMembersPerGroup            = 1000
	scimMaxGroupMappings              = 64
	scimMaxRolesPerGroupMapping       = 32
)

var scimRolePattern = regexp.MustCompile(`^[a-z][a-z0-9_.:-]{0,119}$`)

// SCIMServiceOptions configures the provisioning adapter. Adapters are
// disabled by default; explicit Enabled=true plus a non-empty connection
// allowlist is required at runtime. Construction performs no network I/O and
// no secret resolution.
type SCIMServiceOptions struct {
	Config             Config
	Enabled            bool
	AllowedConnections []string
	SecretResolver     FederationSecretResolver
	Now                func() time.Time
	MaxBodyBytes       int64
	MaxPageSize        int
	DefaultPageSize    int
	MaxFilterLength    int
}

// SCIMService owns SCIM credential authentication and provisioning operations.
type SCIMService struct {
	st              *store.Store
	repo            *store.SCIMRepository
	cfg             Config
	enabled         bool
	allowed         map[string]bool
	secretResolver  FederationSecretResolver
	now             func() time.Time
	maxBodyBytes    int64
	maxPageSize     int
	defaultPageSize int
	maxFilterLength int
}

// NewSCIMService builds the provisioning service with strict config bounds
// and no network/filesystem I/O.
func NewSCIMService(st *store.Store, opts SCIMServiceOptions) (*SCIMService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	if opts.MaxBodyBytes < 0 || opts.MaxBodyBytes > scimHardMaxBodyBytes {
		return nil, scimErr(SCIMCodeMisconfigured, 500, "", "scim max body bytes must be within bounds")
	}
	maxBody := opts.MaxBodyBytes
	if maxBody == 0 {
		maxBody = scimDefaultMaxBodyBytes
	}
	if maxBody < 1024 {
		maxBody = 1024
	}
	maxPage := opts.MaxPageSize
	if maxPage == 0 {
		maxPage = scimDefaultMaxPageSize
	}
	if maxPage < 1 || maxPage > scimHardMaxPageSize {
		return nil, scimErr(SCIMCodeMisconfigured, 500, "", "scim max page size must be within bounds")
	}
	defaultPage := opts.DefaultPageSize
	if defaultPage == 0 {
		defaultPage = scimDefaultMaxPageSize
		if defaultPage > maxPage {
			defaultPage = maxPage
		}
	}
	if defaultPage < 1 || defaultPage > maxPage {
		return nil, scimErr(SCIMCodeMisconfigured, 500, "", "scim default page size must be within bounds")
	}
	maxFilter := opts.MaxFilterLength
	if maxFilter == 0 {
		maxFilter = scimDefaultMaxFilterLength
	}
	if maxFilter < 32 || maxFilter > scimHardMaxFilterLength {
		return nil, scimErr(SCIMCodeMisconfigured, 500, "", "scim max filter length must be within bounds")
	}
	allowed := map[string]bool{}
	for _, raw := range opts.AllowedConnections {
		item := strings.ToLower(strings.TrimSpace(raw))
		if item == "" {
			continue
		}
		if len(item) > 256 || strings.ContainsAny(item, "\x00\r\n\t ") {
			return nil, scimErr(SCIMCodeMisconfigured, 500, "", "scim connection allowlist entry is invalid")
		}
		allowed[item] = true
	}
	svc := &SCIMService{
		st: st, repo: store.NewSCIMRepository(st), cfg: opts.Config,
		enabled: opts.Enabled, allowed: allowed,
		secretResolver:  opts.SecretResolver,
		now:             opts.Now,
		maxBodyBytes:    maxBody,
		maxPageSize:     maxPage,
		defaultPageSize: defaultPage,
		maxFilterLength: maxFilter,
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc, nil
}

func (s *SCIMService) nowUTC() time.Time { return s.now().UTC() }

// MaxBodyBytes / MaxFilterLength expose bounded parser inputs to HTTP.
func (s *SCIMService) MaxBodyBytes() int64  { return s.maxBodyBytes }
func (s *SCIMService) MaxFilterLength() int { return s.maxFilterLength }
func (s *SCIMService) DefaultPageSize() int { return s.defaultPageSize }
func (s *SCIMService) MaxPageSize() int     { return s.maxPageSize }

func (s *SCIMService) withTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.st.Pool().Begin(ctx)
	if err != nil {
		return scimErrCause(SCIMCodeInternalError, 500, "", "transaction start failed", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return mapSCIMStoreError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return scimErrCause(SCIMCodeInternalError, 500, "", "transaction commit failed", err)
	}
	return nil
}

func (s *SCIMService) connectionAllowed(connectionID, connectionKey string) bool {
	for _, candidate := range []string{connectionID, connectionKey} {
		if s.allowed[strings.ToLower(strings.TrimSpace(candidate))] {
			return true
		}
	}
	return false
}

func scimParseBearer(header string) (string, bool) {
	trimmed := strings.TrimSpace(header)
	if len(trimmed) < 8 {
		return "", false
	}
	if !strings.EqualFold(trimmed[:7], "Bearer ") {
		return "", false
	}
	token := strings.TrimSpace(trimmed[7:])
	if token == "" || len(token) > 1024 {
		return "", false
	}
	for _, r := range token {
		if r <= 0x20 || r == 0x7f {
			return "", false
		}
	}
	return token, true
}

// scimConstantTimeEqual compares fixed-length digests so verification does
// not leak credential length or prefix timing.
func scimConstantTimeEqual(a, b string) bool {
	ha := sha256.Sum256([]byte(a))
	hb := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}

// Authenticate verifies a connection-bound SCIM provisioning credential and
// returns the authoritative scoped context for the exact active connection.
func (s *SCIMService) Authenticate(ctx context.Context, connectionRef, authorization string) (*SCIMAuthContext, error) {
	if s == nil {
		return nil, scimErr(SCIMCodeFeatureDisabled, 403, "", "scim provisioning is disabled")
	}
	if !s.enabled || len(s.allowed) == 0 {
		return nil, scimErr(SCIMCodeFeatureDisabled, 403, "", "scim provisioning is disabled")
	}
	token, ok := scimParseBearer(authorization)
	if !ok {
		return nil, scimErr(SCIMCodeUnauthorized, 401, "", "scim provisioning credential is required")
	}
	ref := strings.TrimSpace(connectionRef)
	if ref == "" {
		return nil, scimErr(SCIMCodeUnauthorized, 401, "", "scim connection is not authorized")
	}
	row, err := s.repo.GetSCIMConnection(ctx, s.st.Pool(), ref)
	if err != nil {
		if errors.Is(err, store.ErrSCIMConnectionNotFound) || errors.Is(err, store.ErrSCIMConnectionAmbiguous) {
			return nil, scimErr(SCIMCodeUnauthorized, 401, "", "scim connection is not authorized")
		}
		return nil, scimErrCause(SCIMCodeInternalError, 500, "", "scim connection lookup failed", err)
	}
	if row.Protocol != "scim" || row.Status != "active" ||
		row.ApplicationStatus != "active" || row.RealmStatus != "active" {
		return nil, scimErr(SCIMCodeConnectionDisabled, 403, "", "scim provisioning is not available for this connection")
	}
	if !s.connectionAllowed(row.ID, row.ConnectionKey) {
		return nil, scimErr(SCIMCodeConnectionDisabled, 403, "", "scim provisioning is not enabled for this connection")
	}
	if !federationUUIDLike(row.ID) || !federationUUIDLike(row.TenantID) ||
		!federationUUIDLike(row.ApplicationID) || !federationUUIDLike(row.RealmID) {
		return nil, scimErr(SCIMCodeConnectionInvalid, 403, "", "scim connection scope is invalid")
	}
	now := s.nowUTC()
	cfgRow, err := s.repo.GetSCIMConnectionConfig(ctx, s.st.Pool(), row.ID)
	if err != nil {
		return nil, scimErrCause(SCIMCodeInternalError, 500, "", "scim connection config lookup failed", err)
	}
	auth := &SCIMAuthContext{
		ConnectionID: row.ID, ConnectionKey: row.ConnectionKey,
		ClientID: row.ClientID, TenantID: row.TenantID,
		ApplicationID: row.ApplicationID, RealmID: row.RealmID,
		GroupRoleMappings:         map[string][]string{},
		DeprovisionRevokeSessions: true,
		verified:                  true,
	}
	if cfgRow != nil {
		if !cfgRow.Enabled {
			return nil, scimErr(SCIMCodeConnectionDisabled, 403, "", "scim provisioning is disabled for this connection")
		}
		if cfgRow.CredentialStatus != "active" || cfgRow.CredentialRevokedAt != nil {
			return nil, scimErr(SCIMCodeCredentialRevoked, 401, "", "scim provisioning credential is revoked")
		}
		if cfgRow.CredentialExpiresAt != nil && !cfgRow.CredentialExpiresAt.After(now) {
			return nil, scimErr(SCIMCodeCredentialExpired, 401, "", "scim provisioning credential is expired")
		}
		if s.cfg.TokenSecret == "" {
			return nil, scimErr(SCIMCodeMisconfigured, 500, "", "scim credential verification is not configured")
		}
		expected, err := tokenDigest(s.cfg.TokenSecret, "scim-credential", token)
		if err != nil {
			return nil, scimErrCause(SCIMCodeMisconfigured, 500, "", "scim credential verification is not configured", err)
		}
		if !scimConstantTimeEqual(expected, cfgRow.CredentialHash) {
			return nil, scimErr(SCIMCodeUnauthorized, 401, "", "scim provisioning credential is invalid")
		}
		auth.ConnectionConfigVersion = cfgRow.ConfigVersion
		if cfgRow.GroupRoleMappings != nil {
			auth.GroupRoleMappings = cfgRow.GroupRoleMappings
		}
		auth.AllowPrivilegedGroups = cfgRow.AllowPrivilegedGroups
		auth.DeprovisionRevokeSessions = cfgRow.DeprovisionRevokeSessions
		auth.CredentialSource = "hash"
		return auth, nil
	}
	if strings.TrimSpace(row.SecretRef) == "" || s.secretResolver == nil {
		return nil, scimErr(SCIMCodeUnauthorized, 401, "", "scim provisioning credential is invalid")
	}
	secret, err := s.secretResolver(ctx, row.SecretRef)
	if err != nil {
		return nil, scimErrCause(SCIMCodeMisconfigured, 500, "", "scim provisioning credential is unavailable", err)
	}
	secret = strings.TrimSpace(secret)
	if secret == "" || !scimConstantTimeEqual(token, secret) {
		return nil, scimErr(SCIMCodeUnauthorized, 401, "", "scim provisioning credential is invalid")
	}
	auth.ConnectionConfigVersion = row.ConfigVersion
	auth.CredentialSource = "secret_ref"
	return auth, nil
}

func (s *SCIMService) requireAuth(auth SCIMAuthContext) error {
	if !auth.verified || !federationUUIDLike(auth.ConnectionID) || !federationUUIDLike(auth.TenantID) ||
		!federationUUIDLike(auth.ApplicationID) || !federationUUIDLike(auth.RealmID) {
		return scimErr(SCIMCodeUnauthorized, 401, "", "scim provisioning context is not authenticated")
	}
	return nil
}

func (s *SCIMService) requireSecrets() error {
	if strings.TrimSpace(s.cfg.TokenSecret) == "" {
		return scimErr(SCIMCodeMisconfigured, 500, "", "scim provisioning secrets are not configured")
	}
	return nil
}

func scimActorID(auth SCIMAuthContext) string {
	if federationUUIDLike(auth.ClientID) {
		return auth.ClientID
	}
	return auth.ApplicationID
}

// --- connection configuration + credential lifecycle ---

func (s *SCIMService) authorizeConnectionConfigActor(ctx context.Context, q store.Querier, actor FederationActor, connectionID string) (*store.SCIMConnectionRow, error) {
	actor.TenantID = strings.TrimSpace(actor.TenantID)
	actor.ApplicationID = strings.TrimSpace(actor.ApplicationID)
	actor.RealmID = strings.TrimSpace(actor.RealmID)
	actor.Subject = strings.TrimSpace(actor.Subject)
	if actor.Subject == "" || !federationUUIDLike(actor.Subject) ||
		!federationUUIDLike(actor.ApplicationID) || !federationUUIDLike(actor.RealmID) {
		return nil, scimErr(SCIMCodeUnauthorized, 401, "", "authenticated application/realm context is required")
	}
	row, err := s.repo.GetSCIMConnectionByID(ctx, q, connectionID)
	if err != nil {
		if errors.Is(err, store.ErrSCIMConnectionNotFound) {
			return nil, scimErr(SCIMCodeConnectionNotFound, 404, "", "scim connection was not found")
		}
		return nil, scimErrCause(SCIMCodeInternalError, 500, "", "scim connection lookup failed", err)
	}
	if row.Protocol != "scim" {
		return nil, scimErr(SCIMCodeUnsupported, 400, "", "connection protocol is not scim")
	}
	if row.ApplicationID != actor.ApplicationID || row.RealmID != actor.RealmID {
		return nil, scimErr(SCIMCodeConnectionInvalid, 403, "", "scim connection is outside authenticated scope")
	}
	if actor.TenantID != "" && actor.TenantID != row.TenantID {
		return nil, scimErr(SCIMCodeConnectionInvalid, 403, "", "scim connection is outside authenticated tenant scope")
	}
	if row.TenantID == "" || !federationUUIDLike(row.TenantID) {
		return nil, scimErr(SCIMCodeConnectionInvalid, 400, "", "scim connection tenant scope is unavailable")
	}
	if row.ApplicationStatus != "active" || row.RealmStatus != "active" {
		return nil, scimErr(SCIMCodeConnectionDisabled, 403, "", "scim connection application or realm is not active")
	}
	if row.Status == "retired" {
		return nil, scimErr(SCIMCodeConnectionDisabled, 403, "", "scim connection is retired")
	}
	return row, nil
}

func scimIsPrivilegedRole(role string) bool {
	normalized := strings.ToLower(strings.TrimSpace(role))
	normalized = strings.NewReplacer("-", "_", " ", "_", ".", "_").Replace(normalized)
	switch normalized {
	case "platform_admin", "platformadmin", "platform_owner", "platformowner",
		"platform_root", "platformroot", "owner", "super_admin", "superadmin",
		"administrator", "admin", "root":
		return true
	default:
		return false
	}
}

func normalizeSCIMGroupRoleMappings(raw map[string][]string, allowPrivileged bool) (map[string][]string, error) {
	out := map[string][]string{}
	if len(raw) > scimMaxGroupMappings {
		return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group_role_mappings exceeds maximum entries")
	}
	for rawKey, rawRoles := range raw {
		key := strings.TrimSpace(rawKey)
		if key == "" || len(key) > 160 || scimHasControlChars(key) {
			return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group_role_mappings key is invalid")
		}
		if len(rawRoles) == 0 || len(rawRoles) > scimMaxRolesPerGroupMapping {
			return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group_role_mappings role list is invalid")
		}
		roles := make([]string, 0, len(rawRoles))
		seen := map[string]bool{}
		for _, rawRole := range rawRoles {
			role := strings.ToLower(strings.TrimSpace(rawRole))
			if !scimRolePattern.MatchString(role) {
				return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group_role_mappings contains an invalid role")
			}
			if seen[role] {
				continue
			}
			if scimIsPrivilegedRole(role) && !allowPrivileged {
				return nil, scimErr(SCIMCodePrivilegeDenied, 403, "", "privileged group role mapping requires explicit allowlist")
			}
			seen[role] = true
			roles = append(roles, role)
		}
		if len(roles) == 0 {
			return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group_role_mappings role list is empty")
		}
		out[key] = roles
	}
	return out, nil
}

func checkSCIMGroupPrivilegePolicy(auth SCIMAuthContext, externalID, displayName string) error {
	if auth.AllowPrivilegedGroups {
		return nil
	}
	for rawKey, roles := range auth.GroupRoleMappings {
		key := strings.TrimSpace(rawKey)
		matches := key == "*" ||
			(externalID != "" && strings.EqualFold(key, strings.TrimSpace(externalID))) ||
			(displayName != "" && strings.EqualFold(key, strings.TrimSpace(displayName)))
		if !matches {
			continue
		}
		for _, role := range roles {
			if scimIsPrivilegedRole(role) {
				return scimErr(SCIMCodePrivilegeDenied, 403, "", "group maps to a privileged role that is not explicitly allowlisted")
			}
		}
	}
	return nil
}

func scimConfigView(row *store.SCIMConnectionConfigRow, credentialToken string) *SCIMConnectionConfigView {
	if row == nil {
		return nil
	}
	mappings := map[string][]string{}
	for key, roles := range row.GroupRoleMappings {
		mappings[key] = append([]string(nil), roles...)
	}
	return &SCIMConnectionConfigView{
		ID: row.ID, ConnectionID: row.ConnectionID, TenantID: row.TenantID,
		ApplicationID: row.ApplicationID, RealmID: row.RealmID, Enabled: row.Enabled,
		CredentialStatus: row.CredentialStatus, CredentialExpiresAt: row.CredentialExpiresAt,
		CredentialRotatedAt: row.CredentialRotatedAt, CredentialRevokedAt: row.CredentialRevokedAt,
		GroupRoleMappings: mappings, AllowPrivilegedGroups: row.AllowPrivilegedGroups,
		DeprovisionRevokeSessions: row.DeprovisionRevokeSessions, ConfigVersion: row.ConfigVersion,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, CredentialToken: credentialToken,
	}
}

func (s *SCIMService) recordAudit(ctx context.Context, q store.Querier, auth *SCIMAuthContext,
	eventType, action, resourceType, resourceID, userID, actorID string, metadata map[string]any, now time.Time) error {
	eventID, err := newV7(now)
	if err != nil {
		return scimErrCause(SCIMCodeInternalError, 500, "", "scim audit id generation failed", err)
	}
	safeMeta := map[string]any{}
	for key, value := range metadata {
		if strings.HasPrefix(key, "_audit_") {
			continue
		}
		safeMeta[key] = value
	}
	if auth != nil {
		safeMeta["connection_config_version"] = auth.ConnectionConfigVersion
	}
	ev := store.SCIMAuditEvent{
		ID: eventID, TenantID: authTenant(auth, metadata), EventType: eventType,
		UserID: userID, ConnectionID: authConnection(auth, metadata), ResourceType: resourceType,
		ResourceID: resourceID, Action: action, Outcome: "success", ActorID: actorID,
		ReasonCodes: []string{eventType}, Metadata: safeMeta, OccurredAt: now,
	}
	if auth != nil {
		ev.ClientID = auth.ClientID
	}
	return s.repo.RecordSCIMAuditEvent(ctx, q, ev)
}

func authTenant(auth *SCIMAuthContext, metadata map[string]any) string {
	if auth != nil && auth.TenantID != "" {
		return auth.TenantID
	}
	if metadata != nil {
		if value, ok := metadata["_audit_tenant_id"].(string); ok {
			return value
		}
	}
	return ""
}

func authConnection(auth *SCIMAuthContext, metadata map[string]any) string {
	if auth != nil && auth.ConnectionID != "" {
		return auth.ConnectionID
	}
	if metadata != nil {
		if value, ok := metadata["_audit_connection_id"].(string); ok {
			return value
		}
	}
	return ""
}

// ConfigureSCIMConnection creates or updates strict per-connection SCIM
// config. On creation a provisioning credential is minted and returned once.
func (s *SCIMService) ConfigureSCIMConnection(ctx context.Context, actor FederationActor, req SCIMConnectionConfigRequest) (*SCIMConnectionConfigView, error) {
	if err := s.requireSecrets(); err != nil {
		return nil, err
	}
	mappings, err := normalizeSCIMGroupRoleMappings(req.GroupRoleMappings, req.AllowPrivilegedGroups)
	if err != nil {
		return nil, err
	}
	now := s.nowUTC()
	var out *SCIMConnectionConfigView
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		row, err := s.authorizeConnectionConfigActor(ctx, tx, actor, req.ConnectionID)
		if err != nil {
			return err
		}
		existing, err := s.repo.GetSCIMConnectionConfig(ctx, tx, row.ID)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim connection config lookup failed", err)
		}
		if existing == nil {
			configID, err := newV7(now)
			if err != nil {
				return scimErrCause(SCIMCodeInternalError, 500, "", "scim config id generation failed", err)
			}
			rawToken, err := rawToken()
			if err != nil {
				return scimErrCause(SCIMCodeInternalError, 500, "", "scim credential generation failed", err)
			}
			token := "scim_" + rawToken
			hash, err := tokenDigest(s.cfg.TokenSecret, "scim-credential", token)
			if err != nil {
				return scimErrCause(SCIMCodeMisconfigured, 500, "", "scim credential hashing is not configured", err)
			}
			deprov := true
			if req.DeprovisionRevokeSessions != nil {
				deprov = *req.DeprovisionRevokeSessions
			}
			created, err := s.repo.CreateSCIMConnectionConfig(ctx, tx, store.SCIMConnectionConfigCreateInput{
				ID: configID, TenantID: row.TenantID, ApplicationID: row.ApplicationID,
				RealmID: row.RealmID, ConnectionID: row.ID, Enabled: req.Enabled,
				CredentialHash: hash, GroupRoleMappings: mappings,
				AllowPrivilegedGroups:     req.AllowPrivilegedGroups,
				DeprovisionRevokeSessions: deprov,
				CreatedBy:                 actor.Subject, UpdatedBy: actor.Subject, Now: now,
			})
			if err != nil {
				return mapSCIMStoreError(err)
			}
			meta := map[string]any{
				"_audit_tenant_id": row.TenantID, "_audit_connection_id": row.ID,
				"connection_key": row.ConnectionKey, "enabled": created.Enabled,
				"credential_status": created.CredentialStatus, "config_version": created.ConfigVersion,
			}
			if err := s.recordAudit(ctx, tx, nil, "scim.connection.configured", "configure", "connection",
				row.ID, actor.Subject, actor.Subject, meta, now); err != nil {
				return err
			}
			out = scimConfigView(created, token)
			return nil
		}
		if req.ExpectedVersion != nil && *req.ExpectedVersion != existing.ConfigVersion {
			return scimErr(SCIMCodeConflict, 409, "", "scim connection config version conflict")
		}
		updateMappings := existing.GroupRoleMappings
		if req.GroupRoleMappings != nil {
			updateMappings = mappings
		} else if req.AllowPrivilegedGroups != existing.AllowPrivilegedGroups {
			normalized, err := normalizeSCIMGroupRoleMappings(existing.GroupRoleMappings, req.AllowPrivilegedGroups)
			if err != nil {
				return err
			}
			updateMappings = normalized
		}
		deprov := existing.DeprovisionRevokeSessions
		if req.DeprovisionRevokeSessions != nil {
			deprov = *req.DeprovisionRevokeSessions
		}
		expected := 0
		if req.ExpectedVersion != nil {
			expected = *req.ExpectedVersion
		}
		updated, err := s.repo.UpdateSCIMConnectionConfig(ctx, tx, store.SCIMConnectionConfigUpdateInput{
			ConnectionID: row.ID, TenantID: row.TenantID, Enabled: req.Enabled,
			GroupRoleMappings: updateMappings, AllowPrivilegedGroups: req.AllowPrivilegedGroups,
			DeprovisionRevokeSessions: deprov, UpdatedBy: actor.Subject,
			ExpectedVersion: expected, Now: now,
		})
		if err != nil {
			return mapSCIMStoreError(err)
		}
		meta := map[string]any{
			"_audit_tenant_id": row.TenantID, "_audit_connection_id": row.ID,
			"connection_key": row.ConnectionKey, "enabled": updated.Enabled,
			"credential_status": updated.CredentialStatus, "config_version": updated.ConfigVersion,
		}
		if err := s.recordAudit(ctx, tx, nil, "scim.connection.configured", "configure", "connection",
			row.ID, actor.Subject, actor.Subject, meta, now); err != nil {
			return err
		}
		out = scimConfigView(updated, "")
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetSCIMConnectionConfig returns the response-safe config view.
func (s *SCIMService) GetSCIMConnectionConfig(ctx context.Context, actor FederationActor, connectionID string) (*SCIMConnectionConfigView, error) {
	row, err := s.authorizeConnectionConfigActor(ctx, s.st.Pool(), actor, connectionID)
	if err != nil {
		return nil, err
	}
	cfgRow, err := s.repo.GetSCIMConnectionConfig(ctx, s.st.Pool(), row.ID)
	if err != nil {
		return nil, mapSCIMStoreError(err)
	}
	if cfgRow == nil {
		return nil, scimErr(SCIMCodeConnectionInvalid, 404, "", "scim connection is not configured")
	}
	return scimConfigView(cfgRow, ""), nil
}

// RotateSCIMCredential mints a new provisioning credential and returns it
// once. Existing connections remain bound to the exact same connection row.
func (s *SCIMService) RotateSCIMCredential(ctx context.Context, actor FederationActor, connectionID string, expiresAt *time.Time) (*SCIMCredentialRotationView, error) {
	if err := s.requireSecrets(); err != nil {
		return nil, err
	}
	now := s.nowUTC()
	var out *SCIMCredentialRotationView
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		row, err := s.authorizeConnectionConfigActor(ctx, tx, actor, connectionID)
		if err != nil {
			return err
		}
		raw, err := rawToken()
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim credential generation failed", err)
		}
		token := "scim_" + raw
		hash, err := tokenDigest(s.cfg.TokenSecret, "scim-credential", token)
		if err != nil {
			return scimErrCause(SCIMCodeMisconfigured, 500, "", "scim credential hashing is not configured", err)
		}
		updated, err := s.repo.RotateSCIMCredential(ctx, tx, row.ID, row.TenantID, hash, actor.Subject, expiresAt, now)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		meta := map[string]any{
			"_audit_tenant_id": row.TenantID, "_audit_connection_id": row.ID,
			"connection_key": row.ConnectionKey, "config_version": updated.ConfigVersion,
			"credential_status": updated.CredentialStatus,
		}
		if err := s.recordAudit(ctx, tx, nil, "scim.credential.rotated", "rotate", "connection",
			row.ID, actor.Subject, actor.Subject, meta, now); err != nil {
			return err
		}
		out = &SCIMCredentialRotationView{
			ConnectionID: row.ID, CredentialToken: token,
			CredentialStatus: updated.CredentialStatus, CredentialExpiresAt: updated.CredentialExpiresAt,
			CredentialRotatedAt: updated.CredentialRotatedAt, ConfigVersion: updated.ConfigVersion,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RevokeSCIMCredential revokes the connection provisioning credential.
func (s *SCIMService) RevokeSCIMCredential(ctx context.Context, actor FederationActor, connectionID string) (*SCIMConnectionConfigView, error) {
	now := s.nowUTC()
	var out *SCIMConnectionConfigView
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		row, err := s.authorizeConnectionConfigActor(ctx, tx, actor, connectionID)
		if err != nil {
			return err
		}
		updated, err := s.repo.RevokeSCIMCredential(ctx, tx, row.ID, row.TenantID, actor.Subject, now)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		meta := map[string]any{
			"_audit_tenant_id": row.TenantID, "_audit_connection_id": row.ID,
			"connection_key": row.ConnectionKey, "config_version": updated.ConfigVersion,
			"credential_status": updated.CredentialStatus,
		}
		if err := s.recordAudit(ctx, tx, nil, "scim.credential.revoked", "revoke", "connection",
			row.ID, actor.Subject, actor.Subject, meta, now); err != nil {
			return err
		}
		out = scimConfigView(updated, "")
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// --- validation helpers ---

func scimHasControlChars(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func scimCleanString(raw string, maxLen int, required bool, field string) (string, error) {
	value := strings.TrimSpace(raw)
	if len(value) > maxLen {
		return "", scimErrf(SCIMCodeInvalidValue, 400, "invalidValue", "%s exceeds maximum length", field)
	}
	if scimHasControlChars(value) {
		return "", scimErrf(SCIMCodeInvalidValue, 400, "invalidValue", "%s contains control characters", field)
	}
	if required && value == "" {
		return "", scimErrf(SCIMCodeInvalidValue, 400, "invalidValue", "%s is required", field)
	}
	return value, nil
}

func scimNormalizeEmail(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if len(value) == 0 || len(value) > 512 || scimHasControlChars(value) || strings.ContainsAny(value, " \t\r\n") {
		return "", scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "email value is invalid")
	}
	if strings.Count(value, "@") != 1 {
		return "", scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "email value is invalid")
	}
	parts := strings.SplitN(value, "@", 2)
	if parts[0] == "" || parts[1] == "" || strings.HasPrefix(parts[1], ".") ||
		strings.HasSuffix(parts[1], ".") || !strings.Contains(parts[1], ".") {
		return "", scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "email value is invalid")
	}
	return value, nil
}

func scimNormalizeEmails(raw []SCIMEmail) ([]SCIMEmail, string, error) {
	if len(raw) > scimMaxEmailsPerUser {
		return nil, "", scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "too many email values")
	}
	out := make([]SCIMEmail, 0, len(raw))
	seen := map[string]bool{}
	primaryCount := 0
	primaryEmail := ""
	for _, item := range raw {
		value, err := scimNormalizeEmail(item.Value)
		if err != nil {
			return nil, "", err
		}
		if seen[value] {
			return nil, "", scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "duplicate email value")
		}
		seen[value] = true
		emailType, err := scimCleanString(item.Type, 64, false, "email.type")
		if err != nil {
			return nil, "", err
		}
		display, err := scimCleanString(item.Display, 512, false, "email.display")
		if err != nil {
			return nil, "", err
		}
		email := SCIMEmail{Value: value, Primary: item.Primary, Type: emailType, Display: display}
		if email.Primary {
			primaryCount++
			if primaryCount > 1 {
				return nil, "", scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "only one email may be primary")
			}
			primaryEmail = value
		}
		out = append(out, email)
	}
	if len(out) > 0 && primaryCount == 0 {
		out[0].Primary = true
		primaryEmail = out[0].Value
	}
	return out, primaryEmail, nil
}

func scimEncodeEmails(emails []SCIMEmail) (string, error) {
	if emails == nil {
		emails = []SCIMEmail{}
	}
	raw, err := json.Marshal(emails)
	if err != nil {
		return "", scimErrCause(SCIMCodeInternalError, 500, "", "scim email encoding failed", err)
	}
	return string(raw), nil
}

func scimDecodeEmails(raw string) []SCIMEmail {
	out := []SCIMEmail{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []SCIMEmail{}
	}
	return out
}

type scimNormalizedUser struct {
	ExternalID  string
	UserName    string
	DisplayName string
	GivenName   string
	FamilyName  string
	Emails      []SCIMEmail
	PrimaryMail string
	EmailsJSON  string
	Active      bool
}

func scimNormalizeUserFields(externalID, userName, displayName, givenName, familyName string, emails []SCIMEmail, active bool) (scimNormalizedUser, error) {
	var out scimNormalizedUser
	var err error
	if out.ExternalID, err = scimCleanString(externalID, 512, false, "externalId"); err != nil {
		return out, err
	}
	if out.UserName, err = scimCleanString(userName, 512, true, "userName"); err != nil {
		return out, err
	}
	if out.DisplayName, err = scimCleanString(displayName, 512, false, "displayName"); err != nil {
		return out, err
	}
	if out.GivenName, err = scimCleanString(givenName, 255, false, "name.givenName"); err != nil {
		return out, err
	}
	if out.FamilyName, err = scimCleanString(familyName, 255, false, "name.familyName"); err != nil {
		return out, err
	}
	normalizedEmails, primary, err := scimNormalizeEmails(emails)
	if err != nil {
		return out, err
	}
	out.Emails = normalizedEmails
	out.PrimaryMail = primary
	if out.PrimaryMail == "" && strings.Contains(out.UserName, "@") {
		email, err := scimNormalizeEmail(out.UserName)
		if err != nil {
			return out, err
		}
		out.PrimaryMail = email
	}
	if out.DisplayName == "" {
		if out.GivenName != "" || out.FamilyName != "" {
			out.DisplayName = strings.TrimSpace(out.GivenName + " " + out.FamilyName)
		} else {
			out.DisplayName = out.UserName
		}
	}
	out.EmailsJSON, err = scimEncodeEmails(out.Emails)
	if err != nil {
		return out, err
	}
	out.Active = active
	return out, nil
}

func scimSealOptional(secret, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return mfaSealValue(value, secret)
}

func scimSubjectKey(row *store.SCIMResourceRow) string {
	if strings.TrimSpace(row.ExternalID) != "" {
		return strings.TrimSpace(row.ExternalID)
	}
	if strings.TrimSpace(row.UserName) != "" {
		return strings.TrimSpace(row.UserName)
	}
	return row.ID
}

func scimUserFromRow(row *store.SCIMResourceRow) *SCIMUser {
	if row == nil {
		return nil
	}
	return &SCIMUser{
		ID: row.ID, ExternalID: row.ExternalID, UserName: row.UserName,
		DisplayName: row.DisplayName, GivenName: row.GivenName,
		FamilyName: row.FamilyName, Emails: scimDecodeEmails(row.EmailsJSON),
		Active: row.Active, Status: row.Status, Version: row.Version,
		CreatedAt: row.CreatedAt, LastModified: row.LastModified,
	}
}

func scimConflictError(field string) error {
	return scimErrf(SCIMCodeConflict, 409, "uniqueness", "%s already exists for this connection", field)
}

func (s *SCIMService) checkSCIMID(id string) error {
	if !federationUUIDLike(strings.TrimSpace(id)) {
		return scimErr(SCIMCodeNotFound, 404, "", "scim resource was not found")
	}
	return nil
}

func (s *SCIMService) conditionVersion(expected int64) error {
	if expected <= 0 {
		return scimErr(SCIMCodePreconditionFailed, 412, "", "If-Match precondition is required")
	}
	return nil
}

// --- user operations ---

// CreateUser provisions a new SCIM user into the canonical Auth model.
func (s *SCIMService) CreateUser(ctx context.Context, auth SCIMAuthContext, input SCIMUserCreateInput) (*SCIMUser, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.requireSecrets(); err != nil {
		return nil, err
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	user, err := scimNormalizeUserFields(input.ExternalID, input.UserName, input.DisplayName,
		input.GivenName, input.FamilyName, input.Emails, active)
	if err != nil {
		return nil, err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	var out *SCIMUser
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		conflict, err := s.repo.LookupSCIMConflict(ctx, tx, auth.ConnectionID, "user",
			user.ExternalID, user.UserName, "", "")
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim conflict lookup failed", err)
		}
		if conflict != "" {
			return scimConflictError(conflict)
		}
		id, err := newV7(now)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim user id generation failed", err)
		}
		federatedIdentityID, err := newV7(now)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim identity id generation failed", err)
		}
		appMembershipID, err := newV7(now)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim membership id generation failed", err)
		}
		tenantMembershipID, err := newV7(now)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim membership id generation failed", err)
		}
		displaySecret, err := scimSealOptional(s.cfg.TokenSecret, user.DisplayName)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim account sealing failed", err)
		}
		emailHash := ""
		emailSecret := ""
		identifierID := ""
		if user.PrimaryMail != "" {
			identifierID, err = newV7(now)
			if err != nil {
				return scimErrCause(SCIMCodeInternalError, 500, "", "scim identifier id generation failed", err)
			}
			emailHash = HashAccountIdentifier(s.cfg.TokenSecret, user.PrimaryMail)
			emailSecret, err = scimSealOptional(s.cfg.TokenSecret, user.PrimaryMail)
			if err != nil {
				return scimErrCause(SCIMCodeInternalError, 500, "", "scim identifier sealing failed", err)
			}
		}
		row := store.SCIMResourceRow{
			ID: id, TenantID: auth.TenantID, ConnectionID: auth.ConnectionID,
			ApplicationID: auth.ApplicationID, RealmID: auth.RealmID,
			ResourceType: "user", ExternalID: user.ExternalID, UserName: user.UserName,
			DisplayName: user.DisplayName, GivenName: user.GivenName, FamilyName: user.FamilyName,
			EmailsJSON: user.EmailsJSON, Active: user.Active,
			Status: "active", FederatedIdentityID: federatedIdentityID,
		}
		if !user.Active {
			row.Status = "deprovisioned"
		}
		subjectHash, err := HashFederationSubject(s.cfg.TokenSecret, auth.ConnectionID, scimSubjectKey(&row))
		if err != nil {
			return scimErrCause(SCIMCodeMisconfigured, 500, "", "scim subject hashing is not configured", err)
		}
		created, err := s.repo.CreateSCIMUser(ctx, tx, store.SCIMUserCreateRecord{
			Resource: row, AccountDisplayNameSecret: displaySecret,
			EmailHash: emailHash, EmailDisplaySecret: emailSecret,
			IdentifierID: identifierID, ProviderSubjectHash: subjectHash,
			ApplicationMembershipID: appMembershipID, TenantMembershipID: tenantMembershipID,
			ActorID: actorID, Now: now,
		})
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if !user.Active {
			if err := s.repo.ApplySCIMUserDeactivation(ctx, tx, store.SCIMUserDeactivationRecord{
				AccountID: id, ConnectionID: auth.ConnectionID, TenantID: auth.TenantID,
				ApplicationID: auth.ApplicationID, RealmID: auth.RealmID,
				FederatedIdentityID: federatedIdentityID, ActorID: actorID,
				RevokeSessions: auth.DeprovisionRevokeSessions, Reason: "scim_created_inactive", Now: now,
			}); err != nil {
				return mapSCIMStoreError(err)
			}
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.user.created", "create", "user",
			id, id, actorID, map[string]any{
				"active": user.Active, "has_external_id": user.ExternalID != "",
			}, now); err != nil {
			return err
		}
		if !user.Active {
			if err := s.recordAudit(ctx, tx, &auth, "scim.user.deprovisioned", "deprovision", "user",
				id, id, actorID, map[string]any{
					"active": false, "reason": "scim_created_inactive",
					"revoke_sessions": auth.DeprovisionRevokeSessions,
				}, now); err != nil {
				return err
			}
		}
		out = scimUserFromRow(created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetUser loads one SCIM user scoped to the authenticated connection.
func (s *SCIMService) GetUser(ctx context.Context, auth SCIMAuthContext, id string) (*SCIMUser, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.checkSCIMID(id); err != nil {
		return nil, err
	}
	row, err := s.repo.GetSCIMResource(ctx, s.st.Pool(), auth.ConnectionID, auth.TenantID, "user", id, false)
	if err != nil {
		return nil, mapSCIMStoreError(err)
	}
	return scimUserFromRow(row), nil
}

// ListUsers lists SCIM users with strict filter and bounded pagination.
func (s *SCIMService) ListUsers(ctx context.Context, auth SCIMAuthContext, filterRaw string, startIndex, count int) (*SCIMList[SCIMUser], error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	filter, offset, limit, err := s.listParams("user", filterRaw, startIndex, count)
	if err != nil {
		return nil, err
	}
	rows, total, err := s.repo.ListSCIMResources(ctx, s.st.Pool(), store.SCIMResourceListParams{
		ConnectionID: auth.ConnectionID, TenantID: auth.TenantID,
		ResourceType: "user", Filter: filter, Offset: offset, Limit: limit,
	})
	if err != nil {
		return nil, mapSCIMStoreError(err)
	}
	resources := make([]SCIMUser, 0, len(rows))
	for i := range rows {
		resources = append(resources, *scimUserFromRow(&rows[i]))
	}
	return &SCIMList[SCIMUser]{
		TotalResults: total, StartIndex: startIndexNormalized(startIndex),
		ItemsPerPage: len(resources), Resources: resources,
	}, nil
}

func startIndexNormalized(startIndex int) int {
	if startIndex < 1 {
		return 1
	}
	return startIndex
}

func (s *SCIMService) listParams(resourceType, filterRaw string, startIndex, count int) (*store.SCIMResourceFilter, int, int, error) {
	if startIndex <= 0 {
		startIndex = 1
	}
	if startIndex > scimMaxStartIndex {
		return nil, 0, 0, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "startIndex exceeds maximum bound")
	}
	if count < 0 {
		return nil, 0, 0, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "count must not be negative")
	}
	if count > s.maxPageSize {
		count = s.maxPageSize
	}
	var filter *store.SCIMResourceFilter
	if strings.TrimSpace(filterRaw) != "" {
		parsed, err := ParseSCIMFilter(filterRaw, resourceType, s.maxFilterLength)
		if err != nil {
			return nil, 0, 0, err
		}
		filter = scimStoreFilterFromParsed(parsed)
	}
	return filter, startIndex - 1, count, nil
}

func scimStoreFilterFromParsed(parsed SCIMFilter) *store.SCIMResourceFilter {
	if len(parsed.And) > 0 {
		out := &store.SCIMResourceFilter{}
		for i := range parsed.And {
			out.And = append(out.And, *scimStoreFilterFromParsed(parsed.And[i]))
		}
		return out
	}
	return &store.SCIMResourceFilter{Attribute: parsed.Attribute, Value: parsed.Value}
}

// ReplaceUser fully replaces one SCIM user with required If-Match version.
func (s *SCIMService) ReplaceUser(ctx context.Context, auth SCIMAuthContext, id string, expectedVersion int64, input SCIMUserReplaceInput) (*SCIMUser, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.requireSecrets(); err != nil {
		return nil, err
	}
	if err := s.checkSCIMID(id); err != nil {
		return nil, err
	}
	if err := s.conditionVersion(expectedVersion); err != nil {
		return nil, err
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	normalized, err := scimNormalizeUserFields(input.ExternalID, input.UserName, input.DisplayName,
		input.GivenName, input.FamilyName, input.Emails, active)
	if err != nil {
		return nil, err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	var out *SCIMUser
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.repo.GetSCIMResource(ctx, tx, auth.ConnectionID, auth.TenantID, "user", id, true)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if current.Version != expectedVersion {
			return scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
		}
		updated, deactivated, reactivated, err := s.updateUserRecordCtx(ctx, tx, auth, current, normalized, expectedVersion, now, actorID)
		if err != nil {
			return err
		}
		event, action := "scim.user.updated", "replace"
		if deactivated {
			event, action = "scim.user.deprovisioned", "deprovision"
		} else if reactivated {
			event, action = "scim.user.reactivated", "reactivate"
		}
		if err := s.recordAudit(ctx, tx, &auth, event, action, "user", id, id, actorID, map[string]any{
			"active": normalized.Active, "has_external_id": normalized.ExternalID != "",
		}, now); err != nil {
			return err
		}
		out = scimUserFromRow(updated)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SCIMService) updateUserRecordCtx(ctx context.Context, tx pgx.Tx, auth SCIMAuthContext, current *store.SCIMResourceRow,
	normalized scimNormalizedUser, expectedVersion int64, now time.Time, actorID string) (*store.SCIMResourceRow, bool, bool, error) {
	if current.Version != expectedVersion {
		return nil, false, false, scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
	}
	conflict, err := s.repo.LookupSCIMConflict(ctx, tx, auth.ConnectionID, "user",
		normalized.ExternalID, normalized.UserName, "", current.ID)
	if err != nil {
		return nil, false, false, scimErrCause(SCIMCodeInternalError, 500, "", "scim conflict lookup failed", err)
	}
	if conflict != "" {
		return nil, false, false, scimConflictError(conflict)
	}
	displaySecret, err := scimSealOptional(s.cfg.TokenSecret, normalized.DisplayName)
	if err != nil {
		return nil, false, false, scimErrCause(SCIMCodeInternalError, 500, "", "scim account sealing failed", err)
	}
	emailHash, emailSecret, identifierID := "", "", ""
	if normalized.PrimaryMail != "" {
		identifierID, err = newV7(now)
		if err != nil {
			return nil, false, false, scimErrCause(SCIMCodeInternalError, 500, "", "scim identifier id generation failed", err)
		}
		emailHash = HashAccountIdentifier(s.cfg.TokenSecret, normalized.PrimaryMail)
		emailSecret, err = scimSealOptional(s.cfg.TokenSecret, normalized.PrimaryMail)
		if err != nil {
			return nil, false, false, scimErrCause(SCIMCodeInternalError, 500, "", "scim identifier sealing failed", err)
		}
	}
	next := *current
	next.ExternalID = normalized.ExternalID
	next.UserName = normalized.UserName
	next.DisplayName = normalized.DisplayName
	next.GivenName = normalized.GivenName
	next.FamilyName = normalized.FamilyName
	next.EmailsJSON = normalized.EmailsJSON
	next.Active = normalized.Active
	next.Status = "active"
	if !normalized.Active {
		next.Status = "deprovisioned"
	}
	subjectHash, err := HashFederationSubject(s.cfg.TokenSecret, auth.ConnectionID, scimSubjectKey(&next))
	if err != nil {
		return nil, false, false, scimErrCause(SCIMCodeMisconfigured, 500, "", "scim subject hashing is not configured", err)
	}
	updated, err := s.repo.UpdateSCIMUser(ctx, tx, store.SCIMUserUpdateRecord{
		Resource: next, AccountDisplayNameSecret: displaySecret,
		EmailHash: emailHash, EmailDisplaySecret: emailSecret, EmailClear: normalized.PrimaryMail == "", IdentifierID: identifierID,
		ProviderSubjectHash: subjectHash, ActorID: actorID,
		ExpectedVersion: expectedVersion, Now: now,
	})
	if err != nil {
		return nil, false, false, mapSCIMStoreError(err)
	}
	deactivated := current.Active && !normalized.Active
	reactivated := !current.Active && normalized.Active
	if deactivated {
		if err := s.repo.ApplySCIMUserDeactivation(ctx, tx, store.SCIMUserDeactivationRecord{
			AccountID: current.ID, ConnectionID: auth.ConnectionID, TenantID: auth.TenantID,
			ApplicationID: auth.ApplicationID, RealmID: auth.RealmID,
			FederatedIdentityID: current.FederatedIdentityID, ActorID: actorID,
			RevokeSessions: auth.DeprovisionRevokeSessions, Reason: "scim_deprovisioned", Now: now,
		}); err != nil {
			return nil, false, false, mapSCIMStoreError(err)
		}
	}
	if reactivated {
		if err := s.repo.ApplySCIMUserReactivation(ctx, tx, store.SCIMUserReactivationRecord{
			AccountID: current.ID, ConnectionID: auth.ConnectionID, TenantID: auth.TenantID,
			ApplicationID: auth.ApplicationID, RealmID: auth.RealmID,
			FederatedIdentityID: current.FederatedIdentityID, ActorID: actorID, Now: now,
		}); err != nil {
			return nil, false, false, mapSCIMStoreError(err)
		}
	}
	return updated, deactivated, reactivated, nil
}

// PatchUser applies resolved typed patch operations with If-Match version.
func (s *SCIMService) PatchUser(ctx context.Context, auth SCIMAuthContext, id string, expectedVersion int64, patch SCIMUserPatch) (*SCIMUser, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.requireSecrets(); err != nil {
		return nil, err
	}
	if err := s.checkSCIMID(id); err != nil {
		return nil, err
	}
	if err := s.conditionVersion(expectedVersion); err != nil {
		return nil, err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	var out *SCIMUser
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.repo.GetSCIMResource(ctx, tx, auth.ConnectionID, auth.TenantID, "user", id, true)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if current.Version != expectedVersion {
			return scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
		}
		if (patch.SetExternalID != nil && patch.ClearExternalID) ||
			(patch.SetDisplayName != nil && patch.ClearDisplayName) ||
			(patch.SetGivenName != nil && patch.ClearGivenName) ||
			(patch.SetFamilyName != nil && patch.ClearFamilyName) ||
			(patch.ClearEmails && patch.ReplaceEmails && patch.SetEmails == nil) {
			return scimErr(SCIMCodeInvalidRequest, 400, "invalidSyntax", "conflicting patch operations")
		}
		externalID, userName := current.ExternalID, current.UserName
		displayName, givenName, familyName := current.DisplayName, current.GivenName, current.FamilyName
		emails := scimDecodeEmails(current.EmailsJSON)
		active := current.Active
		if patch.SetExternalID != nil {
			externalID = *patch.SetExternalID
		}
		if patch.ClearExternalID {
			externalID = ""
		}
		if patch.SetUserName != nil {
			userName = *patch.SetUserName
		}
		if patch.SetDisplayName != nil {
			displayName = *patch.SetDisplayName
		}
		if patch.ClearDisplayName {
			displayName = ""
		}
		if patch.SetGivenName != nil {
			givenName = *patch.SetGivenName
		}
		if patch.ClearGivenName {
			givenName = ""
		}
		if patch.SetFamilyName != nil {
			familyName = *patch.SetFamilyName
		}
		if patch.ClearFamilyName {
			familyName = ""
		}
		if patch.ClearEmails {
			emails = []SCIMEmail{}
		}
		if patch.ReplaceEmails {
			emails = append([]SCIMEmail(nil), patch.SetEmails...)
		}
		if patch.SetActive != nil {
			active = *patch.SetActive
		}
		normalized, err := scimNormalizeUserFields(externalID, userName, displayName, givenName, familyName, emails, active)
		if err != nil {
			return err
		}
		updated, deactivated, reactivated, err := s.updateUserRecordCtx(ctx, tx, auth, current, normalized, expectedVersion, now, actorID)
		if err != nil {
			return err
		}
		event, action := "scim.user.updated", "patch"
		if deactivated {
			event, action = "scim.user.deprovisioned", "deprovision"
		} else if reactivated {
			event, action = "scim.user.reactivated", "reactivate"
		}
		if err := s.recordAudit(ctx, tx, &auth, event, action, "user", id, id, actorID, map[string]any{
			"active": normalized.Active, "has_external_id": normalized.ExternalID != "",
		}, now); err != nil {
			return err
		}
		out = scimUserFromRow(updated)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteUser deprovisions and soft-deletes one SCIM user. Canonical accounts
// and append-only evidence are preserved.
func (s *SCIMService) DeleteUser(ctx context.Context, auth SCIMAuthContext, id string, expectedVersion int64) error {
	if err := s.requireAuth(auth); err != nil {
		return err
	}
	if err := s.checkSCIMID(id); err != nil {
		return err
	}
	if err := s.conditionVersion(expectedVersion); err != nil {
		return err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	return s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.repo.GetSCIMResource(ctx, tx, auth.ConnectionID, auth.TenantID, "user", id, true)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if current.Version != expectedVersion {
			return scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
		}
		if err := s.repo.ApplySCIMUserDeactivation(ctx, tx, store.SCIMUserDeactivationRecord{
			AccountID: id, ConnectionID: auth.ConnectionID, TenantID: auth.TenantID,
			ApplicationID: auth.ApplicationID, RealmID: auth.RealmID,
			FederatedIdentityID: current.FederatedIdentityID, ActorID: actorID,
			RevokeSessions: auth.DeprovisionRevokeSessions, Reason: "scim_deleted", Now: now,
		}); err != nil {
			return mapSCIMStoreError(err)
		}
		if _, err := s.repo.MarkSCIMResourceDeleted(ctx, tx, auth.ConnectionID, auth.TenantID,
			"user", id, expectedVersion, now); err != nil {
			return mapSCIMStoreError(err)
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.user.deprovisioned", "deprovision", "user",
			id, id, actorID, map[string]any{
				"active": false, "reason": "scim_deleted",
				"revoke_sessions": auth.DeprovisionRevokeSessions,
			}, now); err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.user.deleted", "delete", "user",
			id, id, actorID, map[string]any{"active": false, "revoke_sessions": auth.DeprovisionRevokeSessions}, now); err != nil {
			return err
		}
		return nil
	})
}

// --- group operations ---

type scimValidatedMember struct {
	ID          string
	UserName    string
	DisplayName string
}

func (s *SCIMService) validateGroupMembers(ctx context.Context, q store.Querier, auth SCIMAuthContext, members []SCIMMemberRef) ([]scimValidatedMember, error) {
	if len(members) > scimMaxMembersPerGroup {
		return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "too many group members")
	}
	out := make([]scimValidatedMember, 0, len(members))
	seen := map[string]bool{}
	for _, member := range members {
		memberID, err := scimCleanString(member.Value, 64, true, "members.value")
		if err != nil {
			return nil, err
		}
		if !federationUUIDLike(memberID) {
			return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group member value must be a user id")
		}
		if seen[memberID] {
			continue
		}
		seen[memberID] = true
		row, err := s.repo.GetSCIMResource(ctx, q, auth.ConnectionID, auth.TenantID, "user", memberID, false)
		if err != nil {
			if errors.Is(err, store.ErrSCIMResourceNotFound) {
				return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group member does not exist in this connection")
			}
			return nil, mapSCIMStoreError(err)
		}
		if !row.Active || row.Status != "active" {
			return nil, scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group member is not active")
		}
		out = append(out, scimValidatedMember{ID: row.ID, UserName: row.UserName, DisplayName: row.DisplayName})
	}
	return out, nil
}

func (s *SCIMService) groupMembers(ctx context.Context, q store.Querier, auth SCIMAuthContext, groupID string) ([]SCIMMemberRef, error) {
	rows, err := s.repo.ListSCIMGroupMembers(ctx, q, auth.TenantID, auth.ConnectionID, groupID)
	if err != nil {
		return nil, mapSCIMStoreError(err)
	}
	out := make([]SCIMMemberRef, 0, len(rows))
	for _, row := range rows {
		display := row.DisplayName
		if strings.TrimSpace(display) == "" {
			display = row.UserName
		}
		out = append(out, SCIMMemberRef{Value: row.ID, Display: display})
	}
	return out, nil
}

func (s *SCIMService) scimGroupFromRow(ctx context.Context, q store.Querier, auth SCIMAuthContext, row *store.SCIMResourceRow) (*SCIMGroup, error) {
	if row == nil {
		return nil, nil
	}
	members, err := s.groupMembers(ctx, q, auth, row.ID)
	if err != nil {
		return nil, err
	}
	return &SCIMGroup{
		ID: row.ID, ExternalID: row.ExternalID, DisplayName: row.DisplayName,
		Members: members, Status: row.Status, Version: row.Version,
		CreatedAt: row.CreatedAt, LastModified: row.LastModified,
	}, nil
}

func (s *SCIMService) syncGroupMembers(ctx context.Context, tx pgx.Tx, auth SCIMAuthContext, groupID string, desired []scimValidatedMember, now time.Time, actorID string) error {
	existingRows, err := s.repo.ListSCIMGroupMembers(ctx, tx, auth.TenantID, auth.ConnectionID, groupID)
	if err != nil {
		return mapSCIMStoreError(err)
	}
	existing := map[string]bool{}
	for _, row := range existingRows {
		existing[row.ID] = true
	}
	desiredMap := map[string]bool{}
	for _, member := range desired {
		desiredMap[member.ID] = true
		if existing[member.ID] {
			continue
		}
		membershipID, err := newV7(now)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim group membership id generation failed", err)
		}
		if err := s.repo.AddSCIMGroupMember(ctx, tx, store.SCIMGroupMemberAddRecord{
			ID: membershipID, TenantID: auth.TenantID, GroupID: groupID,
			AccountID: member.ID, ActorID: actorID, Now: now,
		}); err != nil {
			return mapSCIMStoreError(err)
		}
	}
	for _, row := range existingRows {
		if desiredMap[row.ID] {
			continue
		}
		if err := s.repo.RemoveSCIMGroupMember(ctx, tx, auth.TenantID, groupID, row.ID, actorID, now); err != nil {
			return mapSCIMStoreError(err)
		}
	}
	return nil
}

// CreateGroup provisions a SCIM group projection into auth.groups.
func (s *SCIMService) CreateGroup(ctx context.Context, auth SCIMAuthContext, input SCIMGroupCreateInput) (*SCIMGroup, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	externalID, err := scimCleanString(input.ExternalID, 512, false, "externalId")
	if err != nil {
		return nil, err
	}
	displayName, err := scimCleanString(input.DisplayName, 160, true, "displayName")
	if err != nil {
		return nil, err
	}
	if err := checkSCIMGroupPrivilegePolicy(auth, externalID, displayName); err != nil {
		return nil, err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	var out *SCIMGroup
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		members, err := s.validateGroupMembers(ctx, tx, auth, input.Members)
		if err != nil {
			return err
		}
		conflict, err := s.repo.LookupSCIMConflict(ctx, tx, auth.ConnectionID, "group",
			externalID, "", displayName, "")
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim conflict lookup failed", err)
		}
		if conflict != "" {
			return scimConflictError(conflict)
		}
		groupID, err := newV7(now)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim group id generation failed", err)
		}
		row := store.SCIMResourceRow{
			ID: groupID, TenantID: auth.TenantID, ConnectionID: auth.ConnectionID,
			ApplicationID: auth.ApplicationID, RealmID: auth.RealmID,
			ResourceType: "group", ExternalID: externalID, DisplayName: displayName,
			Active: true, Status: "active",
		}
		created, err := s.repo.CreateSCIMGroup(ctx, tx, store.SCIMGroupCreateRecord{
			Resource: row, Description: externalID, ActorID: actorID, Now: now,
		})
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if err := s.syncGroupMembers(ctx, tx, auth, groupID, members, now, actorID); err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.group.created", "create", "group",
			groupID, "", actorID, map[string]any{
				"member_count": len(members), "has_external_id": externalID != "",
			}, now); err != nil {
			return err
		}
		out, err = s.scimGroupFromRow(ctx, tx, auth, created)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetGroup loads one SCIM group with projected members.
func (s *SCIMService) GetGroup(ctx context.Context, auth SCIMAuthContext, id string) (*SCIMGroup, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.checkSCIMID(id); err != nil {
		return nil, err
	}
	row, err := s.repo.GetSCIMResource(ctx, s.st.Pool(), auth.ConnectionID, auth.TenantID, "group", id, false)
	if err != nil {
		return nil, mapSCIMStoreError(err)
	}
	return s.scimGroupFromRow(ctx, s.st.Pool(), auth, row)
}

// ListGroups lists SCIM groups with strict filter and bounded pagination.
func (s *SCIMService) ListGroups(ctx context.Context, auth SCIMAuthContext, filterRaw string, startIndex, count int) (*SCIMList[SCIMGroup], error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	filter, offset, limit, err := s.listParams("group", filterRaw, startIndex, count)
	if err != nil {
		return nil, err
	}
	rows, total, err := s.repo.ListSCIMResources(ctx, s.st.Pool(), store.SCIMResourceListParams{
		ConnectionID: auth.ConnectionID, TenantID: auth.TenantID,
		ResourceType: "group", Filter: filter, Offset: offset, Limit: limit,
	})
	if err != nil {
		return nil, mapSCIMStoreError(err)
	}
	resources := make([]SCIMGroup, 0, len(rows))
	for i := range rows {
		group, err := s.scimGroupFromRow(ctx, s.st.Pool(), auth, &rows[i])
		if err != nil {
			return nil, err
		}
		resources = append(resources, *group)
	}
	return &SCIMList[SCIMGroup]{
		TotalResults: total, StartIndex: startIndexNormalized(startIndex),
		ItemsPerPage: len(resources), Resources: resources,
	}, nil
}

// ReplaceGroup replaces group attributes and members with If-Match version.
func (s *SCIMService) ReplaceGroup(ctx context.Context, auth SCIMAuthContext, id string, expectedVersion int64, input SCIMGroupReplaceInput) (*SCIMGroup, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.checkSCIMID(id); err != nil {
		return nil, err
	}
	if err := s.conditionVersion(expectedVersion); err != nil {
		return nil, err
	}
	externalID, err := scimCleanString(input.ExternalID, 512, false, "externalId")
	if err != nil {
		return nil, err
	}
	displayName, err := scimCleanString(input.DisplayName, 160, true, "displayName")
	if err != nil {
		return nil, err
	}
	if err := checkSCIMGroupPrivilegePolicy(auth, externalID, displayName); err != nil {
		return nil, err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	var out *SCIMGroup
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.repo.GetSCIMResource(ctx, tx, auth.ConnectionID, auth.TenantID, "group", id, true)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if current.Version != expectedVersion {
			return scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
		}
		members, err := s.validateGroupMembers(ctx, tx, auth, input.Members)
		if err != nil {
			return err
		}
		conflict, err := s.repo.LookupSCIMConflict(ctx, tx, auth.ConnectionID, "group",
			externalID, "", displayName, id)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim conflict lookup failed", err)
		}
		if conflict != "" {
			return scimConflictError(conflict)
		}
		next := *current
		next.ExternalID = externalID
		next.DisplayName = displayName
		updated, err := s.repo.UpdateSCIMGroup(ctx, tx, store.SCIMGroupUpdateRecord{
			Resource: next, Description: externalID, ActorID: actorID,
			ExpectedVersion: expectedVersion, Now: now,
		})
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if err := s.syncGroupMembers(ctx, tx, auth, id, members, now, actorID); err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.group.updated", "replace", "group",
			id, "", actorID, map[string]any{
				"member_count": len(members), "has_external_id": externalID != "",
			}, now); err != nil {
			return err
		}
		out, err = s.scimGroupFromRow(ctx, tx, auth, updated)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// PatchGroup applies resolved typed patch operations with If-Match version.
func (s *SCIMService) PatchGroup(ctx context.Context, auth SCIMAuthContext, id string, expectedVersion int64, patch SCIMGroupPatch) (*SCIMGroup, error) {
	if err := s.requireAuth(auth); err != nil {
		return nil, err
	}
	if err := s.checkSCIMID(id); err != nil {
		return nil, err
	}
	if err := s.conditionVersion(expectedVersion); err != nil {
		return nil, err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	var out *SCIMGroup
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.repo.GetSCIMResource(ctx, tx, auth.ConnectionID, auth.TenantID, "group", id, true)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if current.Version != expectedVersion {
			return scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
		}
		if patch.SetExternalID != nil && patch.ClearExternalID {
			return scimErr(SCIMCodeInvalidRequest, 400, "invalidSyntax", "conflicting patch operations")
		}
		externalID, displayName := current.ExternalID, current.DisplayName
		if patch.SetExternalID != nil {
			externalID = *patch.SetExternalID
		}
		if patch.ClearExternalID {
			externalID = ""
		}
		if patch.SetDisplayName != nil {
			displayName = *patch.SetDisplayName
		}
		externalID, err = scimCleanString(externalID, 512, false, "externalId")
		if err != nil {
			return err
		}
		displayName, err = scimCleanString(displayName, 160, true, "displayName")
		if err != nil {
			return err
		}
		if err := checkSCIMGroupPrivilegePolicy(auth, externalID, displayName); err != nil {
			return err
		}
		// Resolve final desired member id set from existing rows + operations.
		existingMembers, err := s.groupMembers(ctx, tx, auth, id)
		if err != nil {
			return err
		}
		desiredRefs := append([]SCIMMemberRef(nil), existingMembers...)
		if patch.ReplaceMembers != nil {
			desiredRefs = append([]SCIMMemberRef(nil), (*patch.ReplaceMembers)...)
		}
		if len(patch.RemoveMembers) > 0 {
			removeSet := map[string]bool{}
			for _, raw := range patch.RemoveMembers {
				removeID, err := scimCleanString(raw, 64, true, "members.value")
				if err != nil {
					return err
				}
				if !federationUUIDLike(removeID) {
					return scimErr(SCIMCodeInvalidValue, 400, "invalidValue", "group member value must be a user id")
				}
				removeSet[removeID] = true
			}
			kept := desiredRefs[:0]
			for _, ref := range desiredRefs {
				if removeSet[ref.Value] {
					continue
				}
				kept = append(kept, ref)
			}
			desiredRefs = kept
		}
		desiredRefs = append(desiredRefs, patch.AddMembers...)
		members, err := s.validateGroupMembers(ctx, tx, auth, desiredRefs)
		if err != nil {
			return err
		}
		conflict, err := s.repo.LookupSCIMConflict(ctx, tx, auth.ConnectionID, "group",
			externalID, "", displayName, id)
		if err != nil {
			return scimErrCause(SCIMCodeInternalError, 500, "", "scim conflict lookup failed", err)
		}
		if conflict != "" {
			return scimConflictError(conflict)
		}
		next := *current
		next.ExternalID = externalID
		next.DisplayName = displayName
		updated, err := s.repo.UpdateSCIMGroup(ctx, tx, store.SCIMGroupUpdateRecord{
			Resource: next, Description: externalID, ActorID: actorID,
			ExpectedVersion: expectedVersion, Now: now,
		})
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if err := s.syncGroupMembers(ctx, tx, auth, id, members, now, actorID); err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.group.updated", "patch", "group",
			id, "", actorID, map[string]any{
				"member_count": len(members), "has_external_id": externalID != "",
			}, now); err != nil {
			return err
		}
		out, err = s.scimGroupFromRow(ctx, tx, auth, updated)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteGroup soft-deletes the group projection and revokes memberships.
func (s *SCIMService) DeleteGroup(ctx context.Context, auth SCIMAuthContext, id string, expectedVersion int64) error {
	if err := s.requireAuth(auth); err != nil {
		return err
	}
	if err := s.checkSCIMID(id); err != nil {
		return err
	}
	if err := s.conditionVersion(expectedVersion); err != nil {
		return err
	}
	now := s.nowUTC()
	actorID := scimActorID(auth)
	return s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.repo.GetSCIMResource(ctx, tx, auth.ConnectionID, auth.TenantID, "group", id, true)
		if err != nil {
			return mapSCIMStoreError(err)
		}
		if current.Version != expectedVersion {
			return scimErr(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match")
		}
		if err := s.repo.DeleteSCIMGroup(ctx, tx, auth.ConnectionID, auth.TenantID, id, actorID, expectedVersion, now); err != nil {
			return mapSCIMStoreError(err)
		}
		if err := s.recordAudit(ctx, tx, &auth, "scim.group.deleted", "delete", "group",
			id, "", actorID, map[string]any{"membership_revoked": true}, now); err != nil {
			return err
		}
		return nil
	})
}
