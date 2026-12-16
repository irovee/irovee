package publicationsnapshotitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "publication_snapshot_items"

var ResourceDefinition = metadata.BaseResource("PublicationSnapshotItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"publication_id":    metadata.UUIDField("PublicationID", "publication_id", false),
	"resource_type":     metadata.StringField("ResourceType", "resource_type", ""),
	"resource_id":       metadata.UUIDField("ResourceID", "resource_id", false),
	"resource_version":  metadata.BigIntField("ResourceVersion", "resource_version", false),
	"resource_checksum": metadata.StringField("ResourceChecksum", "resource_checksum", ""),
	"ordinal":           metadata.BigIntField("Ordinal", "ordinal", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
})
