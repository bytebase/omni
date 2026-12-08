package catalog

import (
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	nodes "github.com/bytebase/omni/pg/ast"
)

// PostgreSQL 18's temporal constraints: a PRIMARY KEY or UNIQUE constraint
// whose last column is declared WITHOUT OVERLAPS, and a FOREIGN KEY whose last
// columns are declared PERIOD. Such a key is backed by a GiST index that
// compares its other columns with equality and its last with &&, and
// pg_constraint.conperiod marks it, as it marks a foreign key that uses PERIOD.

// checkWithoutOverlapsKey runs what transformIndexConstraint checks of a key
// declared WITHOUT OVERLAPS, in its order: per column, that it is not named
// twice and, for the last, that it is a range or multirange type, or a domain
// over one; then that the key has another column. A column the table does not
// have is passed over, as ALTER TABLE leaves it to DefineIndex; CREATE TABLE
// has found every key column before it gets here.
//
// pg: src/backend/parser/parse_utilcmd.c:2750 (REL_18_7) — transformIndexConstraint
func (c *Catalog) checkWithoutOverlapsKey(rel *Relation, def ConstraintDef) error {
	kind := "unique"
	if def.Type == ConstraintPK {
		kind = "primary key"
	}
	for i, key := range def.Columns {
		if slices.Contains(def.Columns[:i], key) {
			return &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("column %q appears twice in %s constraint", key, kind)}
		}
		if i != len(def.Columns)-1 {
			continue
		}
		ci, found := rel.colByName[key]
		if !found {
			continue
		}
		if !c.isRangeOrMultirange(rel.Columns[ci].TypeOID) {
			return &Error{Code: CodeDatatypeMismatch, Message: fmt.Sprintf("column %q in WITHOUT OVERLAPS is not a range or multirange type", key)}
		}
	}
	if len(def.Columns) < 2 {
		return &Error{Code: CodeSyntaxError, Message: "constraint using WITHOUT OVERLAPS needs at least two columns"}
	}
	return nil
}

// recheckTemporalKeys runs again, for each temporal key of rel on the column
// attnum, what building the key asks of its columns' types, as PostgreSQL
// rebuilds a key whose column ALTER COLUMN TYPE changed.
func (c *Catalog) recheckTemporalKeys(rel *Relation, attnum int16) error {
	if c.installingSnapshot {
		return nil
	}
	for _, con := range c.consByRel[rel.OID] {
		if !con.Period || (con.Type != ConstraintPK && con.Type != ConstraintUnique) || !slices.Contains(con.Columns, attnum) {
			continue
		}
		period := con.Columns[len(con.Columns)-1]
		if ci := indexOfAttNum(rel, period); ci >= 0 && !c.isRangeOrMultirange(rel.Columns[ci].TypeOID) {
			return &Error{Code: CodeDatatypeMismatch, Message: fmt.Sprintf("column %q in WITHOUT OVERLAPS is not a range or multirange type", rel.Columns[ci].Name)}
		}
		if err := c.checkTemporalKeyOpClasses(rel, con.Columns); err != nil {
			return err
		}
		if err := c.checkTemporalPartitionKey(rel, con.Columns); err != nil {
			return err
		}
	}
	return nil
}

// isRangeOrMultirange reports whether a type, or the type a domain is over,
// is a range or a multirange.
func (c *Catalog) isRangeOrMultirange(typeOID uint32) bool {
	bt := c.typeByOID[c.getBaseType(typeOID)]
	return bt != nil && (bt.Type == TYPTYPE_RANGE || bt.Type == TYPTYPE_MULTIRANGE)
}

// gistDefaultOpClass reports whether a type has a default GiST operator class,
// as GetDefaultOpClass finds one, and whether that class can compare for
// equality, which PostgreSQL 18 asks of every column of a temporal key but its
// last (GetOperatorFromCompareType with COMPARE_EQ). It returns the class's
// input type too, to which a referencing column must coerce.
//
// The core classes are range_ops and multirange_ops, which compare for
// equality and overlap, and the geometric and text-search classes, which
// cannot be asked for equality. Any other default class was created by
// CREATE OPERATOR CLASS, mostly btree_gist's, and is taken to compare for
// equality, as btree_gist 1.8's classes do.
//
// pg: src/backend/commands/indexcmds.c — GetDefaultOpClass, GetOperatorFromCompareType
func (c *Catalog) gistDefaultOpClass(typeOID uint32) (opcintype uint32, equality, ok bool) {
	base := c.getBaseType(typeOID)
	if opc := c.gistCreatedOpClass(typeOID); opc != nil {
		return opc.TypeOID, true, true
	}
	if bt := c.typeByOID[base]; bt != nil {
		switch bt.Type {
		case TYPTYPE_RANGE:
			return ANYRANGEOID, true, true
		case TYPTYPE_MULTIRANGE:
			return ANYMULTIRANGEOID, true, true
		}
	}
	switch base {
	case BOXOID, CIRCLEOID, POINTOID, POLYGONOID, TSVECTOROID, TSQUERYOID:
		return base, false, true
	}
	return 0, false, false
}

// gistCreatedOpClass returns the default GiST operator class CREATE OPERATOR
// CLASS made (btree_gist's, mostly) that a column of the type takes, as
// GetDefaultOpClass finds it: the one for the type, or the type a domain is
// over; anyenum's for an enum; or one for a type the column's is
// binary-coercible to, as varchar is to text. It returns nil when none is.
//
// pg: src/backend/commands/indexcmds.c — GetDefaultOpClass
func (c *Catalog) gistCreatedOpClass(typeOID uint32) *OpClass {
	am := c.accessMethodByName["gist"]
	if am == nil {
		return nil
	}
	base := c.getBaseType(typeOID)
	if opc := c.opClassByKey[opClassKey{amOID: am.OID, typeOID: base}]; opc != nil {
		return opc
	}
	if bt := c.typeByOID[base]; bt != nil && bt.Type == TYPTYPE_ENUM {
		if opc := c.opClassByKey[opClassKey{amOID: am.OID, typeOID: ANYENUMOID}]; opc != nil {
			return opc
		}
	}
	for key, opc := range c.opClassByKey {
		if key.amOID == am.OID && key.typeOID != base && !isPolymorphic(key.typeOID) && c.IsBinaryCoercible(base, key.typeOID) {
			return opc
		}
	}
	return nil
}

// recordTemporalKeyOpClassDependencies records that a temporal key's index
// depends on the GiST class each column takes where the class is for another
// type than the column's (a domain's base, anyenum, or a type the column is
// binary-coercible to), which the index's own dependencies, found by the
// column's type, leave out: DROP EXTENSION btree_gist then refuses to drop,
// or drops, the key.
//
// pg: src/backend/catalog/index.c — index_create (recordDependencyOn opclass)
func (c *Catalog) recordTemporalKeyOpClassDependencies(rel *Relation, idx *Index, attnums []int16) {
	am := c.accessMethodByName["gist"]
	if am == nil {
		return
	}
	for _, attnum := range attnums {
		ci := indexOfAttNum(rel, attnum)
		if ci < 0 {
			continue
		}
		typeOID := rel.Columns[ci].TypeOID
		if c.opClassByKey[opClassKey{amOID: am.OID, typeOID: typeOID}] != nil {
			continue // recorded by the column's type
		}
		if opc := c.gistCreatedOpClass(typeOID); opc != nil {
			c.recordDependency('i', idx.OID, 0, 'o', opc.OID, 0, DepNormal)
		}
	}
}

// checkTemporalKeyOpClasses runs what ComputeIndexAttrs asks of a temporal
// key's columns, before DefineIndex refuses a second primary key: every column
// takes its type's default GiST operator class, and every one but the last
// compares with it for equality.
//
// pg: src/backend/commands/indexcmds.c:2207 (REL_18_7) — ComputeIndexAttrs
func (c *Catalog) checkTemporalKeyOpClasses(rel *Relation, attnums []int16) error {
	for i, attnum := range attnums {
		ci := indexOfAttNum(rel, attnum)
		if ci < 0 {
			continue
		}
		typeOID := rel.Columns[ci].TypeOID
		_, equality, ok := c.gistDefaultOpClass(typeOID)
		if !ok {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("data type %s has no default operator class for access method \"gist\"", c.formatType(typeOID, -1))}
		}
		if i < len(attnums)-1 && !equality {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not identify an equality operator for type %s", c.formatType(c.getBaseType(typeOID), -1))}
		}
	}
	return nil
}

// checkTemporalPartitionKey refuses a temporal key on a partitioned table
// whose partition key uses the WITHOUT OVERLAPS column: the key compares it
// with &&, which is no equality.
//
// pg: src/backend/commands/indexcmds.c:1063 (REL_18_7) — DefineIndex
func (c *Catalog) checkTemporalPartitionKey(rel *Relation, attnums []int16) error {
	if rel.RelKind == 'p' && rel.PartitionInfo != nil && len(attnums) > 0 {
		period := attnums[len(attnums)-1]
		if slices.Contains(rel.PartitionInfo.KeyAttNums, period) {
			name := rel.Columns[indexOfAttNum(rel, period)].Name
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot match partition key to index on column %q using non-equal operator \"&&\"", name)}
		}
	}
	return nil
}

// isExclusionIndex reports whether an index enforces exclusion, as
// pg_index.indisexclusion states: an EXCLUDE constraint's, or a temporal
// key's.
func (c *Catalog) isExclusionIndex(idx *Index) bool {
	if idx == nil || idx.ConstraintOID == 0 {
		return false
	}
	con := c.constraints[idx.ConstraintOID]
	return con != nil && (con.Type == ConstraintExclude || con.Period && (con.Type == ConstraintPK || con.Type == ConstraintUnique))
}

// lookupPeriodFKIndex finds the index a foreign key that uses PERIOD and names
// its referenced columns can reference: an exclusion index on exactly those
// columns, in any order, whose last column is the period's, with no predicate
// and no expression. It returns nil and a refusal when there is none.
//
// pg: src/backend/commands/tablecmds.c:14139 (REL_18_7) — transformFkeyCheckAttrs
func (c *Catalog) lookupPeriodFKIndex(refRel *Relation, cols []int16) (*Index, error) {
	for i := range cols {
		if slices.Contains(cols[i+1:], cols[i]) {
			return nil, errInvalidFK("foreign key referenced-columns list must not contain duplicates")
		}
	}
	foundDeferrable := false
	for _, idx := range c.indexesByRel[refRel.OID] {
		if !c.isExclusionIndex(idx) || idx.WhereClause != "" || len(idx.Exprs) > 0 {
			continue
		}
		key := indexConstraintAttnums(idx)
		if len(key) != len(cols) || slices.Contains(key, 0) || !sameKeyColumns(key, cols) || key[len(key)-1] != cols[len(cols)-1] {
			continue
		}
		if con := c.constraints[idx.ConstraintOID]; con != nil && con.Deferrable {
			foundDeferrable = true
			continue
		}
		return idx, nil
	}
	if foundDeferrable {
		return nil, &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("cannot use a deferrable unique constraint for referenced table %q", refRel.Name)}
	}
	return nil, errInvalidFK(fmt.Sprintf("there is no unique constraint matching given keys for referenced table %q", refRel.Name))
}

// fkReferencedIndexOID returns the index a foreign key on cols of the
// relation relOID references, which it depends on: for one that uses PERIOD,
// the exclusion index whose last column is the period's.
func (c *Catalog) fkReferencedIndexOID(relOID uint32, cols []int16, period bool) uint32 {
	rel := c.relationByOID[relOID]
	if rel == nil {
		return 0
	}
	if !period {
		if idx, err := c.lookupFKTargetIndex(rel, cols); err == nil {
			return idx.OID
		}
		return c.lookupFKSupportingIndex(relOID, cols)
	}
	if idx, err := c.lookupPeriodFKIndex(rel, cols); err == nil {
		return idx.OID
	}
	return 0
}

// snapshotPeriodFK reports whether a synced foreign key uses PERIOD, which the
// metadata does not state: it does when the key it references is a temporal
// one and no other unique key or index covers those columns, as PostgreSQL 18
// refuses a foreign key without PERIOD there.
func (c *Catalog) snapshotPeriodFK(refRel *Relation, def ConstraintDef) bool {
	if refRel == nil || len(def.Columns) < 2 {
		return false
	}
	var refAttnums []int16
	if len(def.RefColumns) == 0 {
		pk := c.findPKConstraint(refRel.OID)
		if pk == nil || !pk.Period {
			return false
		}
		refAttnums = pk.Columns
	} else {
		for _, name := range def.RefColumns {
			ci, ok := refRel.colByName[name]
			if !ok {
				return false
			}
			refAttnums = append(refAttnums, refRel.Columns[ci].AttNum)
		}
	}
	for _, idx := range c.indexesByRel[refRel.OID] {
		if idx.IsUnique && !c.isExclusionIndex(idx) && idx.WhereClause == "" && len(idx.Exprs) == 0 && sameKeyColumns(indexConstraintAttnums(idx), refAttnums) {
			// A DEFERRABLE key is no foreign key's target.
			if con := c.constraints[idx.ConstraintOID]; con != nil && con.Deferrable {
				continue
			}
			return false
		}
	}
	_, err := c.lookupPeriodFKIndex(refRel, refAttnums)
	return err == nil
}

// checkPeriodFKActions refuses the referential actions a foreign key that uses
// PERIOD does not support: all but NO ACTION.
//
// pg: src/backend/commands/tablecmds.c:10919 (REL_18_7) — ATAddForeignKeyConstraint
func checkPeriodFKActions(upd, del byte) error {
	unsupported := func(action byte) bool {
		return action == 'r' || action == 'c' || action == 'n' || action == 'd'
	}
	if unsupported(upd) {
		return &Error{Code: CodeFeatureNotSupported, Message: "unsupported ON UPDATE action for foreign key constraint using PERIOD"}
	}
	if unsupported(del) {
		return &Error{Code: CodeFeatureNotSupported, Message: "unsupported ON DELETE action for foreign key constraint using PERIOD"}
	}
	return nil
}

// lookupFKTargetIndex finds the unique index a foreign key without PERIOD
// references on cols, as transformFkeyCheckAttrs does: the first in creation
// order on exactly those key columns, in any order, with no predicate and no
// expression, passing over one whose constraint is DEFERRABLE. A temporal
// key's index is unique too, and the caller refuses it.
//
// pg: src/backend/commands/tablecmds.c:14139 (REL_18_7) — transformFkeyCheckAttrs
func (c *Catalog) lookupFKTargetIndex(refRel *Relation, cols []int16) (*Index, error) {
	foundDeferrable := false
	for _, idx := range c.indexesByRel[refRel.OID] {
		if !idx.IsUnique || idx.WhereClause != "" || len(idx.Exprs) > 0 {
			continue
		}
		key := indexConstraintAttnums(idx)
		if slices.Contains(key, 0) || !sameKeyColumns(key, cols) {
			continue
		}
		if con := c.constraints[idx.ConstraintOID]; con != nil && con.Deferrable {
			foundDeferrable = true
			continue
		}
		return idx, nil
	}
	if foundDeferrable {
		return nil, &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("cannot use a deferrable unique constraint for referenced table %q", refRel.Name)}
	}
	return nil, errInvalidFK(fmt.Sprintf("there is no unique constraint matching given keys for referenced table %q", refRel.Name))
}

// checkPeriodFK runs what ATAddForeignKeyConstraint asks of a foreign key that
// uses PERIOD once it has found the key it references, refIdx: actions it
// supports, as many referencing columns as referenced ones, and operators the
// key's classes give for each pair.
//
// pg: src/backend/commands/tablecmds.c:10917 (REL_18_7) — ATAddForeignKeyConstraint
func (c *Catalog) checkPeriodFK(rel, refRel *Relation, def ConstraintDef, localAttnums, refAttnums []int16, refIdx *Index) error {
	if err := checkPeriodFKActions(def.FKUpdAction, def.FKDelAction); err != nil {
		return err
	}
	if len(localAttnums) != len(refAttnums) {
		return errInvalidFK("number of referencing and referenced columns for foreign key disagree")
	}
	if refIdx == nil {
		return nil
	}
	name := def.Name
	if name == "" {
		name = c.chooseFKConstraintName(rel, def.Columns)
	}
	for i := range localAttnums {
		localCol := rel.Columns[localAttnums[i]-1]
		refCol := refRel.Columns[refAttnums[i]-1]
		if err := c.checkPeriodFKColumn(refIdx, refAttnums[i], name, localCol.Name, refCol.Name, localCol.TypeOID, refCol.TypeOID, i == len(localAttnums)-1); err != nil {
			return err
		}
	}
	// The period's class must be a range's or a multirange's, whose operators
	// the foreign key's checks use.
	// pg: src/backend/catalog/pg_constraint.c — FindFKPeriodOpers
	period := refRel.Columns[refAttnums[len(refAttnums)-1]-1]
	if refIdx.AccessMethod == "gist" && !c.isRangeOrMultirange(period.TypeOID) {
		return &Error{Code: CodeFeatureNotSupported, Message: "invalid type for PERIOD part of foreign key\nDetail: Only range and multirange are supported."}
	}
	return nil
}

// indexColumnOpClass returns the operator class an index names for the key
// column attnum, dotted when qualified, or "" for its type's default.
func indexColumnOpClass(idx *Index, attnum int16) string {
	for i, col := range indexConstraintAttnums(idx) {
		if col == attnum && i < len(idx.OpClasses) {
			return idx.OpClasses[i]
		}
	}
	return ""
}

// checkPeriodFKColumn runs what ATAddForeignKeyConstraint asks of the i-th
// pair of a foreign key that uses PERIOD: the referenced index's operator
// class compares the pair for equality, or for overlap at the period, and
// the referencing column's type matches the class's input type exactly or
// coerces to it implicitly, together with the referenced column's.
//
// pg: src/backend/commands/tablecmds.c:10955 (REL_18_7) — ATAddForeignKeyConstraint
func (c *Catalog) checkPeriodFKColumn(refIdx *Index, refAttnum int16, conName, localName, refName string, localType, refType uint32, period bool) error {
	if refIdx.AccessMethod != "gist" {
		// A B-tree key, the only kind a primary key that is no temporal
		// one has, compares for equality alone.
		if period {
			return &Error{Code: CodeUndefinedObject, Message: "could not identify an overlaps operator for foreign key"}
		}
		if c.findFKEqOp(refType, localType) != 0 {
			return nil
		}
	} else {
		opcintype, _, _ := c.gistDefaultOpClass(refType)
		localBase, refBase := c.getBaseType(localType), c.getBaseType(refType)
		// The period compares with its class's overlaps operator, which a
		// range's, multirange's, box's, circle's or polygon's default class
		// and inet_ops have, and btree_gist's and point's classes have not.
		// pg: src/backend/commands/tablecmds.c:10995 (REL_18_7) — ATAddForeignKeyConstraint
		if period && opcintype != ANYRANGEOID && opcintype != ANYMULTIRANGEOID {
			class := indexColumnOpClass(refIdx, refAttnum)
			overlaps := class == "inet_ops" || class == "pg_catalog.inet_ops"
			if class == "" {
				switch refBase {
				case BOXOID, CIRCLEOID, POLYGONOID:
					overlaps = true
				}
			}
			if !overlaps {
				return &Error{Code: CodeUndefinedObject, Message: "could not identify an overlaps operator for foreign key"}
			}
			if localBase == refBase {
				return nil
			}
			opcintype = refBase
		}
		switch {
		case opcintype == ANYRANGEOID || opcintype == ANYMULTIRANGEOID || opcintype == ANYENUMOID:
			// Both coerce to the polymorphic input type only as the same
			// range, multirange or enum, and an enum not through a domain.
			if c.samePolymorphicInput(localType, refType) {
				return nil
			}
		case localBase == opcintype:
			return nil
		case c.CanCoerce(localBase, opcintype, 'i') && c.CanCoerce(refBase, opcintype, 'i'):
			return nil
		}
	}
	return &Error{
		Code: CodeDatatypeMismatch,
		Message: fmt.Sprintf("foreign key constraint %q cannot be implemented\nDetail: Key columns %q of the referencing table and %q of the referenced table are of incompatible types: %s and %s.",
			conName, localName, refName, c.formatType(localType, -1), c.formatType(refType, -1)),
	}
}

// keyColumnList writes a PRIMARY KEY's or UNIQUE constraint's key columns as
// pg_get_constraintdef does, with WITHOUT OVERLAPS after the last of a
// temporal key's.
//
// pg: src/backend/utils/adt/ruleutils.c:2428 (REL_18_7) — pg_get_constraintdef_worker
func keyColumnList(quoted []string, period bool) string {
	list := strings.Join(quoted, ", ")
	if period {
		list += " WITHOUT OVERLAPS"
	}
	return list
}

// fkColumnList writes a foreign key's referencing or referenced columns as
// pg_get_constraintdef does, with PERIOD before the last of a temporal
// foreign key's.
//
// pg: src/backend/utils/adt/ruleutils.c:2658 (REL_18_7) — decompile_column_index_array
func fkColumnList(quoted []string, period bool) string {
	var b strings.Builder
	for i, name := range quoted {
		if i > 0 {
			b.WriteString(", ")
			if period && i == len(quoted)-1 {
				b.WriteString("PERIOD ")
			}
		}
		b.WriteString(name)
	}
	return b.String()
}

// metadataTemporalKey reports whether a synced key constraint's index is a
// temporal key's: GiST's and unique, which no other PostgreSQL index is, as
// GiST cannot build a unique index (DefineIndex refuses one) but for WITHOUT
// OVERLAPS. The metadata carries no WITHOUT OVERLAPS of its own; its
// expressions are the key's columns, the period's last.
func metadataTemporalKey(index *metadatapb.IndexMetadata) bool {
	return strings.EqualFold(index.GetType(), "gist") && index.GetUnique()
}

// metadataKeyColumnsEnd closes a synced key constraint's column list, with
// WITHOUT OVERLAPS when it is a temporal key's, as pg_get_constraintdef writes
// it.
func metadataKeyColumnsEnd(index *metadatapb.IndexMetadata) string {
	if metadataTemporalKey(index) {
		return " WITHOUT OVERLAPS)"
	}
	return ")"
}

// metadataPeriodFK reports whether a synced foreign key uses PERIOD, which
// the metadata does not state, from the table it references, when tables
// holds it: it does when its referenced columns are a temporal key's or an
// exclusion constraint's, the period's last, and no other unique key or index
// a foreign key can reference (one that is not partial and not DEFERRABLE)
// covers them, as snapshotPeriodFK decides it for a catalog.
func metadataPeriodFK(fk *metadatapb.ForeignKeyMetadata, tables map[string]*metadatapb.TableMetadata) bool {
	ref := tables[getObjectID(fk.GetReferencedSchema(), fk.GetReferencedTable())]
	cols := fk.GetReferencedColumns()
	if ref == nil || len(cols) < 2 || len(fk.GetColumns()) != len(cols) {
		return false
	}
	sameSet := func(index *metadatapb.IndexMetadata) bool {
		keys := make([]string, 0, len(index.GetExpressions()))
		for _, expr := range index.GetExpressions() {
			keys = append(keys, unquoteIdent(expr))
		}
		if len(keys) != len(cols) {
			return false
		}
		for i := range keys {
			if !slices.Contains(cols, keys[i]) || !slices.Contains(keys, cols[i]) {
				return false
			}
		}
		return true
	}
	period := false
	for _, index := range ref.GetIndexes() {
		if !index.GetUnique() || !sameSet(index) {
			continue
		}
		// A partial index, or a DEFERRABLE key's, is no foreign key's target.
		if index.GetDeferrable() {
			continue
		}
		if stmt, err := parseStatement[*nodes.IndexStmt](index.GetDefinition()); err == nil && stmt.WhereClause != nil {
			continue
		}
		if !metadataTemporalKey(index) || !index.GetIsConstraint() {
			return false
		}
		exprs := index.GetExpressions()
		if unquoteIdent(exprs[len(exprs)-1]) == cols[len(cols)-1] {
			period = true
		}
	}
	// An exclusion constraint's index, which only a foreign key that uses
	// PERIOD references, when it has no predicate and is not deferrable.
	for _, excl := range ref.GetExcludeConstraints() {
		stmt, err := parseStatement[*nodes.AlterTableStmt]("ALTER TABLE t ADD " + excl.GetExpression())
		if err != nil || stmt.Cmds == nil || len(stmt.Cmds.Items) != 1 {
			continue
		}
		con, ok := stmt.Cmds.Items[0].(*nodes.AlterTableCmd).Def.(*nodes.Constraint)
		if !ok || con.WhereClause != nil || con.Deferrable || con.Exclusions == nil {
			continue
		}
		var keys []string
		for _, item := range con.Exclusions.Items {
			pair, ok := item.(*nodes.List)
			if !ok || len(pair.Items) == 0 {
				break
			}
			elem, ok := pair.Items[0].(*nodes.IndexElem)
			if !ok || elem.Name == "" {
				break
			}
			keys = append(keys, elem.Name)
		}
		if len(keys) == len(con.Exclusions.Items) && len(keys) == len(cols) && keys[len(keys)-1] == cols[len(cols)-1] {
			same := true
			for i := range keys {
				same = same && slices.Contains(cols, keys[i]) && slices.Contains(keys, cols[i])
			}
			period = period || same
		}
	}
	return period
}
