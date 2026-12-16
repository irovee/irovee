package rehireeligibility

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "rehire_eligibilities"

var ResourceDefinition = metadata.BaseResource("RehireEligibility", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"allow_override":                metadata.BoolField("AllowOverride", "allow_override", "false"),
	"code":                          metadata.StringField("Code", "code", ""),
	"description":                   metadata.TextField("Description", "description"),
	"display_order":                 metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":                metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                  metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"name":                          metadata.StringField("Name", "name", ""),
	"permits_rehire":                metadata.BoolField("PermitsRehire", "permits_rehire", ""),
	"requires_approval_on_override": metadata.BoolField("RequiresApprovalOnOverride", "requires_approval_on_override", "true"),
	"requires_comments":             metadata.BoolField("RequiresComments", "requires_comments", "false"),
	"requires_review":               metadata.BoolField("RequiresReview", "requires_review", "false"),
	"status":                        metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"version":                       metadata.BigIntField("Version", "version", false),
	"waiting_period_days":           metadata.NullableIntField("WaitingPeriodDays", "waiting_period_days"),
	"created_by":                    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
