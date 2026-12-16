package locationhistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "location_history"

var ResourceDefinition = metadata.BaseResource("LocationHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":              metadata.UUIDField("AssetID", "asset_id", false),
	"location_ref":          metadata.UUIDField("LocationRef", "location_ref", false),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"movement_reason":       metadata.StringField("MovementReason", "movement_reason", ""),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
})
