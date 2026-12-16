package crm_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/crm"
)

func seed(t *testing.T, fx *harnesstest.T) {
	t.Helper()
	ctx := context.Background()
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO crm.companies
		(id, code, name, email) VALUES (gen_random_uuid(), 'ACME', 'Acme Inc', 'hi@acme.test')
		ON CONFLICT (code) DO NOTHING`); err != nil {
		t.Fatalf("seed company: %v", err)
	}
	var companyID string
	if err := fx.Pool.QueryRow(ctx, `SELECT id::text FROM crm.companies WHERE code='ACME'`).Scan(&companyID); err != nil {
		t.Fatalf("seed lookup: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO crm.contacts
		(id, company_id, code, first_name, last_name, email)
		VALUES (gen_random_uuid(), $1::uuid, 'C1', 'Ada', 'L', 'ada@acme.test')
		ON CONFLICT (code) DO NOTHING`, companyID); err != nil {
		t.Fatalf("seed contact: %v", err)
	}
}

func TestCRMEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "crm")
	mod, err := crm.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_crm_core.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	seed(t, fx)
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/crm/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/crm/v1/companies"), "Acme Inc", "companies")
	harnesstest.Contains(t, fx.MustGet(t, "/crm/v1/contacts"), "ada@acme.test", "contacts")
}

// Bulk tables end to end (add-only coverage for the 60-table full
// move): boot the module with core + bulk DDL, seed a few bulk tables,
// serve, assert. The pre-existing ceremony test above is untouched.
func TestCRMBulkTablesEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "crm")
	ddl := harnesstest.ReadDDL(t, "db/migrations/0001_crm_core.up.sql") +
		"\n" + harnesstest.ReadDDL(t, "db/migrations/0002_crm_bulk.up.sql")
	mod, err := crm.New(ctx, fx.Pool, ddl)
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	for _, seed := range []string{
		`INSERT INTO crm.pipelines (id, tenant_id, code, name, organization_id)
			VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'PIPE-1', 'Standard', '0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b')`,
		`INSERT INTO crm.tags (id, tenant_id, code, name, organization_id)
			VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'TAG-1', 'Hot', '0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b')`,
		`INSERT INTO crm.notes (id, tenant_id, owner_id, subject_id, subject_type, title, organization_id)
			VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'SUBJ-1', 'lead', 'Bulk note', '0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b')`,
	} {
		if _, err := fx.Pool.Exec(ctx, seed); err != nil {
			t.Fatalf("seed bulk: %v", err)
		}
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/crm/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/crm/v1/pipelines"), "Standard", "pipelines")
	harnesstest.Contains(t, fx.MustGet(t, "/crm/v1/tags"), "Hot", "tags")
	harnesstest.Contains(t, fx.MustGet(t, "/crm/v1/notes"), "Bulk note", "notes")
}
