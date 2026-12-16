package backtesttemplate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "backtest_templates"

var ResourceDefinition = metadata.BaseResource("BacktestTemplate", TableName, map[string]metadata.FieldDefinition{
	"name":       metadata.StringField("Name", "name", ""),
	"version":    metadata.IntField("Version", "version", ""),
	"sha256":     metadata.StringField("Sha256", "sha256", ""),
	"content":    metadata.TextField("Content", "content"),
	"created_by": metadata.StringField("CreatedBy", "created_by", ""),
})
