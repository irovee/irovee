package harness_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	crmmod "github.com/irovee/irovee/modules/crm"
	notifmod "github.com/irovee/irovee/modules/notification"
	"github.com/irovee/starter-base/migrate"
)

// Side-by-side: boot OSS and EE monoliths, capture swagger, diff.
// Expected delta: zero path differences (same routes, tenant-blind
// specs); EE differs only at runtime (overlay columns, isolation).
// Any unexplained delta is a bug.
func TestSwaggerParityOSSvsEE(t *testing.T) {
	boot := func(ee bool) string {
		fx := harnesstest.Boot(t, "inline-joint")
		t.Cleanup(fx.Close)
		ctx := context.Background()
		notifDDL := harnesstest.ReadDDL(t, "../../modules/notification/db/migrations/0001_notification_core.up.sql")
		crmDDL := harnesstest.ReadDDL(t, "../../modules/crm/db/migrations/0001_crm_core.up.sql")
		fx.Reset(t, "notification", "crm")
		nm, err := notifmod.New(ctx, fx.Pool, notifDDL)
		if err != nil {
			t.Fatalf("notification: %v", err)
		}
		cm, err := crmmod.New(ctx, fx.Pool, crmDDL)
		if err != nil {
			t.Fatalf("crm: %v", err)
		}
		if ee {
			// Overlays go through the Runner (validated, recorded),
			// never raw Exec — same path as production boot.
			r := migrate.NewRunner(fx.Pool)
			if _, err := r.ApplyModule(ctx, "notification",
				"../../modules/notification/db/migrations",
				"../../../irovee-ee/modules/notification/db/overlays", "tenant_id"); err != nil {
				t.Fatalf("overlay: %v", err)
			}
		}
		if err := fx.Harness.Register(nm.HarnessModule()); err != nil {
			t.Fatalf("register: %v", err)
		}
		if err := fx.Harness.Register(cm.HarnessModule()); err != nil {
			t.Fatalf("register: %v", err)
		}
		return fx.Serve(t)
	}

	ossBase := boot(false)
	eeBase := boot(true)

	paths := func(base string) []string {
		var out []string
		for _, mod := range []string{"notification", "crm"} {
			resp, err := http.Get(base + "/" + mod + "/v1/swagger/doc.json")
			if err != nil {
				t.Fatalf("swagger %s: %v", mod, err)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			var doc map[string]any
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatalf("decode: %v", err)
			}
			for p := range doc["paths"].(map[string]any) {
				out = append(out, p)
			}
		}
		sort.Strings(out)
		return out
	}
	ossPaths, eePaths := paths(ossBase), paths(eeBase)
	if len(ossPaths) != len(eePaths) {
		t.Fatalf("path count differs: oss=%d ee=%d\noss=%v\nee=%v", len(ossPaths), len(eePaths), ossPaths, eePaths)
	}
	for i := range ossPaths {
		if ossPaths[i] != eePaths[i] {
			t.Fatalf("path %d differs: oss=%s ee=%s", i, ossPaths[i], eePaths[i])
		}
	}
	t.Logf("parity: %d identical paths across OSS and EE", len(ossPaths))
}
