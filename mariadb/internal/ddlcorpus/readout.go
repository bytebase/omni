package ddlcorpus

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// ReadoutRevision names how the readout reads; a change to what it reads
// changes every answer, and is recorded on every target.
const ReadoutRevision = 1

// A relation is what the readout reads of one INFORMATION_SCHEMA table:
// every column the server has, less those that change with no statement
// (statistics, times, ids), keyed by the columns that name a row.
type relation struct {
	name     string
	table    string // the INFORMATION_SCHEMA table that holds it
	from     string // the query's FROM and WHERE, selecting the user's rows
	columns  string // what a join reads; "" for *
	key      []string
	excluded []string
	facts    map[string]string // a column no answer shows -> the fact its change states
	repeats  bool              // two rows may have one key: the second is "<key> (2)"
	releases ddlcorpus.Range   // the releases that have the table
}

// userSchema selects the fixture's databases and what a case makes: every
// database but the server's own.
const userSchema = "NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys')"

// innodbFilter selects the InnoDB rows of tables in those databases, which
// InnoDB names "db/table", less a FULLTEXT index's auxiliary tables, whose
// names carry ids every build of the fixture draws anew.
func innodbFilter(col string) string {
	return fmt.Sprintf(`%[1]s LIKE '%%/%%' AND %[1]s NOT LIKE 'mysql/%%' AND %[1]s NOT LIKE 'sys/%%' AND %[1]s NOT LIKE '%%/fts\\_0%%'`, col)
}

var statsColumns = []string{"TABLE_ROWS", "AVG_ROW_LENGTH", "DATA_LENGTH", "MAX_DATA_LENGTH", "INDEX_LENGTH", "DATA_FREE", "CREATE_TIME", "UPDATE_TIME", "CHECK_TIME", "CHECKSUM", "MAX_INDEX_LENGTH"}

// periods are the releases whose INFORMATION_SCHEMA lists application-time
// periods, and sequences those that list sequences.
var periods, sequences = mustRange("11.4+"), mustRange("11.5+")

const byTable = "TABLE_ID) WHERE "

var relations = []relation{
	{name: "schemata", table: "SCHEMATA", from: "SCHEMATA WHERE SCHEMA_NAME " + userSchema,
		key: []string{"SCHEMA_NAME"}, excluded: []string{"CATALOG_NAME", "SQL_PATH"}},
	{name: "tables", table: "TABLES", from: "TABLES WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: append([]string{"TABLE_CATALOG", "VERSION"}, statsColumns...)},
	{name: "columns", table: "COLUMNS", from: "COLUMNS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "statistics", table: "STATISTICS", from: "STATISTICS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "SEQ_IN_INDEX"}, excluded: []string{"TABLE_CATALOG", "INDEX_SCHEMA", "CARDINALITY"}},
	// Two constraints of a table may share a name: a column's CHECK and the
	// table's on 10.7.8, and a unique key and a foreign key on any release,
	// since sql_table.cc looks for a CHECK's name alone among the others'.
	{name: "table_constraints", repeats: true, table: "TABLE_CONSTRAINTS", from: "TABLE_CONSTRAINTS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_TYPE", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG"}},
	{name: "key_column_usage", repeats: true, table: "KEY_COLUMN_USAGE", from: "KEY_COLUMN_USAGE WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "ORDINAL_POSITION"}, excluded: []string{"CONSTRAINT_CATALOG", "TABLE_CATALOG"}},
	{name: "referential_constraints", table: "REFERENTIAL_CONSTRAINTS", from: "REFERENTIAL_CONSTRAINTS WHERE CONSTRAINT_SCHEMA " + userSchema,
		key: []string{"CONSTRAINT_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG", "UNIQUE_CONSTRAINT_CATALOG"}},
	// A column's own CHECK and a table's may share a name, which LEVEL tells
	// apart.
	{name: "check_constraints", table: "CHECK_CONSTRAINTS", from: "CHECK_CONSTRAINTS WHERE CONSTRAINT_SCHEMA " + userSchema,
		key: []string{"CONSTRAINT_SCHEMA", "TABLE_NAME", "LEVEL", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG"}},
	{name: "views", table: "VIEWS", from: "VIEWS WHERE TABLE_SCHEMA " + userSchema,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "triggers", table: "TRIGGERS", from: "TRIGGERS WHERE TRIGGER_SCHEMA " + userSchema,
		key: []string{"TRIGGER_SCHEMA", "TRIGGER_NAME", "EVENT_MANIPULATION"}, excluded: []string{"TRIGGER_CATALOG", "EVENT_OBJECT_CATALOG", "CREATED"}},
	{name: "routines", table: "ROUTINES", from: "ROUTINES WHERE ROUTINE_SCHEMA " + userSchema,
		key: []string{"ROUTINE_SCHEMA", "ROUTINE_TYPE", "ROUTINE_NAME"}, excluded: []string{"ROUTINE_CATALOG", "CREATED", "LAST_ALTERED"}},
	{name: "parameters", table: "PARAMETERS", from: "PARAMETERS WHERE SPECIFIC_SCHEMA " + userSchema,
		key: []string{"SPECIFIC_SCHEMA", "ROUTINE_TYPE", "SPECIFIC_NAME", "ORDINAL_POSITION"}, excluded: []string{"SPECIFIC_CATALOG"}},
	{name: "events", table: "EVENTS", from: "EVENTS WHERE EVENT_SCHEMA " + userSchema,
		key: []string{"EVENT_SCHEMA", "EVENT_NAME"}, excluded: []string{"EVENT_CATALOG", "CREATED", "LAST_ALTERED", "LAST_EXECUTED"}},
	{name: "partitions", table: "PARTITIONS", from: "PARTITIONS WHERE TABLE_SCHEMA " + userSchema + " AND PARTITION_NAME IS NOT NULL",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "PARTITION_NAME", "SUBPARTITION_NAME"}, excluded: append([]string{"TABLE_CATALOG"}, statsColumns...)},
	{name: "periods", table: "PERIODS", from: "PERIODS WHERE TABLE_SCHEMA " + userSchema, releases: periods,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "PERIOD"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "key_period_usage", table: "KEY_PERIOD_USAGE", from: "KEY_PERIOD_USAGE WHERE TABLE_SCHEMA " + userSchema, releases: periods,
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "PERIOD_NAME"}, excluded: []string{"TABLE_CATALOG", "CONSTRAINT_CATALOG"}},
	{name: "sequences", table: "SEQUENCES", from: "SEQUENCES WHERE SEQUENCE_SCHEMA " + userSchema, releases: sequences,
		key: []string{"SEQUENCE_SCHEMA", "SEQUENCE_NAME"}, excluded: []string{"SEQUENCE_CATALOG"}},
	// InnoDB's own view of a table: a new TABLE_ID means the statement
	// rebuilt it, and N_COLS and POS that it added or dropped a column
	// without a rebuild.
	{name: "innodb_tables", table: "INNODB_SYS_TABLES", from: "INNODB_SYS_TABLES WHERE " + innodbFilter("NAME"),
		key: []string{"NAME"}, excluded: []string{"SPACE"}, facts: map[string]string{"TABLE_ID": "rebuilt: a new table id"}},
	{name: "innodb_columns", table: "INNODB_SYS_COLUMNS", columns: "t.NAME AS TABLE_NAME, c.*",
		from: "INNODB_SYS_COLUMNS c JOIN information_schema.INNODB_SYS_TABLES t USING (" + byTable + innodbFilter("t.NAME"),
		key:  []string{"TABLE_NAME", "NAME", "POS"}, excluded: []string{"TABLE_ID"}},
	{name: "innodb_indexes", table: "INNODB_SYS_INDEXES", columns: "t.NAME AS TABLE_NAME, i.*",
		from: "INNODB_SYS_INDEXES i JOIN information_schema.INNODB_SYS_TABLES t USING (" + byTable + innodbFilter("t.NAME"),
		key:  []string{"TABLE_NAME", "NAME"}, excluded: []string{"TABLE_ID", "INDEX_ID", "SPACE", "PAGE_NO"}},
	{name: "innodb_fields", table: "INNODB_SYS_FIELDS", columns: "t.NAME AS TABLE_NAME, i.NAME AS INDEX_NAME, f.*",
		from: "INNODB_SYS_FIELDS f JOIN information_schema.INNODB_SYS_INDEXES i USING (INDEX_ID) JOIN information_schema.INNODB_SYS_TABLES t ON t.TABLE_ID = i.TABLE_ID WHERE " + innodbFilter("t.NAME"),
		key:  []string{"TABLE_NAME", "INDEX_NAME", "POS"}, excluded: []string{"INDEX_ID"}},
	{name: "innodb_virtual", table: "INNODB_SYS_VIRTUAL", columns: "t.NAME AS TABLE_NAME, v.*",
		from: "INNODB_SYS_VIRTUAL v JOIN information_schema.INNODB_SYS_TABLES t USING (" + byTable + innodbFilter("t.NAME"),
		key:  []string{"TABLE_NAME", "POS", "BASE_POS"}, excluded: []string{"TABLE_ID"}},
	{name: "innodb_foreign", table: "INNODB_SYS_FOREIGN", from: "INNODB_SYS_FOREIGN WHERE " + innodbFilter("ID"),
		key: []string{"ID"}},
	{name: "innodb_foreign_cols", table: "INNODB_SYS_FOREIGN_COLS", from: "INNODB_SYS_FOREIGN_COLS WHERE " + innodbFilter("ID"),
		key: []string{"ID", "POS"}},
	{name: "innodb_tablespaces", table: "INNODB_SYS_TABLESPACES", from: "INNODB_SYS_TABLESPACES WHERE " + innodbFilter("NAME"),
		key: []string{"NAME"}, excluded: []string{"SPACE", "FILE_SIZE", "ALLOCATED_SIZE", "FS_BLOCK_SIZE"}},
}

func mustRange(s string) ddlcorpus.Range {
	r, err := ddlcorpus.ParseRange(s)
	if err != nil {
		panic(err)
	}
	return r
}

// readoutSession sets up the session the readout reads on: an empty
// sql_mode, as Bytebase's sync reads SHOW CREATE.
const readoutSession = "SET SESSION sql_mode = ''"

// checkRelations holds the relations' releases to the server: a table of
// INFORMATION_SCHEMA the readout expects is there, and one it leaves out is
// not.
func checkRelations(ctx context.Context, conn *sql.Conn, release ddlcorpus.Version) error {
	rows, err := conn.QueryContext(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = 'information_schema'")
	if err != nil {
		return err
	}
	defer rows.Close()
	has := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		has[strings.ToUpper(name)] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, r := range relations {
		if want := r.releases.Has(release); want != has[r.table] {
			return fmt.Errorf("INFORMATION_SCHEMA.%s on MariaDB %s: the readout expects %t, and the server has it %t", r.table, release, want, has[r.table])
		}
	}
	return nil
}

// readout reads a server's schema on a session readoutSession set up; with
// factsOnly, only the relations that hold a fact (a table's id).
func readout(ctx context.Context, conn *sql.Conn, release ddlcorpus.Version, factsOnly bool) (*ddlcorpus.Snapshot, error) {
	s := ddlcorpus.NewSnapshot()
	for _, rel := range relations {
		if !rel.releases.Has(release) || factsOnly && len(rel.facts) == 0 {
			continue
		}
		cols := rel.columns
		if cols == "" {
			cols = "*"
		}
		rows, err := readRelation(ctx, conn, rel, "SELECT "+cols+" FROM information_schema."+rel.from)
		var me *mysql.MySQLError
		if errors.As(err, &me) {
			// A relation the server refuses to read in some state: the
			// refusal is the fact.
			rows = []*ddlcorpus.Row{{Name: "(refused)", Cols: map[string]string{"error": refusal(me)}}}
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", rel.name, err)
		}
		for _, r := range rows {
			for key, n := r.Name, 2; rel.repeats && s.Rows[rel.name][r.Name] != nil; n++ {
				r.Name = fmt.Sprintf("%s (%d)", key, n)
			}
			if err := s.Add(rel.name, r.Name, r); err != nil {
				return nil, fmt.Errorf("%s: %w", rel.name, err)
			}
		}
	}
	if factsOnly {
		return s, nil
	}
	if err := readObjects(ctx, conn, s); err != nil {
		return nil, err
	}
	return s, nil
}

func refusal(err *mysql.MySQLError) string {
	return fmt.Sprintf("ERROR %d: %s", err.Number, clean(err.Message))
}

// readRelation reads a relation's rows, all or none.
func readRelation(ctx context.Context, conn *sql.Conn, rel relation, query string) ([]*ddlcorpus.Row, error) {
	names, table, err := query2(ctx, conn, query)
	if err != nil {
		return nil, err
	}
	skip := map[string]bool{}
	for _, c := range rel.excluded {
		skip[c] = true
	}
	for c := range rel.facts {
		skip[c] = true
	}
	var out []*ddlcorpus.Row
	for _, vals := range table {
		r := &ddlcorpus.Row{Cols: map[string]string{}}
		byName := map[string]string{}
		for i, n := range names {
			byName[n] = vals[i]
			if fact, ok := rel.facts[n]; ok {
				if r.Facts == nil {
					r.Facts = map[string]string{}
				}
				r.Facts[fact] = vals[i]
			}
			if !skip[n] {
				r.Cols[n] = vals[i]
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
	return out, nil
}

// query2 is a query's columns and its rows, NULL as ddlcorpus.Null.
func query2(ctx context.Context, conn *sql.Conn, query string) (names []string, table [][]string, err error) {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	if names, err = rows.Columns(); err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		vals := make([]sql.NullString, len(names))
		ptrs := make([]any, len(names))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		row := make([]string, len(names))
		for i, v := range vals {
			row[i] = ddlcorpus.Null
			if v.Valid {
				row[i] = v.String
			}
		}
		table = append(table, row)
	}
	return names, table, rows.Err()
}

// readObjects reads what SHOW CREATE writes for each object the readout
// found, which is the text Bytebase's sync stores, and each sequence's one
// row, the only place that holds where a sequence stands: ALTER SEQUENCE ...
// RESTART changes nothing else.
func readObjects(ctx context.Context, conn *sql.Conn, s *ddlcorpus.Snapshot) error {
	type object struct{ relation, stmt, column, db, name string }
	var objs []object
	for name := range s.Rows["schemata"] {
		objs = append(objs, object{"show create database", "SHOW CREATE DATABASE %s", "Create Database", "", name})
	}
	for _, r := range s.Rows["tables"] {
		db, name, _ := strings.Cut(r.Name, ".")
		switch r.Cols["TABLE_TYPE"] {
		case "VIEW":
			objs = append(objs, object{"show create view", "SHOW CREATE VIEW %s", "Create View", db, name})
		case "SEQUENCE":
			objs = append(objs, object{"show create sequence", "SHOW CREATE SEQUENCE %s", "Create Table", db, name},
				object{"sequence row", "SELECT * FROM %s", "", db, name})
		default:
			objs = append(objs, object{"show create table", "SHOW CREATE TABLE %s", "Create Table", db, name})
		}
	}
	seen := map[string]bool{} // a trigger on two events has two rows
	for _, r := range s.Rows["triggers"] {
		p := strings.SplitN(r.Name, ".", 3)
		if len(p) == 3 && !seen[p[0]+"."+p[1]] {
			seen[p[0]+"."+p[1]] = true
			objs = append(objs, object{"show create trigger", "SHOW CREATE TRIGGER %s", "SQL Original Statement", p[0], p[1]})
		}
	}
	for _, r := range s.Rows["routines"] {
		if p := strings.SplitN(r.Name, ".", 3); len(p) == 3 {
			objs = append(objs, object{"show create " + strings.ToLower(p[1]), "SHOW CREATE " + p[1] + " %s", "Create " + titleCase(p[1]), p[0], p[2]})
		}
	}
	for _, r := range s.Rows["events"] {
		if db, name, ok := strings.Cut(r.Name, "."); ok {
			objs = append(objs, object{"show create event", "SHOW CREATE EVENT %s", "Create Event", db, name})
		}
	}
	for _, o := range objs {
		path, ident := o.name, quote(o.name)
		if o.db != "" {
			path, ident = o.db+"."+o.name, quote(o.db)+"."+ident
			// SHOW CREATE VIEW writes a table with its database unless that
			// is the one the session has selected.
			if _, err := conn.ExecContext(ctx, "USE "+quote(o.db)); err != nil {
				return err
			}
		}
		cols, err := showObject(ctx, conn, fmt.Sprintf(o.stmt, ident), o.column)
		if err != nil {
			return err
		}
		if err := s.Add(o.relation, path, &ddlcorpus.Row{Name: path, Cols: cols}); err != nil {
			return err
		}
	}
	return nil
}

func titleCase(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

func quote(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

// showObject runs a statement that answers one row, and returns the column
// named as "text", or, for a sequence's row, every column. An error the
// server answers is the object's text, since a view whose table lost a column
// cannot be shown, and that is a fact.
func showObject(ctx context.Context, conn *sql.Conn, stmt, column string) (map[string]string, error) {
	names, rows, err := query2(ctx, conn, stmt)
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return map[string]string{"text": refusal(me)}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", stmt, err)
	}
	if column == "" && len(rows) != 1 {
		// A table a statement made a sequence of may have held no row.
		return map[string]string{"rows": strconv.Itoa(len(rows))}, nil
	}
	if len(rows) != 1 {
		return nil, fmt.Errorf("%s answers %d rows", stmt, len(rows))
	}
	cols := map[string]string{}
	for i, n := range names {
		switch column {
		case "":
			cols[n] = rows[0][i]
		case n:
			cols["text"] = rows[0][i]
		}
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("%s answers no column %q: %v", stmt, column, names)
	}
	return cols, nil
}
