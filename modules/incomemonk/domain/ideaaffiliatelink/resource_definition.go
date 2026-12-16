package ideaaffiliatelink

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_affiliate_links"

var ResourceDefinition = metadata.BaseResource("IdeaAffiliateLink", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"active":          metadata.BoolField("Active", "active", "true"),
	"disclosure_text": metadata.TextField("DisclosureText", "disclosure_text"),
	"idea_id":         metadata.StringField("IdeaID", "idea_id", ""),
	"label":           metadata.StringField("Label", "label", ""),
	// legacy: carried-over partner_name (descriptor/reference, not a scope discriminator).
	"partner_name": metadata.LegacyCarried(metadata.NullableStringField("PartnerName", "partner_name")),
	"url":          metadata.StringField("Url", "url", ""),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":   metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":   metadata.StringField("UpdatedBy", "updated_by", ""),
})
