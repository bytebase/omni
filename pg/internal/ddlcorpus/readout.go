package ddlcorpus

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// firstUserOID is PostgreSQL's FirstNormalObjectId: every object a user
// creates has an OID at or above it, and every object initdb creates one
// below it.
const firstUserOID = 16384

// skippedCatalogs hold table contents and planner statistics, not schema.
// The shared catalogs other than pg_shdepend are skipped too (sharedSkipped):
// a case in scope writes none of them, which the shared-catalog check
// confirms (shared.go).
var skippedCatalogs = map[string]bool{
	"pg_statistic": true, "pg_statistic_ext_data": true, "pg_largeobject": true,
}

// excludedColumns are physical, depend on history, or are hints that lag
// behind what they describe: DROP INDEX on a table's last index leaves
// relhasindex set until a VACUUM clears it, so the flag says nothing the
// index rows don't, and CREATE INDEX sets it in place, outside the
// transaction. pg_shdepend.dbid is the clone's own OID, which every case
// has another of; only the clone's rows are read.
var excludedColumns = setOf(
	"pg_class.relpages", "pg_class.reltuples", "pg_class.relallvisible",
	"pg_class.relallfrozen", "pg_class.reltoastrelid", "pg_class.relrewrite", "pg_class.relfrozenxid",
	"pg_class.relminmxid", "pg_class.relhasindex", "pg_class.relhasrules", "pg_class.relhastriggers",
	"pg_class.relhassubclass",
	"pg_attribute.attmissingval", "pg_attribute.attisdropped", "pg_attribute.attcacheoff",
	"pg_index.indcheckxmin", "pg_index.indisready", "pg_index.indislive",
	"pg_collation.collversion",
	"pg_shdepend.dbid",
)

// flagColumns are compared but written only as whether they changed: a new
// relfilenode means the relation was rewritten, and its number depends on
// the run.
var flagColumns = map[string]string{
	"pg_class.relfilenode": "rewritten",
}

// excludedKeys are entries of an option list (name=value) that the server
// writes for itself and that differ from run to run, while the rest of the
// list is what users set.
var excludedKeys = map[string][]string{
	// PostgreSQL 18.7 writes pg_attver=<n> into every column's options, a
	// different n on every run of the same statements.
	"pg_attribute.attoptions": {"pg_attver"},
}

// fkTrigger is true of a trigger that implements a foreign key. Not every
// trigger with tgisinternal set is one: on 12 to 14 a row trigger cloned to
// a partition has it set, and a user's constraint trigger has tgconstraint
// set too, with contype t.
const fkTrigger = `(tgconstraint <> 0 AND EXISTS (SELECT 1 FROM pg_catalog.pg_constraint k WHERE k.oid = tgconstraint AND k.contype = 'f'))`

// toastNamespaces are pg_toast and each session's pg_toast_temp_N, where a
// temporary table's TOAST table goes.
const toastNamespaces = `(SELECT oid FROM pg_catalog.pg_namespace WHERE nspname = 'pg_toast' OR nspname ~ '^pg_toast_temp_[0-9]+$')`

// rowFilters drop rows that are PostgreSQL's physical bookkeeping: dropped
// and system columns, TOAST relations, the triggers a foreign key makes,
// and the shared dependencies of other databases.
var rowFilters = map[string]string{
	"pg_attribute": "NOT attisdropped AND attnum > 0",
	"pg_class":     "relnamespace NOT IN " + toastNamespaces,
	"pg_type":      "typnamespace NOT IN " + toastNamespaces,
	"pg_trigger":   "NOT " + fkTrigger,
	"pg_shdepend":  "dbid = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())",
}

// excludedQuery lists the OIDs of the objects the filters drop, so that the
// rows naming them (their pg_depend rows, say) are dropped too.
const excludedQuery = `SELECT oid::text FROM pg_catalog.pg_class WHERE relnamespace IN ` + toastNamespaces + `
	UNION ALL SELECT oid::text FROM pg_catalog.pg_trigger WHERE ` + fkTrigger

// rendered replaces stored parse trees, which hold source locations, with
// the text the server's own deparser writes for them.
type virtual struct{ name, expr, source string }

var rendered = map[string][]virtual{
	"pg_attrdef":           {{"adbin", "pg_get_expr(adbin, adrelid)", "adbin"}},
	"pg_constraint":        {{"conbin", "CASE WHEN conbin IS NULL THEN NULL ELSE pg_get_constraintdef(oid) END", "conbin"}},
	"pg_index":             {{"indexdef", "pg_get_indexdef(indexrelid)", "indexrelid"}},
	"pg_rewrite":           {{"ruledef", "pg_get_ruledef(oid)", "ev_action"}},
	"pg_trigger":           {{"tgqual", "CASE WHEN tgqual IS NULL THEN NULL ELSE pg_get_triggerdef(oid) END", "tgqual"}},
	"pg_policy":            {{"polqual", "pg_get_expr(polqual, polrelid)", "polqual"}, {"polwithcheck", "pg_get_expr(polwithcheck, polrelid)", "polwithcheck"}},
	"pg_class":             {{"relpartbound", "pg_get_expr(relpartbound, oid)", "relpartbound"}},
	"pg_partitioned_table": {{"partkeydef", "pg_get_partkeydef(partrelid)", "partexprs"}},
	"pg_proc": {{"proargdefaults", "CASE WHEN proargdefaults IS NULL THEN NULL ELSE pg_get_function_arguments(oid) END", "proargdefaults"},
		{"prosqlbody", "CASE WHEN prosqlbody IS NULL THEN NULL ELSE pg_get_functiondef(oid) END", "prosqlbody"}},
	"pg_type":            {{"typdefaultbin", "pg_get_expr(typdefaultbin, 0)", "typdefaultbin"}},
	"pg_statistic_ext":   {{"stxexprs", "pg_get_statisticsobjdef(oid)", "stxexprs"}},
	"pg_publication_rel": {{"prqual", "pg_get_expr(prqual, prrelid)", "prqual"}},
}

// derived are compared columns a catalog's row is given from another row.
// The readout leaves TOAST tables out, since their names hold OIDs, so a
// relation's row carries its TOAST table's options (ALTER TABLE … SET
// (toast.…)), read through reltoastrelid, which is itself left out.
var derived = map[string][]virtual{
	"pg_class": {{"reltoastoptions", "(SELECT t.reloptions FROM pg_catalog.pg_class t WHERE t.oid = pg_class.reltoastrelid)::text", "reltoastrelid"}},
}

// objectRefs are (class, object, sub-object) triples, written as the object
// they name.
type objectRef struct{ name, class, obj, sub string }

var objectRefs = map[string][]objectRef{
	"pg_depend":      {{"object", "classid", "objid", "objsubid"}, {"referenced", "refclassid", "refobjid", "refobjsubid"}},
	"pg_shdepend":    {{"object", "classid", "objid", "objsubid"}, {"referenced", "refclassid", "refobjid", "0"}},
	"pg_description": {{"object", "classoid", "objoid", "objsubid"}},
	"pg_init_privs":  {{"object", "classoid", "objoid", "objsubid"}},
	"pg_seclabel":    {{"object", "classoid", "objoid", "objsubid"}},
}

// keys name a row of a catalog without an oid column; a catalog in neither
// list is keyed by every column it compares, and identical rows are counted.
var keys = map[string][]string{
	"pg_attribute": {"attrelid", "attnum"}, "pg_description": {"objoid", "classoid", "objsubid"},
	"pg_inherits": {"inhrelid", "inhseqno"}, "pg_index": {"indexrelid"}, "pg_sequence": {"seqrelid"},
	"pg_partitioned_table": {"partrelid"}, "pg_range": {"rngtypid"}, "pg_foreign_table": {"ftrelid"},
	"pg_aggregate": {"aggfnoid"}, "pg_init_privs": {"objoid", "classoid", "objsubid"},
	// pg_enum has OIDs, which pg_identify_object does not name: its rows
	// are named by their type and label, and keyed by OID still.
	"pg_enum": {"enumtypid", "enumlabel"},
}

// nameDefining are the catalogs whose rows give an object its name: a
// built-in row of one that moves (a renamed built-in) changes how rows that
// name it read without moving them, so the case gets a full read.
var nameDefining = setOf("pg_class", "pg_proc", "pg_type", "pg_namespace", "pg_operator", "pg_collation",
	"pg_opclass", "pg_opfamily", "pg_am", "pg_conversion", "pg_language", "pg_ts_config", "pg_ts_dict",
	"pg_ts_parser", "pg_ts_template", "pg_attribute", "pg_constraint", "pg_extension", "pg_foreign_data_wrapper",
	"pg_foreign_server", "pg_cast", "pg_event_trigger", "pg_publication", "pg_statistic_ext", "pg_trigger",
	"pg_rewrite", "pg_policy", "pg_authid")

func setOf(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

type column struct {
	name    string
	typ     uint32 // atttypid
	virtual bool   // a rendering: shown, not compared
	tree    bool   // a stored parse tree: compared, not shown; its references are shown
	sql     string // the select-list expression, without its alias
	orig    string // the catalog column it reads, for a stored column
}

type catalog struct {
	name       string
	hasOID     bool
	identifies bool // pg_identify_object knows this catalog
	cols       []column
	query      string // every row, rendered
	from       string // the catalog and the filter every query reads it with
	keyCols    []string
	keyExpr    string
	keyQuery   string // every row's key
	userPred   string // true of a row that names a user object
	userQuery  string // the rendered rows that name a user object
}

type row struct {
	key   string            // raw, for matching before and after
	name  string            // what the row is about, for people
	raw   map[string]string // values as the server returned them, normalized
	count int               // identical rows of a catalog with no key
	ref   bool              // the row names a user object
}

// A snapshot is the catalogs' state: how many rows hold each key, and the
// rows rendered, which a fast readout limits to the rows that name a user
// object or moved.
type snapshot struct {
	rows  map[string]map[string]*row // catalog -> key -> row
	keys  map[string]map[string]int  // catalog -> key -> rows holding it
	names map[string]string          // "classid/oid" and bare oid -> "type identity"
}

func newSnapshot() *snapshot {
	return &snapshot{rows: map[string]map[string]*row{}, keys: map[string]map[string]int{}, names: map[string]string{}}
}

func (s *snapshot) has(cat, key string) bool {
	return s.keys[cat][key] > 0
}

// total is how many rows a catalog holds.
func (s *snapshot) total(cat string) int {
	n := 0
	for _, c := range s.keys[cat] {
		n += c
	}
	return n
}

// A reader reads one server's catalogs. Its catalog list and the names of
// built-in objects are the same on every clone of the fixture.
type reader struct {
	cats []*catalog
	db   string // the database being read, written {db}
}

func run(ctx context.Context, c *pgconn.PgConn, sql string) ([]*pgconn.Result, error) {
	return c.Exec(ctx, sql).ReadAll()
}

// loadCatalogs plans the readout of every catalog the server has.
func loadCatalogs(ctx context.Context, pc *pgconn.PgConn) ([]*catalog, error) {
	res, err := run(ctx, pc, `SELECT c.relname, a.attname, a.atttypid FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
		WHERE c.relnamespace = 'pg_catalog'::regnamespace AND c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped
		AND (NOT c.relisshared OR c.relname = 'pg_shdepend')
		ORDER BY c.relname, a.attnum`)
	if err != nil {
		return nil, err
	}
	byName := map[string]*catalog{}
	var cats []*catalog
	for _, r := range res[0].Rows {
		name, col := string(r[0]), string(r[1])
		if skippedCatalogs[name] {
			continue
		}
		c := byName[name]
		if c == nil {
			c = &catalog{name: name}
			byName[name] = c
			cats = append(cats, c)
		}
		typ, _ := strconv.ParseUint(string(r[2]), 10, 32)
		if col == "oid" {
			c.hasOID = true
		}
		c.cols = append(c.cols, column{name: col, typ: uint32(typ)})
	}
	for _, c := range cats {
		if c.hasOID {
			// Asked of no object, so that a catalog the fixture leaves
			// empty (pg_enum) answers too: one pg_identify_object does not
			// know fails with "unrecognized object class" (12) or
			// "unsupported object class", and one it knows finds nothing
			// or fails a cache lookup.
			_, err := run(ctx, pc, fmt.Sprintf("SELECT pg_identify_object('pg_catalog.%s'::regclass, 0, 0)", c.name))
			c.identifies = err == nil || !strings.Contains(err.Error(), "object class")
		}
		has := map[string]bool{}
		for _, col := range c.cols {
			has[col.name] = true
		}
		var sel []string
		var cols []column
		for _, v := range rendered[c.name] {
			if !has[v.source] {
				continue // not in this release
			}
			sel = append(sel, v.expr+" AS "+v.name+"_text")
			cols = append(cols, column{name: v.name + "_text", virtual: true, sql: v.expr})
		}
		for _, ref := range objectRefs[c.name] {
			expr := fmt.Sprintf("CASE WHEN %s = 0 THEN NULL ELSE (SELECT i.type || ' ' || coalesce(i.identity, '?') FROM pg_identify_object(%s, %s, %s) i) END",
				ref.class, ref.class, ref.obj, ref.sub)
			sel = append(sel, expr+" AS "+ref.name)
			cols = append(cols, column{name: ref.name, virtual: true, sql: expr})
		}
		for _, col := range c.cols {
			col.sql, col.orig = col.name+"::text", col.name
			switch col.typ {
			case 194: // pg_node_tree
				col.tree = true
			case 24: // regproc: read as the OID, so that a rename reads as one
				col.sql = col.name + "::oid::text"
			}
			if drop := excludedKeys[c.name+"."+col.name]; len(drop) > 0 {
				col.sql = fmt.Sprintf("(SELECT array_agg(o ORDER BY n) FROM unnest(%s) WITH ORDINALITY u(o, n) WHERE split_part(o, '=', 1) <> ALL (ARRAY['%s']))::text",
					col.name, strings.Join(drop, "', '"))
			}
			sel = append(sel, col.sql+" AS "+col.name)
			cols = append(cols, col)
		}
		for _, d := range derived[c.name] {
			if has[d.source] {
				sel = append(sel, d.expr+" AS "+d.name)
				cols = append(cols, column{name: d.name, sql: d.expr})
			}
		}
		c.cols = cols
		c.plan(sel)
	}
	return cats, nil
}

// plan writes a catalog's queries.
func (c *catalog) plan(sel []string) {
	where := ""
	if f, ok := rowFilters[c.name]; ok {
		where = " WHERE " + f
	}
	from := " FROM pg_catalog." + c.name
	c.from = from + where
	c.query = "SELECT " + strings.Join(sel, ", ") + from + where
	switch {
	case c.hasOID:
		c.keyCols = []string{"oid"}
	case keys[c.name] != nil:
		c.keyCols = keys[c.name]
	default:
		for _, col := range c.cols {
			if !col.virtual && !excludedColumns[c.name+"."+col.name] {
				c.keyCols = append(c.keyCols, col.name)
			}
		}
	}
	byName := map[string]column{}
	for _, col := range c.cols {
		byName[col.name] = col
	}
	var kp []string
	for _, k := range c.keyCols {
		kp = append(kp, "coalesce("+byName[k].sql+", '∅')")
	}
	c.keyExpr = "concat_ws('|', " + strings.Join(kp, ", ") + ")"
	c.keyQuery = "SELECT " + c.keyExpr + from + where

	// A row names a user object when any OID it stores, or any role in an
	// ACL it stores, is one a user made.
	var refs []string
	for _, col := range c.cols {
		if col.virtual || col.orig == "" || excludedColumns[c.name+"."+col.orig] {
			continue
		}
		switch col.typ {
		case 26: // oid
			refs = append(refs, fmt.Sprintf("%s >= %d", col.orig, firstUserOID))
		case 24: // regproc
			refs = append(refs, fmt.Sprintf("%s::oid >= %d", col.orig, firstUserOID))
		case 30: // oidvector
			refs = append(refs, fmt.Sprintf("EXISTS (SELECT 1 FROM unnest(%s::oid[]) u WHERE u >= %d)", col.orig, firstUserOID))
		case 1028: // oid[]
			refs = append(refs, fmt.Sprintf("EXISTS (SELECT 1 FROM unnest(%s) u WHERE u >= %d)", col.orig, firstUserOID))
		case 1034: // aclitem[]
			refs = append(refs, fmt.Sprintf("EXISTS (SELECT 1 FROM aclexplode(%s) a WHERE a.grantee >= %d OR a.grantor >= %d)", col.orig, firstUserOID, firstUserOID))
		}
	}
	c.userPred = "false"
	if len(refs) > 0 {
		c.userPred = "(" + strings.Join(refs, " OR ") + ")"
	}
	c.userQuery = c.query + c.and() + c.userPred
}

// and joins a condition onto query, which may already filter its rows.
func (c *catalog) and() string {
	if _, ok := rowFilters[c.name]; ok {
		return " AND "
	}
	return " WHERE "
}

func (c *catalog) column(name string) (column, bool) {
	for _, col := range c.cols {
		if col.name == name {
			return col, true
		}
	}
	return column{}, false
}

// normalizers write what depends on the run as what it means.
var (
	internalTrigger = regexp.MustCompile(`\b([A-Za-z]+_ConstraintTrigger_(?:[ac]_)?)[0-9]+\b`)
	tempSchema      = regexp.MustCompile(`\bpg_(toast_)?temp_[0-9]+\b`)
)

func (rd *reader) normalize(v string) string {
	if strings.Contains(v, "_ConstraintTrigger_") {
		v = internalTrigger.ReplaceAllString(v, "${1}#")
	}
	if strings.Contains(v, "_temp_") {
		v = tempSchema.ReplaceAllString(v, "pg_${1}temp")
	}
	if rd.db != "" && strings.Contains(v, rd.db) {
		v = strings.ReplaceAll(v, rd.db, "{db}")
	}
	return v
}

func (rd *reader) parseRow(c *catalog, r [][]byte, excluded map[string]bool, names map[string]string) *row {
	rw := &row{raw: map[string]string{}, count: 1}
	for i, col := range c.cols {
		v := "∅"
		if r[i] != nil {
			v = rd.normalize(string(r[i]))
		}
		rw.raw[col.name] = v
		if col.typ == 26 || col.typ == 30 || col.typ == 1028 || col.typ == 24 {
			for _, o := range oidsIn(v) {
				if excluded[o] && !excludedColumns[c.name+"."+col.name] {
					return nil
				}
				if atoi(o) >= firstUserOID {
					rw.ref = true
				}
			}
		}
	}
	for _, ref := range objectRefs[c.name] {
		if excluded[rw.raw[ref.obj]] {
			return nil
		}
	}
	var kp []string
	for _, k := range c.keyCols {
		kp = append(kp, rw.raw[k])
	}
	rw.key = strings.Join(kp, "|")
	rw.name = displayName(c, rw, names)
	return rw
}

// displayName is what a row is about, for its header.
func displayName(c *catalog, rw *row, names map[string]string) string {
	if c.name == "pg_trigger" && rw.raw["tgisinternal"] == "true" && rw.raw["tgconstraint"] != "0" {
		return "internal trigger of " + nameIn(names, "pg_constraint", rw.raw["tgconstraint"]) + " " + rw.raw["tgtype"]
	}
	if c.hasOID && c.identifies {
		return nameIn(names, c.name, rw.raw["oid"])
	}
	if refs := objectRefs[c.name]; len(refs) > 0 {
		var shown []string
		for _, ref := range refs {
			shown = append(shown, rw.raw[ref.name])
		}
		name := strings.Join(shown, " → ")
		if c.name == "pg_depend" || c.name == "pg_shdepend" {
			name += " (" + rw.raw["deptype"] + ")"
		}
		return name
	}
	if ks, ok := keys[c.name]; ok {
		name := nameIn(names, catalogRefs[c.name+"."+ks[0]], rw.raw[ks[0]])
		switch {
		case c.name == "pg_attribute":
			name += " column " + rw.raw["attname"]
		case len(ks) > 1:
			var rest []string
			for _, k := range ks[1:] {
				rest = append(rest, rw.raw[k])
			}
			name += " " + strings.Join(rest, " ")
		}
		return name
	}
	// A catalog with no key, or with OIDs pg_identify_object does not name
	// (pg_enum): name the row by every value it compares but its own OID,
	// with OIDs written as the objects they name.
	var parts []string
	for _, col := range c.cols {
		if col.name != "oid" && !col.virtual && !col.tree && !excludedColumns[c.name+"."+col.name] {
			parts = append(parts, col.name+"="+showValue(names, c, rw, col.name))
		}
	}
	return strings.Join(parts, " ")
}

func oidsIn(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool { return r < '0' || r > '9' })
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func nameOf(names map[string]string, oid string) string {
	if oid == "0" || oid == "∅" {
		return "-"
	}
	if n, ok := names[oid]; ok {
		return n
	}
	return "#" + oid
}

// nameIn names an OID within a catalog: built-in objects of different
// catalogs share OIDs (catalogRefs), so a name read from another catalog
// would be another object's. An OID of no known catalog takes any name.
func nameIn(names map[string]string, cat, oid string) string {
	if cat != "" {
		if n, ok := names[cat+":"+oid]; ok {
			return n
		}
	}
	return nameOf(names, oid)
}

// setName records an object's name under its OID, and under its catalog
// and OID (nameIn).
func (s *snapshot) setName(cat, oid, name string) {
	s.names[oid] = name
	s.names[cat+":"+oid] = name
}

// oidOfName is the OID of a key of snapshot.names.
func oidOfName(k string) string {
	if i := strings.LastIndexByte(k, ':'); i >= 0 {
		return k[i+1:]
	}
	return k
}

// showValue writes a value, with OIDs replaced by the objects they name.
func showValue(names map[string]string, c *catalog, rw *row, name string) string {
	v := rw.raw[name]
	col, _ := c.column(name)
	switch col.typ {
	case 26, 30, 1028, 24:
	default:
		return v
	}
	cat := catalogRefs[c.name+"."+name]
	ids := oidsIn(v)
	if len(ids) == 1 && ids[0] == v {
		return nameIn(names, cat, v)
	}
	var out []string
	for _, o := range ids {
		out = append(out, nameIn(names, cat, o))
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// roleNames names the roles, which the shared catalog pg_authid holds and
// the readout does not read: the fixture's owners have other OIDs on the
// second recording's server, which spends OIDs first.
const roleNames = "SELECT x.oid::text, i.type || ' ' || coalesce(i.identity, '?') FROM pg_catalog.pg_authid x, pg_identify_object('pg_catalog.pg_authid'::regclass, x.oid, 0) i"

// identify is the query that names the objects of a catalog with OIDs.
func identify(c *catalog, where string) string {
	return fmt.Sprintf("SELECT x.oid::text, i.type || ' ' || coalesce(i.identity, '?') FROM pg_catalog.%s x, pg_identify_object('pg_catalog.%s'::regclass, x.oid, 0) i%s", c.name, c.name, where)
}

// fullReadout renders every row of every catalog and names every object.
func (rd *reader) fullReadout(ctx context.Context, pc *pgconn.PgConn) (*snapshot, error) {
	s := newSnapshot()
	res, err := run(ctx, pc, excludedQuery)
	if err != nil {
		return nil, err
	}
	excluded := map[string]bool{}
	for _, r := range res[0].Rows {
		excluded[string(r[0])] = true
	}
	qs := []string{roleNames}
	var named []*catalog
	for _, c := range rd.cats {
		if c.identifies {
			named = append(named, c)
			qs = append(qs, identify(c, ""))
		}
	}
	res, err = batch(ctx, pc, "names", qs)
	if err != nil {
		return nil, err
	}
	for i, rs := range res {
		cat := "pg_authid"
		if i > 0 {
			cat = named[i-1].name
		}
		for _, r := range rs.Rows {
			s.setName(cat, string(r[0]), rd.normalize(string(r[1])))
		}
	}
	qs = qs[:0]
	for _, c := range rd.cats {
		qs = append(qs, c.query)
	}
	res, err = batch(ctx, pc, "rows", qs)
	if err != nil {
		return nil, err
	}
	for i, c := range rd.cats {
		rd.collect(s, c, res[i].Rows, excluded)
	}
	if err := rd.readKeys(ctx, pc, s, rd.cats); err != nil {
		return nil, err
	}
	// A fast readout tells the rows it read from those it carries over by
	// key, so a row's key, which parseRow writes from the values, is the
	// one the key query writes.
	for _, c := range rd.cats {
		for k := range s.rows[c.name] {
			if !s.has(c.name, k) {
				return nil, fmt.Errorf("%s: a row reads as key %q, which the key query does not write", c.name, k)
			}
		}
	}
	return s, rd.readSequences(ctx, pc, s)
}

// readKeys counts the rows that hold each key of the catalogs into s.
func (rd *reader) readKeys(ctx context.Context, pc *pgconn.PgConn, s *snapshot, cats []*catalog) error {
	var qs []string
	for _, c := range cats {
		qs = append(qs, c.keyQuery)
	}
	res, err := batch(ctx, pc, "keys", qs)
	if err != nil {
		return err
	}
	for i, c := range cats {
		ks := map[string]int{}
		for _, r := range res[i].Rows {
			ks[string(r[0])]++
		}
		s.keys[c.name] = ks
	}
	return nil
}

// collect parses a catalog's rows into s, counting identical rows of a
// catalog with no key.
func (rd *reader) collect(s *snapshot, c *catalog, rows [][][]byte, excluded map[string]bool) {
	m := map[string]*row{}
	for _, r := range rows {
		rw := rd.parseRow(c, r, excluded, s.names)
		if rw == nil {
			continue
		}
		if have, ok := m[rw.key]; ok {
			have.count++
			continue
		}
		m[rw.key] = rw
	}
	s.rows[c.name] = m
}

// sequenceCatalog is the state of every user sequence, which no catalog
// holds and Bytebase syncs.
const sequenceCatalog = "sequence state"

func (rd *reader) readSequences(ctx context.Context, pc *pgconn.PgConn, s *snapshot) error {
	res, err := run(ctx, pc, fmt.Sprintf("SELECT oid::text, oid::regclass::text FROM pg_catalog.pg_class WHERE relkind = 'S' AND oid >= %d ORDER BY 1", firstUserOID))
	if err != nil {
		return err
	}
	m := map[string]*row{}
	s.rows[sequenceCatalog] = m
	s.keys[sequenceCatalog] = map[string]int{}
	if len(res[0].Rows) == 0 {
		return nil
	}
	var qs []string
	for _, r := range res[0].Rows {
		qs = append(qs, fmt.Sprintf("SELECT %s, last_value::text, is_called::text FROM %s", quoteLiteral(string(r[0])), string(r[1])))
	}
	got, err := run(ctx, pc, strings.Join(qs, " UNION ALL "))
	if err != nil {
		return err
	}
	for _, r := range got[0].Rows {
		oid := string(r[0])
		m[oid] = &row{key: oid, name: nameIn(s.names, "pg_class", oid), count: 1, ref: true,
			raw: map[string]string{"last_value": string(r[1]), "is_called": string(r[2])}}
		s.keys[sequenceCatalog][oid] = 1
	}
	return nil
}

// batch runs the queries as one simple-protocol round trip.
func batch(ctx context.Context, pc *pgconn.PgConn, label string, queries []string) ([]*pgconn.Result, error) {
	if len(queries) == 0 {
		return nil, nil
	}
	res, err := run(ctx, pc, strings.Join(queries, ";\n"))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", label, err)
	}
	return res, nil
}

// XidMark is where a case's next statement begins: the snapshot's xmax,
// which every transaction ID assigned after it is at or above, and every
// transaction that committed before it is below. Each case runs on its own
// clone, which no other session writes and autovacuum leaves alone, so the
// rows of the clone's catalogs whose xmin is at or above the mark are the
// ones the statements since wrote, and only those.
func xidMark(ctx context.Context, pc *pgconn.PgConn) (int64, error) {
	res, err := run(ctx, pc, "SELECT txid_snapshot_xmax(txid_current_snapshot())::text")
	if err != nil {
		return 0, err
	}
	x, err := strconv.ParseInt(string(res[0].Rows[0][0]), 10, 64)
	if err != nil {
		return 0, err
	}
	// A fresh server's first epoch: xmin, 32 bits wide, compares with the
	// mark as a number.
	if x >= 1<<31 {
		return 0, fmt.Errorf("transaction ID %d is past the first epoch's half; xmin no longer orders rows", x)
	}
	return x, nil
}

// fastReadout reads the state after statements against before, the state
// at mark (xidMark), which holds every row rendered. A statement that
// writes a row writes a new version of it, so the rows whose xmin is at or
// above the mark are the ones that are new or changed; the catalogs'
// in-place updates (index_update_stats, create_toast_table,
// vac_update_relstats on 12 to 18) write only excluded columns. Each
// catalog's row count tells whether a row went away: when the rows below
// the mark are as many as before less those a new version replaced, none
// did, and otherwise the catalog's keys are read in full. It renders the
// rows that are new or changed and the rows that name a user object, which
// a rename elsewhere can change without writing them, and fills in the
// rest from before. A built-in row that moved in a catalog that names
// objects gets the case a full read instead.
func (rd *reader) fastReadout(ctx context.Context, pc *pgconn.PgConn, before *snapshot, mark int64) (*snapshot, error) {
	s := newSnapshot()
	for k, v := range before.names {
		// Built-in objects, and roles: a case in scope makes none (D1).
		if atoi(oidOfName(k)) < firstUserOID || strings.HasPrefix(v, "role ") {
			s.names[k] = v
		}
	}
	qs := []string{excludedQuery}
	for _, c := range rd.cats {
		qs = append(qs, fmt.Sprintf("SELECT 'n', count(*)::text%s UNION ALL SELECT 'w', %s%s%sxmin::text::bigint >= %d",
			c.from, c.keyExpr, c.from, c.and(), mark))
	}
	var named []*catalog
	for _, c := range rd.cats {
		if c.identifies {
			named = append(named, c)
			qs = append(qs, identify(c, fmt.Sprintf(" WHERE x.oid >= %d", firstUserOID)))
		}
	}
	res, err := batch(ctx, pc, "probe", qs)
	if err != nil {
		return nil, err
	}
	excluded := map[string]bool{}
	for _, r := range res[0].Rows {
		excluded[string(r[0])] = true
	}
	written := map[string]map[string]int{} // catalog -> key -> new row versions
	var unsure []*catalog
	for i, c := range rd.cats {
		count, w := 0, map[string]int{}
		nw := 0
		for _, r := range res[1+i].Rows {
			if string(r[0]) == "n" {
				count = atoi(string(r[1]))
				continue
			}
			w[string(r[1])]++
			nw++
		}
		written[c.name] = w
		// A keyed catalog holds one row per key, so a new version of a key
		// it held replaced that row; a catalog with no key cannot tell a new
		// version from an identical new row, so none is taken to replace.
		keyed := c.hasOID || len(keys[c.name]) > 0
		replaced := 0
		if keyed {
			for k := range w {
				if before.has(c.name, k) {
					replaced++
				}
			}
		}
		if count-nw != before.total(c.name)-replaced {
			unsure = append(unsure, c)
			continue
		}
		ks := map[string]int{}
		for k, n := range before.keys[c.name] {
			ks[k] = n
		}
		for k, n := range w {
			if keyed {
				ks[k] = n
			} else {
				ks[k] += n
			}
		}
		s.keys[c.name] = ks
	}
	if err := rd.readKeys(ctx, pc, s, unsure); err != nil {
		return nil, err
	}
	// The keys to render again: those with a new version, and those that
	// more or fewer rows hold than before.
	moved := map[string][]string{}
	for _, c := range rd.cats {
		for k, n := range s.keys[c.name] {
			if written[c.name][k] > 0 || n != before.keys[c.name][k] {
				moved[c.name] = append(moved[c.name], k)
			}
		}
		sort.Strings(moved[c.name])
	}
	for _, c := range named {
		for _, k := range moved[c.name] {
			if nameDefining[c.name] && atoi(k) < firstUserOID && before.has(c.name, k) {
				return rd.fullReadout(ctx, pc)
			}
		}
	}
	for i, c := range named {
		for _, r := range res[1+len(rd.cats)+i].Rows {
			s.setName(c.name, string(r[0]), rd.normalize(string(r[1])))
		}
	}
	qs = qs[:0]
	for _, c := range rd.cats {
		q := c.userQuery
		if ks := moved[c.name]; len(ks) > 0 {
			q = c.query + c.and() + fmt.Sprintf("(%s IN (%s) OR %s)", c.keyExpr, quoteList(ks), c.userPred)
		}
		qs = append(qs, q)
	}
	res, err = batch(ctx, pc, "rows", qs)
	if err != nil {
		return nil, err
	}
	for i, c := range rd.cats {
		rd.collect(s, c, res[i].Rows, excluded)
		// The built-in rows that did not move are as before.
		for k, br := range before.rows[c.name] {
			if _, ok := s.rows[c.name][k]; ok || br.ref {
				continue
			}
			if n, ok := s.keys[c.name][k]; ok && n == before.keys[c.name][k] && written[c.name][k] == 0 {
				s.rows[c.name][k] = br
			}
		}
	}
	return s, rd.readSequences(ctx, pc, s)
}

func quoteList(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = quoteLiteral(x)
	}
	return strings.Join(q, ", ")
}

func quoteLiteral(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// pinPath sets the session's search_path to its default for a readout and
// returns the value it had. pg_get_viewdef, pg_get_expr and the rest
// qualify a name by whether the path reaches it, so under a case's own
// path (the name-resolution mutation's SET search_path = rel) every view,
// default and statistics object of that schema would read as changed.
func pinPath(ctx context.Context, pc *pgconn.PgConn) (string, error) {
	res, err := run(ctx, pc, "SELECT pg_catalog.current_setting('search_path'), pg_catalog.set_config('search_path', reset_val, false) FROM pg_catalog.pg_settings WHERE name = 'search_path'")
	if err != nil {
		return "", err
	}
	if len(res) == 0 || len(res[0].Rows) != 1 {
		return "", fmt.Errorf("reading search_path: no row")
	}
	return string(res[0].Rows[0][0]), nil
}

// restorePath gives the session back the search_path pinPath found.
func restorePath(ctx context.Context, pc *pgconn.PgConn, path string) error {
	_, err := run(ctx, pc, "SELECT pg_catalog.set_config('search_path', "+quoteLiteral(path)+", false)")
	return err
}

// sortedKeys returns a map's keys in order.
func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
