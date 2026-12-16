package brandprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "brand_profiles"

var ResourceDefinition = metadata.BaseResource("BrandProfile", TableName, map[string]metadata.FieldDefinition{
	"scope_type":           metadata.TextField("ScopeType", "scope_type"),
	"scope_ref":            metadata.TextField("ScopeRef", "scope_ref"),
	"draft_version_id":     metadata.UUIDField("DraftVersionID", "draft_version_id", true),
	"published_version_id": metadata.UUIDField("PublishedVersionID", "published_version_id", true),
	"created_by":           metadata.TextField("CreatedBy", "created_by"),
	"updated_by":           metadata.TextField("UpdatedBy", "updated_by"),
})
