// Package harnesstest is the shared e2e scaffold for module tests.
// Moving a module means writing seed + assertions, not plumbing:
// Boot boots the harness, Serve starts HTTP, Get fetches, Contains
// asserts substrings. DSN comes from IROVEE_TEST_PG_DSN; missing DSN
// skips (same contract as all e2e tests).
package harnesstest

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness"
)

// T is the shared fixture: harness + pool + HTTP base URL.
type T struct {
	Harness *harness.Harness
	Pool    *pgxpool.Pool
	Base    string
	cleanup func()
}

// DSN returns the test database DSN or skips the test.
func DSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("IROVEE_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("IROVEE_TEST_PG_DSN not set")
	}
	return dsn
}

var isolatedDBCounter atomic.Uint64

// IsolatedDSN creates a fresh database per test from the base DSN,
// eliminating cross-package pollution when `go test ./...` runs
// packages in parallel. The database is dropped on cleanup.
func IsolatedDSN(t *testing.T) string {
	t.Helper()
	base := DSN(t)
	name := fmt.Sprintf("irovee_t_%d_%d_%d", os.Getpid(), time.Now().UnixNano()%100000000, isolatedDBCounter.Add(1))
	admin := replaceDBName(t, base, "postgres")
	pool, err := pgxpool.New(context.Background(), admin)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	// NOTE: no defer pool.Close() here — the t.Cleanup below owns the
	// pool lifecycle (terminate backends, drop DB, then close).
	if _, err := pool.Exec(context.Background(), "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create db: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		defer pool.Close()
		// Terminate backends so DROP succeeds even if the test leaked a conn.
		_, _ = pool.Exec(ctx, `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname=$1 AND pid <> pg_backend_pid()`, name)
		if _, err := pool.Exec(ctx, "DROP DATABASE "+name); err != nil {
			t.Logf("drop %s: %v", name, err)
		}
	})
	return replaceDBName(t, base, name)
}

func replaceDBName(t *testing.T, dsn, db string) string {
	t.Helper()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	u.Path = "/" + db
	return u.String()
}

// Boot creates the harness with the given relay mode. Caller drops and
// migrates schemas, registers modules, seeds, then calls Serve.
// Each test gets an isolated database (no cross-package pollution).
func Boot(t *testing.T, relayMode string) *T {
	t.Helper()
	h, err := harness.New(harness.Config{DSN: IsolatedDSN(t), RelayMode: relayMode})
	if err != nil {
		t.Fatalf("harness: %v", err)
	}
	pool := h.PoolForTest()
	if pool == nil {
		h.Close()
		t.Fatal("harness pool unavailable")
	}
	return &T{Harness: h, Pool: pool, cleanup: h.Close}
}

// Close shuts the harness down. Call via defer.
func (f *T) Close() { f.cleanup() }

// ReadDDL loads a module migration file relative to the caller's dir.
func ReadDDL(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ddl %s: %v", path, err)
	}
	return string(b)
}

// Reset drops the given schemas and truncates the outbox (test
// isolation: unique idempotency per run + clean outbox).
func (f *T) Reset(t *testing.T, schemas ...string) {
	t.Helper()
	ctx := context.Background()
	for _, s := range schemas {
		if _, err := f.Pool.Exec(ctx, "DROP SCHEMA IF EXISTS "+s+" CASCADE"); err != nil {
			t.Fatalf("drop %s: %v", s, err)
		}
	}
	if _, err := f.Pool.Exec(ctx, "TRUNCATE base.outbox"); err != nil {
		t.Fatalf("truncate outbox: %v", err)
	}
}

// WrapForTest adapts an existing harness + pool into the fixture shape
// for tests that manage boot themselves (e.g. create-flow tests that
// need the coordinator before serving). Prefer Boot for new tests.
func WrapForTest(t *testing.T, h *harness.Harness) *T {
	t.Helper()
	pool := h.PoolForTest()
	if pool == nil {
		t.Fatal("harness pool unavailable")
	}
	return &T{Harness: h, Pool: pool, cleanup: func() {}}
}

// Serve starts HTTP on a loopback port. Returns the base URL.
func (f *T) Serve(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &http.Server{Handler: f.Harness.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	time.Sleep(100 * time.Millisecond)
	f.Base = "http://" + ln.Addr().String()
	return f.Base
}

// Get fetches a path, failing on transport errors.
func (f *T) Get(t *testing.T, path string) (int, string) {
	t.Helper()
	resp, err := http.Get(f.Base + path)
	if err != nil {
		t.Fatalf("get %s: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// MustGet asserts 200 and returns the body.
func (f *T) MustGet(t *testing.T, path string) string {
	t.Helper()
	code, body := f.Get(t, path)
	if code != 200 {
		t.Fatalf("get %s = %d", path, code)
	}
	return body
}

// Contains asserts the body holds the substring.
func Contains(t *testing.T, body, sub, what string) {
	t.Helper()
	if !strings.Contains(body, sub) {
		t.Fatalf("%s: missing %q", what, sub)
	}
}
