package completion

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/catalog"
	"github.com/bytebase/omni/tidb/parser"
)

// Built-in MySQL function names for func_name / function_ref resolution.
var builtinFunctions = []string{
	// Aggregate
	"COUNT", "SUM", "AVG", "MAX", "MIN", "GROUP_CONCAT", "JSON_ARRAYAGG", "JSON_OBJECTAGG",
	"BIT_AND", "BIT_OR", "BIT_XOR", "STD", "STDDEV", "STDDEV_POP", "STDDEV_SAMP",
	"VAR_POP", "VAR_SAMP", "VARIANCE",
	// Window
	"ROW_NUMBER", "RANK", "DENSE_RANK", "CUME_DIST", "PERCENT_RANK",
	"NTILE", "LAG", "LEAD", "FIRST_VALUE", "LAST_VALUE", "NTH_VALUE",
	// String
	"CONCAT", "CONCAT_WS", "SUBSTRING", "SUBSTR", "LEFT", "RIGHT", "LENGTH", "CHAR_LENGTH",
	"CHARACTER_LENGTH", "UPPER", "LOWER", "LCASE", "UCASE", "TRIM", "LTRIM", "RTRIM",
	"REPLACE", "REVERSE", "INSERT", "LPAD", "RPAD", "REPEAT", "SPACE", "FORMAT",
	"LOCATE", "INSTR", "POSITION", "FIELD", "FIND_IN_SET", "ELT", "MAKE_SET",
	"QUOTE", "SOUNDEX", "HEX", "UNHEX", "ORD", "ASCII", "BIN", "OCT",
	// Numeric
	"ABS", "CEIL", "CEILING", "FLOOR", "ROUND", "TRUNCATE", "MOD", "POW", "POWER",
	"SQRT", "EXP", "LOG", "LOG2", "LOG10", "LN", "SIGN", "PI", "RAND",
	"CRC32", "CONV", "RADIANS", "DEGREES", "SIN", "COS", "TAN", "ASIN", "ACOS", "ATAN", "COT",
	// Date/Time
	"NOW", "CURDATE", "CURTIME", "CURRENT_DATE", "CURRENT_TIME", "CURRENT_TIMESTAMP",
	"SYSDATE", "UTC_DATE", "UTC_TIME", "UTC_TIMESTAMP", "LOCALTIME", "LOCALTIMESTAMP",
	"DATE", "TIME", "YEAR", "MONTH", "DAY", "HOUR", "MINUTE", "SECOND", "MICROSECOND",
	"DAYNAME", "DAYOFMONTH", "DAYOFWEEK", "DAYOFYEAR", "WEEK", "WEEKDAY", "WEEKOFYEAR",
	"QUARTER", "YEARWEEK", "LAST_DAY", "MAKEDATE", "MAKETIME",
	"DATE_ADD", "DATE_SUB", "ADDDATE", "SUBDATE", "ADDTIME", "SUBTIME",
	"DATEDIFF", "TIMEDIFF", "TIMESTAMPDIFF", "TIMESTAMPADD",
	"DATE_FORMAT", "TIME_FORMAT", "STR_TO_DATE", "FROM_UNIXTIME", "UNIX_TIMESTAMP",
	"EXTRACT", "GET_FORMAT", "PERIOD_ADD", "PERIOD_DIFF", "SEC_TO_TIME", "TIME_TO_SEC",
	"FROM_DAYS", "TO_DAYS", "TO_SECONDS",
	// Control flow
	"IF", "IFNULL", "NULLIF", "COALESCE", "GREATEST", "LEAST", "INTERVAL",
	// Cast
	"CAST", "CONVERT", "BINARY",
	// JSON
	"JSON_ARRAY", "JSON_OBJECT", "JSON_QUOTE", "JSON_EXTRACT", "JSON_UNQUOTE",
	"JSON_CONTAINS", "JSON_CONTAINS_PATH", "JSON_KEYS", "JSON_SEARCH",
	"JSON_SET", "JSON_INSERT", "JSON_REPLACE", "JSON_REMOVE", "JSON_MERGE_PRESERVE",
	"JSON_MERGE_PATCH", "JSON_DEPTH", "JSON_LENGTH", "JSON_TYPE", "JSON_VALID",
	"JSON_ARRAYAGG", "JSON_OBJECTAGG", "JSON_PRETTY", "JSON_STORAGE_FREE", "JSON_STORAGE_SIZE",
	"JSON_TABLE", "JSON_VALUE",
	// Info
	"DATABASE", "SCHEMA", "USER", "CURRENT_USER", "SESSION_USER", "SYSTEM_USER",
	"VERSION", "CONNECTION_ID", "LAST_INSERT_ID", "ROW_COUNT", "FOUND_ROWS",
	"BENCHMARK", "CHARSET", "COLLATION", "COERCIBILITY",
	// Encryption
	"MD5", "SHA1", "SHA2", "AES_ENCRYPT", "AES_DECRYPT",
	"RANDOM_BYTES",
	// Misc
	"UUID", "UUID_SHORT", "UUID_TO_BIN", "BIN_TO_UUID",
	"SLEEP", "VALUES", "DEFAULT", "INET_ATON", "INET_NTOA", "INET6_ATON", "INET6_NTOA",
	"IS_IPV4", "IS_IPV6", "IS_UUID",
	"ANY_VALUE", "GROUPING",
}

// Known charsets for "charset" rule.
var knownCharsets = []string{
	"utf8mb4", "utf8mb3", "utf8", "latin1", "ascii", "binary",
	"big5", "cp1250", "cp1251", "cp1256", "cp1257", "cp850", "cp852", "cp866",
	"dec8", "eucjpms", "euckr", "gb2312", "gb18030", "gbk", "geostd8",
	"greek", "hebrew", "hp8", "keybcs2", "koi8r", "koi8u",
	"latin2", "latin5", "latin7", "macce", "macroman",
	"sjis", "swe7", "tis620", "ucs2", "ujis", "utf16", "utf16le", "utf32",
}

// Known engines for "engine" rule.
var knownEngines = []string{
	"InnoDB", "MyISAM", "MEMORY", "CSV", "ARCHIVE",
	"BLACKHOLE", "MERGE", "FEDERATED", "NDB", "NDBCLUSTER",
}

// MySQL type keywords for "type_name" rule.
var typeKeywords = []string{
	// Integer types
	"TINYINT", "SMALLINT", "MEDIUMINT", "INT", "INTEGER", "BIGINT",
	// Fixed-point
	"DECIMAL", "NUMERIC", "DEC", "FIXED",
	// Floating-point
	"FLOAT", "DOUBLE", "REAL",
	// Bit
	"BIT", "BOOL", "BOOLEAN",
	// String types
	"CHAR", "VARCHAR", "TINYTEXT", "TEXT", "MEDIUMTEXT", "LONGTEXT",
	"BINARY", "VARBINARY", "TINYBLOB", "BLOB", "MEDIUMBLOB", "LONGBLOB",
	// Date/time
	"DATE", "DATETIME", "TIMESTAMP", "TIME", "YEAR",
	// JSON
	"JSON",
	"VECTOR",
	// No spatial types: TiDB has none, and answers 1064 for each.
	// Enum/Set
	"ENUM", "SET",
	// Serial
	"SERIAL",
}

func resolveRulesWithOptions(cs *parser.CandidateSet, cat *catalog.Catalog, sql string, cursorOffset int, opts resolveOptions) []analysis.Candidate {
	if cs == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, rc := range cs.Rules {
		result = append(result, resolveRuleWithOptions(rc.Rule, cat, sql, cursorOffset, opts)...)
	}
	return result
}

// resolveRule resolves a single grammar rule name into completion candidates.
func resolveRule(rule string, cat *catalog.Catalog, sql string, cursorOffset int) []analysis.Candidate {
	return resolveRuleWithOptions(rule, cat, sql, cursorOffset, resolveOptions{})
}

func resolveRuleWithOptions(rule string, cat *catalog.Catalog, sql string, cursorOffset int, opts resolveOptions) []analysis.Candidate {
	switch rule {
	case "table_ref":
		switch qualifiedObjectRuleAtDot(sql, cursorOffset) {
		case "procedure_ref":
			return resolveProcedureRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
		case "function_ref":
			return resolveFunctionRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
		case "view_ref":
			return resolveViewRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
		case "trigger_ref":
			return resolveTriggerRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
		case "event_ref":
			return resolveEventRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
		}
		return resolveTableRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "columnref":
		return resolveColumnRefScopedWithOptions(cat, sql, cursorOffset, opts)
	case "database_ref":
		return resolveDatabaseRef(cat)
	case "function_ref", "func_name":
		return resolveFunctionRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "procedure_ref":
		return resolveProcedureRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "index_ref":
		return resolveIndexRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "trigger_ref":
		return resolveTriggerRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "event_ref":
		return resolveEventRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "view_ref":
		return resolveViewRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "constraint_ref":
		return resolveConstraintRefWithOptions(cat, sql, cursorOffset, opts.caseSensitive)
	case "charset":
		return resolveCharset()
	case "engine":
		return resolveEngine()
	case "type_name":
		return resolveTypeName()
	case "variable":
		return resolveVariable()
	}
	return nil
}

func qualifiedObjectRuleAtDot(sql string, cursorOffset int) string {
	cursorOffset = max(0, min(cursorOffset, len(sql)))
	toks := scanQualTokens(sql[:cursorOffset])
	lastSemi := -1
	for i, tok := range toks {
		if tok.punct == ';' {
			lastSemi = i
		}
	}
	stmtToks := toks[lastSemi+1:]
	if len(stmtToks) < 3 || stmtToks[len(stmtToks)-1].punct != '.' || !stmtToks[len(stmtToks)-2].isWord {
		return ""
	}
	head := stmtToks[:len(stmtToks)-2]
	if len(head) == 0 {
		return ""
	}
	switch head[0].upper {
	case "CALL":
		if len(head) == 1 {
			return "procedure_ref"
		}
	case "DROP", "ALTER":
		if len(head) < 2 {
			return ""
		}
		isIfExistsOnly := len(head) == 2 || (len(head) == 4 && head[2].upper == "IF" && head[3].upper == "EXISTS")
		switch head[1].upper {
		case "PROCEDURE":
			if isIfExistsOnly {
				return "procedure_ref"
			}
		case "FUNCTION":
			if isIfExistsOnly {
				return "function_ref"
			}
		case "TRIGGER":
			if isIfExistsOnly {
				return "trigger_ref"
			}
		case "EVENT":
			if isIfExistsOnly {
				return "event_ref"
			}
		case "VIEW":
			start := 2
			if len(head) >= 4 && head[2].upper == "IF" && head[3].upper == "EXISTS" {
				start = 4
			}
			for _, tok := range head[start:] {
				if tok.punct != ',' && tok.punct != '.' && (!tok.isWord || tok.upper == "AS" || tok.upper == "SELECT") {
					return ""
				}
			}
			return "view_ref"
		case "MATERIALIZED":
			if len(head) >= 3 && head[2].upper == "VIEW" {
				return "view_ref"
			}
		}
	case "SHOW":
		if len(head) == 3 && head[1].upper == "CREATE" {
			switch head[2].upper {
			case "PROCEDURE":
				return "procedure_ref"
			case "FUNCTION":
				return "function_ref"
			case "VIEW":
				return "view_ref"
			case "TRIGGER":
				return "trigger_ref"
			case "EVENT":
				return "event_ref"
			}
		}
	}
	return ""
}

func dbNameEquals(a, b string, caseSensitive bool) bool {
	if caseSensitive {
		return a == b
	}
	return strings.EqualFold(a, b)
}

func getDatabase(cat *catalog.Catalog, name string, caseSensitive bool) *catalog.Database {
	if cat == nil || name == "" {
		return nil
	}
	db := cat.GetDatabase(name)
	if db == nil {
		return nil
	}
	if caseSensitive && db.Name != name {
		return nil
	}
	return db
}

func resolveTargetDBWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) (*catalog.Database, bool) {
	if cat == nil {
		return nil, false
	}
	if dbName, _, ok := identBeforeDot(sql, cursorOffset); ok {
		return getDatabase(cat, dbName, caseSensitive), true
	}
	return currentDB(cat), false
}

func resolveTableRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, t := range db.Tables {
		result = append(result, analysis.Candidate{Text: t.Name, Type: analysis.CandidateTable})
	}
	for _, v := range db.Views {
		result = append(result, analysis.Candidate{Text: v.Name, Type: analysis.CandidateView})
	}
	return result
}

// resolveColumnRefScoped returns columns scoped to the tables referenced in the
// SQL statement. An unqualified reference falls back to all columns in the
// current database when nothing else resolves; a qualified reference (e.g.
// `a.col`) is restricted to the matching table and returns no columns when the
// qualifier matches no in-scope table.
func resolveColumnRefScoped(cat *catalog.Catalog, sql string, cursorOffset int) []analysis.Candidate {
	return resolveColumnRefScopedWithOptions(cat, sql, cursorOffset, resolveOptions{})
}

func resolveColumnRefScopedWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, opts resolveOptions) []analysis.Candidate {
	if cat == nil {
		return nil
	}
	qDB, qName := columnQualifier(sql, cursorOffset)
	if cols, handled := resolveColumnsASTScoped(cat, sql, cursorOffset, opts.caseSensitive, qDB, qName); handled {
		return cols
	}

	db := currentDB(cat)
	refs := extractTableRefs(sql, cursorOffset)
	if len(refs) == 0 {
		// With no table refs in scope, an unqualified reference falls back to all
		// columns; a qualified one has nothing to resolve against.
		if qName != "" || opts.disableColumnFallback {
			return nil
		}
		return resolveColumnRef(cat)
	}

	seen := make(map[string]bool)
	var result []analysis.Candidate
	localRefs := 0
	for _, ref := range refs {
		if qName != "" {
			if !strings.EqualFold(ref.Alias, qName) && !strings.EqualFold(ref.Table, qName) {
				continue
			}
			if qDB != "" {
				refDB := ref.Database
				if refDB == "" {
					refDB = cat.CurrentDatabase()
				}
				if !dbNameEquals(refDB, qDB, opts.caseSensitive) {
					continue
				}
			}
		}
		targetDB := db
		if ref.Database != "" {
			targetDB = getDatabase(cat, ref.Database, opts.caseSensitive)
		}
		if targetDB == nil {
			continue
		}
		if ref.Database == "" {
			localRefs++
		}
		// Look up the table.
		for _, t := range targetDB.Tables {
			if t.Name == ref.Table {
				for _, col := range t.Columns {
					if !seen[col.Name] {
						seen[col.Name] = true
						result = append(result, analysis.Candidate{Text: col.Name, Type: analysis.CandidateColumn})
					}
				}
				break
			}
		}
		// Also check views.
		for _, v := range targetDB.Views {
			if v.Name == ref.Table {
				for _, colName := range v.Columns {
					if !seen[colName] {
						seen[colName] = true
						result = append(result, analysis.Candidate{Text: colName, Type: analysis.CandidateColumn})
					}
				}
				break
			}
		}
	}
	// An unqualified reference that resolved nothing (e.g. a CTE name with no
	// catalog match) falls back to all columns; a qualified reference that matched
	// no table returns no columns rather than broadening to everything.
	if len(result) == 0 && localRefs > 0 && qName == "" && !opts.disableColumnFallback {
		return resolveColumnRef(cat)
	}
	return result
}

// resolveColumnRef returns columns from all tables in the current database.
func resolveColumnRef(cat *catalog.Catalog) []analysis.Candidate {
	if cat == nil {
		return nil
	}
	db := currentDB(cat)
	if db == nil {
		return nil
	}
	seen := make(map[string]bool)
	var result []analysis.Candidate
	for _, t := range db.Tables {
		for _, col := range t.Columns {
			if !seen[col.Name] {
				seen[col.Name] = true
				result = append(result, analysis.Candidate{Text: col.Name, Type: analysis.CandidateColumn})
			}
		}
	}
	for _, v := range db.Views {
		for _, colName := range v.Columns {
			if !seen[colName] {
				seen[colName] = true
				result = append(result, analysis.Candidate{Text: colName, Type: analysis.CandidateColumn})
			}
		}
	}
	return result
}

// resolveDatabaseRef returns all databases from the catalog.
func resolveDatabaseRef(cat *catalog.Catalog) []analysis.Candidate {
	if cat == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, db := range cat.Databases() {
		result = append(result, analysis.Candidate{Text: db.Name, Type: analysis.CandidateDatabase})
	}
	return result
}

func resolveFunctionRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, qualified := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if qualified {
		if db == nil {
			return nil
		}
		var result []analysis.Candidate
		for _, fn := range db.Functions {
			result = append(result, analysis.Candidate{Text: fn.Name, Type: analysis.CandidateFunction})
		}
		return result
	}
	var result []analysis.Candidate
	// Built-in functions always available.
	for _, name := range builtinFunctions {
		result = append(result, analysis.Candidate{Text: name, Type: analysis.CandidateFunction})
	}
	// Catalog functions from current database.
	if db != nil {
		for _, fn := range db.Functions {
			result = append(result, analysis.Candidate{Text: fn.Name, Type: analysis.CandidateFunction})
		}
	}
	return result
}

func resolveProcedureRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, p := range db.Procedures {
		result = append(result, analysis.Candidate{Text: p.Name, Type: analysis.CandidateProcedure})
	}
	return result
}

func resolveIndexRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	seen := make(map[string]bool)
	var result []analysis.Candidate
	for _, t := range db.Tables {
		for _, idx := range t.Indexes {
			if idx.Name != "" && !seen[idx.Name] {
				seen[idx.Name] = true
				result = append(result, analysis.Candidate{Text: idx.Name, Type: analysis.CandidateIndex})
			}
		}
	}
	return result
}

func resolveTriggerRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, tr := range db.Triggers {
		result = append(result, analysis.Candidate{Text: tr.Name, Type: analysis.CandidateTrigger})
	}
	return result
}

func resolveEventRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, ev := range db.Events {
		result = append(result, analysis.Candidate{Text: ev.Name, Type: analysis.CandidateEvent})
	}
	return result
}

func resolveViewRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	var result []analysis.Candidate
	for _, v := range db.Views {
		result = append(result, analysis.Candidate{Text: v.Name, Type: analysis.CandidateView})
	}
	return result
}

func resolveConstraintRefWithOptions(cat *catalog.Catalog, sql string, cursorOffset int, caseSensitive bool) []analysis.Candidate {
	db, _ := resolveTargetDBWithOptions(cat, sql, cursorOffset, caseSensitive)
	if db == nil {
		return nil
	}
	seen := make(map[string]bool)
	var result []analysis.Candidate
	for _, t := range db.Tables {
		for _, c := range t.Constraints {
			if c.Name != "" && !seen[c.Name] {
				seen[c.Name] = true
				result = append(result, analysis.Candidate{Text: c.Name, Type: analysis.CandidateIndex})
			}
		}
	}
	return result
}

// resolveCharset returns known MySQL charset names.
func resolveCharset() []analysis.Candidate {
	result := make([]analysis.Candidate, len(knownCharsets))
	for i, name := range knownCharsets {
		result[i] = analysis.Candidate{Text: name, Type: analysis.CandidateCharset}
	}
	return result
}

// resolveEngine returns known MySQL engine names.
func resolveEngine() []analysis.Candidate {
	result := make([]analysis.Candidate, len(knownEngines))
	for i, name := range knownEngines {
		result[i] = analysis.Candidate{Text: name, Type: analysis.CandidateEngine}
	}
	return result
}

// resolveTypeName returns MySQL type keywords.
func resolveTypeName() []analysis.Candidate {
	result := make([]analysis.Candidate, len(typeKeywords))
	for i, name := range typeKeywords {
		result[i] = analysis.Candidate{Text: name, Type: analysis.CandidateType_}
	}
	return result
}

// resolveVariable returns common MySQL system variable names.
func resolveVariable() []analysis.Candidate {
	vars := []string{
		"@@autocommit", "@@character_set_client", "@@character_set_connection",
		"@@character_set_results", "@@collation_connection", "@@max_connections",
		"@@wait_timeout", "@@interactive_timeout", "@@sql_mode",
		"@@time_zone", "@@tx_isolation", "@@innodb_buffer_pool_size",
		"@@global.max_connections", "@@session.sql_mode",
		"NAMES", "CHARACTER SET", "PASSWORD",
	}
	result := make([]analysis.Candidate, len(vars))
	for i, name := range vars {
		result[i] = analysis.Candidate{Text: name, Type: analysis.CandidateVariable}
	}
	return result
}

// currentDB returns the current database from the catalog, or nil.
func currentDB(cat *catalog.Catalog) *catalog.Database {
	name := cat.CurrentDatabase()
	if name == "" {
		return nil
	}
	return cat.GetDatabase(name)
}

// columnQualifier returns the optional database part and the table/alias part of
// the qualifier preceding the dot at the cursor: `db1.t.` -> ("db1","t"),
// `t.`/`a.` -> ("","t")/("","a"), and ("","") when the reference is unqualified.
// The caller passes the collect offset, which sits at the start of the partial
// column name.
func columnQualifier(sql string, offset int) (db, name string) {
	n, start, ok := identBeforeDot(sql, offset)
	if !ok {
		return "", ""
	}
	if d, _, ok2 := identBeforeDot(sql, start); ok2 {
		db = d
	}
	return db, n
}
