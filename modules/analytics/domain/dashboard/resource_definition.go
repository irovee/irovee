package dashboard

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dashboards"

var ResourceDefinition = metadata.BaseResource("Dashboard", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"code":          metadata.StringField("Code", "code", ""),
	"description":   metadata.TextField("Description", "description"),
	"layout_json":   metadata.JSONField("LayoutJson", "layout_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"owner_id":      metadata.StringField("OwnerID", "owner_id", ""),
	"revision":      metadata.BigIntField("Revision", "revision", false),
	"role_ids_json": metadata.JSONField("RoleIdsJson", "role_ids_json"),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "published", "archived"}),
	"visibility":    metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "role"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
