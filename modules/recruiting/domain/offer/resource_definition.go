package offer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "offers"

var ResourceDefinition = metadata.BaseResource("Offer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"application_id": metadata.StringField("ApplicationID", "application_id", ""),
	"currency":       metadata.StringField("Currency", "currency", ""),
	"joining_date":   metadata.NullableTimeField("JoiningDate", "joining_date"),
	"metadata_json":  metadata.JSONField("MetadataJson", "metadata_json"),
	"offer_number":   metadata.StringField("OfferNumber", "offer_number", ""),
	"responded_at":   metadata.NullableTimeField("RespondedAt", "responded_at"),
	"salary_amount":  metadata.NullableIntField("SalaryAmount", "salary_amount"),
	"sent_at":        metadata.NullableTimeField("SentAt", "sent_at"),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "sent", "accepted", "declined", "expired", "withdrawn", "archived"}),
	"terms":          metadata.TextField("Terms", "terms"),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
