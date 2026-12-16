package storefrontaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_actions"

var ResourceDefinition = metadata.BaseResource("StorefrontAction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"intent_id":             metadata.UUIDField("IntentID", "intent_id", false),
	"session_ref":           metadata.StringField("SessionRef", "session_ref", ""),
	"actor_ref":             metadata.StringField("ActorRef", "actor_ref", ""),
	"customer_ref":          metadata.StringField("CustomerRef", "customer_ref", ""),
	"method_token_ref":      metadata.StringField("MethodTokenRef", "method_token_ref", ""),
	"resume_token_digest":   metadata.StringField("ResumeTokenDigest", "resume_token_digest", ""),
	"kind":                  metadata.EnumField("Kind", "kind", []string{"none", "redirect", "sdk_token", "sca_challenge", "waiting", "completed", "failed"}),
	"state":                 metadata.StringField("State", "state", ""),
	"failure_code":          metadata.StringField("FailureCode", "failure_code", ""),
	"provider_display_name": metadata.StringField("ProviderDisplayName", "provider_display_name", ""),
	"version":               metadata.BigIntField("Version", "version", false),
	"expires_at":            metadata.TimeField("ExpiresAt", "expires_at"),
})
