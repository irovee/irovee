package reconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_items"

var ResourceDefinition = metadata.BaseResource("ReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"run_id":          metadata.UUIDField("RunID", "run_id", false),
	"resource_type":   metadata.StringField("ResourceType", "resource_type", ""),
	"resource_ref":    metadata.StringField("ResourceRef", "resource_ref", ""),
	"finding_code":    metadata.StringField("FindingCode", "finding_code", ""),
	"status":          metadata.StringField("Status", "status", ""),
	"resolution_note": metadata.TextField("ResolutionNote", "resolution_note"),
	"version":         metadata.BigIntField("Version", "version", false),
})
