package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CREATE DATABASE
// ---------------------------------------------------------------------------

// parseCreateDatabaseStmt parses
//
//	CREATE [ OR { REPLACE | ALTER } ] [ TRANSIENT ] DATABASE [ IF NOT EXISTS ] <name>
//	  [ CLONE <source> [ { AT | BEFORE } ( ... ) ] [ <ignore clauses> ]
//	  | FROM SHARE <provider>.<share>
//	  | FROM LISTING { '<listing>' | <listing> }
//	  | AS REPLICA OF <account>.<database> ]
//	  [ <property> = <value> ... ] [ [ WITH ] TAG ( ... ) ] [ [ WITH ] CONTACT ( ... ) ]
//	CREATE ... DATABASE [ IF NOT EXISTS ] <name> FROM BACKUP SET <set> IDENTIFIER '<id>'
//
// The server takes OR ALTER with none of the sources.
// https://docs.snowflake.com/en/sql-reference/sql/create-database
// https://docs.snowflake.com/en/sql-reference/sql/create-database-catalog-linked
func (p *Parser) parseCreateDatabaseStmt(start ast.Loc, m createMods) (ast.Node, error) {
	p.advance() // consume DATABASE
	stmt := &ast.CreateDatabaseStmt{
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Transient: m.has(modTransient),
		Loc:       ast.Loc{Start: start.Start},
	}
	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	if (p.curIs(kwCLONE) || p.curIs(kwFROM) || p.curIs(kwAS)) && stmt.OrAlter {
		return nil, p.syntaxErrorAtCur()
	}
	switch {
	case p.curIs(kwCLONE):
		stmt.Clone, stmt.IgnoreInsufficientRetention, stmt.IgnoreHybridTables, err = p.parseContainerClone()
	case p.acceptWords("FROM", "SHARE"):
		stmt.FromShare, err = p.parseObjectName()
	case p.acceptWords("FROM", "LISTING"):
		var listing string
		if p.curIs(tokString) {
			listing = p.advance().Str
		} else {
			listing, err = p.parseDottedName()
		}
		stmt.FromListing = &listing
	case p.curIs(kwFROM):
		stmt.FromBackupSet, stmt.BackupID, err = p.parseFromBackupSet()
	case p.acceptWords("AS", "REPLICA", "OF"):
		stmt.ReplicaOf, err = p.parseObjectName()
	}
	if err != nil {
		return nil, err
	}
	if stmt.FromBackupSet == nil {
		if stmt.Options, stmt.Tags, err = p.parseTrailer(true); err != nil {
			return nil, err
		}
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseFromBackupSet parses FROM BACKUP SET <set> IDENTIFIER '<id>', which ends
// the statement. cur is FROM.
func (p *Parser) parseFromBackupSet() (*ast.ObjectName, string, error) {
	if err := p.expectWords("FROM", "BACKUP", "SET"); err != nil {
		return nil, "", err
	}
	set, err := p.parseObjectName()
	if err != nil {
		return nil, "", err
	}
	if err := p.expectWords("IDENTIFIER"); err != nil {
		return nil, "", err
	}
	id, err := p.expect(tokString)
	return set, id.Str, err
}

// parseContainerClone parses the CLONE of a database or schema:
//
//	CLONE <source> [ { AT | BEFORE } ( ... ) ]
//	  [ IGNORE TABLES WITH INSUFFICIENT DATA RETENTION ] [ IGNORE HYBRID TABLES ]
//
// with the ignore clauses in either order. The first is about time travel, and
// the server takes it only after AT or BEFORE.
func (p *Parser) parseContainerClone() (clone *ast.CloneSource, insufficient, hybrid bool, err error) {
	if clone, err = p.parseCloneSource(); err != nil {
		return nil, false, false, err
	}
	for {
		switch {
		case !hybrid && p.acceptWords("IGNORE", "HYBRID", "TABLES"):
			hybrid = true
		case !insufficient && clone.AtBefore != "" && p.acceptWords("IGNORE", "TABLES", "WITH", "INSUFFICIENT", "DATA", "RETENTION"):
			insufficient = true
		default:
			return clone, insufficient, hybrid, nil
		}
	}
}

// ---------------------------------------------------------------------------
// CREATE SCHEMA
// ---------------------------------------------------------------------------

// parseCreateSchemaStmt parses
//
//	CREATE [ OR { REPLACE | ALTER } ] [ TRANSIENT | TEMPORARY | VOLATILE ] [ VERSIONED ] SCHEMA
//	  [ IF NOT EXISTS ] <name>
//	  [ CLONE <source> [ { AT | BEFORE } ( ... ) ] [ <ignore clauses> ] ]
//	  [ WITH MANAGED ACCESS ]
//	  [ <property> = <value> ... ] [ [ WITH ] TAG ( ... ) ] [ [ WITH ] CONTACT ( ... ) ]
//	CREATE ... SCHEMA [ IF NOT EXISTS ] <name> FROM BACKUP SET <set> IDENTIFIER '<id>'
//
// https://docs.snowflake.com/en/sql-reference/sql/create-schema
// https://docs.snowflake.com/en/sql-reference/sql/create-versioned-schema
func (p *Parser) parseCreateSchemaStmt(start ast.Loc, m createMods) (ast.Node, error) {
	stmt := &ast.CreateSchemaStmt{
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Transient: m.has(modTransient),
		Temporary: m.has(modTemp),
		Volatile:  m.has(modVolatile),
		Versioned: p.acceptWords("VERSIONED"),
		Loc:       ast.Loc{Start: start.Start},
	}
	p.advance() // consume SCHEMA
	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.curIs(kwCLONE):
		stmt.Clone, stmt.IgnoreInsufficientRetention, stmt.IgnoreHybridTables, err = p.parseContainerClone()
	case p.curIs(kwFROM) && !stmt.Versioned:
		stmt.FromBackupSet, stmt.BackupID, err = p.parseFromBackupSet()
	}
	if err != nil {
		return nil, err
	}
	if stmt.FromBackupSet == nil {
		stmt.ManagedAccess = p.acceptWords("WITH", "MANAGED", "ACCESS")
		if stmt.Options, stmt.Tags, err = p.parseTrailer(true); err != nil {
			return nil, err
		}
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// ALTER dispatch
// ---------------------------------------------------------------------------

// parseAlterStmt dispatches ALTER ... to the appropriate sub-parser.
// Handles DATABASE, SCHEMA, VIEW, and MATERIALIZED VIEW; falls back to
// unsupported for other objects.
func (p *Parser) parseAlterStmt() (ast.Node, error) {
	alterTok := p.advance() // consume ALTER

	// An object read by its documented shape (object.go) is dispatched by the
	// registry before the switch.
	if f := p.matchAlterForm(); f != nil && f.orName {
		return p.parseEither(func() (ast.Node, error) {
			return p.parseAlterObjectStmt(f, alterTok.Loc)
		}, func() (ast.Node, error) {
			return p.parseAlterObjectStmt(f.shorter(), alterTok.Loc)
		})
	} else if f != nil {
		return p.parseAlterObjectStmt(f, alterTok.Loc)
	}
	// Integrations, resource monitors, secrets, ... (integration.go).
	if k := p.startsIntegration(); k != nil {
		return p.parseAlterIntegrationStmt(k)
	}
	// Policies (policy.go).
	if f := p.startsPolicy(); f != nil {
		return p.parseAlterPolicyStmt(alterTok.Loc, f)
	}

	switch {
	case p.startsAlterTable():
		return p.parseAlterTableStmt()
	case p.curIs(kwDATABASE):
		// ALTER DATABASE ROLE ... (T4.6) vs ALTER DATABASE ... (T2.1). DATABASE ROLE
		// is disambiguated by the ROLE keyword following DATABASE.
		if p.nextIs(kwROLE) {
			p.advance() // consume DATABASE
			return p.parseAlterRoleStmt(true)
		}
		return p.parseAlterDatabaseStmt()
	case p.curIs(kwSCHEMA):
		return p.parseAlterSchemaStmt()
	case p.curIs(kwVIEW):
		return p.parseAlterViewStmt()
	case p.curIs(kwMATERIALIZED):
		return p.parseAlterMaterializedViewStmt()
	case p.curIs(kwSTAGE):
		// ALTER STAGE ... (T4.1).
		return p.parseAlterStageStmt()
	case p.curIs(kwFILE_FORMAT), p.curIs(kwFILE):
		// ALTER FILE FORMAT ... (T4.2). FILE FORMAT lexes as one FILE_FORMAT token
		// or two FILE+FORMAT tokens; both dispatch here.
		return p.parseAlterFileFormatStmt()
	case p.curIs(kwPIPE):
		// ALTER PIPE ... (T4.3).
		return p.parseAlterPipeStmt()
	case p.curIs(kwSTREAM):
		// ALTER STREAM ... (T4.3).
		return p.parseAlterStreamStmt()
	case p.curIs(kwTASK):
		// ALTER TASK ... (T4.3), or TASK GRAPH (task_graph.go).
		if p.startsTaskGraph() {
			return p.parseEither(func() (ast.Node, error) {
				return p.parseAlterObjectStmt(taskGraphForm(), alterTok.Loc)
			}, p.parseAlterTaskStmt)
		}
		return p.parseAlterTaskStmt()
	case p.curIs(kwALERT):
		// ALTER ALERT ... (T4.3).
		return p.parseAlterAlertStmt()
	case p.curIs(kwFUNCTION), p.curIs(kwPROCEDURE):
		return p.parseAlterRoutineStmt()
	case p.curIs(kwDYNAMIC):
		// ALTER DYNAMIC TABLE ... (T4.4). The sub-parser consumes DYNAMIC + TABLE.
		return p.parseAlterDynamicTableStmt()
	case p.curIs(kwEXTERNAL) && p.nextIs(kwTABLE):
		return p.parseAlterExternalTableStmt()
	case p.curIs(kwSEQUENCE):
		// ALTER SEQUENCE ... (T4.4).
		return p.parseAlterSequenceStmt()
	case p.curIs(kwWAREHOUSE):
		// ALTER WAREHOUSE ... (gap-warehouse).
		return p.parseAlterWarehouseStmt()
	case p.curIs(kwTAG):
		// ALTER TAG ... (T4.9).
		return p.parseAlterTagStmt()
	case p.curIs(kwSEMANTIC):
		// ALTER SEMANTIC VIEW ... (T4.9). The sub-parser consumes SEMANTIC + VIEW.
		return p.parseAlterSemanticViewStmt()
	case p.curIs(kwDATASET):
		// ALTER DATASET ... { ADD | DROP } VERSION. The sub-parser consumes DATASET.
		return p.parseAlterDatasetStmt(alterTok.Loc)
	case p.curIs(kwFAILOVER), p.curIs(kwREPLICATION):
		// ALTER { FAILOVER | REPLICATION } GROUP ... (T4.8). The sub-parser consumes
		// the kind keyword + GROUP.
		return p.parseAlterReplicationGroupStmt()
	case p.curIs(kwACCOUNT):
		// ALTER ACCOUNT ... (T4.8). The sub-parser consumes ACCOUNT.
		return p.parseAlterAccountStmt()
	case p.curIs(kwSHARE):
		// ALTER SHARE ... (T4.8).
		return p.parseAlterShareStmt()
	case p.curIs(kwROLE):
		// ALTER ROLE ... (T4.6). DATABASE ROLE is dispatched by the kwDATABASE case.
		return p.parseAlterRoleStmt(false)
	case p.curIs(kwUSER):
		// ALTER USER ... (T4.6).
		return p.parseAlterUserStmt()
	case p.curIs(kwNETWORK) && p.nextWord("RULE"):
		return p.parseAlterNetworkRuleStmt()
	case p.curIs(kwSESSION) && (p.nextIs(kwSET) || p.nextIs(kwUNSET)):
		// SESSION POLICY went to the policies above.
		return p.parseAlterSessionStmt()
	case p.startsClass():
		return p.parseAlterClassInstance(alterTok.Loc.Start)
	default:
		return p.unsupported("ALTER")
	}
}

// ---------------------------------------------------------------------------
// ALTER DATABASE
// ---------------------------------------------------------------------------

// parseAlterDatabaseStmt parses
//
//	ALTER DATABASE [ IF EXISTS ] [ <name> ] { SET <properties> | UNSET <property> [ , ... ] }
//	ALTER DATABASE [ IF EXISTS ] <name>
//	  { RENAME TO <new_name> | SWAP WITH <other>
//	  | SET { TAG ... | CONTACT ... } | UNSET { TAG ... | CONTACT ... | DCM PROJECT }
//	  | SET FEATURE POLICY <policy> [ FORCE ] | UNSET FEATURE POLICY
//	  | { ENABLE | DISABLE } { REPLICATION | FAILOVER }
//	      [ TO ACCOUNTS <account> [ , ... ] [ IGNORE EDITION CHECK ] ]
//	  | REFRESH | PRIMARY | { SUSPEND | RESUME } DISCOVERY | UPDATE LINKED_CATALOG ... }
//
// cur is DATABASE.
// https://docs.snowflake.com/en/sql-reference/sql/alter-database
// https://docs.snowflake.com/en/sql-reference/sql/alter-database-catalog-linked
func (p *Parser) parseAlterDatabaseStmt() (ast.Node, error) {
	stmt := &ast.AlterDatabaseStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	err := p.parseIfExists(&stmt.IfExists)
	if err != nil {
		return nil, err
	}
	if p.startsNamelessSet() {
		if stmt.Options, stmt.UnsetProps, err = p.parseNamelessSet(); err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterDBSet
		if stmt.UnsetProps != nil {
			stmt.Action = ast.AlterDBUnset
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	switch {
	case p.curIs(kwRENAME):
		stmt.Action = ast.AlterDBRename
		stmt.NewName, err = p.parseRenameTo()
	case p.acceptWords("SWAP", "WITH"):
		stmt.Action = ast.AlterDBSwap
		stmt.NewName, err = p.parseObjectName()
	case p.acceptWords("SET", "FEATURE", "POLICY"):
		stmt.Action = ast.AlterDBSetFeaturePolicy
		stmt.FeaturePolicy, err = p.parseObjectName()
		stmt.Force = p.acceptWords("FORCE")
	case p.acceptWords("UNSET", "FEATURE", "POLICY"):
		stmt.Action = ast.AlterDBUnsetFeaturePolicy
	case p.curIs(kwSET):
		stmt.Options, stmt.Tags, err = p.parseSet(true)
		stmt.Action = ast.AlterDBSet
		if stmt.Tags != nil {
			stmt.Action = ast.AlterDBSetTag
		}
	case p.curIs(kwUNSET):
		stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(true, true)
		stmt.Action = ast.AlterDBUnset
		if stmt.UnsetTags != nil {
			stmt.Action = ast.AlterDBUnsetTag
		}
	case p.acceptWords("SUSPEND", "DISCOVERY"):
		stmt.Action = ast.AlterDBSuspendDiscovery
	case p.acceptWords("RESUME", "DISCOVERY"):
		stmt.Action = ast.AlterDBResumeDiscovery
	case p.acceptWords("UPDATE", "LINKED_CATALOG"):
		stmt.Action = ast.AlterDBUpdateLinkedCatalog
		stmt.LinkedCatalog, err = p.parseLinkedCatalogUpdate()
	case p.acceptWords("ENABLE", "REPLICATION"):
		stmt.Action = ast.AlterDBEnableReplication
		err = p.parseReplicationAccounts(stmt)
	case p.acceptWords("ENABLE", "FAILOVER"):
		stmt.Action = ast.AlterDBEnableFailover
		err = p.parseReplicationAccounts(stmt)
	case p.acceptWords("DISABLE", "REPLICATION"):
		stmt.Action = ast.AlterDBDisableReplication
		err = p.parseReplicationAccounts(stmt)
	case p.acceptWords("DISABLE", "FAILOVER"):
		stmt.Action = ast.AlterDBDisableFailover
		err = p.parseReplicationAccounts(stmt)
	case p.acceptWords("REFRESH"):
		stmt.Action = ast.AlterDBRefresh
	case p.acceptWords("PRIMARY"):
		stmt.Action = ast.AlterDBPrimary
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseNamelessSet parses SET <properties> or UNSET <property> [ , ... ], which is
// all an ALTER that leaves out its object's name takes. cur is SET or UNSET.
func (p *Parser) parseNamelessSet() (opts []*ast.CopyOption, unset []string, err error) {
	if p.advance().Type == kwSET {
		opts, err = p.parseSetProperties()
	} else {
		unset, err = p.parseUnsetProperties()
	}
	return opts, unset, err
}

// parseReplicationAccounts parses the optional
//
//	TO ACCOUNTS <account> [ , ... ] [ IGNORE EDITION CHECK ]
//
// of ALTER DATABASE's replication actions.
func (p *Parser) parseReplicationAccounts(stmt *ast.AlterDatabaseStmt) error {
	var err error
	if stmt.Accounts, err = p.parseToAccounts(); err != nil || stmt.Accounts == nil {
		return err
	}
	stmt.IgnoreEdition = p.acceptWords("IGNORE", "EDITION", "CHECK")
	return nil
}

// parseLinkedCatalogUpdate parses what follows ALTER DATABASE ... UPDATE
// LINKED_CATALOG:
//
//	ADD ( '<namespace>' [ , ... ] ) TO <property>
//	REMOVE ( '<namespace>' [ , ... ] ) FROM <property>
//	UNSET <property> [ , ... ]
//	SET <property> = <value> [ ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-database-catalog-linked
func (p *Parser) parseLinkedCatalogUpdate() (*ast.LinkedCatalogUpdate, error) {
	upd := &ast.LinkedCatalogUpdate{}
	var err error
	switch {
	case p.curIs(kwADD), p.curIs(kwREMOVE):
		upd.Op = strings.ToUpper(p.advance().Str)
		joiner := kwTO
		if upd.Op == "REMOVE" {
			joiner = kwFROM
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		if upd.Namespaces, err = p.parseTagStringList(); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		if _, err := p.expect(joiner); err != nil {
			return nil, err
		}
		upd.Target, err = p.parseDottedName()
	case p.acceptWords("UNSET"):
		upd.Op = "UNSET"
		upd.UnsetProps, err = p.parseUnsetProperties()
	case p.acceptWords("SET"):
		upd.Op = "SET"
		upd.Options, err = p.parseSetProperties()
	default:
		err = p.syntaxErrorAtCur()
	}
	return upd, err
}

// ---------------------------------------------------------------------------
// ALTER SCHEMA
// ---------------------------------------------------------------------------

// parseAlterSchemaStmt parses
//
//	ALTER SCHEMA [ IF EXISTS ] [ <name> ] { SET <properties> | UNSET <property> [ , ... ] }
//	ALTER SCHEMA [ IF EXISTS ] <name>
//	  { RENAME TO <new_name> | SWAP WITH <other>
//	  | SET { TAG ... | CONTACT ... } | UNSET { TAG ... | CONTACT ... | DCM PROJECT }
//	  | { ENABLE | DISABLE } MANAGED ACCESS }
//
// cur is SCHEMA. https://docs.snowflake.com/en/sql-reference/sql/alter-schema
func (p *Parser) parseAlterSchemaStmt() (ast.Node, error) {
	stmt := &ast.AlterSchemaStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	err := p.parseIfExists(&stmt.IfExists)
	if err != nil {
		return nil, err
	}
	if p.startsNamelessSet() {
		if stmt.Options, stmt.UnsetProps, err = p.parseNamelessSet(); err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterSchemaSet
		if stmt.UnsetProps != nil {
			stmt.Action = ast.AlterSchemaUnset
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	switch {
	case p.curIs(kwRENAME):
		stmt.Action = ast.AlterSchemaRename
		stmt.NewName, err = p.parseRenameTo()
	case p.acceptWords("SWAP", "WITH"):
		stmt.Action = ast.AlterSchemaSwap
		stmt.NewName, err = p.parseObjectName()
	case p.curIs(kwSET):
		stmt.Options, stmt.Tags, err = p.parseSet(true)
		stmt.Action = ast.AlterSchemaSet
		if stmt.Tags != nil {
			stmt.Action = ast.AlterSchemaSetTag
		}
	case p.curIs(kwUNSET):
		stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(true, true)
		stmt.Action = ast.AlterSchemaUnset
		if stmt.UnsetTags != nil {
			stmt.Action = ast.AlterSchemaUnsetTag
		}
	case p.curIs(kwADD), p.curIs(kwDROP), p.curWord("MODIFY"):
		// https://docs.snowflake.com/en/sql-reference/sql/alter-schema
		kind := ast.DataMetricAdd
		if p.curIs(kwDROP) {
			kind = ast.DataMetricDrop
		} else if !p.curIs(kwADD) {
			kind = ast.DataMetricModify
		}
		p.advance() // consume ADD, DROP or MODIFY
		stmt.Action = ast.AlterSchemaDataMetric
		stmt.DataMetric, err = p.parseDataMetricAction(kind)
	case p.acceptWords("ENABLE", "MANAGED", "ACCESS"):
		stmt.Action = ast.AlterSchemaEnableManagedAccess
	case p.acceptWords("DISABLE", "MANAGED", "ACCESS"):
		stmt.Action = ast.AlterSchemaDisableManagedAccess
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// ALTER SESSION
// ---------------------------------------------------------------------------

// parseAlterSessionStmt parses ALTER SESSION { SET <properties> | UNSET <parameter>
// [ , ... ] }. cur is SESSION.
// https://docs.snowflake.com/en/sql-reference/sql/alter-session
func (p *Parser) parseAlterSessionStmt() (ast.Node, error) {
	stmt := &ast.AlterSessionStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if p.acceptWords("UNSET", "ALL") {
		stmt.UnsetKeys = []string{"ALL"}
	} else if stmt.Options, stmt.UnsetKeys, err = p.parseNamelessSet(); err != nil {
		return nil, err
	}
	stmt.Action = ast.AlterSessionSet
	if stmt.UnsetKeys != nil {
		stmt.Action = ast.AlterSessionUnset
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Words
// ---------------------------------------------------------------------------

// isNameWordTok reports whether tok is an unquoted name word: an identifier or
// a keyword.
func isNameWordTok(tok Token) bool {
	return tok.Type == tokIdent || tok.Type >= 700
}

// tokIsWord reports whether tok is the unquoted name word upper (an identifier
// or keyword spelled so, case-insensitively). Unlike curIsWord it never
// matches a string literal or quoted identifier with that text.
func tokIsWord(tok Token, upper string) bool {
	return isNameWordTok(tok) && strings.EqualFold(tok.Str, upper)
}
