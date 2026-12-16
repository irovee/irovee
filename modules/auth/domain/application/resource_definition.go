package application

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "applications"

var ResourceDefinition = metadata.BaseResource("Application", TableName, map[string]metadata.FieldDefinition{
	// legacy: carried-over default_tenant_id (descriptor/reference, not a scope discriminator).
	"default_tenant_id":           metadata.LegacyCarried(metadata.UUIDField("DefaultTenantID", "default_tenant_id", true)),
	"description":                 metadata.TextField("Description", "description"),
	"name":                        metadata.StringField("Name", "name", ""),
	"permission_catalog_version":  metadata.StringField("PermissionCatalogVersion", "permission_catalog_version", ""),
	"permission_claim_format":     metadata.EnumField("PermissionClaimFormat", "permission_claim_format", []string{"strings", "bitset"}),
	"permission_enforcement_mode": metadata.EnumField("PermissionEnforcementMode", "permission_enforcement_mode", []string{"catalog_only", "module_enforced"}),
	"permission_grant_mode":       metadata.EnumField("PermissionGrantMode", "permission_grant_mode", []string{"exact_only", "bounded_wildcards"}),
	"published_policy_digest":     metadata.StringField("PublishedPolicyDigest", "published_policy_digest", ""),
	"published_policy_version":    metadata.StringField("PublishedPolicyVersion", "published_policy_version", ""),
	"realm_id":                    metadata.UUIDField("RealmID", "realm_id", false),
	"signup_mode":                 metadata.EnumField("SignupMode", "signup_mode", []string{"disabled", "invitation", "authorized", "public"}),
	"signup_roles":                metadata.JSONField("SignupRoles", "signup_roles"),
	"slug":                        metadata.StringField("Slug", "slug", ""),
	"status":                      metadata.EnumField("Status", "status", []string{"provisioning", "active", "suspended", "retired"}),
	"workspace_mode":              metadata.EnumField("WorkspaceMode", "workspace_mode", []string{"multitenant", "singletenant"}),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
