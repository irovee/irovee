package ai_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	aimod "github.com/irovee/irovee/modules/ai"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAiEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "ai")
	mod, err := aimod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_ai_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	tenant := "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	provider := "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	model := "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	pricing := "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	request := "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e"
	response := "0198f1a4-7c0e-7f6f-8f6f-8f6f8f6f8f6f"
	usage := "0198f1a4-7c0e-7a7a-8a7a-8a7a8a7a8a7a"
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO ai.providers
		(id, tenant_id, code, kind, name, secret_ref, status, created_by, updated_by, capabilities, metadata)
		VALUES ($1, $2, 'acme', 'openai', 'Acme Provider', 'secret://acme', 'active', $2, $2, '{}', '{}')
		ON CONFLICT DO NOTHING`, provider, tenant); err != nil {
		t.Fatalf("seed provider: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO ai.models
		(id, tenant_id, display_name, model_code, model_type, provider_id, status, created_by, updated_by, capabilities, metadata)
		VALUES ($1, $2, 'Acme Chat', 'acme-chat-1', 'chat', $3, 'active', $2, $2, '{}', '{}')
		ON CONFLICT DO NOTHING`, model, tenant, provider); err != nil {
		t.Fatalf("seed model: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO ai.model_pricing_versions
		(id, tenant_id, effective_from, model_id, created_by, updated_by)
		VALUES ($1, $2, now(), $3, $2, $2)
		ON CONFLICT DO NOTHING`, pricing, tenant, model); err != nil {
		t.Fatalf("seed pricing: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO ai.requests
		(id, tenant_id, request_id, actor_id, actor_type, caller_module, purpose, workflow, status)
		VALUES ($1, $2, 'REQ-1', 'user-1', 'user', 'support', 'summarize', 'chat', 'succeeded')
		ON CONFLICT DO NOTHING`, request, tenant); err != nil {
		t.Fatalf("seed request: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO ai.responses
		(id, tenant_id, request_id, status)
		VALUES ($1, $2, 'REQ-1', 'succeeded')
		ON CONFLICT DO NOTHING`, response, tenant); err != nil {
		t.Fatalf("seed response: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO ai.usage_events
		(id, tenant_id, request_id, caller_module, provider_id, model_id, pricing_version_id, status)
		VALUES ($1, $2, 'REQ-1', 'support', $3, $4, $5, 'succeeded')
		ON CONFLICT DO NOTHING`, usage, tenant, provider, model, pricing); err != nil {
		t.Fatalf("seed usage: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/ai/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/ai/v1/providers"), "Acme Provider", "providers")
	harnesstest.Contains(t, fx.MustGet(t, "/ai/v1/models"), "Acme Chat", "models")
	harnesstest.Contains(t, fx.MustGet(t, "/ai/v1/requests"), "REQ-1", "requests")
	fx.MustGet(t, "/ai/v1/usage-events?limit=5")
}
