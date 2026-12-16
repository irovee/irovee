package separationtype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "separation_types"

var ResourceDefinition = metadata.BaseResource("SeparationType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"allow_notice_period_recovery":  metadata.BoolField("AllowNoticePeriodRecovery", "allow_notice_period_recovery", "false"),
	"allow_notice_period_waiver":    metadata.BoolField("AllowNoticePeriodWaiver", "allow_notice_period_waiver", "false"),
	"allow_rehire_decision":         metadata.BoolField("AllowRehireDecision", "allow_rehire_decision", "true"),
	"allow_withdrawal":              metadata.BoolField("AllowWithdrawal", "allow_withdrawal", "true"),
	"category":                      metadata.EnumField("Category", "category", []string{"voluntary", "involuntary", "natural_end", "internal_transfer", "other"}),
	"code":                          metadata.StringField("Code", "code", ""),
	"default_rehire_eligibility_id": metadata.UUIDField("DefaultRehireEligibilityID", "default_rehire_eligibility_id", true),
	"description":                   metadata.TextField("Description", "description"),
	"display_order":                 metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":                metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                  metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"initiator_type":                metadata.EnumField("InitiatorType", "initiator_type", []string{"employee", "manager", "hr", "system", "multiple"}),
	"name":                          metadata.StringField("Name", "name", ""),
	"requires_approval":             metadata.BoolField("RequiresApproval", "requires_approval", "true"),
	"requires_clearance":            metadata.BoolField("RequiresClearance", "requires_clearance", "true"),
	"requires_comments":             metadata.BoolField("RequiresComments", "requires_comments", "false"),
	"requires_document":             metadata.BoolField("RequiresDocument", "requires_document", "false"),
	"requires_exit_interview":       metadata.BoolField("RequiresExitInterview", "requires_exit_interview", "false"),
	"requires_final_settlement":     metadata.BoolField("RequiresFinalSettlement", "requires_final_settlement", "true"),
	"requires_last_working_date":    metadata.BoolField("RequiresLastWorkingDate", "requires_last_working_date", "true"),
	"requires_notice_period":        metadata.BoolField("RequiresNoticePeriod", "requires_notice_period", "true"),
	"requires_reason":               metadata.BoolField("RequiresReason", "requires_reason", "true"),
	"status":                        metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"workflow_key":                  metadata.NullableStringField("WorkflowKey", "workflow_key"),
	"created_by":                    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
