package quoteacceptance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quote_acceptances"

var ResourceDefinition = metadata.BaseResource("QuoteAcceptance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"quote_id":                metadata.UUIDField("QuoteID", "quote_id", false),
	"accepted_by_ref":         metadata.StringField("AcceptedByRef", "accepted_by_ref", ""),
	"accepted_version":        metadata.BigIntField("AcceptedVersion", "accepted_version", false),
	"acceptance_evidence_ref": metadata.NullableStringField("AcceptanceEvidenceRef", "acceptance_evidence_ref"),
	"accepted_at":             metadata.TimeField("AcceptedAt", "accepted_at"),
})
