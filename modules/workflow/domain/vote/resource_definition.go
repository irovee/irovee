package vote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "votes"

var ResourceDefinition = metadata.BaseResource("Vote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"instance_id":     metadata.StringField("InstanceID", "instance_id", ""),
	"task_id":         metadata.StringField("TaskID", "task_id", ""),
	"actor_user_id":   metadata.StringField("ActorUserID", "actor_user_id", ""),
	"outcome":         metadata.StringField("Outcome", "outcome", ""),
	"comment":         metadata.TextField("Comment", "comment"),
	"form_data":       metadata.JSONField("FormData", "form_data"),
	"json":            metadata.JSONField("Json", "json"),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
})
