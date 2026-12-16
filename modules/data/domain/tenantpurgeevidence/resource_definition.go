package tenantpurgeevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_purge_evidence"

var ResourceDefinition = metadata.BaseResource("TenantPurgeEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"operation_id":    metadata.StringField("OperationID", "operation_id", ""),
	"target_id":       metadata.StringField("TargetID", "target_id", ""),
	"schema_name":     metadata.StringField("SchemaName", "schema_name", ""),
	"manifest_digest": metadata.StringField("ManifestDigest", "manifest_digest", ""),
	"rows_deleted":    metadata.BigIntField("RowsDeleted", "rows_deleted", false),
	"result_digest":   metadata.StringField("ResultDigest", "result_digest", ""),
	"completed_at":    metadata.TimeField("CompletedAt", "completed_at"),
})
