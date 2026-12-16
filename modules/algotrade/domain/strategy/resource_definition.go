package strategy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "strategies"

var ResourceDefinition = metadata.BaseResource("Strategy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"data":          metadata.JSONField("Data", "data"),
	"description":   metadata.TextField("Description", "description"),
	"labels":        metadata.JSONField("Labels", "labels"),
	"metadata":      metadata.JSONField("Metadata", "metadata"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"strategy_kind": metadata.EnumField("StrategyKind", "strategy_kind", []string{"multi_leg"}),
	"created_by":    metadata.TextField("CreatedBy", "created_by"),
	"updated_by":    metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"owner_user_id": metadata.StringField("OwnerUserID", "owner_user_id", ""),
})
