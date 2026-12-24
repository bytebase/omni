package catalog

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Grant represents a recorded privilege grant.
type Grant struct {
	ObjType   byte   // 'r'=relation, 's'=sequence, 'f'=function, 'n'=schema
	ObjOID    uint32 // OID of the object
	Grantee   string // role name ("" = PUBLIC)
	Grantor   string // role that issued the grant
	Privilege string // SELECT, INSERT, UPDATE, DELETE, REFERENCES, TRIGGER, EXECUTE, USAGE, CREATE, ALL
	Columns   []string
	WithGrant bool
	// FromExtension marks a grant an extension's script made: part of the
	// extension's baseline.
	FromExtension bool
}

// ExecGrantStmt processes GRANT and REVOKE statements as ExecuteGrantStmt
// does: it finds the objects the statement names, reads its privileges
// against those the object type takes, checks each object as the
// ExecGrant_* routine of its type does, and records the grants on the
// objects whose grants the catalog keeps: relations, sequences, routines,
// schemas and types. A database, tablespace, language, large object,
// foreign-data wrapper, foreign server or parameter keeps none, and the
// catalog holds no database, tablespace, language, large object or
// parameter, so a GRANT on one of those is checked by its privileges alone.
//
// pg: src/backend/catalog/aclchk.c — ExecuteGrantStmt, ExecGrantStmt_oids
func (c *Catalog) ExecGrantStmt(stmt *nodes.GrantStmt) error {
	if err := c.refuseGrantSyntax(stmt); err != nil {
		return err
	}
	// A dump grants to cluster-wide roles it does not create, so a grantee is
	// recorded as observed rather than required — but only once the statement
	// has succeeded, as PostgreSQL's rollback would undo an earlier record.
	grantees := c.extractGrantees(stmt.Grantees)

	grantor := c.currentOwner()
	if stmt.Grantor != nil {
		grantor = c.ownerRoleName(stmt.Grantor)
		if err := c.checkRole(grantor); err != nil {
			return err
		}
	}
	if stmt.Objects == nil {
		return nil
	}
	targets, err := c.grantTargets(stmt)
	if err != nil {
		return err
	}
	privs, err := c.grantPrivileges(stmt)
	if err != nil {
		return err
	}
	for i := range targets {
		if err := c.checkGrantTarget(stmt, &targets[i], privs); err != nil {
			return err
		}
	}
	if stmt.IsGrant {
		err = c.execGrant(stmt, targets, grantees, grantor)
	} else {
		err = c.execRevoke(stmt, targets, privs, grantees, grantor)
	}
	if err != nil {
		return err
	}
	if stmt.IsGrant {
		for _, grantee := range grantees {
			if grantee != "" {
				c.roles[grantee] = true
			}
		}
	}
	return nil
}

// refuseGrantSyntax refuses, in a catalog simulating a release before 15,
// the GRANT and REVOKE syntax 15 added, as the older grammar does: ALTER
// SYSTEM among the privileges, where 14's privilege rule reads one word and
// stops at SYSTEM, and ON PARAMETER, which 14's privilege_target lacks: it
// reads PARAMETER as a table's name and stops at the parameter's.
//
// pg: src/backend/parser/gram.y — privilege, privilege_target (REL_14_25)
func (c *Catalog) refuseGrantSyntax(stmt *nodes.GrantStmt) error {
	if c.release.parameterPrivileges || c.installingSnapshot {
		return nil
	}
	if stmt.Privileges != nil {
		for _, item := range stmt.Privileges.Items {
			if ap, ok := item.(*nodes.AccessPriv); ok && ap.PrivName == "alter system" {
				return syntaxErrorAt("SYSTEM")
			}
		}
	}
	if stmt.Objtype == nodes.OBJECT_PARAMETER_ACL && stmt.Objects != nil && len(stmt.Objects.Items) > 0 {
		name, _, _ := strings.Cut(stringVal(stmt.Objects.Items[0]), ".")
		return syntaxErrorAt(name)
	}
	return nil
}

// syntaxErrorAt is the raw parser refusing the token it names.
func syntaxErrorAt(token string) error {
	return &Error{Code: CodeSyntaxError, Message: `syntax error at or near "` + token + `"`}
}

// A grantTarget is an object a GRANT or REVOKE names.
type grantTarget struct {
	code byte          // what the catalog records grants on it under; 0 for none
	oid  uint32        // 0 for an object whose grants the catalog does not record
	rel  *Relation     // a relation a TABLE grant names, checked as ExecGrant_Relation checks it
	seq  *Sequence     // a sequence a TABLE grant names, likewise
	lang *procLanguage // a language, checked as ExecGrant_Language checks it
	// privs is what is granted on it: the statement's privileges, less those
	// a sequence that a TABLE grant names does not take.
	privs []grantPriv
}

func (c *Catalog) execGrant(stmt *nodes.GrantStmt, targets []grantTarget, grantees []string, grantor string) error {
	// Grant options go to roles alone, which merge_acl_with_grant checks of
	// each object it grants on: a GRANT that finds none checks nothing.
	//
	// pg: src/backend/catalog/aclchk.c — merge_acl_with_grant
	if stmt.GrantOption && len(targets) > 0 {
		for _, g := range grantees {
			if g == "" { // empty string represents PUBLIC
				return &Error{Code: CodeInvalidGrantOperation,
					Message: "grant options can only be granted to roles"}
			}
		}
	}
	for _, t := range targets {
		if t.code == 0 || t.oid == 0 {
			continue
		}
		for _, grantee := range grantees {
			for _, priv := range t.privs {
				c.grants = append(c.grants, Grant{
					ObjType:   t.code,
					ObjOID:    t.oid,
					Grantee:   grantee,
					Grantor:   grantor,
					Privilege: priv.name,
					Columns:   priv.columns,
					WithGrant: stmt.GrantOption,
				})
			}
		}
	}
	return nil
}

func (c *Catalog) execRevoke(stmt *nodes.GrantStmt, targets []grantTarget, privs []grantPriv, grantees []string, grantor string) error {
	if len(c.grants) == 0 {
		return nil
	}
	type grantedOn struct {
		code byte
		oid  uint32
	}
	targeted := make(map[grantedOn]bool, len(targets))
	for _, t := range targets {
		if t.code != 0 && t.oid != 0 {
			targeted[grantedOn{t.code, t.oid}] = true
		}
	}
	cascade := stmt.Behavior == nodes.DROP_CASCADE
	grantPrivCovers := func(held, passed string) bool {
		h := strings.ToUpper(held)
		p := strings.ToUpper(passed)
		return h == "ALL" || p == "ALL" || h == p
	}

	trial := make([]Grant, len(c.grants))
	copy(trial, c.grants)
	removed := make([]bool, len(trial))
	lostGrantOpt := make([]bool, len(trial))
	for i, g := range trial {
		if targeted[grantedOn{g.ObjType, g.ObjOID}] && g.Grantor == grantor &&
			matchGrantee(g.Grantee, grantees) && matchPriv(g.Privilege, privs) {
			if g.WithGrant {
				lostGrantOpt[i] = true
			}
			if stmt.GrantOption {
				trial[i].WithGrant = false
			} else {
				removed[i] = true
			}
		}
	}

	for changed := true; changed; {
		changed = false
		for i, g := range trial {
			if removed[i] || g.Grantor == "" || c.objectOwnerName(g.ObjType, g.ObjOID) == g.Grantor {
				continue
			}
			lost := false
			stillHas := false
			for j, src := range trial {
				if src.ObjType != g.ObjType || src.ObjOID != g.ObjOID || src.Grantee != g.Grantor {
					continue
				}
				if !grantPrivCovers(c.grants[j].Privilege, g.Privilege) {
					continue
				}
				if lostGrantOpt[j] {
					lost = true
				}
				if !removed[j] && src.WithGrant {
					stillHas = true
				}
			}
			if lost && !stillHas {
				if !cascade {
					return errDependentObjects("grant", g.Grantor)
				}
				if g.WithGrant {
					lostGrantOpt[i] = true
				}
				removed[i] = true
				changed = true
			}
		}
	}

	kept := c.grants[:0]
	for i, g := range trial {
		if !removed[i] {
			kept = append(kept, g)
		}
	}
	c.grants = kept
	return nil
}

func matchGrantee(grantee string, grantees []string) bool {
	for _, g := range grantees {
		if g == grantee {
			return true
		}
	}
	return false
}

func matchPriv(priv string, privs []grantPriv) bool {
	for _, p := range privs {
		if p.name == priv || p.name == "ALL" {
			return true
		}
	}
	return false
}

// grantPriv is a privilege a GRANT or REVOKE names: its name, as the
// grants record it ("ALL" for ALL PRIVILEGES), its AclMode bit (0 for ALL),
// and the columns it is granted on, if any.
type grantPriv struct {
	name    string
	mode    int
	columns []string
}

// grantPrivileges reads a GRANT's or REVOKE's privileges as ExecuteGrantStmt
// does, against those the object type takes: a column list only on a TABLE
// grant (its privileges are read against each relation, by
// checkGrantRelation), and each other privilege one the release knows
// (42601) and the type takes (0LP01). A RULE privilege, which a release
// before 18 reads as none, grants nothing.
//
// pg: src/backend/catalog/aclchk.c — ExecuteGrantStmt
func (c *Catalog) grantPrivileges(stmt *nodes.GrantStmt) ([]grantPriv, error) {
	if stmt.Privileges == nil {
		return []grantPriv{{name: "ALL"}}, nil
	}
	rights, what := grantRights(stmt.Objtype)
	var out []grantPriv
	for _, item := range stmt.Privileges.Items {
		ap, ok := item.(*nodes.AccessPriv)
		if !ok {
			continue
		}
		p := grantPriv{name: ap.PrivName}
		if p.name == "" {
			p.name = "ALL"
		}
		if ap.Cols != nil && len(ap.Cols.Items) > 0 {
			if stmt.Objtype != nodes.OBJECT_TABLE {
				return nil, &Error{Code: CodeInvalidGrantOperation, Message: "column privileges are only valid for relations"}
			}
			for _, col := range ap.Cols.Items {
				p.columns = append(p.columns, stringVal(col))
			}
			out = append(out, p)
			continue
		}
		mode, str, err := c.privilegeMode(ap.PrivName)
		if err != nil {
			return nil, err
		}
		if mode&^rights != 0 {
			return nil, &Error{Code: CodeInvalidGrantOperation, Message: fmt.Sprintf("invalid privilege type %s for %s", str, what)}
		}
		if mode == 0 {
			continue
		}
		p.mode = mode
		out = append(out, p)
	}
	return out, nil
}

func (c *Catalog) extractGrantees(granteeList *nodes.List) []string {
	if granteeList == nil {
		return nil
	}
	var result []string
	for _, item := range granteeList.Items {
		rs, ok := item.(*nodes.RoleSpec)
		if !ok {
			continue
		}
		if nodes.RoleSpecType(rs.Roletype) == nodes.ROLESPEC_PUBLIC {
			result = append(result, "")
		} else {
			result = append(result, c.ownerRoleName(rs))
		}
	}
	return result
}

// roleSpecName returns the role name from a RoleSpec node.
func roleSpecName(rs *nodes.RoleSpec) string {
	switch nodes.RoleSpecType(rs.Roletype) {
	case nodes.ROLESPEC_CSTRING:
		return rs.Rolename
	case nodes.ROLESPEC_CURRENT_ROLE, nodes.ROLESPEC_CURRENT_USER:
		return "CURRENT_USER"
	case nodes.ROLESPEC_SESSION_USER:
		return "SESSION_USER"
	case nodes.ROLESPEC_PUBLIC:
		return ""
	default:
		return rs.Rolename
	}
}

// grantTargets finds the objects a GRANT or REVOKE names, as
// objectNamesToOids and objectsInSchemaToOids do.
//
// pg: src/backend/catalog/aclchk.c — objectNamesToOids, objectsInSchemaToOids
func (c *Catalog) grantTargets(stmt *nodes.GrantStmt) ([]grantTarget, error) {
	if stmt.Targtype == nodes.ACL_TARGET_ALL_IN_SCHEMA {
		return c.grantTargetsInSchemas(stmt.Objtype, stmt.Objects)
	}
	var out []grantTarget
	for _, obj := range stmt.Objects.Items {
		t, err := c.grantTarget(stmt.Objtype, obj)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// grantTarget finds one object a GRANT or REVOKE names. A TABLE grant names
// any relation, a sequence among them. A database, tablespace, language,
// large object or parameter the catalog holds none of, so any name is
// taken; a foreign-data wrapper or server it holds, as CREATE SERVER and
// COMMENT find them.
func (c *Catalog) grantTarget(objType nodes.ObjectType, obj nodes.Node) (grantTarget, error) {
	switch objType {
	case nodes.OBJECT_TABLE:
		rv, ok := obj.(*nodes.RangeVar)
		if !ok {
			return grantTarget{}, errInvalidParameterValue("expected RangeVar for GRANT on relation")
		}
		_, rel, err := c.findRelation(rv.Schemaname, rv.Relname)
		if err == nil {
			return grantTarget{code: 'r', oid: rel.OID, rel: rel}, nil
		}
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
			if seq, seqErr := c.findSequence(rv.Schemaname, rv.Relname); seqErr == nil {
				return grantTarget{code: 's', oid: seq.OID, seq: seq}, nil
			}
		}
		return grantTarget{}, err
	case nodes.OBJECT_SEQUENCE:
		rv, ok := obj.(*nodes.RangeVar)
		if !ok {
			return grantTarget{}, errInvalidParameterValue("expected RangeVar for GRANT on sequence")
		}
		seq, err := c.findSequence(rv.Schemaname, rv.Relname)
		if err != nil {
			return grantTarget{}, err
		}
		return grantTarget{code: 's', oid: seq.OID}, nil
	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE:
		owa, ok := obj.(*nodes.ObjectWithArgs)
		if !ok {
			return grantTarget{}, errInvalidParameterValue("expected ObjectWithArgs for GRANT on function")
		}
		oid, err := c.resolveGrantRoutine(objType, owa)
		if err != nil {
			return grantTarget{}, err
		}
		return grantTarget{code: 'f', oid: oid}, nil
	case nodes.OBJECT_SCHEMA:
		name := grantObjectName(obj)
		s := c.schemaByName[name]
		if s == nil {
			if c.snapshotMayHoldSchema(name) {
				return grantTarget{}, nil
			}
			return grantTarget{}, errUndefinedSchema(name)
		}
		return grantTarget{code: 'n', oid: s.OID}, nil
	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		// obj is a *nodes.List of name parts (like DROP TYPE).
		schemaName, typeName := extractDropObjectName(obj)
		var bt *BuiltinType
		if schemaName != "" {
			schema, err := c.resolveTargetSchema(schemaName)
			if err != nil {
				return grantTarget{}, err
			}
			bt = c.typeByName[typeKey{ns: schema.OID, name: typeName}]
		} else {
			for _, nsOID := range c.searchPathWithCatalog() {
				if found := c.typeByName[typeKey{ns: nsOID, name: typeName}]; found != nil {
					bt = found
					break
				}
			}
		}
		if bt == nil {
			return grantTarget{}, errUndefinedType(typeName)
		}
		if objType == nodes.OBJECT_DOMAIN && bt.Type != 'd' {
			return grantTarget{}, errWrongObjectType(typeName, "a domain")
		}
		return grantTarget{code: 'T', oid: bt.OID}, nil
	case nodes.OBJECT_FDW:
		name := grantObjectName(obj)
		if c.fdws[name] == nil && !c.allowImplicitForeignServer && !c.snapshotMayHoldExtensionMember() {
			return grantTarget{}, errUndefinedObject("foreign-data wrapper", name)
		}
		return grantTarget{}, nil
	case nodes.OBJECT_FOREIGN_SERVER:
		name := grantObjectName(obj)
		if c.foreignServers[name] == nil && !c.allowImplicitForeignServer {
			return grantTarget{}, errUndefinedObject("server", name)
		}
		return grantTarget{}, nil
	case nodes.OBJECT_LANGUAGE:
		lang, err := c.lookupLanguage(grantObjectName(obj))
		return grantTarget{lang: lang}, err
	case nodes.OBJECT_DATABASE, nodes.OBJECT_TABLESPACE, nodes.OBJECT_LARGEOBJECT, nodes.OBJECT_PARAMETER_ACL:
		return grantTarget{}, nil
	}
	return grantTarget{}, errInvalidParameterValue("unsupported grant object type")
}

// grantObjectName reads the name of a schema, database, tablespace,
// language, foreign-data wrapper or server a GRANT names, which the parser
// writes as a one-name list.
func grantObjectName(obj nodes.Node) string {
	if lst, ok := obj.(*nodes.List); ok && len(lst.Items) > 0 {
		return stringVal(lst.Items[len(lst.Items)-1])
	}
	return stringVal(obj)
}

// grantTargetsInSchemas finds the objects of a GRANT's or REVOKE's ALL ...
// IN SCHEMA: each table, view, materialized view, foreign table and
// partitioned table, each sequence, or each routine of the kinds named
// (FUNCTIONS takes aggregates and window functions too), of each schema.
// A schema a snapshot may hold though the catalog does not adds none.
//
// pg: src/backend/catalog/aclchk.c — objectsInSchemaToOids, getRelationsInNamespace
func (c *Catalog) grantTargetsInSchemas(objType nodes.ObjectType, names *nodes.List) ([]grantTarget, error) {
	var out []grantTarget
	for _, item := range names.Items {
		name := grantObjectName(item)
		s := c.schemaByName[name]
		if s == nil {
			if c.snapshotMayHoldSchema(name) {
				continue
			}
			return nil, errUndefinedSchema(name)
		}
		switch objType {
		case nodes.OBJECT_TABLE:
			for _, kind := range []byte{'r', 'v', 'm', 'f', 'p'} {
				var rels []*Relation
				for _, rel := range s.Relations {
					if rel.RelKind == kind {
						rels = append(rels, rel)
					}
				}
				sort.Slice(rels, func(i, j int) bool { return rels[i].OID < rels[j].OID })
				for _, rel := range rels {
					out = append(out, grantTarget{code: 'r', oid: rel.OID, rel: rel})
				}
			}
		case nodes.OBJECT_SEQUENCE:
			var seqs []*Sequence
			for _, seq := range s.Sequences {
				seqs = append(seqs, seq)
			}
			sort.Slice(seqs, func(i, j int) bool { return seqs[i].OID < seqs[j].OID })
			for _, seq := range seqs {
				out = append(out, grantTarget{code: 's', oid: seq.OID})
			}
		case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE:
			// The catalog records no grant on a built-in routine of
			// pg_catalog's: PostgreSQL's ACL of each changes, and the
			// statement holds.
			var oids []uint32
			for oid, up := range c.userProcs {
				if up.Schema == s && lookupKindAdmits(objType, up.Kind) {
					oids = append(oids, oid)
				}
			}
			slices.Sort(oids)
			for _, oid := range oids {
				out = append(out, grantTarget{code: 'f', oid: oid})
			}
		}
	}
	return out, nil
}

// checkGrantTarget checks an object a GRANT or REVOKE found as the
// ExecGrant_* routine of its type does, and settles what is granted on it.
//
// pg: src/backend/catalog/aclchk.c — ExecGrant_Relation, ExecGrant_Language
func (c *Catalog) checkGrantTarget(stmt *nodes.GrantStmt, t *grantTarget, privs []grantPriv) error {
	t.privs = privs
	switch {
	case t.rel != nil:
		return c.checkGrantRelation(t.rel, privs)
	case t.seq != nil:
		kept, err := c.grantSequenceAsTable(t.seq, privs)
		if err != nil {
			return err
		}
		t.privs = kept
	case t.lang != nil && !t.lang.Trusted:
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"language %q is not trusted\nDetail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.", t.lang.Name)}
	}
	return nil
}

// checkGrantRelation checks a relation a TABLE grant names: no composite
// type, no USAGE (a sequence's privilege, which the statement's
// privileges were read with), and each column privilege one a column takes,
// on columns the relation has.
//
// pg: src/backend/catalog/aclchk.c — ExecGrant_Relation, expand_col_privileges
func (c *Catalog) checkGrantRelation(rel *Relation, privs []grantPriv) error {
	if rel.RelKind == 'c' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is a composite type", rel.Name)}
	}
	for _, p := range privs {
		if p.columns == nil && p.mode&^relationRights != 0 {
			return &Error{Code: CodeInvalidGrantOperation, Message: "invalid privilege type USAGE for table"}
		}
	}
	for _, p := range privs {
		if p.columns == nil {
			continue
		}
		if err := c.checkColumnPrivilege(p); err != nil {
			return err
		}
		for _, col := range p.columns {
			if _, ok := rel.colByName[col]; !ok && !hasSystemColumn(rel, col) {
				return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q of relation %q does not exist", col, rel.Name)}
			}
		}
	}
	return nil
}

// checkColumnPrivilege refuses a column privilege no column takes.
func (c *Catalog) checkColumnPrivilege(p grantPriv) error {
	if p.name == "ALL" {
		return nil
	}
	mode, str, err := c.privilegeMode(p.name)
	if err != nil {
		return err
	}
	if mode&^columnRights != 0 {
		return &Error{Code: CodeInvalidGrantOperation, Message: fmt.Sprintf("invalid privilege type %s for column", str)}
	}
	return nil
}

// grantSequenceAsTable returns what a TABLE grant naming a sequence grants
// on it: the privileges a sequence takes, with a warning for those it
// drops, and of its column privileges SELECT alone, on columns a sequence
// has, likewise.
//
// pg: src/backend/catalog/aclchk.c — ExecGrant_Relation, expand_col_privileges
func (c *Catalog) grantSequenceAsTable(seq *Sequence, privs []grantPriv) ([]grantPriv, error) {
	var kept []grantPriv
	dropped := false
	for _, p := range privs {
		if p.columns == nil && p.mode&^sequenceRights != 0 {
			dropped = true
			continue
		}
		if p.columns == nil {
			kept = append(kept, p)
		}
	}
	if dropped {
		c.addWarning(CodeInvalidGrantOperation, fmt.Sprintf("sequence %q only supports USAGE, SELECT, and UPDATE privileges", seq.Name))
	}
	for _, p := range privs {
		if p.columns == nil {
			continue
		}
		if err := c.checkColumnPrivilege(p); err != nil {
			return nil, err
		}
		if p.name != "select" {
			c.addWarning(CodeInvalidGrantOperation, fmt.Sprintf("sequence %q only supports SELECT column privileges", seq.Name))
		}
		for _, col := range p.columns {
			if !sequenceColumn(col) {
				return nil, &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q of relation %q does not exist", col, seq.Name)}
			}
		}
		if p.name == "select" || p.name == "ALL" {
			kept = append(kept, grantPriv{name: "select", mode: aclSelect, columns: p.columns})
		}
	}
	return kept, nil
}

// sequenceColumn reports whether a sequence has a column of the name: the
// three its relation stores, or a system column.
//
// pg: src/backend/commands/sequence.c — DefineSequence
func sequenceColumn(name string) bool {
	switch name {
	case "last_value", "log_cnt", "is_called":
		return true
	}
	return isSystemColumnName(name)
}

func (c *Catalog) resolveGrantRoutine(objType nodes.ObjectType, owa *nodes.ObjectWithArgs) (uint32, error) {
	kindStr := "function"
	switch objType {
	case nodes.OBJECT_PROCEDURE:
		kindStr = "procedure"
	case nodes.OBJECT_AGGREGATE:
		kindStr = "aggregate"
	case nodes.OBJECT_ROUTINE:
		kindStr = "routine"
	}
	schemaName, funcName := qualifiedName(owa.Objname)
	argOIDs, argErr := c.routineArgOIDs(owa)
	if argErr != nil {
		return 0, argErr
	}
	var schemasToSearch []uint32
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return 0, err
		}
		schemasToSearch = []uint32{schema.OID}
	} else {
		schemasToSearch = c.routineSearchPathWithCatalog()
	}

	checkRoutineKind := func(kind byte) error {
		switch objType {
		case nodes.OBJECT_PROCEDURE:
			if kind != 'p' {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not a procedure", funcName)}
			}
		case nodes.OBJECT_FUNCTION:
			if kind == 'p' {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not a function", funcName)}
			}
		case nodes.OBJECT_AGGREGATE:
			if kind != PROKIND_AGGREGATE {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not an aggregate", funcName)}
			}
		}
		return nil
	}
	procSchemaOID := func(p *BuiltinProc) (uint32, bool) {
		if p.OID < FirstNormalObjectId {
			return PGCatalogNamespace, true
		}
		if up := c.userProcs[p.OID]; up != nil && up.Schema != nil {
			return up.Schema.OID, true
		}
		return 0, false
	}

	if argOIDs != nil {
		for _, nsOID := range schemasToSearch {
			for _, p := range c.procByName[funcName] {
				pNS, ok := procSchemaOID(p)
				if !ok || pNS != nsOID || int(p.NArgs) != len(argOIDs) {
					continue
				}
				match := true
				for i, a := range argOIDs {
					if p.ArgTypes[i] != a {
						match = false
						break
					}
				}
				if match {
					if err := checkRoutineKind(p.Kind); err != nil {
						return 0, err
					}
					return p.OID, nil
				}
			}
		}
		return 0, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("%s %s does not exist", kindStr, funcName)}
	}

	for _, nsOID := range schemasToSearch {
		var matches []*BuiltinProc
		for _, p := range c.procByName[funcName] {
			pNS, ok := procSchemaOID(p)
			if !ok || pNS != nsOID {
				continue
			}
			if checkRoutineKind(p.Kind) == nil {
				matches = append(matches, p)
			}
		}
		if len(matches) > 1 {
			return 0, errAmbiguousFunction(funcName)
		}
		if len(matches) == 1 {
			return matches[0].OID, nil
		}
	}
	return 0, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("%s %s does not exist", kindStr, funcName)}
}

// removeGrantsForObject removes all grants on the given object.
func (c *Catalog) removeGrantsForObject(objType byte, objOID uint32) {
	n := 0
	for _, g := range c.grants {
		if g.ObjType == objType && g.ObjOID == objOID {
			continue
		}
		c.grants[n] = g
		n++
	}
	c.grants = c.grants[:n]
}

// The privileges each kind of object takes.
//
// pg: src/include/utils/acl.h — ACL_ALL_RIGHTS_*
const (
	relationRights = aclInsert | aclSelect | aclUpdate | aclDelete | aclTruncate | aclReferences | aclTrigger | aclMaintain
	sequenceRights = aclUsage | aclSelect | aclUpdate
	columnRights   = aclInsert | aclSelect | aclUpdate | aclReferences
)

// grantRights returns the privileges a GRANT on an object type takes, and
// the word its refusal names the type by. A TABLE grant may name a
// sequence, so it takes a sequence's privileges too until it finds which
// (checkGrantRelation, grantSequenceAsTable).
//
// pg: src/backend/catalog/aclchk.c — ExecuteGrantStmt
func grantRights(objType nodes.ObjectType) (int, string) {
	switch objType {
	case nodes.OBJECT_TABLE:
		return relationRights | sequenceRights, "relation"
	case nodes.OBJECT_SEQUENCE:
		return sequenceRights, "sequence"
	case nodes.OBJECT_DATABASE:
		return aclCreate | aclCreateTemp | aclConnect, "database"
	case nodes.OBJECT_DOMAIN:
		return aclUsage, "domain"
	case nodes.OBJECT_FUNCTION:
		return aclExecute, "function"
	case nodes.OBJECT_LANGUAGE:
		return aclUsage, "language"
	case nodes.OBJECT_LARGEOBJECT:
		return aclSelect | aclUpdate, "large object"
	case nodes.OBJECT_SCHEMA:
		return aclUsage | aclCreate, "schema"
	case nodes.OBJECT_PROCEDURE:
		return aclExecute, "procedure"
	case nodes.OBJECT_ROUTINE:
		return aclExecute, "routine"
	case nodes.OBJECT_TABLESPACE:
		return aclCreate, "tablespace"
	case nodes.OBJECT_TYPE:
		return aclUsage, "type"
	case nodes.OBJECT_FDW:
		return aclUsage, "foreign-data wrapper"
	case nodes.OBJECT_FOREIGN_SERVER:
		return aclUsage, "foreign server"
	case nodes.OBJECT_PARAMETER_ACL:
		return aclSet | aclAlterSystem, "parameter"
	}
	return 0, "object"
}

// AclMode bits, as PostgreSQL numbers them.
//
// pg: src/include/nodes/parsenodes.h
const (
	aclInsert      = 1 << 0
	aclSelect      = 1 << 1
	aclUpdate      = 1 << 2
	aclDelete      = 1 << 3
	aclTruncate    = 1 << 4
	aclReferences  = 1 << 5
	aclTrigger     = 1 << 6
	aclExecute     = 1 << 7
	aclUsage       = 1 << 8
	aclCreate      = 1 << 9
	aclCreateTemp  = 1 << 10
	aclConnect     = 1 << 11
	aclSet         = 1 << 12
	aclAlterSystem = 1 << 13
	aclMaintain    = 1 << 14
)

// aclPrivileges are the privilege names string_to_privilege reads, in
// AclMode bit order, as privilege_to_string writes them.
//
// pg: src/backend/catalog/aclchk.c — string_to_privilege, privilege_to_string
var aclPrivileges = []struct {
	names []string
	mode  int
	str   string
}{
	{[]string{"insert"}, aclInsert, "INSERT"},
	{[]string{"select"}, aclSelect, "SELECT"},
	{[]string{"update"}, aclUpdate, "UPDATE"},
	{[]string{"delete"}, aclDelete, "DELETE"},
	{[]string{"truncate"}, aclTruncate, "TRUNCATE"},
	{[]string{"references"}, aclReferences, "REFERENCES"},
	{[]string{"trigger"}, aclTrigger, "TRIGGER"},
	{[]string{"execute"}, aclExecute, "EXECUTE"},
	{[]string{"usage"}, aclUsage, "USAGE"},
	{[]string{"create"}, aclCreate, "CREATE"},
	{[]string{"temporary", "temp"}, aclCreateTemp, "TEMP"},
	{[]string{"connect"}, aclConnect, "CONNECT"},
	{[]string{"set"}, aclSet, "SET"},
	{[]string{"alter system"}, aclAlterSystem, "ALTER SYSTEM"},
	{[]string{"maintain"}, aclMaintain, "MAINTAIN"},
}

// stringToPrivilege reads a privilege name as GRANT writes it (lower case).
//
// pg: src/backend/catalog/aclchk.c — string_to_privilege, privilege_to_string
func stringToPrivilege(name string) (mode int, str string, err error) {
	for _, p := range aclPrivileges {
		for _, n := range p.names {
			if n == name {
				return p.mode, p.str, nil
			}
		}
	}
	return 0, "", unrecognizedPrivilege(name)
}

// privilegeMode reads a privilege name as the release's string_to_privilege
// does: SET and ALTER SYSTEM from 15, where 14's grammar stops at ALTER
// SYSTEM's SYSTEM; MAINTAIN from 17; and RULE, before 18, as no privilege.
//
// pg: src/backend/catalog/aclchk.c — string_to_privilege
func (c *Catalog) privilegeMode(name string) (mode int, str string, err error) {
	switch name {
	case "rule":
		if c.release.rulePrivilegeIgnored {
			return 0, "", nil
		}
	case "alter system":
		if !c.release.parameterPrivileges {
			return 0, "", syntaxErrorAt("SYSTEM")
		}
	case "set":
		if !c.release.parameterPrivileges {
			return 0, "", unrecognizedPrivilege(name)
		}
	case "maintain":
		if !c.release.maintainPrivilege {
			return 0, "", unrecognizedPrivilege(name)
		}
	}
	return stringToPrivilege(name)
}

func unrecognizedPrivilege(name string) error {
	return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("unrecognized privilege type %q", name)}
}

// execAlterDefaultPrivileges checks an ALTER DEFAULT PRIVILEGES as
// ExecAlterDefaultPrivilegesStmt does before it records the default ACL:
// each privilege one the object type has, no column list, the schemas named
// existing, IN SCHEMA left out for SCHEMAS and LARGE OBJECTS, and no grant
// option given to PUBLIC. The catalog records no default ACL, and no role
// it names is required, as GRANT requires none: roles are the cluster's.
//
// pg: src/backend/catalog/aclchk.c — ExecAlterDefaultPrivilegesStmt, SetDefaultACLsInSchemas, SetDefaultACL, merge_acl_with_grant
func (c *Catalog) execAlterDefaultPrivileges(stmt *nodes.AlterDefaultPrivilegesStmt) error {
	var schemas *nodes.List
	var haveSchemas, haveRoles bool
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			d, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			switch d.Defname {
			case "schemas":
				if haveSchemas {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				haveSchemas = true
				schemas, _ = d.Arg.(*nodes.List)
			case "roles":
				if haveRoles {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				haveRoles = true
			}
		}
	}
	action := stmt.Action
	if action == nil {
		return nil
	}
	var allRights int
	var what string
	switch action.Objtype {
	case nodes.OBJECT_TABLE:
		allRights = relationRights
		what = "relation"
	case nodes.OBJECT_SEQUENCE:
		allRights = sequenceRights
		what = "sequence"
	case nodes.OBJECT_FUNCTION:
		allRights = aclExecute
		what = "function"
	case nodes.OBJECT_PROCEDURE:
		allRights = aclExecute
		what = "procedure"
	case nodes.OBJECT_ROUTINE:
		allRights = aclExecute
		what = "routine"
	case nodes.OBJECT_TYPE:
		allRights = aclUsage
		what = "type"
	case nodes.OBJECT_SCHEMA:
		allRights = aclUsage | aclCreate
		what = "schema"
	case nodes.OBJECT_LARGEOBJECT:
		allRights = aclSelect | aclUpdate
		what = "large object"
	default:
		return nil
	}
	if action.Privileges != nil {
		for _, item := range action.Privileges.Items {
			ap, ok := item.(*nodes.AccessPriv)
			if !ok {
				continue
			}
			if ap.Cols != nil && len(ap.Cols.Items) > 0 {
				return &Error{Code: CodeInvalidGrantOperation, Message: "default privileges cannot be set for columns"}
			}
			if ap.PrivName == "" {
				continue
			}
			mode, str, err := c.privilegeMode(ap.PrivName)
			if err != nil {
				return err
			}
			if mode&^allRights != 0 {
				return &Error{Code: CodeInvalidGrantOperation, Message: fmt.Sprintf("invalid privilege type %s for %s", str, what)}
			}
		}
	}
	setDefaultACL := func(inSchema bool) error {
		if inSchema {
			switch action.Objtype {
			case nodes.OBJECT_SCHEMA:
				return &Error{Code: CodeInvalidGrantOperation, Message: "cannot use IN SCHEMA clause when using GRANT/REVOKE ON SCHEMAS"}
			case nodes.OBJECT_LARGEOBJECT:
				return &Error{Code: CodeInvalidGrantOperation, Message: "cannot use IN SCHEMA clause when using GRANT/REVOKE ON LARGE OBJECTS"}
			}
		}
		if action.IsGrant && action.GrantOption && action.Grantees != nil {
			for _, item := range action.Grantees.Items {
				if rs, ok := item.(*nodes.RoleSpec); ok && nodes.RoleSpecType(rs.Roletype) == nodes.ROLESPEC_PUBLIC {
					return &Error{Code: CodeInvalidGrantOperation, Message: "grant options can only be granted to roles"}
				}
			}
		}
		return nil
	}
	if schemas == nil || len(schemas.Items) == 0 {
		return setDefaultACL(false)
	}
	for _, item := range schemas.Items {
		name := stringVal(item)
		if c.schemaByName[name] == nil && !c.snapshotMayHoldSchema(name) {
			return errUndefinedSchema(name)
		}
		if err := setDefaultACL(true); err != nil {
			return err
		}
	}
	return nil
}
