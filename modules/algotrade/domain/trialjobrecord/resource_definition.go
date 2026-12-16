package trialjobrecord

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trial_job_records"

var ResourceDefinition = metadata.BaseResource("TrialJobRecord", TableName, map[string]metadata.FieldDefinition{
	"job_id":       metadata.NullableStringField("JobID", "job_id"),
	"completed_at": metadata.NullableTimeField("CompletedAt", "completed_at"),
	"status":       metadata.StringField("Status", "status", ""),
	"requested_by": metadata.StringField("RequestedBy", "requested_by", ""),
	"request":      metadata.JSONField("Request", "request"),
	"pins":         metadata.JSONField("Pins", "pins"),
	"result":       metadata.JSONField("Result", "result"),
	"error":        metadata.TextField("Error", "error"),
	"kind":         metadata.StringField("Kind", "kind", ""),
})
