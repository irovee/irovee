package payrollrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payroll_runs"

var ResourceDefinition = metadata.BaseResource("PayrollRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"amount":        metadata.NumericField("Amount", "amount", false),
	"code":          metadata.StringField("Code", "code", ""),
	"description":   metadata.TextField("Description", "description"),
	"effective_at":  metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
