package salepaymentmilestone

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sale_payment_milestones"

var ResourceDefinition = metadata.BaseResource("SalePaymentMilestone", TableName, map[string]metadata.FieldDefinition{
	"row_version":              metadata.BigIntField("RowVersion", "row_version", false),
	"tenant_id":                metadata.LegacyTenantField(false),
	"activation_mode":          metadata.EnumField("ActivationMode", "activation_mode", []string{"auto", "workflow"}),
	"amount":                   metadata.NumericField("Amount", "amount", true),
	"amount_type":              metadata.EnumField("AmountType", "amount_type", []string{"fixed", "percentage"}),
	"due_at":                   metadata.NullableTimeField("DueAt", "due_at"),
	"grace_days":               metadata.IntField("GraceDays", "grace_days", "0"),
	"name":                     metadata.StringField("Name", "name", ""),
	"percentage":               metadata.NumericField("Percentage", "percentage", true),
	"project_milestone_id":     metadata.UUIDField("ProjectMilestoneID", "project_milestone_id", true),
	"sequence_no":              metadata.IntField("SequenceNo", "sequence_no", ""),
	"term_version_id":          metadata.UUIDField("TermVersionID", "term_version_id", false),
	"trigger_type":             metadata.EnumField("TriggerType", "trigger_type", []string{"booking", "possession", "registration", "fixed_date", "construction_certified"}),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"trigger_certification_id": metadata.UUIDField("TriggerCertificationID", "trigger_certification_id", true),
	"trigger_evidence_sha256":  metadata.NullableStringField("TriggerEvidenceSha256", "trigger_evidence_sha256"),
	"trigger_source_event_id":  metadata.UUIDField("TriggerSourceEventID", "trigger_source_event_id", true),
	"trigger_state":            metadata.StringField("TriggerState", "trigger_state", ""),
	"triggered_at":             metadata.NullableTimeField("TriggeredAt", "triggered_at"),
})
