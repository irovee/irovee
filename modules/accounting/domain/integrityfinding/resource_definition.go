package integrityfinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "integrity_findings"

var ResourceDefinition = metadata.BaseResource("IntegrityFinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accounting_book_id": metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"fiscal_period_id":   metadata.UUIDField("FiscalPeriodID", "fiscal_period_id", true),
	"finding_type":       metadata.StringField("FindingType", "finding_type", ""),
	"severity":           metadata.EnumField("Severity", "severity", []string{"info", "warning", "error", "critical"}),
	"resource_type":      metadata.StringField("ResourceType", "resource_type", ""),
	"resource_ref":       metadata.StringField("ResourceRef", "resource_ref", ""),
	"evidence_digest":    metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"status":             metadata.EnumField("Status", "status", []string{"open", "investigating", "resolved", "accepted_risk"}),
	"resolution":         metadata.TextField("Resolution", "resolution"),
	"resolved_by":        metadata.NullableStringField("ResolvedBy", "resolved_by"),
	"resolved_at":        metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
