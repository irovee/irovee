package testrecipient

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "test_recipients"

var ResourceDefinition = metadata.BaseResource("TestRecipient", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	"added_by":  metadata.StringField("AddedBy", "added_by", ""),
	"email":     metadata.StringField("Email", "email", ""),
})
