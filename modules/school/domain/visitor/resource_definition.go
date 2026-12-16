package visitor

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "visitors"

var ResourceDefinition = metadata.BaseResource("Visitor", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"campus_id":                 metadata.UUIDField("CampusID", "campus_id", false),
	"checked_in_at":             metadata.TimeField("CheckedInAt", "checked_in_at"),
	"checked_out_at":            metadata.NullableTimeField("CheckedOutAt", "checked_out_at"),
	"full_name":                 metadata.StringField("FullName", "full_name", ""),
	"host_staff_id":             metadata.UUIDField("HostStaffID", "host_staff_id", true),
	"identity_document_file_id": metadata.UUIDField("IdentityDocumentFileID", "identity_document_file_id", true),
	"phone":                     metadata.NullableStringField("Phone", "phone"),
	"purpose":                   metadata.StringField("Purpose", "purpose", ""),
	"retention_until":           metadata.TimeField("RetentionUntil", "retention_until"),
	"school_id":                 metadata.UUIDField("SchoolID", "school_id", false),
	"status":                    metadata.EnumField("Status", "status", []string{"EXPECTED", "CHECKED_IN", "CHECKED_OUT", "DENIED"}),
	"version":                   metadata.BigIntField("Version", "version", false),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
