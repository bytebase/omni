package review

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// catalogRefusal replays stmts, the change's first statements, in a
// mariadb/catalog loaded with the synced schema, and returns a violation at the
// one the catalog refuses with one of catalogCodes, or nil. Those are errors
// in a statement's form, or in a name the sync lists with certainty; whether
// any other name exists is the walk's to judge, since the catalog takes one
// the sync does not list for missing. At any other refusal the replay ends,
// since it cannot follow what comes after.
func catalogRefusal(ctx context.Context, sql string, stmts []statement, snap *mariadbSnapshot, t review.Target) (v *walk.Violation) {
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
	if strings.HasPrefix(refusal.Message, "You have an error in your SQL syntax; check the manual") {
		code, ok = review.UnsupportedForm, true
	}
	if !ok || uncertainName(refusal, stmts[last.Index].node, c, snap) || uncheckedForeignKey(refusal, stmts[last.Index], c) || code != review.UnsupportedForm && namesPartial(stmts[last.Index].node, snap) {
		return nil
	}
	if t.LowerCaseTableNames == 0 && namesInTwoCases(stmts[:last.Index+1], schema) {
		return nil
	}
	partly := partlyLoaded(report, schema)
	for name := range snap.versioned {
		// The sync lists no hidden column of a system-versioned table.
		partly[strings.ToLower(name)] = true
	}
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
// catalog judges by, or runs under one, to a value that is not written out,
// such as @OLD_SQL_MODE or DEFAULT, which takes the global value.
func losesSettings(s statement) bool {
	assignments := s.options
	if set, ok := s.node.(*ast.SetStmt); ok {
		assignments = set.Assignments
	}
	return slices.ContainsFunc(assignments, func(a *ast.Assignment) bool {
		if a.Column == nil {
			return false
		}
		name := strings.TrimPrefix(strings.ToLower(a.Column.Column), "@@")
		name = name[strings.LastIndexByte(name, '.')+1:]
		if name != "sql_mode" && name != "innodb_strict_mode" && name != "foreign_key_checks" {
			return false
		}
		switch x := a.Value.(type) {
		case *ast.StringLit, *ast.BoolLit, *ast.ColumnRef:
			return false
		case *ast.IntLit:
			return name == "sql_mode" && x.Value != 0 // a number names modes by their bits
		}
		return true
	})
}

// uncertainName reports whether a refusal rests on a name the sync does not
// settle: an index a foreign key may have made, which an index of its name
// replaces (1061); a foreign key's parent the catalog does not hold, which
// MariaDB answers as it does one that does not match (1005); an engine or
// full-text parser a plugin may add to the server (1286, 1128); and a relation a
// statement drops (1051), not one a view's select list names.
func uncertainName(refusal *catalog.Error, n ast.Node, c *catalog.Catalog, snap *mariadbSnapshot) bool {
	switch refusal.Code {
	case 1061:
		message := strings.ToLower(refusal.Message)
		for _, indexes := range snap.fkGeneratedIdx {
			for name := range indexes {
				if strings.Contains(message, "'"+name+"'") {
					return true
				}
			}
		}
	case 1005:
		return !holdsParents(n, c)
	case 1051, 1128:
		_, create := n.(*ast.CreateViewStmt)
		_, alter := n.(*ast.AlterViewStmt)
		return !create && !alter
	case 1286:
		for engine := range pluginEngines {
			if strings.Contains(strings.ToLower(refusal.Message), "'"+engine+"'") {
				return true
			}
		}
	}
	return false
}

// uncheckedForeignKey reports whether a refusal of a change to a foreign key's
// column rests on foreign_key_checks being on. mariadb:11.8.8 refuses it either
// way, and mariadb:10.7.8 runs it with them off.
func uncheckedForeignKey(refusal *catalog.Error, s statement, c *catalog.Catalog) bool {
	switch refusal.Code {
	case 1829, 1832, 1833:
	case 1846:
		if !strings.Contains(refusal.Message, "participating in a foreign key") {
			return false
		}
	default:
		return false
	}
	if on, named := fkOption(s.options); named {
		return on != review.SwitchOn
	}
	return !c.ForeignKeyChecks()
}

// pluginEngines are the storage engines a plugin MariaDB ships or a third party
// writes may add to a server.
var pluginEngines = map[string]bool{
	"xtradb": true, "mrg_maria": true, "archive": true, "blackhole": true, "federated": true, "federatedx": true,
	"sql_sequence": true, "s3": true, "rocksdb": true, "tokudb": true, "mroonga": true, "sphinx": true, "spider": true,
	"connect": true, "columnstore": true, "oqgraph": true, "cassandra": true, "example": true, "ndbcluster": true,
	"ndb": true, "partition": true, "wsrep": true, "test_sql_discovery": true, "pbxt": true, "ibmdb2i": true,
}

// holdsParents reports whether the catalog holds every table a statement's
// foreign keys reference. An ALTER TABLE that also renames its table finds them
// by rules of its own (foreignKeyTarget).
func holdsParents(n ast.Node, c *catalog.Catalog) bool {
	if alter, ok := n.(*ast.AlterTableStmt); ok {
		for _, cmd := range alter.Commands {
			if cmd.Type == ast.ATRenameTable {
				return false
			}
		}
	}
	holds := true
	ast.Inspect(n, func(m ast.Node) bool {
		var parent *ast.TableRef
		switch x := m.(type) {
		case *ast.Constraint:
			parent = x.RefTable
		case *ast.ColumnConstraint:
			parent = x.RefTable
		}
		if parent != nil {
			db := c.GetDatabase(cmp.Or(parent.Schema, c.CurrentDatabase()))
			holds = holds && db != nil && db.GetTable(parent.Name) != nil
		}
		return holds
	})
	return holds
}

// namesPartial reports whether a statement is on a table with a name outside
// ASCII the sync lists, or in a database with such a foreign key: MariaDB may
// take it for another spelling, which the catalog does not.
func namesPartial(n ast.Node, snap *mariadbSnapshot) bool {
	tables := map[string]bool{}
	for k := range snap.mixed {
		switch {
		case k[0] == spaceForeignKey:
			return true
		case k[1] != "":
			tables[strings.ToLower(k[1])] = true
		}
	}
	return namesAny(n, tables)
}

// createsIfMissing reports whether a statement may leave a table or sequence it
// did not make: CREATE ... IF NOT EXISTS.
func createsIfMissing(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.CreateTableStmt:
		return x.IfNotExists
	case *ast.CreateSequenceStmt:
		return x.IfNotExists
	}
	return false
}

// catalogCodes are the MariaDB errors a replay reports, with the condition each
// is. The catalog answers each as a recorded MariaDB did. Left out are errors
// on whether a name exists, which is the walk's to judge, and those that depend
// on what a schema does not show: a tablespace's state, a plugin, the clock, or
// @@system_versioning_alter_history.
var catalogCodes = map[int]review.FindingCode{
	1051: review.ObjectNotFound,
	1054: review.ObjectNotFound,
	1060: review.DuplicateName,
	1061: review.DuplicateName,
	1068: review.NameTaken,
	1072: review.ObjectNotFound,
	1091: review.ObjectNotFound,
	1102: review.CrossDatabaseReference,
	1176: review.ObjectNotFound,
	1280: review.ReservedName,
	1059: review.NameTooLong,
	1553: review.IndexBacksConstraint,
	1826: review.NameTaken,
	4009: review.ObjectNotFound,
	4031: review.ObjectNotFound,
	4086: review.WrongObjectKind,
	1005: review.UnsupportedForm,
	1031: review.UnsupportedForm,
	1052: review.UnsupportedForm,
	1063: review.UnsupportedForm,
	1071: review.UnsupportedForm,
	1074: review.UnsupportedForm,
	1075: review.UnsupportedForm,
	1089: review.UnsupportedForm,
	1090: review.UnsupportedForm,
	1096: review.UnsupportedForm,
	1113: review.UnsupportedForm,
	1115: review.UnsupportedForm,
	1118: review.UnsupportedForm,
	1128: review.UnsupportedForm,
	1170: review.UnsupportedForm,
	1210: review.UnsupportedForm,
	1217: review.UnsupportedForm,
	1235: review.UnsupportedForm,
	1239: review.UnsupportedForm,
	1241: review.UnsupportedForm,
	1252: review.UnsupportedForm,
	1253: review.UnsupportedForm,
	1264: review.UnsupportedForm,
	1283: review.UnsupportedForm,
	1286: review.UnsupportedForm,
	1291: review.UnsupportedForm,
	1302: review.UnsupportedForm,
	1350: review.UnsupportedForm,
	1351: review.UnsupportedForm,
	1391: review.UnsupportedForm,
	1416: review.UnsupportedForm,
	1426: review.UnsupportedForm,
	1435: review.UnsupportedForm,
	1450: review.UnsupportedForm,
	1451: review.UnsupportedForm,
	1478: review.UnsupportedForm,
	1479: review.UnsupportedForm,
	1480: review.UnsupportedForm,
	1481: review.UnsupportedForm,
	1488: review.UnsupportedForm,
	1492: review.UnsupportedForm,
	1493: review.UnsupportedForm,
	1495: review.UnsupportedForm,
	1502: review.UnsupportedForm,
	1503: review.UnsupportedForm,
	1505: review.UnsupportedForm,
	1506: review.UnsupportedForm,
	1507: review.UnsupportedForm,
	1508: review.UnsupportedForm,
	1509: review.UnsupportedForm,
	1510: review.UnsupportedForm,
	1511: review.UnsupportedForm,
	1512: review.UnsupportedForm,
	1515: review.UnsupportedForm,
	1516: review.UnsupportedForm,
	1517: review.UnsupportedForm,
	1519: review.UnsupportedForm,
	1525: review.UnsupportedForm,
	1542: review.UnsupportedForm,
	1543: review.UnsupportedForm,
	1551: review.UnsupportedForm,
	1659: review.UnsupportedForm,
	1701: review.UnsupportedForm,
	1732: review.UnsupportedForm,
	1735: review.UnsupportedForm,
	1828: review.UnsupportedForm,
	1829: review.UnsupportedForm,
	1830: review.UnsupportedForm,
	1832: review.UnsupportedForm,
	1833: review.UnsupportedForm,
	1845: review.UnsupportedForm,
	1846: review.UnsupportedForm,
	1901: review.UnsupportedForm,
	1903: review.UnsupportedForm,
	1905: review.UnsupportedForm,
	1907: review.UnsupportedForm,
	1911: review.UnsupportedForm,
	4010: review.UnsupportedForm,
	4011: review.UnsupportedForm,
	4012: review.UnsupportedForm,
	4013: review.UnsupportedForm,
	4014: review.UnsupportedForm,
	4017: review.UnsupportedForm,
	4022: review.UnsupportedForm,
	4029: review.UnsupportedForm,
	4079: review.UnsupportedForm,
	4085: review.UnsupportedForm,
	4099: review.UnsupportedForm,
	4108: review.UnsupportedForm,
	4123: review.UnsupportedForm,
	4124: review.UnsupportedForm,
	4125: review.UnsupportedForm,
	4126: review.UnsupportedForm,
	4128: review.UnsupportedForm,
	4135: review.UnsupportedForm,
	4141: review.UnsupportedForm,
	4153: review.UnsupportedForm,
	4154: review.UnsupportedForm,
	4156: review.UnsupportedForm,
	4174: review.UnsupportedForm,
	4184: review.UnsupportedForm,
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
				// A trigger's is "trigger:<table>.<name>".
				if strings.HasPrefix(key, "trigger:") {
					name, _, _ = strings.Cut(name, ".")
				}
				partly[strings.ToLower(name)] = true
			}
		}
	}
	if len(partly) == 0 {
		return partly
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
