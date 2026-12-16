package savinggoal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saving_goals"

var ResourceDefinition = metadata.BaseResource("SavingGoal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"account_id":              metadata.NullableStringField("AccountID", "account_id"),
	"name":                    metadata.StringField("Name", "name", ""),
	"target_cents":            metadata.BigIntField("TargetCents", "target_cents", false),
	"saved_cents":             metadata.BigIntField("SavedCents", "saved_cents", false),
	"target_date":             metadata.NullableStringField("TargetDate", "target_date"),
	"priority":                metadata.StringField("Priority", "priority", ""),
	"auto_contribution_cents": metadata.BigIntField("AutoContributionCents", "auto_contribution_cents", false),
	"status":                  metadata.StringField("Status", "status", ""),
	"created_by":              metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":              metadata.NullableStringField("UpdatedBy", "updated_by"),
})
