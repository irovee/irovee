package requesterref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "requester_refs"

var ResourceDefinition = metadata.BaseResource("RequesterRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"party_ref":         metadata.StringField("PartyRef", "party_ref", ""),
	"display_name":      metadata.NullableStringField("DisplayName", "display_name"),
	"preferred_channel": metadata.NullableStringField("PreferredChannel", "preferred_channel"),
	"contact_token":     metadata.NullableStringField("ContactToken", "contact_token"),
	"version":           metadata.BigIntField("Version", "version", false),
})
