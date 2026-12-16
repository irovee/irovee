package recordlink

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "record_links"

var ResourceDefinition = metadata.BaseResource("RecordLink", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"app_id":            metadata.StringField("AppID", "app_id", ""),
	"relationship_key":  metadata.StringField("RelationshipKey", "relationship_key", ""),
	"source_object_key": metadata.StringField("SourceObjectKey", "source_object_key", ""),
	"source_record_id":  metadata.StringField("SourceRecordID", "source_record_id", ""),
	"target_object_key": metadata.StringField("TargetObjectKey", "target_object_key", ""),
	"target_record_id":  metadata.StringField("TargetRecordID", "target_record_id", ""),
	"environment_key":   metadata.StringField("EnvironmentKey", "environment_key", ""),
})
