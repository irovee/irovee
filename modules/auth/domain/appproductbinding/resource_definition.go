package appproductbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_product_bindings"

var ResourceDefinition = metadata.BaseResource("AppProductBinding", TableName, map[string]metadata.FieldDefinition{
	"product_key":         metadata.StringField("ProductKey", "product_key", ""),
	"package_version_ref": metadata.NullableStringField("PackageVersionRef", "package_version_ref"),
	"snapshot_digest":     metadata.NullableStringField("SnapshotDigest", "snapshot_digest"),
	"module_keys":         metadata.JSONField("ModuleKeys", "module_keys"),
	"bound_at":            metadata.TimeField("BoundAt", "bound_at"),
	"bound_by":            metadata.NullableStringField("BoundBy", "bound_by"),
	"module_entities":     metadata.JSONField("ModuleEntities", "module_entities"),
	"roles":               metadata.JSONField("Roles", "roles"),
	"brand":               metadata.JSONField("Brand", "brand"),
})
