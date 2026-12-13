package completion

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/mysql/parser"
)

// writeStatementKeywords are statement-initiating keywords for write, DDL,
// transaction-control, and admin statements. They are dropped from completion
// in read-only mode, leaving only read statements (SELECT, WITH, EXPLAIN,
// DESC/DESCRIBE, SHOW, HELP, TABLE, VALUES) and clause keywords.
var writeStatementKeywords = map[string]bool{
	// DML / data loading.
	"INSERT": true, "UPDATE": true, "DELETE": true, "REPLACE": true,
	"LOAD": true, "IMPORT": true, "BATCH": true,
	// DDL.
	"CREATE": true, "ALTER": true, "DROP": true, "TRUNCATE": true, "RENAME": true,
	// Privileges / session.
	"GRANT": true, "REVOKE": true, "SET": true, "USE": true,
	// Transaction control.
	"BEGIN": true, "START": true, "COMMIT": true, "ROLLBACK": true,
	"SAVEPOINT": true, "RELEASE": true, "XA": true,
	// Admin / maintenance / replication.
	"ANALYZE": true, "OPTIMIZE": true, "FLUSH": true, "REPAIR": true,
	"CHECK": true, "CHECKSUM": true, "RESET": true, "KILL": true,
	"LOCK": true, "UNLOCK": true, "CACHE": true,
	"SHUTDOWN": true, "RESTART": true, "CLONE": true,
	"INSTALL": true, "UNINSTALL": true, "CHANGE": true, "STOP": true,
	"PURGE": true, "BINLOG": true, "HANDLER": true,
	"SIGNAL": true, "RESIGNAL": true,
	// TiDB maintenance / backup / resource / region statements.
	"ADMIN": true, "SPLIT": true, "DISTRIBUTE": true, "CALIBRATE": true,
	"QUERY": true, "BACKUP": true, "RESTORE": true, "RECOVER": true,
	"FLASHBACK": true, "PLAN": true,
	// Prepared statements / routines.
	"PREPARE": true, "EXECUTE": true, "DEALLOCATE": true, "CALL": true, "DO": true,
}

// Complete offers the candidates of the statement at the caret. A read-only
// request leaves out the keywords that start a write, DDL or administrative
// statement.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	bytePos := analysis.CaretOffset(script, caretLine, caretOffset)
	stmt, pos := currentStatement(script, bytePos)
	pos = max(0, min(pos, len(stmt)))

	plan := buildSessionCatalogPlan(ctx, request, stmt, pos, hasDatabaseRule)

	loadBucketCatalog := func(entries []sessionCatalogEntry, currentDBName string) *catalog.Catalog {
		cat := catalog.New()
		for _, entry := range entries {
			if entry.meta != nil {
				_, _ = cat.LoadMetadataInto(ctx, entry.meta, entry.name)
			} else {
				_ = cat.DefineDatabase(&ast.CreateDatabaseStmt{Name: entry.name, IfNotExists: true})
			}
		}
		cat.SetCurrentDatabase(currentDBName)
		return cat
	}

	cat0 := loadBucketCatalog(plan.primaryEntries, plan.primaryCurrentDB)
	raw := completeInContext(stmt, pos, cat0, resolveOptions{caseSensitive: plan.caseSensitive})
	for _, extra := range plan.extraBuckets {
		catK := loadBucketCatalog(extra.entries, extra.currentDB)
		extraRaw := completeInContext(stmt, pos, catK, resolveOptions{
			caseSensitive:         plan.caseSensitive,
			disableColumnFallback: true,
		})
		for _, c := range extraRaw {
			if c.Type == analysis.CandidateKeyword || c.Type == analysis.CandidateType_ || c.Type == analysis.CandidateCharset || c.Type == analysis.CandidateEngine || c.Type == analysis.CandidateVariable {
				continue
			}
			raw = append(raw, c)
		}
	}

	return postProcessSessionCandidates(stmt, pos, request.ReadOnly, raw, hasFunctionInvocationRule)
}

func postProcessSessionCandidates(
	stmt string,
	pos int,
	readOnly bool,
	raw []analysis.Candidate,
	isFuncInvocation func(stmt string, pos int) bool,
) []analysis.Candidate {
	caretInBacktick := CaretInsideBacktickIdentifier(stmt, pos)
	_, collectOffset, _ := extractIdentTokenAt(stmt, pos)
	_, _, dbQualified := identBeforeDot(stmt, collectOffset)
	var funcContextChecked, inInvocation, followParen bool
	ensureFuncContext := func() {
		if !funcContextChecked {
			funcContextChecked = true
			inInvocation = isFuncInvocation == nil || isFuncInvocation(stmt, pos)
			followParen = hasFollowingOpenParen(stmt, pos)
		}
	}

	type candKey struct {
		typ        analysis.CandidateType
		text       string
		definition string
	}
	candidateMap := make(map[candKey]analysis.Candidate, len(raw))
	for _, c := range raw {
		text := c.Text
		switch {
		case isObjectIdentifierCandidate(c.Type):
			text = QuoteIdentifierIfNeeded(c.Text, caretInBacktick)
		case c.Type == analysis.CandidateFunction:
			ensureFuncContext()
			// Preserve built-in function syntax unquoted only in expression
			// invocation positions (several built-ins such as IF/LEFT/REPLACE
			// are reserved keywords); quote catalog stored functions and any
			// routine DDL/SHOW targets using the complete identifier.
			if caretInBacktick || dbQualified || !inInvocation || !isBuiltinFunction(text) {
				text = QuoteIdentifierIfNeeded(text, caretInBacktick)
			}
			if !caretInBacktick && inInvocation && !followParen {
				text += "()"
			}
		default:
			// Keywords and value-like candidates pass through unchanged.
		}
		candidate := analysis.Candidate{
			Type:       c.Type,
			Text:       text,
			Definition: c.Definition,
			Comment:    c.Comment,
		}
		candidateMap[candKey{typ: c.Type, text: text, definition: c.Definition}] = candidate
	}

	// In read-only mode, drop keywords that initiate writes at statement start
	// while keeping the same words when valid as sub-keywords (e.g. SHOW CREATE
	// TABLE, SELECT ... FOR UPDATE).
	if readOnly && caretAtStatementStart(stmt, pos) {
		for key, c := range candidateMap {
			if c.Type == analysis.CandidateKeyword && writeStatementKeywords[strings.ToUpper(c.Text)] {
				delete(candidateMap, key)
			}
		}
	}

	result := make([]analysis.Candidate, 0, len(candidateMap))
	for _, c := range candidateMap {
		result = append(result, c)
	}
	slices.SortFunc(result, func(a, b analysis.Candidate) int {
		return cmp.Or(
			cmp.Compare(a.Type, b.Type),
			cmp.Compare(a.Text, b.Text),
			cmp.Compare(a.Definition, b.Definition),
			cmp.Compare(a.Comment, b.Comment),
		)
	})
	return result
}

type sessionCatalogEntry struct {
	name string
	meta *metadatapb.DatabaseSchemaMetadata
}

type sessionCatalogBucket struct {
	entries   []sessionCatalogEntry
	currentDB string
}

type sessionCatalogPlan struct {
	defaultName      string
	primaryCurrentDB string
	caseSensitive    bool
	primaryEntries   []sessionCatalogEntry
	extraBuckets     []sessionCatalogBucket
}

func buildSessionCatalogPlan(
	ctx context.Context,
	request analysis.CompletionRequest,
	statement string,
	pos int,
	hasDBRule func(sql string, offset int) bool,
) sessionCatalogPlan {
	canLoad := request.Catalog.GetDatabase != nil
	// A database that fails to load counts as one the catalog does not have.
	loadDatabase := func(name string) *analysis.Database {
		database, err := request.Catalog.GetDatabase(ctx, name)
		if err != nil {
			return nil
		}
		return database
	}

	suggestsDB := hasDBRule != nil && suggestsDatabaseRef(statement, pos, hasDBRule)

	var allNames []string
	enumerated := false
	ensureEnumerated := func() {
		if enumerated || request.Catalog.ListDatabaseNames == nil {
			return
		}
		enumerated = true
		if names, err := request.Catalog.ListDatabaseNames(ctx); err == nil {
			allNames = names
		}
	}
	if suggestsDB {
		ensureEnumerated()
	}

	findExactFolded := func(name string) (string, bool) {
		ensureEnumerated()
		lower := strings.ToLower(name)
		for _, n := range allNames {
			if strings.ToLower(n) == lower {
				return n, n != name
			}
		}
		return "", false
	}

	// Load the default database first so its metadata determines whether this
	// instance treats database identifiers as case-sensitive or case-folding.
	caseSensitive := true
	defaultLoaded := false
	seen := map[string]bool{}
	keyFor := func(name string) string {
		if caseSensitive {
			return name
		}
		return strings.ToLower(name)
	}

	defaultName := request.DefaultDatabase
	var defaultProto *metadatapb.DatabaseSchemaMetadata
	if canLoad && defaultName != "" {
		if database := loadDatabase(defaultName); database != nil {
			defaultName = cmp.Or(database.Name, defaultName)
			caseSensitive = database.ObjectCaseSensitive
			defaultProto = database.Metadata
			defaultLoaded = true
		}
		seen[keyFor(defaultName)] = true
	}

	qualifiers, caretDBs := analyzeStatementQualifiers(statement, pos, request.DefaultDatabase, caseSensitive)

	if caseSensitive && len(caretDBs) > 0 {
		for idx := len(caretDBs) - 1; idx >= 0; idx-- {
			target := caretDBs[idx]
			for i, q := range qualifiers {
				if q == target && i > 0 {
					qualifiers = append([]string{q}, append(qualifiers[:i:i], qualifiers[i+1:]...)...)
					break
				}
			}
		}
	}
	deferDefault := caseSensitive && shouldDeferDefaultDB(defaultName, caretDBs)

	var orderedEntries []sessionCatalogEntry
	if !deferDefault && defaultLoaded {
		orderedEntries = append(orderedEntries, sessionCatalogEntry{name: defaultName, meta: defaultProto})
	}

	if canLoad {
		for _, q := range qualifiers {
			loadName := q
			if !caseSensitive && enumerated {
				if exact, diffCase := findExactFolded(q); diffCase {
					loadName = exact
				}
			}
			if seen[keyFor(loadName)] {
				continue
			}
			var proto *metadatapb.DatabaseSchemaMetadata
			var found bool
			if database := loadDatabase(loadName); database != nil {
				loadName = cmp.Or(database.Name, loadName)
				if !defaultLoaded {
					caseSensitive = database.ObjectCaseSensitive
				}
				proto = database.Metadata
				found = true
			} else if !defaultLoaded || !caseSensitive {
				if exact, diffCase := findExactFolded(loadName); diffCase {
					if database := loadDatabase(exact); database != nil && !database.ObjectCaseSensitive {
						loadName = cmp.Or(database.Name, exact)
						if !defaultLoaded {
							caseSensitive = false
						}
						proto = database.Metadata
						found = true
					}
				}
			}
			seen[keyFor(loadName)] = true
			seen[keyFor(q)] = true
			if found && (proto != nil || suggestsDB) {
				orderedEntries = append(orderedEntries, sessionCatalogEntry{name: loadName, meta: proto})
			}
		}
	}
	if deferDefault && defaultLoaded {
		orderedEntries = append(orderedEntries, sessionCatalogEntry{name: defaultName, meta: defaultProto})
	}
	if suggestsDB {
		for _, name := range allNames {
			if !seen[keyFor(name)] {
				seen[keyFor(name)] = true
				orderedEntries = append(orderedEntries, sessionCatalogEntry{name: name})
			}
		}
	}

	// Omni's catalog stores databases under lowercased keys, so distinct
	// case-sensitive siblings (e.g. `Foo` vs `foo`) cannot coexist in one
	// Catalog instance. Place the prioritized sibling in primaryEntries and
	// overflow colliding siblings into isolated extra buckets alongside all
	// non-colliding loaded databases.
	slotCounts := make(map[string]int, len(orderedEntries))
	for _, entry := range orderedEntries {
		slotCounts[strings.ToLower(entry.name)]++
	}

	primarySlots := make(map[string]bool, len(orderedEntries))
	var primaryEntries []sessionCatalogEntry
	var primaryCurrentDB string
	var nonCollidingLoaded []sessionCatalogEntry
	var overflowEntries []sessionCatalogEntry

	for _, entry := range orderedEntries {
		slot := strings.ToLower(entry.name)
		if !primarySlots[slot] {
			primarySlots[slot] = true
			primaryEntries = append(primaryEntries, entry)
			if entry.name == defaultName {
				primaryCurrentDB = defaultName
			}
			if slotCounts[slot] == 1 && entry.meta != nil {
				nonCollidingLoaded = append(nonCollidingLoaded, entry)
			}
		} else if caseSensitive {
			overflowEntries = append(overflowEntries, entry)
		}
	}

	var extraBuckets []sessionCatalogBucket
	if len(overflowEntries) > 0 {
		remaining := overflowEntries
		for len(remaining) > 0 {
			bucketSlots := make(map[string]bool)
			var bucketEntries []sessionCatalogEntry
			var bucketCurrentDB string
			for _, entry := range nonCollidingLoaded {
				bucketSlots[strings.ToLower(entry.name)] = true
				bucketEntries = append(bucketEntries, entry)
				if entry.name == defaultName {
					bucketCurrentDB = defaultName
				}
			}
			var nextRemaining []sessionCatalogEntry
			for _, entry := range remaining {
				slot := strings.ToLower(entry.name)
				if !bucketSlots[slot] {
					bucketSlots[slot] = true
					bucketEntries = append(bucketEntries, entry)
					if entry.name == defaultName {
						bucketCurrentDB = defaultName
					}
				} else {
					nextRemaining = append(nextRemaining, entry)
				}
			}
			extraBuckets = append(extraBuckets, sessionCatalogBucket{
				entries:   bucketEntries,
				currentDB: bucketCurrentDB,
			})
			remaining = nextRemaining
		}
	}

	return sessionCatalogPlan{
		defaultName:      defaultName,
		primaryCurrentDB: primaryCurrentDB,
		caseSensitive:    caseSensitive,
		primaryEntries:   primaryEntries,
		extraBuckets:     extraBuckets,
	}
}

var builtinFunctionSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(builtinFunctions))
	for _, name := range builtinFunctions {
		set[strings.ToUpper(name)] = struct{}{}
	}
	return set
}()

func isBuiltinFunction(name string) bool {
	_, ok := builtinFunctionSet[strings.ToUpper(name)]
	return ok
}

func isReservedKeyword(name string) bool {
	return parser.IsReservedKeyword(name)
}

func hasDatabaseRule(sql string, offset int) bool {
	cs := parser.Collect(sql, offset)
	return cs != nil && cs.HasRule("database_ref")
}

func hasFunctionInvocationRule(stmt string, pos int) bool {
	return suggestsRule(stmt, pos, func(sql string, offset int) bool {
		cs := parser.Collect(sql, offset)
		return cs != nil && cs.HasRule("func_name")
	})
}

func currentStatement(statement string, pos int) (string, int) {
	for _, seg := range parser.Split(statement) {
		if seg.Empty() {
			continue
		}
		if pos >= seg.ByteStart && pos <= seg.ByteEnd {
			return seg.Text, pos - seg.ByteStart
		}
	}
	return "", 0
}

func suggestsDatabaseRef(stmt string, pos int, hasDBRule func(sql string, offset int) bool) bool {
	return suggestsRule(stmt, pos, hasDBRule)
}

func suggestsRule(stmt string, pos int, hasRule func(sql string, offset int) bool) bool {
	pos = max(0, min(pos, len(stmt)))
	_, collectOffset, inBacktick := extractIdentTokenAt(stmt, pos)
	testStmt := stmt
	if inBacktick {
		testStmt = cleanSQLForBacktickCollect(stmt, collectOffset, pos)
	}
	if hasRule(testStmt, collectOffset) {
		return true
	}
	prefix := testStmt[:collectOffset]
	suffix := testStmt[collectOffset:]
	for _, patched := range []string{
		prefix + " __placeholder__" + suffix,
		prefix + " __placeholder__ " + suffix,
		prefix + " 1" + suffix,
	} {
		if hasRule(patched, collectOffset) {
			return true
		}
	}
	return false
}

func extractIdentPrefixLen(sql string, cursorOffset int) int {
	prefix, _, _ := extractIdentTokenAt(sql, cursorOffset)
	return len(prefix)
}

func hasFollowingOpenParen(sql string, pos int) bool {
	masked := stripStringsAndComments(sql)
	i := max(0, min(pos, len(masked)))
	for i < len(masked) {
		sz, isIdent := nextIdentRune(masked, i)
		if !isIdent {
			break
		}
		i += sz
	}
	for i < len(masked) && isSpaceByte(masked[i]) {
		i++
	}
	return i < len(masked) && masked[i] == '('
}

func shouldDeferDefaultDB(defaultName string, prioritizedDBs []string) bool {
	if defaultName == "" {
		return false
	}
	for _, db := range prioritizedDBs {
		if db == defaultName {
			return false
		}
		if strings.EqualFold(db, defaultName) {
			return true
		}
	}
	return false
}

func appendUniqueDB(dst []string, dbs ...string) []string {
	for _, db := range dbs {
		if db == "" || slices.Contains(dst, db) {
			continue
		}
		dst = append(dst, db)
	}
	return dst
}
