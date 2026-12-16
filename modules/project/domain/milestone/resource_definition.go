package milestone

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "milestones"

var ResourceDefinition = metadata.BaseResource("Milestone", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                      metadata.LegacyTenantField(false),
	"code":                           metadata.StringField("Code", "code", ""),
	"description":                    metadata.TextField("Description", "description"),
	"effective_at":                   metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"metadata_json":                  metadata.JSONField("MetadataJson", "metadata_json"),
	"name":                           metadata.StringField("Name", "name", ""),
	"status":                         metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived", "certified", "reversed"}),
	"deleted_at":                     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":                     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                     metadata.StringField("UpdatedBy", "updated_by", ""),
	"certification_version":          metadata.IntField("CertificationVersion", "certification_version", "0"),
	"current_certification_event_id": metadata.UUIDField("CurrentCertificationEventID", "current_certification_event_id", true),
	"project_id":                     metadata.UUIDField("ProjectID", "project_id", false),
})
