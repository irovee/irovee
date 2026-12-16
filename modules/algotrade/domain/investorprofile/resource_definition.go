package investorprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "investor_profiles"

var ResourceDefinition = metadata.BaseResource("InvestorProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"account_id":      metadata.NullableStringField("AccountID", "account_id"),
	"base_currency":   metadata.StringField("BaseCurrency", "base_currency", ""),
	"consent_status":  metadata.EnumField("ConsentStatus", "consent_status", []string{"pending", "accepted", "withdrawn", "expired"}),
	"data":            metadata.JSONField("Data", "data"),
	"investor_type":   metadata.EnumField("InvestorType", "investor_type", []string{"individual", "joint", "institutional"}),
	"name":            metadata.StringField("Name", "name", ""),
	"owner_user_id":   metadata.StringField("OwnerUserID", "owner_user_id", ""),
	"profile_version": metadata.IntField("ProfileVersion", "profile_version", "1"),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "suspended", "archived"}),
	"valid_until":     metadata.NullableTimeField("ValidUntil", "valid_until"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
