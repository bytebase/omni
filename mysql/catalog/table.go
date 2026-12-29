package catalog

import (
	"strings"
	"time"

	nodes "github.com/bytebase/omni/mysql/ast"
)

type Table struct {
	Name                string
	Database            *Database
	Columns             []*Column
	colByName           map[string]int // lowered name -> index
	Indexes             []*Index
	Constraints         []*Constraint
	Engine              string
	SecondaryEngine     string
	Charset             string
	Collation           string
	Comment             string
	AutoIncrement       int64
	Temporary           bool
	RowFormat           string
	KeyBlockSize        int
	Compression         string
	Encryption          string
	StatsPersistent     string
	StatsAutoRecalc     string
	StatsSamplePages    string
	MinRows             string
	MaxRows             string
	AvgRowLength        string
	Tablespace          string
	TablespaceDiscarded bool
	AutoExtendSize      uint64
	PackKeys            string
	Checksum            string
	DelayKeyWrite       string
	Partitioning        *PartitionInfo
	SkipDump            bool

	// StorageMedia is the table's STORAGE option, DISK or MEMORY, or "" when
	// the statement names none.
	StorageMedia string
	// Connection is the table's CONNECTION string.
	Connection string
	// SecondaryEngineAttribute is the table's SECONDARY_ENGINE_ATTRIBUTE
	// string.
	SecondaryEngineAttribute string
	// InsertMethod and MergeTables are a MERGE table's INSERT_METHOD (NO,
	// FIRST or LAST, "" for none) and the tables of its UNION, which only a
	// table of the MERGE engine keeps. A slice is replaced whole, never
	// changed in place.
	InsertMethod string
	MergeTables  []MergeTable

	// droppedByCleanup tracks indexes auto-removed by DROP COLUMN cleanup
	// during multi-command ALTER TABLE. This allows a subsequent explicit
	// DROP INDEX in the same ALTER to succeed (matching MySQL 8.0 behavior).
	droppedByCleanup map[string]bool

	// replacedColumns holds, during an ALTER TABLE, the columns it drops and
	// adds under the same name: MySQL leaves the keys of the old one on the new.
	replacedColumns map[string]bool

	// foreignKeysBefore holds, during an ALTER TABLE, the names of the foreign
	// keys it found. One it drops still holds its name against one it adds
	// (1826), and its number against a generated name.
	foreignKeysBefore []string

	// ignoredGeneratedIndexes marks pre-existing implicitly generated FK
	// backing indexes (HA_GENERATED_KEY) during an ALTER TABLE or CREATE INDEX
	// that adds an index so name collision checks and automatic index naming
	// ignore them while keeping them in tbl.Indexes for column rewrites, drops,
	// and foreign-key validation.
	ignoredGeneratedIndexes map[*Index]bool
}

// A MergeTable is a table of a MERGE table's UNION, with the database it is
// in.
type MergeTable struct {
	Database string
	Name     string
}

// PartitionInfo holds partition metadata for a table.
type PartitionInfo struct {
	Type        string   // RANGE, LIST, HASH, KEY
	Linear      bool     // LINEAR HASH or LINEAR KEY
	Expr        string   // partition expression (for RANGE/LIST/HASH)
	Columns     []string // partition columns (for RANGE COLUMNS/LIST COLUMNS/KEY)
	Algorithm   int      // ALGORITHM={1|2} for KEY partitioning
	NumParts    int      // PARTITIONS num
	Partitions  []*PartitionDefInfo
	SubType     string   // subpartition type (HASH or KEY, "" if none)
	SubLinear   bool     // LINEAR for subpartition
	SubExpr     string   // subpartition expression
	SubColumns  []string // subpartition columns
	SubAlgo     int      // subpartition ALGORITHM
	NumSubParts int      // actual subpartition count per partition
	// MySQL tracks subpartition defaulting separately from NumSubParts.
	// These mirror partition_info::use_default_subpartitions and
	// partition_info::use_default_num_subpartitions.
	UseDefaultSubpartitions    bool
	UseDefaultNumSubpartitions bool
	// followsPrimaryKey is true of a KEY (), which reads the primary key
	// whatever its columns become.
	followsPrimaryKey bool
	// keyColumns are the columns the partitioning and subpartitioning functions name,
	// which every unique key must include (partition_key_coverage.go). Empty when the
	// catalog cannot tell them, which skips the check.
	keyColumns []string
	// exprNode and subExprNode are the partitioning and subpartitioning
	// expressions of the statement that made the partitioning, which SHOW
	// CREATE TABLE writes with each column named as the table spells it
	// (shownPartitioning); Expr and SubExpr keep the statement's names, as
	// information_schema.PARTITIONS does. Nil where the partitioning was not
	// built from a statement.
	exprNode, subExprNode nodes.ExprNode
}

// PartitionDefInfo holds a single partition definition.
type PartitionDefInfo struct {
	Name          string
	ValueExpr     string // "LESS THAN (...)" or "IN (...)" or ""
	Engine        string // ENGINE option for this partition
	Tablespace    string // TABLESPACE option for this partition
	Comment       string // COMMENT option for this partition
	Discarded     bool
	SubPartitions []*SubPartitionDefInfo
}

// SubPartitionDefInfo holds a single subpartition definition.
type SubPartitionDefInfo struct {
	Name       string
	Engine     string
	Tablespace string
	Comment    string
}

type Column struct {
	Position   int
	Name       string
	DataType   string // normalized (int, varchar, etc.)
	ColumnType string // full type string (varchar(100), int unsigned)
	Nullable   bool
	// NullExplicit records whether the user wrote an explicit NULL or NOT NULL clause on
	// the column. The diff-time canonicalizer needs it to apply MySQL's
	// explicit_defaults_for_timestamp=OFF rule, which forces a TIMESTAMP to NOT NULL
	// only when the column has NO explicit nullability clause — a bare `TIMESTAMP` and an
	// explicit `TIMESTAMP NULL` are otherwise indistinguishable once loaded.
	NullExplicit        bool
	Default             *string
	DefaultTimestampUTC *time.Time
	DefaultKind         ColumnDefaultKind
	DefaultIsExpr       bool
	DefaultExprNode     nodes.ExprNode
	DefaultDropped      bool // true when ALTER COLUMN DROP DEFAULT was used
	AutoIncrement       bool
	Charset             string
	Collation           string
	// CharsetExplicit / CollationExplicit record whether the user wrote a column-level
	// CHARACTER SET / COLLATE clause, as opposed to the value being inherited from the
	// table at load time. The diff-time canonicalizer (normalize.go) needs this to
	// resolve the version-correct effective collation: a bare column inherits the
	// table's collation, a CHARACTER-SET-only column resolves to the charset default,
	// and an explicit COLLATE is honored verbatim — three cases that are otherwise
	// indistinguishable once the loader fills Charset/Collation from inheritance.
	CharsetExplicit   bool
	CollationExplicit bool
	Comment           string
	OnUpdate          string
	OnUpdateKind      ColumnDefaultKind
	Generated         *GeneratedColumnInfo
	Invisible         bool
	// NotSecondary is NOT SECONDARY: the column stays out of a secondary engine.
	NotSecondary                 bool
	GeneratedInvisiblePrimaryKey bool // true for MySQL-generated my_row_id GIPK
	Hidden                       ColumnHiddenKind
	SRID                         int // Spatial Reference ID (valid only when HasSRID)
	// HasSRID records whether the column carries an explicit spatial SRID clause. MySQL
	// treats `SRID 0` as present-and-distinct from a column with no SRID clause (SHOW
	// CREATE echoes `/*!80003 SRID 0 */`; ST_GEOMETRY_COLUMNS.SRS_ID is 0 vs NULL), so
	// presence cannot be derived from SRID != 0. Emit and diff gate on HasSRID; a
	// non-spatial column leaves it false.
	HasSRID bool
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
	Expr   string
	Stored bool
}

type View struct {
	Name     string
	Database *Database
	// Definition is the body as MySQL stores it, every table and column
	// qualified by its database (INFORMATION_SCHEMA.VIEWS.VIEW_DEFINITION).
	Definition string
	// ownBody is the body as SHOW CREATE VIEW prints it in a session in the
	// view's database, which sync stores (bodyInSession).
	ownBody         string
	Algorithm       string
	Definer         string
	SqlSecurity     string
	CheckOption     string
	Columns         []string // All column names (explicit or derived from SELECT)
	ColumnMetadata  []ViewColumn
	ExplicitColumns bool   // true if the user specified a column list in CREATE VIEW
	AnalyzedQuery   *Query // analyzed view body (populated on CREATE VIEW); nil if analysis failed
	IsUpdatable     bool
	SkipDump        bool
}

type ViewColumn struct {
	Name       string
	Nullable   bool
	Type       *ResolvedType
	ColumnType string
	Charset    string
	Collation  string
}

// Routine represents a stored function or procedure in the catalog.
type Routine struct {
	Name            string
	Database        *Database
	IsProcedure     bool
	Definer         string
	Params          []*RoutineParam
	Returns         string // return type string for functions (empty for procedures)
	Body            string
	Characteristics map[string]string // name -> value (DETERMINISTIC, COMMENT, etc.)

	// Session context captured when the routine was created: sql_mode,
	// character_set_client, collation_connection. These are NOT part of the routine's
	// declarative identity — canonicalRoutine excludes them, so a mode-only difference
	// never triggers a diff — and the SDL text never carries them. They are populated
	// out-of-band via Catalog.ApplySessionContext from the synced metadata. On a
	// DROP+CREATE recreate the generator wraps the emitted CREATE in a save/restore of
	// these values (sourced from the OLD object) so the routine is re-created under its
	// original session, matching mysqldump's framing. The database default collation is
	// deliberately not carried — it is a schema property, not session-settable per-object
	// (see session_context.go).
	SQLMode             string
	CharacterSetClient  string
	CollationConnection string
	// HasSessionContext records whether the fields above were populated from the synced
	// metadata (via ApplySessionContext). It gates the recreate framing: an authored empty
	// sql_mode ('') round-trips only when the context is known to be present, so the
	// generator distinguishes "context applied, modes empty" (emit SET sql_mode='') from
	// "no context" (bare CREATE).
	HasSessionContext bool
	SkipDump          bool
	// Definition is the CREATE statement of a routine held as text
	// (text_objects.go), which then has no Body, and Params and Returns only
	// where its signature reads.
	Definition string
}

// RoutineParam represents a parameter of a stored routine.
type RoutineParam struct {
	Direction string // IN, OUT, INOUT (empty for functions)
	Name      string
	TypeName  string // full type string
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
	// Session context. DatabaseCollation is snapshotted by createTrigger from the loading
	// session's database (pre-existing; the database default collation is a schema property,
	// not part of the recreate framing). SQLMode / CharacterSetClient / CollationConnection
	// are populated out-of-band via Catalog.ApplySessionContext from the synced metadata (the
	// SDL text carries no session context). None are part of the trigger's declarative
	// identity — triggersChanged excludes them — but on a DROP+CREATE recreate the generator
	// wraps the emitted CREATE in a save/restore of sql_mode/charset/collation sourced from
	// the OLD trigger. See session_context.go.
	SQLMode             string
	CharacterSetClient  string
	CollationConnection string
	DatabaseCollation   string
	// HasSessionContext records whether the synced session context was populated (via
	// ApplySessionContext); it gates the recreate framing. Note createTrigger always snapshots
	// CharacterSetClient/CollationConnection at load, so the gate is on HasSessionContext, not
	// on those fields being non-empty, to keep a trigger loaded without synced context bare.
	HasSessionContext bool
	ActionOrder       int // 1-based position among triggers on the same (table, timing, event)
	Order             *TriggerOrderInfo
	SkipDump          bool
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
	Enable       string // ENABLE, DISABLE, DISABLE ON SLAVE (8.0), DISABLE ON REPLICA (8.4), or "" (default ENABLE)
	Comment      string
	Body         string

	// Session context captured when the event was created: sql_mode, character_set_client,
	// collation_connection, and the session time_zone (events only). These are NOT part of
	// the event's declarative identity — eventCanonicalKey excludes them — and the SDL text
	// never carries them; they are populated out-of-band via Catalog.ApplySessionContext
	// from the synced metadata. Both event emission paths preserve them: a DROP+CREATE
	// recreate AND an ALTER EVENT … DO (which empirically re-stamps sql_mode/charset/
	// collation) are wrapped in a save/restore sourced from the OLD event. time_zone is
	// framed too (harmless on the ALTER path, which does not re-stamp it). The database
	// default collation is deliberately not carried — it is a schema property, not
	// session-settable per-object (see session_context.go).
	SQLMode             string
	CharacterSetClient  string
	CollationConnection string
	TimeZone            string
	// HasSessionContext records whether the session context (including time_zone) was
	// populated from the synced metadata (via ApplySessionContext); it gates the recreate/
	// ALTER framing so an authored empty sql_mode ('') round-trips.
	HasSessionContext bool
	// Definition is the CREATE statement of an event held as text
	// (text_objects.go), which then has no schedule, status or body.
	Definition string
}

// cloneTable returns a deep copy of the table's mutable state.
// The returned Table shares the same Name, Database pointer, and scalar fields,
// but has independent slices and maps so that mutations do not affect the original.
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

// checkRename refuses a name the foreign keys the server named after the table
// cannot follow within 64 characters: RENAME to a 60-character name is 1059
// over a t_ibfk_1 (dd::rename_foreign_keys).
func (tbl *Table) checkRename(name string) error {
	for _, con := range tbl.Constraints {
		if con.Type != ConForeignKey {
			continue
		}
		if number, ok := strings.CutPrefix(con.Name, tbl.Name+"_ibfk_"); ok {
			if err := checkNameLength(name + "_ibfk_" + number); err != nil {
				return err
			}
		}
	}
	return nil
}

// rename gives the table a name, which the foreign key and CHECK names the
// server made from the old one follow.
func (tbl *Table) rename(name string) {
	for _, con := range tbl.Constraints {
		suffix := ""
		switch con.Type {
		case ConForeignKey:
			suffix = "_ibfk_"
		case ConCheck:
			suffix = "_chk_"
		default:
			continue
		}
		if number, ok := strings.CutPrefix(con.Name, tbl.Name+suffix); ok {
			con.Name = name + suffix + number
		}
	}
	tbl.Name = name
}

func cloneTable(src *Table) Table {
	dst := *src // shallow copy of all scalar fields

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

	// Deep copy partitioning.
	dst.Partitioning = clonePartitionInfo(src.Partitioning)

	return dst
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
