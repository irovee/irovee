package claimantsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "claimant_snapshots"

var ResourceDefinition = metadata.BaseResource("ClaimantSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"claimant_ref":           metadata.StringField("ClaimantRef", "claimant_ref", ""),
	"employment_version_ref": metadata.StringField("EmploymentVersionRef", "employment_version_ref", ""),
	"manager_ref":            metadata.NullableStringField("ManagerRef", "manager_ref"),
	"legal_entity_ref":       metadata.StringField("LegalEntityRef", "legal_entity_ref", ""),
	"cost_center_ref":        metadata.NullableStringField("CostCenterRef", "cost_center_ref"),
	"default_currency_code":  metadata.StringField("DefaultCurrencyCode", "default_currency_code", ""),
	"snapshot_json":          metadata.JSONField("SnapshotJson", "snapshot_json"),
	"snapshot_hash":          metadata.StringField("SnapshotHash", "snapshot_hash", ""),
	"captured_at":            metadata.TimeField("CapturedAt", "captured_at"),
	"created_by_ref":         metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
