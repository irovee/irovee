package egovcapturesegment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_capture_segments"

var ResourceDefinition = metadata.BaseResource("EgovCaptureSegment", TableName, map[string]metadata.FieldDefinition{
	"session_id":           metadata.UUIDField("SessionID", "session_id", false),
	"ordinal":              metadata.IntField("Ordinal", "ordinal", ""),
	"document_version_ref": metadata.TextField("DocumentVersionRef", "document_version_ref"),
	"sha256":               metadata.StringField("Sha256", "sha256", ""),
	"byte_length":          metadata.BigIntField("ByteLength", "byte_length", false),
	"captured_started_at":  metadata.NullableTimeField("CapturedStartedAt", "captured_started_at"),
	"captured_ended_at":    metadata.NullableTimeField("CapturedEndedAt", "captured_ended_at"),
	"location_evidence":    metadata.JSONField("LocationEvidence", "location_evidence"),
	"sensor_evidence":      metadata.JSONField("SensorEvidence", "sensor_evidence"),
	"received_at":          metadata.TimeField("ReceivedAt", "received_at"),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":           metadata.TextField("CreatedBy", "created_by"),
	"updated_by":           metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":            metadata.LegacyTenantField(false),
})
