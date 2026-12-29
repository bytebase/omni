package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// partitionKeyConstraintType names the kind of a unique index, key or
// exclusion constraint in DefineIndex's partition key refusals.
func partitionKeyConstraintType(primary, exclusion bool) string {
	switch {
	case primary:
		return "PRIMARY KEY"
	case exclusion:
		return "EXCLUDE"
	default:
		return "UNIQUE"
	}
}

// temporalKeyOps is the operator each key column of a temporal key is
// compared with: equality, and && for the WITHOUT OVERLAPS column.
func temporalKeyOps(keys int) []string {
	ops := make([]string, keys)
	for i := range ops {
		ops[i] = "="
	}
	if keys > 0 {
		ops[keys-1] = "&&"
	}
	return ops
}

// partitionKeyOps is the operator each key column of the constraint con is
// compared with, for an exclusion constraint or a temporal key, and nil for
// a primary key or unique constraint, which compare with equality.
func partitionKeyOps(con *Constraint) []string {
	switch {
	case con == nil:
		return nil
	case con.Type == ConstraintExclude:
		return con.ExclOps
	case con.Period:
		return temporalKeyOps(len(con.Columns))
	}
	return nil
}

// partitionIndexKeys is the key of a unique index, primary key or exclusion
// constraint that DefineIndex matches a partition key against.
type partitionIndexKeys struct {
	// attnums are the key columns, INCLUDE columns left out.
	attnums []int16
	// ops is the operator each key column is compared with, for an
	// exclusion constraint or a temporal key, and nil otherwise: a unique
	// index compares with equality.
	ops []string
	// colls is the collation of each key column: 0 for its column's, and
	// unresolvedKeyCollation for one the catalog does not know. Nil when
	// the catalog does not know them, as for an exclusion constraint, whose
	// elements' COLLATE clauses it does not keep.
	colls []uint32
	// noEquality is, for each key column of a unique index, its operator
	// class when the class's family has no equality operator for the
	// class's type, and nil otherwise.
	noEquality []*OpClass
	// am is the index's access method, nil for btree.
	am *AccessMethod
}

// checkPartitionKeyIndex runs checkPartitionIndexKeys on an index whose
// key collations the catalog does not know, and which takes its access
// method's default operator classes.
func (c *Catalog) checkPartitionKeyIndex(rel *Relation, constraintType string, keys []int16, ops []string) error {
	return c.checkPartitionIndexKeys(rel, constraintType, partitionIndexKeys{attnums: keys, ops: ops})
}

// checkPartitionIndexKeys refuses a unique index, primary key or exclusion
// constraint on the partitioned table rel whose key columns leave out a
// column of the partition key, or compare it under another collation or
// with an operator other than equality. A partition key expression takes no
// such index. Before 18, a unique index other than btree's is refused, and
// a key column whose operator class's family has no equality operator does
// not match; from 18 that is refused itself.
//
// The partition key's operator class is not recorded, so a key column is
// taken to match whatever equality operator the index's class has.
//
// pg: src/backend/commands/indexcmds.c:982 (REL_18_7) — DefineIndex
// pg: src/backend/commands/indexcmds.c:1036 (REL_17_12) — DefineIndex
func (c *Catalog) checkPartitionIndexKeys(rel *Relation, constraintType string, ix partitionIndexKeys) error {
	if rel == nil || rel.RelKind != 'p' || rel.PartitionInfo == nil {
		return nil
	}
	for i, keyAttNum := range rel.PartitionInfo.KeyAttNums {
		if !c.release.partitionIndexByCompareType && ix.ops == nil && ix.am != nil && ix.am.OID != btreeAMOID {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"cannot match partition key to an index using access method %q", ix.am.Name)}
		}
		if keyAttNum == 0 {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"unsupported %s constraint with partition key definition\nDetail: %s constraints cannot be used when partition keys include expressions.",
				constraintType, constraintType)}
		}
		colName := ""
		var col *Column
		if ci := indexOfAttNum(rel, keyAttNum); ci >= 0 {
			col = rel.Columns[ci]
			colName = col.Name
		}
		keyColl, keyCollKnown := partitionKeyCollationOf(rel.PartitionInfo, i, col)
		found := false
		for j, attnum := range ix.attnums {
			if attnum != keyAttNum {
				continue
			}
			if keyCollKnown && ix.colls != nil {
				if idxColl, ok := indexKeyCollationOf(ix.colls, j, col); ok && idxColl != keyColl {
					continue
				}
			}
			if ix.ops == nil || j >= len(ix.ops) {
				if j < len(ix.noEquality) && ix.noEquality[j] != nil {
					if !c.release.partitionIndexByCompareType {
						continue
					}
					opc := ix.noEquality[j]
					famName, amName := "", ""
					if fam := c.opFamilies[opc.FamilyOID]; fam != nil {
						famName = fam.Name
					}
					if am := c.accessMethods[opc.AMOID]; am != nil {
						amName = am.Name
					}
					return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf(
						"could not identify an equality operator for type %s\nDetail: There is no suitable operator in operator family %q for access method %q.",
						c.formatType(opc.TypeOID, -1), famName, amName)}
				}
				found = true
				break
			}
			if ix.ops[j] == "=" {
				found = true
				break
			}
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"cannot match partition key to index on column %q using non-equal operator %q", colName, ix.ops[j])}
		}
		if !found {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"unique constraint on partitioned table must include all partitioning columns\nDetail: %s constraint on table %q lacks column %q which is part of the partition key.",
				constraintType, rel.Name, colName)}
		}
	}
	return nil
}

// partitionKeyCollationOf is the collation of the partition key's column
// key i, whose column is col: the one its COLLATE clause names, else its
// column's. It reports false for one the catalog does not know.
//
// pg: src/backend/commands/tablecmds.c — ComputePartitionAttrs (partcollation)
func partitionKeyCollationOf(pi *PartitionInfo, i int, col *Column) (uint32, bool) {
	if i < len(pi.keyCollations) && pi.keyCollations[i] != 0 {
		coll := pi.keyCollations[i]
		return coll, coll != unresolvedKeyCollation
	}
	return columnCollationOf(col)
}

// indexKeyCollationOf is the collation of an index's key column j, whose
// column is col: the one colls gives it, else its column's. It reports
// false for one the catalog does not know.
func indexKeyCollationOf(colls []uint32, j int, col *Column) (uint32, bool) {
	if j < len(colls) && colls[j] != 0 {
		return colls[j], colls[j] != unresolvedKeyCollation
	}
	return columnCollationOf(col)
}

// columnCollationOf is a column's collation, and false when the catalog
// does not know it: a built-in collation other than default, C and POSIX,
// which the column records as its type's.
func columnCollationOf(col *Column) (uint32, bool) {
	if col == nil {
		return 0, false
	}
	if col.UserCollationOID == 0 && col.CollationName != "" && builtinCollationOID(col.CollationName) == 0 {
		return 0, false
	}
	return col.Collation, true
}

// collationListOID is the collation a COLLATE clause names, given the user
// collation it resolved to (0 for none): that collation, a built-in one
// the catalog knows, or unresolvedKeyCollation.
func collationListOID(parts []string, userOID uint32) uint32 {
	if userOID != 0 {
		return userOID
	}
	if oid := builtinCollationOIDOf(parts); oid != 0 {
		return oid
	}
	return unresolvedKeyCollation
}

// clonedKeyCollations returns the COLLATE clauses, and the user collations
// they resolved to, that a partition's copy of an index on rel names for its
// key columns, given the index's: generateClonedIndexStmt leaves out a
// column's collation that is its type's default, so that the partition's
// column's applies, and keeps every other. attnums are the index's columns.
//
// pg: src/backend/parser/parse_utilcmd.c — generateClonedIndexStmt, get_collation
func (c *Catalog) clonedKeyCollations(rel *Relation, attnums []int16, collations [][]string, userOIDs []uint32) ([][]string, []uint32) {
	var outColls [][]string
	var outOIDs []uint32
	kept := false
	for i, parts := range collations {
		var userOID uint32
		if i < len(userOIDs) {
			userOID = userOIDs[i]
		}
		if len(parts) > 0 && i < len(attnums) && attnums[i] > 0 {
			if ci := indexOfAttNum(rel, attnums[i]); ci >= 0 && collationListOID(parts, userOID) == c.typeCollation(rel.Columns[ci].TypeOID) {
				parts, userOID = nil, 0
			}
		}
		outColls = append(outColls, parts)
		outOIDs = append(outOIDs, userOID)
		kept = kept || len(parts) > 0
	}
	if !kept {
		return nil, nil
	}
	return outColls, outOIDs
}

// checkCopyPatternCollations refuses a copy of idx on rel whose key columns
// are its attnums and whose COLLATE clauses are collations and userOIDs,
// when it orders one with btree's pattern operator classes under a
// nondeterministic collation, as index_create refuses the copy: a column
// without a clause takes rel's column's collation, which a clause of its
// type's default that generateClonedIndexStmt left out can make a
// nondeterministic one.
//
// pg: src/backend/catalog/index.c:822 (REL_18_7) — index_create
func (c *Catalog) checkCopyPatternCollations(rel *Relation, idx *Index, attnums []int16, collations [][]string, userOIDs []uint32) error {
	am := c.accessMethodByName[idx.AccessMethod]
	if am == nil || c.installingSnapshot {
		return nil
	}
	nKey := indexKeyCount(idx)
	if nKey > len(attnums) {
		nKey = len(attnums)
	}
	colls := make([]uint32, nKey)
	for j := 0; j < nKey; j++ {
		switch {
		case j < len(collations) && len(collations[j]) > 0:
			if j < len(userOIDs) {
				colls[j] = userOIDs[j]
			}
		case attnums[j] > 0:
			if ci := indexOfAttNum(rel, attnums[j]); ci >= 0 {
				colls[j] = rel.Columns[ci].Collation
			}
		}
	}
	return c.checkPatternOpClassCollations(am, c.indexOpClassRefs(rel, attnums, nKey, idx.OpClasses), colls)
}

// keyCollations is the collation of each of an index's n key columns, for
// partitionIndexKeys, from the COLLATE clauses the index keeps (Collations,
// nil when it names none) and the user collations they resolved to
// (UserCollationOIDs).
func keyCollations(n int, collations [][]string, userOIDs []uint32) []uint32 {
	colls := make([]uint32, n)
	for i, parts := range collations {
		if i >= n || len(parts) == 0 {
			continue
		}
		var userOID uint32
		if i < len(userOIDs) {
			userOID = userOIDs[i]
		}
		colls[i] = collationListOID(parts, userOID)
	}
	return colls
}

// opClassWithoutEquality is the user-defined operator class ref resolves to
// under am when its family, which the catalog holds, has no equality
// operator for the class's type, and nil otherwise. Only an access method
// built on btree's handler, the one that takes unique indexes, is asked.
//
// pg: src/backend/commands/indexcmds.c:1060 (REL_18_7) — DefineIndex (get_opfamily_member_for_cmptype)
func (c *Catalog) opClassWithoutEquality(ref opClassRef, am *AccessMethod) *OpClass {
	if am == nil || c.snapshot || c.installingSnapshot {
		return nil
	}
	if r, known := c.indexAMRoutine(am); !known || !r.canUnique {
		return nil
	}
	opc := c.opClasses[c.resolveOpClassOID(ref, am.OID)]
	if opc == nil || opc.OID < FirstNormalObjectId {
		return nil
	}
	fam := c.opFamilies[opc.FamilyOID]
	if fam == nil {
		return nil
	}
	for _, m := range fam.Members {
		if !m.IsFunction && m.Number == btreeEqualStrategy && m.Left == opc.TypeOID && m.Right == opc.TypeOID {
			return nil
		}
	}
	return opc
}

// checkPartitionCopies checks the copy of rel's new index idx that
// DefineIndex makes on each partition of rel, and on down the tree, after it
// makes idx: a partition holding an index that matches idx takes that one
// instead and gets no copy. A copy is CREATE INDEX's statement before 17
// (copiesStatement), and from 17 generateClonedIndexStmt's, whose
// collations clonedKeyCollations gives. A unique index's copy on a
// partitioned partition has to hold its partition key (ix is idx's keys on
// rel, nil for an index that is not unique), and every copy is refused a
// pattern operator class under a nondeterministic collation.
//
// pg: src/backend/commands/indexcmds.c:1380 (REL_18_7) — DefineIndex
// pg: src/backend/commands/indexcmds.c:1444 (REL_16_16) — DefineIndex
func (c *Catalog) checkPartitionCopies(rel *Relation, idx *Index, constraintType string, ix *partitionIndexKeys, copiesStatement bool) error {
	for _, oid := range c.findPartitionChildRelations(rel.OID) {
		child := c.relationByOID[oid]
		if child == nil || child.RelKind == 'f' || c.matchingPartitionIndex(rel, idx, child, false) != nil {
			continue
		}
		mapped := c.mapColumnAttnums(rel, child, idx.Columns)
		if mapped == nil {
			continue
		}
		copied := *idx
		copied.RelOID = child.OID
		copied.Columns = mapped
		if !copiesStatement {
			copied.Collations, copied.UserCollationOIDs = c.clonedKeyCollations(rel, idx.Columns, idx.Collations, idx.UserCollationOIDs)
		}
		var childIx *partitionIndexKeys
		if ix != nil {
			keys := *ix
			keys.attnums = indexKeyAttnums(&copied, mapped)
			keys.colls = keyCollations(len(keys.attnums), copied.Collations, copied.UserCollationOIDs)
			childIx = &keys
			if child.RelKind == 'p' {
				if err := c.checkPartitionIndexKeys(child, constraintType, keys); err != nil {
					return err
				}
			}
		}
		if err := c.checkCopyPatternCollations(child, &copied, mapped, copied.Collations, copied.UserCollationOIDs); err != nil {
			return err
		}
		if child.RelKind == 'p' {
			if err := c.checkPartitionCopies(child, &copied, constraintType, childIx, copiesStatement); err != nil {
				return err
			}
		}
	}
	return nil
}

// indexKeyCount is the number of an index's key columns.
func indexKeyCount(idx *Index) int {
	if idx.NKeyColumns <= 0 || idx.NKeyColumns > len(idx.Columns) {
		return len(idx.Columns)
	}
	return idx.NKeyColumns
}

// indexKeyCollation identifies the collation of an index's key column i:
// the one it names, or else its column's; a user collation by its OID, a
// built-in one by its name ("" for the default).
func indexKeyCollation(rel *Relation, idx *Index, i int) string {
	if i < len(idx.Collations) && len(idx.Collations[i]) > 0 {
		if i < len(idx.UserCollationOIDs) && idx.UserCollationOIDs[i] != 0 {
			return strconv.FormatUint(uint64(idx.UserCollationOIDs[i]), 10)
		}
		if name := idx.Collations[i][len(idx.Collations[i])-1]; name != "default" {
			return name
		}
		return ""
	}
	if attnum := idx.Columns[i]; attnum > 0 {
		if ci := indexOfAttNum(rel, attnum); ci >= 0 {
			if col := rel.Columns[ci]; col.UserCollationOID != 0 {
				return strconv.FormatUint(uint64(col.UserCollationOID), 10)
			} else if col.CollationName != "default" {
				return col.CollationName
			}
		}
	}
	return ""
}

// partitionIndexesMatch reports whether the index cidx of the partition child
// is the same as the index pidx of its partitioned table parent, columns
// matched by name: the same uniqueness, access method, columns, collations,
// operator families, expressions, predicate and exclusion operators.
//
// pg: src/backend/catalog/index.c — CompareIndexInfo
func (c *Catalog) partitionIndexesMatch(child *Relation, cidx *Index, parent *Relation, pidx *Index) bool {
	if cidx.IsUnique != pidx.IsUnique || cidx.NullsNotDistinct != pidx.NullsNotDistinct {
		return false
	}
	method := cmp.Or(pidx.AccessMethod, "btree")
	if cmp.Or(cidx.AccessMethod, "btree") != method {
		return false
	}
	nKey := indexKeyCount(pidx)
	if len(cidx.Columns) != len(pidx.Columns) || indexKeyCount(cidx) != nKey {
		return false
	}
	mapped := c.mapColumnAttnums(parent, child, pidx.Columns)
	if mapped == nil {
		return false
	}
	am := c.accessMethodByName[method]
	childRefs := c.indexOpClassRefs(child, cidx.Columns, nKey, cidx.OpClasses)
	parentRefs := c.indexOpClassRefs(parent, pidx.Columns, nKey, pidx.OpClasses)
	for i := range pidx.Columns {
		if cidx.Columns[i] != mapped[i] {
			return false
		}
		if i >= nKey {
			continue
		}
		if indexKeyCollation(child, cidx, i) != indexKeyCollation(parent, pidx, i) {
			return false
		}
		if !c.sameOpFamily(childRefs[i], parentRefs[i], am) {
			return false
		}
	}
	if !c.indexExpressionsMatch(child, cidx, parent, pidx) {
		return false
	}
	return slices.Equal(c.indexExclusionOps(cidx), c.indexExclusionOps(pidx))
}

// indexRoutines lists the user functions and operators an index's
// expressions and predicate call, as it depends on them.
func (c *Catalog) indexRoutines(idx *Index) []string {
	var out []string
	if c.indexes[idx.OID] != idx {
		// An index DefineIndex has yet to make, or its copy, has recorded
		// nothing: read its expressions and predicate as index_create
		// records them.
		var refs []depRef
		seen := make(map[depRef]bool)
		for _, e := range append(slices.Clone(idx.AnalyzedExprs), idx.AnalyzedWhere) {
			if e != nil {
				c.walkExprRefsWithRel(e, idx.RelOID, &refs, seen)
			}
		}
		for _, r := range refs {
			if r.refType == 'f' || r.refType == 'O' {
				out = append(out, fmt.Sprintf("%c%d", r.refType, r.refOID))
			}
		}
	} else {
		for _, d := range c.deps {
			if d.ObjType == 'i' && d.ObjOID == idx.OID && (d.RefType == 'f' || d.RefType == 'O') {
				out = append(out, fmt.Sprintf("%c%d", d.RefType, d.RefOID))
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// indexExclusionOps names the operator each key column of an index that
// enforces exclusion compares with, schema-qualified where the constraint
// names a schema, or nil for any other index.
func (c *Catalog) indexExclusionOps(idx *Index) []string {
	if !c.isExclusionIndex(idx) {
		return nil
	}
	con := c.constraints[idx.ConstraintOID]
	if con.Type != ConstraintExclude {
		return temporalKeyOps(len(con.Columns))
	}
	ops := make([]string, len(con.ExclOps))
	for i, op := range con.ExclOps {
		if i < len(con.ExclOpSchemas) && con.ExclOpSchemas[i] != "" {
			op = con.ExclOpSchemas[i] + "." + op
		}
		ops[i] = op
	}
	return ops
}

// sameOpFamily reports whether two index columns' operator classes are of
// one family, comparing the names when either does not resolve.
func (c *Catalog) sameOpFamily(a, b opClassRef, am *AccessMethod) bool {
	if am != nil {
		ao, bo := c.opClasses[c.resolveOpClassOID(a, am.OID)], c.opClasses[c.resolveOpClassOID(b, am.OID)]
		if ao != nil && bo != nil {
			return ao.FamilyOID == bo.FamilyOID
		}
	}
	return a.schema == b.schema && a.name == b.name
}

// setParentConstraint makes con a partition's copy of parent: inherited
// from it, and from nowhere else.
//
// pg: src/backend/catalog/pg_constraint.c — ConstraintSetParentConstraint
func setParentConstraint(con, parent *Constraint) {
	con.ConParentID = parent.OID
	con.ConIsLocal = false
	con.ConInhCount = 1
}

// attachPartitionIndex makes the partition's index cidx a partition of its
// parent's index pidx, and the constraint it backs, when both back one, a
// partition of pidx's.
//
// pg: src/backend/commands/indexcmds.c — IndexSetParentIndex
func (c *Catalog) attachPartitionIndex(cidx, pidx *Index) {
	cidx.ParentIndexOID = pidx.OID
	c.recordDependency('i', cidx.OID, 0, 'i', pidx.OID, 0, DepInternal)
	if pcon, ccon := c.constraints[pidx.ConstraintOID], c.constraints[cidx.ConstraintOID]; pcon != nil && ccon != nil {
		setParentConstraint(ccon, pcon)
	}
}

// ensurePartitionIndex gives the partition child an index for its
// partitioned table parent's index pidx. The first of child's indexes that
// is not attached already and matches pidx is attached to it; when pidx
// backs a constraint the match must back one too, and for ATTACH PARTITION
// (sameConstraintType) one of the same type. Otherwise child gets a copy of
// pidx, which goes on down to child's own partitions.
//
// pg: src/backend/commands/indexcmds.c:1380 (REL_18_7) — DefineIndex
// pg: src/backend/commands/tablecmds.c:21323 (REL_18_7) — AttachPartitionEnsureIndexes
func (c *Catalog) ensurePartitionIndex(parent *Relation, pidx *Index, child *Relation, sameConstraintType, copiesStatement bool) error {
	if child.RelKind == 'f' {
		return refuseForeignPartitionIndex(parent, pidx, child, sameConstraintType)
	}
	if err := refuseWholeRowIndex(pidx); err != nil {
		return err
	}
	if cidx := c.matchingPartitionIndex(parent, pidx, child, sameConstraintType); cidx != nil {
		c.attachPartitionIndex(cidx, pidx)
		if pidx.IsPrimary {
			c.forcePartitionTreeKeyNotNull(parent, child, indexKeyAttnums(cidx, cidx.Columns))
		}
		return nil
	}
	partIdx, err := c.cloneIndexToPartition(child.Schema, parent, child, pidx, copiesStatement)
	if err != nil || partIdx == nil || child.RelKind != 'p' {
		return err
	}
	for _, oid := range c.findPartitionChildRelations(child.OID) {
		if grandchild := c.relationByOID[oid]; grandchild != nil {
			if err := c.ensurePartitionIndex(child, partIdx, grandchild, false, copiesStatement); err != nil {
				return err
			}
		}
	}
	return nil
}

// refuseForeignPartitionIndex refuses parent's index pidx for the foreign
// table child, which takes no index: a unique one is refused, by ATTACH
// PARTITION (attach) or by an index made on parent, and another is left
// out.
//
// pg: src/backend/commands/tablecmds.c — AttachPartitionEnsureIndexes
// pg: src/backend/commands/indexcmds.c — DefineIndex
func refuseForeignPartitionIndex(parent *Relation, pidx *Index, child *Relation, attach bool) error {
	switch {
	case !pidx.IsUnique && !pidx.IsPrimary:
		return nil
	case attach:
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"cannot attach foreign table %q as partition of partitioned table %q\nDetail: Partitioned table %q contains unique indexes.", child.Name, parent.Name, parent.Name)}
	default:
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"cannot create unique index on partitioned table %q\nDetail: Table %q contains partitions that are foreign tables.", parent.Name, parent.Name)}
	}
}

// refuseForeignPartitionOf refuses a foreign table rel created as a
// partition of parent, which takes no index, when parent has a unique index.
//
// pg: src/backend/commands/tablecmds.c:1301 (REL_18_7) — DefineRelation
func (c *Catalog) refuseForeignPartitionOf(parent, rel *Relation) error {
	if rel.RelKind != 'f' {
		return nil
	}
	for _, pidx := range c.indexesByRel[parent.OID] {
		if pidx.IsUnique || pidx.IsPrimary {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
				"cannot create foreign partition of partitioned table %q\nDetail: Table %q contains indexes that are unique.", parent.Name, parent.Name)}
		}
	}
	return nil
}

// matchingPartitionIndex returns child's index that parent's index pidx
// takes as its partition: one attached to no index that matches pidx, and
// backs a constraint when pidx does, for ATTACH PARTITION (sameConstraintType)
// one of the same type. It returns nil when child has none.
//
// pg: src/backend/commands/tablecmds.c — AttachPartitionEnsureIndexes
// pg: src/backend/commands/indexcmds.c — DefineIndex
func (c *Catalog) matchingPartitionIndex(parent *Relation, pidx *Index, child *Relation, sameConstraintType bool) *Index {
	pcon := c.constraints[pidx.ConstraintOID]
	for _, cidx := range c.indexesByRel[child.OID] {
		if cidx.ParentIndexOID != 0 || !c.partitionIndexesMatch(child, cidx, parent, pidx) {
			continue
		}
		if pcon != nil {
			ccon := c.constraints[cidx.ConstraintOID]
			if ccon == nil || sameConstraintType && ccon.Type != pcon.Type {
				continue
			}
		}
		return cidx
	}
	return nil
}

// checkAttachClones refuses, before ATTACH PARTITION changes anything, what
// copying parent's indexes, row triggers and foreign keys onto part would
// refuse, in the order PostgreSQL copies them: a whole-row index, a unique
// index on a foreign table or one a partitioned part would pass down to its
// foreign partitions; a constraint trigger on a foreign table, or a row
// trigger whose name part or one of its partitions has; a foreign key that
// references part, or one on a foreign table.
//
// pg: src/backend/commands/tablecmds.c:21204 (REL_18_7) — ATExecAttachPartition (AttachPartitionEnsureIndexes, CloneRowTriggersToPartition, CloneForeignKeyConstraints)
func (c *Catalog) checkAttachClones(parent, part *Relation) error {
	for _, pidx := range c.indexesByRel[parent.OID] {
		if part.RelKind == 'f' {
			if err := refuseForeignPartitionIndex(parent, pidx, part, true); err != nil {
				return err
			}
			continue
		}
		if err := refuseWholeRowIndex(pidx); err != nil {
			return err
		}
		// A copy of pidx, which generateClonedIndexStmt makes, may order
		// with a pattern class under part's nondeterministic collation.
		// pg: src/backend/commands/tablecmds.c — AttachPartitionEnsureIndexes
		if c.matchingPartitionIndex(parent, pidx, part, true) == nil {
			if attnums := c.mapColumnAttnums(parent, part, pidx.Columns); attnums != nil {
				colls, userOIDs := c.clonedKeyCollations(parent, pidx.Columns, pidx.Collations, pidx.UserCollationOIDs)
				if err := c.checkCopyPatternCollations(part, pidx, attnums, colls, userOIDs); err != nil {
					return err
				}
			}
		}
		if part.RelKind != 'p' || !pidx.IsUnique && !pidx.IsPrimary || c.matchingPartitionIndex(parent, pidx, part, true) != nil {
			continue
		}
		if owner := c.foreignPartitionOwner(part); owner != nil {
			return refuseForeignPartitionIndex(owner, pidx, nil, false)
		}
	}
	for _, trig := range c.triggersByRel[parent.OID] {
		if trig.ForEachRow && trig.IsConstraint {
			if err := c.refuseForeignConstraintTrigger(part); err != nil {
				return err
			}
			break
		}
	}
	// The partition takes a clone of each row trigger, constraint triggers
	// too, which a trigger of the name it has refuses.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (duplicate name)
	for _, trig := range c.triggersByRel[parent.OID] {
		if !trig.ForEachRow {
			continue
		}
		for _, existing := range c.triggersByRel[part.OID] {
			if existing.Name == trig.Name {
				return errDuplicateObject("trigger", trig.Name)
			}
		}
		if part.RelKind == 'p' {
			if err := c.checkPartitionTriggerName(part, trig.Name, false); err != nil {
				return err
			}
		}
	}
	if err := c.checkAttachReferencedPartition(parent, part); err != nil {
		return err
	}
	hasFK := func(rel *Relation) bool {
		return slices.ContainsFunc(c.consByRel[rel.OID], func(con *Constraint) bool { return con.Type == ConstraintFK })
	}
	if hasFK(parent) {
		// A partitioned part with a foreign key of its own may take the
		// parent's as that one, which passes nothing down.
		if part.RelKind == 'f' || part.RelKind == 'p' && !hasFK(part) && c.foreignPartitionOwner(part) != nil {
			return &Error{Code: CodeWrongObjectType, Message: "foreign key constraints are not supported on foreign tables"}
		}
	}
	return nil
}

// foreignPartitionOwner returns the partitioned table in rel's partition
// tree, rel among them, that has a foreign table as a partition, or nil.
func (c *Catalog) foreignPartitionOwner(rel *Relation) *Relation {
	for _, oid := range c.findPartitionChildRelations(rel.OID) {
		child := c.relationByOID[oid]
		switch {
		case child == nil:
		case child.RelKind == 'f':
			return rel
		case child.RelKind == 'p':
			if owner := c.foreignPartitionOwner(child); owner != nil {
				return owner
			}
		}
	}
	return nil
}

// forcePartitionTreeKeyNotNull marks a partition's primary key columns NOT
// NULL, and its partitions' in turn: a primary key's columns are NOT NULL
// throughout the partition tree, also below an index it attached.
//
// pg: src/backend/commands/tablecmds.c:10135 (REL_18_7) — ATPrepAddPrimaryKey
func (c *Catalog) forcePartitionTreeKeyNotNull(parent, partition *Relation, keys []int16) {
	c.forcePartitionKeyNotNull(partition.Schema, parent, partition, keys)
	for _, oid := range c.findPartitionChildRelations(partition.OID) {
		if child := c.relationByOID[oid]; child != nil {
			if mapped := c.mapColumnAttnums(partition, child, keys); mapped != nil {
				c.forcePartitionTreeKeyNotNull(partition, child, mapped)
			}
		}
	}
}

// forcePartitionKeyNotNull marks a partition's primary key columns NOT
// NULL, each with the not-null constraint its parent's column has, under the
// parent's name when the partition does not use it.
func (c *Catalog) forcePartitionKeyNotNull(schema *Schema, parent, partition *Relation, keys []int16) {
	for _, attnum := range keys {
		if attnum <= 0 || int(attnum) > len(partition.Columns) {
			continue
		}
		col := partition.Columns[attnum-1]
		col.NotNull = true
		if c.deferImplicitNotNull {
			// DefineRelation adds the new partition's not-null constraints
			// once its own constraints have their names.
			continue
		}
		conName := ""
		if pi, ok := parent.colByName[col.Name]; ok {
			if parentName := c.notNullConstraintName(parent, parent.Columns[pi].AttNum); parentName != "" && c.checkConstraintNameFree(partition.OID, parentName) == nil {
				conName = parentName
			}
		}
		_ = c.ensureNotNullConstraintWithInh(schema, partition, col, conName, false, 1)
	}
}

// cloneForeignKeysToPartition gives the partition part each foreign key of
// its partitioned table parent.
//
// pg: src/backend/commands/tablecmds.c:12088 (REL_18_7) — CloneFkReferencing
func (c *Catalog) cloneForeignKeysToPartition(parent, part *Relation) error {
	for _, con := range slices.Clone(c.consByRel[parent.OID]) {
		if con.Type != ConstraintFK {
			continue
		}
		if err := c.cloneForeignKeyToPartition(parent, con, part); err != nil {
			return err
		}
	}
	return nil
}

// cloneForeignKeyToPartition gives the partition part its partitioned table
// parent's foreign key pcon. A foreign key of part's that is the same, and is
// no other's copy, becomes pcon's copy; otherwise part gets a new one, under
// pcon's name unless part has a constraint of that name, which goes on down
// to part's own partitions.
//
// pg: src/backend/commands/tablecmds.c:12088 (REL_18_7) — CloneFkReferencing
// pg: src/backend/commands/tablecmds.c:11679 (REL_18_7) — addFkRecurseReferencing
// pg: src/backend/commands/tablecmds.c:11363 (REL_18_7) — addFkConstraint
func (c *Catalog) cloneForeignKeyToPartition(parent *Relation, pcon *Constraint, part *Relation) error {
	// pg: src/backend/commands/tablecmds.c — CloneFkReferencing, addFkRecurseReferencing
	if part.RelKind == 'f' {
		return &Error{Code: CodeWrongObjectType, Message: "foreign key constraints are not supported on foreign tables"}
	}
	cols := c.mapColumnAttnums(parent, part, pcon.Columns)
	if cols == nil {
		return nil
	}
	for _, con := range slices.Clone(c.consByRel[part.OID]) {
		attached, err := c.tryAttachPartitionForeignKey(part, con, pcon, cols)
		if attached || err != nil {
			return err
		}
	}

	name := pcon.Name
	if slices.ContainsFunc(c.consByRel[part.OID], func(con *Constraint) bool { return con.Name == name }) {
		name = c.choosePartitionForeignKeyName(part, pcon, cols)
	}
	partCon := &Constraint{
		OID:         c.oidGen.Next(),
		Name:        name,
		Type:        ConstraintFK,
		RelOID:      part.OID,
		Namespace:   part.Schema.OID,
		Columns:     cols,
		FRelOID:     pcon.FRelOID,
		FColumns:    slices.Clone(pcon.FColumns),
		FKUpdAction: pcon.FKUpdAction,
		FKDelAction: pcon.FKDelAction,
		FKMatchType: pcon.FKMatchType,
		Deferrable:  pcon.Deferrable,
		Deferred:    pcon.Deferred,
		// CloneFkReferencing copies conenforced and convalidated.
		Validated:   pcon.Validated,
		NotEnforced: pcon.NotEnforced,
		Period:      pcon.Period,
		PFEqOp:      slices.Clone(pcon.PFEqOp),
		PPEqOp:      slices.Clone(pcon.PPEqOp),
		FFEqOp:      slices.Clone(pcon.FFEqOp),
		// The ON DELETE SET column list is the parent's numbers, which
		// addFkRecurseReferencing passes on unmapped.
		// pg: src/backend/commands/tablecmds.c:11624 (REL_18_7) — addFkRecurseReferencing (fkdelsetcols)
		FKDelSetCols: slices.Clone(pcon.FKDelSetCols),
	}
	setParentConstraint(partCon, pcon)

	c.registerConstraint(part.OID, partCon)
	c.recordDependency('c', partCon.OID, 0, 'r', part.OID, 0, DepAuto)
	c.recordColumnDependencies('c', partCon.OID, part.OID, cols, DepAuto)
	if pcon.FRelOID != 0 {
		c.recordDependency('c', partCon.OID, 0, 'r', pcon.FRelOID, 0, DepNormal)
		c.recordColumnDependencies('c', partCon.OID, pcon.FRelOID, pcon.FColumns, DepNormal)
		if refIdxOID := c.fkReferencedIndexOID(pcon.FRelOID, pcon.FColumns, pcon.Period); refIdxOID != 0 {
			c.recordDependency('c', partCon.OID, 0, 'r', refIdxOID, 0, DepNormal)
		}
	}
	seenFKOp := map[uint32]bool{}
	for _, opGroup := range [][]uint32{pcon.PFEqOp, pcon.PPEqOp, pcon.FFEqOp} {
		for _, opOID := range opGroup {
			if opOID >= FirstNormalObjectId && !seenFKOp[opOID] {
				seenFKOp[opOID] = true
				c.recordDependency('c', partCon.OID, 0, 'O', opOID, 0, DepNormal)
			}
		}
	}

	if part.RelKind == 'p' {
		for _, oid := range c.findPartitionChildRelations(part.OID) {
			if child := c.relationByOID[oid]; child != nil {
				if err := c.cloneForeignKeyToPartition(part, partCon, child); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// tryAttachPartitionForeignKey makes the partition's foreign key con the copy
// of its parent's foreign key pcon, whose columns map to cols on the
// partition, when the two are the same and con is no other's copy.
// PostgreSQL 17 takes only a valid one; PostgreSQL 18 validates one that is
// not, under a valid parent, and refuses one whose enforceability differs.
//
// pg: src/backend/commands/tablecmds.c:12335 (REL_18_7) — tryAttachPartitionForeignKey
func (c *Catalog) tryAttachPartitionForeignKey(part *Relation, con, pcon *Constraint, cols []int16) (bool, error) {
	if con.Type != ConstraintFK || con.FRelOID != pcon.FRelOID || !slices.Equal(con.Columns, cols) ||
		!slices.Equal(con.FColumns, pcon.FColumns) || !slices.Equal(con.PFEqOp, pcon.PFEqOp) {
		return false, nil
	}
	if c.release.notEnforcedConstraints && con.NotEnforced != pcon.NotEnforced {
		return false, &Error{Code: CodeInvalidObjectDefinition, Message: fmt.Sprintf(
			"constraint %q enforceability conflicts with constraint %q on relation %q", pcon.Name, con.Name, part.Name)}
	}
	if con.ConParentID != 0 || con.Deferrable != pcon.Deferrable || con.Deferred != pcon.Deferred ||
		con.FKUpdAction != pcon.FKUpdAction || con.FKDelAction != pcon.FKDelAction || con.FKMatchType != pcon.FKMatchType {
		return false, nil
	}
	if !c.release.notValidPartitionedForeignKeys && !con.Validated {
		return false, nil
	}
	setParentConstraint(con, pcon)
	if pcon.Validated {
		con.Validated = true
	}
	return true, nil
}

// choosePartitionForeignKeyName names a partition's copy of the foreign key
// pcon when the partition has a constraint of pcon's name: PostgreSQL 18
// appends _1, _2, ... to pcon's name; PostgreSQL 17 names it from the
// partition and its columns, as an unnamed foreign key.
//
// pg: src/backend/commands/tablecmds.c:11395 (REL_18_7) — addFkConstraint
// pg: src/backend/commands/tablecmds.c:10786 (REL_17_12) — addFkConstraint
func (c *Catalog) choosePartitionForeignKeyName(part *Relation, pcon *Constraint, cols []int16) string {
	if !c.release.partitionForeignKeyNumberedNames {
		names := make([]string, 0, len(cols))
		for _, attnum := range cols {
			if ci := indexOfAttNum(part, attnum); ci >= 0 {
				names = append(names, part.Columns[ci].Name)
			}
		}
		return c.chooseFKConstraintName(part, names)
	}
	for k := 1; ; k++ {
		name := makePGObjectName(pcon.Name, "", strconv.Itoa(k))
		if !c.constraintNameInNamespace(part.Schema.OID, name) {
			return name
		}
	}
}

// openTable refuses a relation table_openrv does not open: a composite type.
//
// pg: src/backend/access/table/table.c — table_openrv (validate_relation_kind)
func openTable(rel *Relation) error {
	if rel.RelKind == 'c' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"cannot open relation %q\nDetail: This operation is not supported for composite types.", rel.Name)}
	}
	return nil
}

// checkAttachSource refuses to attach part as a partition when it is not a
// table or foreign table, is a partition already, is typed, or is in an
// inheritance tree other than as a partitioned table's parent.
//
// pg: src/backend/commands/tablecmds.c — ATExecAttachPartition
func (c *Catalog) checkAttachSource(part *Relation) error {
	if err := openTable(part); err != nil {
		return err
	}
	// pg: src/backend/commands/tablecmds.c — ATSimplePermissions (ATT_TABLE | ATT_PARTITIONED_TABLE | ATT_FOREIGN_TABLE)
	if part.RelKind != 'r' && part.RelKind != 'p' && part.RelKind != 'f' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("ALTER action ATTACH PARTITION cannot be performed on relation %q", part.Name)}
	}
	if part.PartitionOf != 0 {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is already a partition", part.Name)}
	}
	if part.OfTypeOID != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot attach a typed table as partition"}
	}
	for _, e := range c.inhEntries {
		if e.InhRelID == part.OID {
			return &Error{Code: CodeWrongObjectType, Message: "cannot attach inheritance child as partition"}
		}
	}
	if part.RelKind == 'r' {
		for _, e := range c.inhEntries {
			if e.InhParent == part.OID {
				return &Error{Code: CodeWrongObjectType, Message: "cannot attach inheritance parent as partition"}
			}
		}
	}
	return nil
}

// checkAttachTriggers refuses to attach part as a partition when it has a
// trigger with transition tables that a child table cannot have.
//
// pg: src/backend/commands/tablecmds.c — ATExecAttachPartition
func (c *Catalog) checkAttachTriggers(part *Relation) error {
	if trig := c.triggerIncompatibleWithInheritance(part); trig != nil {
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
			"trigger %q prevents table %q from becoming a partition\nDetail: ROW triggers with transition tables are not supported on partitions.", trig.Name, part.Name)}
	}
	return nil
}

// triggerIncompatibleWithInheritance returns a trigger of rel with transition
// tables, which a child table cannot have: a row trigger, or before 13 any.
//
// pg: src/backend/commands/trigger.c — FindTriggerIncompatibleWithInheritance
func (c *Catalog) triggerIncompatibleWithInheritance(rel *Relation) *Trigger {
	for _, trig := range c.triggersByRel[rel.OID] {
		if (trig.ForEachRow || !c.release.statementTransitionTablesInherit) && (trig.OldTransitionName != "" || trig.NewTransitionName != "") {
			return trig
		}
	}
	return nil
}

// checkAttachPartitionColumns refuses to attach child as a partition of
// parent when child has a column parent lacks, or, from 17, an identity
// column.
//
// pg: src/backend/commands/tablecmds.c:21170 (REL_18_7) — ATExecAttachPartition
func (c *Catalog) checkAttachPartitionColumns(parent, child *Relation) error {
	for _, col := range child.Columns {
		if col.Identity != 0 && c.release.attachRefusesIdentity {
			return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf(
				"table %q being attached contains an identity column %q\nDetail: The new partition may not contain an identity column.", child.Name, col.Name)}
		}
		if _, ok := parent.colByName[col.Name]; !ok {
			return errDatatypeMismatch(fmt.Sprintf(
				"table %q contains column %q not found in parent %q\nDetail: The new partition may contain only the columns present in parent.", child.Name, col.Name, parent.Name))
		}
	}
	return nil
}

// inheritableChecks returns rel's CHECK constraints a child inherits, in
// name order, as MergeConstraintsIntoExisting scans them.
func (c *Catalog) inheritableChecks(rel *Relation) []*Constraint {
	var checks []*Constraint
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintCheck && !con.ConNoInherit {
			checks = append(checks, con)
		}
	}
	slices.SortFunc(checks, func(a, b *Constraint) int { return strings.Compare(a.Name, b.Name) })
	return checks
}

// checkMergeCheckConstraints refuses to make child a child of parent, by
// ATTACH PARTITION, when a CHECK constraint parent passes on is missing from
// child, is defined differently there, or is there NO INHERIT, NOT VALID
// under a valid one, or NOT ENFORCED under an enforced one. Two definitions
// differ when both expressions were read and cannot print alike, each
// against its own table's columns as they are named now (storedExprsMatch).
//
// pg: src/backend/commands/tablecmds.c — MergeConstraintsIntoExisting, constraints_equivalent
func (c *Catalog) checkMergeCheckConstraints(parent, child *Relation) error {
	for _, pcon := range c.inheritableChecks(parent) {
		con := c.checkConstraintNamed(child, pcon.Name)
		if con == nil {
			return errDatatypeMismatch(fmt.Sprintf("child table is missing constraint %q", pcon.Name))
		}
		if pcon.CheckAnalyzed != nil && con.CheckAnalyzed != nil && !c.storedExprsMatch(parent, pcon.CheckAnalyzed, child, con.CheckAnalyzed) {
			return errDatatypeMismatch(fmt.Sprintf("child table %q has different definition for check constraint %q", child.Name, pcon.Name))
		}
		if con.ConNoInherit {
			return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with non-inherited constraint on child table %q", con.Name, child.Name))
		}
		if pcon.Validated && !con.NotEnforced && !con.Validated {
			return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with NOT VALID constraint on child table %q", con.Name, child.Name))
		}
		if !pcon.NotEnforced && con.NotEnforced {
			return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with NOT ENFORCED constraint on child table %q", con.Name, child.Name))
		}
	}
	return nil
}

// checkAttachColumns refuses to make child a child of parent, by ATTACH
// PARTITION or INHERIT, when a column of parent's is one child lacks, or
// holds with another type, collation or generation, or without the NOT NULL
// parent's inheritable not-null constraint asks for.
//
// pg: src/backend/commands/tablecmds.c:18223 (REL_18_7) — MergeAttributesIntoExisting
// pg: src/backend/commands/tablecmds.c:16600 (REL_17_12) — MergeAttributesIntoExisting
func (c *Catalog) checkAttachColumns(parent, child *Relation) error {
	for _, pcol := range parent.Columns {
		ci, ok := child.colByName[pcol.Name]
		if !ok {
			return errDatatypeMismatch(fmt.Sprintf("child table is missing column %q", pcol.Name))
		}
		col := child.Columns[ci]
		if col.TypeOID != pcol.TypeOID || col.TypeMod != pcol.TypeMod {
			return errDatatypeMismatch(fmt.Sprintf("child table %q has different type for column %q", child.Name, pcol.Name))
		}
		if col.Collation != pcol.Collation {
			return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("child table %q has different collation for column %q", child.Name, pcol.Name)}
		}
		if pcol.NotNull && !col.NotNull && !c.isNotNullNoInherit(parent, pcol.AttNum) {
			if c.release.notNullConstraints {
				return errDatatypeMismatch(fmt.Sprintf("column %q in child table %q must be marked NOT NULL", pcol.Name, child.Name))
			}
			return errDatatypeMismatch(fmt.Sprintf("column %q in child table must be marked NOT NULL", pcol.Name))
		}
		switch {
		case pcol.Generated != 0 && col.Generated == 0:
			return errDatatypeMismatch(fmt.Sprintf("column %q in child table must be a generated column", pcol.Name))
		case pcol.Generated == 0 && col.Generated != 0:
			if c.release.childGeneratedIffParent {
				return errDatatypeMismatch(fmt.Sprintf("column %q in child table must not be a generated column", pcol.Name))
			}
		case pcol.Generated != 0 && !c.release.childGeneratedIffParent:
			// Before 16 both columns' expressions must print alike, as
			// each table prints its own (storedExprsMatch); one the
			// catalog did not read compares with nothing.
			// pg: src/backend/commands/tablecmds.c:16219 (REL_15_20) — MergeAttributesIntoExisting
			if pcol.DefaultAnalyzed != nil && col.DefaultAnalyzed != nil && !c.storedExprsMatch(parent, pcol.DefaultAnalyzed, child, col.DefaultAnalyzed) {
				return errDatatypeMismatch(fmt.Sprintf("column %q in child table has a conflicting generation expression", pcol.Name))
			}
		case pcol.Generated != col.Generated:
			return errDatatypeMismatch(fmt.Sprintf("column %q inherits from generated column of different kind\nDetail: Parent column is %s, child column is %s.",
				pcol.Name, generatedKindName(pcol.Generated), generatedKindName(col.Generated)))
		}
	}
	return nil
}

// exprText prints an expression stored on rel, a constraint's or a
// column's, against rel's columns as they are named now, as pg_get_expr
// does.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_expr
func (c *Catalog) exprText(rel *Relation, e AnalyzedExpr) string {
	return c.DeparseExpr(e, []*RangeTableEntry{c.buildRelationRTE(rel)}, false)
}

// checkIndexPartitions refuses, before CREATE INDEX makes anything, what
// copying idx onto rel's partitions, and theirs, would refuse: a whole-row
// index on a partition that takes a copy, and a unique one on a
// partitioned table with a foreign partition. Before 17 DefineIndex maps a
// whole-row index's Vars itself, and fails with an internal error.
//
// pg: src/backend/commands/indexcmds.c — DefineIndex (partition recursion)
// pg: src/backend/commands/indexcmds.c:1484 (REL_16_16) — DefineIndex
func (c *Catalog) checkIndexPartitions(rel *Relation, idx *Index) error {
	for _, oid := range c.findPartitionChildRelations(rel.OID) {
		child := c.relationByOID[oid]
		switch {
		case child == nil:
		case child.RelKind == 'f':
			if err := refuseForeignPartitionIndex(rel, idx, child, false); err != nil {
				return err
			}
		default:
			if err := refuseWholeRowIndex(idx); err != nil {
				if !c.release.indexClonedOntoPartitions {
					return &Error{Code: CodeInternalError, Message: "cannot convert whole-row table reference"}
				}
				return err
			}
			if err := c.checkIndexPartitions(child, idx); err != nil {
				return err
			}
		}
	}
	return nil
}

// generatedKindName names a generated column's kind as PostgreSQL 18's
// messages do.
func generatedKindName(kind byte) string {
	if kind == 's' {
		return "STORED"
	}
	return "VIRTUAL"
}

// checkDetachConstraint refuses DETACH CONCURRENTLY of part when the CHECK
// constraint it adds to part, its partition constraint, would hold a regrole
// constant, which no stored expression may. The constraint is left out when
// part's own CHECK constraints imply it, so the catalog judges only a part
// with none, under a single regrole key column: a list bound of one value
// besides NULL, which the constraint compares by equality (more go into an
// array constant, which may be stored), or a range bound with a value. A hash
// partition gets no constraint.
//
// pg: src/backend/commands/tablecmds.c:21747 (REL_18_7) — ATExecDetachPartition, DetachAddConstraintIfNeeded
// pg: src/backend/partitioning/partbounds.c — get_qual_for_list, get_qual_for_range
// pg: src/backend/catalog/dependency.c:2040 (REL_18_7) — find_expr_references_walker
func (c *Catalog) checkDetachConstraint(parent, part *Relation) error {
	bound, pi := part.PartitionBound, parent.PartitionInfo
	if bound == nil || bound.datums == nil || bound.IsDefault || pi == nil {
		return nil
	}
	if keys := c.partitionKeyColumns(parent); len(keys) != 1 || keys[0].typ != REGROLEOID {
		return nil
	}
	for _, con := range c.consByRel[part.OID] {
		if con.Type == ConstraintCheck {
			return nil
		}
	}
	var constant bool
	switch pi.Strategy {
	case 'l':
		values := 0
		for _, d := range bound.datums.list {
			if !d.null {
				values++
			}
		}
		constant = values == 1
	case 'r':
		for _, d := range append(slices.Clone(bound.datums.lower), bound.datums.upper...) {
			constant = constant || d.kind == rangeDatumValue
		}
	}
	if constant {
		return &Error{Code: CodeFeatureNotSupported, Message: "constant of the type regrole cannot be used here"}
	}
	return nil
}

// addDetachConstraint gives part, which DETACH CONCURRENTLY detaches from
// parent, a valid CHECK constraint equal to its partition constraint, unless
// part's constraints imply it, and passes it on to part's partitions, where
// it merges with a constraint of its name or is refused as ALTER TABLE ADD
// CONSTRAINT is. A hash partition gets none. The catalog writes the
// constraint of a list or range bound on one key column of type smallint,
// integer, bigint or text, under the column's collation, of a parent that is
// no partition itself, while no valid and enforced CHECK constraint of part
// that reads the key column or no column at all might imply it; it adds none
// otherwise.
//
// pg: src/backend/commands/tablecmds.c — ATExecDetachPartition, DetachAddConstraintIfNeeded, ATAddCheckNNConstraint
// pg: src/backend/partitioning/partbounds.c — get_qual_for_list, get_qual_for_range, make_partition_op_expr
func (c *Catalog) addDetachConstraint(parent, part *Relation) error {
	expr, col := c.detachConstraintExpr(parent, part)
	if expr == nil {
		return nil
	}
	def := ConstraintDef{Type: ConstraintCheck, Name: c.chooseCheckConstraintName(part, col.Name), RawCheckExpr: expr}
	if err := c.addConstraint(part.Schema, part, def); err != nil {
		return err
	}
	def.Inherited = true
	for _, oid := range c.findChildRelations(part.OID) {
		if child := c.relationByOID[oid]; child != nil {
			if err := c.addCheckToInheritanceTree(child, def); err != nil {
				return err
			}
		}
	}
	return nil
}

// detachConstraintExpr returns, as an expression to analyze on part, the
// partition constraint addDetachConstraint gives part, with part's key
// column, or nil when it gives none.
func (c *Catalog) detachConstraintExpr(parent, part *Relation) (nodes.Node, *Column) {
	bound, pi := part.PartitionBound, parent.PartitionInfo
	if bound == nil || bound.datums == nil || bound.IsDefault || pi == nil || parent.PartitionOf != 0 ||
		len(pi.KeyAttNums) != 1 || pi.KeyAttNums[0] <= 0 || int(pi.KeyAttNums[0]) > len(parent.Columns) {
		return nil, nil
	}
	pcol := parent.Columns[pi.KeyAttNums[0]-1]
	idx, ok := part.colByName[pcol.Name]
	if !ok {
		return nil, nil
	}
	col := part.Columns[idx]
	if col.TypeMod >= 0 || len(pi.keyCollations) > 0 && pi.keyCollations[0] != 0 && pi.keyCollations[0] != col.Collation {
		return nil, nil
	}
	var typeName string
	switch col.TypeOID {
	case INT2OID:
		typeName = "int2"
	case INT4OID:
		typeName = "int4"
	case INT8OID:
		typeName = "int8"
	case TEXTOID:
		typeName = "text"
	default:
		return nil, nil
	}
	for _, con := range c.consByRel[part.OID] {
		if con.Type == ConstraintCheck && con.Validated && !con.NotEnforced &&
			(len(con.Columns) == 0 || slices.Contains(con.Columns, col.AttNum)) {
			return nil, nil
		}
	}
	// A datum is written as the key column's type reads it.
	value := func(d boundDatum) (string, bool) {
		if !d.known || d.null || d.lo != d.hi {
			return "", false
		}
		if col.TypeOID == TEXTOID {
			return d.lo, true
		}
		n, err := strconv.ParseInt(d.lo, 10, 64)
		if err != nil {
			return "", false
		}
		return strconv.FormatInt(n, 10), true
	}
	name := func(parts ...string) *nodes.List {
		items := make([]nodes.Node, len(parts))
		for i, p := range parts {
			items[i] = &nodes.String{Str: p}
		}
		return &nodes.List{Items: items}
	}
	key := func() nodes.Node { return &nodes.ColumnRef{Fields: name(col.Name), Loc: nodes.NoLoc()} }
	constant := func(v string, array bool) nodes.Node {
		tn := &nodes.TypeName{Names: name("pg_catalog", typeName), Typemod: -1, Loc: nodes.NoLoc()}
		if array {
			tn.ArrayBounds = &nodes.List{Items: []nodes.Node{&nodes.Integer{Ival: -1}}}
		}
		return &nodes.TypeCast{Arg: &nodes.A_Const{Val: &nodes.String{Str: v}, Loc: nodes.NoLoc()}, TypeName: tn, Loc: nodes.NoLoc()}
	}
	op := func(kind nodes.A_Expr_Kind, oper string, right nodes.Node) nodes.Node {
		return &nodes.A_Expr{Kind: kind, Name: name("pg_catalog", oper), Lexpr: key(), Rexpr: right, Loc: nodes.NoLoc()}
	}
	nullTest := func(t nodes.NullTestType) nodes.Node {
		return &nodes.NullTest{Arg: key(), Nulltesttype: t, Loc: nodes.NoLoc()}
	}
	var quals []nodes.Node
	switch pi.Strategy {
	case 'r':
		// The key is not NULL, at least a lower value and below an upper
		// one; MINVALUE and MAXVALUE bound nothing.
		quals = append(quals, nullTest(nodes.IS_NOT_NULL))
		for i, ds := range [][]boundDatum{bound.datums.lower, bound.datums.upper} {
			if len(ds) != 1 {
				return nil, nil
			}
			if ds[0].kind != rangeDatumValue {
				continue
			}
			v, ok := value(ds[0])
			if !ok {
				return nil, nil
			}
			quals = append(quals, op(nodes.AEXPR_OP, []string{">=", "<"}[i], constant(v, false)))
		}
		// A NOT NULL key column implies a bound of MINVALUE and MAXVALUE.
		// pg: src/backend/partitioning/partbounds.c — PartConstraintImpliedByRelConstraint
		if len(quals) == 1 && col.NotNull {
			if nn := c.findNotNullConstraint(part, col.AttNum); nn == nil || nn.Validated {
				return nil, nil
			}
		}
	case 'l':
		// The key is one of the values, or NULL when the bound lists NULL;
		// several integers are compared with an array of them.
		var values []string
		hasNull := false
		for _, d := range bound.datums.list {
			if d.known && d.null {
				hasNull = true
				continue
			}
			v, ok := value(d)
			if !ok {
				return nil, nil
			}
			if !slices.Contains(values, v) {
				values = append(values, v)
			}
		}
		var match nodes.Node
		switch {
		case len(values) == 1:
			match = op(nodes.AEXPR_OP, "=", constant(values[0], false))
		case len(values) > 1 && col.TypeOID != TEXTOID:
			match = op(nodes.AEXPR_OP_ANY, "=", constant("{"+strings.Join(values, ",")+"}", true))
		case len(values) > 1:
			return nil, nil
		}
		switch {
		case !hasNull:
			quals = append(quals, nullTest(nodes.IS_NOT_NULL))
			if match != nil {
				quals = append(quals, match)
			}
		case match != nil:
			quals = append(quals, &nodes.BoolExpr{Boolop: nodes.OR_EXPR, Args: &nodes.List{Items: []nodes.Node{nullTest(nodes.IS_NULL), match}}, Loc: nodes.NoLoc()})
		default:
			quals = append(quals, nullTest(nodes.IS_NULL))
		}
	default:
		return nil, nil
	}
	// The terms are one AND, as make_ands_explicit joins them, which is
	// what the parser makes of a chain of ANDs written out, so that the
	// constraint is found equal to one written so.
	// pg: src/backend/optimizer/util/clauses.c — make_ands_explicit
	if len(quals) == 1 {
		return quals[0], col
	}
	return &nodes.BoolExpr{Boolop: nodes.AND_EXPR, Args: &nodes.List{Items: quals}, Loc: nodes.NoLoc()}, col
}

// chooseCheckConstraintName picks the name a CHECK constraint on rel that
// reads colName alone takes: <rel>_<col>_check, numbered past one any
// constraint of rel or of its schema holds.
//
// pg: src/backend/catalog/pg_constraint.c — ChooseConstraintName(..., "check", ...)
func (c *Catalog) chooseCheckConstraintName(rel *Relation, colName string) string {
	nsOID := uint32(0)
	if rel.Schema != nil {
		nsOID = rel.Schema.OID
	}
	name := makePGObjectName(rel.Name, colName, "check")
	for i := 1; ; i++ {
		if c.checkConstraintNameFree(rel.OID, name) == nil && (nsOID == 0 || !c.constraintNameInNamespace(nsOID, name)) {
			return name
		}
		name = makePGObjectName(rel.Name, colName, fmt.Sprintf("check%d", i))
	}
}

// detachesConcurrently reports whether one of pending detaches a partition
// concurrently, which adds a constraint to the partition and its own before
// the subcommand may still fail.
func detachesConcurrently(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		pc, ok := p.cmd.Def.(*nodes.PartitionCmd)
		return ok && pc.Concurrent && nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_DetachPartition
	})
}

// checkAttachReferencedPartition refuses to attach part to parent when one of
// parent's foreign keys references part.
//
// pg: src/backend/commands/tablecmds.c:12114 (REL_18_7) — CloneFkReferencing
func (c *Catalog) checkAttachReferencedPartition(parent, part *Relation) error {
	for _, con := range c.consByRel[parent.OID] {
		if con.Type == ConstraintFK && con.FRelOID == part.OID {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"cannot attach table %q as a partition because it is referenced by foreign key %q", part.Name, con.Name)}
		}
	}
	return nil
}

// appendPartitionDescendants appends the partitions of rel, and theirs, to
// oids.
func (c *Catalog) appendPartitionDescendants(oids []uint32, rel uint32) []uint32 {
	for _, child := range c.findPartitionChildRelations(rel) {
		oids = c.appendPartitionDescendants(append(oids, child), child)
	}
	return oids
}

// truncateTargets is the set of relations a TRUNCATE empties: each it names,
// and, unless it says ONLY, each of that one's descendants.
//
// pg: src/backend/commands/tablecmds.c:1883 (REL_18_7) — ExecuteTruncate
func (c *Catalog) truncateTargets(rels []*Relation, inh []bool) map[uint32]bool {
	targets := make(map[uint32]bool)
	for i, rel := range rels {
		targets[rel.OID] = true
		if inh[i] {
			for _, oid := range c.findAllDescendants(rel.OID) {
				targets[oid] = true
			}
		}
	}
	return targets
}

// truncateReferencedBy reports the first foreign key that references a
// relation of targets from a relation outside it, as a pair of names. A
// foreign key onto a partitioned table reaches each of its partitions too,
// where PostgreSQL keeps a row for each; one onto an inheritance parent
// references the parent's rows alone.
//
// pg: src/backend/catalog/heap.c — heap_truncate_check_FKs, heap_truncate_find_FKs
func (c *Catalog) truncateReferencedBy(targets map[uint32]bool) (referencing, referenced string, found bool) {
	oids := make([]uint32, 0, len(c.constraints))
	for oid, con := range c.constraints {
		if con.Type == ConstraintFK && !targets[con.RelOID] {
			oids = append(oids, oid)
		}
	}
	slices.Sort(oids)
	for _, oid := range oids {
		con := c.constraints[oid]
		reached := []uint32{con.FRelOID}
		if con.ConParentID == 0 {
			reached = c.appendPartitionDescendants(reached, con.FRelOID)
		}
		for _, ref := range reached {
			if !targets[ref] {
				continue
			}
			from, to := c.relationByOID[con.RelOID], c.relationByOID[ref]
			if from == nil || to == nil {
				continue
			}
			return from.Name, to.Name, true
		}
	}
	return "", "", false
}

// mergePartitionColumnOptions merges the options a partition's column list
// gives column pcol of its parent into cd, which names no type. The column
// keeps pcol's type and collation, whatever COLLATE it is given, and a
// default or generation expression of its own replaces pcol's. A generated
// column takes no default or identity, and a generation expression only of
// its own kind; another column takes none.
//
// pg: src/backend/commands/tablecmds.c:3051 (REL_18_7) — MergeAttributes
func (c *Catalog) mergePartitionColumnOptions(cd *ColumnDef, parent *Relation, pcol *Column) error {
	cd.Type = c.typeNameForOID(pcol.TypeOID, pcol.TypeMod)
	cd.CollClause = nil
	cd.CollationSchema = columnCollationSchema(c, pcol)
	cd.CollationName = pcol.CollationName
	cd.UserCollationOID = pcol.UserCollationOID
	ownDefault := cd.Generated == 0 && (cd.RawDefault != nil || cd.Default != "")
	// Before 16 the partition's default takes the place of the generation
	// expression its parent's column passes on, and the column stays
	// generated.
	// pg: src/backend/commands/tablecmds.c:3058 (REL_15_20) — MergeAttributes
	if ownDefault && pcol.Generated != 0 && !c.release.partitionGenerationExpressions {
		cd.Generated = pcol.Generated
		cd.RawGenExpr, cd.GenerationExpr = cd.RawDefault, cd.Default
		cd.RawDefault, cd.Default = nil, ""
		return nil
	}
	return c.mergeChildGeneration(cd, pcol.Generated, pcol.GenerationExpr, generationSource(parent, pcol), ownDefault)
}

// attachesPartition reports whether an ALTER TABLE attaches a partition,
// which copies indexes and foreign keys down a partition tree a later
// refusal must leave as it was.
func attachesPartition(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		return nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AttachPartition
	})
}
