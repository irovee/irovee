package supplierscreeningrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_screening_runs"

var ResourceDefinition = metadata.BaseResource("SupplierScreeningRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":     metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":        metadata.UUIDField("SupplierID", "supplier_id", false),
	"run_key":            metadata.StringField("RunKey", "run_key", ""),
	"policy_version_ref": metadata.StringField("PolicyVersionRef", "policy_version_ref", ""),
	"provider_ref":       metadata.StringField("ProviderRef", "provider_ref", ""),
	"input_digest":       metadata.StringField("InputDigest", "input_digest", ""),
	"finding_count":      metadata.IntField("FindingCount", "finding_count", "0"),
	"risk_tier":          metadata.NullableStringField("RiskTier", "risk_tier"),
	"completed_at":       metadata.NullableTimeField("CompletedAt", "completed_at"),
	"failure_code":       metadata.NullableStringField("FailureCode", "failure_code"),
})
