package clearancetemplate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "clearance_templates"

var ResourceDefinition = metadata.BaseResource("ClearanceTemplate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"code":               metadata.StringField("Code", "code", ""),
	"country_id":         metadata.UUIDField("CountryID", "country_id", true),
	"description":        metadata.TextField("Description", "description"),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employment_type_id": metadata.UUIDField("EmploymentTypeID", "employment_type_id", true),
	"establishment_id":   metadata.UUIDField("EstablishmentID", "establishment_id", true),
	"legal_entity_id":    metadata.UUIDField("LegalEntityID", "legal_entity_id", true),
	"name":               metadata.StringField("Name", "name", ""),
	"priority":           metadata.IntField("Priority", "priority", "100"),
	"separation_type_id": metadata.UUIDField("SeparationTypeID", "separation_type_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"worker_type_id":     metadata.UUIDField("WorkerTypeID", "worker_type_id", true),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
