package catalog

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	nodes "github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// The change readout is what TestDDLCorpusExec compares, beside each
// statement's verdict, with the rows the recording says the statement
// changed (mysql/internal/ddlcorpus's readout): what SHOW CREATE writes for
// each object, and the INFORMATION_SCHEMA rows of each object the catalog
// keeps. It names each row and column as the recording does. InnoDB's own
// tables (innodb_*) are left out: they hold the storage engine's state
// (ids, rebuilds, instant columns), which the catalog does not keep.

// changeColumns are the relations compared, with the columns compared. A
// column the catalog does not keep is left out, of both sides.
var changeColumns = map[string][]string{
	"show create database":  {"text"},
	"show create table":     {"text"},
	"show create view":      {"text"},
	"show create trigger":   {"text"},
	"show create function":  {"text"},
	"show create procedure": {"text"},
	"show create event":     {"text"},
	"schemata":              {"DEFAULT_CHARACTER_SET_NAME", "DEFAULT_COLLATION_NAME"},
	// A table's AUTO_INCREMENT is the next value its rows leave, which the
	// catalog, holding no rows, does not know.
	"tables": {"TABLE_TYPE", "ENGINE", "ROW_FORMAT", "TABLE_COLLATION", "TABLE_COMMENT", "CREATE_OPTIONS"},
	"columns": {"ORDINAL_POSITION", "COLUMN_DEFAULT", "IS_NULLABLE", "DATA_TYPE", "CHARACTER_MAXIMUM_LENGTH", "CHARACTER_OCTET_LENGTH",
		"NUMERIC_PRECISION", "NUMERIC_SCALE", "DATETIME_PRECISION", "CHARACTER_SET_NAME", "COLLATION_NAME", "COLUMN_TYPE", "COLUMN_KEY",
		"EXTRA", "PRIVILEGES", "COLUMN_COMMENT", "GENERATION_EXPRESSION", "SRS_ID"},
	"statistics":              {"NON_UNIQUE", "COLUMN_NAME", "COLLATION", "SUB_PART", "PACKED", "NULLABLE", "INDEX_TYPE", "COMMENT", "INDEX_COMMENT", "IS_VISIBLE", "EXPRESSION"},
	"table_constraints":       {"CONSTRAINT_SCHEMA", "ENFORCED"},
	"key_column_usage":        {"CONSTRAINT_SCHEMA", "COLUMN_NAME", "POSITION_IN_UNIQUE_CONSTRAINT", "REFERENCED_TABLE_SCHEMA", "REFERENCED_TABLE_NAME", "REFERENCED_COLUMN_NAME"},
	"referential_constraints": {"UNIQUE_CONSTRAINT_SCHEMA", "UNIQUE_CONSTRAINT_NAME", "MATCH_OPTION", "UPDATE_RULE", "DELETE_RULE", "REFERENCED_TABLE_NAME"},
	"check_constraints":       {"CHECK_CLAUSE"},
	"views":                   {"VIEW_DEFINITION", "CHECK_OPTION", "IS_UPDATABLE", "DEFINER", "SECURITY_TYPE"},
	"triggers": {"EVENT_MANIPULATION", "EVENT_OBJECT_SCHEMA", "EVENT_OBJECT_TABLE", "ACTION_ORDER", "ACTION_STATEMENT", "ACTION_TIMING",
		"DEFINER", "DATABASE_COLLATION"},
	"routines": {"SPECIFIC_NAME", "DTD_IDENTIFIER", "ROUTINE_DEFINITION", "IS_DETERMINISTIC", "SQL_DATA_ACCESS", "SECURITY_TYPE",
		"ROUTINE_COMMENT", "DEFINER"},
	"parameters": {"PARAMETER_MODE", "PARAMETER_NAME", "DTD_IDENTIFIER"},
	"events":     {"EVENT_DEFINITION", "EVENT_TYPE", "INTERVAL_VALUE", "INTERVAL_FIELD", "STATUS", "ON_COMPLETION", "EVENT_COMMENT", "DEFINER"},
	"partitions": {"PARTITION_ORDINAL_POSITION", "SUBPARTITION_ORDINAL_POSITION", "PARTITION_METHOD", "SUBPARTITION_METHOD",
		"PARTITION_EXPRESSION", "SUBPARTITION_EXPRESSION", "PARTITION_DESCRIPTION", "PARTITION_COMMENT", "TABLESPACE_NAME"},
}

// changeSince are the relations and columns of the readout a release
// reads first: an older target reads none, and neither side is compared in
// them.
var changeSince = map[string]enginecorpus.Version{
	"check_constraints":           enginecorpus.MustVersion("8.0.16"),
	"columns.SRS_ID":              enginecorpus.MustVersion("8.0.11"),
	"schemata.DEFAULT_ENCRYPTION": enginecorpus.MustVersion("8.0.16"),
	"statistics.EXPRESSION":       enginecorpus.MustVersion("8.0.13"),
	"statistics.IS_VISIBLE":       enginecorpus.MustVersion("8.0.11"),
	"table_constraints.ENFORCED":  enginecorpus.MustVersion("8.0.16"),
}

// comparedChanges is the corpus's Comparison: changeColumns, with each
// side's values written as the newest release writes them (rewrites.tsv),
// which is how the catalog writes them.
func comparedChanges(eq *enginecorpus.Equivalences) *enginecorpus.Comparison {
	return &enginecorpus.Comparison{
		Relations: changeColumns,
		Rewrite: func(t enginecorpus.Target, c *enginecorpus.Change) bool {
			if v, ok := changeSince[c.Relation]; ok && t.Release.Compare(v) < 0 {
				return false
			}
			// A table's check constraints are table constraints from 8.0.16.
			if c.Relation == "table_constraints" && strings.Contains(c.Name, ".CHECK.") && t.Release.Compare(changeSince["check_constraints"]) < 0 {
				return false
			}
			for col, v := range changeSince {
				rel, col, ok := strings.Cut(col, ".")
				if ok && rel == c.Relation && t.Release.Compare(v) < 0 {
					delete(c.New, col)
					delete(c.Old, col)
				}
			}
			c.Name = eq.Rewritten(t.Release, c.Relation, "", c.Name)
			for _, m := range []map[string]string{c.Old, c.New} {
				for col, v := range m {
					v = eq.Rewritten(t.Release, c.Relation, col, v)
					if c.Relation == "tables" && col == "CREATE_OPTIONS" {
						if t.Release.Compare(changeSince["check_constraints"]) < 0 {
							v = strings.Replace(v, `ENCRYPTION="N"`, "", 1)
						}
						v = sortedWords(v)
					}
					if c.Relation == "show create table" {
						v = tableAutoIncrement.ReplaceAllString(v, "")
					}
					if c.Relation == "show create database" && t.Release.Compare(changeSince["schemata.DEFAULT_ENCRYPTION"]) < 0 {
						v = strings.Replace(v, " /*!80016 DEFAULT ENCRYPTION='N' */", "", 1)
					}
					m[col] = v
				}
			}
			return true
		},
	}
}

// tableAutoIncrement is the AUTO_INCREMENT option SHOW CREATE TABLE writes:
// the next value the table's rows leave, which the catalog, holding no
// rows, does not know.
var tableAutoIncrement = regexp.MustCompile(` AUTO_INCREMENT=[0-9]+`)

// sortedWords is a list of words in order: the releases list a table's
// options in orders of their own.
func sortedWords(s string) string {
	words := strings.Fields(s)
	slices.Sort(words)
	return strings.Join(words, " ")
}

// changeReadout reads the catalog's rows, as the recording's readout reads
// the server's.
func (c *Catalog) changeReadout() *enginecorpus.Snapshot {
	// The recording reads on a session of its own (mysql/internal/ddlcorpus's
	// server.Read), which the case's temporary tables are not in: there SHOW
	// CREATE TABLE shows the table a temporary one hides, and a view over it
	// still reads it.
	for _, db := range c.databases {
		if len(db.temporary) > 0 {
			hidden := db.temporary
			db.temporary = map[string]*Table{}
			defer func() { db.temporary = hidden }()
		}
	}
	s := enginecorpus.NewSnapshot()
	add := func(rel, name string, cols map[string]string) {
		if err := s.Add(rel, name, &enginecorpus.Row{Name: name, Cols: cols}); err != nil {
			panic(err)
		}
	}
	for _, db := range c.Databases() {
		switch strings.ToLower(db.Name) {
		case "mysql", "information_schema", "performance_schema", "sys":
			continue
		}
		add("schemata", db.Name, map[string]string{
			"DEFAULT_CHARACTER_SET_NAME": db.Charset,
			"DEFAULT_COLLATION_NAME":     db.Collation,
		})
		add("show create database", db.Name, map[string]string{"text": showCreateDatabase(db)})
		for _, t := range db.Tables {
			c.readTable(add, db, t)
		}
		for _, v := range db.Views {
			c.readView(add, db, v)
		}
		for _, tr := range db.Triggers {
			name := db.Name + "." + tr.Name
			dbColl := tr.DatabaseCollation
			if dbColl == "" {
				dbColl = db.Collation
			}
			add("triggers", name, map[string]string{
				"EVENT_MANIPULATION":  strings.ToUpper(tr.Event),
				"EVENT_OBJECT_SCHEMA": db.Name,
				"EVENT_OBJECT_TABLE":  tr.Table,
				"ACTION_ORDER":        strconv.Itoa(tr.ActionOrder),
				"ACTION_STATEMENT":    tr.Body,
				"ACTION_TIMING":       strings.ToUpper(tr.Timing),
				"DEFINER":             plainDefiner(tr.Definer),
				"DATABASE_COLLATION":  dbColl,
			})
			add("show create trigger", name, map[string]string{"text": showCreateTrigger(tr)})
		}
		for _, r := range db.Functions {
			c.readRoutine(add, db, r)
		}
		for _, r := range db.Procedures {
			c.readRoutine(add, db, r)
		}
		for _, e := range db.Events {
			readEvent(add, db, e)
		}
	}
	return s
}

// showCreateDatabase is what SHOW CREATE DATABASE writes: the character
// set, its collation where it is not the character set's default or is
// utf8mb4_0900_ai_ci, and the default encryption.
//
// mysql: sql/sql_show.cc — store_create_info for a database (mysqld_show_create_db)
func showCreateDatabase(db *Database) string {
	cs := db.Charset
	coll := db.Collation
	text := "CREATE DATABASE " + quoteIdent(db.Name) + " /*!40100 DEFAULT CHARACTER SET " + cs
	if coll != "" && (!eqFoldStr(coll, defaultCollationForCharset[toLower(cs)]) || eqFoldStr(coll, "utf8mb4_0900_ai_ci")) {
		text += " COLLATE " + coll
	}
	return text + " */ /*!80016 DEFAULT ENCRYPTION='N' */"
}

type addRow func(rel, name string, cols map[string]string)

// readTable reads a table's rows: its TABLES row, its columns, indexes,
// constraints and partitions, and SHOW CREATE TABLE.
func (c *Catalog) readTable(add addRow, db *Database, t *Table) {
	name := db.Name + "." + t.Name
	engine := t.Engine
	if engine == "" {
		engine = "InnoDB"
	}
	isEngine := engine
	if eqFoldStr(engine, "MRG_MyISAM") {
		isEngine = "MRG_MYISAM" // the plugin's name, which SHOW CREATE TABLE writes otherwise
	}
	add("tables", name, map[string]string{
		"TABLE_TYPE":      "BASE TABLE",
		"ENGINE":          isEngine,
		"ROW_FORMAT":      tableRowFormat(t, engine),
		"TABLE_COLLATION": t.Collation,
		"TABLE_COMMENT":   t.Comment,
		"CREATE_OPTIONS":  tableCreateOptionsIS(t),
	})
	add("show create table", name, map[string]string{"text": c.ShowCreateTable(db.Name, t.Name)})

	keys := columnKeys(t)
	pos := 0
	for _, col := range t.Columns {
		if col.Hidden == ColumnHiddenSystem || col.GeneratedInvisiblePrimaryKey && !c.showGIPK {
			continue
		}
		pos++
		cols := columnTypeInfo(col.DataType, col.ColumnType, col.Charset, col.Collation)
		cols["ORDINAL_POSITION"] = strconv.Itoa(pos)
		cols["COLUMN_DEFAULT"] = columnDefaultIS(col)
		cols["IS_NULLABLE"] = yesNo(col.Nullable)
		cols["COLUMN_TYPE"] = col.ColumnType
		cols["COLUMN_KEY"] = keys[toLower(col.Name)]
		cols["EXTRA"] = columnExtra(col)
		cols["PRIVILEGES"] = "select,insert,update,references"
		cols["COLUMN_COMMENT"] = col.Comment
		cols["GENERATION_EXPRESSION"] = ""
		if col.Generated != nil {
			cols["GENERATION_EXPRESSION"] = escapeQuotes(col.Generated.Expr)
		}
		cols["SRS_ID"] = enginecorpus.Null
		if col.HasSRID {
			cols["SRS_ID"] = strconv.Itoa(col.SRID)
		}
		add("columns", name+"."+col.Name, cols)
	}

	for _, idx := range t.Indexes {
		if isGeneratedInvisiblePrimaryKeyIndex(idx) && !c.showGIPK {
			continue
		}
		indexType := strings.ToUpper(idx.IndexType)
		switch {
		case idx.Fulltext:
			indexType = "FULLTEXT"
		case idx.Spatial:
			indexType = "SPATIAL"
		case indexType == "" && (eqFoldStr(engine, "MEMORY") || eqFoldStr(engine, "HEAP")):
			indexType = "HASH"
		case indexType == "":
			indexType = "BTREE"
		}
		for i, ic := range idx.Columns {
			cols := map[string]string{
				"NON_UNIQUE":    "1",
				"COLUMN_NAME":   enginecorpus.Null,
				"COLLATION":     "A",
				"SUB_PART":      enginecorpus.Null,
				"PACKED":        enginecorpus.Null,
				"NULLABLE":      "",
				"INDEX_TYPE":    indexType,
				"COMMENT":       "",
				"INDEX_COMMENT": idx.Comment,
				"IS_VISIBLE":    yesNo(idx.Visible),
				"EXPRESSION":    enginecorpus.Null,
			}
			if idx.Unique || idx.Primary {
				cols["NON_UNIQUE"] = "0"
			}
			if ic.Descending {
				cols["COLLATION"] = "D"
			}
			if idx.Fulltext || indexType == "HASH" {
				cols["COLLATION"] = enginecorpus.Null
			}
			if ic.Expr != "" {
				cols["EXPRESSION"] = escapeQuotes(ic.Expr)
				cols["NULLABLE"] = "YES"
			} else {
				cols["COLUMN_NAME"] = ic.Name
				if col := t.GetColumn(ic.Name); col != nil {
					if col.Nullable {
						cols["NULLABLE"] = "YES"
					}
				}
			}
			if ic.Length > 0 {
				cols["SUB_PART"] = strconv.Itoa(ic.Length)
			} else if idx.Spatial {
				cols["SUB_PART"] = "32"
			}
			add("statistics", fmt.Sprintf("%s.%s.%d", name, idx.Name, i+1), cols)
		}
		if idx.Primary || idx.Unique {
			typ := "UNIQUE"
			if idx.Primary {
				typ = "PRIMARY KEY"
			}
			add("table_constraints", name+"."+typ+"."+idx.Name, map[string]string{"CONSTRAINT_SCHEMA": db.Name, "ENFORCED": "YES"})
			n := 0
			for _, ic := range idx.Columns {
				if ic.Expr != "" {
					continue
				}
				n++
				add("key_column_usage", fmt.Sprintf("%s.%s.%d", name, idx.Name, n), map[string]string{
					"CONSTRAINT_SCHEMA":             db.Name,
					"COLUMN_NAME":                   ic.Name,
					"POSITION_IN_UNIQUE_CONSTRAINT": enginecorpus.Null,
					"REFERENCED_TABLE_SCHEMA":       enginecorpus.Null,
					"REFERENCED_TABLE_NAME":         enginecorpus.Null,
					"REFERENCED_COLUMN_NAME":        enginecorpus.Null,
				})
			}
		}
	}

	for _, con := range t.Constraints {
		switch con.Type {
		case ConForeignKey:
			refDB := con.RefDatabase
			if refDB == "" {
				refDB = db.Name
			}
			add("table_constraints", name+".FOREIGN KEY."+con.Name, map[string]string{"CONSTRAINT_SCHEMA": db.Name, "ENFORCED": "YES"})
			for i, col := range con.Columns {
				ref := enginecorpus.Null
				if i < len(con.RefColumns) {
					ref = con.RefColumns[i]
				}
				add("key_column_usage", fmt.Sprintf("%s.%s.%d", name, con.Name, i+1), map[string]string{
					"CONSTRAINT_SCHEMA":             db.Name,
					"COLUMN_NAME":                   col,
					"POSITION_IN_UNIQUE_CONSTRAINT": strconv.Itoa(i + 1),
					"REFERENCED_TABLE_SCHEMA":       refDB,
					"REFERENCED_TABLE_NAME":         con.RefTable,
					"REFERENCED_COLUMN_NAME":        ref,
				})
			}
			add("referential_constraints", name+"."+con.Name, map[string]string{
				"UNIQUE_CONSTRAINT_SCHEMA": refDB,
				"UNIQUE_CONSTRAINT_NAME":   c.referencedKeyName(refDB, con),
				"MATCH_OPTION":             "NONE",
				"UPDATE_RULE":              fkRule(con.OnUpdate),
				"DELETE_RULE":              fkRule(con.OnDelete),
				"REFERENCED_TABLE_NAME":    con.RefTable,
			})
		case ConCheck:
			add("table_constraints", name+".CHECK."+con.Name, map[string]string{"CONSTRAINT_SCHEMA": db.Name, "ENFORCED": yesNo(!con.NotEnforced)})
			add("check_constraints", db.Name+"."+con.Name, map[string]string{"CHECK_CLAUSE": con.CheckExpr})
		}
	}

	if p := t.Partitioning; p != nil {
		readPartitions(add, name, p)
	}
}

// readView reads a view's rows: its TABLES and VIEWS rows, its columns, and
// SHOW CREATE VIEW, which names the view with its database. A view whose
// body no longer reads what its tables hold (a table or column it names is
// gone) has no columns, and its TABLE_COMMENT says why.
func (c *Catalog) readView(add addRow, db *Database, v *View) {
	name := db.Name + "." + v.Name
	null := enginecorpus.Null
	valid := c.viewValid(db, v)
	comment := "VIEW"
	if !valid {
		comment = "View '" + name + "' references invalid table(s) or column(s) or function(s) or definer/invoker of view lack rights to use them"
	}
	add("tables", name, map[string]string{
		"TABLE_TYPE": "VIEW", "ENGINE": null, "ROW_FORMAT": null, "TABLE_COLLATION": null,
		"TABLE_COMMENT": comment, "CREATE_OPTIONS": null,
	})
	checkOption := "NONE"
	if v.CheckOption != "" {
		checkOption = strings.ToUpper(v.CheckOption)
	}
	security := "DEFINER"
	if v.SqlSecurity != "" {
		security = strings.ToUpper(v.SqlSecurity)
	}
	add("views", name, map[string]string{
		"VIEW_DEFINITION": v.Definition,
		"CHECK_OPTION":    checkOption,
		"IS_UPDATABLE":    yesNo(v.IsUpdatable),
		"DEFINER":         plainDefiner(v.Definer),
		"SECURITY_TYPE":   security,
	})
	// The readout's session is in no database, so SHOW CREATE VIEW names
	// the view and every table with its database.
	add("show create view", name, map[string]string{"text": showCreateView(v, "")})
	if !valid {
		return
	}
	for i, col := range c.viewColumnsToProto(db, v) {
		dataType := col.Type
		if i := strings.IndexAny(dataType, "( "); i >= 0 {
			dataType = dataType[:i]
		}
		cols := columnTypeInfo(dataType, col.Type, col.CharacterSet, col.Collation)
		cols["ORDINAL_POSITION"] = strconv.Itoa(int(col.Position))
		cols["COLUMN_DEFAULT"] = null
		cols["EXTRA"] = ""
		// A view's column reads its table column's default.
		if base := c.viewBaseColumn(db, v, i, 0); base != nil {
			cols["COLUMN_DEFAULT"] = columnDefaultIS(base)
			if strings.HasPrefix(columnExtra(base), "DEFAULT_GENERATED") {
				cols["EXTRA"] = "DEFAULT_GENERATED"
			}
		}
		cols["IS_NULLABLE"] = yesNo(col.Nullable)
		cols["COLUMN_TYPE"] = col.Type
		cols["COLUMN_KEY"] = ""
		cols["PRIVILEGES"] = "select,insert,update,references"
		cols["COLUMN_COMMENT"] = ""
		cols["GENERATION_EXPRESSION"] = ""
		cols["SRS_ID"] = null
		add("columns", name+"."+col.Name, cols)
	}
}

// viewValid reports whether a view's body still reads what its tables
// hold, as MySQL judges it again after each change to them: a view that
// reads an invalid view is invalid too.
func (c *Catalog) viewValid(db *Database, v *View) bool { return c.viewValidIn(db, v, 0) }

func (c *Catalog) viewValidIn(db *Database, v *View, depth int) bool {
	if depth > 16 {
		return false
	}
	for ref := range referencedRelations(v.Definition, db.Name) {
		if refDB := c.GetDatabase(ref.db); refDB != nil {
			if under := refDB.Views[refDB.relationKey(ref.name)]; under != nil && !c.viewValidIn(refDB, under, depth+1) {
				return false
			}
		}
	}
	list, err := mysqlparser.Parse(v.Definition)
	if err != nil || list == nil || len(list.Items) != 1 {
		return false
	}
	sel, ok := list.Items[0].(*nodes.SelectStmt)
	if !ok {
		return false
	}
	saved := c.currentDB
	c.currentDB = db.Name
	_, err = c.analyzeViewBodyFor(sel, v.Definition, db, v.Name)
	c.currentDB = saved
	return err == nil
}

// viewBaseColumn is the table column the view's i-th column reads as it is,
// through the views it reads, or nil.
func (c *Catalog) viewBaseColumn(db *Database, v *View, i, depth int) *Column {
	q := leftmostAnalyzedQuery(v.AnalyzedQuery)
	if q == nil || depth > 16 {
		return nil
	}
	n := 0
	for _, te := range q.TargetList {
		if te == nil || te.ResJunk {
			continue
		}
		if n++; n <= i {
			continue
		}
		if _, ok := te.Expr.(*VarExprQ); !ok || te.ResOrigTable == "" || te.ResOrigCol == "" {
			return nil
		}
		origDB := db
		if te.ResOrigDB != "" {
			origDB = c.GetDatabase(te.ResOrigDB)
		}
		if origDB == nil {
			return nil
		}
		if t := origDB.GetTable(te.ResOrigTable); t != nil {
			return t.GetColumn(te.ResOrigCol)
		}
		if under := origDB.Views[origDB.relationKey(te.ResOrigTable)]; under != nil {
			for j, name := range c.viewColumnsToProto(origDB, under) {
				if eqFoldStr(name.Name, te.ResOrigCol) {
					return c.viewBaseColumn(origDB, under, j, depth+1)
				}
			}
		}
		return nil
	}
	return nil
}

// readRoutine reads a stored routine's ROUTINES and PARAMETERS rows and its
// SHOW CREATE.
func (c *Catalog) readRoutine(add addRow, db *Database, r *Routine) {
	typ := "FUNCTION"
	if r.IsProcedure {
		typ = "PROCEDURE"
	}
	ch := func(k, def string) string {
		if v, ok := r.Characteristics[k]; ok && v != "" {
			return strings.ToUpper(v)
		}
		return def
	}
	dtd := enginecorpus.Null
	if !r.IsProcedure {
		dtd = routineTypeIS(r.Returns)
	}
	deterministic := "NO"
	if ch("DETERMINISTIC", "NO") == "YES" {
		deterministic = "YES"
	}
	add("routines", db.Name+"."+typ+"."+r.Name, map[string]string{
		"SPECIFIC_NAME":      r.Name,
		"DTD_IDENTIFIER":     dtd,
		"ROUTINE_DEFINITION": r.Body,
		"IS_DETERMINISTIC":   deterministic,
		"SQL_DATA_ACCESS":    ch("DATA ACCESS", "CONTAINS SQL"),
		"SECURITY_TYPE":      ch("SQL SECURITY", "DEFINER"),
		"ROUTINE_COMMENT":    r.Characteristics["COMMENT"],
		"DEFINER":            plainDefiner(r.Definer),
	})
	text := c.ShowCreateProcedure(db.Name, r.Name)
	if !r.IsProcedure {
		text = c.ShowCreateFunction(db.Name, r.Name)
		add("parameters", db.Name+"."+typ+"."+r.Name+".0", map[string]string{
			"PARAMETER_MODE": enginecorpus.Null, "PARAMETER_NAME": enginecorpus.Null, "DTD_IDENTIFIER": dtd,
		})
	}
	add("show create "+strings.ToLower(typ), db.Name+"."+r.Name, map[string]string{"text": text})
	for i, p := range r.Params {
		mode := strings.ToUpper(p.Direction)
		if mode == "" {
			mode = "IN"
		}
		add("parameters", fmt.Sprintf("%s.%s.%s.%d", db.Name, typ, r.Name, i+1), map[string]string{
			"PARAMETER_MODE": mode, "PARAMETER_NAME": p.Name, "DTD_IDENTIFIER": routineTypeIS(p.TypeName),
		})
	}
}

// readEvent reads an event's EVENTS row and SHOW CREATE EVENT.
func readEvent(add addRow, db *Database, e *Event) {
	name := db.Name + "." + e.Name
	cols := map[string]string{
		"EVENT_DEFINITION": e.Body,
		"EVENT_TYPE":       "ONE TIME",
		"INTERVAL_VALUE":   enginecorpus.Null,
		"INTERVAL_FIELD":   enginecorpus.Null,
		"STATUS":           "ENABLED",
		"ON_COMPLETION":    "NOT PRESERVE",
		"EVENT_COMMENT":    e.Comment,
		"DEFINER":          plainDefiner(e.Definer),
	}
	if every, ok := strings.CutPrefix(strings.TrimSpace(e.Schedule), "EVERY "); ok {
		cols["EVENT_TYPE"] = "RECURRING"
		f := strings.Fields(every)
		if len(f) >= 2 {
			cols["INTERVAL_VALUE"] = f[0]
			cols["INTERVAL_FIELD"] = strings.ToUpper(f[1])
		}
	}
	switch strings.ToUpper(e.Enable) {
	case "DISABLE":
		cols["STATUS"] = "DISABLED"
	case "DISABLE ON SLAVE", "DISABLE ON REPLICA":
		cols["STATUS"] = "SLAVESIDE_DISABLED"
	}
	if strings.EqualFold(e.OnCompletion, "PRESERVE") {
		cols["ON_COMPLETION"] = "PRESERVE"
	}
	add("events", name, cols)
	add("show create event", name, map[string]string{"text": showCreateEvent(e)})
}

// readPartitions reads a partitioned table's PARTITIONS rows, one for each
// partition, or each subpartition where it has them.
func readPartitions(add addRow, table string, p *PartitionInfo) {
	method := p.Type
	if p.Linear {
		method = "LINEAR " + method
	}
	expr := p.Expr
	if len(p.Columns) > 0 {
		expr = quotedColumns(p.Columns)
	}
	subMethod, subExpr := enginecorpus.Null, enginecorpus.Null
	if p.SubType != "" {
		subMethod = p.SubType
		if p.SubLinear {
			subMethod = "LINEAR " + subMethod
		}
		subExpr = p.SubExpr
		if len(p.SubColumns) > 0 {
			subExpr = quotedColumns(p.SubColumns)
		}
	}
	if expr == "" || p.followsPrimaryKey {
		expr = enginecorpus.Null
	}
	parts := p.Partitions
	if len(parts) == 0 {
		for i := range max(p.NumParts, 1) {
			parts = append(parts, &PartitionDefInfo{Name: "p" + strconv.Itoa(i)})
		}
	}
	for i, pd := range parts {
		desc := enginecorpus.Null
		if pd.ValueExpr != "" {
			desc = partitionDescription(pd.ValueExpr)
		}
		row := func(subPos string, sp *SubPartitionDefInfo) map[string]string {
			comment, ts := pd.Comment, pd.Tablespace
			if sp != nil {
				comment, ts = sp.Comment, sp.Tablespace
			}
			if ts == "" || eqFoldStr(ts, "innodb_file_per_table") {
				ts = enginecorpus.Null
			}
			return map[string]string{
				"PARTITION_ORDINAL_POSITION":    strconv.Itoa(i + 1),
				"SUBPARTITION_ORDINAL_POSITION": subPos,
				"PARTITION_METHOD":              method,
				"SUBPARTITION_METHOD":           subMethod,
				"PARTITION_EXPRESSION":          expr,
				"SUBPARTITION_EXPRESSION":       subExpr,
				"PARTITION_DESCRIPTION":         desc,
				"PARTITION_COMMENT":             comment,
				"TABLESPACE_NAME":               ts,
			}
		}
		subs := pd.SubPartitions
		if p.SubType == "" {
			add("partitions", table+"."+pd.Name, row(enginecorpus.Null, nil))
			continue
		}
		if len(subs) == 0 {
			for j := range max(p.NumSubParts, 1) {
				subs = append(subs, &SubPartitionDefInfo{Name: pd.Name + "sp" + strconv.Itoa(j)})
			}
		}
		for j, sp := range subs {
			add("partitions", table+"."+pd.Name+"."+sp.Name, row(strconv.Itoa(j+1), sp))
		}
	}
}

// partitionDescription is a partition's PARTITION_DESCRIPTION: the values
// of VALUES LESS THAN or VALUES IN, less the parentheses.
func partitionDescription(v string) string {
	v = strings.TrimSpace(v)
	for _, prefix := range []string{"LESS THAN", "IN"} {
		if rest, ok := strings.CutPrefix(v, prefix); ok {
			v = strings.TrimSpace(rest)
			break
		}
	}
	if strings.HasPrefix(v, "(") && strings.HasSuffix(v, ")") {
		v = v[1 : len(v)-1]
	}
	return v
}

func quotedColumns(cols []string) string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = quoteIdent(c)
	}
	return strings.Join(out, ",")
}

// columnKeys is each column's COLUMN_KEY: PRI for a column of the primary
// key (or of the first unique key over NOT NULL columns, which stands in for
// it), else UNI for the column of a unique key of one column, else MUL for
// the first column of any other key.
//
// mysql: sql/table.cc — open_binary_frm (PRI_KEY_FLAG, UNIQUE_KEY_FLAG, MULTIPLE_KEY_FLAG)
func columnKeys(t *Table) map[string]string {
	var primary *Index
	for _, idx := range t.Indexes {
		if idx.Primary {
			primary = idx
		}
	}
	if primary == nil {
	candidates:
		for _, idx := range t.Indexes {
			if !idx.Unique {
				continue
			}
			for _, ic := range idx.Columns {
				col := t.GetColumn(ic.Name)
				if ic.Expr != "" || ic.Length > 0 || col == nil || col.Nullable {
					continue candidates
				}
			}
			primary = idx
			break
		}
	}
	rank := map[string]int{}
	set := func(col string, r int) {
		col = toLower(col)
		rank[col] = max(rank[col], r)
	}
	for _, idx := range t.Indexes {
		for i, ic := range idx.Columns {
			if ic.Expr != "" {
				continue
			}
			switch {
			case idx == primary:
				set(ic.Name, 3)
			case i == 0 && idx.Unique && len(idx.Columns) == 1:
				set(ic.Name, 2)
			case i == 0:
				set(ic.Name, 1)
			}
		}
	}
	out := map[string]string{}
	for col, r := range rank {
		out[col] = [...]string{"", "MUL", "UNI", "PRI"}[r]
	}
	return out
}

// columnDefaultIS is a column's COLUMN_DEFAULT: the default as a value, not
// a literal; an expression's text; NULL where it has none.
func columnDefaultIS(col *Column) string {
	if col.Default == nil || col.AutoIncrement || col.Generated != nil || strings.EqualFold(*col.Default, "NULL") {
		return enginecorpus.Null
	}
	v := *col.Default
	switch col.DefaultKind {
	case ColumnDefaultCurrentTimestamp:
		return formatCurrentTimestamp(v)
	case ColumnDefaultExpression:
		return escapeQuotes(v)
	}
	if ts, ok := currentTimestampSQL(v); ok {
		return ts
	}
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		v = strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	return v
}

// columnExtra is a column's EXTRA.
func columnExtra(col *Column) string {
	var parts []string
	if col.Default != nil && !col.AutoIncrement && (col.DefaultKind == ColumnDefaultExpression || col.DefaultKind == ColumnDefaultCurrentTimestamp || isCurrentTimestamp(*col.Default)) {
		parts = append(parts, "DEFAULT_GENERATED")
	}
	if col.OnUpdate != "" {
		parts = append(parts, "on update "+formatOnUpdate(col.OnUpdate, col.OnUpdateKind))
	}
	if col.Generated != nil {
		if col.Generated.Stored {
			parts = append(parts, "STORED GENERATED")
		} else {
			parts = append(parts, "VIRTUAL GENERATED")
		}
	}
	if col.AutoIncrement {
		parts = append(parts, "auto_increment")
	}
	if col.NotSecondary {
		parts = append(parts, "NOT SECONDARY")
	}
	if col.Invisible {
		parts = append(parts, "INVISIBLE")
	}
	return strings.Join(parts, " ")
}

func isCurrentTimestamp(v string) bool {
	_, ok := currentTimestampSQL(v)
	return ok
}

// columnTypeInfo is the columns of a COLUMNS row that follow from a column's
// type: its lengths, precision, scale, character set and collation.
func columnTypeInfo(dataType, columnType, charset, collation string) map[string]string {
	null := enginecorpus.Null
	dataType = strings.ToLower(dataType)
	out := map[string]string{
		"DATA_TYPE":                dataType,
		"CHARACTER_MAXIMUM_LENGTH": null,
		"CHARACTER_OCTET_LENGTH":   null,
		"NUMERIC_PRECISION":        null,
		"NUMERIC_SCALE":            null,
		"DATETIME_PRECISION":       null,
		"CHARACTER_SET_NAME":       null,
		"COLLATION_NAME":           null,
	}
	args := typeArgs(columnType)
	unsigned := strings.Contains(strings.ToLower(columnType), "unsigned")
	mb := charsetMaxBytes(charset)
	chars := func(n int) {
		out["CHARACTER_MAXIMUM_LENGTH"] = strconv.Itoa(n)
		out["CHARACTER_OCTET_LENGTH"] = strconv.Itoa(n * mb)
	}
	bytes := func(n int64) {
		out["CHARACTER_MAXIMUM_LENGTH"] = strconv.FormatInt(n, 10)
		out["CHARACTER_OCTET_LENGTH"] = strconv.FormatInt(n, 10)
	}
	switch dataType {
	case "char", "varchar":
		n := 1
		if len(args) > 0 {
			n, _ = strconv.Atoi(args[0])
		}
		chars(n)
	case "binary", "varbinary":
		n := int64(1)
		if len(args) > 0 {
			n, _ = strconv.ParseInt(args[0], 10, 64)
		}
		bytes(n)
	case "tinytext", "tinyblob":
		bytes(255)
	case "text", "blob":
		bytes(65535)
	case "mediumtext", "mediumblob":
		bytes(16777215)
	case "longtext", "longblob":
		bytes(4294967295)
	case "enum", "set":
		longest, total := 0, 0
		for _, a := range args {
			n := len([]rune(unquoteEnumValue(a)))
			longest = max(longest, n)
			total += n
		}
		if dataType == "set" {
			longest = total + max(len(args)-1, 0)
		}
		chars(longest)
	case "tinyint", "smallint", "mediumint", "int", "integer", "bigint":
		p := map[string]int{"tinyint": 3, "smallint": 5, "mediumint": 7, "int": 10, "integer": 10, "bigint": 19}[dataType]
		if unsigned && dataType == "mediumint" {
			p = 8
		}
		if unsigned && dataType == "bigint" {
			p = 20
		}
		out["NUMERIC_PRECISION"] = strconv.Itoa(p)
		out["NUMERIC_SCALE"] = "0"
	case "decimal", "numeric":
		p, s := "10", "0"
		if len(args) > 0 {
			p = args[0]
		}
		if len(args) > 1 {
			s = args[1]
		}
		out["NUMERIC_PRECISION"], out["NUMERIC_SCALE"] = p, s
	case "float":
		out["NUMERIC_PRECISION"] = "12"
		if len(args) > 1 {
			out["NUMERIC_PRECISION"], out["NUMERIC_SCALE"] = args[0], args[1]
		}
	case "double", "real":
		out["NUMERIC_PRECISION"] = "22"
		if len(args) > 1 {
			out["NUMERIC_PRECISION"], out["NUMERIC_SCALE"] = args[0], args[1]
		}
	case "bit":
		out["NUMERIC_PRECISION"] = "1"
		if len(args) > 0 {
			out["NUMERIC_PRECISION"] = args[0]
		}
	case "datetime", "timestamp", "time":
		out["DATETIME_PRECISION"] = "0"
		if len(args) > 0 {
			out["DATETIME_PRECISION"] = args[0]
		}
	}
	if isStringType(dataType) {
		out["CHARACTER_SET_NAME"] = charset
		out["COLLATION_NAME"] = collation
	}
	return out
}

// typeArgs are the arguments of a type such as decimal(10,2), as written.
func typeArgs(columnType string) []string {
	open := strings.IndexByte(columnType, '(')
	end := strings.LastIndexByte(columnType, ')')
	if open < 0 || end < open {
		return nil
	}
	var out []string
	in := false
	start := open + 1
	for i := open + 1; i < end; i++ {
		switch columnType[i] {
		case '\'':
			in = !in
		case ',':
			if !in {
				out = append(out, strings.TrimSpace(columnType[start:i]))
				start = i + 1
			}
		}
	}
	return append(out, strings.TrimSpace(columnType[start:end]))
}

func unquoteEnumValue(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

// routineTypeIS is a routine's parameter or result type as DTD_IDENTIFIER
// writes it: in lower case, with no display width.
func routineTypeIS(t string) string {
	t = strings.TrimSpace(t)
	lower := strings.ToLower(t)
	for _, clause := range []string{" charset ", " character set ", " collate "} {
		if i := strings.Index(lower, clause); i >= 0 {
			lower = lower[:i]
		}
	}
	for _, n := range []string{"tinyint", "smallint", "mediumint", "bigint", "int", "integer"} {
		if rest, ok := strings.CutPrefix(lower, n+"("); ok && n != "tinyint" {
			if _, after, ok := strings.Cut(rest, ")"); ok {
				lower = n + after
			}
			break
		}
	}
	if lower == "integer" || strings.HasPrefix(lower, "integer ") {
		lower = "int" + lower[len("integer"):]
	}
	return lower
}

// tableRowFormat is a table's ROW_FORMAT.
func tableRowFormat(t *Table, engine string) string {
	rf := strings.ToUpper(t.RowFormat)
	switch {
	case eqFoldStr(engine, "MEMORY") || eqFoldStr(engine, "HEAP"):
		return "Fixed"
	case eqFoldStr(engine, "ARCHIVE"):
		return "Compressed"
	case eqFoldStr(engine, "MyISAM"):
		if rf == "FIXED" || rf == "" && !hasVariableColumns(t) {
			return "Fixed"
		}
		return "Dynamic"
	}
	switch rf {
	case "COMPRESSED", "COMPACT", "REDUNDANT", "DYNAMIC":
		return rf[:1] + strings.ToLower(rf[1:])
	}
	if t.KeyBlockSize > 0 {
		return "Compressed"
	}
	return "Dynamic"
}

func hasVariableColumns(t *Table) bool {
	for _, col := range t.Columns {
		switch strings.ToLower(col.DataType) {
		case "varchar", "varbinary", "tinytext", "text", "mediumtext", "longtext", "tinyblob", "blob", "mediumblob", "longblob", "json",
			"geometry", "point", "linestring", "polygon", "multipoint", "multilinestring", "multipolygon", "geometrycollection":
			return true
		}
	}
	return false
}

// tableCreateOptionsIS is a table's CREATE_OPTIONS: the options it was
// given away from their defaults, which SHOW CREATE TABLE writes in its own
// form.
//
// mysql: sql/item_strfunc.cc — Item_func_get_dd_create_options::val_str
func tableCreateOptionsIS(t *Table) string {
	var opts []string
	add := func(name, v string) {
		if v != "" && v != "0" && !eqFoldStr(v, "DEFAULT") {
			opts = append(opts, name+"="+v)
		}
	}
	add("min_rows", t.MinRows)
	add("max_rows", t.MaxRows)
	add("avg_row_length", t.AvgRowLength)
	if t.RowFormat != "" && !eqFoldStr(t.RowFormat, "DEFAULT") {
		opts = append(opts, "row_format="+strings.ToUpper(t.RowFormat))
	}
	if t.KeyBlockSize > 0 {
		opts = append(opts, "KEY_BLOCK_SIZE="+strconv.Itoa(t.KeyBlockSize))
	}
	if t.Compression != "" {
		opts = append(opts, `COMPRESSION="`+unquoteTableOption(t.Compression)+`"`)
	}
	// 8.0.16 and later leave out an ENCRYPTION='N' the table was given.
	if e := unquoteTableOption(t.Encryption); e != "" && !eqFoldStr(e, "N") {
		opts = append(opts, "ENCRYPTION='"+e+"'")
	}
	if t.StatsPersistent != "" && !eqFoldStr(t.StatsPersistent, "DEFAULT") {
		opts = append(opts, "stats_persistent="+t.StatsPersistent)
	}
	if t.StatsAutoRecalc != "" && !eqFoldStr(t.StatsAutoRecalc, "DEFAULT") {
		opts = append(opts, "stats_auto_recalc="+t.StatsAutoRecalc)
	}
	add("stats_sample_pages", t.StatsSamplePages)
	add("pack_keys", t.PackKeys)
	add("checksum", t.Checksum)
	add("delay_key_write", t.DelayKeyWrite)
	if t.Partitioning != nil {
		opts = append(opts, "partitioned")
	}
	if t.SecondaryEngine != "" {
		opts = append(opts, `SECONDARY_ENGINE="`+unquoteTableOption(t.SecondaryEngine)+`" SECONDARY_LOAD="0"`)
	}
	return strings.Join(opts, " ")
}

// referencedKeyName is the name of the key of the referenced table a
// foreign key's columns are: its primary key or a unique key, NULL where
// only a key that is not unique leads with them.
func (c *Catalog) referencedKeyName(refDB string, con *Constraint) string {
	db := c.GetDatabase(refDB)
	if db == nil {
		return enginecorpus.Null
	}
	t := db.GetTable(con.RefTable)
	if t == nil {
		return enginecorpus.Null
	}
	for _, primary := range []bool{true, false} {
		for _, idx := range t.Indexes {
			if idx.Primary != primary || !idx.Primary && !idx.Unique || len(idx.Columns) != len(con.RefColumns) {
				continue
			}
			match := true
			for i, col := range con.RefColumns {
				if !eqFoldStr(idx.Columns[i].Name, col) {
					match = false
				}
			}
			if match {
				return idx.Name
			}
		}
	}
	return enginecorpus.Null
}

func fkRule(action string) string {
	if action == "" {
		return "NO ACTION"
	}
	return strings.ToUpper(action)
}

// plainDefiner is a definer as INFORMATION_SCHEMA writes it, user@host with
// no quotes.
func plainDefiner(d string) string {
	if d == "" {
		d = "`root`@`%`"
	}
	return strings.NewReplacer("`", "", "'", "").Replace(formatDefiner(d))
}

// escapeQuotes writes an expression as INFORMATION_SCHEMA writes it, a
// quote escaped with a backslash.
func escapeQuotes(s string) string { return strings.ReplaceAll(s, "'", `\'`) }

func yesNo(b bool) string {
	if b {
		return "YES"
	}
	return "NO"
}
