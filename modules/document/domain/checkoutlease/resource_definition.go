package checkoutlease

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "checkout_leases"

var ResourceDefinition = metadata.BaseResource("CheckoutLease", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"record_id":            metadata.UUIDField("RecordID", "record_id", false),
	"version_id":           metadata.UUIDField("VersionID", "version_id", false),
	"holder_principal_ref": metadata.StringField("HolderPrincipalRef", "holder_principal_ref", ""),
	"fencing_token":        metadata.BigIntField("FencingToken", "fencing_token", false),
	"acquired_at":          metadata.TimeField("AcquiredAt", "acquired_at"),
	"renewed_at":           metadata.TimeField("RenewedAt", "renewed_at"),
	"expires_at":           metadata.TimeField("ExpiresAt", "expires_at"),
	"released_at":          metadata.NullableTimeField("ReleasedAt", "released_at"),
	"status":               metadata.StringField("Status", "status", ""),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
})
