package schemadriftobservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "schema_drift_observations"

var ResourceDefinition = metadata.BaseResource("SchemaDriftObservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"app_id":          metadata.StringField("AppID", "app_id", ""),
	"binding_id":      metadata.StringField("BindingID", "binding_id", ""),
	"expected_digest": metadata.StringField("ExpectedDigest", "expected_digest", ""),
	"observed_digest": metadata.StringField("ObservedDigest", "observed_digest", ""),
	"classification":  metadata.EnumField("Classification", "classification", []string{"none", "additive", "conflicting", "destructive"}),
	"details_json":    metadata.JSONField("DetailsJson", "details_json"),
	"observed_at":     metadata.TimeField("ObservedAt", "observed_at"),
	"environment_key": metadata.StringField("EnvironmentKey", "environment_key", ""),
})
