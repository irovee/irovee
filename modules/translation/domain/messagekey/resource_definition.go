package messagekey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "message_keys"

var ResourceDefinition = metadata.BaseResource("MessageKey", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"namespace_id":               metadata.NullableStringField("NamespaceID", "namespace_id"),
	"stable_key":                 metadata.StringField("StableKey", "stable_key", ""),
	"key_hash":                   metadata.NullableStringField("KeyHash", "key_hash"),
	"description":                metadata.TextField("Description", "description"),
	"meaning":                    metadata.TextField("Meaning", "meaning"),
	"developer_comment":          metadata.TextField("DeveloperComment", "developer_comment"),
	"current_source_revision_id": metadata.NullableStringField("CurrentSourceRevisionID", "current_source_revision_id"),
	"lifecycle_status":           metadata.StringField("LifecycleStatus", "lifecycle_status", ""),
	"row_version":                metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":                 metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                 metadata.StringField("UpdatedBy", "updated_by", ""),
})
