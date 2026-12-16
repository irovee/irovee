package organizationalunit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organizational_units"

var ResourceDefinition = metadata.BaseResource("OrganizationalUnit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"legal_entity_id": metadata.TextField("LegalEntityID", "legal_entity_id"),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"name":            metadata.StringField("Name", "name", ""),
	"organization_id": metadata.TextField("OrganizationID", "organization_id"),
	"parent_unit_id":  metadata.TextField("ParentUnitID", "parent_unit_id"),
	"status":          metadata.StringField("Status", "status", ""),
	"unit_type":       metadata.StringField("UnitType", "unit_type", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"description":     metadata.TextField("Description", "description"),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":    metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"hierarchy_level": metadata.IntField("HierarchyLevel", "hierarchy_level", "0"),
	"hierarchy_path":  metadata.NullableStringField("HierarchyPath", "hierarchy_path"),
	"sort_order":      metadata.IntField("SortOrder", "sort_order", "0"),
	"version":         metadata.BigIntField("Version", "version", false),
})
