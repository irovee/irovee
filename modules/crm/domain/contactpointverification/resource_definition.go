package contactpointverification

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "contact_point_verifications"

var ResourceDefinition = metadata.BaseResource("ContactPointVerification", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"contact_point_id": metadata.UUIDField("ContactPointID", "contact_point_id", false),
	"ref":              metadata.TextField("Ref", "ref"),
	"source_version":   metadata.TextField("SourceVersion", "source_version"),
	"evidence_digest":  metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"expires_at":       metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"revoked_at":       metadata.NullableTimeField("RevokedAt", "revoked_at"),
})
