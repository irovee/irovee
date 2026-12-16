package legalentity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "legal_entities"

var ResourceDefinition = metadata.BaseResource("LegalEntity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"base_currency":   metadata.StringField("BaseCurrency", "base_currency", ""),
	"code":            metadata.StringField("Code", "code", ""),
	"country_code":    metadata.StringField("CountryCode", "country_code", ""),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"name":            metadata.StringField("Name", "name", ""),
	"organization_id": metadata.TextField("OrganizationID", "organization_id"),
	"status":          metadata.StringField("Status", "status", ""),
	"tax_identifier":  metadata.NullableStringField("TaxIdentifier", "tax_identifier"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
