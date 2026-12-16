package contact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "contacts"

var ResourceDefinition = metadata.BaseResource("Contact", TableName, map[string]metadata.FieldDefinition{
	"email": metadata.StringField("Email", "email", "", "unique"),
	"name":  metadata.StringField("Name", "name", ""),
})
