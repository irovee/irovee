package portfolioversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolio_versions"

var ResourceDefinition = metadata.BaseResource("PortfolioVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"change_note":  metadata.TextField("ChangeNote", "change_note"),
	"config":       metadata.JSONField("Config", "config"),
	"portfolio_id": metadata.UUIDField("PortfolioID", "portfolio_id", false),
	"status":       metadata.EnumField("Status", "status", []string{"draft", "active", "archived"}),
	"version":      metadata.IntField("Version", "version", ""),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
