package notification_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/app/harness"
	"github.com/irovee/irovee/app/harness/harnesstest"
	notifmod "github.com/irovee/irovee/modules/notification"
	templatedef "github.com/irovee/irovee/modules/notification/domain/template"
	notifstore "github.com/irovee/irovee/modules/notification/store"
	"github.com/irovee/starter-base/coord"
)

// Create flow proof: coordinator Begin → Within(store.Create) →
// Emit event → Commit → InlineRelay dispatches → handler runs.
// Exercises generated Validate + Create + the event path end to end.
func TestTemplateCreateFlow(t *testing.T) {
	dsn := harnesstest.IsolatedDSN(t)
	ctx := context.Background()
	h, err := harness.New(harness.Config{DSN: dsn, RelayMode: "inline-joint"})
	if err != nil {
		t.Fatalf("harness: %v", err)
	}
	defer h.Close()
	fx := harnesstest.WrapForTest(t, h)
	fx.Reset(t, "notification")
	mod, err := notifmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_notification_core.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	store := mod.StoreForTest()

	handled := make(chan string, 1)
	if err := h.Registry().Register(coord.EventRegistration{
		Type:     "notification.template.created",
		Producer: "notification",
		Consumers: map[string]coord.HandlerFunc{
			"notification": func(_ coord.TxContext, payload []byte) error {
				handled <- string(payload)
				return nil
			},
		},
	}); err != nil {
		t.Fatalf("register event: %v", err)
	}

	// Validation rejects empties before any SQL runs.
	if err := notifstore.ValidateTemplate(&templatedef.Template{}); err == nil {
		t.Fatal("empty name must fail validation")
	}

	runner, ok := h.Coordinator().(coord.TxRunner)
	if !ok {
		t.Fatal("coordinator must implement TxRunner")
	}
	tx, err := h.Coordinator().Begin(ctx, "notification")
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	// Write joins the ambient tx: same tx as the outbox row below.
	ent := &templatedef.Template{Name: "promo", Channel: "email", Subject: "Hi", Body: "B", Locale: "en", Enabled: true}
	if err := runner.Within(tx, func(ctx context.Context, ex coord.Execer) error {
		return store.CreateTemplates(ctx, ex, ent)
	}); err != nil {
		_ = h.Coordinator().Rollback(tx)
		t.Fatalf("create in tx: %v", err)
	}
	if err := h.Coordinator().Emit(tx, coord.Event{
		Type:           "notification.template.created",
		Payload:        []byte(`{"name":"promo"}`),
		IdempotencyKey: fmt.Sprintf("tmpl-promo-%d", time.Now().UnixNano()),
	}); err != nil {
		_ = h.Coordinator().Rollback(tx)
		t.Fatalf("emit: %v", err)
	}
	if err := h.Coordinator().Commit(tx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	select {
	case got := <-handled:
		// jsonb normalizes spacing; compare compact form.
		compact := strings.ReplaceAll(strings.TrimSpace(got), " ", "")
		if compact != `{"name":"promo"}` {
			t.Fatalf("handler payload = %q", got)
		}
	case <-time.After(5 * time.Second):
		var st, cnt string
		_ = fx.Pool.QueryRow(ctx, `SELECT status, COUNT(*) FROM base.outbox GROUP BY status`).Scan(&st, &cnt)
		t.Fatalf("handler must run post-commit in inline-joint (outbox status=%s count=%s)", st, cnt)
	}
	// Row is durable alongside the outbox row (joint atomicity).
	var n int
	if err := fx.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM notification.templates WHERE name='promo'`).Scan(&n); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if n != 1 {
		t.Fatalf("created row must persist, got %d", n)
	}
}
