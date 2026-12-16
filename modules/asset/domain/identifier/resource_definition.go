package identifier

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "identifiers"

var ResourceDefinition = metadata.BaseResource("Identifier", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"version_no":       metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":         metadata.UUIDField("AssetID", "asset_id", false),
	"identifier_type":  metadata.EnumField("IdentifierType", "identifier_type", []string{"serial", "tag", "barcode", "rfid", "external"}),
	"normalized_value": metadata.StringField("NormalizedValue", "normalized_value", ""),
	"issuer_ref":       metadata.NullableStringField("IssuerRef", "issuer_ref"),
	"is_primary":       metadata.BoolField("IsPrimary", "is_primary", "false"),
	"retired_at":       metadata.NullableTimeField("RetiredAt", "retired_at"),
})
