package consentref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "consent_refs"

var ResourceDefinition = metadata.BaseResource("ConsentRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"contact_point_id": metadata.UUIDField("ContactPointID", "contact_point_id", false),
	"ref":              metadata.TextField("Ref", "ref"),
	"source_version":   metadata.TextField("SourceVersion", "source_version"),
	"evidence_digest":  metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"purpose":          metadata.TextField("Purpose", "purpose"),
	"service_audience": metadata.TextField("ServiceAudience", "service_audience"),
	"channel":          metadata.TextField("Channel", "channel"),
	"status":           metadata.EnumField("Status", "status", []string{"granted", "withdrawn", "expired"}),
	"effective_at":     metadata.TimeField("EffectiveAt", "effective_at"),
	"expires_at":       metadata.NullableTimeField("ExpiresAt", "expires_at"),
})
