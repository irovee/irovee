package contact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "contacts"

var ResourceDefinition = metadata.BaseResource("Contact", TableName, map[string]metadata.FieldDefinition{
	"code":       metadata.StringField("Code", "code", ""),
	"company_id": metadata.UUIDField("CompanyID", "company_id", true),
	"email":      metadata.StringField("Email", "email", ""),
	"first_name": metadata.StringField("FirstName", "first_name", ""),
	"job_title":  metadata.StringField("JobTitle", "job_title", ""),
	"last_name":  metadata.StringField("LastName", "last_name", ""),
	"phone":      metadata.StringField("Phone", "phone", ""),
	"status":     metadata.EnumField("Status", "status", []string{"active", "inactive", "anonymized", "archived"}),
})
