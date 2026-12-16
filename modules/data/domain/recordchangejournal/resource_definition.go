package recordchangejournal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "record_change_journal"

var ResourceDefinition = metadata.BaseResource("RecordChangeJournal", TableName, map[string]metadata.FieldDefinition{
	"sequence_id":        metadata.BigIntField("SequenceID", "sequence_id", true),
	"legacy_id":          metadata.StringField("LegacyID", "legacy_id", ""),
	"tenant_id":          metadata.LegacyTenantField(false),
	"app_id":             metadata.StringField("AppID", "app_id", ""),
	"environment_key":    metadata.StringField("EnvironmentKey", "environment_key", ""),
	"cutover_id":         metadata.StringField("CutoverID", "cutover_id", ""),
	"object_key":         metadata.StringField("ObjectKey", "object_key", ""),
	"record_id":          metadata.StringField("RecordID", "record_id", ""),
	"operation":          metadata.EnumField("Operation", "operation", []string{"create", "update", "delete"}),
	"definition_version": metadata.IntField("DefinitionVersion", "definition_version", ""),
	"record_version":     metadata.BigIntField("RecordVersion", "record_version", false),
	"values_json":        metadata.JSONField("ValuesJson", "values_json"),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"actor_ref":          metadata.StringField("ActorRef", "actor_ref", ""),
	"record_created_at":  metadata.TimeField("RecordCreatedAt", "record_created_at"),
	"record_updated_at":  metadata.TimeField("RecordUpdatedAt", "record_updated_at"),
	"occurred_at":        metadata.TimeField("OccurredAt", "occurred_at"),
})
