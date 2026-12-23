package ddlcorpus

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// ReadoutRevision names how the readout reads; a change to what it reads
// changes every answer, and is recorded on every target.
const ReadoutRevision = 1

// A relation is what the readout reads of one INFORMATION_SCHEMA table:
// every column the server has, less those that change with no statement
// (statistics, times, ids), keyed by the columns that name a row. MySQL's
// data dictionary tables are hidden from SQL, and INFORMATION_SCHEMA is
// their view; Bytebase's sync reads the same tables.
type relation struct {
	name     string
	from     string // the query's FROM and WHERE, selecting the user's rows
	key      []string
	excluded []string
	facts    map[string]string // a column no answer shows -> the fact its change states
	releases ddlcorpus.Range
}

// userSchema selects the fixture's databases and what a case makes: every
// database but the server's own.
const userSchema = "NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys')"

// innodbFilter selects the InnoDB rows of tables in those databases, which
// InnoDB names "db/table".
// A FULLTEXT index's auxiliary tables are left out: their names carry the
// table's and the index's ids ("rel/fts_0000000000000434_00000000000000b3_
// index_1"), which every build of the fixture draws anew, and the index's
// rows say that it exists.
func innodbFilter(col string) string {
	return fmt.Sprintf(`%[1]s LIKE '%%/%%' AND %[1]s NOT LIKE 'mysql/%%' AND %[1]s NOT LIKE 'sys/%%' AND %[1]s NOT LIKE '%%/fts\\_0%%'`, col)
}

// debugColumns are the columns a debug build's INFORMATION_SCHEMA adds
// (UNIV_DEBUG), which the release build's answers cannot hold.
var debugColumns = map[string][]string{
	"innodb_tables":  {"CURRENT_COLUMN_COUNTS", "INITIAL_COLUMN_COUNTS", "TOTAL_COLUMN_COUNTS"},
	"innodb_columns": {"PHYSICAL_POS", "VERSION_ADDED", "VERSION_DROPPED"},
}

var statsColumns = []string{"TABLE_ROWS", "AVG_ROW_LENGTH", "DATA_LENGTH", "MAX_DATA_LENGTH", "INDEX_LENGTH", "DATA_FREE", "CREATE_TIME", "UPDATE_TIME", "CHECK_TIME", "CHECKSUM"}

var relations = []relation{
	{name: "schemata", from: "information_schema.SCHEMATA WHERE SCHEMA_NAME " + userSchema,
		key: []string{"SCHEMA_NAME"}, excluded: []string{"CATALOG_NAME", "SQL_PATH"}},
	// The options of a database, a table, a column and an index that the
	// main tables do not show (READ ONLY, ENGINE_ATTRIBUTE and
	// SECONDARY_ENGINE_ATTRIBUTE), on the rows that set one.
	{name: "schemata_extensions", from: "information_schema.SCHEMATA_EXTENSIONS WHERE SCHEMA_NAME " + userSchema + " AND OPTIONS <> ''",
		key: []string{"SCHEMA_NAME"}, excluded: []string{"CATALOG_NAME"}, releases: mustRange("8.0.22+")},
	{name: "tables_extensions", from: "information_schema.TABLES_EXTENSIONS WHERE TABLE_SCHEMA " + userSchema + " AND (ENGINE_ATTRIBUTE IS NOT NULL OR SECONDARY_ENGINE_ATTRIBUTE IS NOT NULL)",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: []string{"TABLE_CATALOG"}, releases: mustRange("8.0.21+")},
	{name: "columns_extensions", from: "information_schema.COLUMNS_EXTENSIONS WHERE TABLE_SCHEMA " + userSchema + " AND (ENGINE_ATTRIBUTE IS NOT NULL OR SECONDARY_ENGINE_ATTRIBUTE IS NOT NULL)",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME"}, excluded: []string{"TABLE_CATALOG"}, releases: mustRange("8.0.21+")},
	{name: "table_constraints_extensions", from: "information_schema.TABLE_CONSTRAINTS_EXTENSIONS WHERE CONSTRAINT_SCHEMA " + userSchema + " AND (ENGINE_ATTRIBUTE IS NOT NULL OR SECONDARY_ENGINE_ATTRIBUTE IS NOT NULL)",
		key: []string{"CONSTRAINT_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG"}, releases: mustRange("8.0.21+")},
	{name: "tables", from: "information_schema.TABLES WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: append([]string{"TABLE_CATALOG", "VERSION"}, statsColumns...)},
	{name: "columns", from: "information_schema.COLUMNS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "statistics", from: "information_schema.STATISTICS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "SEQ_IN_INDEX"}, excluded: []string{"TABLE_CATALOG", "INDEX_SCHEMA", "CARDINALITY"}},
	{name: "table_constraints", from: "information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_TYPE", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG"}},
	{name: "key_column_usage", from: "information_schema.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "ORDINAL_POSITION"}, excluded: []string{"CONSTRAINT_CATALOG", "TABLE_CATALOG"}},
	{name: "referential_constraints", from: "information_schema.REFERENTIAL_CONSTRAINTS WHERE CONSTRAINT_SCHEMA " + userSchema,
		key: []string{"CONSTRAINT_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG", "UNIQUE_CONSTRAINT_CATALOG"}},
	{name: "check_constraints", from: "information_schema.CHECK_CONSTRAINTS WHERE CONSTRAINT_SCHEMA " + userSchema,
		key: []string{"CONSTRAINT_SCHEMA", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG"}, releases: mustRange("8.0.16+")},
	{name: "views", from: "information_schema.VIEWS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "triggers", from: "information_schema.TRIGGERS WHERE TRIGGER_SCHEMA " + userSchema,
		key: []string{"TRIGGER_SCHEMA", "TRIGGER_NAME"}, excluded: []string{"TRIGGER_CATALOG", "EVENT_OBJECT_CATALOG", "CREATED"}},
	{name: "routines", from: "information_schema.ROUTINES WHERE ROUTINE_SCHEMA " + userSchema,
		key: []string{"ROUTINE_SCHEMA", "ROUTINE_TYPE", "ROUTINE_NAME"}, excluded: []string{"ROUTINE_CATALOG", "CREATED", "LAST_ALTERED"}},
	{name: "parameters", from: "information_schema.PARAMETERS WHERE SPECIFIC_SCHEMA " + userSchema,
		key: []string{"SPECIFIC_SCHEMA", "ROUTINE_TYPE", "SPECIFIC_NAME", "ORDINAL_POSITION"}, excluded: []string{"SPECIFIC_CATALOG"}},
	{name: "events", from: "information_schema.EVENTS WHERE EVENT_SCHEMA " + userSchema,
		key: []string{"EVENT_SCHEMA", "EVENT_NAME"}, excluded: []string{"EVENT_CATALOG", "CREATED", "LAST_ALTERED", "LAST_EXECUTED"}},
	{name: "partitions", from: "information_schema.PARTITIONS WHERE TABLE_SCHEMA " + userSchema + " AND PARTITION_NAME IS NOT NULL",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "PARTITION_NAME", "SUBPARTITION_NAME"}, excluded: append([]string{"TABLE_CATALOG"}, statsColumns...)},
	// InnoDB's own view of a table: a new TABLE_ID means the statement
	// rebuilt it, and INSTANT_COLS and TOTAL_ROW_VERSIONS that it added or
	// dropped a column without a rebuild.
	{name: "innodb_tables", from: "information_schema.INNODB_TABLES WHERE " + innodbFilter("NAME"),
		key: []string{"NAME"}, excluded: []string{"SPACE"}, facts: map[string]string{"TABLE_ID": "rebuilt: a new table id"}},
	{name: "innodb_columns", from: "information_schema.INNODB_COLUMNS c JOIN information_schema.INNODB_TABLES t USING (TABLE_ID) WHERE " + innodbFilter("t.NAME"),
		key: []string{"TABLE_NAME", "NAME"}, excluded: []string{"TABLE_ID"}},
	{name: "innodb_indexes", from: "information_schema.INNODB_INDEXES i JOIN information_schema.INNODB_TABLES t USING (TABLE_ID) WHERE " + innodbFilter("t.NAME"),
		key: []string{"TABLE_NAME", "NAME"}, excluded: []string{"INDEX_ID", "TABLE_ID", "SPACE", "PAGE_NO"}},
	{name: "innodb_fields", from: "information_schema.INNODB_FIELDS f JOIN information_schema.INNODB_INDEXES i USING (INDEX_ID) JOIN information_schema.INNODB_TABLES t ON t.TABLE_ID = i.TABLE_ID WHERE " + innodbFilter("t.NAME"),
		key: []string{"TABLE_NAME", "INDEX_NAME", "POS"}, excluded: []string{"INDEX_ID"}},
	{name: "innodb_virtual", from: "information_schema.INNODB_VIRTUAL v JOIN information_schema.INNODB_TABLES t USING (TABLE_ID) WHERE " + innodbFilter("t.NAME"),
		key: []string{"TABLE_NAME", "POS", "BASE_POS"}, excluded: []string{"TABLE_ID"}},
	{name: "innodb_foreign", from: "information_schema.INNODB_FOREIGN WHERE " + innodbFilter("ID"),
		key: []string{"ID"}},
	{name: "innodb_foreign_cols", from: "information_schema.INNODB_FOREIGN_COLS WHERE " + innodbFilter("ID"),
		key: []string{"ID", "POS"}},
	{name: "innodb_tablespaces", from: "information_schema.INNODB_TABLESPACES WHERE " + innodbFilter("NAME"),
		key: []string{"NAME"}, excluded: []string{"SPACE", "FILE_SIZE", "ALLOCATED_SIZE", "FS_BLOCK_SIZE", "SERVER_VERSION", "SPACE_VERSION"}},
}

// selects are the columns a joined relation reads: the joined table's
// name, then the joined row.
var selects = map[string]string{
	"innodb_columns": "t.NAME AS TABLE_NAME, c.*",
	"innodb_indexes": "t.NAME AS TABLE_NAME, i.*",
	"innodb_fields":  "t.NAME AS TABLE_NAME, i.NAME AS INDEX_NAME, f.*",
	"innodb_virtual": "t.NAME AS TABLE_NAME, v.*",
}

func mustRange(s string) ddlcorpus.Range {
	r, err := ddlcorpus.ParseRange(s)
	if err != nil {
		panic(err)
	}
	return r
}

// dataDictionary is the releases with a data dictionary, whose
// INFORMATION_SCHEMA caches a table's statistics
// (information_schema_stats_expiry) and names InnoDB's tables INNODB_*;
// 5.7 reads both live and names them INNODB_SYS_*.
var dataDictionary = mustRange("8.0+")

// readoutSession sets up the session the readout reads on: an empty sql_mode (as
// Bytebase's sync reads SHOW CREATE) and, where the release caches them, no
// cached statistics, so that INFORMATION_SCHEMA reads what the server holds
// now.
func readoutSession(release ddlcorpus.Version) string {
	if dataDictionary.Has(release) {
		return "SET SESSION sql_mode = '', SESSION information_schema_stats_expiry = 0"
	}
	return "SET SESSION sql_mode = ''"
}

// readout reads a server's schema on a session readoutSession set up; with
// factsOnly, only the relations that hold a fact (a table's id), and no
// SHOW CREATE.
func readout(ctx context.Context, conn *sql.Conn, release ddlcorpus.Version, factsOnly bool) (*ddlcorpus.Snapshot, error) {
	s := ddlcorpus.NewSnapshot()
	for _, rel := range relations {
		if !rel.releases.Has(release) || factsOnly && len(rel.facts) == 0 {
			continue
		}
		cols := selects[rel.name]
		if cols == "" {
			cols = "*"
		}
		from := rel.from
		if !dataDictionary.Has(release) {
			from = strings.ReplaceAll(from, "information_schema.INNODB_", "information_schema.INNODB_SYS_")
		}
		rows, err := readRelation(ctx, conn, rel, "SELECT "+cols+" FROM "+from)
		var me *gomysql.MySQLError
		if errors.As(err, &me) {
			// A release may refuse to read a relation in some states, as
			// 8.0.11 to 8.0.13 refuse INNODB_COLUMNS while a table's
			// tablespace is discarded; the refusal is the fact.
			rows = []*ddlcorpus.Row{{Name: "(refused)", Cols: map[string]string{"error": fmt.Sprintf("ERROR %d: %s", me.Number, me.Message)}}}
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", rel.name, err)
		}
		if rel.name == "tables" && err == nil {
			if err := rereadViewComments(ctx, conn, rows); err != nil {
				return nil, err
			}
		}
		for _, r := range rows {
			if err := s.Add(rel.name, r.Name, r); err != nil {
				return nil, fmt.Errorf("%s: %w", rel.name, err)
			}
		}
	}
	if factsOnly {
		return s, nil
	}
	if err := readShowCreate(ctx, conn, s); err != nil {
		return nil, err
	}
	return s, nil
}

// readRelation reads a relation's rows, all or none.
func readRelation(ctx context.Context, conn *sql.Conn, rel relation, query string) ([]*ddlcorpus.Row, error) {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []*ddlcorpus.Row
	skip := map[string]bool{}
	for _, c := range append(rel.excluded, debugColumns[rel.name]...) {
		skip[c] = true
	}
	for c := range rel.facts {
		skip[c] = true
	}
	for rows.Next() {
		vals := make([]sql.NullString, len(names))
		ptrs := make([]any, len(names))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		r := &ddlcorpus.Row{Cols: map[string]string{}}
		byName := map[string]string{}
		for i, n := range names {
			v := ddlcorpus.Null
			if vals[i].Valid {
				v = vals[i].String
			}
			byName[n] = v
			if fact, ok := rel.facts[n]; ok {
				if r.Facts == nil {
					r.Facts = map[string]string{}
				}
				r.Facts[fact] = v
			}
			if !skip[n] {
				r.Cols[n] = v
			}
		}
		var key []string
		for _, k := range rel.key {
			v, ok := byName[k]
			if !ok {
				return nil, fmt.Errorf("no key column %s", k)
			}
			if v != ddlcorpus.Null {
				key = append(key, v)
			}
			delete(r.Cols, k)
		}
		r.Name = strings.Join(key, ".")
		out = append(out, r)
	}
	return out, rows.Err()
}

// rereadViewComments reads the TABLE_COMMENT of each view that does not
// read as 'VIEW' (one whose tables or columns are gone) with a query of its
// own. 8.0.11 to 8.0.15 write the first such view's error on every later
// one a query reads, so which view's name the comments carry depends on
// the order the query reads them in, which changed between releases; read
// on its own, a view's comment names that view on every release.
func rereadViewComments(ctx context.Context, conn *sql.Conn, rows []*ddlcorpus.Row) error {
	var invalid []string
	for _, r := range rows {
		if r.Cols["TABLE_TYPE"] == "VIEW" && r.Cols["TABLE_COMMENT"] != "VIEW" {
			invalid = append(invalid, r.Name)
		}
	}
	if len(invalid) == 0 {
		return nil
	}
	named, err := conn.QueryContext(ctx, "SELECT TABLE_SCHEMA, TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA "+userSchema+" AND TABLE_TYPE = 'VIEW'")
	if err != nil {
		return fmt.Errorf("views: %w", err)
	}
	type view struct{ schema, name string }
	views := map[string]view{}
	for named.Next() {
		var v view
		if err := named.Scan(&v.schema, &v.name); err != nil {
			named.Close()
			return fmt.Errorf("views: %w", err)
		}
		views[v.schema+"."+v.name] = v
	}
	named.Close()
	if err := named.Err(); err != nil {
		return fmt.Errorf("views: %w", err)
	}
	byName := map[string]*ddlcorpus.Row{}
	for _, r := range rows {
		byName[r.Name] = r
	}
	for _, key := range invalid {
		v, ok := views[key]
		if !ok {
			return fmt.Errorf("view %s: not read again", key)
		}
		var comment sql.NullString
		if err := conn.QueryRowContext(ctx, "SELECT TABLE_COMMENT FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?", v.schema, v.name).Scan(&comment); err != nil {
			return fmt.Errorf("view %s: %w", key, err)
		}
		byName[key].Cols["TABLE_COMMENT"] = ddlcorpus.Null
		if comment.Valid {
			byName[key].Cols["TABLE_COMMENT"] = comment.String
		}
	}
	return nil
}

// readShowCreate reads what SHOW CREATE writes for each object the
// readout found: the text Bytebase's sync stores, and the one place a
// table's options read as one statement.
func readShowCreate(ctx context.Context, conn *sql.Conn, s *ddlcorpus.Snapshot) error {
	type object struct{ relation, stmt, column string }
	var objs []struct {
		object
		db, name string
	}
	addObj := func(o object, db, name string) {
		objs = append(objs, struct {
			object
			db, name string
		}{o, db, name})
	}
	for key := range s.Rows["schemata"] {
		addObj(object{"show create database", "SHOW CREATE DATABASE %s", "Create Database"}, "", key)
	}
	for _, r := range s.Rows["tables"] {
		db, name, _ := strings.Cut(r.Name, ".")
		if r.Cols["TABLE_TYPE"] == "VIEW" {
			addObj(object{"show create view", "SHOW CREATE VIEW %s", "Create View"}, db, name)
		} else {
			addObj(object{"show create table", "SHOW CREATE TABLE %s", "Create Table"}, db, name)
		}
	}
	for _, r := range s.Rows["triggers"] {
		db, name, _ := strings.Cut(r.Name, ".")
		addObj(object{"show create trigger", "SHOW CREATE TRIGGER %s", "SQL Original Statement"}, db, name)
	}
	for _, r := range s.Rows["routines"] {
		parts := strings.SplitN(r.Name, ".", 3)
		addObj(object{"show create " + strings.ToLower(parts[1]), "SHOW CREATE " + parts[1] + " %s", "Create " + titleCase(parts[1])}, parts[0], parts[2])
	}
	for _, r := range s.Rows["events"] {
		db, name, _ := strings.Cut(r.Name, ".")
		addObj(object{"show create event", "SHOW CREATE EVENT %s", "Create Event"}, db, name)
	}
	for _, o := range objs {
		ident := quote(o.name)
		path := o.name
		if o.db != "" {
			ident = quote(o.db) + "." + ident
			path = o.db + "." + o.name
		}
		text, err := showCreate(ctx, conn, fmt.Sprintf(o.stmt, ident), o.column)
		if err != nil {
			return err
		}
		if err := s.Add(o.relation, path, &ddlcorpus.Row{Name: path, Cols: map[string]string{"text": text}}); err != nil {
			return err
		}
	}
	return nil
}

func titleCase(s string) string {
	return s[:1] + strings.ToLower(s[1:])
}

func quote(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

// showCreate runs a SHOW CREATE and returns the column holding the
// statement. An error the server answers is the object's text, since a
// view whose table lost a column cannot be shown, and that is a fact.
func showCreate(ctx context.Context, conn *sql.Conn, stmt, column string) (string, error) {
	rows, err := conn.QueryContext(ctx, stmt)
	if err != nil {
		var me *gomysql.MySQLError
		if errors.As(err, &me) {
			return fmt.Sprintf("ERROR %d: %s", me.Number, me.Message), nil
		}
		return "", fmt.Errorf("%s: %w", stmt, err)
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return "", err
	}
	idx := -1
	for i, n := range names {
		if n == column {
			idx = i
		}
	}
	if idx < 0 {
		return "", fmt.Errorf("%s answers no column %q: %v", stmt, column, names)
	}
	if !rows.Next() {
		return "", fmt.Errorf("%s answers no row", stmt)
	}
	vals := make([]sql.NullString, len(names))
	ptrs := make([]any, len(names))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return "", err
	}
	return vals[idx].String, rows.Err()
}
