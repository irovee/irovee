package harness_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	crmmod "github.com/irovee/irovee/modules/crm"
	notifmod "github.com/irovee/irovee/modules/notification"
)

// Full monolith boot: harness + notification + crm, every module mounted.
// Proves the combined app serves each module's swagger and health.
func TestMonolithSwagger(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "notification", "crm")
	nm, err := notifmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "../../modules/notification/db/migrations/0001_notification_core.up.sql"))
	if err != nil {
		t.Fatalf("notification: %v", err)
	}
	cm, err := crmmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "../../modules/crm/db/migrations/0001_crm_core.up.sql"))
	if err != nil {
		t.Fatalf("crm: %v", err)
	}
	if err := fx.Harness.Register(nm.HarnessModule()); err != nil {
		t.Fatalf("register notification: %v", err)
	}
	if err := fx.Harness.Register(cm.HarnessModule()); err != nil {
		t.Fatalf("register crm: %v", err)
	}
	fx.Serve(t)

	for _, mod := range []string{"notification", "crm"} {
		body := fx.MustGet(t, "/"+mod+"/v1/swagger/doc.json")
		var doc map[string]any
		if err := json.Unmarshal([]byte(body), &doc); err != nil {
			t.Fatalf("%s swagger invalid: %v", mod, err)
		}
		paths, _ := doc["paths"].(map[string]any)
		if len(paths) == 0 {
			t.Fatalf("%s swagger has no paths", mod)
		}
		for p := range paths {
			fx.MustGet(t, p)
		}
		fx.MustGet(t, "/"+mod+"/v1/healthz")
	}
}
