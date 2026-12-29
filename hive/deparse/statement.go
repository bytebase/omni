package deparse

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// nullPartition is the directory name Hive gives a partition whose value is
// null.
const nullPartition = "__HIVE_DEFAULT_PARTITION__"

// separator ends a statement of a script that another follows.
const separator = ";\n\n"

// viewSystemParams are the table parameters Hive manages on a view itself,
// which a view's definition leaves out.
var viewSystemParams = map[string]bool{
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

// ViewDefinition returns the CREATE VIEW statement that restores a view: the
// statement Hive states for it, stmt, with what Hive leaves out of that
// statement. comment and params are the view's comment and table parameters,
// and columns the view's columns, whose comments a column list states.
func ViewDefinition(stmt, comment string, params map[string]string, columns []*metadatapb.ColumnMetadata) (string, error) {
	// The column list and the comment go before a stated PARTITIONED ON, and the
	// properties after it.
	var clauses strings.Builder
	commented := slices.ContainsFunc(columns, func(c *metadatapb.ColumnMetadata) bool { return c.GetComment() != "" })
	if commented {
		list := make([]string, len(columns))
		for i, column := range columns {
			list[i] = quoteIdentifier(column.GetName())
			if column.GetComment() != "" {
				list[i] += " COMMENT " + quoteString(column.GetComment())
			}
		}
		clauses.WriteString(" (" + strings.Join(list, ", ") + ")")
	}
	if comment != "" {
		clauses.WriteString(" COMMENT " + quoteString(comment))
	}
	var properties []string
	for _, key := range slices.Sorted(maps.Keys(params)) {
		if key != "comment" && !viewSystemParams[key] {
			properties = append(properties, quoteString(key)+"="+quoteString(params[key]))
		}
	}
	if clauses.Len() == 0 && len(properties) == 0 {
		return stmt, nil
	}
	as, ok := queryStart(stmt)
	if !ok {
		return "", errors.New("the stated CREATE VIEW has no query")
	}
	query := strings.TrimSpace(stmt[as+len("AS"):])
	if commented {
		// Hive states the names a column list gave as a projection over the
		// query, which the column list states here.
		if inner := queryInProjection(query); inner != "" {
			query = inner
		}
	}
	name, partitions := strings.TrimSpace(stmt[:as]), ""
	if i, ok := keyword(name, "PARTITIONED ON"); ok {
		name, partitions = strings.TrimSpace(name[:i]), " "+name[i:]
	}
	definition := name + clauses.String() + partitions
	if len(properties) > 0 {
		definition += " TBLPROPERTIES (" + strings.Join(properties, ", ") + ")"
	}
	return definition + " AS " + query, nil
}

// queryStart returns the index of the AS before the query of a stated CREATE
// VIEW.
func queryStart(stmt string) (int, bool) {
	for i := 0; i < len(stmt); i++ {
		switch stmt[i] {
		case '`', '\'', '"':
			end, err := quotedEnd(stmt, i)
			if err != nil {
				return 0, false
			}
			i = end
		default:
			if i > 0 && isSpace(stmt[i-1]) && strings.HasPrefix(stmt[i:], "AS") && i+2 < len(stmt) && isSpace(stmt[i+2]) {
				return i, true
			}
		}
	}
	return 0, false
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// MaterializedViewDefinition returns the CREATE MATERIALIZED VIEW statement that
// restores a materialized view. Hive states one, in stmt, as a plain CREATE
// TABLE: its comment and storage, and not the query it materializes. The
// clauses are the ones CREATE MATERIALIZED VIEW takes, in that order, but for
// the column list it refuses. original and expanded are the two texts Hive
// states the query as.
//
// Hive refuses CREATE MATERIALIZED VIEW without DISABLE REWRITE when a table the
// view reads is not transactional, so the statement always disables rewriting,
// and a view that had it enabled restores without it.
func MaterializedViewDefinition(database, name, stmt, original, expanded string) (string, error) {
	start, err := clauseStart(stmt)
	if err != nil {
		return "", err
	}
	query := materializedViewQuery(original, expanded, StatesPartitions(stmt))
	if query == "" {
		return "", errors.New("Hive states no query")
	}
	clauses, err := materializedViewClauses(stmt[start:])
	if err != nil {
		return "", err
	}
	return "CREATE MATERIALIZED VIEW " + quoteIdentifier(database) + "." + quoteIdentifier(name) +
		" DISABLE REWRITE" + clauses + "\nAS " + query, nil
}

// splitTableStatement splits a SHOW CREATE TABLE answer into its CREATE
// TABLE statement, its local constraint ALTER TABLE statements (PRIMARY KEY,
// UNIQUE, NOT NULL), and its FOREIGN KEY ALTER TABLE statements. Hive 4 appends
// constraint ALTER TABLE lines after TBLPROPERTIES (...) without terminating
// the CREATE TABLE with a semicolon.
func splitTableStatement(raw string) (createStmt string, localAlters, fkAlters []string) {
	var splits []int
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '`', '\'', '"':
			end, err := quotedEnd(raw, i)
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
		if _, ok := keyword(stmt, "FOREIGN KEY"); ok {
			fkAlters = append(fkAlters, stmt)
		} else {
			localAlters = append(localAlters, stmt)
		}
	}
	sort.Strings(localAlters)
	sort.Strings(fkAlters)
	return createStmt, localAlters, fkAlters
}

// clauseStart returns the index in a stated CREATE TABLE of the first
// clause after the column list. A name, a type and a comment may each hold a
// parenthesis, so the list opens at the first parenthesis outside a quoted
// identifier or literal and ends at the one that closes it.
func clauseStart(stmt string) (int, error) {
	depth := 0
	for i := 0; i < len(stmt); i++ {
		switch stmt[i] {
		case '`', '\'', '"':
			end, err := quotedEnd(stmt, i)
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

// quotedEnd returns the index of the character that ends the quoted
// identifier or literal opening at start.
func quotedEnd(stmt string, start int) (int, error) {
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

// StatesPartitions reports whether a stated CREATE TABLE declares
// partitions. The clause is in the statement, where a session cannot hide it:
// DESCRIBE FORMATTED states a table's partition columns only while
// hive.display.partition.cols.separately is on.
func StatesPartitions(stmt string) bool {
	_, ok := keyword(stmt, "PARTITIONED BY")
	return ok
}

// keyword returns where stmt states keyword outside a quoted identifier or
// literal, which a comment or a name may spell.
func keyword(stmt, keyword string) (int, bool) {
	for i := 0; i < len(stmt); i++ {
		switch stmt[i] {
		case '`', '\'', '"':
			end, err := quotedEnd(stmt, i)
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

// materializedViewQuery returns the text a CREATE MATERIALIZED VIEW replays
// as its query. Hive states it two ways: the text the view was created with,
// and an expansion that writes every table and column with its qualifier and
// backquotes and, for a partitioned view, wraps the query in the projection
// Hive reads the partitions through. Replaying the expansion of a partitioned
// view would nest that projection, and replaying the text the server states
// loses a name whose backquotes its normalisation dropped, so the expansion
// stands without its projection where it states such a name.
func materializedViewQuery(original, expanded string, partitioned bool) string {
	if !partitioned {
		return expanded
	}
	inner := queryInProjection(expanded)
	if inner == "" {
		return original
	}
	if original == "" || statesQuotedName(inner) {
		return inner
	}
	return original
}

// queryInProjection returns the query an expanded definition wraps in
// Hive's partition projection: the text inside the parenthesis its FROM opens,
// and "" when the definition is not a projection over the query.
func queryInProjection(expanded string) string {
	text := strings.TrimSpace(expanded)
	if !strings.HasPrefix(strings.ToUpper(text), "SELECT ") {
		return ""
	}
	var open, close int
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '`', '\'', '"':
			end, err := quotedEnd(text, i)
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
	if !statesAlias(strings.TrimSpace(text[close+1:])) {
		return ""
	}
	return strings.TrimSpace(text[open+1 : close])
}

// statesAlias reports whether text is the one name a projection states
// after the query it wraps: the view's own name, quoted or not.
func statesAlias(text string) bool {
	if text == "" {
		return false
	}
	if text[0] == '`' {
		end, err := quotedEnd(text, 0)
		return err == nil && end == len(text)-1
	}
	return !strings.ContainsAny(text, "`'() \t\n")
}

// statesQuotedName reports whether text states a backquoted name Hive
// cannot read plain, which is the name a statement's own text may have lost the
// backquotes of.
func statesQuotedName(text string) bool {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '`':
			end, err := quotedEnd(text, i)
			if err != nil {
				return true
			}
			if !plainName(text[i+1 : end]) {
				return true
			}
			i = end
		case '\'', '"':
			// A literal states no name, whatever it holds.
			end, err := quotedEnd(text, i)
			if err != nil {
				return true
			}
			i = end
		}
	}
	return false
}

// plainName reports whether name is one Hive reads without backquotes: its
// identifier begins with a letter or a digit and holds letters, digits and
// underscores, and its lexer reads digits alone as the number they spell rather
// than as a name.
func plainName(name string) bool {
	if name == "" || reservedWords[strings.ToUpper(name)] {
		return false
	}
	digit := func(c byte) bool { return '0' <= c && c <= '9' }
	if !nameLetter(name[0]) && !digit(name[0]) {
		return false
	}
	for i := 0; i < len(name); i++ {
		if c := name[i]; !nameLetter(c) && !digit(c) && c != '_' {
			return false
		}
	}
	return !digits(name)
}

// nameLetter reports whether c is a letter a name holds.
func nameLetter(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// digits reports whether text is the digits alone a number is.
func digits(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || '9' < text[i] {
			return false
		}
	}
	return text != ""
}

// reservedWords are the names Hive reads as keywords, so that a statement
// naming a column or another object by one of them has to state it backquoted.
// The list is Hive's documented reserved words; a name it holds more than Hive
// does only puts the expansion of a partitioned view's query in the dump, which
// is a query Hive stated and reads back.
var reservedWords = map[string]bool{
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

// materializedViewClauses rewrites the clauses a stated CREATE TABLE holds
// after its column list into the ones CREATE MATERIALIZED VIEW takes: the
// partition clause names its columns without their types, as PARTITIONED ON.
func materializedViewClauses(clauses string) (string, error) {
	at, ok := keyword(clauses, "PARTITIONED BY")
	if !ok {
		return clauses, nil
	}
	open := strings.IndexByte(clauses[at:], '(')
	if open < 0 {
		return "", fmt.Errorf("the stated PARTITIONED BY has no column list")
	}
	open += at
	end, err := clauseStart(clauses[open:])
	if err != nil {
		return "", err
	}
	names, err := partitionColumnNames(clauses[open+1 : open+end-1])
	if err != nil {
		return "", err
	}
	return clauses[:at] + "PARTITIONED ON (" + strings.Join(names, ", ") + ")" + clauses[open+end:], nil
}

// partitionColumnNames reads the names a stated PARTITIONED BY clause lists,
// which CREATE MATERIALIZED VIEW takes without their types.
func partitionColumnNames(columns string) ([]string, error) {
	var names []string
	var element strings.Builder
	depth := 0
	add := func() error {
		text := strings.TrimSpace(element.String())
		element.Reset()
		if text == "" {
			return nil
		}
		name, err := columnName(text)
		if err != nil {
			return err
		}
		names = append(names, name)
		return nil
	}
	for i := 0; i < len(columns); i++ {
		switch columns[i] {
		case '`', '\'', '"':
			end, err := quotedEnd(columns, i)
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

// columnName reads the name a stated partition column begins with.
func columnName(column string) (string, error) {
	if strings.HasPrefix(column, "`") {
		end, err := quotedEnd(column, 0)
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

// Storage is how Hive reads and writes the files of a table or of a partition:
// the classes it uses and the parameters the SerDe takes, such as the delimiter
// a text table splits on.
type Storage struct {
	SerDe        string
	InputFormat  string
	OutputFormat string
	// Layout is every other value Hive states about how the files sit there,
	// such as whether the table is skewed or bucketed, by the label it states
	// it under. Only a table's statement states one.
	Layout map[string]string
	Params map[string]string
}

// PartitionDefinition returns the statements that give a table one partition: the
// ALTER TABLE that adds it at its location, and those that set the file format,
// SerDe and SerDe properties it does not share with its table. partition is the
// name Hive lists, and location, storage what it states for the partition; table
// is the table's own storage. It is empty for the partition a null value lives
// in, which no statement states: Hive refuses its name as a literal (error
// 10111) and a null value (error 10248). A partition whose layout differs from
// its table's is an error, since adding it would lose that layout.
func PartitionDefinition(database, name, partition, location string, table, storage Storage) (string, error) {
	spec, ok := PartitionSpec(partition)
	if !ok {
		return "", nil
	}
	if diff := storageLayoutDiff(table, storage); diff != "" {
		return "", fmt.Errorf("partition %s of %s.%s states its own %s, which ADD PARTITION does not carry",
			partition, database, name, diff)
	}
	tableRef := quoteIdentifier(database) + "." + quoteIdentifier(name)
	stmts := []string{
		"ALTER TABLE " + tableRef + " ADD PARTITION (" + spec + ") LOCATION " + quoteString(location),
	}
	if storage.SerDe != table.SerDe || storage.InputFormat != table.InputFormat || storage.OutputFormat != table.OutputFormat {
		if storage.InputFormat == "" || storage.OutputFormat == "" {
			return "", fmt.Errorf("partition %s of %s.%s states incomplete file format (%q, %q)",
				partition, database, name, storage.InputFormat, storage.OutputFormat)
		}
		fmtStmt := "ALTER TABLE " + tableRef + " PARTITION (" + spec + ") SET FILEFORMAT INPUTFORMAT " +
			quoteString(storage.InputFormat) + " OUTPUTFORMAT " + quoteString(storage.OutputFormat)
		if storage.SerDe != "" {
			fmtStmt += " SERDE " + quoteString(storage.SerDe)
		}
		stmts = append(stmts, fmtStmt)
	}
	var unsetKeys, setPairs []string
	for _, key := range storageKeys(table.Params, storage.Params) {
		tv, inTable := table.Params[key]
		pv, inPart := storage.Params[key]
		switch {
		case inTable && !inPart:
			unsetKeys = append(unsetKeys, quoteString(key))
		case inPart && (!inTable || pv != tv):
			setPairs = append(setPairs, quoteString(key)+"="+quoteString(pv))
		}
	}
	if len(unsetKeys) > 0 {
		stmts = append(stmts, "ALTER TABLE "+tableRef+" PARTITION ("+spec+") UNSET SERDEPROPERTIES ("+strings.Join(unsetKeys, ", ")+")")
	}
	if len(setPairs) > 0 {
		stmts = append(stmts, "ALTER TABLE "+tableRef+" PARTITION ("+spec+") SET SERDEPROPERTIES ("+strings.Join(setPairs, ", ")+")")
	}
	return strings.Join(stmts, separator), nil
}

// storageLayoutDiff names what a partition's storage layout (bucketing,
// skew, compression, subdirectories) states that the table's does not, and is
// "" when both share the same layout.
func storageLayoutDiff(table, partition Storage) string {
	var differ []string
	for _, key := range storageKeys(table.Layout, partition.Layout) {
		if partition.Layout[key] != table.Layout[key] {
			differ = append(differ, strings.TrimSuffix(key, ":")+" "+partition.Layout[key])
		}
	}
	return strings.Join(differ, ", ")
}

// storageKeys returns the keys two of the section's maps state, in order.
func storageKeys(table, partition map[string]string) []string {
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

// PartitionSpec renders a partition name as the specification ADD PARTITION
// takes, and false for a partition whose value is null. Hive names a partition
// by its directory: each level states a column and its value, which Hive
// escapes so that neither the separator nor the level's end can appear in a
// value.
func PartitionSpec(partition string) (string, bool) {
	var pairs []string
	for _, level := range strings.Split(partition, "/") {
		column, value, ok := strings.Cut(level, "=")
		if !ok {
			return "", false
		}
		column, value = unescape(column), unescape(value)
		if value == nullPartition {
			return "", false
		}
		pairs = append(pairs, quoteIdentifier(column)+"="+quoteString(value))
	}
	return strings.Join(pairs, ", "), true
}

// unescape reads a value Hive escaped for a directory name. A percent sign
// is escaped too, so every %XX is the character it spells.
func unescape(value string) string {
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

// quoteString renders s as a Hive string literal. Hive concatenates adjacent
// literals rather than failing on them, so doubling a quote would lose it; the
// backslash escapes the characters that would otherwise end the literal or the
// line it is on, which the splitter cuts a statement at.
func quoteString(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	escaped = strings.ReplaceAll(escaped, "\r", `\r`)
	escaped = strings.ReplaceAll(escaped, "\n", `\n`)
	escaped = strings.ReplaceAll(escaped, "\t", `\t`)
	return "'" + escaped + "'"
}

// quoteIdentifier writes name in backquotes, doubling its own.
func quoteIdentifier(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }
