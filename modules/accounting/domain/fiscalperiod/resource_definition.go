package fiscalperiod

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fiscal_periods"

var ResourceDefinition = metadata.BaseResource("FiscalPeriod", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"code":          metadata.StringField("Code", "code", ""),
	"description":   metadata.TextField("Description", "description"),
	"effective_at":  metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
