package deparse

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// nullPartition is the directory name Hive gives a partition whose value is
// null.
const nullPartition = "__HIVE_DEFAULT_PARTITION__"

// separator ends a statement of a script that another follows.
const separator = ";\n\n"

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

// controlCharacter is a character a literal spells by its code, such as the \u0001
// that separates the fields of a text table.
var controlCharacter = regexp.MustCompile(`[\x00-\x1f\x7f]`)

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
	escaped = controlCharacter.ReplaceAllStringFunc(escaped, func(c string) string { return fmt.Sprintf(`\u%04x`, c[0]) })
	return "'" + escaped + "'"
}

// quoteIdentifier writes name in backquotes, doubling its own.
func quoteIdentifier(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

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

// MaterializedViewQuery returns the text a CREATE MATERIALIZED VIEW replays
// as its query. Hive states it two ways: the text the view was created with,
// and an expansion that writes every table and column with its qualifier and
// backquotes and, for a partitioned view, wraps the query in the projection
// Hive reads the partitions through. Replaying the expansion of a partitioned
// view would nest that projection, and replaying the text the server states
// loses a name whose backquotes its normalisation dropped, so the expansion
// stands without its projection where it states such a name.
func MaterializedViewQuery(original, expanded string, partitioned bool) string {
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
