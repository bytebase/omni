package ddlcorpus

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
)

// ReadoutRevision names how the readout reads; a change to what it reads
// changes every answer, and is recorded on every target.
const ReadoutRevision = 1

// A relation is what the readout reads of one INFORMATION_SCHEMA table: every
// column the server has, less those that change with no statement (times,
// ids, statistics), keyed by the columns that name a row.
type relation struct {
	name     string
	table    string
	schema   string // the column that holds an object's database
	object   string // the column that holds its name
	key      []string
	excluded []string
}

var statsColumns = []string{"TABLE_ROWS", "AVG_ROW_LENGTH", "DATA_LENGTH", "MAX_DATA_LENGTH", "INDEX_LENGTH", "DATA_FREE", "CREATE_TIME", "UPDATE_TIME", "CHECK_TIME", "CHECKSUM"}

// relations are read for one object at a time, and again only when the
// object's definition or the JSON TiDB keeps of it changed (reader.rows):
// reading them for every object takes about 0.4 s.
var relations = []relation{
	{name: "tables", table: "TABLES", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: append([]string{"TABLE_CATALOG", "VERSION", "TIDB_TABLE_ID"}, statsColumns...)},
	{name: "columns", table: "COLUMNS", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "statistics", table: "STATISTICS", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "SEQ_IN_INDEX"}, excluded: []string{"TABLE_CATALOG", "INDEX_SCHEMA", "CARDINALITY"}},
	{name: "tidb_indexes", table: "TIDB_INDEXES", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "KEY_NAME", "SEQ_IN_INDEX"}, excluded: []string{"INDEX_ID"}},
	{name: "table_constraints", table: "TABLE_CONSTRAINTS", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_TYPE", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG"}},
	{name: "key_column_usage", table: "KEY_COLUMN_USAGE", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "ORDINAL_POSITION"}, excluded: []string{"CONSTRAINT_CATALOG", "TABLE_CATALOG"}},
	{name: "referential_constraints", table: "REFERENTIAL_CONSTRAINTS", schema: "CONSTRAINT_SCHEMA", object: "TABLE_NAME",
		key: []string{"CONSTRAINT_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG", "UNIQUE_CONSTRAINT_CATALOG"}},
	// CHECK_CONSTRAINTS holds the same rows with no table to read them by.
	{name: "tidb_check_constraints", table: "TIDB_CHECK_CONSTRAINTS", schema: "CONSTRAINT_SCHEMA", object: "TABLE_NAME",
		key: []string{"CONSTRAINT_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME"}, excluded: []string{"CONSTRAINT_CATALOG", "TABLE_ID"}},
	{name: "views", table: "VIEWS", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME"}, excluded: []string{"TABLE_CATALOG"}},
	{name: "partitions", table: "PARTITIONS", schema: "TABLE_SCHEMA", object: "TABLE_NAME",
		key: []string{"TABLE_SCHEMA", "TABLE_NAME", "PARTITION_NAME"}, excluded: append([]string{"TABLE_CATALOG", "TIDB_PARTITION_ID"}, statsColumns...)},
	{name: "sequences", table: "SEQUENCES", schema: "SEQUENCE_SCHEMA", object: "SEQUENCE_NAME",
		key: []string{"SEQUENCE_SCHEMA", "SEQUENCE_NAME"}, excluded: []string{"TABLE_CATALOG", "SEQUENCE_CATALOG"}},
}

// Relations no object's own rows make up, read whole each time.
var (
	schemata          = relation{name: "schemata", key: []string{"SCHEMA_NAME"}, excluded: []string{"CATALOG_NAME", "SQL_PATH"}}
	placementPolicies = relation{name: "placement_policies", key: []string{"POLICY_NAME"}, excluded: []string{"POLICY_ID", "CATALOG_NAME"}}
)

// viewColumns is the relation of the rows of COLUMNS that are a view's, which
// no other text of the readout says: SHOW CREATE VIEW writes no types.
const viewColumns = "view columns"

// The facts of a row: what an id that changed says of the statement.
const (
	newTableID     = "a new table id"
	newPartitionID = "a new partition id"
)

// systemDatabases are the server's own, in lower case.
var systemDatabases = map[string]bool{"information_schema": true, "performance_schema": true, "metrics_schema": true, "inspection_schema": true, "mysql": true, "sys": true}

// An object is a table, a view or a sequence as one readout found it.
type object struct {
	db, name string
	kind     string // TABLE, VIEW or SEQUENCE, as DROP names it
	create   string // SHOW CREATE's text
	json     string // what TiDB keeps of it, less ids and times
	cached   bool   // ALTER TABLE ... CACHE is on, which refuses a DROP
	id       string
	// partitions are the ids of its partitions, by name.
	partitions map[string]string
	// defaults are the defaults stored on generated columns, by column: an
	// ALTER COLUMN SET DEFAULT stores one that no definition shows.
	defaults map[string]string
}

func (o *object) path() string { return o.db + "." + o.name }

// state is what tells whether the object is as it was.
func (o *object) state() string { return o.kind + "\x00" + o.create + "\x00" + o.json }

// A schema is what one readout found, as a repair compares it with the
// fixture's.
type schema struct {
	databases map[string]string // name -> SHOW CREATE's text
	policies  map[string]string
	objects   map[string]*object // by path
}

// A reader reads a server's schema on a session of its own.
type reader struct {
	srv  *testcontainer.Fresh
	conn *sql.Conn
	// tables are the relations the release has.
	relations []relation
	// rows are an object's INFORMATION_SCHEMA rows, by its path and state.
	// They follow from the state: in the design's probe of 1,842 statements
	// no row changed without it. Every verifyEvery-th read holds that to all
	// rows, read anew.
	rows  map[string][]keyedRow
	reads int
}

// verifyEvery is how often a read holds the rows it kept to the server's.
const verifyEvery = 20

type keyedRow struct {
	relation string
	row      *ddlcorpus.Row
}

func newReader(ctx context.Context, srv *testcontainer.Fresh, conn *sql.Conn) (*reader, error) {
	// An empty sql_mode, as Bytebase's sync reads SHOW CREATE under.
	if _, err := conn.ExecContext(ctx, "SET SESSION sql_mode = ''"); err != nil {
		return nil, err
	}
	have, err := query(ctx, conn, "SELECT UPPER(TABLE_NAME) FROM information_schema.TABLES WHERE LOWER(TABLE_SCHEMA) = 'information_schema'")
	if err != nil {
		return nil, err
	}
	r := &reader{srv: srv, conn: conn, rows: map[string][]keyedRow{}}
	for _, rel := range relations {
		if slices.ContainsFunc(have.rows, func(row []sql.NullString) bool { return row[0].String == rel.table }) {
			r.relations = append(r.relations, rel)
		}
	}
	return r, nil
}

// read reads the schema: SHOW CREATE and the JSON TiDB keeps of everything,
// and the INFORMATION_SCHEMA rows of what is not as an earlier read found it.
func (r *reader) read(ctx context.Context) (*ddlcorpus.Snapshot, *schema, error) {
	now, err := r.objects(ctx)
	if err != nil {
		return nil, nil, err
	}
	snap := ddlcorpus.NewSnapshot()
	if err := r.definitions(ctx, now, snap); err != nil {
		return nil, nil, err
	}
	paths := sortedKeys(now.objects)
	// A view's columns follow from the tables it reads.
	var tables strings.Builder
	for _, p := range paths {
		if o := now.objects[p]; o.kind != "VIEW" {
			tables.WriteString(p + "\x00" + o.state() + "\x00")
		}
	}
	key := func(o *object) string {
		k := o.path() + "\x00" + o.state()
		if o.kind == "VIEW" {
			k += "\x00" + tables.String()
		}
		return k
	}
	var missing []*object
	for _, p := range paths {
		if _, ok := r.rows[key(now.objects[p])]; !ok {
			missing = append(missing, now.objects[p])
		}
	}
	read, err := r.objectRows(ctx, missing)
	if err != nil {
		return nil, nil, err
	}
	for _, o := range missing {
		r.rows[key(o)] = read[o.path()]
	}
	r.reads++
	if r.reads%verifyEvery == 0 {
		var all []*object
		for _, p := range paths {
			all = append(all, now.objects[p])
		}
		fresh, err := r.objectRows(ctx, all)
		if err != nil {
			return nil, nil, err
		}
		for _, o := range all {
			if was, is := rowsText(r.rows[key(o)]), rowsText(fresh[o.path()]); was != is {
				return nil, nil, fmt.Errorf("INFORMATION_SCHEMA's rows of %s changed while its definition did not:\n%s", o.path(), ddlcorpus.LineDiff(was, is))
			}
		}
	}
	for _, p := range paths {
		o := now.objects[p]
		for _, kr := range r.rows[key(o)] {
			row := &ddlcorpus.Row{Name: kr.row.Name, Cols: kr.row.Cols}
			switch kr.relation {
			case "tables":
				row.Facts = map[string]string{newTableID: o.id}
			case "partitions":
				row.Facts = map[string]string{newPartitionID: o.partitions[strings.ToLower(ddlcorpus.LastPart(row.Name))]}
			}
			if err := snap.Add(kr.relation, row.Name, row); err != nil {
				return nil, nil, err
			}
		}
		for col, v := range o.defaults {
			name := p + "." + col
			if err := snap.Add("generated column default", name, &ddlcorpus.Row{Name: name, Cols: map[string]string{"default": v}}); err != nil {
				return nil, nil, err
			}
		}
	}
	return snap, now, nil
}

func rowsText(rows []keyedRow) string {
	var out []string
	for _, kr := range rows {
		var b strings.Builder
		b.WriteString(kr.relation + "  " + kr.row.Name)
		for _, c := range sortedKeys(kr.row.Cols) {
			b.WriteString("  " + c + "=" + kr.row.Cols[c])
		}
		out = append(out, strings.ReplaceAll(b.String(), "\n", `\n`))
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}

// objects lists what the server holds, from the JSON its status port gives of
// each database.
func (r *reader) objects(ctx context.Context) (*schema, error) {
	now := &schema{databases: map[string]string{}, policies: map[string]string{}, objects: map[string]*object{}}
	b, err := r.srv.Get(ctx, "/schema")
	if err != nil {
		return nil, err
	}
	var dbs []struct {
		Name ciName `json:"db_name"`
	}
	if err := json.Unmarshal(b, &dbs); err != nil {
		return nil, fmt.Errorf("GET /schema: %w", err)
	}
	for _, d := range dbs {
		if systemDatabases[d.Name.L] {
			continue
		}
		now.databases[d.Name.O] = ""
		b, err := r.srv.Get(ctx, "/schema/"+url.PathEscape(d.Name.O))
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		var tables []map[string]any
		if err := dec.Decode(&tables); err != nil {
			return nil, fmt.Errorf("GET /schema/%s: %w", d.Name.O, err)
		}
		for _, t := range tables {
			o, err := objectOf(d.Name.O, t)
			if err != nil {
				return nil, err
			}
			now.objects[o.path()] = o
		}
	}
	return now, nil
}

// A ciName is a name as TiDB keeps it: as written, and in lower case.
type ciName struct{ O, L string }

// objectOf reads a table, a view or a sequence from what TiDB keeps of it.
func objectOf(db string, t map[string]any) (*object, error) {
	name, _ := t["name"].(map[string]any)
	o := &object{db: db, kind: "TABLE", id: fmt.Sprint(t["id"]), partitions: map[string]string{}, defaults: map[string]string{}}
	o.name, _ = name["O"].(string)
	if o.name == "" {
		return nil, fmt.Errorf("GET /schema/%s: a table with no name", db)
	}
	if t["view"] != nil {
		o.kind = "VIEW"
	} else if t["sequence"] != nil {
		o.kind = "SEQUENCE"
	}
	o.cached = fmt.Sprint(t["table_cache_status_type"]) == "1"
	if p, ok := t["partition"].(map[string]any); ok {
		defs, _ := p["definitions"].([]any)
		for _, d := range defs {
			d, _ := d.(map[string]any)
			n, _ := d["name"].(map[string]any)
			l, _ := n["L"].(string)
			o.partitions[l] = fmt.Sprint(d["id"])
		}
	}
	cols, _ := t["cols"].([]any)
	for _, c := range cols {
		c, _ := c.(map[string]any)
		n, _ := c["name"].(map[string]any)
		if expr, _ := c["generated_expr_string"].(string); expr != "" && c["default"] != nil {
			o.defaults[fmt.Sprint(n["O"])] = fmt.Sprint(c["default"])
		}
	}
	b, err := json.Marshal(withoutIDs(t))
	o.json = string(b)
	return o, err
}

// withoutIDs is what TiDB keeps of an object less what differs between two
// builds of it.
func withoutIDs(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, y := range x {
			switch k {
			case "id", "db_id", "old_schema_id", "update_timestamp":
			default:
				m[k] = withoutIDs(y)
			}
		}
		return m
	case []any:
		out := make([]any, len(x))
		for i, y := range x {
			out[i] = withoutIDs(y)
		}
		return out
	}
	return v
}

// definitions reads what SHOW CREATE writes for everything now names, and the
// relations of databases and policies.
func (r *reader) definitions(ctx context.Context, now *schema, snap *ddlcorpus.Snapshot) error {
	system := "('" + strings.Join(sortedKeys(systemDatabases), "', '") + "')"
	sets, err := queries(ctx, r.conn,
		"SELECT * FROM information_schema.PLACEMENT_POLICIES",
		"SELECT * FROM information_schema.SCHEMATA WHERE LOWER(SCHEMA_NAME) NOT IN "+system)
	if err != nil {
		return err
	}
	for i, rel := range []relation{placementPolicies, schemata} {
		rows, err := rel.read(sets[i])
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := snap.Add(rel.name, row.row.Name, row.row); err != nil {
				return err
			}
			if rel.name == placementPolicies.name {
				now.policies[row.row.Name] = ""
			}
		}
	}
	var stmts []string
	var keep []func(text string)
	add := func(relation, stmt, path string, set func(text string)) {
		stmts = append(stmts, stmt)
		keep = append(keep, func(text string) {
			set(text)
			snap.Rows[relation] = withRow(snap.Rows[relation], path, text)
		})
	}
	for _, d := range sortedKeys(now.databases) {
		add("show create database", "SHOW CREATE DATABASE "+quote(d), d, func(text string) { now.databases[d] = text })
	}
	for _, p := range sortedKeys(now.policies) {
		add("show create placement policy", "SHOW CREATE PLACEMENT POLICY "+quote(p), p, func(text string) { now.policies[p] = text })
	}
	for _, p := range sortedKeys(now.objects) {
		o := now.objects[p]
		add("show create "+strings.ToLower(o.kind), "SHOW CREATE "+o.kind+" "+quote(o.db)+"."+quote(o.name), p, func(text string) { o.create = text })
	}
	texts, err := showCreates(ctx, r.conn, stmts)
	if err != nil {
		return err
	}
	for i, t := range texts {
		keep[i](t)
	}
	return nil
}

func withRow(rows map[string]*ddlcorpus.Row, path, text string) map[string]*ddlcorpus.Row {
	if rows == nil {
		rows = map[string]*ddlcorpus.Row{}
	}
	rows[path] = &ddlcorpus.Row{Name: path, Cols: map[string]string{"text": text}}
	return rows
}

// showCreates runs SHOW CREATE statements, all in one round trip, and returns
// the text of each. An error the server answers is the object's text, and
// then the statements run one at a time, since it ends the batch.
func showCreates(ctx context.Context, conn *sql.Conn, stmts []string) ([]string, error) {
	text := func(rs *resultSet) string { return rs.rows[0][1].String }
	sets, err := queries(ctx, conn, stmts...)
	var me *gomysql.MySQLError
	if err != nil && !errors.As(err, &me) {
		return nil, err
	}
	out := make([]string, len(stmts))
	for i, s := range stmts {
		if err == nil {
			out[i] = text(sets[i])
			continue
		}
		one, oneErr := queries(ctx, conn, s)
		switch {
		case oneErr == nil:
			out[i] = text(one[0])
		case errors.As(oneErr, &me):
			out[i] = fmt.Sprintf("ERROR %d: %s", me.Number, me.Message)
		default:
			return nil, oneErr
		}
	}
	return out, nil
}

// objectRows reads the INFORMATION_SCHEMA rows of objects, by path.
func (r *reader) objectRows(ctx context.Context, objs []*object) (map[string][]keyedRow, error) {
	out := map[string][]keyedRow{}
	if len(objs) == 0 {
		return out, nil
	}
	dbs, names := map[string]bool{}, map[string]bool{}
	wanted := map[string]*object{}
	for _, o := range objs {
		dbs[sqlString(o.db)], names[sqlString(o.name)] = true, true
		wanted[o.path()] = o
	}
	var stmts []string
	for _, rel := range r.relations {
		stmts = append(stmts, fmt.Sprintf("SELECT * FROM information_schema.%s WHERE %s IN (%s) AND %s IN (%s)", rel.table,
			rel.schema, strings.Join(sortedKeys(dbs), ", "), rel.object, strings.Join(sortedKeys(names), ", ")))
	}
	sets, err := queries(ctx, r.conn, stmts...)
	if err != nil {
		return nil, err
	}
	for i, rel := range r.relations {
		rows, err := rel.read(sets[i])
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			o := wanted[row.object]
			if o == nil {
				continue
			}
			name := rel.name
			if name == "columns" && o.kind == "VIEW" {
				name = viewColumns
			}
			out[row.object] = append(out[row.object], keyedRow{name, row.row})
		}
	}
	return out, nil
}

type relationRow struct {
	object string // the path of the object it is of
	row    *ddlcorpus.Row
}

// read reads a relation's rows from a result. A table that has no partition
// has a row of PARTITIONS with no name, which says nothing.
func (rel relation) read(rs *resultSet) ([]relationRow, error) {
	skip := map[string]bool{}
	for _, c := range rel.excluded {
		skip[c] = true
	}
	var out []relationRow
	for _, vals := range rs.rows {
		row := &ddlcorpus.Row{Cols: map[string]string{}}
		byName := map[string]sql.NullString{}
		for i, n := range rs.cols {
			n = strings.ToUpper(n)
			byName[n] = vals[i]
			if skip[n] {
				continue
			}
			row.Cols[n] = ddlcorpus.Null
			if vals[i].Valid {
				row.Cols[n] = vals[i].String
			}
		}
		if rel.name == "partitions" && !byName["PARTITION_NAME"].Valid {
			continue
		}
		var key []string
		for _, k := range rel.key {
			v, ok := byName[k]
			if !ok {
				return nil, fmt.Errorf("%s has no key column %s", rel.name, k)
			}
			if v.Valid {
				key = append(key, v.String)
			}
			delete(row.Cols, k)
		}
		row.Name = strings.Join(key, ".")
		out = append(out, relationRow{object: byName[rel.schema].String + "." + byName[rel.object].String, row: row})
	}
	return out, nil
}

// A resultSet is what a query returned.
type resultSet struct {
	cols []string
	rows [][]sql.NullString
}

func query(ctx context.Context, conn *sql.Conn, stmt string) (*resultSet, error) {
	sets, err := queries(ctx, conn, stmt)
	if err != nil {
		return nil, err
	}
	return sets[0], nil
}

// queries runs statements in one round trip and returns the result of each.
func queries(ctx context.Context, conn *sql.Conn, stmts ...string) ([]*resultSet, error) {
	if len(stmts) == 0 {
		return nil, nil
	}
	rows, err := conn.QueryContext(ctx, strings.Join(stmts, "; "))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", stmts[0], err)
	}
	defer rows.Close()
	var out []*resultSet
	for {
		rs := &resultSet{}
		if rs.cols, err = rows.Columns(); err != nil {
			return nil, err
		}
		for rows.Next() {
			vals := make([]sql.NullString, len(rs.cols))
			ptrs := make([]any, len(vals))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return nil, err
			}
			rs.rows = append(rs.rows, vals)
		}
		out = append(out, rs)
		if !rows.NextResultSet() {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", stmts[min(len(out), len(stmts)-1)], err)
	}
	if len(out) != len(stmts) {
		return nil, fmt.Errorf("%d statements returned %d results, the first %s", len(stmts), len(out), stmts[0])
	}
	return out, nil
}

func quote(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

// sqlString writes s as a string literal under a sql_mode without
// NO_BACKSLASH_ESCAPES.
func sqlString(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
