package catalog

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Rule represents a rewrite rule defined via CREATE RULE on a table or view.
type Rule struct {
	OID         uint32
	OwnerRelOID uint32
	Name        string
	Event       nodes.CmdType // CMD_SELECT, CMD_INSERT, CMD_UPDATE, CMD_DELETE
	Instead     bool
	Mode        byte // 'O'=origin (enabled), 'D'=disabled, 'R'=replica, 'A'=always
	// where holds the rule's condition as the WHERE of a query over OLD and
	// NEW, nil without one.
	where   *storedQuery
	actions []*storedQuery // none for DO NOTHING
}

// CreateRuleStmt validates and registers a rewrite rule from a RuleStmt AST.
//
// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite
func (c *Catalog) CreateRuleStmt(s *nodes.RuleStmt) error {
	if s.Relation == nil {
		return nil
	}
	// PostgreSQL analyzes the rule's actions on the catalog first, so an
	// action it refuses there is refused with its own code; the catalog
	// keeps no columns of a system catalog to analyze them on.
	// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite
	if c.protectedSystemCatalog(s.Relation.Schemaname, s.Relation.Relname) {
		return errSystemCatalog(s.Relation.Relname)
	}
	_, rel, err := c.findRelation(s.Relation.Schemaname, s.Relation.Relname)
	if err != nil {
		return err
	}
	switch rel.RelKind {
	case 'r', 'v', 'p':
	case 'm':
		return &Error{Code: CodeFeatureNotSupported, Message: "rules on materialized views are not supported"}
	default:
		return errWrongObjectType(rel.Name, "a table or view")
	}
	if s.Rulename == "" {
		return nil
	}
	if s.Event == nodes.CMD_SELECT {
		return c.createOnSelectRule(rel, s)
	}
	// Parse analysis of the WHERE and actions (transformRuleStmt) comes
	// before DefineQueryRewrite's checks of the RETURNING lists and of the
	// name, and only then does InsertRule find the name taken. OR REPLACE
	// replaces a rule's event, INSTEAD, WHERE and actions.
	// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite, InsertRule
	where, actions, err := c.analyzeRule(rel, s)
	if err != nil {
		return err
	}
	if err := checkRuleReturning(rel, s, actions); err != nil {
		return err
	}
	if s.Rulename == "_RETURN" {
		return &Error{Code: CodeInvalidObjectDefinition, Message: fmt.Sprintf("non-view rule for %q must not be named \"_RETURN\"", rel.Name)}
	}
	if rel.Rules[s.Rulename] != nil && !s.Replace {
		return errDuplicateObject("rule", s.Rulename)
	}
	// pg: src/backend/rewrite/rewriteDefine.c — InsertRule (recordDependencyOnExpr)
	for _, sq := range append(slices.Clone(actions), where) {
		if sq != nil {
			if err := c.checkQueryReferences(sq.query); err != nil {
				return err
			}
		}
	}

	if rel.Rules == nil {
		rel.Rules = make(map[string]*Rule)
	}
	mode := byte('O')
	var oid uint32
	if existing := rel.Rules[s.Rulename]; existing != nil {
		mode = existing.Mode
		oid = existing.OID
		c.removeDepsOf('R', oid)
	} else {
		oid = c.oidGen.Next()
	}

	rule := &Rule{
		OID:         oid,
		OwnerRelOID: rel.OID,
		Name:        s.Rulename,
		Event:       s.Event,
		Instead:     s.Instead,
		Mode:        mode,
		where:       where,
		actions:     actions,
	}
	rel.Rules[s.Rulename] = rule
	c.rules[oid] = rule
	rel.HasRules = true
	c.recordRuleDependencies(rule)
	return nil
}

// analyzeRule analyzes a rule's WHERE, which reads the OLD and NEW its event
// has, then each action, where both are names.
//
// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
func (c *Catalog) analyzeRule(rel *Relation, s *nodes.RuleStmt) (where *storedQuery, actions []*storedQuery, err error) {
	newContext := func() *analyzeCtx {
		ac := &analyzeCtx{catalog: c, query: &Query{}, systemColumns: true, opts: AnalyzeOptions{rule: rel, OpaqueUnknownFunctions: c.snapshot, DisallowParams: true}}
		ac.addRuleRows()
		return ac
	}
	hasOld, hasNew := s.Event != nodes.CMD_INSERT, s.Event == nodes.CMD_INSERT || s.Event == nodes.CMD_UPDATE
	if s.WhereClause != nil {
		where, err = c.storeQuery(s.WhereClause, func() (*Query, error) {
			ac := newContext()
			var rows []JoinNode
			for i, visible := range []bool{hasOld, hasNew} {
				ac.query.RangeTable[i].qualifiedOnly = false
				if visible {
					rows = append(rows, &RangeTableRef{RTIndex: i})
				}
			}
			ac.see(rows...)
			qual, err := ac.transformCondition(s.WhereClause, clauseWhere, "WHERE")
			ac.setWhere(qual)
			return ac.query, err
		})
		if err != nil {
			return nil, nil, err
		}
	}
	if s.Actions == nil {
		return where, nil, nil
	}
	for _, item := range s.Actions.Items {
		if err := refuseInto(item); err != nil {
			return nil, nil, err
		}
		if notify, ok := item.(*nodes.NotifyStmt); ok {
			if where != nil {
				return nil, nil, &Error{Code: CodeInvalidObjectDefinition, Message: "rules with WHERE conditions can only have SELECT, INSERT, UPDATE, or DELETE actions"}
			}
			actions = append(actions, &storedQuery{query: &Query{Notify: notify}})
			continue
		}
		action, err := c.storeQuery(item, func() (*Query, error) {
			q, err := newContext().analyzeStmt(item)
			if err != nil || c.snapshot {
				return q, err
			}
			return q, checkRuleAction(s.Event, where, q)
		})
		if err != nil {
			return nil, nil, err
		}
		actions = append(actions, action)
	}
	return where, actions, nil
}

// checkRuleAction checks one action: a rule with a WHERE takes no set
// operation, the action reads only the OLD and NEW its event has, and no
// WITH at its top, or at its INSERT source's, reads either.
//
// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
func checkRuleAction(event nodes.CmdType, where *storedQuery, action *Query) error {
	// An INSERT's source is the query that reads OLD and NEW.
	sub := action
	if action.DML != nil && action.DML.Source != nil {
		sub = action.DML.Source
	}
	if sub.SetOp != SetOpNone && where != nil {
		return &Error{Code: CodeFeatureNotSupported, Message: "conditional UNION/INTERSECT/EXCEPT statements are not implemented"}
	}
	const oldRow, newRow = 0, 1
	if event == nodes.CMD_SELECT && readsRTE(sub, oldRow) {
		return &Error{Code: CodeInvalidObjectDefinition, Message: "ON SELECT rule cannot use OLD"}
	}
	if event == nodes.CMD_SELECT && readsRTE(sub, newRow) {
		return &Error{Code: CodeInvalidObjectDefinition, Message: "ON SELECT rule cannot use NEW"}
	}
	if event == nodes.CMD_INSERT && readsRTE(sub, oldRow) {
		return &Error{Code: CodeInvalidObjectDefinition, Message: "ON INSERT rule cannot use OLD"}
	}
	if event == nodes.CMD_DELETE && readsRTE(sub, newRow) {
		return &Error{Code: CodeInvalidObjectDefinition, Message: "ON DELETE rule cannot use NEW"}
	}
	with := &Query{CTEList: append(slices.Clone(action.CTEList), sub.CTEList...)}
	if readsRTE(with, oldRow) {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot refer to OLD within WITH query"}
	}
	if readsRTE(with, newRow) {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot refer to NEW within WITH query"}
	}
	return nil
}

// readsRTE reports whether a query, or one nested in it, reads entry idx of
// the query's range table.
//
// pg: src/backend/rewrite/rewriteManip.c — rangeTableEntry_used
func readsRTE(q *Query, idx int) bool {
	found := false
	walkQueryLevels(q, 0, func(e AnalyzedExpr, down int) bool {
		if v, ok := e.(*VarExpr); ok && v.RangeIdx == idx && v.LevelsUp == down {
			found = true
		}
		return !found
	})
	return found
}

// checkRuleReturning checks the RETURNING lists of a rule's actions: one at
// most for the event, in an unconditional INSTEAD rule, which gives the
// relation's columns.
//
// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite
func checkRuleReturning(rel *Relation, s *nodes.RuleStmt, actions []*storedQuery) error {
	refuse := func(message string) error {
		return &Error{Code: CodeFeatureNotSupported, Message: message}
	}
	found := false
	for _, action := range actions {
		if !action.returning {
			continue
		}
		switch {
		case found:
			return refuse("cannot have multiple RETURNING lists in a rule")
		case s.WhereClause != nil:
			return refuse("RETURNING lists are not supported in conditional rules")
		case !s.Instead:
			return refuse("RETURNING lists are not supported in non-INSTEAD rules")
		}
		found = true
		if action.query == nil {
			continue
		}
		if err := checkRuleResultList(action.query.DML.ReturningList, rel, false); err != nil {
			return err
		}
	}
	for name, other := range rel.Rules {
		if found && other.Event == s.Event && name != s.Rulename && slices.ContainsFunc(other.actions, func(s *storedQuery) bool { return s.returning }) {
			return refuse("cannot have RETURNING lists in multiple rules")
		}
	}
	return nil
}

// checkRuleResultList checks that list, a SELECT rule's target list or a
// RETURNING list, gives the columns of rel.
//
// pg: src/backend/rewrite/rewriteDefine.c — checkRuleResultList
func checkRuleResultList(list []*TargetEntry, rel *Relation, isSelect bool) error {
	what, entry := "RETURNING list", "RETURNING list's entry"
	if isSelect {
		what, entry = "SELECT rule's target list", "SELECT rule's target entry"
	}
	refuse := func(format string, args ...any) error {
		return &Error{Code: CodeInvalidObjectDefinition, Message: fmt.Sprintf(format, args...)}
	}
	list = nonJunkTargetEntries(list)
	columns := physicalColumns(rel)
	for i, te := range list {
		if i >= len(columns) {
			return refuse("%s has too many entries", what)
		}
		col := columns[i]
		if col == nil {
			msg := "cannot create a RETURNING list for a relation containing dropped columns"
			if isSelect {
				msg = "cannot convert relation containing dropped columns to view"
			}
			return &Error{Code: CodeFeatureNotSupported, Message: msg}
		}
		if isSelect && te.ResName != col.Name {
			return refuse("%s %d has different column name from column %q", entry, i+1, col.Name)
		}
		if te.Expr.exprType() != col.TypeOID {
			return refuse("%s %d has different type from column %q", entry, i+1, col.Name)
		}
		if mod := te.Expr.exprTypMod(); mod != col.TypeMod && mod != -1 && col.TypeMod != -1 {
			return refuse("%s %d has different size from column %q", entry, i+1, col.Name)
		}
	}
	if len(list) < len(columns) {
		return refuse("%s has too few entries", what)
	}
	return nil
}

// physicalColumns returns rel's columns as pg_attribute numbers them, with
// nil in the place of each dropped one, which PostgreSQL keeps where the
// catalog numbers the rest again (Relation.droppedAttNums).
func physicalColumns(rel *Relation) []*Column {
	columns := slices.Clone(rel.Columns[:visibleColumns(rel)])
	for i := len(rel.droppedAttNums) - 1; i >= 0; i-- {
		at := min(max(int(rel.droppedAttNums[i])-1, 0), len(columns))
		columns = slices.Insert(columns, at, nil)
	}
	return columns
}

func (c *Catalog) recordRuleDependencies(rule *Rule) {
	// Automatic dependency on the owning relation so DROP TABLE/VIEW drops its own rules.
	c.recordDependency('R', rule.OID, 0, 'r', rule.OwnerRelOID, 0, DepAuto)
	c.recordStoredDeps('R', rule.OID, append(slices.Clone(rule.actions), rule.where))
}

// deparseRuleWhere returns a rule's condition as SQL, "" without one.
func (c *Catalog) deparseRuleWhere(r *Rule) string {
	if r.where == nil || r.where.query == nil {
		return r.where.sourceText()
	}
	d := &deparseCtx{catalog: c, buf: &bytes.Buffer{}, prettyParen: true, query: r.where.query}
	d.getRuleExpr(r.where.query.JoinTree.Quals, false)
	return d.buf.String()
}

// deparseRuleActions returns each action of a rule as SQL.
func (c *Catalog) deparseRuleActions(r *Rule) []string {
	var out []string
	for _, action := range r.actions {
		if action.query == nil {
			out = append(out, action.text)
			continue
		}
		d := &deparseCtx{catalog: c, buf: &bytes.Buffer{}, prettyParen: true, colNamesVisible: true}
		d.getQueryDef(action.query)
		out = append(out, d.buf.String())
	}
	return out
}

func ruleEventKeyword(ev nodes.CmdType) string {
	switch ev {
	case nodes.CMD_SELECT:
		return "SELECT"
	case nodes.CMD_UPDATE:
		return "UPDATE"
	case nodes.CMD_DELETE:
		return "DELETE"
	case nodes.CMD_INSERT:
		return "INSERT"
	default:
		return "SELECT"
	}
}

func (c *Catalog) removeRule(rel *Relation, rule *Rule) {
	if rule == nil {
		return
	}
	if rel != nil && rel.Rules != nil {
		if rel.Rules[rule.Name] == rule {
			delete(rel.Rules, rule.Name)
		}
		rel.HasRules = len(rel.Rules) > 0
	}
	delete(c.rules, rule.OID)
	delete(c.extensionMembers, rule.OID)
	c.removeComments('R', rule.OID)
	c.removeDepsOf('R', rule.OID)
	c.removeDepsOn('R', rule.OID)
}

func (c *Catalog) removeRulesForRelation(rel *Relation) {
	if rel == nil || len(rel.Rules) == 0 {
		return
	}
	rules := make([]*Rule, 0, len(rel.Rules))
	for _, r := range rel.Rules {
		if r != nil {
			rules = append(rules, r)
		}
	}
	for _, r := range rules {
		c.removeRule(rel, r)
	}
	rel.Rules = nil
	rel.HasRules = false
}

// createOnSelectRule defines a view's ON SELECT rule, which replaces the
// view's query. Before 16, a table given one becomes a view.
//
// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite (CMD_SELECT)
func (c *Catalog) createOnSelectRule(rel *Relation, s *nodes.RuleStmt) error {
	// Parse analysis of the WHERE and the actions comes first.
	// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
	_, actions, err := c.analyzeRule(rel, s)
	if err != nil {
		return err
	}
	// pg: src/backend/rewrite/rewriteDefine.c:321 (REL_16_16) — DefineQueryRewrite
	if rel.RelKind != 'v' && !c.release.tablesBecomeViews {
		return &Error{
			Code:    CodeWrongObjectType,
			Message: fmt.Sprintf("relation %q cannot have ON SELECT rules", rel.Name),
		}
	}
	// DO NOTHING is one action, a query of no command, as parse analysis
	// makes it.
	// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
	if s.Actions != nil && len(s.Actions.Items) > 1 {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "multiple actions for rules on SELECT are not implemented",
		}
	}
	var selStmt *nodes.SelectStmt
	if s.Actions != nil && len(s.Actions.Items) == 1 {
		selStmt, _ = s.Actions.Items[0].(*nodes.SelectStmt)
	}
	if !s.Instead || selStmt == nil {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "rules on SELECT must have action INSTEAD SELECT",
		}
	}
	if len(actions) == 1 && actions[0].query != nil && actions[0].query.hasModifyingCTE() {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "rules on SELECT must not contain data-modifying statements in WITH",
		}
	}
	if s.WhereClause != nil {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "event qualifications are not implemented for rules on SELECT",
		}
	}
	q, err := c.analyzeSelectStmt(selStmt)
	if err != nil {
		if c.snapshot {
			return nil
		}
		return err
	}
	if !c.snapshot {
		if err := checkRuleResultList(q.TargetList, rel, true); err != nil {
			return err
		}
	}
	if !s.Replace && rel.RelKind == 'v' {
		return &Error{
			Code:    CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("%q is already a view", rel.Name),
		}
	}
	// Before 14, the name views' rules had before 7.3, "_RET" and the
	// relation's name, stands for "_RETURN", compared on 56 bytes.
	// pg: src/backend/rewrite/rewriteDefine.c:403 (REL_13_23) — DefineQueryRewrite
	if s.Rulename != "_RETURN" && !(c.release.oldViewRuleNames && isOldViewRuleName(s.Rulename, rel.Name)) {
		return &Error{
			Code:    CodeInvalidObjectDefinition,
			Message: fmt.Sprintf("view rule for %q must be named \"_RETURN\"", rel.Name),
		}
	}
	becomingView := rel.RelKind != 'v'
	if becomingView {
		if err := c.checkConvertibleToView(rel); err != nil {
			return err
		}
	}
	// pg: src/backend/rewrite/rewriteDefine.c — InsertRule (recordDependencyOnExpr)
	if err := c.checkQueryReferences(q); err != nil {
		return err
	}
	if becomingView {
		c.convertTableToView(rel)
	} else {
		c.removeDepsOf('r', rel.OID)
	}
	rel.AnalyzedQuery = q
	c.recordQueryDeps('r', rel.OID, q)
	return nil
}

// isOldViewRuleName reports whether a rule's name is "_RET" followed by the
// relation's name, as strncmp compares them on NAMEDATALEN - 4 - 4 bytes.
//
// pg: src/backend/rewrite/rewriteDefine.c:403 (REL_13_23) — DefineQueryRewrite
func isOldViewRuleName(rulename, relname string) bool {
	rest, ok := strings.CutPrefix(rulename, "_RET")
	if !ok {
		return false
	}
	const n = 64 - 4 - 4
	return rest[:min(len(rest), n)] == relname[:min(len(relname), n)]
}

// checkConvertibleToView refuses to make a view of a table, before 16, that
// is partitioned or a partition, or that has triggers, indexes, inheritance
// children or parents, row security or policies. PostgreSQL reads the
// pg_class flags, which stay set after the last trigger, index or child is
// gone until a VACUUM clears them, and it refuses a table that holds rows;
// the catalog knows neither, so it refuses only what the table has now.
//
// pg: src/backend/rewrite/rewriteDefine.c:402 (REL_15_20) — DefineQueryRewrite
func (c *Catalog) checkConvertibleToView(rel *Relation) error {
	if rel.RelKind == 'p' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot convert partitioned table %q to a view", rel.Name)}
	}
	if rel.PartitionOf != 0 || rel.IsPartition {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot convert partition %q to a view", rel.Name)}
	}
	refuse := func(because string) error {
		return &Error{
			Code:    CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("could not convert table %q to a view because %s", rel.Name, because),
		}
	}
	// A foreign key's triggers are on both of its tables.
	hasTriggers := len(c.triggersByRel[rel.OID]) > 0
	for _, cons := range c.consByRel {
		for _, con := range cons {
			if con.Type == ConstraintFK && (con.RelOID == rel.OID || con.FRelOID == rel.OID) {
				hasTriggers = true
			}
		}
	}
	switch {
	case hasTriggers:
		return refuse("it has triggers")
	case len(c.indexesByRel[rel.OID]) > 0:
		return refuse("it has indexes")
	case len(c.findChildRelations(rel.OID)) > 0:
		return refuse("it has child tables")
	case len(rel.InhParents) > 0:
		return refuse("it has parent tables")
	case rel.RowSecurity:
		return refuse("it has row security enabled")
	case len(c.policiesByRel[rel.OID]) > 0:
		return refuse("it has row security policies")
	}
	return nil
}

// convertTableToView makes a view of a table, as a view CREATE VIEW makes
// has none of a table's storage: its access method, tablespace and TOAST
// table go. Its columns, with their defaults and constraints, and its other
// rules and options stay.
//
// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite (RelisBecomingView)
func (c *Catalog) convertTableToView(rel *Relation) {
	rel.RelKind = 'v'
	rel.AccessMethod = ""
	rel.Tablespace = ""
	rel.ReplicaIdentity = 0
	rel.Options = slices.DeleteFunc(slices.Clone(rel.Options), func(o string) bool {
		return strings.HasPrefix(o, "toast.")
	})
}

// renameRule handles ALTER RULE name ON table RENAME TO new_name.
//
// pg: src/backend/rewrite/rewriteDefine.c — RenameRewriteRule
func (c *Catalog) renameRule(stmt *nodes.RenameStmt) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}
	_, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		return err
	}
	if rel.RelKind != 'r' && rel.RelKind != 'v' && rel.RelKind != 'p' {
		return errWrongObjectType(rel.Name, "a table or view")
	}
	// The rule, then whether the new name is free, the rule's own too,
	// then the names a rule may not take or leave.
	// pg: src/backend/rewrite/rewriteDefine.c — RenameRewriteRule
	errExists := &Error{
		Code:    CodeDuplicateObject,
		Message: fmt.Sprintf("rule %q for relation %q already exists", stmt.Newname, rel.Name),
	}
	var rule *Rule
	if rel.Rules != nil {
		rule = rel.Rules[stmt.Subname]
	}
	if rule == nil {
		// A view's ON SELECT rule, which is not kept as a rule.
		if stmt.Subname == "_RETURN" && rel.RelKind == 'v' {
			if stmt.Newname == "_RETURN" || rel.Rules[stmt.Newname] != nil {
				return errExists
			}
			return &Error{Code: CodeInvalidObjectDefinition, Message: "renaming an ON SELECT rule is not allowed"}
		}
		if c.snapshot {
			return nil
		}
		return &Error{
			Code:    CodeUndefinedObject,
			Message: fmt.Sprintf("rule %q for relation %q does not exist", stmt.Subname, rel.Name),
		}
	}
	if rel.Rules[stmt.Newname] != nil || stmt.Newname == "_RETURN" && rel.RelKind == 'v' {
		return errExists
	}
	if stmt.Newname == "_RETURN" && c.release.renameRuleRefusesReturn {
		return &Error{Code: CodeInvalidObjectDefinition, Message: fmt.Sprintf("non-view rule for %q must not be named \"_RETURN\"", rel.Name)}
	}
	delete(rel.Rules, stmt.Subname)
	rule.Name = stmt.Newname
	rel.Rules[stmt.Newname] = rule
	return nil
}
