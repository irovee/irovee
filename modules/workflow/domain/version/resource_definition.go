package version

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "versions"

var ResourceDefinition = metadata.BaseResource("Version", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"definition_id":     metadata.StringField("DefinitionID", "definition_id", ""),
	"version":           metadata.IntField("Version", "version", ""),
	"revision":          metadata.IntField("Revision", "revision", "1"),
	"status":            metadata.StringField("Status", "status", ""),
	"bpmn_xml":          metadata.TextField("BpmnXml", "bpmn_xml"),
	"compiled_spec":     metadata.JSONField("CompiledSpec", "compiled_spec"),
	"validation_report": metadata.JSONField("ValidationReport", "validation_report"),
	"checksum":          metadata.StringField("Checksum", "checksum", ""),
	"change_note":       metadata.TextField("ChangeNote", "change_note"),
	"published_by":      metadata.NullableStringField("PublishedBy", "published_by"),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
