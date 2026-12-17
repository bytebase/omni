package review

import (
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/catalog"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// catalogRefusal replays stmts, the change's first statements, in an
// oceanbase/catalog loaded with the synced schema, and returns a violation at
// the one the catalog refuses with one of catalogCodes, or nil. Those are
// errors in a statement's form, or in a name the sync lists with certainty;
// whether any other name exists is the walk's to judge, since the catalog takes
// one the sync does not list for missing. At any other refusal the replay ends,
// since it cannot follow what comes after, but at a sequence's, which changes
// nothing else.
func catalogRefusal(ctx context.Context, sql string, stmts []statement, snap *oceanBaseSnapshot, t review.Target) (v *walk.Violation) {
	if !slices.ContainsFunc(stmts, changesSchema) {
		return nil
	}
	defer func() {
		// A schema or statement the catalog fails on is one it does not judge.
		if recover() != nil {
			v = nil
		}
	}()
	schema := t.Schema
	if t.OtherSpecs {
		// Another spec may have changed any table first, so only those the
		// change makes are there.
		schema = &metadata.DatabaseSchemaMetadata{Name: schema.GetName(), CharacterSet: schema.GetCharacterSet(), Collation: schema.GetCollation()}
	}
	c := catalog.New()
	report, err := c.LoadMetadata(ctx, schema)
	if err != nil {
		return nil
	}
	c.SetForeignKeyChecks(t.ForeignKeyChecks == review.SwitchOn)
	// The catalog rewrites the tree of a view's query, so each target's parses
	// its own.
	results, err := c.Exec(sql[:stmts[len(stmts)-1].loc.End], &catalog.ExecOptions{ContinueOnError: true})
	if err != nil {
		return nil
	}
	last := slices.IndexFunc(results, func(r catalog.ExecResult) bool {
		return r.Error != nil && !isSequence(stmts[r.Index].node)
	})
	if last < 0 {
		return nil
	}
	var refusal *catalog.Error
	if !errors.As(results[last].Error, &refusal) {
		return nil
	}
	last = results[last].Index
	code, ok := catalogCodes[refusal.Code]
	if !ok || uncertain(refusal, stmts[last].node, report, snap, t.OtherSpecs) || namesPartial(stmts[last].node, snap) {
		return nil
	}
	if t.LowerCaseTableNames == 0 && namesInTwoCases(stmts[:last+1], schema) {
		return nil
	}
	partly := partlyLoaded(report, schema)
	for _, s := range stmts[:last+1] {
		if namesOutsideASCII(sql, s.loc) || namesAny(s.node, partly) || t.OtherSpecs && createsIfMissing(s.node) {
			return nil
		}
	}
	return &walk.Violation{
		Statement: last,
		Check:     walk.Check{Note: &walkNote{rng: rangeOf(stmts[last].loc), present: refused(refusal), presentCode: code}},
		Got:       walk.Present,
	}
}

// refused is the text of a finding that is OceanBase's own error.
func refused(e *catalog.Error) string {
	return "OceanBase refuses this statement: " + e.Message + " (error " + strconv.Itoa(e.Code) + ")."
}

// changesSchema reports whether a statement may be one the catalog judges:
// any but those that read or write rows or set the session.
func changesSchema(s statement) bool {
	switch s.node.(type) {
	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.LoadDataStmt, *ast.SelectStmt, *ast.DoStmt, *ast.SetStmt, *ast.UseStmt,
		*ast.BeginStmt, *ast.CommitStmt, *ast.SavepointStmt:
		return false
	}
	return true
}

// losesSettings reports whether a statement sets one of the session's
// variables the catalog judges by to a value that is not written out, such as
// @OLD_SQL_MODE, or to one it does not follow: an sql_mode that is not strict,
// and any value beside a DEFAULT, which OceanBase ignores (verified on 4.3.5).
func losesSettings(s statement) bool {
	set, ok := s.node.(*ast.SetStmt)
	if !ok {
		return false
	}
	besideDefault := false
	for _, a := range set.Assignments {
		switch sessionVariable(a) {
		case "foreign_key_checks", "explicit_defaults_for_timestamp":
			if besideDefault || setSwitch(a.Value) == review.SwitchUnknown {
				return true
			}
		case "sql_mode":
			mode, ok := a.Value.(*ast.StringLit)
			if besideDefault || !ok || !strings.Contains(strings.ToUpper(mode.Value), "STRICT_") {
				return true
			}
		}
		if _, ok := a.Value.(*ast.DefaultExpr); ok {
			besideDefault = true
		}
	}
	return false
}

// uncertain reports whether a refusal rests on what the sync does not show as
// it is: the primary key, for which it takes a secondary index named PRIMARY;
// the hidden column __pk_increment; a name OceanBase makes up for a constraint;
// the recycle bin and catalogs; a function the catalog did not load, another spec
// may have made, another database may hold, or the sync lists by a name outside
// ASCII, where fé is also fe; a relation a statement drops
// (1051), not one a query's select list names; and clauses of one ALTER TABLE.
func uncertain(refusal *catalog.Error, n ast.Node, report *catalog.LoadMetadataReport, snap *oceanBaseSnapshot, otherSpecs bool) bool {
	message := strings.ToLower(refusal.Message)
	if _, creates := n.(*ast.CreateTableStmt); !creates && strings.Contains(message, "'"+primaryIndex+"'") || strings.Contains(message, "'"+pkIncrement+"'") {
		return true
	}
	query := false
	switch x := n.(type) {
	case *ast.FlashbackStmt, *ast.CatalogStmt:
		return true
	case *ast.CreateViewStmt, *ast.AlterViewStmt:
		query = true
	case *ast.CreateTableStmt:
		query = x.Select != nil
	}
	switch refusal.Code {
	case 1051:
		return !query
	case 1235, 4179:
		return togetherRefusal.MatchString(message)
	case 1091, 3821, 3940:
		return madeUpName.MatchString(message)
	case 1305:
		for key := range report.Missing {
			if strings.HasPrefix(key, "function:") {
				return true
			}
		}
		return !query || otherSpecs || callsQualified(n) || snap.partial[[2]string{spaceFunction, ""}]
	}
	return false
}

// togetherRefusal matches OceanBase's refusals of two clauses in one ALTER
// TABLE, which a later release may take (spec §8, O5).
var togetherRefusal = regexp.MustCompile(`together with other ddls|in single stmt|at the same time`)

// madeUpName matches the name OceanBase makes up for a constraint, which ends
// in 16 digits the catalog cannot know.
var madeUpName = regexp.MustCompile(`_ob(fk|check)_\d{16}'`)

// callsQualified reports whether a query calls a function of a named database.
func callsQualified(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(m ast.Node) bool {
		call, ok := m.(*ast.FuncCallExpr)
		found = found || ok && call.Schema != ""
		return !found
	})
	return found
}

// namesPartial reports whether a statement is on a table with a name outside
// ASCII the sync lists, or in a database with such a foreign key: OceanBase
// may take it for another spelling, which the catalog does not.
func namesPartial(n ast.Node, snap *oceanBaseSnapshot) bool {
	tables := map[string]bool{}
	for k := range snap.partial {
		switch {
		case k[0] == spaceForeignKey:
			return true
		case k[1] != "":
			tables[strings.ToLower(k[1])] = true
		}
	}
	return namesAny(n, tables)
}

// createsIfMissing reports whether a statement may leave a table it did not
// make: CREATE TABLE IF NOT EXISTS.
func createsIfMissing(n ast.Node) bool {
	create, ok := n.(*ast.CreateTableStmt)
	return ok && create.IfNotExists
}

// catalogCodes are the OceanBase errors a replay reports, with the condition
// each is. The catalog answers each as a recorded OceanBase did. Left out are
// errors on whether a name exists, which is the walk's to judge, and on what a
// schema does not show: a tablespace, a tablegroup, a column group, and
// whether a table has a primary key (uncertain).
var catalogCodes = map[int]review.FindingCode{
	1051:  review.ObjectNotFound,
	1054:  review.ObjectNotFound,
	1072:  review.ObjectNotFound,
	1091:  review.ObjectNotFound,
	1109:  review.ObjectNotFound,
	1176:  review.ObjectNotFound,
	1305:  review.ObjectNotFound,
	1327:  review.ObjectNotFound,
	1507:  review.ObjectNotFound,
	3011:  review.ObjectNotFound,
	3820:  review.ObjectNotFound,
	3821:  review.ObjectNotFound,
	3940:  review.ObjectNotFound,
	5031:  review.ObjectNotFound,
	5929:  review.ObjectNotFound,
	10502: review.ObjectNotFound,
	1060:  review.DuplicateName,
	1061:  review.DuplicateName,
	1062:  review.DuplicateName,
	1066:  review.DuplicateName,
	1331:  review.DuplicateName,
	1517:  review.DuplicateName,
	1052:  review.UnsupportedForm,
	1064:  review.UnsupportedForm,
	1067:  review.UnsupportedForm,
	1074:  review.UnsupportedForm,
	1075:  review.UnsupportedForm,
	1089:  review.UnsupportedForm,
	1096:  review.UnsupportedForm,
	1115:  review.UnsupportedForm,
	1149:  review.UnsupportedForm,
	1167:  review.UnsupportedForm,
	1210:  review.UnsupportedForm,
	1215:  review.UnsupportedForm,
	1221:  review.UnsupportedForm,
	1234:  review.UnsupportedForm,
	1235:  review.UnsupportedForm,
	1253:  review.UnsupportedForm,
	1273:  review.UnsupportedForm,
	1280:  review.ReservedName,
	1283:  review.UnsupportedForm,
	1294:  review.UnsupportedForm,
	1298:  review.UnsupportedForm,
	1308:  review.UnsupportedForm,
	1313:  review.UnsupportedForm,
	1320:  review.UnsupportedForm,
	1350:  review.UnsupportedForm,
	1351:  review.UnsupportedForm,
	1362:  review.UnsupportedForm,
	1363:  review.UnsupportedForm,
	1488:  review.UnsupportedForm,
	1500:  review.UnsupportedForm,
	1503:  review.UnsupportedForm,
	1505:  review.UnsupportedForm,
	1508:  review.UnsupportedForm,
	1525:  review.UnsupportedForm,
	1551:  review.UnsupportedForm,
	1582:  review.UnsupportedForm,
	1583:  review.UnsupportedForm,
	1653:  review.UnsupportedForm,
	1687:  review.UnsupportedForm,
	3102:  review.UnsupportedForm,
	3106:  review.UnsupportedForm,
	3108:  review.UnsupportedForm,
	3596:  review.UnsupportedForm,
	3762:  review.UnsupportedForm,
	3812:  review.UnsupportedForm,
	3837:  review.UnsupportedForm,
	3855:  review.UnsupportedForm,
	3941:  review.UnsupportedForm,
	3942:  review.UnsupportedForm,
	3943:  review.UnsupportedForm,
	3959:  review.UnsupportedForm,
	4016:  review.UnsupportedForm,
	4028:  review.UnsupportedForm,
	4147:  review.UnsupportedForm,
	4179:  review.UnsupportedForm,
	5063:  review.UnsupportedForm,
	5258:  review.UnsupportedForm,
	5320:  review.UnsupportedForm,
	5454:  review.UnsupportedForm,
	5798:  review.UnsupportedForm,
	5874:  review.UnsupportedForm,
	5875:  review.UnsupportedForm,
	7601:  review.UnsupportedForm,
	10503: review.UnsupportedForm,
}

// partlyLoaded returns the relations, in lower case, whose errors are not the
// server's: those the catalog could not load as the schema defines them, which
// include one of two whose names differ only in case, and those judged by one
// of them, the tables a foreign key ties to it and every view.
func partlyLoaded(report *catalog.LoadMetadataReport, schema *metadata.DatabaseSchemaMetadata) map[string]bool {
	partly := map[string]bool{}
	for _, objects := range []map[string]error{report.Degraded, report.Missing, report.Incomplete} {
		for key := range objects {
			if kind, name, ok := strings.Cut(key, ":"); ok {
				if kind == "trigger" {
					// "trigger:<table>.<name>".
					name, _, _ = strings.Cut(name, ".")
				}
				partly[strings.ToLower(name)] = true
			}
		}
	}
	if len(partly) == 0 {
		return nil
	}
	tied := maps.Clone(partly)
	for _, s := range schema.GetSchemas() {
		for _, table := range s.GetTables() {
			child := strings.ToLower(table.GetName())
			for _, fk := range table.GetForeignKeys() {
				parent := strings.ToLower(fk.GetReferencedTable())
				if partly[child] || partly[parent] {
					tied[child], tied[parent] = true, true
				}
			}
		}
		for _, view := range s.GetViews() {
			tied[strings.ToLower(view.GetName())] = true
		}
	}
	return tied
}

// namesInTwoCases reports whether the statements name a table or database whose
// name the schema or another of them has in another case. A server whose
// lower_case_table_names is 0 tells the two apart, which the catalog does not.
// Tables of different databases count as one, since which database an
// unqualified name is in depends on the USE before it.
func namesInTwoCases(stmts []statement, schema *metadata.DatabaseSchemaMetadata) bool {
	databases, relations := map[string]string{}, map[string]string{}
	databases[strings.ToLower(schema.GetName())] = schema.GetName()
	for _, s := range schema.GetSchemas() {
		for _, table := range s.GetTables() {
			relations[strings.ToLower(table.GetName())] = table.GetName()
		}
		for _, view := range s.GetViews() {
			relations[strings.ToLower(view.GetName())] = view.GetName()
		}
	}
	twice := false
	see := func(spelled map[string]string, name string) {
		key := strings.ToLower(name)
		if other, seen := spelled[key]; seen && other != name {
			twice = true
		}
		spelled[key] = name
	}
	for _, s := range stmts {
		ast.Inspect(s.node, func(n ast.Node) bool {
			if ref, ok := n.(*ast.TableRef); ok {
				see(databases, ref.Schema)
				see(relations, ref.Name)
			}
			return !twice
		})
	}
	return twice
}

// namesAny reports whether a statement names one of relations.
func namesAny(n ast.Node, relations map[string]bool) bool {
	found := false
	if len(relations) > 0 {
		ast.Inspect(n, func(m ast.Node) bool {
			if ref, ok := m.(*ast.TableRef); ok {
				found = found || relations[strings.ToLower(ref.Name)]
			}
			return !found
		})
	}
	return found
}
