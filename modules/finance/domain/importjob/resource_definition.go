package importjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_jobs"

var ResourceDefinition = metadata.BaseResource("ImportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"format":      metadata.EnumField("Format", "format", []string{"csv", "json", "camt053", "mt940"}),
	"import_type": metadata.EnumField("ImportType", "import_type", []string{"legacy", "bank_statement", "exchange_rate", "budget", "journal"}),
	"options":     metadata.JSONField("Options", "options"),
	"result":      metadata.JSONField("Result", "result"),
	"source_ref":  metadata.StringField("SourceRef", "source_ref", ""),
	"status":      metadata.EnumField("Status", "status", []string{"pending", "validating", "ready", "importing", "completed", "failed", "cancelled"}),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":  metadata.StringField("UpdatedBy", "updated_by", ""),
})
