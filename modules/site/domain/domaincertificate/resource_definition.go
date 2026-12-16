package domaincertificate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "domain_certificates"

var ResourceDefinition = metadata.BaseResource("DomainCertificate", TableName, map[string]metadata.FieldDefinition{
	"registration_id":      metadata.StringField("RegistrationID", "registration_id", ""),
	"source":               metadata.EnumField("Source", "source", []string{"acme", "manual"}),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "active", "renewing", "failed", "revoked", "superseded"}),
	"certificate_envelope": metadata.TextField("CertificateEnvelope", "certificate_envelope"),
	"issuer":               metadata.StringField("Issuer", "issuer", ""),
	"serial_fingerprint":   metadata.StringField("SerialFingerprint", "serial_fingerprint", ""),
	"valid_from":           metadata.TimeField("ValidFrom", "valid_from"),
	"valid_to":             metadata.TimeField("ValidTo", "valid_to"),
	"failure_code":         metadata.NullableStringField("FailureCode", "failure_code"),
	"failure_message":      metadata.NullableStringField("FailureMessage", "failure_message"),
	"activated_at":         metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"superseded_at":        metadata.NullableTimeField("SupersededAt", "superseded_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"certificate_key_id":   metadata.UUIDField("CertificateKeyID", "certificate_key_id", true),
})
