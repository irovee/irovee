package riskassessment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "risk_assessments"

var ResourceDefinition = metadata.BaseResource("RiskAssessment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"assessed_at":         metadata.NullableTimeField("AssessedAt", "assessed_at"),
	"data":                metadata.JSONField("Data", "data"),
	"expires_at":          metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"investor_profile_id": metadata.StringField("InvestorProfileID", "investor_profile_id", ""),
	"questionnaire":       metadata.JSONField("Questionnaire", "questionnaire"),
	"risk_capacity":       metadata.EnumField("RiskCapacity", "risk_capacity", []string{"low", "medium", "high"}),
	"risk_score":          metadata.NumericField("RiskScore", "risk_score", false),
	"risk_tolerance":      metadata.EnumField("RiskTolerance", "risk_tolerance", []string{"conservative", "moderately_conservative", "moderate", "moderately_aggressive", "aggressive"}),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "completed", "expired", "superseded"}),
	"version":             metadata.IntField("Version", "version", "1"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
