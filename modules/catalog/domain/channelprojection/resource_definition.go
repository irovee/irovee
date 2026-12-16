package channelprojection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "channel_projections"

var ResourceDefinition = metadata.BaseResource("ChannelProjection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                      metadata.LegacyTenantField(false),
	"active_catalog_version_id":      metadata.UUIDField("ActiveCatalogVersionID", "active_catalog_version_id", true),
	"active_publication_manifest_id": metadata.UUIDField("ActivePublicationManifestID", "active_publication_manifest_id", true),
	"catalog_id":                     metadata.UUIDField("CatalogID", "catalog_id", false),
	"channel_id":                     metadata.UUIDField("ChannelID", "channel_id", false),
	"row_version":                    metadata.BigIntField("RowVersion", "row_version", false),
	"status":                         metadata.EnumField("Status", "status", []string{"inactive", "publishing", "active", "failed", "rolling_back"}),
	"created_by":                     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
