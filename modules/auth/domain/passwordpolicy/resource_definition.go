package passwordpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "password_policies"

var ResourceDefinition = metadata.BaseResource("PasswordPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                           metadata.LegacyTenantField(false),
	"connection_id":                       metadata.UUIDField("ConnectionID", "connection_id", false),
	"minimum_length":                      metadata.IntField("MinimumLength", "minimum_length", "12"),
	"maximum_length":                      metadata.IntField("MaximumLength", "maximum_length", "128"),
	"require_uppercase":                   metadata.BoolField("RequireUppercase", "require_uppercase", "true"),
	"require_lowercase":                   metadata.BoolField("RequireLowercase", "require_lowercase", "true"),
	"require_number":                      metadata.BoolField("RequireNumber", "require_number", "true"),
	"require_symbol":                      metadata.BoolField("RequireSymbol", "require_symbol", "true"),
	"password_history_count":              metadata.IntField("PasswordHistoryCount", "password_history_count", "5"),
	"maximum_age_days":                    metadata.NullableIntField("MaximumAgeDays", "maximum_age_days"),
	"minimum_age_minutes":                 metadata.IntField("MinimumAgeMinutes", "minimum_age_minutes", "0"),
	"breached_password_detection_enabled": metadata.BoolField("BreachedPasswordDetectionEnabled", "breached_password_detection_enabled", "true"),
	"dictionary_check_enabled":            metadata.BoolField("DictionaryCheckEnabled", "dictionary_check_enabled", "true"),
	"personal_data_check_enabled":         metadata.BoolField("PersonalDataCheckEnabled", "personal_data_check_enabled", "true"),
	"lockout_threshold":                   metadata.IntField("LockoutThreshold", "lockout_threshold", "5"),
	"lockout_duration_seconds":            metadata.IntField("LockoutDurationSeconds", "lockout_duration_seconds", "900"),
	"status":                              metadata.StringField("Status", "status", ""),
	"version":                             metadata.BigIntField("Version", "version", false),
})
