package messagedescription

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "message_descriptions"

var ResourceDefinition = metadata.BaseResource("MessageDescription", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"message_key_id":       metadata.StringField("MessageKeyID", "message_key_id", ""),
	"locale_id":            metadata.StringField("LocaleID", "locale_id", ""),
	"description":          metadata.TextField("Description", "description"),
	"examples_document_id": metadata.NullableStringField("ExamplesDocumentID", "examples_document_id"),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
