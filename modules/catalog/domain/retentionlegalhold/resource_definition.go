package retentionlegalhold

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_legal_holds"

var ResourceDefinition = metadata.BaseResource("RetentionLegalHold", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"module_name":     metadata.TextField("ModuleName", "module_name"),
	"manifest_digest": metadata.StringField("ManifestDigest", "manifest_digest", ""),
	"evidence_id":     metadata.TextField("EvidenceID", "evidence_id"),
	"mode":            metadata.EnumField("Mode", "mode", []string{"RETAIN_WHOLE_BATCH"}),
	"active":          metadata.BoolField("Active", "active", "true"),
})
