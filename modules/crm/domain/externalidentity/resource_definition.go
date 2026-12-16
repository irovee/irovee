package externalidentity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "external_identities"

var ResourceDefinition = metadata.BaseResource("ExternalIdentity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"crm_entity_id":        metadata.StringField("CrmEntityID", "crm_entity_id", ""),
	"provider":             metadata.StringField("Provider", "provider", ""),
	"external_object_type": metadata.StringField("ExternalObjectType", "external_object_type", ""),
	"external_id":          metadata.StringField("ExternalID", "external_id", ""),
	"external_url":         metadata.NullableStringField("ExternalUrl", "external_url"),
	"first_seen_at":        metadata.TimeField("FirstSeenAt", "first_seen_at"),
	"last_seen_at":         metadata.NullableTimeField("LastSeenAt", "last_seen_at"),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "STALE", "DELETED", "ARCHIVED"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
