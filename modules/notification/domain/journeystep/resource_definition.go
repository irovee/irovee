package journeystep

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journey_steps"

var ResourceDefinition = metadata.BaseResource("JourneyStep", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"journey_id":    metadata.StringField("JourneyID", "journey_id", ""),
	"name":          metadata.StringField("Name", "name", ""),
	"step_type":     metadata.StringField("StepType", "step_type", ""),
	"config":        metadata.JSONField("Config", "config"),
	"position":      metadata.IntField("Position", "position", "0"),
	"delay_seconds": metadata.IntField("DelaySeconds", "delay_seconds", "0"),
	"next_step_id":  metadata.NullableStringField("NextStepID", "next_step_id"),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
})
