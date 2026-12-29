package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Policy represents a row-level security policy.
type Policy struct {
	OID           uint32
	Name          string
	RelOID        uint32
	CmdType       string // "all", "select", "insert", "update", "delete"
	Permissive    bool
	Roles         []string
	UsingExpr     string       // deparsed USING expression
	CheckExpr     string       // deparsed WITH CHECK expression
	UsingAnalyzed AnalyzedExpr // analyzed USING expression (for Tier 2 deparse)
	CheckAnalyzed AnalyzedExpr // analyzed WITH CHECK expression (for Tier 2 deparse)
	// usingRead and checkRead are what a USING or WITH CHECK expression
	// kept as written reads (writtenColumns), which the policy depends on.
	usingRead, checkRead []AnalyzedExpr
}

// recordPolicyExprDeps records what the policy's expressions read and call.
//
// pg: src/backend/commands/policy.c — CreatePolicy (recordDependencyOnSimpleExpr)
func (c *Catalog) recordPolicyExprDeps(policy *Policy) {
	for _, e := range slices.Concat([]AnalyzedExpr{policy.UsingAnalyzed, policy.CheckAnalyzed}, policy.usingRead, policy.checkRead) {
		if e != nil {
			c.recordDependencyOnSingleRelExpr('p', policy.OID, e, policy.RelOID, DepNormal, DepNormal)
		}
	}
}

// CreatePolicy creates a new row-level security policy on a table.
//
// pg: src/backend/commands/policy.c — CreatePolicy
func (c *Catalog) CreatePolicy(stmt *nodes.CreatePolicyStmt) error {
	if stmt.Table == nil {
		return errInvalidParameterValue("CREATE POLICY requires a table name")
	}

	// Validate roles before opening the target relation, matching PostgreSQL's
	// policy_role_list_to_array in CreatePolicy.
	roles, err := c.policyRoleList(stmt.Roles)
	if err != nil {
		return err
	}

	// pg: src/backend/commands/policy.c — RangeVarCallbackForPolicy
	if c.protectedSystemCatalog(stmt.Table.Schemaname, stmt.Table.Relname) {
		return errSystemCatalog(stmt.Table.Relname)
	}
	_, rel, err := c.findRelation(stmt.Table.Schemaname, stmt.Table.Relname)
	if err != nil {
		return err
	}

	// Policies can only be created on tables (regular or partitioned).
	// pg: src/backend/commands/policy.c — CreatePolicy (relation check)
	if rel.RelKind != 'r' && rel.RelKind != 'p' {
		return errWrongObjectType(rel.Name, "a table")
	}

	// Check for duplicate policy name.
	for _, p := range c.policiesByRel[rel.OID] {
		if p.Name == stmt.PolicyName {
			return &Error{
				Code:    CodeDuplicateObject,
				Message: fmt.Sprintf("policy %q for table %q already exists", stmt.PolicyName, rel.Name),
			}
		}
	}

	cmdType := stmt.CmdName
	if cmdType == "" {
		cmdType = "all"
	}

	// Validate USING/WITH CHECK per command type.
	// pg: src/backend/commands/policy.c — CreatePolicy (lines 596-612)
	if (cmdType == "select" || cmdType == "delete") && stmt.WithCheck != nil {
		return &Error{Code: CodeSyntaxError,
			Message: "WITH CHECK cannot be applied to SELECT or DELETE"}
	}
	if cmdType == "insert" && stmt.Qual != nil {
		return &Error{Code: CodeSyntaxError,
			Message: "only WITH CHECK expression allowed for INSERT"}
	}

	// Analyze and boolean-coerce USING/CHECK expressions before mutating catalog state.
	var usingAnalyzed, checkAnalyzed AnalyzedExpr
	var usingExpr, checkExpr string
	var usingRead, checkRead []AnalyzedExpr
	if stmt.Qual != nil {
		var err error
		usingAnalyzed, usingExpr, usingRead, err = c.analyzePolicyExpr(stmt.Qual, rel)
		if err != nil {
			return err
		}
	}
	if stmt.WithCheck != nil {
		var err error
		checkAnalyzed, checkExpr, checkRead, err = c.analyzePolicyExpr(stmt.WithCheck, rel)
		if err != nil {
			return err
		}
	}

	// pg: src/backend/commands/policy.c — CreatePolicy (recordDependencyOnSimpleExpr)
	for _, e := range []AnalyzedExpr{usingAnalyzed, checkAnalyzed} {
		if err := c.checkExprReferences(e); err != nil {
			return err
		}
	}

	if c.snapshot {
		c.recordPolicyRoles(roles)
	}

	policy := &Policy{
		OID:           c.oidGen.Next(),
		Name:          stmt.PolicyName,
		RelOID:        rel.OID,
		CmdType:       cmdType,
		Permissive:    stmt.Permissive,
		Roles:         roles,
		UsingExpr:     usingExpr,
		CheckExpr:     checkExpr,
		UsingAnalyzed: usingAnalyzed,
		CheckAnalyzed: checkAnalyzed,
		usingRead:     usingRead,
		checkRead:     checkRead,
	}

	c.policies[policy.OID] = policy
	c.policiesByRel[rel.OID] = append(c.policiesByRel[rel.OID], policy)
	c.recordDependency('p', policy.OID, 0, 'r', rel.OID, 0, DepAuto)
	c.recordPolicyExprDeps(policy)

	return nil
}

// AlterPolicy modifies an existing row-level security policy.
//
// pg: src/backend/commands/policy.c — AlterPolicy
func (c *Catalog) AlterPolicy(stmt *nodes.AlterPolicyStmt) error {
	if stmt.Table == nil {
		return errInvalidParameterValue("ALTER POLICY requires a table name")
	}

	// Validate roles before opening the target relation, matching PostgreSQL's
	// policy_role_list_to_array in AlterPolicy.
	var newRoles []string
	if stmt.Roles != nil {
		var err error
		if newRoles, err = c.policyRoleList(stmt.Roles); err != nil {
			return err
		}
	}

	// pg: src/backend/commands/policy.c — RangeVarCallbackForPolicy
	if c.protectedSystemCatalog(stmt.Table.Schemaname, stmt.Table.Relname) {
		return errSystemCatalog(stmt.Table.Relname)
	}
	_, rel, err := c.findRelation(stmt.Table.Schemaname, stmt.Table.Relname)
	if err != nil {
		return err
	}
	if rel.RelKind != 'r' && rel.RelKind != 'p' {
		return errWrongObjectType(rel.Name, "a table")
	}

	// Stage and validate USING/WITH CHECK expressions before policy lookup,
	// matching PostgreSQL's AlterPolicy (parse/coerce expressions on rel first).
	var newUsingAnalyzed, newCheckAnalyzed AnalyzedExpr
	var newUsingExpr, newCheckExpr string
	var newUsingRead, newCheckRead []AnalyzedExpr
	if stmt.Qual != nil {
		var err error
		newUsingAnalyzed, newUsingExpr, newUsingRead, err = c.analyzePolicyExpr(stmt.Qual, rel)
		if err != nil {
			return err
		}
	}
	if stmt.WithCheck != nil {
		var err error
		newCheckAnalyzed, newCheckExpr, newCheckRead, err = c.analyzePolicyExpr(stmt.WithCheck, rel)
		if err != nil {
			return err
		}
	}

	var policy *Policy
	for _, p := range c.policiesByRel[rel.OID] {
		if p.Name == stmt.PolicyName {
			policy = p
			break
		}
	}
	if policy == nil {
		return &Error{
			Code:    CodeUndefinedObject,
			Message: fmt.Sprintf("policy %q for table %q does not exist", stmt.PolicyName, rel.Name),
		}
	}

	// Validate USING/WITH CHECK per command type.
	// pg: src/backend/commands/policy.c — AlterPolicy (lines 898-915)
	if (policy.CmdType == "select" || policy.CmdType == "delete") && stmt.WithCheck != nil {
		return &Error{Code: CodeSyntaxError,
			Message: "only USING expression allowed for SELECT, DELETE"}
	}
	if policy.CmdType == "insert" && stmt.Qual != nil {
		return &Error{Code: CodeSyntaxError,
			Message: "only WITH CHECK expression allowed for INSERT"}
	}

	// pg: src/backend/commands/policy.c — AlterPolicy (recordDependencyOnSimpleExpr)
	for _, e := range []AnalyzedExpr{newUsingAnalyzed, newCheckAnalyzed} {
		if err := c.checkExprReferences(e); err != nil {
			return err
		}
	}

	if stmt.Roles != nil {
		policy.Roles = newRoles
		if c.snapshot {
			c.recordPolicyRoles(policy.Roles)
		}
	}
	if stmt.Qual != nil {
		policy.UsingAnalyzed = newUsingAnalyzed
		policy.UsingExpr = newUsingExpr
		policy.usingRead = newUsingRead
	}
	if stmt.WithCheck != nil {
		policy.CheckAnalyzed = newCheckAnalyzed
		policy.CheckExpr = newCheckExpr
		policy.checkRead = newCheckRead
	}
	if stmt.Qual != nil || stmt.WithCheck != nil {
		c.removeDepsOf('p', policy.OID)
		c.recordDependency('p', policy.OID, 0, 'r', rel.OID, 0, DepAuto)
		c.recordPolicyExprDeps(policy)
	}

	return nil
}

// analyzePolicyExpr analyzes a policy's USING or WITH CHECK expression and
// returns it, its text, and, for one kept as written, what it reads.
func (c *Catalog) analyzePolicyExpr(expr nodes.Node, rel *Relation) (AnalyzedExpr, string, []AnalyzedExpr, error) {
	analyzed, err := c.analyzeUtilityExpr(expr, clausePolicy, rel, true)
	if err != nil {
		if c.unknownOnSnapshot(err) {
			read, err := c.writtenReads(expr, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.analyzeUtilityExpr(n, clausePolicy, rel, true)
			})
			if err != nil {
				return nil, "", nil, err
			}
			return nil, c.writtenText(expr), read, nil
		}
		return nil, "", nil, err
	}
	coerced, err := c.coerceToBoolean(analyzed, "POLICY")
	if err != nil {
		return nil, "", nil, err
	}
	rte := c.buildRelationRTE(rel)
	return coerced, c.DeparseExpr(coerced, []*RangeTableEntry{rte}, false), nil, nil
}

// extractRoleNames converts a list of RoleSpec nodes to role name strings.
// If the roles list is empty, returns ["public"] (PG default).
//
// pg: src/backend/commands/policy.c — policy role handling
// recordPolicyRoles records the cluster-wide roles a policy names, as a dump
// does not create them.
func (c *Catalog) recordPolicyRoles(roles []string) {
	for _, r := range roles {
		if r != "" && r != "public" {
			c.roles[r] = true
		}
	}
}

func (c *Catalog) extractPolicyRoles(roleList *nodes.List) []string {
	if roleList == nil || len(roleList.Items) == 0 {
		return []string{"public"}
	}
	var roles []string
	for _, item := range roleList.Items {
		rs, ok := item.(*nodes.RoleSpec)
		if !ok {
			continue
		}
		if nodes.RoleSpecType(rs.Roletype) == nodes.ROLESPEC_PUBLIC {
			roles = append(roles, "public")
		} else {
			roles = append(roles, c.ownerRoleName(rs))
		}
	}
	if len(roles) == 0 {
		return []string{"public"}
	}
	return roles
}

// policyRoleList returns the roles a policy's TO clause gives it, as
// policy_role_list_to_array does: each role in turn must exist, until
// PUBLIC, which covers every role and so stands alone: the roles named with
// it are dropped, with a warning, and those after it are not looked up.
// No clause is PUBLIC.
//
// pg: src/backend/commands/policy.c — policy_role_list_to_array
func (c *Catalog) policyRoleList(roleList *nodes.List) ([]string, error) {
	if roleList == nil || len(roleList.Items) == 0 {
		return []string{"public"}, nil
	}
	var roles []string
	for _, item := range roleList.Items {
		rs, ok := item.(*nodes.RoleSpec)
		if !ok {
			continue
		}
		// gram.y's RoleSpec makes the name public PUBLIC.
		if t := nodes.RoleSpecType(rs.Roletype); t == nodes.ROLESPEC_PUBLIC || t == nodes.ROLESPEC_CSTRING && rs.Rolename == "public" {
			if len(roleList.Items) != 1 {
				c.addWarning(CodeInvalidParameterValue, "ignoring specified roles other than PUBLIC")
			}
			return []string{"public"}, nil
		}
		r := c.ownerRoleName(rs)
		if r != "" && !c.snapshot {
			if err := c.checkRole(r); err != nil {
				return nil, err
			}
		}
		roles = append(roles, r)
	}
	if len(roles) == 0 {
		return []string{"public"}, nil
	}
	return roles, nil
}

// removePolicy removes a single policy from all catalog maps and cleans its dependencies.
func (c *Catalog) removePolicy(pol *Policy) {
	if pol == nil {
		return
	}
	delete(c.policies, pol.OID)
	delete(c.extensionMembers, pol.OID)
	c.removeDepsOf('p', pol.OID)
	c.removeDepsOn('p', pol.OID)
	c.removeComments('p', pol.OID)
	plist := c.policiesByRel[pol.RelOID]
	for i, p := range plist {
		if p.OID == pol.OID {
			c.policiesByRel[pol.RelOID] = append(plist[:i], plist[i+1:]...)
			break
		}
	}
}

// removePoliciesForRelation removes all policies belonging to a relation.
func (c *Catalog) removePoliciesForRelation(relOID uint32) {
	for _, p := range c.policiesByRel[relOID] {
		delete(c.policies, p.OID)
		delete(c.extensionMembers, p.OID)
		c.removeDepsOf('p', p.OID)
		c.removeDepsOn('p', p.OID)
		c.removeComments('p', p.OID)
	}
	delete(c.policiesByRel, relOID)
}
