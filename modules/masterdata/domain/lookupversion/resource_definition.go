package lookupversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lookup_versions"

var ResourceDefinition = metadata.BaseResource("LookupVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"lookup_id":      metadata.UUIDField("LookupID", "lookup_id", false),
	"version_number": metadata.IntField("VersionNumber", "version_number", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":   metadata.UUIDField("PublishedBy", "published_by", true),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
})
