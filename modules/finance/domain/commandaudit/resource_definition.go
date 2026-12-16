package commandaudit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "command_audits"

var ResourceDefinition = metadata.BaseResource("CommandAudit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"command_run_id":         metadata.StringField("CommandRunID", "command_run_id", ""),
	"action":                 metadata.EnumField("Action", "action", []string{"finance.command.queued"}),
	"actor_id":               metadata.TextField("ActorID", "actor_id"),
	"request_digest":         metadata.StringField("RequestDigest", "request_digest", ""),
	"idempotency_key_digest": metadata.StringField("IdempotencyKeyDigest", "idempotency_key_digest", ""),
	"event_id":               metadata.StringField("EventID", "event_id", ""),
	"envelope_digest":        metadata.StringField("EnvelopeDigest", "envelope_digest", ""),
	"payload_digest":         metadata.StringField("PayloadDigest", "payload_digest", ""),
})
