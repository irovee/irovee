package campaigncontent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "campaign_contents"

var ResourceDefinition = metadata.BaseResource("CampaignContent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"campaign_id":  metadata.StringField("CampaignID", "campaign_id", ""),
	"html":         metadata.TextField("Html", "html"),
	"text":         metadata.TextField("Text", "text"),
	"json":         metadata.JSONField("Json", "json"),
	"preview_text": metadata.TextField("PreviewText", "preview_text"),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
})
