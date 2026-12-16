package codekritiexam

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exams"

var ResourceDefinition = metadata.BaseResource("CodekritiExam", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"classification":      metadata.EnumField("Classification", "classification", []string{"practice", "standard", "high_stakes", "regulated"}),
	"current_version_id":  metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"default_language":    metadata.StringField("DefaultLanguage", "default_language", ""),
	"delivery_mode":       metadata.EnumField("DeliveryMode", "delivery_mode", []string{"online", "offline", "hybrid", "paper", "test_center"}),
	"description":         metadata.TextField("Description", "description"),
	"exam_type":           metadata.EnumField("ExamType", "exam_type", []string{"quiz", "practice", "assessment", "mock", "academic", "competitive", "certification", "recruitment", "training", "survey", "practical"}),
	"key":                 metadata.StringField("Key", "key", ""),
	"name":                metadata.StringField("Name", "name", ""),
	"owner_id":            metadata.StringField("OwnerID", "owner_id", ""),
	"settings":            metadata.JSONField("Settings", "settings"),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "in_review", "approved", "published", "scheduled", "live", "paused", "closed", "grading", "finalized", "results_published", "cancelled", "archived"}),
	"supported_languages": metadata.JSONField("SupportedLanguages", "supported_languages"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"blueprint_id":        metadata.NullableStringField("BlueprintID", "blueprint_id"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
