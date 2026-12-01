package catalog

import (
	"fmt"
	"sort"
	"strings"
)

// generateViewDDL produces CREATE VIEW, DROP VIEW, CREATE MATERIALIZED VIEW,
// DROP MATERIALIZED VIEW, and related modification operations from the diff.
func generateViewDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp

	for _, entry := range diff.Relations {
		switch entry.Action {
		case DiffAdd:
			if entry.To == nil {
				continue
			}
			switch entry.To.RelKind {
			case 'v':
				ops = append(ops, buildCreateViewOp(to, entry))
			case 'm':
				ops = append(ops, buildCreateMatViewOpWithContext(from, to, entry))
			}

		case DiffDrop:
			if entry.From == nil {
				continue
			}
			switch entry.From.RelKind {
			case 'v':
				qn := formatRelationTargetName(entry.SchemaName, entry.From)
				ops = append(ops, MigrationOp{
					Type:          OpDropView,
					SchemaName:    entry.SchemaName,
					ObjectName:    entry.Name,
					SQL:           fmt.Sprintf("DROP VIEW %s", qn),
					Transactional: true,
					Phase:         PhasePre,
					ObjType:       'r',
					ObjOID:        entry.From.OID,
					Priority:      PriorityView,
				})
			case 'm':
				qn := migrationQualifiedName(entry.SchemaName, entry.Name)
				ops = append(ops, MigrationOp{
					Type:          OpDropView,
					SchemaName:    entry.SchemaName,
					ObjectName:    entry.Name,
					SQL:           fmt.Sprintf("DROP MATERIALIZED VIEW %s", qn),
					Transactional: true,
					Phase:         PhasePre,
					ObjType:       'r',
					ObjOID:        entry.From.OID,
					Priority:      PriorityView,
				})
			}

		case DiffModify:
			if entry.From == nil || entry.To == nil {
				continue
			}

			// RelKind changed between view types (e.g., view → matview or vice versa): DROP old + CREATE new.
			// Only handle view-type RelKinds; table changes are handled by generatePartitionDDL.
			fromIsView := entry.From.RelKind == 'v' || entry.From.RelKind == 'm'
			toIsView := entry.To.RelKind == 'v' || entry.To.RelKind == 'm'
			if (fromIsView || toIsView) && entry.From.RelKind != entry.To.RelKind {
				qn := formatRelationTargetName(entry.SchemaName, entry.From)
				// Drop the original kind.
				dropSQL := fmt.Sprintf("DROP VIEW %s", qn)
				if entry.From.RelKind == 'm' {
					dropSQL = fmt.Sprintf("DROP MATERIALIZED VIEW %s", qn)
				}
				ops = append(ops, MigrationOp{
					Type:          OpDropView,
					SchemaName:    entry.SchemaName,
					ObjectName:    entry.Name,
					SQL:           dropSQL,
					Transactional: true,
					Phase:         PhasePre,
					ObjType:       'r',
					ObjOID:        entry.From.OID,
					Priority:      PriorityView,
				})
				// Create the new kind.
				switch entry.To.RelKind {
				case 'v':
					ops = append(ops, buildCreateViewOp(to, entry))
				case 'm':
					ops = append(ops, buildCreateMatViewOpWithContext(from, to, entry))
				}
				ops = append(ops, restoreRebuiltViewOps(to, entry.SchemaName, entry.To)...)
				continue
			}

			switch entry.To.RelKind {
			case 'v':
				if viewColumnsChanged(entry) || normalizeRelPersistence(entry.From.Persistence) != normalizeRelPersistence(entry.To.Persistence) {
					// Column order/names/types or persistence changed — can't use CREATE OR REPLACE.
					qn := formatRelationTargetName(entry.SchemaName, entry.From)
					ops = append(ops, MigrationOp{
						Type:          OpDropView,
						SchemaName:    entry.SchemaName,
						ObjectName:    entry.Name,
						SQL:           fmt.Sprintf("DROP VIEW %s", qn),
						Transactional: true,
						Phase:         PhasePre,
						ObjType:       'r',
						ObjOID:        entry.From.OID,
						Priority:      PriorityView,
					})
					ops = append(ops, buildCreateViewOp(to, entry))
					ops = append(ops, restoreRebuiltViewOps(to, entry.SchemaName, entry.To)...)
				} else if viewSelfChanged(from, to, entry) {
					ops = append(ops, buildModifyViewOps(from, to, entry)...)
				}
			case 'm':
				ops = append(ops, buildModifyMatViewOps(from, to, entry)...)
			}
		}
	}

	// Deterministic ordering: drops first, then creates/replaces, by schema + name.
	sort.SliceStable(ops, func(i, j int) bool {
		iDrop := ops[i].Type == OpDropView
		jDrop := ops[j].Type == OpDropView
		if iDrop != jDrop {
			return iDrop
		}
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// buildCreateViewOp creates a CREATE VIEW op for an added view.
func buildCreateViewOp(to *Catalog, entry RelationDiffEntry) MigrationOp {
	qn := formatRelationTargetName(entry.SchemaName, entry.To)
	def, _ := to.GetViewDefinition(entry.SchemaName, entry.Name)

	var b strings.Builder
	if entry.To != nil && entry.To.Persistence == 't' {
		b.WriteString("CREATE TEMP VIEW ")
	} else {
		b.WriteString("CREATE VIEW ")
	}
	b.WriteString(qn)
	b.WriteString(viewWithOptions(entry.To))
	b.WriteString(" AS ")
	b.WriteString(strings.TrimRight(def, " \t\n\r;"))

	// Check option.
	switch entry.To.CheckOption {
	case 'l':
		b.WriteString("\n WITH LOCAL CHECK OPTION")
	case 'c':
		b.WriteString("\n WITH CASCADED CHECK OPTION")
	}

	return MigrationOp{
		Type:          OpCreateView,
		SchemaName:    entry.SchemaName,
		ObjectName:    entry.Name,
		SQL:           b.String(),
		Transactional: true,
		Phase:         PhaseMain,
		ObjType:       'r',
		ObjOID:        entry.To.OID,
		Priority:      PriorityView,
	}
}

// buildCreateMatViewOp creates a CREATE MATERIALIZED VIEW op.
func buildCreateMatViewOp(to *Catalog, entry RelationDiffEntry) MigrationOp {
	return buildCreateMatViewOpWithContext(nil, to, entry)
}

func buildCreateMatViewOpWithContext(from, to *Catalog, entry RelationDiffEntry) MigrationOp {
	qn := migrationQualifiedName(entry.SchemaName, entry.Name)
	def, _ := to.GetMatViewDefinition(entry.SchemaName, entry.Name)
	usingClause := formatRelationUsingClause(from, to, entry.From, entry.To, false)

	var options []string
	if entry.To != nil {
		options = entry.To.Options
	}
	sql := fmt.Sprintf("CREATE MATERIALIZED VIEW %s%s%s AS %s",
		qn, usingClause, formatWithClause(options), strings.TrimRight(def, " \t\n\r;"))
	if entry.To != nil && !entry.To.IsPopulated {
		sql += " WITH NO DATA"
	}

	return MigrationOp{
		Type:          OpCreateView,
		SchemaName:    entry.SchemaName,
		ObjectName:    entry.Name,
		SQL:           sql,
		Transactional: true,
		Phase:         PhaseMain,
		ObjType:       'r',
		ObjOID:        entry.To.OID,
		Priority:      PriorityView,
	}
}

// buildModifyViewOps creates a CREATE OR REPLACE VIEW op for a modified view.
// Also generates warnings for dependent views that may need recreation.
func buildModifyViewOps(from, to *Catalog, entry RelationDiffEntry) []MigrationOp {
	var ops []MigrationOp

	// Check for dependent views and generate warnings.
	dependents := findDependentViews(from, entry.SchemaName, entry.Name)
	if len(dependents) > 0 {
		names := make([]string, len(dependents))
		for i, d := range dependents {
			names[i] = migrationQualifiedName(d.schema, d.name)
		}
		sort.Strings(names)

		ops = append(ops, MigrationOp{
			Type:          OpAlterView,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           "", // no SQL — warning only
			Warning:       fmt.Sprintf("view %s has dependent views that may need recreation: %s", migrationQualifiedName(entry.SchemaName, entry.Name), strings.Join(names, ", ")),
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'r',
			ObjOID:        entry.To.OID,
			Priority:      PriorityView,
		})
	}

	qn := migrationQualifiedName(entry.SchemaName, entry.Name)
	if entry.To != nil && entry.To.Persistence == 't' && !isTempSchemaName(entry.SchemaName) {
		qn = quoteIdentAlways(entry.Name)
	}
	def, _ := to.GetViewDefinition(entry.SchemaName, entry.Name)

	var b strings.Builder
	if entry.To != nil && entry.To.Persistence == 't' {
		b.WriteString("CREATE OR REPLACE TEMP VIEW ")
	} else {
		b.WriteString("CREATE OR REPLACE VIEW ")
	}
	b.WriteString(qn)
	// CREATE OR REPLACE VIEW replaces the options, so name every one kept.
	b.WriteString(viewWithOptions(entry.To))
	b.WriteString(" AS ")
	b.WriteString(strings.TrimRight(def, " \t\n\r;"))

	switch entry.To.CheckOption {
	case 'l':
		b.WriteString("\n WITH LOCAL CHECK OPTION")
	case 'c':
		b.WriteString("\n WITH CASCADED CHECK OPTION")
	}

	ops = append(ops, MigrationOp{
		Type:          OpAlterView,
		SchemaName:    entry.SchemaName,
		ObjectName:    entry.Name,
		SQL:           b.String(),
		Transactional: true,
		Phase:         PhaseMain,
		ObjType:       'r',
		ObjOID:        entry.To.OID,
		Priority:      PriorityView,
	})

	return ops
}

// buildModifyMatViewOps creates in-place ALTER/REFRESH or DROP + CREATE ops for a modified matview.
// Materialized views don't support CREATE OR REPLACE.
func buildModifyMatViewOps(from, to *Catalog, entry RelationDiffEntry) []MigrationOp {
	qn := migrationQualifiedName(entry.SchemaName, entry.Name)
	if entry.From != nil && entry.To != nil {
		key := relKey{schema: entry.SchemaName, name: entry.Name}
		sameDef := getViewDef(from, key, entry.From) == getViewDef(to, key, entry.To)
		samePers := normalizeRelPersistence(entry.From.Persistence) == normalizeRelPersistence(entry.To.Persistence)
		sameAM := normalizeRelationAccessMethod(entry.From) == normalizeRelationAccessMethod(entry.To)
		samePop := entry.From.IsPopulated == entry.To.IsPopulated
		if sameDef && samePers && sameAM && samePop && len(entry.Columns) == 0 {
			// Only the view's storage parameters or sub-objects changed; the
			// sub-objects' own generators migrate them.
			return matViewOptionOps(qn, entry)
		}
		if sameDef && samePers && len(entry.Columns) == 0 && len(entry.Indexes) == 0 && (!sameAM || !samePop) {
			// An access method or population change alters the view in place,
			// which keeps its indexes, dependents, privileges and comments.
			ops := matViewOptionOps(qn, entry)
			alter := func(sql string) {
				ops = append(ops, MigrationOp{
					Type:          OpAlterView,
					SchemaName:    entry.SchemaName,
					ObjectName:    entry.Name,
					SQL:           sql,
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       'r',
					ObjOID:        entry.To.OID,
					Priority:      PriorityView,
				})
			}
			if !sameAM {
				alter(fmt.Sprintf("ALTER MATERIALIZED VIEW %s SET ACCESS METHOD %s", qn, quoteIdentifier(normalizeRelationAccessMethod(entry.To))))
			}
			if !samePop {
				withClause := "WITH DATA"
				if !entry.To.IsPopulated {
					withClause = "WITH NO DATA"
				}
				alter(fmt.Sprintf("REFRESH MATERIALIZED VIEW %s %s", qn, withClause))
			}
			return ops
		}
	}

	dropOp := MigrationOp{
		Type:          OpDropView,
		SchemaName:    entry.SchemaName,
		ObjectName:    entry.Name,
		SQL:           fmt.Sprintf("DROP MATERIALIZED VIEW %s", qn),
		Transactional: true,
		Phase:         PhasePre,
		ObjType:       'r',
		ObjOID:        entry.From.OID,
		Priority:      PriorityView,
	}

	createOp := buildCreateMatViewOpWithContext(from, to, entry)
	return append([]MigrationOp{dropOp, createOp}, restoreRebuiltViewOps(to, entry.SchemaName, entry.To)...)
}

// matViewOptionOps sets and resets the storage parameters that differ between
// the two versions of a materialized view, as view alterations so that a
// migration rebuilding the view replaces them.
func matViewOptionOps(qn string, entry RelationDiffEntry) []MigrationOp {
	ops := relOptionOps("MATERIALIZED VIEW", qn, entry.SchemaName, entry.Name, 'r', entry.To.OID, PriorityView, entry.From.Options, entry.To.Options)
	for i := range ops {
		ops[i].Type = OpAlterView
	}
	return ops
}

// viewRef identifies a view by schema and name.
type viewRef struct {
	schema string
	name   string
}

// findDependentViews finds views that depend on the given view via the catalog's
// dependency tracking. For now, uses a simple heuristic: scan all views in the
// catalog and check if their definition references this view.
func findDependentViews(c *Catalog, schemaName, viewName string) []viewRef {
	var deps []viewRef

	for _, s := range c.UserSchemas() {
		for _, rel := range s.Relations {
			if rel.RelKind != 'v' {
				continue
			}
			// Skip self.
			if s.Name == schemaName && rel.Name == viewName {
				continue
			}
			// Check if this view references the target view.
			def, err := c.GetViewDefinition(s.Name, rel.Name)
			if err != nil {
				continue
			}
			// Simple heuristic: check if the view definition references the target.
			if strings.Contains(def, quoteIdentAlways(viewName)) || strings.Contains(def, viewName) {
				deps = append(deps, viewRef{schema: s.Name, name: rel.Name})
			}
		}
	}

	return deps
}

// viewSelfChanged reports whether a view's own definition, check option,
// columns, or triggers changed (as opposed to only rewrite rules).
func viewSelfChanged(from, to *Catalog, entry RelationDiffEntry) bool {
	if entry.From == nil || entry.To == nil {
		return true
	}
	key := relKey{schema: entry.SchemaName, name: entry.Name}
	if getViewDef(from, key, entry.From) != getViewDef(to, key, entry.To) {
		return true
	}
	if entry.From.CheckOption != entry.To.CheckOption || entry.From.SecurityBarrier != entry.To.SecurityBarrier || entry.From.SecurityInvoker != entry.To.SecurityInvoker {
		return true
	}
	if normalizeRelPersistence(entry.From.Persistence) != normalizeRelPersistence(entry.To.Persistence) {
		return true
	}
	return len(entry.Columns) > 0 || len(entry.Triggers) > 0
}

func normalizeRelPersistence(p byte) byte {
	if p == 0 {
		return 'p'
	}
	return p
}

// viewColumnsChanged returns true if existing columns were renamed, removed,
// reordered, or had their types changed. Adding new columns at the end is safe
// for CREATE OR REPLACE, but type changes require DROP + CREATE.
func viewColumnsChanged(entry RelationDiffEntry) bool {
	if entry.From == nil || entry.To == nil {
		return false
	}
	fromCols := entry.From.Columns
	toCols := entry.To.Columns
	// Fewer columns in target means columns were removed.
	if len(toCols) < len(fromCols) {
		return true
	}
	// Check that existing columns kept their names, order, and types.
	for i := range fromCols {
		if fromCols[i].Name != toCols[i].Name {
			return true
		}
		// Type change (e.g., function return type changed): PG cannot use
		// CREATE OR REPLACE VIEW if a column's data type changes.
		if fromCols[i].TypeOID != toCols[i].TypeOID {
			return true
		}
	}
	return false
}

// viewWithOptions renders a view's security options as a WITH clause, or ""
// when it has none.
func viewWithOptions(rel *Relation) string {
	if rel == nil {
		return ""
	}
	var opts []string
	if rel.SecurityBarrier {
		opts = append(opts, "security_barrier=true")
	}
	if rel.SecurityInvoker {
		opts = append(opts, "security_invoker=true")
	}
	if len(opts) == 0 {
		return ""
	}
	return " WITH (" + strings.Join(opts, ", ") + ")"
}

// restoreRebuiltViewOps gives a view or materialized view that the migration
// drops and recreates back the grants it keeps in the target, since
// unchanged grants make no diff. Ownership is left to the migrating role, as
// for every relation a migration creates.
func restoreRebuiltViewOps(to *Catalog, schemaName string, rel *Relation) []MigrationOp {
	if rel == nil {
		return nil
	}
	return restoreGrantOps(to, 'r', rel.OID)
}
