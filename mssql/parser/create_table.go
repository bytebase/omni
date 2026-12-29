// Package parser - create_table.go implements T-SQL CREATE TABLE statement parsing.
package parser

import (
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mssql/ast"
)

// Column-level enum value sets for various T-SQL column annotations.
var (
	encryptionTypeValues   = newOptionSet().withIdents("DETERMINISTIC", "RANDOMIZED")
	ledgerColumnKindValues = newOptionSet().withIdents("TRANSACTION_ID", "SEQUENCE_NUMBER")
	ledgerStartEndValues   = newOptionSet().withIdents("START", "END")
	distributionTypeValues = newOptionSet().withIdents("HASH", "ROUND_ROBIN", "REPLICATE")
)

// tableBodyKind is a statement that holds a table's columns, keys and
// indexes, which SQL Server takes different ones and options of in each.
type tableBodyKind int

const (
	createTableBody   tableBodyKind = iota // CREATE TABLE
	alterTableAddBody                      // ALTER TABLE ... ADD
	tableVariableBody                      // DECLARE @t TABLE and RETURNS @t TABLE
	createTypeBody                         // CREATE TYPE ... AS TABLE
)

// enterTableBody notes that the body of kind is being parsed and returns what
// ends it.
func (p *Parser) enterTableBody(kind tableBodyKind) func() {
	saved := p.tableBody
	p.tableBody = kind
	return func() { p.tableBody = saved }
}

// tableOptionNames are the names CREATE TABLE's WITH ( ... ) takes. The pinned
// SQL Server refuses every other option ScriptDOM's createTableOption
// (TSql170.g) or the reference page names: LOCK_ESCALATION, which only ALTER
// TABLE sets, DATA_DELETION, DATA_RETENTION, LOCATION, DISTRIBUTION, HEAP,
// CLUSTERED INDEX and PARTITION (measured, compat.tsv).
var tableOptionNames = []string{
	"DATA_COMPRESSION", "XML_COMPRESSION", "MEMORY_OPTIMIZED", "DURABILITY",
	"SYSTEM_VERSIONING", "REMOTE_DATA_ARCHIVE", "LEDGER",
}

// fileTableOptionNames are the names AS FILETABLE takes beside them, which
// SQL Server refuses on another table (Msg 33411).
var fileTableOptionNames = []string{
	"FILETABLE_DIRECTORY",
	"FILETABLE_COLLATE_FILENAME",
	"FILETABLE_PRIMARY_KEY_CONSTRAINT_NAME",
	"FILETABLE_STREAMID_UNIQUE_CONSTRAINT_NAME",
	"FILETABLE_FULLPATH_UNIQUE_CONSTRAINT_NAME",
}

// parseCreateTableStmt parses a CREATE TABLE statement.
//
// BNF: mssql/parser/bnf/create-table-transact-sql.bnf
//
//	CREATE TABLE
//	    { database_name.schema_name.table_name | schema_name.table_name | table_name }
//	    [ AS FileTable ]
//	    ( { <column_definition>
//	        | <computed_column_definition>
//	        | <column_set_definition>
//	        | [ <table_constraint> ] [ ,...n ]
//	        | [ <table_index> ] }
//	          [ ,...n ]
//	          [ PERIOD FOR SYSTEM_TIME ( system_start_time_column_name
//	             , system_end_time_column_name ) ]
//	      )
//	    [ AS { NODE | EDGE } ]
//	    [ ON { partition_scheme_name ( partition_column_name )
//	           | filegroup
//	           | "default" } ]
//	    [ TEXTIMAGE_ON { filegroup | "default" } ]
//	    [ FILESTREAM_ON { partition_scheme_name | filegroup | "default" } ]
//	    [ WITH ( <table_option> [ ,...n ] ) ]
func (p *Parser) parseCreateTableStmt() (*nodes.CreateTableStmt, error) {
	loc := p.pos()

	// Completion: after CREATE TABLE → identifier (new table name)
	if p.collectMode() {
		p.addRuleCandidate("identifier")
		return nil, errCollecting
	}

	stmt := &nodes.CreateTableStmt{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// Table name
	var err error
	stmt.Name, err = p.parseTableRef()
	if err != nil {
		return nil, err
	}
	if stmt.Name == nil {
		return nil, p.unexpectedToken()
	}

	// AS EDGE | AS FILETABLE, with no list (createTableStatement,
	// TSql160.g:26543: As ( 'FILETABLE' | 'EDGE' )). AS NODE comes only after
	// a list (graphAsNodeOrEdge), and neither takes one after it: SQL Server
	// refuses CREATE TABLE a AS NODE(a INT) and CREATE TABLE a AS EDGE(a INT)
	// (Msg 102, measured). Their statements still take the table options
	// that follow a list, as
	// CREATE TABLE ft AS FILETABLE WITH (FILETABLE_DIRECTORY = 'docs') does.
	// Note: AS CLONE OF is handled at the dispatch level (parser.go)
	if p.cur.Type == kwAS {
		next := p.peekNext()
		if next.Type == kwEDGE || next.Type == kwFILETABLE {
			p.advance() // AS
			p.advance() // EDGE or FILETABLE
			stmt.IsEdge = next.Type == kwEDGE
			stmt.IsFileTable = next.Type == kwFILETABLE
			return p.parseCreateTableOptions(stmt)
		}
	}

	// Column and constraint definitions. SQL Server requires them, except on
	// AS EDGE and AS FILETABLE: CREATE TABLE a and CREATE TABLE a AS NODE are
	// Msg 102 (measured).
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: inside CREATE TABLE column list → constraint keywords / columnref
	if p.collectMode() {
		p.addRuleCandidate("identifier")
		p.addTokenCandidate(kwCONSTRAINT)
		p.addTokenCandidate(kwPRIMARY)
		p.addTokenCandidate(kwUNIQUE)
		p.addTokenCandidate(kwFOREIGN)
		p.addTokenCandidate(kwCHECK)
		p.addTokenCandidate(kwINDEX)
		return nil, errCollecting
	}

	var cols []nodes.Node
	var constraints []nodes.Node

	// CREATE TABLE column/constraint list is the one site where SqlScriptDOM
	// tolerates a trailing comma (see scriptdom harness verification).
	items, listErr := p.parseCommaList(')', commaListAllowTrail, func() (nodes.Node, error) {
		// Completion: at start of each column/constraint slot.
		if p.collectMode() {
			p.addRuleCandidate("identifier")
			p.addTokenCandidate(kwCONSTRAINT)
			p.addTokenCandidate(kwPRIMARY)
			p.addTokenCandidate(kwUNIQUE)
			p.addTokenCandidate(kwFOREIGN)
			p.addTokenCandidate(kwCHECK)
			p.addTokenCandidate(kwINDEX)
			return nil, errCollecting
		}
		// PERIOD FOR SYSTEM_TIME ( start , end ), every part required
		// (tablePeriodDefinition, TSql160.g:28778) — stored on stmt
		// directly, not collected here.
		if p.cur.Type == kwPERIOD && p.peekNext().Type == kwFOR {
			p.advance() // PERIOD
			p.advance() // FOR
			if _, err := p.expect(kwSYSTEM_TIME); err != nil {
				return nil, err
			}
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			startCol, ok := p.parseIdentifier()
			if !ok {
				return nil, p.syntaxErrorAtCur()
			}
			if _, err := p.expect(','); err != nil {
				return nil, err
			}
			endCol, ok := p.parseIdentifier()
			if !ok {
				return nil, p.syntaxErrorAtCur()
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			stmt.PeriodStartCol = startCol
			stmt.PeriodEndCol = endCol
			// Return a sentinel so parseCommaList accepts this as "one item".
			return &nodes.String{Str: "__period__"}, nil
		}
		if p.cur.Type == kwINDEX {
			idx, err := p.parseInlineTableIndex()
			if err != nil {
				return nil, err
			}
			if idx != nil {
				if stmt.Indexes == nil {
					stmt.Indexes = &nodes.List{}
				}
				stmt.Indexes.Items = append(stmt.Indexes.Items, idx)
			}
			return idx, nil
		}
		if p.cur.Type == kwCONSTRAINT || p.cur.Type == kwPRIMARY ||
			p.cur.Type == kwUNIQUE || p.cur.Type == kwCHECK ||
			p.cur.Type == kwFOREIGN {
			constraint, err := p.parseTableConstraint()
			if err != nil {
				return nil, err
			}
			if constraint != nil {
				constraints = append(constraints, constraint)
			}
			return constraint, nil
		}
		col, err := p.parseTypedColumnDef()
		if err != nil {
			return nil, err
		}
		if col != nil {
			cols = append(cols, col)
		}
		return col, nil
	})
	if listErr != nil {
		return nil, listErr
	}
	rparen, err := p.expect(')')
	if err != nil {
		return nil, err
	}

	if len(cols) > 0 {
		stmt.Columns = &nodes.List{Items: cols}
	}
	if len(constraints) > 0 {
		stmt.Constraints = &nodes.List{Items: constraints}
	}

	if _, err := p.parseCreateTableOptions(stmt); err != nil {
		return nil, err
	}
	if !tableDefHasColumn(items, stmt.IsEdge) {
		return nil, p.newParseError(rparen.Loc, "syntax error at or near \")\"")
	}
	return stmt, nil
}

// tableDefHasColumn reports whether a table definition's elements hold what
// SQL Server's parser requires of them, which tableDefinitionCreateTable
// (TSql160.g:26628) and declareTableBodyMain (TSql160.g:16716) do not say: a column with a type. A computed column, a
// PERIOD, a constraint or an index alone is refused at the closing
// parenthesis (Msg 102, measured): CREATE TABLE a(UNIQUE(a)) and
// CREATE TABLE a(a AS 1) are, and so are a table type's, a table variable's
// and a function's return table. An AS EDGE table, which has columns of its
// own, needs a typed column, a constraint or an index: SQL Server takes
// CREATE TABLE a(UNIQUE(a)) AS EDGE and refuses CREATE TABLE a(a AS 1) AS EDGE.
func tableDefHasColumn(items []nodes.Node, edge bool) bool {
	for _, item := range items {
		switch n := item.(type) {
		case *nodes.ColumnDef:
			if n.DataType != nil {
				return true
			}
		case *nodes.String: // the PERIOD sentinel
		case nil:
		default:
			if edge {
				return true
			}
		}
	}
	return false
}

// parseCreateTableOptions parses what follows a CREATE TABLE body, and ends
// the statement:
//
//	[ AS { NODE | EDGE } ]
//	[ ON { partition_scheme ( column [ ,...n ] ) | filegroup | "default" } ]
//	[ TEXTIMAGE_ON { filegroup | "default" } ]
//	[ FILESTREAM_ON { partition_scheme | filegroup | "default" } ]
//	[ WITH ( <table_option> [ ,...n ] ) ]
//
// SQL Server takes the clauses in this order alone, but for TEXTIMAGE_ON and
// FILESTREAM_ON, which come in either, and each once (Msg 152); ON a AS NODE
// and WITH ( ... ) ON a are Msg 156 (measured, compat.tsv).
func (p *Parser) parseCreateTableOptions(stmt *nodes.CreateTableStmt) (*nodes.CreateTableStmt, error) {
	// Completion: after closing paren → ON/WITH/;
	if p.collectMode() {
		p.addTokenCandidate(kwON)
		p.addTokenCandidate(kwWITH)
		p.addTokenCandidate(';')
		return nil, errCollecting
	}

	if p.cur.Type == kwAS && !stmt.IsEdge && !stmt.IsFileTable {
		if next := p.peekNext().Type; next == kwNODE || next == kwEDGE {
			p.advance() // AS
			p.advance() // NODE or EDGE
			stmt.IsNode, stmt.IsEdge = next == kwNODE, next == kwEDGE
		}
	}

	var err error
	if p.cur.Type == kwON {
		if stmt.OnFilegroup, err = p.parseOnFilegroup(); err != nil {
			return nil, err
		}
	}
	for p.cur.Type == kwTEXTIMAGE_ON || p.cur.Type == kwFILESTREAM_ON {
		target := &stmt.TextImageOn
		if p.cur.Type == kwFILESTREAM_ON {
			target = &stmt.FilestreamOn
		}
		if *target != "" {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		name := p.cur
		if *target, err = p.indexFilegroup(false); err != nil {
			return nil, err
		}
		if *target == "" { // Msg 1038, which a key's and an index's FILESTREAM_ON '' is not
			return nil, p.newParseError(name.Loc, "a filegroup's name is not empty")
		}
	}
	if p.cur.Type == kwWITH {
		p.advance()
		if stmt.TableOptions, err = p.parseTableOptions(stmt.IsFileTable); err != nil {
			return nil, err
		}
	}

	stmt.Loc.End = p.prevEnd()
	return stmt, nil
}

// parseTableOptions parses the ( table_option [ ,...n ] ) after CREATE
// TABLE's WITH, each option once but the compressions, which a list may give
// each partition its own of (createTableOption, TSql160.g:26656):
//
//	<table_option> ::=
//	    DATA_COMPRESSION = { NONE | ROW | PAGE } [ ON PARTITIONS ( range [ ,...n ] ) ]
//	  | XML_COMPRESSION = { ON | OFF } [ ON PARTITIONS ( range [ ,...n ] ) ]
//	  | MEMORY_OPTIMIZED = { ON | OFF }
//	  | DURABILITY = { SCHEMA_ONLY | SCHEMA_AND_DATA }
//	  | SYSTEM_VERSIONING = { OFF | ON [ ( system_versioning_option [ ,...n ] ) ] }
//	  | REMOTE_DATA_ARCHIVE [ = { ON | OFF } ] ( setting [ ,...n ] )
//	  | LEDGER = { OFF | ON [ ( <ledger_option> [ ,...n ] ) ] }
//	  | FILETABLE_DIRECTORY = 'directory_name'
//	  | FILETABLE_COLLATE_FILENAME = { collation_name | database_default }
//	  | FILETABLE_PRIMARY_KEY_CONSTRAINT_NAME = constraint_name
//	  | FILETABLE_STREAMID_UNIQUE_CONSTRAINT_NAME = constraint_name
//	  | FILETABLE_FULLPATH_UNIQUE_CONSTRAINT_NAME = constraint_name
func (p *Parser) parseTableOptions(fileTable bool) (*nodes.List, error) {
	open := p.cur.Loc
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	values := map[string]string{}
	items, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
		opt, err := p.parseTableOption(seen, fileTable)
		if err != nil {
			return nil, err
		}
		if opt.Name == "DATA_COMPRESSION" || opt.Name == "XML_COMPRESSION" {
			delete(seen, opt.Name)
		}
		values[opt.Name] = opt.Value
		return opt, nil
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	// SQL Server reads the list as a whole, in whatever order it is written.
	inMemory := values["MEMORY_OPTIMIZED"] == "ON"
	if inMemory && (values["DATA_COMPRESSION"] != "" || values["XML_COMPRESSION"] != "" || fileTable) {
		return nil, p.newParseError(open, "a memory optimized table takes no compression and is no FileTable") // Msg 10794
	}
	if values["DURABILITY"] == "SCHEMA_ONLY" && !inMemory {
		return nil, p.newParseError(open, "DURABILITY = SCHEMA_ONLY needs MEMORY_OPTIMIZED = ON") // Msg 10779
	}
	return &nodes.List{Items: items}, nil
}

// parseTableOption parses one option of CREATE TABLE's WITH ( ... ). seen
// holds the names given before it.
func (p *Parser) parseTableOption(seen map[string]bool, fileTable bool) (*nodes.TableOption, error) {
	if p.collectMode() {
		return nil, errCollecting
	}
	opt := &nodes.TableOption{Loc: nodes.Loc{Start: p.pos(), End: -1}}
	var err error
	switch {
	case p.tableWordIs("REMOTE_DATA_ARCHIVE") && p.peekNext().Type == '(':
		// The settings alone, without a value.
		if seen["REMOTE_DATA_ARCHIVE"] {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		opt.Name = "REMOTE_DATA_ARCHIVE"
		seen[opt.Name] = true
		opt.MigrationState, opt.FilterPredicate, err = p.parseRemoteDataArchiveSettings("", true)
		if err != nil {
			return nil, err
		}
		opt.Loc.End = p.prevEnd()
		return opt, nil
	case fileTable:
		opt.Name, err = p.tableOptionName(seen, slices.Concat(tableOptionNames, fileTableOptionNames)...)
	default:
		opt.Name, err = p.tableOptionName(seen, tableOptionNames...)
	}
	if err != nil {
		return nil, err
	}

	switch opt.Name {
	case "DATA_COMPRESSION", "XML_COMPRESSION":
		if opt.Name == "DATA_COMPRESSION" {
			// A heap or a clustered index takes no columnstore setting (Msg 10798).
			opt.Value, err = p.tableExpectWordIn("NONE", "ROW", "PAGE")
		} else {
			opt.Value, err = p.tableExpectOnOff()
		}
		if err == nil {
			opt.Partitions, err = p.parseOnPartitions(false)
		}
	case "MEMORY_OPTIMIZED":
		opt.Value, err = p.tableExpectOnOff()
	case "DURABILITY":
		opt.Value, err = p.tableExpectWordIn("SCHEMA_ONLY", "SCHEMA_AND_DATA")
	case "SYSTEM_VERSIONING":
		if opt.Value, err = p.tableExpectOnOff(); err == nil && opt.Value == "ON" && p.cur.Type == '(' {
			err = p.parseTableSystemVersioning(opt)
		}
	case "REMOTE_DATA_ARCHIVE":
		// OFF_WITHOUT_DATA_RECOVERY is ALTER TABLE's (Msg 14912).
		if opt.Value, err = p.tableExpectOnOff(); err == nil {
			opt.MigrationState, opt.FilterPredicate, err = p.parseRemoteDataArchiveSettings(opt.Value, opt.Value == "ON")
		}
	case "LEDGER":
		if opt.Value, err = p.tableExpectOnOff(); err == nil && opt.Value == "ON" && p.cur.Type == '(' {
			err = p.parseTableLedger(opt)
		}
	case "FILETABLE_DIRECTORY":
		// The one string among them, kept as written, quotes and all.
		if p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST || p.cur.Str == "" {
			return nil, p.syntaxErrorAtCur()
		}
		start := p.cur.Loc
		p.advance()
		opt.Value = p.source[start:p.prevEnd()]
	case "FILETABLE_COLLATE_FILENAME":
		// A collation is a bare word: [Latin1_General_CI_AS] is refused.
		if p.isDelimited(p.cur) {
			return nil, p.syntaxErrorAtCur()
		}
		fallthrough
	default:
		var ok bool
		if opt.Value, ok = p.parseIdentifier(); !ok {
			return nil, p.syntaxErrorAtCur()
		}
	}
	if err != nil {
		return nil, err
	}
	opt.Loc.End = p.prevEnd()
	return opt, nil
}

// parseTableSystemVersioning parses the ( ... ) of SYSTEM_VERSIONING = ON into
// opt.
func (p *Parser) parseTableSystemVersioning(opt *nodes.TableOption) error {
	settings, err := p.parseAlterTableSystemVersioningSuboptions()
	if err != nil {
		return err
	}
	for i := 0; i+1 < len(settings.Items); i += 2 { // each a name and its value
		switch value := settings.Items[i+1].(type) {
		case *nodes.List: // HISTORY_TABLE's schema and table
			opt.HistorySchema = value.Items[0].(*nodes.String).Str
			opt.HistoryTable = value.Items[1].(*nodes.String).Str
		case *nodes.String:
			if settings.Items[i].(*nodes.String).Str == "DATA_CONSISTENCY_CHECK" {
				opt.DataConsistencyCheck = value.Str
			} else {
				opt.HistoryRetentionPeriod = value.Str
			}
		}
	}
	return nil
}

// parseTableLedger parses the ( ... ) of LEDGER = ON into opt:
//
//	LEDGER_VIEW = [ [ database. ] schema. ] view [ ( <view_option> [ ,...n ] ) ]
//	| APPEND_ONLY = { ON | OFF }
//	<view_option> ::= { TRANSACTION_ID_COLUMN_NAME | SEQUENCE_NUMBER_COLUMN_NAME
//	  | OPERATION_TYPE_COLUMN_NAME | OPERATION_TYPE_DESC_COLUMN_NAME } = column
//
// SQL Server refuses a second LEDGER_VIEW and takes a second APPEND_ONLY,
// which wins (measured, compat.tsv).
func (p *Parser) parseTableLedger(opt *nodes.TableOption) error {
	p.advance() // (
	seen := map[string]bool{}
	for {
		name, err := p.tableOptionName(seen, "LEDGER_VIEW", "APPEND_ONLY")
		if err != nil {
			return err
		}
		if name == "APPEND_ONLY" {
			delete(seen, name)
			opt.AppendOnly, err = p.tableExpectOnOff()
		} else {
			opt.LedgerView, err = p.parseLedgerView()
		}
		if err != nil {
			return err
		}
		if _, ok := p.match(','); !ok {
			break
		}
	}
	_, err := p.expect(')')
	return err
}

// parseLedgerView parses LEDGER_VIEW's name and column names.
func (p *Parser) parseLedgerView() (*nodes.LedgerViewDef, error) {
	view := &nodes.LedgerViewDef{Loc: nodes.Loc{Start: p.pos(), End: -1}}
	var err error
	if view.Name, err = p.parseTableRef(); err != nil {
		return nil, err
	}
	if view.Name == nil || view.Name.Object == "" {
		return nil, p.syntaxErrorAtCur()
	}
	if view.Name.Server != "" {
		return nil, p.newParseError(view.Loc.Start, "a ledger view's name has at most three parts") // Msg 117
	}
	if _, ok := p.match('('); ok {
		seen := map[string]bool{}
		for {
			name, err := p.tableOptionName(seen, "TRANSACTION_ID_COLUMN_NAME", "SEQUENCE_NUMBER_COLUMN_NAME",
				"OPERATION_TYPE_COLUMN_NAME", "OPERATION_TYPE_DESC_COLUMN_NAME")
			if err != nil {
				return nil, err
			}
			column, ok := p.parseIdentifier()
			if !ok {
				return nil, p.syntaxErrorAtCur()
			}
			switch name {
			case "TRANSACTION_ID_COLUMN_NAME":
				view.TransactionIDColumn = column
			case "SEQUENCE_NUMBER_COLUMN_NAME":
				view.SequenceNumberColumn = column
			case "OPERATION_TYPE_COLUMN_NAME":
				view.OperationTypeColumn = column
			default:
				view.OperationTypeDescColumn = column
			}
			if _, ok := p.match(','); !ok {
				break
			}
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}
	view.Loc.End = p.prevEnd()
	return view, nil
}

// parseColumnDef parses a column definition, computed column, or column set.
//
// BNF: mssql/parser/bnf/create-table-transact-sql.bnf
//
//	<column_definition> ::=
//	column_name <data_type>
//	    [ FILESTREAM ]
//	    [ COLLATE collation_name ]
//	    [ SPARSE ]
//	    [ MASKED WITH ( FUNCTION = 'mask_function' ) ]
//	    [ [ CONSTRAINT constraint_name ] DEFAULT constant_expression ]
//	    [ IDENTITY [ ( seed , increment ) ] ]
//	    [ NOT FOR REPLICATION ]
//	    [ GENERATED ALWAYS AS { ROW | TRANSACTION_ID | SEQUENCE_NUMBER }
//	      { START | END } [ HIDDEN ] ]
//	    [ [ CONSTRAINT constraint_name ] { NULL | NOT NULL } ]
//	    [ ROWGUIDCOL ]
//	    [ ENCRYPTED WITH
//	        ( COLUMN_ENCRYPTION_KEY = key_name ,
//	          ENCRYPTION_TYPE = { DETERMINISTIC | RANDOMIZED } ,
//	          ALGORITHM = 'AEAD_AES_256_CBC_HMAC_SHA_256'
//	        ) ]
//	    [ <column_constraint> [ ,...n ] ]
//	    [ <column_index> ]
//
//	<computed_column_definition> ::=
//	column_name AS computed_column_expression
//	[ PERSISTED [ NOT NULL ] ]
//	[ <column_constraint> ]
//
//	<column_set_definition> ::=
//	column_set_name XML COLUMN_SET FOR ALL_SPARSE_COLUMNS
func (p *Parser) parseColumnDef() (*nodes.ColumnDef, error) {
	loc := p.pos()

	name, ok := p.parseIdentifier()
	if !ok {
		return nil, nil
	}

	col := &nodes.ColumnDef{
		Name: name,
		Loc:  nodes.Loc{Start: loc, End: -1},
	}

	// Completion: after column name → type_name
	if p.collectMode() {
		p.addRuleCandidate("type_name")
		return nil, errCollecting
	}

	// Check for computed column: name AS expr [ PERSISTED [ NOT NULL ] ]
	if p.cur.Type == kwAS {
		compLoc := p.pos()
		p.advance()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		_, persisted := p.match(kwPERSISTED)
		col.Computed = &nodes.ComputedColumnDef{
			Expr:      expr,
			Persisted: persisted,
			Loc:       nodes.Loc{Start: compLoc, End: p.prevEnd()},
		}
		if err := p.parseComputedColumnConstraints(col); err != nil {
			return nil, err
		}
		col.Loc.End = p.prevEnd()
		return col, nil
	}

	// Data type
	var dtErr error
	col.DataType, dtErr = p.parseDataType()
	if dtErr != nil {
		return nil, dtErr
	}

	// Completion: after column data type → column option keywords
	if p.collectMode() {
		p.addTokenCandidate(kwNULL)
		p.addTokenCandidate(kwNOT)
		p.addTokenCandidate(kwDEFAULT)
		p.addTokenCandidate(kwIDENTITY)
		p.addTokenCandidate(kwPRIMARY)
		p.addTokenCandidate(kwUNIQUE)
		p.addTokenCandidate(kwCHECK)
		p.addTokenCandidate(kwREFERENCES)
		p.addTokenCandidate(kwCONSTRAINT)
		p.addTokenCandidate(kwCOLLATE)
		p.addTokenCandidate(kwROWGUIDCOL)
		return nil, errCollecting
	}

	// column_set_definition: column_set_name XML COLUMN_SET FOR ALL_SPARSE_COLUMNS.
	// SQL Server checks neither the type name (it takes `a a COLUMN_SET FOR
	// ALL_SPARSE_COLUMNS`) nor the words before FOR, but it requires FOR ALL_SPARSE_COLUMNS:
	// `a a COLUMN_SET` is Msg 102, and SPARSE COLUMN_SET is too.
	// A type with a length, a precision or a schema collection takes none
	// (Msg 102, measured).
	if p.cur.Type == kwCOLUMN_SET && p.prev.Type != ')' {
		p.advance() // COLUMN_SET
		if _, err := p.expect(kwFOR); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwALL_SPARSE_COLUMNS); err != nil {
			return nil, err
		}
		col.IsColumnSet = true
		col.Loc.End = p.prevEnd()
		return col, nil
	}

	// COLLATE directly follows the data type: SQL Server rejects it after
	// any other column option (NOT NULL COLLATE x, PRIMARY KEY COLLATE x)
	// and a second COLLATE, with Msg 156.
	if p.cur.Type == kwCOLLATE {
		p.advance()
		collation, err := p.parseCollationName()
		if err != nil {
			return nil, err
		}
		col.Collation = collation
	}

	// The options SQL Server takes once each, in this order, before any
	// constraint: GENERATED ALWAYS ... [ HIDDEN ], or else SPARSE and
	// FILESTREAM in either order, then MASKED WITH or ENCRYPTED WITH (not
	// after FILESTREAM). After a constraint or one another out of this order,
	// SQL Server rejects them, as NOT NULL SPARSE and MASKED WITH (...)
	// ENCRYPTED WITH (...) are.
	if p.cur.Type == kwGENERATED {
		genAlways, genErr := p.parseGeneratedAlways()
		if genErr != nil {
			return nil, genErr
		}
		col.GeneratedAlways = genAlways
		if p.cur.Type == kwHIDDEN {
			col.Hidden = true
			p.advance()
		}
	} else {
		if err := p.parseColumnStorage(col); err != nil {
			return nil, err
		}
		if p.cur.Type == kwMASKED {
			p.advance() // MASKED
			fn, err := p.parseMaskedWithFunction()
			if err != nil {
				return nil, err
			}
			col.MaskFunction = fn
		} else if p.cur.Type == kwENCRYPTED && !col.Filestream {
			encWith, encErr := p.parseEncryptedWith()
			if encErr != nil {
				return nil, encErr
			}
			col.EncryptedWith = encWith
		}
	}

	// The constraints, with ROWGUIDCOL and IDENTITY among them, in any order
	// and any number of times: SQL Server's parser takes NULL NOT NULL and
	// two IDENTITY clauses, which fail later. NOT FOR REPLICATION belongs to
	// the IDENTITY or REFERENCES before it, and SQL Server rejects it
	// anywhere else.
	for {
		switch p.cur.Type {
		case kwROWGUIDCOL:
			col.Rowguidcol = true
			p.advance()
			continue
		case kwIDENTITY:
			identSpec, identErr := p.parseIdentitySpec()
			if identErr != nil {
				return nil, identErr
			}
			col.Identity = identSpec
			if p.cur.Type == kwNOT && p.peekNext().Type == kwFOR {
				if err := p.parseNotForReplication(); err != nil {
					return nil, err
				}
				col.NotForReplication = true
			}
			continue
		case kwNOT:
			if p.peekNext().Type != kwNULL {
				break
			}
			nullLoc := p.pos()
			p.advance() // NOT
			p.advance() // NULL
			col.Nullable = &nodes.NullableSpec{NotNull: true, Loc: nodes.Loc{Start: nullLoc, End: p.prevEnd()}}
			continue
		case kwNULL:
			nullLoc := p.pos()
			p.advance()
			col.Nullable = &nodes.NullableSpec{NotNull: false, Loc: nodes.Loc{Start: nullLoc, End: p.prevEnd()}}
			continue
		case kwDEFAULT:
			p.advance()
			// Completion: after DEFAULT → expression
			if p.collectMode() {
				p.addRuleCandidate("expression")
				return nil, errCollecting
			}
			defExpr, defErr := p.parseExpr()
			if defErr != nil {
				return nil, defErr
			}
			if defExpr == nil {
				return nil, p.unexpectedToken()
			}
			col.DefaultExpr = defExpr
			col.WithValues = p.tableBody == alterTableAddBody && p.parseWithValues()
			continue
		case kwINDEX:
			idx, err := p.parseInlineColumnIndex()
			if err != nil {
				return nil, err
			}
			// A column may declare several: INDEX ix_a INDEX ix_b parses
			// (measured, compat.tsv).
			if col.Indexes == nil {
				col.Indexes = &nodes.List{}
			}
			col.Indexes.Items = append(col.Indexes.Items, idx)
			continue
		case kwCONSTRAINT, kwPRIMARY, kwUNIQUE, kwCHECK, kwFOREIGN, kwREFERENCES:
			// CONSTRAINT name, then the constraint, or a constraint without
			// a name (PRIMARY KEY, UNIQUE, CHECK, inline REFERENCES).
			var constraint *nodes.ConstraintDef
			var cErr error
			if p.cur.Type == kwCONSTRAINT {
				constraint, cErr = p.parseColumnConstraint()
			} else {
				constraint, cErr = p.parseInlineConstraint("")
			}
			if cErr != nil {
				return nil, cErr
			}
			if constraint != nil {
				if col.Constraints == nil {
					col.Constraints = &nodes.List{}
				}
				col.Constraints.Items = append(col.Constraints.Items, constraint)
			}
			continue
		}
		break
	}

	col.Loc.End = p.prevEnd()
	return col, nil
}

// parseComputedColumnConstraints parses the constraints of a computed column,
// in any order and any number of times: PRIMARY KEY and UNIQUE, and on a
// PERSISTED one CHECK, NOT NULL and a foreign key too. SQL Server refuses any
// other column option, and those three without PERSISTED, while it parses (Msg
// 8183, measured, compat.tsv).
func (p *Parser) parseComputedColumnConstraints(col *nodes.ColumnDef) error {
	for {
		start := p.pos()
		var constraint *nodes.ConstraintDef
		var err error
		switch p.cur.Type {
		case kwNOT:
			if p.peekNext().Type != kwNULL {
				return nil
			}
			p.advance() // NOT
			p.advance() // NULL
			col.Computed.NotNull = true
			if col.Constraints == nil {
				col.Computed.Loc.End = p.prevEnd()
			}
		case kwPRIMARY, kwUNIQUE, kwCHECK, kwFOREIGN, kwREFERENCES:
			constraint, err = p.parseInlineConstraint("")
		case kwCONSTRAINT:
			if kind := p.peekSecond(); kind.Type == kwDEFAULT {
				return p.newParseError(kind.Loc, "a computed column takes no DEFAULT")
			}
			constraint, err = p.parseColumnConstraint()
			if err == nil && p.cur.Type == kwNULL && constraint == nil {
				return p.syntaxErrorAtCur()
			}
		default:
			return nil
		}
		if err != nil {
			return err
		}
		if !col.Computed.Persisted && (constraint == nil || constraint.Type != nodes.ConstraintPrimaryKey && constraint.Type != nodes.ConstraintUnique) {
			return p.newParseError(start, "a computed column takes CHECK, FOREIGN KEY and NOT NULL only when it is PERSISTED")
		}
		if constraint != nil {
			if col.Constraints == nil {
				col.Constraints = &nodes.List{}
			}
			col.Constraints.Items = append(col.Constraints.Items, constraint)
		}
	}
}

// parseTypedColumnDef parses a column definition that SQL Server requires
// to name its type unless it is computed (columnDefinition, TSql160.g:28920):
// it refuses `a NULL` or `a PRIMARY KEY`, where a reserved word follows the
// name, with Msg 173. It returns (nil, nil) when no column name starts here.
func (p *Parser) parseTypedColumnDef() (*nodes.ColumnDef, error) {
	col, err := p.parseColumnDef()
	if err != nil || col == nil {
		return col, err
	}
	if col.DataType == nil && col.Computed == nil {
		// A timestamp column may leave out its name: SQL Server names the
		// column timestamp and types it so (rowversion docs).
		if strings.ToUpper(col.Name) != "TIMESTAMP" {
			return nil, p.syntaxErrorAtCur()
		}
		col.DataType = &nodes.DataType{Name: "timestamp", Loc: col.Loc}
	}
	return col, nil
}

// parseColumnStorage parses SPARSE and FILESTREAM, in either order and once
// each, of a column definition. SQL Server's parser takes FILESTREAM only on
// a varbinary(max) column (Msg 102 otherwise).
func (p *Parser) parseColumnStorage(col *nodes.ColumnDef) error {
	for {
		switch {
		case p.cur.Type == kwSPARSE && !col.Sparse:
			col.Sparse = true
			p.advance()
		case p.cur.Type == kwFILESTREAM && !col.Filestream:
			if col.DataType == nil || strings.ToUpper(col.DataType.Name) != "VARBINARY" || !col.DataType.MaxLength {
				return p.syntaxErrorAtCur()
			}
			col.Filestream = true
			p.advance()
		default:
			return nil
		}
	}
}

// parseMaskedWithFunction parses WITH ( FUNCTION = 'mask_function' ) after
// MASKED (maskedClause, TSql160.g) and returns the function's text.
func (p *Parser) parseMaskedWithFunction() (string, error) {
	if _, err := p.expect(kwWITH); err != nil {
		return "", err
	}
	if _, err := p.expect('('); err != nil {
		return "", err
	}
	if _, err := p.expect(kwFUNCTION); err != nil {
		return "", err
	}
	if _, err := p.expect('='); err != nil {
		return "", err
	}
	if p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST {
		return "", p.syntaxErrorAtCur()
	}
	fn := p.cur.Str
	p.advance()
	if _, err := p.expect(')'); err != nil {
		return "", err
	}
	return fn, nil
}

// parseEncryptedWith parses ENCRYPTED WITH (...).
//
//	ENCRYPTED WITH
//	    ( COLUMN_ENCRYPTION_KEY = key_name ,
//	      ENCRYPTION_TYPE = { DETERMINISTIC | RANDOMIZED } ,
//	      ALGORITHM = 'AEAD_AES_256_CBC_HMAC_SHA_256'
//	    )
func (p *Parser) parseEncryptedWith() (*nodes.EncryptedWithSpec, error) {
	loc := p.pos()
	p.advance() // ENCRYPTED

	spec := &nodes.EncryptedWithSpec{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// SQL Server wants all three options, once each, in any order
	// (columnEncryptionClause, TSql160.g; Msg 102 near ENCRYPTED when one
	// is missing).
	if _, err := p.expect(kwWITH); err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for {
		name, err := p.tableOptionName(seen, "COLUMN_ENCRYPTION_KEY", "ENCRYPTION_TYPE", "ALGORITHM")
		if err != nil {
			return nil, err
		}
		switch name {
		case "COLUMN_ENCRYPTION_KEY":
			key, ok := p.parseIdentifier()
			if !ok {
				return nil, p.syntaxErrorAtCur()
			}
			spec.ColumnEncryptionKey = key
		case "ENCRYPTION_TYPE":
			if !p.isValidOption(encryptionTypeValues) {
				return nil, p.syntaxErrorAtCur()
			}
			spec.EncryptionType = strings.ToUpper(p.cur.Str)
			p.advance()
		case "ALGORITHM":
			if p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST {
				return nil, p.syntaxErrorAtCur()
			}
			spec.Algorithm = p.cur.Str
			p.advance()
		}
		if _, ok := p.match(','); !ok {
			break
		}
	}
	if len(seen) != 3 {
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	spec.Loc.End = p.prevEnd()
	return spec, nil
}

// parseGeneratedAlways parses GENERATED ALWAYS AS { ROW | TRANSACTION_ID | SEQUENCE_NUMBER } { START | END }.
//
//	GENERATED ALWAYS AS { ROW | TRANSACTION_ID | SEQUENCE_NUMBER } { START | END } [ HIDDEN ]
func (p *Parser) parseGeneratedAlways() (*nodes.GeneratedAlwaysSpec, error) {
	loc := p.pos()
	p.advance() // GENERATED

	spec := &nodes.GeneratedAlwaysSpec{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// ALWAYS AS { ROW | TRANSACTION_ID | SEQUENCE_NUMBER } { START | END }
	// (generatedAlwaysClause, TSql160.g:29325), every word required.
	if _, err := p.expect(kwALWAYS); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	switch {
	case p.cur.Type == kwROW:
		spec.Kind = "ROW"
	case p.isValidOption(ledgerColumnKindValues):
		spec.Kind = strings.ToUpper(p.cur.Str)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	p.advance()
	switch {
	case p.cur.Type == kwEND:
		spec.StartEnd = "END"
	case p.isValidOption(ledgerStartEndValues):
		spec.StartEnd = strings.ToUpper(p.cur.Str)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	p.advance()

	spec.Loc.End = p.prevEnd()
	return spec, nil
}

// parseIdentitySpec parses IDENTITY [ ( seed , increment ) ]
// (identityConstraint, TSql160.g:29491): both values or neither, each a
// decimal number with an optional sign (seedIncrement, TSql160.g:33315).
func (p *Parser) parseIdentitySpec() (*nodes.IdentitySpec, error) {
	loc := p.pos()
	p.advance() // consume IDENTITY

	spec := &nodes.IdentitySpec{Loc: nodes.Loc{Start: loc, End: -1}}

	if p.cur.Type == '(' {
		p.advance()
		// Completion: inside IDENTITY( → numeric
		if p.collectMode() {
			p.addRuleCandidate("numeric")
			return nil, errCollecting
		}
		var err error
		if spec.Seed, err = p.sequenceParseNumber(); err != nil {
			return nil, err
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		if spec.Increment, err = p.sequenceParseNumber(); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	spec.Loc.End = p.prevEnd()
	return spec, nil
}

// parseColumnConstraint parses CONSTRAINT name followed by constraint type. A
// table variable's, a table type's and a function's table name no constraint
// (ThrowSyntaxErrorIfNotCreateAlterTable; Msg 156, measured, compat.tsv).
func (p *Parser) parseColumnConstraint() (*nodes.ConstraintDef, error) {
	if p.tableBody == tableVariableBody || p.tableBody == createTypeBody {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // consume CONSTRAINT
	name, ok := p.parseIdentifier()
	if !ok {
		return nil, p.unexpectedToken()
	}
	constraint, err := p.parseInlineConstraint(name)
	if err == nil && constraint == nil && p.cur.Type != kwNOT && p.cur.Type != kwNULL {
		// The name of a NOT NULL or a NULL, which the caller reads; before
		// anything else it names nothing (measured, compat.tsv).
		return nil, p.syntaxErrorAtCur()
	}
	return constraint, err
}

// parseInlineConstraint parses a constraint type (PRIMARY KEY, UNIQUE, CHECK, DEFAULT, REFERENCES).
//
// BNF: mssql/parser/bnf/create-table-transact-sql.bnf
//
//	<column_constraint> ::=
//	[ CONSTRAINT constraint_name ]
//	{
//	   { PRIMARY KEY | UNIQUE }
//	        [ CLUSTERED | NONCLUSTERED ]
//	        [ WITH FILLFACTOR = fillfactor | WITH ( <index_option> [ ,...n ] ) ]
//	        [ ON { partition_scheme_name ( partition_column_name )
//	            | filegroup | "default" } ]
//	  | [ FOREIGN KEY ]
//	        REFERENCES [ schema_name. ] referenced_table_name [ ( ref_column ) ]
//	        [ ON DELETE { NO ACTION | CASCADE | SET NULL | SET DEFAULT } ]
//	        [ ON UPDATE { NO ACTION | CASCADE | SET NULL | SET DEFAULT } ]
//	        [ NOT FOR REPLICATION ]
//	  | CHECK [ NOT FOR REPLICATION ] ( logical_expression )
//	}
func (p *Parser) parseInlineConstraint(name string) (*nodes.ConstraintDef, error) {
	loc := p.pos()
	cd := &nodes.ConstraintDef{
		Name: name,
		Loc:  nodes.Loc{Start: loc, End: -1},
	}

	switch p.cur.Type {
	case kwPRIMARY:
		p.advance() // PRIMARY
		if _, err := p.expect(kwKEY); err != nil {
			return nil, err
		}
		cd.Type = nodes.ConstraintPrimaryKey
		if err := p.parseKeyBody(cd); err != nil {
			return nil, err
		}
	case kwUNIQUE:
		p.advance()
		cd.Type = nodes.ConstraintUnique
		if err := p.parseKeyBody(cd); err != nil {
			return nil, err
		}
	case kwCHECK:
		p.advance()
		cd.Type = nodes.ConstraintCheck
		// [ NOT FOR REPLICATION ]
		if p.cur.Type == kwNOT && p.peekNext().Type == kwFOR {
			if err := p.parseNotForReplication(); err != nil {
				return nil, err
			}
			cd.NotForReplication = true
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		// A CHECK constraint's expression is a search condition.
		p.enterSearchCondition()
		var exprErr error
		cd.Expr, exprErr = p.parseExpr()
		p.leaveSearchCondition()
		if exprErr != nil {
			return nil, exprErr
		}
		if cd.Expr == nil {
			return nil, p.unexpectedToken()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	case kwDEFAULT:
		p.advance()
		cd.Type = nodes.ConstraintDefault
		var exprErr error
		cd.Expr, exprErr = p.parseExpr()
		if exprErr != nil {
			return nil, exprErr
		}
		if cd.Expr == nil {
			return nil, p.unexpectedToken()
		}
		cd.WithValues = p.tableBody == alterTableAddBody && p.parseWithValues()
	case kwFOREIGN, kwREFERENCES:
		// foreignKeyColumnConstraint (TSql160.g:29998): [ FOREIGN KEY
		// [ ( column [ ,...n ] ) ] ] REFERENCES ..., in CREATE and ALTER TABLE
		// only (ThrowSyntaxErrorIfNotCreateAlterTable): a table variable's,
		// a table type's and a function's table refuse it (measured,
		// compat.tsv).
		if p.tableBody == tableVariableBody || p.tableBody == createTypeBody {
			return nil, p.syntaxErrorAtCur()
		}
		cd.Type = nodes.ConstraintForeignKey
		if p.cur.Type == kwFOREIGN {
			p.advance() // FOREIGN
			if _, err := p.expect(kwKEY); err != nil {
				return nil, err
			}
			if p.cur.Type == '(' {
				var err error
				cd.Columns, err = p.parseParenIdentList()
				if err != nil {
					return nil, err
				}
			}
			if p.cur.Type != kwREFERENCES {
				return nil, p.syntaxErrorAtCur()
			}
		}
		p.advance() // REFERENCES
		// Completion: after REFERENCES → table_ref
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, errCollecting
		}
		var refErr error
		cd.RefTable, refErr = p.parseTableRef()
		if refErr != nil {
			return nil, refErr
		}
		if cd.RefTable == nil {
			return nil, p.unexpectedToken()
		}
		if p.cur.Type == '(' {
			var pilErr error
			cd.RefColumns, pilErr = p.parseParenIdentList()
			if pilErr != nil {
				return nil, pilErr
			}
		}
		if err := p.parseReferentialActions(cd); err != nil {
			return nil, err
		}
		// [ NOT FOR REPLICATION ]
		if p.cur.Type == kwNOT && p.peekNext().Type == kwFOR {
			if err := p.parseNotForReplication(); err != nil {
				return nil, err
			}
			cd.NotForReplication = true
		}
	default:
		return nil, nil
	}

	cd.Loc.End = p.prevEnd()
	return cd, nil
}

// parseKeyBody parses a PRIMARY KEY or a UNIQUE after its keywords
// (uniqueConstraint, TSql160.g:29744), a column's and a table's alike:
//
//	[ CLUSTERED | NONCLUSTERED ] [ HASH ]
//	[ ( column [ ASC | DESC ] [ ,...n ] ) ]
//	[ WITH FILLFACTOR = n | WITH ( index_option [ ,...n ] ) ]
//	[ ON { partition_scheme ( column [ ,...n ] ) | filegroup | "default" } ]
//	[ FILESTREAM_ON { filegroup | partition_scheme | "NULL" } ]
//
// SQL Server takes the column list beside a column, as in ALTER TABLE a ADD x
// a UNIQUE (x), where the list names the key's columns, and takes a table's
// key without one, which fails when it runs (Msg 8135).
//
// A HASH key is nonclustered, a PRIMARY KEY by saying so (Msg 12317), sorts
// no column (Msg 10794) and has a WITH, of any option (Msg 10789) (measured,
// compat.tsv).
func (p *Parser) parseKeyBody(cd *nodes.ConstraintDef) error {
	p.parseClusteredOption(cd)
	hash := p.cur.Loc
	if p.tableWordIs("HASH") {
		if cd.Clustered == nil && cd.Type == nodes.ConstraintPrimaryKey || cd.Clustered != nil && *cd.Clustered {
			return p.newParseError(hash, "a hash key is nonclustered")
		}
		cd.Hash = true
		p.advance()
	}
	if p.cur.Type == '(' {
		var err error
		if cd.Columns, err = p.parseIndexColumnList(); err != nil {
			return err
		}
	}
	if cd.Hash {
		if err := p.unsortedColumnsError(cd.Columns); err != nil {
			return err
		}
		if p.cur.Type != kwWITH {
			return p.newParseError(hash, "a hash index needs its BUCKET_COUNT")
		}
	}
	return p.parseKeyStorage(cd)
}

// unsortedColumnsError refuses the ASC or DESC of a HASH index's column (Msg
// 10794), of a columnstore's (Msg 35302) and of its ORDER's (Msg 156).
func (p *Parser) unsortedColumnsError(columns *nodes.List) error {
	if columns == nil {
		return nil
	}
	for _, item := range columns.Items {
		if column, ok := item.(*nodes.IndexColumn); ok && column.SortDir != nodes.SortDefault {
			return p.newParseError(column.Loc.Start, "a hash or columnstore index sorts no column")
		}
	}
	return nil
}

// parseKeyOptions parses the WITH FILLFACTOR = n or WITH ( index_option
// [ ,...n ] ) of a PRIMARY KEY or a UNIQUE, the current token being the WITH.
// The first is a CREATE TYPE's only on a HASH key (Msg 155, measured,
// compat.tsv).
func (p *Parser) parseKeyOptions(cd *nodes.ConstraintDef) error {
	p.advance() // WITH
	rule := p.inlineIndexOptionRule(false, cd.Hash)
	var err error
	if p.cur.Type == '(' {
		cd.IndexOptions, err = p.indexOptionListRule(rule)
		return err
	}
	if p.cur.Type != kwFILLFACTOR || !rule.names["FILLFACTOR"] {
		return p.syntaxErrorAtCur()
	}
	p.advance()
	if _, err := p.expect('='); err != nil {
		return err
	}
	cd.Fillfactor, err = p.indexExpectFillfactor()
	return err
}

// parseKeyStorage parses what a PRIMARY KEY or UNIQUE constraint ends with
// (uniqueConstraintTailOpt, TSql160.g:29806). Without the ON, SQL Server takes
// no FILESTREAM_ON after WITH FILLFACTOR = n nor right after a column's
// CLUSTERED, and takes one after WITH ( ... ), a column list and NONCLUSTERED.
// A table type's key takes no ON (Msg 156) (measured, compat.tsv).
func (p *Parser) parseKeyStorage(cd *nodes.ConstraintDef) error {
	filestream := cd.Columns != nil || cd.Clustered == nil || !*cd.Clustered
	var err error
	if p.cur.Type == kwWITH {
		filestream = p.peekNext().Type == '('
		if err = p.parseKeyOptions(cd); err != nil {
			return err
		}
	}
	if p.cur.Type == kwON && p.tableBody != createTypeBody {
		if cd.OnFilegroup, err = p.parseOnFilegroup(); err != nil {
			return err
		}
		filestream = true
	}
	if p.cur.Type != kwFILESTREAM_ON || !filestream {
		return nil
	}
	p.advance()
	cd.FilestreamOn, err = p.indexFilegroup(false)
	return err
}

// parseOnFilegroup parses ON { partition_scheme ( column [ ,...n ] ) |
// filegroup | "default" } after a table, a key, an inline index or SELECT ...
// INTO's table, the current token being the ON. The name is a
// stringOrIdentifier (filegroupOrPartitionScheme, TSql160.g:17224), and not
// empty (Msg 1038): SQL Server takes UNIQUE (a) ON 'a' and ON a(b, c), and
// refuses a bare ON and ON PRIMARY (measured, compat.tsv).
func (p *Parser) parseOnFilegroup() (string, error) {
	p.advance() // consume ON
	name := p.cur.Str
	if name == "" || p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST && !p.isIdentLike() {
		return "", p.syntaxErrorAtCur()
	}
	p.advance()
	if p.cur.Type != '(' {
		return name, nil
	}
	list, err := p.parseParenIdentList()
	if err != nil {
		return "", err
	}
	var columns []string
	for _, item := range list.Items {
		columns = append(columns, item.(*nodes.String).Str)
	}
	return name + "(" + strings.Join(columns, ", ") + ")", nil
}

// parseTableConstraint parses a table-level constraint.
//
// BNF: mssql/parser/bnf/create-table-transact-sql.bnf
//
//	<table_constraint> ::=
//	[ CONSTRAINT constraint_name ]
//	{
//	    { PRIMARY KEY | UNIQUE }
//	        [ CLUSTERED | NONCLUSTERED ]
//	        ( column_name [ ASC | DESC ] [ ,...n ] )
//	        [ WITH FILLFACTOR = fillfactor | WITH ( <index_option> [ ,...n ] ) ]
//	        [ ON { partition_scheme_name (partition_column_name)
//	            | filegroup | "default" } ]
//	    | FOREIGN KEY
//	        ( column_name [ ,...n ] )
//	        REFERENCES referenced_table_name [ ( ref_column [ ,...n ] ) ]
//	        [ ON DELETE { NO ACTION | CASCADE | SET NULL | SET DEFAULT } ]
//	        [ ON UPDATE { NO ACTION | CASCADE | SET NULL | SET DEFAULT } ]
//	        [ NOT FOR REPLICATION ]
//	    | CHECK [ NOT FOR REPLICATION ] ( logical_expression )
//	    | DEFAULT constant_expression FOR column_name [ WITH VALUES ]
//	}
//
// The last is ALTER TABLE's (defaultTableConstraint, TSql160.g:29670): CREATE
// TABLE refuses it (Msg 102, measured, compat.tsv).
func (p *Parser) parseTableConstraint() (*nodes.ConstraintDef, error) {
	loc := p.pos()
	var name string

	if p.cur.Type == kwCONSTRAINT {
		p.advance()
		var ok bool
		if name, ok = p.parseIdentifier(); !ok {
			return nil, p.syntaxErrorAtCur()
		}
	}

	cd := &nodes.ConstraintDef{
		Name: name,
		Loc:  nodes.Loc{Start: loc, End: -1},
	}

	switch p.cur.Type {
	case kwPRIMARY:
		p.advance() // PRIMARY
		if _, err := p.expect(kwKEY); err != nil {
			return nil, err
		}
		cd.Type = nodes.ConstraintPrimaryKey
		if err := p.parseKeyBody(cd); err != nil {
			return nil, err
		}
	case kwUNIQUE:
		p.advance()
		cd.Type = nodes.ConstraintUnique
		if err := p.parseKeyBody(cd); err != nil {
			return nil, err
		}
	case kwCHECK:
		p.advance()
		cd.Type = nodes.ConstraintCheck
		// [ NOT FOR REPLICATION ]
		if p.cur.Type == kwNOT && p.peekNext().Type == kwFOR {
			if err := p.parseNotForReplication(); err != nil {
				return nil, err
			}
			cd.NotForReplication = true
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		// A CHECK constraint's expression is a search condition.
		p.enterSearchCondition()
		var exprErr error
		cd.Expr, exprErr = p.parseExpr()
		p.leaveSearchCondition()
		if exprErr != nil {
			return nil, exprErr
		}
		if cd.Expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	case kwFOREIGN:
		p.advance() // FOREIGN
		if _, err := p.expect(kwKEY); err != nil {
			return nil, err
		}
		cd.Type = nodes.ConstraintForeignKey
		// The column list may be left out (foreignConstraintColumnsOpt).
		if p.cur.Type == '(' {
			var err error
			cd.Columns, err = p.parseParenIdentList()
			if err != nil {
				return nil, err
			}
		}
		if _, ok := p.match(kwREFERENCES); !ok {
			return nil, p.syntaxErrorAtCur()
		}
		{
			if p.collectMode() {
				p.addRuleCandidate("table_ref")
				return nil, errCollecting
			}
			var refErr error
			cd.RefTable, refErr = p.parseTableRef()
			if refErr != nil {
				return nil, refErr
			}
			if cd.RefTable == nil {
				return nil, p.syntaxErrorAtCur()
			}
			if p.cur.Type == '(' {
				var pilErr error
				cd.RefColumns, pilErr = p.parseParenIdentList()
				if pilErr != nil {
					return nil, pilErr
				}
			}
			if err := p.parseReferentialActions(cd); err != nil {
				return nil, err
			}
		}
		// [ NOT FOR REPLICATION ]
		if p.cur.Type == kwNOT && p.peekNext().Type == kwFOR {
			if err := p.parseNotForReplication(); err != nil {
				return nil, err
			}
			cd.NotForReplication = true
		}
	case kwDEFAULT:
		if p.tableBody != alterTableAddBody {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		cd.Type = nodes.ConstraintDefault
		var exprErr error
		cd.Expr, exprErr = p.parseExpr()
		if exprErr != nil {
			return nil, exprErr
		}
		if cd.Expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		// FOR column [ WITH VALUES ] (defaultConstraint, TSql160.g)
		if _, err := p.expect(kwFOR); err != nil {
			return nil, err
		}
		colName, ok := p.parseIdentifier()
		if !ok {
			return nil, p.syntaxErrorAtCur()
		}
		cd.Columns = &nodes.List{Items: []nodes.Node{&nodes.String{Str: colName}}}
		cd.WithValues = p.parseWithValues()
	default:
		// Check for EDGE CONSTRAINT: CONSTRAINT name CONNECTION (...)
		if p.cur.Type == kwCONNECTION {
			cd.Type = nodes.ConstraintEdge
			var ecErr error
			cd.EdgeConnections, ecErr = p.parseEdgeConstraintConnections()
			if ecErr != nil {
				return nil, ecErr
			}
			// A graph connection takes ON DELETE { NO ACTION | CASCADE } and
			// nothing more: ON UPDATE, SET NULL, SET DEFAULT and a second ON
			// are Msg 156 (measured).
			if p.cur.Type == kwON {
				p.advance()
				if _, err := p.expect(kwDELETE); err != nil {
					return nil, err
				}
				switch {
				case p.cur.Type == kwNO:
					p.advance()
					if _, err := p.expect(kwACTION); err != nil {
						return nil, err
					}
					cd.OnDelete = nodes.RefActNoAction
				case p.cur.Type == kwCASCADE:
					p.advance()
					cd.OnDelete = nodes.RefActCascade
				default:
					return nil, p.syntaxErrorAtCur()
				}
			}
		} else {
			return nil, p.syntaxErrorAtCur()
		}
	}

	cd.Loc.End = p.prevEnd()
	return cd, nil
}

// parseEdgeConstraintConnections parses CONNECTION ( from_table TO to_table [, ...] ).
//
// Ref: https://learn.microsoft.com/en-us/sql/relational-databases/tables/graph-edge-constraints
//
//	CONNECTION ( from_table TO to_table [ , from_table TO to_table ... ] )
func (p *Parser) parseEdgeConstraintConnections() (*nodes.List, error) {
	p.advance() // consume CONNECTION

	var conns []nodes.Node
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	for {
		loc := p.pos()
		fromTable, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		if fromTable == nil {
			return nil, p.syntaxErrorAtCur()
		}
		if _, err := p.expect(kwTO); err != nil {
			return nil, err
		}
		toTable, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		if toTable == nil {
			return nil, p.syntaxErrorAtCur()
		}
		conn := &nodes.EdgeConnectionDef{
			FromTable: fromTable,
			ToTable:   toTable,
			Loc:       nodes.Loc{Start: loc, End: p.prevEnd()},
		}
		conns = append(conns, conn)
		if _, ok := p.match(','); !ok {
			break
		}
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: conns}, nil
}

// parseClusteredOption parses optional CLUSTERED/NONCLUSTERED.
func (p *Parser) parseClusteredOption(cd *nodes.ConstraintDef) {
	if p.cur.Type == kwCLUSTERED {
		p.advance()
		v := true
		cd.Clustered = &v
	} else if p.cur.Type == kwNONCLUSTERED {
		p.advance()
		v := false
		cd.Clustered = &v
	}
}

// parseReferentialActions parses ON DELETE/UPDATE actions.
func (p *Parser) parseReferentialActions(cd *nodes.ConstraintDef) error {
	for p.cur.Type == kwON {
		p.advance()
		if p.cur.Type == kwDELETE {
			p.advance()
			cd.OnDelete = p.parseRefAction()
			if cd.OnDelete == nodes.RefActNone {
				return p.syntaxErrorAtCur()
			}
		} else if p.cur.Type == kwUPDATE {
			p.advance()
			cd.OnUpdate = p.parseRefAction()
			if cd.OnUpdate == nodes.RefActNone {
				return p.syntaxErrorAtCur()
			}
		} else {
			// ON with neither DELETE nor UPDATE: SQL Server refuses it
			// (Msg 102), as it refuses an action word it does not know.
			return p.syntaxErrorAtCur()
		}
	}
	return nil
}

// parseRefAction parses a referential action (CASCADE, SET NULL, SET DEFAULT, NO ACTION).
func (p *Parser) parseRefAction() nodes.ReferentialAction {
	if _, ok := p.match(kwCASCADE); ok {
		return nodes.RefActCascade
	}
	if p.cur.Type == kwSET {
		p.advance()
		if _, ok := p.match(kwNULL); ok {
			return nodes.RefActSetNull
		}
		if _, ok := p.match(kwDEFAULT); ok {
			return nodes.RefActSetDefault
		}
	}
	// NO ACTION
	if p.cur.Type == kwNO {
		p.advance()
		if p.cur.Type == kwACTION {
			p.advance()
		}
		return nodes.RefActNoAction
	}
	return nodes.RefActNone
}

// parseInlineTableIndex parses an inline INDEX definition inside a CREATE
// TABLE body, in ALTER TABLE's ADD list, and in a table variable's, a table
// type's and a function's returned table (tableElement's
// inlineIndexTableDefinition, TSql160.g:28735).
//
// BNF: mssql/parser/bnf/create-table-transact-sql.bnf
//
//	<table_index> ::=
//	{
//	    INDEX index_name [ UNIQUE ] [ CLUSTERED | NONCLUSTERED ]
//	         ( column_name [ ASC | DESC ] [ ,...n ] )
//	    | INDEX index_name CLUSTERED COLUMNSTORE [ ORDER (column_name [ ,...n ] ) ]
//	    | INDEX index_name [ NONCLUSTERED ] COLUMNSTORE ( column_name [ ,...n ] )
//	    [ INCLUDE ( column_name [ ,...n ] ) ]
//	    [ WHERE <filter_predicate> ]
//	    [ WITH ( <index_option> [ ,...n ] ) ]
//	    [ ON { partition_scheme_name ( column_name )
//	         | filegroup_name | default } ]
//	    [ FILESTREAM_ON { filestream_filegroup_name | partition_scheme_name | "NULL" } ]
//	}
//
// What SQL Server refuses while it parses (its answers are in
// mssql/parser/testdata/compat.tsv): a name is required, a columnstore index
// that is not clustered takes a key list and a clustered one takes none
// (TSql160.g:28739's action), INCLUDE follows a key list, ON a filegroup, and
// a clustered index takes no filter (TSql160.g:17072's filterProhibited).
func (p *Parser) parseInlineTableIndex() (*nodes.InlineIndexDef, error) {
	return p.parseInlineIndex(false)
}

// parseInlineColumnIndex parses the INDEX a column definition may carry
// (inlineIndexColumnDefinition, TSql160.g:28800): the table index's form with
// the key list left out or given, and no COLUMNSTORE. DECLARE @t TABLE (a INT
// INDEX ix CLUSTERED) and CREATE TABLE a (a INT INDEX ix) parse (measured,
// compat.tsv).
func (p *Parser) parseInlineColumnIndex() (*nodes.InlineIndexDef, error) {
	return p.parseInlineIndex(true)
}

// parseInlineIndex parses a table's or, with column set, a column's INDEX.
// Either may name a HASH index, which is nonclustered (inlineIndexType,
// TSql160.g:28624): INDEX ix CLUSTERED HASH is refused. A clustered index
// takes no filter (Msg 1900) and no INCLUDE (Msg 10601), and a COLUMNSTORE no
// UNIQUE (Msg 35301) and no INCLUDE (Msg 35311). A table variable's and a table
// type's is no COLUMNSTORE (Msg 35310), and a table type's names no filegroup
// (Msg 156) (measured, compat.tsv).
func (p *Parser) parseInlineIndex(column bool) (*nodes.InlineIndexDef, error) {
	loc := p.pos()
	p.advance() // consume INDEX

	idx := &nodes.InlineIndexDef{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// index_name
	name, ok := p.parseIdentifier()
	if !ok {
		return nil, p.unexpectedToken()
	}
	idx.Name = name

	// [ UNIQUE ]
	if p.cur.Type == kwUNIQUE {
		idx.Unique = true
		p.advance()
	}

	// [ CLUSTERED | NONCLUSTERED ] [ HASH | COLUMNSTORE ]
	clustered := p.cur.Type == kwCLUSTERED
	if clustered || p.cur.Type == kwNONCLUSTERED {
		idx.Clustered = &clustered
		p.advance()
	}
	switch p.cur.Type {
	case kwHASH:
		if clustered {
			return nil, p.syntaxErrorAtCur()
		}
		idx.Hash = true
		p.advance()
	case kwCOLUMNSTORE:
		if column || idx.Unique || p.tableBody == tableVariableBody || p.tableBody == createTypeBody {
			return nil, p.syntaxErrorAtCur()
		}
		idx.Columnstore = true
		p.advance()
	}

	// ( column_name [ ASC | DESC ] [ ,...n ] ), which a nonclustered
	// columnstore index requires and a clustered one writes after ORDER.
	var err error
	list := p.cur.Type == '('
	if idx.Columnstore && clustered {
		if list = p.cur.Type == kwORDER; list {
			p.advance()
		}
	}
	if (list || idx.Columnstore && !clustered) && p.cur.Type != '(' {
		return nil, p.syntaxErrorAtCur()
	}
	if list {
		if idx.Columns, err = p.parseIndexColumnList(); err != nil {
			return nil, err
		}
	}
	if idx.Hash || idx.Columnstore {
		if err := p.unsortedColumnsError(idx.Columns); err != nil {
			return nil, err
		}
	}

	// [ INCLUDE ( column_name [ ,...n ] ) ]
	if p.cur.Type == kwINCLUDE {
		if idx.Columns == nil || clustered || idx.Columnstore {
			return nil, p.unexpectedToken()
		}
		p.advance()
		if p.cur.Type != '(' {
			return nil, p.unexpectedToken()
		}
		if idx.IncludeCols, err = p.parseParenIdentList(); err != nil {
			return nil, err
		}
	}

	// [ WHERE <filter_predicate> ]
	if p.cur.Type == kwWHERE {
		if clustered {
			return nil, p.newParseError(p.cur.Loc, "a clustered index takes no filter")
		}
		p.advance()
		if idx.WhereClause, err = p.indexFilterExpression(); err != nil {
			return nil, err
		}
	}

	// [ WITH ( <index_option> [ ,...n ] ) ], which a HASH index requires:
	// INDEX ix HASH (a) is refused, and INDEX ix HASH (a) WITH (FILLFACTOR =
	// 80) parses.
	if idx.Hash && p.cur.Type != kwWITH {
		return nil, p.syntaxErrorAtCur()
	}
	if p.cur.Type == kwWITH {
		p.advance()
		if idx.Options, err = p.indexOptionListRule(p.inlineIndexOptionRule(idx.Columnstore, idx.Hash)); err != nil {
			return nil, err
		}
	}

	// [ ON { partition_scheme_name ( column_name [ ,...n ] ) | filegroup_name | "default" } ]
	if p.cur.Type == kwON && p.tableBody != createTypeBody {
		if idx.OnFilegroup, err = p.parseOnFilegroup(); err != nil {
			return nil, err
		}
	}

	// [ FILESTREAM_ON { filestream_filegroup_name | partition_scheme_name | "NULL" } ]
	if p.cur.Type == kwFILESTREAM_ON {
		p.advance()
		if idx.FilestreamOn, err = p.indexFilegroup(false); err != nil {
			return nil, err
		}
	}

	idx.Loc.End = p.prevEnd()
	return idx, nil
}

// isCTAS detects whether the current token stream (after table name) represents
// a CREATE TABLE AS SELECT statement. This is called during lookahead and the
// caller will restore lexer state afterwards. The tableName parameter is unused
// but kept for signature consistency with the dispatch.
//
// CTAS patterns after table name:
//
//	WITH ( DISTRIBUTION = ... ) AS SELECT ...
//	( col_list ) WITH ( ... ) AS SELECT ...
//	( col_list ) AS SELECT ...
//	AS SELECT ...
func (p *Parser) isCTAS(_ *nodes.TableRef) bool {
	// Skip optional column list: ( col1, col2, ... )
	if p.cur.Type == '(' {
		depth := 1
		p.advance()
		for depth > 0 && p.cur.Type != tokEOF {
			if p.cur.Type == '(' {
				depth++
			} else if p.cur.Type == ')' {
				depth--
			}
			p.advance()
		}
	}

	// Check for WITH ( DISTRIBUTION = ... ) pattern (Synapse table options)
	if p.cur.Type == kwWITH && p.peekNext().Type == '(' {
		p.advance() // consume WITH
		depth := 1
		p.advance() // consume (
		for depth > 0 && p.cur.Type != tokEOF {
			if p.cur.Type == '(' {
				depth++
			} else if p.cur.Type == ')' {
				depth--
			}
			p.advance()
		}
	}

	// After optional column list and optional WITH, check for AS SELECT or AS WITH (CTE)
	if p.cur.Type == kwAS {
		next := p.peekNext()
		if next.Type == kwSELECT || next.Type == kwWITH || next.Type == '(' {
			return true
		}
	}
	return false
}

// parseCreateTableAsSelectStmt parses a CREATE TABLE AS SELECT (CTAS) statement
// for Azure Synapse Analytics / Analytics Platform System.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/statements/create-table-as-select-azure-sql-data-warehouse
//
//	CREATE TABLE { database_name.schema_name.table_name | schema_name.table_name | table_name }
//	    [ ( column_name [ ,...n ] ) ]
//	    WITH (
//	      <distribution_option>
//	      [ , <table_option> [ ,...n ] ]
//	    )
//	    AS <select_statement>
//	    OPTION <query_hint>
//
//	<distribution_option> ::=
//	    {
//	        DISTRIBUTION = HASH ( distribution_column_name [, ...n] )
//	      | DISTRIBUTION = ROUND_ROBIN
//	      | DISTRIBUTION = REPLICATE
//	    }
//
//	<table_option> ::=
//	    {
//	        CLUSTERED COLUMNSTORE INDEX
//	      | CLUSTERED COLUMNSTORE INDEX ORDER ( column [,...n] )
//	      | HEAP
//	      | CLUSTERED INDEX ( { index_column_name [ ASC | DESC ] } [ ,...n ] )
//	    }
//	    | PARTITION ( partition_column_name RANGE [ LEFT | RIGHT ]
//	        FOR VALUES ( [ boundary_value [,...n] ] ) )
func (p *Parser) parseCreateTableAsSelectStmt() (*nodes.CreateTableAsSelectStmt, error) {
	loc := p.pos()

	stmt := &nodes.CreateTableAsSelectStmt{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// Table name
	var err error
	stmt.Name, err = p.parseTableRef()
	if err != nil {
		return nil, err
	}

	// Optional column list: ( col1, col2, ... )
	columns := false
	if p.cur.Type == '(' {
		// Peek ahead to check if this is a simple column name list (CTAS)
		// or a column definition list (regular CREATE TABLE).
		// In CTAS, the paren list contains only identifiers separated by commas.
		stmt.Columns, err = p.parseParenIdentList()
		if err != nil {
			return nil, err
		}
		columns = true
	}

	// WITH ( distribution_option [, table_option ...] ), required when the
	// statement names its columns: ctasCreateTableStatement is
	// ( columnNameList )? withTableOptions As selectStatement, and the only
	// alternative that reaches AS without WITH writes no column list
	// (TSql160.g:523-535, 26575-26584).
	if columns && p.cur.Type != kwWITH {
		return nil, p.syntaxErrorAtCur()
	}
	if p.cur.Type == kwWITH {
		p.advance() // consume WITH
		stmt.Options, err = p.parseCTASWithOptions()
		if err != nil {
			return nil, err
		}
	}

	// AS <select_statement>
	if p.cur.Type == kwAS {
		p.advance() // consume AS
	}

	// Parse the SELECT statement
	stmt.Query, err = p.parseOwnSelect(p.parseSelectStmtWithCTE)
	if err != nil {
		return nil, err
	}

	// Optional OPTION ( query_hint )
	// This is already handled inside parseSelectStmt via parseOptionClause

	stmt.Loc.End = p.prevEnd()
	return stmt, nil
}

// parseCTASWithOptions parses the WITH ( ... ) clause for a CTAS statement.
// Options include DISTRIBUTION, CLUSTERED COLUMNSTORE INDEX, CLUSTERED INDEX,
// HEAP, and PARTITION.
func (p *Parser) parseCTASWithOptions() (*nodes.List, error) {
	if p.cur.Type != '(' {
		return nil, nil
	}
	p.advance() // consume (

	var items []nodes.Node
	for p.cur.Type != ')' && p.cur.Type != tokEOF {
		opt, err := p.parseCTASOption()
		if err != nil {
			return nil, err
		}
		if opt != nil {
			items = append(items, opt)
		}
		if _, ok := p.match(','); !ok {
			break
		}
	}
	closing := p.cur.Loc
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	// withTableOptions is one option at least (TSql160.g:26710-26723), so WITH ()
	// is refused at the parenthesis that closes the empty list.
	if len(items) == 0 {
		return nil, p.newParseError(closing, `syntax error at or near ")"`)
	}
	return &nodes.List{Items: items}, nil
}

// parseCTASOption parses a single CTAS WITH option.
func (p *Parser) parseCTASOption() (*nodes.TableOption, error) {
	loc := p.pos()

	// CLUSTERED COLUMNSTORE INDEX [ORDER (col, ...)]
	if p.cur.Type == kwCLUSTERED {
		next := p.peekNext()
		if next.Type == kwCOLUMNSTORE {
			p.advance() // consume CLUSTERED
			p.advance() // consume COLUMNSTORE
			if p.cur.Type == kwINDEX {
				p.advance() // consume INDEX
			}
			opt := &nodes.TableOption{
				Name: "CLUSTERED COLUMNSTORE INDEX",
				Loc:  nodes.Loc{Start: loc, End: -1},
			}
			// Optional ORDER (col, ...)
			if p.cur.Type == kwORDER {
				p.advance() // consume ORDER
				if p.cur.Type == '(' {
					var cols []string
					p.advance()
					for p.cur.Type != ')' && p.cur.Type != tokEOF {
						name, ok := p.parseIdentifier()
						if !ok {
							break
						}
						cols = append(cols, name)
						if _, ok := p.match(','); !ok {
							break
						}
					}
					p.expect(')')
					opt.Value = "ORDER(" + strings.Join(cols, ", ") + ")"
				}
			}
			opt.Loc.End = p.prevEnd()
			return opt, nil
		}
		// CLUSTERED INDEX ( col [ASC|DESC], ... )
		if next.Type == kwINDEX {
			p.advance() // consume CLUSTERED
			p.advance() // consume INDEX
			opt := &nodes.TableOption{
				Name: "CLUSTERED INDEX",
				Loc:  nodes.Loc{Start: loc, End: -1},
			}
			if p.cur.Type == '(' {
				p.advance()
				var parts []string
				for p.cur.Type != ')' && p.cur.Type != tokEOF {
					name, ok := p.parseIdentifier()
					if !ok {
						break
					}
					entry := name
					if p.cur.Type == kwASC {
						entry += " ASC"
						p.advance()
					} else if p.cur.Type == kwDESC {
						entry += " DESC"
						p.advance()
					}
					parts = append(parts, entry)
					if _, ok := p.match(','); !ok {
						break
					}
				}
				p.expect(')')
				opt.Value = strings.Join(parts, ", ")
			}
			opt.Loc.End = p.prevEnd()
			return opt, nil
		}
	}

	// HEAP
	if p.cur.Type == kwHEAP {
		p.advance()
		opt := &nodes.TableOption{
			Name: "HEAP",
			Loc:  nodes.Loc{Start: loc, End: -1},
		}
		opt.Loc.End = p.prevEnd()
		return opt, nil
	}

	// PARTITION ( col RANGE [LEFT|RIGHT] FOR VALUES ( ... ) )
	if p.cur.Type == kwPARTITION {
		p.advance() // consume PARTITION
		opt := &nodes.TableOption{
			Name: "PARTITION",
			Loc:  nodes.Loc{Start: loc, End: -1},
		}
		if p.cur.Type == '(' {
			p.advance()
			// partition_column_name
			colName, _ := p.parseIdentifier()
			opt.Value = colName

			// RANGE [LEFT|RIGHT]
			rangeDir := ""
			if p.cur.Type == kwRANGE {
				p.advance()
				if p.cur.Type == kwLEFT {
					rangeDir = "LEFT"
					p.advance()
				} else if p.cur.Type == kwRIGHT {
					rangeDir = "RIGHT"
					p.advance()
				}
			}
			if rangeDir != "" {
				opt.Value += " RANGE " + rangeDir
			} else {
				opt.Value += " RANGE"
			}

			// FOR VALUES ( value, ... )
			if p.cur.Type == kwFOR {
				p.advance() // consume FOR
				if p.cur.Type == kwVALUES {
					p.advance() // consume VALUES
				}
				if p.cur.Type == '(' {
					p.advance()
					var vals []string
					for p.cur.Type != ')' && p.cur.Type != tokEOF {
						// Boundary values can be integers, strings, dates, etc.
						val := p.cur.Str
						if p.cur.Type == tokICONST || p.cur.Type == tokFCONST {
							val = p.cur.Str
						} else if p.cur.Type == tokSCONST || p.cur.Type == tokNSCONST {
							val = "'" + p.cur.Str + "'"
						} else if p.cur.Type == '-' {
							p.advance()
							val = "-" + p.cur.Str
						}
						vals = append(vals, val)
						p.advance()
						if _, ok := p.match(','); !ok {
							break
						}
					}
					p.expect(')')
					opt.Value += " FOR VALUES(" + strings.Join(vals, ", ") + ")"
				}
			}
			p.expect(')')
		}
		opt.Loc.End = p.prevEnd()
		return opt, nil
	}

	// DISTRIBUTION = HASH(col [,...]) | ROUND_ROBIN | REPLICATE
	if p.cur.Type == kwDISTRIBUTION {
		p.advance() // consume DISTRIBUTION
		opt := &nodes.TableOption{
			Name: "DISTRIBUTION",
			Loc:  nodes.Loc{Start: loc, End: -1},
		}
		if p.cur.Type == '=' {
			p.advance()
		}
		if p.isValidOption(distributionTypeValues) {
			distType := strings.ToUpper(p.cur.Str)
			p.advance()
			if distType == "HASH" && p.cur.Type == '(' {
				p.advance()
				var cols []string
				for p.cur.Type != ')' && p.cur.Type != tokEOF {
					name, ok := p.parseIdentifier()
					if !ok {
						break
					}
					cols = append(cols, name)
					if _, ok := p.match(','); !ok {
						break
					}
				}
				p.expect(')')
				opt.Value = "HASH(" + strings.Join(cols, ", ") + ")"
			} else {
				opt.Value = distType
			}
		}
		opt.Loc.End = p.prevEnd()
		return opt, nil
	}

	// LOCATION = name | DATA_DELETION = { ON | OFF }, which CREATE TABLE does
	// not take elsewhere (locationOption, dataRetentionOption).
	if p.tableWordIn("LOCATION", "DATA_DELETION") != "" {
		opt := &nodes.TableOption{Loc: nodes.Loc{Start: loc, End: -1}}
		var err error
		if opt.Name, err = p.tableOptionName(nil, "LOCATION", "DATA_DELETION"); err != nil {
			return nil, err
		}
		if opt.Name == "DATA_DELETION" {
			opt.Value, err = p.tableExpectOnOff()
		} else if name, ok := p.parseIdentifier(); ok {
			opt.Value = name
		} else {
			err = p.syntaxErrorAtCur()
		}
		if err != nil {
			return nil, err
		}
		opt.Loc.End = p.prevEnd()
		return opt, nil
	}

	// The rest are CREATE TABLE's own (createTableOption, TSql160.g:26729).
	return p.parseTableOption(map[string]bool{}, true)
}

// parseParenIdentList parses (ident, ident, ...).
func (p *Parser) parseParenIdentList() (*nodes.List, error) {
	p.advance() // consume (
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		return nil, errCollecting
	}
	items, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, errCollecting
		}
		name, ok := p.parseIdentifier()
		if !ok {
			return nil, p.unexpectedToken()
		}
		return &nodes.String{Str: name}, nil
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: items}, nil
}

// parseWithValues parses the optional WITH VALUES after a DEFAULT and reports
// whether it is there.
func (p *Parser) parseWithValues() bool {
	if p.cur.Type != kwWITH || p.peekNext().Type != kwVALUES {
		return false
	}
	p.advance() // WITH
	p.advance() // VALUES
	return true
}

// parseNotForReplication consumes NOT FOR REPLICATION, the cursor on NOT.
// replicationClauseOpt (TSql160.g:29984) spells all three words, and SQL
// Server refuses CHECK NOT FOR (1 = 1) (measured, Msg 102).
func (p *Parser) parseNotForReplication() error {
	p.advance() // NOT
	p.advance() // FOR
	if p.cur.Type != kwREPLICATION {
		return p.syntaxErrorAtCur()
	}
	p.advance() // REPLICATION
	return nil
}
