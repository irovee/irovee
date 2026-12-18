package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"

	"github.com/irovee/starter-base/metadata"
	"github.com/irovee/starter-base/resource"
)

// validateAuthListPermissionMappings checks that every generated Auth CRUD
// list path (/v1/<resource>) has an explicit entry in the checked-in
// generatedListRoutePermissions table. The generated-list permission guard
// fails closed for unmapped paths, but a missing mapping would otherwise only
// surface in Auth tests after regeneration; failing generation keeps the
// mapping and generated routes in lockstep.
//
// Paths in routeReplacements are owned by an explicit custom mount (for
// example wave-5 partner/platform-admin handlers with their own explicit
// permission table) rather than emitted by the stock generated list loop, so
// they are exempt from this generated-list mapping check.
func validateAuthListPermissionMappings(routePermissionsPath string, defs []metadata.ResourceDefinition, routeReplacements map[string]string) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, routePermissionsPath, nil, 0)
	if err != nil {
		return fmt.Errorf("gen: parse auth generated-list permission table %s: %w", routePermissionsPath, err)
	}
	mapped := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range spec.Names {
			if name.Name != "generatedListRoutePermissions" || i >= len(spec.Values) {
				continue
			}
			lit, ok := spec.Values[i].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := kv.Key.(*ast.BasicLit)
				if !ok || key.Kind != token.STRING {
					continue
				}
				path, err := strconv.Unquote(key.Value)
				if err == nil {
					mapped[path] = true
				}
			}
		}
		return true
	})
	var missing []string
	for _, def := range defs {
		path := "/v1/" + resource.Kebab(resource.Plural(def.Name))
		if _, exempt := routeReplacements[path]; exempt {
			continue
		}
		if !mapped[path] {
			missing = append(missing, path)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return fmt.Errorf("gen: auth generated list paths missing explicit generatedListRoutePermissions mapping in %s: %s",
			routePermissionsPath, strings.Join(missing, ", "))
	}
	return nil
}
