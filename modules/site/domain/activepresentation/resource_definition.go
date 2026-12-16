package activepresentation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "active_presentations"

var ResourceDefinition = metadata.BaseResource("ActivePresentation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"presentation_version_id": metadata.UUIDField("PresentationVersionID", "presentation_version_id", false),
	"site_id":                 metadata.UUIDField("SiteID", "site_id", false),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
