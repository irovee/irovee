package firstrunsetup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "first_run_setups"

var ResourceDefinition = metadata.BaseResource("FirstRunSetup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(true),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":  metadata.StringField("RequestDigest", "request_digest", ""),
	"website_id":      metadata.StringField("WebsiteID", "website_id", ""),
	"project_id":      metadata.NullableStringField("ProjectID", "project_id"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
})
