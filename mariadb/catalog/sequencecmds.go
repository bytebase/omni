package catalog

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

// Sequence is a MariaDB sequence. It shares the table namespace of its
// database: a table, view, or sequence of the same name answers 1050.
type Sequence struct {
	Name     string
	Database *Database
	// DataType is the AS type as SHOW CREATE SEQUENCE writes it ("bigint",
	// "int unsigned"). Sequences without AS are bigint.
	DataType  string
	Start     string
	MinValue  string
	MaxValue  string
	Increment string
	// Cache is the cache size; 0 is NOCACHE.
	Cache   string
	Cycle   bool
	Engine  string
	Comment string
	// Temporary marks a CREATE TEMPORARY SEQUENCE, which lasts for the
	// session and is no part of the schema.
	Temporary bool
	// TablespaceDiscarded records ALTER TABLE <seq> DISCARD TABLESPACE on an
	// InnoDB sequence, after which SHOW CREATE SEQUENCE fails with 1030.
	TablespaceDiscarded bool
}

// sequenceTypes are the integer types a sequence may be declared AS, with
// their signed ranges.
var sequenceTypes = map[string][2]string{
	"tinyint":   {"-128", "127"},
	"smallint":  {"-32768", "32767"},
	"mediumint": {"-8388608", "8388607"},
	"int":       {"-2147483648", "2147483647"},
	"bigint":    {"-9223372036854775808", "9223372036854775807"},
}

const defaultSequenceCache = "1000"

func (c *Catalog) createSequence(stmt *nodes.CreateSequenceStmt) error {
	resolve := c.resolveDatabase
	if stmt.Temporary {
		resolve = c.temporaryDatabase
	}
	db, err := resolve(stmt.Name.Schema)
	if err != nil {
		return err
	}
	key := toLower(stmt.Name.Name)
	// OR REPLACE over a view is 1965, after the sequence's own options are
	// judged: measured on mariadb:11.8.8, `CREATE OR REPLACE SEQUENCE v` over a
	// view answers 1965 and `CREATE OR REPLACE SEQUENCE v START WITH 5 MINVALUE
	// 10` 4085.
	var viewErr error
	if db.Tables[key] != nil || db.Views[key] != nil || db.Sequences[key] != nil {
		switch {
		case stmt.IfNotExists:
			return nil
		case stmt.OrReplace && db.Views[key] != nil:
			viewErr = errIsAView(db.Name, stmt.Name.Name)
		case stmt.OrReplace:
		default:
			return errDupTable(stmt.Name.Name)
		}
	}
	seq := &Sequence{Name: stmt.Name.Name, Database: db, DataType: "bigint", Cache: defaultSequenceCache, Engine: "InnoDB", Temporary: stmt.Temporary}
	if stmt.DataType != nil {
		seq.DataType = sequenceDataType(stmt.DataType)
		if seq.DataType == "" {
			return errSequenceOutOfRange(db.Name, stmt.Name.Name)
		}
	}
	opts := sequenceOptions{
		start: stmt.Start, increment: stmt.Increment, min: stmt.MinValue, max: stmt.MaxValue,
		noMin: stmt.NoMinValue, noMax: stmt.NoMaxValue, cache: stmt.Cache, noCache: stmt.NoCache, cycle: stmt.Cycle,
	}
	if err := seq.apply(opts, true); err != nil {
		return err
	}
	for _, opt := range stmt.Options {
		switch toLower(opt.Name) {
		case "engine":
			seq.Engine = canonicalEngineName(opt.Value)
		case "comment":
			seq.Comment = opt.Value
		}
	}
	if viewErr != nil {
		return viewErr
	}
	c.dropReplacedTable(db, db.Tables[key])
	db.Sequences[key] = seq
	return nil
}

// openSequence returns what holds the sequence a statement means by a name: a
// temporary sequence of it before the database's, past a temporary table.
func (c *Catalog) openSequence(dbName, name string) (*Database, error) {
	if tmp, err := c.temporaryDatabase(dbName); err == nil && tmp.Sequences[toLower(name)] != nil {
		return tmp, nil
	}
	return c.resolveDatabase(dbName)
}

func (c *Catalog) alterSequence(stmt *nodes.AlterSequenceStmt) error {
	db, err := c.openSequence(stmt.Name.Schema, stmt.Name.Name)
	if err != nil {
		return err
	}
	key := toLower(stmt.Name.Name)
	seq := db.Sequences[key]
	if seq == nil {
		// A table or view of the name is 4089 whether or not IF EXISTS is
		// written: IF EXISTS forgives only a missing name (mariadb:11.8.8).
		if db.Tables[key] != nil || db.Views[key] != nil {
			return errNotSequence(4089, db.Name, stmt.Name.Name)
		}
		if stmt.IfExists {
			return nil
		}
		return errUnknownSequence(stmt.Name.Name)
	}
	next := *seq
	if stmt.DataType != nil {
		next.DataType = sequenceDataType(stmt.DataType)
		if next.DataType == "" {
			return errSequenceOutOfRange(db.Name, seq.Name)
		}
		// MariaDB executes ALTER SEQUENCE ... AS <type> by altering the
		// underlying sequence table's value columns (minimum_value,
		// maximum_value, start_value) to the new integer type first, so any
		// existing bound outside the new type's range fails with 1264
		// (measured on mariadb:11.8.8). The increment column always stays
		// signed BIGINT regardless of the sequence value type.
		typeMin, typeMax := sequenceTypeRange(next.DataType)
		for _, pair := range []struct{ col, val string }{
			{"minimum_value", seq.MinValue},
			{"maximum_value", seq.MaxValue},
			{"start_value", seq.Start},
		} {
			if v, ok := new(big.Int).SetString(pair.val, 10); ok && c.isStrictSQLMode() && (v.Cmp(typeMin) < 0 || v.Cmp(typeMax) > 0) {
				return errOutOfRangeColumn(pair.col)
			}
		}
	}
	opts := sequenceOptions{
		start: stmt.Start, increment: stmt.Increment, min: stmt.MinValue, max: stmt.MaxValue,
		noMin: stmt.NoMinValue, noMax: stmt.NoMaxValue, cache: stmt.Cache, noCache: stmt.NoCache, cycle: stmt.Cycle,
	}
	if err := next.apply(opts, false); err != nil {
		return err
	}
	// RESTART WITH sets the next value, which has to lie within the limits,
	// though SHOW CREATE SEQUENCE does not show it.
	if stmt.RestartWith != nil {
		restart, ok := sequenceNumber(stmt.RestartWith)
		v, _ := new(big.Int).SetString(restart, 10)
		minV, _ := new(big.Int).SetString(next.MinValue, 10)
		maxV, _ := new(big.Int).SetString(next.MaxValue, 10)
		if !ok || v == nil || v.Cmp(minV) < 0 || v.Cmp(maxV) > 0 {
			return errSequenceOutOfRange(db.Name, seq.Name)
		}
	}
	*seq = next
	return nil
}

func (c *Catalog) dropSequence(stmt *nodes.DropSequenceStmt) error {
	for _, ref := range stmt.Sequences {
		open := func() (*Database, error) { return c.openSequence(ref.Schema, ref.Name) }
		if stmt.Temporary {
			open = func() (*Database, error) { return c.temporaryDatabase(ref.Schema) }
		}
		db, err := open()
		if err != nil {
			if stmt.IfExists {
				continue
			}
			return err
		}
		key := toLower(ref.Name)
		if db.Sequences[key] == nil {
			if stmt.IfExists {
				continue
			}
			if db.Views[key] != nil {
				return errIsAView(db.Name, ref.Name)
			}
			if db.Tables[key] != nil && !stmt.Temporary {
				return errNotSequence(4090, db.Name, ref.Name)
			}
			return errUnknownSequence(db.Name + "." + ref.Name)
		}
		delete(db.Sequences, key)
	}
	return nil
}

// sequenceOptions is what a CREATE or ALTER SEQUENCE sets.
type sequenceOptions struct {
	start, increment, min, max, cache nodes.ExprNode
	noMin, noMax, noCache             bool
	cycle                             *bool
}

// apply sets the options on seq and checks the result, as
// sequence_definition::check_and_adjust does (sql/sql_sequence.cc): an option
// CREATE leaves unset takes the value the type and the increment's sign give
// it, while ALTER keeps the sequence's own.
func (seq *Sequence) apply(o sequenceOptions, create bool) error {
	outOfRange := errSequenceOutOfRange(seq.Database.Name, seq.Name)
	value := func(e nodes.ExprNode, into *string) bool {
		if e == nil {
			return true
		}
		n, ok := sequenceNumber(e)
		if !ok {
			return false
		}
		*into = n
		return true
	}
	if create {
		seq.Increment = "1"
	}
	if !value(o.increment, &seq.Increment) {
		return outOfRange
	}
	inc, _ := new(big.Int).SetString(seq.Increment, 10)
	if inc == nil {
		return outOfRange
	}
	if inc.Sign() == 0 {
		// INCREMENT BY 0 takes auto_increment_increment, 1 by default.
		seq.Increment, inc = "1", big.NewInt(1)
	}
	// MariaDB's sequence increment is a signed 64-bit integer and rejects
	// LONGLONG_MIN (-9223372036854775808) and values >= LONGLONG_MAX with
	// 4085 (measured on mariadb:11.8.8).
	if inc.Cmp(big.NewInt(math.MinInt64+1)) < 0 || inc.Cmp(big.NewInt(math.MaxInt64-1)) > 0 {
		return outOfRange
	}
	typeMin, typeMax := sequenceTypeRange(seq.DataType)
	setMin, setMax := o.min != nil && !o.noMin, o.max != nil && !o.noMax
	if create || o.noMin {
		if inc.Sign() < 0 {
			seq.MinValue = new(big.Int).Add(typeMin, big.NewInt(1)).String()
		} else {
			seq.MinValue = "1"
		}
	}
	if create || o.noMax {
		if inc.Sign() > 0 {
			seq.MaxValue = new(big.Int).Sub(typeMax, big.NewInt(1)).String()
		} else {
			seq.MaxValue = "-1"
		}
	}
	if setMin && !value(o.min, &seq.MinValue) {
		return outOfRange
	}
	if setMax && !value(o.max, &seq.MaxValue) {
		return outOfRange
	}
	// A limit beyond the type's is held to the type's own, less one. Measured
	// on mariadb:11.8.8: AS TINYINT MAXVALUE 200 stores maxvalue 126, and
	// MINVALUE -200 minvalue -127.
	lowest, highest := new(big.Int).Add(typeMin, big.NewInt(1)), new(big.Int).Sub(typeMax, big.NewInt(1))
	if v, ok := new(big.Int).SetString(seq.MinValue, 10); ok && v.Cmp(lowest) < 0 {
		seq.MinValue = lowest.String()
	}
	if v, ok := new(big.Int).SetString(seq.MaxValue, 10); ok && v.Cmp(highest) > 0 {
		seq.MaxValue = highest.String()
	}
	if create {
		if inc.Sign() < 0 {
			seq.Start = seq.MaxValue
		} else {
			seq.Start = seq.MinValue
		}
	}
	if !value(o.start, &seq.Start) {
		return outOfRange
	}
	switch {
	case o.noCache:
		seq.Cache = "0"
	case !value(o.cache, &seq.Cache):
		return outOfRange
	}
	if o.cycle != nil {
		seq.Cycle = *o.cycle
	}
	start, _ := new(big.Int).SetString(seq.Start, 10)
	minV, _ := new(big.Int).SetString(seq.MinValue, 10)
	maxV, _ := new(big.Int).SetString(seq.MaxValue, 10)
	cache, _ := new(big.Int).SetString(seq.Cache, 10)
	if start == nil || minV == nil || maxV == nil || cache == nil ||
		maxV.Cmp(start) < 0 || maxV.Cmp(minV) <= 0 || start.Cmp(minV) < 0 || cache.Sign() < 0 {
		return outOfRange
	}
	return nil
}

// sequenceDataType renders an AS type as SHOW CREATE SEQUENCE writes it, or
// "" for a type a sequence cannot take.
func sequenceDataType(dt *nodes.DataType) string {
	name := toLower(dt.Name)
	switch name {
	case "integer":
		name = "int"
	case "middleint":
		name = "mediumint"
	}
	if _, ok := sequenceTypes[name]; !ok {
		return ""
	}
	if dt.Unsigned {
		return name + " unsigned"
	}
	return name
}

// sequenceTypeRange is the value range of a sequence's type.
func sequenceTypeRange(dataType string) (*big.Int, *big.Int) {
	name, unsigned := strings.CutSuffix(dataType, " unsigned")
	r, ok := sequenceTypes[name]
	if !ok {
		r = sequenceTypes["bigint"]
	}
	lo, _ := new(big.Int).SetString(r[0], 10)
	hi, _ := new(big.Int).SetString(r[1], 10)
	if unsigned {
		hi.Sub(hi, lo)
		lo.SetInt64(0)
	}
	return lo, hi
}

// sequenceNumber reads an integer option value, a literal optionally negated,
// in the canonical decimal form the server stores: START WITH 001 is 1.
func sequenceNumber(e nodes.ExprNode) (string, bool) {
	var text string
	switch n := e.(type) {
	case *nodes.IntLit:
		text = n.Text
		if text == "" {
			text = strconv.FormatInt(n.Value, 10)
		}
	case *nodes.FloatLit:
		// A DECIMAL_NUM, a fraction or an integer past uint64, reads as
		// ULONGLONG_MAX, and as LONGLONG_MIN after a minus (see
		// parser.sequenceValue), which the limits then clamp. Measured on
		// mariadb:11.8.8: MAXVALUE 1.5 stores 9223372036854775806.
		text = strconv.FormatUint(math.MaxUint64, 10)
	case *nodes.UnaryExpr:
		if n.Op != nodes.UnaryMinus {
			return "", false
		}
		if _, ok := n.Operand.(*nodes.FloatLit); ok {
			text = strconv.FormatInt(math.MinInt64, 10)
			break
		}
		v, ok := sequenceNumber(n.Operand)
		if !ok {
			return "", false
		}
		text = "-" + v
	default:
		text = strings.TrimSpace(nodeToSQL(e))
	}
	v, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return "", false
	}
	return v.String(), true
}

// ShowCreateSequence renders a sequence as MariaDB 11.8.8's SHOW CREATE
// SEQUENCE does. It returns "" when there is no such sequence.
func (c *Catalog) ShowCreateSequence(database, name string) string {
	db, err := c.openSequence(database, name)
	if err != nil {
		return ""
	}
	seq := db.Sequences[toLower(name)]
	if seq == nil {
		return ""
	}
	return showCreateSequence(seq)
}

func showCreateSequence(seq *Sequence) string {
	var b strings.Builder
	b.WriteString("CREATE SEQUENCE ")
	b.WriteString(quoteIdent(seq.Name))
	b.WriteString(" ")
	if seq.DataType != "" && seq.DataType != "bigint" {
		b.WriteString("as " + seq.DataType + " ")
	}
	fmt.Fprintf(&b, "start with %s minvalue %s maxvalue %s increment by %s ", seq.Start, seq.MinValue, seq.MaxValue, seq.Increment)
	if seq.Cache == "0" {
		b.WriteString("nocache ")
	} else {
		b.WriteString("cache " + seq.Cache + " ")
	}
	if seq.Cycle {
		b.WriteString("cycle ")
	} else {
		b.WriteString("nocycle ")
	}
	b.WriteString("ENGINE=" + seq.Engine)
	if seq.Comment != "" {
		b.WriteString(" COMMENT=" + quoteStringLiteral(seq.Comment))
	}
	return b.String()
}

// canonicalEngineName spells a storage engine as SHOW CREATE writes it.
func canonicalEngineName(name string) string {
	switch toLower(name) {
	case "innodb", "innobase":
		return "InnoDB"
	case "myisam":
		return "MyISAM"
	case "aria", "maria":
		return "Aria"
	case "memory", "heap":
		return "MEMORY"
	}
	return name
}

func quoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// quoteStringLiteral quotes s as SHOW CREATE writes a comment.
func quoteStringLiteral(s string) string {
	return "'" + escapeComment(s) + "'"
}

// qualifySequenceCalls returns expr with each sequence it reads named by its
// database, the table's where the call names none, in the form MariaDB stores a
// default in: NEXT VALUE FOR s and PREVIOUS VALUE FOR s become nextval and
// lastval, and setval takes its optional arguments. Measured on
// mariadb:11.8.8: DEFAULT (NEXT VALUE FOR s1) is stored nextval(`db`.`s1`),
// and setval(s1, 5) setval(`db`.`s1`,5,1,0).
func qualifySequenceCalls(expr nodes.ExprNode, tbl *Table) nodes.ExprNode {
	db := ""
	if tbl != nil && tbl.Database != nil {
		db = tbl.Database.Name
	}
	return qualifySequenceCallsInDB(expr, db)
}

func qualifySequenceCallsInDB(expr nodes.ExprNode, db string) nodes.ExprNode {
	ref := func(schema, name string) nodes.ExprNode {
		if schema == "" {
			schema = db
		}
		return &nodes.ColumnRef{Table: schema, Column: name}
	}
	var rewrite func(nodes.ExprNode) nodes.ExprNode
	rewrite = func(expr nodes.ExprNode) nodes.ExprNode {
		switch e := expr.(type) {
		case *nodes.ParenExpr:
			return &nodes.ParenExpr{Loc: e.Loc, Expr: rewrite(e.Expr)}
		case *nodes.BinaryExpr:
			out := *e
			out.Left, out.Right = rewrite(e.Left), rewrite(e.Right)
			return &out
		case *nodes.UnaryExpr:
			out := *e
			out.Operand = rewrite(e.Operand)
			return &out
		case *nodes.NextValueForExpr:
			return &nodes.FuncCallExpr{Loc: e.Loc, Name: "NEXTVAL", RawName: "nextval", Args: []nodes.ExprNode{ref(e.Sequence.Schema, e.Sequence.Name)}}
		case *nodes.PreviousValueForExpr:
			return &nodes.FuncCallExpr{Loc: e.Loc, Name: "LASTVAL", RawName: "lastval", Args: []nodes.ExprNode{ref(e.Sequence.Schema, e.Sequence.Name)}}
		case *nodes.FuncCallExpr:
			out := *e
			out.Args = make([]nodes.ExprNode, len(e.Args))
			for i, a := range e.Args {
				out.Args[i] = rewrite(a)
			}
			switch name := strings.ToUpper(e.Name); {
			case e.Schema != "" || len(e.Args) == 0:
			case name == "NEXTVAL" || name == "LASTVAL" || name == "SETVAL":
				if seq, ok := e.Args[0].(*nodes.ColumnRef); ok && seq.Schema == "" {
					out.Args[0] = ref(seq.Table, seq.Column)
					for name == "SETVAL" && len(out.Args) < 4 {
						out.Args = append(out.Args, &nodes.IntLit{Value: []int64{1, 0}[len(out.Args)-2]})
					}
				}
			}
			return &out
		}
		return expr
	}
	return rewrite(expr)
}

// dropReplacedSequence drops the sequence CREATE OR REPLACE TABLE replaces: the
// two share a name space, and the table takes the name. Measured on
// mariadb:11.8.8.
func dropReplacedSequence(db *Database, key string, stmt *nodes.CreateTableStmt) {
	if stmt.OrReplace {
		delete(db.Sequences, key)
	}
}

// isSequenceColumn reports whether name is one of the eight fixed columns of a
// MariaDB sequence's underlying table.
func isSequenceColumn(name string) bool {
	lower := toLower(name)
	for _, c := range sequenceColumnNames {
		if c == lower {
			return true
		}
	}
	return false
}

// keepsSequenceColumn reports whether a definition gives one of a sequence's
// columns the type it has.
func keepsSequenceColumn(def *nodes.ColumnDef) bool {
	if def == nil || def.TypeName == nil || !columnDefNotNull(def) {
		return false
	}
	want := "bigint(21)"
	switch toLower(def.Name) {
	case "cache_size":
		want = "bigint(21) unsigned"
	case "cycle_option":
		want = "tinyint(1) unsigned"
	}
	return strings.EqualFold(formatColumnType(def.TypeName), want)
}

// alterSequenceTable handles ALTER TABLE targeting a sequence. In MariaDB a
// sequence is backed by an 8-column table with no keys, constraints,
// partitioning, or system versioning: table-level options, RENAME, FORCE,
// ENABLE/DISABLE KEYS, CONVERT TO CHARSET, and DISCARD TABLESPACE are allowed,
// while commands referencing missing columns/keys/partitions/versioning answer
// their usual errors and commands that alter the 8-column keyless structure
// answer 4086 (measured on mariadb:11.8.8).
func (c *Catalog) alterSequenceTable(db *Database, seq *Sequence, key string, stmt *nodes.AlterTableStmt) error {
	synth := &Table{
		Name:                seq.Name,
		Database:            db,
		Engine:              seq.Engine,
		Charset:             db.Charset,
		Collation:           db.Collation,
		Comment:             seq.Comment,
		Temporary:           seq.Temporary,
		TablespaceDiscarded: seq.TablespaceDiscarded,
	}
	if synth.TablespaceDiscarded {
		if err := refuseCopyAlterOnDiscarded(synth, stmt.Commands); err != nil {
			return err
		}
	}
	if repartition := alterRepartition(stmt.Commands); repartition != nil {
		if repartition.Type == nodes.PartitionSystemTime {
			return errNotSystemVersioned(seq.Name)
		}
		return &Error{Code: 1478, SQLState: "HY000", Message: "Table storage engine 'partition' does not support the create option 'SEQUENCE'"}
	}
	for _, cmd := range stmt.Commands {
		if addsColumnVersioning(cmd) {
			return errNotSystemVersioned(seq.Name)
		}
	}
	if !alterAddsSystemVersioning(stmt.Commands) {
		for _, cmd := range stmt.Commands {
			if addsRowBoundColumn(cmd) {
				return errNotSystemVersioned(seq.Name)
			}
		}
	}
	if _, err := c.planAlterCharset(synth, stmt.Commands); err != nil {
		return err
	}

	next := *seq
	curDB, curKey := db, key
	for _, cmd := range stmt.Commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATAddColumn:
			if cmd.After != "" && !isSequenceColumn(cmd.After) {
				return errNoSuchColumn(cmd.After, next.Name)
			}
			if cmd.IfNotExists && cmd.Column != nil && isSequenceColumn(cmd.Column.Name) {
				continue
			}
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, sequenceColumnCount)
		case nodes.ATDropColumn:
			if !isSequenceColumn(cmd.Name) {
				if cmd.IfExists {
					continue
				}
				return errCantDropKey("COLUMN", cmd.Name)
			}
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, sequenceColumnCount)
		case nodes.ATModifyColumn:
			colName := cmd.Name
			if colName == "" && cmd.Column != nil {
				colName = cmd.Column.Name
			}
			if !isSequenceColumn(colName) {
				if cmd.IfExists {
					continue
				}
				return errNoSuchColumn(colName, next.Name)
			}
			if keepsSequenceColumn(cmd.Column) {
				continue
			}
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, colName)
		case nodes.ATChangeColumn, nodes.ATAlterColumnDefault, nodes.ATRenameColumn:
			if !isSequenceColumn(cmd.Name) {
				if cmd.IfExists {
					continue
				}
				return errNoSuchColumn(cmd.Name, next.Name)
			}
			changed := cmd.Name
			switch {
			case cmd.Type == nodes.ATRenameColumn:
				changed = cmd.NewName
			case cmd.Column != nil:
				changed = cmd.Column.Name
			}
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, changed)
		case nodes.ATAddConstraint:
			if cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrForeignKey {
				for _, col := range cmd.Constraint.Columns {
					if !isSequenceColumn(col) {
						return errKeyColumnDoesNotExist(col)
					}
				}
			}
			why := sequenceKeys
			if cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrCheck {
				why = "Sequence tables cannot have any constraints"
			}
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, why)
		case nodes.ATAddIndex:
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, sequenceKeys)
		case nodes.ATDropIndex:
			if cmd.IfExists {
				continue
			}
			return errCantDropKey("INDEX", cmd.Name)
		case nodes.ATDropConstraint:
			if cmd.IfExists {
				continue
			}
			return errNoConstraintToDrop(cmd)
		case nodes.ATAlterIndexVisible, nodes.ATAlterIndexInvisible, nodes.ATRenameIndex:
			// A sequence has no key, so IF EXISTS skips it with a note.
			if cmd.IfExists {
				continue
			}
			return errKeyDoesNotExist(cmd.Name, next.Name)
		case nodes.ATAlterCheckEnforced:
			return c.alterCheckEnforced(synth, cmd)
		case nodes.ATAddPartition, nodes.ATDropPartition, nodes.ATTruncatePartition,
			nodes.ATCoalescePartition, nodes.ATReorganizePartition, nodes.ATExchangePartition,
			nodes.ATConvertPartitionToTable, nodes.ATConvertTableToPartition,
			nodes.ATRemovePartitioning, nodes.ATRebuildPartition, nodes.ATOptimizePartition,
			nodes.ATAnalyzePartition, nodes.ATCheckPartition, nodes.ATRepairPartition,
			nodes.ATDiscardPartitionTablespace, nodes.ATImportPartitionTablespace:
			return errPartitionMgmtOnNonpartitioned()
		case nodes.ATAddSystemVersioning:
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, sequenceColumnCount)
		case nodes.ATDropSystemVersioning:
			return errNotSystemVersioned(next.Name)
		case nodes.ATDropPeriod:
			if !cmd.IfExists && isSystemTimePeriodName(cmd.PeriodName) {
				return errNotSystemVersioned(next.Name)
			}
			if cmd.IfExists {
				continue
			}
			return errCantDropPeriod(cmd.PeriodName)
		case nodes.ATAddPeriod:
			if !isSystemTimePeriodName(cmd.PeriodName) {
				return &Error{Code: 1063, SQLState: "42000", Message: fmt.Sprintf("Incorrect column specifier for column '%s'", cmd.PeriodStartCol)}
			}
		case nodes.ATOrderBy:
			return errSequenceInvalidTableStructure(curDB.Name, next.Name, "ORDER BY")
		case nodes.ATImportTablespace:
			if err := refuseTablespaceEngine(synth); err != nil {
				return err
			}
			if next.TablespaceDiscarded {
				return errTablespaceMissing()
			}
			return errTablespaceExists(curDB.Name, next.Name)
		case nodes.ATDiscardTablespace:
			if err := refuseTablespaceEngine(synth); err != nil {
				return err
			}
			next.TablespaceDiscarded = true
			synth.TablespaceDiscarded = true
		case nodes.ATTableOption:
			if cmd.Option == nil {
				continue
			}
			if cmd.Option.EngineDefined {
				if !c.ignoresBadTableOptions() {
					return errUnknownOption(cmd.Option.Name)
				}
				continue
			}
			switch toLower(cmd.Option.Name) {
			case "engine":
				next.Engine = canonicalEngineName(cmd.Option.Value)
				synth.Engine = next.Engine
			case "comment":
				next.Comment = cmd.Option.Value
			}
		case nodes.ATRenameTable:
			newTable := cmd.NewTable
			if newTable == nil {
				newTable = &nodes.TableRef{Name: cmd.NewName}
			}
			resolve := c.resolveDatabase
			if seq.Temporary {
				resolve = c.temporaryDatabase
			}
			newDB, err := resolve(newTable.Schema)
			if err != nil {
				return err
			}
			newName := newTable.Name
			newKey := toLower(newName)
			if (newDB != curDB || newKey != curKey) &&
				(newDB.Tables[newKey] != nil || newDB.Views[newKey] != nil || (newDB.Sequences[newKey] != nil && newDB.Sequences[newKey] != seq)) {
				return errDupTable(newName)
			}
			curDB = newDB
			curKey = newKey
			next.Name = newName
			next.Database = newDB
		}
	}

	if curDB != db || curKey != key {
		delete(db.Sequences, key)
		curDB.Sequences[curKey] = seq
	}
	*seq = next
	return nil
}

// errTableIsNoSequence is SEQUENCE=1 on a table: 4086 but for one with a
// sequence's columns, which must hold its one row (1815).
func errTableIsNoSequence(tbl *Table) error {
	if len(tbl.Columns) != len(sequenceColumnNames) {
		return errSequenceInvalidTableStructure(tbl.Database.Name, tbl.Name, sequenceColumnCount)
	}
	for i, col := range tbl.Columns {
		if !strings.EqualFold(col.Name, sequenceColumnNames[i]) {
			return errSequenceInvalidTableStructure(tbl.Database.Name, tbl.Name, col.Name)
		}
	}
	return &Error{Code: 1815, SQLState: "HY000", Message: "Internal error: Fewer than one row in the table"}
}
