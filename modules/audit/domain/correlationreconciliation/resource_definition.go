package correlationreconciliation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "correlation_reconciliations"

var ResourceDefinition = metadata.BaseResource("CorrelationReconciliation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"command_id":           metadata.TextField("CommandID", "command_id"),
	"provisioning_run_id":  metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"correlation_id":       metadata.TextField("CorrelationID", "correlation_id"),
	"source_revision":      metadata.TextField("SourceRevision", "source_revision"),
	"input_digest":         metadata.TextField("InputDigest", "input_digest"),
	"expected_sources":     metadata.JSONField("ExpectedSources", "expected_sources"),
	"observed_sources":     metadata.JSONField("ObservedSources", "observed_sources"),
	"missing_sources":      metadata.JSONField("MissingSources", "missing_sources"),
	"accepted_event_count": metadata.BigIntField("AcceptedEventCount", "accepted_event_count", false),
	"status":               metadata.EnumField("Status", "status", []string{"complete", "incomplete", "reconciled"}),
	"result_digest":        metadata.TextField("ResultDigest", "result_digest"),
	"reconciled_at":        metadata.TimeField("ReconciledAt", "reconciled_at"),
})
