// Package deparse renders Doris schema metadata back into SQL DDL.
package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/doris/ast"
	metadatapb "github.com/bytebase/omni/metadata"
)

// SyncMaterializedViewType is the type of the index a synchronous materialized
// view is synced as: Doris keeps one as an index of its base table.
const SyncMaterializedViewType = "MATERIALIZED VIEW"

// kind is what an object is, in the order a definition writes them: a global
// function before the database's functions, which may call it, and both before
// the views and materialized views that call either.
type kind int

const (
	kindTable kind = iota
	kindSyncMaterializedView
	kindGlobalFunction
	kindFunction
	kindView
	kindMaterializedView
	kindProcedure
)

func (k kind) String() string {
	return [...]string{"Table", "Synchronous materialized view", "Global function", "Function", "View", "Materialized view", "Procedure"}[k]
}

// object is one object a definition writes: the statement that creates it, and
// the relations of the same database that statement reads.
type object struct {
	kind kind
	name string
	// table is the base table of a synchronous materialized view, whose name is
	// its table's alone.
	table string
	stmt  string
	reads []string
}

// DatabaseDefinition renders a synced Doris database as the statements that
// create it: tables, their synchronous materialized views, functions, views and
// materialized views, each after what it reads, and procedures. Each statement
// is the one the server states for the object, which a sync reads because
// information_schema holds no key model, distribution, properties or partitions.
//
// A view's statement names the database it was read from, so the script restores
// into a database of that name, which the caller creates. Doris takes a
// synchronous materialized view's creation as an asynchronous schema change and
// refuses the next one on the same table until it finishes, so applying a script
// with several on one table means waiting between them.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	objects, err := databaseObjects(metadata)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, o := range orderObjects(objects) {
		b.WriteString(o.definition())
	}
	return b.String(), nil
}

// databaseObjects returns the objects of a database with their statements.
func databaseObjects(metadata *metadatapb.DatabaseSchemaMetadata) ([]*object, error) {
	var objects []*object
	add := func(o *object) { objects = append(objects, o) }
	for _, schema := range metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				continue
			}
			add(&object{kind: kindTable, name: table.GetName(), stmt: table.GetCreateOptions()})
			for _, index := range table.GetIndexes() {
				if index.GetType() == SyncMaterializedViewType {
					add(&object{kind: kindSyncMaterializedView, name: index.GetName(), table: table.GetName(), stmt: index.GetDefinition()})
				}
			}
		}
		for _, function := range schema.GetFunctions() {
			if !function.GetSkipDump() {
				add(&object{kind: kindFunction, name: function.GetSignature(), stmt: function.GetDefinition()})
			}
		}
		for _, view := range schema.GetViews() {
			if !view.GetSkipDump() {
				add(&object{kind: kindView, name: view.GetName(), stmt: view.GetDefinition()})
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if !view.GetSkipDump() {
				add(&object{kind: kindMaterializedView, name: view.GetName(), stmt: view.GetDefinition()})
			}
		}
		for _, procedure := range schema.GetProcedures() {
			if !procedure.GetSkipDump() {
				add(&object{kind: kindProcedure, name: procedure.GetName(), stmt: procedure.GetDefinition()})
			}
		}
	}
	for _, o := range objects {
		if err := o.prepare(metadata.GetName()); err != nil {
			return nil, fmt.Errorf("%s %q: %w", strings.ToLower(o.kind.String()), o.name, err)
		}
	}
	return objects, nil
}

// prepare turns the statement the server states into the one a restore runs,
// and reads what it depends on.
func (o *object) prepare(database string) error {
	if o.stmt == "" {
		return errors.New("its statement is not in the metadata")
	}
	switch o.kind {
	case kindFunction:
		source, err := aliasFunctionSource(o.stmt)
		if err != nil {
			return err
		}
		if o.stmt = source; isGlobalFunction(source) {
			o.kind = kindGlobalFunction
			o.stmt, err = globalFunctionIfNotExists(source)
		}
		return err
	case kindView, kindMaterializedView:
		refs, err := DefinitionReferences(o.stmt, database)
		if err != nil {
			return err
		}
		o.reads = refs.Relations
	}
	return nil
}

// definition writes an object's statement under a header naming it.
func (o *object) definition() string {
	header := fmt.Sprintf("--\n-- %s structure for ", o.kind)
	switch o.kind {
	case kindSyncMaterializedView:
		// No header: Doris keeps a comment that precedes CREATE MATERIALIZED
		// VIEW as part of the view's definition, so a header would come back
		// inside the statement of the next dump.
		return o.stmt + ";\n\n"
	case kindFunction, kindGlobalFunction:
		// The name is a signature, which is not an identifier.
		return header + o.name + "\n--\n" + o.stmt + ";\n\n"
	case kindProcedure:
		// A procedure's body holds semicolons, so it is written between
		// DELIMITER directives, as a client applies it.
		return header + quoteIdentifier(o.name) + "\n--\nDELIMITER ;;\n" + o.stmt + ";;\nDELIMITER ;\n\n"
	default:
		return header + quoteIdentifier(o.name) + "\n--\n" + o.stmt + ";\n\n"
	}
}

// orderObjects puts the objects in the order a restore replays: by kind, except
// that views and materialized views share one dependency order, since a view may
// read a materialized view and either may read another of its kind.
func orderObjects(objects []*object) []*object {
	var before, definitions, after []*object
	for _, o := range sortObjects(objects) {
		switch o.kind {
		case kindView, kindMaterializedView:
			definitions = append(definitions, o)
		case kindProcedure:
			after = append(after, o)
		default:
			before = append(before, o)
		}
	}
	return slices.Concat(before, orderDefinitions(definitions), after)
}

// orderDefinitions orders views and materialized views so that each follows
// every one of them that it reads, names breaking ties so the order is
// deterministic. A reference cycle cannot exist on the server, which refuses the
// creation that would close it; were one read anyway, the remaining objects are
// written in name order so that none is lost.
func orderDefinitions(definitions []*object) []*object {
	pending := slices.SortedStableFunc(slices.Values(definitions), func(a, b *object) int { return cmp.Compare(a.name, b.name) })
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

// sortObjects orders objects by kind and then by name, a synchronous
// materialized view by its base table first: its name may repeat across tables.
func sortObjects(objects []*object) []*object {
	return slices.SortedStableFunc(slices.Values(objects), func(a, b *object) int {
		return cmp.Or(cmp.Compare(a.kind, b.kind), cmp.Compare(a.table, b.table), cmp.Compare(a.name, b.name))
	})
}

// isGlobalFunction reports whether stmt creates a global function, which
// belongs to the server rather than to a database.
func isGlobalFunction(stmt string) bool {
	fields := strings.Fields(stmt)
	return len(fields) > 1 && strings.EqualFold(fields[0], "CREATE") && strings.EqualFold(fields[1], "GLOBAL")
}

// globalFunctionIfNotExists adds IF NOT EXISTS to the CREATE GLOBAL FUNCTION
// statement the server states, before the function's name. The function is the
// server's, not the database's: on the server the metadata came from it is still
// there when the script replays, and a restore there keeps the one it finds.
func globalFunctionIfNotExists(stmt string) (string, error) {
	parsed, err := parseOne(stmt)
	if err != nil {
		return "", err
	}
	create, ok := parsed.(*ast.CreateFunctionStmt)
	if !ok || !create.Global || create.Name == nil {
		return "", fmt.Errorf("%T is not a global function's definition", parsed)
	}
	if create.IfNotExists {
		return stmt, nil
	}
	at := create.Name.Loc.Start
	if at < 0 || at > len(stmt) {
		return "", fmt.Errorf("no position for the function's name in %q", stmt)
	}
	return stmt[:at] + "IF NOT EXISTS " + stmt[at:], nil
}

// quoteIdentifier writes name in backquotes, as SQL and a header take it.
func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
