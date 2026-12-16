package documenttypepolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "document_type_policies"

var ResourceDefinition = metadata.BaseResource("DocumentTypePolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"allow_auto_approval":       metadata.BoolField("AllowAutoApproval", "allow_auto_approval", "false"),
	"allowed_mime_types_json":   metadata.JSONField("AllowedMimeTypesJson", "allowed_mime_types_json"),
	"approval_workflow_key":     metadata.NullableStringField("ApprovalWorkflowKey", "approval_workflow_key"),
	"checksum":                  metadata.StringField("Checksum", "checksum", ""),
	"country_code":              metadata.NullableStringField("CountryCode", "country_code"),
	"document_type_id":          metadata.UUIDField("DocumentTypeID", "document_type_id", false),
	"effective_from":            metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":              metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employment_type_id":        metadata.UUIDField("EmploymentTypeID", "employment_type_id", true),
	"expiry_reminder_days_json": metadata.JSONField("ExpiryReminderDaysJson", "expiry_reminder_days_json"),
	"is_mandatory":              metadata.BoolField("IsMandatory", "is_mandatory", "false"),
	"legal_entity_id":           metadata.UUIDField("LegalEntityID", "legal_entity_id", true),
	"maximum_document_count":    metadata.NullableIntField("MaximumDocumentCount", "maximum_document_count"),
	"maximum_file_size_bytes":   metadata.BigIntField("MaximumFileSizeBytes", "maximum_file_size_bytes", true),
	"minimum_approvers":         metadata.IntField("MinimumApprovers", "minimum_approvers", "1"),
	"minimum_document_count":    metadata.IntField("MinimumDocumentCount", "minimum_document_count", "0"),
	"policy_version":            metadata.IntField("PolicyVersion", "policy_version", "1"),
	"prevent_self_approval":     metadata.BoolField("PreventSelfApproval", "prevent_self_approval", "true"),
	"priority":                  metadata.IntField("Priority", "priority", "100"),
	"requires_approval":         metadata.BoolField("RequiresApproval", "requires_approval", "false"),
	"requires_document_number":  metadata.BoolField("RequiresDocumentNumber", "requires_document_number", "false"),
	"requires_expiry_date":      metadata.BoolField("RequiresExpiryDate", "requires_expiry_date", "false"),
	"requires_start_date":       metadata.BoolField("RequiresStartDate", "requires_start_date", "false"),
	"requires_verification":     metadata.BoolField("RequiresVerification", "requires_verification", "false"),
	"status":                    metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"uploader_type":             metadata.EnumField("UploaderType", "uploader_type", []string{"EMPLOYEE", "MANAGER", "HR", "ADMIN", "SYSTEM", "INTEGRATION"}),
	"verification_method":       metadata.NullableStringField("VerificationMethod", "verification_method"),
	"version":                   metadata.BigIntField("Version", "version", false),
	"worker_type_id":            metadata.UUIDField("WorkerTypeID", "worker_type_id", true),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"employee_can_download":     metadata.BoolField("EmployeeCanDownload", "employee_can_download", "true"),
	"employee_can_view":         metadata.BoolField("EmployeeCanView", "employee_can_view", "true"),
	"retention_period_days":     metadata.NullableIntField("RetentionPeriodDays", "retention_period_days"),
})
