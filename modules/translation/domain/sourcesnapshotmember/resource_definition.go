package sourcesnapshotmember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "source_snapshot_members"

var ResourceDefinition = metadata.BaseResource("SourceSnapshotMember", TableName, map[string]metadata.FieldDefinition{
	"snapshot_id":        metadata.StringField("SnapshotID", "snapshot_id", ""),
	"source_revision_id": metadata.StringField("SourceRevisionID", "source_revision_id", ""),
	"namespace_id":       metadata.NullableStringField("NamespaceID", "namespace_id"),
	"stable_key":         metadata.StringField("StableKey", "stable_key", ""),
	"source_hash":        metadata.StringField("SourceHash", "source_hash", ""),
})
