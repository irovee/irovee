package billingplanlink

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "billing_plan_links"

var ResourceDefinition = metadata.BaseResource("BillingPlanLink", TableName, map[string]metadata.FieldDefinition{
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"tenant_id":       metadata.LegacyTenantField(false),
	"billing_plan_id": metadata.UUIDField("BillingPlanID", "billing_plan_id", true),
	"failure_code":    metadata.NullableStringField("FailureCode", "failure_code"),
	"reconciled_at":   metadata.NullableTimeField("ReconciledAt", "reconciled_at"),
	"result_digest":   metadata.NullableStringField("ResultDigest", "result_digest"),
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", false),
	"state":           metadata.EnumField("State", "state", []string{"pending", "materialized", "amended", "failed", "cancelled"}),
	"term_version_id": metadata.UUIDField("TermVersionID", "term_version_id", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
