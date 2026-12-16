package acmecacheentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "acme_cache_entries"

var ResourceDefinition = metadata.BaseResource("AcmeCacheEntry", TableName, map[string]metadata.FieldDefinition{
	"cache_key":  metadata.NullableStringField("CacheKey", "cache_key"),
	"envelope":   metadata.TextField("Envelope", "envelope"),
	"created_by": metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by": metadata.StringField("UpdatedBy", "updated_by", ""),
})
