package shipmentprogressevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_progress_events"

var ResourceDefinition = metadata.BaseResource("ShipmentProgressEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"shipment_id":             metadata.UUIDField("ShipmentID", "shipment_id", false),
	"shipment_version":        metadata.BigIntField("ShipmentVersion", "shipment_version", false),
	"phase":                   metadata.EnumField("Phase", "phase", []string{"dispatched", "delivered"}),
	"source_kind":             metadata.EnumField("SourceKind", "source_kind", []string{"command", "provider_callback"}),
	"source_ref":              metadata.StringField("SourceRef", "source_ref", ""),
	"package_manifest_digest": metadata.StringField("PackageManifestDigest", "package_manifest_digest", ""),
	"evidence_digest":         metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"progress_payload":        metadata.JSONField("ProgressPayload", "progress_payload"),
	"progressed_at":           metadata.TimeField("ProgressedAt", "progressed_at"),
})
