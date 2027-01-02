// Package deparse renders synced BigQuery metadata back into GoogleSQL DDL.
package deparse

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/bigquery/analysis"
	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/bigquery/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// object is a view, materialized view or routine, which can read others.
type object struct {
	name, stmt string
	routine    bool
	visited    bool
}

// DatabaseDefinition renders a synced dataset as the statements that create it: its
// tables, their search indexes and foreign keys, and then its routines and views,
// each after the ones it reads. The metadata does not state the project, so a
// dataset of the same name in another project counts as this one in that order. An
// object marked skip_dump is a comment.
//
// A name is written without its dataset, which the caller creates and runs the
// script in. A query or a routine's body names the dataset it was read from, so
// the script restores into a dataset of that name.
//
// BigQuery states no definition of a row access policy or a model. It makes no
// vector index on a table without rows, so the sync reads none.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) string {
	var b strings.Builder
	write := func(stmt string) { b.WriteString(stmt + ";\n\n") }
	leaveOut := func(kind, name string) {
		fmt.Fprintf(&b, "-- %s %s is left out\n\n", kind, QuoteIdentifier(name))
	}
	var afterTables []string
	var functions, views, procedures []*object
	for _, schema := range metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			name := QuoteIdentifier(table.GetName())
			switch {
			case table.GetSkipDump():
				leaveOut("TABLE", table.GetName())
				continue
			case table.GetQuery() != "":
				views = append(views, &object{name: table.GetName(), stmt: tableStatement(table)})
			default:
				write(tableStatement(table))
				views = append(views, &object{name: table.GetName(), visited: true})
			}
			for _, index := range table.GetIndexes() {
				if !index.GetPrimary() {
					afterTables = append(afterTables, fmt.Sprintf("CREATE %s INDEX %s ON %s (%s)%s", index.GetType(), QuoteIdentifier(index.GetName()), name,
						strings.Join(index.GetExpressions(), ", "), optionList("", index.GetOptions())))
				}
			}
			for _, key := range table.GetForeignKeys() {
				afterTables = append(afterTables, "ALTER TABLE "+name+" ADD "+foreignKey(key))
			}
		}
		for _, function := range schema.GetFunctions() {
			functions = append(functions, &object{name: function.GetName(), stmt: function.GetDefinition(), routine: true})
		}
		for _, view := range schema.GetViews() {
			if view.GetSkipDump() {
				leaveOut("VIEW", view.GetName())
				continue
			}
			views = append(views, &object{name: view.GetName(), stmt: viewStatement(view)})
		}
		for _, procedure := range schema.GetProcedures() {
			procedures = append(procedures, &object{name: procedure.GetName(), stmt: procedure.GetDefinition(), routine: true})
		}
	}
	for _, stmt := range afterTables {
		write(stmt)
	}
	writeInOrder(metadata.GetName(), slices.Concat(functions, views, procedures), write)
	return b.String()
}

// writeInOrder writes each object after the ones it reads. A routine can have
// the name of a view. A dataset can be case-insensitive, so a relation without the
// exact name is one in another case.
func writeInOrder(dataset string, objects []*object, write func(string)) {
	relations, folded, routines := make(map[string]*object), make(map[string]*object), make(map[string]*object)
	for _, o := range objects {
		if o.routine {
			routines[o.name] = o
		} else {
			relations[o.name] = o
			folded[strings.ToLower(o.name)] = o
		}
	}
	var visit func(o *object)
	visit = func(o *object) {
		if o == nil || o.visited {
			return
		}
		o.visited = true
		readRelations, readRoutines := references(dataset, o.stmt)
		for _, name := range readRelations {
			visit(cmp.Or(relations[name], folded[strings.ToLower(name)]))
		}
		for _, name := range readRoutines {
			visit(routines[name])
		}
		write(o.stmt)
	}
	for _, o := range objects {
		visit(o)
	}
}

// references returns the relations and the routines a statement reads from the
// dataset, or none for one omni does not read. The body of a procedure is a script
// of its own.
func references(dataset, stmt string) (relations, routines []string) {
	file, err := parser.Parse(stmt)
	if err != nil {
		return nil, nil
	}
	relations, routines = analysis.References(file, dataset)
	for _, node := range file.Stmts {
		if procedure, ok := node.(*ast.CreateProcedureStmt); ok {
			bodyRelations, bodyRoutines := references(dataset, procedure.BodyText)
			relations, routines = append(relations, bodyRelations...), append(routines, bodyRoutines...)
		}
	}
	return relations, routines
}

// tableStatement writes a table without its foreign keys, which can name a table
// that comes later.
func tableStatement(table *metadatapb.TableMetadata) string {
	var b strings.Builder
	b.WriteString("CREATE " + cmp.Or(table.GetKind(), "TABLE") + " " + QuoteIdentifier(table.GetName()))
	var elements []string
	for _, column := range table.GetColumns() {
		// The statement of a materialized view or an external table does not state
		// every column.
		if column.GetDeclaredType() != "" {
			elements = append(elements, columnDefinition(column))
		}
	}
	for _, index := range table.GetIndexes() {
		if index.GetPrimary() {
			elements = append(elements, "PRIMARY KEY ("+nameList(index.GetExpressions())+") NOT ENFORCED")
		}
	}
	if len(elements) > 0 {
		b.WriteString(" (\n  " + strings.Join(elements, ",\n  ") + "\n)")
	}
	if table.GetCollation() != "" {
		b.WriteString("\nDEFAULT COLLATE " + strconv.Quote(table.GetCollation()))
	}
	if table.GetPartitionBy() != "" {
		b.WriteString("\n" + table.GetPartitionBy())
	}
	if len(table.GetSortingKeys()) > 0 {
		b.WriteString("\nCLUSTER BY " + strings.Join(table.GetSortingKeys(), ", "))
	}
	writeClauses(&b, table.GetComment(), table.GetClauses())
	if table.GetQuery() != "" {
		b.WriteString("\nAS " + table.GetQuery())
	}
	return b.String()
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	stmt := QuoteIdentifier(column.GetName()) + " " + column.GetDeclaredType()
	if generation := column.GetGeneration(); generation != nil {
		stmt += " GENERATED ALWAYS AS (" + generation.GetExpression() + ") STORED"
	} else if value := column.GetDefault(); value != "" && value != "NULL" {
		stmt += " DEFAULT " + value
	}
	// BigQuery calls an array not nullable, and refuses NOT NULL on one.
	if !column.GetNullable() && !strings.HasPrefix(column.GetDeclaredType(), "ARRAY<") {
		stmt += " NOT NULL"
	}
	return stmt + optionList(column.GetComment(), column.GetOptions())
}

func viewStatement(view *metadatapb.ViewMetadata) string {
	var b strings.Builder
	b.WriteString("CREATE VIEW " + QuoteIdentifier(view.GetName()))
	if view.GetListsColumns() {
		var columns []string
		for _, column := range view.GetColumns() {
			columns = append(columns, QuoteIdentifier(column.GetName())+optionList(column.GetComment(), column.GetOptions()))
		}
		b.WriteString(" (\n  " + strings.Join(columns, ",\n  ") + "\n)")
	}
	writeClauses(&b, view.GetComment(), view.GetClauses())
	b.WriteString("\nAS " + view.GetDefinition())
	return b.String()
}

func foreignKey(key *metadatapb.ForeignKeyMetadata) string {
	var stmt string
	// BigQuery names a key that states no name fk$1.
	if !strings.Contains(key.GetName(), "$") {
		stmt = "CONSTRAINT " + QuoteIdentifier(key.GetName()) + " "
	}
	table := QuoteIdentifier(key.GetReferencedTable())
	if key.GetReferencedDatabase() != "" {
		table = "`" + key.GetReferencedDatabase() + "`." + table
	}
	return stmt + "FOREIGN KEY (" + nameList(key.GetColumns()) + ") REFERENCES " + table + " (" + nameList(key.GetReferencedColumns()) + ") NOT ENFORCED"
}

const optionsPrefix = "OPTIONS ("

// writeClauses writes the clauses, with the comment as the first of the options.
func writeClauses(b *strings.Builder, comment string, clauses []string) {
	for _, clause := range clauses {
		if options, ok := strings.CutPrefix(clause, optionsPrefix); ok && comment != "" {
			clause = optionsPrefix + description(comment) + ", " + options
			comment = ""
		}
		b.WriteString("\n" + clause)
	}
	if comment != "" {
		b.WriteString("\n" + Options([]string{description(comment)}))
	}
}

func description(comment string) string { return "description=" + strconv.Quote(comment) }

// Options renders an OPTIONS clause of options, each name=value.
func Options(options []string) string { return optionsPrefix + strings.Join(options, ", ") + ")" }

func optionList(comment string, options []string) string {
	if comment != "" {
		options = append([]string{description(comment)}, options...)
	}
	if len(options) == 0 {
		return ""
	}
	return " " + Options(options)
}

func nameList(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = QuoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

// QuoteIdentifier returns a name as DDL takes it, in backquotes when it is a
// reserved keyword or holds a character a bare name cannot.
func QuoteIdentifier(name string) string {
	bare := name != "" && !parser.IsReservedKeyword(name)
	for i, c := range name {
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			bare = false
		}
	}
	if bare {
		return name
	}
	return "`" + strings.NewReplacer(`\`, `\\`, "`", "\\`").Replace(name) + "`"
}
