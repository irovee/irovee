package partnersurface

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_surfaces"

var ResourceDefinition = metadata.BaseResource("PartnerSurface", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"operation_id": metadata.UUIDField("OperationID", "operation_id", false),
	"state":        metadata.EnumField("State", "state", []string{"planned", "building", "deployed", "archived"}),
	"surface_key":  metadata.EnumField("SurfaceKey", "surface_key", []string{"backend", "customer_web", "admin_web", "customer_mobile"}),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
