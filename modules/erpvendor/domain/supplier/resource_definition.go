package supplier

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "suppliers"

var ResourceDefinition = metadata.BaseResource("Supplier", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"status":              metadata.StringField("Status", "status", ""),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":      metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":      metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_number":     metadata.StringField("SupplierNumber", "supplier_number", ""),
	"party_ref":           metadata.StringField("PartyRef", "party_ref", ""),
	"supplier_type":       metadata.StringField("SupplierType", "supplier_type", ""),
	"legal_name_snapshot": metadata.StringField("LegalNameSnapshot", "legal_name_snapshot", ""),
	"onboarding_status":   metadata.StringField("OnboardingStatus", "onboarding_status", ""),
	"risk_tier":           metadata.NullableStringField("RiskTier", "risk_tier"),
	"activated_at":        metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"suspended_at":        metadata.NullableTimeField("SuspendedAt", "suspended_at"),
	"closed_at":           metadata.NullableTimeField("ClosedAt", "closed_at"),
})
