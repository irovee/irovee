package indexconstituent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "index_constituents"

var ResourceDefinition = metadata.BaseResource("IndexConstituent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"name":         metadata.StringField("Name", "name", ""),
	"revision_sha": metadata.StringField("RevisionSha", "revision_sha", ""),
	"symbols":      metadata.JSONField("Symbols", "symbols"),
	"source_url":   metadata.TextField("SourceUrl", "source_url"),
	"received_at":  metadata.NullableTimeField("ReceivedAt", "received_at"),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
