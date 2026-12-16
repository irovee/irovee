package bucket

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "buckets"

var ResourceDefinition = metadata.BaseResource("Bucket", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"code":             metadata.StringField("Code", "code", ""),
	"name":             metadata.StringField("Name", "name", ""),
	"bucket_class":     metadata.EnumField("BucketClass", "bucket_class", []string{"on_hand", "reserved", "in_transit", "incoming", "damaged", "quarantine"}),
	"physical":         metadata.BoolField("Physical", "physical", "true"),
	"available_effect": metadata.BoolField("AvailableEffect", "available_effect", "true"),
	"promise_effect":   metadata.BoolField("PromiseEffect", "promise_effect", "true"),
	"valuation_effect": metadata.BoolField("ValuationEffect", "valuation_effect", "true"),
	"status":           metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", true),
})
