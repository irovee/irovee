package userlayoutpreference

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "user_layout_preferences"

var ResourceDefinition = metadata.BaseResource("UserLayoutPreference", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"user_ref":               metadata.StringField("UserRef", "user_ref", ""),
	"application_ref":        metadata.StringField("ApplicationRef", "application_ref", ""),
	"base_layout_version_id": metadata.UUIDField("BaseLayoutVersionID", "base_layout_version_id", false),
	"preference_json":        metadata.JSONField("PreferenceJson", "preference_json"),
	"preference_checksum":    metadata.StringField("PreferenceChecksum", "preference_checksum", ""),
	"last_validated_at":      metadata.TimeField("LastValidatedAt", "last_validated_at"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
})
