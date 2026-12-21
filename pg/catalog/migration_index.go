package catalog

import (
	"fmt"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// generateIndexDDL produces CREATE INDEX / DROP INDEX / ALTER INDEX operations from the diff.
func generateIndexDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops, renameOps, attachOps []MigrationOp
	attaching := make(map[uint32]bool) // to-catalog OIDs of indexes created to be attached
	created := createdIndexes(from, to, diff)

	for _, relEntry := range diff.Relations {
		switch relEntry.Action {
		case DiffAdd:
			// New table — generate CREATE INDEX for all standalone indexes, and
			// column renames for both standalone and constraint-backed indexes.
			if relEntry.To != nil {
				indexes := to.IndexesOf(relEntry.To.OID)
				for _, idx := range indexes {
					if idx.ParentIndexOID != 0 {
						// A new partition copies the indexes its parent has when it is
						// created, with their storage parameters; one whose parent index
						// this migration creates after the partition is created here and
						// attached. A copy is altered only under the name PostgreSQL
						// gives it, which the migration does not rename.
						if idx.ConstraintOID != 0 || !created[idx.ParentIndexOID] {
							if parent := to.indexes[idx.ParentIndexOID]; parent != nil && idx.Name == to.clonedIndexName(relEntry.To, parent) {
								ops = append(ops, relOptionOps("INDEX", formatIndexTargetName(relEntry.SchemaName, idx), relEntry.SchemaName, idx.Name, 'i', idx.OID, PriorityIndex, inheritedIndexOptions(from, to, parent), idx.Options)...)
							}
							continue
						}
						attachOps = append(attachOps, attachIndexOp(to, relEntry.SchemaName, idx))
						attaching[idx.OID] = true
					} else if idx.ConstraintOID != 0 {
						renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idx, defaultIndexColumnNames(to, idx), effectiveIndexColumnNames(to, idx))...)
						continue // index creation managed by constraint DDL
					}
					sql := buildCreateIndexSQL(idx, relEntry.To, relEntry.SchemaName)
					ops = append(ops, MigrationOp{
						Type:          OpCreateIndex,
						SchemaName:    relEntry.SchemaName,
						ObjectName:    idx.Name,
						SQL:           sql,
						Transactional: true,
						Phase:         PhaseMain,
						ObjType:       'i',
						ObjOID:        idx.OID,
						Priority:      PriorityIndex,
					})
					renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idx, defaultIndexColumnNames(to, idx), effectiveIndexColumnNames(to, idx))...)
				}
			}
		case DiffModify:
			if relEntry.From != nil && relEntry.To != nil && tableRebuilt(from, to, relEntry.From, relEntry.To) {
				for _, idx := range to.IndexesOf(relEntry.To.OID) {
					if idx.ParentIndexOID != 0 {
						continue
					}
					renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idx, defaultIndexColumnNames(to, idx), effectiveIndexColumnNames(to, idx))...)
				}
				continue
			}
			recreatedConIdxOIDs := make(map[uint32]bool)
			attachingRel := relEntry.From != nil && relEntry.To != nil &&
				(relEntry.From.RelKind == 'r' || relEntry.From.RelKind == 'p') &&
				(relEntry.To.RelKind == 'r' || relEntry.To.RelKind == 'p') &&
				relEntry.To.PartitionOf != 0 &&
				relEntry.From.PartitionOf != relEntry.To.PartitionOf
			for _, ce := range relEntry.Constraints {
				if (ce.Action == DiffAdd || ce.Action == DiffModify) && ce.To != nil && ce.To.IndexOID != 0 {
					recreatedConIdxOIDs[ce.To.IndexOID] = true
					if idx := to.indexes[ce.To.IndexOID]; idx != nil && idx.ParentIndexOID == 0 {
						renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idx, defaultIndexColumnNames(to, idx), effectiveIndexColumnNames(to, idx))...)
					}
				}
			}
			for _, idxEntry := range relEntry.Indexes {
				switch idxEntry.Action {
				case DiffAdd:
					idx := idxEntry.To
					if idx.ConstraintOID != 0 {
						continue
					}
					if idx.ParentIndexOID != 0 {
						if attachingRel {
							continue
						}
						attachOps = append(attachOps, attachIndexOp(to, relEntry.SchemaName, idx))
						attaching[idx.OID] = true
					}
					rel := relEntry.To
					sql := buildCreateIndexSQL(idx, rel, relEntry.SchemaName)
					ops = append(ops, MigrationOp{
						Type:          OpCreateIndex,
						SchemaName:    relEntry.SchemaName,
						ObjectName:    idx.Name,
						SQL:           sql,
						Transactional: true,
						Phase:         PhaseMain,
						ObjType:       'i',
						ObjOID:        idx.OID,
						Priority:      PriorityIndex,
					})
					renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idx, defaultIndexColumnNames(to, idx), effectiveIndexColumnNames(to, idx))...)
				case DiffDrop:
					idx := idxEntry.From
					if idx.ConstraintOID != 0 {
						continue
					}
					sql := fmt.Sprintf("DROP INDEX %s", formatIndexTargetName(relEntry.SchemaName, idx))
					ops = append(ops, MigrationOp{
						Type:          OpDropIndex,
						SchemaName:    relEntry.SchemaName,
						ObjectName:    idx.Name,
						SQL:           sql,
						Transactional: true,
						Phase:         PhasePre,
						ObjType:       'i',
						ObjOID:        idx.OID,
						Priority:      PriorityIndex,
					})
				case DiffModify:
					idxFrom := idxEntry.From
					idxTo := idxEntry.To
					// PostgreSQL sets no storage parameter on a partitioned index,
					// so a migration leaves them as they are.
					optionsAlterable := relEntry.To.RelKind != 'p'
					if idxFrom.ConstraintOID != 0 || idxTo.ConstraintOID != 0 {
						if idxFrom.ConstraintOID != 0 && idxTo.ConstraintOID != 0 && !recreatedConIdxOIDs[idxTo.OID] && !indexesStructurallyChanged(from, to, idxFrom, idxTo) {
							renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idxTo, effectiveIndexColumnNames(from, idxFrom), effectiveIndexColumnNames(to, idxTo))...)
							if optionsAlterable {
								ops = append(ops, indexOptionOps(relEntry.SchemaName, idxFrom, idxTo)...)
							}
						}
						continue
					}
					if idxTo.ParentIndexOID != 0 {
						if !attachingRel && idxFrom.ParentIndexOID == 0 {
							attachOps = append(attachOps, attachIndexOp(to, relEntry.SchemaName, idxTo))
						}
						if !indexesChanged(from, to, idxFrom, idxTo) {
							if optionsAlterable {
								ops = append(ops, indexOptionOps(relEntry.SchemaName, idxFrom, idxTo)...)
							}
							continue
						}
					}
					if !indexesStructurallyChanged(from, to, idxFrom, idxTo) {
						renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idxTo, effectiveIndexColumnNames(from, idxFrom), effectiveIndexColumnNames(to, idxTo))...)
						if optionsAlterable {
							ops = append(ops, indexOptionOps(relEntry.SchemaName, idxFrom, idxTo)...)
						}
						continue
					}
					// Indexes cannot be structurally ALTERed — DROP + CREATE.
					dropSQL := fmt.Sprintf("DROP INDEX %s.%s",
						quoteIdentifier(relEntry.SchemaName),
						quoteIdentifier(idxFrom.Name))
					ops = append(ops, MigrationOp{
						Type:          OpDropIndex,
						SchemaName:    relEntry.SchemaName,
						ObjectName:    idxFrom.Name,
						SQL:           dropSQL,
						Transactional: true,
						Phase:         PhasePre,
						ObjType:       'i',
						ObjOID:        idxFrom.OID,
						Priority:      PriorityIndex,
					})
					createSQL := buildCreateIndexSQL(idxTo, relEntry.To, relEntry.SchemaName)
					ops = append(ops, MigrationOp{
						Type:          OpCreateIndex,
						SchemaName:    relEntry.SchemaName,
						ObjectName:    idxTo.Name,
						SQL:           createSQL,
						Transactional: true,
						Phase:         PhaseMain,
						ObjType:       'i',
						ObjOID:        idxTo.OID,
						Priority:      PriorityIndex,
					})
					renameOps = append(renameOps, buildIndexColumnRenameOps(relEntry.SchemaName, idxTo, defaultIndexColumnNames(to, idxTo), effectiveIndexColumnNames(to, idxTo))...)
					// Dropping the index took its comment; an unchanged one makes
					// no comment diff, so restore it here.
					if txt, ok := to.GetComment('i', idxTo.OID, 0); ok && txt != "" {
						if fromTxt, _ := from.GetComment('i', idxFrom.OID, 0); fromTxt == txt {
							desc := relEntry.SchemaName + "." + idxTo.Name
							if csql := formatCommentSQL(to, 'i', desc, 0, txt); csql != "" {
								renameOps = append(renameOps, MigrationOp{
									Type:          OpComment,
									ObjectName:    desc,
									SQL:           csql,
									Transactional: true,
									Phase:         PhaseMain,
									ObjType:       'i',
									Priority:      PriorityMetadata,
								})
							}
						}
					}
				}
			}
		}
	}

	// Sort for determinism: drops before creates, then by schema + name.
	// A partition's index to be attached is created before the parent's
	// index, deepest partition first, so each CREATE INDEX adopts its
	// partitions' indexes instead of making ones under names of their own.
	depth := func(op MigrationOp) int {
		n := 0
		if attaching[op.ObjOID] {
			for idx := to.indexes[op.ObjOID]; idx != nil && idx.ParentIndexOID != 0; idx = to.indexes[idx.ParentIndexOID] {
				n++
			}
		}
		return n
	}
	sort.SliceStable(ops, func(i, j int) bool {
		// Drops before creates.
		iDrop := ops[i].Type == OpDropIndex
		jDrop := ops[j].Type == OpDropIndex
		if iDrop != jDrop {
			return iDrop
		}
		if iDepth, jDepth := depth(ops[i]), depth(ops[j]); iDepth != jDepth {
			return iDepth > jDepth
		}
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	// Attribute renames run after CREATE INDEX, and index attaches run last.
	ops = append(ops, renameOps...)
	return append(ops, attachOps...)
}

func isTempIndex(schemaName string, idx *Index) bool {
	if isTempSchemaName(schemaName) {
		return true
	}
	if idx != nil && idx.Schema != nil {
		if isTempSchemaName(idx.Schema.Name) {
			return true
		}
		for _, r := range idx.Schema.Relations {
			if r != nil && r.OID == idx.RelOID && r.Persistence == 't' {
				return true
			}
		}
	}
	return false
}

// inheritedIndexOptions returns the storage parameters a new partition's copy
// of parent starts with: those parent had before the migration, which does
// not change a partitioned index's, or its new ones when the migration
// creates it.
func inheritedIndexOptions(from, to *Catalog, parent *Index) []string {
	if schema := from.schemaByName[parent.Schema.Name]; schema != nil {
		if old := schema.Indexes[parent.Name]; old != nil && !indexesStructurallyChanged(from, to, old, parent) {
			return old.Options
		}
	}
	return parent.Options
}

// indexOptionOps resets and sets the storage parameters that differ between
// two versions of an index.
func indexOptionOps(schemaName string, from, to *Index) []MigrationOp {
	return relOptionOps("INDEX", formatIndexTargetName(schemaName, to), schemaName, to.Name, 'i', to.OID, PriorityIndex, from.Options, to.Options)
}

// relOptionOps returns ALTER <kind> target RESET (...) and SET (...) for the
// storage parameters that differ between from and to.
func relOptionOps(kind, target, schemaName, name string, objType byte, oid uint32, priority int, from, to []string) []MigrationOp {
	reset, set := relOptionsAlterClauses(from, to)
	var ops []MigrationOp
	for _, clause := range [][2]string{{"RESET", reset}, {"SET", set}} {
		if clause[1] == "" {
			continue
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterTable,
			SchemaName:    schemaName,
			ObjectName:    name,
			SQL:           fmt.Sprintf("ALTER %s %s %s (%s)", kind, target, clause[0], clause[1]),
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       objType,
			ObjOID:        oid,
			Priority:      priority,
		})
	}
	return ops
}

func formatIndexTargetName(schemaName string, idx *Index) string {
	if idx == nil {
		return ""
	}
	if isTempIndex(schemaName, idx) {
		return quoteIdentifier(idx.Name)
	}
	return quoteIdentifier(schemaName) + "." + quoteIdentifier(idx.Name)
}

func buildIndexColumnRenameOps(schemaName string, idx *Index, fromNames, toNames []string) []MigrationOp {
	if len(fromNames) != len(toNames) || stringSliceEqual(fromNames, toNames) {
		return nil
	}
	cur := make([]string, len(fromNames))
	copy(cur, fromNames)
	used := make(map[string]bool, len(cur))
	for _, n := range cur {
		used[n] = true
	}
	targetSet := make(map[string]bool, len(toNames))
	for _, n := range toNames {
		targetSet[n] = true
	}
	var ops []MigrationOp
	qIdx := formatIndexTargetName(schemaName, idx)
	for {
		progressed := false
		for i := range cur {
			if cur[i] == toNames[i] || used[toNames[i]] {
				continue
			}
			ops = append(ops, MigrationOp{
				Type:          OpAlterTable,
				SchemaName:    schemaName,
				ObjectName:    idx.Name,
				SQL:           fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", qIdx, quoteIdentifier(cur[i]), quoteIdentifier(toNames[i])),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'i',
				ObjOID:        idx.OID,
				Priority:      PriorityIndex,
			})
			delete(used, cur[i])
			cur[i] = toNames[i]
			used[toNames[i]] = true
			progressed = true
		}
		if progressed {
			continue
		}
		// Remaining mismatches form rename cycles; move one participant aside to
		// an unused temporary name so the cycle unwinds cleanly.
		cycIdx := -1
		for i := range cur {
			if cur[i] != toNames[i] {
				cycIdx = i
				break
			}
		}
		if cycIdx < 0 {
			break
		}
		tmp := fmt.Sprintf("__omni_idx_col_%d", cycIdx)
		for k := 1; used[tmp] || targetSet[tmp]; k++ {
			tmp = fmt.Sprintf("__omni_idx_col_%d_%d", cycIdx, k)
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterTable,
			SchemaName:    schemaName,
			ObjectName:    idx.Name,
			SQL:           fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", qIdx, quoteIdentifier(cur[cycIdx]), quoteIdentifier(tmp)),
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'i',
			ObjOID:        idx.OID,
			Priority:      PriorityIndex,
		})
		delete(used, cur[cycIdx])
		cur[cycIdx] = tmp
		used[tmp] = true
	}
	return ops
}

// createdIndexes returns the to-catalog OIDs of the standalone indexes the
// migration creates, on tables it keeps, creates or rebuilds, including those
// created to be attached to such an index.
func createdIndexes(from, to *Catalog, diff *SchemaDiff) map[uint32]bool {
	created := make(map[uint32]bool)
	var newRels []*Relation
	for _, relEntry := range diff.Relations {
		switch relEntry.Action {
		case DiffAdd:
			if relEntry.To != nil {
				newRels = append(newRels, relEntry.To)
			}
		case DiffModify:
			if relEntry.From == nil || relEntry.To == nil {
				continue
			}
			if tableRebuilt(from, to, relEntry.From, relEntry.To) {
				newRels = append(newRels, relEntry.To)
				continue
			}
			for _, idxEntry := range relEntry.Indexes {
				switch idxEntry.Action {
				case DiffAdd:
					created[idxEntry.To.OID] = idxEntry.To.ConstraintOID == 0
				case DiffModify:
					created[idxEntry.To.OID] = idxEntry.To.ConstraintOID == 0 && idxEntry.From.ConstraintOID == 0 && indexesStructurallyChanged(from, to, idxEntry.From, idxEntry.To)
				}
			}
		}
	}
	// A partition's index is created when its parent's is, so resolve parents
	// first; partition trees are shallow, so repeat until nothing changes.
	for changed := true; changed; {
		changed = false
		for _, rel := range newRels {
			for _, idx := range to.IndexesOf(rel.OID) {
				if created[idx.OID] || idx.ConstraintOID != 0 {
					continue
				}
				if idx.ParentIndexOID == 0 || created[idx.ParentIndexOID] {
					created[idx.OID] = true
					changed = true
				}
			}
		}
	}
	return created
}

// attachIndexOp attaches a partition's index to its parent's, once both
// exist: its priority puts it after every index the plan creates.
func attachIndexOp(to *Catalog, schemaName string, idx *Index) MigrationOp {
	parent := to.indexes[idx.ParentIndexOID]
	return MigrationOp{
		Type:          OpAlterTable,
		SchemaName:    schemaName,
		ObjectName:    idx.Name,
		SQL:           fmt.Sprintf("ALTER INDEX %s.%s ATTACH PARTITION %s.%s", quoteIdentifier(parent.Schema.Name), quoteIdentifier(parent.Name), quoteIdentifier(schemaName), quoteIdentifier(idx.Name)),
		Transactional: true,
		Phase:         PhaseMain,
		ObjType:       'i',
		ObjOID:        idx.OID,
		Priority:      PriorityTrigger,
	}
}

// buildCreateIndexSQL builds a CREATE [UNIQUE] INDEX statement.
func buildCreateIndexSQL(idx *Index, rel *Relation, schemaName string) string {
	var b strings.Builder
	b.WriteString("CREATE ")
	if idx.IsUnique {
		b.WriteString("UNIQUE ")
	}
	b.WriteString("INDEX ")
	b.WriteString(quoteIdentifier(idx.Name))
	b.WriteString(" ON ")
	if (rel != nil && rel.Persistence == 't') || isTempSchemaName(schemaName) {
		b.WriteString(quoteIdentifier(rel.Name))
	} else {
		b.WriteString(quoteIdentifier(schemaName))
		b.WriteString(".")
		b.WriteString(quoteIdentifier(rel.Name))
	}

	// Access method — omit default btree.
	if idx.AccessMethod != "" && idx.AccessMethod != "btree" {
		b.WriteString(" USING ")
		b.WriteString(idx.AccessMethod)
	}

	// Key columns.
	nKey := idx.NKeyColumns
	if nKey == 0 {
		nKey = len(idx.Columns)
	}

	b.WriteString(" (")
	exprIdx := 0
	for i := 0; i < nKey; i++ {
		if i > 0 {
			b.WriteString(", ")
		}
		if idx.Columns[i] == 0 {
			if exprIdx < len(idx.Exprs) {
				b.WriteString(indexElemExpr(idx.Exprs[exprIdx]))
				exprIdx++
			}
		} else {
			colName := resolveAttNum(rel, idx.Columns[i])
			b.WriteString(quoteIdentifier(colName))
		}
		if i < len(idx.Collations) && len(idx.Collations[i]) > 0 {
			b.WriteString(" COLLATE ")
			for j, part := range idx.Collations[i] {
				if j > 0 {
					b.WriteString(".")
				}
				b.WriteString(quoteIdentifier(part))
			}
		}
		if i < len(idx.OpClasses) && idx.OpClasses[i] != "" {
			b.WriteString(" ")
			for j, part := range strings.Split(idx.OpClasses[i], ".") {
				if j > 0 {
					b.WriteString(".")
				}
				b.WriteString(quoteIdentifier(part))
			}
			if i < len(idx.OpClassOptions) && idx.OpClassOptions[i] != "" {
				b.WriteString(" (" + idx.OpClassOptions[i] + ")")
			}
		}
		// IndOption flags: bit 0 is DESC, bit 1 NULLS FIRST. DESC alone
		// sorts nulls first, so DESC without the bit needs NULLS LAST.
		if i < len(idx.IndOption) {
			desc, nullsFirst := idx.IndOption[i]&1 != 0, idx.IndOption[i]&2 != 0
			if desc {
				b.WriteString(" DESC")
			}
			if nullsFirst {
				b.WriteString(" NULLS FIRST")
			} else if desc {
				b.WriteString(" NULLS LAST")
			}
		}
	}
	b.WriteString(")")

	// INCLUDE columns (after NKeyColumns).
	if nKey < len(idx.Columns) {
		b.WriteString(" INCLUDE (")
		first := true
		for i := nKey; i < len(idx.Columns); i++ {
			if !first {
				b.WriteString(", ")
			}
			first = false
			colName := resolveAttNum(rel, idx.Columns[i])
			b.WriteString(quoteIdentifier(colName))
		}
		b.WriteString(")")
	}

	// NULLS NOT DISTINCT, after INCLUDE as pg_get_indexdef places it.
	if idx.NullsNotDistinct {
		b.WriteString(" NULLS NOT DISTINCT")
	}
	b.WriteString(formatWithClause(idx.Options))

	// WHERE clause.
	if idx.WhereClause != "" {
		b.WriteString(" WHERE ")
		b.WriteString(idx.WhereClause)
	}

	return b.String()
}

// indexElemExpr writes an index expression as an index element: bare when
// it reads as a function call, parenthesized otherwise, as the grammar's
// index_elem requires.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_indexdef_worker, looks_like_function
func indexElemExpr(expr string) string {
	if parsed, err := parseScalar("SELECT " + expr); err == nil {
		switch n := parsed.(type) {
		case *nodes.FuncCall:
			if n.Over == nil {
				return expr
			}
		case *nodes.CoalesceExpr, *nodes.MinMaxExpr, *nodes.SQLValueFunction:
			return expr
		}
	}
	return "(" + expr + ")"
}

// resolveAttNum finds a column name by its attnum. A number below zero is
// a system column's, which an OWNED BY may name.
func resolveAttNum(rel *Relation, attnum int16) string {
	for _, col := range rel.Columns {
		if col.AttNum == attnum {
			return col.Name
		}
	}
	if attnum < 0 && int(-attnum) <= len(systemColumns) {
		return systemColumns[-attnum-1].name
	}
	return fmt.Sprintf("col%d", attnum)
}
