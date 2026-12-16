// Command irovee is the single-organization application harness: one
// binary, one port (:8080), one Postgres database, path-prefixed
// modules (/{module}/v1/...). See irovee/CONTRACT.md.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/irovee/irovee/app/harness"
)

func main() {
	addr := os.Getenv("IROVEE_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dsn := os.Getenv("IROVEE_PG_DSN")
	if dsn == "" {
		log.Fatal("IROVEE_PG_DSN is required")
	}
	mode := os.Getenv("IROVEE_RELAY_MODE")
	if mode == "" {
		mode = "inline-joint"
	}

	h, err := harness.New(harness.Config{DSN: dsn, RelayMode: mode})
	if err != nil {
		log.Fatalf("harness: %v", err)
	}
	defer h.Close()

	srv := &http.Server{Addr: addr, Handler: h.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		fmt.Printf("irovee listening on %s (relay=%s)\n", addr, mode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shut); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
