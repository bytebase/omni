package review

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/simulate"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/ast"
	pgcatalog "github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/parser"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/review/walk/walktest"
)

// TestWalkSimulation holds PostgreSQL's WALK_THROUGH to each of
// pg/catalog's simulate.tsv suites offline (PostgreSQL 17's, PostgreSQL
// 18's, and the view queries and stored programs on each): each fixture is built once in the
// in-memory catalog, and every row is checked with no server started.
func TestWalkSimulation(t *testing.T) {
	for _, suite := range []struct {
		name string
		path string
		// version is the release the suite's server runs, as Bytebase
		// records it, which the fixture and the review's catalog simulate.
		version   string
		minRecall float64
	}{
		// The DDL the walk misses names what the sync does not list: a
		// type that is no table, enum, range or composite (a domain, a base
		// or shell type, an enum with no labels), a tablespace, a role, an
		// aggregate (which ROUTINE and COMMENT ON FUNCTION also name), a
		// policy, an operator class, operator, access method or collation,
		// PostgreSQL 18's NOT NULL constraint names (which hide any other
		// missing constraint's name on a table with a NOT NULL column), and
		// a typed table's type. Left too are a coercion a cast could allow
		// (42804) and what the catalog raises 0A000 for.
		// parser/testdata/compat.tsv repeats each statement once per
		// optional clause, so these are most of the misses.
		//
		// The rejudge of compat.tsv at PostgreSQL 18.7 lowered both floors
		// (from 0.909 and 0.9068): it added the statements 18's grammar
		// takes that omni's parser does not read yet (NOT NULL table
		// constraints, ALTER CONSTRAINT [NO] INHERIT, WITHOUT OVERLAPS,
		// PERIOD), whose syntax finding counts as a miss, and the
		// generator's shortest carrier of a table constraint moved from
		// CHECK(a), which the walk judges, to NOT NULL a. The PRs that close
		// those PostgreSQL 18 families raise the floors again; [NOT]
		// ENFORCED raised them to 0.8923 and 0.8919, virtual generated
		// columns to 0.8945 and 0.893, and NOT NULL constraints and [NO]
		// INHERIT to 0.9024 and 0.897 (the pg18 suite's curated not-null
		// rows add 36 refusals the walk does not judge), and WITHOUT
		// OVERLAPS and PERIOD to 0.9041 and 0.8971. The curated
		// generated-column rows lowered them to 0.9003 and 0.8897: they add
		// 63 refusals on 17 and 72 on 18 of CREATE TABLE, ALTER TABLE ADD
		// COLUMN and SET EXPRESSION, and CREATE STATISTICS, whose catalog
		// refusals catalogJudges does not report. A refused row of a kind
		// the walk does not judge (walkUnjudged) counts toward neither.
		{"pg17", filepath.Join("..", "catalog", "testdata", "simulate.tsv"), pg17Version, 0.9003},
		{"pg18", filepath.Join("..", "catalog", "testdata", "pg18", "simulate.tsv"), pg18Version, 0.8897},
		// The view queries the walk misses are what pg/catalog refuses with a
		// code catalogCodes leaves out: a missing type, function, tablesample
		// method or schema, and a coercion a cast could allow.
		{"queries", filepath.Join("..", "catalog", "testdata", "queries", "simulate.tsv"), pg17Version, 0.982},
		{"pg18_queries", filepath.Join("..", "catalog", "testdata", "pg18", "queries", "simulate.tsv"), pg18Version, 0.982},
		// Functions, procedures, triggers, event triggers, CALL and DO on
		// programs@objects, quoted type names on programs@quoted, ALTER
		// COLUMN TYPE ... USING on programs@retype and programs@generated,
		// identity columns' types and sequence options on
		// programs@identity, and CASCADE drops on programs@cascade. What the
		// walk misses is what the sync does not list: a type, such as a
		// quoted "integer", which a domain may supply, a role or a language
		// (42704); a domain a column has, which leaves programs@cascade's
		// schema degraded, so the walk judges none of its rows; an event trigger, which the synced schema here leaves
		// out (42704, 42710, 2BP01); a routine a body calls, which an
		// aggregate may answer (42883); a relation
		// a procedure's body or a DO block runs into, or one a PL/pgSQL
		// declaration names (42P01); an operator a body's query uses, which
		// a user may define (42883); a cast a retype, a return, a call or
		// an XML argument may use (42804, 42846, 42P13, and a CALL's 42809
		// on an argument of a known type); a function called in attribute
		// notation (NEW.f for f(NEW)) or a domain in a schema named as a
		// table (a.b%TYPE), for a qualified column (42703). Left too are a
		// built-in name a user routine may shadow (42803, 42P20, and a set-returning
		// function's 0A000), a procedure's RETURNS clause, which the
		// parser refuses (42601), and an identity sequence option out of
		// its bounds (22023). The walk reports a utility statement in a
		// SQL-standard body (0A000) through the catalog.
		{"programs", filepath.Join("..", "catalog", "testdata", "programs", "simulate.tsv"), pg17Version, 0.614},
		{"pg18_programs", filepath.Join("..", "catalog", "testdata", "pg18", "programs", "simulate.tsv"), pg18Version, 0.607},
	} {
		t.Run(suite.name, func(t *testing.T) {
			res := walktest.CheckSimulation(t, walktest.Simulation{
				Path:     suite.path,
				Fixtures: filepath.Join("..", "catalog", "testdata", "fixtures"),
				Setup:    pgSimFixture(suite.version),
				Codes:    func(msg, _ string) []string { return walkStates(msg) },
				Same:     func(claimed, stored walk.Key) bool { return claimed == stored },
				Unjudged: walkUnjudged,
			})
			if res.Refused > 0 {
				got := float64(res.Found) / float64(res.Refused)
				if got < suite.minRecall {
					t.Errorf("WALK_THROUGH recall = %.1f%% (%d/%d), want >= %.1f%%", 100*got, res.Found, res.Refused, 100*suite.minRecall)
				}
			}
		})
	}
}

// walkUnjudged reports whether stmt holds a statement of a kind
// WALK_THROUGH does not judge, whose refusal TestWalkSimulation leaves out
// of the recall: VACUUM, ANALYZE and ALTER DEFAULT PRIVILEGES, which the
// walk lowers as changing no name it keeps (walk_lower.go), and CREATE
// RULE, which it does not follow. pg/catalog's simulate suites refuse them
// (simulationFeatureRows) for what PostgreSQL checks of their relations,
// columns, options and privileges, and the rule's OLD and NEW.
func walkUnjudged(stmt string) bool {
	list, err := parser.Parse(stmt)
	if err != nil || list == nil {
		return false
	}
	for _, item := range list.Items {
		raw, ok := item.(*ast.RawStmt)
		if !ok {
			continue
		}
		switch raw.Stmt.(type) {
		case *ast.VacuumStmt, *ast.AlterDefaultPrivilegesStmt, *ast.RuleStmt:
			return true
		}
	}
	return false
}

// The versions pg/driver's SyncInstance records for the simulate suites'
// servers, PostgreSQL 17.12 and 18.7.
const (
	pg17Version = "17.0.12"
	pg18Version = "18.0.7"
)

// pgSimFixture returns the walk's fixture setup on a server of version.
func pgSimFixture(version string) func(testing.TB, simulate.Fixture) walktest.SimFixture {
	return func(t testing.TB, fx simulate.Fixture) walktest.SimFixture {
		t.Helper()
		return pgSimFixtureAt(t, fx, version)
	}
}

func pgSimFixtureAt(t testing.TB, fx simulate.Fixture, version string) walktest.SimFixture {
	t.Helper()
	c, err := pgcatalog.LoadSQLWithVersion(fx.SQL, pgcatalog.ParseVersion(version))
	if err != nil {
		t.Fatalf("pg catalog failed to load fixture %s: %v", fx.Name, err)
	}
	// pgCatalogToMetadata lists no rewrite rule, which the walk then takes
	// as absent from every table and view: a fixture must create none.
	if list, err := parser.Parse(fx.SQL); err == nil && list != nil {
		for _, item := range list.Items {
			if raw, ok := item.(*ast.RawStmt); ok {
				if _, rule := raw.Stmt.(*ast.RuleStmt); rule {
					t.Fatalf("fixture %s creates a rule, which pgCatalogToMetadata does not list", fx.Name)
				}
			}
		}
	}
	target := review.Target{
		Schema:        pgCatalogToMetadata(c, routineDefinitions(fx.SQL)),
		SessionUser:   "postgres",
		EngineVersion: version,
	}
	objects := pgCatalogInventory(c)
	return walktest.SimFixture{
		Objects: objects,
		Report: func(t testing.TB, stmt string) *walktest.Finding {
			t.Helper()
			if strings.TrimSpace(stmt) == "" {
				return nil
			}
			result, err := Review(context.Background(), stmt, review.Options{Rules: []review.Rule{review.WalkThrough}}, []review.Target{target})
			if err != nil {
				t.Fatalf("Review: %v", err)
			}
			var out *walktest.Finding
			for _, f := range result.Findings {
				if err := review.CheckCodes(f); err != nil {
					t.Error(err)
				}
				switch f.Rule {
				case review.Syntax:
					// A parser gap tracked in compat.tsv yields no WALK_THROUGH finding.
					return nil
				case review.WalkThrough:
					if out != nil {
						t.Errorf("more than one finding: %q and %q", out.Message, f.Message)
					}
					out = &walktest.Finding{Statement: f.Statement, Message: f.Message}
				}
			}
			return out
		},
		Violation: func(t testing.TB, stmt string) *walk.Violation {
			t.Helper()
			v := walkViolation(t, stmt, target)
			f := walkFinding(t, stmt, target)
			for _, prefix := range partitionedFindings {
				if f != nil && strings.HasPrefix(f.Message, prefix) {
					return partitionedClaim(v, strings.TrimSuffix(strings.TrimPrefix(f.Message, prefix), "`."))
				}
			}
			return v
		},
	}
}

// routineDefinitions returns, by schema and name in the order the fixture
// creates them, each routine's definition as the sync stores it:
// pg_get_functiondef's CREATE OR REPLACE FUNCTION or PROCEDURE, here the
// fixture's own statement.
func routineDefinitions(sql string) map[[2]string][]string {
	out := map[[2]string][]string{}
	list, err := parser.Parse(sql)
	if err != nil || list == nil {
		return out
	}
	for _, item := range list.Items {
		raw, ok := item.(*ast.RawStmt)
		if !ok {
			continue
		}
		fn, ok := raw.Stmt.(*ast.CreateFunctionStmt)
		if !ok || raw.Loc.Start < 0 || raw.Loc.End > len(sql) {
			continue
		}
		parts := nameParts(fn.Funcname)
		if len(parts) == 0 {
			continue
		}
		schema := "public"
		if len(parts) > 1 {
			schema = parts[len(parts)-2]
		}
		text := strings.TrimSpace(sql[raw.Loc.Start:raw.Loc.End])
		if !fn.IsOrReplace {
			text = "CREATE OR REPLACE" + strings.TrimPrefix(text, "CREATE")
		}
		key := [2]string{schema, parts[len(parts)-1]}
		out[key] = append(out[key], text)
	}
	return out
}

// viewDefinition is a view's definition as the sync reads it,
// pg_get_viewdef with an empty search_path, which qualifies every name; ""
// where the catalog cannot deparse it.
func viewDefinition(c *pgcatalog.Catalog, schema, name string, materialized bool) string {
	c.SetSearchPath(nil)
	defer c.SetSearchPath([]string{"public"})
	get := c.GetViewDefinition
	if materialized {
		get = c.GetMatViewDefinition
	}
	def, err := get(schema, name)
	if err != nil {
		return ""
	}
	return def
}

func pgCatalogToMetadata(c *pgcatalog.Catalog, definitions map[[2]string][]string) *metadata.DatabaseSchemaMetadata {
	db := &metadata.DatabaseSchemaMetadata{
		Name:       "simulation",
		SearchPath: `"$user", public`,
		Owner:      "postgres",
	}
	// Collect child partitions by parent OID so they appear under their parent
	// table's Partitions (matching Bytebase's PostgreSQL sync) instead of as
	// top-level tables.
	partChildren := make(map[uint32][]*pgcatalog.Relation)
	for _, s := range c.UserSchemas() {
		relNames := make([]string, 0, len(s.Relations))
		for name := range s.Relations {
			relNames = append(relNames, name)
		}
		slices.Sort(relNames)
		for _, name := range relNames {
			rel := s.Relations[name]
			if rel.PartitionOf != 0 {
				partChildren[rel.PartitionOf] = append(partChildren[rel.PartitionOf], rel)
			}
		}
	}
	indexMeta := func(rel *pgcatalog.Relation) []*metadata.IndexMetadata {
		var out []*metadata.IndexMetadata
		for _, idx := range c.IndexesOf(rel.OID) {
			only := ""
			if rel.RelKind == 'p' {
				only = "ONLY "
			}
			unique := ""
			if idx.IsUnique {
				unique = "UNIQUE "
			}
			schemaName := "public"
			if rel.Schema != nil && rel.Schema.Name != "" {
				schemaName = rel.Schema.Name
			}
			am := idx.AccessMethod
			if am == "" {
				am = "btree"
			}
			var keyParts, keyExprs []string
			exprIdx := 0
			nkey := idx.NKeyColumns
			if nkey <= 0 || nkey > len(idx.Columns) {
				nkey = len(idx.Columns)
			}
			for _, attnum := range idx.Columns[:nkey] {
				if attnum == 0 {
					if exprIdx < len(idx.Exprs) && idx.Exprs[exprIdx] != "" {
						keyParts = append(keyParts, "("+idx.Exprs[exprIdx]+")")
						keyExprs = append(keyExprs, idx.Exprs[exprIdx])
					} else {
						keyParts = append(keyParts, "(1)")
						keyExprs = append(keyExprs, "1")
					}
					exprIdx++
					continue
				}
				for _, col := range rel.Columns {
					if col.AttNum == attnum {
						keyParts = append(keyParts, ident(col.Name))
						keyExprs = append(keyExprs, ident(col.Name))
						break
					}
				}
			}
			if len(keyParts) == 0 {
				keyParts = []string{"a"}
			}
			out = append(out, &metadata.IndexMetadata{
				Name:         idx.Name,
				Unique:       idx.IsUnique,
				Primary:      idx.IsPrimary,
				IsConstraint: idx.ConstraintOID != 0,
				// The sync's key columns, each as pg_get_indexdef states it.
				Expressions: keyExprs,
				Definition:  "CREATE " + unique + "INDEX " + ident(idx.Name) + " ON " + only + ident(schemaName) + "." + ident(rel.Name) + " USING " + ident(am) + " (" + strings.Join(keyParts, ", ") + ")",
			})
		}
		return out
	}
	partKeyExpr := func(rel *pgcatalog.Relation) string {
		if rel.PartitionInfo == nil {
			return ""
		}
		var strat string
		switch rel.PartitionInfo.Strategy {
		case 'r':
			strat = "RANGE"
		case 'l':
			strat = "LIST"
		case 'h':
			strat = "HASH"
		default:
			return ""
		}
		var cols []string
		for _, attnum := range rel.PartitionInfo.KeyAttNums {
			for _, col := range rel.Columns {
				if col.AttNum == attnum {
					cols = append(cols, ident(col.Name))
					break
				}
			}
		}
		if len(cols) == 0 {
			return ""
		}
		return strat + " (" + strings.Join(cols, ", ") + ")"
	}
	var buildPartitions func(parent *pgcatalog.Relation) []*metadata.TablePartitionMetadata
	buildPartitions = func(parent *pgcatalog.Relation) []*metadata.TablePartitionMetadata {
		children := partChildren[parent.OID]
		if len(children) == 0 {
			return nil
		}
		expr := partKeyExpr(parent)
		out := make([]*metadata.TablePartitionMetadata, 0, len(children))
		for _, child := range children {
			out = append(out, &metadata.TablePartitionMetadata{
				Name:          child.Name,
				Expression:    expr,
				Indexes:       indexMeta(child),
				Subpartitions: buildPartitions(child),
			})
		}
		return out
	}
	// Map proc OID -> (schema, name) for synced trigger definitions.
	procByOID := make(map[uint32][2]string)
	for _, s := range c.UserSchemas() {
		for _, proc := range c.QueryPgProc(s.Name) {
			procByOID[proc.OID] = [2]string{s.Name, proc.ProName}
		}
	}
	colMeta := func(col *pgcatalog.Column, pos int32) *metadata.ColumnMetadata {
		cm := &metadata.ColumnMetadata{
			Name:     col.Name,
			Position: pos,
			Type:     c.FormatType(col.TypeOID, col.TypeMod),
			Nullable: !col.NotNull,
		}
		switch col.Identity {
		case 'a':
			cm.IsIdentity = true
			cm.IdentityGeneration = metadata.ColumnMetadata_ALWAYS
		case 'd':
			cm.IsIdentity = true
			cm.IdentityGeneration = metadata.ColumnMetadata_BY_DEFAULT
		}
		switch col.Generated {
		case 's':
			cm.Generation = &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_STORED, Expression: col.GenerationExpr}
		case 'v':
			cm.Generation = &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: col.GenerationExpr}
		}
		return cm
	}
	for _, s := range c.UserSchemas() {
		sm := &metadata.SchemaMetadata{Name: s.Name}
		relNames := make([]string, 0, len(s.Relations))
		for name := range s.Relations {
			relNames = append(relNames, name)
		}
		slices.Sort(relNames)
		for _, name := range relNames {
			rel := s.Relations[name]
			if rel.PartitionOf != 0 {
				continue
			}
			switch rel.RelKind {
			case 'r', 'p':
				tbl := &metadata.TableMetadata{
					Name:       rel.Name,
					Indexes:    indexMeta(rel),
					Partitions: buildPartitions(rel),
				}
				for i, col := range rel.Columns {
					tbl.Columns = append(tbl.Columns, colMeta(col, int32(i+1)))
				}
				for _, con := range c.ConstraintsOf(rel.OID) {
					switch con.Type {
					case pgcatalog.ConstraintFK:
						fk := &metadata.ForeignKeyMetadata{
							Name:      con.Name,
							Columns:   attNames(rel, con.Columns),
							OnDelete:  fkActions[con.FKDelAction],
							OnUpdate:  fkActions[con.FKUpdAction],
							MatchType: fkMatches[con.FKMatchType],
						}
						if ref := c.GetRelationByOID(con.FRelOID); ref != nil {
							fk.ReferencedTable = ref.Name
							fk.ReferencedColumns = attNames(ref, con.FColumns)
							if ref.Schema != nil {
								fk.ReferencedSchema = ref.Schema.Name
							}
						}
						tbl.ForeignKeys = append(tbl.ForeignKeys, fk)
					case pgcatalog.ConstraintCheck:
						tbl.CheckConstraints = append(tbl.CheckConstraints, &metadata.CheckConstraintMetadata{Name: con.Name, Expression: "(" + con.CheckExpr + ")"})
					case pgcatalog.ConstraintExclude:
						tbl.ExcludeConstraints = append(tbl.ExcludeConstraints, &metadata.ExcludeConstraintMetadata{Name: con.Name})
					}
				}
				for _, tr := range c.TriggersOf(rel.OID) {
					tm := &metadata.TriggerMetadata{Name: tr.Name}
					if fn, ok := procByOID[tr.FuncOID]; ok {
						tm.Body = "CREATE TRIGGER " + ident(tr.Name) + " BEFORE INSERT ON " + ident(s.Name) + "." + ident(rel.Name) + " FOR EACH ROW EXECUTE FUNCTION " + ident(fn[0]) + "." + ident(fn[1]) + "()"
					}
					tbl.Triggers = append(tbl.Triggers, tm)
				}
				sm.Tables = append(sm.Tables, tbl)
			case 'v':
				v := &metadata.ViewMetadata{Name: rel.Name, Definition: viewDefinition(c, s.Name, rel.Name, false)}
				for i, col := range rel.Columns {
					v.Columns = append(v.Columns, colMeta(col, int32(i+1)))
				}
				for _, tr := range c.TriggersOf(rel.OID) {
					v.Triggers = append(v.Triggers, &metadata.TriggerMetadata{Name: tr.Name})
				}
				sm.Views = append(sm.Views, v)
			case 'm':
				mv := &metadata.MaterializedViewMetadata{
					Name:       rel.Name,
					Definition: viewDefinition(c, s.Name, rel.Name, true),
					Indexes:    indexMeta(rel),
				}
				for i, col := range rel.Columns {
					mv.Columns = append(mv.Columns, colMeta(col, int32(i+1)))
				}
				sm.MaterializedViews = append(sm.MaterializedViews, mv)
			case 'f':
				ft := &metadata.ExternalTableMetadata{Name: rel.Name}
				for i, col := range rel.Columns {
					ft.Columns = append(ft.Columns, colMeta(col, int32(i+1)))
				}
				sm.ExternalTables = append(sm.ExternalTables, ft)
			case 'c':
				ct := &metadata.CompositeTypeMetadata{Name: rel.Name}
				for _, col := range rel.Columns {
					ct.Attributes = append(ct.Attributes, &metadata.CompositeTypeAttribute{
						Name: col.Name,
						Type: c.FormatType(col.TypeOID, col.TypeMod),
					})
				}
				sm.CompositeTypes = append(sm.CompositeTypes, ct)
			}
		}
		seqNames := make([]string, 0, len(s.Sequences))
		for name := range s.Sequences {
			seqNames = append(seqNames, name)
		}
		slices.Sort(seqNames)
		for _, name := range seqNames {
			seq := &metadata.SequenceMetadata{Name: name}
			// The sync names the column a sequence is owned by.
			if owner := c.GetRelationByOID(s.Sequences[name].OwnerRelOID); owner != nil {
				if cols := attNames(owner, []int16{s.Sequences[name].OwnerAttNum}); len(cols) == 1 {
					seq.OwnerTable, seq.OwnerColumn = owner.Name, cols[0]
				}
			}
			sm.Sequences = append(sm.Sequences, seq)
		}
		for _, typ := range c.QueryPgType(s.Name) {
			switch typ.TypType {
			case 'e':
				var labels []string
				for _, l := range c.QueryPgEnum(typ.OID) {
					labels = append(labels, l.EnumLabel)
				}
				sm.EnumTypes = append(sm.EnumTypes, &metadata.EnumTypeMetadata{Name: typ.TypName, Values: labels})
			case 'r':
				sm.RangeTypes = append(sm.RangeTypes, &metadata.RangeTypeMetadata{Name: typ.TypName})
			}
		}
		for _, proc := range c.QueryPgProc(s.Name) {
			if builtinCalls[strings.ToLower(proc.ProName)] {
				continue
			}
			// The sync stores a procedure among the functions, each with
			// its definition.
			if defs := definitions[[2]string{s.Name, proc.ProName}]; len(defs) > 0 {
				definitions[[2]string{s.Name, proc.ProName}] = defs[1:]
				sm.Functions = append(sm.Functions, &metadata.FunctionMetadata{Name: proc.ProName, Definition: defs[0]})
				continue
			}
			if proc.ProKind == 'p' {
				sm.Procedures = append(sm.Procedures, &metadata.ProcedureMetadata{Name: proc.ProName})
			} else {
				var args []string
				for _, oid := range proc.ProArgTypes {
					args = append(args, c.FormatType(oid, -1))
				}
				ret := "void"
				if proc.ProRetType != 0 {
					ret = c.FormatType(proc.ProRetType, -1)
				}
				if proc.ProRetSet {
					ret = "SETOF " + ret
				}
				sm.Functions = append(sm.Functions, &metadata.FunctionMetadata{
					Name:       proc.ProName,
					Definition: "CREATE OR REPLACE FUNCTION " + ident(s.Name) + "." + ident(proc.ProName) + "(" + strings.Join(args, ", ") + ") RETURNS " + ret + " LANGUAGE sql AS ''",
				})
			}
		}
		db.Schemas = append(db.Schemas, sm)
	}
	return db
}

func pgCatalogInventory(c *pgcatalog.Catalog) []walktest.Object {
	objects := []walktest.Object{
		{Key: schemaKey("pg_catalog")},
		{Key: schemaKey("information_schema")},
	}
	for _, s := range c.UserSchemas() {
		objects = append(objects, walktest.Object{Key: schemaKey(s.Name)})
		for _, rel := range s.Relations {
			k := relKey(s.Name, rel.Name)
			walkKind := relkinds[string(rel.RelKind)]
			objects = append(objects, walktest.Object{Key: k, Kind: walkKind})
			if rel.RelKind == 'p' {
				objects = append(objects, walktest.Object{Key: k, Kind: relPartitioned})
			}
			for _, col := range rel.Columns {
				objects = append(objects, walktest.Object{Key: columnKey(k, col.Name)})
			}
			for _, idx := range c.IndexesOf(rel.OID) {
				objects = append(objects, walktest.Object{Key: relKey(s.Name, idx.Name), Kind: relIndex})
			}
			for _, con := range c.ConstraintsOf(rel.OID) {
				objects = append(objects, walktest.Object{Key: constraintKey(k, con.Name)})
				if con.Type == pgcatalog.ConstraintPK {
					objects = append(objects, walktest.Object{Key: primaryKeyOf(k)})
				}
			}
			for _, tr := range c.TriggersOf(rel.OID) {
				objects = append(objects, walktest.Object{Key: trigKey(k, tr.Name)})
			}
		}
		for _, typ := range c.QueryPgType(s.Name) {
			typKind := typOther
			if typ.TypType == 'd' {
				typKind = typDomain
			}
			objects = append(objects, walktest.Object{Key: typeKey(s.Name, typ.TypName), Kind: typKind})
		}
		for _, seq := range s.Sequences {
			objects = append(objects, walktest.Object{Key: relKey(s.Name, seq.Name), Kind: relSequence})
		}
		for _, proc := range c.QueryPgProc(s.Name) {
			if proc.ProKind == 'p' {
				objects = append(objects, walktest.Object{Key: procKey(s.Name, proc.ProName)})
			} else {
				objects = append(objects, walktest.Object{Key: funcKey(s.Name, proc.ProName)})
			}
		}
	}
	return objects
}

// fkActions and fkMatches name a foreign key's actions and match type as
// the sync states them.
var (
	fkActions = map[byte]string{'a': "NO ACTION", 'r': "RESTRICT", 'c': "CASCADE", 'n': "SET NULL", 'd': "SET DEFAULT"}
	fkMatches = map[byte]string{'s': "SIMPLE", 'f': "FULL", 'p': "PARTIAL"}
)

// attNames names rel's columns by attnum.
func attNames(rel *pgcatalog.Relation, attnums []int16) []string {
	var names []string
	for _, attnum := range attnums {
		for _, col := range rel.Columns {
			if col.AttNum == attnum {
				names = append(names, col.Name)
				break
			}
		}
	}
	return names
}
