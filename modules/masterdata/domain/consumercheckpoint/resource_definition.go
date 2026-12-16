package consumercheckpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "consumer_checkpoints"

var ResourceDefinition = metadata.BaseResource("ConsumerCheckpoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"consumer_ref":          metadata.StringField("ConsumerRef", "consumer_ref", ""),
	"domain_code":           metadata.StringField("DomainCode", "domain_code", ""),
	"publication_id":        metadata.UUIDField("PublicationID", "publication_id", false),
	"publication_checksum":  metadata.StringField("PublicationChecksum", "publication_checksum", ""),
	"acknowledged_at":       metadata.TimeField("AcknowledgedAt", "acknowledged_at"),
	"reconciliation_status": metadata.EnumField("ReconciliationStatus", "reconciliation_status", []string{"PENDING", "MATCHED", "DIVERGED", "FAILED"}),
	"reconciliation_digest": metadata.NullableStringField("ReconciliationDigest", "reconciliation_digest"),
	"last_error_code":       metadata.NullableStringField("LastErrorCode", "last_error_code"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
})
