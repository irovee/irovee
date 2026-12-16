package tenantprovisioningreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_provisioning_receipts"

var ResourceDefinition = metadata.BaseResource("TenantProvisioningReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"command_id":          metadata.UUIDField("CommandID", "command_id", false),
	"provisioning_run_id": metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"command_kind":        metadata.StringField("CommandKind", "command_kind", ""),
	"source_revision":     metadata.StringField("SourceRevision", "source_revision", ""),
	"input_digest":        metadata.StringField("InputDigest", "input_digest", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"result_digest":       metadata.StringField("ResultDigest", "result_digest", ""),
	"result_version":      metadata.BigIntField("ResultVersion", "result_version", false),
	"resource_refs_json":  metadata.JSONField("ResourceRefsJson", "resource_refs_json"),
	"actor_ref":           metadata.StringField("ActorRef", "actor_ref", ""),
})
