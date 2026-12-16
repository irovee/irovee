package cardpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "card_policies"

var ResourceDefinition = metadata.BaseResource("CardPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(true),
	"mode":              metadata.EnumField("Mode", "mode", []string{"any_card", "verified_only"}),
	"allowed_methods":   metadata.TextField("AllowedMethods", "allowed_methods"),
	"default_method":    metadata.StringField("DefaultMethod", "default_method", ""),
	"strict_name_match": metadata.BoolField("StrictNameMatch", "strict_name_match", "true"),
})
