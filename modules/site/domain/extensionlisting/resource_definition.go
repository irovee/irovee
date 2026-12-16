package extensionlisting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extension_listings"

var ResourceDefinition = metadata.BaseResource("ExtensionListing", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"category":                 metadata.NullableStringField("Category", "category"),
	"description":              metadata.TextField("Description", "description"),
	"display_name":             metadata.StringField("DisplayName", "display_name", ""),
	"extension_key":            metadata.StringField("ExtensionKey", "extension_key", ""),
	"icon_ref":                 metadata.NullableStringField("IconRef", "icon_ref"),
	"latest_published_version": metadata.NullableStringField("LatestPublishedVersion", "latest_published_version"),
	"publisher_id":             metadata.StringField("PublisherID", "publisher_id", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"draft", "active", "suspended", "deprecated"}),
	"summary":                  metadata.NullableStringField("Summary", "summary"),
	"visibility":               metadata.EnumField("Visibility", "visibility", []string{"private", "unlisted", "public"}),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
})
