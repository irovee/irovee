package customerstatement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_statements"

var ResourceDefinition = metadata.BaseResource("CustomerStatement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"billing_account_ref":  metadata.NullableStringField("BillingAccountRef", "billing_account_ref"),
	"agreement_version_id": metadata.UUIDField("AgreementVersionID", "agreement_version_id", true),
	"charges_minor":        metadata.IntField("ChargesMinor", "charges_minor", "0"),
	"closing_minor":        metadata.IntField("ClosingMinor", "closing_minor", "0"),
	"credits_minor":        metadata.IntField("CreditsMinor", "credits_minor", "0"),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
	"document_ref":         metadata.NullableStringField("DocumentRef", "document_ref"),
	"generated_at":         metadata.TimeField("GeneratedAt", "generated_at"),
	"invoice_ref":          metadata.NullableStringField("InvoiceRef", "invoice_ref"),
	"opening_minor":        metadata.IntField("OpeningMinor", "opening_minor", "0"),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":                     metadata.LegacyCarried(metadata.NullableStringField("PartnerRef", "partner_ref")),
	"payments_minor":                  metadata.IntField("PaymentsMinor", "payments_minor", "0"),
	"period_end":                      metadata.TimeField("PeriodEnd", "period_end"),
	"period_start":                    metadata.TimeField("PeriodStart", "period_start"),
	"retail_reconciliation_digest":    metadata.NullableStringField("RetailReconciliationDigest", "retail_reconciliation_digest"),
	"source_digest":                   metadata.StringField("SourceDigest", "source_digest", ""),
	"status":                          metadata.EnumField("Status", "status", []string{"generated", "issued", "superseded"}),
	"wholesale_reconciliation_digest": metadata.NullableStringField("WholesaleReconciliationDigest", "wholesale_reconciliation_digest"),
	"command_id":                      metadata.UUIDField("CommandID", "command_id", true),
})
