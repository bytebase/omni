package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// dumpNullPartition is the directory name Hive gives a partition whose value is
// null. The server refuses both statements that would state it — the literal
// value (error 10111) and dt=null (error 10248) — so a dump leaves such a
// partition out, and TestDumpGaps holds the loss.
const dumpNullPartition = "__HIVE_DEFAULT_PARTITION__"

// dumpKind is what the server says an object is, which supplies its label and
// whether creating it resolves another object.
type dumpKind int

const (
	dumpTable dumpKind = iota
	dumpView
	dumpMaterializedView
)

// label names the object in the section heading the dump writes.
func (k dumpKind) label() string {
	switch k {
	case dumpView:
		return "View"
	case dumpMaterializedView:
		return "Materialized view"
	default:
		return "Table"
	}
}

// dumpObject is one object a dump writes: the name the server lists, the
// statements that recreate it, any foreign key constraints deferred until all
// tables exist, and the objects of the same database that creating it resolves,
// which orders them.
type dumpObject struct {
	kind    dumpKind
	name    string
	stmts   []string
	fkStmts []string
	reads   []string
}

// Dump writes the database's DDL as the server states it. The metadata is not
// rendered and does not narrow the dump: DESCRIBE FORMATTED reports a table's
// type, columns, row count and partitions but not the row format, the input and
// output formats, the serde properties, the storage handler, the skew or bucket
// definition, or the table properties, so a synced schema cannot be turned back
// into HiveQL. SHOW CREATE TABLE states all of those, and DESCRIBE FORMATTED
// states what it leaves out — a view's or materialized view's query, column
// comments and table properties, whether a table is managed, and each
// partition's location and storage — so the dump reads both. The caller creates
// the database; the dump carries the objects in it, in an order that replays.
func (d *Driver) Dump(ctx context.Context, out io.Writer, _ *metadatapb.DatabaseSchemaMetadata) error {
	objects, err := d.dumpObjects(ctx, d.databaseNameOrDefault())
	if err != nil {
		return err
	}
	ordered := orderDumpObjects(objects)
	fksEmitted := false
	emitFKs := func() error {
		if fksEmitted {
			return nil
		}
		fksEmitted = true
		for _, o := range ordered {
			if len(o.fkStmts) == 0 {
				continue
			}
			if _, err := fmt.Fprintf(out, "--\n-- Foreign key constraints for %s\n--\n", quoteBacktick(o.name)); err != nil {
				return err
			}
			for _, stmt := range o.fkStmts {
				if _, err := fmt.Fprintf(out, "%s;\n\n", stmt); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, o := range ordered {
		if o.kind != dumpTable {
			if err := emitFKs(); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(out, "--\n-- %s structure for %s\n--\n", o.kind.label(), quoteBacktick(o.name)); err != nil {
			return err
		}
		for _, stmt := range o.stmts {
			if _, err := fmt.Fprintf(out, "%s;\n\n", stmt); err != nil {
				return err
			}
		}
	}
	return emitFKs()
}

// dumpObjects reads the database's objects and the statements that recreate
// each.
func (d *Driver) dumpObjects(ctx context.Context, database string) ([]*dumpObject, error) {
	names, err := d.dumpNames(ctx, database)
	if err != nil {
		return nil, err
	}
	objects := make([]*dumpObject, len(names))
	if err := driver.ForEach(ctx, len(names), d.parallel, func(ctx context.Context, i int) error {
		var err error
		objects[i], err = d.dumpObject(ctx, database, names[i])
		return err
	}); err != nil {
		return nil, err
	}

	// Creating a view resolves its query, so each view is read for the views it
	// resolves. Nothing else needs reading: a table resolves nothing, and a
	// materialized view comes after every table and view, which is all it can
	// read.
	all := make(map[string]bool, len(objects))
	for _, o := range objects {
		all[o.name] = true
	}
	if err := driver.ForEach(ctx, len(objects), d.parallel, func(ctx context.Context, i int) error {
		o := objects[i]
		if o.kind != dumpView {
			return nil
		}
		reads, err := d.dumpReads(ctx, database, o.name, all)
		if err != nil {
			// Hive answers a view whose source is gone with an error here: the
			// statement it states is still the view's, so the dump carries it,
			// ordered by name like any definition the server cannot place. A
			// call that was cancelled or timed out is not that view.
			if ctx.Err() != nil {
				return err
			}
			return nil
		}
		o.reads = reads
		return nil
	}); err != nil {
		return nil, err
	}
	return objects, nil
}

// dumpObject returns what recreates one object: the statement SHOW CREATE TABLE
// states, or the one DESCRIBE FORMATTED completes it to, plus any partition,
// storage, property, and constraint statements needed to restore it faithfully.
func (d *Driver) dumpObject(ctx context.Context, database, name string) (*dumpObject, error) {
	info, err := d.getTableInfo(ctx, name, database)
	if err != nil {
		return nil, fmt.Errorf("failed to describe table %s's type: %w", name, err)
	}
	// Every statement the dump writes qualifies the object with the database,
	// and Hive stores a database name in lower case whatever case it was
	// created with: the statements that complete a CREATE name the database the
	// way DESCRIBE FORMATTED does, so that the dump spells it one way.
	if info.database != "" {
		database = info.database
	}
	object := &dumpObject{name: name}
	switch info.tableType {
	case "VIRTUAL_VIEW":
		object.kind = dumpView
		stmt, err := d.dumpStatement(ctx, database, name)
		if err != nil {
			return nil, err
		}
		stmt = dumpViewStatement(database, name, stmt, info.colMetadatas)
		object.stmts = []string{stmt}
		// SHOW CREATE TABLE states a view's query with no comment or table
		// properties: ALTER VIEW ... SET TBLPROPERTIES restores both.
		if props := dumpViewProperties(info.params, info.comment); props != "" {
			object.stmts = append(object.stmts, "ALTER VIEW "+quoteBacktick(database)+"."+quoteBacktick(name)+
				" SET TBLPROPERTIES("+props+")")
		}
	case "MATERIALIZED_VIEW":
		// SHOW CREATE TABLE states a materialized view as a plain CREATE TABLE:
		// its comment and storage, and not the query it materializes. Its
		// clauses are the ones CREATE MATERIALIZED VIEW takes, in that order,
		// but for the column list it refuses; DESCRIBE FORMATTED states the
		// query with every identifier quoted, which is the text a replay takes.
		//
		// Hive refuses CREATE MATERIALIZED VIEW without DISABLE REWRITE when a
		// table the view reads is not transactional, and the metadata carries no
		// field for the flag DESCRIBE FORMATTED states, so the dump writes
		// DISABLE REWRITE for every materialized view.
		stmt, err := d.dumpStatement(ctx, database, name)
		if err != nil {
			return nil, err
		}
		clauses, err := dumpClauseStart(stmt)
		if err != nil {
			return nil, fmt.Errorf("materialized view %s: %w", name, err)
		}
		query := dumpMaterializedViewQuery(info.viewDef, info.expandedViewDef, dumpStatesPartitions(stmt))
		if query == "" {
			return nil, fmt.Errorf("materialized view %s: DESCRIBE FORMATTED states no query", name)
		}
		materialized, err := dumpMaterializedViewClauses(stmt[clauses:])
		if err != nil {
			return nil, fmt.Errorf("materialized view %s: %w", name, err)
		}
		object.kind = dumpMaterializedView
		object.stmts = []string{
			"CREATE MATERIALIZED VIEW " + quoteBacktick(database) + "." + quoteBacktick(name) +
				" DISABLE REWRITE" + materialized + "\nAS " + query,
		}
	case "MANAGED_TABLE":
		object.kind = dumpTable
		raw, err := d.dumpStatement(ctx, database, name)
		if err != nil {
			return nil, err
		}
		createStmt, localAlters, fkAlters := dumpSplitTableStatements(raw)
		object.stmts = append(object.stmts, createStmt)
		// SHOW CREATE TABLE states a managed table as a CREATE TABLE with no
		// clause that makes one: with strict managed tables off, Hive 4 stores a
		// CREATE TABLE as an external table, so the stated CREATE alone restores
		// the table external, and only the ALTER stores it managed.
		object.stmts = append(object.stmts,
			"ALTER TABLE "+quoteBacktick(database)+"."+quoteBacktick(name)+" SET TBLPROPERTIES('EXTERNAL'='FALSE')")
		// The statement declares the partitions, which DESCRIBE FORMATTED
		// states only under a setting a session can turn off.
		if dumpStatesPartitions(createStmt) {
			partitions, err := d.dumpPartitions(ctx, database, name, info.storage)
			if err != nil {
				return nil, err
			}
			object.stmts = append(object.stmts, partitions...)
		}
		object.stmts = append(object.stmts, localAlters...)
		object.fkStmts = fkAlters
	default:
		object.kind = dumpTable
		raw, err := d.dumpStatement(ctx, database, name)
		if err != nil {
			return nil, err
		}
		createStmt, localAlters, fkAlters := dumpSplitTableStatements(raw)
		object.stmts = append(object.stmts, createStmt)
		if dumpStatesPartitions(createStmt) {
			partitions, err := d.dumpPartitions(ctx, database, name, info.storage)
			if err != nil {
				return nil, err
			}
			object.stmts = append(object.stmts, partitions...)
		}
		object.stmts = append(object.stmts, localAlters...)
		object.fkStmts = fkAlters
	}
	return object, nil
}

// dumpViewSystemParams are the table parameters Hive manages on a view itself,
// which a dump does not restate in ALTER VIEW ... SET TBLPROPERTIES.
var dumpViewSystemParams = map[string]bool{
	"bucketing_version":     true,
	"transient_lastDdlTime": true,
	"last_modified_by":      true,
	"last_modified_time":    true,
	"COLUMN_STATS_ACCURATE": true,
	"numFiles":              true,
	"numRows":               true,
	"rawDataSize":           true,
	"totalSize":             true,
	"numPartitions":         true,
}

// dumpViewProperties formats a view's comment and user-defined table parameters
// for ALTER VIEW ... SET TBLPROPERTIES(...), sorted by key.
func dumpViewProperties(params map[string]string, comment string) string {
	props := make(map[string]string)
	for key, val := range params {
		if dumpViewSystemParams[key] {
			continue
		}
		props[key] = val
	}
	if comment != "" {
		if _, ok := props["comment"]; !ok {
			props["comment"] = comment
		}
	}
	if len(props) == 0 {
		return ""
	}
	keys := make([]string, 0, len(props))
	for key := range props {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, dumpString(key)+"="+dumpString(props[key]))
	}
	return strings.Join(pairs, ", ")
}

// dumpViewStatement returns the CREATE VIEW statement for a view. When any
// column carries a comment — which SHOW CREATE TABLE omits — it restores the
// column list with its comments and unwraps Hive's outer column-alias
// projection so a restored view dumps back to the same statement.
func dumpViewStatement(database, name, stmt string, columns []*metadatapb.ColumnMetadata) string {
	hasComment := false
	for _, col := range columns {
		if col.Comment != "" {
			hasComment = true
			break
		}
	}
	if !hasComment {
		return stmt
	}
	query, ok := dumpViewQuery(stmt)
	if !ok {
		return stmt
	}
	if inner := dumpQueryInProjection(query); inner != "" {
		query = inner
	}
	cols := make([]string, 0, len(columns))
	for _, col := range columns {
		entry := quoteBacktick(col.Name)
		if col.Comment != "" {
			entry += " COMMENT " + dumpString(dumpUnescapeDescribed(col.Comment))
		}
		cols = append(cols, entry)
	}
	return "CREATE VIEW " + quoteBacktick(database) + "." + quoteBacktick(name) +
		" (" + strings.Join(cols, ", ") + ") AS " + query
}

// dumpViewQuery returns the query text after the top-level AS keyword of a
// stated CREATE VIEW statement.
func dumpViewQuery(stmt string) (string, bool) {
	for i := 0; i < len(stmt); i++ {
		switch stmt[i] {
		case '`', '\'', '"':
			end, err := dumpQuotedEnd(stmt, i)
			if err != nil {
				return "", false
			}
			i = end
		default:
			if i > 0 && isDumpSpace(stmt[i-1]) && strings.HasPrefix(stmt[i:], "AS") &&
				i+2 < len(stmt) && isDumpSpace(stmt[i+2]) {
				return strings.TrimSpace(stmt[i+2:]), true
			}
		}
	}
	return "", false
}

func isDumpSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// dumpSplitTableStatements splits a SHOW CREATE TABLE answer into its CREATE
// TABLE statement, its local constraint ALTER TABLE statements (PRIMARY KEY,
// UNIQUE, NOT NULL), and its FOREIGN KEY ALTER TABLE statements. Hive 4 appends
// constraint ALTER TABLE lines after TBLPROPERTIES (...) without terminating
// the CREATE TABLE with a semicolon.
func dumpSplitTableStatements(raw string) (createStmt string, localAlters, fkAlters []string) {
	var splits []int
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '`', '\'', '"':
			end, err := dumpQuotedEnd(raw, i)
			if err != nil {
				return strings.TrimSuffix(strings.TrimSpace(raw), ";"), nil, nil
			}
			i = end
		case '\n':
			if strings.HasPrefix(raw[i+1:], "ALTER TABLE ") {
				splits = append(splits, i+1)
			}
		}
	}
	if len(splits) == 0 {
		return strings.TrimSuffix(strings.TrimSpace(raw), ";"), nil, nil
	}
	createStmt = strings.TrimSuffix(strings.TrimSpace(raw[:splits[0]]), ";")
	for idx, start := range splits {
		end := len(raw)
		if idx+1 < len(splits) {
			end = splits[idx+1]
		}
		stmt := strings.TrimSuffix(strings.TrimSpace(raw[start:end]), ";")
		if stmt == "" {
			continue
		}
		if _, ok := dumpKeyword(stmt, "FOREIGN KEY"); ok {
			fkAlters = append(fkAlters, stmt)
		} else {
			localAlters = append(localAlters, stmt)
		}
	}
	sort.Strings(localAlters)
	sort.Strings(fkAlters)
	return createStmt, localAlters, fkAlters
}

// dumpClauseStart returns the index in a stated CREATE TABLE of the first
// clause after the column list. A name, a type and a comment may each hold a
// parenthesis, so the list opens at the first parenthesis outside a quoted
// identifier or literal and ends at the one that closes it.
func dumpClauseStart(stmt string) (int, error) {
	depth := 0
	for i := 0; i < len(stmt); i++ {
		switch stmt[i] {
		case '`', '\'', '"':
			end, err := dumpQuotedEnd(stmt, i)
			if err != nil {
				return 0, fmt.Errorf("the stated CREATE TABLE has an %w", err)
			}
			i = end
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1, nil
			}
			if depth < 0 {
				return 0, fmt.Errorf("the stated CREATE TABLE has a parenthesis before its column list")
			}
		}
	}
	return 0, fmt.Errorf("the stated CREATE TABLE has no end to its column list")
}

// dumpQuotedEnd returns the index of the character that ends the quoted
// identifier or literal opening at start.
func dumpQuotedEnd(stmt string, start int) (int, error) {
	switch stmt[start] {
	case '`':
		// Hive spells an identifier's own backquote as two.
		for i := start + 1; i < len(stmt); i++ {
			if stmt[i] != '`' {
				continue
			}
			if i+1 < len(stmt) && stmt[i+1] == '`' {
				i++
				continue
			}
			return i, nil
		}
		return 0, fmt.Errorf("unterminated identifier")
	case '\'', '"':
		// A backslash escapes the character after it, a quote included, and
		// Hive reads a double-quoted literal as a string too.
		for i := start + 1; i < len(stmt); i++ {
			if stmt[i] == '\\' {
				i++
				continue
			}
			if stmt[i] == stmt[start] {
				return i, nil
			}
		}
		return 0, fmt.Errorf("unterminated literal")
	}
	return start, nil
}

// dumpStatesPartitions reports whether a stated CREATE TABLE declares
// partitions. The clause is in the statement, where a session cannot hide it:
// DESCRIBE FORMATTED states a table's partition columns only while
// hive.display.partition.cols.separately is on.
func dumpStatesPartitions(stmt string) bool {
	_, ok := dumpKeyword(stmt, "PARTITIONED BY")
	return ok
}

// dumpKeyword returns where stmt states keyword outside a quoted identifier or
// literal, which a comment or a name may spell.
func dumpKeyword(stmt, keyword string) (int, bool) {
	for i := 0; i < len(stmt); i++ {
		switch stmt[i] {
		case '`', '\'', '"':
			end, err := dumpQuotedEnd(stmt, i)
			if err != nil {
				return 0, false
			}
			i = end
		default:
			if strings.HasPrefix(stmt[i:], keyword) {
				return i, true
			}
		}
	}
	return 0, false
}

// dumpMaterializedViewQuery returns the text a CREATE MATERIALIZED VIEW replays
// as its query. Hive states it two ways: the text the view was created with,
// and an expansion that writes every table and column with its qualifier and
// backquotes and, for a partitioned view, wraps the query in the projection
// Hive reads the partitions through. Replaying the expansion of a partitioned
// view would nest that projection, and replaying the text the server states
// loses a name whose backquotes its normalisation dropped, so the expansion
// stands without its projection where it states such a name.
func dumpMaterializedViewQuery(original, expanded string, partitioned bool) string {
	if !partitioned {
		return expanded
	}
	inner := dumpQueryInProjection(expanded)
	if inner == "" {
		return original
	}
	if original == "" || dumpStatesQuotedName(inner) {
		return inner
	}
	return original
}

// dumpQueryInProjection returns the query an expanded definition wraps in
// Hive's partition projection: the text inside the parenthesis its FROM opens,
// and "" when the definition is not a projection over the query.
func dumpQueryInProjection(expanded string) string {
	text := strings.TrimSpace(expanded)
	if !strings.HasPrefix(strings.ToUpper(text), "SELECT ") {
		return ""
	}
	var open, close int
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '`', '\'', '"':
			end, err := dumpQuotedEnd(text, i)
			if err != nil {
				return ""
			}
			i = end
		case '(':
			if depth == 0 {
				if open != 0 {
					return ""
				}
				open = i
			}
			depth++
		case ')':
			depth--
			if depth < 0 {
				return ""
			}
			if depth == 0 {
				close = i
			}
		}
	}
	if close == 0 || !strings.HasSuffix(strings.TrimSpace(text[:open]), "FROM") {
		return ""
	}
	if !dumpStatesAlias(strings.TrimSpace(text[close+1:])) {
		return ""
	}
	return strings.TrimSpace(text[open+1 : close])
}

// dumpStatesAlias reports whether text is the one name a projection states
// after the query it wraps: the view's own name, quoted or not.
func dumpStatesAlias(text string) bool {
	if text == "" {
		return false
	}
	if text[0] == '`' {
		end, err := dumpQuotedEnd(text, 0)
		return err == nil && end == len(text)-1
	}
	return !strings.ContainsAny(text, "`'() \t\n")
}

// dumpStatesQuotedName reports whether text states a backquoted name Hive
// cannot read plain, which is the name a statement's own text may have lost the
// backquotes of.
func dumpStatesQuotedName(text string) bool {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '`':
			end, err := dumpQuotedEnd(text, i)
			if err != nil {
				return true
			}
			if !dumpPlainName(text[i+1 : end]) {
				return true
			}
			i = end
		case '\'', '"':
			// A literal states no name, whatever it holds.
			end, err := dumpQuotedEnd(text, i)
			if err != nil {
				return true
			}
			i = end
		}
	}
	return false
}

// dumpPlainName reports whether name is one Hive reads without backquotes: its
// identifier begins with a letter or a digit and holds letters, digits and
// underscores, and its lexer reads digits alone as the number they spell rather
// than as a name.
func dumpPlainName(name string) bool {
	if name == "" || dumpReservedWords[strings.ToUpper(name)] {
		return false
	}
	digit := func(c byte) bool { return '0' <= c && c <= '9' }
	if !dumpNameLetter(name[0]) && !digit(name[0]) {
		return false
	}
	for i := 0; i < len(name); i++ {
		if c := name[i]; !dumpNameLetter(c) && !digit(c) && c != '_' {
			return false
		}
	}
	return !dumpDigits(name)
}

// dumpNameLetter reports whether c is a letter a name holds.
func dumpNameLetter(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// dumpDigits reports whether text is the digits alone a number is.
func dumpDigits(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || '9' < text[i] {
			return false
		}
	}
	return text != ""
}

// dumpReservedWords are the names Hive reads as keywords, so that a statement
// naming a column or another object by one of them has to state it backquoted.
// The list is Hive's documented reserved words; a name it holds more than Hive
// does only puts the expansion of a partitioned view's query in the dump, which
// is a query Hive stated and reads back.
var dumpReservedWords = map[string]bool{
	"ADD": true, "ADMIN": true, "AFTER": true, "ALL": true, "ALTER": true, "ANALYZE": true,
	"ANALYZER": true, "AND": true, "ANY": true, "ARCHIVE": true, "ARRAY": true, "AS": true,
	"ASC": true, "AUTHORIZATION": true, "BEFORE": true, "BETWEEN": true, "BIGINT": true,
	"BINARY": true, "BOOLEAN": true, "BOTH": true, "BUCKET": true, "BUCKETS": true,
	"BY": true, "CACHE": true, "CASCADE": true, "CASE": true, "CAST": true, "CHANGE": true,
	"CHAR": true, "CLUSTER": true, "CLUSTERED": true, "CLUSTERSTATUS": true,
	"COLLECTION": true, "COLUMN": true, "COLUMNS": true, "COMMENT": true, "COMMIT": true,
	"COMPACT": true, "COMPACTIONS": true, "COMPUTE": true, "CONCATENATE": true,
	"CONSTRAINT": true, "CONTINUE": true, "CREATE": true, "CROSS": true, "CUBE": true,
	"CURRENT": true, "CURRENT_DATE": true, "CURRENT_TIMESTAMP": true, "CURSOR": true,
	"DATA": true, "DATABASE": true, "DATABASES": true, "DATE": true, "DATETIME": true,
	"DBPROPERTIES": true, "DECIMAL": true, "DECLARE": true, "DEFAULT": true,
	"DEFERRED": true, "DELETE": true, "DELIMITED": true, "DESC": true, "DESCRIBE": true,
	"DICTIONARY": true, "DIRECTORIES": true, "DIRECTORY": true, "DISABLE": true,
	"DISTINCT": true, "DISTRIBUTE": true, "DIV": true, "DOUBLE": true, "DROP": true,
	"ENABLE": true, "ESCAPED": true, "EXCEPTION": true, "EXCHANGE": true,
	"EXCLUSIVE": true, "EXISTS": true, "EXPLAIN": true, "EXPORT": true, "EXTENDED": true,
	"EXTERNAL": true, "EXTRACT": true, "FALSE": true, "FETCH": true, "FIELDS": true,
	"FILEFORMAT": true, "FIRST": true, "FLOAT": true, "FOLLOWING": true, "FOR": true,
	"FOREIGN": true, "FORMAT": true, "FORMATTED": true, "FROM": true, "FULL": true,
	"FUNCTION": true, "FUNCTIONS": true, "GRANT": true, "GROUP": true, "GROUPING": true,
	"HAVING": true, "IF": true, "IGNORE": true, "IMPORT": true, "IN": true, "INDEX": true,
	"INDEXES": true, "INNER": true, "INPATH": true, "INPUTDRIVER": true,
	"INPUTFORMAT": true, "INSERT": true, "INT": true, "INTERSECT": true, "INTERVAL": true,
	"INTO": true, "IS": true, "ITEMS": true, "JOIN": true, "KEYS": true, "LATERAL": true,
	"LEFT": true, "LIKE": true, "LIMIT": true, "LINES": true, "LOAD": true, "LOCAL": true,
	"LOCATION": true, "LOCK": true, "LOCKS": true, "LOGICAL": true, "LONG": true,
	"MACRO": true, "MAP": true, "MATCHED": true, "MERGE": true, "MINUS": true,
	"MSCK": true, "NAMESPACE": true, "NAMESPACES": true, "NATURAL": true, "NOT": true,
	"NO_DROP": true, "NULL": true, "OF": true, "OFFLINE": true, "OFFSET": true, "ON": true,
	"ONLY": true, "OPTION": true, "OR": true, "ORDER": true, "OUT": true, "OUTER": true,
	"OUTPUTDRIVER": true, "OUTPUTFORMAT": true, "OVER": true, "OVERWRITE": true,
	"OWNER": true, "PARTIALSCAN": true, "PARTITION": true, "PARTITIONED": true,
	"PARTITIONS": true, "PERCENT": true, "PRECEDING": true, "PRESERVE": true,
	"PRIMARY": true, "PROCEDURE": true, "RANGE": true, "READONLY": true, "REDUCE": true,
	"REFERENCES": true, "REGEXP": true, "RELOAD": true, "RENAME": true, "REPAIR": true,
	"REPEATABLE": true, "REPLACE": true, "REPLICATION": true, "RESTRICT": true,
	"REVOKE": true, "RIGHT": true, "RLIKE": true, "ROLE": true, "ROLES": true,
	"ROLLBACK": true, "ROLLUP": true, "ROW": true, "ROWS": true, "SELECT": true,
	"SEMI": true, "SERDE": true, "SERDEPROPERTIES": true, "SERIALIZABLE": true,
	"SET": true, "SETS": true, "SHOW": true, "SMALLINT": true, "START": true,
	"STATISTICS": true, "STATUS": true, "STORED": true, "STRING": true, "STRUCT": true,
	"TABLE": true, "TABLES": true, "TABLESAMPLE": true, "TEMPORARY": true,
	"TERMINATED": true, "THAN": true, "THEN": true, "TIMESTAMP": true, "TINYINT": true,
	"TO": true, "TRANSACTION": true, "TRANSACTIONS": true, "TRANSFORM": true,
	"TRIGGER": true, "TRUE": true, "TRUNCATE": true, "UNBOUNDED": true, "UNION": true,
	"UNIQUEJOIN": true, "UPDATE": true, "USER": true, "USING": true,
	"UTC_TMESTAMP": true, "VALUES": true, "VARCHAR": true, "VIEWS": true, "WINDOW": true,
	"WITH": true, "WORK": true, "WRITE": true, "YEAR": true, "ZONE": true,
}

// dumpMaterializedViewClauses rewrites the clauses a stated CREATE TABLE holds
// after its column list into the ones CREATE MATERIALIZED VIEW takes: the
// partition clause names its columns without their types, as PARTITIONED ON.
func dumpMaterializedViewClauses(clauses string) (string, error) {
	at, ok := dumpKeyword(clauses, "PARTITIONED BY")
	if !ok {
		return clauses, nil
	}
	open := strings.IndexByte(clauses[at:], '(')
	if open < 0 {
		return "", fmt.Errorf("the stated PARTITIONED BY has no column list")
	}
	open += at
	end, err := dumpClauseStart(clauses[open:])
	if err != nil {
		return "", err
	}
	names, err := dumpPartitionColumnNames(clauses[open+1 : open+end-1])
	if err != nil {
		return "", err
	}
	return clauses[:at] + "PARTITIONED ON (" + strings.Join(names, ", ") + ")" + clauses[open+end:], nil
}

// dumpPartitionColumnNames reads the names a stated PARTITIONED BY clause lists,
// which CREATE MATERIALIZED VIEW takes without their types.
func dumpPartitionColumnNames(columns string) ([]string, error) {
	var names []string
	var element strings.Builder
	depth := 0
	add := func() error {
		text := strings.TrimSpace(element.String())
		element.Reset()
		if text == "" {
			return nil
		}
		name, err := dumpColumnName(text)
		if err != nil {
			return err
		}
		names = append(names, name)
		return nil
	}
	for i := 0; i < len(columns); i++ {
		switch columns[i] {
		case '`', '\'', '"':
			end, err := dumpQuotedEnd(columns, i)
			if err != nil {
				return nil, err
			}
			element.WriteString(columns[i : end+1])
			i = end
		case '(':
			depth++
			element.WriteByte(columns[i])
		case ')':
			depth--
			element.WriteByte(columns[i])
		case ',':
			if depth != 0 {
				element.WriteByte(columns[i])
				continue
			}
			if err := add(); err != nil {
				return nil, err
			}
		default:
			element.WriteByte(columns[i])
		}
	}
	if err := add(); err != nil {
		return nil, err
	}
	return names, nil
}

// dumpColumnName reads the name a stated partition column begins with.
func dumpColumnName(column string) (string, error) {
	if strings.HasPrefix(column, "`") {
		end, err := dumpQuotedEnd(column, 0)
		if err != nil {
			return "", err
		}
		return column[:end+1], nil
	}
	if end := strings.IndexAny(column, " \t\n"); end >= 0 {
		return column[:end], nil
	}
	return column, nil
}

// dumpString renders s as a Hive string literal. Hive concatenates adjacent
// literals rather than failing on them, so doubling a quote would lose it; the
// backslash escapes the characters that would otherwise end the literal or the
// line it is on, which the splitter cuts a statement at.
func dumpString(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	escaped = strings.ReplaceAll(escaped, "\r", `\r`)
	escaped = strings.ReplaceAll(escaped, "\n", `\n`)
	escaped = strings.ReplaceAll(escaped, "\t", `\t`)
	return "'" + escaped + "'"
}

// dumpNames returns the database's object names, in name order. Every name SHOW
// TABLES answers is an object to dump: Hive 4 parses no CREATE INDEX, so no name
// is one of Hive's own index tables.
func (d *Driver) dumpNames(ctx context.Context, database string) ([]string, error) {
	query := "SHOW TABLES IN " + quoteBacktick(database)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("%s: %w", query, err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	sort.Strings(names)
	return names, nil
}

// dumpStatement returns the statement SHOW CREATE TABLE states for one object,
// without its terminating semicolon. Hive states it in one row; a server that
// states it a line per row is joined back into one statement.
func (d *Driver) dumpStatement(ctx context.Context, database, name string) (string, error) {
	query := "SHOW CREATE TABLE " + quoteBacktick(database) + "." + quoteBacktick(name)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return "", fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line sql.NullString
		if err := rows.Scan(&line); err != nil {
			return "", fmt.Errorf("%s: %w", query, err)
		}
		if line.String != "" {
			lines = append(lines, line.String)
		}
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("%s: %w", query, err)
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("%s: no statement", query)
	}
	return strings.TrimSuffix(strings.TrimSpace(strings.Join(lines, "\n")), ";"), nil
}

// dumpPartitions states a partitioned table's partitions: the names SHOW
// PARTITIONS answers carry the values, and DESCRIBE FORMATTED carries the
// location and storage each one lives with. A partition whose value is null has
// no statement the server takes and is left out; a partition with its own
// file format or SerDe properties emits ALTER TABLE ... PARTITION (...)
// statements after ADD PARTITION; one with an un-alterable storage layout fails
// the dump rather than coming back under the table's layout.
func (d *Driver) dumpPartitions(ctx context.Context, database, name string, table dumpStorage) ([]string, error) {
	query := "SHOW PARTITIONS " + quoteBacktick(database) + "." + quoteBacktick(name)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var partition string
		if err := rows.Scan(&partition); err != nil {
			return nil, fmt.Errorf("%s: %w", query, err)
		}
		names = append(names, partition)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}

	stmts := make([][]string, len(names))
	if err := driver.ForEach(ctx, len(names), d.parallel, func(ctx context.Context, i int) error {
		spec, ok := dumpPartitionSpec(names[i])
		if !ok {
			return nil
		}
		location, storage, err := d.dumpPartition(ctx, database, name, spec)
		if err != nil {
			return err
		}
		stmts[i], err = dumpPartitionStatements(database, name, names[i], spec, location, table, storage)
		return err
	}); err != nil {
		return nil, err
	}
	return slices.Concat(stmts...), nil
}

// dumpPartitionStatements states one partition where it lives, followed by any
// ALTER TABLE ... PARTITION (...) statements needed to restore a per-partition
// file format, SerDe, or SerDe properties. A partition whose storage layout
// (such as bucketing or skew) differs from the table's still fails rather than
// silently coming back under the table's layout.
func dumpPartitionStatements(database, name, partition, spec, location string, table, storage dumpStorage) ([]string, error) {
	if diff := dumpStorageLayoutDiff(table, storage); diff != "" {
		return nil, fmt.Errorf("partition %s of %s.%s states its own %s, which ADD PARTITION does not carry",
			partition, database, name, diff)
	}
	tableRef := quoteBacktick(database) + "." + quoteBacktick(name)
	stmts := []string{
		"ALTER TABLE " + tableRef + " ADD PARTITION (" + spec + ") LOCATION " + dumpString(location),
	}
	if storage.serde != table.serde || storage.inputFormat != table.inputFormat || storage.outputFormat != table.outputFormat {
		if storage.inputFormat == "" || storage.outputFormat == "" {
			return nil, fmt.Errorf("partition %s of %s.%s states incomplete file format (%q, %q)",
				partition, database, name, storage.inputFormat, storage.outputFormat)
		}
		fmtStmt := "ALTER TABLE " + tableRef + " PARTITION (" + spec + ") SET FILEFORMAT INPUTFORMAT " +
			dumpString(storage.inputFormat) + " OUTPUTFORMAT " + dumpString(storage.outputFormat)
		if storage.serde != "" {
			fmtStmt += " SERDE " + dumpString(storage.serde)
		}
		stmts = append(stmts, fmtStmt)
	}
	var unsetKeys, setPairs []string
	for _, key := range dumpStorageKeys(table.params, storage.params) {
		tv, inTable := table.params[key]
		pv, inPart := storage.params[key]
		switch {
		case inTable && !inPart:
			unsetKeys = append(unsetKeys, dumpString(key))
		case inPart && (!inTable || pv != tv):
			setPairs = append(setPairs, dumpString(key)+"="+dumpString(pv))
		}
	}
	if len(unsetKeys) > 0 {
		stmts = append(stmts, "ALTER TABLE "+tableRef+" PARTITION ("+spec+") UNSET SERDEPROPERTIES ("+strings.Join(unsetKeys, ", ")+")")
	}
	if len(setPairs) > 0 {
		stmts = append(stmts, "ALTER TABLE "+tableRef+" PARTITION ("+spec+") SET SERDEPROPERTIES ("+strings.Join(setPairs, ", ")+")")
	}
	return stmts, nil
}

// dumpPartition reads the location a partition lives at, which DESCRIBE
// FORMATTED states for the partition and not for the table, and the storage it
// reads its files with.
func (d *Driver) dumpPartition(ctx context.Context, database, name, spec string) (string, dumpStorage, error) {
	query := "DESCRIBE FORMATTED " + quoteBacktick(database) + "." + quoteBacktick(name) + " PARTITION (" + spec + ")"
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return "", dumpStorage{}, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var reader dumpStorageReader
	location := ""
	// storage is whether the rows have reached the section that states how the
	// partition reads its files, which is the last one the describe states.
	storage := false
	for rows.Next() {
		var colName, dataType, comment sql.NullString
		if err := rows.Scan(&colName, &dataType, &comment); err != nil {
			return "", dumpStorage{}, fmt.Errorf("%s: %w", query, err)
		}
		label := strings.TrimSpace(colName.String)
		if label == "Location:" {
			location = strings.TrimSpace(dataType.String)
			continue
		}
		switch {
		case strings.HasPrefix(label, "# Storage Information"):
			storage = true
			continue
		case strings.HasPrefix(label, "#"):
			storage = false
			continue
		}
		if !storage {
			continue
		}
		reader.read(label, strings.TrimSpace(dataType.String), strings.TrimSpace(comment.String))
	}
	if err := rows.Err(); err != nil {
		return "", dumpStorage{}, fmt.Errorf("%s: %w", query, err)
	}
	if location == "" {
		return "", dumpStorage{}, fmt.Errorf("%s: no location", query)
	}
	return location, reader.storage, nil
}

// dumpStorage is what DESCRIBE FORMATTED states about an object's storage: the
// classes Hive reads and writes its files with, and the parameters the serde
// takes, such as the delimiter a text table splits on.
type dumpStorage struct {
	serde        string
	inputFormat  string
	outputFormat string
	// layout is every other value the section states about how the files sit
	// there, such as whether the table is skewed or bucketed, which a restore
	// states for the table alone.
	layout map[string]string
	params map[string]string
}

// dumpStorageReader reads the rows of a DESCRIBE FORMATTED storage section into
// a dumpStorage.
type dumpStorageReader struct {
	storage dumpStorage
	// params is whether the rows have reached the parameters' heading, after
	// which a row whose label is empty states one.
	params bool
}

// read reads one row's cells and reports whether the row belonged to the
// section.
func (r *dumpStorageReader) read(colName, dataType, comment string) bool {
	switch {
	case strings.HasPrefix(colName, "Storage Desc Params:"):
		r.params = true
		return true
	case r.params && colName == "" && dataType != "":
		if r.storage.params == nil {
			r.storage.params = map[string]string{}
		}
		r.storage.params[dumpUnescapeDescribed(dataType)] = dumpUnescapeDescribed(comment)
		return true
	}
	switch colName {
	case "SerDe Library:":
		r.storage.serde = dataType
	case "InputFormat:":
		r.storage.inputFormat = dataType
	case "OutputFormat:":
		r.storage.outputFormat = dataType
	case "":
		// A blank row states nothing.
	default:
		if r.storage.layout == nil {
			r.storage.layout = map[string]string{}
		}
		r.storage.layout[colName] = dataType
	}
	return true
}

// dumpStorageLayoutDiff names what a partition's storage layout (bucketing,
// skew, compression, subdirectories) states that the table's does not, and is
// "" when both share the same layout.
func dumpStorageLayoutDiff(table, partition dumpStorage) string {
	var differ []string
	for _, key := range dumpStorageKeys(table.layout, partition.layout) {
		if partition.layout[key] != table.layout[key] {
			differ = append(differ, strings.TrimSuffix(key, ":")+" "+partition.layout[key])
		}
	}
	return strings.Join(differ, ", ")
}

// dumpStorageDiff names what a partition's storage states that the table's does
// not, and is "" when the partition reads its files as the table does.
func dumpStorageDiff(table, partition dumpStorage) string {
	var differ []string
	if partition.serde != table.serde {
		differ = append(differ, "SerDe Library "+partition.serde)
	}
	if partition.inputFormat != table.inputFormat {
		differ = append(differ, "InputFormat "+partition.inputFormat)
	}
	if partition.outputFormat != table.outputFormat {
		differ = append(differ, "OutputFormat "+partition.outputFormat)
	}
	if layout := dumpStorageLayoutDiff(table, partition); layout != "" {
		differ = append(differ, layout)
	}
	for _, key := range dumpStorageKeys(table.params, partition.params) {
		if partition.params[key] != table.params[key] {
			differ = append(differ, fmt.Sprintf("SerDe property %q=%q", key, partition.params[key]))
		}
	}
	return strings.Join(differ, ", ")
}

// dumpStorageKeys returns the keys two of the section's maps state, in order.
func dumpStorageKeys(table, partition map[string]string) []string {
	keys := make([]string, 0, len(table)+len(partition))
	seen := make(map[string]bool, len(table)+len(partition))
	for _, stated := range []map[string]string{table, partition} {
		for key := range stated {
			if seen[key] {
				continue
			}
			seen[key] = true
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// dumpPartitionSpec renders a partition name as the specification ADD PARTITION
// takes, and false for a partition whose value is null. Hive names a partition
// by its directory: each level states a column and its value, which Hive
// escapes so that neither the separator nor the level's end can appear in a
// value.
func dumpPartitionSpec(partition string) (string, bool) {
	var pairs []string
	for _, level := range strings.Split(partition, "/") {
		column, value, ok := strings.Cut(level, "=")
		if !ok {
			return "", false
		}
		column, value = dumpUnescape(column), dumpUnescape(value)
		if value == dumpNullPartition {
			return "", false
		}
		pairs = append(pairs, quoteBacktick(column)+"="+dumpString(value))
	}
	return strings.Join(pairs, ", "), true
}

// dumpUnescape reads a value Hive escaped for a directory name. A percent sign
// is escaped too, so every %XX is the character it spells.
func dumpUnescape(value string) string {
	if !strings.Contains(value, "%") {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '%' && i+2 < len(value) {
			if code, err := strconv.ParseUint(value[i+1:i+3], 16, 8); err == nil {
				b.WriteByte(byte(code))
				i += 2
				continue
			}
		}
		b.WriteByte(value[i])
	}
	return b.String()
}

// dumpUnescapeDescribed reads a value DESCRIBE FORMATTED renders: the formatter
// escapes a parameter Java's way, so a quote comes back as \" and a backslash
// as \\, which is not the value that was stored.
func dumpUnescapeDescribed(value string) string {
	if !strings.Contains(value, `\`) {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' || i+1 == len(value) {
			b.WriteByte(value[i])
			continue
		}
		i++
		switch value[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case '\\', '\'', '"':
			b.WriteByte(value[i])
		default:
			b.WriteByte('\\')
			b.WriteByte(value[i])
		}
	}
	return b.String()
}

// orderDumpObjects puts the objects in the order a restore replays them. Tables
// resolve nothing, so they come first in name order; a view follows the views it
// resolves; and a materialized view comes last, in name order. Hive refuses a
// view or a materialized view whose definition reads a materialized view (error
// 40000, "View definition references materialized view"), and EXPLAIN
// DEPENDENCY answers a materialized view's own name and not the tables behind
// it — so a materialized view resolves tables and views alone, and every table
// and view is already there.
func orderDumpObjects(objects []*dumpObject) []*dumpObject {
	var tables, views, materializedViews []*dumpObject
	for _, o := range objects {
		switch o.kind {
		case dumpView:
			views = append(views, o)
		case dumpMaterializedView:
			materializedViews = append(materializedViews, o)
		default:
			tables = append(tables, o)
		}
	}
	return append(append(sortDumpObjects(tables), orderDumpViews(views)...), sortDumpObjects(materializedViews)...)
}

// orderDumpViews puts the views in the order a restore replays them: each view
// after every view in its database that creating it resolves. Hive resolves a
// view's query when it creates the view and states no dependency anywhere, so
// the order comes from the statements.
func orderDumpViews(views []*dumpObject) []*dumpObject {
	pending := sortDumpObjects(views)
	names := make(map[string]bool, len(pending))
	for _, o := range pending {
		names[o.name] = true
	}
	emitted := make(map[string]bool, len(pending))
	ordered := make([]*dumpObject, 0, len(pending))
	for len(pending) > 0 {
		progress := false
		for i := 0; i < len(pending); {
			ready := true
			for _, read := range pending[i].reads {
				if names[read] && !emitted[read] {
					ready = false
					break
				}
			}
			if !ready {
				i++
				continue
			}
			ordered = append(ordered, pending[i])
			emitted[pending[i].name] = true
			pending = append(pending[:i], pending[i+1:]...)
			progress = true
		}
		if progress {
			continue
		}
		// A reference cycle cannot exist on the server, which refuses the
		// creation that would close it; were one found anyway, the remaining
		// objects are written in name order so the dump still carries them.
		ordered = append(ordered, pending[0])
		emitted[pending[0].name] = true
		pending = pending[1:]
	}
	return ordered
}

func sortDumpObjects(objects []*dumpObject) []*dumpObject {
	sorted := append([]*dumpObject(nil), objects...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].name < sorted[j].name })
	return sorted
}

// dumpReads returns the objects in names that creating o resolves, as the
// server states them: the objects of this database that the query reaches,
// which is what EXPLAIN DEPENDENCY names. The statement Hive renders cannot be
// read for this: a qualified column of a table aliased with the database's name
// is spelled like a reference to another view, and so is a name inside a string
// literal.
func (d *Driver) dumpReads(ctx context.Context, database, name string, names map[string]bool) ([]string, error) {
	query := "EXPLAIN DEPENDENCY SELECT * FROM " + quoteBacktick(database) + "." + quoteBacktick(name)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var dependencies dumpDependencies
	if rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, fmt.Errorf("%s: %w", query, err)
		}
		if err := json.Unmarshal([]byte(text), &dependencies); err != nil {
			return nil, fmt.Errorf("%s: %w", query, err)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}

	// Hive states each table as database@table, in whatever case it was created,
	// and the list holds everything the query reaches, through an object in
	// another database included. Only this database's objects order the dump,
	// and every one the query reaches has to be there before it.
	var reads []string
	for _, table := range dependencies.InputTables {
		readDatabase, readName, ok := strings.Cut(table.Name, "@")
		if !ok || !strings.EqualFold(readDatabase, database) || readName == name || !names[readName] {
			continue
		}
		reads = append(reads, readName)
	}
	sort.Strings(reads)
	return reads, nil
}

// dumpDependencies is what EXPLAIN DEPENDENCY answers: every table a query
// reaches, as database@table.
type dumpDependencies struct {
	InputTables []struct {
		Name string `json:"tablename"`
	} `json:"input_tables"`
}
