package driver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/bigquery/deparse"
	"github.com/bytebase/omni/bigquery/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// definition is what INFORMATION_SCHEMA.TABLES states of a table: its type, such
// as VIEW, and the statement that creates it.
type definition struct {
	tableType, ddl string
}

// definitions reads the definition of every table and view in the dataset, keyed
// by name. An account that may read tables and not routines may not read TABLES,
// and gets the views alone.
func (d *Driver) definitions(ctx context.Context) (map[string]definition, error) {
	rows, err := d.readText(ctx, 3, fmt.Sprintf(`
		SELECT
			table_name,
			table_type,
			ddl
		FROM %s.INFORMATION_SCHEMA.TABLES ORDER BY table_name;`, quoteIdentifier(d.databaseName)))
	if accessDenied(err) {
		rows, err = d.readText(ctx, 3, fmt.Sprintf(`
		SELECT
			table_name,
			'VIEW',
			CONCAT('CREATE VIEW v AS ', view_definition)
		FROM %s.INFORMATION_SCHEMA.VIEWS ORDER BY table_name;`, quoteIdentifier(d.databaseName)))
	}
	if err != nil {
		return nil, err
	}
	definitions := make(map[string]definition, len(rows))
	for _, row := range rows {
		definitions[row[0]] = definition{tableType: row[1], ddl: row[2]}
	}
	return definitions, nil
}

// addRoutinesAndIndexes adds the dataset's routines and search indexes to
// schema. An account that may read tables and not routines still syncs the
// tables. BigQuery lists the indexes of a dropped table for a while, and one is
// older than a new table of the same name.
func (d *Driver) addRoutinesAndIndexes(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
	dataset := quoteIdentifier(d.databaseName)
	rows, err := d.readText(ctx, 3, fmt.Sprintf(`
		SELECT routine_type AS kind, routine_name AS name, ddl FROM %s.INFORMATION_SCHEMA.ROUTINES
		UNION ALL
		SELECT 'INDEX', table_name, i.ddl FROM %s.INFORMATION_SCHEMA.SEARCH_INDEXES i
		JOIN %s.INFORMATION_SCHEMA.TABLES t USING (table_name)
		WHERE i.creation_time >= t.creation_time
		ORDER BY kind, name, ddl;`, dataset, dataset, dataset))
	if accessDenied(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, row := range rows {
		kind, name, ddl := row[0], row[1], trimEnd(row[2])
		switch kind {
		case "INDEX":
			i := slices.IndexFunc(schema.Tables, func(table *metadatapb.TableMetadata) bool { return table.Name == name })
			if index := searchIndex(ddl); i >= 0 && index != nil {
				schema.Tables[i].Indexes = append(schema.Tables[i].Indexes, index)
			}
		case "PROCEDURE":
			schema.Procedures = append(schema.Procedures, &metadatapb.ProcedureMetadata{Name: name, Definition: unqualified(ddl)})
		default:
			schema.Functions = append(schema.Functions, &metadatapb.FunctionMetadata{Name: name, Definition: unqualified(ddl)})
		}
	}
	return nil
}

// readText reads the rows of a statement whose columns are text, a NULL as "".
func (d *Driver) readText(ctx context.Context, columns int, statement string) ([][]string, error) {
	it, err := d.client.Read(ctx, d.databaseName, statement)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for {
		values, err := it.Next()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		if len(values) != columns {
			return nil, fmt.Errorf("INFORMATION_SCHEMA row holds %d values, want %d", len(values), columns)
		}
		row := make([]string, columns)
		for i, value := range values {
			text, ok := value.(string)
			if !ok && value != nil {
				return nil, fmt.Errorf("unexpected INFORMATION_SCHEMA value %T", value)
			}
			row[i] = text
		}
		rows = append(rows, row)
	}
}

// trimEnd cuts a statement after its last word: BigQuery adds a semicolon to a
// query that can end in one of its own, or in a comment.
func trimEnd(ddl string) string {
	tokens, errs := parser.Tokenize(ddl)
	if len(errs) > 0 {
		return strings.TrimRight(ddl, "; \n")
	}
	end := 0
	for _, token := range tokens {
		if word := ddl[token.Loc.Start:token.Loc.End]; word != ";" && word != "" {
			end = token.Loc.End
		}
	}
	return ddl[:end]
}

// parseDDL parses a statement BigQuery states, or returns nil for one omni does
// not read, which fails no sync.
func parseDDL(ddl string) ast.Node {
	file, err := parser.Parse(ddl)
	if err != nil || len(file.Stmts) != 1 {
		return nil
	}
	return file.Stmts[0]
}

// setTable stores the parts of a table's statement. A dump leaves out a snapshot,
// which is a copy of another table's rows at a time, and a table whose statement
// omni does not read.
func setTable(table *metadatapb.TableMetadata, def definition) {
	ddl := trimEnd(def.ddl)
	var options []*ast.OptionsEntry
	switch stmt := parseDDL(ddl).(type) {
	case *ast.CreateTableStmt:
		if stmt.External {
			table.Kind = "EXTERNAL TABLE"
		}
		table.Collation = stmt.DefaultCollate
		for _, key := range stmt.ClusterBy {
			table.SortingKeys = append(table.SortingKeys, textOf(ddl, key))
		}
		for _, def := range stmt.Columns {
			if i := slices.IndexFunc(table.Columns, func(column *metadatapb.ColumnMetadata) bool { return column.Name == def.Name }); i >= 0 {
				setColumn(table.Columns[i], ddl, def)
			}
		}
		for _, constraint := range stmt.Constraints {
			addConstraint(table, stmt.Name, constraint)
		}
		options = stmt.Options
	case *ast.CreateMaterializedViewStmt:
		table.Kind = "MATERIALIZED VIEW"
		for _, key := range stmt.ClusterBy {
			table.SortingKeys = append(table.SortingKeys, textOf(ddl, key))
		}
		options = stmt.Options
	default:
		table.SkipDump = true
		return
	}
	for _, clause := range clausesOf(ddl) {
		switch {
		case strings.HasPrefix(clause, "PARTITION"):
			table.PartitionBy = clause
		case strings.HasPrefix(clause, "WITH"):
			table.Clauses = append(table.Clauses, clause)
		case strings.HasPrefix(clause, "AS"):
			table.Query = queryOf(clause)
		default:
		}
	}
	if _, others := splitOptions(ddl, options); len(others) > 0 {
		table.Clauses = append(table.Clauses, deparse.Options(others))
	}
}

// setView stores the parts of a view's statement.
func setView(view *metadatapb.ViewMetadata, def definition) {
	ddl := trimEnd(def.ddl)
	if clauses := clausesOf(ddl); len(clauses) > 0 {
		view.Definition = queryOf(clauses[len(clauses)-1])
	}
	stmt, ok := parseDDL(ddl).(*ast.CreateViewStmt)
	if !ok {
		view.SkipDump = true
		return
	}
	view.ListsColumns = len(stmt.Columns) > 0
	for i, def := range stmt.Columns {
		if i < len(view.Columns) {
			view.Columns[i].Comment, view.Columns[i].Options = splitOptions(ddl, def.Options)
		}
	}
	if _, others := splitOptions(ddl, stmt.Options); len(others) > 0 {
		view.Clauses = append(view.Clauses, deparse.Options(others))
	}
}

func setColumn(column *metadatapb.ColumnMetadata, ddl string, def *ast.ColumnDef) {
	if def.Type == nil {
		return
	}
	column.DeclaredType = ddl[def.Type.Start:def.Type.End]
	if def.Generated != nil {
		column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: textOf(ddl, def.Generated)}
	}
	column.Comment, column.Options = splitOptions(ddl, def.Options)
}

// addConstraint adds a key, with the name INFORMATION_SCHEMA gives one that
// states none.
func addConstraint(table *metadatapb.TableMetadata, name *ast.PathExpr, constraint *ast.TableConstraint) {
	switch constraint.Kind {
	case ast.ConstraintPrimaryKey:
		index := &metadatapb.IndexMetadata{Name: "pk$", Primary: true, Unique: true, Visible: true, IsConstraint: true}
		for _, key := range constraint.KeyParts {
			index.Expressions = append(index.Expressions, key.Name)
		}
		table.Indexes = append(table.Indexes, index)
	case ast.ConstraintForeignKey:
		key := &metadatapb.ForeignKeyMetadata{
			Name:              constraint.Name,
			Columns:           constraint.Columns,
			ReferencedColumns: constraint.ForeignKey.Columns,
			NotEnforced:       true,
		}
		if key.Name == "" {
			unnamed := 1
			for _, other := range table.ForeignKeys {
				if strings.HasPrefix(other.Name, "fk$") {
					unnamed++
				}
			}
			key.Name = fmt.Sprintf("fk$%d", unnamed)
		}
		dataset, _ := splitPath(name)
		referenced, referencedTable := splitPath(constraint.ForeignKey.Table)
		key.ReferencedTable = referencedTable
		if referenced != dataset {
			project := dataset[:strings.LastIndex(dataset, ".")+1]
			key.ReferencedDatabase = strings.TrimPrefix(referenced, project)
		}
		table.ForeignKeys = append(table.ForeignKeys, key)
	default:
	}
}

// splitPath returns the dataset and the object of a path, which BigQuery writes
// in one pair of backquotes or one for each part.
func splitPath(path *ast.PathExpr) (dataset, name string) {
	whole := strings.Join(path.Parts, ".")
	i := strings.LastIndex(whole, ".")
	return whole[:max(i, 0)], whole[i+1:]
}

// searchIndex returns the index a CREATE SEARCH INDEX makes, or nil for one omni
// does not read.
func searchIndex(ddl string) *metadatapb.IndexMetadata {
	stmt, ok := parseDDL(ddl).(*ast.SearchVectorIndexStmt)
	if !ok {
		return nil
	}
	index := &metadatapb.IndexMetadata{Name: stmt.Name.Parts[0], Type: "SEARCH", Visible: true}
	for _, key := range stmt.Keys {
		expression := textOf(ddl, key)
		if key.Name != "" && len(key.Options) == 0 {
			expression = deparse.QuoteIdentifier(key.Name)
		}
		index.Expressions = append(index.Expressions, expression)
	}
	if stmt.AllColumns {
		all := "ALL COLUMNS"
		if len(index.Expressions) > 0 {
			all += " WITH COLUMN OPTIONS (" + strings.Join(index.Expressions, ", ") + ")"
		}
		index.Expressions = []string{all}
	}
	_, index.Options = splitOptions(ddl, stmt.Options)
	return index
}

// unqualified takes the project and the dataset off the name a CREATE FUNCTION or
// CREATE PROCEDURE makes.
func unqualified(ddl string) string {
	var name *ast.PathExpr
	switch stmt := parseDDL(ddl).(type) {
	case *ast.CreateFunctionStmt:
		name = stmt.Name
	case *ast.CreateProcedureStmt:
		name = stmt.Name
	default:
		return ddl
	}
	_, routine := splitPath(name)
	return ddl[:name.Start] + deparse.QuoteIdentifier(routine) + ddl[name.End:]
}

// clausesOf cuts out of a statement the clauses that follow its name and columns.
// The one that starts with AS is the last, and holds the query.
func clausesOf(ddl string) []string {
	tokens, _ := parser.Tokenize(ddl)
	var starts []int
	var previous string
	depth := 0
scan:
	for _, token := range tokens {
		word := ddl[token.Loc.Start:token.Loc.End]
		switch word {
		case "(":
			depth++
		case ")":
			depth--
		case "PARTITION", "CLUSTER", "DEFAULT", "WITH", "OPTIONS", "AS":
			if depth == 0 && previous != "WITH" && previous != "CONNECTION" {
				starts = append(starts, token.Loc.Start)
				if word == "AS" {
					break scan
				}
			}
		default:
		}
		previous = word
	}
	clauses := make([]string, len(starts))
	for i, start := range starts {
		end := len(ddl)
		if i+1 < len(starts) {
			end = starts[i+1]
		}
		clauses[i] = strings.TrimSpace(ddl[start:end])
	}
	return clauses
}

func queryOf(clause string) string { return strings.TrimSpace(strings.TrimPrefix(clause, "AS")) }

// splitOptions returns the description an OPTIONS list states, and the other
// options, each name=value.
func splitOptions(ddl string, entries []*ast.OptionsEntry) (description string, others []string) {
	for _, entry := range entries {
		value := textOf(ddl, entry.Value)
		if entry.Name == "description" {
			if text, err := strconv.Unquote(value); err == nil {
				description = text
				continue
			}
		}
		// BigQuery states this default of an external table, and refuses it.
		if entry.Name == "compression" && value == `"NONE"` {
			continue
		}
		others = append(others, entry.Name+"="+value)
	}
	return description, others
}

func textOf(ddl string, node ast.Node) string {
	loc := ast.NodeLoc(node)
	return ddl[loc.Start:loc.End]
}
