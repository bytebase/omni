package parser

import "strings"

// The SHOW and DESCRIBE statements Databricks adds to Spark's. Each form
// names its page of https://docs.databricks.com/aws/en/sql/language-manual/.

// showForm is one SHOW statement of Unity Catalog. What follows its words is
// read in the order of the fields.
type showForm struct {
	words string
	in    nameParts // the name after FROM or IN, or noName
	like  bool      // [LIKE] 'pattern'
	limit bool      // LIMIT n
}

// showForms: sql-ref-syntax-aux-show-*. The pages give SHOW PROCEDURES,
// CONNECTIONS, CREDENTIALS and EXTERNAL LOCATIONS a pattern; the workspace
// refuses it.
var showForms = []showForm{
	{words: "TABLES DROPPED", in: anyName, limit: true},
	{words: "SCHEMAS DROPPED", in: oneName, limit: true},
	{words: "CATALOGS DROPPED", limit: true},
	{words: "VOLUMES DROPPED", in: anyName, limit: true},
	{words: "VOLUMES", in: anyName, like: true},
	{words: "PROCEDURES", in: anyName},
	{words: "CONNECTIONS"},
	{words: "CREDENTIALS"},
	{words: "STORAGE CREDENTIALS"},
	{words: "SERVICE CREDENTIALS"},
	{words: "EXTERNAL LOCATIONS"},
	{words: "PROVIDERS", like: true},
	{words: "RECIPIENTS", like: true},
	{words: "SHARES", like: true},
	{words: "USERS", like: true},
	{words: "GROUPS", like: true},
}

// parseShowDatabricks parses a SHOW statement that Spark's grammar does not
// have, from the word after SHOW on. It reports false when none of them
// comes next.
func (p *Parser) parseShowDatabricks() (bool, error) {
	switch {
	case p.atWords("GRANTS"), p.atWords("GRANT"):
		return true, p.parseShowGrants()
	case p.matchWords("ALL", "IN", "SHARE"):
		_, err := p.parseErrorCapturingIdentifier()
		return true, err
	case p.matchWords("POLICIES"), p.matchWords("EFFECTIVE", "POLICIES"):
		return true, p.parsePolicyScopeToEnd()
	case p.atWords("STATISTICS"):
		return true, p.parseShowStatistics()
	case p.matchWords("SHARES", "IN", "PROVIDER"):
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return true, err
		}
		return true, p.parseLikePattern()
	case p.matchWords("GROUPS", "WITH"):
		if !p.match(kwUSER, kwGROUP) {
			return true, p.errorf("expected USER or GROUP, got %q", p.cur().Text)
		}
		if err := p.parsePrincipal(); err != nil {
			return true, err
		}
		return true, p.parseLikePattern()
	}
	for _, form := range showForms {
		if !p.matchWords(strings.Fields(form.words)...) {
			continue
		}
		if form.in != noName && p.match(kwFROM, kwIN) {
			if _, err := p.parseNameOf(form.in); err != nil {
				return true, err
			}
		}
		if form.like {
			return true, p.parseLikePattern()
		}
		if form.limit {
			return true, p.parseLimitInteger()
		}
		return true, nil
	}
	return false, nil
}

// parseShowStatistics parses SHOW STATISTICS [FROM | IN] table [FOR ALL COLUMNS
// | FOR COLUMNS column, ...] AS JSON (sql-ref-syntax-aux-show-statistics).
func (p *Parser) parseShowStatistics() error {
	if err := p.expectWords("STATISTICS"); err != nil {
		return err
	}
	isName := p.atWords("FROM", "AS", "JSON") || p.atWords("IN", "AS", "JSON")
	if !isName {
		p.match(kwFROM, kwIN)
	}
	if _, err := p.parseNamedTable(); err != nil {
		return err
	}
	if p.matchWords("FOR", "COLUMNS") {
		if err := p.parseIdentifierSeq(); err != nil {
			return err
		}
	} else {
		p.matchWords("FOR", "ALL", "COLUMNS")
	}
	return p.expectWords("AS", "JSON")
}

// describeForm is one DESCRIBE statement of Unity Catalog or Delta.
type describeForm struct {
	words    string
	name     nameParts
	extended bool // EXTENDED may come before the name
	path     bool // the name may be a table's path as a string
	limit    bool
}

// describeForms: sql-ref-syntax-aux-describe-*, delta-describe-history,
// delta-describe-detail, security-describe-group.
var describeForms = []describeForm{
	{words: "CATALOG", name: oneName, extended: true},
	{words: "CONNECTION", name: oneName, extended: true},
	{words: "CREDENTIAL", name: oneName},
	{words: "STORAGE CREDENTIAL", name: oneName},
	{words: "SERVICE CREDENTIAL", name: oneName},
	{words: "EXTERNAL LOCATION", name: oneName},
	{words: "GROUP", name: oneName},
	{words: "PROCEDURE", name: anyName, extended: true},
	{words: "PROVIDER", name: oneName},
	{words: "RECIPIENT", name: oneName},
	{words: "SHARE", name: oneName},
	{words: "VOLUME", name: anyName},
	{words: "DETAIL", name: anyName, path: true},
	{words: "HISTORY", name: anyName, path: true, limit: true},
}

// describeDatabricksForms returns the DESCRIBE forms that can start here, from
// the word after DESCRIBE on. Each stores the name it reads in target.
func (p *Parser) describeDatabricksForms(target *string) []func() error {
	if p.atWords("POLICY") {
		return []func() error{func() (err error) {
			p.advance()
			if *target, err = p.parseErrorCapturingIdentifier(); err != nil {
				return err
			}
			return p.parsePolicyScopeToEnd()
		}}
	}
	var forms []func() error
	for _, form := range describeForms {
		words := strings.Fields(form.words)
		if !p.atWords(words...) {
			continue
		}
		for _, extended := range []bool{true, false} {
			if extended && !form.extended {
				continue
			}
			forms = append(forms, func() (err error) {
				p.matchWords(words...)
				if extended {
					if err := p.expectWords("EXTENDED"); err != nil {
						return err
					}
				}
				if form.path && p.atStringLit() {
					// The path names the table that delta.`path` does.
					start := p.pos
					err = p.parseStringLit()
					p.names = append(p.names, NameRef{TableRef: TableRef{
						Parts: []string{"delta", unquoteStringLit(p.toks[start].Text)},
						Loc:   Loc{Start: p.toks[start].Start, End: p.prevEnd()},
					}})
				} else if form.path {
					*target, err = p.parseNamedTable()
				} else {
					*target, err = p.parseNameOf(form.name)
				}
				if err == nil && form.limit {
					err = p.parseLimitInteger()
				}
				return err
			})
		}
	}
	return forms
}

// refreshDatabricksForms returns the forms of REFRESH for a materialized view, a streaming
// table (sql-ref-syntax-ddl-refresh-full) or a foreign object
// (sql-ref-syntax-ddl-refresh-foreign) that can start here, from the word
// after REFRESH on. Each stores the name it reads in target.
func (p *Parser) refreshDatabricksForms(target *string) []func() error {
	name := func(parts nameParts) (err error) {
		*target, err = p.parseNameOf(parts)
		return err
	}
	switch {
	case p.atWords("MATERIALIZED", "VIEW"), p.atWords("STREAMING", "TABLE"):
		return []func() error{func() error {
			isView := p.atWords("MATERIALIZED")
			p.advance()
			p.advance()
			if err := name(anyName); err != nil {
				return err
			}
			return p.parseRefreshMode(!isView)
		}}
	case p.atWords("FOREIGN", "CATALOG"):
		return []func() error{func() error {
			p.matchWords("FOREIGN", "CATALOG")
			return name(oneName)
		}}
	case p.atWords("FOREIGN", "SCHEMA"), p.atWords("FOREIGN", "TABLE"):
		return []func() error{func() error {
			p.advance()
			p.advance()
			if err := name(anyName); err != nil {
				return err
			}
			p.matchWords("RESOLVE", "DBFS", "LOCATION")
			return nil
		}}
	case p.atWords("TABLE"):
		return []func() error{func() error {
			p.advance()
			if err := name(anyName); err != nil {
				return err
			}
			return p.parseRefreshMode(true)
		}}
	}
	return nil
}

// parseRefreshMode parses FULL, WHERE predicate, and SYNC or ASYNC, in any
// order, each once.
func (p *Parser) parseRefreshMode(where bool) error {
	seen := clauseSet{}
	for {
		var clause string
		switch {
		case p.match(kwFULL):
			clause = "FULL"
		case p.matchAnyWord("SYNC", "ASYNC"):
			clause = "SYNC or ASYNC"
		case where && p.cur().Kind == kwWHERE:
			clause = "WHERE"
			if err := p.parseWhereClause(); err != nil {
				return err
			}
		default:
			return nil
		}
		if err := p.once(seen, clause); err != nil {
			return err
		}
	}
}

// parseAnalyzeDatabricks parses the ANALYZE TABLE actions Spark's grammar does
// not have, from after the table name on
// (sql-ref-syntax-aux-analyze-table). It reports false when none of them
// comes next.
func (p *Parser) parseAnalyzeDatabricks() (bool, error) {
	switch {
	case p.matchWords("COMPUTE", "DELTA", "STATISTICS"):
		return true, nil
	case p.matchWords("COMPUTE", "STORAGE", "METRICS"):
		if !p.matchWords("USING", "INVENTORY", "LOCATION") {
			return true, nil
		}
		if err := p.parseStringLit(); err != nil {
			return true, err
		}
		if err := p.expectWords("CONF"); err != nil {
			return true, err
		}
		return true, p.parseStringLit()
	case p.matchWords("DROP"):
		p.matchAnyWord("ALL", "AUTO", "MANUAL")
		return true, p.expectWords("STATISTICS")
	}
	return false, nil
}
