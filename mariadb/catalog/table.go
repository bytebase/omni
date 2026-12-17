package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

type Table struct {
	Name             string
	Database         *Database
	Columns          []*Column
	colByName        map[string]int // lowered name -> index
	Indexes          []*Index
	Constraints      []*Constraint
	Engine           string
	Charset          string
	Collation        string
	Comment          string
	AutoIncrement    int64
	Temporary        bool
	RowFormat        string
	KeyBlockSize     int
	StatsPersistent  string
	StatsAutoRecalc  string
	StatsSamplePages string
	MinRows          string
	MaxRows          string
	AvgRowLength     string
	Tablespace       string
	PackKeys         string
	Checksum         string
	DelayKeyWrite    string
	// PageChecksum and Transactional are "0", "1", or "" when unset (DEFAULT).
	PageChecksum  string
	Transactional string
	// EngineOptions are the engine-defined options, `name`=value, in the order
	// MariaDB prints them: a later setting of a name moves it to the end.
	EngineOptions []EngineOption
	Partitioning  *PartitionInfo

	// TablespaceDiscarded is ALTER TABLE ... DISCARD TABLESPACE's effect: the
	// table's tablespace file is gone, so IMPORT TABLESPACE answers 1030
	// ("Tablespace is missing") instead of 1813. Measured on mariadb:11.8.8.
	TablespaceDiscarded bool

	// System versioning (MariaDB temporal). SystemVersioned is set by
	// WITH SYSTEM VERSIONING or by any versioned/period column.
	SystemVersioned bool
	PeriodStartCol  string
	PeriodEndCol    string

	// Application-time period: PERIOD FOR <name> (start, end). A table may have
	// at most one; AppPeriodName is empty when absent.
	AppPeriodName     string
	AppPeriodStartCol string
	AppPeriodEndCol   string

	// droppedByCleanup tracks indexes auto-removed by DROP COLUMN cleanup
	// during multi-command ALTER TABLE. This allows a subsequent explicit
	// DROP INDEX in the same ALTER to succeed (matching MySQL 8.0 behavior).
	droppedByCleanup map[string]bool

	// replacedColumns holds, during an ALTER TABLE, the columns it drops and
	// adds under the same name: MariaDB leaves the keys of the old one on the
	// new.
	replacedColumns map[string]bool
}

// PartitionInfo holds partition metadata for a table.
type PartitionInfo struct {
	Type        string      // RANGE, LIST, HASH, KEY
	Linear      bool        // LINEAR HASH or LINEAR KEY
	Expr        string      // partition expression (for RANGE/LIST/HASH)
	exprSrc     *exprSource // the AST Expr was written from, nil where none was kept
	Columns     []string    // partition columns (for RANGE COLUMNS/LIST COLUMNS/KEY)
	Algorithm   int         // ALGORITHM={1|2} for KEY partitioning
	NumParts    int         // PARTITIONS num
	Partitions  []*PartitionDefInfo
	SubType     string      // subpartition type (HASH or KEY, "" if none)
	SubLinear   bool        // LINEAR for subpartition
	SubExpr     string      // subpartition expression
	subExprSrc  *exprSource // the AST SubExpr was written from
	SubColumns  []string    // subpartition columns
	SubAlgo     int         // subpartition ALGORITHM
	NumSubParts int         // actual subpartition count per partition
	// MySQL tracks subpartition defaulting separately from NumSubParts.
	// These mirror partition_info::use_default_subpartitions and
	// partition_info::use_default_num_subpartitions.
	UseDefaultSubpartitions    bool
	UseDefaultNumSubpartitions bool
	// keyColumns are the columns the partitioning and subpartitioning functions name,
	// which every unique key must include (partition_key_coverage.go). Empty when the
	// catalog cannot tell them, which skips the check.
	keyColumns []string
	// followsPrimaryKey is true for a KEY (), which partitions by the primary key.
	followsPrimaryKey bool

	// SYSTEM_TIME partitioning (Type == "SYSTEM_TIME").
	IntervalValue string // INTERVAL <value>
	IntervalUnit  string // interval unit (MONTH, WEEK, ...)
	Limit         int    // LIMIT n (0 if none)
	Starts        string // STARTS <expr> ("" if none)
	Auto          bool   // AUTO
}

// PartitionDefInfo holds a single partition definition.
type PartitionDefInfo struct {
	Name          string
	ValueExpr     string // "LESS THAN (...)" or "IN (...)" or ""
	SystemTime    string // "HISTORY" | "CURRENT" for SYSTEM_TIME partitions
	Engine        string // ENGINE option for this partition
	Comment       string // COMMENT option for this partition
	SubPartitions []*SubPartitionDefInfo
	// bound is the VALUES bound as the statement wrote it, which a partition
	// added later is ordered against (checkAddedRangeBounds). Nil when not known.
	bound nodes.Node
}

// SubPartitionDefInfo holds a single subpartition definition.
type SubPartitionDefInfo struct {
	Name    string
	Engine  string
	Comment string
}

type Column struct {
	Position       int
	Name           string
	DataType       string // normalized (int, varchar, etc.)
	ColumnType     string // full type string (varchar(100), int unsigned)
	Nullable       bool
	Default        *string
	DefaultKind    ColumnDefaultKind
	DefaultDropped bool // true when ALTER COLUMN DROP DEFAULT was used
	AutoIncrement  bool
	Charset        string
	Collation      string
	Comment        string
	OnUpdate       string
	OnUpdateKind   ColumnDefaultKind
	Generated      *GeneratedColumnInfo
	Invisible      bool
	Hidden         ColumnHiddenKind
	SRID           int // Spatial Reference ID (0 = not set)
	// SystemVersioning is "WITH" / "WITHOUT" for a column-level
	// WITH/WITHOUT SYSTEM VERSIONING attribute, else "".
	SystemVersioning string
	// IsJSON records that the column was declared JSON. MariaDB has no JSON
	// type and keeps the column as longtext with a json_valid check, which is
	// what DataType and ColumnType hold; this says what it was written as, for
	// a caller that needs to tell such a column from a plain longtext.
	IsJSON bool
	// EngineOptions are the column's engine-defined options as SHOW CREATE
	// TABLE writes them, `x`=1, in the order it writes them. InnoDB knows
	// none, so a column carries any only when sql_mode had
	// IGNORE_BAD_TABLE_OPTIONS as the statement ran.
	EngineOptions []string
}

type ColumnDefaultKind int

const (
	ColumnDefaultNone ColumnDefaultKind = iota
	ColumnDefaultConstant
	ColumnDefaultCurrentTimestamp
	ColumnDefaultExpression
)

type ColumnHiddenKind int

const (
	ColumnHiddenNone ColumnHiddenKind = iota
	ColumnHiddenSystem
)

type GeneratedColumnInfo struct {
	Expr string
	// source is the AST Expr was written from (exprSource), nil where none was
	// kept.
	source *exprSource

	Stored bool
	// Nondeterministic names the non-deterministic function the expression
	// calls, spelled as MariaDB spells it in its 1901 message, or "" where it
	// calls none. It is recorded when the column is defined, while the
	// expression is still an AST, because a key added later materializes a
	// VIRTUAL column's value and the server then refuses the expression:
	// measured on mariadb:11.8.8, `CREATE INDEX idx ON t(a)` over
	// `a DOUBLE AS (RAND()) VIRTUAL` answers 1901 just as declaring the key
	// with the table does.
	Nondeterministic string
	// Refs holds the columns the expression reads, recorded at the same time
	// and for the same reason: MariaDB carries nondeterminism through them, so
	// a materialized column that takes its value from a non-deterministic
	// generated column is refused too. See nondeterministicDependency.
	Refs []string
	// RowBound is "ROW START" / "ROW END" for a system-versioning period
	// column (GENERATED ALWAYS AS ROW START/END), else "".
	RowBound string
}

type View struct {
	Name            string
	Database        *Database
	Definition      string
	Algorithm       string
	Definer         string
	SqlSecurity     string
	CheckOption     string
	Columns         []string // All column names (explicit or derived from SELECT)
	ColumnMetadata  []ViewColumn
	ExplicitColumns bool              // true if the user specified a column list in CREATE VIEW
	SelectAST       *nodes.SelectStmt // parsed view body AST retained from CREATE/ALTER VIEW
	AnalyzedQuery   *Query            // analyzed view body (populated on CREATE VIEW); nil if analysis failed
	IsUpdatable     bool
}

type ViewColumn struct {
	Name      string
	Nullable  bool
	Type      *ResolvedType
	Charset   string
	Collation string
}

// Routine represents a stored function or procedure in the catalog.
type Routine struct {
	Name            string
	Database        *Database
	IsProcedure     bool
	IsAggregate     bool // CREATE AGGREGATE FUNCTION, which reads its group's rows with FETCH GROUP NEXT ROW
	Definer         string
	Params          []*RoutineParam
	Returns         string // return type string for functions (empty for procedures)
	Body            string
	Characteristics map[string]string // name -> value (DETERMINISTIC, COMMENT, etc.)
	// Definition is the CREATE statement of a routine held as text
	// (text_objects.go), which then has no Params, Returns or Body.
	Definition string

	// Session context the routine was created under, from the synced metadata
	// (ApplySessionContext). It is not part of the routine's identity: a diff
	// ignores it, and a recreate restores it around the CREATE.
	SQLMode             string
	CharacterSetClient  string
	CollationConnection string
	// HasSessionContext records that the fields above were applied, so an
	// empty sql_mode is told apart from an unknown one.
	HasSessionContext bool
}

// RoutineParam represents a parameter of a stored routine.
type RoutineParam struct {
	Direction string // IN, OUT, INOUT, or empty where none is written
	Name      string
	TypeName  string // full type string
	Default   string // the DEFAULT expression as written, empty for none
}

// Trigger represents a trigger in the catalog.
type Trigger struct {
	Name     string
	Database *Database
	Table    string // table name the trigger is on
	Timing   string // BEFORE, AFTER
	Event    string // INSERT, UPDATE, DELETE
	Definer  string
	Body     string
	// SourceText is the CREATE TRIGGER statement from its TRIGGER keyword to
	// its end, as the statement was written, which is what SHOW CREATE TRIGGER
	// echoes. It is empty for a trigger that did not come from a statement
	// this catalog executed, such as a synced one.
	SourceText          string
	CharacterSetClient  string
	CollationConnection string
	DatabaseCollation   string
	// SQLMode and HasSessionContext are as on Routine; createTrigger fills the
	// character set and collation from the session, ApplySessionContext all four.
	SQLMode           string
	HasSessionContext bool
	Order             *TriggerOrderInfo
	// created orders a table's triggers of one timing and event that name no
	// FOLLOWS or PRECEDES: they run in the order they were created.
	created int
	// tableSpan is where the table's name stands in SourceText, start and end,
	// which a rename of the table rewrites; zero where it is not known.
	tableSpan [2]int
}

// TriggerOrderInfo represents FOLLOWS/PRECEDES ordering.
type TriggerOrderInfo struct {
	Follows     bool
	TriggerName string
}

// Event represents a scheduled event in the catalog.
type Event struct {
	Name         string
	Database     *Database
	Definer      string
	Schedule     string // raw schedule text (e.g. "EVERY 1 HOUR", "AT '2024-01-01 00:00:00'")
	OnCompletion string // PRESERVE, NOT PRESERVE, or "" (default NOT PRESERVE)
	Enable       string // ENABLE, DISABLE, DISABLE ON SLAVE, or "" (default ENABLE)
	Comment      string
	Body         string

	// Session context, as on Routine, plus the time_zone the event runs in.
	SQLMode             string
	CharacterSetClient  string
	CollationConnection string
	TimeZone            string
	HasSessionContext   bool
	// Definition is the CREATE statement of an event held as text
	// (text_objects.go), which then has no schedule, status or body.
	Definition string
}

// rename gives the table a name, which the foreign key names the server made
// from the old one follow.
func (t *Table) rename(name string) {
	for _, con := range t.Constraints {
		if number, ok := strings.CutPrefix(con.Name, t.Name+"_ibfk_"); ok && con.Type == ConForeignKey {
			con.Name = name + "_ibfk_" + number
		}
	}
	t.Name = name
}

// cloneTable returns a deep copy of the table's mutable state.
// The returned Table shares the same Name, Database pointer, and scalar fields,
// but has independent slices and maps so that mutations do not affect the original.
func cloneTable(src *Table) Table {
	dst := *src // shallow copy of all scalar fields
	dst.EngineOptions = append([]EngineOption(nil), src.EngineOptions...)

	// Deep copy columns.
	dst.Columns = make([]*Column, len(src.Columns))
	for i, sc := range src.Columns {
		col := *sc
		if sc.Default != nil {
			def := *sc.Default
			col.Default = &def
		}
		if sc.Generated != nil {
			gen := *sc.Generated
			// Refs is a slice, so the struct copy would leave the clone
			// writing through to it: a rejected ALTER restores this snapshot,
			// and a rename it had already applied would survive in the
			// restored table and leave the dependency pointing at a name no
			// column has.
			gen.Refs = append([]string(nil), sc.Generated.Refs...)
			col.Generated = &gen
		}
		dst.Columns[i] = &col
	}

	// Deep copy colByName.
	dst.colByName = make(map[string]int, len(src.colByName))
	for k, v := range src.colByName {
		dst.colByName[k] = v
	}

	// Deep copy indexes.
	dst.Indexes = make([]*Index, len(src.Indexes))
	for i, si := range src.Indexes {
		idx := *si
		idx.Table = src // keep pointing to the original table pointer
		idx.EngineOptions = append([]string(nil), si.EngineOptions...)
		cols := make([]*IndexColumn, len(si.Columns))
		for j, sc := range si.Columns {
			ic := *sc
			cols[j] = &ic
		}
		idx.Columns = cols
		dst.Indexes[i] = &idx
	}

	// Deep copy constraints.
	dst.Constraints = make([]*Constraint, len(src.Constraints))
	for i, sc := range src.Constraints {
		con := *sc
		con.Table = src
		con.Columns = append([]string{}, sc.Columns...)
		con.RefColumns = append([]string{}, sc.RefColumns...)
		dst.Constraints[i] = &con
	}

	dst.Partitioning = clonePartitionInfo(src.Partitioning)

	return dst
}

// clonePartitionInfo deep-copies a table's partitioning, nil for none.
func clonePartitionInfo(src *PartitionInfo) *PartitionInfo {
	if src == nil {
		return nil
	}
	pi := *src
	pi.Columns = append([]string{}, src.Columns...)
	pi.SubColumns = append([]string{}, src.SubColumns...)
	pi.keyColumns = append([]string(nil), src.keyColumns...)
	pi.Partitions = make([]*PartitionDefInfo, len(src.Partitions))
	for i, sp := range src.Partitions {
		pd := *sp
		pd.SubPartitions = make([]*SubPartitionDefInfo, len(sp.SubPartitions))
		for j, ss := range sp.SubPartitions {
			sd := *ss
			pd.SubPartitions[j] = &sd
		}
		pi.Partitions[i] = &pd
	}
	return &pi
}

func (t *Table) GetColumn(name string) *Column {
	idx, ok := t.colByName[toLower(name)]
	if !ok {
		return nil
	}
	return t.Columns[idx]
}

func (t *Table) VisibleColumns() []*Column {
	result := make([]*Column, 0, len(t.Columns))
	for _, col := range t.Columns {
		if col.Hidden == ColumnHiddenNone {
			result = append(result, col)
		}
	}
	return result
}

func (t *Table) HiddenColumns() []*Column {
	result := make([]*Column, 0)
	for _, col := range t.Columns {
		if col.Hidden != ColumnHiddenNone {
			result = append(result, col)
		}
	}
	return result
}

// EngineOption is an engine-defined table option. Quoted records a string value.
type EngineOption struct {
	Name   string
	Value  string
	Quoted bool
}

// engineTableOptions are the engine-defined table options each engine the pinned
// server carries defines (ha_innodb.cc's innodb_table_option_list; MyISAM, Aria
// and MEMORY define none). Any other name is 1911 on these engines; an engine
// not listed here keeps its own list, which the catalog does not know, so its
// options are taken as written.
var engineTableOptions = map[string]map[string]bool{
	"innodb": {
		"page_compressed": true, "page_compression_level": true,
		"encrypted": true, "encryption_key_id": true,
	},
	"myisam": {}, "aria": {}, "memory": {},
}

// storageEngines are the engines a table may keep on mariadb:11.8.8, from its
// SHOW ENGINES: Aria, CSV, InnoDB, MEMORY, MRG_MyISAM, MyISAM and SEQUENCE,
// with MEMORY's other name HEAP and MRG_MyISAM's MERGE. PERFORMANCE_SCHEMA is
// listed there too, and the schema's own tables are the only ones it keeps, so
// it is no name 1286 covers. `'DEFAULT'`, quoted, is the server's configured
// default engine: MariaDB answers 1064 for the bare word, and omni's parser
// refuses it before the catalog sees it.
//
// A name the server does not ship is 1286, answered while the statement is
// prepared: before the table is looked up (1146), before a CREATE TABLE name
// collides (1050) and before a column-less definition (1113). Measured on
// mariadb:11.8.8, where BLACKHOLE, ARCHIVE, CONNECT, Spider and FEDERATED are
// plugins the image does not carry.
var storageEngines = map[string]bool{
	"aria":               true,
	"csv":                true,
	"innodb":             true,
	"innobase":           true,
	"maria":              true,
	"memory":             true,
	"heap":               true,
	"mrg_myisam":         true,
	"merge":              true,
	"myisam":             true,
	"sequence":           true,
	"performance_schema": true,
	"default":            true,
}

func shipsEngine(name string) bool {
	return storageEngines[toLower(strings.TrimSpace(name))]
}

// substitutesEngines reports whether sql_mode lacks NO_ENGINE_SUBSTITUTION, so
// a table takes the default engine, or keeps its own, for one the server does
// not ship.
func (c *Catalog) substitutesEngines() bool {
	mode := strings.ToUpper(c.session.SQLMode)
	return mode != "DEFAULT" && !strings.Contains(mode, "NO_ENGINE_SUBSTITUTION") && !strings.Contains(mode, "TRADITIONAL")
}

// validateStorageEngines refuses the first ENGINE option that names an engine
// the pinned server does not ship: 1286, before anything else the statement
// says is looked up. opts are the statement's options in the order written.
func validateStorageEngines(opts []*nodes.TableOption) error {
	for _, opt := range opts {
		if opt == nil || opt.EngineDefined {
			continue
		}
		switch toLower(opt.Name) {
		case "engine", "storage engine":
			if !shipsEngine(opt.Value) {
				return errUnknownStorageEngine(opt.Value)
			}
		}
	}
	return nil
}

// validateAlteredStorageEngines is validateStorageEngines for the ENGINE option
// an ALTER TABLE carries as one of its commands, a partition definition's
// included: `ADD PARTITION (PARTITION p ENGINE=zzz)` is the same 1286, before
// the table is looked up.
func validateAlteredStorageEngines(cmds []*nodes.AlterTableCmd) error {
	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		if cmd.Type == nodes.ATTableOption && cmd.Option != nil {
			if err := validateStorageEngines([]*nodes.TableOption{cmd.Option}); err != nil {
				return err
			}
		}
		if err := validatePartitionStorageEngines(cmd.PartitionDefs); err != nil {
			return err
		}
	}
	return nil
}

// validatePartitionStorageEngines refuses an ENGINE option a partition or a
// subpartition definition names, for the CREATE TABLE clause and an ALTER's
// ADD PARTITION alike.
func validatePartitionStorageEngines(defs []*nodes.PartitionDef) error {
	for _, def := range defs {
		if def == nil {
			continue
		}
		if err := validateStorageEngines(def.Options); err != nil {
			return err
		}
		for _, sub := range def.SubPartitions {
			if sub == nil {
				continue
			}
			if err := validateStorageEngines(sub.Options); err != nil {
				return err
			}
		}
	}
	return nil
}

// setEngineOption applies one engine-defined option: DEFAULT removes it, any
// other value replaces it and moves it to the end, as MariaDB 11.8.8 prints it.
func (c *Catalog) setEngineOption(t *Table, name, value string, quoted bool) error {
	engine := toLower(t.Engine)
	if engine == "" {
		engine = "innodb"
	}
	if known, ok := engineTableOptions[engine]; ok && !known[toLower(name)] && !c.ignoresBadTableOptions() {
		return errUnknownOption(name)
	}
	var kept []EngineOption
	for _, o := range t.EngineOptions {
		if !eqFoldStr(o.Name, name) {
			kept = append(kept, o)
		}
	}
	t.EngineOptions = kept
	if !quoted && eqFoldStr(value, "DEFAULT") {
		return nil
	}
	t.EngineOptions = append(t.EngineOptions, EngineOption{Name: name, Value: value, Quoted: quoted})
	return nil
}

// choiceValue is a choice option's stored value: "" for DEFAULT.
func choiceValue(v string) string {
	if eqFoldStr(v, "DEFAULT") {
		return ""
	}
	return v
}
