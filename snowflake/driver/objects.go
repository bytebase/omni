package driver

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/snowflakedb/gosnowflake/v2"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/deparse"
	"github.com/bytebase/omni/snowflake/parser"
)

// row is a row of an answer by the lower-case names of its columns. A NULL reads
// as an empty string.
type row map[string]string

// key names the object a SHOW lists.
func (r row) key() tableKey { return tableKey{schema: r["schema_name"], table: r["name"]} }

// rows runs a query and returns its answer. A statement about a feature the
// account's edition does not have answers no row.
func (d *Driver) rows(ctx context.Context, query string) ([]row, error) {
	var answer []row
	err := d.eachRows(ctx, query, func(rows []row, _ bool) error {
		answer = append(answer, rows...)
		return nil
	})
	return answer, err
}

// eachRows is rows for a long answer: it calls read with showLimit rows at a
// time, and with whether more follow.
func (d *Driver) eachRows(ctx context.Context, query string, read func(rows []row, more bool) error) error {
	answer, err := d.db.QueryContext(ctx, query)
	if refused(err, featureNotSupported) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer answer.Close()
	columns, err := answer.Columns()
	if err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	for i, column := range columns {
		columns[i] = strings.ToLower(column)
	}
	values, targets := make([]sql.NullString, len(columns)), make([]any, len(columns))
	for i := range values {
		targets[i] = &values[i]
	}
	var rows []row
	for answer.Next() {
		if len(rows) == showLimit {
			if err := read(rows, true); err != nil {
				return err
			}
			rows = nil
		}
		if err := answer.Scan(targets...); err != nil {
			return fmt.Errorf("failed to execute query %q: %w", query, err)
		}
		r := make(row, len(columns))
		for i, column := range columns {
			r[column] = values[i].String
		}
		rows = append(rows, r)
	}
	if err := answer.Err(); err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return read(rows, false)
}

// notVisible are the SQL states of a statement about an object that is not
// there or that the role may not read, which Snowflake does not tell apart.
var notVisible = []string{"02000", "42S02", "42501"}

// featureNotSupported is the SQL state of a statement about a kind of object the
// account's edition does not have.
const featureNotSupported = "0A000"

// refused reports whether err is the account's, with one of states.
func refused(err error, states ...string) bool {
	var answer *gosnowflake.SnowflakeError
	return errors.As(err, &answer) && slices.Contains(states, answer.SQLState)
}

// showLimit is the most rows a SHOW answers. The account holds some kinds to it,
// such as keys, and answers every table.
//
// https://docs.snowflake.com/en/sql-reference/sql/show-tables#usage-notes
const showLimit = 10000

// show returns what SHOW kind lists in the database.
func (s *databaseSync) show(ctx context.Context, kind string) ([]row, error) {
	var answer []row
	err := s.showEach(ctx, kind, func(rows []row) { answer = append(answer, rows...) })
	return answer, err
}

// showEach is show for a kind a database can have very many of: it calls read
// with a part of the answer at a time. It reads schema by schema when the
// database has more than one SHOW answers, in no order.
func (s *databaseSync) showEach(ctx context.Context, kind string, read func([]row)) error {
	first, limited := true, false
	err := s.eachRows(ctx, "SHOW "+kind+" IN DATABASE "+quoteIdent(s.databaseName), func(rows []row, more bool) error {
		if limited = first && !more && len(rows) == showLimit; !limited {
			read(rows)
		}
		first = false
		return nil
	})
	if err != nil || !limited {
		return err
	}
	var reading sync.Mutex
	return inParallel(ctx, s.db.Schemas, func(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
		return s.showSchema(ctx, kind, schema.Name, func(rows []row) {
			reading.Lock()
			defer reading.Unlock()
			read(rows)
		})
	})
}

// showSchema is showEach for one schema, page by page when it has more than one
// SHOW answers. A page starts after the name it is given, or at it, or, for a kind
// that Snowflake does not page, such as a function or a stage, at the first name
// again: then what the schema has beyond the limit is missing. The name is that of
// the table for an index, and a page can end within the indexes of a table, so the
// next one starts after the name before the last.
func (s *databaseSync) showSchema(ctx context.Context, kind, schema string, read func([]row)) error {
	query := "SHOW " + kind + " IN SCHEMA " + s.qualified(schema)
	rows, err := s.rows(ctx, query)
	seen := map[[3]string]bool{}
	for err == nil {
		full, from := len(rows) == showLimit, ""
		if full {
			from = nameBeforeLast(rows)
		}
		rows = slices.DeleteFunc(rows, func(r row) bool {
			key := [3]string{r["table"], r["name"], r["arguments"]}
			old := seen[key]
			seen[key] = true
			return old
		})
		if full && len(rows) == 0 {
			slog.WarnContext(ctx, "a schema has more objects than Snowflake lists", slog.String("schema", s.qualified(schema)), slog.String("kind", kind))
		}
		read(rows)
		if !full || len(rows) == 0 {
			return nil
		}
		rows, err = s.rows(ctx, fmt.Sprintf("%s LIMIT %d FROM %s", query, showLimit, sqlLiteral(from)))
	}
	return err
}

// nameBeforeLast returns the name before the last of those a SHOW pages by: the
// table of an index, and any other object's own. It is the last if there is no
// other.
func nameBeforeLast(rows []row) string {
	name := func(r row) string { return cmp.Or(r["table"], r["name"]) }
	i := len(rows) - 1
	for i > 0 && name(rows[i]) == name(rows[len(rows)-1]) {
		i--
	}
	return name(rows[i])
}

// showKeys returns what SHOW kind lists in the database, the keys of a type.
// prefix is that of the columns that name the table. Snowflake lists 10,000
// columns of keys at most and has no page after them, so the schemas, and then the
// tables, whose keys are missing are asked for theirs. SHOW takes the same time for
// a table without a key, so a large database is only asked for those with one.
func (s *databaseSync) showKeys(ctx context.Context, kind, constraintType, prefix string) ([]row, error) {
	listed := map[tableKey][]row{}
	var listing sync.Mutex
	// list reports whether in has no more keys.
	list := func(ctx context.Context, in string) (bool, error) {
		rows, err := s.rows(ctx, "SHOW "+kind+" IN "+in)
		if err != nil {
			return false, err
		}
		named := func(r row) tableKey {
			return tableKey{schema: r[prefix+"schema_name"], table: r[prefix+"table_name"]}
		}
		whole := len(rows) < showLimit
		if !whole {
			// The answer can end within a table.
			last := named(rows[len(rows)-1])
			rows = slices.DeleteFunc(rows, func(r row) bool { return named(r) == last })
		}
		tables := map[tableKey][]row{}
		for _, r := range rows {
			tables[named(r)] = append(tables[named(r)], r)
		}
		listing.Lock()
		defer listing.Unlock()
		maps.Copy(listed, tables)
		return whole, nil
	}
	answer := func() []row { return slices.Concat(slices.Collect(maps.Values(listed))...) }

	if len(s.tables) < showLimit {
		whole, err := list(ctx, "DATABASE "+quoteIdent(s.databaseName))
		if err != nil || whole {
			return answer(), err
		}
	}
	rows, err := s.rows(ctx, fmt.Sprintf(`SELECT DISTINCT TABLE_SCHEMA, TABLE_NAME FROM %s.TABLE_CONSTRAINTS WHERE CONSTRAINT_TYPE = %s ORDER BY TABLE_SCHEMA, TABLE_NAME`,
		informationSchema(s.databaseName), sqlLiteral(constraintType)))
	if err != nil {
		return nil, err
	}
	missing := func(r row) bool {
		return listed[tableKey{schema: r["table_schema"], table: r["table_name"]}] == nil
	}
	rows = slices.DeleteFunc(rows, func(r row) bool { return !missing(r) })
	var schemas []string
	for tables := range chunkBy(rows, func(a, b row) bool { return a["table_schema"] == b["table_schema"] }) {
		// The keys of a schema take the time of those of a few of its tables.
		if len(tables) > 10 {
			schemas = append(schemas, tables[0]["table_schema"])
		}
	}
	if err := inParallelOf(ctx, maxParallel, schemas, func(ctx context.Context, schema string) error {
		_, err := list(ctx, "SCHEMA "+s.qualified(schema))
		return err
	}); err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(r row) bool { return !missing(r) })
	err = inParallel(ctx, atMost(ctx, strings.ToLower(kind), rows), func(ctx context.Context, r row) error {
		_, err := list(ctx, "TABLE "+s.qualified(r["table_schema"], r["table_name"]))
		if refused(err, notVisible...) {
			return nil
		}
		return err
	})
	return answer(), err
}

// maxAsked is the most objects a sync asks about one at a time for one fact.
// Snowflake answers for a few in a second, and Bytebase stops a sync that takes
// 15 minutes.
const maxAsked = 10000

// atMost returns the objects a sync asks for a fact one at a time, and logs that
// the others lack it.
func atMost[T any](ctx context.Context, fact string, objects []T) []T {
	if len(objects) <= maxAsked {
		return objects
	}
	slog.WarnContext(ctx, "the database has too many objects to read a fact of each", slog.String("fact", fact), slog.Int("missing", len(objects)-maxAsked))
	return objects[:maxAsked]
}

// maxParallel is the most requests a sync has open at once.
const maxParallel = 8

// inParallel calls do for each item, in order for a few of them and up to
// maxParallel at a time for more. It returns the first error.
func inParallel[T any](ctx context.Context, items []T, do func(context.Context, T) error) error {
	return inParallelOf(ctx, min(len(items)/20+1, maxParallel), items, do)
}

// inParallelOf is inParallel for a number of requests at a time.
func inParallelOf[T any](ctx context.Context, workers int, items []T, do func(context.Context, T) error) error {
	if workers == 1 {
		for _, item := range items {
			if err := do(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	next := make(chan T)
	var working sync.WaitGroup
	for range workers {
		working.Go(func() {
			for item := range next {
				if ctx.Err() == nil {
					if err := do(ctx, item); err != nil {
						cancel(err)
					}
				}
			}
		})
	}
	for _, item := range items {
		next <- item
	}
	close(next)
	working.Wait()
	return context.Cause(ctx)
}

// qualified is a name of the database as a query writes it.
func (s *databaseSync) qualified(name ...string) string {
	quoted := quoteIdent(s.databaseName)
	for _, part := range name {
		quoted += "." + quoteIdent(part)
	}
	return quoted
}

// readSchemas reads the database's schemas, without the system ones, and the
// parameters set on each.
func (s *databaseSync) readSchemas(ctx context.Context) error {
	rows, err := s.rows(ctx, fmt.Sprintf(`SELECT SCHEMA_NAME, IS_TRANSIENT, IS_MANAGED_ACCESS, RETENTION_TIME, COMMENT FROM %s.SCHEMATA WHERE %s ORDER BY SCHEMA_NAME`,
		informationSchema(s.databaseName), excludedSchemaPredicate("SCHEMA_NAME")))
	if err != nil {
		return err
	}
	for _, r := range rows {
		schema := &metadatapb.SchemaMetadata{Name: r["schema_name"], Comment: r["comment"]}
		if r["is_transient"] == "YES" {
			schema.Kind = "TRANSIENT SCHEMA"
		}
		if r["is_managed_access"] == "YES" {
			schema.Clauses = []string{"WITH MANAGED ACCESS"}
		}
		s.db.Schemas = append(s.db.Schemas, schema)
		s.schemas[schema.Name] = schema
		s.retention[schema.Name] = r["retention_time"]
	}
	return inParallel(ctx, atMost(ctx, "schema parameters", s.db.Schemas), func(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
		parameters, err := s.rows(ctx, "SHOW PARAMETERS IN SCHEMA "+s.qualified(schema.Name))
		if err != nil && !refused(err, notVisible...) {
			return err
		}
		for _, p := range parameters {
			if p["level"] == "SCHEMA" {
				schema.Clauses = append(schema.Clauses, p["key"]+"="+propertyValue(p["type"], sqlLiteral(p["value"])))
			}
		}
		return nil
	})
}

// propertyValue is the value of a parameter or a property as a statement writes
// it: quoted unless its type is a number's or a boolean's.
func propertyValue(dataType, quoted string) string {
	switch strings.ToUpper(dataType) {
	case "BOOLEAN", "NUMBER", "INTEGER", "LONG":
		return strings.ToUpper(strings.Trim(quoted, "'"))
	}
	return quoted
}

// readTableOptions reads the options of the tables a dump writes from their
// parts, and the column types INFORMATION_SCHEMA does not state whole.
func (s *databaseSync) readTableOptions(ctx context.Context) error {
	if err := s.showEach(ctx, "TABLES", s.setTableOptions); err != nil {
		return err
	}
	return s.readColumnTypes(ctx)
}

// clusterKeys splits the clustering key that SHOW states, such as LINEAR(A,
// SUBSTR(B, 1, 2)).
func clusterKeys(shown string) []string {
	if shown == "" {
		return nil
	}
	list := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(shown, "LINEAR"), "("), ")")
	var keys []string
	start, depth := 0, 0
	tokens, _ := parser.Tokenize(list)
	for _, token := range tokens {
		switch list[token.Loc.Start:token.Loc.End] {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case ",":
			if depth == 0 {
				keys = append(keys, strings.TrimSpace(list[start:token.Loc.Start]))
				start = token.Loc.End
			}
		}
	}
	return append(keys, strings.TrimSpace(list[start:]))
}

// setTableOptions sets the options that rows of SHOW TABLES state.
func (s *databaseSync) setTableOptions(rows []row) {
	for _, r := range rows {
		table := s.tables[r.key()]
		if table == nil || table.Kind == "HYBRID TABLE" {
			continue
		}
		option := func(set bool, option string) {
			if set {
				table.Clauses = append(table.Clauses, option)
			}
		}
		if r["is_cluster_by_auto"] == "Y" {
			option(true, "CLUSTER BY AUTO")
		} else {
			table.SortingKeys = clusterKeys(r["cluster_by"])
		}
		option(r["retention_time"] != "" && r["retention_time"] != s.retention[r["schema_name"]], "DATA_RETENTION_TIME_IN_DAYS="+r["retention_time"])
		// No statement chooses this for a stated table: it is always on for a dynamic
		// and an Iceberg one (001435 refuses FALSE), and an interactive one refuses the
		// option (001420).
		option(r["change_tracking"] == "ON" && s.stated[r.key()] == nil, "CHANGE_TRACKING=TRUE")
		option(r["enable_schema_evolution"] == "Y", "ENABLE_SCHEMA_EVOLUTION=TRUE")
		option(r["row_timestamp"] == "ON", "ROW_TIMESTAMP=TRUE")
		option(r["error_logging"] == "ON", "ERROR_LOGGING=TRUE")
	}
}

// readColumnTypes reads the types INFORMATION_SCHEMA does not state whole.
func (s *databaseSync) readColumnTypes(ctx context.Context) error {
	var unspelled []tableKey
	for _, schema := range s.db.Schemas {
		var tables []tableKey
		for _, table := range schema.Tables {
			if key := (tableKey{schema: schema.Name, table: table.Name}); s.unspelled[key] {
				tables = append(tables, key)
			}
		}
		// SHOW takes the time of one table for about ten in a whole schema.
		if len(tables)*10 > len(schema.Tables)+len(schema.Views) {
			var err error
			if tables, err = s.readSchemaTypes(ctx, tables); err != nil {
				return err
			}
		}
		unspelled = append(unspelled, tables...)
	}
	var setting sync.Mutex
	return inParallel(ctx, atMost(ctx, "column types", unspelled), func(ctx context.Context, key tableKey) error {
		columns, err := s.rows(ctx, "SHOW COLUMNS IN TABLE "+s.qualified(key.schema, key.table))
		if err != nil && !refused(err, notVisible...) {
			return err
		}
		setting.Lock()
		defer setting.Unlock()
		return s.setColumnTypes(key, columns)
	})
}

// readSchemaTypes sets the column types of tables, some of one schema, from what
// SHOW states of the whole schema. It returns those left: SHOW states the columns
// of 10,000 tables at most.
func (s *databaseSync) readSchemaTypes(ctx context.Context, tables []tableKey) ([]tableKey, error) {
	shown := map[tableKey][]row{}
	if err := s.eachRows(ctx, "SHOW COLUMNS IN SCHEMA "+s.qualified(tables[0].schema), func(rows []row, _ bool) error {
		for _, r := range rows {
			key := tableKey{schema: r["schema_name"], table: r["table_name"]}
			if s.unspelled[key] {
				shown[key] = append(shown[key], row{"column_name": r["column_name"], "data_type": r["data_type"]})
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	var left []tableKey
	for _, key := range tables {
		if len(shown[key]) < len(s.tables[key].Columns) {
			left = append(left, key)
		} else if err := s.setColumnTypes(key, shown[key]); err != nil {
			return nil, err
		}
	}
	return left, nil
}

// setColumnTypes sets the types that columns, what SHOW COLUMNS states of a
// table, spell whole.
func (s *databaseSync) setColumnTypes(key tableKey, columns []row) error {
	for i, column := range s.tables[key].Columns {
		if !modified(column.Type) || i >= len(columns) || columns[i]["column_name"] != column.Name {
			continue
		}
		var shown shownType
		if err := json.Unmarshal([]byte(columns[i]["data_type"]), &shown); err != nil {
			return fmt.Errorf("type of column %s.%s.%s: %w", key.schema, key.table, column.Name, err)
		}
		column.Type = shown.String()
		if stated := s.stated[key]; stated != nil {
			stated.shown[column.Name] = &shown
		}
	}
	return nil
}

// shownType is a type as SHOW COLUMNS states it.
type shownType struct {
	Type      string     `json:"type"`
	UserType  string     `json:"udtName"`
	Nullable  bool       `json:"nullable"`
	Length    *int       `json:"length"`
	Precision *int       `json:"precision"`
	Scale     *int       `json:"scale"`
	Dimension int        `json:"dimension"`
	Element   *shownType `json:"elementType"`
	Vector    *shownType `json:"vectorElementType"`
	Key       *shownType `json:"keyType"`
	Value     *shownType `json:"valueType"`
	Fields    []struct {
		Name string     `json:"fieldName"`
		Type *shownType `json:"fieldType"`
	} `json:"fields"`
}

// String writes the type as a statement does.
//
// https://docs.snowflake.com/en/sql-reference/data-types-structured
func (t *shownType) String() string {
	member := func(t *shownType) string {
		if t.Nullable {
			return t.String()
		}
		return t.String() + " NOT NULL"
	}
	modifiers := func(values ...*int) string {
		var written []string
		for _, value := range values {
			if value != nil {
				written = append(written, strconv.Itoa(*value))
			}
		}
		if written == nil {
			return ""
		}
		return "(" + strings.Join(written, ",") + ")"
	}
	from, to, interval := strings.Cut(t.Type, " TO ")
	switch {
	case t.UserType != "":
		return t.UserType
	case t.Type == "FIXED" && t.Precision != nil:
		return "NUMBER" + modifiers(t.Precision, t.Scale)
	case t.Type == "REAL":
		return "FLOAT"
	case t.Type == "TEXT":
		return "VARCHAR" + modifiers(t.Length)
	case t.Type == "BINARY":
		return "BINARY" + modifiers(t.Length)
	case t.Type == "TIME" || strings.HasPrefix(t.Type, "TIMESTAMP_"):
		return t.Type + modifiers(t.Scale)
	case interval && to == "SECOND":
		return from + modifiers(t.Precision) + " TO SECOND" + modifiers(t.Scale)
	case interval:
		return from + modifiers(t.Precision) + " TO " + to
	case strings.HasPrefix(t.Type, "INTERVAL "):
		return t.Type + modifiers(t.Precision, t.Scale)
	case t.Element != nil:
		return "ARRAY(" + member(t.Element) + ")"
	case t.Vector != nil:
		element := "INT"
		if t.Vector.Type == "REAL" {
			element = "FLOAT"
		}
		return fmt.Sprintf("VECTOR(%s, %d)", element, t.Dimension)
	case t.Key != nil && t.Value != nil:
		return "MAP(" + t.Key.String() + ", " + member(t.Value) + ")"
	case t.Fields != nil:
		// OBJECT() has no keys, and OBJECT any.
		fields := make([]string, 0, len(t.Fields))
		for _, field := range t.Fields {
			fields = append(fields, deparse.QuoteIdentifier(field.Name)+" "+member(field.Type))
		}
		return "OBJECT(" + strings.Join(fields, ", ") + ")"
	}
	return t.Type
}

// readMaterializedViews reads the database's materialized views.
func (s *databaseSync) readMaterializedViews(ctx context.Context) error {
	rows, err := s.show(ctx, "MATERIALIZED VIEWS")
	for _, r := range rows {
		schema := s.schemas[r["schema_name"]]
		if schema == nil {
			continue
		}
		view := &metadatapb.MaterializedViewMetadata{Name: r["name"], Comment: r["comment"], Columns: s.columns[r.key()], SortingKeys: clusterKeys(r["cluster_by"])}
		view.Definition, view.Kind = s.readQuery(ctx, schema.Name, view.Name, r["text"], r["is_secure"] == "true", "MATERIALIZED VIEW")
		schema.MaterializedViews = append(schema.MaterializedViews, view)
	}
	for _, schema := range s.db.Schemas {
		sortByName(schema.MaterializedViews)
	}
	return err
}

// systemConstraint starts the name Snowflake gives a constraint declared without
// one.
const systemConstraint = "SYS_CONSTRAINT_"

// derivedKey is the key Snowflake derives for a dynamic table from its query,
// such as the columns of its GROUP BY. It refuses the statement that adds it.
const derivedKey = systemConstraint + "DERIVED_PK"

// readKeys reads the primary and unique keys of the database's tables.
func (s *databaseSync) readKeys(ctx context.Context) error {
	for _, kind := range []string{"PRIMARY", "UNIQUE"} {
		rows, err := s.showKeys(ctx, kind+" KEYS", map[string]string{"PRIMARY": "PRIMARY KEY", "UNIQUE": "UNIQUE"}[kind], "")
		if err != nil {
			return err
		}
		for _, columns := range constraintsOf(rows, "", "constraint_name") {
			r := columns[0]
			name := tableKey{schema: r["schema_name"], table: r["table_name"]}
			table, external := s.tables[name], s.externalTables[name]
			if table == nil && external == nil || r["constraint_name"] == derivedKey {
				continue
			}
			key := &metadatapb.IndexMetadata{Name: r["constraint_name"], Primary: kind == "PRIMARY", Unique: true, Visible: true, IsConstraint: true, Rely: r["rely"] == "true", Comment: r["comment"]}
			for _, column := range columns {
				key.Expressions = append(key.Expressions, column["column_name"])
			}
			if external != nil {
				external.Indexes = append(external.Indexes, key)
			} else {
				table.Indexes = append(table.Indexes, key)
			}
		}
	}
	return nil
}

// readForeignKeys reads the foreign keys of the database's tables.
func (s *databaseSync) readForeignKeys(ctx context.Context) error {
	rows, err := s.showKeys(ctx, "IMPORTED KEYS", "FOREIGN KEY", "fk_")
	for _, columns := range constraintsOf(rows, "fk_", "fk_name") {
		r := columns[0]
		name := tableKey{schema: r["fk_schema_name"], table: r["fk_table_name"]}
		table, external := s.tables[name], s.externalTables[name]
		if table == nil && external == nil || r["fk_database_name"] != s.databaseName {
			continue
		}
		key := &metadatapb.ForeignKeyMetadata{Name: r["fk_name"], ReferencedSchema: r["pk_schema_name"], ReferencedTable: r["pk_table_name"], Rely: r["rely"] == "true", Comment: r["comment"]}
		if r["pk_database_name"] != s.databaseName {
			key.ReferencedDatabase = r["pk_database_name"]
		}
		for _, column := range columns {
			key.Columns = append(key.Columns, column["fk_column_name"])
			key.ReferencedColumns = append(key.ReferencedColumns, column["pk_column_name"])
		}
		if external != nil {
			external.ForeignKeys = append(external.ForeignKeys, key)
		} else {
			table.ForeignKeys = append(table.ForeignKeys, key)
		}
	}
	return err
}

// constraintsOf groups the rows of a SHOW KEYS, one for each column, by
// constraint. prefix is that of the columns that state the table. A table's
// constraints are in the order of their names, and then those Snowflake named in
// that of their columns.
func constraintsOf(rows []row, prefix, name string) [][]row {
	table := func(r row) string {
		return strings.Join([]string{r[prefix+"schema_name"], r[prefix+"table_name"]}, "\x00")
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		first, _ := strconv.Atoi(a["key_sequence"])
		second, _ := strconv.Atoi(b["key_sequence"])
		return cmp.Or(cmp.Compare(table(a), table(b)), cmp.Compare(a[name], b[name]), cmp.Compare(first, second))
	})
	constraints := slices.Collect(chunkBy(rows, func(a, b row) bool { return table(a) == table(b) && a[name] == b[name] }))
	columns := func(rows []row) string {
		var key strings.Builder
		if !strings.HasPrefix(rows[0][name], systemConstraint) {
			return ""
		}
		for _, r := range rows {
			key.WriteString("\x00" + r[prefix+"column_name"])
		}
		return key.String()
	}
	slices.SortStableFunc(constraints, func(a, b []row) int {
		return cmp.Or(cmp.Compare(table(a[0]), table(b[0])), cmp.Compare(columns(a), columns(b)))
	})
	return constraints
}

// chunkBy yields the runs of rows of which each is the same as the one before.
func chunkBy(rows []row, same func(a, b row) bool) func(func([]row) bool) {
	return func(yield func([]row) bool) {
		first := 0
		for i := range rows {
			if i+1 == len(rows) || !same(rows[i], rows[i+1]) {
				if !yield(rows[first : i+1]) {
					return
				}
				first = i + 1
			}
		}
	}
}

// readCheckConstraints reads the check constraints of the database's tables.
// CHECK_CONSTRAINTS also lists those of a dropped database of the same name, so it
// only tells which tables to ask GET_DDL about.
func (s *databaseSync) readCheckConstraints(ctx context.Context) error {
	rows, err := s.rows(ctx, fmt.Sprintf(`SELECT CONSTRAINT_SCHEMA, CONSTRAINT_TABLE, CONSTRAINT_NAME, CHECK_CLAUSE FROM %s.CHECK_CONSTRAINTS ORDER BY CONSTRAINT_SCHEMA, CONSTRAINT_TABLE, CONSTRAINT_NAME`,
		informationSchema(s.databaseName)))
	if err != nil {
		return err
	}
	var tables []definedObject
	var checked []*metadatapb.TableMetadata
	for _, r := range rows {
		key := tableKey{schema: r["constraint_schema"], table: r["constraint_table"]}
		table := s.tables[key]
		if table == nil || s.stated[key] != nil {
			continue
		}
		if len(table.CheckConstraints) == 0 {
			checked = append(checked, table)
			tables = append(tables, definedObject{kind: "TABLE", name: s.qualified(r["constraint_schema"], table.Name), definition: new(string)})
		}
		table.CheckConstraints = append(table.CheckConstraints, &metadatapb.CheckConstraintMetadata{Name: r["constraint_name"], Expression: r["check_clause"]})
	}
	if err := s.getDDL(ctx, tables); err != nil {
		return err
	}
	for i, table := range checked {
		if checks, ok := checkConstraints(*tables[i].definition); ok {
			table.CheckConstraints = checks
		}
	}
	return nil
}

// checkConstraints returns the check constraints a CREATE TABLE states, by name.
// It reports false for a statement the parser does not read, such as none.
func checkConstraints(stmt string) ([]*metadatapb.CheckConstraintMetadata, bool) {
	file, err := parser.Parse(stmt)
	if err != nil || len(file.Stmts) != 1 {
		return nil, false
	}
	table, ok := file.Stmts[0].(*ast.CreateTableStmt)
	if !ok {
		return nil, false
	}
	return checksOf(stmt, table), true
}

// checksOf returns the check constraints of a statement, by name.
func checksOf(stmt string, table *ast.CreateTableStmt) []*metadatapb.CheckConstraintMetadata {
	var checks []*metadatapb.CheckConstraintMetadata
	for _, constraint := range table.Constraints {
		if constraint.Check != nil {
			text := stmt[max(constraint.Loc.Start, constraint.Name.Loc.End):constraint.Loc.End]
			checks = append(checks, &metadatapb.CheckConstraintMetadata{Name: constraint.Name.Normalize(), Expression: text[strings.Index(text, "(")+1 : strings.LastIndex(text, ")")]})
		}
	}
	slices.SortStableFunc(checks, func(a, b *metadatapb.CheckConstraintMetadata) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Expression, b.Expression))
	})
	return checks
}

// readIndexes reads the indexes of the database's hybrid tables, without those
// Snowflake makes for a key.
func (s *databaseSync) readIndexes(ctx context.Context) error {
	hybrid := false
	for _, table := range s.tables {
		hybrid = hybrid || table.Kind == "HYBRID TABLE"
	}
	if !hybrid {
		return nil
	}
	listed, err := s.show(ctx, "INDEXES")
	if err != nil {
		return err
	}
	keys := map[[3]string]string{}
	for _, r := range listed {
		keys[[3]string{r["schema_name"], r["table"], r["name"]}] = r["columns"]
	}
	rows, err := s.rows(ctx, fmt.Sprintf(`SELECT TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, NAME FROM %s.INDEX_COLUMNS WHERE NOT STARTSWITH(INDEX_NAME, 'SYS_INDEX_') ORDER BY TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, KEY_SEQUENCE`,
		informationSchema(s.databaseName)))
	for columns := range chunkBy(rows, func(a, b row) bool {
		return a["table_schema"] == b["table_schema"] && a["table_name"] == b["table_name"] && a["index_name"] == b["index_name"]
	}) {
		r := columns[0]
		table := s.tables[tableKey{schema: r["table_schema"], table: r["table_name"]}]
		if table == nil {
			continue
		}
		index := &metadatapb.IndexMetadata{Name: r["index_name"], Visible: true}
		names := make([]string, 0, len(columns))
		for _, column := range columns {
			names = append(names, column["name"])
		}
		// The columns the index includes follow its key, and only SHOW, which does
		// not quote a name, states where they start.
		included := 1
		for included < len(names) && "["+strings.Join(names[:included], ", ")+"]" != keys[[3]string{r["table_schema"], table.Name, index.Name}] {
			included++
		}
		index.Expressions, index.StoringColumns = names[:included], names[included:]
		table.Indexes = append(table.Indexes, index)
	}
	return err
}

// readSequences reads the database's sequences.
func (s *databaseSync) readSequences(ctx context.Context) error {
	rows, err := s.rows(ctx, fmt.Sprintf(`SELECT SEQUENCE_SCHEMA, SEQUENCE_NAME, START_VALUE, "INCREMENT", ORDERED, COMMENT FROM %s.SEQUENCES ORDER BY SEQUENCE_SCHEMA, SEQUENCE_NAME`, informationSchema(s.databaseName)))
	for _, r := range rows {
		if schema := s.schemas[r["sequence_schema"]]; schema != nil {
			schema.Sequences = append(schema.Sequences, &metadatapb.SequenceMetadata{Name: r["sequence_name"], Start: r["start_value"], Increment: r["increment"], Order: r["ordered"] == "YES", Comment: r["comment"]})
		}
	}
	return err
}

// readRoutines reads the database's functions and procedures. Only the statement
// GET_DDL states has the defaults of the arguments.
func (s *databaseSync) readRoutines(ctx context.Context) error {
	functions, err := s.show(ctx, "USER FUNCTIONS")
	if err != nil {
		return err
	}
	for _, r := range functions {
		// SHOW quotes the schema of a routine where it needs quotes.
		if schema := s.schemas[unquote(r["schema_name"])]; schema != nil {
			types := argumentTypes(r["name"], r["arguments"])
			function := &metadatapb.FunctionMetadata{Name: r["name"], Signature: r["name"] + types}
			schema.Functions = append(schema.Functions, function)
			s.define("FUNCTION", "FUNCTION", schema.Name, function.Name, types, &function.Definition)
		}
	}
	procedures, err := s.show(ctx, "USER PROCEDURES")
	if err != nil {
		return err
	}
	for _, r := range procedures {
		if schema := s.schemas[unquote(r["schema_name"])]; schema != nil {
			types := argumentTypes(r["name"], r["arguments"])
			procedure := &metadatapb.ProcedureMetadata{Name: r["name"], Signature: r["name"] + types}
			schema.Procedures = append(schema.Procedures, procedure)
			s.define("PROCEDURE", "PROCEDURE", schema.Name, procedure.Name, types, &procedure.Definition)
		}
	}
	for _, schema := range s.db.Schemas {
		slices.SortFunc(schema.Functions, func(a, b *metadatapb.FunctionMetadata) int { return strings.Compare(a.Signature, b.Signature) })
		slices.SortFunc(schema.Procedures, func(a, b *metadatapb.ProcedureMetadata) int { return strings.Compare(a.Signature, b.Signature) })
	}
	return nil
}

func unquote(name string) string {
	if len(name) > 1 && name[0] == '"' && name[len(name)-1] == '"' {
		return strings.ReplaceAll(name[1:len(name)-1], `""`, `"`)
	}
	return name
}

// argumentTypes returns the types of a routine's arguments, in parentheses, from
// what SHOW states of the routine: F(NUMBER, DEFAULT VARCHAR, OUT DATE) RETURN
// NUMBER. The types alone name the routine.
func argumentTypes(name, arguments string) string {
	arguments = strings.TrimPrefix(arguments, name)
	var types strings.Builder
	depth, quoted := 0, false
	for i := 0; i < len(arguments); i++ {
		c := arguments[i]
		types.WriteByte(c)
		if c == '"' {
			quoted = !quoted
		}
		if quoted {
			continue
		}
		switch c {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return types.String()
			}
		}
		if c == '(' || c == ' ' {
			for _, word := range []string{"DEFAULT ", "OUT "} {
				if strings.HasPrefix(arguments[i+1:], word) {
					i += len(word)
				}
			}
		}
	}
	return "()"
}

// definedObject is an object whose statement GET_DDL states.
type definedObject struct {
	// kind is GET_DDL's name of the object's kind.
	kind string
	// name is qualified, and a routine's has the types of its arguments.
	name       string
	definition *string
}

// define has readDefinitions read the statement of an object into definition. ddl
// is GET_DDL's name of its kind. Until then the definition says that there is
// none, which is what a role that may not read the statement is left with.
func (s *databaseSync) define(kind, ddl, schema, name, arguments string, definition *string) {
	*definition = deparse.NotStated(kind, schema, name, arguments)
	s.defined = append(s.defined, definedObject{kind: ddl, name: s.qualified(schema, name) + arguments, definition: definition})
}

// readDefinitions reads the statements GET_DDL states, and the clauses of the
// stated tables out of theirs.
func (s *databaseSync) readDefinitions(ctx context.Context) error {
	if err := s.getDDL(ctx, s.defined); err != nil {
		return err
	}
	if err := s.readAuthored(ctx); err != nil {
		return err
	}
	s.readStated(ctx)
	s.readTaskParts(ctx)
	return nil
}

// getDDL reads the statement GET_DDL states for each object the role may read.
func (s *databaseSync) getDDL(ctx context.Context, objects []definedObject) error {
	return inBatches(ctx, objects, func(ctx context.Context, objects []definedObject) error {
		calls, definitions := make([]string, len(objects)), make([]any, len(objects))
		for i, object := range objects {
			calls[i] = fmt.Sprintf("GET_DDL(%s, %s, TRUE)", sqlLiteral(object.kind), sqlLiteral(object.name))
			definitions[i] = object.definition
		}
		query := "SELECT " + strings.Join(calls, ", ")
		if err := s.Driver.db.QueryRowContext(ctx, query).Scan(definitions...); err != nil {
			return fmt.Errorf("failed to execute query %q: %w", query, err)
		}
		return nil
	})
}

// batchSize is how many objects one query asks about.
const batchSize = 50

// inBatches calls read with batches of objects, as inParallel does. When a batch
// is refused because the role may not read one of them, it calls read with each
// half, and so on until only the refused ones are left out.
func inBatches[T any](ctx context.Context, objects []T, read func(context.Context, []T) error) error {
	return inParallel(ctx, slices.Collect(slices.Chunk(objects, batchSize)), func(ctx context.Context, batch []T) error {
		return halve(batch, func(batch []T) error { return read(ctx, batch) })
	})
}

func halve[T any](batch []T, read func([]T) error) error {
	err := read(batch)
	if !refused(err, notVisible...) {
		return err
	}
	if len(batch) == 1 {
		return nil
	}
	if err := halve(batch[:len(batch)/2], read); err != nil {
		return err
	}
	return halve(batch[len(batch)/2:], read)
}

// definedKinds are the kinds of objects a dump writes as the statement GET_DDL
// states: their catalogs do not state their parts, or state them as this
// statement would. list is what SHOW lists them by, and ddl GET_DDL's name.
var definedKinds = []struct{ kind, list, ddl string }{
	{"SEMANTIC VIEW", "SEMANTIC VIEWS", "SEMANTIC_VIEW"},
	{"AGENT", "AGENTS", "CORTEX_AGENT"},
	{"CORTEX SEARCH SERVICE", "CORTEX SEARCH SERVICES", "CORTEX_SEARCH_SERVICE"},
	{"STREAMLIT", "STREAMLITS", "STREAMLIT"},
	{"NOTEBOOK", "NOTEBOOKS", "NOTEBOOK"},
	{"DBT PROJECT", "DBT PROJECTS", "DBT_PROJECT"},
	{"MASKING POLICY", "MASKING POLICIES", "POLICY"},
	{"ROW ACCESS POLICY", "ROW ACCESS POLICIES", "POLICY"},
	{"AGGREGATION POLICY", "AGGREGATION POLICIES", "POLICY"},
	{"PROJECTION POLICY", "PROJECTION POLICIES", "POLICY"},
	{"JOIN POLICY", "JOIN POLICIES", "POLICY"},
	{"PRIVACY POLICY", "PRIVACY POLICIES", "POLICY"},
	{"STORAGE LIFECYCLE POLICY", "STORAGE LIFECYCLE POLICIES", "POLICY"},
	{"PASSWORD POLICY", "PASSWORD POLICIES", "POLICY"},
	{"SESSION POLICY", "SESSION POLICIES", "POLICY"},
	{"AUTHENTICATION POLICY", "AUTHENTICATION POLICIES", "POLICY"},
	{"FEATURE POLICY", "FEATURE POLICIES", "POLICY"},
}

// unknownKind are the SQL states of a SHOW of a kind the account does not know:
// a Standard Edition account does not parse SHOW JOIN POLICIES.
var unknownKind = []string{"42000", "02000"}

// list is show for a kind an account may not know, which then has none.
func (s *databaseSync) list(ctx context.Context, kind string) ([]row, error) {
	rows, err := s.show(ctx, kind)
	if refused(err, unknownKind...) {
		return nil, nil
	}
	return rows, err
}

// readOtherObjects reads the objects that the metadata has no message for.
func (s *databaseSync) readOtherObjects(ctx context.Context) error {
	tags, err := s.show(ctx, "TAGS")
	if err != nil {
		return err
	}
	for _, r := range tags {
		clauses, err := tagClauses(r)
		if err != nil {
			return err
		}
		s.addObject("TAG", r, clauses)
	}
	for _, kind := range []struct {
		kind, list string
		clauses    func(context.Context, row) ([]string, error)
	}{
		{"TYPE", "TYPES", func(_ context.Context, r row) ([]string, error) {
			return commented([]string{"AS " + r["type"]}, r), nil
		}},
		{"FILE FORMAT", "FILE FORMATS", func(_ context.Context, r row) ([]string, error) { return formatClauses(r) }},
		{"STAGE", "STAGES", s.stageClauses},
		{"PIPE", "PIPES", func(_ context.Context, r row) ([]string, error) { return pipeClauses(r), nil }},
		{"ALERT", "ALERTS", func(_ context.Context, r row) ([]string, error) { return alertClauses(r), nil }},
		{"PACKAGES POLICY", "PACKAGES POLICIES", s.packagesPolicyClauses},
		{"BACKUP POLICY", "BACKUP POLICIES", func(_ context.Context, r row) ([]string, error) { return backupPolicyClauses(r), nil }},
		{"CONTACT", "CONTACTS", func(_ context.Context, r row) ([]string, error) { return contactClauses(r) }},
	} {
		rows, err := s.list(ctx, kind.list)
		if err != nil {
			return err
		}
		var adding sync.Mutex
		if err := inParallel(ctx, rows, func(ctx context.Context, r row) error {
			if s.schemas[r["schema_name"]] == nil || r["is_snowflake_managed"] == "true" {
				return nil
			}
			clauses, err := kind.clauses(ctx, r)
			if err != nil && !refused(err, notVisible...) {
				return err
			}
			adding.Lock()
			defer adding.Unlock()
			object := s.addObject(kind.kind, r, clauses)
			if err != nil {
				object.Definition = deparse.NotStated(kind.kind, r["schema_name"], r["name"], "")
			}
			return nil
		}); err != nil {
			return err
		}
	}
	for _, kind := range definedKinds {
		rows, err := s.list(ctx, kind.list)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if object := s.addObject(kind.kind, r, nil); object != nil {
				s.define(kind.kind, kind.ddl, r["schema_name"], r["name"], "", &object.Definition)
			}
		}
	}
	for _, schema := range s.db.Schemas {
		slices.SortStableFunc(schema.OtherObjects, func(a, b *metadatapb.ObjectMetadata) int {
			return cmp.Or(strings.Compare(a.Type, b.Type), strings.Compare(a.Name, b.Name))
		})
	}
	return nil
}

// addObject adds the object SHOW lists as r to its schema.
func (s *databaseSync) addObject(kind string, r row, clauses []string) *metadatapb.ObjectMetadata {
	schema := s.schemas[r["schema_name"]]
	if schema == nil {
		return nil
	}
	object := &metadatapb.ObjectMetadata{Type: kind, Name: r["name"], Clauses: clauses}
	schema.OtherObjects = append(schema.OtherObjects, object)
	return object
}

// commented adds the comment of the object SHOW lists as r to its clauses.
func commented(clauses []string, r row) []string {
	if r["comment"] == "" {
		return clauses
	}
	return append(clauses, "COMMENT="+sqlLiteral(r["comment"]))
}

func tagClauses(r row) ([]string, error) {
	clauses := []string{}
	values, err := jsonList(r["allowed_values"])
	if err != nil {
		return nil, fmt.Errorf("allowed values of tag %s: %w", r["name"], err)
	}
	if len(values) > 0 {
		clauses = append(clauses, "ALLOWED_VALUES "+literals(values))
	}
	if r["propagate"] != "" {
		clauses = append(clauses, "PROPAGATE="+r["propagate"])
	}
	switch conflict := r["on_conflict"]; conflict {
	case "":
	case "ALLOWED_VALUES_SEQUENCE":
		clauses = append(clauses, "ON_CONFLICT="+conflict)
	default:
		clauses = append(clauses, "ON_CONFLICT="+sqlLiteral(conflict))
	}
	return commented(clauses, r), nil
}

// jsonList reads a JSON array of strings, or nothing.
func jsonList(text string) ([]string, error) {
	if text == "" {
		return nil, nil
	}
	var values []string
	err := json.Unmarshal([]byte(text), &values)
	return values, err
}

func literals(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, sqlLiteral(value))
	}
	return strings.Join(quoted, ", ")
}

// formatClauses returns the options of a file format, which SHOW states as a
// JSON object, in its order.
func formatClauses(r row) ([]string, error) {
	options := r["format_options"]
	decoder := json.NewDecoder(strings.NewReader(options))
	decoder.UseNumber()
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("file format options %q: %w", options, err)
	}
	clauses := []string{}
	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("file format options %q: %w", options, err)
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("file format options %q: %w", options, err)
		}
		switch value := value.(type) {
		case nil:
		case string:
			clauses = append(clauses, fmt.Sprintf("%s=%s", name, sqlLiteral(value)))
		case []any:
			values := make([]string, 0, len(value))
			for _, v := range value {
				values = append(values, fmt.Sprint(v))
			}
			clauses = append(clauses, fmt.Sprintf("%s=(%s)", name, literals(values)))
		default:
			clauses = append(clauses, strings.ToUpper(fmt.Sprintf("%s=%v", name, value)))
		}
	}
	return commented(clauses, r), nil
}

// stageClauses reads the properties of a stage that are not their defaults. No
// statement states the credentials or the key of one.
func (s *databaseSync) stageClauses(ctx context.Context, r row) ([]string, error) {
	name := s.qualified(r["schema_name"], r["name"])
	properties, err := s.rows(ctx, "DESCRIBE STAGE "+name)
	if err != nil {
		return nil, err
	}
	var resource stageResource
	if slices.ContainsFunc(properties, inResource) {
		described, err := s.rows(ctx, "DESCRIBE AS RESOURCE STAGE "+name)
		if err != nil {
			return nil, err
		}
		if len(described) != 1 {
			return nil, fmt.Errorf("stage %s has %d descriptions", name, len(described))
		}
		if err := json.Unmarshal([]byte(described[0]["as resource"]), &resource); err != nil {
			return nil, fmt.Errorf("description of stage %s: %w", name, err)
		}
	}
	return stageProperties(r, properties, resource), nil
}

// stageResource is what DESCRIBE AS RESOURCE states of a stage beyond DESCRIBE,
// which writes the lists ('a, b') and ('a', 'b') alike.
type stageResource struct {
	FileFormat struct {
		NullIf []string `json:"null_if"`
	} `json:"file_format"`
	DirectoryTable struct {
		Topic string `json:"aws_sns_topic"`
	} `json:"directory_table"`
}

// inResource reports whether stageResource completes a row of DESCRIBE STAGE.
func inResource(p row) bool {
	return p["property"] == "NULL_IF" && p["property_value"] != p["property_default"] ||
		p["parent_property"] == "DIRECTORY" && p["property"] == "AUTO_REFRESH" && p["property_value"] == "true"
}

func stageProperties(r row, properties []row, resource stageResource) []string {
	clauses := []string{}
	if r["url"] != "" {
		clauses = append(clauses, "URL="+sqlLiteral(r["url"]))
	}
	if r["storage_integration"] != "" {
		clauses = append(clauses, "STORAGE_INTEGRATION="+deparse.QuoteIdentifier(r["storage_integration"]))
	}
	if r["endpoint"] != "" {
		clauses = append(clauses, "ENDPOINT="+sqlLiteral(r["endpoint"]))
	}
	if strings.HasSuffix(r["type"], "NO CSE") {
		clauses = append(clauses, "ENCRYPTION=(TYPE='SNOWFLAKE_SSE')")
	}
	for _, group := range []struct{ parent, clause string }{
		{"DIRECTORY", "DIRECTORY"}, {"STAGE_FILE_FORMAT", "FILE_FORMAT"}, {"STAGE_COPY_OPTIONS", "COPY_OPTIONS"},
	} {
		var set []string
		for _, p := range properties {
			name, value := p["property"], p["property_value"]
			if p["parent_property"] != group.parent || value == p["property_default"] || strings.HasSuffix(name, "_BYTE_ARRAY") ||
				group.parent == "DIRECTORY" && name != "ENABLE" && name != "AUTO_REFRESH" && name != "NOTIFICATION_INTEGRATION" {
				continue
			}
			if name == "FORMAT_NAME" && !strings.Contains(value, ".") {
				value = deparse.QuoteIdentifier(r["schema_name"]) + "." + value
			}
			// DESCRIBE escapes a value as a literal does, but for its quotes.
			quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }
			if name == "NULL_IF" {
				value = "(" + literals(resource.FileFormat.NullIf) + ")"
			} else {
				value = propertyValue(p["property_type"], quote(value))
			}
			set = append(set, name+"="+value)
		}
		if topic := resource.DirectoryTable.Topic; topic != "" && group.parent == "DIRECTORY" {
			set = append(set, "AWS_SNS_TOPIC="+sqlLiteral(topic))
		}
		if len(set) > 0 {
			clauses = append(clauses, group.clause+"=("+strings.Join(set, " ")+")")
		}
	}
	return commented(clauses, r)
}

func pipeClauses(r row) []string {
	clauses := []string{}
	if r["notification_channel"] != "" || r["integration"] != "" {
		clauses = append(clauses, "AUTO_INGEST=TRUE")
	}
	if r["integration"] != "" {
		clauses = append(clauses, "INTEGRATION="+sqlLiteral(r["integration"]))
	} else if arn := strings.Split(r["notification_channel"], ":"); len(arn) > 2 && arn[2] == "sns" {
		// The channel is else the queue Snowflake makes for the stage.
		clauses = append(clauses, "AWS_SNS_TOPIC="+sqlLiteral(r["notification_channel"]))
	}
	if r["error_integration"] != "" {
		clauses = append(clauses, "ERROR_INTEGRATION="+deparse.QuoteIdentifier(r["error_integration"]))
	}
	return append(commented(clauses, r), "AS "+r["definition"])
}

func alertClauses(r row) []string {
	clauses := []string{}
	if r["warehouse"] != "" {
		clauses = append(clauses, "WAREHOUSE="+deparse.QuoteIdentifier(r["warehouse"]))
	}
	if r["schedule"] != "" {
		clauses = append(clauses, "SCHEDULE="+sqlLiteral(r["schedule"]))
	}
	if r["config"] != "" {
		clauses = append(clauses, "CONFIG="+sqlLiteral(r["config"]))
	}
	return append(commented(clauses, r), "IF (EXISTS (\n"+r["condition"]+"\n))", "THEN\n"+r["action"])
}

// packagesPolicyClauses reads the lists of a packages policy, which DESCRIBE
// states as Python does.
func (s *databaseSync) packagesPolicyClauses(ctx context.Context, r row) ([]string, error) {
	described, err := s.rows(ctx, "DESCRIBE PACKAGES POLICY "+s.qualified(r["schema_name"], r["name"]))
	if err != nil {
		return nil, err
	}
	clauses := []string{}
	for _, policy := range described {
		clauses = append(clauses, "LANGUAGE "+policy["language"])
		for _, list := range []string{"allowlist", "blocklist", "additional_creation_blocklist"} {
			if policy[list] != "" {
				clauses = append(clauses, strings.ToUpper(list)+"=("+strings.Trim(policy[list], "[]")+")")
			}
		}
	}
	return commented(clauses, r), nil
}

func backupPolicyClauses(r row) []string {
	clauses := []string{}
	if r["has_retention_lock"] == "true" {
		clauses = append(clauses, "WITH RETENTION LOCK")
	}
	if r["schedule"] != "" {
		clauses = append(clauses, "SCHEDULE="+sqlLiteral(r["schedule"]))
	}
	if r["expire_after_days"] != "" {
		clauses = append(clauses, "EXPIRE_AFTER_DAYS="+r["expire_after_days"])
	}
	return commented(clauses, r)
}

func contactClauses(r row) ([]string, error) {
	clauses := []string{}
	users, err := jsonList(r["users"])
	if err != nil {
		return nil, fmt.Errorf("users of contact %s: %w", r["name"], err)
	}
	if len(users) > 0 {
		clauses = append(clauses, "USERS=("+literals(users)+")")
	}
	if r["email_distribution_list"] != "" {
		clauses = append(clauses, "EMAIL_DISTRIBUTION_LIST="+sqlLiteral(r["email_distribution_list"]))
	}
	if r["url"] != "" {
		clauses = append(clauses, "URL="+sqlLiteral(r["url"]))
	}
	return commented(clauses, r), nil
}

func sortByName[T interface{ GetName() string }](objects []T) {
	slices.SortStableFunc(objects, func(a, b T) int { return strings.Compare(a.GetName(), b.GetName()) })
}
