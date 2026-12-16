package brokeraccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "broker_accounts"

var ResourceDefinition = metadata.BaseResource("BrokerAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"data":               metadata.JSONField("Data", "data"),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "disabled", "suspended", "archived"}),
	"created_by":         metadata.TextField("CreatedBy", "created_by"),
	"updated_by":         metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":         metadata.StringField("AccountID", "account_id", ""),
	"broker":             metadata.StringField("Broker", "broker", ""),
	"broker_account_ref": metadata.StringField("BrokerAccountRef", "broker_account_ref", ""),
	"display_name":       metadata.NullableStringField("DisplayName", "display_name"),
	"environment":        metadata.EnumField("Environment", "environment", []string{"paper", "sandbox", "live"}),
	"is_paper":           metadata.BoolField("IsPaper", "is_paper", "false"),
	"verified_at":        metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"owner_user_id":      metadata.UUIDField("OwnerUserID", "owner_user_id", false),
})
