package translationsnapshotmember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_snapshot_members"

var ResourceDefinition = metadata.BaseResource("TranslationSnapshotMember", TableName, map[string]metadata.FieldDefinition{
	"snapshot_id":             metadata.StringField("SnapshotID", "snapshot_id", ""),
	"translation_unit_id":     metadata.StringField("TranslationUnitID", "translation_unit_id", ""),
	"translation_revision_id": metadata.StringField("TranslationRevisionID", "translation_revision_id", ""),
	"source_revision_id":      metadata.StringField("SourceRevisionID", "source_revision_id", ""),
	"normalized_hash":         metadata.StringField("NormalizedHash", "normalized_hash", ""),
})
