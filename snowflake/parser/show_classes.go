package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// What a Snowflake account reads after SHOW, asked of it class by class: the
// classes, and the clauses and scopes each takes. An account without the feature
// refuses the JOIN POLICIES and PRIVACY POLICIES of the pages. The reference is
//
//	https://docs.snowflake.com/en/sql-reference/sql/show

// showClauses is a set of the clauses that may follow a SHOW class.
type showClauses uint

const (
	showTerse      showClauses = 1 << iota // SHOW [ AS RESOURCE ] [ TERSE | FULL ] <class>
	showHistory                            // HISTORY
	showLike                               // LIKE '<pattern>'
	showBare                               // no scope at all
	showIn                                 // IN [ <type of sharedScopes> ] <name>
	showInName                             // IN <name>
	showOn                                 // ON <name>
	showAttached                           // ON { ACCOUNT [ <name> ] | <type of attachedTo> <name> }
	showStarts                             // STARTS WITH '<s>'
	showLimit                              // LIMIT <rows>
	showFrom                               // LIMIT <rows> FROM '<s>'
	showPrivileges                         // WITH PRIVILEGES <privilege> [, ...]
	showFilters                            // <filter> = <value> ...
	showOfType                             // OF TYPE <type> [, ...]
	showInstances                          // INSTANCES
	showObject                             // { IN | FOR } [ <type of parameterScopes> ] <name>

	showPage   = showLimit | showFrom
	showCommon = showBare | showTerse | showLike | showIn | showStarts | showPage
	showAll    = showCommon | showHistory | showOn | showPrivileges
)

// showScope is a scope of one class, IN <words> <name>, with the clauses the
// class takes there.
type showScope struct {
	words    string
	clauses  showClauses
	optional bool // the name may be left out
	nameless bool // there is none
	after    bool // the scope follows FOR
}

type showClass struct {
	clauses showClauses
	scopes  map[string]showScope
}

var (
	accountScope    = showScope{words: "ACCOUNT", clauses: showLike}
	appScope        = showScope{words: "APPLICATION", clauses: showTerse}
	appPackageScope = showScope{words: "APPLICATION PACKAGE", clauses: showTerse}
	userScope       = showScope{words: "USER", clauses: showTerse, after: true}
	consumerScope   = showScope{words: "EXTERNAL CONSUMER", clauses: showTerse, after: true}
)

// showClassRows are the SHOW classes, grouped by what they take.
var showClassRows = []struct {
	clauses showClauses
	classes string
	scopes  []showScope
}{
	{showAll, `
		ACCOUNTS, AGENTS, AGGREGATION POLICIES, ALERTS, APPLICATION PACKAGES, APPLICATION ROLES,
		APPLICATION SERVICES, APPLICATIONS, ARTIFACT REPOSITORIES, AVAILABLE ORGANIZATION PROFILES,
		BACKUP POLICIES, BACKUP SETS, BACKUPS, BUILTIN FUNCTIONS, CLASSES, CODE BUNDLES, COLUMNS,
		COMPUTE POOL INSTANCE FAMILIES, COMPUTE POOLS, CONNECTIONS, CONTACTS, CORTEX AGENTS,
		CORTEX BASE MODELS, CORTEX EXTENSIONS, CORTEX SEARCH SERVICES, CUSTOM MCP SERVERS,
		DATA METRIC FUNCTIONS, DATA MOVEMENT RULES, DATABASE ROLES, DATABASES, DATASETS, DBT PROJECTS,
		DCM PROJECTS, DYNAMIC TABLES, ENDPOINTS, EVENT ROUTING TABLES, EVENT TABLES, EXPERIMENTS,
		EXTERNAL AGENTS, EXTERNAL CONSUMERS, EXTERNAL FUNCTIONS, EXTERNAL MCP SERVERS, EXTERNAL TABLES,
		EXTERNAL VOLUMES, FILE FORMATS, GATEWAYS, GIT REPOSITORIES, HYBRID TABLES, ICEBERG TABLES,
		IMAGE REPOSITORIES, IMAGES, INDEXES, INTERACTIVE TABLES, MANAGED ACCOUNTS, MANAGED MCP SERVERS,
		MASKING POLICIES, MATERIALIZED TABLES, MATERIALIZED VIEWS, MCP SERVERS, METADATA CONNECTORS,
		MODEL MONITORS, MODELS, NETWORK POLICIES, NETWORK RULES, NODES, NOTEBOOK PROJECTS, NOTEBOOKS,
		OBJECTS, ONLINE FEATURE TABLES, OPENFLOW CONNECTOR DEFINITIONS, OPENFLOW CONNECTORS,
		OPENFLOW DEPLOYMENTS, OPENFLOW RUNTIMES, ORGANIZATION PROFILES, ORGANIZATION USER GROUPS,
		PACKAGES POLICIES, PIPES, POSTGRES INSTANCES, PROCEDURES, PROFILES, PROJECTION POLICIES,
		PROVISIONED THROUGHPUTS, REGIONS, RESOURCE GROUPS, RESOURCE MONITORS, ROW ACCESS POLICIES,
		SCHEMA VARIABLES, SCHEMAS, SEARCH INDEXES, SECRETS, SEMANTIC VIEWS, SEQUENCES, SERVER POOLS,
		SERVICE CLASSES, SERVICE CONTAINERS, SERVICE INSTANCES, SERVICE VOLUMES, SHARED CONTENT, SHARES,
		SNAPSHOT POLICIES, SNAPSHOT SETS, SNAPSHOTS, STAGES, STORAGE LIFECYCLE POLICIES, STREAMLITS,
		STREAMS, TABLES, TAGS, TYPES, USER FUNCTIONS, USER PROCEDURES, USERS, VIEWS, VOLUMES,
		WAREHOUSES, WORKSPACES
	`, nil},
	{showAll, `FUNCTIONS`, []showScope{{words: "MODEL", clauses: showLike | showPage}}},
	{showAll, `SERVERS`, []showScope{{words: "WAREHOUSE", clauses: showTerse}}},
	{showAll, `ENTITIES`, []showScope{{words: "DCM PROJECT", clauses: showLike | showStarts | showPage}}},
	{showAll, `DEPLOYMENTS`, []showScope{{words: "DCM PROJECT", clauses: showLimit}}},
	{showAll, `VERSIONS`, []showScope{
		{words: "AGENT", clauses: showLike | showPage},
		{words: "APPLICATION PACKAGE", clauses: showTerse | showHistory | showLike},
		{words: "ARTIFACT REPOSITORY", clauses: showTerse | showLike | showLimit},
		{words: "CODE BUNDLE", clauses: showLimit},
		{words: "CORTEX EXTENSION", clauses: showLimit},
		{words: "DATASET", clauses: showLike | showPage},
		{words: "DBT PROJECT", clauses: showLimit},
		{words: "DCM PROJECT", clauses: showLimit},
		{words: "EXTERNAL AGENT", clauses: showLike | showPage},
		{words: "LISTING", clauses: showLimit},
		{words: "MODEL", clauses: showLike | showPage},
		{words: "NOTEBOOK", clauses: showLimit},
		{words: "NOTEBOOK PROJECT", clauses: showLimit},
		{words: "OPENFLOW CONNECTOR", clauses: showLimit},
		{words: "ORGANIZATION PROFILE", clauses: showLimit},
		{words: "STREAMLIT", clauses: showLimit},
		{words: "WORKSPACE", clauses: showLimit},
	}},
	{showCommon | showHistory, `ACTIVITIES, AI GATEWAYS, TEST TAGS`, nil},
	{showAll &^ showPrivileges, `TASKS`, nil},
	{showCommon | showAttached, `
		AUTHENTICATION POLICIES, DATA MOVEMENT POLICIES, FEATURE POLICIES, INGRESS POLICIES,
		MAINTENANCE POLICIES, MULTI PARTY APPROVAL POLICIES, PASSWORD POLICIES,
		RESTRICTED SESSION SCOPES, RSS, SESSION POLICIES
	`, nil},
	{showCommon, `AGENT TASKS, ROLES, TASK GRAPHS`, nil},
	{showCommon, `JOIN POLICIES, PRIVACY POLICIES`, []showScope{
		{words: "ACCOUNT", clauses: showCommon, nameless: true},
	}},
	{showCommon &^ showTerse, `AI FUNCTIONS, USER AI FUNCTIONS`, nil},
	{showCommon, `COMMITTED TASKS`, []showScope{{words: "GRAPH", clauses: showCommon}}},
	{showCommon | showOfType, `JOB SERVICES, SERVICES, SERVICES EXCLUDE JOBS`, nil},
	{showCommon | showFilters, `LISTINGS`, nil},
	{showCommon&^showStarts | showFilters, `AVAILABLE LISTINGS`, nil},
	{showCommon&^showStarts | showOn, `CHANNELS`, nil},
	{showCommon &^ showFrom, `SEMANTIC DIMENSIONS, SEMANTIC FACTS, SEMANTIC METRICS, SEMANTIC VARIABLES`, nil},
	{showBare | showHistory | showLike | showPage, `ORGANIZATION ACCOUNTS`, nil},
	{showBare | showIn, `
		APPROVED SPECIFICATIONS, CONFIGURATIONS, DECLINED SPECIFICATIONS, PENDING SPECIFICATIONS,
		SPECIFICATIONS
	`, nil},
	{showBare | showTerse | showIn, `IMPORTED KEYS, PRIMARY KEYS, UNIQUE KEYS`, nil},
	{showBare | showTerse | showLike | showObject, `PARAMETERS, SET PARAMETERS, UNSET PARAMETERS`, nil},
	{showBare | showTerse | showLike, `VARIABLES`, nil},
	{showBare | showTerse | showLike, `
		API INTEGRATIONS, CATALOG INTEGRATIONS, EXTERNAL ACCESS INTEGRATIONS, INTEGRATIONS,
		NOTIFICATION INTEGRATIONS, OPENFLOW DATA PLANE INTEGRATIONS, OPENFLOW RUNTIME INTEGRATIONS,
		POLARIS INTEGRATIONS, SECURITY INTEGRATIONS, STORAGE INTEGRATIONS
	`, []showScope{{words: "ACCOUNT", clauses: showTerse | showLike}}},
	{showBare | showLike | showInName, `
		FAILOVER GROUPS, GLOBAL DATABASES, REPLICATION DATABASES, REPLICATION SHARES
	`, []showScope{accountScope}},
	{showBare | showLike | showInName, `REPLICATION GROUPS`, []showScope{accountScope, {words: "FAILOVER GROUP"}}},
	{showBare | showLike, `SNOWFLAKE INTELLIGENCES`, []showScope{{words: "ACCOUNT", clauses: showLike, nameless: true}}},
	{showBare | showLike, `REPLICATION ACCOUNTS`, nil},
	{showBare | showLike, `GLOBAL ACCOUNTS`, []showScope{{words: "ORGANIZATION", clauses: showLike}}},
	{showBare | showLike, `ORGANIZATION USERS`, []showScope{{words: "ORGANIZATION USER GROUP", clauses: showLike}}},
	{showBare, `ORGANIZATION CONTRACTS`, nil},
	{showBare | showTerse, `DELEGATED AUTHORIZATIONS`, nil},
	{showBare | showTerse, `LOCKS, TRANSACTIONS`, []showScope{{words: "ACCOUNT", clauses: showTerse, optional: true}}},
	{showBare | showTerse, `MFA METHODS, USER KEY PAIRS, USER MFA METHODS`, []showScope{userScope}},
	{showBare | showTerse, `
		USER PATS, USER PROGRAMMATIC ACCESS TOKENS, USER WORKLOAD IDENTITY AUTHENTICATION METHODS
	`, []showScope{userScope, consumerScope}},
	{0, `AVAILABLE OFFERS`, []showScope{
		{words: "DATA EXCHANGE", clauses: showLike},
		{words: "LISTING", clauses: showLike},
	}},
	{0, `OFFERS, PRICING PLANS`, []showScope{{words: "LISTING", clauses: showLike}}},
	{0, `FILES, PACKAGES`, []showScope{{words: "ARTIFACT REPOSITORY", clauses: showTerse | showLike | showLimit}}},
	{0, `PRIVILEGES, TELEMETRY EVENT DEFINITIONS`, []showScope{appScope}},
	{0, `REFERENCES`, []showScope{{words: "APPLICATION", clauses: showTerse | showLike | showStarts | showPage}}},
	{0, `RELEASE CHANNELS`, []showScope{
		{words: "APPLICATION PACKAGE", clauses: showTerse | showLike},
		{words: "LISTING"},
	}},
	{0, `RELEASE DIRECTIVES`, []showScope{{words: "APPLICATION PACKAGE", clauses: showTerse | showLike}}},
	{0, `PRIVATELINK CONNECTIONS`, []showScope{{words: "POSTGRES INSTANCE", clauses: showLimit}}},
	{0, `RUN METRICS, RUN PARAMETERS, RUNS`, []showScope{{words: "EXPERIMENT", clauses: showLike | showPage}}},
	{showInName | showTerse | showLike, `GIT BRANCHES, GIT TAGS`, []showScope{
		{words: "GIT REPOSITORY", clauses: showTerse | showLike},
	}},
	{showInName, `GIT SECRETS`, nil},
	{0, `EVENT ROUTING TABLE ON ORGANIZATION, OBJECTS OWNED BY APPLICATION`, nil},
	{0, `RULES`, []showScope{{words: "EVENT ROUTING TABLE", clauses: showTerse}}},
}

var showClasses, showClassNames = func() (map[string]showClass, map[string]bool) {
	classes, names := map[string]showClass{}, map[string]bool{}
	for _, row := range showClassRows {
		scopes := map[string]showScope{}
		for _, scope := range row.scopes {
			scopes[scope.words] = scope
		}
		for name := range phraseSet(row.classes) {
			classes[name], names[name] = showClass{row.clauses, scopes}, true
		}
	}
	return classes, names
}()

// sharedScopes are the types of IN <type> <name> that most classes take, and
// bareScopes those of them the name may be left out of. IN <class> <name>, a
// class's instance, is read too.
var sharedScopes = phraseSet(`
	ACCOUNT, APPLICATION, APPLICATION PACKAGE, BACKUP SET, CLASS, COMPUTE POOL, CONNECTION,
	DATA EXCHANGE, DATABASE, FAILOVER GROUP, GATEWAY, IMAGE REPOSITORY, ORGANIZATION, PIPE,
	REPLICATION GROUP, SCHEMA, SERVICE, SNAPSHOT SET, TABLE, VIEW
`)

var bareScopes = phraseSet(`
	ACCOUNT, APPLICATION, BACKUP SET, CONNECTION, DATA EXCHANGE, DATABASE, FAILOVER GROUP,
	ORGANIZATION, PIPE, REPLICATION GROUP, SCHEMA, SNAPSHOT SET, TABLE, VIEW
`)

// parameterScopes are the types of SHOW PARAMETERS { IN | FOR } <type> <name>, and
// bareParameterScopes those that may stand alone.
var parameterScopes = phraseSet(`
	ACCOUNT, AGENT, ALERT, APPLICATION, APPLICATION PACKAGE, APPLICATION ROLE, APPLICATION SERVICE,
	ARTIFACT REPOSITORY, AUTHENTICATION POLICY, BACKUP POLICY, BACKUP SET, CODE BUNDLE, COLUMN,
	COMPUTE POOL, CONNECTION, CONTACT, CORTEX EXTENSION, CORTEX SEARCH SERVICE, DATA EXCHANGE LISTING,
	DATA MOVEMENT POLICY, DATA MOVEMENT RULE, DATABASE, DATABASE ROLE, DBT PROJECT, DCM PROJECT,
	DEPLOYMENT, DYNAMIC TABLE, EVENT TABLE, EXTERNAL AGENT, EXTERNAL TABLE, EXTERNAL VOLUME,
	FAILOVER GROUP, FILE FORMAT, FUNCTION, GIT REPOSITORY, HYBRID TABLE, ICEBERG TABLE,
	IMAGE REPOSITORY, INGRESS POLICY, INTEGRATION, INTERACTIVE TABLE, MASKING POLICY,
	MATERIALIZED VIEW, MCP SERVER, MODEL, MODEL MONITOR, MULTI PARTY APPROVAL POLICY, NETWORK POLICY,
	NETWORK RULE, NOTEBOOK, NOTEBOOK PROJECT, OBJECT, OFFER, ONLINE FEATURE TABLE,
	OPENFLOW CONNECTOR, OPENFLOW DEPLOYMENT, OPENFLOW RUNTIME, ORGANIZATION, ORGANIZATION PROFILE,
	PACKAGES POLICY, PARAMETER, PASSWORD POLICY, PIPE, POSTGRES INSTANCE, PROCEDURE,
	PROVISIONED THROUGHPUT, REPLICATION GROUP, RESOURCE MONITOR, ROLE, ROW ACCESS POLICY, SCHEMA,
	SECRET, SEMANTIC VIEW, SEQUENCE, SERVER, SERVICE, SESSION POLICY, SHARE, SNAPSHOT POLICY,
	SNAPSHOT SET, STAGE, STORAGE LIFECYCLE POLICY, STREAM, STREAMLIT, TABLE, TAG, TASK, TASK GRAPH,
	TYPE, USER, VIEW, VOLUME, WAREHOUSE, WORKSPACE
`)

var bareParameterScopes = phraseSet(`
	ACCOUNT, APPLICATION, CONNECTION, DATABASE, ORGANIZATION, PIPE, SCHEMA, SESSION, TASK, USER, VIEW,
	WAREHOUSE
`)

// showQualifier is a clause of one class, <words> <name>, after the scope.
type showQualifier struct {
	words  string
	scope  string // the scope it needs
	simple bool   // the name has one part
}

var showQualifiers = map[string][]showQualifier{
	// https://docs.snowflake.com/en/sql-reference/sql/show-semantic-dimensions-for-metric
	"SEMANTIC DIMENSIONS": {{words: "FOR METRIC"}},
	// https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-artifact-repository
	"VERSIONS": {
		{words: "FOR PACKAGE", scope: "ARTIFACT REPOSITORY", simple: true},
		{words: "VERSION", scope: "MODEL", simple: true},
	},
	// https://docs.snowflake.com/en/sql-reference/sql/show-release-directives
	"RELEASE DIRECTIVES": {{words: "FOR RELEASE CHANNEL", scope: "APPLICATION PACKAGE", simple: true}},
	// https://docs.snowflake.com/en/sql-reference/sql/show-shared-content
	"SHARED CONTENT": {{words: "FOR VERSION", simple: true}},
	// https://docs.snowflake.com/en/sql-reference/sql/show-functions-in-model
	"FUNCTIONS": {{words: "VERSION", scope: "MODEL", simple: true}},
	// https://docs.snowflake.com/en/sql-reference/sql/show-run-in-experiment
	"RUN METRICS":    {{words: "RUN", scope: "EXPERIMENT", simple: true}},
	"RUN PARAMETERS": {{words: "RUN", scope: "EXPERIMENT", simple: true}},
	// https://docs.snowflake.com/en/sql-reference/sql/show-replication-databases
	"REPLICATION DATABASES": {{words: "WITH PRIMARY"}},
	// https://docs.snowflake.com/en/sql-reference/sql/show-delegated-authorizations
	"DELEGATED AUTHORIZATIONS": {{words: "BY USER"}, {words: "BY"}, {words: "TO SECURITY INTEGRATION"}, {words: "TO"}},
}

// parseShowClass reads what a SHOW lists: a class of showClasses, or a class's
// name for its instances (SHOW SNOWFLAKE.CORE.BUDGET).
func (p *Parser) parseShowClass(stmt *ast.ShowStmt) (showClass, error) {
	notName := func() bool { return !p.curIs('.') }
	switch stmt.ObjectClass = p.acceptPhrase(notName, showClassNames); stmt.ObjectClass {
	case "":
	case "OBJECTS OWNED BY APPLICATION":
		return showClass{}, p.parseShowScopeName(stmt, "APPLICATION")
	case "EVENT ROUTING TABLE ON ORGANIZATION":
		// https://docs.snowflake.com/en/sql-reference/sql/show-event-routing-table-on-organization
		setShowScope(stmt, "ALL APPLICATION LISTINGS")
		return showClass{}, p.expectWords("FOR", "ALL", "APPLICATION", "LISTINGS")
	default:
		return showClasses[stmt.ObjectClass], nil
	}
	name, err := p.parseObjectName()
	if err != nil {
		return showClass{}, err
	}
	if !isClassName(name) {
		return showClass{}, &ParseError{
			Position: name.Loc.Start, End: name.Loc.End,
			Message: "syntax error: SHOW " + strings.ToUpper(name.String()) + " names no object class",
		}
	}
	stmt.ObjectClass = strings.ToUpper(name.String())
	return showClass{clauses: showCommon | showHistory | showInstances}, nil
}

// parseShowScope reads the scope after IN, FOR or ON, and returns the clauses the
// class takes there. cur is that keyword.
func (p *Parser) parseShowScope(stmt *ast.ShowStmt, class showClass) (showClauses, error) {
	keyword := p.advance().Type
	if keyword == kwON {
		return class.clauses, p.parseShowOn(stmt, class)
	}

	own := map[string]bool{}
	for words, scope := range class.scopes {
		own[words] = scope.after == (keyword == kwFOR) && !scope.nameless
	}
	if words := p.acceptPhrase(p.startsScopeName, own); words != "" {
		return class.scopes[words].clauses, p.parseShowScopeName(stmt, words)
	}
	for words, scope := range class.scopes {
		if (scope.optional || scope.nameless) && p.acceptWords(strings.Fields(words)...) {
			setShowScope(stmt, words)
			return scope.clauses, nil
		}
	}

	types, bare := sharedScopes, bareScopes
	switch {
	case class.clauses&showObject != 0:
		types, bare = parameterScopes, bareParameterScopes
	case class.clauses&showInName != 0 && keyword == kwIN:
		return class.clauses, p.parseShowScopeName(stmt, "")
	case class.clauses&showIn == 0 || keyword != kwIN:
		return 0, p.syntaxErrorAtCur()
	}
	if words := p.acceptPhrase(p.startsScopeName, types); words != "" {
		if words == "APPLICATION" && p.curWord("PACKAGE") && !p.nextIs('.') {
			return 0, p.syntaxErrorAtCur() // a package without a name
		}
		return class.clauses, p.parseShowScopeName(stmt, words)
	}
	if words := p.acceptPhrase(func() bool { return true }, bare); words != "" {
		setShowScope(stmt, words)
		return class.clauses, nil
	}
	if err := p.parseShowScopeName(stmt, ""); err != nil {
		return 0, err
	}
	if class.clauses&showIn != 0 && isClassName(stmt.ScopeName) && p.startsScopeName() {
		return class.clauses, p.parseShowScopeName(stmt, strings.ToUpper(stmt.ScopeName.String()))
	}
	return class.clauses, nil
}

// attachedTo are the types a policy is attached to, beside the account.
var attachedTo = phraseSet(`APPLICATION, DATABASE, USER`)

// parseShowOn reads what follows ON: what a policy is attached to, or a name.
//
//	https://docs.snowflake.com/en/sql-reference/sql/show-password-policies
func (p *Parser) parseShowOn(stmt *ast.ShowStmt, class showClass) error {
	if class.clauses&showAttached == 0 {
		if !p.curIs(tokQuotedIdent) && bareScopes[strings.ToUpper(p.cur.Str)] {
			return p.syntaxErrorAtCur()
		}
		return p.parseShowScopeName(stmt, "")
	}
	if p.acceptWords("ACCOUNT") {
		setShowScope(stmt, "ACCOUNT")
		if !p.startsScopeName() {
			return nil
		}
		return p.parseShowScopeName(stmt, "ACCOUNT")
	}
	words := p.acceptPhrase(p.startsScopeName, attachedTo)
	if words == "" {
		return p.syntaxErrorAtCur()
	}
	return p.parseShowScopeName(stmt, words)
}

// setShowScope records words, the keywords of a scope; "" is a name alone, a
// schema's.
func setShowScope(stmt *ast.ShowStmt, words string) {
	switch words {
	case "ACCOUNT":
		stmt.Scope = ast.ShowScopeAccount
	case "DATABASE":
		stmt.Scope = ast.ShowScopeDatabase
	case "", "SCHEMA":
		stmt.Scope = ast.ShowScopeSchema
	case "TABLE":
		stmt.Scope = ast.ShowScopeTable
	case "VIEW":
		stmt.Scope = ast.ShowScopeView
	default:
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = words
	}
}

func (p *Parser) parseShowScopeName(stmt *ast.ShowStmt, words string) error {
	setShowScope(stmt, words)
	name, err := p.parseObjectName()
	stmt.ScopeName = name
	return err
}

// startsScopeName reports whether cur begins a scope's name and not the clause
// after it.
func (p *Parser) startsScopeName() bool {
	return p.startsName() && !p.curIs(kwSTARTS) && !p.curIs(kwLIMIT) && !p.nextIs('=') && !p.atWords("ROOT", "ONLY")
}

// parseShowQualifier reads the qualifier of stmt's class, if one is there.
func (p *Parser) parseShowQualifier(stmt *ast.ShowStmt) error {
	for _, q := range showQualifiers[stmt.ObjectClass] {
		words := strings.Fields(q.words)
		if q.scope != "" && stmt.ScopeText != q.scope || !p.atWords(words...) {
			continue
		}
		start := p.snapshot()
		p.acceptWords(words...)
		if !p.startsName() {
			// SHOW DELEGATED AUTHORIZATIONS BY USER, a name by itself.
			p.restore(start)
			continue
		}
		stmt.Qualifier = q.words
		var err error
		if q.simple {
			stmt.QualifierName, err = p.parseObjectSimpleName()
		} else {
			stmt.QualifierName, err = p.parseObjectName()
		}
		return err
	}
	return nil
}

// parseShowGrantsToShareIn reads the IN APPLICATION PACKAGE <app_package_name>
// that SHOW GRANTS TO SHARE <share_name> may carry.
// https://docs.snowflake.com/en/sql-reference/sql/show-grants
func (p *Parser) parseShowGrantsToShareIn(stmt *ast.ShowStmt) error {
	if stmt.GrantsTo == nil || stmt.GrantsTo.Kind != ast.GranteeShare || !p.acceptWords("IN", "APPLICATION", "PACKAGE") {
		return nil
	}
	name, err := p.parseObjectSimpleName()
	if err != nil {
		return err
	}
	stmt.Scope = ast.ShowScopeOther
	stmt.ScopeText = "APPLICATION PACKAGE"
	stmt.ScopeName = name
	return nil
}
