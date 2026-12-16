package warranty

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "warranties"

var ResourceDefinition = metadata.BaseResource("Warranty", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"version_no":    metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":      metadata.UUIDField("AssetID", "asset_id", false),
	"provider_ref":  metadata.UUIDField("ProviderRef", "provider_ref", false),
	"contract_ref":  metadata.StringField("ContractRef", "contract_ref", ""),
	"coverage_from": metadata.TimeField("CoverageFrom", "coverage_from"),
	"coverage_to":   metadata.TimeField("CoverageTo", "coverage_to"),
	"status":        metadata.EnumField("Status", "status", []string{"active", "expired", "cancelled"}),
})
