package journalentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journal_entries"

var ResourceDefinition = metadata.BaseResource("JournalEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"code":          metadata.StringField("Code", "code", ""),
	"description":   metadata.TextField("Description", "description"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
