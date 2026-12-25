package catalog

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// DepType classifies a dependency.
type DepType byte

const (
	DepNormal        DepType = 'n' // requires CASCADE to drop referent
	DepAuto          DepType = 'a' // auto-dropped with referent
	DepInternal      DepType = 'i' // inseparable from referent
	DepPartitionPri  DepType = 'P' // partition object → parent object
	DepPartitionSec  DepType = 'S' // partition object → partition table
	DepAutoExtension DepType = 'x' // auto-dropped with extension (ALTER ... DEPENDS ON EXTENSION)
)

// DepEntry records a dependency between two catalog objects.
//
// pg: src/include/catalog/pg_depend.h
type DepEntry struct {
	ObjType  byte // 'r'=relation, 'i'=index, 'c'=constraint, 't'=type
	ObjOID   uint32
	ObjSubID int32 // pg: pg_depend.objsubid (attnum, or 0 for whole object)
	RefType  byte
	RefOID   uint32
	RefSubID int32 // pg: pg_depend.refobjsubid (attnum, or 0 for whole object)
	DepType  DepType
}

// recordDependency adds a dependency entry.
//
// pg: src/backend/catalog/pg_depend.c — recordDependencyOn
func (c *Catalog) recordDependency(objType byte, objOID uint32, objSubID int32,
	refType byte, refOID uint32, refSubID int32, depType DepType) {
	c.deps = append(c.deps, DepEntry{
		ObjType:  objType,
		ObjOID:   objOID,
		ObjSubID: objSubID,
		RefType:  refType,
		RefOID:   refOID,
		RefSubID: refSubID,
		DepType:  depType,
	})
}

// findNormalDependents returns all DepNormal entries that reference the given object.
func (c *Catalog) findNormalDependents(refType byte, refOID uint32) []DepEntry {
	var result []DepEntry
	for _, d := range c.deps {
		if d.RefType == refType && d.RefOID == refOID && d.DepType == DepNormal {
			result = append(result, d)
		}
	}
	return result
}

// dependentObject is one object found by relationDependents.
type dependentObject struct {
	ObjType  byte
	ObjOID   uint32
	ObjSubID int32
	// Normal reports that every entry linking the object to the target is
	// DepNormal. RESTRICT refuses to drop such an object; one linked by any
	// AUTO or INTERNAL entry goes with the target.
	Normal bool
}

// relationDependents returns the objects that depend on the relation relOID,
// or on its column attnum when attnum is not 0, one entry per object. A
// column target matches only the entries on that column. A whole-relation
// target matches the entries on the relation and on any of its columns, and
// skips the relation's own entries (a generated column reading another
// column), since its columns go with it.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects scans
// refobjsubid only for a column target; stack_address_present_add_flags
// treats a column of a relation being dropped as part of it; and
// reportDependentObjects reports only objects that no AUTO or INTERNAL
// dependency reached.
func (c *Catalog) relationDependents(relOID uint32, attnum int16) []dependentObject {
	type objKey struct {
		objType  byte
		objOID   uint32
		objSubID int32
	}
	var result []dependentObject
	pos := make(map[objKey]int)
	for _, d := range c.deps {
		if d.RefType != 'r' || d.RefOID != relOID {
			continue
		}
		if attnum != 0 && d.RefSubID != int32(attnum) {
			continue
		}
		if d.ObjType == 'r' && d.ObjOID == relOID && (attnum == 0 || d.ObjSubID == 0 || d.ObjSubID == int32(attnum)) {
			continue
		}
		k := objKey{d.ObjType, d.ObjOID, d.ObjSubID}
		i, ok := pos[k]
		if !ok {
			i = len(result)
			pos[k] = i
			result = append(result, dependentObject{ObjType: d.ObjType, ObjOID: d.ObjOID, ObjSubID: d.ObjSubID, Normal: true})
		}
		if d.DepType != DepNormal {
			result[i].Normal = false
		}
	}
	return result
}

// recordColumnDependencies records a dependency of an object on each column
// of the relation relOID in attnums; 0, an expression column, is skipped.
// Objects cloned to a partition or a LIKE copy record these as their source
// does, so a DROP COLUMN finds them.
func (c *Catalog) recordColumnDependencies(objType byte, objOID, relOID uint32, attnums []int16, depType DepType) {
	for _, attnum := range attnums {
		if attnum != 0 {
			c.recordDependency(objType, objOID, 0, 'r', relOID, int32(attnum), depType)
		}
	}
}

// hasNormalDependent reports whether any of deps needs CASCADE to drop.
func hasNormalDependent(deps []dependentObject) bool {
	for _, d := range deps {
		if d.Normal {
			return true
		}
	}
	return false
}

// exprColumns returns the columns of the relation relOID that expr reads, in
// order of first appearance.
//
// pg: src/backend/catalog/heap.c — StoreRelCheck (pull_var_clause)
func (c *Catalog) exprColumns(expr AnalyzedExpr, relOID uint32) []int16 {
	var refs []depRef
	c.walkExprRefsWithRel(expr, relOID, &refs, make(map[depRef]bool))
	var cols []int16
	for _, r := range refs {
		if r.refType == 'r' && r.refOID == relOID {
			cols = append(cols, int16(r.refSubID))
		}
	}
	return cols
}

// removeDepsOf removes all dependency entries where the given object is the dependent (Obj).
func (c *Catalog) removeDepsOf(objType byte, objOID uint32) {
	n := 0
	for _, d := range c.deps {
		if d.ObjType == objType && d.ObjOID == objOID {
			continue
		}
		c.deps[n] = d
		n++
	}
	c.deps = c.deps[:n]
}

// recordDependencyOnExpr walks an analyzed expression tree and records
// dependencies on functions, operators, and types it references.
//
// pg: src/backend/catalog/dependency.c — recordDependencyOnExpr
func (c *Catalog) recordDependencyOnExpr(objType byte, objOID uint32, expr AnalyzedExpr, depType DepType) {
	refs := c.findExprReferences(expr)
	for _, ref := range refs {
		c.recordDependency(objType, objOID, 0, ref.refType, ref.refOID, ref.refSubID, depType)
	}
}

// recordDependencyOnSingleRelExpr records dependencies from an expression
// that references a single relation (varno=1, varlevelsup=0). Column
// references to that relation are recorded with selfBehavior; all other
// references (functions, operators, types) are recorded with behavior.
//
// pg: src/backend/catalog/dependency.c — recordDependencyOnSingleRelExpr
func (c *Catalog) recordDependencyOnSingleRelExpr(
	objType byte, objOID uint32,
	expr AnalyzedExpr, relOID uint32,
	behavior, selfBehavior DepType,
) {
	c.recordDependencyOnSingleRelExprForObject(objType, objOID, 0, expr, relOID, behavior, selfBehavior)
}

func (c *Catalog) recordDependencyOnSingleRelExprForObject(
	objType byte, objOID uint32, objSubID int32,
	expr AnalyzedExpr, relOID uint32,
	behavior, selfBehavior DepType,
) {
	if expr == nil {
		return
	}

	// Walk expression tree for all references (functions, operators, types, columns).
	// pg: find_expr_references_walker with a bogus rangetable for Var resolution.
	var refs []depRef
	seen := make(map[depRef]bool)
	c.walkExprRefsWithRel(expr, relOID, &refs, seen)

	// Separate self-dependencies (column refs to relOID) from external deps.
	// pg: recordDependencyOnSingleRelExpr lines 1635-1653
	for _, ref := range refs {
		if ref.refType == 'r' && ref.refOID == relOID {
			c.recordDependency(objType, objOID, objSubID, ref.refType, ref.refOID, ref.refSubID, selfBehavior)
		} else {
			c.recordDependency(objType, objOID, objSubID, ref.refType, ref.refOID, ref.refSubID, behavior)
		}
	}
}

// walkExprRefsWithRel collects the objects an expression references: the
// functions it calls (directly or through an operator) and the sequence a
// nextval() names. With a nonzero relOID it also adds a per-column reference
// to relOID for each Var of the current query level.
//
// pg: find_expr_references_walker — Var case (lines 1710-1751)
func (c *Catalog) walkExprRefsWithRel(expr AnalyzedExpr, relOID uint32, refs *[]depRef, seen map[depRef]bool) {
	addRef := func(t byte, oid uint32, subID int32) {
		if oid == 0 || oid < FirstNormalObjectId {
			return
		}
		r := depRef{refType: t, refOID: oid, refSubID: subID}
		if !seen[r] {
			seen[r] = true
			*refs = append(*refs, r)
		}
	}
	addOperRef := func(opOID uint32) {
		addRef('O', opOID, 0)
		if op := c.operByOID[opOID]; op != nil {
			addRef('f', op.Code, 0)
		}
	}

	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if e != nil {
			if _, isVar := e.(*VarExpr); !isVar {
				addRef('t', e.exprType(), 0)
			}
		}
		switch v := e.(type) {
		case *VarExpr:
			// pg: find_expr_references_walker — Var case
			// A whole-row Var (attno=0) adds no column dependency.
			// Otherwise add a per-column reference to the relation.
			if relOID != 0 && v.AttNum > 0 && v.LevelsUp == 0 {
				addRef('r', relOID, int32(v.AttNum))
			}
		case *FuncCallExpr:
			addRef('f', v.FuncOID, 0)
		case *ConstExpr:
			if v.RelOID != 0 {
				addRef(c.relationRefType(v.RelOID), v.RelOID, 0)
			}
			// A text search object initdb made has an OID below
			// FirstNormalObjectId, which pins it only when it is pinned.
			// pg: find_expr_references_walker — Const case (REGCONFIGOID, REGDICTIONARYOID)
			if o := c.nsObjectByOID(v.SearchObjectOID); o != nil && !o.pinned {
				if r := (depRef{refType: o.dep(), refOID: o.OID}); !seen[r] {
					seen[r] = true
					*refs = append(*refs, r)
				}
			}
		case *AggExpr:
			addRef('f', v.AggFuncOID, 0)
			for _, item := range v.AggOrder {
				addOperRef(item.UsingOp)
			}
		case *WindowFuncExpr:
			addRef('f', v.FuncOID, 0)
		case *OpExpr:
			addOperRef(v.OpOID)
		case *DistinctExprQ:
			addOperRef(v.OpOID)
		case *ScalarArrayOpExpr:
			addOperRef(v.OpOID)
		case *NullIfExprQ:
			addOperRef(v.OpOID)
		case *CollateExprQ:
			addRef('L', v.CollOID, 0)
		case *SubLinkExpr:
			c.walkExprRefsWithRel(v.TestExpr, relOID, refs, seen)
			for _, op := range v.OpOIDs {
				addOperRef(op)
			}
			if v.SubQuery != nil {
				for _, te := range v.SubQuery.TargetList {
					c.walkExprRefsWithRel(te.Expr, relOID, refs, seen)
				}
				// pg: find_expr_references_walker — Query case records each RTE_RELATION.
				for _, rte := range v.SubQuery.RangeTable {
					if rte.Kind == RTERelation {
						addRef(c.relationRefType(rte.RelOID), rte.RelOID, 0)
					}
				}
			}
			return false
		}
		return true
	})
}

// relationRefType is the type recordDependency takes for the relation a query
// reads: a sequence's, or a table's or view's.
func (c *Catalog) relationRefType(oid uint32) byte {
	if c.sequenceByOID[oid] != nil {
		return 's'
	}
	if c.indexes[oid] != nil {
		return 'i'
	}
	return 'r'
}

// depRef is an object reference found in an expression tree.
type depRef struct {
	refType  byte
	refOID   uint32
	refSubID int32
}

// findExprReferences walks an expression tree to collect referenced objects.
//
// pg: src/backend/catalog/dependency.c — find_expr_references_walker
func (c *Catalog) findExprReferences(expr AnalyzedExpr) []depRef {
	if expr == nil {
		return nil
	}
	var refs []depRef
	seen := make(map[depRef]bool)
	c.walkExprRefsWithRel(expr, 0, &refs, seen)
	return refs
}

// removeDepsOn removes all dependency entries where the given object is the
// referent (Ref), which is being dropped. A generated column that depends on
// it automatically goes first (dropAutoDependentColumns).
func (c *Catalog) removeDepsOn(refType byte, refOID uint32) {
	c.dropAutoDependentColumns(refType, refOID)
	n := 0
	for _, d := range c.deps {
		if d.RefType == refType && d.RefOID == refOID {
			continue
		}
		c.deps[n] = d
		n++
	}
	c.deps = c.deps[:n]
}

// checkExprReferences refuses what recordDependencyOnExpr refuses to record
// of an expression it stores: a regrole constant. Roles are shared by every
// database of the cluster, and an object of one database depends on none of
// them. A NULL regrole names no role and passes. A synced schema's
// expressions are taken as the server took them.
//
// pg: src/backend/catalog/dependency.c — find_expr_references_walker (Const)
func (c *Catalog) checkExprReferences(expr AnalyzedExpr) error {
	if c.installingSnapshot || !holdsRoleConstant(expr, nil) {
		return nil
	}
	return errRoleConstant()
}

// checkCoercedReferences is checkExprReferences for a default PostgreSQL
// coerces to typeOID before it records what the default names, which makes
// a literal for a regrole a regrole constant. A default that does not
// coerce is checked as it is.
//
// pg: src/backend/catalog/heap.c — cookDefault
// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list (coerce_to_specific_type)
func (c *Catalog) checkCoercedReferences(expr AnalyzedExpr, typeOID uint32) error {
	if expr != nil && typeOID != 0 && expr.exprType() != typeOID {
		if coerced, err := c.coerceToTargetType(expr, expr.exprType(), typeOID, 'a'); err == nil {
			expr = coerced
		}
	}
	return c.checkExprReferences(expr)
}

// checkQueryReferences is checkExprReferences for the queries of a view, a
// rule or a routine's body, through every level of them.
func (c *Catalog) checkQueryReferences(queries ...*Query) error {
	if c.installingSnapshot {
		return nil
	}
	for _, q := range queries {
		if holdsRoleConstant(nil, q) {
			return errRoleConstant()
		}
	}
	return nil
}

func errRoleConstant() error {
	return &Error{Code: CodeFeatureNotSupported, Message: "constant of the type regrole cannot be used here"}
}

// holdsRoleConstant reports whether expr or q, or a query under either,
// holds a non-NULL regrole constant.
func holdsRoleConstant(expr AnalyzedExpr, q *Query) bool {
	found := false
	var inQuery func(*Query)
	inExpr := func(e AnalyzedExpr) {
		WalkAnalyzedExpr(e, func(n AnalyzedExpr) bool {
			if found {
				return false
			}
			switch v := n.(type) {
			case *ConstExpr:
				found = v.TypeOID == REGROLEOID && !v.IsNull
			case *SubLinkExpr:
				inQuery(v.SubQuery)
			}
			return !found
		})
	}
	inQuery = func(q *Query) {
		if q != nil && !found {
			walkQueryParts(q, nil, inExpr, inQuery)
		}
	}
	inExpr(expr)
	inQuery(q)
	return found
}

// typeOwningType returns the type bt was made for, which it depends on
// internally: the element of an array type, or the range of a multirange.
// It returns nil for any other type.
//
// pg: src/backend/catalog/pg_type.c — GenerateTypeDependencies (isImplicitArray, multirange)
func (c *Catalog) typeOwningType(bt *BuiltinType) *BuiltinType {
	if bt.Elem != 0 && bt.Category == 'A' {
		if elem := c.typeByOID[bt.Elem]; elem != nil && elem.Array == bt.OID {
			return elem
		}
	}
	for _, rt := range c.rangeTypes {
		if rt.MultirangeOID == bt.OID {
			return c.typeByOID[rt.OID]
		}
	}
	return nil
}

// refuseIdentitySequenceDrop refuses to drop the sequence of an identity
// column, which is part of the column and goes only with it, CASCADE or not.
// Another sequence OWNED BY the column is only auto-dependent on it and drops
// alone.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_INTERNAL)
func (c *Catalog) refuseIdentitySequenceDrop(seq *Sequence) error {
	if !seq.Identity {
		return nil
	}
	rel := c.relationByOID[seq.OwnerRelOID]
	if rel == nil {
		return nil
	}
	i := indexOfAttNum(rel, seq.OwnerAttNum)
	if i < 0 || rel.Columns[i].Identity == 0 {
		return nil
	}
	table := c.qualifiedIfHidden(rel.Schema.OID, rel.Name)
	return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
		"cannot drop sequence %s because column %s of table %s requires it\nHint: You can drop column %s of table %s instead.",
		c.qualifiedIfHidden(seq.Schema.OID, seq.Name), quoteIdentifier(rel.Columns[i].Name), table, quoteIdentifier(rel.Columns[i].Name), table)}
}

// alterTypeRebuildRefusal refuses the subcommands of kind (ALTER COLUMN TYPE
// or SET EXPRESSION) in pending when an object depends on an index or
// constraint they build again on rel and is not built again itself: a
// foreign key on a unique index whose INCLUDE column changes type, say.
// PostgreSQL drops what it rebuilds together, RESTRICT, after the
// subcommands of the pass have run. The tables the subcommands reach below
// rel are not judged.
//
// pg: src/backend/commands/tablecmds.c — RememberAllDependentForRebuilding, ATPostAlterTypeCleanup
func (c *Catalog) alterTypeRebuildRefusal(rel *Relation, pending []pendingATCmd, kind nodes.AlterTableType) error {
	cons := map[uint32]bool{}
	indexes := map[uint32]bool{}
	var objects []string
	for _, p := range pending {
		if nodes.AlterTableType(p.cmd.Subtype) != kind {
			continue
		}
		ci, ok := rel.colByName[p.cmd.Name]
		if !ok {
			continue
		}
		for _, d := range c.relationDependents(rel.OID, rel.Columns[ci].AttNum) {
			switch d.ObjType {
			case 'i':
				idx := c.indexes[d.ObjOID]
				if idx == nil {
					continue
				}
				// A constraint's index is rebuilt as the constraint.
				if con := c.constraints[idx.ConstraintOID]; con != nil {
					if !cons[con.OID] {
						cons[con.OID] = true
						objects = append(objects, c.constraintObjectDescription(con))
					}
				} else if !indexes[idx.OID] {
					indexes[idx.OID] = true
					objects = append(objects, "index "+c.qualifiedIfHidden(idx.Schema.OID, idx.Name))
				}
			case 'c':
				if con := c.constraints[d.ObjOID]; con != nil && con.Type != ConstraintNotNull && !cons[con.OID] {
					cons[con.OID] = true
					objects = append(objects, c.constraintObjectDescription(con))
				}
			}
		}
	}
	if len(objects) == 0 {
		return nil
	}
	dropped := maps.Clone(indexes)
	for conOID := range cons {
		if con := c.constraints[conOID]; con != nil && con.IndexOID != 0 {
			dropped[con.IndexOID] = true
		}
	}
	// A partition's copy of a constraint goes with the constraint.
	kept := func(dep DepEntry) bool {
		switch dep.ObjType {
		case 'c':
			for con, seen := c.constraints[dep.ObjOID], 0; con != nil && seen < 1000; con, seen = c.constraints[con.ConParentID], seen+1 {
				if cons[con.OID] {
					return false
				}
			}
		case 'i':
			for idx, seen := c.indexes[dep.ObjOID], 0; idx != nil && seen < 1000; idx, seen = c.indexes[idx.ParentIndexOID], seen+1 {
				if dropped[idx.OID] {
					return false
				}
			}
		}
		return true
	}
	depended := false
	for idxOID := range dropped {
		for _, refType := range []byte{'r', 'i'} {
			depended = depended || slices.ContainsFunc(c.findNormalDependents(refType, idxOID), kept)
		}
	}
	for conOID := range cons {
		depended = depended || slices.ContainsFunc(c.findNormalDependents('c', conOID), kept)
	}
	if !depended {
		return nil
	}
	if len(objects) > 1 {
		return &Error{Code: CodeDependentObjects, Message: "cannot drop desired object(s) because other objects depend on them"}
	}
	return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s because other objects depend on it", objects[0])}
}

// constraintObjectDescription names a constraint of a table as an object
// description does.
//
// pg: src/backend/catalog/objectaddress.c — getObjectDescription (OCLASS_CONSTRAINT)
func (c *Catalog) constraintObjectDescription(con *Constraint) string {
	if rel := c.relationByOID[con.RelOID]; rel != nil {
		return fmt.Sprintf("constraint %s on table %s", quoteIdentifier(con.Name), c.qualifiedIfHidden(rel.Schema.OID, rel.Name))
	}
	return "constraint " + quoteIdentifier(con.Name)
}

// partitionForeignKeys returns the foreign keys a partition holds a row of
// because they reference one of its partitioned ancestors, each as its
// topmost constraint, in OID order. PostgreSQL gives every partition of a
// referenced partitioned table a pg_constraint row of each such key, which
// depends normally on the partition and internally on the key: the
// partition cannot be dropped without the key, and CASCADE takes the key
// whole. Where a release gives a later partition no row of a key of its
// own tree, such a key is left out, as the catalog does not know which
// partitions came before it.
//
// pg: src/backend/commands/tablecmds.c — addFkRecurseReferenced, CloneFkReferenced
func (c *Catalog) partitionForeignKeys(rel *Relation) []*Constraint {
	ancestors := map[uint32]bool{}
	for r := rel; r != nil && r.PartitionOf != 0 && !ancestors[r.PartitionOf]; r = c.relationByOID[r.PartitionOf] {
		ancestors[r.PartitionOf] = true
	}
	if len(ancestors) == 0 {
		return nil
	}
	tops := map[uint32]*Constraint{}
	for _, con := range c.constraints {
		if con == nil || con.Type != ConstraintFK || !ancestors[con.FRelOID] {
			continue
		}
		top := con
		for seen := 0; top.ConParentID != 0 && c.constraints[top.ConParentID] != nil && seen < 1000; seen++ {
			top = c.constraints[top.ConParentID]
		}
		if !c.release.selfReferencingKeysCloned && (ancestors[top.RelOID] || top.RelOID == rel.OID) {
			continue
		}
		tops[top.OID] = top
	}
	return slices.SortedFunc(maps.Values(tops), func(a, b *Constraint) int { return cmp.Compare(a.OID, b.OID) })
}

// autoDependentColumns returns, in the order their entries were recorded,
// the generated columns that depend automatically on the object refType
// refOID through what their expressions use, before 15 (recordGenerationDeps),
// leaving out those of a relation being dropped whole. A column's entries
// on its own table, which DROP COLUMN follows, are not these.
//
// pg: src/backend/catalog/heap.c:2756 (REL_14_25) — StoreAttrDefault
func (c *Catalog) autoDependentColumns(refType byte, refOID uint32) []dependentObject {
	if c.release.generationExpressionsInternal {
		return nil
	}
	var out []dependentObject
	seen := map[dependentObject]bool{}
	for _, d := range c.deps {
		if d.DepType != DepAuto || d.ObjType != 'r' || d.ObjSubID <= 0 || d.RefType != refType || d.RefOID != refOID ||
			d.RefType == 'r' && d.RefOID == d.ObjOID {
			continue
		}
		rel := c.relationByOID[d.ObjOID]
		if rel == nil || c.droppingObjects[depKey{objType: 'r', objOID: rel.OID}] ||
			!slices.ContainsFunc(rel.Columns, func(col *Column) bool { return int32(col.AttNum) == d.ObjSubID && col.Generated != 0 }) {
			continue
		}
		col := dependentObject{ObjType: 'r', ObjOID: rel.OID, ObjSubID: d.ObjSubID}
		if !seen[col] {
			seen[col] = true
			out = append(out, col)
		}
	}
	return out
}

// takenAlong reports whether dep, an entry on the object refType refOID, is
// one of a generated column that a drop of the object takes along anyway,
// through what its expression uses (autoDependentColumns): PostgreSQL
// refuses a drop only for an object every path to which is a normal
// dependency, such as the column's type or collation when the expression
// names them too.
//
// pg: src/backend/catalog/dependency.c — reportDependentObjects (DEPFLAG_AUTO)
func (c *Catalog) takenAlong(dep DepEntry, refType byte, refOIDs ...uint32) bool {
	if dep.ObjType != 'r' || dep.ObjSubID <= 0 {
		return false
	}
	for _, oid := range refOIDs {
		for _, col := range c.autoDependentColumns(refType, oid) {
			if col.ObjOID == dep.ObjOID && col.ObjSubID == dep.ObjSubID {
				return true
			}
		}
	}
	return false
}

// autoDependentColumnsNeedCascade reports whether dropping the object
// refType refOID needs CASCADE for what depends normally on a generated
// column the drop takes along (autoDependentColumns), or on an index or
// constraint that goes with the column: a view, a policy, a trigger or a
// routine body reading the column, a foreign key referencing it, or
// anything naming its index. inDrop, when not nil, names the objects the
// statement drops too.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects, reportDependentObjects
func (c *Catalog) autoDependentColumnsNeedCascade(refType byte, refOID uint32, inDrop func(objType byte, oid uint32) bool) bool {
	outside := func(dep DepEntry) bool { return inDrop == nil || !inDrop(dep.ObjType, dep.ObjOID) }
	for _, col := range c.autoDependentColumns(refType, refOID) {
		if inDrop != nil && inDrop('r', col.ObjOID) {
			continue
		}
		for _, dep := range c.relationDependents(col.ObjOID, int16(col.ObjSubID)) {
			if dep.Normal {
				if outside(DepEntry{ObjType: dep.ObjType, ObjOID: dep.ObjOID}) {
					return true
				}
				continue
			}
			var refs []depKey
			switch dep.ObjType {
			case 'i':
				refs = []depKey{{'i', dep.ObjOID}, {'r', dep.ObjOID}}
			case 'c':
				refs = []depKey{{'c', dep.ObjOID}}
				if con := c.constraints[dep.ObjOID]; con != nil && con.IndexOID != 0 {
					refs = append(refs, depKey{'i', con.IndexOID}, depKey{'r', con.IndexOID})
				}
			}
			for _, r := range refs {
				if slices.ContainsFunc(c.findNormalDependents(r.objType, r.objOID), outside) {
					return true
				}
			}
		}
	}
	return false
}

// dropAutoDependentColumns drops the generated columns that depend
// automatically on the object refType refOID, which is being dropped
// (autoDependentColumns), each with the copies its children inherit and
// with what goes with it: its indexes and constraints, and under CASCADE
// what depends on it normally, which a drop without checks
// autoDependentColumnsNeedCascade for first.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_AUTO), doDeletion (RemoveAttributeById)
func (c *Catalog) dropAutoDependentColumns(refType byte, refOID uint32) {
	var cols []columnRef
	for _, d := range c.autoDependentColumns(refType, refOID) {
		rel := c.relationByOID[d.ObjOID]
		for _, col := range rel.Columns {
			if int32(col.AttNum) == d.ObjSubID {
				cols = append(cols, columnRef{relOID: rel.OID, name: col.Name})
			}
		}
	}
	c.cascadeDropColumns(cols)
}

// typeColumnsTakenAlong reports whether every column of the relation relOID
// holding a value of bt's family is a generated column that a drop of the
// type takes along anyway (takenAlong), its expression naming the type, as
// the coercion of one to its column's type does.
func (c *Catalog) typeColumnsTakenAlong(relOID uint32, bt *BuiltinType) bool {
	rel := c.relationByOID[relOID]
	if rel == nil || !hasDroppableColumns(rel) {
		return false
	}
	family := c.typeFamilyOIDs(bt)
	held := false
	for _, col := range rel.Columns {
		if !slices.Contains(family, col.TypeOID) {
			continue
		}
		if !c.takenAlong(DepEntry{ObjType: 'r', ObjOID: rel.OID, ObjSubID: int32(col.AttNum)}, 't', family...) {
			return false
		}
		held = true
	}
	return held
}

// typeAutoDependentsNeedCascade reports whether dropping bt needs CASCADE
// for what depends normally on a generated column the drop takes along, as
// autoDependentColumnsNeedCascade does for each type of its family.
func (c *Catalog) typeAutoDependentsNeedCascade(bt *BuiltinType, inDrop func(objType byte, oid uint32) bool) bool {
	for _, oid := range c.typeFamilyOIDs(bt) {
		if c.autoDependentColumnsNeedCascade('t', oid, inDrop) {
			return true
		}
	}
	return false
}

// relationAutoDependentsNeedCascade reports whether dropping rel needs
// CASCADE for what depends normally on a generated column the drop takes
// along, one whose expression names rel's row type, as
// typeAutoDependentsNeedCascade does.
func (c *Catalog) relationAutoDependentsNeedCascade(rel *Relation, inDrop func(objType byte, oid uint32) bool) bool {
	bt := c.typeByOID[rel.RowTypeOID]
	return rel.RowTypeOID != 0 && bt != nil && c.typeAutoDependentsNeedCascade(bt, inDrop)
}
