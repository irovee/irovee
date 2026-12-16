package project

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "projects"

var ResourceDefinition = metadata.BaseResource("Project", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"application_id":          metadata.UUIDField("ApplicationID", "application_id", true),
	"description":             metadata.NullableStringField("Description", "description"),
	"handle":                  metadata.StringField("Handle", "handle", ""),
	"name":                    metadata.StringField("Name", "name", ""),
	"parent_domain":           metadata.NullableStringField("ParentDomain", "parent_domain"),
	"status":                  metadata.EnumField("Status", "status", []string{"draft", "active", "archived"}),
	"template_detached_at":    metadata.NullableTimeField("TemplateDetachedAt", "template_detached_at"),
	"template_digest":         metadata.NullableStringField("TemplateDigest", "template_digest"),
	"template_key":            metadata.NullableStringField("TemplateKey", "template_key"),
	"template_synced_digest":  metadata.NullableStringField("TemplateSyncedDigest", "template_synced_digest"),
	"template_synced_version": metadata.NullableStringField("TemplateSyncedVersion", "template_synced_version"),
	"template_version":        metadata.NullableStringField("TemplateVersion", "template_version"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	// legacy: carried-over workspace_tenant_id (descriptor/reference, not a scope discriminator).
	"workspace_tenant_id": metadata.LegacyCarried(metadata.UUIDField("WorkspaceTenantID", "workspace_tenant_id", true)),
})
