package record

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "records"

var ResourceDefinition = metadata.BaseResource("Record", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"record_key":               metadata.StringField("RecordKey", "record_key", ""),
	"title":                    metadata.StringField("Title", "title", ""),
	"classification_policy_id": metadata.UUIDField("ClassificationPolicyID", "classification_policy_id", false),
	"folder_id":                metadata.UUIDField("FolderID", "folder_id", true),
	"owner_subject_ref":        metadata.NullableStringField("OwnerSubjectRef", "owner_subject_ref"),
	"current_version_id":       metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"retention_binding_id":     metadata.UUIDField("RetentionBindingID", "retention_binding_id", true),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"deleted_by":               metadata.UUIDField("DeletedBy", "deleted_by", true),
	"status":                   metadata.StringField("Status", "status", ""),
	"row_version":              metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
})
