package investoreligibilityref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "investor_eligibility_refs"

var ResourceDefinition = metadata.BaseResource("InvestorEligibilityRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"asset_id":     metadata.UUIDField("AssetID", "asset_id", false),
	"decision_ref": metadata.NullableStringField("DecisionRef", "decision_ref"),
	"holder_ref":   metadata.StringField("HolderRef", "holder_ref", ""),
	"kyc_status":   metadata.EnumField("KycStatus", "kyc_status", []string{"pending", "verified", "rejected"}),
	"row_version":  metadata.BigIntField("RowVersion", "row_version", false),
	"status":       metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"valid_until":  metadata.TimeField("ValidUntil", "valid_until"),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
