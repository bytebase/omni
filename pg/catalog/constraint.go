package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Constraint represents a table constraint.
//
// pg: src/include/catalog/pg_constraint.h
type Constraint struct {
	OID            uint32
	Name           string
	Type           ConstraintType
	RelOID         uint32
	Namespace      uint32       // connamespace (schema OID)
	Columns        []int16      // key attnums
	IncludeColumns []int16      // PK/UNIQUE/EXCLUDE INCLUDE attnums
	FRelOID        uint32       // FK: referenced relation OID
	FColumns       []int16      // FK: referenced attnums
	FKUpdAction    byte         // FK: 'a'=NO ACTION, 'r'=RESTRICT, 'c'=CASCADE, 'n'=SET NULL, 'd'=SET DEFAULT
	FKDelAction    byte         // FK: same codes
	FKMatchType    byte         // FK: 's'=SIMPLE, 'f'=FULL, 'p'=PARTIAL
	Deferrable     bool         // condeferrable
	Deferred       bool         // condeferred
	Validated      bool         // convalidated
	NotEnforced    bool         // NOT conenforced: NOT ENFORCED (CHECK/FK, PostgreSQL 18)
	Period         bool         // conperiod: PK/UNIQUE ... WITHOUT OVERLAPS, or FK with PERIOD (PostgreSQL 18)
	CheckExpr      string       // CHECK: opaque expression
	CheckAnalyzed  AnalyzedExpr // CHECK: analyzed form (for Tier 2 deparse)
	IndexOID       uint32       // PK/UNIQUE/EXCLUDE: backing index OID
	ExclOps        []string     // EXCLUDE only: operator names per column
	ExclOpSchemas  []string     // EXCLUDE only: operator schema per column ("" when unqualified)
	// TriggerEnabled is the firing mode of the internal trigger that checks
	// a deferrable key (deferrableKeyTrigger), which ENABLE and DISABLE
	// TRIGGER ALL set: 0 for 'O', as it is made.
	TriggerEnabled byte

	// Inheritance/partition fields.
	// pg: src/include/catalog/pg_constraint.h lines 89-108
	ConParentID  uint32 // parent constraint OID (partitions)
	ConIsLocal   bool   // locally defined (not only inherited)
	ConInhCount  int16  // inheritance count
	ConNoInherit bool   // cannot be inherited

	// FK operator arrays.
	// pg: src/include/catalog/pg_constraint.h lines 123-145
	PFEqOp       []uint32 // FK: PK=FK equality operators
	PPEqOp       []uint32 // FK: PK=PK equality operators
	FFEqOp       []uint32 // FK: FK=FK equality operators
	FKDelSetCols []int16  // FK: subset of columns for ON DELETE SET NULL/DEFAULT

	// nameGuessed marks a NOT NULL constraint LoadMetadata named: the sync
	// records no NOT NULL constraint's name, so the server's may differ
	// (yieldGuessedName). nameChosen marks one a statement left unnamed, whose
	// name the catalog chose as PostgreSQL 18 does. A migration's ADD COLUMN
	// writes neither name where the server chooses it
	// (formatAddedColumnNotNullClause).
	nameGuessed bool
	nameChosen  bool
}

// AddConstraint adds a constraint to an existing relation, bypassing DDL text.
func (c *Catalog) AddConstraint(schemaName, tableName string, def ConstraintDef) error {
	schema, rel, err := c.findRelation(schemaName, tableName)
	if err != nil {
		return err
	}
	return c.addConstraint(schema, rel, def)
}

func validateForeignTableConstraintType(t ConstraintType) error {
	switch t {
	case ConstraintCheck:
		return nil
	case ConstraintPK:
		return &Error{Code: CodeFeatureNotSupported, Message: "PRIMARY KEY constraints are not supported on foreign tables"}
	case ConstraintUnique:
		return &Error{Code: CodeFeatureNotSupported, Message: "UNIQUE constraints are not supported on foreign tables"}
	case ConstraintFK:
		return &Error{Code: CodeFeatureNotSupported, Message: "FOREIGN KEY constraints are not supported on foreign tables"}
	case ConstraintExclude:
		return &Error{Code: CodeFeatureNotSupported, Message: "EXCLUDE constraints are not supported on foreign tables"}
	default:
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("constraints of type %c are not supported on foreign tables", t)}
	}
}

// addConstraint adds a constraint to a relation during CREATE TABLE.
func (c *Catalog) addConstraint(schema *Schema, rel *Relation, def ConstraintDef) error {
	if rel.RelKind == 'f' {
		if err := validateForeignTableConstraintType(def.Type); err != nil {
			return err
		}
	}
	switch def.Type {
	case ConstraintPK:
		return c.addPKConstraint(schema, rel, def)
	case ConstraintUnique:
		return c.addUniqueConstraint(schema, rel, def)
	case ConstraintFK:
		return c.addFKConstraint(schema, rel, def)
	case ConstraintCheck:
		return c.addCheckConstraint(rel, def)
	case ConstraintExclude:
		return c.addExcludeConstraint(schema, rel, def)
	default:
		return fmt.Errorf("unsupported constraint type %c", def.Type)
	}
}

func (c *Catalog) addPKConstraint(schema *Schema, rel *Relation, def ConstraintDef) error {
	if def.WithoutOverlaps {
		if err := c.checkWithoutOverlapsKey(rel, def); err != nil {
			return err
		}
	}
	attnums, existingIdx, err := c.resolveIndexConstraintAttnums(schema, rel, def)
	if err != nil {
		return err
	}
	if def.WithoutOverlaps && existingIdx == nil && !c.installingSnapshot {
		if err := c.checkTemporalKeyOpClasses(rel, attnums); err != nil {
			return err
		}
	}

	// Verify no existing PK on this table.
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintPK {
			reused, err := c.reusePartitionIndexConstraint(schema, rel, con, def, attnums, existingIdx)
			if reused || err != nil {
				return err
			}
			return errDuplicatePKey(rel.Name)
		}
	}

	return c.addIndexBackedConstraint(schema, rel, def, ConstraintPK, attnums, existingIdx)
}

func (c *Catalog) addUniqueConstraint(schema *Schema, rel *Relation, def ConstraintDef) error {
	if def.WithoutOverlaps {
		if err := c.checkWithoutOverlapsKey(rel, def); err != nil {
			return err
		}
	}
	attnums, existingIdx, err := c.resolveIndexConstraintAttnums(schema, rel, def)
	if err != nil {
		return err
	}
	if def.WithoutOverlaps && existingIdx == nil && !c.installingSnapshot {
		if err := c.checkTemporalKeyOpClasses(rel, attnums); err != nil {
			return err
		}
	}

	for _, con := range c.consByRel[rel.OID] {
		if con.Type != ConstraintUnique {
			continue
		}
		reused, err := c.reusePartitionIndexConstraint(schema, rel, con, def, attnums, existingIdx)
		if reused || err != nil {
			return err
		}
	}

	return c.addIndexBackedConstraint(schema, rel, def, ConstraintUnique, attnums, existingIdx)
}

func (c *Catalog) addIndexBackedConstraint(schema *Schema, rel *Relation, def ConstraintDef, typ ConstraintType, attnums []int16, existingIdx *Index) error {
	// A temporal key's index is GiST's, whatever default_index_type says.
	// pg: src/backend/parser/parse_utilcmd.c:2848 (REL_18_7) — transformIndexConstraint
	temporal := def.WithoutOverlaps && existingIdx == nil
	var includeAttnums []int16
	if existingIdx == nil && len(def.IncludeColumns) > 0 {
		// pg: src/backend/parser/parse_utilcmd.c — transformIndexConstraint
		// Checks duplicates within cstmt->including (indexIncludingParams) separately
		// from cstmt->keys (indexParams); key+INCLUDE overlap such as UNIQUE (a) INCLUDE (a)
		// is accepted by PostgreSQL 17 (see testdata/simulate.tsv:701, TestSimulation.tape:17979).
		seenInc := make(map[string]bool, len(def.IncludeColumns))
		for _, incName := range def.IncludeColumns {
			if seenInc[incName] {
				return errDuplicateColumn(incName)
			}
			seenInc[incName] = true
		}
		var err error
		includeAttnums, err = resolveKeyColumnNames(rel, def.IncludeColumns)
		if err != nil {
			return err
		}
	} else if existingIdx != nil && existingIdx.NKeyColumns > 0 && existingIdx.NKeyColumns < len(existingIdx.Columns) {
		includeAttnums = append([]int16(nil), existingIdx.Columns[existingIdx.NKeyColumns:]...)
	}
	if err := refuseSystemKeyColumns(refuseIndexSystemColumn, attnums, includeAttnums); err != nil {
		return err
	}
	if existingIdx == nil && !c.installingSnapshot {
		if err := virtualIndexRefusal(rel, slices.Concat(attnums, includeAttnums), nil, typ == ConstraintPK, true); err != nil {
			return err
		}
		// A key on a partitioned table holds every partition key column,
		// a temporal key's compared with equality.
		// pg: src/backend/commands/indexcmds.c:982 (REL_18_7) — DefineIndex
		var ops []string
		if temporal {
			ops = temporalKeyOps(len(attnums))
		}
		// The key's index takes its columns' collations.
		ix := partitionIndexKeys{attnums: attnums, ops: ops, colls: make([]uint32, len(attnums))}
		if err := c.checkPartitionIndexKeys(rel, partitionKeyConstraintType(typ == ConstraintPK, false), ix); err != nil {
			return err
		}
	}

	name := def.Name
	if name != "" {
		if err := c.checkIndexConstraintNameFree(schema, rel, name, existingIdx); err != nil {
			return err
		}
	} else {
		if existingIdx != nil {
			name = existingIdx.Name
		} else {
			allRawCols := make([]string, 0, len(def.Columns)+len(def.IncludeColumns))
			allRawCols = append(allRawCols, def.Columns...)
			allRawCols = append(allRawCols, def.IncludeColumns...)
			chosenCols := chooseIndexColumnNames(allRawCols)
			name = c.chooseConstraintAndIndexName(schema, rel, chosenCols, typ)
		}
	}

	// resolveIndexConstraintAttnums checked the tablespace of a new index.
	effectiveTablespace := c.effectiveIndexTablespace(def.IndexSpace, rel)

	isPrimary := typ == ConstraintPK
	if isPrimary && c.release.notNullConstraints && !c.installingSnapshot {
		// A key column's not-null constraint must be inheritable and valid.
		// A snapshot's key is installed after its table, whose constraint
		// may since have been made NO INHERIT (ALTER CONSTRAINT), which
		// PostgreSQL takes.
		// pg: src/backend/commands/tablecmds.c — verifyNotNullPKCompatible (PG 18)
		for _, attnum := range attnums {
			if nn := c.findNotNullConstraint(rel, attnum); nn != nil && (nn.ConNoInherit || !nn.Validated) {
				return &Error{
					Code:    CodeObjectNotInPrerequisiteState,
					Message: fmt.Sprintf("cannot create primary key on column %q", rel.Columns[attnum-1].Name),
				}
			}
		}
	}

	conOID := c.oidGen.Next()

	if isPrimary {
		for _, attnum := range attnums {
			rel.Columns[attnum-1].NotNull = true
		}
	}

	idx := existingIdx
	if idx == nil {
		idxName := name
		if idxName == "" {
			idxName = generateIndexName(rel.Name, def.Columns, isPrimary)
		}
		allAttnums := make([]int16, 0, len(attnums)+len(includeAttnums))
		allAttnums = append(allAttnums, attnums...)
		allAttnums = append(allAttnums, includeAttnums...)
		accessMethod := "btree"
		if temporal {
			accessMethod = "gist"
		}
		idx = c.createIndexInternal(schema, rel, idxName, allAttnums, len(attnums), accessMethod, true, isPrimary, conOID)
		if temporal {
			c.recordTemporalKeyOpClassDependencies(rel, idx, attnums)
		}
		idx.Tablespace = normalizeTablespace(effectiveTablespace)
		idx.NullsNotDistinct = def.NullsNotDistinct
		idx.Options = relOptionStrings(def.Options)
	} else {
		idx.IsUnique = true
		idx.IsPrimary = isPrimary
		idx.ConstraintOID = conOID
		if err := c.renameAttachedIndex(schema, idx, name); err != nil {
			return err
		}
	}

	con := &Constraint{
		OID:            conOID,
		Name:           name,
		Type:           typ,
		RelOID:         rel.OID,
		Namespace:      schema.OID,
		Columns:        attnums,
		IncludeColumns: includeAttnums,
		IndexOID:       idx.OID,
		Deferrable:     def.Deferrable,
		Deferred:       def.Deferred,
		Validated:      true,
		ConIsLocal:     true,
		Period:         temporal,
	}

	c.registerConstraint(rel.OID, con)
	// Constraint depends on owning relation columns (auto-dropped).
	// pg: pg_constraint.c — CreateConstraintEntry lines 254-268
	for _, attnum := range attnums {
		c.recordDependency('c', con.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
	}
	for _, attnum := range includeAttnums {
		c.recordDependency('c', con.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
	}
	// Index depends on its constraint (internal).
	c.recordDependency('i', idx.OID, 0, 'c', con.OID, 0, DepInternal)

	// A key column without a PostgreSQL 18 not-null constraint takes one; a
	// constraint it has, its own or inherited, stays as it is. CREATE TABLE
	// and ALTER TABLE make them before the key (addCreateTableNotNulls,
	// primaryKeyNotNulls), so this serves the other ways a key is added.
	if isPrimary && !c.deferImplicitNotNull {
		for _, attnum := range attnums {
			if c.findNotNullConstraint(rel, attnum) == nil {
				_ = c.ensureNotNullConstraint(schema, rel, rel.Columns[attnum-1], "")
			}
		}
	}

	return nil
}

func (c *Catalog) resolveIndexConstraintAttnums(schema *Schema, rel *Relation, def ConstraintDef) ([]int16, *Index, error) {
	if def.IndexName == "" {
		seen := make(map[string]bool, len(def.Columns))
		for _, name := range def.Columns {
			if seen[name] {
				return nil, nil, errDuplicateColumn(name)
			}
			seen[name] = true
		}
		// A primary key's columns are found first: transformIndexConstraint
		// queues SET NOT NULL on each, and that pass runs before DefineIndex.
		// pg: src/backend/parser/parse_utilcmd.c:2577 (REL_17_12) — transformIndexConstraint
		var attnums []int16
		if def.Type == ConstraintPK {
			var err error
			if attnums, err = resolveKeyColumnNames(rel, def.Columns); err != nil {
				return nil, nil, err
			}
			if err := refuseSystemKeyColumns(refuseAlterSystemColumn, attnums); err != nil {
				return nil, nil, err
			}
		}
		// DefineIndex counts the columns and checks the tablespace and the
		// storage parameters before ComputeIndexAttrs resolves the key
		// columns and before index_check_primary_key refuses a second primary
		// key: ALTER TABLE a ADD PRIMARY KEY(a) WITH (a) on a table with one
		// is 22023.
		// pg: src/backend/commands/indexcmds.c:663 (REL_18_7) — DefineIndex
		// pg: src/backend/commands/indexcmds.c:776 (REL_17_12) — DefineIndex
		// pg: src/backend/commands/indexcmds.c:903 (REL_17_12) — DefineIndex
		if err := checkIndexColumnCount(len(def.Columns) + len(def.IncludeColumns)); err != nil {
			return nil, nil, err
		}
		if err := c.checkIndexTablespace(c.effectiveIndexTablespace(def.IndexSpace, rel), rel); err != nil {
			return nil, nil, err
		}
		accessMethod := "btree"
		if def.WithoutOverlaps {
			accessMethod = "gist"
		}
		if err := c.validateRelOptions(def.Options, 'i', accessMethod); err != nil {
			return nil, nil, err
		}
		if attnums == nil {
			var err error
			if attnums, err = resolveKeyColumnNames(rel, def.Columns); err != nil {
				return nil, nil, err
			}
		}
		// Each key column takes its type's default btree class.
		// pg: src/backend/commands/indexcmds.c — ComputeIndexAttrs, ResolveOpClass (GetDefaultOpClass)
		if am := c.accessMethodByName[accessMethod]; am != nil && accessMethod == "btree" {
			for _, attnum := range attnums {
				if attnum <= 0 || int(attnum) > len(rel.Columns) {
					continue
				}
				if typ := rel.Columns[attnum-1].TypeOID; !c.hasDefaultOpClass(typ, am) {
					return nil, nil, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf(
						"data type %s has no default operator class for access method %q", c.formatType(typ, -1), am.Name)}
				}
			}
		}
		return attnums, nil, nil
	}

	idx, err := c.usingIndex(schema, rel, def.IndexName)
	if err != nil {
		return nil, nil, err
	}
	if !c.installingSnapshot {
		// pg: src/backend/commands/tablecmds.c:10366 (REL_18_7) — ATExecAddIndexConstraint
		if rel.RelKind == 'p' {
			return nil, nil, &Error{Code: CodeFeatureNotSupported,
				Message: "ALTER TABLE / ADD CONSTRAINT USING INDEX is not supported on partitioned tables"}
		}
		// pg: src/backend/catalog/index.c:235 (REL_16_16) — index_check_primary_key
		if def.Type == ConstraintPK && idx.NullsNotDistinct && c.release.primaryKeyRefusesNullsNotDistinct {
			return nil, nil, &Error{Code: CodeInvalidTableDefinition, Message: "primary keys cannot use NULLS NOT DISTINCT indexes"}
		}
	}
	attnums := indexConstraintAttnums(idx)
	if len(attnums) == 0 {
		return nil, nil, errInvalidParameterValue("constraint index must specify at least one column")
	}
	return attnums, idx, nil
}

// usingIndex finds the index a key or unique constraint USING INDEX names,
// in the table's schema, and refuses one that cannot back the constraint as
// it stands: one that backs a constraint already, or another table's, or
// one that is not unique, has an expression or a predicate, is not a btree,
// or orders, collates or compares a key column other than its column's
// default way. A snapshot installs the index's own constraint.
//
// pg: src/backend/parser/parse_utilcmd.c:2412 (REL_18_7) — transformIndexConstraint
func (c *Catalog) usingIndex(schema *Schema, rel *Relation, name string) (*Index, error) {
	idx, err := c.findNamedIndex(schema, name)
	if err != nil {
		return nil, err
	}
	if c.installingSnapshot {
		return idx, nil
	}
	if idx.ConstraintOID != 0 {
		return nil, &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("index %q is already associated with a constraint", name)}
	}
	if idx.RelOID != rel.OID {
		return nil, &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("index %q does not belong to table %q", name, rel.Name)}
	}
	if !c.partitionedIndexValid(rel, idx) {
		return nil, &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("index %q is not valid", name)}
	}
	if !idx.IsUnique {
		return nil, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not a unique index", name)}
	}
	if len(idx.Exprs) > 0 || slices.Contains(idx.Columns, 0) {
		return nil, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("index %q contains expressions", name)}
	}
	if idx.WhereClause != "" {
		return nil, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is a partial index", name)}
	}
	if idx.AccessMethod != "" && idx.AccessMethod != "btree" {
		return nil, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("index %q is not a btree", name)}
	}
	nKey := indexKeyCount(idx)
	am := c.accessMethodByName["btree"]
	named := c.indexOpClassRefs(rel, idx.Columns, nKey, idx.OpClasses)
	defaults := c.indexOpClassRefs(rel, idx.Columns, nKey, nil)
	for i := range nKey {
		sorted := i < len(idx.IndOption) && idx.IndOption[i] != 0
		options := i < len(idx.OpClassOptions) && idx.OpClassOptions[i] != ""
		collated := c.release.usingIndexChecksCollation && indexKeyCollation(rel, idx, i) != indexKeyCollation(rel, &Index{Columns: idx.Columns}, i)
		opClass := i < len(idx.OpClasses) && idx.OpClasses[i] != "" && !c.isDefaultBtreeOpClass(named[i], defaults[i], am)
		if sorted || options || collated || opClass {
			return nil, &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("index %q column number %d does not have default sorting behavior", name, i+1)}
		}
	}
	return idx, nil
}

// partitionedIndexValid reports whether an index of rel is valid
// (indisvalid). An index of a partitioned table made ON ONLY while the table
// has partitions is not, until an index of each partition is attached to it
// (validatePartitionedIndex); every other index the catalog holds is.
//
// pg: src/backend/commands/indexcmds.c — DefineIndex (INDEX_CREATE_INVALID)
// pg: src/backend/commands/tablecmds.c — validatePartitionedIndex
func (c *Catalog) partitionedIndexValid(rel *Relation, idx *Index) bool {
	if rel.RelKind != 'p' {
		return true
	}
	for _, partOID := range c.findPartitionChildRelations(rel.OID) {
		part := c.relationByOID[partOID]
		if part == nil {
			continue
		}
		var attached *Index
		for _, child := range c.indexesByRel[partOID] {
			if child.ParentIndexOID == idx.OID {
				attached = child
				break
			}
		}
		if attached == nil || !c.partitionedIndexValid(part, attached) {
			return false
		}
	}
	return true
}

// isDefaultBtreeOpClass reports whether the operator class an index column
// names is the default btree class of its column's type, which dflt (the
// column's reference with no class named) resolves to.
//
// pg: src/backend/commands/indexcmds.c — GetDefaultOpClass
func (c *Catalog) isDefaultBtreeOpClass(named, dflt opClassRef, am *AccessMethod) bool {
	if am == nil {
		return false
	}
	if oid := c.resolveOpClassOID(named, am.OID); oid != 0 {
		return oid == c.resolveOpClassOID(dflt, am.OID)
	}
	if c.resolveOpClassOID(dflt, am.OID) != 0 || named.schema != "" && named.schema != "pg_catalog" {
		return false
	}
	// A built-in type's default btree class is the one of its type that
	// pg_opclass does not mark otherwise.
	switch named.name {
	case "text_pattern_ops", "varchar_ops", "varchar_pattern_ops", "bpchar_pattern_ops", "cidr_ops", "record_image_ops":
		return false
	}
	return true
}

func indexConstraintAttnums(idx *Index) []int16 {
	if idx == nil {
		return nil
	}
	n := idx.NKeyColumns
	if n <= 0 || n > len(idx.Columns) {
		n = len(idx.Columns)
	}
	out := make([]int16, n)
	copy(out, idx.Columns[:n])
	return out
}

// reusePartitionIndexConstraint lets a snapshot name a partition's key: the
// key the partition took from its parent takes the name the snapshot gives
// it, where PostgreSQL refuses a second primary key (42P16) and adds a second
// unique constraint.
func (c *Catalog) reusePartitionIndexConstraint(schema *Schema, rel *Relation, con *Constraint, def ConstraintDef, attnums []int16, existingIdx *Index) (bool, error) {
	if !c.installingSnapshot || rel.PartitionOf == 0 || con.ConParentID == 0 {
		return false, nil
	}
	if !sameAttnums(con.Columns, attnums) || con.Period != (def.WithoutOverlaps && existingIdx == nil) {
		return false, nil
	}
	if existingIdx != nil && con.IndexOID != existingIdx.OID {
		return false, nil
	}

	name := def.Name
	if name == "" && existingIdx != nil {
		name = existingIdx.Name
	}
	if name != "" {
		for _, existing := range c.consByRel[rel.OID] {
			if existing.OID != con.OID && existing.Name == name {
				return true, errDuplicateObject("constraint", name)
			}
		}
		con.Name = name
	}
	con.Validated = true

	if con.IndexOID != 0 {
		idx := c.indexes[con.IndexOID]
		if idx != nil {
			idx.IsPrimary = con.Type == ConstraintPK
			idx.IsUnique = true
			idx.ConstraintOID = con.OID

			idxName := name
			if idxName != "" {
				if err := c.renameAttachedIndex(schema, idx, idxName); err != nil {
					return true, err
				}
			}
		}
	}

	// The cloned partition PK already enforced this in the normal path, but
	// keep the invariant here for partitions loaded from partial metadata.
	for _, attnum := range attnums {
		if int(attnum) > 0 && int(attnum) <= len(rel.Columns) {
			rel.Columns[attnum-1].NotNull = true
			_ = c.ensureNotNullConstraintWithInh(schema, rel, rel.Columns[attnum-1], "", false, 1)
		}
	}

	return true, nil
}

func (c *Catalog) renameAttachedIndex(schema *Schema, idx *Index, name string) error {
	if idx == nil || name == "" || idx.Name == name {
		return nil
	}
	if existing := schema.Indexes[name]; existing != nil && existing.OID != idx.OID {
		return errDuplicateObject("index", name)
	}
	delete(schema.Indexes, idx.Name)
	idx.Name = name
	schema.Indexes[idx.Name] = idx
	return nil
}

func sameAttnums(a, b []int16) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// foreignKeyPersistenceRefusal returns why a table of persistence rel may not
// reference one of persistence ref, or "" when it may.
func foreignKeyPersistenceRefusal(rel, ref byte) string {
	switch rel {
	case 't':
		if ref != 't' {
			return "constraints on temporary tables may reference only temporary tables"
		}
	case 'u':
		if ref == 't' {
			return "constraints on unlogged tables may reference only permanent or unlogged tables"
		}
	default:
		if ref == 't' || ref == 'u' {
			return "constraints on permanent tables may reference only permanent tables"
		}
	}
	return ""
}

// resolveForeignKeyColumns resolves a foreign key's column list on rel,
// which holds at most INDEX_MAX_KEYS columns: the first past them is refused
// once it is found.
//
// pg: src/backend/commands/tablecmds.c — transformColumnNameList
func (c *Catalog) resolveForeignKeyColumns(rel *Relation, names []string) ([]int16, error) {
	if len(names) > INDEX_MAX_KEYS {
		if _, err := c.resolveColumnNames(rel, names[:INDEX_MAX_KEYS+1], refuseForeignKeySystemColumn); err != nil {
			return nil, err
		}
		return nil, &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("cannot have more than %d keys in a foreign key", INDEX_MAX_KEYS)}
	}
	return c.resolveColumnNames(rel, names, refuseForeignKeySystemColumn)
}

// foreignKeyDeleteSetColumns returns the columns of an ON DELETE SET NULL
// or SET DEFAULT column list, each once in the order first named, as
// confdelsetcols keeps them, and refuses one rel lacks or one not in the
// foreign key.
//
// pg: src/backend/commands/tablecmds.c — ATAddForeignKeyConstraint, validateFkOnDeleteSetColumns
func (c *Catalog) foreignKeyDeleteSetColumns(rel *Relation, names []string, keys []int16) ([]int16, error) {
	if len(names) == 0 || c.installingSnapshot {
		return nil, nil
	}
	attnums, err := c.resolveForeignKeyColumns(rel, names)
	if err != nil {
		return nil, err
	}
	var out []int16
	for i, attnum := range attnums {
		if !slices.Contains(keys, attnum) {
			return nil, &Error{Code: CodeInvalidColumnReference,
				Message: fmt.Sprintf("column %q referenced in ON DELETE SET action must be part of foreign key", names[i])}
		}
		if !slices.Contains(out, attnum) {
			out = append(out, attnum)
		}
	}
	return out, nil
}

func (c *Catalog) addFKConstraint(schema *Schema, rel *Relation, def ConstraintDef) error {
	// A name the statement gives is the table's only constraint of it, a
	// partition's copy of its parent's foreign key's among them. It is
	// checked before the foreign key is read.
	// pg: src/backend/commands/tablecmds.c:10468 (REL_18_7) — ATExecAddConstraint
	if def.Name != "" {
		if err := c.checkExplicitConstraintNameFree(rel.OID, def.Name); err != nil {
			return err
		}
	}

	// Find referenced table, which must be a table. A system catalog is a
	// table, which no foreign key may reference.
	// pg: src/backend/commands/tablecmds.c:10728 (REL_18_7) — ATAddForeignKeyConstraint
	if c.protectedSystemCatalog(def.RefSchema, def.RefTable) {
		return errSystemCatalog(def.RefTable)
	}
	_, refRel, err := c.findRelation(def.RefSchema, def.RefTable)
	if err != nil {
		return err
	}
	if !c.installingSnapshot {
		// pg: src/backend/access/table/table.c — table_openrv
		if refRel.RelKind == 'c' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("cannot open relation %q\nDetail: This operation is not supported for composite types.", refRel.Name)}
		}
		if refRel.RelKind != 'r' && refRel.RelKind != 'p' {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("referenced relation %q is not a table", refRel.Name)}
		}
	}

	// A permanent table references only permanent tables, an unlogged one
	// no temporary table, and a temporary one only temporary tables.
	// pg: src/backend/commands/tablecmds.c — ATAddForeignKeyConstraint (persistence check)
	if msg := foreignKeyPersistenceRefusal(rel.Persistence, refRel.Persistence); msg != "" {
		return &Error{Code: CodeInvalidTableDefinition, Message: msg}
	}

	// Resolve local columns, then the columns ON DELETE SET names among
	// them.
	localAttnums, err := c.resolveForeignKeyColumns(rel, def.Columns)
	if err != nil {
		return err
	}
	delSetCols, err := c.foreignKeyDeleteSetColumns(rel, def.DeleteSetColumns, localAttnums)
	if err != nil {
		return err
	}

	// A foreign key that uses PERIOD, PostgreSQL 18's temporal one, uses it on
	// both sides, and only one that does references a temporal key.
	// pg: src/backend/commands/tablecmds.c:10810 (REL_18_7) — ATAddForeignKeyConstraint
	if c.installingSnapshot && !def.FKWithPeriod && !def.PKWithPeriod && c.snapshotPeriodFK(refRel, def) {
		def.FKWithPeriod, def.PKWithPeriod = true, true
	}
	withPeriod := def.FKWithPeriod || def.PKWithPeriod
	if withPeriod && !def.FKWithPeriod {
		return errInvalidFK("foreign key uses PERIOD on the referenced table but not the referencing table")
	}

	// Resolve referenced columns (or use PK if RefColumns empty). refIdxOID is
	// the index the key references and depends on.
	var refAttnums []int16
	var periodIdx *Index
	var refIdxOID uint32
	if len(def.RefColumns) == 0 {
		// Find PK of referenced table; its index is the key's target, as
		// transformFkeyGetPrimaryKey takes it, which refuses a deferrable one.
		// pg: src/backend/commands/tablecmds.c:14068 (REL_18_7) — transformFkeyGetPrimaryKey
		pk := c.findPKConstraint(refRel.OID)
		if pk == nil {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("there is no primary key for referenced table %q", def.RefTable)}
		}
		if pk.Deferrable && !c.installingSnapshot {
			return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("cannot use a deferrable primary key for referenced table %q", refRel.Name)}
		}
		refAttnums = pk.Columns
		refIdxOID = pk.IndexOID
		if pk.Period && !def.FKWithPeriod && !c.installingSnapshot {
			return errInvalidFK("foreign key uses PERIOD on the referenced table but not the referencing table")
		}
		if withPeriod {
			periodIdx = c.indexes[pk.IndexOID]
		} else if len(localAttnums) != len(refAttnums) {
			return errInvalidFK("number of referencing and referenced columns for foreign key disagree")
		}
	} else {
		refAttnums, err = c.resolveForeignKeyColumns(refRel, def.RefColumns)
		if err != nil {
			return err
		}
		if withPeriod {
			if !def.PKWithPeriod {
				return errInvalidFK("foreign key uses PERIOD on the referencing table but not the referenced table")
			}
			if periodIdx, err = c.lookupPeriodFKIndex(refRel, refAttnums); err != nil {
				return err
			}
			refIdxOID = periodIdx.OID
		} else if len(localAttnums) != len(refAttnums) {
			return errInvalidFK("number of referencing and referenced columns for foreign key disagree")
		}
	}

	if !withPeriod && len(def.RefColumns) > 0 {
		// Verify PK/UNIQUE constraint or non-partial unique index on referenced columns.
		// pg: src/backend/commands/tablecmds.c — transformFkeyCheckAttrs
		// PostgreSQL accepts a unique index as a FK referential target even when
		// no explicit UNIQUE constraint exists. pg_dump relies on this and emits
		// CREATE UNIQUE INDEX as a separate statement after CREATE TABLE.
		refIdxOID = c.lookupFKSupportingIndex(refRel.OID, refAttnums)
		if !c.installingSnapshot {
			idx, err := c.lookupFKTargetIndex(refRel, refAttnums)
			if err != nil {
				return err
			}
			refIdxOID = idx.OID
		}
		if refIdxOID == 0 {
			return errInvalidFK(fmt.Sprintf("there is no unique constraint matching given keys for referenced table %q", def.RefTable))
		}
		// A temporal key's index is unique too, and a foreign key that
		// finds it must use PERIOD.
		// pg: src/backend/commands/tablecmds.c:10865 (REL_18_7) — ATAddForeignKeyConstraint
		// A snapshot holds what its server took.
		if c.isExclusionIndex(c.indexes[refIdxOID]) && !c.installingSnapshot {
			return errInvalidFK("foreign key must use PERIOD when referencing a primary key using WITHOUT OVERLAPS")
		}
	}

	// The key's actions cannot write a generated referencing column, and
	// PostgreSQL 18 takes no foreign key on a virtual one.
	// pg: src/backend/commands/tablecmds.c:10879 (REL_18_7) — ATAddForeignKeyConstraint
	for _, attnum := range localAttnums {
		generated := rel.Columns[attnum-1].Generated
		if generated != 0 {
			switch def.FKUpdAction {
			case 'n', 'd', 'c':
				return &Error{Code: CodeSyntaxError, Message: "invalid ON UPDATE action for foreign key constraint containing generated column"}
			}
			switch def.FKDelAction {
			case 'n', 'd':
				return &Error{Code: CodeSyntaxError, Message: "invalid ON DELETE action for foreign key constraint containing generated column"}
			}
		}
		if generated == 'v' {
			return &Error{Code: CodeFeatureNotSupported, Message: "foreign key constraints on virtual generated columns are not supported"}
		}
	}

	if withPeriod {
		if err := c.checkPeriodFK(rel, refRel, def, localAttnums, refAttnums, periodIdx); err != nil {
			return err
		}
	}

	// Verify type compatibility; checkPeriodFK compared a temporal key's
	// pairs with the key's operator classes. From 18 a pair whose collations
	// differ refuses a nondeterministic one, by which equality would not mean
	// the same on both columns.
	// pg: src/backend/commands/tablecmds.c:11104 (REL_18_7) — ATAddForeignKeyConstraint
	for i := range localAttnums {
		localCol := rel.Columns[localAttnums[i]-1]
		refCol := refRel.Columns[refAttnums[i]-1]
		if c.release.foreignKeyCollationsChecked && (withPeriod || c.findFKEqOp(refCol.TypeOID, localCol.TypeOID) != 0) &&
			localCol.Collation != refCol.Collation && localCol.Collation != 0 && refCol.Collation != 0 &&
			(c.nondeterministicCollation(localCol.Collation) || c.nondeterministicCollation(refCol.Collation)) {
			name := def.Name
			if name == "" {
				name = c.chooseFKConstraintName(rel, def.Columns)
			}
			return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("foreign key constraint %q cannot be implemented", name)}
		}
		if withPeriod {
			continue
		}
		if c.findFKEqOp(refCol.TypeOID, localCol.TypeOID) == 0 {
			localType := c.typeByOID[localCol.TypeOID]
			refType := c.typeByOID[refCol.TypeOID]
			localName := "unknown"
			refName := "unknown"
			if localType != nil {
				localName = localType.TypeName
			}
			if refType != nil {
				refName = refType.TypeName
			}
			return errDatatypeMismatch(fmt.Sprintf(
				"foreign key constraint %q: column %q is type %s but references column %q of type %s",
				def.Name, rel.Columns[localAttnums[i]-1].Name, localName,
				refRel.Columns[refAttnums[i]-1].Name, refName,
			))
		}
	}

	name := def.Name
	if name == "" {
		name = c.chooseFKConstraintName(rel, def.Columns)
	}

	// Normalize FK action/match defaults.
	fkUpd := def.FKUpdAction
	if fkUpd == 0 {
		fkUpd = 'a'
	}
	fkDel := def.FKDelAction
	if fkDel == 0 {
		fkDel = 'a'
	}
	fkMatch := def.FKMatchType
	if fkMatch == 0 {
		fkMatch = 's'
	}

	// Build FK equality operator arrays.
	// pg: src/backend/commands/tablecmds.c — ATAddForeignKeyConstraint
	var pfEqOp, ppEqOp, ffEqOp []uint32
	for i := range localAttnums {
		localCol := rel.Columns[localAttnums[i]-1]
		refCol := refRel.Columns[refAttnums[i]-1]
		pfOp := c.findFKEqOp(refCol.TypeOID, localCol.TypeOID)
		ppOp := c.findEqualityOp(refCol.TypeOID, refCol.TypeOID)
		ffOp := c.findEqualityOp(localCol.TypeOID, localCol.TypeOID)
		if withPeriod && i == len(localAttnums)-1 {
			// A temporal foreign key compares its period with &&.
			overlaps := c.resolveVisibleOperatorOID("&&", refCol.TypeOID, refCol.TypeOID)
			pfOp, ppOp, ffOp = overlaps, overlaps, overlaps
		}
		pfEqOp = append(pfEqOp, pfOp)
		ppEqOp = append(ppEqOp, ppOp)
		ffEqOp = append(ffEqOp, ffOp)
	}

	con := &Constraint{
		OID:         c.oidGen.Next(),
		Name:        name,
		Type:        ConstraintFK,
		RelOID:      rel.OID,
		Namespace:   schema.OID,
		Columns:     localAttnums,
		FRelOID:     refRel.OID,
		FColumns:    refAttnums,
		FKUpdAction: fkUpd,
		FKDelAction: fkDel,
		FKMatchType: fkMatch,
		Deferrable:  def.Deferrable,
		Deferred:    def.Deferred,
		// pg: src/backend/parser/gram.y — processCASbits: a NOT ENFORCED
		// constraint is not valid either.
		Validated:    !def.SkipValidation && !def.NotEnforced,
		NotEnforced:  def.NotEnforced,
		ConIsLocal:   true,
		Period:       withPeriod,
		PFEqOp:       pfEqOp,
		PPEqOp:       ppEqOp,
		FFEqOp:       ffEqOp,
		FKDelSetCols: delSetCols,
	}

	c.registerConstraint(rel.OID, con)
	// pg: pg_constraint.c — CreateConstraintEntry: local columns
	for _, attnum := range localAttnums {
		c.recordDependency('c', con.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
	}
	// FK depends on referenced table columns (normal dep: blocks DROP without CASCADE).
	// pg: pg_constraint.c — CreateConstraintEntry: FK referenced columns
	for _, attnum := range refAttnums {
		c.recordDependency('c', con.OID, 0, 'r', refRel.OID, int32(attnum), DepNormal)
	}

	// FK depends on the supporting unique/PK index of the referenced table.
	// pg: src/backend/commands/tablecmds.c — ATAddForeignKeyConstraint
	if refIdxOID != 0 {
		c.recordDependency('c', con.OID, 0, 'r', refIdxOID, 0, DepNormal)
	}
	seenFKOp := map[uint32]bool{}
	for _, opGroups := range [][]uint32{pfEqOp, ppEqOp, ffEqOp} {
		for _, opOID := range opGroups {
			if opOID >= FirstNormalObjectId && !seenFKOp[opOID] {
				seenFKOp[opOID] = true
				c.recordDependency('c', con.OID, 0, 'O', opOID, 0, DepNormal)
			}
		}
	}

	return nil
}

// checkCheckConstraintMerge refuses to merge the CHECK def into existing,
// rel's constraint of its name. Only a CHECK of the same expression merges,
// and a local one only into a constraint that is purely inherited. A
// NO INHERIT constraint takes no parent's, an inherited one turns no
// NO INHERIT, a valid one merges into no NOT VALID one, and an enforced one
// inherited into no NOT ENFORCED one, nor a NOT ENFORCED local one into an
// enforced one.
//
// pg: src/backend/catalog/heap.c — MergeWithExistingConstraint
func (c *Catalog) checkCheckConstraintMerge(rel *Relation, existing *Constraint, def ConstraintDef, analyzed AnalyzedExpr) error {
	name := existing.Name
	found := false
	if existing.Type == ConstraintCheck {
		expr := def.CheckExpr
		if analyzed != nil {
			expr = c.DeparseExpr(analyzed, []*RangeTableEntry{c.buildRelationRTE(rel)}, false)
		}
		// PostgreSQL compares the trees, where a constant is its value:
		// ts >= '2024-01-01' merges with ts >= '2024-01-01 00:00:00'.
		// pg: src/backend/catalog/heap.c — MergeWithExistingConstraint (equal(expr, stringToNode(conbin)))
		if expr == existing.CheckExpr {
			found = true
		} else if a, b := c.checkTreeForMerge(rel, analyzed, def.CheckExpr), c.checkTreeForMerge(rel, existing.CheckAnalyzed, existing.CheckExpr); a != nil && b != nil {
			found = c.storedExprsMatch(rel, a, rel, b)
		}
	}
	allowMerge := def.Inherited || !existing.ConIsLocal
	if !found || !allowMerge {
		return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("constraint %q for relation %q already exists", name, rel.Name)}
	}
	if existing.ConNoInherit {
		return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with non-inherited constraint on relation %q", name, rel.Name))
	}
	if existing.ConInhCount > 0 && def.NoInherit {
		return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with inherited constraint on relation %q", name, rel.Name))
	}
	if !def.SkipValidation && !def.NotEnforced && !existing.NotEnforced && !existing.Validated {
		return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with NOT VALID constraint on relation %q", name, rel.Name))
	}
	if def.Inherited && !def.NotEnforced && existing.NotEnforced || !def.Inherited && def.NotEnforced && !existing.NotEnforced {
		return errInvalidObjectDefinition(fmt.Sprintf("constraint %q conflicts with NOT ENFORCED constraint on relation %q", name, rel.Name))
	}
	return nil
}

// checkTreeForMerge returns the analyzed CHECK expression a merge compares:
// analyzed when the catalog has it, or else its text analyzed against rel,
// as an inherited copy CREATE TABLE makes holds its parent's text alone.
// Text that does not analyze gives nil, and the merge compares texts only.
func (c *Catalog) checkTreeForMerge(rel *Relation, analyzed AnalyzedExpr, text string) AnalyzedExpr {
	if analyzed != nil || text == "" {
		return analyzed
	}
	raw := parseCheckExpr(text)
	if raw == nil {
		return nil
	}
	a, err := c.analyzeUtilityExpr(raw, clauseCheck, rel, true)
	if err != nil {
		return nil
	}
	return a
}

func (c *Catalog) addCheckConstraint(rel *Relation, def ConstraintDef) error {
	// Analyze the CHECK expression if we have the raw AST node.
	// pg: src/backend/commands/tablecmds.c — cookConstraint (CHECK analysis)
	var analyzed AnalyzedExpr
	var read []AnalyzedExpr // what a CHECK kept as written reads
	if def.RawCheckExpr != nil {
		a, err := c.analyzeUtilityExpr(def.RawCheckExpr, clauseCheck, rel, true)
		if err != nil {
			if c.unknownOnSnapshot(err) {
				if read, err = c.writtenReads(def.RawCheckExpr, func(n nodes.Node) (AnalyzedExpr, error) {
					return c.analyzeUtilityExpr(n, clauseCheck, rel, true)
				}); err != nil {
					return err
				}
				def.CheckExpr = cmp.Or(def.CheckExpr, c.writtenText(def.RawCheckExpr))
			} else if !c.installingSnapshot {
				return err
			}
		} else if a != nil {
			coerced, cerr := c.coerceToBoolean(a, "CHECK")
			if cerr != nil {
				if !c.installingSnapshot {
					return cerr
				}
			} else {
				analyzed = coerced
			}
		}
	}

	// Extract referenced columns for conkey tracking: the columns the
	// analyzed expression reads, or a text scan when there is none.
	// pg: src/backend/catalog/heap.c — StoreRelCheck (pull_var_clause)
	var cols []int16
	switch {
	case analyzed != nil:
		cols = c.exprColumns(analyzed, rel.OID)
	case read != nil:
		for _, v := range read {
			for _, attnum := range c.exprColumns(v, rel.OID) {
				if !slices.Contains(cols, attnum) {
					cols = append(cols, attnum)
				}
			}
		}
	default:
		cols = extractCheckExprColumns(rel, def.CheckExpr)
	}

	// pg: src/backend/catalog/heap.c — ChooseConstraintName
	// PG includes column name when exactly one column is referenced:
	//   1 column: {table}_{col}_check
	//   0 or 2+ columns: {table}_check
	// With numeric suffix for uniqueness: _check, _check1, _check2, etc.
	name := def.Name
	if name != "" {
		if err := c.checkNotNullConstraintNameFree(rel.OID, name); err != nil {
			return err
		}
		// A CHECK of a name the table holds merges with it when either is
		// inherited: an inherited copy counts one more parent, and a local
		// declaration makes an inherited constraint the table's own too.
		// Any other constraint of the name refuses it.
		// pg: src/backend/catalog/heap.c — AddRelationNewConstraints, MergeWithExistingConstraint
		for _, existing := range c.consByRel[rel.OID] {
			if existing.Name != name {
				continue
			}
			if c.installingSnapshot {
				if existing.Type != ConstraintCheck {
					continue
				}
			} else if err := c.checkCheckConstraintMerge(rel, existing, def, analyzed); err != nil {
				return err
			}
			// A partition's constraint has its one parent and is never
			// its own.
			switch {
			case rel.PartitionOf != 0:
				existing.ConInhCount = 1
				existing.ConIsLocal = false
			case def.Inherited:
				existing.ConInhCount++
			default:
				existing.ConIsLocal = true
			}
			if !def.NotEnforced && existing.NotEnforced {
				existing.NotEnforced = false
				existing.Validated = true
			}
			return nil
		}
	} else {
		baseName := rel.Name + "_check"
		if len(cols) == 1 {
			// Find the single referenced column name.
			for _, col := range rel.Columns {
				if col.AttNum == cols[0] {
					baseName = rel.Name + "_" + col.Name + "_check"
					break
				}
			}
		}
		name = baseName
		// Deduplicate: check for existing constraints with the same name.
		for suffix := 1; ; suffix++ {
			conflict := false
			for _, con := range c.consByRel[rel.OID] {
				if con.Name == name {
					conflict = true
					break
				}
			}
			if !conflict {
				break
			}
			name = fmt.Sprintf("%s%d", baseName, suffix)
		}
	}

	// A partitioned table holds no rows, so a NO INHERIT CHECK would check
	// none.
	// pg: src/backend/catalog/heap.c:2549 (REL_18_7) — StoreRelCheck
	if def.NoInherit && rel.RelKind == 'p' && !c.installingSnapshot {
		return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf("cannot add NO INHERIT constraint to partitioned table %q", rel.Name)}
	}
	con := &Constraint{
		OID:       c.oidGen.Next(),
		Name:      name,
		Type:      ConstraintCheck,
		RelOID:    rel.OID,
		CheckExpr: def.CheckExpr,
		Columns:   cols,
		// A NOT ENFORCED constraint is not valid either.
		Validated:   !def.SkipValidation && !def.NotEnforced,
		NotEnforced: def.NotEnforced,
		ConIsLocal:  !def.Inherited,
		// pg: src/backend/catalog/heap.c — StoreRelCheck (is_no_inherit)
		ConNoInherit: def.NoInherit,
	}
	if def.Inherited {
		con.ConInhCount = 1
	}

	if analyzed != nil {
		if err := c.checkExprReferences(analyzed); err != nil {
			return err
		}
		con.CheckAnalyzed = analyzed
		rte := c.buildRelationRTE(rel)
		con.CheckExpr = c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
	}

	c.registerConstraint(rel.OID, con)

	// pg: src/backend/catalog/pg_constraint.c — CreateConstraintEntry lines 254-268
	if len(con.Columns) > 0 {
		for _, attnum := range con.Columns {
			c.recordDependency('c', con.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
		}
	} else {
		c.recordDependency('c', con.OID, 0, 'r', rel.OID, 0, DepAuto)
	}

	// pg: src/backend/catalog/pg_constraint.c:368-376
	// Lines 374-376: recordDependencyOnSingleRelExpr records deps on objects
	// in the CHECK expression. Column refs to the same relation use selfBehavior
	// (DepNormal); external refs (functions, operators) also use DepNormal.
	if con.CheckAnalyzed != nil {
		c.recordDependencyOnSingleRelExpr('c', con.OID, con.CheckAnalyzed, rel.OID,
			DepNormal, DepNormal)
	}
	for _, e := range read {
		c.recordDependencyOnSingleRelExpr('c', con.OID, e, rel.OID, DepNormal, DepNormal)
	}
	// A copy that holds its parent's text alone, as INHERITS and LIKE make
	// it, depends on what the text reads on rel as the parent's does on the
	// parent: StoreRelCheck records the expression it was handed.
	// pg: src/backend/catalog/heap.c — StoreRelCheck (CreateConstraintEntry's conExpr)
	if con.CheckAnalyzed == nil && read == nil {
		if e := c.checkTreeForMerge(rel, nil, con.CheckExpr); e != nil {
			c.recordDependencyOnSingleRelExpr('c', con.OID, e, rel.OID, DepNormal, DepNormal)
		}
	}

	return nil
}

// extractCheckExprColumns finds column references in a CHECK expression text.
// Returns sorted attnums of columns whose names appear in the expression.
//
// pg: recordDependencyOnSingleRelExpr walks the expression tree;
// since we store text, we scan for column name matches.
func extractCheckExprColumns(rel *Relation, exprText string) []int16 {
	if exprText == "" {
		return nil
	}
	var cols []int16
	for _, col := range rel.Columns {
		if strings.Contains(exprText, col.Name) {
			cols = append(cols, col.AttNum)
		}
	}
	sort.Slice(cols, func(i, j int) bool { return cols[i] < cols[j] })
	return cols
}

// addExcludeConstraint adds an EXCLUDE constraint with a backing index.
//
// pg: src/backend/commands/tablecmds.c — DefineRelation (exclusion constraint handling via DefineIndex)
func (c *Catalog) addExcludeConstraint(schema *Schema, rel *Relation, def ConstraintDef) error {
	if len(def.IncludeColumns) > 0 {
		seenInc := make(map[string]bool, len(def.IncludeColumns))
		for _, incName := range def.IncludeColumns {
			if seenInc[incName] {
				return errDuplicateColumn(incName)
			}
			seenInc[incName] = true
		}
	}

	// transformIndexStmt coerces the WHERE predicate to boolean before
	// DefineIndex runs: ALTER TABLE a ADD EXCLUDE (a WITH ~) WHERE (a), where
	// a is a whole-row reference, is 42804 before the operator is looked up.
	// pg: src/backend/parser/parse_utilcmd.c:2842 (REL_17_12) — transformIndexStmt
	var analyzedWhere AnalyzedExpr
	var unknownWhere string // a predicate naming what a snapshot may not hold, as written
	var writtenRead []AnalyzedExpr
	if def.WhereClause != nil {
		analyzed, err := c.analyzeIndexExpr(def.WhereClause, clauseIndexWhere, rel)
		if err != nil && c.unknownOnSnapshot(err) {
			if writtenRead, err = c.writtenReads(def.WhereClause, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.analyzeIndexExpr(n, clauseIndexWhere, rel)
			}); err != nil {
				return err
			}
			unknownWhere = c.writtenText(def.WhereClause)
		} else if err != nil {
			return err
		} else {
			if !c.installingSnapshot {
				if analyzed, err = c.coerceToBoolean(analyzed, "WHERE"); err != nil {
					return err
				}
			}
			analyzedWhere = analyzed
		}
	}
	// The elements written as expressions are analyzed after the predicate.
	elems := exclusionElems(def)
	analyzedExprs := make(map[*nodes.IndexElem]AnalyzedExpr)
	for _, elem := range elems {
		if exclusionElemColumn(elem) != "" || elem.Expr == nil {
			continue
		}
		analyzed, err := c.analyzeIndexExpr(elem.Expr, clauseIndex, rel)
		if err != nil && c.unknownOnSnapshot(err) {
			if _, err := c.writtenReads(elem.Expr, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.analyzeIndexExpr(n, clauseIndex, rel)
			}); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			if c.installingSnapshot {
				continue
			}
			return err
		}
		analyzedExprs[elem] = analyzed
	}

	// DefineIndex counts the columns, checks the tablespace, then the access
	// method, then the predicate and the storage parameters, and only then
	// ComputeIndexAttrs resolves the columns and the exclusion operators.
	// pg: src/backend/commands/indexcmds.c:663 (REL_18_7) — DefineIndex
	if err := checkIndexColumnCount(len(def.ExclOps) + len(def.IncludeColumns)); err != nil {
		return err
	}
	// pg: src/backend/commands/indexcmds.c:776 (REL_17_12) — DefineIndex
	effectiveTablespace := c.effectiveIndexTablespace(def.IndexSpace, rel)
	if err := c.checkIndexTablespace(effectiveTablespace, rel); err != nil {
		return err
	}

	// The access method, btree when none is named, and what it can build.
	// pg: src/backend/parser/parse_utilcmd.c:2388 (REL_18_7) — transformIndexConstraint
	// pg: src/backend/commands/indexcmds.c:835 (REL_17_12) — DefineIndex
	am, err := c.indexAccessMethod(cmp.Or(def.AccessMethod, "btree"))
	if err != nil {
		return err
	}
	accessMethod := am.Name
	if err := c.checkIndexAMFeatures(am, false, len(def.IncludeColumns) > 0, len(def.ExclOps), true); err != nil {
		return err
	}

	// pg: src/backend/commands/indexcmds.c:895 (REL_17_12) — DefineIndex
	if analyzedWhere != nil && !c.installingSnapshot {
		if err := c.checkIndexPredicateImmutable(analyzedWhere); err != nil {
			return err
		}
	}
	// pg: src/backend/commands/indexcmds.c:903 (REL_17_12) — DefineIndex
	if err := c.validateRelOptions(def.Options, 'i', accessMethod); err != nil {
		return err
	}

	// ComputeIndexAttrs resolves each element in turn: its column or
	// expression, its collation, its operator class, its operator, and the
	// ordering it asks for; then the INCLUDE columns. DefineIndex refuses a
	// system column only once every element is resolved.
	// pg: src/backend/commands/indexcmds.c:1952 (REL_18_7) — ComputeIndexAttrs
	var attnums []int16
	// keyAttnums, keyCollParts and keyUserCollOIDs hold, for each element,
	// the column it is (0 for an expression) and the COLLATE clause it is
	// under, which the partition key is matched with.
	keyAttnums := make([]int16, len(elems))
	keyCollParts := make([][]string, len(elems))
	keyUserCollOIDs := make([]uint32, len(elems))
	keyColls := make([]uint32, len(elems))
	opcRefs := make([]opClassRef, len(elems))
	opcOpts := make([]*nodes.List, len(elems))
	resolvedExclOpOIDs := make([]uint32, len(elems))
	for i, elem := range elems {
		var typeOID, coll uint32
		var expr AnalyzedExpr
		collList := elem.Collation
		if name := exclusionElemColumn(elem); name != "" {
			attnum, t, err := indexColumn(rel, name)
			if err != nil {
				return err
			}
			attnums = append(attnums, attnum)
			keyAttnums[i] = attnum
			typeOID = t
			if ci := indexOfAttNum(rel, attnum); ci >= 0 {
				coll = rel.Columns[ci].Collation
			}
		} else if v := indexElemColumnVar(analyzedExprs[elem]); v != nil {
			// A column under COLLATE clauses is the column, under the
			// outermost clause unless the element names its own.
			// pg: src/backend/commands/indexcmds.c:2004 (REL_18_7) — ComputeIndexAttrs
			keyAttnums[i] = v.AttNum
			typeOID = v.exprType()
			if ci := indexOfAttNum(rel, v.AttNum); ci >= 0 {
				typeOID, coll = rel.Columns[ci].TypeOID, rel.Columns[ci].Collation
			}
			if cc := outermostCollateClause(elem.Expr); cc != nil && (collList == nil || len(collList.Items) == 0) {
				collList = cc.Collname
			}
		} else if e := analyzedExprs[elem]; e != nil {
			if !c.installingSnapshot {
				if err := c.checkIndexExprImmutable(e); err != nil {
					return err
				}
			}
			expr, typeOID = e, e.exprType()
		} else {
			continue
		}
		// pg: src/backend/commands/indexcmds.c:2083 (REL_18_7) — ComputeIndexAttrs
		if collList != nil && len(collList.Items) > 0 {
			_, collOID, err := c.resolveColumnCollation(collList, typeOID)
			if err != nil {
				return err
			}
			coll = collOID
			for _, part := range collList.Items {
				keyCollParts[i] = append(keyCollParts[i], stringVal(part))
			}
			keyUserCollOIDs[i] = collOID
		} else if expr != nil && !c.installingSnapshot && c.typeCollation(typeOID) != 0 {
			derived, strength := c.derivedCollation(expr)
			if strength == collateConflict {
				return &Error{Code: CodeIndeterminateCollation,
					Message: "could not determine which collation to use for index expression"}
			}
			coll = derived
		}
		keyColls[i] = coll
		ref := opClassRef{typeOID: typeOID}
		if elem.Opclass != nil && len(elem.Opclass.Items) > 0 {
			ref.schema, ref.name = qualifiedName(elem.Opclass)
			if err := c.validateIndexOpClass(ref, am); err != nil {
				return err
			}
		} else if err := c.checkDefaultOpClass(am, typeOID); err != nil {
			return err
		}
		opcRefs[i] = ref
		if i < len(def.ExclOps) && def.ExclOps[i] != "" {
			opSchema := ""
			if i < len(def.ExclOpSchemas) {
				opSchema = def.ExclOpSchemas[i]
			}
			opOID, err := c.exclusionOperator(am, ref, opRef{schema: opSchema, name: def.ExclOps[i]}, typeOID)
			if err != nil {
				return err
			}
			resolvedExclOpOIDs[i] = opOID
		}
		// pg: src/backend/commands/indexcmds.c:2229 (REL_18_7) — ComputeIndexAttrs
		if err := c.checkIndexColumnOrdering(am, elem); err != nil {
			return err
		}
		if err := checkOpClassOptionNamespaces(elem.Opclassopts); err != nil {
			return err
		}
		opcOpts[i] = elem.Opclassopts
	}
	var includeAttnums []int16
	if len(def.IncludeColumns) > 0 {
		var err error
		includeAttnums, err = resolveKeyColumnNames(rel, def.IncludeColumns)
		if err != nil {
			return err
		}
	}
	if err := refuseSystemKeyColumns(refuseIndexSystemColumn, keyAttnums, includeAttnums); err != nil {
		return err
	}

	if !c.installingSnapshot {
		if err := virtualIndexRefusal(rel, slices.Concat(attnums, includeAttnums), append(writtenRead, analyzedWhere), false, true); err != nil {
			return err
		}
		// pg: src/backend/commands/indexcmds.c:982 (REL_18_7) — DefineIndex
		ix := partitionIndexKeys{
			attnums: keyAttnums,
			ops:     def.ExclOps,
			colls:   keyCollations(len(keyAttnums), keyCollParts, keyUserCollOIDs),
		}
		if err := c.checkPartitionIndexKeys(rel, partitionKeyConstraintType(false, true), ix); err != nil {
			return err
		}
	}

	// pg: src/backend/catalog/index.c:822 (REL_18_7) — index_create
	if !c.installingSnapshot {
		if err := c.checkPatternOpClassCollations(am, opcRefs, keyColls); err != nil {
			return err
		}
	}

	name := def.Name
	allRawCols := make([]string, 0, len(def.Columns)+len(def.IncludeColumns))
	allRawCols = append(allRawCols, def.Columns...)
	allRawCols = append(allRawCols, def.IncludeColumns...)
	chosenCols := chooseIndexColumnNames(allRawCols)
	if name != "" {
		if err := c.checkIndexConstraintNameFree(schema, rel, name, nil); err != nil {
			return err
		}
	} else {
		name = c.chooseConstraintAndIndexName(schema, rel, chosenCols, ConstraintExclude)
	}
	// pg: src/backend/catalog/index.c — index_create (recordDependencyOnSingleRelExpr)
	if err := c.checkExprReferences(analyzedWhere); err != nil {
		return err
	}
	if err := c.checkOpClassOptions(am, opcRefs, opcOpts); err != nil {
		return err
	}

	conOID := c.oidGen.Next()

	// Create backing index. Each column element's ordering and COLLATE
	// are its index column's, as ComputeIndexAttrs gives an index's.
	// pg: src/backend/commands/indexcmds.c — ComputeIndexAttrs (colOptionP, collationOidP)
	idxName := name
	var indOption []int16
	var collations [][]string
	var userCollOIDs []uint32
	for i, elem := range elems {
		if exclusionElemColumn(elem) == "" {
			continue
		}
		indOption = append(indOption, indexElemOption(elem))
		collations = append(collations, keyCollParts[i])
		userCollOIDs = append(userCollOIDs, keyUserCollOIDs[i])
	}
	if !slices.ContainsFunc(collations, func(parts []string) bool { return len(parts) > 0 }) {
		collations = nil
	}
	var storedOpClasses []string
	for _, oc := range def.ExclOpClasses {
		if oc != "" {
			storedOpClasses = append([]string(nil), def.ExclOpClasses...)
			break
		}
	}
	allAttnums := make([]int16, 0, len(attnums)+len(includeAttnums))
	allAttnums = append(allAttnums, attnums...)
	allAttnums = append(allAttnums, includeAttnums...)
	idx := &Index{
		OID:           c.oidGen.Next(),
		Name:          idxName,
		Schema:        schema,
		RelOID:        rel.OID,
		Columns:       allAttnums,
		ColumnNames:   chosenCols,
		IsUnique:      false, // EXCLUDE indexes are not unique
		IsPrimary:     false,
		ConstraintOID: conOID,
		AccessMethod:  accessMethod,
		Tablespace:    normalizeTablespace(effectiveTablespace),
		OwnerName:     rel.OwnerName,
		NKeyColumns:   len(attnums),
		IndOption:     indOption,
		OpClasses:     storedOpClasses,
		Options:       relOptionStrings(def.Options),
		Collations:    collations,
		// The user collation each element's COLLATE names; Collations
		// names a built-in one.
		UserCollationOIDs: userCollOIDs,
	}
	if analyzedWhere != nil {
		idx.WhereClause = c.DeparseExpr(analyzedWhere, []*RangeTableEntry{c.buildRelationRTE(rel)}, true)
	} else {
		idx.WhereClause = unknownWhere
	}
	c.registerIndex(schema, idx)
	c.recordDependency('i', idx.OID, 0, 'r', rel.OID, 0, DepAuto)
	c.recordColumnDependencies('i', idx.OID, rel.OID, allAttnums, DepAuto)
	if c.accessMethods[am.OID] != nil {
		c.recordDependency('i', idx.OID, 0, 'm', am.OID, 0, DepNormal)
	}
	c.recordOpClassDependencies('i', idx.OID, c.indexOpClassRefs(rel, allAttnums, len(attnums), def.ExclOpClasses), idx.AccessMethod)
	for _, e := range writtenRead {
		c.recordDependencyOnSingleRelExpr('i', idx.OID, e, rel.OID, DepNormal, DepAuto)
	}
	for _, opOID := range resolvedExclOpOIDs {
		if opOID >= FirstNormalObjectId {
			c.recordDependency('c', conOID, 0, 'O', opOID, 0, DepNormal)
		}
	}

	con := &Constraint{
		OID:            conOID,
		Name:           name,
		Type:           ConstraintExclude,
		RelOID:         rel.OID,
		Namespace:      schema.OID,
		Columns:        attnums,
		IncludeColumns: includeAttnums,
		IndexOID:       idx.OID,
		ExclOps:        def.ExclOps,
		ExclOpSchemas:  exclOpSchemasOrNil(def.ExclOpSchemas),
		Deferrable:     def.Deferrable,
		Deferred:       def.Deferred,
		Validated:      true,
		ConIsLocal:     true,
	}

	c.registerConstraint(rel.OID, con)
	// pg: pg_constraint.c — CreateConstraintEntry lines 254-268
	for _, attnum := range allAttnums {
		c.recordDependency('c', con.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
	}
	c.recordDependency('i', idx.OID, 0, 'c', con.OID, 0, DepInternal)

	return nil
}

// exclusionElems returns an exclusion constraint's elements, one for each
// of its operators. A definition made without them, as AddConstraint's
// callers make one, has columns alone, with the operator classes
// ExclOpClasses names.
func exclusionElems(def ConstraintDef) []*nodes.IndexElem {
	if len(def.ExclElems) > 0 && !slices.Contains(def.ExclElems, nil) {
		return def.ExclElems
	}
	elems := make([]*nodes.IndexElem, len(def.Columns))
	for i, name := range def.Columns {
		elems[i] = &nodes.IndexElem{Name: name}
		if i < len(def.ExclOpClasses) && def.ExclOpClasses[i] != "" {
			var parts []nodes.Node
			for _, part := range strings.Split(def.ExclOpClasses[i], ".") {
				parts = append(parts, &nodes.String{Str: part})
			}
			elems[i].Opclass = &nodes.List{Items: parts}
		}
	}
	return elems
}

// exclusionOperator finds the operator an exclusion constraint compares an
// element of type typeOID with, as ComputeIndexAttrs does: the operator the
// name finds for the type on both sides, which has to take the type without
// a run-time coercion, has to be its own commutator, and has to be a member
// of the family of the element's operator class ref.
//
// pg: src/backend/commands/indexcmds.c:2150 (REL_18_7) — ComputeIndexAttrs
// pg: src/backend/parser/parse_oper.c — compatible_oper
func (c *Catalog) exclusionOperator(am *AccessMethod, ref opClassRef, name opRef, typeOID uint32) (uint32, error) {
	if c.snapshot || c.installingSnapshot {
		if name.schema == "" {
			return c.resolveVisibleOperatorOID(name.name, typeOID, typeOID), nil
		}
		return 0, nil
	}
	// oper() takes a shell operator, which only make_op refuses.
	op, _, _, err := c.selectOperator(name, typeOID, typeOID, false)
	if err != nil {
		return 0, err
	}
	if !c.IsBinaryCoercible(typeOID, op.Left) || !c.IsBinaryCoercible(typeOID, op.Right) {
		return 0, &Error{Code: CodeUndefinedFunction,
			Message: "operator requires run-time type coercion: " + c.opRefSignature(name, typeOID, typeOID)}
	}
	if err := c.checkExclusionOperatorCommutes(op.OID); err != nil {
		return 0, err
	}
	if err := c.checkExclusionOpFamilyMember(am, ref, op); err != nil {
		return 0, err
	}
	return op.OID, nil
}

// checkExclusionOperatorCommutes refuses an exclusion operator that is not
// its own commutator (indexcmds.c ComputeIndexAttrs).
func (c *Catalog) checkExclusionOperatorCommutes(opOID uint32) error {
	if opOID == 0 || c.snapshot || c.installingSnapshot {
		return nil
	}
	op := c.operByOID[opOID]
	if op == nil || op.Com == op.OID {
		return nil
	}
	return &Error{
		Code:    CodeWrongObjectType,
		Message: fmt.Sprintf("operator %s is not commutative", c.memberObjectDescription(OpFamilyMember{Object: op.OID})),
	}
}

// checkExclusionOpFamilyMember refuses an exclusion operator that is not a
// member of the family of the element's operator class ref. A family the
// catalog holds knows its members. A family of pg_catalog's is asked only
// about an operator of pg_catalog's, through the operators each access
// method's built-in families hold for some type: a family of pg_catalog's
// takes members ALTER OPERATOR FAMILY adds that the catalog does not keep.
//
// pg: src/backend/commands/indexcmds.c:2190 (REL_18_7) — ComputeIndexAttrs
func (c *Catalog) checkExclusionOpFamilyMember(am *AccessMethod, ref opClassRef, op *BuiltinOperator) error {
	if am == nil || op == nil {
		return nil
	}
	notMember := func(family string) error {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("operator %s is not a member of operator family \"%s\"",
			c.memberObjectDescription(OpFamilyMember{Object: op.OID}), family)}
	}
	if opcOID := c.resolveOpClassOID(ref, am.OID); opcOID >= FirstNormalObjectId {
		opc := c.opClasses[opcOID]
		if opc == nil {
			return nil
		}
		fam := c.opFamilies[opc.FamilyOID]
		if fam == nil {
			return nil
		}
		if !slices.ContainsFunc(fam.Members, func(m OpFamilyMember) bool { return !m.IsFunction && m.Object == op.OID }) {
			return notMember(fam.Name)
		}
		return nil
	}
	if am.OID >= FirstNormalObjectId {
		return nil
	}
	if op.OID >= FirstNormalObjectId {
		// An operator a statement made is a member of a family of
		// pg_catalog's once ALTER OPERATOR FAMILY adds it, which the
		// catalog records, or once a class a statement made in the family
		// binds it, whose members the catalog does not keep.
		key := builtinFamilyKey{am.OID, c.builtinOpClassFamily(am, ref)}
		if slices.ContainsFunc(c.builtinFamilyMembers[key], func(m OpFamilyMember) bool { return !m.IsFunction && m.Object == op.OID }) {
			return nil
		}
		for _, opc := range c.opClasses {
			if opc.AMOID == am.OID && opc.FamilyOID == 0 {
				return nil
			}
		}
		return notMember(key.name)
	}
	if op.Result == BOOLOID && slices.Contains(builtinExclusionOperators[am.Name], op.Name) {
		return nil
	}
	if _, known := builtinExclusionOperators[am.Name]; !known {
		return nil
	}
	return notMember(c.builtinOpClassFamily(am, ref))
}

// builtinExclusionOperators holds, for each built-in access method that
// can back an exclusion constraint, the names of the operators its built-in
// operator families hold for some type.
//
// pg: src/include/catalog/pg_amop.dat
var builtinExclusionOperators = map[string][]string{
	"btree":  {"=", "<", "<=", ">", ">=", "*=", "*<", "*<=", "*>", "*>="},
	"hash":   {"=", "*="},
	"gist":   {"=", "<>", "<", "<=", ">", ">=", "&&", "<@", "@>", "<<", ">>", "&<", "&>", "-|-", "<<|", "|>>", "&<|", "|&>", "~=", "~", "@", "^@"},
	"spgist": {"=", "<>", "<", "<=", ">", ">=", "&&", "<@", "@>", "<<", ">>", "&<", "&>", "-|-", "<<|", "|>>", "&<|", "|&>", "~=", "~", "@", "^@"},
}

// builtinOpClassFamily names the family of the built-in operator class ref
// names, or of the default class of its type when it names none.
//
// pg: src/include/catalog/pg_opclass.dat
func (c *Catalog) builtinOpClassFamily(am *AccessMethod, ref opClassRef) string {
	name := ref.name
	if name == "" {
		name = c.builtinDefaultOpClassName(am, ref.typeOID)
	}
	if fam, ok := builtinOpClassFamilies[[2]string{am.Name, name}]; ok {
		return fam
	}
	return name
}

// builtinDefaultOpClassName names the default operator class of
// pg_catalog's for typeOID: the one of its base type, or else the one of a
// type it is binary-coercible to, as GetDefaultOpClass finds it.
//
// pg: src/backend/commands/indexcmds.c — GetDefaultOpClass
func (c *Catalog) builtinDefaultOpClassName(am *AccessMethod, typeOID uint32) string {
	base := c.getBaseType(typeOID)
	if name, ok := builtinDefaultOpClasses[[2]uint32{am.OID, base}]; ok {
		return name
	}
	var name string
	var found uint32
	for key, n := range builtinDefaultOpClasses {
		if key[0] == am.OID && (found == 0 || key[1] < found) && c.IsBinaryCoercible(base, key[1]) {
			name, found = n, key[1]
		}
	}
	return name
}

// builtinOpClassFamilies names the family of each built-in operator class
// of btree, hash, gist and spgist whose family has another name; every other
// class's family has its own.
//
// pg: src/include/catalog/pg_opclass.dat
var builtinOpClassFamilies = map[[2]string]string{
	{"btree", "cidr_ops"}:            "network_ops",
	{"btree", "date_ops"}:            "datetime_ops",
	{"btree", "float4_ops"}:          "float_ops",
	{"btree", "float8_ops"}:          "float_ops",
	{"btree", "inet_ops"}:            "network_ops",
	{"btree", "int2_ops"}:            "integer_ops",
	{"btree", "int4_ops"}:            "integer_ops",
	{"btree", "int8_ops"}:            "integer_ops",
	{"btree", "name_ops"}:            "text_ops",
	{"btree", "timestamp_ops"}:       "datetime_ops",
	{"btree", "timestamptz_ops"}:     "datetime_ops",
	{"btree", "varchar_ops"}:         "text_ops",
	{"btree", "varchar_pattern_ops"}: "text_pattern_ops",
	{"hash", "cidr_ops"}:             "network_ops",
	{"hash", "float4_ops"}:           "float_ops",
	{"hash", "float8_ops"}:           "float_ops",
	{"hash", "inet_ops"}:             "network_ops",
	{"hash", "int2_ops"}:             "integer_ops",
	{"hash", "int4_ops"}:             "integer_ops",
	{"hash", "int8_ops"}:             "integer_ops",
	{"hash", "name_ops"}:             "text_ops",
	{"hash", "varchar_ops"}:          "text_ops",
	{"hash", "varchar_pattern_ops"}:  "text_pattern_ops",
	{"gist", "inet_ops"}:             "network_ops",
	{"spgist", "inet_ops"}:           "network_ops",
}

// chooseConstraintAndIndexName picks a free name in both the relation/index
// namespace and the relation's constraint list, matching ChooseRelationName.
// ensureNotNullConstraint records a locally defined PG 18 cataloged NOT NULL
// constraint (pg_constraint.contype = 'n') for col, in a release that keeps them.
func (c *Catalog) ensureNotNullConstraint(schema *Schema, rel *Relation, col *Column, conName string) error {
	return c.ensureNotNullConstraintWithInh(schema, rel, col, conName, true, 0)
}

// ensureNotNullConstraintWithInh records or updates a PG 18 cataloged NOT NULL
// constraint (pg_constraint.contype = 'n') with explicit locality and
// inheritance count tracking.
//
// pg: src/backend/commands/tablecmds.c — StoreRelNotNull
func (c *Catalog) ensureNotNullConstraintWithInh(schema *Schema, rel *Relation, col *Column, conName string, isLocal bool, inhCount int16) error {
	if !c.release.notNullConstraints || schema == nil || rel == nil || rel.RelKind == 'c' || col == nil || !col.NotNull {
		return nil
	}
	for _, existing := range c.consByRel[rel.OID] {
		if existing.Type == ConstraintNotNull && len(existing.Columns) == 1 && existing.Columns[0] == col.AttNum {
			if isLocal {
				existing.ConIsLocal = true
			}
			if existing.ConInhCount < inhCount {
				existing.ConInhCount = inhCount
			}
			return nil
		}
	}
	chosen := conName == ""
	if chosen {
		conName = c.chooseNotNullConstraintName(rel, col.Name)
	} else if err := c.checkExplicitConstraintNameFree(rel.OID, conName); err != nil {
		return err
	}
	con := &Constraint{
		OID:         c.oidGen.Next(),
		Name:        conName,
		Type:        ConstraintNotNull,
		RelOID:      rel.OID,
		Namespace:   schema.OID,
		Columns:     []int16{col.AttNum},
		Validated:   true,
		ConIsLocal:  isLocal,
		ConInhCount: inhCount,
		nameGuessed: c.installingSnapshot,
		nameChosen:  chosen && !c.installingSnapshot,
	}
	c.registerConstraint(rel.OID, con)
	c.recordDependency('c', con.OID, 0, 'r', rel.OID, int32(col.AttNum), DepAuto)
	return nil
}

// removeNotNullConstraint removes the PG 18 cataloged NOT NULL constraint for
// attnum on rel, if one exists.
func (c *Catalog) removeNotNullConstraint(schema *Schema, rel *Relation, attnum int16) {
	if rel == nil {
		return
	}
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == attnum {
			c.removeConstraint(schema, con)
			return
		}
	}
}

// checkNotNullConstraintNameFree rejects an explicit table constraint name
// that collides with an already-registered PG 18 NOT NULL constraint on rel.
func (c *Catalog) checkNotNullConstraintNameFree(relOID uint32, name string) error {
	if !c.release.notNullConstraints || name == "" {
		return nil
	}
	c.yieldGuessedName(relOID, name)
	for _, con := range c.consByRel[relOID] {
		if con.Type == ConstraintNotNull && con.Name == name {
			return errDuplicateObject("constraint", name)
		}
	}
	return nil
}

// checkIndexConstraintNameFree refuses the name a statement gives a key,
// unique or exclusion constraint when another relation of the schema holds
// it, as the index would (42P07), or a constraint of the table does (42710).
// A constraint USING INDEX renames the index to it first and then stores
// the constraint, which pg_constraint's unique index refuses (23505).
//
// pg: src/backend/catalog/index.c — index_create
// pg: src/backend/commands/tablecmds.c — ATExecAddIndexConstraint
func (c *Catalog) checkIndexConstraintNameFree(schema *Schema, rel *Relation, name string, existingIdx *Index) error {
	if c.installingSnapshot {
		return c.checkNotNullConstraintNameFree(rel.OID, name)
	}
	c.yieldGuessedName(rel.OID, name)
	if existingIdx == nil || existingIdx.Name != name {
		if _, held := relationNamespaceKind(schema, name); held {
			return errDuplicateTable(name)
		}
	}
	if c.constraintNamed(rel, name) != nil {
		if existingIdx != nil {
			return &Error{Code: CodeUniqueViolation,
				Message: `duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"`}
		}
		return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("constraint %q for relation %q already exists", name, rel.Name)}
	}
	return nil
}

// checkExplicitConstraintNameFree is checkConstraintNameFree for a name the
// statement writes, which a NOT NULL constraint whose name the catalog
// guessed gives up first.
func (c *Catalog) checkExplicitConstraintNameFree(relOID uint32, name string) error {
	c.yieldGuessedName(relOID, name)
	return c.checkConstraintNameFree(relOID, name)
}

// yieldGuessedName renames the NOT NULL constraint of rel that holds name,
// when LoadMetadata named it, to the next free NOT NULL constraint name, so
// that a constraint a statement names explicitly takes name. The sync
// records no NOT NULL constraint's name, and a server whose constraint has
// another name (CONSTRAINT a_nn NOT NULL) takes a CHECK named t_a_not_null:
// the catalog does not refuse what it cannot know the server refuses.
func (c *Catalog) yieldGuessedName(relOID uint32, name string) {
	for _, con := range c.consByRel[relOID] {
		if con.Name != name || !con.nameGuessed || con.Type != ConstraintNotNull || len(con.Columns) != 1 {
			continue
		}
		rel := c.relationByOID[relOID]
		if rel == nil {
			return
		}
		if i := indexOfAttNum(rel, con.Columns[0]); i >= 0 {
			con.Name = c.chooseNotNullConstraintName(rel, rel.Columns[i].Name)
		}
		return
	}
}

// constraintNameHeldBesides reports whether a table or domain constraint of
// namespace nsOID other than except holds name.
func (c *Catalog) constraintNameHeldBesides(nsOID uint32, name string, except *DomainConstraint) bool {
	for _, con := range c.constraints {
		if con.Name != name {
			continue
		}
		conNS := con.Namespace
		if conNS == 0 {
			if rel := c.relationByOID[con.RelOID]; rel != nil && rel.Schema != nil {
				conNS = rel.Schema.OID
			}
		}
		if conNS == nsOID {
			return true
		}
	}
	for typeOID, dt := range c.domainTypes {
		if bt := c.typeByOID[typeOID]; bt == nil || bt.Namespace != nsOID {
			continue
		}
		for _, dc := range dt.allConstraints() {
			if dc.Name == name && dc != except {
				return true
			}
		}
	}
	return false
}

// constraintNameInNamespace reports whether any table or domain constraint in
// namespace nsOID already uses name.
//
// pg: src/backend/catalog/pg_constraint.c — ConstraintNameExists
func (c *Catalog) constraintNameInNamespace(nsOID uint32, name string) bool {
	for _, con := range c.constraints {
		if con.Name != name {
			continue
		}
		conNS := con.Namespace
		if conNS == 0 {
			if rel := c.relationByOID[con.RelOID]; rel != nil && rel.Schema != nil {
				conNS = rel.Schema.OID
			}
		}
		if conNS == nsOID {
			return true
		}
	}
	for typeOID, dt := range c.domainTypes {
		bt := c.typeByOID[typeOID]
		if bt == nil || bt.Namespace != nsOID {
			continue
		}
		for _, dc := range dt.allConstraints() {
			if dc.Name == name {
				return true
			}
		}
	}
	return false
}

// chooseNotNullConstraintName picks PostgreSQL 18's default NOT NULL
// constraint name (<rel>_<col>_not_null, shortened to 63 bytes via
// makeObjectName and suffixed with 1, 2, ... on collision across the schema).
//
// pg: src/backend/catalog/pg_constraint.c — ChooseConstraintName(..., "not_null", ...)
func (c *Catalog) chooseNotNullConstraintName(rel *Relation, colName string) string {
	nsOID := uint32(0)
	if rel.Schema != nil {
		nsOID = rel.Schema.OID
	}
	name := makePGObjectName(rel.Name, colName, "not_null")
	for i := 1; ; i++ {
		if c.checkConstraintNameFree(rel.OID, name) == nil && (nsOID == 0 || !c.constraintNameInNamespace(nsOID, name)) {
			return name
		}
		name = makePGObjectName(rel.Name, colName, fmt.Sprintf("not_null%d", i))
	}
}

// nondeterministicCollation reports whether the collation oid is one a
// statement made DETERMINISTIC = false. Every built-in collation is
// deterministic, and so is taken one whose definition the catalog does not
// know.
func (c *Catalog) nondeterministicCollation(oid uint32) bool {
	if oid < FirstNormalObjectId {
		return false
	}
	for _, s := range c.schemas {
		for _, uc := range s.Collations {
			if uc != nil && uc.OID == oid {
				return strings.Contains(uc.DefClause, "DETERMINISTIC = false")
			}
		}
	}
	return false
}

// chooseFKConstraintName picks a free generated foreign-key constraint name on
// rel (<rel>_<cols>_fkey, suffixed with 1, 2, ... on collision across the schema).
//
// pg: src/backend/catalog/pg_constraint.c — ChooseConstraintName(..., "fkey", ...)
func (c *Catalog) chooseFKConstraintName(rel *Relation, columns []string) string {
	nsOID := uint32(0)
	if rel.Schema != nil {
		nsOID = rel.Schema.OID
	}
	colPart := strings.Join(columns, "_")
	name := makePGObjectName(rel.Name, colPart, "fkey")
	for i := 1; ; i++ {
		if c.checkConstraintNameFree(rel.OID, name) == nil && (nsOID == 0 || !c.constraintNameInNamespace(nsOID, name)) {
			return name
		}
		name = makePGObjectName(rel.Name, colPart, fmt.Sprintf("fkey%d", i))
	}
}

// makePGObjectName implements PostgreSQL's makeObjectName(name1, name2, label),
// trimming name1 and name2 on UTF-8 rune boundaries so the joined identifier
// never exceeds NAMEDATALEN-1 (63 bytes) while preserving label.
//
// pg: src/backend/commands/indexcmds.c — makeObjectName
func makePGObjectName(name1, name2, label string) string {
	const maxLen = 63
	overhead := 0
	if name2 != "" {
		overhead++
	}
	if label != "" {
		overhead += 1 + len(label)
	}
	avail := maxLen - overhead
	if avail < 0 {
		avail = 0
	}
	n1 := name1
	n2 := name2
	for len(n1)+len(n2) > avail {
		if len(n1) > len(n2) {
			n1 = trimOneRune(n1)
		} else {
			n2 = trimOneRune(n2)
		}
	}
	var b strings.Builder
	b.WriteString(n1)
	if n2 != "" {
		b.WriteByte('_')
		b.WriteString(n2)
	}
	if label != "" {
		b.WriteByte('_')
		b.WriteString(label)
	}
	return b.String()
}

func trimOneRune(s string) string {
	if s == "" {
		return ""
	}
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

func (c *Catalog) chooseConstraintAndIndexName(schema *Schema, rel *Relation, columns []string, ctype ConstraintType) string {
	var name2, label string
	switch ctype {
	case ConstraintPK:
		label = "pkey"
	case ConstraintUnique:
		name2 = strings.Join(columns, "_")
		label = "key"
	case ConstraintExclude:
		name2 = strings.Join(columns, "_")
		label = "excl"
	default:
		return generateConstraintName(rel.Name, columns, ctype)
	}
	base := rel.Name
	if name2 != "" {
		base += "_" + name2
	}
	if label != "" {
		base += "_" + label
	}
	cand := base
	for k := 1; ; k++ {
		_, relHeld := relationNamespaceKind(schema, cand)
		conHeld := false
		for _, con := range c.consByRel[rel.OID] {
			if con.Name == cand {
				conHeld = true
				break
			}
		}
		if !relHeld && !conHeld {
			return cand
		}
		cand = fmt.Sprintf("%s%d", base, k)
	}
}

func (c *Catalog) findExactEqualityOp(leftType, rightType uint32) uint32 {
	ops := c.LookupOperatorExact("=", leftType, rightType)
	if len(ops) > 0 {
		return ops[0].OID
	}
	return 0
}

func (c *Catalog) findFKEqOp(refType, localType uint32) uint32 {
	if op := c.findExactEqualityOp(refType, localType); op != 0 {
		return op
	}

	refBase := c.getBaseType(refType)
	localBase := c.getBaseType(localType)
	if refBase != refType || localBase != localType {
		if op := c.findExactEqualityOp(refBase, localBase); op != 0 {
			return op
		}
	}

	// PG can implement a FK when the referencing column can be implicitly
	// coerced to the referenced column's equality type, even without a direct
	// cross-type equality operator (for example varchar -> text or int4 -> numeric).
	if c.CanCoerce(localBase, refBase, 'i') {
		if op := c.findExactEqualityOp(refBase, refBase); op != 0 {
			return op
		}
	}

	// A type whose B-tree class takes a polymorphic input type compares two
	// columns of the same type with the class's =: enums with anyenum's,
	// arrays with anyarray's, ranges and multiranges with theirs, as
	// ATAddForeignKeyConstraint coerces both columns to the class's input.
	// pg: src/backend/commands/tablecmds.c:11023 (REL_18_7) — ATAddForeignKeyConstraint
	if refBase == localBase && c.samePolymorphicInput(refType, localType) {
		if op := c.findExactEqualityOp(c.polymorphicBtreeInput(refBase), c.polymorphicBtreeInput(refBase)); op != 0 {
			return op
		}
	}

	refBT := c.typeByOID[refBase]
	localBT := c.typeByOID[localBase]
	if refBT != nil && localBT != nil && refBT.Category == 'S' && localBT.Category == 'S' {
		if op := c.findExactEqualityOp(TEXTOID, TEXTOID); op != 0 {
			return op
		}
	}

	return 0
}

// polymorphicBtreeInput returns the polymorphic input type of a type's
// default B-tree class when it has one (enum_ops, array_ops, range_ops,
// multirange_ops), or 0.
func (c *Catalog) polymorphicBtreeInput(typeOID uint32) uint32 {
	bt := c.typeByOID[typeOID]
	if bt == nil {
		return 0
	}
	switch {
	case bt.Type == TYPTYPE_ENUM:
		return ANYENUMOID
	case bt.Type == TYPTYPE_RANGE:
		return ANYRANGEOID
	case bt.Type == TYPTYPE_MULTIRANGE:
		return ANYMULTIRANGEOID
	case c.typeIsArray(typeOID):
		return ANYARRAYOID
	}
	return 0
}

// samePolymorphicInput reports whether two column types, of one base type
// whose default class takes a polymorphic input, coerce to that input as the
// same type: anyarray, anyrange and anymultirange see through a domain;
// anyenum does not, so a domain over an enum never does.
//
// pg: src/backend/parser/parse_coerce.c — check_generic_type_consistency
func (c *Catalog) samePolymorphicInput(a, b uint32) bool {
	base := c.getBaseType(a)
	if base != c.getBaseType(b) {
		return false
	}
	switch c.polymorphicBtreeInput(base) {
	case 0:
		return false
	case ANYENUMOID:
		return a == base && b == base
	}
	return true
}

// findEqualityOp looks up the equality operator for two types.
// Returns the operator OID, or 0 if not found.
//
// (pgddl helper — PG uses lookup_type_cache for this)
func (c *Catalog) findEqualityOp(leftType, rightType uint32) uint32 {
	ops := c.LookupOperatorExact("=", leftType, rightType)
	if len(ops) > 0 {
		return ops[0].OID
	}
	// Try same-type if cross-type not found.
	if leftType != rightType {
		ops = c.LookupOperatorExact("=", leftType, leftType)
		if len(ops) > 0 {
			return ops[0].OID
		}
	}
	return 0
}

// constraintByOID returns the constraint of oid, or nil.
func (c *Catalog) constraintByOID(oid uint32) *Constraint {
	if c == nil || oid == 0 {
		return nil
	}
	return c.constraints[oid]
}

// registerConstraint adds a constraint to catalog maps.
func (c *Catalog) registerConstraint(relOID uint32, con *Constraint) {
	c.constraints[con.OID] = con
	c.consByRel[relOID] = append(c.consByRel[relOID], con)
}

// resolveVisibleOperatorOID finds the operator matching (name, left, right)
// in search-path order, returning 0 when none matches.
func (c *Catalog) resolveVisibleOperatorOID(name string, left, right uint32) uint32 {
	ops := c.operByKey[operKey{name: name, left: left, right: right}]
	if len(ops) == 0 {
		return 0
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		for _, op := range ops {
			opNS := uint32(PGCatalogNamespace)
			if op.OID >= FirstNormalObjectId {
				opNS = c.operatorSchemas[op.OID]
			}
			if opNS == nsOID {
				return op.OID
			}
		}
	}
	return 0
}

// removeConstraint removes a single constraint, any partition child constraints
// linked to it via ConParentID, and its backing index (if any).
func (c *Catalog) removeConstraint(schema *Schema, con *Constraint) {
	if con == nil {
		return
	}
	var children []*Constraint
	for oid, child := range c.constraints {
		if child != nil && child.ConParentID == con.OID && oid != con.OID {
			children = append(children, child)
		}
	}
	sort.Slice(children, func(i, j int) bool { return children[i].OID < children[j].OID })
	for _, child := range children {
		if c.constraints[child.OID] == child {
			childSchema := schema
			if childRel := c.relationByOID[child.RelOID]; childRel != nil && childRel.Schema != nil {
				childSchema = childRel.Schema
			}
			c.removeConstraint(childSchema, child)
		}
	}

	// Remove backing index if present.
	if con.IndexOID != 0 {
		if idx := c.indexes[con.IndexOID]; idx != nil {
			c.removeIndex(schema, idx.Name, idx)
		}
	}

	delete(c.constraints, con.OID)
	c.removeComments('c', con.OID)
	c.removeDepsOf('c', con.OID)
	c.removeDepsOn('c', con.OID)

	// Remove from consByRel.
	list := c.consByRel[con.RelOID]
	for i, x := range list {
		if x.OID == con.OID {
			c.consByRel[con.RelOID] = append(list[:i], list[i+1:]...)
			break
		}
	}
}

// removeConstraintsForRelation removes all constraints belonging to a relation.
func (c *Catalog) removeConstraintsForRelation(relOID uint32, schema *Schema) {
	for _, con := range c.consByRel[relOID] {
		if con.IndexOID != 0 {
			if idx := c.indexes[con.IndexOID]; idx != nil {
				delete(schema.Indexes, idx.Name)
				delete(c.indexes, idx.OID)
				c.removeComments('i', idx.OID)
				c.removeDepsOf('i', idx.OID)
				c.removeDepsOn('i', idx.OID)
				c.removeDepsOn('r', idx.OID)
			}
		}
		delete(c.constraints, con.OID)
		c.removeComments('c', con.OID)
		c.removeDepsOf('c', con.OID)
		c.removeDepsOn('c', con.OID)
	}
	delete(c.consByRel, relOID)
}

// findPKConstraint finds the PK constraint on a relation, or nil.
func (c *Catalog) findPKConstraint(relOID uint32) *Constraint {
	for _, con := range c.consByRel[relOID] {
		if con.Type == ConstraintPK {
			return con
		}
	}
	return nil
}

// lookupUniqueConstraint finds a PK/UNIQUE constraint covering exactly the given columns.
func (c *Catalog) lookupUniqueConstraint(relOID uint32, cols []int16) *Constraint {
	for _, con := range c.consByRel[relOID] {
		if con.Type != ConstraintPK && con.Type != ConstraintUnique {
			continue
		}
		if sameKeyColumns(con.Columns, cols) {
			return con
		}
	}
	return nil
}

// sameKeyColumns reports whether a unique key over key covers exactly cols,
// in any order, as a foreign key's referenced columns may list them; a
// column either repeats matches only the same columns.
//
// pg: src/backend/commands/tablecmds.c — transformFkeyCheckAttrs
func sameKeyColumns(key, cols []int16) bool {
	if len(key) != len(cols) {
		return false
	}
	for i := range key {
		if !slices.Contains(cols, key[i]) || !slices.Contains(key, cols[i]) {
			return false
		}
	}
	return true
}

// lookupFKSupportingIndex finds an index suitable to back a foreign-key
// reference to (relOID, cols). It returns the index OID, or 0 if none qualifies.
//
// Resolution order:
//  1. A PK or explicit UNIQUE constraint over exactly the referenced columns —
//     the constraint's backing index OID is returned.
//  2. A standalone unique index over exactly the referenced columns. PostgreSQL
//     accepts a unique index as a FK target if it is unique, non-partial,
//     contains no expression key columns, and has no INCLUDE columns. pg_dump
//     relies on this when it emits CREATE UNIQUE INDEX as a separate statement
//     after the owning CREATE TABLE.
//
// pg: src/backend/commands/tablecmds.c — transformFkeyCheckAttrs
func (c *Catalog) lookupFKSupportingIndex(relOID uint32, cols []int16) uint32 {
	if con := c.lookupUniqueConstraint(relOID, cols); con != nil {
		return con.IndexOID
	}

	for _, idx := range c.indexesByRel[relOID] {
		if !idx.IsUnique {
			continue
		}
		// Skip partial indexes — a partial unique index does not enforce
		// uniqueness over the whole relation.
		if idx.WhereClause != "" {
			continue
		}
		// Skip indexes with deparsed expression columns.
		if len(idx.Exprs) > 0 {
			continue
		}
		// Compare key columns only (excluding INCLUDE columns).
		nKey := idx.NKeyColumns
		if nKey == 0 {
			nKey = len(idx.Columns)
		}
		if nKey != len(cols) {
			continue
		}
		// Reject indexes that have any expression key columns (attnum=0).
		hasExprKey := false
		for i := 0; i < nKey; i++ {
			if idx.Columns[i] == 0 {
				hasExprKey = true
				break
			}
		}
		if hasExprKey {
			continue
		}
		if sameKeyColumns(idx.Columns[:nKey], cols) {
			return idx.OID
		}
	}
	return 0
}

// beginDrop marks an object (and any companion OIDs) as currently dropping for
// the active CASCADE traversal. Returns ok=false if already in progress.
func (c *Catalog) beginDrop(objType byte, objOID uint32, extraOIDs ...uint32) (done func(), ok bool) {
	isRoot := c.droppingObjects == nil
	if isRoot {
		c.droppingObjects = make(map[depKey]bool)
	}
	k := depKey{objType: objType, objOID: objOID}
	if c.droppingObjects[k] {
		return nil, false
	}
	c.droppingObjects[k] = true
	for _, oid := range extraOIDs {
		c.droppingObjects[depKey{objType: objType, objOID: oid}] = true
	}
	if !isRoot {
		return func() {}, true
	}
	return func() { c.droppingObjects = nil }, true
}

// dropDependents drops all objects that have a DepNormal dependency on the given referent.
// This is used for CASCADE behavior (e.g., dropping FK constraints from referencing tables).
// The referent's entries on itself (a generated column reading another column
// of its table) are skipped: the referent goes with them.
func (c *Catalog) dropDependents(refType byte, refOID uint32) {
	deps := c.findNormalDependents(refType, refOID)
	// Column entries go first: dropping a column renumbers the entries on
	// the columns after it.
	var cols []columnRef
	for _, dep := range deps {
		if c.isColumnPart(dep) {
			if col, ok := c.dropColumnPart(dep, refType, refOID); ok {
				cols = append(cols, col)
			}
		}
	}
	for _, dep := range deps {
		if dep.ObjType == refType && dep.ObjOID == refOID || c.isColumnPart(dep) {
			continue
		}
		c.dropDependentObject(dep.ObjType, dep.ObjOID)
	}
	c.cascadeDropColumns(cols)
}

// isColumnPart reports whether dep is on a column of a table or composite
// type, whose relation a dependency through the column does not take.
func (c *Catalog) isColumnPart(dep DepEntry) bool {
	if dep.ObjType != 'r' || dep.ObjSubID <= 0 {
		return false
	}
	rel := c.relationByOID[dep.ObjOID]
	return rel != nil && hasDroppableColumns(rel)
}

// columnRef names a column by name, which survives the renumbering that
// dropping an earlier column of its relation does.
type columnRef struct {
	relOID uint32
	name   string
}

// dropColumnPart drops what a column-level dependency on the referent
// stands for. PostgreSQL's dependent is the column's default, or the column
// itself when the referent is its type or collation or is used by its
// generation expression, which is internal to the column. The column is
// returned for cascadeDropColumns rather than dropped here. dep is one that
// isColumnPart reports.
//
// pg: src/backend/catalog/heap.c — StoreAttrDefault
func (c *Catalog) dropColumnPart(dep DepEntry, refType byte, refOID uint32) (columnRef, bool) {
	rel := c.relationByOID[dep.ObjOID]
	if c.droppingObjects[depKey{objType: 'r', objOID: rel.OID}] {
		return columnRef{}, false
	}
	for _, col := range rel.Columns {
		if int32(col.AttNum) != dep.ObjSubID {
			continue
		}
		if col.Generated != 0 || refType == 't' && col.TypeOID == refOID || refType == 'L' && col.UserCollationOID == refOID {
			return columnRef{relOID: rel.OID, name: col.Name}, true
		}
		if col.HasDefault {
			c.clearColumnDefaultDeps(rel, col)
			col.HasDefault = false
			col.Default = ""
			col.DefaultAnalyzed = nil
		}
	}
	return columnRef{}, false
}

// hasDroppableColumns reports whether a dependency on one of rel's columns
// takes only that column: a table's or composite type's, not a view's.
func hasDroppableColumns(rel *Relation) bool {
	switch rel.RelKind {
	case 'r', 'p', 'f', 'c':
		return true
	}
	return false
}

// cascadeDropColumns drops columns that an object being dropped takes with
// it, each with the copies its children inherit, and leaves their tables. A
// table partitioned by such a column goes whole, as it depends on its key
// columns internally.
//
// pg: src/backend/catalog/dependency.c — doDeletion (RemoveAttributeById)
func (c *Catalog) cascadeDropColumns(cols []columnRef) {
	// A parent's column goes first and takes its children's copies; the
	// second pass takes the rest, such as a child's local copy. A column
	// still inherited then has a parent column the drop leaves, as a child
	// generates one under a plain parent's before 16: the column itself
	// depends on the object, and RemoveAttributeById removes it all the
	// same, inherited or not.
	for _, rootsOnly := range []bool{true, false} {
		for _, ref := range cols {
			rel := c.relationByOID[ref.relOID]
			if rel == nil {
				continue
			}
			idx, ok := rel.colByName[ref.name]
			if !ok || rootsOnly && rel.Columns[idx].InhCount != 0 {
				continue
			}
			rel.Columns[idx].InhCount = 0
			if !c.dropPartitionedBy(rel, ref.name) {
				_ = c.atDropColumn(rel.Schema, rel, ref.name, true, true, true)
			}
		}
	}
}

// dropPartitionedBy drops rel's descendants whose partition key holds the
// column name, or rel itself, reporting whether rel went.
func (c *Catalog) dropPartitionedBy(rel *Relation, name string) bool {
	if idx, ok := rel.colByName[name]; ok && checkNotPartitionKey(rel, rel.Columns[idx]) != nil {
		c.cascadeDropRelation(rel)
		return true
	}
	for _, childOID := range c.findChildRelations(rel.OID) {
		if child := c.relationByOID[childOID]; child != nil {
			c.dropPartitionedBy(child, name)
		}
	}
	return false
}

// cascadeDropTypeUsers drops what holds a value of bt's family: a table's or
// composite type's column alone, and a view or materialized view whole.
// Relations in seen are already being dropped.
func (c *Catalog) cascadeDropTypeUsers(bt *BuiltinType, seen map[uint32]bool) {
	family := map[uint32]bool{}
	for _, oid := range c.typeFamilyOIDs(bt) {
		family[oid] = true
	}
	var cols []columnRef
	for _, relOID := range c.typeRelationDependents(bt) {
		rel := c.relationByOID[relOID]
		if rel == nil || seen[relOID] {
			continue
		}
		if !hasDroppableColumns(rel) {
			c.cascadeDropRelationSeen(rel, seen)
			continue
		}
		for _, col := range rel.Columns {
			if family[col.TypeOID] {
				cols = append(cols, columnRef{relOID: rel.OID, name: col.Name})
			}
		}
	}
	c.cascadeDropColumns(cols)
}

// dropDependentObject drops one dependent found by dropDependents or
// relationDependents, with the objects that depend on it in turn.
func (c *Catalog) dropDependentObject(objType byte, objOID uint32) {
	if objType == 't' {
		bt := c.typeByOID[objOID]
		if bt == nil {
			return
		}
		done, ok := c.beginDrop('t', objOID, c.typeFamilyOIDs(bt)...)
		if !ok {
			return
		}
		defer done()
	} else {
		done, ok := c.beginDrop(objType, objOID)
		if !ok {
			return
		}
		defer done()
	}
	switch objType {
	case 'c':
		con := c.constraints[objOID]
		if con == nil {
			return
		}
		c.dropDependents('c', con.OID)
		if con.IndexOID != 0 {
			c.dropDependents('r', con.IndexOID)
			c.dropDependents('i', con.IndexOID)
		}
		// Find the schema of the owning relation to remove indexes.
		if ownerRel := c.relationByOID[con.RelOID]; ownerRel != nil && c.constraints[con.OID] != nil {
			c.removeConstraint(ownerRel.Schema, con)
		}
	case 'r':
		rel := c.relationByOID[objOID]
		if rel == nil {
			return
		}
		c.cascadeDropRelation(rel)
	case 'i':
		idx := c.indexes[objOID]
		if idx == nil {
			return
		}
		// An index that backs a constraint goes with it.
		// pg: src/backend/catalog/dependency.c — findDependentObjects
		// (DEPENDENCY_INTERNAL: delete the owning object instead)
		if con := c.constraints[idx.ConstraintOID]; con != nil {
			c.dropDependentObject('c', con.OID)
			return
		}
		var childIdxOIDs []uint32
		for oid, child := range c.indexes {
			if child.ParentIndexOID == idx.OID && oid != idx.OID {
				childIdxOIDs = append(childIdxOIDs, oid)
			}
		}
		sort.Slice(childIdxOIDs, func(i, j int) bool { return childIdxOIDs[i] < childIdxOIDs[j] })
		for _, childOID := range childIdxOIDs {
			c.dropDependentObject('i', childOID)
		}
		c.dropDependents('r', idx.OID)
		c.dropDependents('i', idx.OID)
		if c.indexes[idx.OID] == idx {
			c.removeIndex(idx.Schema, idx.Name, idx)
		}
	case 's':
		seq := c.sequenceByOID[objOID]
		if seq == nil {
			return
		}
		c.dropDependents('s', seq.OID)
		if c.sequenceByOID[seq.OID] == seq {
			c.removeSequence(seq.Schema, seq)
		}
	case 'f':
		up := c.userProcs[objOID]
		if up == nil {
			return
		}
		c.dropDependents('f', up.OID)
		if c.userProcs[up.OID] != nil {
			c.removeFunction(up.OID, up.Name)
		}
	case 'g':
		trig := c.triggers[objOID]
		if trig == nil {
			return
		}
		c.removeTrigger(trig)
	case 'p':
		pol := c.policies[objOID]
		if pol == nil {
			return
		}
		c.removePolicy(pol)
	case 'R':
		rule := c.rules[objOID]
		if rule == nil {
			return
		}
		c.removeRule(c.relationByOID[rule.OwnerRelOID], rule)
	case 'E':
		evt := c.eventTriggers[objOID]
		if evt == nil {
			return
		}
		c.removeEventTrigger(evt)
	case 'F':
		for _, fdw := range c.fdws {
			if fdw != nil && fdw.OID == objOID {
				_ = c.dropFdw(fdw, true)
				return
			}
		}
	case 'O':
		if c.operByOID[objOID] != nil {
			c.dropDependents('O', objOID)
			c.removeOperator(objOID)
		}
	case 'm':
		c.cascadeDropAccessMethod(objOID)
	case 'l':
		if l := c.languageByOID(objOID); l != nil {
			c.dropDependents('l', l.OID)
			c.removeLanguage(l)
		}
	case 'q':
		c.cascadeDropOpClass(objOID)
	case 'Q':
		c.cascadeDropOpFamily(objOID)
	case 'P', 'M', 'D', 'C', 'V':
		if o := c.nsObjectByDep(objType, objOID); o != nil {
			c.dropNsDependents(o)
			c.removeNsObject(o)
		}
	case 't':
		bt := c.typeByOID[objOID]
		if bt == nil {
			return
		}
		if bt.Type == 'c' && bt.RelID != 0 {
			if rel := c.relationByOID[bt.RelID]; rel != nil && rel.RelKind == 'c' {
				c.cascadeDropRelation(rel)
			}
			return
		}
		c.cascadeDropTypeUsers(bt, map[uint32]bool{})
		c.dropTypeDependents(bt)
		if c.typeByOID[bt.OID] != nil {
			c.deleteUserType(bt)
		}
	}
}

// cascadeDropRelation drops rel after recursively cascading through its
// auto/internal child relations, normal dependents, and row-type dependents.
func (c *Catalog) cascadeDropRelation(rel *Relation) {
	c.cascadeDropRelationSeen(rel, map[uint32]bool{})
}

func (c *Catalog) cascadeDropRelationSeen(rel *Relation, seen map[uint32]bool) {
	if rel == nil || c.relationByOID[rel.OID] == nil || seen[rel.OID] {
		return
	}
	seen[rel.OID] = true
	for _, d := range c.deps {
		if d.ObjType == 'r' && d.RefType == 'r' && d.RefOID == rel.OID && (d.DepType == DepAuto || d.DepType == DepInternal) {
			if child := c.relationByOID[d.ObjOID]; child != nil && child.OID != rel.OID {
				c.cascadeDropRelationSeen(child, seen)
			}
		}
	}
	if hasNormalDependent(c.relationDependents(rel.OID, 0)) {
		c.dropDependents('r', rel.OID)
	}
	for _, con := range c.partitionForeignKeys(rel) {
		c.dropDependentObject('c', con.OID)
	}
	if rel.RowTypeOID != 0 {
		if bt := c.typeByOID[rel.RowTypeOID]; bt != nil {
			c.cascadeDropTypeUsers(bt, seen)
			c.dropTypeDependents(bt)
		}
	}
	if c.relationByOID[rel.OID] != nil {
		c.removeRelation(rel.Schema, rel.Name, rel)
	}
}

// generateConstraintName generates a default constraint name.
func generateConstraintName(tableName string, columns []string, ctype ConstraintType) string {
	switch ctype {
	case ConstraintPK:
		return tableName + "_pkey"
	case ConstraintUnique:
		return tableName + "_" + strings.Join(columns, "_") + "_key"
	case ConstraintFK:
		return tableName + "_" + strings.Join(columns, "_") + "_fkey"
	case ConstraintCheck:
		if len(columns) > 0 {
			return tableName + "_" + strings.Join(columns, "_") + "_check"
		}
		return tableName + "_check"
	case ConstraintExclude:
		return tableName + "_" + strings.Join(columns, "_") + "_excl"
	default:
		return tableName + "_con"
	}
}

// indexOfAttNum returns the column index in rel whose AttNum is attnum, or -1.
func indexOfAttNum(rel *Relation, attnum int16) int {
	for i, col := range rel.Columns {
		if col.AttNum == attnum {
			return i
		}
	}
	return -1
}

// exclOpSchemasOrNil keeps an EXCLUDE clause's operator schemas only when one
// of them is named.
func exclOpSchemasOrNil(schemas []string) []string {
	for _, sc := range schemas {
		if sc != "" {
			return slices.Clone(schemas)
		}
	}
	return nil
}
