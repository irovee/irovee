package deeplinkbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "deep_link_bindings"

var ResourceDefinition = metadata.BaseResource("DeepLinkBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"association_document_ref": metadata.NullableStringField("AssociationDocumentRef", "association_document_ref"),
	"channel_type":             metadata.NullableStringField("ChannelType", "channel_type"),
	"deep_link_uri":            metadata.NullableStringField("DeepLinkUri", "deep_link_uri"),
	"effective_from":           metadata.NullableStringField("EffectiveFrom", "effective_from"),
	"effective_to":             metadata.NullableStringField("EffectiveTo", "effective_to"),
	"route_id":                 metadata.UUIDField("RouteID", "route_id", true),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
