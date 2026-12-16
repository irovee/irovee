package partnerdomainallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_domain_allocations"

var ResourceDefinition = metadata.BaseResource("PartnerDomainAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"hostname":     metadata.StringField("Hostname", "hostname", ""),
	"operation_id": metadata.UUIDField("OperationID", "operation_id", false),
	"state":        metadata.EnumField("State", "state", []string{"planned", "verifying", "active", "archived"}),
	"surface_key":  metadata.EnumField("SurfaceKey", "surface_key", []string{"api", "customer_web", "admin_web"}),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
