package duplicatecandidate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "duplicate_candidates"

var ResourceDefinition = metadata.BaseResource("DuplicateCandidate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"candidate_customer_id": metadata.UUIDField("CandidateCustomerID", "candidate_customer_id", false),
	"existing_customer_id":  metadata.UUIDField("ExistingCustomerID", "existing_customer_id", false),
	"match_type":            metadata.TextField("MatchType", "match_type"),
	"confidence":            metadata.IntField("Confidence", "confidence", ""),
	"evidence_digest":       metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"status":                metadata.EnumField("Status", "status", []string{"pending", "decided"}),
	"version":               metadata.BigIntField("Version", "version", false),
})
