// Package deparse renders synced Spanner metadata back into GoogleSQL DDL.
package deparse

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/ast"
	"github.com/bytebase/omni/spanner/parser"
)

// The types of a secondary index, as IndexMetadata.type holds them.
const (
	SearchIndex = "SEARCH"
	VectorIndex = "VECTOR"
)

// defaultLocalityGroup is the locality group every database has.
const defaultLocalityGroup = "default"

// DatabaseDefinition renders a synced database as the statements that create it.
// An object comes after the ones its text names, foreign keys after all tables,
// and grants last. An object marked skip_dump is left out, as is a grant on an object
// the metadata does not hold.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var w writer
	if options := metadata.GetOptions(); len(options) > 0 {
		w.write("ALTER DATABASE " + QuoteIdentifier(metadata.GetName()) + " SET" + optionList(options))
	}
	var schemas []*metadatapb.SchemaMetadata
	for _, schema := range metadata.GetSchemas() {
		if schema.GetSkipDump() {
			continue
		}
		schemas = append(schemas, schema)
		if schema.GetName() != "" {
			w.write("CREATE SCHEMA " + QuoteIdentifier(schema.GetName()))
		}
	}
	for _, placement := range metadata.GetPlacements() {
		w.write("CREATE PLACEMENT " + QuoteIdentifier(placement.GetName()) + optionList(placement.GetOptions()))
	}
	for _, group := range metadata.GetLocalityGroups() {
		options := optionList(group.GetOptions())
		switch {
		case group.GetName() != defaultLocalityGroup:
			w.write("CREATE LOCALITY GROUP " + QuoteIdentifier(group.GetName()) + options)
		case options != "":
			w.write("ALTER LOCALITY GROUP `" + defaultLocalityGroup + "` SET" + options)
		}
	}

	objects, err := schemaObjects(schemas)
	if err != nil {
		return "", err
	}
	w.writeInOrder(objects)

	for _, role := range metadata.GetRoles() {
		w.write("CREATE ROLE " + QuoteIdentifier(role.GetName()))
	}
	held := make(map[string]bool)
	for _, o := range objects {
		held[o.key] = true
	}
	for _, grant := range metadata.GetGrants() {
		on := grant.GetName()
		if grant.GetObjectType() == "TABLE FUNCTION" {
			// Spanner makes it with the change stream it reads.
			on = strings.TrimPrefix(on, "READ_")
		}
		if grant.GetObjectType() == "ROLE" || held[objectKey(grant.GetSchema(), on)] {
			w.write(grantStatement(grant))
		}
	}
	return w.b.String(), nil
}

// SchemaDefinition renders a schema with everything in it.
func SchemaDefinition(schema *metadatapb.SchemaMetadata) (string, error) {
	return DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{schema}})
}

// TableDefinition renders a table with its indexes and foreign keys.
func TableDefinition(schema string, table *metadatapb.TableMetadata) (string, error) {
	schemas := []*metadatapb.SchemaMetadata{{Name: schema, Tables: []*metadatapb.TableMetadata{table}}}
	objects, err := schemaObjects(schemas)
	if err != nil {
		return "", err
	}
	var w writer
	w.writeInOrder(objects)
	return w.b.String(), nil
}

// ViewDefinition renders a view.
func ViewDefinition(schema string, view *metadatapb.ViewMetadata) (string, error) {
	return viewStatement(schema, view) + ";\n", nil
}

// FunctionDefinition renders a function.
func FunctionDefinition(_ string, function *metadatapb.FunctionMetadata) (string, error) {
	return function.GetDefinition() + ";\n", nil
}

// SequenceDefinition renders a sequence.
func SequenceDefinition(schema string, sequence *metadatapb.SequenceMetadata) (string, error) {
	return sequenceStatement(schema, sequence) + ";\n", nil
}

// writer writes statements.
type writer struct {
	b strings.Builder
}

func (w *writer) write(statement string) { w.b.WriteString(statement + ";\n") }

// writeInOrder writes objects in their order, but each after the ones it needs.
func (w *writer) writeInOrder(objects []*object) {
	byKey := make(map[string]*object, len(objects))
	for _, o := range objects {
		switch o.kind {
		case kindForeignKey:
			// Nothing names one.
			continue
		case kindFunction:
			byKey[o.key+callSuffix] = o
			continue
		}
		for _, name := range append([]string{o.key}, o.synonyms...) {
			byKey[name] = o
		}
	}
	visited := make(map[*object]bool, len(objects))
	var visit func(o *object)
	visit = func(o *object) {
		if visited[o] {
			return
		}
		visited[o] = true
		for _, need := range o.needs {
			if needed := byKey[need]; needed != nil {
				visit(needed)
			}
		}
		for _, statement := range o.statements {
			w.write(statement)
		}
	}
	for _, o := range objects {
		visit(o)
	}
}

// The kinds of object, in the order a dump writes them. A function comes after
// the indexes, one of which a FORCE_INDEX hint in it can name, and after the
// foreign keys and change streams, which alter their tables: the emulator does
// not alter one a function reads. A table that calls a function brings it
// forward.
const (
	kindSequence = iota
	kindTable
	kindIndex
	kindForeignKey
	kindChangeStream
	kindFunction
	kindModel
	kindView
	kindGraph
)

// object is an object of a schema with the statements that create it.
type object struct {
	kind       int
	key        string
	synonyms   []string
	statements []string
	// needs are the keys of the names the statements refer to, objects or not.
	needs []string
}

// objectKey identifies an object. The objects of a schema share their names, and
// Spanner ignores the case of one.
func objectKey(schema, name string) string { return strings.ToLower(schema + "." + name) }

// callSuffix ends the key of a function that is called. A built-in function can
// have the name of a view or table.
const callSuffix = "()"

// schemaObjects lists the objects of the schemas by kind.
func schemaObjects(schemas []*metadatapb.SchemaMetadata) ([]*object, error) {
	var objects []*object
	for _, schema := range schemas {
		in := schema.GetName()
		add := func(kind int, name, statement string, needs []string) *object {
			o := &object{kind: kind, key: objectKey(in, name), statements: []string{statement}, needs: needs}
			objects = append(objects, o)
			return o
		}
		for _, sequence := range schema.GetSequences() {
			if !sequence.GetSkipDump() {
				add(kindSequence, sequence.GetName(), sequenceStatement(in, sequence), nil)
			}
		}
		for _, function := range schema.GetFunctions() {
			if !function.GetSkipDump() {
				add(kindFunction, function.GetName(), function.GetDefinition(), references(function.GetDefinition()))
			}
		}
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				continue
			}
			o := add(kindTable, table.GetName(), tableStatement(in, table), tableReferences(in, table))
			for _, synonym := range schema.GetSynonyms() {
				if objectKey(synonym.GetTargetSchema(), synonym.GetTargetName()) == o.key {
					o.synonyms = append(o.synonyms, objectKey(in, synonym.GetName()))
					o.statements = append(o.statements, "ALTER TABLE "+path(in, table.GetName())+" ADD SYNONYM "+path(in, synonym.GetName()))
				}
			}
			for _, index := range table.GetIndexes() {
				if index.GetPrimary() {
					continue
				}
				if len(index.GetExpressions()) == 0 {
					return nil, fmt.Errorf("index %s: its columns are not in the metadata", path(in, index.GetName()))
				}
				add(kindIndex, index.GetName(), indexStatement(in, table.GetName(), index), []string{o.key})
			}
			for _, key := range table.GetForeignKeys() {
				name := path(in, table.GetName())
				if len(key.GetColumns()) == 0 || len(key.GetReferencedColumns()) == 0 {
					return nil, fmt.Errorf("foreign key %s of table %s: its columns are not in the metadata", key.GetName(), name)
				}
				objects = append(objects, &object{kind: kindForeignKey, statements: []string{"ALTER TABLE " + name + " ADD " + foreignKey(key)}})
			}
		}
		for _, model := range schema.GetModels() {
			add(kindModel, model.GetName(), modelStatement(in, model), nil)
		}
		for _, view := range schema.GetViews() {
			if !view.GetSkipDump() {
				add(kindView, view.GetName(), viewStatement(in, view), references(view.GetDefinition()))
			}
		}
		for _, graph := range schema.GetPropertyGraphs() {
			var needs []string
			for _, element := range slices.Concat(graph.GetNodes(), graph.GetEdges()) {
				needs = append(needs, objectKey(element.GetSchema(), element.GetTable()))
			}
			add(kindGraph, graph.GetName(), graphStatement(in, graph), needs)
		}
		for _, stream := range schema.GetChangeStreams() {
			add(kindChangeStream, stream.GetName(), changeStreamStatement(in, stream), nil)
		}
	}
	slices.SortStableFunc(objects, func(a, b *object) int { return cmp.Compare(a.kind, b.kind) })
	return objects, nil
}

// tableReferences lists the names the expressions of a table refer to, and the
// table it is interleaved in.
func tableReferences(schema string, table *metadatapb.TableMetadata) []string {
	var needs []string
	if parent := table.GetInterleave().GetTable(); parent != "" {
		needs = append(needs, objectKey(schema, parent))
	}
	expressions := make([]string, 0, len(table.GetColumns())+len(table.GetCheckConstraints()))
	for _, column := range table.GetColumns() {
		expressions = append(expressions, column.GetDefault(), column.GetGeneration().GetExpression())
	}
	for _, check := range table.GetCheckConstraints() {
		expressions = append(expressions, check.GetExpression())
	}
	for _, expression := range expressions {
		if expression != "" {
			needs = append(needs, references("SELECT "+expression)...)
		}
	}
	return needs
}

// references lists the keys of the tables, functions, sequences, models and
// graphs a statement names. A key may be of no object, as a built-in function's
// is.
func references(statement string) []string {
	var keys []string
	add := func(parts ...string) {
		switch len(parts) {
		case 1:
			keys = append(keys, objectKey("", parts[0]))
		case 2:
			keys = append(keys, objectKey(parts[0], parts[1]))
		}
	}
	file, err := parser.Parse(statement)
	if err != nil {
		// The server accepted the statement and the parser does not know all of
		// its syntax. Every name in it may be an object's then, which at worst
		// writes one object earlier than its kind.
		tokens, _ := parser.Tokenize(statement)
		for i, token := range tokens {
			name := strings.Trim(statement[token.Loc.Start:token.Loc.End], "`")
			add(name)
			add(name + callSuffix)
			if i >= 2 && statement[tokens[i-1].Loc.Start:tokens[i-1].Loc.End] == "." {
				schema := statement[tokens[i-2].Loc.Start:tokens[i-2].Loc.End]
				add(strings.Trim(schema, "`"), name)
				add(strings.Trim(schema, "`"), name+callSuffix)
			}
		}
		return keys
	}
	ast.Walk(&referenceVisitor{add: add, ctes: make(map[string]bool)}, file)
	return keys
}

// referenceVisitor adds the names a tree refers to, but not those of the CTEs in
// scope.
type referenceVisitor struct {
	add  func(parts ...string)
	ctes map[string]bool
}

func (v *referenceVisitor) Visit(node ast.Node) ast.Visitor {
	switch n := node.(type) {
	case *ast.QueryStmt:
		// A query's CTEs are in scope in it alone.
		query := &referenceVisitor{add: v.add, ctes: maps.Clone(v.ctes)}
		if n.With == nil {
			return query
		}
		query.define(n.With)
		rest := *n
		rest.With = nil
		ast.Walk(query, &rest)
		return nil
	case *ast.PipeWith:
		v.define(n.With)
		return nil
	case *ast.TableExpr:
		v.addTable(n.Path)
	case *ast.CallArg:
		v.addTable(n.Path)
	case *ast.FuncCall:
		if n.Name != nil {
			parts := slices.Clone(n.Name.Parts)
			parts[len(parts)-1] += callSuffix
			v.add(parts...)
		}
	case *ast.SequenceArg:
		v.addPath(n.Path)
	case *ast.GraphTableQuery:
		v.addPath(n.Graph)
	case *ast.GraphSubqueryExpr:
		v.addPath(n.Graph)
	case *ast.GraphExistsExpr:
		v.addPath(n.Graph)
	case *ast.GQLStmt:
		v.addPath(n.Name)
	}
	return v
}

// define puts the CTEs of a WITH in scope. One sees those before it, and all of
// them in a WITH RECURSIVE.
func (v *referenceVisitor) define(with *ast.WithClause) {
	if with.Recursive {
		for _, cte := range with.CTEs {
			v.ctes[strings.ToLower(cte.Name)] = true
		}
	}
	for _, cte := range with.CTEs {
		ast.Walk(v, cte.Query)
		v.ctes[strings.ToLower(cte.Name)] = true
	}
}

func (v *referenceVisitor) addTable(path *ast.PathExpr) {
	if path != nil && (len(path.Parts) != 1 || !v.ctes[strings.ToLower(path.Parts[0])]) {
		v.addPath(path)
	}
}

func (v *referenceVisitor) addPath(path *ast.PathExpr) {
	if path != nil {
		v.add(path.Parts...)
	}
}
