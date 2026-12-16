package model

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "models"

var ResourceDefinition = metadata.BaseResource("Model", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"version_no":             metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"class_id":               metadata.UUIDField("ClassID", "class_id", false),
	"model_code":             metadata.StringField("ModelCode", "model_code", ""),
	"manufacturer_party_ref": metadata.UUIDField("ManufacturerPartyRef", "manufacturer_party_ref", true),
	"name":                   metadata.StringField("Name", "name", ""),
	"expected_life_months":   metadata.NullableIntField("ExpectedLifeMonths", "expected_life_months"),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
})
