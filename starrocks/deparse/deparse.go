// Package deparse renders StarRocks schema metadata back into SQL DDL.
package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/starrocks/ast"
	srparser "github.com/bytebase/omni/starrocks/parser"
)

// object is one object a definition writes: the statement that creates it, and
// the objects of the same database that statement reads.
type object struct {
	kind  string
	name  string
	stmt  string
	reads []string
}

// DatabaseDefinition renders a synced StarRocks database as the statements that
// create it: its tables, and then its views and materialized views, each after
// what it reads. Each statement is the one the server states for the object,
// which a sync reads because information_schema holds no key model,
// distribution, properties or partitions.
//
// A view's statement names the database it was read from, so the script restores
// into a database of that name, which the caller creates.
//
// Two object kinds no statement states are not in the metadata: a rollup, whose
// catalogue definition restores a rollup of another key model, and a
// user-defined function, which has no SHOW CREATE form.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var tables, definitions []*object
	for _, schema := range metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			if !table.GetSkipDump() {
				tables = append(tables, &object{kind: "Table", name: table.GetName(), stmt: table.GetCreateOptions()})
			}
		}
		for _, view := range schema.GetViews() {
			if !view.GetSkipDump() {
				definitions = append(definitions, &object{kind: "View", name: view.GetName(), stmt: view.GetDefinition()})
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if !view.GetSkipDump() {
				definitions = append(definitions, &object{kind: "Materialized view", name: view.GetName(), stmt: view.GetDefinition()})
			}
		}
	}
	for _, o := range definitions {
		var err error
		if o.reads, err = definitionReads(o.stmt, metadata.GetName()); err != nil {
			return "", fmt.Errorf("%s %q: %w", strings.ToLower(o.kind), o.name, err)
		}
	}
	var b strings.Builder
	for _, o := range append(sortObjects(tables), orderDefinitions(definitions)...) {
		if o.stmt == "" {
			return "", fmt.Errorf("%s %q: %w", strings.ToLower(o.kind), o.name, errNoStatement)
		}
		fmt.Fprintf(&b, "--\n-- %s structure for %s\n--\n%s;\n\n", o.kind, quoteIdentifier(o.name), o.stmt)
	}
	return b.String(), nil
}

var errNoStatement = errors.New("its statement is not in the metadata")

// definitionReads returns the objects in database that a view's or a
// materialized view's definition reads. The definition is the server's own
// rendering, so every object reference is qualified with its database and the
// parser sees the statement the server stored.
func definitionReads(stmt, database string) ([]string, error) {
	if stmt == "" {
		return nil, errNoStatement
	}
	file, err := srparser.Parse(stmt)
	if err != nil {
		return nil, err
	}
	if len(file.Stmts) != 1 {
		return nil, fmt.Errorf("%d statements, want one", len(file.Stmts))
	}
	var query ast.Node
	switch s := file.Stmts[0].(type) {
	case *ast.CreateViewStmt:
		query = s.Query
	case *ast.CreateMTMVStmt:
		query = s.Query
	default:
		return nil, fmt.Errorf("%T is not a view or materialized view definition", file.Stmts[0])
	}
	var reads []string
	var collect func(node ast.Node)
	collect = func(node ast.Node) {
		ast.Inspect(node, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.TableRef:
				// A FROM-subquery packs its text into Name; Walk visits the
				// Subquery node instead, which the case below reads.
				if n.Subquery == nil {
					if name := nameInDatabase(n.Name, database); name != "" {
						reads = append(reads, name)
					}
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
	collect(query)
	return reads, nil
}

// nameInDatabase returns the object a table reference names when it is in
// database, and "" when it is not: a reference to another database is not the
// script's to create. SHOW CREATE states every object a view or materialized
// view reads with two parts, the definition having been read in the session's
// catalog, so an unqualified name is a CTE and taking one for an object would
// invent a dependency that can reverse a real one: a view named like a CTE in
// another definition's WITH clause would read that definition and be read by it.
func nameInDatabase(name *ast.ObjectName, database string) string {
	if name == nil || len(name.Parts) != 2 || !strings.EqualFold(name.Parts[0], database) {
		return ""
	}
	return name.Parts[1]
}

// orderDefinitions orders views and materialized views so that each follows
// every one of them that it reads, names breaking ties so the order is
// deterministic: either kind may read the other. A reference cycle cannot exist
// on the server, which refuses the creation that would close it; were one read
// anyway, the remaining objects are written in name order so that none is lost.
func orderDefinitions(definitions []*object) []*object {
	pending := sortObjects(definitions)
	waiting := make(map[string]bool, len(pending))
	for _, o := range pending {
		waiting[o.name] = true
	}
	ordered := make([]*object, 0, len(pending))
	for len(pending) > 0 {
		var blocked []*object
		for _, o := range pending {
			if slices.ContainsFunc(o.reads, func(name string) bool { return waiting[name] }) {
				blocked = append(blocked, o)
				continue
			}
			ordered = append(ordered, o)
			delete(waiting, o.name)
		}
		if len(blocked) == len(pending) {
			ordered = append(ordered, blocked[0])
			delete(waiting, blocked[0].name)
			blocked = blocked[1:]
		}
		pending = blocked
	}
	return ordered
}

func sortObjects(objects []*object) []*object {
	return slices.SortedStableFunc(slices.Values(objects), func(a, b *object) int { return cmp.Compare(a.name, b.name) })
}

// quoteIdentifier writes name in backquotes, as a header takes it.
func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
