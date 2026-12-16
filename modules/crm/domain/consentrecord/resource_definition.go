package consentrecord

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "consent_records"

var ResourceDefinition = metadata.BaseResource("ConsentRecord", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"channel":         metadata.EnumField("Channel", "channel", []string{"email", "phone", "sms", "whatsapp", "push", "all"}),
	"contact_id":      metadata.StringField("ContactID", "contact_id", ""),
	"effective_at":    metadata.TimeField("EffectiveAt", "effective_at"),
	"evidence_ref":    metadata.NullableStringField("EvidenceRef", "evidence_ref"),
	"expires_at":      metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"purpose":         metadata.StringField("Purpose", "purpose", ""),
	"recorded_by":     metadata.UUIDField("RecordedBy", "recorded_by", false),
	"source":          metadata.StringField("Source", "source", ""),
	"status":          metadata.EnumField("Status", "status", []string{"granted", "denied", "withdrawn", "expired"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
