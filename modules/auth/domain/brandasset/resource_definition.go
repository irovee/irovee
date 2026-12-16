package brandasset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "brand_assets"

var ResourceDefinition = metadata.BaseResource("BrandAsset", TableName, map[string]metadata.FieldDefinition{
	"scope_type":   metadata.TextField("ScopeType", "scope_type"),
	"scope_ref":    metadata.TextField("ScopeRef", "scope_ref"),
	"kind":         metadata.TextField("Kind", "kind"),
	"storage_key":  metadata.TextField("StorageKey", "storage_key"),
	"media_type":   metadata.TextField("MediaType", "media_type"),
	"content_hash": metadata.TextField("ContentHash", "content_hash"),
	"size_bytes":   metadata.BigIntField("SizeBytes", "size_bytes", false),
	"status":       metadata.TextField("Status", "status"),
	"created_by":   metadata.TextField("CreatedBy", "created_by"),
	"updated_by":   metadata.TextField("UpdatedBy", "updated_by"),
})
