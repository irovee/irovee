package producteligibilityrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_eligibility_rules"

var ResourceDefinition = metadata.BaseResource("ProductEligibilityRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"academic_year_id":     metadata.UUIDField("AcademicYearID", "academic_year_id", true),
	"class_group_id":       metadata.UUIDField("ClassGroupID", "class_group_id", true),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"gender_id":            metadata.UUIDField("GenderID", "gender_id", true),
	"grade_level_id":       metadata.UUIDField("GradeLevelID", "grade_level_id", true),
	"is_mandatory":         metadata.BoolField("IsMandatory", "is_mandatory", "false"),
	"maximum_quantity":     metadata.NullableIntField("MaximumQuantity", "maximum_quantity"),
	"minimum_quantity":     metadata.NullableIntField("MinimumQuantity", "minimum_quantity"),
	"priority":             metadata.IntField("Priority", "priority", "100"),
	"rule_type":            metadata.EnumField("RuleType", "rule_type", []string{"ALLOWED", "REQUIRED", "RESTRICTED"}),
	"school_id":            metadata.UUIDField("SchoolID", "school_id", false),
	"shopping_category_id": metadata.NullableStringField("ShoppingCategoryID", "shopping_category_id"),
	"shopping_product_id":  metadata.StringField("ShoppingProductID", "shopping_product_id", ""),
	"shopping_store_id":    metadata.StringField("ShoppingStoreID", "shopping_store_id", ""),
	"shopping_variant_id":  metadata.NullableStringField("ShoppingVariantID", "shopping_variant_id"),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":              metadata.BigIntField("Version", "version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
