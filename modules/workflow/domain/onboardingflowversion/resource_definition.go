package onboardingflowversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "onboarding_flow_versions"

var ResourceDefinition = metadata.BaseResource("OnboardingFlowVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"owner_module": metadata.StringField("OwnerModule", "owner_module", ""),
	"flow_key":     metadata.StringField("FlowKey", "flow_key", ""),
	"version":      metadata.StringField("Version", "version", ""),
	"title":        metadata.StringField("Title", "title", ""),
	"manifest":     metadata.JSONField("Manifest", "manifest"),
	"checksum":     metadata.StringField("Checksum", "checksum", ""),
	"status":       metadata.EnumField("Status", "status", []string{"active", "retired"}),
	"created_by":   metadata.StringField("CreatedBy", "created_by", ""),
	"activated_at": metadata.TimeField("ActivatedAt", "activated_at"),
})
