package catalog

import (
	"fmt"
	"sort"
	"strings"
)

// generateDomainDDL produces CREATE DOMAIN, DROP DOMAIN, and ALTER DOMAIN
// operations from the diff.
func generateDomainDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp

	for _, entry := range diff.Domains {
		switch entry.Action {
		case DiffAdd:
			if entry.To == nil {
				continue
			}
			ops = append(ops, MigrationOp{
				Type:          OpCreateType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           formatCreateDomain(to, entry.SchemaName, entry.Name, entry.To),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       't',
				ObjOID:        entry.To.TypeOID,
				Priority:      PriorityType,
			})

		case DiffDrop:
			qn := migrationQualifiedName(entry.SchemaName, entry.Name)
			var typeOID uint32
			if entry.From != nil {
				typeOID = entry.From.TypeOID
			}
			ops = append(ops, MigrationOp{
				Type:          OpDropType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("DROP DOMAIN %s", qn),
				Transactional: true,
				Phase:         PhasePre,
				ObjType:       't',
				ObjOID:        typeOID,
				Priority:      PriorityType,
			})

		case DiffModify:
			if entry.From == nil || entry.To == nil {
				continue
			}
			ops = append(ops, generateDomainAlterOps(from, to, entry)...)
		}
	}

	// Deterministic ordering: drops first, then creates, then alters; within each group by schema+name.
	// One domain's alterations keep the order they were made in: a replaced
	// constraint is dropped before it is added again.
	sort.SliceStable(ops, func(i, j int) bool {
		oi, oj := domainOpOrder(ops[i].Type), domainOpOrder(ops[j].Type)
		if oi != oj {
			return oi < oj
		}
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// domainOpOrder returns a sort key for domain operation types.
func domainOpOrder(t MigrationOpType) int {
	switch t {
	case OpDropType:
		return 0
	case OpCreateType:
		return 1
	default:
		return 2
	}
}

func domainCollationResolvedNamespace(cat *Catalog, d *DomainType) string {
	if d == nil || d.CollationName == "" {
		return ""
	}
	if cat != nil && d.UserCollationOID != 0 {
		for _, s := range cat.schemas {
			if s != nil {
				if uc := s.Collations[d.CollationName]; uc != nil && uc.OID == d.UserCollationOID {
					return s.Name
				}
			}
		}
	}
	if isBuiltinCollationName(d.CollationName) {
		return "pg_catalog"
	}
	return "public"
}

// domainCollationSchema resolves the schema of a domain's collation when it
// must be schema-qualified in DDL.
func domainCollationSchema(cat *Catalog, d *DomainType) string {
	if d == nil || d.CollationName == "" {
		return ""
	}
	ns := domainCollationResolvedNamespace(cat, d)
	switch ns {
	case "", "pg_catalog":
		if cat != nil {
			for _, s := range cat.schemas {
				if s != nil && s.OID != PGCatalogNamespace && s.Collations[d.CollationName] != nil {
					return "pg_catalog"
				}
			}
		}
		return ""
	case "public":
		if d.UserCollationOID != 0 && isBuiltinCollationName(d.CollationName) {
			return "public"
		}
		return ""
	default:
		return ns
	}
}

func domainCollationKey(d *DomainType, cat *Catalog) string {
	if d == nil || d.CollationName == "" {
		return ""
	}
	if ns := domainCollationResolvedNamespace(cat, d); ns != "" {
		return migrationQualifiedName(ns, d.CollationName)
	}
	return quoteIdentAlways(d.CollationName)
}

func formatDomainCollate(cat *Catalog, d *DomainType) string {
	if d == nil || d.CollationName == "" {
		return ""
	}
	if sc := domainCollationSchema(cat, d); sc != "" {
		return " COLLATE " + migrationQualifiedName(sc, d.CollationName)
	}
	return formatCollate(d.CollationName)
}

// formatCreateDomain renders a CREATE DOMAIN statement.
func formatCreateDomain(cat *Catalog, schemaName, name string, d *DomainType) string {
	var buf strings.Builder
	qn := migrationQualifiedName(schemaName, name)
	baseType := cat.FormatType(d.BaseTypeOID, d.BaseTypMod)
	buf.WriteString(fmt.Sprintf("CREATE DOMAIN %s AS %s%s", qn, baseType, formatDomainCollate(cat, d)))

	if d.Default != "" {
		buf.WriteString(fmt.Sprintf(" DEFAULT %s", d.Default))
	}

	if d.NotNull {
		// From 17 the NOT NULL is a constraint, created under its name; 17
		// takes a second, which comes under its own.
		if nn := cat.customDomainNotNullName(d); nn != "" {
			buf.WriteString(" CONSTRAINT " + quoteIdentAlways(nn))
		}
		buf.WriteString(" NOT NULL")
		for _, dc := range d.notNullConstraints[min(1, len(d.notNullConstraints)):] {
			if !dc.nameGuessed {
				buf.WriteString(" CONSTRAINT " + quoteIdentAlways(dc.Name) + " NOT NULL")
			}
		}
	}

	// Sort constraints by name for determinism.
	constraints := make([]*DomainConstraint, len(d.Constraints))
	copy(constraints, d.Constraints)
	sort.Slice(constraints, func(i, j int) bool {
		return constraints[i].Name < constraints[j].Name
	})

	for _, c := range constraints {
		if c.ConValidated {
			buf.WriteString(fmt.Sprintf(" CONSTRAINT %s CHECK (%s)",
				quoteIdentAlways(c.Name), c.CheckExpr))
		}
	}
	// CREATE DOMAIN cannot declare a NOT VALID check.
	for _, c := range constraints {
		if !c.ConValidated {
			buf.WriteString(";\n" + addDomainConstraintSQL(qn, c))
		}
	}

	return buf.String()
}

func addDomainConstraintSQL(qn string, c *DomainConstraint) string {
	sql := fmt.Sprintf("ALTER DOMAIN %s ADD CONSTRAINT %s CHECK (%s)", qn, quoteIdentAlways(c.Name), c.CheckExpr)
	if !c.ConValidated {
		sql += " NOT VALID"
	}
	return sql
}

// generateDomainAlterOps produces ALTER DOMAIN statements for a modified domain.
// domainRecreated reports whether a migration drops and creates the domain
// again, as it does for a new base type or collation.
func domainRecreated(from, to *Catalog, d0, d1 *DomainType) bool {
	return from.FormatType(d0.BaseTypeOID, d0.BaseTypMod) != to.FormatType(d1.BaseTypeOID, d1.BaseTypMod) ||
		domainCollationKey(d0, from) != domainCollationKey(d1, to)
}

func generateDomainAlterOps(from, to *Catalog, entry DomainDiffEntry) []MigrationOp {
	var ops []MigrationOp
	qn := migrationQualifiedName(entry.SchemaName, entry.Name)
	d0 := entry.From
	d1 := entry.To
	typeOID := d1.TypeOID

	// Base type change: cannot ALTER DOMAIN type — emit warning with DROP+CREATE.
	fromType := from.FormatType(d0.BaseTypeOID, d0.BaseTypMod)
	toType := to.FormatType(d1.BaseTypeOID, d1.BaseTypMod)
	if fromType != toType {
		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           fmt.Sprintf("-- cannot ALTER DOMAIN base type; must DROP and recreate\nDROP DOMAIN %s;\n%s", qn, formatCreateDomain(to, entry.SchemaName, entry.Name, d1)),
			Warning:       fmt.Sprintf("domain %s base type changed from %s to %s; requires DROP and recreate", entry.Name, fromType, toType),
			Transactional: true,
		})
		return ops
	}

	// Collation change: PostgreSQL has no ALTER DOMAIN ... COLLATE; drop in
	// PhasePre and recreate in PhaseMain (wrapModifiedCollationDependents
	// detaches and restores any dependent columns, views, and constraints).
	if domainCollationKey(d0, from) != domainCollationKey(d1, to) {
		return []MigrationOp{
			{
				Type:          OpDropType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("DROP DOMAIN %s", qn),
				Transactional: true,
				Phase:         PhasePre,
				ObjType:       't',
				ObjOID:        d0.TypeOID,
				Priority:      PriorityType,
			},
			{
				Type:          OpCreateType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           formatCreateDomain(to, entry.SchemaName, entry.Name, d1),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       't',
				ObjOID:        typeOID,
				Priority:      PriorityType,
			},
		}
	}

	// Default change.
	if d0.Default != d1.Default {
		if d1.Default == "" {
			ops = append(ops, MigrationOp{
				Type:          OpAlterType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("ALTER DOMAIN %s DROP DEFAULT", qn),
				Transactional: true,
			})
		} else {
			ops = append(ops, MigrationOp{
				Type:          OpAlterType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("ALTER DOMAIN %s SET DEFAULT %s", qn, d1.Default),
				Transactional: true,
			})
		}
	}

	// NOT NULL change. A DROP comes first, so a CHECK may take its name; a
	// SET or ADD comes once the CHECKs that go are gone, as one may hold the
	// name it takes.
	var addNotNull []MigrationOp
	if d0.NotNull != d1.NotNull {
		if d1.NotNull {
			// From 17, ADD CONSTRAINT gives the NOT NULL its name.
			sql := fmt.Sprintf("ALTER DOMAIN %s SET NOT NULL", qn)
			if nn := to.customDomainNotNullName(d1); nn != "" {
				sql = fmt.Sprintf("ALTER DOMAIN %s ADD CONSTRAINT %s NOT NULL", qn, quoteIdentAlways(nn))
			}
			addNotNull = append(addNotNull, MigrationOp{
				Type:          OpAlterType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           sql,
				Transactional: true,
			})
		} else {
			ops = append(ops, MigrationOp{
				Type:          OpAlterType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("ALTER DOMAIN %s DROP NOT NULL", qn),
				Transactional: true,
			})
		}
	}

	// Constraint changes.
	fromCons := make(map[string]*DomainConstraint, len(d0.Constraints))
	for _, c := range d0.Constraints {
		fromCons[c.Name] = c
	}
	toCons := make(map[string]*DomainConstraint, len(d1.Constraints))
	for _, c := range d1.Constraints {
		toCons[c.Name] = c
	}

	// Dropped constraints (sorted for determinism).
	var droppedNames []string
	for name := range fromCons {
		if _, ok := toCons[name]; !ok {
			droppedNames = append(droppedNames, name)
		}
	}
	sort.Strings(droppedNames)
	for _, name := range droppedNames {
		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           fmt.Sprintf("ALTER DOMAIN %s DROP CONSTRAINT %s", qn, quoteIdentAlways(name)),
			Transactional: true,
		})
	}

	ops = append(ops, addNotNull...)

	// A CHECK the target adds under the name the source's NOT NULL holds
	// takes it once the NOT NULL has the target's.
	if domainNotNullRenamedForCheck(d0, d1) {
		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           fmt.Sprintf("ALTER DOMAIN %s RENAME CONSTRAINT %s TO %s", qn, quoteIdentAlways(d0.writtenNotNullName()), quoteIdentAlways(d1.writtenNotNullName())),
			Transactional: true,
		})
	}

	// Added constraints (sorted for determinism).
	var addedNames []string
	for name := range toCons {
		if _, ok := fromCons[name]; !ok {
			addedNames = append(addedNames, name)
		}
	}
	sort.Strings(addedNames)
	for _, name := range addedNames {
		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           addDomainConstraintSQL(qn, toCons[name]),
			Transactional: true,
		})
	}

	// Modified constraints (expression changed): drop + add (sorted for determinism).
	var modifiedNames []string
	for name, fc := range fromCons {
		tc, ok := toCons[name]
		if !ok {
			continue
		}
		if fc.CheckExpr != tc.CheckExpr || fc.ConValidated != tc.ConValidated {
			modifiedNames = append(modifiedNames, name)
		}
	}
	sort.Strings(modifiedNames)
	for _, name := range modifiedNames {
		tc := toCons[name]
		if fc := fromCons[name]; fc.CheckExpr == tc.CheckExpr && !fc.ConValidated && tc.ConValidated {
			ops = append(ops, MigrationOp{
				Type:          OpAlterType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("ALTER DOMAIN %s VALIDATE CONSTRAINT %s", qn, quoteIdentAlways(name)),
				Transactional: true,
			})
			continue
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           fmt.Sprintf("ALTER DOMAIN %s DROP CONSTRAINT %s", qn, quoteIdentAlways(name)),
			Transactional: true,
		})
		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           addDomainConstraintSQL(qn, tc),
			Transactional: true,
		})
	}

	// Set metadata on all domain alter ops.
	for i := range ops {
		ops[i].Phase = PhaseMain
		ops[i].ObjType = 't'
		ops[i].ObjOID = typeOID
		ops[i].Priority = PriorityType
	}
	return ops
}
