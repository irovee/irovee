package asset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assets"

var ResourceDefinition = metadata.BaseResource("Asset", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_code":            metadata.StringField("AssetCode", "asset_code", ""),
	"class_id":              metadata.UUIDField("ClassID", "class_id", false),
	"model_id":              metadata.UUIDField("ModelID", "model_id", true),
	"name":                  metadata.StringField("Name", "name", ""),
	"description":           metadata.TextField("Description", "description"),
	"lifecycle_status":      metadata.EnumField("LifecycleStatus", "lifecycle_status", []string{"registered", "commissioned", "in_service", "suspended", "decommissioned", "disposed"}),
	"ready_for_use_at":      metadata.NullableTimeField("ReadyForUseAt", "ready_for_use_at"),
	"owning_org_ref":        metadata.UUIDField("OwningOrgRef", "owning_org_ref", true),
	"current_location_ref":  metadata.UUIDField("CurrentLocationRef", "current_location_ref", true),
	"current_custodian_ref": metadata.UUIDField("CurrentCustodianRef", "current_custodian_ref", true),
})
