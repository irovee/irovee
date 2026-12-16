package qualificationreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "qualification_receipts"

var ResourceDefinition = metadata.BaseResource("QualificationReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":  metadata.StringField("RequestDigest", "request_digest", ""),
	"member_id":       metadata.UUIDField("MemberID", "member_id", false),
	"order_ref":       metadata.StringField("OrderRef", "order_ref", ""),
	"command_type":    metadata.EnumField("CommandType", "command_type", []string{"completed", "reversed"}),
	"eligible":        metadata.BoolField("Eligible", "eligible", ""),
	"caused_grant":    metadata.BoolField("CausedGrant", "caused_grant", "false"),
	"grant_id":        metadata.UUIDField("GrantID", "grant_id", true),
	"result_json":     metadata.JSONField("ResultJson", "result_json"),
	"completed_at":    metadata.NullableTimeField("CompletedAt", "completed_at"),
})
