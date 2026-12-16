package questioncompany

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "question_companies"

var ResourceDefinition = metadata.BaseResource("QuestionCompany", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"company_id":    metadata.StringField("CompanyID", "company_id", ""),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"question_id":   metadata.StringField("QuestionID", "question_id", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
