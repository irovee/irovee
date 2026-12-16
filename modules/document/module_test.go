package document_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	documentmod "github.com/irovee/irovee/modules/document"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestDocumentEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "document")
	mod, err := documentmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_document_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	// Cast-rule table: varchar legacy id, lowercase status CHECK.
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO document.documents
		(id, tenant_id, code, name, status)
		VALUES ('0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'DOC-1', 'Charter', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed document: %v", err)
	}
	// Direct-rule table: uuid id, NOT NULL record_key/title/status,
	// nullable owner_subject_ref stays NULL. Classification policy parent
	// satisfies the legacy fk_document_record_classification FK.
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO document.classification_policies
		(id, tenant_id, policy_key, name, sensitivity_code, default_retention_class, checksum, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'POL-1',
			'Internal', 'internal', 'standard', 'chk-1',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed policy: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO document.records
		(id, tenant_id, record_key, title, classification_policy_id, owner_subject_ref, status, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'REC-1', 'Charter record',
			'0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e', NULL, 'draft',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed record: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/document/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/document/v1/records"), "REC-1", "records")
	harnesstest.Contains(t, fx.MustGet(t, "/document/v1/documents"), "DOC-1", "documents")
	fx.MustGet(t, "/document/v1/versions?limit=5")
}
