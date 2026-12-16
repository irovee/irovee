package tenantpackagecommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_package_commands"

var ResourceDefinition = metadata.BaseResource("TenantPackageCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"command_id":          metadata.UUIDField("CommandID", "command_id", false),
	"provisioning_run_id": metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"source_revision":     metadata.StringField("SourceRevision", "source_revision", ""),
	"source_sequence":     metadata.BigIntField("SourceSequence", "source_sequence", false),
	"input_digest":        metadata.StringField("InputDigest", "input_digest", ""),
	"receipt_id":          metadata.UUIDField("ReceiptID", "receipt_id", false),
	"package_id":          metadata.UUIDField("PackageID", "package_id", false),
	"package_version":     metadata.BigIntField("PackageVersion", "package_version", false),
	"result_digest":       metadata.StringField("ResultDigest", "result_digest", ""),
	"completed_at":        metadata.TimeField("CompletedAt", "completed_at"),
})
