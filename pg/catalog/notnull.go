package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// notNullSpec is one not-null constraint a CREATE TABLE makes: a column's
// NOT NULL, a table's NOT NULL col (PostgreSQL 18), one a LIKE copies, or the
// one a key, serial or identity column needs. PostgreSQL 18 gathers them into
// the statement's nnconstraints.
type notNullSpec struct {
	column    string
	name      string // "" when the statement names none
	noInherit bool
	implicit  bool // a key's, serial's or identity's, which the statement does not write
}

// collectNotNullSpecs gathers the not-null constraints a CREATE TABLE
// writes, in PostgreSQL 18's order: each column's and each table
// constraint's in the order the elements stand, the ones a LIKE copies from
// its table, then the ones a primary key gives its columns. It refuses what
// parse analysis refuses while it gathers them: NO INHERIT on a partitioned
// table, NO INHERIT on a column that is a key, serial or identity, and a
// column's two not-null constraints that disagree.
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition,
// transformTableConstraint, transformTableLikeClause, transformIndexConstraint
func (c *Catalog) collectNotNullSpecs(stmt *nodes.CreateStmt) ([]notNullSpec, error) {
	partitioned := stmt.Partspec != nil
	var specs []notNullSpec
	var elts []nodes.Node
	if stmt.TableElts != nil {
		elts = append(elts, stmt.TableElts.Items...)
	}
	if stmt.Constraints != nil {
		elts = append(elts, stmt.Constraints.Items...)
	}
	for _, elt := range elts {
		switch n := elt.(type) {
		case *nodes.ColumnDef:
			colSpecs, err := columnNotNullSpecs(n, partitioned)
			if err != nil {
				return nil, err
			}
			specs = append(specs, colSpecs...)
		case *nodes.Constraint:
			if n.Contype != nodes.CONSTR_NOTNULL {
				continue
			}
			if partitioned && n.IsNoInherit {
				return nil, errPartitionedNoInheritNotNull()
			}
			specs = append(specs, notNullSpec{column: notNullColumn(n), name: n.Conname, noInherit: n.IsNoInherit})
		case *nodes.TableLikeClause:
			// A LIKE copies its table's not-null constraints whatever its
			// options say, with their names, in name order. A table the
			// LIKE cannot find is refused where the LIKE is read.
			if n.Relation == nil {
				continue
			}
			src := c.systemRelationNamed(n.Relation.Schemaname, n.Relation.Relname)
			if src == nil {
				var err error
				if _, src, err = c.findRelation(n.Relation.Schemaname, n.Relation.Relname); err != nil {
					continue
				}
			}
			var copied []notNullSpec
			// A system catalog's are its primary key's (notNullConstraintName).
			if c.isSystemRelation(src) {
				for _, col := range src.Columns {
					if col.NotNull {
						copied = append(copied, notNullSpec{column: col.Name, name: c.notNullConstraintName(src, col.AttNum)})
					}
				}
			}
			for _, con := range c.consByRel[src.OID] {
				if con.Type == ConstraintNotNull && len(con.Columns) == 1 && int(con.Columns[0]) <= len(src.Columns) {
					copied = append(copied, notNullSpec{column: src.Columns[con.Columns[0]-1].Name, name: con.Name, noInherit: con.ConNoInherit})
				}
			}
			slices.SortStableFunc(copied, func(a, b notNullSpec) int { return strings.Compare(a.name, b.name) })
			specs = append(specs, copied...)
		}
	}
	// A key column the statement already makes not-null keeps its first
	// not-null constraint, which must not be NO INHERIT; any other takes
	// one of its own.
	for _, elt := range elts {
		con, ok := elt.(*nodes.Constraint)
		if !ok || con.Contype != nodes.CONSTR_PRIMARY {
			continue
		}
		for _, key := range stringListItems(con.Keys) {
			first := slices.IndexFunc(specs, func(s notNullSpec) bool { return s.column == key })
			if first < 0 {
				specs = append(specs, notNullSpec{column: key, implicit: true})
				continue
			}
			if specs[first].noInherit {
				return nil, &Error{Code: CodeSyntaxError,
					Message: fmt.Sprintf("conflicting NO INHERIT declaration for not-null constraint on column %q", key)}
			}
		}
	}
	return specs, nil
}

// columnNotNullSpecs returns the not-null constraints a column definition
// writes, and the one it needs for being a key, serial or identity when it
// writes none, refusing what transformColumnDefinition refuses of them.
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition
func columnNotNullSpecs(cd *nodes.ColumnDef, partitioned bool) ([]notNullSpec, error) {
	serial := isSerialType(cd.TypeName) != 0
	need, disallowNoInherit := serial, serial
	var constraints []*nodes.Constraint
	if cd.Constraints != nil {
		for _, item := range cd.Constraints.Items {
			if con, ok := item.(*nodes.Constraint); ok {
				constraints = append(constraints, con)
				if con.Contype == nodes.CONSTR_IDENTITY || con.Contype == nodes.CONSTR_PRIMARY {
					disallowNoInherit = true
				}
			}
		}
	}
	var specs []notNullSpec
	for _, con := range constraints {
		switch con.Contype {
		case nodes.CONSTR_IDENTITY:
			if len(specs) == 0 {
				need = true
			}
		case nodes.CONSTR_PRIMARY:
			need = true
		case nodes.CONSTR_NOTNULL:
			if partitioned && con.IsNoInherit {
				return nil, errPartitionedNoInheritNotNull()
			}
			conflictingNoInherit := &Error{Code: CodeSyntaxError,
				Message: fmt.Sprintf("conflicting NO INHERIT declarations for not-null constraints on column %q", cd.Colname)}
			if disallowNoInherit && con.IsNoInherit {
				return nil, conflictingNoInherit
			}
			if len(specs) == 0 {
				need = false
				specs = append(specs, notNullSpec{column: cd.Colname, name: con.Conname, noInherit: con.IsNoInherit})
				continue
			}
			first := &specs[0]
			if con.Conname != "" && first.name != "" && first.name != con.Conname {
				// An elog, which carries no SQLSTATE of its own.
				return nil, &Error{Code: CodeInternalError,
					Message: fmt.Sprintf("conflicting not-null constraint names %q and %q", first.name, con.Conname)}
			}
			if first.noInherit != con.IsNoInherit {
				return nil, conflictingNoInherit
			}
			if first.name == "" {
				first.name = con.Conname
			}
		}
	}
	if need && len(specs) == 0 {
		specs = append(specs, notNullSpec{column: cd.Colname, implicit: true})
	}
	return specs, nil
}

// notNullColumn returns the column a table's NOT NULL constraint names.
func notNullColumn(con *nodes.Constraint) string {
	if cols := stringListItems(con.Keys); len(cols) > 0 {
		return cols[0]
	}
	return ""
}

// errPartitionedNoInheritNotNull is PostgreSQL 18's refusal of a NO INHERIT
// not-null constraint on a partitioned table, which every partition must
// share.
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition
func errPartitionedNoInheritNotNull() error {
	return &Error{Code: CodeFeatureNotSupported, Message: "not-null constraints on partitioned tables cannot be NO INHERIT"}
}

// mergeNotNullSpecs merges the not-null constraints a CREATE TABLE writes
// into its columns, after the columns its parents give it are merged, as
// PostgreSQL 18's AddRelationNotNullConstraints does: a column holds one
// not-null constraint, which takes the name one of its specifications gives
// and refuses two names or two NO INHERIT markings, and one a parent passes
// on cannot be NO INHERIT. A merged constraint is local; its inheritance
// count stays the number of parents that pass one on. It returns the
// columns of colDefs whose constraints the statement writes, in the order
// PostgreSQL makes them, a key column's last, and the refusal, which
// PostgreSQL raises once the relation exists.
//
// pg: src/backend/catalog/heap.c — AddRelationNotNullConstraints
func mergeNotNullSpecs(specs []notNullSpec, colDefs []ColumnDef, colIndex map[string]int, relName string) ([]int, error) {
	specs = append([]notNullSpec(nil), specs...)
	var givenNames []string
	var order []int
	for outer := 0; outer < len(specs); outer++ {
		spec := &specs[outer]
		idx, ok := colIndex[spec.column]
		if !ok {
			if spec.implicit {
				// The key's own check refuses a column it names that does
				// not exist.
				continue
			}
			if isSystemColumnName(spec.column) {
				return order, refuseNotNullSystemColumn.error(spec.column)
			}
			return order, &Error{Code: CodeUndefinedColumn,
				Message: fmt.Sprintf("column %q of relation %q does not exist", spec.column, relName)}
		}
		for rest := outer + 1; rest < len(specs); {
			other := specs[rest]
			if other.column != spec.column {
				rest++
				continue
			}
			if other.noInherit != spec.noInherit {
				return order, &Error{Code: CodeSyntaxError,
					Message: fmt.Sprintf("conflicting NO INHERIT declaration for not-null constraint on column %q", spec.column)}
			}
			if other.name != "" {
				if spec.name == "" {
					spec.name = other.name
				} else if spec.name != other.name {
					return order, &Error{Code: CodeSyntaxError,
						Message: fmt.Sprintf("conflicting not-null constraint names %q and %q", spec.name, other.name)}
				}
			}
			specs = append(specs[:rest], specs[rest+1:]...)
		}
		cd := &colDefs[idx]
		if spec.noInherit && cd.NotNullInhCount > 0 {
			return order, &Error{Code: CodeDatatypeMismatch,
				Message: fmt.Sprintf("cannot define not-null constraint with NO INHERIT on column %q", spec.column)}
		}
		if spec.name != "" {
			for _, given := range givenNames {
				if given == spec.name {
					return order, &Error{Code: CodeDuplicateObject,
						Message: fmt.Sprintf("constraint %q for relation %q already exists", spec.name, relName)}
				}
			}
			givenNames = append(givenNames, spec.name)
		}
		cd.NotNullLocal = true
		order = append(order, idx)
		if spec.implicit && spec.name == "" && !spec.noInherit {
			// The key sets the column NOT NULL itself.
			continue
		}
		cd.NotNull = true
		cd.NotNullConName = spec.name
		cd.NotNullNoInherit = spec.noInherit
	}
	return order, nil
}

// findNotNullConstraint returns rel's PostgreSQL 18 not-null constraint on
// the column attnum, or nil.
func (c *Catalog) findNotNullConstraint(rel *Relation, attnum int16) *Constraint {
	if rel == nil {
		return nil
	}
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == attnum {
			return con
		}
	}
	return nil
}

// setNotNullNoInherit marks rel's not-null constraint on attnum NO INHERIT,
// when noInherit says so.
func (c *Catalog) setNotNullNoInherit(rel *Relation, attnum int16, noInherit bool) {
	if !noInherit {
		return
	}
	if con := c.findNotNullConstraint(rel, attnum); con != nil {
		con.ConNoInherit = true
	}
}

// atAddNotNullConstraint runs ALTER TABLE ... ADD [CONSTRAINT name] NOT NULL
// col (PostgreSQL 18). A column holds one not-null constraint: when it has
// one, the statement merges with it, refusing another NO INHERIT marking, a
// valid constraint over a NOT VALID one, or, at the table it names, another
// name, and goes no further. Otherwise the column takes a new constraint,
// NOT VALID when the statement says so, which every child takes under the
// same name unless it is NO INHERIT; ONLY refuses a table with children.
//
// pg: src/backend/commands/tablecmds.c — ATAddCheckNNConstraint;
// src/backend/catalog/heap.c — AddRelationNewConstraints;
// src/backend/catalog/pg_constraint.c — AdjustNotNullInheritance
func (c *Catalog) atAddNotNullConstraint(rel *Relation, con *nodes.Constraint, recurse, recursing bool) error {
	if !recursing && rel.RelKind == 'p' && con.IsNoInherit {
		// pg: src/backend/parser/parse_utilcmd.c — transformTableConstraint
		return errPartitionedNoInheritNotNull()
	}
	colName := notNullColumn(con)
	idx, ok := rel.colByName[colName]
	if !ok {
		if hasSystemColumn(rel, colName) {
			return refuseNotNullSystemColumn.error(colName)
		}
		return &Error{Code: CodeUndefinedColumn,
			Message: fmt.Sprintf("column %q of relation %q does not exist", colName, rel.Name)}
	}
	col := rel.Columns[idx]
	isLocal := !recursing
	if existing := c.findNotNullConstraint(rel, col.AttNum); existing != nil {
		if con.IsNoInherit != existing.ConNoInherit {
			return &Error{Code: CodeObjectNotInPrerequisiteState,
				Message: fmt.Sprintf("cannot change NO INHERIT status of NOT NULL constraint %q on relation %q", existing.Name, rel.Name)}
		}
		if !con.SkipValidation && !existing.Validated {
			return &Error{Code: CodeObjectNotInPrerequisiteState,
				Message: fmt.Sprintf("incompatible NOT VALID constraint %q on relation %q", existing.Name, rel.Name)}
		}
		if isLocal && con.Conname != "" && con.Conname != existing.Name {
			if !existing.nameGuessed {
				return &Error{Code: CodeObjectNotInPrerequisiteState,
					Message: fmt.Sprintf("cannot create not-null constraint %q on column %q of table %q", con.Conname, colName, rel.Name)}
			}
			// The sync records no NOT NULL constraint's name, so the server's
			// may be the one the statement names, which PostgreSQL 18 takes.
			if err := c.checkExplicitConstraintNameFree(rel.OID, con.Conname); err != nil {
				return err
			}
			c.nameConstraint(existing, con.Conname)
			existing.nameGuessed = false
		}
		if isLocal {
			existing.ConIsLocal = true
		} else {
			existing.ConInhCount++
		}
		return nil
	}
	name := con.Conname
	chosen := name == ""
	if !chosen {
		if err := c.checkExplicitConstraintNameFree(rel.OID, name); err != nil {
			return err
		}
	} else {
		name = c.chooseNotNullConstraintName(rel, colName)
	}
	children := c.findChildRelations(rel.OID)
	if !con.IsNoInherit && !recurse && len(children) > 0 {
		return &Error{Code: CodeInvalidTableDefinition, Message: "constraint must be added to child tables too"}
	}
	var inhCount int16
	if recursing {
		inhCount = 1
	}
	col.NotNull = true
	if err := c.ensureNotNullConstraintWithInh(rel.Schema, rel, col, name, isLocal, inhCount); err != nil {
		return err
	}
	nn := c.findNotNullConstraint(rel, col.AttNum)
	nn.ConNoInherit = con.IsNoInherit
	nn.Validated = !con.SkipValidation
	nn.nameChosen = chosen && !nn.nameGuessed
	if con.IsNoInherit {
		return nil
	}
	named := *con
	named.Conname = name
	for _, childOID := range children {
		child := c.relationByOID[childOID]
		if child == nil {
			continue
		}
		if err := c.atAddNotNullConstraint(child, &named, recurse, true); err != nil {
			return err
		}
	}
	return nil
}

// constraintNamed returns rel's constraint of the name, or nil.
func (c *Catalog) constraintNamed(rel *Relation, name string) *Constraint {
	for _, con := range c.consByRel[rel.OID] {
		if con.Name == name {
			return con
		}
	}
	return nil
}

// alterNotNullInheritability runs ALTER CONSTRAINT ... [NO] INHERIT on a
// not-null constraint, after ATExecAlterConstraint's checks. A constraint
// already so marked changes nothing. NO INHERIT leaves each direct child's
// constraint as its own, one parent fewer; INHERIT passes the constraint on
// to the direct children as SET NOT NULL does, and through them to the
// descendants that take a new one.
//
// pg: src/backend/commands/tablecmds.c — ATExecAlterConstrInheritability
func (c *Catalog) alterNotNullInheritability(rel *Relation, con *Constraint, noInherit bool) error {
	if con.ConNoInherit == noInherit {
		return nil
	}
	con.ConNoInherit = noInherit
	if len(con.Columns) != 1 || int(con.Columns[0]) > len(rel.Columns) {
		return nil
	}
	colName := rel.Columns[con.Columns[0]-1].Name
	for _, childOID := range c.findChildRelations(rel.OID) {
		child := c.relationByOID[childOID]
		if child == nil {
			continue
		}
		if noInherit {
			if ci, ok := child.colByName[colName]; ok {
				if childCon := c.findNotNullConstraint(child, child.Columns[ci].AttNum); childCon != nil && childCon.ConInhCount > 0 {
					childCon.ConInhCount--
					childCon.ConIsLocal = true
				}
			}
			continue
		}
		if err := c.setNotNullTreeNamed(child, colName, con.Name, true, true); err != nil {
			return err
		}
	}
	return nil
}

// validateNotNullConstraint runs VALIDATE CONSTRAINT on a not-null
// constraint: a NOT VALID one becomes valid, and so does the constraint on
// the column of every descendant it reaches, which ONLY refuses. A valid one
// changes nothing.
//
// pg: src/backend/commands/tablecmds.c — ATExecValidateConstraint,
// QueueNNConstraintValidation
func (c *Catalog) validateNotNullConstraint(rel *Relation, con *Constraint, recurse bool) error {
	if con.Validated {
		return nil
	}
	if !con.ConNoInherit && len(con.Columns) == 1 && int(con.Columns[0]) <= len(rel.Columns) {
		colName := rel.Columns[con.Columns[0]-1].Name
		var descendants []*Constraint
		for _, oid := range c.findAllDescendants(rel.OID) {
			child := c.relationByOID[oid]
			if child == nil {
				continue
			}
			if !recurse {
				return &Error{Code: CodeInvalidTableDefinition, Message: "constraint must be validated on child tables too"}
			}
			if ci, ok := child.colByName[colName]; ok {
				if childCon := c.findNotNullConstraint(child, child.Columns[ci].AttNum); childCon != nil {
					descendants = append(descendants, childCon)
				}
			}
		}
		for _, childCon := range descendants {
			childCon.Validated = true
		}
	}
	con.Validated = true
	return nil
}

// findAllDescendants returns the relations below rel in its inheritance or
// partition tree, each once.
func (c *Catalog) findAllDescendants(oid uint32) []uint32 {
	seen := map[uint32]bool{oid: true}
	var out []uint32
	queue := []uint32{oid}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, child := range c.findChildRelations(cur) {
			if !seen[child] {
				seen[child] = true
				out = append(out, child)
				queue = append(queue, child)
			}
		}
	}
	return out
}

// notNullConstraintChanged reports whether a column NOT NULL in both
// catalogs holds a not-null constraint whose NO INHERIT marking, validity or
// name differs, or that the table takes as its own (PostgreSQL 18).
func notNullConstraintChanged(from, to *Catalog, fromRel, toRel *Relation, a, b *Column) bool {
	if !a.NotNull || !b.NotNull || !from.release.notNullConstraints || !to.release.notNullConstraints {
		return false
	}
	x, y := from.findNotNullConstraint(fromRel, a.AttNum), to.findNotNullConstraint(toRel, b.AttNum)
	return x != nil && y != nil && (x.ConNoInherit != y.ConNoInherit || x.Validated != y.Validated || notNullRenamed(x, y) ||
		notNullBecomesLocal(fromRel, toRel, x, y))
}

// notNullBecomesLocal reports whether an ordinary table takes as its own a
// not-null constraint it only inherits, and still inherits: SET NOT NULL
// marks it so. Locality counts for an ordinary table alone, as the sync
// records it (not_null_inherited). The reverse is not reported: no ALTER
// makes a table's own constraint one it only inherits (DROP NOT NULL and
// DROP CONSTRAINT refuse an inherited one, 42P16).
//
// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull
func notNullBecomesLocal(fromRel, toRel *Relation, x, y *Constraint) bool {
	return x != nil && y != nil && !x.ConIsLocal && x.ConInhCount > 0 && y.ConIsLocal && y.ConInhCount > 0 &&
		fromRel.RelKind == 'r' && fromRel.PartitionOf == 0 && toRel.RelKind == 'r' && toRel.PartitionOf == 0
}

// notNullRenamed reports whether a kept not-null constraint x takes the
// target's name y. Only a name the server holds counts: the catalog guesses
// one for a snapshot that records none (LoadMetadata, nameGuessed), which a
// RENAME would name wrongly. A target statement that names no constraint
// (nameChosen, a bare NOT NULL) keeps the source's: an SDL written before the
// sync read these names states none. An inherited constraint takes its
// parent's name, so only one neither side inherits counts: the parent's
// rename renames the copies.
func notNullRenamed(x, y *Constraint) bool {
	return x != nil && y != nil && x.Name != y.Name && !x.nameGuessed && !y.nameGuessed && !y.nameChosen &&
		x.ConInhCount == 0 && y.ConInhCount == 0
}

// notNullRenamedAt reports whether the migration renames rel's not-null
// constraint x in place, to y's name (planNotNullRenames). One the migration
// drops and adds again takes y's name then.
func notNullRenamedAt(from, to *Catalog, rel *Relation, x, y *Constraint) bool {
	if !notNullRenamed(x, y) || notNullReplaced(x, y) || rel == nil {
		return false
	}
	i := indexOfAttNum(rel, x.Columns[0])
	if i < 0 {
		return false
	}
	name, ok := planNotNullRenames(from, to, rel).renamed[rel.Columns[i].Name]
	return ok && name == y.Name
}

// notNullNameAfterRename is the name rel's kept not-null constraint x holds
// once the renames notNullRenamedAt finds have run, which run before the
// migration's other changes: y's, when the migration renames x or the
// constraint of the ancestor x is the inherited copy of, and x's otherwise.
func notNullNameAfterRename(from, to *Catalog, rel *Relation, x, y *Constraint) string {
	if x == nil || y == nil {
		return ""
	}
	if notNullRenamedAt(from, to, rel, x, y) {
		return y.Name
	}
	if x.ConInhCount == 0 || rel == nil {
		return x.Name
	}
	i := indexOfAttNum(rel, x.Columns[0])
	if i < 0 {
		return x.Name
	}
	colName := rel.Columns[i].Name
	seen := map[uint32]bool{rel.OID: true}
	queue := relationParents(rel)
	for len(queue) > 0 {
		oid := queue[0]
		queue = queue[1:]
		if seen[oid] {
			continue
		}
		seen[oid] = true
		parent := from.relationByOID[oid]
		px, py := notNullConstraintPair(from, to, parent, colName)
		if px == nil || px.Name != x.Name {
			continue
		}
		if px.ConInhCount == 0 {
			if notNullRenamedAt(from, to, parent, px, py) {
				return py.Name
			}
			return x.Name
		}
		queue = append(queue, relationParents(parent)...)
	}
	return x.Name
}

// notNullAddConstraintSQL writes the ALTER TABLE ... ADD CONSTRAINT that
// makes con, as pg_get_constraintdef writes a not-null constraint: NOT NULL
// col, NO INHERIT, NOT VALID.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_constraintdef_worker
func notNullAddConstraintSQL(alterStmt, tableName string, con *Constraint, colName string) string {
	sql := fmt.Sprintf("%s %s ADD CONSTRAINT %s NOT NULL %s", alterStmt, tableName, quoteIdentifier(con.Name), quoteIdentifier(colName))
	if con.ConNoInherit {
		sql += " NO INHERIT"
	}
	return sql + constraintValidityClause(con)
}

// notNullSetMakes reports whether ALTER COLUMN ... SET NOT NULL, which
// PostgreSQL 12 to 17 take, makes con on a column that holds no not-null
// constraint, or makes the one it inherits its own: valid, inheritable, and
// under name, the name the statement gives it. Writing SET NOT NULL there
// rather than ADD CONSTRAINT keeps the syntax PostgreSQL 18 added for the
// constraints only it states.
//
// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull
func notNullSetMakes(con *Constraint, name string) bool {
	return con != nil && con.Validated && !con.ConNoInherit && con.Name == name
}

// notNullSetNameFree reports whether SET NOT NULL on rel's column colName,
// run during a migration from from to to, can take name: PostgreSQL 18
// chooses a name no constraint of the schema holds, of rel's or of a
// descendant the constraint reaches, and numbers the default otherwise
// (ChooseConstraintName). A constraint of either catalog holding name there
// makes it false, but for the not-null constraints on the column the
// statement makes or the migration makes after it: rel's in from, which the
// migration replaces, rel's in to, and its descendants' in to that only
// inherit it. later counts the descendants' own in to with them, where the
// migration adds those after the statement; where it adds them before, as
// it does a rebuilt column's (deferredRootNotNull), they hold the name when
// the statement runs.
//
// pg: src/backend/catalog/pg_constraint.c — ChooseConstraintName
func notNullSetNameFree(from, to *Catalog, rel *Relation, colName, name string, later bool) bool {
	if rel == nil || rel.Schema == nil {
		return false
	}
	for _, c := range []*Catalog{from, to} {
		if c == nil {
			continue
		}
		namespaces := make(map[uint32]bool)
		if s := c.GetSchema(rel.Schema.Name); s != nil {
			namespaces[s.OID] = true
		}
		// The not-null constraints on the column the statement makes.
		made := make(map[uint32]bool)
		if r := c.GetRelation(rel.Schema.Name, rel.Name); r != nil {
			tree := []*Relation{r}
			seen := map[uint32]bool{r.OID: true}
			for i := 0; i < len(tree); i++ {
				t := tree[i]
				if t.Schema != nil {
					namespaces[t.Schema.OID] = true
				}
				if idx, ok := t.colByName[colName]; ok && (c == to || t == r) {
					if nn := c.findNotNullConstraint(t, t.Columns[idx].AttNum); nn != nil && (t == r || !nn.ConIsLocal || later) {
						made[nn.OID] = true
					}
				}
				for _, oid := range c.findChildRelations(t.OID) {
					if child := c.relationByOID[oid]; child != nil && !seen[oid] {
						seen[oid] = true
						tree = append(tree, child)
					}
				}
			}
		}
		for _, con := range c.constraints {
			if con.Name != name || made[con.OID] {
				continue
			}
			ns := con.Namespace
			if ns == 0 {
				if owner := c.relationByOID[con.RelOID]; owner != nil && owner.Schema != nil {
					ns = owner.Schema.OID
				}
			}
			if namespaces[ns] {
				return false
			}
		}
		for typeOID, dt := range c.domainTypes {
			if bt := c.typeByOID[typeOID]; bt != nil && namespaces[bt.Namespace] {
				for _, dc := range dt.allConstraints() {
					if dc.Name == name {
						return false
					}
				}
			}
		}
	}
	return true
}

// notNullAddedAfter returns the column's NOT VALID not-null constraint the
// table declares, which no column clause writes, so the migration adds it
// once the column exists.
func notNullAddedAfter(c *Catalog, rel *Relation, col *Column) *Constraint {
	if c == nil || !c.release.notNullConstraints || rel == nil || !col.NotNull {
		return nil
	}
	if nn := c.findNotNullConstraint(rel, col.AttNum); nn != nil && !nn.Validated && nn.ConIsLocal {
		return nn
	}
	return nil
}

// notNullAddedWithClauses returns the column's not-null constraint when the
// table declares it NO INHERIT or NOT VALID, which SET NOT NULL does not
// make.
func notNullAddedWithClauses(c *Catalog, rel *Relation, col *Column) *Constraint {
	if c == nil || !c.release.notNullConstraints || rel == nil || !col.NotNull {
		return nil
	}
	if nn := c.findNotNullConstraint(rel, col.AttNum); nn != nil && nn.ConIsLocal && (nn.ConNoInherit || !nn.Validated) {
		return nn
	}
	return nil
}

// ancestorInheritingNotNull reports whether the column takes its not-null
// constraint only from a parent whose constraint on the column becomes
// inheritable in the migration: ALTER CONSTRAINT ... INHERIT passes it on.
func ancestorInheritingNotNull(from, to *Catalog, diff *SchemaDiff, fromRel, toRel *Relation, col *Column) bool {
	if from == nil || to == nil || diff == nil || fromRel == nil || toRel == nil || !to.release.notNullConstraints {
		return false
	}
	if nn := to.findNotNullConstraint(toRel, col.AttNum); nn == nil || nn.ConIsLocal {
		return false
	}
	for _, poid := range fromRel.InhParents {
		parent := from.relationByOID[poid]
		if parent == nil || parent.Schema == nil {
			continue
		}
		toParent := to.GetRelation(parent.Schema.Name, parent.Name)
		pi, ok := parent.colByName[col.Name]
		if toParent == nil || !ok {
			continue
		}
		ti, ok := toParent.colByName[col.Name]
		if !ok {
			continue
		}
		x, y := from.findNotNullConstraint(parent, parent.Columns[pi].AttNum), to.findNotNullConstraint(toParent, toParent.Columns[ti].AttNum)
		if x != nil && y != nil && x.ConNoInherit && !y.ConNoInherit {
			return true
		}
	}
	return false
}

// notNullConstraintChangeOps changes a not-null constraint a column keeps
// across the migration in place, as PostgreSQL 18 alters one: ALTER
// CONSTRAINT ... [NO] INHERIT, VALIDATE CONSTRAINT for one that becomes
// valid, or, for one that becomes NOT VALID, the drops and adds
// notNullReplacementOps writes. A constraint the table only inherits follows
// its parent's change, unless it is validated on its own. The parent's ops
// run before its children's, so a child that drops the NOT NULL it then
// holds as its own can.
func notNullConstraintChangeOps(from, to *Catalog, nnTracker *nnMigrationNameTracker, tableName string, rel RelationDiffEntry, col ColumnDiffEntry, relOID uint32) []MigrationOp {
	if rel.From == nil || rel.To == nil || col.From == nil || col.To == nil || !notNullConstraintChanged(from, to, rel.From, rel.To, col.From, col.To) {
		return nil
	}
	// A column rebuilt for its generation takes its constraint with the
	// ADD COLUMN that brings it back.
	if generatedColumnRebuilt(col.From, col.To) {
		return nil
	}
	x, y := from.findNotNullConstraint(rel.From, col.From.AttNum), to.findNotNullConstraint(rel.To, col.To.AttNum)
	op := func(phase MigrationPhase, sql string) MigrationOp {
		return MigrationOp{
			Type:          OpAlterTable,
			SchemaName:    rel.SchemaName,
			ObjectName:    rel.Name,
			SQL:           sql,
			Transactional: true,
			Phase:         phase,
			ObjType:       'r',
			ObjOID:        relOID,
			Priority:      PriorityColumn,
		}
	}
	if notNullReplaced(x, y) {
		if notNullReplacedAbove(from, to, rel.From, col.To.Name) {
			return nil
		}
		// Tables whose descendants inherit from more than one of them
		// replace theirs together, written by the first.
		group := []*Relation{rel.From}
		if !y.ConNoInherit {
			group = notNullReplacedCoParents(from, to, rel.From, col.To.Name)
			if group[0] != rel.From {
				return nil
			}
		}
		// A descendant's identity column needs its NOT NULL, which the
		// drop takes from it, so its DROP IDENTITY goes first.
		// A descendant several of the group reach drops it once.
		var ops []MigrationOp
		identityDropped := make(map[uint32]bool)
		for _, m := range group {
			for _, d := range identityDroppedBelow(from, to, m, col.To.Name) {
				if !identityDropped[d.OID] {
					identityDropped[d.OID] = true
					ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP IDENTITY", migrationTableName(d), quoteIdentifier(col.To.Name))))
				}
			}
		}
		if len(group) > 1 {
			locals := make([]bool, len(group))
			for i := range locals {
				locals[i] = true
			}
			return append(ops, notNullGroupReplacementOps(from, to, nnTracker, group, locals, col.To.Name, op)...)
		}
		return append(ops, notNullReplacementOps(from, to, nnTracker, rel.From, rel.To, col.To.Name, x.ConIsLocal, op)...)
	}
	if !y.ConIsLocal && (x.Validated || !y.Validated || ancestorValidatingNotNull(from, to, rel.From, col.To.Name)) {
		return nil
	}
	var ops []MigrationOp
	// A renamed constraint took its name first, before any table's other
	// changes (notNullRenameOps): PhaseMain runs a parent's ops before its
	// children's, which then name their copies as the rename left them, and
	// a constraint the migration adds may take the name it frees.
	name := notNullNameAfterRename(from, to, rel.From, x, y)
	switch {
	case !x.ConNoInherit && y.ConNoInherit && notNullNoInheritAfter(to, rel.To, col.To):
		// A primary key the migration adds refuses a NO INHERIT one, so the
		// change waits for the end; the table names the constraint as the
		// source does unless a comment renamed it.
		deferred := notNullNoInheritAfterOps(from, to, rel.SchemaName, rel.To, col.To)
		deferred[0].SQL = fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s NO INHERIT", tableName, quoteIdentifier(keptNotNullName(from, to, rel.From, x, y)))
		ops = append(ops, deferred...)
	case !x.ConNoInherit && y.ConNoInherit:
		// PhaseMain orders the tables parent first, so a parent's change
		// makes a child's constraint its own before the child changes it.
		ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s NO INHERIT", tableName, quoteIdentifier(name))))
	case x.ConNoInherit && !y.ConNoInherit:
		ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s INHERIT", tableName, quoteIdentifier(name))))
	}
	if !x.Validated && y.Validated {
		ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s VALIDATE CONSTRAINT %s", tableName, quoteIdentifier(name))))
	}
	// SET NOT NULL marks a constraint the table only inherits its own,
	// keeping its name and validity, and changes no descendant's.
	if notNullBecomesLocal(rel.From, rel.To, x, y) && !notNullReplacedAbove(from, to, rel.From, col.To.Name) {
		ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL", tableName, quoteIdentifier(col.To.Name))))
	}
	return ops
}

// notNullReplaced reports whether a table's own not-null constraint becomes
// NOT VALID, which only dropping and adding it again does: ALTER
// CONSTRAINT refuses NOT VALID.
func notNullReplaced(x, y *Constraint) bool {
	return x != nil && y != nil && x.Validated && !y.Validated && y.ConIsLocal
}

// notNullPassedDown reports whether a table only inherits a not-null
// constraint that becomes NOT VALID: its parent's drop removes it, and its
// parent's add brings it back.
func notNullPassedDown(x, y *Constraint) bool {
	return x != nil && y != nil && x.Validated && !y.Validated && !y.ConIsLocal
}

// notNullReplacedAbove reports whether a table above rel replaces its
// constraint on the column, through tables that only inherit it:
// notNullReplacementOps then replaces rel's too, in the order PostgreSQL
// needs.
func notNullReplacedAbove(from, to *Catalog, rel *Relation, colName string) bool {
	for _, poid := range relationParents(rel) {
		parent := from.relationByOID[poid]
		x, y := notNullConstraintPair(from, to, parent, colName)
		if notNullReplaced(x, y) || notNullPassedDown(x, y) && notNullReplacedAbove(from, to, parent, colName) {
			return true
		}
	}
	return false
}

// notNullReplacementOps makes rel's constraint on the column NOT VALID, and
// with it those of the descendants that hold theirs as their own, as
// PostgreSQL allows: a constraint still inherited cannot be dropped, so rel's
// goes first, then each such descendant's is dropped and added again, and
// rel's add comes last, merging with theirs. A table that only inherits the
// constraint is dropped and added with its parent's. Each op keeps the
// table's unchanged comment, and the name tracker hears of the names. local
// says whether rel holds its constraint as its own when the ops run; one it
// only inherits is gone with its parent's drop.
func notNullReplacementOps(from, to *Catalog, nnTracker *nnMigrationNameTracker, fromRel, toRel *Relation, colName string, local bool, op func(MigrationPhase, string) MigrationOp) []MigrationOp {
	x, y := notNullConstraintPair(from, to, fromRel, colName)
	tableName := migrationTableName(fromRel)
	if y.ConNoInherit {
		// The target reaches no child: NO INHERIT first leaves each child
		// its copy as its own, and the drop and add touch only this table.
		// A child the target holds NOT VALID replaces its copy then.
		var ops, children []MigrationOp
		if !x.ConNoInherit {
			ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s NO INHERIT", tableName, quoteIdentifier(x.Name))))
			for _, childOID := range from.findChildRelations(fromRel.OID) {
				child := from.relationByOID[childOID]
				if cx, cy := notNullConstraintPair(from, to, child, colName); notNullReplaced(cx, cy) {
					children = append(children, notNullReplacementOps(from, to, nnTracker, child, to.GetRelation(child.Schema.Name, child.Name), colName, true, op)...)
				}
			}
		}
		ops = append(ops,
			op(PhaseMain, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", tableName, quoteIdentifier(x.Name))),
			op(PhaseMain, notNullAddConstraintSQL("ALTER TABLE", tableName, y, colName)))
		ops = append(ops, keptNotNullComment(from, to, fromRel, x, y, op)...)
		if nnTracker != nil && fromRel.Schema != nil {
			nnTracker.remove(fromRel.Schema.OID, x.Name)
			nnTracker.add(fromRel.Schema.OID, y.Name)
		}
		return append(ops, children...)
	}
	return notNullGroupReplacementOps(from, to, nnTracker, []*Relation{fromRel}, []bool{local}, colName, op)
}

// notNullGroupReplacementOps replaces the inheritable constraints on the
// column of tables whose descendants inherit from more than one of them, as
// notNullReplacementOps does one table's: a child's copy survives while any
// parent holds the constraint and keeps its validity, so every table's
// constraint is dropped before any is added again. locals[i] is
// notNullReplacementOps' local for members[i].
func notNullGroupReplacementOps(from, to *Catalog, nnTracker *nnMigrationNameTracker, members []*Relation, locals []bool, colName string, op func(MigrationPhase, string) MigrationOp) []MigrationOp {
	var ops []MigrationOp
	for i, m := range members {
		// A descendant's constraint it only inherits went with its
		// parent's, unless its parent's NO INHERIT has made it its own.
		if x, _ := notNullConstraintPair(from, to, m, colName); locals[i] {
			ops = append(ops, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", migrationTableName(m), quoteIdentifier(x.Name))))
		}
	}
	// What follows the add: the descendants it brings back take their
	// unchanged comments again, and the valid ones are validated.
	var after []MigrationOp
	seen := make(map[uint32]bool)
	for _, m := range members {
		seen[m.OID] = true
	}
	var walk func(r *Relation)
	walk = func(r *Relation) {
		for _, childOID := range from.findChildRelations(r.OID) {
			child := from.relationByOID[childOID]
			if child == nil || seen[child.OID] {
				continue
			}
			seen[child.OID] = true
			cx, cy := notNullConstraintPair(from, to, child, colName)
			switch {
			case notNullReplaced(cx, cy):
				if toChild := to.GetRelation(child.Schema.Name, child.Name); toChild != nil {
					ops = append(ops, notNullReplacementOps(from, to, nnTracker, child, toChild, colName, cx.ConIsLocal, op)...)
				}
			case notNullPassedDown(cx, cy):
				after = append(after, keptNotNullComment(from, to, child, cx, cy, op)...)
				walk(child)
			case cx != nil && cy != nil && cx.Validated && cy.Validated && inheritedOnlyConstraint(cy):
				// The add brings it back NOT VALID; it stays valid. Its
				// VALIDATE validates the descendants with it, which the drop
				// and add brought back too.
				after = append(after, op(PhaseMain, fmt.Sprintf("ALTER TABLE %s VALIDATE CONSTRAINT %s", migrationTableName(child), quoteIdentifier(cy.Name))))
				after = append(after, keptNotNullComment(from, to, child, cx, cy, op)...)
				var comments func(r *Relation)
				comments = func(r *Relation) {
					for _, oid := range from.findChildRelations(r.OID) {
						d := from.relationByOID[oid]
						if dx, dy := notNullConstraintPair(from, to, d, colName); dx != nil && dy != nil && inheritedOnlyConstraint(dx) && inheritedOnlyConstraint(dy) {
							after = append(after, keptNotNullComment(from, to, d, dx, dy, op)...)
							comments(d)
						}
					}
				}
				comments(child)
			}
		}
	}
	for _, m := range members {
		walk(m)
	}
	for _, m := range members {
		x, y := notNullConstraintPair(from, to, m, colName)
		ops = append(ops, op(PhaseMain, notNullAddConstraintSQL("ALTER TABLE", migrationTableName(m), y, colName)))
		ops = append(ops, keptNotNullComment(from, to, m, x, y, op)...)
		if nnTracker != nil && m.Schema != nil {
			nnTracker.remove(m.Schema.OID, x.Name)
			nnTracker.add(m.Schema.OID, y.Name)
		}
	}
	return append(ops, after...)
}

// notNullReplacedCoParents returns rel and the tables whose inheritable
// not-null constraint on the column notNullConstraintChangeOps replaces with
// rel's because a descendant the replacement reaches inherits from both, in
// name order: the first writes the group's ops.
func notNullReplacedCoParents(from, to *Catalog, rel *Relation, colName string) []*Relation {
	group := map[uint32]*Relation{rel.OID: rel}
	queue := []*Relation{rel}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		var visit func(t *Relation)
		visit = func(t *Relation) {
			for _, childOID := range from.findChildRelations(t.OID) {
				child := from.relationByOID[childOID]
				if child == nil {
					continue
				}
				cx, cy := notNullConstraintPair(from, to, child, colName)
				if !notNullPassedDown(cx, cy) && !notNullReplaced(cx, cy) {
					continue
				}
				for _, parentOID := range relationParents(child) {
					parent := from.relationByOID[parentOID]
					if parent == nil || group[parent.OID] != nil {
						continue
					}
					if px, py := notNullConstraintPair(from, to, parent, colName); notNullReplaced(px, py) && !py.ConNoInherit && !notNullReplacedAbove(from, to, parent, colName) {
						group[parent.OID] = parent
						queue = append(queue, parent)
					}
				}
				if notNullPassedDown(cx, cy) {
					visit(child)
				}
			}
		}
		visit(r)
	}
	members := make([]*Relation, 0, len(group))
	for _, m := range group {
		members = append(members, m)
	}
	slices.SortFunc(members, func(a, b *Relation) int {
		if c := strings.Compare(a.Schema.Name, b.Schema.Name); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return members
}

// identityDroppedBelow returns the descendants of rel whose constraint on the
// column notNullReplacementOps drops and adds again with rel's, and whose
// column stops being an identity column.
func identityDroppedBelow(from, to *Catalog, rel *Relation, colName string) []*Relation {
	var out []*Relation
	seen := make(map[uint32]bool)
	var walk func(r *Relation)
	walk = func(r *Relation) {
		for _, childOID := range from.findChildRelations(r.OID) {
			child := from.relationByOID[childOID]
			if child == nil || seen[child.OID] {
				continue
			}
			seen[child.OID] = true
			if identityDropMoved(from, to, child, colName) {
				out = append(out, child)
			}
			if cx, cy := notNullConstraintPair(from, to, child, colName); notNullReplaced(cx, cy) || notNullPassedDown(cx, cy) {
				walk(child)
			}
		}
	}
	walk(rel)
	return out
}

// identityDropMoved reports whether rel's column stops being an identity
// column while a table above it drops and adds again the not-null constraint
// rel holds with it: the DROP IDENTITY runs before that table's drop
// (identityDroppedBelow), not with rel's own changes.
func identityDropMoved(from, to *Catalog, rel *Relation, colName string) bool {
	if rel == nil || rel.Schema == nil {
		return false
	}
	toRel := to.GetRelation(rel.Schema.Name, rel.Name)
	fi, ok := rel.colByName[colName]
	if toRel == nil || !ok {
		return false
	}
	ti, ok := toRel.colByName[colName]
	if !ok || rel.Columns[fi].Identity == 0 || toRel.Columns[ti].Identity != 0 {
		return false
	}
	cx, cy := notNullConstraintPair(from, to, rel, colName)
	return (notNullReplaced(cx, cy) || notNullPassedDown(cx, cy)) && notNullReplacedAbove(from, to, rel, colName)
}

// notNullConstraintPair returns a table's not-null constraint on the column
// in each catalog, the target's found by the table's name.
func notNullConstraintPair(from, to *Catalog, fromRel *Relation, colName string) (*Constraint, *Constraint) {
	if fromRel == nil || fromRel.Schema == nil {
		return nil, nil
	}
	toRel := to.GetRelation(fromRel.Schema.Name, fromRel.Name)
	fi, ok := fromRel.colByName[colName]
	if toRel == nil || !ok {
		return nil, nil
	}
	ti, ok := toRel.colByName[colName]
	if !ok {
		return nil, nil
	}
	return from.findNotNullConstraint(fromRel, fromRel.Columns[fi].AttNum), to.findNotNullConstraint(toRel, toRel.Columns[ti].AttNum)
}

// relationParents returns the tables rel inherits from, its partitioned
// table among them.
func relationParents(rel *Relation) []uint32 {
	parents := slices.Clone(rel.InhParents)
	if rel.PartitionOf != 0 && !slices.Contains(parents, rel.PartitionOf) {
		parents = append(parents, rel.PartitionOf)
	}
	return parents
}

// migrationTableName writes a table's name as the column migrations do.
func migrationTableName(rel *Relation) string {
	schemaName := ""
	if rel.Schema != nil {
		schemaName = rel.Schema.Name
	}
	if rel.Persistence == 't' || isTempSchemaName(schemaName) {
		return quoteIdentifier(rel.Name)
	}
	return fmt.Sprintf("%s.%s", quoteIdentifier(schemaName), quoteIdentifier(rel.Name))
}

// ancestorValidatingNotNull reports whether a table above rel validates its
// NOT VALID not-null constraint on the column in the migration: VALIDATE
// CONSTRAINT validates the descendants' with it.
func ancestorValidatingNotNull(from, to *Catalog, rel *Relation, colName string) bool {
	seen := map[uint32]bool{}
	var walk func(r *Relation) bool
	walk = func(r *Relation) bool {
		if r == nil || seen[r.OID] {
			return false
		}
		seen[r.OID] = true
		for _, poid := range relationParents(r) {
			parent := from.relationByOID[poid]
			// A NO INHERIT constraint's VALIDATE reaches no descendant.
			if x, y := notNullConstraintPair(from, to, parent, colName); x != nil && y != nil && !x.Validated && y.Validated && !x.ConNoInherit && !y.ConNoInherit || walk(parent) {
				return true
			}
		}
		return false
	}
	return walk(rel)
}

// parentNotNullNotValid reports whether a table rel inherits from, or the
// table rel is a partition of, holds its not-null constraint on the column
// NOT VALID.
func parentNotNullNotValid(c *Catalog, rel *Relation, colName string) bool {
	parents := inheritsFrom(c, rel)
	if rel != nil && rel.PartitionOf != 0 {
		if parent := c.GetRelationByOID(rel.PartitionOf); parent != nil {
			parents = append(parents, parent)
		}
	}
	for _, parent := range parents {
		if pi, ok := parent.colByName[colName]; ok {
			if nn := c.findNotNullConstraint(parent, parent.Columns[pi].AttNum); nn != nil && !nn.Validated {
				return true
			}
		}
	}
	return false
}

// inheritedNotNullOnly reports whether the column's not-null constraint in
// PostgreSQL 18 is one the table only inherits.
func inheritedNotNullOnly(c *Catalog, rel *Relation, col *Column) bool {
	if c == nil || !c.release.notNullConstraints || rel == nil {
		return false
	}
	nn := c.findNotNullConstraint(rel, col.AttNum)
	return nn != nil && !nn.ConIsLocal
}

// checkNotNullMerge refuses to merge a parent's inheritable not-null
// constraints into a table that becomes its child, by INHERIT or ATTACH
// PARTITION, when the table's constraint on the column is NO INHERIT, or NOT
// VALID under a valid one (PostgreSQL 18).
//
// pg: src/backend/commands/tablecmds.c — MergeConstraintsIntoExisting
func (c *Catalog) checkNotNullMerge(parent, child *Relation) error {
	if !c.release.notNullConstraints {
		return nil
	}
	for _, pcol := range parent.Columns {
		pnn := c.findNotNullConstraint(parent, pcol.AttNum)
		ci, ok := child.colByName[pcol.Name]
		if pnn == nil || pnn.ConNoInherit || !ok {
			continue
		}
		cnn := c.findNotNullConstraint(child, child.Columns[ci].AttNum)
		switch {
		case cnn == nil:
		case cnn.ConNoInherit:
			return &Error{Code: CodeInvalidObjectDefinition,
				Message: fmt.Sprintf("constraint %q conflicts with non-inherited constraint on child table %q", cnn.Name, child.Name)}
		case pnn.Validated && !cnn.Validated:
			return &Error{Code: CodeInvalidObjectDefinition,
				Message: fmt.Sprintf("constraint %q conflicts with NOT VALID constraint on child table %q", cnn.Name, child.Name)}
		}
	}
	return nil
}

// altersNotNullInheritability reports whether an ALTER TABLE changes a
// constraint's inheritability, which reaches the children even under ONLY.
func altersNotNullInheritability(pending []pendingATCmd) bool {
	for _, p := range pending {
		if def, ok := p.cmd.Def.(*nodes.ATAlterConstraint); ok && def.AlterInheritability {
			return true
		}
	}
	return false
}

// notNullNoInheritAfter reports whether a column's NO INHERIT not-null
// constraint cannot be written in the column's clause: a serial, identity
// or primary key column needs an inheritable one there (42601), so the
// migration makes it NO INHERIT with ALTER CONSTRAINT once the table exists.
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition,
// transformIndexConstraint
func notNullNoInheritAfter(c *Catalog, rel *Relation, col *Column) bool {
	if c == nil || !c.release.notNullConstraints || rel == nil {
		return false
	}
	nn := c.findNotNullConstraint(rel, col.AttNum)
	if nn == nil || !nn.ConNoInherit || !nn.Validated {
		return false
	}
	if col.Identity != 0 || detectSerialType(c, rel, col) != "" {
		return true
	}
	pk := c.findPKConstraint(rel.OID)
	return pk != nil && slices.Contains(pk.Columns, col.AttNum)
}

// notNullNoInheritAfterOp makes the column's constraint NO INHERIT once the
// table holds it, for notNullNoInheritAfter. A new table's runs with the
// table's own ops, before a child the migration creates inherits the
// constraint; a kept table's runs last, after a primary key the migration
// adds, which refuses a NO INHERIT one.
func notNullNoInheritAfterOp(c *Catalog, schemaName string, rel *Relation, col *Column, newTable bool) MigrationOp {
	nn := c.findNotNullConstraint(rel, col.AttNum)
	op := MigrationOp{
		Type:          OpAlterTable,
		SchemaName:    schemaName,
		ObjectName:    nn.Name,
		ParentObject:  rel.Name,
		SQL:           fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s NO INHERIT", migrationTableName(rel), quoteIdentifier(nn.Name)),
		Transactional: true,
		Phase:         PhasePost,
		ObjType:       'c',
		ObjOID:        nn.OID,
		Priority:      PriorityConstraint,
	}
	if newTable {
		op.Phase, op.ObjType, op.ObjOID = PhaseMain, 'r', rel.OID
	}
	return op
}

// notNullNoInheritAfterOps is a kept table's notNullNoInheritAfterOp, with
// the drops of the copies it leaves the table's children: until it runs the
// constraint is inheritable, so each child, kept or new, holds it, and NO
// INHERIT makes each direct child's copy its own. A child the target holds
// nullable drops it after; noInheritDeferredAbove keeps the child's own DROP
// NOT NULL from running first, and one that held a constraint of its own
// drops it with its own changes.
//
// pg: src/backend/commands/tablecmds.c — ATExecAlterConstrInheritability
func notNullNoInheritAfterOps(from, to *Catalog, schemaName string, rel *Relation, col *Column) []MigrationOp {
	after := notNullNoInheritAfterOp(to, schemaName, rel, col, false)
	ops := []MigrationOp{after}
	for _, child := range inheritsTo(to, rel) {
		idx, ok := child.colByName[col.Name]
		if !ok || child.Columns[idx].NotNull {
			continue
		}
		if fromChild := from.GetRelation(child.Schema.Name, child.Name); fromChild != nil {
			if fi, ok := fromChild.colByName[col.Name]; ok && fromChild.Columns[fi].NotNull {
				if nn := from.findNotNullConstraint(fromChild, fromChild.Columns[fi].AttNum); nn == nil || nn.ConIsLocal {
					continue
				}
			}
		}
		drop := after
		drop.Type = OpAlterColumn
		drop.SQL = fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP NOT NULL", migrationTableName(child), quoteIdentifier(col.Name))
		ops = append(ops, drop)
	}
	return ops
}

// noInheritDeferredAbove reports whether a parent of rel makes its
// inheritable not-null constraint on the column NO INHERIT only at the end of
// the migration (notNullNoInheritAfter), so a constraint rel only inherits
// from it cannot be dropped before: notNullNoInheritAfterOps drops it after.
func noInheritDeferredAbove(from, to *Catalog, rel *Relation, colName string) bool {
	if nn := notNullOf(from, rel, colName); nn == nil || nn.ConIsLocal {
		return false
	}
	for _, parent := range inheritsFrom(from, rel) {
		x, y := notNullConstraintPair(from, to, parent, colName)
		if x == nil || y == nil || x.ConNoInherit || !y.ConNoInherit {
			continue
		}
		toParent := to.GetRelation(parent.Schema.Name, parent.Name)
		if notNullNoInheritAfter(to, toParent, toParent.Columns[toParent.colByName[colName]]) {
			return true
		}
	}
	return false
}

// notNullOf returns rel's not-null constraint on the named column.
func notNullOf(c *Catalog, rel *Relation, colName string) *Constraint {
	if rel == nil {
		return nil
	}
	idx, ok := rel.colByName[colName]
	if !ok {
		return nil
	}
	return c.findNotNullConstraint(rel, rel.Columns[idx].AttNum)
}

// inheritsTo returns the tables that inherit from rel with INHERITS: a
// partition is not one.
func inheritsTo(c *Catalog, rel *Relation) []*Relation {
	var children []*Relation
	for _, oid := range c.findChildRelations(rel.OID) {
		if child := c.relationByOID[oid]; child != nil && child.Schema != nil && !isPartitionRelation(child) {
			children = append(children, child)
		}
	}
	return children
}

// keptNotNullComment writes again the comment a dropped and added not-null
// constraint keeps: the drop takes it with it, and diffComments writes
// nothing for a comment the migration does not change.
func keptNotNullComment(from, to *Catalog, fromRel *Relation, x, y *Constraint, op func(MigrationPhase, string) MigrationOp) []MigrationOp {
	text := to.comments[commentKey{ObjType: 'c', ObjOID: y.OID}]
	if text == "" || x.Name != y.Name || from.comments[commentKey{ObjType: 'c', ObjOID: x.OID}] != text {
		return nil
	}
	return []MigrationOp{op(PhaseMain, fmt.Sprintf("COMMENT ON CONSTRAINT %s ON %s IS %s", quoteIdentifier(y.Name), migrationTableName(fromRel), quoteLiteral(text)))}
}

// notNullAsAdded returns the constraint as the migration first adds it:
// inheritable when notNullNoInheritAfter makes it NO INHERIT later.
func notNullAsAdded(c *Catalog, rel *Relation, col *Column, nn *Constraint) *Constraint {
	if !notNullNoInheritAfter(c, rel, col) {
		return nn
	}
	added := *nn
	added.ConNoInherit = false
	return &added
}

// keyOverNoInheritNotNullOps lets a primary key the migration adds stand on
// a column whose not-null constraint is NO INHERIT before and after it: the
// key refuses a NO INHERIT one (55000), so the constraint is made inheritable
// before the key and NO INHERIT again once it exists. A constraint the
// migration itself makes NO INHERIT is left to notNullConstraintChangeOps.
//
// pg: src/backend/commands/tablecmds.c — verifyNotNullPKCompatible
func keyOverNoInheritNotNullOps(from, to *Catalog, rel RelationDiffEntry, key *Constraint) []MigrationOp {
	if key.Type != ConstraintPK || rel.From == nil || rel.To == nil || !from.release.notNullConstraints || !to.release.notNullConstraints {
		return nil
	}
	var ops []MigrationOp
	for _, attnum := range key.Columns {
		if int(attnum) > len(rel.To.Columns) {
			continue
		}
		col := rel.To.Columns[attnum-1]
		if idx, ok := rel.From.colByName[col.Name]; ok && generatedColumnRebuilt(rel.From.Columns[idx], col) {
			// The column is dropped and added again, with an inheritable
			// constraint the key stands over.
			continue
		}
		x, y := notNullConstraintPair(from, to, rel.From, col.Name)
		if x == nil || y == nil || !x.ConNoInherit || !y.ConNoInherit {
			continue
		}
		tableName := migrationTableName(rel.From)
		restore := notNullNoInheritAfterOps(from, to, rel.SchemaName, rel.To, col)
		restore[0].SQL = fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s NO INHERIT", tableName, quoteIdentifier(keptNotNullName(from, to, rel.From, x, y)))
		ops = append(ops, MigrationOp{
			Type:          OpAlterTable,
			SchemaName:    rel.SchemaName,
			ObjectName:    rel.Name,
			SQL:           fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s INHERIT", tableName, quoteIdentifier(notNullNameAfterRename(from, to, rel.From, x, y))),
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'r',
			ObjOID:        rel.To.OID,
			Priority:      PriorityColumn,
		})
		ops = append(ops, restore...)
	}
	return ops
}

// keptNotNullName is the name rel gives a not-null constraint the migration
// keeps, x in the source and y in the target, once the migration's earlier
// operations have run: the source's, unless the migration renamed it
// (notNullNameAfterRename) or renameNotNullForComment renamed it first for
// its comment.
func keptNotNullName(from, to *Catalog, rel *Relation, x, y *Constraint) string {
	if name := notNullNameAfterRename(from, to, rel, x, y); name != x.Name {
		return name
	}
	if x.Name != y.Name && to.comments[commentKey{ObjType: 'c', ObjOID: y.OID}] != "" {
		return y.Name
	}
	return x.Name
}
