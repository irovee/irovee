package extensioninvocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extension_invocations"

var ResourceDefinition = metadata.BaseResource("ExtensionInvocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"action_key":      metadata.StringField("ActionKey", "action_key", ""),
	"duration_ms":     metadata.BigIntField("DurationMs", "duration_ms", false),
	"error_code":      metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":   metadata.NullableStringField("ErrorMessage", "error_message"),
	"installation_id": metadata.StringField("InstallationID", "installation_id", ""),
	"request_id":      metadata.StringField("RequestID", "request_id", ""),
	"runtime_kind":    metadata.EnumField("RuntimeKind", "runtime_kind", []string{"declarative", "wasm", "external", "hybrid"}),
	"status":          metadata.EnumField("Status", "status", []string{"queued", "running", "completed", "failed", "timed_out", "rejected"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
