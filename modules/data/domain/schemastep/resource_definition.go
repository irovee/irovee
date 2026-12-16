package schemastep

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "schema_steps"

var ResourceDefinition = metadata.BaseResource("SchemaStep", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"schema_release_id": metadata.StringField("SchemaReleaseID", "schema_release_id", ""),
	"sequence":          metadata.IntField("Sequence", "sequence", ""),
	"operation":         metadata.StringField("Operation", "operation", ""),
	"object_key":        metadata.NullableStringField("ObjectKey", "object_key"),
	"sql_digest":        metadata.StringField("SqlDigest", "sql_digest", ""),
	"reversible":        metadata.BoolField("Reversible", "reversible", "true"),
	"state":             metadata.EnumField("State", "state", []string{"pending", "running", "succeeded", "failed", "skipped"}),
	"error_code":        metadata.NullableStringField("ErrorCode", "error_code"),
	"completed_at":      metadata.NullableTimeField("CompletedAt", "completed_at"),
})
