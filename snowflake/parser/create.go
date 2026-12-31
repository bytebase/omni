package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CREATE
// ---------------------------------------------------------------------------
//
//	CREATE [ OR { REPLACE | ALTER } ] [ <modifiers> ] <kind> ...
//
// Every kind of object registers the keywords that name it, the modifiers the
// server takes before them and the reader of its statement: below, or from an
// objectForm (object.go).

// createMods are the modifiers of a CREATE, and the pairs of them that few kinds
// take.
type createMods uint16

const (
	modOrReplace          createMods = 1 << iota
	modOrAlter                       // OR ALTER
	modOrAlterIfNotExists            // OR ALTER ... IF NOT EXISTS
	modTransient                     // TRANSIENT
	modTemp                          // TEMP, TEMPORARY
	modVolatile                      // VOLATILE
	modLocal                         // LOCAL or GLOBAL before TEMP or VOLATILE
	modLocalAlone                    // LOCAL or GLOBAL without either
	modSecure                        // SECURE
	modSecureTemp                    // SECURE before TEMP or VOLATILE
	modTempSecure                    // SECURE after TEMP or VOLATILE
	modRecursive                     // RECURSIVE
	modScoped                        // [ PROCEDURE ] SCOPED before TEMP or VOLATILE
	modInline                        // INLINE
)

const (
	modScope = modTemp | modVolatile
	// modsTable are the modifiers of a table, modsRoutine those of a function or
	// procedure, and modsObject those of most other kinds.
	modsTable   = modOrReplace | modOrAlter | modOrAlterIfNotExists | modTransient | modScope | modScoped | modLocal
	modsRoutine = modOrReplace | modOrAlter | modOrAlterIfNotExists | modScope | modScoped | modSecure | modTempSecure
	modsObject  = modOrReplace | modOrAlter
)

func (m createMods) has(mod createMods) bool { return m&mod != 0 }

// createKind is one kind of object CREATE makes.
type createKind struct {
	words []string   // the kind's keywords, uppercased
	mods  createMods // the modifiers it takes
	// read parses the statement after its modifiers. cur is the first of words;
	// start is the CREATE token's Loc.
	read func(p *Parser, start ast.Loc, m createMods) (ast.Node, error)
}

// createKinds maps a kind's first keyword to the kinds it starts.
var createKinds = map[string][]*createKind{}

// registerCreate adds a kind, whose keywords words separates by spaces. It is
// called from init.
func registerCreate(words string, mods createMods, read func(p *Parser, start ast.Loc, m createMods) (ast.Node, error)) {
	k := &createKind{words: strings.Fields(words), mods: mods, read: read}
	createKinds[k.words[0]] = append(createKinds[k.words[0]], k)
}

// registerCreateTable adds a kind read by parseCreateTableStmt. set marks the
// kind on the statement.
func registerCreateTable(words string, mods createMods, set func(*ast.CreateTableStmt)) {
	before := len(strings.Fields(words)) - 1 // the keywords before TABLE
	registerCreate(words, mods, func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
		for range before {
			p.advance()
		}
		stmt := &ast.CreateTableStmt{
			OrReplace: m.has(modOrReplace), OrAlter: m.has(modOrAlter),
			Transient: m.has(modTransient), Temporary: m.has(modTemp), Volatile: m.has(modVolatile),
			ProcedureScoped: m.has(modScoped),
			Loc:             ast.Loc{Start: start.Start},
		}
		set(stmt)
		p.advance() // consume TABLE
		return p.parseCreateTableStmt(stmt)
	})
}

// registerCreateObject adds a kind whose reader needs OR REPLACE and OR ALTER
// only.
func registerCreateObject(words string, mods createMods, read func(p *Parser, start ast.Loc, orReplace, orAlter bool) (ast.Node, error)) {
	registerCreate(words, mods, func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
		return read(p, start, m.has(modOrReplace), m.has(modOrAlter))
	})
}

func init() {
	registerCreateTable("TABLE", modsTable, func(*ast.CreateTableStmt) {})
	registerCreateTable("HYBRID TABLE", modsTable&^(modOrAlter|modOrAlterIfNotExists), func(s *ast.CreateTableStmt) { s.Hybrid = true })
	registerCreateTable("READ ONLY TABLE", modsTable&^(modOrAlter|modOrAlterIfNotExists), func(s *ast.CreateTableStmt) { s.ReadOnly = true })
	registerCreateTable("INTERACTIVE TABLE", modOrReplace, func(s *ast.CreateTableStmt) { s.Interactive = true })
	registerCreateTable("ICEBERG TABLE", modsTable&^(modLocal|modScoped), func(s *ast.CreateTableStmt) { s.Iceberg = true })
	for _, words := range []string{"DYNAMIC TABLE", "DYNAMIC ICEBERG TABLE"} {
		registerCreate(words, modsObject|modTransient, func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
			return p.parseCreateDynamicTableStmt(start, m.has(modOrReplace), m.has(modOrAlter), m.has(modTransient))
		})
	}
	registerCreateObject("EXTERNAL TABLE", modOrReplace, (*Parser).parseCreateExternalTableStmt)
	registerCreateObject("EVENT TABLE", modOrReplace, (*Parser).parseCreateEventTableStmt)

	registerCreate("VIEW", modsObject|modScope|modScoped|modLocal|modSecure|modSecureTemp|modRecursive,
		func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
			return p.parseCreateViewStmt(start, m.has(modOrReplace), m.has(modOrAlter), m.has(modSecure), m.has(modRecursive))
		})
	registerCreate("MATERIALIZED VIEW", modOrReplace|modSecure, (*Parser).parseCreateMaterializedViewStmt)
	registerCreate("INTERACTIVE MATERIALIZED VIEW", modOrReplace|modSecure, (*Parser).parseCreateMaterializedViewStmt)
	registerCreateObject("SEMANTIC VIEW", modsObject|modOrAlterIfNotExists, (*Parser).parseCreateSemanticViewStmt)

	registerCreate("DATABASE", modsObject|modTransient|modLocalAlone, (*Parser).parseCreateDatabaseStmt)
	registerCreate("SCHEMA", modsTable&^(modLocal|modScoped), (*Parser).parseCreateSchemaStmt)
	registerCreate("VERSIONED SCHEMA", modsObject|modOrAlterIfNotExists, (*Parser).parseCreateSchemaStmt)
	registerCreateObject("DATABASE ROLE", modsObject, (*Parser).parseCreateRoleStmt)
	registerCreateObject("ROLE", modsObject, (*Parser).parseCreateRoleStmt)
	registerCreateObject("USER", modOrReplace, (*Parser).parseCreateUserStmt)

	registerCreate("STAGE", modsObject|modScope|modScoped, (*Parser).parseCreateStageStmt)
	registerCreate("FILE FORMAT", modsObject|modScope|modScoped, (*Parser).parseCreateFileFormatStmt)
	registerCreate("FILE_FORMAT", modsObject, (*Parser).parseCreateFileFormatStmt)
	registerCreateObject("PIPE", modsObject, (*Parser).parseCreatePipeStmt)
	registerCreateObject("STREAM", modsObject, (*Parser).parseCreateStreamStmt)
	registerCreate("TASK", modsObject|modOrAlterIfNotExists, (*Parser).parseCreateTaskOrGraph)
	registerCreateObject("ALERT", modsObject, (*Parser).parseCreateAlertStmt)
	registerCreateObject("SEQUENCE", modsObject, (*Parser).parseCreateSequenceStmt)
	registerCreateObject("NETWORK RULE", modsObject, (*Parser).parseCreateNetworkRuleStmt)

	registerCreate("FUNCTION", modsRoutine|modInline, (*Parser).parseCreateRoutineStmt)
	registerCreate("PROCEDURE", modsRoutine|modInline, (*Parser).parseCreateRoutineStmt)
	registerCreate("EXTERNAL FUNCTION", modsRoutine, (*Parser).parseCreateRoutineStmt)
	registerCreate("AGGREGATE FUNCTION", modsRoutine, (*Parser).parseCreateRoutineStmt)
	registerCreate("DATA METRIC FUNCTION", modsRoutine, (*Parser).parseCreateRoutineStmt)
	registerCreate("AI FUNCTION", modsRoutine, (*Parser).parseCreateRoutineStmt)

	registerCreateObject("WAREHOUSE", modsObject, (*Parser).parseCreateWarehouseStmt)
	registerCreateObject("ADAPTIVE WAREHOUSE", modOrReplace, (*Parser).parseCreateWarehouseStmt)
	registerCreateObject("INTERACTIVE WAREHOUSE", modsObject, (*Parser).parseCreateInteractiveWarehouseStmt)
	registerCreateObject("ACCOUNT", modOrReplace, (*Parser).parseCreateAccountStmt)
	registerCreateObject("MANAGED ACCOUNT", modOrReplace, (*Parser).parseCreateAccountStmt)
	registerCreateObject("SHARE", modsObject, (*Parser).parseCreateShareStmt)
	registerCreateObject("FAILOVER GROUP", modOrReplace, (*Parser).parseCreateReplicationGroupStmt)
	registerCreateObject("REPLICATION GROUP", modOrReplace, (*Parser).parseCreateReplicationGroupStmt)
	registerCreateObject("TAG", modsObject, (*Parser).parseCreateTagStmt)
	registerCreateObject("DATASET", modOrReplace, (*Parser).parseCreateDatasetStmt)
	// https://docs.snowflake.com/en/sql-reference/sql/create-dataset puts IF NOT
	// EXISTS first, which the server refuses.
	registerCreateObject("IF NOT EXISTS DATASET", 0, (*Parser).parseCreateDatasetStmt)

	for _, f := range policyForms {
		mods := modOrReplace
		if f.orAlter {
			mods = modsObject
		}
		registerCreateObject(strings.Join(f.words, " "), mods, func(p *Parser, start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
			return p.parseCreatePolicyStmt(start, orReplace, orAlter, f)
		})
	}
}

// parseCreateStmt parses a CREATE statement. cur is CREATE.
func (p *Parser) parseCreateStmt() (ast.Node, error) {
	start := p.advance().Loc // consume CREATE
	m := p.parseCreateMods()
	k := p.matchCreateKind(m)
	if k == nil && m&^modOrReplace == 0 && p.startsClass() {
		return p.parseCreateClassInstance(start.Start, m.has(modOrReplace))
	}
	if k == nil {
		return p.unsupported("CREATE")
	}
	return k.read(p, start, m)
}

// definedKinds are the kinds DEFINE takes.
var definedKinds = phraseSet(`
	AGGREGATE FUNCTION, AI FUNCTION, ALERT, API INTEGRATION, APPLICATION ROLE,
	AUTHENTICATION POLICY, CATALOG INTEGRATION, DATA METRIC FUNCTION, DATABASE, DATABASE ROLE,
	DYNAMIC TABLE, EXTERNAL ACCESS INTEGRATION, EXTERNAL FUNCTION, FEATURE POLICY, FILE FORMAT,
	FUNCTION, ICEBERG TABLE, MASKING POLICY, NETWORK POLICY, NETWORK RULE,
	NOTIFICATION INTEGRATION, PASSWORD POLICY, PIPE, PROCEDURE, ROLE, ROW ACCESS POLICY, SCHEMA,
	SECRET, SECURITY INTEGRATION, SEMANTIC VIEW, SEQUENCE, SESSION POLICY, SHARE, STAGE,
	STORAGE INTEGRATION, STREAM, TABLE, TAG, TASK, VERSIONED SCHEMA, VIEW, WAREHOUSE
`)

// parseDefineStmt parses the DEFINE of a DCM project's files, which declares an
// object as CREATE would make it, and returns the CREATE. cur is DEFINE.
//
//	DEFINE [ <modifiers> ] <kind> <name> ...
//
// https://docs.snowflake.com/en/user-guide/dcm-projects/dcm-projects-files
func (p *Parser) parseDefineStmt() (ast.Node, error) {
	start := p.advance().Loc // consume DEFINE
	if p.curIs(kwOR) {
		return nil, p.syntaxErrorAtCur()
	}
	m := p.parseCreateMods()
	k := p.matchCreateKind(m)
	if k == nil || !definedKinds[strings.Join(k.words, " ")] || k.startsIfNotExists(p) {
		return nil, p.syntaxErrorAtCur()
	}
	p.inDefine = true
	defer func() { p.inDefine = false }()
	return k.read(p, start, m)
}

// parseCreateMods reads
//
//	[ OR { REPLACE | ALTER } ] [ SECURE ] [ RECURSIVE ]
//	[ LOCAL | GLOBAL ]
//	[ TRANSIENT | [ [ PROCEDURE ] SCOPED ] { TEMP | TEMPORARY | VOLATILE } ] [ SECURE ]
//	[ INLINE ]
func (p *Parser) parseCreateMods() createMods {
	var m createMods
	switch {
	case p.acceptWords("OR", "REPLACE"):
		m |= modOrReplace
	case p.acceptWords("OR", "ALTER"):
		m |= modOrAlter
	}
	if p.acceptWords("SECURE") {
		m |= modSecure
	}
	if p.acceptWords("RECURSIVE") {
		m |= modRecursive
	}
	local := p.acceptWords("LOCAL") || p.acceptWords("GLOBAL")
	for _, scope := range []string{"TEMP", "TEMPORARY", "VOLATILE"} {
		if p.atWords("PROCEDURE", "SCOPED", scope) {
			p.advance() // consume PROCEDURE
		}
		if p.atWords("SCOPED", scope) {
			p.advance() // consume SCOPED
			m |= modScoped
		}
	}
	switch {
	case p.acceptWords("TRANSIENT"):
		m |= modTransient
	case p.acceptWords("TEMP"), p.acceptWords("TEMPORARY"):
		m |= modTemp
	case p.acceptWords("VOLATILE"):
		m |= modVolatile
	}
	if local && m.has(modScope) {
		m |= modLocal
	} else if local {
		m |= modLocalAlone
	}
	if m.has(modSecure) {
		if m.has(modScope) {
			m |= modSecureTemp
		}
	} else if m.has(modScope) && p.acceptWords("SECURE") {
		m |= modSecure | modTempSecure
	}
	if p.acceptWords("INLINE") {
		m |= modInline
	}
	return m
}

// matchCreateKind reports the kind whose keywords start at cur, preferring the
// longest, if it takes the modifiers m. It consumes nothing.
func (p *Parser) matchCreateKind(m createMods) *createKind {
	var best *createKind
	match := func(kinds []*createKind) {
		for _, k := range kinds {
			if m&^k.mods == 0 && (best == nil || len(k.words) > len(best.words)) && p.atWords(k.words...) {
				best = k
			}
		}
	}
	if p.collecting(p.cur) {
		for _, kinds := range createKinds {
			match(kinds) // records the first keyword of each
		}
		return nil
	}
	match(createKinds[strings.ToUpper(p.cur.Str)])
	if best != nil && m.has(modOrAlter) && !best.mods.has(modOrAlterIfNotExists) && best.startsIfNotExists(p) {
		return nil
	}
	return best
}

// startsIfNotExists reports whether IF NOT EXISTS follows the kind's keywords, which
// start at cur.
func (k *createKind) startsIfNotExists(p *Parser) bool {
	return p.atWords(append(k.words[:len(k.words):len(k.words)], "IF", "NOT", "EXISTS")...)
}
