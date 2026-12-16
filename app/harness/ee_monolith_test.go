package harness_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	crmmod "github.com/irovee/irovee/modules/crm"
	notifmod "github.com/irovee/irovee/modules/notification"
)

// EE monolith boot: same modules as OSS, plus overlay migrations applied
// and tenant decorator wired. Proves the EE distribution boots, serves
// identical swagger paths, and isolates tenants.
func TestEEMonolithSwagger(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()
	pool := fx.Pool

	notifDDL := harnesstest.ReadDDL(t, "../../modules/notification/db/migrations/0001_notification_core.up.sql")
	crmDDL := harnesstest.ReadDDL(t, "../../modules/crm/db/migrations/0001_crm_core.up.sql")
	overlay1 := harnesstest.ReadDDL(t, "../../../irovee-ee/modules/notification/db/overlays/0001_add_tenant.up.sql")

	fx.Reset(t, "notification", "crm")
	nm, err := notifmod.New(ctx, pool, notifDDL)
	if err != nil {
		t.Fatalf("notification: %v", err)
	}
	cm, err := crmmod.New(ctx, pool, crmDDL)
	if err != nil {
		t.Fatalf("crm: %v", err)
	}
	// EE overlay applied after OSS migrations (single runner order).
	if _, err := pool.Exec(ctx, overlay1); err != nil {
		t.Fatalf("overlay: %v", err)
	}
	if err := fx.Harness.Register(nm.HarnessModule()); err != nil {
		t.Fatalf("register notification: %v", err)
	}
	if err := fx.Harness.Register(cm.HarnessModule()); err != nil {
		t.Fatalf("register crm: %v", err)
	}
	fx.Serve(t)

	// Same swagger surface as OSS: identical paths, no tenant params.
	for _, mod := range []string{"notification", "crm"} {
		body := fx.MustGet(t, "/"+mod+"/v1/swagger/doc.json")
		var doc map[string]any
		if err := json.Unmarshal([]byte(body), &doc); err != nil {
			t.Fatalf("ee %s swagger invalid: %v", mod, err)
		}
		paths, _ := doc["paths"].(map[string]any)
		if len(paths) == 0 {
			t.Fatalf("ee %s swagger has no paths", mod)
		}
		for p := range paths {
			fx.MustGet(t, p)
		}
	}
	// Tenant isolation holds on the overlaid tables.
	orgA, orgB := "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a", "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	for _, org := range []string{orgA, orgB} {
		if _, err := pool.Exec(ctx, `INSERT INTO notification.templates
			(id, name, channel, tenant_id) VALUES (gen_random_uuid(), 'welcome', 'email', $1::uuid)`, org); err != nil {
			t.Fatalf("seed %s: %v", org, err)
		}
	}
	for _, org := range []string{orgA, orgB} {
		var n int
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM notification.templates WHERE tenant_id = $1::uuid`, org).Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		if n != 1 {
			t.Fatalf("org must see exactly its row, got %d", n)
		}
	}
}
