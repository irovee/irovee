package moduledependency

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "module_dependencies"

var ResourceDefinition = metadata.BaseResource("ModuleDependency", TableName, map[string]metadata.FieldDefinition{
	"module_key":            metadata.TextField("ModuleKey", "module_key"),
	"depends_on_module_key": metadata.TextField("DependsOnModuleKey", "depends_on_module_key"),
})
