package partnercompensation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_compensations"

var ResourceDefinition = metadata.BaseResource("PartnerCompensation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"compensated_at":  metadata.TimeField("CompensatedAt", "compensated_at"),
	"evidence":        metadata.JSONField("Evidence", "evidence"),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"operation_id":    metadata.UUIDField("OperationID", "operation_id", false),
	"reason":          metadata.StringField("Reason", "reason", ""),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
