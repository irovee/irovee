package accesspolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "access_policies"

var ResourceDefinition = metadata.BaseResource("AccessPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"policy_key":       metadata.StringField("PolicyKey", "policy_key", ""),
	"name":             metadata.StringField("Name", "name", ""),
	"permissions_json": metadata.JSONField("PermissionsJson", "permissions_json"),
	"purpose_required": metadata.BoolField("PurposeRequired", "purpose_required", "false"),
	"current_version":  metadata.BigIntField("CurrentVersion", "current_version", false),
	"checksum":         metadata.StringField("Checksum", "checksum", ""),
	"status":           metadata.StringField("Status", "status", ""),
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
})
