package reversal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reversals"

var ResourceDefinition = metadata.BaseResource("Reversal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"command_id":     metadata.UUIDField("CommandID", "command_id", false),
	"transaction_id": metadata.UUIDField("TransactionID", "transaction_id", false),
	"source_module":  metadata.StringField("SourceModule", "source_module", ""),
	"source_id":      metadata.StringField("SourceID", "source_id", ""),
	"source_version": metadata.BigIntField("SourceVersion", "source_version", false),
	"reason_code":    metadata.StringField("ReasonCode", "reason_code", ""),
	"reversed_at":    metadata.TimeField("ReversedAt", "reversed_at"),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
})
