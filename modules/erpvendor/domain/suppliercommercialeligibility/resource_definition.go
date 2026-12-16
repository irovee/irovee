package suppliercommercialeligibility

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_commercial_eligibilities"

var ResourceDefinition = metadata.BaseResource("SupplierCommercialEligibility", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"status":                      metadata.StringField("Status", "status", ""),
	"row_version":                 metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":              metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":              metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":                 metadata.UUIDField("SupplierID", "supplier_id", false),
	"business_unit_ref":           metadata.NullableStringField("BusinessUnitRef", "business_unit_ref"),
	"category_ref":                metadata.StringField("CategoryRef", "category_ref", ""),
	"qualification_assessment_id": metadata.UUIDField("QualificationAssessmentID", "qualification_assessment_id", false),
	"contract_version_ref":        metadata.NullableStringField("ContractVersionRef", "contract_version_ref"),
	"catalog_version_ref":         metadata.NullableStringField("CatalogVersionRef", "catalog_version_ref"),
	"eligibility":                 metadata.StringField("Eligibility", "eligibility", ""),
	"restriction_codes":           metadata.JSONField("RestrictionCodes", "restriction_codes"),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
