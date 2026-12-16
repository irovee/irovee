package maintenancepolicyref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "maintenance_policy_refs"

var ResourceDefinition = metadata.BaseResource("MaintenancePolicyRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"version_no":     metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":       metadata.UUIDField("AssetID", "asset_id", false),
	"policy_ref":     metadata.StringField("PolicyRef", "policy_ref", ""),
	"policy_version": metadata.BigIntField("PolicyVersion", "policy_version", false),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
