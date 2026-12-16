package company

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "companies"

var ResourceDefinition = metadata.BaseResource("Company", TableName, map[string]metadata.FieldDefinition{
	"code":   metadata.StringField("Code", "code", ""),
	"email":  metadata.StringField("Email", "email", ""),
	"name":   metadata.StringField("Name", "name", ""),
	"phone":  metadata.StringField("Phone", "phone", ""),
	"status": metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
})
