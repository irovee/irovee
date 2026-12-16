package opportunity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "opportunities"

var ResourceDefinition = metadata.BaseResource("Opportunity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"account_id":          metadata.StringField("AccountID", "account_id", ""),
	"amount_minor":        metadata.BigIntField("AmountMinor", "amount_minor", false),
	"closed_at":           metadata.NullableTimeField("ClosedAt", "closed_at"),
	"code":                metadata.StringField("Code", "code", ""),
	"currency_code":       metadata.StringField("CurrencyCode", "currency_code", ""),
	"description":         metadata.TextField("Description", "description"),
	"expected_close_date": metadata.NullableTimeField("ExpectedCloseDate", "expected_close_date"),
	"lost_reason":         metadata.NullableStringField("LostReason", "lost_reason"),
	"name":                metadata.StringField("Name", "name", ""),
	"owner_id":            metadata.UUIDField("OwnerID", "owner_id", true),
	"pipeline_id":         metadata.StringField("PipelineID", "pipeline_id", ""),
	"probability":         metadata.NumericField("Probability", "probability", false),
	"revision":            metadata.BigIntField("Revision", "revision", false),
	"source_lead_id":      metadata.NullableStringField("SourceLeadID", "source_lead_id"),
	"stage_id":            metadata.StringField("StageID", "stage_id", ""),
	"status":              metadata.EnumField("Status", "status", []string{"open", "won", "lost", "cancelled", "archived"}),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"legal_entity_id":     metadata.TextField("LegalEntityID", "legal_entity_id"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":     metadata.UUIDField("OrganizationID", "organization_id", false),
})
