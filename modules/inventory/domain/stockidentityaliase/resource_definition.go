package stockidentityaliase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "stock_identity_aliases"

var ResourceDefinition = metadata.BaseResource("StockIdentityAliase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"stock_identity_id": metadata.UUIDField("StockIdentityID", "stock_identity_id", false),
	"source_system":     metadata.StringField("SourceSystem", "source_system", ""),
	"external_identity": metadata.StringField("ExternalIdentity", "external_identity", ""),
	"valid_from":        metadata.TimeField("ValidFrom", "valid_from"),
	"valid_to":          metadata.NullableTimeField("ValidTo", "valid_to"),
	"status":            metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", true),
})
