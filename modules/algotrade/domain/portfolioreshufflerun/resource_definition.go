package portfolioreshufflerun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolio_reshuffle_runs"

var ResourceDefinition = metadata.BaseResource("PortfolioReshuffleRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"portfolio_id": metadata.UUIDField("PortfolioID", "portfolio_id", false),
	"version":      metadata.IntField("Version", "version", ""),
	"session_date": metadata.TimeField("SessionDate", "session_date"),
	"status":       metadata.EnumField("Status", "status", []string{"claimed", "done", "failed", "skipped"}),
	"decided_at":   metadata.NullableTimeField("DecidedAt", "decided_at"),
	"inputs_hash":  metadata.StringField("InputsHash", "inputs_hash", ""),
	"summary":      metadata.JSONField("Summary", "summary"),
	"error":        metadata.TextField("Error", "error"),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
