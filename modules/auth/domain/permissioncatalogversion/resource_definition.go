package permissioncatalogversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "permission_catalog_versions"

var ResourceDefinition = metadata.BaseResource("PermissionCatalogVersion", TableName, map[string]metadata.FieldDefinition{
	"app_id":          metadata.UUIDField("AppID", "app_id", false),
	"version":         metadata.StringField("Version", "version", ""),
	"permissions":     metadata.JSONField("Permissions", "permissions"),
	"source":          metadata.StringField("Source", "source", ""),
	"source_revision": metadata.StringField("SourceRevision", "source_revision", ""),
	"actor_id":        metadata.StringField("ActorID", "actor_id", ""),
	"reason":          metadata.StringField("Reason", "reason", ""),
})
