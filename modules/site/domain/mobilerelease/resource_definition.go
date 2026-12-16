package mobilerelease

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_releases"

var ResourceDefinition = metadata.BaseResource("MobileRelease", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"manifest":        metadata.JSONField("Manifest", "manifest"),
	"minimum_runtime": metadata.StringField("MinimumRuntime", "minimum_runtime", ""),
	"mobile_app_id":   metadata.StringField("MobileAppID", "mobile_app_id", ""),
	"published_at":    metadata.TimeField("PublishedAt", "published_at"),
	"release_number":  metadata.IntField("ReleaseNumber", "release_number", ""),
	"schema_version":  metadata.StringField("SchemaVersion", "schema_version", ""),
	"status":          metadata.EnumField("Status", "status", []string{"published", "superseded", "withdrawn"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
