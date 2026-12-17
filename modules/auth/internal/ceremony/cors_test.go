package ceremony_test

// Wave-5 CORS policy behavior proofs on isolated scratch Postgres: exact
// origin allow/deny across client redirect URIs, latest client_settings,
// client_web_origins, static config, wildcard rejection, malformed settings
// fail-closed, missing/disabled/ambiguous client fail-closed, and repository
// error fail-closed.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type wave5CORSRepo struct {
	origins []string
	client  *store.CORSClient
	err     error
}

func (r *wave5CORSRepo) ListAllowedBrowserOrigins(context.Context) ([]string, error) {
	return r.origins, r.err
}

func (r *wave5CORSRepo) LookupCORSClient(context.Context, string) (*store.CORSClient, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.client, nil
}

func TestCORSPolicyExactOriginsAndClientEvaluation(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appID := wave5V7(t), wave5V7(t)
	clientID, disabledID, badSettingsID := wave5V7(t), wave5V7(t), wave5V7(t)
	actor := wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appID, "", "", "cors", "CORS")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO auth.clients
		(id, application_id, name, secret_hash, redirect_uris, disabled)
		VALUES ($1::uuid, $2::uuid, 'Enabled', 'x', 'https://app.example.com/callback, https://second.example.com/cb', false)`,
		clientID, appID)
	exec(`INSERT INTO auth.clients
		(id, application_id, name, secret_hash, redirect_uris, disabled)
		VALUES ($1::uuid, $2::uuid, 'Disabled', 'x', 'https://disabled.example.com/cb', true)`,
		disabledID, appID)
	exec(`INSERT INTO auth.clients
		(id, application_id, name, secret_hash, redirect_uris, disabled)
		VALUES ($1::uuid, $2::uuid, 'BadSettings', 'x', NULL, false)`,
		badSettingsID, appID)

	// Two settings rows: the latest one wins (older origin is not allowed).
	exec(`INSERT INTO auth.client_settings (id, application_id, client_id, settings, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, '{"allowed_origins":["https://old.example.com"]}'::jsonb, $4, $4)`,
		wave5V7(t), appID, clientID, time.Now().UTC().Add(-time.Hour).Truncate(time.Second))
	exec(`INSERT INTO auth.client_settings (id, application_id, client_id, settings, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, '{"allowed_origins":["https://tenant.example.com","*"],"web_origins":"https://comma.example.com, https://other.example.com"}'::jsonb, $4, $4)`,
		wave5V7(t), appID, clientID, time.Now().UTC().Truncate(time.Second))
	exec(`INSERT INTO auth.client_web_origins (id, application_id, client_id, origin, created_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'https://web.example.com', $3)`, appID, clientID, actor)
	exec(`INSERT INTO auth.client_web_origins (id, application_id, client_id, origin, created_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'https://disabled-origin.example.com', $3)`, appID, disabledID, actor)
	exec(`INSERT INTO auth.client_settings (id, application_id, client_id, settings, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, '"not-an-object"'::jsonb, $4, $4)`,
		wave5V7(t), appID, badSettingsID, time.Now().UTC().Truncate(time.Second))

	policy := ceremony.NewCORSOriginPolicy(st, []string{
		"https://static.example.com/", "*",
	}, time.Minute)

	allowed := []string{
		"https://static.example.com",
		"HTTPS://APP.EXAMPLE.COM",
		"https://second.example.com",
		"https://tenant.example.com",
		"https://comma.example.com",
		"https://other.example.com",
		"https://web.example.com",
		"https://tenant.example.com/",
	}
	for _, origin := range allowed {
		if !policy.IsAllowed(ctx, origin) {
			t.Fatalf("origin %q must be allowed", origin)
		}
	}
	denied := []string{
		"https://old.example.com",
		"https://disabled.example.com",
		"https://disabled-origin.example.com",
		"https://sub.tenant.example.com",
		"https://tenant.example.com.evil.com",
		"http://tenant.example.com",
		"https://tenant.example.com/path",
		"https://tenant.example.com/?q=1",
		"*",
		"null",
		"",
		"https://*.example.com",
	}
	for _, origin := range denied {
		if policy.IsAllowed(ctx, origin) {
			t.Fatalf("origin %q must be denied", origin)
		}
	}

	// Per-client evaluation (settings, web origins, redirect URIs) exact.
	if ok, err := policy.EvaluateClient(ctx, clientID, "https://tenant.example.com"); err != nil || !ok {
		t.Fatalf("client settings origin: ok=%v err=%v", ok, err)
	}
	if ok, err := policy.EvaluateClient(ctx, clientID, "https://app.example.com"); err != nil || !ok {
		t.Fatalf("client redirect origin: ok=%v err=%v", ok, err)
	}
	if ok, err := policy.EvaluateClient(ctx, clientID, "https://web.example.com"); err != nil || !ok {
		t.Fatalf("client web origin: ok=%v err=%v", ok, err)
	}
	for _, origin := range []string{
		"https://old.example.com", "https://sub.tenant.example.com",
		"https://tenant.example.com.evil.com", "https://disabled.example.com",
	} {
		if ok, err := policy.EvaluateClient(ctx, clientID, origin); err != nil || ok {
			t.Fatalf("client origin %q must be denied: ok=%v err=%v", origin, ok, err)
		}
	}
	if _, err := policy.EvaluateClient(ctx, clientID, "https://evil.example.com/path"); !errors.Is(err, ceremony.ErrCORSOriginInvalid) {
		t.Fatalf("invalid origin error = %v", err)
	}

	// Missing, disabled, and malformed-settings clients fail closed.
	if ok, err := policy.EvaluateClient(ctx, "", "https://tenant.example.com"); ok || !errors.Is(err, ceremony.ErrCORSClientMissing) {
		t.Fatalf("missing client: ok=%v err=%v", ok, err)
	}
	if ok, err := policy.EvaluateClient(ctx, wave5V7(t), "https://tenant.example.com"); ok || !errors.Is(err, ceremony.ErrCORSClientMissing) {
		t.Fatalf("unknown client: ok=%v err=%v", ok, err)
	}
	if ok, err := policy.EvaluateClient(ctx, disabledID, "https://disabled.example.com"); ok || !errors.Is(err, ceremony.ErrCORSClientDisabled) {
		t.Fatalf("disabled client: ok=%v err=%v", ok, err)
	}
	if ok, err := policy.EvaluateClient(ctx, badSettingsID, "https://tenant.example.com"); ok || !errors.Is(err, ceremony.ErrCORSSettingsInvalid) {
		t.Fatalf("bad settings client: ok=%v err=%v", ok, err)
	}

	// Repository errors deny everything (fail closed).
	failing := ceremony.NewCORSOriginPolicyWithRepo(&wave5CORSRepo{err: errors.New("db down")}, nil, time.Minute)
	if failing.IsAllowed(ctx, "https://app.example.com") {
		t.Fatal("repository failure must deny")
	}
	if ok, err := failing.EvaluateClient(ctx, clientID, "https://app.example.com"); ok || err == nil {
		t.Fatalf("repository failure client evaluation: ok=%v err=%v", ok, err)
	}

	// Ambiguous client lookup fails closed with a distinct error.
	ambiguous := ceremony.NewCORSOriginPolicyWithRepo(&wave5CORSRepo{err: store.ErrCORSClientAmbiguous}, nil, time.Minute)
	if ok, err := ambiguous.EvaluateClient(ctx, clientID, "https://app.example.com"); ok || !errors.Is(err, ceremony.ErrCORSClientAmbiguous) {
		t.Fatalf("ambiguous client: ok=%v err=%v", ok, err)
	}

	// Fake repo origins still use exact matching and never widen wildcards.
	fake := ceremony.NewCORSOriginPolicyWithRepo(&wave5CORSRepo{origins: []string{
		"https://tenant.example.com", "https://*.example.com", "*",
	}}, nil, time.Minute)
	if !fake.IsAllowed(ctx, "https://tenant.example.com") {
		t.Fatal("fake exact origin must be allowed")
	}
	if fake.IsAllowed(ctx, "https://app.example.com") || fake.IsAllowed(ctx, "https://tenant.example.com/extra") {
		t.Fatal("wildcard or path origin must never widen")
	}
}
