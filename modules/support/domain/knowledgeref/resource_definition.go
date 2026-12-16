package knowledgeref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "knowledge_refs"

var ResourceDefinition = metadata.BaseResource("KnowledgeRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"case_id":              metadata.UUIDField("CaseID", "case_id", false),
	"document_ref":         metadata.StringField("DocumentRef", "document_ref", ""),
	"document_version_ref": metadata.StringField("DocumentVersionRef", "document_version_ref", ""),
	"usage":                metadata.StringField("Usage", "usage", ""),
	"version":              metadata.BigIntField("Version", "version", false),
})
