package parser

import (
	"slices"
	"strings"
)

// The statements that manage Unity Catalog objects, and the privileges, tags,
// comments and policies on them. Each function names its page of
// https://docs.databricks.com/aws/en/sql/language-manual/; where the page and
// the pinned workspace disagree the workspace decides, as
// testdata/compat.tsv records.

// parseCreateCatalog parses CREATE CATALOG (sql-ref-syntax-ddl-create-catalog).
func (p *Parser) parseCreateCatalog(start int) (Statement, error) {
	if err := p.expectWords("CATALOG"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseCatalogIdentifierReference()
	if err != nil {
		return nil, err
	}
	seen := clauseSet{}
	for {
		var clause string
		var parse func() error
		switch {
		case p.atWords("USING", "SHARE"):
			clause = "USING SHARE"
			parse = func() error {
				p.matchWords("USING", "SHARE")
				return p.parseNameWithParts(2)
			}
		case p.atWords("MANAGED", "LOCATION"):
			clause, parse = "MANAGED LOCATION", p.parseManagedLocation
		case p.atWords("RETAIN", "DROPPED"):
			clause, parse = "RETAIN DROPPED", func() error { return p.parseRetainDropped("FOR") }
		case p.cur().Kind == kwCOMMENT:
			clause, parse = "COMMENT", p.parseCommentSpec
		case p.atWords("DEFAULT", "COLLATION"):
			clause, parse = "DEFAULT COLLATION", p.parseCollationSpec
		default:
			return p.stmtFrom(start, StmtCreateObject, "CATALOG", target), nil
		}
		if err := p.once(seen, clause); err != nil {
			return nil, err
		}
		if err := parse(); err != nil {
			return nil, err
		}
	}
}

// parseNameWithParts parses a name of exactly n parts.
func (p *Parser) parseNameWithParts(n int) error {
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return err
	}
	if !isPartCount(name, n) {
		return p.errorf("name %q must have %d parts", name, n)
	}
	return nil
}

// parseCreateForeignCatalog parses CREATE FOREIGN CATALOG
// (sql-ref-syntax-ddl-create-catalog). The page puts COMMENT before OPTIONS;
// the workspace takes either order.
func (p *Parser) parseCreateForeignCatalog(start int) (Statement, error) {
	if err := p.expectWords("FOREIGN", "CATALOG"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if err := p.expectWords("USING", "CONNECTION"); err != nil {
		return nil, err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return nil, err
	}
	seen := clauseSet{}
	for p.cur().Kind == kwCOMMENT || p.cur().Kind == kwOPTIONS {
		parse := p.parseOptionList
		clause := "OPTIONS"
		if p.cur().Kind == kwCOMMENT {
			clause, parse = "COMMENT", p.parseCommentSpec
		}
		if err := p.once(seen, clause); err != nil {
			return nil, err
		}
		if err := parse(); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtCreateObject, "CATALOG", target), nil
}

// parseCreateConnection parses CREATE (CONNECTION | SERVER)
// (sql-ref-syntax-ddl-create-connection).
func (p *Parser) parseCreateConnection(start int) (Statement, error) {
	if !p.matchAnyWord("CONNECTION", "SERVER") {
		return nil, p.errorf("expected CONNECTION or SERVER")
	}
	p.matchIfNotExists()
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if err := p.expectWords("TYPE"); err != nil {
		return nil, err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return nil, err
	}
	if err := p.parseOptionList(); err != nil {
		return nil, err
	}
	if err := p.parseOptionalComment(); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtCreateObject, "CONNECTION", target), nil
}

func (p *Parser) parseOptionalComment() error {
	if p.cur().Kind != kwCOMMENT {
		return nil
	}
	return p.parseCommentSpec()
}

// parseCreateExternalLocation parses CREATE EXTERNAL LOCATION
// (sql-ref-syntax-ddl-create-location).
func (p *Parser) parseCreateExternalLocation(start int) (Statement, error) {
	if err := p.expectWords("EXTERNAL", "LOCATION"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if err := p.expectWords("URL"); err != nil {
		return nil, err
	}
	if err := p.parseStringLit(); err != nil {
		return nil, err
	}
	if err := p.parseCredentialClause(true); err != nil {
		return nil, err
	}
	if err := p.parseOptionalComment(); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtCreateObject, "EXTERNAL LOCATION", target), nil
}

// parseCreateRecipient parses CREATE RECIPIENT
// (sql-ref-syntax-ddl-create-recipient).
func (p *Parser) parseCreateRecipient(start int) (Statement, error) {
	if err := p.expectWords("RECIPIENT"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if p.matchWords("USING", "ID") {
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
	}
	if err := p.parseOptionalComment(); err != nil {
		return nil, err
	}
	if p.match(kwPROPERTIES) {
		if err := p.parseLooseProperties(); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtCreateObject, "RECIPIENT", target), nil
}

// parseCreateShare parses CREATE SHARE (sql-ref-syntax-ddl-create-share).
func (p *Parser) parseCreateShare(start int) (Statement, error) {
	if err := p.expectWords("SHARE"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if err := p.parseOptionalComment(); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtCreateObject, "SHARE", target), nil
}

// parseCreateVolume parses CREATE [EXTERNAL] VOLUME
// (sql-ref-syntax-ddl-create-volume). Only an external volume has a LOCATION,
// and it must have one.
func (p *Parser) parseCreateVolume(start int) (Statement, error) {
	external := p.match(kwEXTERNAL)
	if err := p.expectWords("VOLUME"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	seen := clauseSet{}
	for p.cur().Kind == kwCOMMENT || (external && p.cur().Kind == kwLOCATION) {
		clause, parse := "COMMENT", p.parseCommentSpec
		if p.cur().Kind == kwLOCATION {
			clause, parse = "LOCATION", p.parseLocationSpec
		}
		if err := p.once(seen, clause); err != nil {
			return nil, err
		}
		if err := parse(); err != nil {
			return nil, err
		}
	}
	if external && !seen["LOCATION"] {
		return nil, p.errorf("CREATE EXTERNAL VOLUME requires a LOCATION")
	}
	return p.stmtFrom(start, StmtCreateObject, "VOLUME", target), nil
}

// parseCreateGroup parses CREATE GROUP (security-create-group).
func (p *Parser) parseCreateGroup(start int) (Statement, error) {
	if err := p.expectWords("GROUP"); err != nil {
		return nil, err
	}
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if p.match(kwWITH) {
		users := p.match(kwUSER)
		if users {
			if err := p.parsePrincipalList(); err != nil {
				return nil, err
			}
		}
		if p.match(kwGROUP) {
			if err := p.parsePrincipalList(); err != nil {
				return nil, err
			}
		} else if !users {
			return nil, p.errorf("expected USER or GROUP, got %q", p.cur().Text)
		}
	}
	return p.stmtFrom(start, StmtCreateObject, "GROUP", target), nil
}

// policyScopes are what a policy can be attached to
// (sql-ref-syntax-ddl-create-policy).
var policyScopes = []securable{
	{"CATALOG", oneName},
	{"METASTORE", noName},
	{"SCHEMA", anyName},
	{"DATABASE", anyName},
	{"TABLE", anyName},
	{"MODEL PROVIDER SERVICE", anyName},
	{"MODEL SERVICE", anyName},
	{"MODEL", anyName},
	{"MCP SERVICE", anyName},
	{"AGENT SERVICE", anyName},
	{"SKILL", anyName},
}

// parsePolicyScopeToEnd parses ON scope at the end of a statement.
func (p *Parser) parsePolicyScopeToEnd() error {
	if _, err := p.expect(kwON); err != nil {
		return err
	}
	_, _, err := p.parseSecurable(policyScopes, p.isStatementEnd)
	return err
}

// parseCreatePolicy parses CREATE [OR REPLACE] POLICY
// (sql-ref-syntax-ddl-create-policy).
func (p *Parser) parseCreatePolicy(start int) (Statement, error) {
	if err := p.expectWords("POLICY"); err != nil {
		return nil, err
	}
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	atBody := func() bool {
		return p.cur().Kind == kwCOMMENT || p.cur().Kind == kwTO ||
			p.atWords("ROW", "FILTER") || p.atWords("COLUMN", "MASK")
	}
	if _, _, err := p.parseSecurable(policyScopes, atBody); err != nil {
		return nil, err
	}
	if err := p.parseOptionalComment(); err != nil {
		return nil, err
	}
	rowFilter := p.matchWords("ROW", "FILTER")
	columnMask := !rowFilter && p.matchWords("COLUMN", "MASK")
	if rowFilter || columnMask {
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return nil, err
		}
	}
	if err := p.parsePolicyPrincipals(); err != nil {
		return nil, err
	}
	if !rowFilter && !columnMask {
		if !p.matchAnyWord("GRANT", "DENY") {
			return nil, p.errorf("expected GRANT or DENY in CREATE POLICY, got %q", p.cur().Text)
		}
		if err := p.parseFreeWordList(kwFOR); err != nil {
			return nil, err
		}
	}
	if err := p.expectWords("FOR"); err != nil {
		return nil, err
	}
	if !p.match(kwTABLES) && (rowFilter || columnMask || !p.matchWords("MODEL", "SERVICES") &&
		!p.matchAnyWord("CATALOGS", "SCHEMAS", "VOLUMES", "FUNCTIONS", "MODELS", "SECRETS")) {
		return nil, p.errorf("unexpected token %q after FOR in CREATE POLICY", p.cur().Text)
	}
	if p.match(kwWHEN) {
		if _, err := p.parseExpression(); err != nil {
			return nil, err
		}
	}
	if rowFilter || columnMask {
		if err := p.parsePolicyColumns(columnMask); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtCreateObject, "POLICY", target), nil
}

func (p *Parser) parsePolicyPrincipals() error {
	if _, err := p.expect(kwTO); err != nil {
		return err
	}
	if err := p.parsePrincipalList(); err != nil {
		return err
	}
	if p.match(kwEXCEPT) {
		return p.parsePrincipalList()
	}
	return nil
}

// parsePolicyColumns parses what a row filter or column mask policy says about
// columns: MATCH COLUMNS, then ON COLUMN for a mask, then USING COLUMNS.
func (p *Parser) parsePolicyColumns(columnMask bool) error {
	if p.matchWords("MATCH", "COLUMNS") {
		for {
			if _, err := p.parseExpression(); err != nil {
				return err
			}
			if p.match(kwAS) {
				if _, err := p.parseErrorCapturingIdentifier(); err != nil {
					return err
				}
			} else if p.cur().Kind.isIdentifier() && !p.atWords("ON", "COLUMN") && !p.atWords("USING", "COLUMNS") {
				p.advanceName()
			}
			if !p.match(tokComma) {
				break
			}
		}
	}
	if columnMask {
		if err := p.expectWords("ON", "COLUMN"); err != nil {
			return err
		}
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
	}
	if p.atWords("USING", "COLUMNS") {
		return p.parseUsingColumns()
	}
	return nil
}

// parseUsingColumns parses USING COLUMNS (argument, ...)
// (sql-ref-syntax-ddl-column-mask).
func (p *Parser) parseUsingColumns() error {
	if err := p.expectWords("USING", "COLUMNS"); err != nil {
		return err
	}
	return p.parseFilterArguments(false)
}

// parseFilterArguments parses the parenthesized columns and constants a row
// filter or mask function is called with.
func (p *Parser) parseFilterArguments(allowEmpty bool) error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if allowEmpty && p.match(tokRParen) {
		return nil
	}
	for {
		if p.canStartConstant() {
			if err := p.parseConstant(); err != nil {
				return err
			}
		} else if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseFreeWordList parses a comma-separated list of privileges up to the
// token stop. The workspace reads a privilege as one to three words and
// checks later which privilege it is.
func (p *Parser) parseFreeWordList(stop TokenKind) error {
	const maxWords = 3
	for {
		words := 0
		for p.cur().Kind.isIdentifier() && p.cur().Kind != stop {
			p.advanceName()
			words++
		}
		if words == 0 || words > maxWords {
			return p.errorf("expected a privilege of one to %d words before %q", maxWords, p.cur().Text)
		}
		if !p.match(tokComma) {
			return nil
		}
	}
}

// parseAlterObject parses ALTER for the objects that have no other ALTER
// function. A statement no typed form takes may still set an owner on an
// object whose keyword is its name: `ALTER CATALOG OWNER TO a` alters a table
// named catalog.
func (p *Parser) parseAlterObject(start int) (Statement, error) {
	var stmt *ParsedStmt
	typed := func(objectType string, name nameParts, action func() error) func() error {
		return func() error {
			if err := p.expectWords(strings.Fields(objectType)...); err != nil {
				return err
			}
			target, err := p.parseNameOf(name)
			if err != nil {
				return err
			}
			if err := action(); err != nil {
				return err
			}
			stmt = p.stmtFrom(start, StmtAlterObject, objectType, target)
			return nil
		}
	}
	forms := []func() error{}
	switch {
	case p.atWords("CATALOG"):
		forms = append(forms,
			typed("CATALOG", oneName, p.parseAlterCatalogAction),
			// ALTER CATALOG SET TAGS alters the current catalog.
			typed("CATALOG", noName, p.parseTagsClause))
	case p.atWords("CONNECTION"), p.atWords("SERVER"):
		forms = append(forms, typed(strings.ToUpper(p.cur().Text), oneName, p.parseAlterConnectionAction))
	case p.atWords("CREDENTIAL"):
		forms = append(forms, typed("CREDENTIAL", oneName, p.parseRenameOrOwner))
	case p.atWords("STORAGE", "CREDENTIAL"):
		forms = append(forms, typed("STORAGE CREDENTIAL", oneName, p.parseRenameOrOwner))
	case p.atWords("SERVICE", "CREDENTIAL"):
		forms = append(forms, typed("SERVICE CREDENTIAL", oneName, p.parseRenameOrOwner))
	case p.atWords("EXTERNAL", "LOCATION"):
		forms = append(forms, typed("EXTERNAL LOCATION", oneName, p.parseAlterLocationAction))
	case p.atWords("PROVIDER"):
		forms = append(forms, typed("PROVIDER", oneName, p.parseRenameOrOwner))
	case p.atWords("RECIPIENT"):
		forms = append(forms, typed("RECIPIENT", oneName, p.parseAlterRecipientAction))
	case p.atWords("SHARE"):
		forms = append(forms, typed("SHARE", oneName, p.parseAlterShareAction))
	case p.atWords("GROUP"):
		forms = append(forms, typed("GROUP", oneName, p.parseAlterGroupAction))
	case p.atWords("VOLUME"):
		forms = append(forms, typed("VOLUME", anyName, p.parseAlterVolumeAction))
	}
	forms = append(forms, func() error {
		target, err := p.parseMultipartIdentifier()
		if err != nil {
			return err
		}
		if err := p.parseOwnerTo(); err != nil {
			return err
		}
		stmt = p.stmtFrom(start, StmtAlterTable, "", target)
		return nil
	})
	if err := p.firstComplete(forms...); err != nil {
		return nil, err
	}
	return stmt, nil
}

func (p *Parser) parseRenameOrOwner() error {
	if p.cur().Kind == kwRENAME {
		return p.parseRenameTo()
	}
	return p.parseOwnerTo()
}

// parseAlterContainerAction parses the actions ALTER CATALOG and ALTER SCHEMA
// share. It reports false when none of them comes next.
func (p *Parser) parseAlterContainerAction() (bool, error) {
	switch {
	case p.atOwnerTo():
		return true, p.parseOwnerTo()
	case p.atTagsClause():
		return true, p.parseTagsClause()
	case p.atPredictiveOptimization():
		return true, p.parsePredictiveOptimization()
	case p.atWords("DEFAULT", "COLLATION"):
		return true, p.parseCollationSpec()
	case p.matchWords("SET", "MANAGED"):
		return true, p.parseManagedLocationTail()
	case p.atWords("RETAIN", "DROPPED"), p.atWords("SET", "RETAIN"):
		p.matchWords("SET")
		return true, p.parseRetainDropped("TO")
	}
	return false, nil
}

func (p *Parser) parseManagedLocationTail() error {
	if err := p.expectWords("LOCATION"); err != nil {
		return err
	}
	return p.parseStringLit()
}

// parseAlterCatalogAction: sql-ref-syntax-ddl-alter-catalog.
func (p *Parser) parseAlterCatalogAction() error {
	if p.cur().Kind == kwOPTIONS {
		repeated, err := p.parseOptionKeys()
		if err == nil && repeated != "" {
			err = p.errorf("duplicate option %q in ALTER CATALOG", repeated)
		}
		return err
	}
	ok, err := p.parseAlterContainerAction()
	if !ok {
		return p.errorf("unexpected token %q in ALTER CATALOG", p.cur().Text)
	}
	return err
}

// parseAlterConnectionAction: sql-ref-syntax-ddl-alter-connection.
func (p *Parser) parseAlterConnectionAction() error {
	if p.cur().Kind == kwOPTIONS {
		return p.parseOptionList()
	}
	return p.parseRenameOrOwner()
}

// parseAlterLocationAction: sql-ref-syntax-ddl-alter-location.
func (p *Parser) parseAlterLocationAction() error {
	switch {
	case p.matchWords("SET", "URL"):
		if err := p.parseStringLit(); err != nil {
			return err
		}
		p.matchWords("FORCE")
		return nil
	case p.matchWords("SET", "STORAGE", "CREDENTIAL"):
		_, err := p.parseErrorCapturingIdentifier()
		return err
	}
	return p.parseRenameOrOwner()
}

// parseAlterRecipientAction: sql-ref-syntax-ddl-alter-recipient.
func (p *Parser) parseAlterRecipientAction() error {
	switch {
	case p.matchWords("SET", "PROPERTIES"):
		return p.parseLooseProperties()
	case p.matchWords("UNSET", "PROPERTIES"):
		return p.parsePropertyKeyList()
	}
	return p.parseRenameOrOwner()
}

// parseAlterVolumeAction: sql-ref-syntax-ddl-alter-volume.
func (p *Parser) parseAlterVolumeAction() error {
	switch {
	case p.atTagsClause():
		return p.parseTagsClause()
	case p.matchWords("RENAME", "TO"):
		_, err := p.parseMultipartIdentifier()
		return err
	}
	return p.parseOwnerTo()
}

// parseAlterGroupAction: security-alter-group. The page repeats the member
// lists; the workspace takes one.
func (p *Parser) parseAlterGroupAction() error {
	if !p.match(kwADD, kwDROP) {
		return p.errorf("expected ADD or DROP, got %q", p.cur().Text)
	}
	if !p.match(kwUSER, kwGROUP) {
		return p.errorf("expected USER or GROUP, got %q", p.cur().Text)
	}
	return p.parsePrincipalList()
}

// sharedObjects are the keywords before an object's name in ALTER SHARE.
var sharedObjects = []string{"TABLE", "SCHEMA", "VIEW", "MATERIALIZED VIEW", "MODEL", "VOLUME"}

// parseAlterShareAction: sql-ref-syntax-ddl-alter-share.
func (p *Parser) parseAlterShareAction() error {
	isRemove := p.matchWords("REMOVE")
	if !isRemove && !p.match(kwADD, kwALTER) {
		return p.parseRenameOrOwner()
	}
	var forms []func() error
	for _, object := range append([]string{""}, sharedObjects...) {
		words := strings.Fields(object)
		if !p.atWords(words...) {
			continue
		}
		forms = append(forms, func() error {
			p.matchWords(words...)
			if _, err := p.parseMultipartIdentifier(); err != nil {
				return err
			}
			if isRemove {
				return nil
			}
			return p.parseSharedObjectClauses(object != "SCHEMA")
		})
	}
	// The form with the keyword comes first: ADD TABLE t shares t.
	for i, j := 0, len(forms)-1; i < j; i, j = i+1, j-1 {
		forms[i], forms[j] = forms[j], forms[i]
	}
	return p.firstComplete(forms...)
}

func (p *Parser) parseSharedObjectClauses(allowPartition bool) error {
	if err := p.parseOptionalComment(); err != nil {
		return err
	}
	if allowPartition && p.match(kwPARTITION) {
		for {
			if err := p.parseSharedPartition(); err != nil {
				return err
			}
			if !p.match(tokComma) {
				break
			}
		}
	}
	if p.match(kwAS) {
		if err := p.parseNameWithParts(2); err != nil {
			return err
		}
	}
	switch {
	case p.matchWords("WITHOUT", "HISTORY"), p.matchWords("WITH", "HISTORY"):
	case p.matchWords("WITH", "CHANGE", "DATA", "FEED"):
		if p.matchWords("START", "VERSION") {
			return p.parseIntegerLit()
		}
	}
	return nil
}

// parseSharedPartition parses one (column = value, column LIKE pattern).
func (p *Parser) parseSharedPartition() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if !p.match(tokEq, kwLIKE) {
			return p.errorf("expected = or LIKE, got %q", p.cur().Text)
		}
		if err := p.parseConstant(); err != nil {
			return err
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseUndrop parses UNDROP (sql-ref-syntax-ddl-undrop-table and its
// siblings). A volume can only be named by its ID.
func (p *Parser) parseUndrop() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("UNDROP"); err != nil {
		return nil, err
	}
	objectType := ""
	for _, o := range []string{"CATALOG", "SCHEMA", "DATABASE", "TABLE", "MATERIALIZED VIEW", "VOLUME"} {
		if p.matchWords(strings.Fields(o)...) {
			objectType = o
			break
		}
	}
	if objectType == "" {
		return nil, p.errorf("unexpected token %q after UNDROP", p.cur().Text)
	}
	if p.matchWords("WITH", "ID") {
		if err := p.parseUUIDLit(); err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtUndrop, objectType, ""), nil
	}
	if objectType == "VOLUME" {
		return nil, p.errorf("UNDROP VOLUME requires WITH ID")
	}
	name := anyName
	if objectType == "CATALOG" {
		name = oneName
	}
	target, err := p.parseNameOf(name)
	if err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtUndrop, objectType, target), nil
}

// tagTargets are the objects SET TAG can name (sql-ref-syntax-ddl-set-tag).
var tagTargets = []securable{
	{"CATALOG", oneName},
	{"COLUMN", columnName},
	{"EXTERNAL METADATA", oneName},
	{"FUNCTION", anyName},
	{"PROCEDURE", anyName},
	{"SCHEMA", anyName},
	{"DATABASE", anyName},
	{"SECRET", anyName},
	{"TABLE", anyName},
	{"VIEW", anyName},
	{"VOLUME", anyName},
}

// parseSetTag parses SET TAG ON object key [= value] and UNSET TAG ON object
// key (sql-ref-syntax-ddl-set-tag, unset-tag).
func (p *Parser) parseSetTag() (Statement, error) {
	start := p.cur().Start
	set := p.match(kwSET)
	if !set {
		if _, err := p.expect(kwUNSET); err != nil {
			return nil, err
		}
	}
	if err := p.expectWords("TAG", "ON"); err != nil {
		return nil, err
	}
	object, target, err := p.parseSecurable(tagTargets, func() bool { return p.cur().Kind.isIdentifier() })
	if err != nil {
		return nil, err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return nil, err
	}
	// SET TAG ON CATALOG b lacks a tag, while SET TAG ON CATALOG b = c tags
	// the table CATALOG.
	if object == "" && (!set || p.cur().Kind != tokEq) &&
		slices.ContainsFunc(tagTargets, func(s securable) bool { return strings.EqualFold(s.words, target) }) {
		return nil, p.errorf("expected a tag after %s and its name", strings.ToUpper(target))
	}
	if set && p.match(tokEq) {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtTag, object, target), nil
}

// parseSync parses SYNC (sql-ref-syntax-aux-sync).
func (p *Parser) parseSync() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("SYNC"); err != nil {
		return nil, err
	}
	object := strings.ToUpper(p.cur().Text)
	if !p.match(kwSCHEMA, kwTABLE) {
		return nil, p.errorf("expected SCHEMA or TABLE after SYNC, got %q", p.cur().Text)
	}
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	p.matchWords("AS", "EXTERNAL")
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return nil, err
	}
	if p.matchWords("SET", "OWNER") {
		if err := p.parsePrincipal(); err != nil {
			return nil, err
		}
	}
	p.matchWords("DRY", "RUN")
	return p.stmtFrom(start, StmtSync, object, target), nil
}

// commentTargets are the objects COMMENT ON names
// (sql-ref-syntax-ddl-comment).
var commentTargets = []securable{
	{"CATALOG", oneName},
	{"COLUMN", columnName},
	{"CONNECTION", oneName},
	{"PROVIDER", oneName},
	{"RECIPIENT", oneName},
	{"SHARE", oneName},
	{"NAMESPACE", anyName},
	{"SCHEMA", anyName},
	{"DATABASE", anyName},
	{"TABLE", anyName},
	{"VIEW", anyName},
	{"VOLUME", anyName},
}

func (p *Parser) parseCommentOn() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("COMMENT", "ON"); err != nil {
		return nil, err
	}
	for _, form := range commentTargets {
		if !p.matchWords(form.words) {
			continue
		}
		target, err := p.parseNameOf(form.name)
		if err != nil {
			return nil, err
		}
		if form.words == "TABLE" && p.match(kwCOLUMN) {
			if err := p.parseColumnComments(); err != nil {
				return nil, err
			}
		} else if err := p.parseIsComment(); err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtComment, form.words, target), nil
	}
	return nil, p.errorf("unexpected token %q after COMMENT ON", p.cur().Text)
}

func (p *Parser) parseIsComment() error {
	if _, err := p.expect(kwIS); err != nil {
		return err
	}
	if p.match(kwNULL) {
		return nil
	}
	return p.parseStringLit()
}

// parseColumnComments parses (column IS 'comment', ...).
func (p *Parser) parseColumnComments() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if err := p.parseIsComment(); err != nil {
			return err
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// grantSecurables are the objects privileges are granted on
// (sql-ref-privileges, sql-ref-privileges-hms).
var grantSecurables = []securable{
	{"ANY FILE", noName},
	{"ANONYMOUS FUNCTION", noName},
	{"METASTORE", noName},
	{"CATALOG", oneName},
	{"CONNECTION", oneName},
	{"CREDENTIAL", oneName},
	{"STORAGE CREDENTIAL", oneName},
	{"SERVICE CREDENTIAL", oneName},
	{"EXTERNAL LOCATION", oneName},
	{"EXTERNAL METADATA", oneName},
	{"FUNCTION", anyName},
	{"MATERIALIZED VIEW", anyName},
	{"PROCEDURE", anyName},
	{"PROVIDER", oneName},
	{"RECIPIENT", oneName},
	{"SCHEMA", anyName},
	{"DATABASE", anyName},
	{"TABLE", anyName},
	{"VIEW", anyName},
	{"VOLUME", anyName},
}

// parseGrantRevoke parses GRANT, DENY and REVOKE (security-grant,
// security-deny, security-revoke). The privilege may be any words: the
// workspace checks it after it has parsed the statement.
func (p *Parser) parseGrantRevoke() (Statement, error) {
	start := p.cur().Start
	verb := strings.ToUpper(p.advance().Text)
	selectOnly := p.atWords("SELECT", "ON")
	if err := p.parseFreeWordList(kwON); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	preposition := kwTO
	if verb == "REVOKE" {
		preposition = kwFROM
	}
	// GRANT ... ON SHARE s TO RECIPIENT r (security-grant-share): a share is
	// granted to a recipient, and to nothing else.
	if verb != "DENY" && p.atWords("SHARE") && p.peek(1).Kind != preposition {
		if !selectOnly {
			return nil, p.errorf("a share is granted by SELECT ON SHARE only")
		}
		p.advance()
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return nil, err
		}
		if _, err := p.expect(preposition); err != nil {
			return nil, err
		}
		if err := p.expectWords("RECIPIENT"); err != nil {
			return nil, err
		}
	} else {
		follows := func() bool { return p.cur().Kind == preposition }
		if _, _, err := p.parseSecurable(grantSecurables, follows); err != nil {
			return nil, err
		}
		p.advance()
	}
	if err := p.parsePrincipal(); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtHiveNative, "", ""), nil
}

// parseShowGrants parses SHOW GRANTS [principal] ON object and SHOW GRANTS TO
// RECIPIENT name (security-show-grant).
func (p *Parser) parseShowGrants() error {
	if !p.matchAnyWord("GRANTS", "GRANT") {
		return p.errorf("expected GRANTS")
	}
	if p.matchWords("TO", "RECIPIENT") {
		return p.parsePrincipal()
	}
	if p.cur().Kind != kwON {
		if err := p.parsePrincipal(); err != nil {
			return err
		}
	}
	if _, err := p.expect(kwON); err != nil {
		return err
	}
	_, _, err := p.parseSecurable(append([]securable{{"SHARE", oneName}}, grantSecurables...), p.isStatementEnd)
	return err
}

// repairPrivilegeTargets: security-msck. The page lists CATALOG too; the
// workspace refuses it.
var repairPrivilegeTargets = []securable{
	{"SCHEMA", anyName},
	{"DATABASE", anyName},
	{"FUNCTION", anyName},
	{"TABLE", anyName},
	{"VIEW", anyName},
	{"ANONYMOUS FUNCTION", noName},
	{"ANY FILE", noName},
}

// parseRepairTable parses [MSCK] REPAIR TABLE
// (sql-ref-syntax-ddl-repair-table) and MSCK REPAIR object PRIVILEGES
// (security-msck).
func (p *Parser) parseRepairTable() (Statement, error) {
	start := p.cur().Start
	msck := p.match(kwMSCK)
	if _, err := p.expect(kwREPAIR); err != nil {
		return nil, err
	}
	if msck && !p.atWords("CATALOG", "PRIVILEGES") {
		cp := p.save()
		object, target, err := p.parseSecurable(repairPrivilegeTargets, func() bool { return p.atWords("PRIVILEGES") })
		if err == nil {
			p.advance()
			return p.stmtFrom(start, StmtRepair, object, target), nil
		}
		p.restore(cp)
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if !p.matchWords("SYNC", "METADATA") && p.match(kwADD, kwDROP, kwSYNC) {
		if _, err := p.expect(kwPARTITIONS); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtRepair, "", target), nil
}
