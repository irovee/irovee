package store

// CORS origin persistence (pilot wave 5). Allowed browser origins come
// from enabled OAuth clients: their redirect URI origins, the latest
// client_settings JSON origin lists, and explicit client_web_origins
// rows. Origins are returned raw; normalization and exact matching live
// in ceremony.CORSOriginPolicy (no wildcard widening).

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

var (
	ErrCORSClientMissing   = errors.New("store: cors client is missing")
	ErrCORSClientAmbiguous = errors.New("store: cors client is ambiguous")
	ErrCORSClientDisabled  = errors.New("store: cors client is disabled")
)

// CORSClient carries one client's CORS-relevant facts. SettingsJSON is the
// latest client_settings row (or "{}"). Scopes are the client's explicit
// client_scopes names (exact values, never wildcard-widened).
type CORSClient struct {
	ID            string
	ApplicationID string
	RedirectURIs  string
	Disabled      bool
	Status        string
	SettingsJSON  string
	WebOrigins    []string
	Scopes        []string
}

// ListCORSAllowedBrowserOrigins enumerates raw browser-origin candidates
// from all enabled clients (legacy global policy source).
func (s *Store) ListCORSAllowedBrowserOrigins(ctx context.Context, q Querier) ([]string, error) {
	origins := make([]string, 0)

	rows, err := q.Query(ctx, `SELECT COALESCE(redirect_uris, '')
		FROM auth.clients
		WHERE disabled = false AND status NOT IN ('disabled', 'archived')`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var redirectURIs string
		if err := rows.Scan(&redirectURIs); err != nil {
			rows.Close()
			return nil, err
		}
		for _, candidate := range splitCORSList(redirectURIs) {
			if origin := originFromCORSURL(candidate); origin != "" {
				origins = append(origins, origin)
			}
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	settingsRows, err := q.Query(ctx, `SELECT DISTINCT ON (cs.client_id) COALESCE(cs.settings::text, '{}')
		FROM auth.client_settings cs
		JOIN auth.clients c ON c.id = cs.client_id
		WHERE c.disabled = false AND c.status NOT IN ('disabled', 'archived')
		ORDER BY cs.client_id, cs.created_at DESC, cs.id DESC`)
	if err != nil {
		return nil, err
	}
	for settingsRows.Next() {
		var raw string
		if err := settingsRows.Scan(&raw); err != nil {
			settingsRows.Close()
			return nil, err
		}
		for _, candidate := range SettingsOriginCandidates(raw) {
			origins = append(origins, candidate)
		}
	}
	if err := settingsRows.Err(); err != nil {
		settingsRows.Close()
		return nil, err
	}
	settingsRows.Close()

	originRows, err := q.Query(ctx, `SELECT cwo.origin
		FROM auth.client_web_origins cwo
		JOIN auth.clients c ON c.id = cwo.client_id AND c.application_id = cwo.application_id
		WHERE c.disabled = false AND c.status NOT IN ('disabled', 'archived')`)
	if err != nil {
		return nil, err
	}
	defer originRows.Close()
	for originRows.Next() {
		var origin string
		if err := originRows.Scan(&origin); err != nil {
			return nil, err
		}
		origins = append(origins, origin)
	}
	return origins, originRows.Err()
}

// LookupCORSClient resolves one client by id. Missing, disabled/archived,
// or multiple rows fail closed with distinct sentinel errors.
func (s *Store) LookupCORSClient(ctx context.Context, q Querier, clientID string) (*CORSClient, error) {
	rows, err := q.Query(ctx, `SELECT id::text, application_id::text,
		COALESCE(redirect_uris, ''), disabled, COALESCE(status, '')
		FROM auth.clients WHERE id::text = $1`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	clients := make([]CORSClient, 0, 2)
	for rows.Next() {
		var c CORSClient
		if err := rows.Scan(&c.ID, &c.ApplicationID, &c.RedirectURIs, &c.Disabled, &c.Status); err != nil {
			return nil, err
		}
		clients = append(clients, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(clients) == 0 {
		return nil, ErrCORSClientMissing
	}
	if len(clients) > 1 {
		return nil, ErrCORSClientAmbiguous
	}
	client := clients[0]
	if client.Disabled || client.Status == "disabled" || client.Status == "archived" {
		return nil, ErrCORSClientDisabled
	}

	err = q.QueryRow(ctx, `SELECT COALESCE(settings::text, '{}')
		FROM auth.client_settings
		WHERE client_id = $1::uuid AND application_id = $2::uuid
		ORDER BY created_at DESC, id DESC LIMIT 1`, client.ID, client.ApplicationID).Scan(&client.SettingsJSON)
	if err != nil {
		if err != pgx.ErrNoRows {
			return nil, err
		}
		client.SettingsJSON = "{}"
	}

	originRows, err := q.Query(ctx, `SELECT origin FROM auth.client_web_origins
		WHERE application_id = $1::uuid AND client_id = $2::uuid
		ORDER BY origin`, client.ApplicationID, client.ID)
	if err != nil {
		return nil, err
	}
	for originRows.Next() {
		var origin string
		if err := originRows.Scan(&origin); err != nil {
			originRows.Close()
			return nil, err
		}
		client.WebOrigins = append(client.WebOrigins, origin)
	}
	if err := originRows.Err(); err != nil {
		originRows.Close()
		return nil, err
	}
	originRows.Close()

	scopeRows, err := q.Query(ctx, `SELECT s.name
		FROM auth.client_scopes cs
		JOIN auth.scopes s ON s.id = cs.scope_id AND s.application_id = cs.application_id
		WHERE cs.application_id = $1::uuid AND cs.client_id = $2::uuid
		ORDER BY s.name`, client.ApplicationID, client.ID)
	if err != nil {
		return nil, err
	}
	for scopeRows.Next() {
		var name string
		if err := scopeRows.Scan(&name); err != nil {
			scopeRows.Close()
			return nil, err
		}
		client.Scopes = append(client.Scopes, name)
	}
	if err := scopeRows.Err(); err != nil {
		scopeRows.Close()
		return nil, err
	}
	scopeRows.Close()
	return &client, nil
}

func originFromCORSURL(raw string) string {
	raw = trimSpaceASCII(raw)
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host)
}

func splitCORSList(raw string) []string {
	out := make([]string, 0)
	for _, part := range splitComma(raw) {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func splitComma(raw string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == ',' {
			parts = append(parts, trimSpaceASCII(raw[start:i]))
			start = i + 1
		}
	}
	parts = append(parts, trimSpaceASCII(raw[start:]))
	return parts
}

func trimSpaceASCII(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}
