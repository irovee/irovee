package harness_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irovee/irovee/app/harness"
	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/starter-base/coord"
)

func testDSN(t *testing.T) string { return harnesstest.IsolatedDSN(t) }

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("port: %v", err)
	}
	defer l.Close()
	return l.Addr().String()
}

// Stub module round-trip: register prefix, emit via coordinator, handler
// runs, health endpoints answer under the prefix.
func TestHarnessStubRoundTrip(t *testing.T) {
	h, err := harness.New(harness.Config{DSN: testDSN(t), RelayMode: "inline-joint"})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer h.Close()

	var calls atomic.Int64
	if err := h.Registry().Register(coord.EventRegistration{
		Type:     "stub.ping",
		Producer: "stub",
		Consumers: map[string]coord.HandlerFunc{
			"stub": func(_ coord.TxContext, _ []byte) error { calls.Add(1); return nil },
		},
	}); err != nil {
		t.Fatalf("register event: %v", err)
	}
	if err := h.Pairs().DeclarePair("stub", "stub2"); err != nil {
		t.Fatalf("pair: %v", err)
	}
	if err := h.Pairs().ApproveUseCase("stub.ping", "stub", "stub2"); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if err := h.Register(harness.Module{Name: "stub"}); err != nil {
		t.Fatalf("register module: %v", err)
	}
	if err := h.Register(harness.Module{Name: "stub"}); err == nil {
		t.Fatal("duplicate prefix must fail")
	}

	addr := freePort(t)
	srv := &http.Server{Addr: addr, Handler: h.Handler(), ReadHeaderTimeout: 5 * time.Second}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()
	time.Sleep(200 * time.Millisecond)

	get := func(path string) (int, string) {
		resp, err := http.Get("http://" + addr + path)
		if err != nil {
			t.Fatalf("get %s: %v", path, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if code, _ := get("/stub/v1/healthz"); code != 200 {
		t.Fatalf("healthz = %d, want 200", code)
	}
	if code, _ := get("/stub/v1/readyz"); code != 200 {
		t.Fatalf("readyz = %d, want 200", code)
	}
	if code, _ := get("/healthz"); code != 404 {
		t.Fatalf("root /healthz must not exist, got %d", code)
	}

	ctx := context.Background()
	tx, err := h.Coordinator().Begin(ctx, "stub", "stub2")
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	err = h.Coordinator().Emit(tx, coord.Event{
		Type:           "stub.ping",
		Payload:        []byte(`{"n":1}`),
		IdempotencyKey: fmt.Sprintf("stub-%d", time.Now().UnixNano()),
		Saga: &coord.SagaDefinition{Version: 1, Steps: []coord.SagaStep{
			{Key: "ack", Handler: "stub.ack", Compensate: "stub.unack"},
		}},
	})
	if err != nil {
		_ = h.Coordinator().Rollback(tx)
		t.Fatalf("emit: %v", err)
	}
	if err := h.Coordinator().Commit(tx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("handler must run once, got %d", got)
	}
}
