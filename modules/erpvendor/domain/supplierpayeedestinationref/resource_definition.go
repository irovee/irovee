package supplierpayeedestinationref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_payee_destination_refs"

var ResourceDefinition = metadata.BaseResource("SupplierPayeeDestinationRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":        metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":        metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":           metadata.UUIDField("SupplierID", "supplier_id", false),
	"destination_ref":       metadata.StringField("DestinationRef", "destination_ref", ""),
	"destination_version":   metadata.StringField("DestinationVersion", "destination_version", ""),
	"masked_label":          metadata.StringField("MaskedLabel", "masked_label", ""),
	"verification_ref":      metadata.StringField("VerificationRef", "verification_ref", ""),
	"workflow_decision_ref": metadata.StringField("WorkflowDecisionRef", "workflow_decision_ref", ""),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
