package review

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/catalog"
)

// catalogRefusal replays stmts, the change's first statements, in a
// tidb/catalog loaded with the synced schema, and returns a violation at the
// one the catalog refuses with one of catalogCodes, or nil. Those are errors
// in a statement's form, or in a name the sync lists with certainty; whether
// any other name exists is the walk's to judge, since the catalog takes one
// the sync does not list for missing. At any other refusal the replay ends,
// since it cannot follow what comes after.
func catalogRefusal(ctx context.Context, sql string, stmts []statement, snap *tidbSnapshot, t review.Target) (v *walk.Violation) {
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
	results, err := c.Exec(sql[:stmts[len(stmts)-1].loc.End], nil)
	if err != nil || len(results) == 0 {
		return nil
	}
	last := results[len(results)-1]
	var refusal *catalog.Error
	if !errors.As(last.Error, &refusal) {
		return nil
	}
	code, ok := catalogCodes[refusal.Code]
	if !ok || uncertain(refusal, sql, stmts[:last.Index+1]) || namesPartial(stmts[last.Index].node, snap) {
		return nil
	}
	partly := partlyLoaded(report, schema)
	for _, s := range stmts[:last.Index+1] {
		if namesOutsideASCII(sql, s.loc) || namesAny(s.node, partly) || t.OtherSpecs && createsIfMissing(s.node) {
			return nil
		}
	}
	message := engineName + " refuses this statement: " + refusal.Message + " (error " + strconv.Itoa(refusal.Code) + ")."
	return &walk.Violation{
		Statement: last.Index,
		Check:     walk.Check{Note: &walkNote{rng: rangeOf(stmts[last.Index].loc), present: message, presentCode: code}},
		Got:       walk.Present,
	}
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

// losesSettings reports whether a statement sets one of the variables the
// catalog judges by to a value that is not written out, such as
// @OLD_SQL_MODE.
func losesSettings(s statement) bool {
	set, ok := executed(s.node).(*ast.SetStmt)
	if !ok {
		return false
	}
	return slices.ContainsFunc(set.Assignments, func(a *ast.Assignment) bool {
		if a.Column == nil {
			return false
		}
		name := strings.TrimPrefix(strings.ToLower(a.Column.Column), "@@")
		name = name[strings.LastIndexByte(name, '.')+1:]
		switch name {
		case "foreign_key_checks", "tidb_enable_check_constraint", "tidb_enable_extended_stats":
			return setSwitch(a.Value) == review.SwitchUnknown
		case "sql_mode":
			switch a.Value.(type) {
			case *ast.StringLit, *ast.ColumnRef:
				return false
			}
			return true
		}
		return false
	})
}

// uncertain reports whether a refusal rests on what the sync does not show: a
// server variable its message names; a relation a statement drops (1051), not a
// star of a view's query that has no table; or tidb_enable_check_constraint,
// which decides whether a DROP CHECK before it took the constraint away (3959).
func uncertain(refusal *catalog.Error, sql string, stmts []statement) bool {
	switch refusal.Code {
	case 1051:
		_, view := executed(stmts[len(stmts)-1].node).(*ast.CreateViewStmt)
		return !view
	case 3959:
	default:
		return strings.Contains(refusal.Message, "tidb_enable_")
	}
	return slices.ContainsFunc(stmts, func(s statement) bool {
		alter, ok := executed(s.node).(*ast.AlterTableStmt)
		return ok && slices.ContainsFunc(alter.Commands, func(c *ast.AlterTableCmd) bool {
			if c.Type != ast.ATDropConstraint {
				return false
			}
			kind := dropKindOf(sql, c)
			return kind == dropCheck || kind == dropConstraint
		})
	})
}

// namesPartial reports whether a statement is on a table with a name outside
// ASCII the sync lists: TiDB may take it for another spelling, which the
// catalog does not.
func namesPartial(n ast.Node, snap *tidbSnapshot) bool {
	tables := map[string]bool{}
	for k := range snap.mixed {
		if k[1] != "" {
			tables[k[1]] = true
		}
	}
	return namesAny(n, tables)
}

// createsIfMissing reports whether a statement may leave a table or sequence it
// did not make: CREATE ... IF NOT EXISTS.
func createsIfMissing(n ast.Node) bool {
	switch x := executed(n).(type) {
	case *ast.CreateTableStmt:
		return x.IfNotExists
	case *ast.CreateSequenceStmt:
		return x.IfNotExists
	}
	return false
}

// catalogCodes are the TiDB errors a replay reports, with the condition each
// is. The catalog answers each as a recorded TiDB did. Left out are errors on
// whether a name exists, which is the walk's to judge, and on what a schema
// does not show, such as a placement policy.
var catalogCodes = map[int]review.FindingCode{
	1051: review.ObjectNotFound,
	1054: review.ObjectNotFound,
	1060: review.DuplicateName,
	1061: review.DuplicateName,
	1066: review.DuplicateName,
	1068: review.NameTaken,
	1072: review.ObjectNotFound,
	1091: review.ObjectNotFound,
	1176: review.ObjectNotFound,
	1280: review.ReservedName,
	1059: review.NameTooLong,
	1305: review.ObjectNotFound,
	1347: review.WrongObjectKind,
	1488: review.ObjectNotFound,
	1507: review.ObjectNotFound,
	1517: review.DuplicateName,
	1553: review.IndexBacksConstraint,
	1735: review.ObjectNotFound,
	1826: review.NameTaken,
	3579: review.ObjectNotFound,
	3591: review.DuplicateName,
	3734: review.ObjectNotFound,
	8109: review.ObjectNotFound,
	1067: review.UnsupportedForm,
	1074: review.UnsupportedForm,
	1075: review.UnsupportedForm,
	1089: review.UnsupportedForm,
	1090: review.UnsupportedForm,
	1101: review.UnsupportedForm,
	1105: review.UnsupportedForm,
	1113: review.UnsupportedForm,
	1115: review.UnsupportedForm,
	1149: review.UnsupportedForm,
	1170: review.UnsupportedForm,
	1171: review.UnsupportedForm,
	1210: review.UnsupportedForm,
	1215: review.UnsupportedForm,
	1235: review.UnsupportedForm,
	1239: review.UnsupportedForm,
	1241: review.UnsupportedForm,
	1253: review.UnsupportedForm,
	1273: review.UnsupportedForm,
	1286: review.UnsupportedForm,
	1291: review.UnsupportedForm,
	1292: review.UnsupportedForm,
	1294: review.UnsupportedForm,
	1350: review.UnsupportedForm,
	1351: review.UnsupportedForm,
	1353: review.UnsupportedForm,
	1391: review.UnsupportedForm,
	1425: review.UnsupportedForm,
	1426: review.UnsupportedForm,
	1427: review.UnsupportedForm,
	1439: review.UnsupportedForm,
	1479: review.UnsupportedForm,
	1480: review.UnsupportedForm,
	1481: review.UnsupportedForm,
	1492: review.UnsupportedForm,
	1493: review.UnsupportedForm,
	1495: review.UnsupportedForm,
	1503: review.UnsupportedForm,
	1505: review.UnsupportedForm,
	1506: review.UnsupportedForm,
	1508: review.UnsupportedForm,
	1509: review.UnsupportedForm,
	1512: review.UnsupportedForm,
	1515: review.UnsupportedForm,
	1562: review.UnsupportedForm,
	1564: review.UnsupportedForm,
	1582: review.UnsupportedForm,
	1657: review.UnsupportedForm,
	1659: review.UnsupportedForm,
	1701: review.UnsupportedForm,
	1732: review.UnsupportedForm,
	1822: review.UnsupportedForm,
	1828: review.UnsupportedForm,
	1829: review.UnsupportedForm,
	1830: review.UnsupportedForm,
	1846: review.UnsupportedForm,
	3102: review.UnsupportedForm,
	3106: review.UnsupportedForm,
	3107: review.UnsupportedForm,
	3108: review.UnsupportedForm,
	3109: review.UnsupportedForm,
	3146: review.UnsupportedForm,
	3522: review.UnsupportedForm,
	3584: review.UnsupportedForm,
	3585: review.UnsupportedForm,
	3586: review.UnsupportedForm,
	3596: review.UnsupportedForm,
	3730: review.UnsupportedForm,
	3733: review.UnsupportedForm,
	3753: review.UnsupportedForm,
	3756: review.UnsupportedForm,
	3757: review.UnsupportedForm,
	3758: review.UnsupportedForm,
	3762: review.UnsupportedForm,
	3770: review.UnsupportedForm,
	3780: review.UnsupportedForm,
	3813: review.UnsupportedForm,
	3820: review.ObjectNotFound,
	3837: review.UnsupportedForm,
	3855: review.UnsupportedForm,
	3959: review.UnsupportedForm,
	4113: review.UnsupportedForm,
	4136: review.UnsupportedForm,
	8148: review.UnsupportedForm,
	8149: review.UnsupportedForm,
	8200: review.UnsupportedForm,
	8216: review.UnsupportedForm,
	8230: review.UnsupportedForm,
	8232: review.UnsupportedForm,
	8233: review.UnsupportedForm,
	8237: review.UnsupportedForm,
	8242: review.UnsupportedForm,
	8264: review.UnsupportedForm,
	8266: review.UnsupportedForm,
}

// partlyLoaded returns the relations, in lower case, whose errors are not the
// server's: those the catalog could not load as the schema defines them, and
// those judged by one of them, the tables a foreign key ties to it and every
// view.
func partlyLoaded(report *catalog.LoadMetadataReport, schema *metadata.DatabaseSchemaMetadata) map[string]bool {
	partly := map[string]bool{}
	for _, objects := range []map[string]error{report.Degraded, report.Missing, report.Incomplete} {
		for key := range objects {
			if _, name, ok := strings.Cut(key, ":"); ok {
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
