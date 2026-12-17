package review

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// catalogRefusal replays stmts, the change's first statements, in a
// mysql/catalog loaded with the synced schema, and returns a violation at the
// one the catalog refuses with one of catalogCodes, or nil. Those are errors
// in a statement's form, or in a name the sync lists with certainty; whether
// any other name exists is the walk's to judge, since the catalog takes one
// the sync does not list for missing. At any other refusal the replay ends,
// since it cannot follow what comes after.
func catalogRefusal(ctx context.Context, sql string, stmts []statement, snap *mysqlSnapshot, t review.Target) (v *walk.Violation) {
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
	c.SetVersion(catalogVersion(t))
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
	if strings.HasPrefix(refusal.Message, "You have an error in your SQL syntax; check the manual") {
		code, ok = review.UnsupportedForm, true
	}
	if !ok || uncertainName(refusal, stmts[last.Index].node, snap) || code != review.UnsupportedForm && namesPartial(stmts[last.Index].node, snap) {
		return nil
	}
	if t.LowerCaseTableNames == 0 && namesInTwoCases(stmts[:last.Index+1], schema) {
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

// catalogVersion returns the release whose rules the replay takes for a target.
func catalogVersion(t review.Target) catalog.Version {
	if strings.HasPrefix(t.EngineVersion, "8.4.") || strings.HasPrefix(t.EngineVersion, "9.") {
		return catalog.MySQL84
	}
	return catalog.MySQL80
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

// uncertainName reports whether a refusal names what the sync may not show
// as it is: an index a foreign key may have made, which an index of its name
// replaces, or an invisible primary key and its column, which the sync does
// not list.
func uncertainName(refusal *catalog.Error, n ast.Node, snap *mysqlSnapshot) bool {
	message := strings.ToLower(refusal.Message)
	switch refusal.Code {
	case 1061:
		for _, indexes := range snap.fkGeneratedIndexes {
			for name := range indexes {
				if strings.Contains(message, "'"+name+"'") {
					return true
				}
			}
		}
	case 1091:
		alter, ok := n.(*ast.AlterTableStmt)
		return strings.Contains(message, "'"+primaryIndex+"'") && !(ok && alter.Table != nil && snap.indexes[alter.Table.Name][primaryIndex])
	case 1054, 1072:
		return strings.Contains(message, "'"+gipkColumn+"'")
	}
	return false
}

// namesPartial reports whether a statement is on a table with a name outside
// ASCII the sync lists, or in a database with such a foreign key: MySQL may
// take it for another spelling, which the catalog does not.
func namesPartial(n ast.Node, snap *mysqlSnapshot) bool {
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

// catalogCodes are the MySQL errors a replay reports, with the condition each
// is.
var catalogCodes = map[int]review.FindingCode{
	1063: review.UnsupportedForm,
	1066: review.UnsupportedForm,
	1067: review.UnsupportedForm,
	1070: review.UnsupportedForm,
	1074: review.UnsupportedForm,
	1075: review.UnsupportedForm,
	1089: review.UnsupportedForm,
	1111: review.UnsupportedForm,
	1118: review.UnsupportedForm,
	1170: review.UnsupportedForm,
	1210: review.UnsupportedForm,
	1214: review.UnsupportedForm,
	1221: review.UnsupportedForm,
	1235: review.UnsupportedForm,
	1239: review.UnsupportedForm,
	1241: review.UnsupportedForm,
	1252: review.UnsupportedForm,
	1253: review.UnsupportedForm,
	1283: review.UnsupportedForm,
	1286: review.UnsupportedForm,
	1291: review.UnsupportedForm,
	1294: review.UnsupportedForm,
	1298: review.UnsupportedForm,
	1327: review.UnsupportedForm,
	1351: review.UnsupportedForm,
	1364: review.UnsupportedForm,
	1367: review.UnsupportedForm,
	1439: review.UnsupportedForm,
	1450: review.UnsupportedForm,
	1478: review.UnsupportedForm,
	1479: review.UnsupportedForm,
	1480: review.UnsupportedForm,
	1481: review.UnsupportedForm,
	1488: review.UnsupportedForm,
	1492: review.UnsupportedForm,
	1493: review.UnsupportedForm,
	1495: review.UnsupportedForm,
	1500: review.UnsupportedForm,
	1502: review.UnsupportedForm,
	1503: review.UnsupportedForm,
	1504: review.UnsupportedForm,
	1505: review.UnsupportedForm,
	1506: review.UnsupportedForm,
	1507: review.UnsupportedForm,
	1508: review.UnsupportedForm,
	1509: review.UnsupportedForm,
	1510: review.UnsupportedForm,
	1511: review.UnsupportedForm,
	1512: review.UnsupportedForm,
	1515: review.UnsupportedForm,
	1517: review.UnsupportedForm,
	1519: review.UnsupportedForm,
	1525: review.UnsupportedForm,
	1543: review.UnsupportedForm,
	1551: review.UnsupportedForm,
	1584: review.UnsupportedForm,
	1652: review.UnsupportedForm,
	1659: review.UnsupportedForm,
	1687: review.UnsupportedForm,
	1701: review.UnsupportedForm,
	1732: review.UnsupportedForm,
	1735: review.UnsupportedForm,
	1822: review.UnsupportedForm,
	1828: review.UnsupportedForm,
	1829: review.UnsupportedForm,
	1830: review.UnsupportedForm,
	1845: review.UnsupportedForm,
	1846: review.UnsupportedForm,
	3011: review.UnsupportedForm,
	3102: review.UnsupportedForm,
	3104: review.UnsupportedForm,
	3106: review.UnsupportedForm,
	3107: review.UnsupportedForm,
	3108: review.UnsupportedForm,
	3109: review.UnsupportedForm,
	3146: review.UnsupportedForm,
	3184: review.UnsupportedForm,
	3517: review.UnsupportedForm,
	3568: review.UnsupportedForm,
	3579: review.UnsupportedForm,
	3584: review.UnsupportedForm,
	3585: review.UnsupportedForm,
	3586: review.UnsupportedForm,
	3596: review.UnsupportedForm,
	3644: review.UnsupportedForm,
	3708: review.UnsupportedForm,
	3710: review.UnsupportedForm,
	3714: review.UnsupportedForm,
	3730: review.UnsupportedForm,
	3734: review.UnsupportedForm,
	3756: review.UnsupportedForm,
	3758: review.UnsupportedForm,
	3762: review.UnsupportedForm,
	3763: review.UnsupportedForm,
	3767: review.UnsupportedForm,
	3772: review.UnsupportedForm,
	3776: review.UnsupportedForm,
	3780: review.UnsupportedForm,
	3812: review.UnsupportedForm,
	3814: review.UnsupportedForm,
	3815: review.UnsupportedForm,
	3816: review.UnsupportedForm,
	3818: review.UnsupportedForm,
	3837: review.UnsupportedForm,
	3855: review.UnsupportedForm,
	3889: review.UnsupportedForm,
	3943: review.UnsupportedForm,
	3959: review.UnsupportedForm,
	3979: review.UnsupportedForm,
	3998: review.UnsupportedForm,
	4025: review.UnsupportedForm,
	4028: review.UnsupportedForm,
	6125: review.UnsupportedForm,
	1054: review.ObjectNotFound,
	1115: review.UnsupportedForm,
	1193: review.ObjectNotFound,
	1350: review.UnsupportedForm,
	1542: review.UnsupportedForm,
	3522: review.UnsupportedForm,
	3822: review.NameTaken,
	3940: review.ObjectNotFound,
	3941: review.WrongObjectKind,
	3942: review.UnsupportedForm,
	1091: review.ObjectNotFound,
	1826: review.NameTaken,
	1072: review.ObjectNotFound,
	1060: review.DuplicateName,
	1061: review.DuplicateName,
	1068: review.NameTaken,
	1280: review.ReservedName,
	1553: review.IndexBacksConstraint,
}

// partlyLoaded returns the relations, in lower case, whose errors are not the
// server's: those the catalog could not load as the schema defines them, which
// include one of two whose names differ only in case, and those judged by one
// of them, the tables a foreign key ties to it and every view.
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
