package notification_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/notification"
)

func seed(t *testing.T, fx *harnesstest.T) {
	t.Helper()
	ctx := context.Background()
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO notification.providers
		(id, name, channel, type, enabled, is_default, status, from_name, from_email)
		VALUES (gen_random_uuid(), 'local-log', 'email', 'local', true, true, 'ready', 'Irovee', 'noreply@localhost')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed provider: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO notification.templates
		(id, name, channel, subject, body, locale, enabled)
		VALUES (gen_random_uuid(), 'welcome', 'email', 'Welcome', 'Hello', 'en', true)
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed template: %v", err)
	}
}

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestNotificationEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "notification")
	mod, err := notification.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_notification_core.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	seed(t, fx)
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/notification/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/notification/v1/providers"), "local-log", "providers")
	fx.MustGet(t, "/notification/v1/templates")
	fx.MustGet(t, "/notification/v1/send-jobs?limit=5")
}
