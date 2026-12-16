package acquisitionref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "acquisition_refs"

var ResourceDefinition = metadata.BaseResource("AcquisitionRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"version_no":            metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":              metadata.UUIDField("AssetID", "asset_id", false),
	"purchase_order_ref":    metadata.UUIDField("PurchaseOrderRef", "purchase_order_ref", true),
	"receipt_ref":           metadata.UUIDField("ReceiptRef", "receipt_ref", true),
	"supplier_ref":          metadata.UUIDField("SupplierRef", "supplier_ref", true),
	"acquired_at":           metadata.TimeField("AcquiredAt", "acquired_at"),
	"evidence_document_ref": metadata.NullableStringField("EvidenceDocumentRef", "evidence_document_ref"),
})
