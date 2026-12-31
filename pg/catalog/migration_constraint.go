package catalog

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// generateConstraintDDL produces DDL operations for constraint changes.
func generateConstraintDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp
	dropped := droppedKeys(from, to, diff)

	for _, rel := range diff.Relations {
		switch rel.Action {
		case DiffModify:
			ops = append(ops, constraintOpsForRelation(from, to, rel, dropped)...)
		case DiffAdd:
			// For newly added relations, inline constraints (PK, UNIQUE, CHECK)
			// are handled by generateTableDDL. FK constraints should be deferred
			// here so they are emitted after all tables are created.
			if rel.To != nil {
				// First check diff entry's constraint slice (may be empty for new tables).
				fkFound := false
				for _, ce := range rel.Constraints {
					if ce.Action == DiffAdd && ce.To != nil && ce.To.Type == ConstraintFK {
						ops = append(ops, buildAddConstraintOp(to, rel.SchemaName, rel.Name, ce.To))
						fkFound = true
					}
				}
				// If no FKs in diff entry, look up from the catalog directly.
				if !fkFound {
					for _, con := range to.ConstraintsOf(rel.To.OID) {
						// A partition's copy of its parent's FK comes with the partition.
						if con.Type == ConstraintFK && con.ConParentID == 0 {
							ops = append(ops, buildAddConstraintOp(to, rel.SchemaName, rel.Name, con))
						}
					}
				}
				// A new table that validated a CHECK its parent holds NOT
				// VALID takes it NOT VALID from the parent's ALTER TABLE, so it
				// is validated once that has run.
				for _, con := range to.ConstraintsOf(rel.To.OID) {
					if con.Type == ConstraintCheck && con.Validated && inheritedOnlyConstraint(con) && parentHoldsNotValid(to, rel.To, con.Name) {
						ops = append(ops, MigrationOp{
							Type:         OpAlterTable,
							SchemaName:   rel.SchemaName,
							ObjectName:   con.Name,
							ParentObject: rel.Name,
							SQL:          fmt.Sprintf("ALTER TABLE %s.%s VALIDATE CONSTRAINT %s", quoteIdentifier(rel.SchemaName), quoteIdentifier(rel.Name), quoteIdentifier(con.Name)),
							Phase:        PhasePost,
							ObjType:      'c',
							ObjOID:       con.OID,
							Priority:     PriorityConstraint,
						})
					}
				}
				// A new table that inherits a not-null constraint valid from a
				// parent holding it NOT VALID takes it NOT VALID from the
				// parent's ADD CONSTRAINT, which follows the tables, so it is
				// validated once that has run.
				for _, con := range to.ConstraintsOf(rel.To.OID) {
					if con.Type != ConstraintNotNull || !con.Validated || !inheritedOnlyConstraint(con) || len(con.Columns) != 1 || int(con.Columns[0]) > len(rel.To.Columns) {
						continue
					}
					if parentNotNullNotValid(to, rel.To, rel.To.Columns[con.Columns[0]-1].Name) {
						ops = append(ops, MigrationOp{
							Type:         OpAlterTable,
							SchemaName:   rel.SchemaName,
							ObjectName:   con.Name,
							ParentObject: rel.Name,
							SQL:          fmt.Sprintf("ALTER TABLE %s.%s VALIDATE CONSTRAINT %s", quoteIdentifier(rel.SchemaName), quoteIdentifier(rel.Name), quoteIdentifier(con.Name)),
							Phase:        PhasePost,
							ObjType:      'c',
							ObjOID:       con.OID,
							Priority:     PriorityConstraint,
						})
					}
				}
				// A serial, identity or key column's NO INHERIT not-null
				// constraint is made so once the table exists.
				for _, col := range rel.To.Columns {
					if col.NotNull && notNullNoInheritAfter(to, rel.To, col) {
						ops = append(ops, notNullNoInheritAfterOp(to, rel.SchemaName, rel.To, col, true))
					}
				}
				// CREATE TABLE declares neither an exclusion constraint nor a
				// CHECK that is NOT VALID.
				for _, con := range to.ConstraintsOf(rel.To.OID) {
					if con.ConParentID != 0 {
						continue
					}
					if con.Type == ConstraintExclude || (con.Type == ConstraintCheck || con.Type == ConstraintNotNull) && !con.Validated && con.ConIsLocal {
						ops = append(ops, buildAddConstraintOp(to, rel.SchemaName, rel.Name, con))
					}
				}
			}
		}
	}

	// Sort for determinism: by schema, table, then constraint name.
	sort.Slice(ops, func(i, j int) bool {
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		if ops[i].ParentObject != ops[j].ParentObject {
			return ops[i].ParentObject < ops[j].ParentObject
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// constraintOpsForRelation generates constraint DDL for a modified relation.
func constraintOpsForRelation(from, to *Catalog, rel RelationDiffEntry, droppedKeys map[uint32][]string) []MigrationOp {
	var ops []MigrationOp

	for _, ce := range rel.Constraints {
		if constraintChangeFromParent(from, to, rel, ce) {
			continue
		}
		// Skip constraint-trigger constraints — they are handled by trigger DDL.
		if (ce.To != nil && ce.To.Type == ConstraintTrigger) ||
			(ce.From != nil && ce.From.Type == ConstraintTrigger) {
			continue
		}
		switch ce.Action {
		case DiffAdd:
			if ce.To == nil {
				continue
			}
			ops = append(ops, keyOverNoInheritNotNullOps(from, to, rel, ce.To)...)
			ops = append(ops, buildAddConstraintOp(to, rel.SchemaName, rel.Name, ce.To))
		case DiffDrop:
			if ce.From == nil {
				continue
			}
			ops = append(ops, buildDropConstraintOpForRel(rel.SchemaName, rel.Name, rel.From, ce.From))
		case DiffModify:
			if ce.From != nil && ce.To != nil && onlyDeferralChanged(from, to, ce.From, ce.To) &&
				!slices.ContainsFunc(droppedKeys[ce.To.FRelOID], func(key string) bool {
					return key == "*" || key == keyColumnSet(to, ce.To.FRelOID, ce.To.FColumns)
				}) {
				ops = append(ops, buildAlterConstraintDeferralOp(to, rel.SchemaName, rel.Name, ce.From, ce.To))
				continue
			}
			// Modified constraint = DROP old + ADD new.
			if ce.From != nil {
				ops = append(ops, buildDropConstraintOpForRel(rel.SchemaName, rel.Name, rel.From, ce.From))
			}
			if te := ce.To; te != nil {
				ops = append(ops, keyOverNoInheritNotNullOps(from, to, rel, ce.To)...)
				ops = append(ops, buildAddConstraintOp(to, rel.SchemaName, rel.Name, ce.To))
			}
		}
	}

	return ops
}

// droppedKeys returns, per to-catalog table OID, the column sets of the
// primary and unique keys and unique indexes the migration drops, or "*" when
// it drops the table whole: a foreign key referencing one cannot stay in
// place.
func droppedKeys(from, to *Catalog, diff *SchemaDiff) map[uint32][]string {
	keys := make(map[uint32][]string)
	for _, rel := range diff.Relations {
		if rel.Action != DiffModify || rel.From == nil || rel.To == nil {
			continue
		}
		if tableRebuilt(from, to, rel.From, rel.To) {
			keys[rel.To.OID] = append(keys[rel.To.OID], "*")
		}
		for _, ce := range rel.Constraints {
			if ce.From != nil && (ce.From.Type == ConstraintPK || ce.From.Type == ConstraintUnique) && ce.Action != DiffAdd {
				keys[rel.To.OID] = append(keys[rel.To.OID], keyColumnSet(from, ce.From.RelOID, ce.From.Columns))
			}
		}
		for _, ie := range rel.Indexes {
			idx := ie.From
			if idx == nil || !idx.IsUnique || idx.ConstraintOID != 0 || ie.Action == DiffAdd ||
				ie.Action == DiffModify && ie.To != nil && !indexesStructurallyChanged(from, to, idx, ie.To) {
				continue
			}
			nKey := idx.NKeyColumns
			if nKey == 0 {
				nKey = len(idx.Columns)
			}
			keys[rel.To.OID] = append(keys[rel.To.OID], keyColumnSet(from, idx.RelOID, idx.Columns[:nKey]))
		}
	}
	return keys
}

// keyColumnSet names a key's columns in sorted order, as a foreign key
// matches a referenced key.
func keyColumnSet(c *Catalog, relOID uint32, columns []int16) string {
	names := resolveAttnumsToNames(c, relOID, columns)
	slices.Sort(names)
	return strings.Join(names, "\x00")
}

// onlyDeferralChanged reports whether a foreign key changed in nothing but
// its DEFERRABLE and INITIALLY clauses and its enforceability, which ALTER
// CONSTRAINT sets in place. PostgreSQL alters no other kind of constraint
// so. ALTER CONSTRAINT ... [NOT] ENFORCED leaves the key valid exactly when
// it is enforced, so a key that is to be enforced and NOT VALID is not
// altered so.
//
// pg: src/backend/commands/tablecmds.c — AlterConstrUpdateConstraintEntry
func onlyDeferralChanged(from, to *Catalog, a, b *Constraint) bool {
	if a.Type != ConstraintFK || b.Type != ConstraintFK {
		return false
	}
	if a.NotEnforced != b.NotEnforced {
		if b.Validated == b.NotEnforced {
			return false
		}
	} else if a.Validated != b.Validated {
		return false
	}
	same := *a
	same.Deferrable, same.Deferred = b.Deferrable, b.Deferred
	same.NotEnforced, same.Validated = b.NotEnforced, b.Validated
	return constraintsEqual(from, to, &same, b)
}

// buildAlterConstraintDeferralOp sets a foreign key's DEFERRABLE and
// INITIALLY clauses, and its enforceability when that changes from old to
// con, in place.
func buildAlterConstraintDeferralOp(to *Catalog, schemaName, tableName string, old, con *Constraint) MigrationOp {
	mode := ""
	switch {
	case old.NotEnforced == con.NotEnforced:
	case con.NotEnforced:
		mode = " NOT ENFORCED"
	default:
		mode = " ENFORCED"
	}
	if con.Deferrable {
		mode += " DEFERRABLE"
	} else {
		mode += " NOT DEFERRABLE"
	}
	if con.Deferred {
		mode += " INITIALLY DEFERRED"
	} else {
		mode += " INITIALLY IMMEDIATE"
	}
	return MigrationOp{
		Type:         OpAlterTable,
		SchemaName:   schemaName,
		ObjectName:   con.Name,
		ParentObject: tableName,
		SQL:          fmt.Sprintf("ALTER TABLE %s ALTER CONSTRAINT %s%s", formatRelationTargetName(schemaName, to.GetRelationByOID(con.RelOID)), quoteIdentifier(con.Name), mode),
		Phase:        PhaseMain,
		ObjType:      'c',
		ObjOID:       con.OID,
		Priority:     PriorityConstraint,
	}
}

// constraintValidityClause renders what pg_get_constraintdef writes last for
// a constraint: NOT ENFORCED, after which its validity is moot, or NOT VALID,
// or nothing.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_constraintdef_worker
func constraintValidityClause(con *Constraint) string {
	switch {
	case con.NotEnforced:
		return " NOT ENFORCED"
	case !con.Validated:
		return " NOT VALID"
	}
	return ""
}

func buildDropConstraintOpForRel(schemaName, tableName string, rel *Relation, con *Constraint) MigrationOp {
	qualifiedTable := quoteIdentifier(schemaName) + "." + quoteIdentifier(tableName)
	if (rel != nil && rel.Persistence == 't') || isTempSchemaName(schemaName) {
		qualifiedTable = quoteIdentifier(tableName)
	}
	priority := PriorityConstraint
	if con.Type == ConstraintFK {
		priority = PriorityFKDeferred
	}
	return MigrationOp{
		Type:         OpDropConstraint,
		SchemaName:   schemaName,
		ObjectName:   con.Name,
		ParentObject: tableName,
		SQL:          fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", qualifiedTable, quoteIdentifier(con.Name)),
		Phase:        PhasePre,
		ObjType:      'c',
		ObjOID:       con.OID,
		Priority:     priority,
	}
}

// buildAddConstraintOp creates an ADD CONSTRAINT operation.
func buildAddConstraintOp(to *Catalog, schemaName, tableName string, con *Constraint) MigrationOp {
	qualifiedTable := quoteIdentifier(schemaName) + "." + quoteIdentifier(tableName)
	if to != nil && con != nil {
		if rel := to.GetRelationByOID(con.RelOID); (rel != nil && rel.Persistence == 't') || isTempSchemaName(schemaName) {
			qualifiedTable = quoteIdentifier(tableName)
		}
	}
	var sql string

	switch con.Type {
	case ConstraintPK:
		colNames := resolveAttnumsToNames(to, con.RelOID, con.Columns)
		clause := fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s PRIMARY KEY (%s)",
			qualifiedTable, quoteIdentifier(con.Name), keyColumnList(quotedNames(colNames), con.Period))
		sql = clause + constraintIndexClauses(to, con) + deferrableClause(con.Deferrable, con.Deferred)

	case ConstraintUnique:
		colNames := resolveAttnumsToNames(to, con.RelOID, con.Columns)
		nulls := ""
		if constraintNullsNotDistinct(to, con) {
			nulls = " NULLS NOT DISTINCT"
		}
		clause := fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s UNIQUE%s (%s)",
			qualifiedTable, quoteIdentifier(con.Name), nulls, keyColumnList(quotedNames(colNames), con.Period))
		sql = clause + constraintIndexClauses(to, con) + deferrableClause(con.Deferrable, con.Deferred)

	case ConstraintCheck:
		sql = fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s)",
			qualifiedTable, quoteIdentifier(con.Name), con.CheckExpr)
		if con.ConNoInherit {
			sql += " NO INHERIT"
		}

	case ConstraintFK:
		colNames := resolveAttnumsToNames(to, con.RelOID, con.Columns)
		refColNames := resolveAttnumsToNames(to, con.FRelOID, con.FColumns)
		refTable := resolveRelationName(to, con.FRelOID)

		fkClause := fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s (%s)",
			qualifiedTable, quoteIdentifier(con.Name),
			fkColumnList(quotedNames(colNames), con.Period), refTable, fkColumnList(quotedNames(refColNames), con.Period))

		// MATCH SIMPLE is the default; FULL and PARTIAL must be spelled out.
		switch con.FKMatchType {
		case 'f':
			fkClause += " MATCH FULL"
		case 'p':
			fkClause += " MATCH PARTIAL"
		}
		// ON DELETE action.
		if action := fkActionString(con.FKDelAction); action != "" {
			fkClause += " ON DELETE " + action
			if len(con.FKDelSetCols) > 0 {
				fkClause += " (" + strings.Join(quotedNames(resolveAttnumsToNames(to, con.RelOID, con.FKDelSetCols)), ", ") + ")"
			}
		}
		// ON UPDATE action.
		if action := fkActionString(con.FKUpdAction); action != "" {
			fkClause += " ON UPDATE " + action
		}
		// DEFERRABLE.
		if con.Deferrable {
			if con.Deferred {
				fkClause += " DEFERRABLE INITIALLY DEFERRED"
			} else {
				fkClause += " DEFERRABLE INITIALLY IMMEDIATE"
			}
		}

		sql = fkClause

	case ConstraintExclude:
		sql = fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s %s",
			qualifiedTable, quoteIdentifier(con.Name), formatExcludeConstraintExpr(to, con))

	case ConstraintNotNull:
		colNames := resolveAttnumsToNames(to, con.RelOID, con.Columns)
		col := ""
		if len(colNames) > 0 {
			col = colNames[0]
		}
		sql = notNullAddConstraintSQL("ALTER TABLE", qualifiedTable, con, col)
		// A column CREATE TABLE writes as serial is NOT NULL by its own
		// valid constraint, which the NOT VALID one cannot merge with.
		if rel := to.GetRelationByOID(con.RelOID); rel != nil && len(con.Columns) == 1 && int(con.Columns[0]) <= len(rel.Columns) && detectSerialType(to, rel, rel.Columns[con.Columns[0]-1]) != "" {
			sql = strings.Replace(sql, " ADD CONSTRAINT ", fmt.Sprintf(" ALTER COLUMN %s DROP NOT NULL, ADD CONSTRAINT ", quoteIdentifier(col)), 1)
		}

	default:
		sql = fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s /* unsupported type %c */",
			qualifiedTable, quoteIdentifier(con.Name), byte(con.Type))
	}

	if con.Type != ConstraintNotNull {
		sql += constraintValidityClause(con)
	}

	// FK constraints are deferred to PhasePost; all others are PhaseMain.
	phase := PhaseMain
	priority := PriorityConstraint
	if con.Type == ConstraintFK {
		phase = PhasePost
		priority = PriorityFKDeferred
	}

	return MigrationOp{
		Type:         OpAddConstraint,
		SchemaName:   schemaName,
		ObjectName:   con.Name,
		ParentObject: tableName,
		SQL:          sql,
		Phase:        phase,
		ObjType:      'c',
		ObjOID:       con.OID,
		Priority:     priority,
	}
}

// constraintIndexClauses renders a key or exclusion constraint's INCLUDE and
// WITH clauses.
func constraintIndexClauses(c *Catalog, con *Constraint) string {
	var include []string
	if len(con.IncludeColumns) > 0 {
		include = []string{joinQuoted(resolveAttnumsToNames(c, con.RelOID, con.IncludeColumns))}
	}
	return formatConstraintIndexClauses(c, con, include)
}

// resolveAttnumsToNames converts attnum slice to column name slice using the catalog.
func resolveAttnumsToNames(c *Catalog, relOID uint32, attnums []int16) []string {
	rel := c.GetRelationByOID(relOID)
	if rel == nil {
		// Fallback: return attnum-based names.
		names := make([]string, len(attnums))
		for i, n := range attnums {
			names[i] = fmt.Sprintf("col%d", n)
		}
		return names
	}
	names := make([]string, len(attnums))
	for i, attnum := range attnums {
		found := false
		for _, col := range rel.Columns {
			if col.AttNum == attnum {
				names[i] = col.Name
				found = true
				break
			}
		}
		if !found {
			names[i] = fmt.Sprintf("col%d", attnum)
		}
	}
	return names
}

// resolveRelationName returns a schema-qualified, quoted table name for a given OID.
func resolveRelationName(c *Catalog, relOID uint32) string {
	rel := c.GetRelationByOID(relOID)
	if rel == nil {
		return fmt.Sprintf("/* unknown OID %d */", relOID)
	}
	schemaName := "public"
	if rel.Schema != nil {
		schemaName = rel.Schema.Name
	}
	if rel.Persistence == 't' && !isTempSchemaName(schemaName) {
		return quoteIdentifier(rel.Name)
	}
	return quoteIdentifier(schemaName) + "." + quoteIdentifier(rel.Name)
}

// fkActionString maps a FK action byte to SQL clause text.
// Returns empty string for NO ACTION (the default), since it can be omitted.
func fkActionString(action byte) string {
	switch action {
	case 'r':
		return "RESTRICT"
	case 'c':
		return "CASCADE"
	case 'n':
		return "SET NULL"
	case 'd':
		return "SET DEFAULT"
	case 'a', 0:
		return "" // NO ACTION is the default, omit
	default:
		return "NO ACTION"
	}
}

// joinQuoted joins column names with double-quoting.
func joinQuoted(names []string) string {
	return strings.Join(quotedNames(names), ", ")
}

// quotedNames quotes each name as an identifier where it needs it.
func quotedNames(names []string) []string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = quoteIdentifier(n)
	}
	return quoted
}

// formatExcludeConstraintExpr formats an EXCLUDE constraint definition from
// its exclusion fields and backing index (e.g. `EXCLUDE USING gist ("r" WITH &&)`).
func formatExcludeConstraintExpr(c *Catalog, con *Constraint) string {
	if c == nil || con == nil {
		return ""
	}
	if len(con.Columns) == 0 && len(con.ExclOps) == 0 && con.CheckExpr != "" {
		return con.CheckExpr
	}
	colNames := resolveAttnumsToNames(c, con.RelOID, con.Columns)
	var backing *Index
	if con.IndexOID != 0 {
		backing = c.GetIndexByOID(con.IndexOID)
	}
	var parts []string
	for i, colName := range colNames {
		elem := quoteIdentifier(colName)
		if backing != nil && i < len(backing.Collations) && len(backing.Collations[i]) > 0 {
			var coll []string
			for _, part := range backing.Collations[i] {
				coll = append(coll, quoteIdentifier(part))
			}
			elem += " COLLATE " + strings.Join(coll, ".")
		}
		if backing != nil && i < len(backing.OpClasses) && backing.OpClasses[i] != "" {
			var opc []string
			for _, part := range strings.Split(backing.OpClasses[i], ".") {
				opc = append(opc, quoteIdentifier(part))
			}
			elem += " " + strings.Join(opc, ".")
		}
		// IndOption flags: bit 0 is DESC, bit 1 NULLS FIRST. DESC alone
		// sorts nulls first, so DESC without the bit needs NULLS LAST.
		if backing != nil && i < len(backing.IndOption) {
			desc, nullsFirst := backing.IndOption[i]&1 != 0, backing.IndOption[i]&2 != 0
			switch {
			case desc && !nullsFirst:
				elem += " DESC NULLS LAST"
			case desc:
				elem += " DESC"
			case nullsFirst:
				elem += " NULLS FIRST"
			}
		}
		op := "="
		if i < len(con.ExclOps) {
			op = con.ExclOps[i]
		}
		if i < len(con.ExclOpSchemas) && con.ExclOpSchemas[i] != "" {
			op = "OPERATOR(" + quoteIdentifier(con.ExclOpSchemas[i]) + "." + op + ")"
		}
		parts = append(parts, fmt.Sprintf("%s WITH %s", elem, op))
	}
	method := "btree" // EXCLUDE's default, DEFAULT_INDEX_TYPE
	if backing != nil && backing.AccessMethod != "" {
		method = backing.AccessMethod
	}
	expr := fmt.Sprintf("EXCLUDE USING %s (%s)", method, strings.Join(parts, ", "))
	expr += constraintIndexClauses(c, con)
	if backing != nil && backing.WhereClause != "" {
		expr += " WHERE (" + backing.WhereClause + ")"
	}
	return expr + deferrableClause(con.Deferrable, con.Deferred)
}
