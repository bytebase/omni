package driver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/snowflakedb/gosnowflake/v2"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/deparse"
)

// setDefinitions stores on each object of db the statement GET_DDL states for
// it, which is what a dump writes. An object of a kind db has no list for goes
// into its schema's other objects, so a statement is never left out.
//
// One GET_DDL of the database states most kinds in one round trip, and a kind
// this does not know is among them, where a read of each object would lose it.
// An object it leaves out is read alone: some kinds only have a statement of
// their own, and a secure view of another role has none, which its definition
// then says.
func (d *Driver) setDefinitions(ctx context.Context, db *metadatapb.DatabaseSchemaMetadata, columns map[tableKey][]*metadatapb.ColumnMetadata) error {
	statements, err := d.getStatements(ctx, db.GetName(), "DATABASE", db.GetName())
	if err != nil {
		return err
	}
	stated := map[[3]string]bool{}
	for _, s := range statements {
		stated[[3]string{classOf(s.Kind), s.Schema, s.Name}] = true
	}
	// read adds the statement of an object the database's script leaves out.
	// ddl is GET_DDL's name of its kind.
	read := func(kind, ddl, schema, name string) error {
		if stated[[3]string{classOf(kind), schema, name}] {
			return nil
		}
		own, err := d.getStatements(ctx, db.GetName(), ddl, db.GetName(), schema, name)
		if refused(err, notVisible...) {
			own, err = []deparse.Statement{{Kind: kind, Schema: schema, Name: name, Text: fmt.Sprintf(
				"-- %s %s.%s is not here: Snowflake does not state its definition to the role that read it",
				strings.ToLower(kind), quoteIdent(schema), quoteIdent(name))}}, nil
		}
		statements = append(statements, own...)
		return err
	}
	for _, schema := range db.GetSchemas() {
		for _, o := range schema.GetTables() {
			if err := read("TABLE", "TABLE", schema.GetName(), o.GetName()); err != nil {
				return err
			}
		}
		for _, o := range schema.GetViews() {
			if err := read("VIEW", "VIEW", schema.GetName(), o.GetName()); err != nil {
				return err
			}
		}
		for _, o := range schema.GetStreams() {
			if err := read("STREAM", "STREAM", schema.GetName(), o.GetName()); err != nil {
				return err
			}
		}
		for _, o := range schema.GetTasks() {
			if err := read("TASK", "TASK", schema.GetName(), o.GetName()); err != nil {
				return err
			}
		}
	}
	// SHOW MATERIALIZED VIEWS fails in an edition that has none.
	tablesOf := func(tableType string) string {
		return fmt.Sprintf(`SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM %s.TABLES WHERE TABLE_TYPE = %s ORDER BY TABLE_SCHEMA, TABLE_NAME`,
			informationSchema(db.GetName()), sqlLiteral(tableType))
	}
	for _, kind := range []struct{ name, ddl, list string }{
		{"EXTERNAL TABLE", "TABLE", tablesOf("EXTERNAL TABLE")},
		{"MATERIALIZED VIEW", "VIEW", tablesOf("MATERIALIZED VIEW")},
		{"TYPE", "TYPE", "SHOW TYPES IN DATABASE " + quoteIdent(db.GetName())},
		{"SEMANTIC VIEW", "SEMANTIC_VIEW", "SHOW SEMANTIC VIEWS IN DATABASE " + quoteIdent(db.GetName())},
		{"CORTEX SEARCH SERVICE", "CORTEX_SEARCH_SERVICE", "SHOW CORTEX SEARCH SERVICES IN DATABASE " + quoteIdent(db.GetName())},
		{"AGENT", "CORTEX_AGENT", "SHOW AGENTS IN DATABASE " + quoteIdent(db.GetName())},
	} {
		objects, err := d.listObjects(ctx, kind.list)
		if err != nil {
			return err
		}
		for _, o := range objects {
			if err := read(kind.name, kind.ddl, o.schema, o.table); err != nil {
				return err
			}
		}
	}
	assignStatements(db, statements, columns)
	return nil
}

// classOf returns the last word of a statement's kind: a TRANSIENT TABLE is
// listed as a table, and a SECURE VIEW as a view.
func classOf(kind string) string {
	return kind[strings.LastIndexByte(kind, ' ')+1:]
}

// getStatements returns the statements GET_DDL states for the object name names.
func (d *Driver) getStatements(ctx context.Context, database, kind string, name ...string) ([]deparse.Statement, error) {
	quoted := make([]string, 0, len(name))
	for _, part := range name {
		quoted = append(quoted, quoteIdent(part))
	}
	query := fmt.Sprintf("SELECT GET_DDL('%s', %s, TRUE)", kind, sqlLiteral(strings.Join(quoted, ".")))
	var script string
	if err := d.db.QueryRowContext(ctx, query).Scan(&script); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return deparse.Split(database, script), nil
}

// notVisible are the SQL states of a statement about an object that is not
// there or that the role may not read, which Snowflake does not tell apart.
var notVisible = []string{"02000", "42S02", "42501"}

// refused reports whether err is the account's, with one of states.
func refused(err error, states ...string) bool {
	var answer *gosnowflake.SnowflakeError
	return errors.As(err, &answer) && slices.Contains(states, answer.SQLState)
}

// featureNotSupported is the SQL state of a statement about a kind of object the
// account's edition does not have.
const featureNotSupported = "0A000"

// listObjects returns the objects query lists by schema_name and name.
func (d *Driver) listObjects(ctx context.Context, query string) ([]tableKey, error) {
	rows, err := d.db.QueryContext(ctx, query)
	if refused(err, featureNotSupported) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	schemaIndex, nameIndex := columnIndex(columns, "schema_name"), columnIndex(columns, "name")
	if schemaIndex < 0 || nameIndex < 0 {
		return nil, fmt.Errorf("query %q states no schema_name or no name", query)
	}
	var objects []tableKey
	for rows.Next() {
		var o tableKey
		var unused any
		cols := make([]any, len(columns))
		for i := range cols {
			cols[i] = &unused
		}
		cols[schemaIndex], cols[nameIndex] = &o.schema, &o.table
		if err := rows.Scan(cols...); err != nil {
			return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
		}
		objects = append(objects, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return objects, nil
}

// assignStatements stores statements on the objects of db they create.
func assignStatements(db *metadatapb.DatabaseSchemaMetadata, statements []deparse.Statement, columns map[tableKey][]*metadatapb.ColumnMetadata) {
	schemas := make(map[string]*metadatapb.SchemaMetadata, len(db.GetSchemas()))
	// definitions are the fields the statements of the objects the sync listed
	// go into.
	definitions := map[[3]string]*string{}
	for _, schema := range db.GetSchemas() {
		schemas[schema.GetName()] = schema
		for _, o := range schema.GetTables() {
			definitions[[3]string{"TABLE", schema.GetName(), o.GetName()}] = &o.CreateOptions
		}
		for _, o := range schema.GetViews() {
			definitions[[3]string{"VIEW", schema.GetName(), o.GetName()}] = &o.Definition
		}
		for _, o := range schema.GetStreams() {
			definitions[[3]string{"STREAM", schema.GetName(), o.GetName()}] = &o.Definition
		}
		for _, o := range schema.GetTasks() {
			definitions[[3]string{"TASK", schema.GetName(), o.GetName()}] = &o.Definition
		}
	}
	for _, s := range statements {
		other := &metadatapb.ObjectMetadata{Type: s.Kind, Name: s.Name, Definition: s.Text}
		if s.Kind == "DATABASE" || s.Kind == "TRANSIENT DATABASE" {
			// The database is the caller's to create.
			continue
		}
		if s.Schema == "" {
			db.OtherObjects = append(db.OtherObjects, other)
			continue
		}
		schema := schemas[s.Schema]
		if schema == nil {
			// A schema created since the sync listed them is the next sync's.
			continue
		}
		class := classOf(s.Kind)
		if definition := definitions[[3]string{class, s.Schema, s.Name}]; definition != nil && *definition == "" {
			*definition = s.Text
			continue
		}
		switch {
		case s.Kind == "SCHEMA", s.Kind == "TRANSIENT SCHEMA":
			schema.Definition = s.Text
		case s.Kind == "EXTERNAL TABLE":
			schema.ExternalTables = append(schema.ExternalTables, &metadatapb.ExternalTableMetadata{Name: s.Name, Columns: columns[tableKey{schema: s.Schema, table: s.Name}], CreateOptions: s.Text})
		case strings.HasSuffix(s.Kind, "MATERIALIZED VIEW"):
			schema.MaterializedViews = append(schema.MaterializedViews, &metadatapb.MaterializedViewMetadata{Name: s.Name, Columns: columns[tableKey{schema: s.Schema, table: s.Name}], Definition: s.Text})
		case class == "SEQUENCE":
			schema.Sequences = append(schema.Sequences, &metadatapb.SequenceMetadata{Name: s.Name, Definition: s.Text})
		case class == "FUNCTION":
			schema.Functions = append(schema.Functions, &metadatapb.FunctionMetadata{Name: s.Name, Signature: s.Name + s.Arguments, Definition: s.Text})
		case class == "PROCEDURE":
			schema.Procedures = append(schema.Procedures, &metadatapb.ProcedureMetadata{Name: s.Name, Signature: s.Name + s.Arguments, Definition: s.Text})
		default:
			schema.OtherObjects = append(schema.OtherObjects, other)
		}
	}
	for _, schema := range db.GetSchemas() {
		sortByName(schema.ExternalTables)
		sortByName(schema.MaterializedViews)
		sortByName(schema.Sequences)
		slices.SortStableFunc(schema.Functions, func(a, b *metadatapb.FunctionMetadata) int { return strings.Compare(a.Signature, b.Signature) })
		slices.SortStableFunc(schema.Procedures, func(a, b *metadatapb.ProcedureMetadata) int { return strings.Compare(a.Signature, b.Signature) })
	}
}

func sortByName[T interface{ GetName() string }](objects []T) {
	slices.SortStableFunc(objects, func(a, b T) int { return strings.Compare(a.GetName(), b.GetName()) })
}
