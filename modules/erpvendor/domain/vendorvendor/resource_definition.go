package vendorvendor

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "vendor_vendors"

var ResourceDefinition = metadata.BaseResource("VendorVendor", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"code":          metadata.StringField("Code", "code", ""),
	"description":   metadata.TextField("Description", "description"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
