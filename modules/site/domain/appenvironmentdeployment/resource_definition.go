package appenvironmentdeployment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_environment_deployments"

var ResourceDefinition = metadata.BaseResource("AppEnvironmentDeployment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"site_id":                metadata.StringField("SiteID", "site_id", ""),
	"environment_id":         metadata.StringField("EnvironmentID", "environment_id", ""),
	"bundle_digest":          metadata.StringField("BundleDigest", "bundle_digest", ""),
	"site_version_id":        metadata.StringField("SiteVersionID", "site_version_id", ""),
	"previous_deployment_id": metadata.NullableStringField("PreviousDeploymentID", "previous_deployment_id"),
	"state":                  metadata.EnumField("State", "state", []string{"active", "superseded", "rolled_back", "failed"}),
	"activated_by":           metadata.StringField("ActivatedBy", "activated_by", ""),
	"idempotency_key":        metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"evidence_json":          metadata.JSONField("EvidenceJson", "evidence_json"),
	"activated_at":           metadata.TimeField("ActivatedAt", "activated_at"),
})
