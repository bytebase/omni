// Package deparse renders synced Spanner metadata back into GoogleSQL DDL.
package deparse

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	spanneranalysis "github.com/bytebase/omni/spanner/analysis"
	"github.com/bytebase/omni/spanner/ast"
	"github.com/bytebase/omni/spanner/parser"
)

// The types of a secondary index, as IndexMetadata.type holds them.
const (
	SearchIndex = "SEARCH"
	VectorIndex = "VECTOR"
)

// The types of the objects that have no message of their own, as
// ObjectMetadata.type holds them.
const (
	Placement     = "PLACEMENT"
	LocalityGroup = "LOCALITY GROUP"
	Role          = "ROLE"
	ChangeStream  = "CHANGE STREAM"
	Model         = "MODEL"
	PropertyGraph = "PROPERTY GRAPH"
)

// DefaultLocalityGroup is the locality group every database has, which is
// altered and not created.
const DefaultLocalityGroup = "default"

// NullFiltered is the clause of an index that leaves out a row with a NULL key.
const NullFiltered = "NULL_FILTERED"

// interleaveIn starts the clause that keeps rows with their parent's.
const interleaveIn = "INTERLEAVE IN "

// DatabaseDefinition renders a synced database as the statements that create it.
// An object comes after the ones its text names, foreign keys after all tables,
// and grants last. An object marked skip_dump is left out, as is a grant on an object
// the metadata does not hold.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var w writer
	for _, alter := range metadata.GetAlters() {
		w.write("ALTER DATABASE " + QuoteIdentifier(metadata.GetName()) + " " + alter)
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
	writeObjects := func(roles bool) {
		for _, object := range metadata.GetOtherObjects() {
			if roles == (object.GetType() == Role) {
				for _, statement := range objectStatements("", object) {
					w.write(statement)
				}
			}
		}
	}
	writeObjects(false)

	objects, err := schemaObjects(schemas)
	if err != nil {
		return "", err
	}
	w.writeInOrder(objects)

	writeObjects(true)
	held := make(map[string]bool)
	for _, o := range objects {
		held[o.key] = true
	}
	for _, grant := range metadata.GetGrantStatements() {
		if on := grantedOn(grant); on == "" || held[on] {
			w.write(grant)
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
			o := add(kindTable, table.GetName(), tableStatement(in, table), tableReferences(table))
			for _, synonym := range schema.GetSynonyms() {
				if objectKey(synonym.GetTargetSchema(), synonym.GetTargetName()) == o.key {
					o.synonyms = append(o.synonyms, objectKey(in, synonym.GetName()))
					o.statements = append(o.statements, "ALTER TABLE "+Path(in, table.GetName())+" ADD SYNONYM "+Path(in, synonym.GetName()))
				}
			}
			for _, index := range table.GetIndexes() {
				if index.GetPrimary() {
					continue
				}
				if len(index.GetExpressions()) == 0 {
					return nil, fmt.Errorf("index %s: its columns are not in the metadata", Path(in, index.GetName()))
				}
				add(kindIndex, index.GetName(), indexStatement(in, table.GetName(), index), []string{o.key})
			}
			for _, key := range table.GetForeignKeys() {
				name := Path(in, table.GetName())
				if len(key.GetColumns()) == 0 || len(key.GetReferencedColumns()) == 0 {
					return nil, fmt.Errorf("foreign key %s of table %s: its columns are not in the metadata", key.GetName(), name)
				}
				objects = append(objects, &object{kind: kindForeignKey, statements: []string{"ALTER TABLE " + name + " ADD " + foreignKey(key)}})
			}
		}
		for _, view := range schema.GetViews() {
			if !view.GetSkipDump() {
				add(kindView, view.GetName(), viewStatement(in, view), references(view.GetDefinition()))
			}
		}
		for _, other := range schema.GetOtherObjects() {
			o := &object{kind: kindChangeStream, key: objectKey(in, other.GetName()), statements: objectStatements(in, other)}
			switch other.GetType() {
			case Model:
				o.kind = kindModel
			case PropertyGraph:
				o.kind = kindGraph
				o.needs = references(o.statements[0])
			}
			objects = append(objects, o)
		}
	}
	slices.SortStableFunc(objects, func(a, b *object) int { return cmp.Compare(a.kind, b.kind) })
	return objects, nil
}

// tableReferences lists the names the expressions of a table refer to, and the
// table it is interleaved in.
func tableReferences(table *metadatapb.TableMetadata) []string {
	var needs []string
	for _, clause := range table.GetClauses() {
		if parent, ok := strings.CutPrefix(clause, interleaveIn); ok {
			parent, _, _ = strings.Cut(strings.TrimPrefix(parent, "PARENT "), " ON DELETE ")
			needs = append(needs, references("SELECT * FROM "+parent)...)
		}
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

// grantedOn returns the key of the object a grant is on, or empty for a grant of
// a role.
func grantedOn(statement string) string {
	file, err := parser.Parse(statement)
	if err != nil || len(file.Stmts) != 1 {
		return ""
	}
	grant, ok := file.Stmts[0].(*ast.GrantStmt)
	if !ok || len(grant.Path.Parts) == 0 {
		return ""
	}
	var schema string
	parts := grant.Path.Parts
	name := parts[len(parts)-1]
	if len(parts) > 1 {
		schema = parts[0]
	}
	if len(grant.ObjectType) == 2 && strings.EqualFold(grant.ObjectType[0], "TABLE") {
		// Spanner makes a table function with the change stream it reads.
		name = strings.TrimPrefix(name, "READ_")
	}
	return objectKey(schema, name)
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
	for _, name := range spanneranalysis.NamedObjects(file) {
		add(name.Schema, name.Name)
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncCall:
			if n.Name != nil {
				parts := slices.Clone(n.Name.Parts)
				parts[len(parts)-1] += callSuffix
				add(parts...)
			}
		case *ast.SequenceArg:
			if n.Path != nil {
				add(n.Path.Parts...)
			}
		}
		return true
	})
	return keys
}
