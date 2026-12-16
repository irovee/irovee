package classificationpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "classification_policies"

var ResourceDefinition = metadata.BaseResource("ClassificationPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"policy_key":              metadata.StringField("PolicyKey", "policy_key", ""),
	"name":                    metadata.StringField("Name", "name", ""),
	"sensitivity_code":        metadata.StringField("SensitivityCode", "sensitivity_code", ""),
	"default_retention_class": metadata.StringField("DefaultRetentionClass", "default_retention_class", ""),
	"access_policy_json":      metadata.JSONField("AccessPolicyJson", "access_policy_json"),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":            metadata.UUIDField("PublishedBy", "published_by", true),
	"checksum":                metadata.StringField("Checksum", "checksum", ""),
	"status":                  metadata.StringField("Status", "status", ""),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
})
