package usermoneyprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "user_money_profiles"

var ResourceDefinition = metadata.BaseResource("UserMoneyProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"age_group":                metadata.NullableStringField("AgeGroup", "age_group"),
	"available_capital_range":  metadata.NullableStringField("AvailableCapitalRange", "available_capital_range"),
	"available_hours_per_week": metadata.IntField("AvailableHoursPerWeek", "available_hours_per_week", "0"),
	"city":                     metadata.NullableStringField("City", "city"),
	"consented_at":             metadata.NullableTimeField("ConsentedAt", "consented_at"),
	"country":                  metadata.StringField("Country", "country", ""),
	"education_level":          metadata.NullableStringField("EducationLevel", "education_level"),
	"employment_status":        metadata.NullableStringField("EmploymentStatus", "employment_status"),
	"goal_timeline":            metadata.NullableStringField("GoalTimeline", "goal_timeline"),
	"goals":                    metadata.JSONField("Goals", "goals"),
	"income_range":             metadata.NullableStringField("IncomeRange", "income_range"),
	"languages":                metadata.JSONField("Languages", "languages"),
	"online_mode_preference":   metadata.NullableStringField("OnlineModePreference", "online_mode_preference"),
	"preferred_income_types":   metadata.JSONField("PreferredIncomeTypes", "preferred_income_types"),
	"risk_appetite":            metadata.NullableStringField("RiskAppetite", "risk_appetite"),
	"skills":                   metadata.JSONField("Skills", "skills"),
	"state":                    metadata.NullableStringField("State", "state"),
	"user_id":                  metadata.StringField("UserID", "user_id", ""),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
})
