package deparse

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/doris/ast"
	dorisparser "github.com/bytebase/omni/doris/parser"
)

// internalCatalog is the catalog Doris keeps its own databases in, which a
// synced database is in.
const internalCatalog = "internal"

// References is what a definition names in its database. Each name is as the
// statement writes it, once for each time.
type References struct {
	// Relations are the tables, views and materialized views it reads.
	Relations []string
	// Functions are the functions it calls by a name qualified with the
	// database, which is how a view states a call to one that is not built in.
	Functions []string
	// UnqualifiedFunctions are the functions it calls by a bare name: a
	// built-in one's, and any function's in an alias function's body.
	UnqualifiedFunctions []string
}

// DefinitionReferences returns what a view's query, or the CREATE statement of a
// view, a materialized view or a function, names in database. The text is the
// server's own, which qualifies every object a view reads with its catalog and
// database, so an unqualified relation is a common table expression: taking
// one for an object would invent a dependency that can reverse a real one.
func DefinitionReferences(stmt, database string) (*References, error) {
	if isAliasFunction(stmt) {
		escaped, err := escapeRenderedStrings(stmt)
		if err != nil {
			return nil, err
		}
		stmt = escaped
	}
	parsed, err := parseOne(stmt)
	if err != nil {
		return nil, err
	}
	var root ast.Node
	switch s := parsed.(type) {
	case *ast.CreateViewStmt:
		root = s.Query
	case *ast.CreateMTMVStmt:
		root = s.Query
	case *ast.CreateFunctionStmt:
		root = s.Body
	case *ast.SelectStmt, *ast.SetOpStmt:
		root = parsed
	default:
		return nil, fmt.Errorf("%T is not a query, or the definition of a view, a materialized view or a function", parsed)
	}
	refs := &References{}
	if root == nil {
		return refs, nil
	}
	var collect func(node ast.Node)
	collect = func(node ast.Node) {
		ast.Inspect(node, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.TableRef:
				// A table-valued function such as mv_infos() is not an object
				// of the database.
				if n.Func == nil {
					if name := nameInDatabase(n.Name, database); name != "" {
						refs.Relations = append(refs.Relations, name)
					}
				}
			case *ast.FuncCallExpr:
				if n.Name != nil && len(n.Name.Parts) == 1 {
					refs.UnqualifiedFunctions = append(refs.UnqualifiedFunctions, n.Name.Parts[0])
				} else if name := nameInDatabase(n.Name, database); name != "" {
					refs.Functions = append(refs.Functions, name)
				}
			case *ast.SubqueryExpr:
				// Walk keeps a subquery body as a leaf and holds the parsed body
				// in Query, so a reference inside a scalar, EXISTS or IN
				// subquery is a reference all the same.
				collect(n.Query)
				return false
			}
			return true
		})
	}
	collect(root)
	return refs, nil
}

// nameInDatabase returns the object a qualified name names when it is in
// database, and "" when it is in another database or catalog.
func nameInDatabase(name *ast.ObjectName, database string) string {
	if name == nil {
		return ""
	}
	parts := name.Parts
	if len(parts) == 3 && strings.EqualFold(parts[0], internalCatalog) {
		parts = parts[1:]
	}
	if len(parts) == 2 && strings.EqualFold(parts[0], database) {
		return parts[1]
	}
	return ""
}

// parseOne parses the one statement stmt holds.
func parseOne(stmt string) (ast.Node, error) {
	file, err := dorisparser.Parse(stmt)
	if err != nil {
		return nil, err
	}
	if len(file.Stmts) != 1 {
		return nil, fmt.Errorf("%d statements, want one", len(file.Stmts))
	}
	return file.Stmts[0], nil
}
