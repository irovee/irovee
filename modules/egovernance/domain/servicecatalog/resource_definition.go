package servicecatalog

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "service_catalog"

var ResourceDefinition = metadata.BaseResource("ServiceCatalog", TableName, map[string]metadata.FieldDefinition{
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":   metadata.LegacyTenantField(false),
	"code":        metadata.StringField("Code", "code", ""),
	"name":        metadata.StringField("Name", "name", ""),
	"category":    metadata.NullableStringField("Category", "category"),
	"description": metadata.NullableStringField("Description", "description"),
	"department":  metadata.NullableStringField("Department", "department"),
	"sla_hours":   metadata.BigIntField("SlaHours", "sla_hours", false),
	"fee_cents":   metadata.BigIntField("FeeCents", "fee_cents", false),
	"eligibility": metadata.NullableStringField("Eligibility", "eligibility"),
	"status":      metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
})
