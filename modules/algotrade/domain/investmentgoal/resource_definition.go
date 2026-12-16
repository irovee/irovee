package investmentgoal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "investment_goals"

var ResourceDefinition = metadata.BaseResource("InvestmentGoal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"data":                   metadata.JSONField("Data", "data"),
	"goal_type":              metadata.EnumField("GoalType", "goal_type", []string{"wealth_creation", "retirement", "education", "home", "emergency_fund", "income", "custom"}),
	"initial_investment":     metadata.NumericField("InitialInvestment", "initial_investment", false),
	"investor_profile_id":    metadata.StringField("InvestorProfileID", "investor_profile_id", ""),
	"name":                   metadata.StringField("Name", "name", ""),
	"portfolio_id":           metadata.NullableStringField("PortfolioID", "portfolio_id"),
	"priority":               metadata.IntField("Priority", "priority", "100"),
	"recurring_contribution": metadata.NumericField("RecurringContribution", "recurring_contribution", false),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "active", "paused", "achieved", "cancelled"}),
	"target_amount":          metadata.NumericField("TargetAmount", "target_amount", false),
	"target_date":            metadata.TimeField("TargetDate", "target_date"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
