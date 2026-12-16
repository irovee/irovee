package social_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	socialmod "github.com/irovee/irovee/modules/social"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestSocialEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "social")
	mod, err := socialmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_social_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO social.posts
		(id, tenant_id, body, status) VALUES
		(gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'hello', 'draft')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed post: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/social/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/social/v1/posts"), "hello", "posts")
	fx.MustGet(t, "/social/v1/campaigns?limit=5")
}
