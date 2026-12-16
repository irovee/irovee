package organizationunitrelationship

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organization_unit_relationships"

var ResourceDefinition = metadata.BaseResource("OrganizationUnitRelationship", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"effective_from":    metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"relationship_type": metadata.StringField("RelationshipType", "relationship_type", ""),
	"source_unit_id":    metadata.UUIDField("SourceUnitID", "source_unit_id", false),
	"status":            metadata.StringField("Status", "status", ""),
	"target_unit_id":    metadata.UUIDField("TargetUnitID", "target_unit_id", false),
	"version":           metadata.BigIntField("Version", "version", false),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
