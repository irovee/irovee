package messageattachmentref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "message_attachment_refs"

var ResourceDefinition = metadata.BaseResource("MessageAttachmentRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"message_id":           metadata.UUIDField("MessageID", "message_id", false),
	"document_ref":         metadata.StringField("DocumentRef", "document_ref", ""),
	"document_version_ref": metadata.StringField("DocumentVersionRef", "document_version_ref", ""),
	"purpose":              metadata.StringField("Purpose", "purpose", ""),
	"version":              metadata.BigIntField("Version", "version", false),
})
