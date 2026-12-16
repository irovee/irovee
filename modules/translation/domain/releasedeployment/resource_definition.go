package releasedeployment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "release_deployments"

var ResourceDefinition = metadata.BaseResource("ReleaseDeployment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"release_id":                metadata.StringField("ReleaseID", "release_id", ""),
	"environment_id":            metadata.NullableStringField("EnvironmentID", "environment_id"),
	"artifact_distribution_ref": metadata.NullableStringField("ArtifactDistributionRef", "artifact_distribution_ref"),
	"deployment_number":         metadata.IntField("DeploymentNumber", "deployment_number", "1"),
	"strategy":                  metadata.StringField("Strategy", "strategy", ""),
	"requested_by":              metadata.NullableStringField("RequestedBy", "requested_by"),
	"requested_at":              metadata.TimeField("RequestedAt", "requested_at"),
	"started_at":                metadata.NullableTimeField("StartedAt", "started_at"),
	"completed_at":              metadata.NullableTimeField("CompletedAt", "completed_at"),
	"outcome":                   metadata.NullableStringField("Outcome", "outcome"),
	"previous_deployment_id":    metadata.NullableStringField("PreviousDeploymentID", "previous_deployment_id"),
	"status":                    metadata.StringField("Status", "status", ""),
})
