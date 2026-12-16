package integration_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	integrationmod "github.com/irovee/irovee/modules/integration"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestIntegrationEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "integration")
	mod, err := integrationmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_integration_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	const tenant = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	const usr = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	const def = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	const conn = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3d"
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO integration.connector_definitions
		(id, tenant_id, code, name, status, transport, created_by, updated_by) VALUES
		($1, $2, 'http-poll', 'HTTP Poller', 'active', 'http', $3, $3)
		ON CONFLICT DO NOTHING`, def, tenant, usr); err != nil {
		t.Fatalf("seed connector definition: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO integration.connections
		(id, tenant_id, base_url, connector_id, name, status, created_by, updated_by) VALUES
		($1, $2, 'https://example.com/hook', $3, 'Conn-1', 'active', $4, $4)
		ON CONFLICT DO NOTHING`, conn, tenant, def, usr); err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO integration.executions
		(id, tenant_id, connection_id, idempotency_key, operation, request_json, status, created_by, updated_by) VALUES
		('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3e', $1, $2, 'idem-1', 'sync', '{}', 'queued', $3, $3)
		ON CONFLICT DO NOTHING`, tenant, conn, usr); err != nil {
		t.Fatalf("seed execution: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO integration.webhook_receipts
		(id, tenant_id, connection_id, event_type, external_event_id, payload_json, received_at, signature_status, created_by, updated_by) VALUES
		('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3f', $1, $2, 'order.created',
			'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c40', '{}', now(), 'verified', $3, $3)
		ON CONFLICT DO NOTHING`, tenant, conn, usr); err != nil {
		t.Fatalf("seed webhook receipt: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/integration/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/integration/v1/connections"), "Conn-1", "connections")
	harnesstest.Contains(t, fx.MustGet(t, "/integration/v1/connector-definitions"), "HTTP Poller", "connector-definitions")
	fx.MustGet(t, "/integration/v1/executions?limit=5")
	fx.MustGet(t, "/integration/v1/webhook-receipts?limit=5")
}
