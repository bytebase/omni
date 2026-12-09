package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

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

// checkPartitionKeyIndex refuses a unique index, primary key or exclusion
// constraint on the partitioned table rel whose key columns leave out a
// column of the partition key, or compare it with an operator other than
// equality. keys are the key columns, INCLUDE columns left out; ops is the
// operator each is compared with, for an exclusion constraint or a temporal
// key, and nil otherwise. A partition key expression takes no such index.
//
// The partition key's collation and operator class are not recorded, so a
// key column is taken to match whatever collation and operator class the
// index gives it.
//
// pg: src/backend/commands/indexcmds.c:982 (REL_18_7) — DefineIndex
func (c *Catalog) checkPartitionKeyIndex(rel *Relation, constraintType string, keys []int16, ops []string) error {
	if rel == nil || rel.RelKind != 'p' || rel.PartitionInfo == nil {
		return nil
	}
	for _, keyAttNum := range rel.PartitionInfo.KeyAttNums {
		if keyAttNum == 0 {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"unsupported %s constraint with partition key definition\nDetail: %s constraints cannot be used when partition keys include expressions.",
				constraintType, constraintType)}
		}
		colName := ""
		if ci := indexOfAttNum(rel, keyAttNum); ci >= 0 {
			colName = rel.Columns[ci].Name
		}
		found := false
		for j, attnum := range keys {
			if attnum != keyAttNum {
				continue
			}
			if ops == nil || j >= len(ops) || ops[j] == "=" {
				found = true
				break
			}
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"cannot match partition key to index on column %q using non-equal operator %q", colName, ops[j])}
		}
		if !found {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
				"unique constraint on partitioned table must include all partitioning columns\nDetail: %s constraint on table %q lacks column %q which is part of the partition key.",
				constraintType, rel.Name, colName)}
		}
	}
	return nil
}

// checkPartitionTreeKeyIndex runs checkPartitionKeyIndex on each partitioned
// descendant of rel, with keys, rel's key columns, mapped to its own: the
// copies of a new unique index that CREATE INDEX makes on them must hold
// their partition keys too.
//
// pg: src/backend/commands/indexcmds.c:1380 (REL_18_7) — DefineIndex
func (c *Catalog) checkPartitionTreeKeyIndex(rel *Relation, constraintType string, keys []int16, ops []string) error {
	for _, oid := range c.findPartitionChildRelations(rel.OID) {
		child := c.relationByOID[oid]
		if child == nil || child.RelKind != 'p' {
			continue
		}
		mapped := c.mapColumnAttnums(rel, child, keys)
		if mapped == nil {
			continue
		}
		if err := c.checkPartitionKeyIndex(child, constraintType, mapped, ops); err != nil {
			return err
		}
		if err := c.checkPartitionTreeKeyIndex(child, constraintType, mapped, ops); err != nil {
			return err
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
	if !slices.Equal(cidx.Exprs, pidx.Exprs) || cidx.WhereClause != pidx.WhereClause {
		return false
	}
	// The text names a function or operator as the search path finds it, so
	// two indexes written alike may call different ones.
	if (len(pidx.Exprs) > 0 || pidx.WhereClause != "") && !slices.Equal(c.indexRoutines(cidx), c.indexRoutines(pidx)) {
		return false
	}
	return slices.Equal(c.indexExclusionOps(cidx), c.indexExclusionOps(pidx))
}

// indexRoutines lists the user functions and operators an index's
// expressions and predicate call, as it depends on them.
func (c *Catalog) indexRoutines(idx *Index) []string {
	var out []string
	for _, d := range c.deps {
		if d.ObjType == 'i' && d.ObjOID == idx.OID && (d.RefType == 'f' || d.RefType == 'O') {
			out = append(out, fmt.Sprintf("%c%d", d.RefType, d.RefOID))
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
func (c *Catalog) ensurePartitionIndex(parent *Relation, pidx *Index, child *Relation, sameConstraintType bool) error {
	pcon := c.constraints[pidx.ConstraintOID]
	for _, cidx := range slices.Clone(c.indexesByRel[child.OID]) {
		if cidx.ParentIndexOID != 0 || !c.partitionIndexesMatch(child, cidx, parent, pidx) {
			continue
		}
		if pcon != nil {
			ccon := c.constraints[cidx.ConstraintOID]
			if ccon == nil || sameConstraintType && ccon.Type != pcon.Type {
				continue
			}
		}
		c.attachPartitionIndex(cidx, pidx)
		if pidx.IsPrimary {
			c.forcePartitionTreeKeyNotNull(parent, child, indexKeyAttnums(cidx, cidx.Columns))
		}
		return nil
	}
	partIdx, err := c.cloneIndexToPartition(child.Schema, parent, child, pidx)
	if err != nil || partIdx == nil || child.RelKind != 'p' {
		return err
	}
	for _, oid := range c.findPartitionChildRelations(child.OID) {
		if grandchild := c.relationByOID[oid]; grandchild != nil {
			if err := c.ensurePartitionIndex(child, partIdx, grandchild, false); err != nil {
				return err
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
		Validated:    pcon.Validated,
		NotEnforced:  pcon.NotEnforced,
		Period:       pcon.Period,
		PFEqOp:       slices.Clone(pcon.PFEqOp),
		PPEqOp:       slices.Clone(pcon.PPEqOp),
		FFEqOp:       slices.Clone(pcon.FFEqOp),
		FKDelSetCols: c.mapColumnAttnums(parent, part, pcon.FKDelSetCols),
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
	if c.Version() >= PG18 && con.NotEnforced != pcon.NotEnforced {
		return false, &Error{Code: CodeInvalidObjectDefinition, Message: fmt.Sprintf(
			"constraint %q enforceability conflicts with constraint %q on relation %q", pcon.Name, con.Name, part.Name)}
	}
	if con.ConParentID != 0 || con.Deferrable != pcon.Deferrable || con.Deferred != pcon.Deferred ||
		con.FKUpdAction != pcon.FKUpdAction || con.FKDelAction != pcon.FKDelAction || con.FKMatchType != pcon.FKMatchType {
		return false, nil
	}
	if c.Version() < PG18 && !con.Validated {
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
	if c.Version() < PG18 {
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

// checkAttachColumns refuses to make child a child of parent, by ATTACH
// PARTITION (partition) or INHERIT, when their columns do not fit: a column
// of child's that parent lacks, for a partition, or an identity column; or a
// column of parent's that child lacks, or holds with another type,
// collation or generation, or without the NOT NULL parent's inheritable
// not-null constraint asks for.
//
// pg: src/backend/commands/tablecmds.c:21170 (REL_18_7) — ATExecAttachPartition
// pg: src/backend/commands/tablecmds.c:18223 (REL_18_7) — MergeAttributesIntoExisting
// pg: src/backend/commands/tablecmds.c:16600 (REL_17_12) — MergeAttributesIntoExisting
func (c *Catalog) checkAttachColumns(parent, child *Relation, partition bool) error {
	if partition {
		for _, col := range child.Columns {
			if col.Identity != 0 {
				return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf(
					"table %q being attached contains an identity column %q\nDetail: The new partition may not contain an identity column.", child.Name, col.Name)}
			}
			if _, ok := parent.colByName[col.Name]; !ok {
				return errDatatypeMismatch(fmt.Sprintf(
					"table %q contains column %q not found in parent %q\nDetail: The new partition may contain only the columns present in parent.", child.Name, col.Name, parent.Name))
			}
		}
	}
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
			if c.Version() >= PG18 {
				return errDatatypeMismatch(fmt.Sprintf("column %q in child table %q must be marked NOT NULL", pcol.Name, child.Name))
			}
			return errDatatypeMismatch(fmt.Sprintf("column %q in child table must be marked NOT NULL", pcol.Name))
		}
		switch {
		case pcol.Generated != 0 && col.Generated == 0:
			return errDatatypeMismatch(fmt.Sprintf("column %q in child table must be a generated column", pcol.Name))
		case pcol.Generated == 0 && col.Generated != 0:
			return errDatatypeMismatch(fmt.Sprintf("column %q in child table must not be a generated column", pcol.Name))
		case pcol.Generated != col.Generated:
			return errDatatypeMismatch(fmt.Sprintf("column %q inherits from generated column of different kind\nDetail: Parent column is %s, child column is %s.",
				pcol.Name, generatedKindName(pcol.Generated), generatedKindName(col.Generated)))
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
// gives its parent's column pcol into cd, which names no type. The column
// keeps pcol's type and collation, whatever COLLATE it is given, and a
// default or generation expression of its own replaces pcol's. A generated
// column takes no default or identity, and a generation expression only of
// its own kind; another column takes none.
//
// pg: src/backend/commands/tablecmds.c:3051 (REL_18_7) — MergeAttributes
func (c *Catalog) mergePartitionColumnOptions(cd *ColumnDef, pcol *Column) error {
	cd.Type = c.typeNameForOID(pcol.TypeOID, pcol.TypeMod)
	cd.CollClause = nil
	cd.CollationSchema = columnCollationSchema(c, pcol)
	cd.CollationName = pcol.CollationName
	cd.UserCollationOID = pcol.UserCollationOID
	if pcol.Generated == 0 {
		if cd.Generated != 0 {
			return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf(
				"child column %q specifies generation expression\nHint: A child table column cannot be generated unless its parent column is.", cd.Name)}
		}
		return nil
	}
	switch {
	case cd.Generated == 0 && (cd.RawDefault != nil || cd.Default != ""):
		return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf("column %q inherits from generated column but specifies default", cd.Name)}
	case cd.Identity != 0:
		return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf("column %q inherits from generated column but specifies identity", cd.Name)}
	case cd.Generated != 0 && cd.Generated != pcol.Generated:
		return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf(
			"column %q inherits from generated column of different kind\nDetail: Parent column is %s, child column is %s.",
			cd.Name, generatedKindName(pcol.Generated), generatedKindName(cd.Generated))}
	case cd.Generated == 0:
		cd.Generated, cd.GenerationExpr = pcol.Generated, pcol.GenerationExpr
	}
	return nil
}

// attachesPartition reports whether an ALTER TABLE attaches a partition,
// which copies indexes and foreign keys down a partition tree a later
// refusal must leave as it was.
func attachesPartition(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		return nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AttachPartition
	})
}
