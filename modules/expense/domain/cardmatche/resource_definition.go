package cardmatche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "card_matches"

var ResourceDefinition = metadata.BaseResource("CardMatche", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"card_transaction_id": metadata.UUIDField("CardTransactionID", "card_transaction_id", false),
	"report_line_id":      metadata.UUIDField("ReportLineID", "report_line_id", false),
	"match_type":          metadata.StringField("MatchType", "match_type", ""),
	"match_score":         metadata.NumericField("MatchScore", "match_score", true),
	"reason_code":         metadata.StringField("ReasonCode", "reason_code", ""),
	"matched_by_ref":      metadata.StringField("MatchedByRef", "matched_by_ref", ""),
	"matched_at":          metadata.TimeField("MatchedAt", "matched_at"),
	"unmatched_at":        metadata.NullableTimeField("UnmatchedAt", "unmatched_at"),
	"status":              metadata.EnumField("Status", "status", []string{"active", "unmatched", "personal"}),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":      metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":      metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
