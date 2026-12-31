// Package deparse renders Databricks catalog metadata back into Databricks SQL
// DDL.
package deparse

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

const (
	// systemCatalog is the catalog Databricks owns, which nobody creates.
	systemCatalog = "system"
	// informationSchema is the schema Databricks keeps in every catalog.
	informationSchema = "information_schema"
	// defaultSchema is the schema a new catalog already has.
	defaultSchema = "default"
)

// object is one table, routine or view a definition writes.
type object struct {
	kind, schema, name string
	stmt               string
	// foreignKeys are a table's, which stmt leaves out.
	foreignKeys []string
	// reads are the objects it needs.
	reads []reference
}

// reference is an object a statement names. A routine can share its name with a
// table or view.
type reference struct {
	key     string
	routine bool
}

func (o *object) isRoutine() bool { return o.kind == "FUNCTION" || o.kind == "PROCEDURE" }

// key identifies an object among a catalog's: Databricks ignores the case of a
// name.
func key(schema, name string) string { return strings.ToLower(schema + "." + name) }

// HasStatements reports whether a definition writes the objects of a schema, so
// a sync reads what creates them.
func HasStatements(catalog, schema string) bool {
	return !strings.EqualFold(catalog, systemCatalog) && !strings.EqualFold(schema, informationSchema)
}

// DatabaseDefinition renders a synced catalog as the statements that create it:
// the catalog, its schemas, and then its tables, functions, procedures and
// views, each after the ones it needs: a view after what it reads, a table after
// the functions that mask its columns or filter its rows. The foreign keys
// follow the last table. An object the metadata does not state whole is an
// error, but for a routine, whose statement is the one a sync stores.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	catalog := metadata.GetName()
	var tables, routines, views []*object
	var b strings.Builder
	if !strings.EqualFold(catalog, systemCatalog) {
		fmt.Fprintf(&b, "CREATE CATALOG %s;\n", QuoteIdentifier(catalog))
	}
	schemas := slices.SortedStableFunc(slices.Values(metadata.GetSchemas()), func(a, b *metadatapb.SchemaMetadata) int {
		return cmp.Compare(a.GetName(), b.GetName())
	})
	for _, schema := range schemas {
		name := schema.GetName()
		if schema.GetSkipDump() || !HasStatements(catalog, name) {
			continue
		}
		if !strings.EqualFold(name, defaultSchema) {
			fmt.Fprintf(&b, "CREATE SCHEMA %s;\n", QualifiedName(catalog, name))
		}
		addTable := func(kind, table string, r relation) error {
			full := QualifiedName(catalog, name, table)
			stmt, foreignKeys, err := tableStatement(full, r)
			if kind == "EXTERNAL TABLE" && r.location == "" {
				// Without one the statement makes a managed table.
				err = errNotStated
			}
			if err != nil {
				return fmt.Errorf("%s %s: %w", strings.ToLower(kind), full, err)
			}
			tables = append(tables, &object{kind: kind, schema: name, name: table, stmt: stmt, foreignKeys: foreignKeys})
			return nil
		}
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				continue
			}
			if err := addTable("MANAGED TABLE", table.GetName(), relation{
				create: "CREATE TABLE", columns: sortedColumns(table.GetColumns()), comment: table.GetComment(), stated: table.GetDatabricks(),
				layout: table.GetLayout(), catalog: catalog, sortingKeys: table.GetSortingKeys(), indexes: table.GetIndexes(), foreignKeys: table.GetForeignKeys(),
			}); err != nil {
				return "", err
			}
		}
		for _, table := range schema.GetExternalTables() {
			if table.GetSkipDump() {
				continue
			}
			if err := addTable("EXTERNAL TABLE", table.GetName(), relation{
				create: "CREATE TABLE", columns: sortedColumns(table.GetColumns()), comment: table.GetComment(), stated: table.GetDatabricks(),
				layout: table.GetLayout(), catalog: catalog, sortingKeys: table.GetSortingKeys(), indexes: table.GetIndexes(), foreignKeys: table.GetForeignKeys(),
				location: table.GetLocation(),
			}); err != nil {
				return "", err
			}
		}
		for _, function := range schema.GetFunctions() {
			if !function.GetSkipDump() {
				routines = append(routines, &object{kind: "FUNCTION", schema: name, name: function.GetName(), stmt: function.GetDefinition()})
			}
		}
		for _, procedure := range schema.GetProcedures() {
			if !procedure.GetSkipDump() {
				routines = append(routines, &object{kind: "PROCEDURE", schema: name, name: procedure.GetName(), stmt: procedure.GetDefinition()})
			}
		}
		for _, view := range schema.GetViews() {
			if view.GetSkipDump() {
				continue
			}
			full := QualifiedName(catalog, name, view.GetName())
			stmt, err := viewStatement(full, relation{
				create: "CREATE VIEW", columns: sortedColumns(view.GetColumns()), comment: view.GetComment(), stated: view.GetDatabricks(), layout: view.GetLayout(), query: view.GetDefinition(),
			})
			if err != nil {
				return "", fmt.Errorf("view %s: %w", full, err)
			}
			views = append(views, &object{kind: "VIEW", schema: name, name: view.GetName(), stmt: stmt, reads: viewReads(view.GetDependencyColumns())})
		}
		for _, view := range schema.GetMaterializedViews() {
			if view.GetSkipDump() {
				continue
			}
			create := "CREATE MATERIALIZED VIEW"
			if view.GetDatabricks().GetStreamingTable() {
				create = "CREATE STREAMING TABLE"
			}
			full := QualifiedName(catalog, name, view.GetName())
			stmt, err := materializedViewStatement(full, relation{
				create: create, columns: sortedColumns(view.GetColumns()), comment: view.GetComment(), stated: view.GetDatabricks(),
				layout: view.GetLayout(), catalog: catalog, sortingKeys: view.GetSortingKeys(), indexes: view.GetIndexes(), foreignKeys: view.GetForeignKeys(),
				refresh: view.GetRefresh(), query: view.GetDefinition(),
			})
			if err != nil {
				return "", fmt.Errorf("materialized view %s: %w", full, err)
			}
			views = append(views, &object{kind: "MATERIALIZED VIEW", schema: name, name: view.GetName(), stmt: stmt, reads: viewReads(view.GetDependencyColumns())})
		}
	}

	objects := slices.Concat(sortObjects(tables), sortObjects(routines), sortObjects(views))
	if len(routines) > 0 {
		for _, o := range objects {
			o.reads = append(o.reads, namesIn(catalog, o)...)
		}
	}
	var foreignKeys strings.Builder
	tablesLeft := len(tables)
	for _, o := range orderObjects(objects) {
		name := QualifiedName(catalog, o.schema, o.name)
		if o.stmt == "" {
			// A sync lists routines whose body the account may not read, and
			// ones in a language it cannot write.
			fmt.Fprintf(&b, "-- %s %s is left out: its statement is not in the metadata\n", o.kind, name)
			continue
		}
		fmt.Fprintf(&b, "--\n-- %s structure for %s\n--\n%s;\n", o.kind, name, o.stmt)
		if !strings.HasSuffix(o.kind, "TABLE") {
			continue
		}
		if len(o.foreignKeys) > 0 {
			fmt.Fprintf(&foreignKeys, "--\n-- FOREIGN KEYS of %s\n--\n", name)
			for _, foreignKey := range o.foreignKeys {
				fmt.Fprintf(&foreignKeys, "ALTER TABLE %s ADD %s;\n", name, foreignKey)
			}
		}
		if tablesLeft--; tablesLeft == 0 {
			b.WriteString(foreignKeys.String())
		}
	}
	return b.String(), nil
}

func viewReads(columns []*metadatapb.DependencyColumn) []reference {
	reads := make([]reference, len(columns))
	for i, column := range columns {
		reads[i] = reference{key: key(column.GetSchema(), column.GetTable())}
	}
	return reads
}

// namesIn returns the names in an object's statement that are whole and in the
// catalog, as a statement here writes every object it needs, but for the
// object's own. One that is a column's, and not an object's, only moves an
// object.
func namesIn(catalog string, o *object) []reference {
	stmt := o.stmt
	tokens, err := parser.Tokenize(stmt)
	if err != nil {
		return nil
	}
	text := func(i int) string {
		name := stmt[tokens[i].Start:tokens[i].End]
		if tokens[i].Kind == parser.TokBackquoted {
			name = strings.ReplaceAll(name[1:len(name)-1], "``", "`")
		}
		return name
	}
	follows := func(i int, words ...string) bool {
		return i > 0 && slices.ContainsFunc(words, func(word string) bool { return strings.EqualFold(text(i-1), word) })
	}
	var names []reference
	own := key(o.schema, o.name)
	for i := 0; i+4 < len(tokens); i++ {
		if tokens[i+1].Kind != parser.TokDot || tokens[i+3].Kind != parser.TokDot || !strings.EqualFold(text(i), catalog) {
			continue
		}
		name := key(text(i+2), text(i+4))
		if name == own {
			// The first is the name the statement creates.
			own = ""
			continue
		}
		// A list after the name of a table is of the columns to insert.
		called := i+5 < len(tokens) && tokens[i+5].Kind == parser.TokLParen && !follows(i, "INTO", "TABLE")
		names = append(names, reference{key: name, routine: called || follows(i, "MASK", "FILTER")})
	}
	return names
}

// orderObjects moves each object after the ones it needs, and otherwise keeps
// the order. A cycle, which the server refuses to create, loses no object.
func orderObjects(objects []*object) []*object {
	named := make(map[reference][]*object, len(objects))
	for _, o := range objects {
		name := reference{key: key(o.schema, o.name), routine: o.isRoutine()}
		named[name] = append(named[name], o)
	}
	ordered := make([]*object, 0, len(objects))
	seen := make(map[*object]bool, len(objects))
	var write func(*object)
	write = func(o *object) {
		if seen[o] {
			return
		}
		seen[o] = true
		for _, read := range o.reads {
			for _, needed := range named[read] {
				write(needed)
			}
		}
		ordered = append(ordered, o)
	}
	for _, o := range objects {
		write(o)
	}
	return ordered
}

func sortObjects(objects []*object) []*object {
	return slices.SortedStableFunc(slices.Values(objects), func(a, b *object) int {
		return cmp.Or(cmp.Compare(a.schema, b.schema), cmp.Compare(a.name, b.name))
	})
}

// QualifiedName quotes the parts of a name and joins them with dots.
func QualifiedName(parts ...string) string {
	quoted := make([]string, len(parts))
	for i, part := range parts {
		quoted[i] = QuoteIdentifier(part)
	}
	return strings.Join(quoted, ".")
}

// QuoteIdentifier quotes one identifier. Databricks escapes a backtick inside
// one by doubling it.
func QuoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
