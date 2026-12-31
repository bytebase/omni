package driver

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/doris/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// information_schema holds no table's key model (AGGREGATE, UNIQUE or
// DUPLICATE), DISTRIBUTED BY with its buckets, PROPERTIES, partitions or inline
// indexes, no materialized view's refresh and no routine's body, so a sync asks
// for each object's SHOW CREATE statement. What a table's or a view's states goes
// into fields of its own and the statement is dropped; a routine's is kept, since
// a routine is its text.

const (
	// A procedure's body is not in information_schema.routines
	// (ROUTINE_DEFINITION is empty); its name is, in upper case, as the
	// catalogue writes it. The statement from SHOW CREATE PROCEDURE carries the
	// spelling the procedure was created with.
	proceduresQuery = `SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME`

	// A database-scoped function is in no information_schema table either, and
	// SHOW CREATE FUNCTION needs the signature SHOW FULL FUNCTIONS states:
	// SHOW FUNCTIONS lists a name only.
	functionsQuery = `SHOW FULL FUNCTIONS FROM %s`

	// A global function belongs to the server, not to a database, and is
	// listed with its signature the same way.
	globalFunctionsQuery = `SHOW GLOBAL FULL FUNCTIONS`

	// A synchronous materialized view is an index on its base table, not a table
	// of its own, so neither information_schema nor mv_infos() lists it: the
	// table's own description names the indexes it carries.
	tableIndexesQuery = `DESC %s.%s ALL`
)

// statement is a SHOW CREATE query, and what takes the statement it states. The
// answer names the object first and states its statement second, except that a
// synchronous materialized view's names its table before both.
type statement struct {
	query  string
	column int
	set    func(stmt string) error
}

// syncDefinitions fills in what information_schema does not state of schema's
// tables, views and materialized views, and reads the synchronous materialized views of its tables,
// its functions, the global functions its definitions call, and its procedures.
func (d *Driver) syncDefinitions(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
	var statements []statement
	show := func(form, name string, set func(string) error) {
		statements = append(statements, statement{query: "SHOW CREATE " + form + " " + quoteBacktick(d.databaseName) + "." + quoteBacktick(name), column: 1, set: set})
	}
	for _, table := range schema.Tables {
		show("TABLE", table.Name, func(stmt string) error {
			err := setTableParts(table, stmt)
			if err != nil {
				table.Kind, table.Clauses, table.PartitionBy = "", nil, ""
			}
			return err
		})
	}
	for _, view := range schema.Views {
		show("VIEW", view.Name, func(stmt string) error { return setViewParts(view, stmt) })
	}
	for _, view := range schema.MaterializedViews {
		show("MATERIALIZED VIEW", view.Name, func(stmt string) error { return setMaterializedViewParts(view, stmt) })
	}
	procedures, err := d.getProcedureNames(ctx)
	if err != nil {
		return err
	}
	for _, name := range procedures {
		procedure := &metadatapb.ProcedureMetadata{Name: name}
		schema.Procedures = append(schema.Procedures, procedure)
		show("PROCEDURE", name, func(stmt string) error { procedure.Definition = stmt; return nil })
	}
	if err := d.readStatements(ctx, statements); err != nil {
		return err
	}
	if err := d.syncSyncMaterializedViews(ctx, schema.Tables); err != nil {
		return err
	}
	return d.syncFunctions(ctx, schema)
}

// readStatements runs each query and hands on the statement it states, without
// its terminating semicolon. A query the server answers no row for states none.
// An object whose statement omni's parser does not take keeps what
// information_schema states of it: the dump names it as one it cannot write, and
// the rest of the database syncs.
func (d *Driver) readStatements(ctx context.Context, statements []statement) error {
	queries := make([]string, len(statements))
	for i, s := range statements {
		queries[i] = s.query
	}
	return d.queryEach(ctx, queries, func(i int, rows *sql.Rows) error {
		values, err := readTextRows(rows)
		if err != nil || len(values) == 0 {
			return err
		}
		if len(values[0]) <= statements[i].column {
			return fmt.Errorf("%d columns, want the statement at %d", len(values[0]), statements[i].column)
		}
		err = statements[i].set(strings.TrimSuffix(strings.TrimSpace(values[0][statements[i].column]), ";"))
		if err != nil {
			slog.Warn("cannot read the statement of an object, no dump can write it", slog.String("query", queries[i]), slog.String("error", err.Error()))
		}
		return nil
	})
}

// syncSyncMaterializedViews reads the synchronous materialized views of tables,
// each as an index of its base table. The table is the one that reads them back:
// SHOW CREATE MATERIALIZED VIEW takes the view's name and its table.
func (d *Driver) syncSyncMaterializedViews(ctx context.Context, tables []*metadatapb.TableMetadata) error {
	queries := make([]string, len(tables))
	for i, table := range tables {
		queries[i] = fmt.Sprintf(tableIndexesQuery, quoteBacktick(d.databaseName), quoteBacktick(table.Name))
	}
	var statements []statement
	if err := d.queryEach(ctx, queries, func(i int, rows *sql.Rows) error {
		names, err := readIndexNames(rows)
		if err != nil {
			return err
		}
		table := tables[i]
		for _, name := range names {
			// The table's own index is the base index; every other one is a
			// synchronous materialized view, or a rollup, which is listed like
			// one and whose definition no statement states: TestDumpGaps records
			// the gap.
			if name == "" || strings.EqualFold(name, table.Name) {
				continue
			}
			statements = append(statements, statement{
				query:  "SHOW CREATE MATERIALIZED VIEW " + quoteBacktick(name) + " ON " + quoteBacktick(d.databaseName) + "." + quoteBacktick(table.Name),
				column: 2,
				set: func(stmt string) error {
					index := &metadatapb.IndexMetadata{Name: name, Type: deparse.SyncMaterializedViewType}
					table.Indexes = append(table.Indexes, index)
					return setSyncMaterializedViewParts(index, stmt)
				},
			})
		}
		return nil
	}); err != nil {
		return err
	}
	return d.readStatements(ctx, statements)
}

// syncFunctions reads the functions of the database and the global functions
// its definitions call. A view states a call to a function that is not built in
// qualified with the view's database, global or not (`db`.`gf`(1)), and the
// server resolves such a call that names no function of the database to the
// global function of the name, so the view does not replay on a server without
// it. An alias function states a call as it was written, unqualified, so the
// functions one calls are followed through its body.
func (d *Driver) syncFunctions(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
	// qualified holds the calls that name a function that is not built in, each
	// with the object that makes it; called holds every call.
	qualified, called := map[string]string{}, map[string]bool{}
	follow := func(what, stmt string) error {
		refs, err := deparse.DefinitionReferences(stmt, d.databaseName)
		if err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
		for _, name := range refs.Functions {
			name = strings.ToLower(name)
			if qualified[name] == "" {
				qualified[name] = what
			}
			called[name] = true
		}
		for _, name := range refs.UnqualifiedFunctions {
			called[strings.ToLower(name)] = true
		}
		return nil
	}
	for _, view := range schema.Views {
		if view.Definition == "" {
			continue
		}
		if err := follow(fmt.Sprintf("view %q", view.Name), view.Definition); err != nil {
			return err
		}
	}
	for _, view := range schema.MaterializedViews {
		if view.Definition == "" {
			continue
		}
		if err := follow(fmt.Sprintf("materialized view %q", view.Name), view.Definition); err != nil {
			return err
		}
	}
	// refused is the answer to a function catalogue the server refused to state:
	// an error if a definition calls a function that catalogue could hold, since a
	// dump of that definition would name a function the script never creates.
	refused := func(own map[string]bool, err error) error {
		for _, name := range slices.Sorted(maps.Keys(qualified)) {
			if !own[name] {
				return fmt.Errorf("%s calls function %q, which the server refused to state: %w", qualified[name], name, err)
			}
		}
		return nil
	}

	signatures, err := d.getSignatures(ctx, fmt.Sprintf(functionsQuery, quoteBacktick(d.databaseName)))
	if err != nil {
		// A kernel built without the PL/SQL grammar (SelectDB 4.0.12+, 4.1.8+ and
		// 5.0.5+, apache/doris#58700) refuses the function catalogue's statement
		// rather than answering it empty, and so does an account without its
		// privilege.
		if !probeRefused(ctx, "", err) {
			return err
		}
		return refused(nil, err)
	}
	own := make(map[string]bool, len(signatures))
	for _, signature := range signatures {
		own[functionSignatureName(signature)] = true
	}
	if err := d.appendFunctions(ctx, schema, "FUNCTION", signatures); err != nil {
		return err
	}
	for _, function := range schema.Functions {
		if err := follow("function "+function.Signature, function.Definition); err != nil {
			return err
		}
	}
	if len(called) == 0 {
		return nil
	}

	signatures, err = d.getSignatures(ctx, globalFunctionsQuery)
	if err != nil {
		if !probeRefused(ctx, "", err) {
			return err
		}
		return refused(own, err)
	}
	// A call resolves by name and argument types, so every signature of a called
	// name is read, and each may call more.
	for len(signatures) > 0 {
		var reached, rest []string
		for _, signature := range signatures {
			if name := functionSignatureName(signature); called[name] && !own[name] {
				reached = append(reached, signature)
			} else {
				rest = append(rest, signature)
			}
		}
		if len(reached) == 0 {
			break
		}
		at := len(schema.Functions)
		if err := d.appendFunctions(ctx, schema, "GLOBAL FUNCTION", reached); err != nil {
			return err
		}
		for _, function := range schema.Functions[at:] {
			if err := follow("global function "+function.Signature, function.Definition); err != nil {
				return err
			}
		}
		signatures = rest
	}
	return nil
}

// appendFunctions reads the functions of the signatures into schema.
func (d *Driver) appendFunctions(ctx context.Context, schema *metadatapb.SchemaMetadata, form string, signatures []string) error {
	var statements []statement
	for _, signature := range signatures {
		// A variadic function's definition does not replay: the catalogue states
		// the ellipsis against the last type (fv(int...)), Doris's parser refuses
		// that argument list, and the definition it states for the accepted form
		// (CREATE ALIAS FUNCTION fv(int...) ...) is refused when applied.
		// TestDumpGaps records the gap.
		if strings.Contains(signature, "...") {
			continue
		}
		name, _, _ := strings.Cut(signature, "(")
		function := &metadatapb.FunctionMetadata{Name: strings.TrimSpace(name), Signature: signature}
		schema.Functions = append(schema.Functions, function)
		statements = append(statements, statement{
			query:  "SHOW CREATE " + form + " " + signature,
			column: 1,
			set:    func(stmt string) error { function.Definition = stmt; return nil },
		})
	}
	return d.readStatements(ctx, statements)
}

// functionSignatureName returns the lower-case name a signature such as
// gf(int) states.
func functionSignatureName(signature string) string {
	name, _, _ := strings.Cut(signature, "(")
	return strings.ToLower(strings.TrimSpace(name))
}

// getSignatures returns the first column of a function listing, the signatures,
// in the order the server lists them. SHOW CREATE FUNCTION states a definition
// only for the session's database, which the connection selects.
func (d *Driver) getSignatures(ctx context.Context, query string) ([]string, error) {
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	values, err := readTextRows(rows)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	var signatures []string
	for _, row := range values {
		if row[0] != "" {
			signatures = append(signatures, row[0])
		}
	}
	return signatures, nil
}

// getProcedureNames returns the database's procedure names, sorted, and none
// when the server refuses their catalogue: no definition calls a procedure, so
// leaving them out leaves nothing dangling.
func (d *Driver) getProcedureNames(ctx context.Context) ([]string, error) {
	rows, err := d.db.QueryContext(ctx, proceduresQuery, d.databaseName)
	if err != nil {
		if probeRefused(ctx, "routines", err) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", proceduresQuery, err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// readIndexNames returns the first column of a description of a table's
// indexes: the index name, repeated for each column it holds.
func readIndexNames(rows *sql.Rows) ([]string, error) {
	values, err := readTextRows(rows)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, row := range values {
		if len(names) == 0 || names[len(names)-1] != row[0] {
			names = append(names, row[0])
		}
	}
	return names, nil
}

// readTextRows reads the rows of an answer as text, a NULL as "".
func readTextRows(rows *sql.Rows) ([][]string, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var values [][]string
	for rows.Next() {
		row := make([]sql.NullString, len(columns))
		dest := make([]any, len(columns))
		for i := range row {
			dest[i] = &row[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		text := make([]string, len(columns))
		for i := range row {
			text[i] = row[i].String
		}
		values = append(values, text)
	}
	return values, rows.Err()
}

// queryBatch is how many statements one request of queryEach holds.
const queryBatch = 1000

// queryEach runs queries, queryBatch to a request, since a sync asks about
// every object and a round trip for each takes minutes across regions. read
// takes the answer of queries[i].
func (d *Driver) queryEach(ctx context.Context, queries []string, read func(i int, rows *sql.Rows) error) error {
	done := 0
	for batch := range slices.Chunk(queries, queryBatch) {
		rows, err := d.db.QueryContext(ctx, strings.Join(batch, ";\n"))
		if err != nil {
			return fmt.Errorf("%s: %w", batch[0], err)
		}
		for i, query := range batch {
			if i > 0 && !rows.NextResultSet() {
				err = cmp.Or(rows.Err(), io.ErrUnexpectedEOF)
			} else if err = read(done, rows); err == nil {
				err = rows.Err()
			}
			if err != nil {
				_ = rows.Close()
				return fmt.Errorf("%s: %w", query, err)
			}
			done++
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}
	return nil
}

// The client error numbers of the refusals Doris states about a statement that
// reads a routine catalogue: 1044 is the database, 1142 the object it names and
// 1227 the operation, all SQLSTATE 42000.
const (
	errDatabaseAccessDenied = 1044
	errObjectAccessDenied   = 1142
	errOperationDenied      = 1227
)

// errUnknownError is the number Doris states everything it has no number of its
// own for with, and it does not distinguish the answers that matter here: a
// statement its parser refuses and a transient internal error, an overload or a
// timeout all arrive under it.
const errUnknownError = 1105

// probeRefused reports whether a catalogue probe (a routine catalogue for
// SyncDatabase, the account and role statements for SyncInstance) was refused rather
// than left unanswered, which is the one case a reader may take as an absent
// catalogue. Doris states three such refusals, and each is checked against the
// answer it actually gives:
//
//   - the parser refuses a statement the kernel's grammar does not have (a
//     kernel built without the PL/SQL grammar, apache/doris#58700), as
//     "errCode = 2, detailMessage = " followed by the parser's message and the
//     position it refused, under 1105;
//   - an account without the catalogue's privilege is refused it under 1044,
//     1142 or 1227;
//   - the relation the probe reads is not in information_schema, which Doris
//     states as "Table [<relation>] does not exist in database
//     [information_schema]" under 1105. relation names it; a probe that reads
//     no relation passes "".
//
// Every other 1105 — an internal error, an overload, a query timeout, a table
// the probe names and the server cannot find — states nothing about the
// catalogue, so it fails the sync rather than dropping every routine from it.
// So does a dead connection or an ended context.
func probeRefused(ctx context.Context, relation string, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	var mysqlErr *gomysql.MySQLError
	if !errors.As(err, &mysqlErr) {
		return false
	}
	switch mysqlErr.Number {
	case errDatabaseAccessDenied, errObjectAccessDenied, errOperationDenied:
		return true
	case errUnknownError:
		if relation != "" && strings.Contains(mysqlErr.Message, "Table ["+relation+"] does not exist in database [information_schema]") {
			return true
		}
		return parseRefusal(mysqlErr.Message)
	default:
		return false
	}
}

// parseRefusal reports whether a 1105 message is Doris's parser refusing the
// statement: the server's own envelope, "errCode = 2, detailMessage = ", then
// the parser's message and the position it stopped at, as in
// "errCode = 2, detailMessage = \nno viable alternative at input 'SHOW FULL
// FUNCTIONS'(line 1, pos 10)". No other 1105 carries a position, so no failure
// to answer is read as a refusal.
func parseRefusal(message string) bool {
	_, detail, ok := strings.Cut(message, "detailMessage = ")
	if !ok {
		return false
	}
	return strings.Contains(detail, "(line ") && strings.Contains(detail, ", pos ")
}
