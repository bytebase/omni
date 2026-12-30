package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Integrations, resource monitors, secrets, connections, external volumes and
// git repositories
// ---------------------------------------------------------------------------
//
// They are a name and a bag of properties (properties.go), and a few clauses of
// their own. What each takes is the server's answer, asked of it form by form.

// integrationKind is one kind of object read by this file.
type integrationKind struct {
	words string // the kind's keywords
	kind  ast.IntegrationObjectKind
	mods  createMods // the modifiers of its CREATE

	noWith     bool // CREATE takes no WITH before its properties
	createTags bool // CREATE takes tags
	alterTags  bool // ALTER takes SET TAG and UNSET TAG
	noUnset    bool // ALTER takes no UNSET
	nameless   bool // ALTER takes SET and UNSET without a name
	rename     bool // ALTER takes RENAME TO
	locations  bool // ALTER takes ADD and REMOVE STORAGE_LOCATION
	refresh    bool // ALTER takes REFRESH
}

// integrationKinds are the kinds. ALTER may leave out the word before
// INTEGRATION, which the tree then holds as a storage integration.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-integration
//	https://docs.snowflake.com/en/sql-reference/sql/create-resource-monitor
//	https://docs.snowflake.com/en/sql-reference/sql/create-secret
//	https://docs.snowflake.com/en/sql-reference/sql/create-connection
//	https://docs.snowflake.com/en/sql-reference/sql/create-git-repository
//	https://docs.snowflake.com/en/sql-reference/sql/create-external-volume
var integrationKinds = []*integrationKind{
	{words: "STORAGE INTEGRATION", kind: ast.StorageIntegration, mods: modsObject, alterTags: true, nameless: true, locations: true},
	{words: "API INTEGRATION", kind: ast.APIIntegration, mods: modsObject, alterTags: true, nameless: true},
	{words: "NOTIFICATION INTEGRATION", kind: ast.NotificationIntegration, mods: modsObject, alterTags: true, nameless: true},
	{words: "SECURITY INTEGRATION", kind: ast.SecurityIntegration, mods: modsObject, alterTags: true, nameless: true, refresh: true},
	{words: "CATALOG INTEGRATION", kind: ast.CatalogIntegration, mods: modsObject, alterTags: true, nameless: true},
	{words: "EXTERNAL ACCESS INTEGRATION", kind: ast.ExternalAccessIntegration, mods: modsObject, alterTags: true, nameless: true},
	{words: "RESOURCE MONITOR", kind: ast.ResourceMonitor, mods: modOrReplace, noUnset: true},
	{words: "SECRET", kind: ast.Secret, mods: modsObject, createTags: true, alterTags: true},
	{words: "CONNECTION", kind: ast.Connection, noWith: true, rename: true},
	{words: "GIT REPOSITORY", kind: ast.GitRepository, mods: modsObject | modOrAlterIfNotExists, createTags: true, alterTags: true, rename: true},
	{words: "EXTERNAL VOLUME", kind: ast.ExternalVolume, mods: modOrReplace, nameless: true, rename: true, locations: true},
}

// anyIntegration is ALTER INTEGRATION.
var anyIntegration = &integrationKind{
	words: "INTEGRATION", kind: ast.StorageIntegration, alterTags: true, nameless: true, locations: true, refresh: true,
}

func init() {
	for _, k := range integrationKinds {
		registerCreate(k.words, k.mods, func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
			return p.parseCreateIntegrationStmt(k, start, m)
		})
		if k.kind == ast.Secret {
			// A temporary secret takes no OR ALTER.
			registerCreate(k.words, modOrReplace|modScope, func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
				return p.parseCreateIntegrationStmt(k, start, m)
			})
		}
	}
}

// parseCreateIntegrationStmt parses
//
//	CREATE [ OR { REPLACE | ALTER } ] <kind> [ IF NOT EXISTS ] <name>
//	  [ AS REPLICA OF <organization>.<account>.<connection> ]     a CONNECTION
//	  [ [ WITH ] <property> = <value> ... ]
//	  [ TRIGGERS ON <n> PERCENT DO <action> ... ]                 a RESOURCE MONITOR
//	  [ [ WITH ] TAG ( ... ) ]                                    a SECRET, a GIT REPOSITORY
//
// cur is k's first keyword.
func (p *Parser) parseCreateIntegrationStmt(k *integrationKind, start ast.Loc, m createMods) (ast.Node, error) {
	p.acceptWords(strings.Fields(k.words)...)
	stmt := &ast.CreateIntegrationStmt{
		Kind:      k.kind,
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Temporary: m.has(modScope),
		Loc:       ast.Loc{Start: start.Start},
	}
	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if k.kind == ast.Connection && p.curIs(kwAS) {
		if stmt.Replica, err = p.parseConnectionReplica(); err != nil {
			return nil, err
		}
	}
	if !k.noWith {
		p.acceptWithProperties()
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	if k.kind == ast.ResourceMonitor && p.curIs(kwTRIGGERS) {
		if stmt.Triggers, err = p.parseResourceMonitorTriggers(); err != nil {
			return nil, err
		}
	}
	if k.createTags && p.startsWithTags() {
		if stmt.Tags, err = p.parseWithTags(); err != nil {
			return nil, err
		}
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsIntegration reports the kind whose keywords start at cur, where ALTER
// names one. It consumes nothing.
func (p *Parser) startsIntegration() *integrationKind {
	for _, k := range integrationKinds {
		if p.atWords(strings.Fields(k.words)...) {
			return k
		}
	}
	if p.curIs(kwINTEGRATION) {
		return anyIntegration
	}
	return nil
}

// parseAlterIntegrationStmt parses
//
//	ALTER <kind> [ IF EXISTS ] <name>
//	  { SET <properties> | UNSET <property> [ , ... ] | SET TAG ... | UNSET TAG ... | RENAME TO <new_name> }
//	ALTER RESOURCE MONITOR [ IF EXISTS ] <name> [ SET <properties> ] [ TRIGGERS ... ]
//	ALTER [ SECURITY ] INTEGRATION [ IF EXISTS ] <name> REFRESH <what>
//	ALTER GIT REPOSITORY [ IF EXISTS ] <name> FETCH
//	ALTER CONNECTION [ IF EXISTS ] <name>
//	  { PRIMARY | ENABLE FAILOVER [ TO ACCOUNTS <account> [ , ... ] [ IGNORE EDITION CHECK ] ]
//	  | DISABLE FAILOVER [ TO ACCOUNTS <account> [ , ... ] ] }
//	ALTER EXTERNAL VOLUME [ IF EXISTS ] <name>
//	  { ADD STORAGE_LOCATION = ( ... ) | REMOVE STORAGE_LOCATION '<location>' | UPDATE <properties> }
//
// cur is k's first keyword.
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-integration
//	https://docs.snowflake.com/en/sql-reference/sql/alter-resource-monitor
//	https://docs.snowflake.com/en/sql-reference/sql/alter-connection
//	https://docs.snowflake.com/en/sql-reference/sql/alter-external-volume
func (p *Parser) parseAlterIntegrationStmt(k *integrationKind) (ast.Node, error) {
	stmt := &ast.AlterIntegrationStmt{Kind: k.kind, Loc: ast.Loc{Start: p.cur.Loc.Start}}
	p.acceptWords(strings.Fields(k.words)...)
	err := p.parseIfExists(&stmt.IfExists)
	if err != nil {
		return nil, err
	}
	nameless := k.nameless && p.startsNamelessSet()
	if !nameless {
		if stmt.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}

	switch {
	case nameless:
		stmt.Options, stmt.UnsetProps, err = p.parseNamelessSet()
		stmt.Action = ast.AlterIntegrationSet
		if stmt.UnsetProps != nil {
			stmt.Action = ast.AlterIntegrationUnset
		}
	case k.alterTags && p.curIs(kwSET):
		stmt.Options, stmt.Tags, err = p.parseSet(false)
		stmt.Action = ast.AlterIntegrationSet
		if stmt.Tags != nil {
			stmt.Action = ast.AlterIntegrationSetTag
		}
	case k.alterTags && p.curIs(kwUNSET):
		stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false)
		stmt.Action = ast.AlterIntegrationUnset
		if stmt.UnsetTags != nil {
			stmt.Action = ast.AlterIntegrationUnsetTag
		}
	case p.acceptWords("SET"):
		stmt.Action = ast.AlterIntegrationSet
		if stmt.Options, err = p.parseSetProperties(); err == nil && k.kind == ast.ResourceMonitor && p.curIs(kwTRIGGERS) {
			stmt.Triggers, err = p.parseResourceMonitorTriggers()
		}
	case k.kind == ast.ResourceMonitor && p.curIs(kwTRIGGERS):
		// Held as a SET that sets no property.
		stmt.Action = ast.AlterIntegrationSet
		stmt.Triggers, err = p.parseResourceMonitorTriggers()
	case !k.noUnset && p.acceptWords("UNSET"):
		stmt.Action = ast.AlterIntegrationUnset
		stmt.UnsetProps, err = p.parseUnsetProperties()
	case k.rename && p.curIs(kwRENAME):
		stmt.Action = ast.AlterIntegrationRename
		stmt.NewName, err = p.parseRenameTo()
	case k.refresh && p.acceptWords("REFRESH"):
		stmt.Action = ast.AlterIntegrationRefresh
		if !isNameToken(p.cur.Type) {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Refresh = p.wordText(p.advance())
	case k.kind == ast.GitRepository && p.acceptWords("FETCH"):
		stmt.Action = ast.AlterIntegrationFetch
	case k.kind == ast.Connection && p.acceptWords("PRIMARY"):
		stmt.Action = ast.AlterIntegrationPrimary
	case k.kind == ast.Connection && p.acceptWords("ENABLE", "FAILOVER"):
		stmt.Action = ast.AlterIntegrationEnableFailover
		if stmt.Accounts, err = p.parseToAccounts(); stmt.Accounts != nil {
			p.acceptWords("IGNORE", "EDITION", "CHECK")
		}
	case k.kind == ast.Connection && p.acceptWords("DISABLE", "FAILOVER"):
		stmt.Action = ast.AlterIntegrationDisableFailover
		stmt.Accounts, err = p.parseToAccounts()
	case k.locations && p.acceptWords("ADD"):
		stmt.Action = ast.AlterIntegrationAddLocation
		var opt *ast.CopyOption
		opt, err = p.parseNamedProperty("STORAGE_LOCATION", propGroup)
		stmt.Options = []*ast.CopyOption{opt}
	case k.locations && p.acceptWords("REMOVE", "STORAGE_LOCATION"):
		stmt.Action = ast.AlterIntegrationRemoveLocation
		var tok Token
		tok, err = p.expect(tokString)
		stmt.Location = tok.Str
	case k.kind == ast.ExternalVolume && p.acceptWords("UPDATE"):
		stmt.Action = ast.AlterIntegrationUpdateLocation
		stmt.Options, err = p.parseSetProperties()
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseToAccounts parses the optional TO ACCOUNTS <account> [ , ... ].
func (p *Parser) parseToAccounts() ([]*ast.ObjectName, error) {
	if !p.acceptWords("TO", "ACCOUNTS") {
		return nil, nil
	}
	var accounts []*ast.ObjectName
	for {
		account, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
		if _, ok := p.match(','); !ok {
			return accounts, nil
		}
	}
}

// parseConnectionReplica parses an AS REPLICA OF <org>.<account>.<connection>
// clause. cur is the AS keyword.
func (p *Parser) parseConnectionReplica() (*ast.ConnectionReplica, error) {
	asTok := p.advance() // consume AS
	if _, err := p.expect(kwREPLICA); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwOF); err != nil {
		return nil, err
	}
	src, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	return &ast.ConnectionReplica{
		Source: src,
		Loc:    ast.Loc{Start: asTok.Loc.Start, End: p.prev.Loc.End},
	}, nil
}

// parseResourceMonitorTriggers parses a TRIGGERS clause: the TRIGGERS keyword
// followed by one or more space-separated trigger definitions. cur is the
// TRIGGERS keyword. Per the docs the trigger definitions are NOT comma-separated.
//
//	TRIGGERS ( ON <num> PERCENT DO { SUSPEND | SUSPEND_IMMEDIATE | NOTIFY } )+
func (p *Parser) parseResourceMonitorTriggers() ([]*ast.ResourceMonitorTrigger, error) {
	if _, err := p.expect(kwTRIGGERS); err != nil {
		return nil, err
	}

	var triggers []*ast.ResourceMonitorTrigger
	for p.curIs(kwON) {
		trig, err := p.parseResourceMonitorTrigger()
		if err != nil {
			return nil, err
		}
		triggers = append(triggers, trig)
	}
	if len(triggers) == 0 {
		// TRIGGERS with no trigger definition is a syntax error.
		return nil, p.syntaxErrorAtCur()
	}
	return triggers, nil
}

// parseResourceMonitorTrigger parses one trigger definition:
//
//	ON <num> PERCENT DO { SUSPEND | SUSPEND_IMMEDIATE | NOTIFY }
//
// cur is the ON keyword.
func (p *Parser) parseResourceMonitorTrigger() (*ast.ResourceMonitorTrigger, error) {
	onTok := p.advance() // consume ON
	trig := &ast.ResourceMonitorTrigger{Loc: ast.Loc{Start: onTok.Loc.Start}}

	thresholdTok, err := p.expect(tokInt)
	if err != nil {
		return nil, err
	}
	trig.Threshold = thresholdTok.Ival

	if _, err := p.expect(kwPERCENT); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwDO); err != nil {
		return nil, err
	}

	switch {
	case p.curIs(kwSUSPEND):
		p.advance()
		trig.Action = "SUSPEND"
	case p.curIs(kwSUSPEND_IMMEDIATE):
		p.advance()
		trig.Action = "SUSPEND_IMMEDIATE"
	case p.curIs(kwNOTIFY):
		p.advance()
		trig.Action = "NOTIFY"
	default:
		return nil, p.syntaxErrorAtCur()
	}

	trig.Loc.End = p.prev.Loc.End
	return trig, nil
}
