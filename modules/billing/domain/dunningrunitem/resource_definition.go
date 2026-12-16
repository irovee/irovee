package dunningrunitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dunning_run_items"

var ResourceDefinition = metadata.BaseResource("DunningRunItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"run_id":                   metadata.UUIDField("RunID", "run_id", false),
	"billing_account_ref":      metadata.StringField("BillingAccountRef", "billing_account_ref", ""),
	"invoice_id":               metadata.UUIDField("InvoiceID", "invoice_id", false),
	"overdue_days":             metadata.IntField("OverdueDays", "overdue_days", ""),
	"amount_due_minor":         metadata.BigIntField("AmountDueMinor", "amount_due_minor", false),
	"action_status":            metadata.StringField("ActionStatus", "action_status", ""),
	"workflow_request_ref":     metadata.NullableStringField("WorkflowRequestRef", "workflow_request_ref"),
	"notification_request_ref": metadata.NullableStringField("NotificationRequestRef", "notification_request_ref"),
	"action_digest":            metadata.StringField("ActionDigest", "action_digest", ""),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
})
