package translation_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	translationmod "github.com/irovee/irovee/modules/translation"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestTranslationEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "translation")
	mod, err := translationmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_translation_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO translation.locale_catalog
		(id, canonical_tag, direction, variants_json, extensions_json)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'en', 'ltr', '{}', '{}')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed locale: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO translation.projects
		(id, tenant_id, project_key, name)
		VALUES ('0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'web', 'Web UI')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/translation/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/translation/v1/projects"), "web", "projects")
	fx.MustGet(t, "/translation/v1/locale-catalogs?limit=5")
}
