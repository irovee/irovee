package fractionalpropcase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cases"

var ResourceDefinition = metadata.BaseResource("FractionalpropCase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"asset_id":    metadata.UUIDField("AssetID", "asset_id", false),
	"description": metadata.TextField("Description", "description"),
	"kind":        metadata.EnumField("Kind", "kind", []string{"discrepancy", "dispute", "refund", "other"}),
	"resolution":  metadata.NullableStringField("Resolution", "resolution"),
	"row_version": metadata.BigIntField("RowVersion", "row_version", false),
	"status":      metadata.EnumField("Status", "status", []string{"open", "in_review", "resolved", "closed"}),
	"subject":     metadata.StringField("Subject", "subject", ""),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
