package store

// Wave-3c hosted-login multi-context routing store: exact-match domain
// and app-identity resolution, tenant/client binding checks, account
// membership lookups, and support-delegation grant/session reads.
//
// Conventions (same as lookup.go): queries live here, never in
// ceremony code. Resolution inputs (host, client id) are routing
// hints only; every authority-bearing value (application, realm,
// tenant, membership, partner, grant) comes from the database row
// validated against the request host or the authenticated subject.
// Tenant IDs are never accepted from request payloads.

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// HostedLoginDomainBinding is one active host/domain match plus the
// application, realm, tenant, partner, and surface-client facts that
// the host is bound to. Ambiguity is detected by the caller: the store
// returns every exact match rather than picking one.
type HostedLoginDomainBinding struct {
	Source          string
	Host            string
	Hostname        string
	SurfaceKey      string
	DomainType      string
	SiteKey         string
	IsPrimary       bool
	ApplicationID   string
	RealmID         string
	AppSlug         string
	WorkspaceMode   string
	DefaultTenantID string
	TenantID        string
	TenantSlug      string
	PartnerID       string
	PartnerSlug     string
	PartnerStatus   string
	PartnerName     string
	ClientID        string
}

// HostedLoginSupportGrant is the support-delegation grant row needed
// to authorize a delegated hosted-login context. Permissions are
// parsed from the stored JSON array (exact strings, no wildcards).
type HostedLoginSupportGrant struct {
	ID            string
	TenantID      string
	PartnerID     string
	PartnerSlug   string
	PartnerStatus string
	ApprovedBy    string
	Status        string
	ExpiresAt     time.Time
	RevokedAt     *time.Time
	Permissions   []string
}

// HostedLoginAppIdentityDomainBindings returns active Site/app
// identity domain rows matching host exactly (case-insensitive, no
// wildcard or suffix matching).
func (s *Store) HostedLoginAppIdentityDomainBindings(ctx context.Context, q Querier, host string) ([]HostedLoginDomainBinding, error) {
	rows, err := q.Query(ctx, `SELECT d.hostname, d.surface_key,
		d.application_id::text AS application_id, app.realm_id::text AS realm_id,
		app.slug, app.workspace_mode,
		COALESCE(app.default_tenant_id::text, '') AS default_tenant_id,
		COALESCE(t.id::text, '') AS tenant_id, COALESCE(t.slug, '') AS tenant_slug,
		COALESCE(app.partner_id::text, '') AS partner_id, COALESCE(p.slug, '') AS partner_slug,
		COALESCE(p.status, '') AS partner_status, COALESCE(p.name, '') AS partner_name,
		CASE d.surface_key
			WHEN 'admin_web' THEN COALESCE(ai.admin_web_client_id::text, '')
			WHEN 'api' THEN COALESCE(ai.api_client_id::text, '')
			ELSE COALESCE(ai.customer_web_client_id::text, '')
		END AS client_id
		FROM auth.app_identity_domains d
		JOIN auth.app_identities ai ON ai.id = d.app_identity_id
			AND ai.application_id = d.application_id AND ai.status = 'ready'
		JOIN auth.applications app ON app.id = d.application_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		LEFT JOIN auth.tenants t ON t.id = app.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		LEFT JOIN auth.partners p ON p.id = app.partner_id
		WHERE lower(d.hostname) = $1 AND d.status = 'active'`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HostedLoginDomainBinding, 0, 2)
	for rows.Next() {
		var b HostedLoginDomainBinding
		if err := rows.Scan(
			&b.Hostname, &b.SurfaceKey,
			&b.ApplicationID, &b.RealmID, &b.AppSlug, &b.WorkspaceMode,
			&b.DefaultTenantID, &b.TenantID, &b.TenantSlug,
			&b.PartnerID, &b.PartnerSlug, &b.PartnerStatus, &b.PartnerName,
			&b.ClientID,
		); err != nil {
			return nil, err
		}
		b.Source = "app_identity_domain"
		b.Host = host
		out = append(out, b)
	}
	return out, rows.Err()
}

// HostedLoginTenantDomainBindings returns active tenant_domains rows
// matching host exactly. Legacy tenant routing uses tenant_ref_id for
// the tenant link and derives the login client from the application's
// ready customer_web identity (falling back to the first enabled
// client).
func (s *Store) HostedLoginTenantDomainBindings(ctx context.Context, q Querier, host string) ([]HostedLoginDomainBinding, error) {
	rows, err := q.Query(ctx, `SELECT td.host, td.domain_type, COALESCE(td.site_key, ''),
		td.is_primary,
		t.id::text AS tenant_id, t.slug,
		COALESCE(t.partner_id::text, '') AS partner_id, COALESCE(p.slug, '') AS partner_slug,
		COALESCE(p.status, '') AS partner_status, COALESCE(p.name, '') AS partner_name,
		app.id::text AS application_id, app.realm_id::text AS realm_id,
		app.slug, app.workspace_mode,
		COALESCE(app.default_tenant_id::text, '') AS default_tenant_id,
		COALESCE(
			(SELECT ai.customer_web_client_id::text FROM auth.app_identities ai
			 WHERE ai.application_id = app.id AND ai.status = 'ready'
			 ORDER BY ai.updated_at DESC, ai.id LIMIT 1),
			(SELECT c.id::text FROM auth.clients c
			 WHERE c.application_id = app.id AND c.disabled = false
			 ORDER BY c.created_at ASC, c.id ASC LIMIT 1),
			''
		) AS client_id
		FROM auth.tenant_domains td
		JOIN auth.tenants t ON t.id = td.tenant_ref_id
			AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.applications app ON app.id = t.app_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		LEFT JOIN auth.partners p ON p.id = t.partner_id
		WHERE lower(td.host) = $1 AND td.status = 'active'`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HostedLoginDomainBinding, 0, 2)
	for rows.Next() {
		var b HostedLoginDomainBinding
		if err := rows.Scan(
			&b.Hostname, &b.DomainType, &b.SiteKey, &b.IsPrimary,
			&b.TenantID, &b.TenantSlug,
			&b.PartnerID, &b.PartnerSlug, &b.PartnerStatus, &b.PartnerName,
			&b.ApplicationID, &b.RealmID, &b.AppSlug, &b.WorkspaceMode,
			&b.DefaultTenantID, &b.ClientID,
		); err != nil {
			return nil, err
		}
		b.Source = "tenant_domain"
		b.Host = host
		out = append(out, b)
	}
	return out, rows.Err()
}

// hostedLoginCallbackHost returns the canonical callback hostname only
// for the exact HTTPS callback paths supported by the browser BFF
// contract. User-info, fragments, alternate schemes, ports, and
// arbitrary paths are rejected.
func hostedLoginCallbackHost(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.User != nil ||
		parsed.Hostname() == "" || parsed.Port() != "" || parsed.Fragment != "" {
		return ""
	}
	if parsed.Path != "/oauth/callback" && parsed.Path != "/auth/callback" {
		return ""
	}
	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" || strings.ContainsAny(host, "/:@?#\\") {
		return ""
	}
	return host
}

// HostedLoginRedirectHostAppBindings resolves legacy callback-host
// routing: an active application whose enabled client registers an
// exact HTTPS oauth/auth callback on host. This is a routing fallback
// only; no authority is derived from the redirect URI itself.
func (s *Store) HostedLoginRedirectHostAppBindings(ctx context.Context, q Querier, host string) ([]HostedLoginDomainBinding, error) {
	rows, err := q.Query(ctx, `SELECT a.id::text AS application_id, a.realm_id::text AS realm_id,
		a.slug, a.workspace_mode,
		COALESCE(a.default_tenant_id::text, '') AS default_tenant_id,
		COALESCE(t.id::text, '') AS tenant_id, COALESCE(t.slug, '') AS tenant_slug,
		COALESCE(a.partner_id::text, '') AS partner_id, COALESCE(p.slug, '') AS partner_slug,
		COALESCE(p.status, '') AS partner_status, COALESCE(p.name, '') AS partner_name,
		COALESCE(c.redirect_uris, '') AS redirect_uris
		FROM auth.applications a
		JOIN auth.identity_realms ir ON ir.id = a.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		JOIN auth.clients c ON c.application_id = a.id AND c.disabled = false
		LEFT JOIN auth.tenants t ON t.id = a.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		LEFT JOIN auth.partners p ON p.id = a.partner_id
		WHERE a.status = 'active' AND a.deleted_at IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HostedLoginDomainBinding, 0, 2)
	seen := map[string]bool{}
	for rows.Next() {
		var b HostedLoginDomainBinding
		var redirectURIs string
		if err := rows.Scan(
			&b.ApplicationID, &b.RealmID, &b.AppSlug, &b.WorkspaceMode,
			&b.DefaultTenantID, &b.TenantID, &b.TenantSlug,
			&b.PartnerID, &b.PartnerSlug, &b.PartnerStatus, &b.PartnerName,
			&redirectURIs,
		); err != nil {
			return nil, err
		}
		matched := false
		for _, raw := range strings.Split(redirectURIs, ",") {
			if hostedLoginCallbackHost(raw) == host {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		key := b.ApplicationID + "|" + b.TenantID
		if seen[key] {
			continue
		}
		seen[key] = true
		b.Source = "redirect_uri"
		b.Host = host
		b.Hostname = host
		out = append(out, b)
	}
	return out, rows.Err()
}

// HostedLoginPartnerEntryBindings implements legacy partner entry host
// routing: app.<base> maps to the customer_web base domain row and
// admin.<base> maps to the admin_web base domain row, scoped to an
// active partner application.
func (s *Store) HostedLoginPartnerEntryBindings(ctx context.Context, q Querier, host string) ([]HostedLoginDomainBinding, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	var surfaceKey, base string
	switch {
	case strings.HasPrefix(host, "app.") && len(host) > len("app."):
		surfaceKey, base = "customer_web", strings.TrimPrefix(host, "app.")
	case strings.HasPrefix(host, "admin.") && len(host) > len("admin."):
		surfaceKey, base = "admin_web", strings.TrimPrefix(host, "admin.")
	default:
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT d.hostname, d.surface_key,
		d.application_id::text AS application_id, app.realm_id::text AS realm_id,
		app.slug, app.workspace_mode,
		COALESCE(app.default_tenant_id::text, '') AS default_tenant_id,
		COALESCE(t.id::text, '') AS tenant_id, COALESCE(t.slug, '') AS tenant_slug,
		p.id::text AS partner_id, p.slug AS partner_slug, p.status AS partner_status, p.name AS partner_name,
		CASE d.surface_key
			WHEN 'admin_web' THEN COALESCE(ai.admin_web_client_id::text, '')
			ELSE COALESCE(ai.customer_web_client_id::text, '')
		END AS client_id
		FROM auth.app_identity_domains d
		JOIN auth.app_identities ai ON ai.id = d.app_identity_id
			AND ai.application_id = d.application_id AND ai.status = 'ready'
		JOIN auth.applications app ON app.id = d.application_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		JOIN auth.partners p ON p.id = app.partner_id AND p.status = 'active'
		LEFT JOIN auth.tenants t ON t.id = app.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		WHERE d.surface_key = $1 AND d.status = 'active' AND lower(d.hostname) = $2`,
		surfaceKey, base)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HostedLoginDomainBinding, 0, 2)
	for rows.Next() {
		var b HostedLoginDomainBinding
		if err := rows.Scan(
			&b.Hostname, &b.SurfaceKey,
			&b.ApplicationID, &b.RealmID, &b.AppSlug, &b.WorkspaceMode,
			&b.DefaultTenantID, &b.TenantID, &b.TenantSlug,
			&b.PartnerID, &b.PartnerSlug, &b.PartnerStatus, &b.PartnerName,
			&b.ClientID,
		); err != nil {
			return nil, err
		}
		b.Source = "partner_entry"
		b.Host = host
		out = append(out, b)
	}
	return out, rows.Err()
}

// HostedLoginDefaultClientID returns the application's default login
// client: the ready customer_web client when present, otherwise the
// first enabled client. Empty when the application has no usable
// client (callers fail closed).
func (s *Store) HostedLoginDefaultClientID(ctx context.Context, q Querier, applicationID string) (string, error) {
	var clientID string
	err := q.QueryRow(ctx, `SELECT COALESCE(
		(SELECT ai.customer_web_client_id::text FROM auth.app_identities ai
		 WHERE ai.application_id = $1::uuid AND ai.status = 'ready'
		 ORDER BY ai.updated_at DESC, ai.id LIMIT 1),
		(SELECT c.id::text FROM auth.clients c
		 WHERE c.application_id = $1::uuid AND c.disabled = false
		 ORDER BY c.created_at ASC, c.id ASC LIMIT 1),
		'')`, applicationID).Scan(&clientID)
	return strings.TrimSpace(clientID), err
}

// HostedLoginValidateClient reports whether clientID is an enabled
// client owned by applicationID. Text comparison keeps malformed
// client selectors fail-closed as "invalid client", never a SQL error.
func (s *Store) HostedLoginValidateClient(ctx context.Context, q Querier, applicationID, clientID string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.clients c
		WHERE c.application_id = $1::uuid AND c.id::text = $2 AND c.disabled = false
	)`, applicationID, clientID).Scan(&ok)
	return ok, err
}

// HostedLoginApplicationMembershipID resolves the active application
// membership for an account. Application context requires membership.
func (s *Store) HostedLoginApplicationMembershipID(ctx context.Context, q Querier, applicationID, accountID string, now time.Time) (string, bool, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT am.id::text FROM auth.application_memberships am
		WHERE am.application_id = $1::uuid AND am.account_id = $2::uuid
		AND am.status = 'active' AND am.deleted_at IS NULL AND am.revoked_at IS NULL
		AND (am.expires_at IS NULL OR am.expires_at > $3)
		ORDER BY am.created_at ASC, am.id ASC LIMIT 1`, applicationID, accountID, now).Scan(&id)
	if err == pgx.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return strings.TrimSpace(id), strings.TrimSpace(id) != "", nil
}

// HostedLoginTenantMembershipID resolves the active tenant membership
// for an account, excluding tenants with an active deletion request
// (same fail-closed predicate as the carried reference).
func (s *Store) HostedLoginTenantMembershipID(ctx context.Context, q Querier, tenantID, accountID string, now time.Time) (string, bool, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT tm.id::text FROM auth.tenant_memberships tm
		JOIN auth.tenants t ON t.id = tm.tenant_id AND t.active = true AND t.deleted_at IS NULL
		WHERE tm.tenant_id = $1::uuid AND tm.account_id = $2::uuid
		AND tm.status = 'active' AND tm.deleted_at IS NULL AND tm.revoked_at IS NULL
		AND (tm.expires_at IS NULL OR tm.expires_at > $3)
		AND NOT EXISTS (
			SELECT 1 FROM auth.tenant_deletion_requests tdr
			WHERE tdr.tenant_id = t.id AND tdr.status IN ('pending', 'purging', 'failed')
		)
		ORDER BY tm.created_at ASC, tm.id ASC LIMIT 1`, tenantID, accountID, now).Scan(&id)
	if err == pgx.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return strings.TrimSpace(id), strings.TrimSpace(id) != "", nil
}

// HostedLoginHasActivePartnerMembership reports whether the account is
// an active member of the active partner. Both the schema's 'user'
// principal type and the carried 'account' selector are accepted.
func (s *Store) HostedLoginHasActivePartnerMembership(ctx context.Context, q Querier, partnerID, accountID string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.partner_memberships pm
		JOIN auth.partners p ON p.id = pm.partner_id AND p.status = 'active'
		WHERE pm.partner_id = $1::uuid AND pm.principal_id = $2::uuid
		AND pm.principal_type IN ('user', 'account')
		AND pm.status = 'active' AND pm.revoked_at IS NULL
	)`, partnerID, accountID).Scan(&ok)
	return ok, err
}

// HostedLoginHasActivePlatformMembership reports whether the account
// holds a live platform membership.
func (s *Store) HostedLoginHasActivePlatformMembership(ctx context.Context, q Querier, accountID string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.platform_memberships pm
		WHERE pm.principal_id = $1::uuid
		AND pm.principal_type IN ('user', 'account')
		AND pm.status = 'active' AND pm.revoked_at IS NULL
	)`, accountID).Scan(&ok)
	return ok, err
}

// HostedLoginHasActiveClientTenantBinding verifies the complete
// ownership chain for tenant context: active binding, same-application
// enabled client, active application, and active tenant owned by the
// application, with expiry honored.
func (s *Store) HostedLoginHasActiveClientTenantBinding(ctx context.Context, q Querier, applicationID, clientID, tenantID string, now time.Time) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.client_tenant_bindings b
		JOIN auth.clients c ON c.id = b.client_id
			AND c.application_id = b.application_id AND c.disabled = false
		JOIN auth.applications a ON a.id = b.application_id
			AND a.status = 'active' AND a.deleted_at IS NULL
		JOIN auth.tenants t ON t.id = b.tenant_id
			AND t.app_id = b.application_id
			AND t.active = true AND t.deleted_at IS NULL
		WHERE b.application_id = $1::uuid AND b.client_id = $2::uuid AND b.tenant_id = $3::uuid
		AND b.status = 'active' AND b.deleted_at IS NULL
		AND (b.expires_at IS NULL OR b.expires_at > $4)
	)`, applicationID, clientID, tenantID, now).Scan(&ok)
	return ok, err
}

// HostedLoginSupportGrantForUpdate locks and loads the support
// delegation grant only when it belongs to the resolved tenant. The
// caller validates status, expiry, partner state, and permissions.
// Returns nil (no error) when no row matches.
func (s *Store) HostedLoginSupportGrantForUpdate(ctx context.Context, q Querier, grantID, tenantID string) (*HostedLoginSupportGrant, error) {
	var g HostedLoginSupportGrant
	var permissionsJSON string
	err := q.QueryRow(ctx, `SELECT g.id::text, g.tenant_id::text, g.partner_id::text,
		COALESCE(g.status, ''), g.expires_at, g.revoked_at,
		COALESCE(g.approved_by, ''),
		COALESCE(g.permissions_json::text, '[]'),
		COALESCE(p.status, ''), COALESCE(p.slug, '')
		FROM auth.support_delegation_grants g
		LEFT JOIN auth.partners p ON p.id = g.partner_id
		WHERE g.id::text = $1 AND g.tenant_id::text = $2
		FOR UPDATE OF g`, grantID, tenantID).Scan(
		&g.ID, &g.TenantID, &g.PartnerID,
		&g.Status, &g.ExpiresAt, &g.RevokedAt,
		&g.ApprovedBy, &permissionsJSON,
		&g.PartnerStatus, &g.PartnerSlug,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if permissionsJSON != "" {
		if err := json.Unmarshal([]byte(permissionsJSON), &g.Permissions); err != nil {
			return nil, err
		}
	}
	return &g, nil
}

// HostedLoginLinkSupportDelegatedSession links a delegated session row
// to its active grant in the same transaction. The guarded INSERT
// rechecks grant/tenant/session consistency and returns false when no
// row was linked (callers fail closed).
func (s *Store) HostedLoginLinkSupportDelegatedSession(ctx context.Context, q Querier, grantID, sessionID, tenantID string, now time.Time) (bool, error) {
	tag, err := q.Exec(ctx, `INSERT INTO auth.support_delegated_sessions
		(id, grant_id, session_id, tenant_id, linked_at)
		SELECT gen_random_uuid(), g.id, s.id, g.tenant_id, $4
		FROM auth.support_delegation_grants g
		JOIN auth.sessions s ON s.id = $2::uuid
			AND s.tenant_id = g.tenant_id
			AND s.context_type = 'delegated_tenant'
			AND s.deleted_at IS NULL
		WHERE g.id::text = $1
			AND g.tenant_id::text = $3
			AND g.status = 'active'
			AND g.revoked_at IS NULL
			AND g.expires_at > $4
		ON CONFLICT (grant_id, session_id) DO NOTHING
		`, grantID, sessionID, tenantID, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
