package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// SDLMigrationOptions configures BuildSDLMigrationPlan.
type SDLMigrationOptions struct {
	// SkipSchemas lists schema names excluded from the generated migration plan
	// (for example, backup schemas).
	SkipSchemas []string
	// Version is the PostgreSQL release the migration runs on, whose grammar
	// and semantics both catalogs simulate. Zero builds catalogs of defaultVersion.
	Version Version
}

// LoadSDLOrSQL parses a PostgreSQL schema text and returns a Catalog reflecting
// it. LoadSDL is the canonical, dependency-aware path. LoadSQL is tried only as
// a fallback for raw dumps containing non-SDL statements (for example SET or
// SELECT) that LoadSDL legitimately rejects. When both fail, the LoadSDL error
// is returned because it is more diagnostic than LoadSQL's order-dependent
// failures (such as a forward foreign-key reference).
func LoadSDLOrSQL(text string) (*Catalog, error) {
	return loadSDLOrSQL(text, defaultVersion)
}

// loadSDLOrSQL is LoadSDLOrSQL into a Catalog of the given version.
func loadSDLOrSQL(text string, v Version) (*Catalog, error) {
	c, sdlErr := LoadSDLWithVersion(text, v)
	if sdlErr == nil {
		return c, nil
	}
	if c, err := LoadSQLWithVersion(text, v); err == nil {
		return c, nil
	}
	return nil, sdlErr
}

// BuildSDLMigrationPlan loads sourceSDL and targetSDL into catalogs of
// opts.Version as LoadSDLOrSQL does, diffs them, generates a MigrationPlan,
// and filters out any operations targeting schemas listed in
// opts.SkipSchemas.
//
// Foreign data wrappers, servers, foreign tables, collations and range types
// are managed per kind: a target SDL that declares none of a kind leaves that
// kind's existing objects alone, as an SDL written before SDL declared them does.
//
// Returns (nil, nil) when there are no remaining changes. When operations are
// filtered by opts.SkipSchemas, the filtered plan is validated against the
// source catalog (with the skipped schemas intact) so cross-schema dependency
// violations return an error instead of an unexecutable migration plan.
func BuildSDLMigrationPlan(sourceSDL, targetSDL string, opts SDLMigrationOptions) (*MigrationPlan, error) {
	from, err := loadSDLOrSQL(sourceSDL, opts.Version)
	if err != nil {
		return nil, fmt.Errorf("failed to load source schema: %w", err)
	}
	to, err := loadSDLOrSQL(targetSDL, opts.Version)
	if err != nil {
		return nil, fmt.Errorf("failed to load target schema: %w", err)
	}
	diff := Diff(from, to)
	skippedKinds := skipUnmanagedKinds(from, to, diff)
	if diff.IsEmpty() {
		return nil, nil
	}
	skipSchemas := make(map[string]bool, len(opts.SkipSchemas))
	for _, s := range opts.SkipSchemas {
		if s != "" {
			skipSchemas[s] = true
		}
	}
	if err := refuseEnumValueRemoval(diff, skipSchemas); err != nil {
		return nil, err
	}
	plan := GenerateMigration(from, to, diff)
	// validateFilteredPlan replays on from, so the unmanaged-kind replay gets a copy.
	var source *Catalog
	if skippedKinds {
		source = from.Clone()
	}
	if len(skipSchemas) > 0 {
		var kept []MigrationOp
		skippedAny := false
		for _, op := range plan.Ops {
			if opTargetsSkippedSchema(op, skipSchemas) {
				skippedAny = true
				continue
			}
			kept = append(kept, op)
		}
		plan = &MigrationPlan{Ops: kept}
		if skippedAny && len(plan.Ops) > 0 {
			if err := validateFilteredPlan(sourceSDL, from, diff, plan, skipSchemas); err != nil {
				return nil, err
			}
		}
	}
	if len(plan.Ops) == 0 {
		return nil, nil
	}
	if skippedKinds {
		if err := validateKeptUnmanagedKinds(source, plan); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

// validateKeptUnmanagedKinds replays plan on c, the source, where the objects
// of the kinds the target leaves alone remain, so a statement they make fail,
// such as dropping a type a kept foreign table uses, is reported instead of
// planned.
func validateKeptUnmanagedKinds(c *Catalog, plan *MigrationPlan) error {
	c.allowImplicitForeignServer = true
	results, err := c.Exec(plan.SQL(), nil)
	if err == nil {
		for _, r := range results {
			if r.Error != nil {
				err = r.Error
				break
			}
		}
	}
	if err != nil {
		return fmt.Errorf("the migration conflicts with the foreign data wrappers, servers, foreign tables, collations or range types it keeps because the SDL declares none of their kind: %w", err)
	}
	return nil
}

// validateFilteredPlan replays the filtered migration plan against the source
// catalog (where skipped schemas remain untouched), verifies that replay does
// not cascade into or modify any skipped schema, and checks for references to
// skipped enum value additions.
func validateFilteredPlan(sourceSDL string, from *Catalog, diff *SchemaDiff, plan *MigrationPlan, skipSchemas map[string]bool) error {
	planSQL := plan.SQL()

	before, err := loadSDLOrSQL(sourceSDL, from.Version())
	if err != nil {
		return fmt.Errorf("failed to reload source schema for validation: %w", err)
	}

	from.allowImplicitForeignServer = true
	defer func() { from.allowImplicitForeignServer = false }()

	results, err := from.Exec(planSQL, nil)
	if err != nil {
		return fmt.Errorf("filtered migration plan is invalid after skipping schemas: %w", err)
	}
	for _, r := range results {
		if r.Error != nil {
			return fmt.Errorf("filtered migration plan is invalid after skipping schemas: %w", r.Error)
		}
	}

	// Ensure retained operations (for example DROP ... CASCADE) did not alter
	// or destroy any object inside a skipped schema. Inspect Diff directly
	// rather than GenerateMigration so synthetic view-wrap ops around safe
	// column alterations are not mistaken for actual skipped-schema mutations.
	postDiff := Diff(before, from)
	if !postDiff.IsEmpty() {
		if affected := firstSkippedSchemaDiff(before, from, postDiff, skipSchemas); affected != "" {
			return fmt.Errorf("filtered migration plan is invalid after skipping schemas: cascade would modify or drop skipped object %s", affected)
		}
	}

	return checkSkippedEnumValueAdditions(from, diff, planSQL, skipSchemas)
}

func firstSkippedSchemaDiff(before, after *Catalog, d *SchemaDiff, skipSchemas map[string]bool) string {
	for _, e := range d.Schemas {
		if skipSchemas[e.Name] {
			return quoteIdentifier(e.Name)
		}
	}
	for _, e := range d.Collations {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Relations {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.ForeignTables {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Sequences {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Functions {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Enums {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Domains {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Ranges {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.CompositeTypes {
		if skipSchemas[e.SchemaName] {
			return migrationQualifiedName(e.SchemaName, e.Name)
		}
	}
	for _, e := range d.Comments {
		if e.ObjType != 'E' && len(e.objParts) >= 1 && skipSchemas[e.objParts[0]] {
			return e.ObjDescription
		}
	}
	for _, e := range d.Grants {
		c := before
		g := e.From
		if e.Action == DiffAdd {
			c = after
			g = e.To
		}
		if schemaName, objName := grantTargetInSkippedSchema(c, g, skipSchemas); schemaName != "" {
			if objName == "" {
				return quoteIdentifier(schemaName)
			}
			return migrationQualifiedName(schemaName, objName)
		}
	}
	return ""
}

func grantTargetInSkippedSchema(c *Catalog, g Grant, skipSchemas map[string]bool) (string, string) {
	switch g.ObjType {
	case 'n':
		if s := c.schemas[g.ObjOID]; s != nil && skipSchemas[s.Name] {
			return s.Name, ""
		}
	case 'r':
		if rel := c.GetRelationByOID(g.ObjOID); rel != nil && rel.Schema != nil && skipSchemas[rel.Schema.Name] {
			return rel.Schema.Name, rel.Name
		}
	case 's':
		if seq := c.sequenceByOID[g.ObjOID]; seq != nil && seq.Schema != nil && skipSchemas[seq.Schema.Name] {
			return seq.Schema.Name, seq.Name
		}
	case 'f':
		if up := c.userProcs[g.ObjOID]; up != nil && up.Schema != nil && skipSchemas[up.Schema.Name] {
			return up.Schema.Name, up.Name
		}
	case 't':
		if bt := c.typeByOID[g.ObjOID]; bt != nil {
			if s := c.schemas[bt.Namespace]; s != nil && skipSchemas[s.Name] {
				return s.Name, bt.TypeName
			}
		}
	}
	return "", ""
}

type skippedEnumAddition struct {
	schema string
	name   string
	values map[string]bool
}

// checkSkippedEnumValueAdditions rejects retained DDL statements that reference
// enum labels added only in a skipped schema (Catalog.Exec does not validate
// enum literal values inside column defaults or expression casts).
func checkSkippedEnumValueAdditions(c *Catalog, diff *SchemaDiff, planSQL string, skipSchemas map[string]bool) error {
	addedByOID := make(map[uint32]skippedEnumAddition)
	for _, e := range diff.Enums {
		if e.Action != DiffModify || !skipSchemas[e.SchemaName] {
			continue
		}
		existing := make(map[string]bool, len(e.FromValues))
		for _, v := range e.FromValues {
			existing[v] = true
		}
		added := make(map[string]bool)
		for _, v := range e.ToValues {
			if !existing[v] {
				added[v] = true
			}
		}
		if len(added) == 0 {
			continue
		}
		oid, _, err := c.ResolveType(TypeName{Schema: e.SchemaName, Name: e.Name, TypeMod: -1})
		if err != nil {
			continue
		}
		addedByOID[oid] = skippedEnumAddition{schema: e.SchemaName, name: e.Name, values: added}
	}
	if len(addedByOID) == 0 {
		return nil
	}

	list, err := pgparser.Parse(planSQL)
	if err != nil || list == nil {
		return nil
	}

	lookupOID := func(oid uint32) (skippedEnumAddition, bool) {
		if add, ok := addedByOID[oid]; ok {
			return add, true
		}
		if bt := c.typeByOID[oid]; bt != nil && bt.Category == 'A' {
			if add, ok := addedByOID[bt.Elem]; ok {
				return add, true
			}
		}
		return skippedEnumAddition{}, false
	}

	resolveTypeName := func(tn *nodes.TypeName) (skippedEnumAddition, bool) {
		if tn == nil {
			return skippedEnumAddition{}, false
		}
		oid, _, err := c.ResolveType(convertTypeNameToInternal(tn))
		if err != nil {
			return skippedEnumAddition{}, false
		}
		return lookupOID(oid)
	}

	findAddedLiteral := func(expr nodes.Node, add skippedEnumAddition) (string, bool) {
		switch e := expr.(type) {
		case *nodes.A_Const:
			if s, ok := e.Val.(*nodes.String); ok && add.values[s.Str] {
				return s.Str, true
			}
		case *nodes.A_ArrayExpr:
			if e.Elements != nil {
				for _, elem := range e.Elements.Items {
					if ac, ok := elem.(*nodes.A_Const); ok {
						if s, ok := ac.Val.(*nodes.String); ok && add.values[s.Str] {
							return s.Str, true
						}
					}
				}
			}
		}
		return "", false
	}

	var validationErr error
	for _, stmt := range list.Items {
		if validationErr != nil {
			break
		}
		nodes.Inspect(stmt, func(n nodes.Node) bool {
			if validationErr != nil {
				return false
			}
			switch node := n.(type) {
			case *nodes.TypeCast:
				if add, ok := resolveTypeName(node.TypeName); ok {
					if val, hit := findAddedLiteral(node.Arg, add); hit {
						validationErr = fmt.Errorf("filtered migration plan is invalid after skipping schemas: references enum value %q not present on %s", val, migrationQualifiedName(add.schema, add.name))
						return false
					}
				}
			case *nodes.ColumnDef:
				if add, ok := resolveTypeName(node.TypeName); ok && node.Constraints != nil {
					for _, item := range node.Constraints.Items {
						if con, ok := item.(*nodes.Constraint); ok && con.Contype == nodes.CONSTR_DEFAULT {
							if val, hit := findAddedLiteral(con.RawExpr, add); hit {
								validationErr = fmt.Errorf("filtered migration plan is invalid after skipping schemas: references enum value %q not present on %s", val, migrationQualifiedName(add.schema, add.name))
								return false
							}
						}
					}
				}
			case *nodes.CreateDomainStmt:
				if add, ok := resolveTypeName(node.Typname); ok && node.Constraints != nil {
					for _, item := range node.Constraints.Items {
						if con, ok := item.(*nodes.Constraint); ok && con.Contype == nodes.CONSTR_DEFAULT {
							if val, hit := findAddedLiteral(con.RawExpr, add); hit {
								validationErr = fmt.Errorf("filtered migration plan is invalid after skipping schemas: references enum value %q not present on %s", val, migrationQualifiedName(add.schema, add.name))
								return false
							}
						}
					}
				}
			case *nodes.AlterTableStmt:
				if node.Relation == nil || node.Cmds == nil {
					return true
				}
				rel := c.GetRelation(node.Relation.Schemaname, node.Relation.Relname)
				if rel == nil {
					return true
				}
				for _, item := range node.Cmds.Items {
					cmd, ok := item.(*nodes.AlterTableCmd)
					if !ok || nodes.AlterTableType(cmd.Subtype) != nodes.AT_ColumnDefault || cmd.Def == nil {
						continue
					}
					for _, col := range rel.Columns {
						if col.Name != cmd.Name {
							continue
						}
						if add, ok := lookupOID(col.TypeOID); ok {
							if val, hit := findAddedLiteral(cmd.Def, add); hit {
								validationErr = fmt.Errorf("filtered migration plan is invalid after skipping schemas: references enum value %q not present on %s", val, migrationQualifiedName(add.schema, add.name))
								return false
							}
						}
					}
				}
			}
			return true
		})
	}
	return validationErr
}

// skipUnmanagedKinds removes from diff each kind among foreign data wrappers,
// servers, foreign tables, collations and range types that the target SDL
// declares no object of, with the grants on that kind's objects. A foreign
// table or range type whose name the target gives another relation or type is
// still dropped, to make way for it. It reports whether it removed anything.
func skipUnmanagedKinds(from, to *Catalog, diff *SchemaDiff) bool {
	diff.refine = func(from, to *Catalog, d *SchemaDiff) { skipUnmanagedKinds(from, to, d) }
	before := len(diff.ForeignDataWrappers) + len(diff.ForeignServers) + len(diff.Collations) + len(diff.ForeignTables) + len(diff.Ranges) + len(diff.Grants)
	var wrappers, servers, collations, ranges bool
	for _, fdw := range to.fdws {
		wrappers = wrappers || !to.isExtensionMember(fdw.OID)
	}
	for _, srv := range to.foreignServers {
		servers = servers || !to.isExtensionMember(srv.OID)
	}
	for _, s := range to.UserSchemas() {
		for _, uc := range s.Collations {
			collations = collations || !to.isExtensionMember(uc.OID)
		}
	}
	for oid := range to.rangeTypes {
		ranges = ranges || !to.isExtensionMember(oid)
	}
	foreignTables := len(buildForeignTableMap(to, to.isExtensionMember)) > 0
	if !wrappers {
		diff.ForeignDataWrappers = nil
	}
	if !servers {
		diff.ForeignServers = nil
	}
	if !collations {
		diff.Collations = nil
	}
	if !foreignTables {
		diff.ForeignTables = slices.DeleteFunc(diff.ForeignTables, func(e RelationDiffEntry) bool {
			return e.Action != DiffDrop || !relationNameTaken(to, e.SchemaName, e.Name)
		})
	}
	if !ranges {
		diff.Ranges = slices.DeleteFunc(diff.Ranges, func(e RangeDiffEntry) bool {
			s := to.GetSchema(e.SchemaName)
			return e.Action != DiffDrop || s == nil || to.typeByName[typeKey{ns: s.OID, name: e.Name}] == nil
		})
	}
	// A range's multirange type goes with it.
	rangeOIDs := make(map[uint32]bool)
	for oid, rt := range from.rangeTypes {
		rangeOIDs[oid], rangeOIDs[rt.MultirangeOID] = true, true
	}
	diff.Grants = slices.DeleteFunc(diff.Grants, func(e GrantDiffEntry) bool {
		switch e.From.ObjType {
		case 'r':
			rel := from.GetRelationByOID(e.From.ObjOID)
			return !foreignTables && rel != nil && rel.RelKind == 'f' && !relationNameTaken(to, rel.Schema.Name, rel.Name)
		case 'T':
			return !ranges && rangeOIDs[e.From.ObjOID]
		default:
			return false
		}
	})
	return len(diff.ForeignDataWrappers)+len(diff.ForeignServers)+len(diff.Collations)+len(diff.ForeignTables)+len(diff.Ranges)+len(diff.Grants) != before
}

// relationNameTaken reports whether c holds a relation or sequence of that name.
func relationNameTaken(c *Catalog, schema, name string) bool {
	if c.GetRelation(schema, name) != nil {
		return true
	}
	s := c.GetSchema(schema)
	return s != nil && s.Sequences[name] != nil
}
