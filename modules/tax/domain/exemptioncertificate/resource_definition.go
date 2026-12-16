package exemptioncertificate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exemption_certificates"

var ResourceDefinition = metadata.BaseResource("ExemptionCertificate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"customer_ref":       metadata.StringField("CustomerRef", "customer_ref", ""),
	"document_id":        metadata.UUIDField("DocumentID", "document_id", true),
	"external_reference": metadata.StringField("ExternalReference", "external_reference", ""),
	"jurisdiction_ref":   metadata.StringField("JurisdictionRef", "jurisdiction_ref", ""),
	"status":             metadata.EnumField("Status", "status", []string{"active", "revoked", "expired"}),
	"tax_category_ref":   metadata.NullableStringField("TaxCategoryRef", "tax_category_ref"),
	"valid_from":         metadata.TimeField("ValidFrom", "valid_from"),
	"valid_to":           metadata.TimeField("ValidTo", "valid_to"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
