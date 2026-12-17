// Command serve boots every OSS pilot module in one harness.
// EE-only modules (no OSS tree) are not served here; use irovee-ee/app/cmd/ee.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	iconfig "github.com/irovee/irovee/app/config"
	"github.com/irovee/irovee/app/harness"
	mod_accounting "github.com/irovee/irovee/modules/accounting"
	mod_agri "github.com/irovee/irovee/modules/agri"
	mod_ai "github.com/irovee/irovee/modules/ai"
	mod_analytics "github.com/irovee/irovee/modules/analytics"
	mod_appointment "github.com/irovee/irovee/modules/appointment"
	mod_asset "github.com/irovee/irovee/modules/asset"
	mod_attendance "github.com/irovee/irovee/modules/attendance"
	mod_audit "github.com/irovee/irovee/modules/audit"
	authmod "github.com/irovee/irovee/modules/auth"
	mod_auth "github.com/irovee/irovee/modules/auth"
	mod_billing "github.com/irovee/irovee/modules/billing"
	mod_catalog "github.com/irovee/irovee/modules/catalog"
	mod_crm "github.com/irovee/irovee/modules/crm"
	mod_data "github.com/irovee/irovee/modules/data"
	mod_document "github.com/irovee/irovee/modules/document"
	mod_egovernance "github.com/irovee/irovee/modules/egovernance"
	mod_erpvendor "github.com/irovee/irovee/modules/erpvendor"
	mod_expense "github.com/irovee/irovee/modules/expense"
	mod_finance "github.com/irovee/irovee/modules/finance"
	mod_hr "github.com/irovee/irovee/modules/hr"
	mod_integration "github.com/irovee/irovee/modules/integration"
	mod_inventory "github.com/irovee/irovee/modules/inventory"
	mod_logistics "github.com/irovee/irovee/modules/logistics"
	mod_loyalty "github.com/irovee/irovee/modules/loyalty"
	mod_manufacturing "github.com/irovee/irovee/modules/manufacturing"
	mod_masterdata "github.com/irovee/irovee/modules/masterdata"
	mod_notification "github.com/irovee/irovee/modules/notification"
	mod_payment "github.com/irovee/irovee/modules/payment"
	mod_payroll "github.com/irovee/irovee/modules/payroll"
	mod_project "github.com/irovee/irovee/modules/project"
	mod_purchase "github.com/irovee/irovee/modules/purchase"
	mod_realestate "github.com/irovee/irovee/modules/realestate"
	mod_recruiting "github.com/irovee/irovee/modules/recruiting"
	mod_sales "github.com/irovee/irovee/modules/sales"
	mod_school "github.com/irovee/irovee/modules/school"
	mod_shopping "github.com/irovee/irovee/modules/shopping"
	mod_site "github.com/irovee/irovee/modules/site"
	mod_social "github.com/irovee/irovee/modules/social"
	mod_support "github.com/irovee/irovee/modules/support"
	mod_tax "github.com/irovee/irovee/modules/tax"
	mod_translation "github.com/irovee/irovee/modules/translation"
	mod_wallet "github.com/irovee/irovee/modules/wallet"
	mod_workflow "github.com/irovee/irovee/modules/workflow"
)

func mount[M any](ctx context.Context, h *harness.Harness, pool *pgxpool.Pool, name, migDir string, hm func(*M) harness.Module, newFn func(context.Context, *pgxpool.Pool, string) (*M, error)) error {
	ddl, err := readDDL(migDir)
	if err != nil {
		return fmt.Errorf("serve %s: ddl: %w", name, err)
	}
	m, err := newFn(ctx, pool, ddl)
	if err != nil {
		return fmt.Errorf("serve %s: boot: %w", name, err)
	}
	if err := h.Register(hm(m)); err != nil {
		return fmt.Errorf("serve %s: register: %w", name, err)
	}
	log.Printf("serve: mounted /%s/v1", name)
	return nil
}

func readDDL(dir string) (string, error) {
	if _, err := os.Stat(dir); err != nil {
		alt := filepath.Join("..", dir)
		if _, err2 := os.Stat(alt); err2 == nil {
			dir = alt
		} else {
			return "", err
		}
	}
	fis, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, fi := range fis {
		if !fi.IsDir() && len(fi.Name()) > 7 && fi.Name()[len(fi.Name())-7:] == ".up.sql" {
			names = append(names, fi.Name())
		}
	}
	sort.Strings(names)
	var out string
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return "", err
		}
		out += string(b) + "\n"
	}
	return out, nil
}

func main() {
	log.SetFlags(0)
	if configCheckRequested(os.Args[1:], os.LookupEnv) {
		os.Exit(runConfigCheckProcess(os.Args[1:], os.Stdout))
	}
	file, err := iconfig.Load(iconfig.Path())
	if err != nil {
		log.Fatalf("serve: %v", err)
	}
	dsn, addr, err := iconfig.ResolveServer(file)
	if err != nil {
		log.Fatalf("serve: %v", err)
	}
	// Public auth rate limiting resolves fail-closed before any server
	// wiring: malformed bounds, short entry TTL, or invalid trusted proxy /
	// header settings abort boot. Explicit disabled yields a no-op middleware.
	rateLimitRuntime, err := resolveServePublicAuthRateLimitRuntimeWithLookup(file, os.LookupEnv)
	if err != nil {
		log.Fatalf("serve: %v", err)
	}
	rateLimitCfg := rateLimitRuntime.Config
	if rateLimitCfg.Enabled {
		log.Printf("serve: public auth rate limit enabled (max_entries=%d entry_ttl=%s trusted_proxies=%d trusted_headers=%d)",
			rateLimitCfg.MaxEntries, rateLimitCfg.EntryTTL, len(rateLimitCfg.TrustedProxyCIDRs), len(rateLimitCfg.TrustedClientIPHeaders))
	} else {
		log.Print("serve: public auth rate limit disabled by config")
	}
	// Opt-in status metrics endpoint: disabled by default, requires a token.
	// Intermediate enabled-without-token or malformed values fail boot closed.
	statusMetricsCfg, err := resolveStatusMetricsConfig(file, os.LookupEnv)
	if err != nil {
		log.Fatalf("serve: %v", err)
	}
	if statusMetricsCfg.Enabled {
		log.Printf("serve: status metrics endpoint enabled at %s (token auth required)", statusMetricsPath)
	} else {
		log.Print("serve: status metrics endpoint disabled (set IROVEE_STATUS_METRICS_TOKEN to enable)")
	}
	mode := os.Getenv("IROVEE_RELAY_MODE")
	if mode == "" {
		mode = "inline-joint"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("serve: pool: %v", err)
	}
	defer pool.Close()
	h, err := harness.New(harness.Config{DSN: dsn, RelayMode: mode})
	if err != nil {
		log.Fatalf("serve: harness: %v", err)
	}
	defer h.Close()
	if err := mount(ctx, h, pool, "accounting", "irovee/modules/accounting/db/migrations", (*mod_accounting.Module).HarnessModule, mod_accounting.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "agri", "irovee/modules/agri/db/migrations", (*mod_agri.Module).HarnessModule, mod_agri.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "ai", "irovee/modules/ai/db/migrations", (*mod_ai.Module).HarnessModule, mod_ai.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "analytics", "irovee/modules/analytics/db/migrations", (*mod_analytics.Module).HarnessModule, mod_analytics.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "appointment", "irovee/modules/appointment/db/migrations", (*mod_appointment.Module).HarnessModule, mod_appointment.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "asset", "irovee/modules/asset/db/migrations", (*mod_asset.Module).HarnessModule, mod_asset.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "attendance", "irovee/modules/attendance/db/migrations", (*mod_attendance.Module).HarnessModule, mod_attendance.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "audit", "irovee/modules/audit/db/migrations", (*mod_audit.Module).HarnessModule, mod_audit.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "auth", "irovee/modules/auth/db/migrations", (*mod_auth.Module).HarnessModule, mod_auth.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "billing", "irovee/modules/billing/db/migrations", (*mod_billing.Module).HarnessModule, mod_billing.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "catalog", "irovee/modules/catalog/db/migrations", (*mod_catalog.Module).HarnessModule, mod_catalog.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "crm", "irovee/modules/crm/db/migrations", (*mod_crm.Module).HarnessModule, mod_crm.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "data", "irovee/modules/data/db/migrations", (*mod_data.Module).HarnessModule, mod_data.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "document", "irovee/modules/document/db/migrations", (*mod_document.Module).HarnessModule, mod_document.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "egovernance", "irovee/modules/egovernance/db/migrations", (*mod_egovernance.Module).HarnessModule, mod_egovernance.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "erpvendor", "irovee/modules/erpvendor/db/migrations", (*mod_erpvendor.Module).HarnessModule, mod_erpvendor.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "expense", "irovee/modules/expense/db/migrations", (*mod_expense.Module).HarnessModule, mod_expense.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "finance", "irovee/modules/finance/db/migrations", (*mod_finance.Module).HarnessModule, mod_finance.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "hr", "irovee/modules/hr/db/migrations", (*mod_hr.Module).HarnessModule, mod_hr.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "integration", "irovee/modules/integration/db/migrations", (*mod_integration.Module).HarnessModule, mod_integration.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "inventory", "irovee/modules/inventory/db/migrations", (*mod_inventory.Module).HarnessModule, mod_inventory.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "logistics", "irovee/modules/logistics/db/migrations", (*mod_logistics.Module).HarnessModule, mod_logistics.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "loyalty", "irovee/modules/loyalty/db/migrations", (*mod_loyalty.Module).HarnessModule, mod_loyalty.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "manufacturing", "irovee/modules/manufacturing/db/migrations", (*mod_manufacturing.Module).HarnessModule, mod_manufacturing.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "masterdata", "irovee/modules/masterdata/db/migrations", (*mod_masterdata.Module).HarnessModule, mod_masterdata.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "notification", "irovee/modules/notification/db/migrations", (*mod_notification.Module).HarnessModule, mod_notification.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "payment", "irovee/modules/payment/db/migrations", (*mod_payment.Module).HarnessModule, mod_payment.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "payroll", "irovee/modules/payroll/db/migrations", (*mod_payroll.Module).HarnessModule, mod_payroll.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "project", "irovee/modules/project/db/migrations", (*mod_project.Module).HarnessModule, mod_project.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "purchase", "irovee/modules/purchase/db/migrations", (*mod_purchase.Module).HarnessModule, mod_purchase.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "realestate", "irovee/modules/realestate/db/migrations", (*mod_realestate.Module).HarnessModule, mod_realestate.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "recruiting", "irovee/modules/recruiting/db/migrations", (*mod_recruiting.Module).HarnessModule, mod_recruiting.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "sales", "irovee/modules/sales/db/migrations", (*mod_sales.Module).HarnessModule, mod_sales.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "school", "irovee/modules/school/db/migrations", (*mod_school.Module).HarnessModule, mod_school.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "shopping", "irovee/modules/shopping/db/migrations", (*mod_shopping.Module).HarnessModule, mod_shopping.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "site", "irovee/modules/site/db/migrations", (*mod_site.Module).HarnessModule, mod_site.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "social", "irovee/modules/social/db/migrations", (*mod_social.Module).HarnessModule, mod_social.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "support", "irovee/modules/support/db/migrations", (*mod_support.Module).HarnessModule, mod_support.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "tax", "irovee/modules/tax/db/migrations", (*mod_tax.Module).HarnessModule, mod_tax.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "translation", "irovee/modules/translation/db/migrations", (*mod_translation.Module).HarnessModule, mod_translation.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "wallet", "irovee/modules/wallet/db/migrations", (*mod_wallet.Module).HarnessModule, mod_wallet.New); err != nil {
		log.Fatal(err)
	}
	if err := mount(ctx, h, pool, "workflow", "irovee/modules/workflow/db/migrations", (*mod_workflow.Module).HarnessModule, mod_workflow.New); err != nil {
		log.Fatal(err)
	}
	// Bootstrap after all modules boot: auth DDL must exist first.
	// No-op unless the bootstrap env trio is fully set, and a no-op
	// on any schema that already has accounts.
	if err := authmod.MaybeBootstrapAdmin(ctx, pool); err != nil {
		log.Fatalf("serve: %v", err)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           buildServeServerHandlerWithStatusMetrics(statusWrapped(h), rateLimitRuntime.Middleware, rateLimitRuntime.Metrics, statusMetricsCfg),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		fmt.Printf("serve: listening on %s (42 OSS modules)\n", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()
	sctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-sctx.Done()
	shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shut); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}

// servedModules mirrors the mount() calls above in registration
// order. Keep in sync when adding modules (source of truth for the
// status page; registry.yaml is the inventory the harness validates).
var servedModules = []string{
	"accounting", "agri", "ai", "analytics", "appointment", "asset",
	"attendance", "audit", "auth", "billing", "catalog", "crm", "data",
	"document", "egovernance", "erpvendor", "expense", "finance", "hr",
	"integration", "inventory", "logistics", "loyalty", "manufacturing",
	"masterdata", "notification", "payment", "payroll", "project",
	"purchase", "realestate", "recruiting", "sales", "school", "shopping",
	"site", "social", "support", "tax", "translation", "wallet", "workflow",
}

// statusWrapped serves the harness plus an exact-match /status page:
// liveness plus the mounted module list with per-module healthz links.
// Health detail lives behind each module's own /{name}/v1/healthz.
func statusWrapped(h *harness.Harness) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		fmt.Fprint(w, `{"status":"ok","modules":{`)
		for i, m := range servedModules {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, "%q:%q", m, "/"+m+"/v1/healthz")
		}
		fmt.Fprint(w, `}}`)
	})
	mux.Handle("/", h.Handler())
	return mux
}
