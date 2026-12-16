package partnerpackageversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_package_versions"

var ResourceDefinition = metadata.BaseResource("PartnerPackageVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"capabilities":        metadata.JSONField("Capabilities", "capabilities"),
	"display_name":        metadata.StringField("DisplayName", "display_name", ""),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_until":     metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"limit_ceilings":      metadata.JSONField("LimitCeilings", "limit_ceilings"),
	"marketing":           metadata.JSONField("Marketing", "marketing"),
	"module_keys":         metadata.JSONField("ModuleKeys", "module_keys"),
	"package_key":         metadata.StringField("PackageKey", "package_key", ""),
	"package_ref":         metadata.StringField("PackageRef", "package_ref", ""),
	"package_version_ref": metadata.StringField("PackageVersionRef", "package_version_ref", ""),
	"published_at":        metadata.TimeField("PublishedAt", "published_at"),
	"site_template_ref":   metadata.StringField("SiteTemplateRef", "site_template_ref", ""),
	"snapshot_digest":     metadata.StringField("SnapshotDigest", "snapshot_digest", ""),
	"status":              metadata.EnumField("Status", "status", []string{"published", "retired"}),
	"version_number":      metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"module_entities":     metadata.JSONField("ModuleEntities", "module_entities"),
	"roles":               metadata.JSONField("Roles", "roles"),
})
