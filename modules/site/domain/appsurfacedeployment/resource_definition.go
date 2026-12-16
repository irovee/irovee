package appsurfacedeployment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_surface_deployments"

var ResourceDefinition = metadata.BaseResource("AppSurfaceDeployment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"site_id":             metadata.StringField("SiteID", "site_id", ""),
	"environment_id":      metadata.StringField("EnvironmentID", "environment_id", ""),
	"deployment_id":       metadata.StringField("DeploymentID", "deployment_id", ""),
	"surface_key":         metadata.EnumField("SurfaceKey", "surface_key", []string{"backend", "customer_web", "admin_web", "customer_mobile"}),
	"artifact_digest":     metadata.StringField("ArtifactDigest", "artifact_digest", ""),
	"api_contract_digest": metadata.StringField("ApiContractDigest", "api_contract_digest", ""),
	"state":               metadata.EnumField("State", "state", []string{"pending", "active", "failed", "superseded"}),
	"endpoint_url":        metadata.StringField("EndpointUrl", "endpoint_url", ""),
	"error_code":          metadata.StringField("ErrorCode", "error_code", ""),
	"activated_at":        metadata.NullableTimeField("ActivatedAt", "activated_at"),
})
