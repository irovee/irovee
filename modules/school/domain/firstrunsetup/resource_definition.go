package firstrunsetup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "first_run_setups"

var ResourceDefinition = metadata.BaseResource("FirstRunSetup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(true),
	"idempotency_key":  metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":   metadata.TextField("RequestDigest", "request_digest"),
	"school_id":        metadata.UUIDField("SchoolID", "school_id", false),
	"campus_id":        metadata.UUIDField("CampusID", "campus_id", false),
	"academic_year_id": metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
})
