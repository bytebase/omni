package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	oracleast "github.com/bytebase/omni/oracle/ast"
)

// ResolveOptions is the context ResolveQuerySpan resolves a statement in.
type ResolveOptions struct {
	// Instance names the connected instance to the catalog.
	Instance string
	// DefaultDatabase is the current schema, which unqualified names resolve
	// in.
	DefaultDatabase string
	Catalog         Catalog
}

// ResolveQuerySpan returns the lineage of a single statement. It returns a
// nil span for a statement with no SQL. A table or database missing from the
// catalog is reported on the span, not as an error.
func ResolveQuerySpan(statement string, opts ResolveOptions) (*analysis.ResolvedSpan, error) {
	span, _, err := resolveQuerySpan(statement, opts)
	return span, err
}

// resolveQuerySpan is ResolveQuerySpan, also returning the schema an ALTER
// SESSION SET CURRENT_SCHEMA switches the session to.
func resolveQuerySpan(statement string, opts ResolveOptions) (*analysis.ResolvedSpan, string, error) {
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.Instance, opts.Catalog)
	span, err := q.getQuerySpan(statement)
	return span, q.use, err
}

// currentSchema returns the schema an ALTER SESSION SET CURRENT_SCHEMA names,
// as Oracle folds it, and whether it is the only parameter the statement sets.
func currentSchema(stmt oracleast.StmtNode) (schema string, only bool) {
	alter, ok := stmt.(*oracleast.AlterSessionStmt)
	if !ok || alter.Action != "SET" || alter.SetParams == nil {
		return "", false
	}
	for _, item := range alter.SetParams.Items {
		param, ok := item.(*oracleast.SetParam)
		if !ok || !strings.EqualFold(param.Name, "CURRENT_SCHEMA") {
			continue
		}
		if ref, ok := param.Value.(*oracleast.ColumnRef); ok && ref.Table == "" && ref.Schema == "" {
			schema = ref.Column
		}
	}
	return schema, schema != "" && len(alter.SetParams.Items) == 1
}

// accessResource is a table a statement names.
type accessResource struct {
	Database string
	Table    string
	// LinkedServer is the database link the name goes through.
	LinkedServer string
	// Unqualified is set for a local name written without a schema, which
	// a public synonym may resolve.
	Unqualified bool
}

// synonymTable is a table read through a synonym, under the synonym's
// schema and name.
type synonymTable struct {
	spanTable
	database, name string
}

func (t *synonymTable) GetTableName() string    { return t.name }
func (t *synonymTable) GetDatabaseName() string { return t.database }
func (*synonymTable) GetSchemaName() string     { return "" }
func (*synonymTable) GetServerName() string     { return "" }

// maxSynonymChain bounds the synonyms one name resolves through; Oracle
// refuses a loop (ORA-01775).
const maxSynonymChain = 32

// resolveSynonym follows the synonym database.table of a local name that
// names no table or view, or, for an unqualified name, the public synonym of
// that name, to the object it stands for. ok is false when no synonym gives
// the name.
func (q *querySpanExtractor) resolveSynonym(database, table string, unqualified bool) (target accessResource, ok bool) {
	current := accessResource{Database: database, Table: table}
	for hop := 0; hop < maxSynonymChain; hop++ {
		db, err := q.getDatabaseMetadata(current.Database)
		if err != nil {
			return accessResource{}, false
		}
		if db != nil && db.HasSchema() && holdsTable(db, current.Table) {
			return current, hop > 0
		}
		if current, ok = q.synonymTarget(db, current.Table, hop == 0 && unqualified); !ok {
			return accessResource{}, false
		}
		if current.LinkedServer != "" {
			return current, true
		}
	}
	return accessResource{}, false
}

// synonymTarget returns the object the synonym name of db stands for, or, for
// an unqualified name db has no synonym of, the public synonym of that name.
func (q *querySpanExtractor) synonymTarget(db Database, name string, unqualified bool) (target accessResource, ok bool) {
	var synonym *metadata.SynonymMetadata
	if synonyms, ok := db.(SynonymDatabase); ok {
		synonym = synonyms.GetSynonym(name)
	}
	if synonym == nil && unqualified {
		if public, ok := q.publicSynonyms(); ok {
			synonym = public.GetPublicSynonym(name)
		}
	}
	if synonym.GetTargetName() == "" {
		return accessResource{}, false
	}
	return accessResource{Database: synonym.GetTargetSchema(), Table: synonym.GetTargetName(), LinkedServer: synonym.GetTargetDbLink()}, true
}

// publicSynonyms is the connected database, through which the instance's
// public synonyms are read.
func (q *querySpanExtractor) publicSynonyms() (SynonymDatabase, bool) {
	db, err := q.getDatabaseMetadata(q.defaultDatabase)
	if err != nil || db == nil {
		return nil, false
	}
	synonyms, ok := db.(SynonymDatabase)
	return synonyms, ok
}

// holdsTable reports whether db holds a table, view, materialized view or
// external table name.
func holdsTable(db Database, name string) bool {
	return db.GetTable(name) != nil ||
		db.GetView(name) != nil ||
		db.GetMaterializedView(name) != nil ||
		db.GetExternalTable(name) != nil
}

type querySpanExtractor struct {
	instance        string
	catalog         Catalog
	defaultDatabase string
	// use is the schema an ALTER SESSION SET CURRENT_SCHEMA switches the
	// session to.
	use string
	// linksAsWritten keeps the name of a synonym read through a database link,
	// as the span of any statement but a SELECT does.
	linksAsWritten bool

	ctes []*pseudoTable

	outerTableSources []spanTable
	tableSourcesFrom  []spanTable
	linkedDatabases   map[string]linkedDatabaseResolution

	// source is the original SQL text, used to slice expression names via Loc.
	source                   string
	topLevelTableSourcesFrom []spanTable

	// viewTables holds the user tables and views the views the statement
	// reads read in turn, as Oracle's plan and dependencies name them.
	viewTables analysis.ColumnSet

	// viewsRead holds the views and materialized views whose definitions led
	// to the query being resolved, each under its instance, schema and name.
	viewsRead map[string]bool

	// accessTables are the local tables the statement names, which a
	// condition's unresolved name is matched against.
	accessTables []accessResource
	// predicateColumns is shared with the extractors of nested queries.
	predicateColumns analysis.ColumnSet
	// ctePredicateColumns holds each WITH element's predicate columns until a
	// query reads the element.
	ctePredicateColumns map[*pseudoTable]analysis.ColumnSet
	// inCondition and outputInCondition hide an EXISTS subquery's output,
	// which decides nothing: inCondition within a condition of this query,
	// outputInCondition when this query's own output feeds a condition.
	inCondition       bool
	outputInCondition bool
	// selectItems is the select list HAVING and QUALIFY can name, and
	// outerSelectItems those of the enclosing queries, which only a name that
	// resolves nowhere is matched against.
	selectItems      []analysis.QuerySpanResult
	outerSelectItems []analysis.QuerySpanResult
}

func newQuerySpanExtractor(connectionDatabase, instance string, catalog Catalog) *querySpanExtractor {
	return &querySpanExtractor{
		defaultDatabase:     connectionDatabase,
		instance:            instance,
		catalog:             catalog,
		linkedDatabases:     make(map[string]linkedDatabaseResolution),
		viewTables:          make(analysis.ColumnSet),
		predicateColumns:    make(analysis.ColumnSet),
		ctePredicateColumns: make(map[*pseudoTable]analysis.ColumnSet),
	}
}

// linkedDatabaseResolution is what a database link resolved to; a nil meta means it
// resolved to nothing.
type linkedDatabaseResolution struct {
	instanceID   string
	databaseName string
	meta         Database
}

// getLinkedDatabaseMetadata resolves a database link once per (link, schema) for the
// statement; the access-table pass and the column pass both ask for the same links.
func (q *querySpanExtractor) getLinkedDatabaseMetadata(linkName string, schema string) (string, string, Database, error) {
	if q.catalog.GetLinkedDatabase == nil {
		return "", "", nil, nil
	}
	key := linkName + "\x00" + schema
	if r, ok := q.linkedDatabases[key]; ok {
		return r.instanceID, r.databaseName, r.meta, nil
	}
	linkedInstanceID, databaseName, meta, err := q.catalog.GetLinkedDatabase(q.instance, linkName, schema)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to get linked database metadata for schema: %s: %w", schema, err)
	}
	q.linkedDatabases[key] = linkedDatabaseResolution{instanceID: linkedInstanceID, databaseName: databaseName, meta: meta}
	return linkedInstanceID, databaseName, meta, nil
}

func (q *querySpanExtractor) getDatabaseMetadata(schema string) (Database, error) {
	if q.catalog.GetDatabase == nil {
		return nil, errors.New("the catalog cannot look databases up")
	}
	meta, err := q.catalog.GetDatabase(q.instance, schema)
	if err != nil {
		return nil, fmt.Errorf("failed to get database metadata for schema: %s: %w", schema, err)
	}
	return meta, nil
}

func (q *querySpanExtractor) existsTableMetadata(resource accessResource) bool {
	database := resource.Database
	if database == "" {
		database = q.defaultDatabase
	}
	meta, err := q.getDatabaseMetadata(database)
	if err != nil || meta == nil {
		return false
	}
	if !meta.HasSchema() {
		return false
	}
	return holdsTable(meta, resource.Table)
}

// isMixedQuery classifies the tables a statement reads. A linked table is a user table:
// a remote schema name says nothing about the connected instance's system schemas, and an
// info-schema verdict would skip the per-table check for it.
func isMixedQuery(local, linked []accessResource) (allSystem, mixed bool) {
	hasSystem, hasUser := false, len(linked) > 0
	for _, item := range local {
		if systemSchemaMap[item.Database] {
			hasSystem = true
		} else {
			hasUser = true
		}
	}

	if hasSystem && hasUser {
		return false, true
	}

	return !hasUser && hasSystem, false
}

var systemSchemaMap = map[string]bool{
	"ANONYMOUS":              true,
	"APPQOSSYS":              true,
	"AUDSYS":                 true,
	"CTXSYS":                 true,
	"DBSFWUSER":              true,
	"DBSNMP":                 true,
	"DGPDB_INT":              true,
	"DIP":                    true,
	"DVF":                    true,
	"DVSYS":                  true,
	"GGSYS":                  true,
	"GSMADMIN_INTERNAL":      true,
	"GSMCATUSER":             true,
	"GSMROOTUSER":            true,
	"GSMUSER":                true,
	"LBACSYS":                true,
	"MDDATA":                 true,
	"MDSYS":                  true,
	"OPS$ORACLE":             true,
	"ORACLE_OCM":             true,
	"OUTLN":                  true,
	"REMOTE_SCHEDULER_AGENT": true,
	"SYS":                    true,
	"SYS$UMF":                true,
	"SYSBACKUP":              true,
	"SYSDG":                  true,
	"SYSKM":                  true,
	"SYSRAC":                 true,
	"SYSTEM":                 true,
	"XDB":                    true,
	"XS$NULL":                true,
	"XS$$NULL":               true,
	"FLOWS_FILES":            true,
	"HR":                     true,
	"EXFSYS":                 true,
	"MGMT_VIEW":              true,
	"OLAPSYS":                true,
	"ORDDATA":                true,
	"ORDPLUGINS":             true,
	"ORDSYS":                 true,
	"OWBSYS":                 true,
	"OWBSYS_AUDIT":           true,
	"SCOTT":                  true,
	"SI_INFORMTN_SCHEMA":     true,
	"SPATIAL_CSW_ADMIN_USR":  true,
	"SPATIAL_WFS_ADMIN_USR":  true,
	"SYSMAN":                 true,
	"WMSYS":                  true,
	"OJVMSYS":                true,
}

func (q *querySpanExtractor) plsqlFindTableSchema(dbLink []string, schemaName, tableName string) (spanTable, error) {
	if len(dbLink) > 0 {
		linkName := strings.Join(dbLink, ".")
		linkedInstanceID, linkedDatabaseName, linkedMeta, err := q.getLinkedDatabaseMetadata(linkName, schemaName)
		if err != nil {
			return nil, fmt.Errorf("failed to get linked database metadata for: %s: %w", dbLink, err)
		}
		if linkedMeta == nil {
			return nil, &analysis.ResourceNotFoundError{
				DatabaseLink: &linkName,
			}
		}
		// Lineage carries the resolved database, as the access set does, so the masker
		// finds the policy of the database the link reaches rather than of "" for `t@link`.
		return q.findTableSchemaInMetadata(linkedInstanceID, linkName, linkedMeta, linkedDatabaseName, tableName)
	}

	dbMetadata, err := q.getDatabaseMetadata(schemaName)
	if err != nil {
		return nil, fmt.Errorf("failed to get database metadata for: %s: %w", schemaName, err)
	}
	if dbMetadata == nil {
		return nil, &analysis.ResourceNotFoundError{
			Database: &schemaName,
		}
	}

	return q.findTableSchemaInMetadata(q.instance, "", dbMetadata, schemaName, tableName)
}

func (q *querySpanExtractor) findTableSchemaInMetadata(instance, link string, dbMetadata Database, databaseName, tableName string) (spanTable, error) {
	if !dbMetadata.HasSchema() {
		return nil, &analysis.ResourceNotFoundError{
			Database: &databaseName,
		}
	}
	table := dbMetadata.GetTable(tableName)
	view := dbMetadata.GetView(tableName)
	materializedView := dbMetadata.GetMaterializedView(tableName)
	foreignTable := dbMetadata.GetExternalTable(tableName)
	if table == nil && view == nil && materializedView == nil && foreignTable == nil {
		return nil, &analysis.ResourceNotFoundError{
			Database: &databaseName,
			Table:    &tableName,
		}
	}

	if table != nil {
		var columns []string
		invisibleColumns := make(map[string]bool)
		for _, column := range table.GetColumns() {
			columns = append(columns, column.Name)
			if column.IsInvisible {
				invisibleColumns[column.Name] = true
			}
		}
		return &physicalTable{
			Server:           "",
			Database:         databaseName,
			Name:             table.Name,
			Columns:          columns,
			InvisibleColumns: invisibleColumns,
		}, nil
	}

	if foreignTable != nil {
		var columns []string
		for _, column := range foreignTable.GetColumns() {
			columns = append(columns, column.Name)
		}
		return &physicalTable{
			Server:   "",
			Database: databaseName,
			Name:     foreignTable.Name,
			Columns:  columns,
		}, nil
	}

	if view != nil {
		if view.Definition != "" {
			columns, err := q.getColumnsForView(instance, link, databaseName, view.Name, view.Definition)
			if err != nil {
				return nil, err
			}
			return &pseudoTable{
				Name:    view.Name,
				Columns: columns,
			}, nil
		}
		if len(view.GetColumns()) > 0 {
			var columns []string
			for _, column := range view.GetColumns() {
				columns = append(columns, column.Name)
			}
			return &physicalTable{
				Server:   "",
				Database: databaseName,
				Name:     view.Name,
				Columns:  columns,
			}, nil
		}
	}

	if materializedView != nil && materializedView.Definition != "" {
		_, query := MaterializedViewParts(materializedView)
		columns, err := q.getColumnsForMaterializedView(instance, databaseName, materializedView.Name, query)
		if err != nil {
			return nil, err
		}
		return &pseudoTable{
			Name:    materializedView.Name,
			Columns: columns,
		}, nil
	}
	return nil, nil
}

// enterView returns the extractor for the definition of a view or a
// materialized view, or an error when that definition is already being
// resolved: CREATE FORCE VIEW stores a view over one that does not exist yet,
// which may then be created over the first.
func (q *querySpanExtractor) enterView(instance, database, name string) (*querySpanExtractor, error) {
	key := instance + "\x00" + database + "\x00" + name
	if q.viewsRead[key] {
		return nil, fmt.Errorf("cyclic view reference detected while resolving %q", name)
	}
	newQ := newQuerySpanExtractor(database, instance, q.catalog)
	newQ.viewsRead = make(map[string]bool, len(q.viewsRead)+1)
	for read := range q.viewsRead {
		newQ.viewsRead[read] = true
	}
	newQ.viewsRead[key] = true
	return newQ, nil
}

// getColumnsForView resolves a view's columns from its definition and notes
// the user tables and views the definition reads in q.viewTables. What a
// view reached through the database link link reads is named through that
// link, on the instance it reaches.
func (q *querySpanExtractor) getColumnsForView(instance, link, defaultDatabase, name, definition string) ([]analysis.QuerySpanResult, error) {
	newQ, err := q.enterView(instance, defaultDatabase, name)
	if err != nil {
		return nil, err
	}
	span, err := newQ.getQuerySpan(definition)
	if err != nil {
		return nil, fmt.Errorf("failed to get query span for view definition: %s: %w", definition, err)
	}
	if span == nil {
		return nil, fmt.Errorf("the definition of view %q holds no query", name)
	}
	if span.NotFoundError != nil {
		return nil, span.NotFoundError
	}
	for _, read := range []analysis.ColumnSet{span.SourceColumns, span.TablesBehindViews} {
		for column := range read {
			if column.Server == "" {
				if systemSchemaMap[column.Database] {
					continue
				}
				if link != "" {
					column.Instance, column.Server = instance, link
				}
			}
			q.viewTables[column] = true
		}
	}
	return span.Results, nil
}

func (q *querySpanExtractor) getColumnsForMaterializedView(instance, defaultDatabase, name, definition string) ([]analysis.QuerySpanResult, error) {
	newQ, err := q.enterView(instance, defaultDatabase, name)
	if err != nil {
		return nil, err
	}
	span, err := newQ.getQuerySpan(definition)
	if err != nil {
		return nil, fmt.Errorf("failed to get query span for materialized view definition: %s: %w", definition, err)
	}
	if span == nil {
		return nil, fmt.Errorf("the definition of materialized view %q holds no query", name)
	}
	if span.NotFoundError != nil {
		return nil, span.NotFoundError
	}
	return span.Results, nil
}

func (q *querySpanExtractor) getQuerySpan(statement string) (*analysis.ResolvedSpan, error) {
	named, err := q.getAccess(statement)
	if err != nil || named == nil {
		return nil, err
	}
	if _, only := currentSchema(named.stmt); only {
		return &analysis.ResolvedSpan{Type: named.queryType, SourceColumns: analysis.ColumnSet{}, Results: []analysis.QuerySpanResult{}}, nil
	}
	accessTables, linkedTables := named.local, named.linked
	if named.queryType != analysis.Select {
		sourceColumns := make(analysis.ColumnSet)
		for _, resource := range accessTables {
			sourceColumns[analysis.ColumnResource{Database: resource.Database, Table: resource.Table}] = true
		}
		// A table through a database link, named or reached through a
		// synonym, is the statement's too.
		for _, resource := range linkedTables {
			column, err := q.linkedAccessColumn(resource)
			if err != nil {
				return nil, err
			}
			sourceColumns[column] = true
		}
		for _, resource := range named.linkedInto {
			column, _ := q.linkedAccessColumn(resource)
			sourceColumns[column] = true
		}
		return &analysis.ResolvedSpan{
			Type:             named.queryType,
			SourceColumns:    sourceColumns,
			Results:          []analysis.QuerySpanResult{},
			PredicateColumns: analysis.ColumnSet{},
		}, nil
	}

	columnSet := make(analysis.ColumnSet)
	for _, resource := range accessTables {
		if !q.existsTableMetadata(resource) {
			continue
		}
		columnSet[analysis.ColumnResource{
			Database: resource.Database,
			Table:    resource.Table,
		}] = true
	}
	for _, resource := range linkedTables {
		column, err := q.linkedAccessColumn(resource)
		if err != nil {
			return nil, err
		}
		columnSet[column] = true
	}
	selectStmt, ok := named.stmt.(*oracleast.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("expected SELECT statement, got %T", named.stmt)
	}
	q.accessTables = accessTables
	tableSource, err := q.extractSelect(selectStmt)
	if err != nil {
		var resourceNotFound *analysis.ResourceNotFoundError
		if errors.As(err, &resourceNotFound) {
			if len(columnSet) == 0 {
				columnSet[analysis.ColumnResource{
					Database: q.defaultDatabase,
				}] = true
			}
			return &analysis.ResolvedSpan{
				Type:              analysis.Select,
				SourceColumns:     columnSet,
				TablesBehindViews: q.tablesBehindViews(columnSet),
				Results:           []analysis.QuerySpanResult{},
				PredicateColumns:  q.predicateColumns,
				NotFoundError:     resourceNotFound,
			}, nil
		}
		return nil, err
	}
	var results []analysis.QuerySpanResult
	if tableSource != nil {
		results = tableSource.GetQuerySpanResult()
	}
	if resourceNotFound := q.findMissingAccessTable(named.stmt, accessTables); resourceNotFound != nil {
		if len(columnSet) == 0 {
			columnSet[analysis.ColumnResource{
				Database: q.defaultDatabase,
			}] = true
		}
		return &analysis.ResolvedSpan{
			Type:              analysis.Select,
			SourceColumns:     columnSet,
			TablesBehindViews: q.tablesBehindViews(columnSet),
			Results:           []analysis.QuerySpanResult{},
			PredicateColumns:  q.predicateColumns,
			NotFoundError:     resourceNotFound,
		}, nil
	}
	return &analysis.ResolvedSpan{
		Type:              analysis.Select,
		SourceColumns:     columnSet,
		TablesBehindViews: q.tablesBehindViews(columnSet),
		Results:           results,
		PredicateColumns:  q.predicateColumns,
	}, nil
}

// tablesBehindViews returns the tables and views the statement's views read,
// as Oracle's plan and dependencies name them, that named does not hold.
func (q *querySpanExtractor) tablesBehindViews(named analysis.ColumnSet) analysis.ColumnSet {
	out := make(analysis.ColumnSet, len(q.viewTables))
	for column := range q.viewTables {
		if !named[column] {
			out[column] = true
		}
	}
	return out
}

// queryType is the permission class of stmt. Every statement node the parser
// produces is named here, as TestQueryTypeNamesEveryStatement checks; the
// DDL-or-DML split for Oracle-specific statements follows Oracle's SQL
// Language Reference, which lists ANALYZE, AUDIT, COMMENT, FLASHBACK, GRANT,
// PURGE and RENAME as DDL.
func queryType(stmt oracleast.StmtNode, allSystem bool) analysis.QueryType {
	if stmt == nil {
		return analysis.QueryTypeUnknown
	}
	switch stmt.(type) {
	case *oracleast.ExplainPlanStmt:
		return analysis.Explain
	case *oracleast.AlterSessionStmt:
		// QuerySpans follows the schema CURRENT_SCHEMA switches to; any other
		// session parameter is configuration.
		if _, only := currentSchema(stmt); only {
			return analysis.Select
		}
		return analysis.DDL
	case *oracleast.SelectStmt:
		// A function or procedure the WITH clause declares can write through
		// PRAGMA AUTONOMOUS_TRANSACTION or EXECUTE IMMEDIATE, as ValidateQuery
		// also refuses.
		if declaresPLSQL(stmt) {
			return analysis.DML
		}
		if allSystem {
			return analysis.SelectInfoSchema
		}
		return analysis.Select
	case *oracleast.InsertStmt, *oracleast.UpdateStmt, *oracleast.DeleteStmt, *oracleast.MergeStmt,
		*oracleast.CallStmt, *oracleast.LockTableStmt,
		*oracleast.CommitStmt, *oracleast.RollbackStmt, *oracleast.SavepointStmt,
		*oracleast.SetTransactionStmt, *oracleast.SetConstraintsStmt:
		return analysis.DML
	case *oracleast.PLSQLBlock, *oracleast.PLSQLLabeledStatement, *oracleast.PLSQLIf,
		*oracleast.PLSQLLoop, *oracleast.PLSQLReturn, *oracleast.PLSQLGoto,
		*oracleast.PLSQLAssign, *oracleast.PLSQLRaise, *oracleast.PLSQLNull,
		*oracleast.PLSQLExecImmediate, *oracleast.PLSQLOpen, *oracleast.PLSQLFetch,
		*oracleast.PLSQLClose, *oracleast.PLSQLForall, *oracleast.PLSQLExit,
		*oracleast.PLSQLContinue, *oracleast.PLSQLPipeRow, *oracleast.PLSQLPragma,
		*oracleast.PLSQLCase, *oracleast.PLSQLCall:
		// PL/SQL runs code whose effect the statement does not show.
		return analysis.DML
	case *oracleast.CreateTableStmt, *oracleast.AlterTableStmt, *oracleast.DropStmt,
		*oracleast.CreateIndexStmt, *oracleast.CreateViewStmt,
		*oracleast.CreateSequenceStmt, *oracleast.CreateSynonymStmt,
		*oracleast.CreateDatabaseLinkStmt, *oracleast.CreateTypeStmt,
		*oracleast.CreatePackageStmt, *oracleast.CreateProcedureStmt,
		*oracleast.CreateFunctionStmt, *oracleast.CreateTriggerStmt,
		*oracleast.TruncateStmt,
		*oracleast.AlterSystemStmt, *oracleast.CreateUserStmt,
		*oracleast.AlterUserStmt, *oracleast.CreateRoleStmt,
		*oracleast.AlterRoleStmt, *oracleast.CreateProfileStmt,
		*oracleast.AlterProfileStmt, *oracleast.AlterResourceCostStmt,
		*oracleast.AdminDDLStmt, *oracleast.CreateSchemaStmt,
		*oracleast.AlterDatabaseLinkStmt, *oracleast.AlterSynonymStmt,
		*oracleast.AlterMaterializedViewStmt,
		*oracleast.CreateAuditPolicyStmt, *oracleast.AlterAuditPolicyStmt,
		*oracleast.DropAuditPolicyStmt, *oracleast.CreateTablespaceStmt,
		*oracleast.AlterTablespaceStmt, *oracleast.CreateTablespaceSetStmt,
		*oracleast.DropTablespaceStmt, *oracleast.CreateClusterStmt,
		*oracleast.CreateDimensionStmt, *oracleast.AlterClusterStmt,
		*oracleast.AlterDimensionStmt, *oracleast.CreateMaterializedZonemapStmt,
		*oracleast.AlterMaterializedZonemapStmt, *oracleast.CreateInmemoryJoinGroupStmt,
		*oracleast.AlterInmemoryJoinGroupStmt, *oracleast.AlterIndexStmt,
		*oracleast.AlterViewStmt, *oracleast.AlterSequenceStmt,
		*oracleast.AlterProcedureStmt, *oracleast.AlterFunctionStmt,
		*oracleast.AlterPackageStmt, *oracleast.AlterTriggerStmt,
		*oracleast.AlterTypeStmt, *oracleast.CreateIndextypeStmt,
		*oracleast.AlterIndextypeStmt, *oracleast.CreateOperatorStmt,
		*oracleast.AlterOperatorStmt, *oracleast.CreateMviewLogStmt,
		*oracleast.AlterMviewLogStmt, *oracleast.CreateAnalyticViewStmt,
		*oracleast.AlterAnalyticViewStmt, *oracleast.CreateJsonDualityViewStmt,
		*oracleast.AlterJsonDualityViewStmt, *oracleast.CreateAttributeDimensionStmt,
		*oracleast.AlterAttributeDimensionStmt, *oracleast.CreateHierarchyStmt,
		*oracleast.AlterHierarchyStmt, *oracleast.CreateDomainStmt,
		*oracleast.AlterDomainStmt, *oracleast.CreatePropertyGraphStmt,
		*oracleast.CreateVectorIndexStmt, *oracleast.CreateLockdownProfileStmt,
		*oracleast.AlterLockdownProfileStmt, *oracleast.CreateOutlineStmt,
		*oracleast.AlterOutlineStmt,
		*oracleast.GrantStmt, *oracleast.RevokeStmt, *oracleast.SetRoleStmt,
		*oracleast.CommentStmt, *oracleast.RenameStmt, *oracleast.AnalyzeStmt,
		*oracleast.AssociateStatisticsStmt, *oracleast.DisassociateStatisticsStmt,
		*oracleast.AuditStmt, *oracleast.NoauditStmt,
		*oracleast.FlashbackTableStmt, *oracleast.FlashbackDatabaseStmt,
		*oracleast.PurgeStmt:
		return analysis.DDL
	}
	return analysis.QueryTypeUnknown
}

// linkedAccessColumn authorizes the name as written, not looked up in connected-instance
// metadata, which would drop a remote table or keep a same-named local one as the wrong
// resource. A link that resolves to nothing yields Server set and Instance empty.
// resolveSynonyms replaces each local name a synonym gives by the object the
// synonym stands for, which may be through a database link: the statement
// reads that object, and the synonym holds no data of its own.
func (q *querySpanExtractor) resolveSynonyms(local, linked []accessResource) ([]accessResource, []accessResource) {
	seen := map[accessResource]bool{}
	for _, r := range linked {
		seen[r] = true
	}
	var resolved []accessResource
	for _, r := range local {
		if !q.existsTableMetadata(r) {
			if target, ok := q.resolveSynonym(r.Database, r.Table, r.Unqualified); ok {
				r = target
			}
		}
		r.Unqualified = false
		if seen[r] {
			continue
		}
		seen[r] = true
		if r.LinkedServer != "" {
			linked = append(linked, r)
			continue
		}
		resolved = append(resolved, r)
	}
	return resolved, linked
}

// linkedAccessColumn returns the table resource names through its database link,
// with the link alone when the catalog does not know what that reaches, also
// when it fails to look the link up.
func (q *querySpanExtractor) linkedAccessColumn(resource accessResource) (analysis.ColumnResource, error) {
	column := analysis.ColumnResource{
		Server:   resource.LinkedServer,
		Database: resource.Database,
		Table:    resource.Table,
	}
	linkedInstanceID, linkedDatabaseName, linkedMeta, err := q.getLinkedDatabaseMetadata(resource.LinkedServer, resource.Database)
	if err != nil || linkedMeta == nil || linkedInstanceID == "" || linkedDatabaseName == "" {
		return column, err
	}
	column.Instance = linkedInstanceID
	column.Database = linkedDatabaseName
	return column, nil
}

func (q *querySpanExtractor) findMissingAccessTable(stmt oracleast.StmtNode, accessTables []accessResource) *analysis.ResourceNotFoundError {
	cteNames := collectCTENames(stmt)
	for _, resource := range accessTables {
		if cteNames[resource.Table] || q.existsTableMetadata(resource) {
			continue
		}
		database := resource.Database
		if database == "" {
			database = q.defaultDatabase
		}
		table := resource.Table
		return &analysis.ResourceNotFoundError{
			Database: &database,
			Table:    &table,
		}
	}
	var missing *analysis.ResourceNotFoundError
	oracleast.Inspect(stmt, func(node oracleast.Node) bool {
		if missing != nil {
			return false
		}
		clause, ok := node.(*oracleast.SubAVClause)
		if !ok || clause.Using == nil || clause.Using.Name == "" {
			return true
		}
		database := q.databaseOf(clause.Using)
		if !q.existsTableMetadata(accessResource{Database: database, Table: clause.Using.Name}) {
			table := clause.Using.Name
			missing = &analysis.ResourceNotFoundError{
				Database: &database,
				Table:    &table,
			}
			return false
		}
		return true
	})
	return missing
}

func collectCTENames(stmt oracleast.StmtNode) map[string]bool {
	result := make(map[string]bool)
	oracleast.Inspect(stmt, func(node oracleast.Node) bool {
		cte, ok := node.(*oracleast.CTE)
		if ok {
			result[cte.Name] = true
		}
		return true
	})
	return result
}

// isDual reports whether a name is Oracle's DUAL pseudo-table: SYS.DUAL, "PUBLIC".DUAL,
// or an unqualified local DUAL. A schema may own a real table named DUAL, which a qualified
// name resolves to; an unqualified name through a link resolves in the link user's schema
// first, so it is a table there. The unqualified local case assumes the session schema
// owns no DUAL table, as the extractor always has.
func isDual(name *oracleast.ObjectName) bool {
	if name.Name != "DUAL" {
		return false
	}
	return (name.Schema == "" && name.DBLink == "") || name.Schema == "SYS" || name.Schema == "PUBLIC"
}

func dualTable() spanTable {
	return &pseudoTable{
		Name:    "DUAL",
		Columns: []analysis.QuerySpanResult{},
	}
}

// tableLink is the database link a table reference names, as Oracle identifies it. A
// connection qualifier is part of the name: `t@link@q` reaches the link LINK@Q, which omni
// splits between ObjectName.DBLink and TableRef.Dblink. TableRef.Dblink alone names no
// link: omni fills it for a link after a partition clause, which Oracle rejects (ORA-03048).
func tableLink(ref *oracleast.TableRef) string {
	if ref.Name == nil {
		return ""
	}
	if ref.Name.DBLink != "" && ref.Dblink != "" {
		return ref.Name.DBLink + "@" + ref.Dblink
	}
	return ref.Name.DBLink
}

// namedTable is the resource name stands for. A linked table keeps the schema as
// written; an unqualified one lives in the link user's schema, which the resolver
// supplies.
func namedTable(defaultDatabase string, name *oracleast.ObjectName, link string) accessResource {
	database := name.Schema
	if database == "" && link == "" {
		database = defaultDatabase
	}
	return accessResource{
		Database:     database,
		Table:        name.Name,
		LinkedServer: link,
		Unqualified:  name.Schema == "" && link == "",
	}
}

// collectIntoTables returns the tables stmt names beside those it queries and
// changes: the ones LOG ERRORS writes the failing rows to, and EXPLAIN PLAN the
// plan. A clause without INTO names none.
func collectIntoTables(defaultDatabase string, stmt oracleast.StmtNode) (local, linked []accessResource) {
	add := func(name *oracleast.ObjectName) {
		switch {
		case name == nil:
		case name.DBLink != "":
			linked = append(linked, namedTable(defaultDatabase, name, name.DBLink))
		default:
			local = append(local, namedTable(defaultDatabase, name, ""))
		}
	}
	oracleast.Inspect(stmt, func(node oracleast.Node) bool {
		switch node := node.(type) {
		case *oracleast.ErrorLogClause:
			add(node.Into)
		case *oracleast.ExplainPlanStmt:
			add(node.Into)
		default:
		}
		return true
	})
	return local, linked
}

// collectAccessTables returns the tables stmt queries and changes, here and
// through a database link.
func collectAccessTables(defaultDatabase string, stmt oracleast.StmtNode) (local, linked []accessResource) {
	seen := make(map[accessResource]bool)
	addResource := func(name *oracleast.ObjectName, link string) {
		if name == nil || isDual(name) {
			return
		}
		resource := namedTable(defaultDatabase, name, link)
		if seen[resource] {
			return
		}
		seen[resource] = true
		if link != "" {
			linked = append(linked, resource)
			return
		}
		local = append(local, resource)
	}
	addTarget := func(name *oracleast.ObjectName) {
		if name != nil {
			addResource(name, name.DBLink)
		}
	}
	// The WITH elements in scope, innermost last: an unqualified local name
	// one of them declares is the element, not a table.
	var ctes []map[string]bool
	isCTE := func(ref *oracleast.TableRef) bool {
		if ref.Name == nil || ref.Name.Schema != "" || tableLink(ref) != "" {
			return false
		}
		for _, names := range ctes {
			if names[ref.Name.Name] {
				return true
			}
		}
		return false
	}
	withNames := func(node oracleast.Node) map[string]bool {
		sel, ok := node.(*oracleast.SelectStmt)
		if !ok || sel.WithClause == nil {
			return nil
		}
		names := map[string]bool{}
		for _, item := range listItems(sel.WithClause.CTEs) {
			if cte, ok := item.(*oracleast.CTE); ok {
				names[cte.Name] = true
			}
		}
		return names
	}
	collect := func(node oracleast.Node) bool {
		switch node := node.(type) {
		case *oracleast.TableRef:
			if !isCTE(node) {
				addResource(node.Name, tableLink(node))
			}
		case *oracleast.ContainersExpr:
			addTarget(node.Name)
		// A derived analytic view, inline in a FROM clause or declared in a
		// WITH element, reads the persistent analytic view it names; DUAL is a
		// real object name there, not Oracle's pseudo-table.
		case *oracleast.SubAVClause:
			if node.Using != nil && node.Using.Name != "" {
				database := node.Using.Schema
				if database == "" {
					database = defaultDatabase
				}
				resource := accessResource{
					Database: database,
					Table:    node.Using.Name,
				}
				if !seen[resource] {
					seen[resource] = true
					local = append(local, resource)
				}
			}
		// A DML target is an ObjectName, not a TableRef, so it is named here.
		case *oracleast.InsertStmt:
			addTarget(node.Table)
		case *oracleast.InsertIntoClause:
			addTarget(node.Table)
		case *oracleast.UpdateStmt:
			addTarget(node.Table)
		case *oracleast.DeleteStmt:
			addTarget(node.Table)
		case *oracleast.MergeStmt:
			addTarget(node.Target)
		default:
		}
		return true
	}
	var visit func(root oracleast.Node)
	visit = func(root oracleast.Node) {
		oracleast.Inspect(root, func(node oracleast.Node) bool {
			if node != root {
				if names := withNames(node); names != nil {
					ctes = append(ctes, names)
					visit(node)
					ctes = ctes[:len(ctes)-1]
					return false
				}
			}
			// A function a WITH clause declares sees none of the elements.
			if with, ok := node.(*oracleast.WithClause); ok && with.PLSQLDeclarations != nil {
				outer := ctes
				ctes = nil
				visit(with.PLSQLDeclarations)
				ctes = outer
				if with.CTEs != nil {
					visit(with.CTEs)
				}
				return false
			}
			return collect(node)
		})
	}
	if names := withNames(stmt); names != nil {
		ctes = append(ctes, names)
	}
	visit(stmt)
	return local, linked
}

func (q *querySpanExtractor) clone() *querySpanExtractor {
	copyExtractor := *q
	copyExtractor.topLevelTableSourcesFrom = cloneTableSourceSlice(q.topLevelTableSourcesFrom)
	return &copyExtractor
}

func (q *querySpanExtractor) extractSelect(stmt *oracleast.SelectStmt) (spanTable, error) {
	if stmt == nil {
		return nil, nil
	}

	oldCTEs := q.ctes
	defer func() {
		q.ctes = oldCTEs
	}()
	if stmt.WithClause != nil {
		for _, node := range listItems(stmt.WithClause.CTEs) {
			cte, ok := node.(*oracleast.CTE)
			if !ok {
				continue
			}
			// A WITH element's conditions count only once a query reads it.
			readerPredicateColumns := q.predicateColumns
			q.predicateColumns = make(analysis.ColumnSet)
			table, err := q.extractCTE(cte)
			ctePredicateColumns := q.predicateColumns
			q.predicateColumns = readerPredicateColumns
			if err != nil {
				return nil, err
			}
			if table != nil {
				q.ctePredicateColumns[table] = ctePredicateColumns
			}
			q.ctes = append(q.ctes, table)
		}
	}

	if stmt.Op != 0 {
		return q.extractSetSelect(stmt)
	}
	// omni wraps a parenthesized query that ORDER BY or a row limit follows,
	// or a WITH clause precedes; the wrapper has no select list of its own.
	if stmt.Larg != nil {
		table, err := q.extractSelect(stmt.Larg)
		if err != nil {
			return nil, err
		}
		var outputs []analysis.QuerySpanResult
		if table != nil {
			outputs = table.GetQuerySpanResult()
		}
		q.collectTrailingClauses(stmt, outputs)
		return table, nil
	}
	if stmt.ModelClause != nil {
		source, err := q.extractModelSelect(stmt)
		if err != nil {
			return nil, err
		}
		return q.projectTransformedSelect(stmt, source)
	}

	oldFrom := q.tableSourcesFrom
	oldTopLevelFrom := q.topLevelTableSourcesFrom
	q.tableSourcesFrom = nil
	q.topLevelTableSourcesFrom = nil
	defer func() {
		q.tableSourcesFrom = oldFrom
		q.topLevelTableSourcesFrom = oldTopLevelFrom
	}()

	for _, node := range listItems(stmt.FromClause) {
		tableExpr, ok := node.(oracleast.TableExpr)
		if !ok {
			continue
		}
		tableSource, err := q.extractTableExpr(tableExpr)
		if err != nil {
			return nil, err
		}
		if tableSource != nil {
			q.tableSourcesFrom = append(q.tableSourcesFrom, tableSource)
			q.topLevelTableSourcesFrom = append(q.topLevelTableSourcesFrom, tableSource)
		}
	}

	results, err := q.extractTargetList(stmt.TargetList)
	if err != nil {
		return nil, err
	}
	q.collectSelectClauses(stmt, results)
	return &pseudoTable{
		Columns: results,
	}, nil
}

func (q *querySpanExtractor) projectTransformedSelect(stmt *oracleast.SelectStmt, source spanTable) (spanTable, error) {
	oldFrom := q.tableSourcesFrom
	oldTopLevelFrom := q.topLevelTableSourcesFrom
	q.tableSourcesFrom = nil
	q.topLevelTableSourcesFrom = nil
	if source != nil {
		q.tableSourcesFrom = append(q.tableSourcesFrom, source)
		q.topLevelTableSourcesFrom = append(q.topLevelTableSourcesFrom, source)
	}
	defer func() {
		q.tableSourcesFrom = oldFrom
		q.topLevelTableSourcesFrom = oldTopLevelFrom
	}()

	results, err := q.extractTargetList(stmt.TargetList)
	if err != nil {
		return nil, err
	}
	return &pseudoTable{Columns: results}, nil
}

func (q *querySpanExtractor) extractSetSelect(stmt *oracleast.SelectStmt) (spanTable, error) {
	left, err := q.extractSelect(setLeftSelect(stmt))
	if err != nil {
		return nil, err
	}
	right, err := q.extractSelect(stmt.Rarg)
	if err != nil {
		return nil, err
	}
	merged, err := mergeSetTableSources(left, right)
	if err != nil {
		return nil, err
	}
	if setChainFilters(stmt) && merged != nil {
		for _, result := range merged.GetQuerySpanResult() {
			mergeSourceColumnSetInto(q.predicateColumns, result.SourceColumns)
		}
	}
	return merged, nil
}

func mergeSetTableSources(left, right spanTable) (spanTable, error) {
	if left == nil {
		return right, nil
	}
	if right == nil {
		return left, nil
	}
	leftResults := left.GetQuerySpanResult()
	rightResults := right.GetQuerySpanResult()
	if len(leftResults) != len(rightResults) {
		return nil, fmt.Errorf("left and right query span result length mismatch: %d != %d", len(leftResults), len(rightResults))
	}
	result := make([]analysis.QuerySpanResult, 0, len(leftResults))
	for i, leftResult := range leftResults {
		sourceColumns, _ := mergeColumnSet(leftResult.SourceColumns, rightResults[i].SourceColumns)
		result = append(result, analysis.QuerySpanResult{
			Name:          leftResult.Name,
			SourceColumns: sourceColumns,
			IsPlainField:  leftResult.IsPlainField && rightResults[i].IsPlainField,
		})
	}
	return &pseudoTable{Columns: result}, nil
}

func (q *querySpanExtractor) extractCTE(cte *oracleast.CTE) (*pseudoTable, error) {
	if cte == nil {
		return nil, nil
	}
	name := cte.Name
	columnNames := stringList(cte.Columns)

	// A WITH subav_factoring_clause names a persistent analytic view, so its
	// element is that view's span under the element's name.
	if cte.SubAV != nil {
		tableSource, err := q.subAVTableSource(cte.SubAV)
		if err != nil {
			return nil, err
		}
		if tableSource == nil {
			return &pseudoTable{Name: name}, nil
		}
		columns := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
		applyColumnAliases(columns, columnNames)
		return &pseudoTable{Name: name, Columns: columns}, nil
	}

	selectStmt, ok := cte.Query.(*oracleast.SelectStmt)
	if ok && selectStmt.Op != 0 && len(columnNames) > 0 {
		initialSource, err := q.extractSelect(setLeftSelect(selectStmt))
		if err != nil {
			return nil, err
		}
		initial := cloneQuerySpanResults(initialSource.GetQuerySpanResult())
		applyColumnAliases(initial, columnNames)

		placeholder := &pseudoTable{Name: name, Columns: initial}
		q.ctes = append(q.ctes, placeholder)
		defer func() {
			q.ctes = q.ctes[:len(q.ctes)-1]
		}()

		columns := initial
		for range 16 {
			placeholder.Columns = columns
			rightSource, err := q.extractSelect(selectStmt.Rarg)
			if err != nil {
				return nil, err
			}
			mergedSource, err := mergeSetTableSources(&pseudoTable{Columns: initial}, rightSource)
			if err != nil {
				return nil, err
			}
			next := cloneQuerySpanResults(mergedSource.GetQuerySpanResult())
			applyColumnAliases(next, columnNames)
			if querySpanResultsEqual(columns, next) {
				columns = next
				break
			}
			columns = next
		}
		// The element's own set operation, which extractSetSelect does not see.
		if setChainFilters(selectStmt) {
			for _, column := range columns {
				mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
			}
		}
		return &pseudoTable{Name: name, Columns: columns}, nil
	}

	child := q.clone()
	tableSource, err := child.extractStmt(cte.Query)
	if err != nil {
		return nil, err
	}
	columns := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
	applyColumnAliases(columns, columnNames)
	return &pseudoTable{Name: name, Columns: columns}, nil
}

func (q *querySpanExtractor) extractStmt(stmt oracleast.StmtNode) (spanTable, error) {
	selectStmt, ok := stmt.(*oracleast.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("unsupported statement in query span extractor: %T", stmt)
	}
	return q.extractSelect(selectStmt)
}

func (q *querySpanExtractor) extractTargetList(list *oracleast.List) ([]analysis.QuerySpanResult, error) {
	if list == nil || list.Len() == 0 {
		return q.expandAsterisk("", "")
	}

	var results []analysis.QuerySpanResult
	for _, node := range listItems(list) {
		target, ok := node.(*oracleast.ResTarget)
		if !ok || target.Expr == nil {
			continue
		}
		if isStar(target.Expr) {
			expanded, err := q.expandAsterisk("", "")
			if err != nil {
				return nil, err
			}
			results = append(results, expanded...)
			continue
		}
		if ref, ok := target.Expr.(*oracleast.ColumnRef); ok && ref.Column == "*" {
			expanded, err := q.expandAsterisk(ref.Schema, ref.Table)
			if err != nil {
				return nil, err
			}
			results = append(results, expanded...)
			continue
		}

		name, sourceColumns, err := q.extractExpr(target.Expr)
		if err != nil {
			return nil, err
		}
		if target.Name != "" {
			name = target.Name
		}
		results = append(results, analysis.QuerySpanResult{
			Name:          name,
			SourceColumns: sourceColumns,
			IsPlainField:  q.isPlainColumn(target.Expr),
		})
	}
	return results, nil
}

// isPlainColumn reports whether expr, inside any parentheses, names a plain
// column of the query's sources.
func (q *querySpanExtractor) isPlainColumn(expr oracleast.ExprNode) bool {
	for {
		paren, ok := expr.(*oracleast.ParenExpr)
		if !ok {
			break
		}
		expr = paren.Expr
	}
	ref, ok := expr.(*oracleast.ColumnRef)
	if !ok || ref.Column == "*" {
		return false
	}
	for _, tableSource := range q.tableSourcesFrom {
		if field, ok := findField(tableSource, ref.Schema, ref.Table, ref.Column); ok {
			return field.IsPlainField
		}
	}
	for i := len(q.outerTableSources) - 1; i >= 0; i-- {
		if field, ok := findField(q.outerTableSources[i], ref.Schema, ref.Table, ref.Column); ok {
			return field.IsPlainField
		}
	}
	return false
}

func (q *querySpanExtractor) extractTableExpr(expr oracleast.TableExpr) (spanTable, error) {
	switch expr := expr.(type) {
	case *oracleast.TableRef:
		if expr.Name == nil {
			return nil, nil
		}
		if isDual(expr.Name) {
			return aliasTableSource(dualTable(), expr.Alias), nil
		}
		if expr.Flashback != nil {
			q.collectNestedQueryColumns(expr.Flashback)
		}
		if expr.Sample != nil {
			q.collectNestedQueryColumns(expr.Sample)
		}
		dbLink := tableLink(expr)
		database := expr.Name.Schema
		if database == "" && dbLink == "" {
			// An unqualified local name is a WITH element first; a
			// qualified one is always a schema object.
			for i := len(q.ctes) - 1; i >= 0; i-- {
				if q.ctes[i].Name == expr.Name.Name {
					mergeSourceColumnSetInto(q.predicateColumns, q.ctePredicateColumns[q.ctes[i]])
					return aliasTableSource(q.ctes[i], expr.Alias), nil
				}
			}
			database = q.defaultDatabase
		}
		tableSource, err := q.plsqlFindTableSchema(splitDBLink(dbLink), database, expr.Name.Name)
		var notFound *analysis.ResourceNotFoundError
		if dbLink == "" && errors.As(err, &notFound) && notFound.Table != nil {
			if target, ok := q.resolveSynonym(database, expr.Name.Name, expr.Name.Schema == ""); ok {
				tableSource, err = q.plsqlFindTableSchema(splitDBLink(target.LinkedServer), target.Database, target.Table)
				// The synonym's name qualifies its columns, as a table's
				// does, with or without its schema.
				if err == nil && tableSource != nil && (expr.Alias == nil || expr.Alias.Name == "") {
					return &synonymTable{spanTable: tableSource, database: database, name: expr.Name.Name}, nil
				}
			}
		}
		if err != nil {
			return nil, err
		}
		return aliasTableSource(tableSource, expr.Alias), nil
	case *oracleast.SubqueryRef:
		child := q.clone()
		tableSource, err := child.extractStmt(expr.Subquery)
		if err != nil {
			return nil, err
		}
		return aliasTableSource(tableSource, expr.Alias), nil
	case *oracleast.SubqueryExpr:
		child := q.clone()
		tableSource, err := child.extractStmt(expr.Subquery)
		if err != nil {
			return nil, err
		}
		return tableSource, nil
	case *oracleast.LateralRef:
		return q.extractLateral(expr.Subquery, expr.Alias)
	case *oracleast.JoinClause:
		left, err := q.extractTableExpr(expr.Left)
		if err != nil {
			return nil, err
		}
		if left != nil {
			q.tableSourcesFrom = append(q.tableSourcesFrom, left)
		}
		var right spanTable
		// APPLY's right operand sees the left one, as a LATERAL view does.
		if subquery, ok := expr.Right.(*oracleast.SubqueryRef); ok && (expr.Type == oracleast.JOIN_CROSS_APPLY || expr.Type == oracleast.JOIN_OUTER_APPLY) {
			right, err = q.extractLateral(subquery.Subquery, subquery.Alias)
		} else {
			right, err = q.extractTableExpr(expr.Right)
		}
		if err != nil {
			return nil, err
		}
		if right != nil {
			q.tableSourcesFrom = append(q.tableSourcesFrom, right)
		}
		q.collectConditionColumns(expr.On)
		for _, name := range joinedColumnNames(expr, left, right) {
			q.recordJoinedColumn(left, name)
			q.recordJoinedColumn(right, name)
		}
		merged, err := mergeJoinTableSource(expr, left, right)
		if err != nil {
			return nil, err
		}
		// An unqualified name of a USING or NATURAL join's column is the
		// merged column, whose values come from either side, so it resolves
		// before the operands' columns of the same name.
		if shared := joinedColumns(expr, left, right, merged); shared != nil {
			q.tableSourcesFrom = append([]spanTable{shared}, q.tableSourcesFrom...)
		}
		return merged, nil
	case *oracleast.XmlTableRef:
		return q.extractXMLTable(expr)
	case *oracleast.JsonTableRef:
		return q.extractJSONTable(expr)
	case *oracleast.ContainersExpr:
		if expr.Name == nil {
			return nil, nil
		}
		if isDual(expr.Name) {
			return aliasTableSource(dualTable(), expr.Alias), nil
		}
		database := expr.Name.Schema
		if database == "" {
			database = q.defaultDatabase
		}
		tableSource, err := q.plsqlFindTableSchema(nil, database, expr.Name.Name)
		if err != nil {
			return nil, err
		}
		return aliasTableSource(tableSource, expr.Alias), nil
	case *oracleast.InlineExternalTable:
		return extractInlineExternalTable(expr), nil
	case *oracleast.InlineAnalyticView:
		return q.extractInlineAnalyticView(expr)
	case *oracleast.TableCollectionExpr:
		return q.extractTableCollection(expr)
	case *oracleast.PivotClause:
		return q.extractPivot(expr)
	case *oracleast.UnpivotClause:
		return q.extractUnpivot(expr)
	case *oracleast.MatchRecognizeClause:
		return q.extractMatchRecognize(expr)
	default:
		return nil, fmt.Errorf("unsupported oracle table source: %T", expr)
	}
}

// extractLateral extracts an inline view that sees the FROM items before it.
func (q *querySpanExtractor) extractLateral(subquery oracleast.StmtNode, alias *oracleast.Alias) (spanTable, error) {
	child := q.clone()
	child.outerTableSources = append(cloneTableSourceSlice(child.outerTableSources), q.tableSourcesFrom...)
	tableSource, err := child.extractStmt(subquery)
	if err != nil {
		return nil, err
	}
	return aliasTableSource(tableSource, alias), nil
}

func (q *querySpanExtractor) extractPivot(pivot *oracleast.PivotClause) (spanTable, error) {
	if pivot == nil {
		return nil, nil
	}
	// Capture the FROM scope before extracting the source: a join source
	// appends its operands to tableSourcesFrom, and they must not leak past
	// this transform — the clause replaces them with its own output.
	oldFrom := q.tableSourcesFrom
	defer func() {
		q.tableSourcesFrom = oldFrom
	}()
	source, err := q.extractTableExpr(pivot.Source)
	if err != nil {
		return nil, err
	}
	// While deriving the transform's output, the scope is exactly the
	// extracted source: the clause's inputs resolve against it alone, never
	// against enclosing join operands or the source's own leaked operands
	// (a USING-merged column must attribute to both sides, not to the first
	// operand in the slice).
	q.tableSourcesFrom = nil
	if source != nil {
		q.tableSourcesFrom = []spanTable{source}
	}

	excluded := make(map[string]bool)
	pivotSources := make(analysis.ColumnSet)
	for _, expr := range exprList(pivot.ForColumns) {
		name, sourceColumns, err := q.extractExpr(expr)
		if err != nil {
			return nil, err
		}
		excluded[name] = true
		pivotSources, _ = mergeColumnSet(pivotSources, sourceColumns)
	}

	var aggregates []*oracleast.PivotAggregate
	for _, item := range listItems(pivot.Aggregates) {
		aggregate, ok := item.(*oracleast.PivotAggregate)
		if ok {
			aggregates = append(aggregates, aggregate)
		}
	}
	if pivot.InItems != nil {
		q.collectNestedQueryColumns(pivot.InItems)
	}
	var inItems []*oracleast.PivotInItem
	for _, item := range listItems(pivot.InItems) {
		inItem, ok := item.(*oracleast.PivotInItem)
		if ok {
			inItems = append(inItems, inItem)
		}
	}

	aggregateSources := make([]analysis.ColumnSet, len(aggregates))
	for i, aggregate := range aggregates {
		_, sourceColumns, err := q.extractExpr(aggregate.Expr)
		if err != nil {
			return nil, err
		}
		aggregateSources[i] = sourceColumns
		excludeColumnRefNames(excluded, aggregate.Expr)
		excludeSourceColumnNames(excluded, sourceColumns)
	}

	var results []analysis.QuerySpanResult
	if source != nil {
		for _, result := range source.GetQuerySpanResult() {
			if !excluded[result.Name] {
				results = append(results, cloneQuerySpanResult(result))
			}
		}
	}
	for _, inItem := range inItems {
		inName := pivotInItemName(q, inItem)
		for i, aggregate := range aggregates {
			sourceColumns, _ := mergeColumnSet(pivotSources, aggregateSources[i])
			results = append(results, analysis.QuerySpanResult{
				Name:          pivotColumnName(inName, aggregate.Alias, len(aggregates)),
				SourceColumns: sourceColumns,
				IsPlainField:  false,
			})
		}
	}
	return aliasTableSource(&pseudoTable{Columns: results}, pivot.Alias), nil
}

func (q *querySpanExtractor) extractUnpivot(unpivot *oracleast.UnpivotClause) (spanTable, error) {
	if unpivot == nil {
		return nil, nil
	}
	// Capture the FROM scope before extracting the source: a join source
	// appends its operands to tableSourcesFrom, and they must not leak past
	// this transform — the clause replaces them with its own output.
	oldFrom := q.tableSourcesFrom
	defer func() {
		q.tableSourcesFrom = oldFrom
	}()
	source, err := q.extractTableExpr(unpivot.Source)
	if err != nil {
		return nil, err
	}
	// While deriving the transform's output, the scope is exactly the
	// extracted source: the clause's inputs resolve against it alone, never
	// against enclosing join operands or the source's own leaked operands
	// (a USING-merged column must attribute to both sides, not to the first
	// operand in the slice).
	q.tableSourcesFrom = nil
	if source != nil {
		q.tableSourcesFrom = []spanTable{source}
	}

	valueColumns := exprList(unpivot.ValueColumns)
	inputSources := make([]analysis.ColumnSet, len(valueColumns))
	excluded := make(map[string]bool)
	for _, item := range listItems(unpivot.InputMappings) {
		mapping, ok := item.(*oracleast.UnpivotInItem)
		if !ok {
			continue
		}
		for i, input := range exprList(mapping.InputColumns) {
			name, sourceColumns, err := q.extractExpr(input)
			if err != nil {
				return nil, err
			}
			excluded[name] = true
			if i < len(inputSources) {
				inputSources[i], _ = mergeColumnSet(inputSources[i], sourceColumns)
			}
		}
	}

	// EXCLUDE NULLS, the default, drops a row whose input columns are all
	// null.
	if !unpivot.IncludeNulls {
		for _, sourceColumns := range inputSources {
			mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
		}
	}

	var results []analysis.QuerySpanResult
	if source != nil {
		for _, result := range source.GetQuerySpanResult() {
			if !excluded[result.Name] {
				results = append(results, cloneQuerySpanResult(result))
			}
		}
	}
	// Oracle puts the FOR column before the measure columns.
	if unpivot.PivotColumn != nil {
		name, _, err := q.extractExpr(unpivot.PivotColumn)
		if err != nil {
			return nil, err
		}
		results = append(results, analysis.QuerySpanResult{
			Name:          name,
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  false,
		})
	}
	for i, expr := range valueColumns {
		name, _, err := q.extractExpr(expr)
		if err != nil {
			return nil, err
		}
		results = append(results, analysis.QuerySpanResult{
			Name:          name,
			SourceColumns: inputSources[i],
			IsPlainField:  false,
		})
	}
	return aliasTableSource(&pseudoTable{Columns: results}, unpivot.Alias), nil
}

func (q *querySpanExtractor) extractModelSelect(stmt *oracleast.SelectStmt) (spanTable, error) {
	oldFrom := q.tableSourcesFrom
	oldTopLevelFrom := q.topLevelTableSourcesFrom
	q.tableSourcesFrom = nil
	q.topLevelTableSourcesFrom = nil
	defer func() {
		q.tableSourcesFrom = oldFrom
		q.topLevelTableSourcesFrom = oldTopLevelFrom
	}()

	for _, node := range listItems(stmt.FromClause) {
		tableExpr, ok := node.(oracleast.TableExpr)
		if !ok {
			continue
		}
		tableSource, err := q.extractTableExpr(tableExpr)
		if err != nil {
			return nil, err
		}
		if tableSource != nil {
			q.tableSourcesFrom = append(q.tableSourcesFrom, tableSource)
			q.topLevelTableSourcesFrom = append(q.topLevelTableSourcesFrom, tableSource)
		}
	}

	var results []analysis.QuerySpanResult
	if stmt.ModelClause != nil && stmt.ModelClause.MainModel != nil && stmt.ModelClause.MainModel.ColumnClauses != nil {
		columns := stmt.ModelClause.MainModel.ColumnClauses
		for _, list := range []*oracleast.List{columns.PartitionBy, columns.DimensionBy, columns.Measures} {
			if list == nil {
				continue
			}
			extracted, err := q.extractTargetList(list)
			if err != nil {
				return nil, err
			}
			// The model's rules assign cells, and can add rows, so no column
			// returns its stored values.
			for i := range extracted {
				extracted[i].IsPlainField = false
			}
			// RETURN UPDATED ROWS returns the rows whose cells a rule
			// assigns, which the rules pick by their dimension values.
			if list == columns.DimensionBy && strings.EqualFold(stmt.ModelClause.ReturnRows, "UPDATED") {
				for _, result := range extracted {
					mergeSourceColumnSetInto(q.predicateColumns, result.SourceColumns)
				}
			}
			results = append(results, extracted...)
		}
	}
	q.collectNestedQueryColumns(stmt.ModelClause)
	q.collectSelectClauses(stmt, nil)
	return &pseudoTable{Columns: results}, nil
}

func (*querySpanExtractor) extractTableCollection(ref *oracleast.TableCollectionExpr) (spanTable, error) {
	if ref == nil {
		return nil, nil
	}
	var columns []analysis.QuerySpanResult
	for _, name := range stringList(ref.ColumnAliases) {
		columns = append(columns, analysis.QuerySpanResult{
			Name:          name,
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  false,
		})
	}
	if len(columns) == 0 {
		return nil, fmt.Errorf("unsupported oracle table collection without column aliases")
	}
	return aliasTableSource(&pseudoTable{Columns: columns}, ref.Alias), nil
}

func (q *querySpanExtractor) extractMatchRecognize(ref *oracleast.MatchRecognizeClause) (spanTable, error) {
	if ref == nil {
		return nil, nil
	}
	// Capture the FROM scope before extracting the source: a join source
	// appends its operands to tableSourcesFrom, and they must not leak past
	// this transform — the clause replaces them with its own output.
	oldFrom := q.tableSourcesFrom
	defer func() {
		q.tableSourcesFrom = oldFrom
	}()
	source, err := q.extractTableExpr(ref.Source)
	if err != nil {
		return nil, err
	}
	// While deriving the transform's output, the scope is exactly the
	// extracted source: the clause's inputs resolve against it alone, never
	// against enclosing join operands or the source's own leaked operands
	// (a USING-merged column must attribute to both sides, not to the first
	// operand in the slice).
	q.tableSourcesFrom = nil
	if source != nil {
		q.tableSourcesFrom = []spanTable{source}
	}

	partitionResults, err := q.extractResultList(ref.PartitionBy)
	if err != nil {
		return nil, err
	}
	measureResults, err := q.extractMatchRecognizeMeasureList(ref.Measures)
	if err != nil {
		return nil, err
	}
	// The DEFINE conditions decide which rows match the pattern.
	for _, node := range listItems(ref.Definitions) {
		if definition, ok := node.(*oracleast.ResTarget); ok {
			q.collectMatchRecognizeCondition(definition.Expr)
		}
	}
	var results []analysis.QuerySpanResult
	if strings.HasPrefix(strings.ToUpper(ref.RowsPerMatch), "ALL ROWS PER MATCH") && source != nil {
		results = cloneQuerySpanResults(source.GetQuerySpanResult())
	} else {
		results = append(results, partitionResults...)
	}
	results = append(results, measureResults...)
	return aliasTableSource(&pseudoTable{Columns: results}, ref.Alias), nil
}

func (q *querySpanExtractor) extractResultList(list *oracleast.List) ([]analysis.QuerySpanResult, error) {
	return q.extractResultListWithSourceColumns(list, nil)
}

func (q *querySpanExtractor) extractMatchRecognizeMeasureList(list *oracleast.List) ([]analysis.QuerySpanResult, error) {
	return q.extractResultListWithSourceColumns(list, q.extractMatchRecognizeMeasureSourceColumns)
}

func (q *querySpanExtractor) extractResultListWithSourceColumns(list *oracleast.List, sourceColumnsExtractor func(oracleast.ExprNode) (analysis.ColumnSet, error)) ([]analysis.QuerySpanResult, error) {
	var results []analysis.QuerySpanResult
	for _, node := range listItems(list) {
		var expr oracleast.ExprNode
		name := ""
		switch node := node.(type) {
		case *oracleast.ResTarget:
			expr = node.Expr
			name = node.Name
		case oracleast.ExprNode:
			expr = node
		default:
			continue
		}
		if expr == nil {
			continue
		}

		extractedName, sourceColumns, err := q.extractExpr(expr)
		if err != nil {
			return nil, err
		}
		if sourceColumnsExtractor != nil {
			sourceColumns, err = sourceColumnsExtractor(expr)
			if err != nil {
				return nil, err
			}
		}
		if name == "" {
			name = extractedName
		}
		results = append(results, analysis.QuerySpanResult{
			Name:          name,
			SourceColumns: sourceColumns,
			IsPlainField:  false,
		})
	}
	return results, nil
}

func (q *querySpanExtractor) extractMatchRecognizeMeasureSourceColumns(expr oracleast.ExprNode) (analysis.ColumnSet, error) {
	return q.extractExprSourceColumnsWithResolver(expr, func(node *oracleast.ColumnRef) analysis.ColumnSet {
		sourceColumns := q.getFieldColumnSource(node.Schema, node.Table, node.Column)
		if len(sourceColumns) == 0 && node.Schema == "" && node.Table != "" {
			sourceColumns = q.getFieldColumnSource("", "", node.Column)
		}
		return sourceColumns
	})
}

func setLeftSelect(stmt *oracleast.SelectStmt) *oracleast.SelectStmt {
	if stmt == nil {
		return nil
	}
	if stmt.Larg != nil {
		return stmt.Larg
	}
	body := *stmt
	body.Op = 0
	body.SetAll = false
	body.Larg = nil
	body.Rarg = nil
	return &body
}

func mergeJoinTableSource(join *oracleast.JoinClause, left, right spanTable) (spanTable, error) {
	if left == nil {
		return right, nil
	}
	if right == nil {
		return left, nil
	}
	leftResults := left.GetQuerySpanResult()
	rightResults := right.GetQuerySpanResult()
	result := new(pseudoTable)

	leftIndex := make(map[string]int)
	rightIndex := make(map[string]int)
	for i, field := range leftResults {
		leftIndex[field.Name] = i
	}
	for i, field := range rightResults {
		rightIndex[field.Name] = i
	}

	if isNaturalJoin(join.Type) {
		for _, field := range leftResults {
			if rightIdx, ok := rightIndex[field.Name]; ok {
				field.SourceColumns, _ = mergeColumnSet(field.SourceColumns, rightResults[rightIdx].SourceColumns)
				field.IsPlainField = field.IsPlainField && rightResults[rightIdx].IsPlainField
			}
			result.Columns = append(result.Columns, field)
		}
		for _, field := range rightResults {
			if _, ok := leftIndex[field.Name]; !ok {
				result.Columns = append(result.Columns, field)
			}
		}
		return result, nil
	}

	if len(listItems(join.Using)) != 0 {
		usingMap := make(map[string]bool)
		for _, node := range listItems(join.Using) {
			switch node := node.(type) {
			case *oracleast.String:
				usingMap[node.Str] = true
			case *oracleast.ColumnRef:
				usingMap[node.Column] = true
			default:
			}
		}
		for _, field := range leftResults {
			if usingMap[field.Name] {
				if rightIdx, ok := rightIndex[field.Name]; ok {
					field.SourceColumns, _ = mergeColumnSet(field.SourceColumns, rightResults[rightIdx].SourceColumns)
					field.IsPlainField = field.IsPlainField && rightResults[rightIdx].IsPlainField
				}
			}
			result.Columns = append(result.Columns, field)
		}
		for _, field := range rightResults {
			if !usingMap[field.Name] {
				result.Columns = append(result.Columns, field)
			}
		}
		return result, nil
	}

	result.Columns = append(result.Columns, leftResults...)
	result.Columns = append(result.Columns, rightResults...)
	return result, nil
}

// joinedColumns returns the columns a USING or NATURAL join merges, as an
// unnamed source that a qualified name cannot reach, or nil for another join.
func joinedColumns(join *oracleast.JoinClause, left, right, merged spanTable) spanTable {
	if merged == nil {
		return nil
	}
	shared := map[string]bool{}
	for _, name := range joinedColumnNames(join, left, right) {
		shared[name] = true
	}
	var columns []analysis.QuerySpanResult
	for _, field := range merged.GetQuerySpanResult() {
		if shared[field.Name] {
			columns = append(columns, field)
			// A merged column comes first, and once.
			shared[field.Name] = false
		}
	}
	if len(columns) == 0 {
		return nil
	}
	return &pseudoTable{Columns: columns}
}

func isNaturalJoin(joinType oracleast.JoinType) bool {
	switch joinType {
	case oracleast.JOIN_NATURAL_INNER, oracleast.JOIN_NATURAL_LEFT, oracleast.JOIN_NATURAL_RIGHT, oracleast.JOIN_NATURAL_FULL:
		return true
	default:
		return false
	}
}

func (q *querySpanExtractor) extractExpr(expr oracleast.ExprNode) (string, analysis.ColumnSet, error) {
	if expr == nil {
		return "", analysis.ColumnSet{}, nil
	}

	switch expr := expr.(type) {
	case *oracleast.ColumnRef:
		if expr.Column == "*" {
			return "*", analysis.ColumnSet{}, nil
		}
		return expr.Column, q.getFieldColumnSource(expr.Schema, expr.Table, expr.Column), nil
	case *oracleast.Star:
		return "*", analysis.ColumnSet{}, nil
	case *oracleast.NumberLiteral:
		return q.exprName(expr.Loc, expr.Val), analysis.ColumnSet{}, nil
	case *oracleast.StringLiteral:
		return q.exprName(expr.Loc, expr.Val), analysis.ColumnSet{}, nil
	case *oracleast.NullLiteral:
		return q.exprName(expr.Loc, "NULL"), analysis.ColumnSet{}, nil
	case *oracleast.DateTimeLiteral:
		return q.exprName(expr.Loc, expr.TypeName+" "+expr.Val), analysis.ColumnSet{}, nil
	case *oracleast.SubqueryExpr:
		child := q.cloneForSubquery()
		tableSource, err := child.extractStmt(expr.Subquery)
		if err != nil {
			return "", nil, err
		}
		return q.exprName(expr.Loc, ""), mergeSourceColumnsFromResults(tableSource.GetQuerySpanResult()), nil
	case *oracleast.ExistsExpr:
		child := q.cloneForSubquery()
		tableSource, err := child.extractStmt(expr.Subquery)
		if err != nil {
			return "", nil, err
		}
		if q.inCondition || q.outputInCondition {
			// EXISTS reports whether a row comes back, not what the row holds.
			return q.exprName(expr.Loc, ""), analysis.ColumnSet{}, nil
		}
		return q.exprName(expr.Loc, ""), mergeSourceColumnsFromResults(tableSource.GetQuerySpanResult()), nil
	case *oracleast.CursorExpr:
		child := q.cloneForSubquery()
		tableSource, err := child.extractStmt(expr.Subquery)
		if err != nil {
			return "", nil, err
		}
		return q.exprName(expr.Loc, ""), mergeSourceColumnsFromResults(tableSource.GetQuerySpanResult()), nil
	default:
		name := q.exprName(getExprFullLoc(expr), "")
		sourceColumns, err := q.extractExprSourceColumns(expr)
		return name, sourceColumns, err
	}
}

func (q *querySpanExtractor) extractExprSourceColumns(expr oracleast.ExprNode) (analysis.ColumnSet, error) {
	return q.extractExprSourceColumnsWithResolver(expr, func(node *oracleast.ColumnRef) analysis.ColumnSet {
		return q.getFieldColumnSource(node.Schema, node.Table, node.Column)
	})
}

func (q *querySpanExtractor) extractExprSourceColumnsWithResolver(expr oracleast.ExprNode, resolveColumn func(*oracleast.ColumnRef) analysis.ColumnSet) (analysis.ColumnSet, error) {
	result := make(analysis.ColumnSet)
	var walkErr error
	oracleast.Inspect(expr, func(node oracleast.Node) bool {
		if walkErr != nil || node == nil {
			return false
		}
		switch node := node.(type) {
		case *oracleast.ColumnRef:
			if node.Column != "*" {
				result, _ = mergeColumnSet(result, resolveColumn(node))
			}
			return false
		case *oracleast.FuncCallExpr:
			return true
		case *oracleast.SubqueryExpr:
			child := q.cloneForSubquery()
			tableSource, err := child.extractStmt(node.Subquery)
			if err != nil {
				walkErr = err
				return false
			}
			result, _ = mergeColumnSet(result, mergeSourceColumnsFromResults(tableSource.GetQuerySpanResult()))
			return false
		case *oracleast.ExistsExpr:
			child := q.cloneForSubquery()
			tableSource, err := child.extractStmt(node.Subquery)
			if err != nil {
				walkErr = err
				return false
			}
			if !q.inCondition && !q.outputInCondition {
				result, _ = mergeColumnSet(result, mergeSourceColumnsFromResults(tableSource.GetQuerySpanResult()))
			}
			return false
		case *oracleast.CursorExpr:
			child := q.cloneForSubquery()
			tableSource, err := child.extractStmt(node.Subquery)
			if err != nil {
				walkErr = err
				return false
			}
			result, _ = mergeColumnSet(result, mergeSourceColumnsFromResults(tableSource.GetQuerySpanResult()))
			return false
		default:
			return true
		}
	})
	return result, walkErr
}

// getFieldColumnSource resolves a column reference in the current query,
// then in each enclosing one outward. In a condition, a name that resolves
// nowhere records every column it could mean.
func (q *querySpanExtractor) getFieldColumnSource(schemaName, tableName, columnName string) analysis.ColumnSet {
	if sourceColumns, ok := q.lookupFieldColumnSource(schemaName, tableName, columnName); ok {
		return sourceColumns
	}
	if q.inCondition {
		q.recordColumnsNamed(schemaName, tableName, columnName)
	}
	return analysis.ColumnSet{}
}

// findField returns the column of tableSource that a reference names.
func findField(tableSource spanTable, schemaName, tableName, columnName string) (analysis.QuerySpanResult, bool) {
	if schemaName != "" && schemaName != tableSource.GetDatabaseName() {
		return analysis.QuerySpanResult{}, false
	}
	if tableName != "" && tableName != tableSource.GetTableName() {
		return analysis.QuerySpanResult{}, false
	}
	for _, field := range tableSource.GetQuerySpanResult() {
		if field.Name == columnName {
			return field, true
		}
	}
	return analysis.QuerySpanResult{}, false
}

func (q *querySpanExtractor) lookupFieldColumnSource(schemaName, tableName, columnName string) (analysis.ColumnSet, bool) {
	findInTableSource := func(tableSource spanTable) (analysis.ColumnSet, bool) {
		field, ok := findField(tableSource, schemaName, tableName, columnName)
		return field.SourceColumns, ok
	}

	var result analysis.ColumnSet
	found := false
	for _, tableSource := range q.tableSourcesFrom {
		if sourceColumnSet, ok := findInTableSource(tableSource); ok {
			result, found = sourceColumnSet, true
			break
		}
	}
	// Where a select-list alias is visible, a name may mean the alias or the
	// FROM column, and counts as both.
	if schemaName == "" && tableName == "" {
		if items, ok := selectItemsNamed(q.selectItems, columnName); ok {
			result, _ = mergeColumnSet(result, items)
			found = true
		}
	}
	if found {
		return result, true
	}
	for i := len(q.outerTableSources) - 1; i >= 0; i-- {
		if sourceColumnSet, ok := findInTableSource(q.outerTableSources[i]); ok {
			return sourceColumnSet, true
		}
	}
	return nil, false
}

// expandAsterisk returns the columns * stands for. It leaves out invisible
// columns, as Oracle does; including one would shift every result after it,
// and the masking applied to each.
func (q *querySpanExtractor) expandAsterisk(schemaName, tableName string) ([]analysis.QuerySpanResult, error) {
	results, err := q.expandAsteriskWithInvisible(schemaName, tableName)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(results, func(result analysis.QuerySpanResult) bool { return result.Invisible }), nil
}

func (q *querySpanExtractor) expandAsteriskWithInvisible(schemaName, tableName string) ([]analysis.QuerySpanResult, error) {
	findInTableSource := func(tableSource spanTable) ([]analysis.QuerySpanResult, bool) {
		if schemaName != "" && schemaName != tableSource.GetDatabaseName() {
			return nil, false
		}
		if tableName != "" && tableName != tableSource.GetTableName() {
			return nil, false
		}
		return tableSource.GetQuerySpanResult(), true
	}

	if tableName == "" && schemaName == "" {
		if len(q.topLevelTableSourcesFrom) > 0 {
			return cloneQuerySpanResultsFromTableSources(q.topLevelTableSourcesFrom), nil
		}
		if len(q.tableSourcesFrom) > 0 {
			return cloneQuerySpanResultsFromTableSources(q.tableSourcesFrom), nil
		}
		if len(q.outerTableSources) > 0 {
			return cloneQuerySpanResults(q.outerTableSources[len(q.outerTableSources)-1].GetQuerySpanResult()), nil
		}
		return []analysis.QuerySpanResult{}, nil
	}

	for i := len(q.tableSourcesFrom) - 1; i >= 0; i-- {
		if results, ok := findInTableSource(q.tableSourcesFrom[i]); ok {
			return cloneQuerySpanResults(results), nil
		}
	}
	for i := len(q.outerTableSources) - 1; i >= 0; i-- {
		if results, ok := findInTableSource(q.outerTableSources[i]); ok {
			return cloneQuerySpanResults(results), nil
		}
	}
	return nil, fmt.Errorf("failed to resolve asterisk for table %q", tableName)
}

func cloneQuerySpanResultsFromTableSources(tableSources []spanTable) []analysis.QuerySpanResult {
	var result []analysis.QuerySpanResult
	for _, tableSource := range tableSources {
		if tableSource == nil {
			continue
		}
		result = append(result, cloneQuerySpanResults(tableSource.GetQuerySpanResult())...)
	}
	return result
}

func (q *querySpanExtractor) extractXMLTable(ref *oracleast.XmlTableRef) (spanTable, error) {
	_, sourceColumns, err := q.extractExpr(ref.Passing)
	if err != nil {
		return nil, err
	}
	// XMLTABLE returns a row per match in the document.
	mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
	var columns []analysis.QuerySpanResult
	for _, node := range listItems(ref.Columns) {
		column, ok := node.(*oracleast.XmlTableColumn)
		if !ok {
			continue
		}
		columnSource := analysis.ColumnSet{}
		if !column.ForOrdinality {
			columnSource = sourceColumns
		}
		columns = append(columns, analysis.QuerySpanResult{
			Name:          column.Name,
			SourceColumns: columnSource,
			IsPlainField:  false,
		})
	}
	name := ""
	if ref.Alias != nil {
		name = ref.Alias.Name
	}
	return &pseudoTable{Name: name, Columns: columns}, nil
}

func (q *querySpanExtractor) extractJSONTable(ref *oracleast.JsonTableRef) (spanTable, error) {
	_, sourceColumns, err := q.extractExpr(ref.Expr)
	if err != nil {
		return nil, err
	}
	// JSON_TABLE returns a row per match in the document.
	mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
	columns := extractJSONTableColumns(ref.Columns, sourceColumns)
	name := ""
	if ref.Alias != nil {
		name = ref.Alias.Name
	}
	return &pseudoTable{Name: name, Columns: columns}, nil
}

func extractJSONTableColumns(list *oracleast.List, sourceColumns analysis.ColumnSet) []analysis.QuerySpanResult {
	var columns []analysis.QuerySpanResult
	for _, node := range listItems(list) {
		column, ok := node.(*oracleast.JsonTableColumn)
		if !ok {
			continue
		}
		if column.Nested != nil {
			columns = append(columns, extractJSONTableColumns(column.Nested.Columns, sourceColumns)...)
			continue
		}
		columnSource := sourceColumns
		if column.ForOrdinality {
			columnSource = analysis.ColumnSet{}
		}
		columns = append(columns, analysis.QuerySpanResult{
			Name:          column.Name,
			SourceColumns: columnSource,
			IsPlainField:  false,
		})
	}
	return columns
}

// extractInlineAnalyticView reads a derived analytic view: its span is the
// persistent analytic view it names under USING, under the reference's alias.
func (q *querySpanExtractor) extractInlineAnalyticView(ref *oracleast.InlineAnalyticView) (spanTable, error) {
	tableSource, err := q.subAVTableSource(ref.Clause)
	if err != nil || tableSource == nil {
		return nil, err
	}
	return aliasTableSource(tableSource, ref.Alias), nil
}

// subAVTableSource is the span of the persistent analytic view a sub_av_clause
// names, with the columns its ADD MEASURES adds to the derived view.
func (q *querySpanExtractor) subAVTableSource(clause *oracleast.SubAVClause) (spanTable, error) {
	if clause == nil || clause.Using == nil || clause.Using.Name == "" {
		return nil, nil
	}
	schemaName := q.databaseOf(clause.Using)
	dbMetadata, err := q.getDatabaseMetadata(schemaName)
	if err != nil {
		return nil, fmt.Errorf("failed to get database metadata for: %s: %w", schemaName, err)
	}
	if dbMetadata == nil {
		return nil, &analysis.ResourceNotFoundError{
			Database: &schemaName,
		}
	}
	tableSource, err := q.findTableSchemaInMetadata(q.instance, "", dbMetadata, schemaName, clause.Using.Name)
	if err != nil {
		return nil, err
	}
	if tableSource == nil {
		return nil, nil
	}
	added := q.subAVMeasures(clause, tableSource)
	if len(added) == 0 {
		return tableSource, nil
	}
	columns := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
	columns = append(columns, added...)
	return &pseudoTable{Name: tableSource.GetTableName(), Columns: columns}, nil
}

// subAVMeasures returns the columns an ADD MEASURES clause adds, each with
// the source columns its expression reads in the derived view: the base
// relation and the measures added before it. Of an expression the parser read
// whole (AnalyticViewExpr), those are its subqueries' alone.
func (q *querySpanExtractor) subAVMeasures(clause *oracleast.SubAVClause, base spanTable) []analysis.QuerySpanResult {
	for _, node := range listItems(clause.Options) {
		option, ok := node.(*oracleast.DDLOption)
		if !ok || option.Key != "ADD MEASURES" {
			continue
		}
		// The measures are the derived view's own columns: an expression
		// resolves against the relation and the measures before it.
		oldFrom := q.tableSourcesFrom
		added := &pseudoTable{}
		q.tableSourcesFrom = []spanTable{base, added}
		var measures []analysis.QuerySpanResult
		for _, item := range listItems(option.Items) {
			measure, ok := item.(*oracleast.ResTarget)
			if !ok || measure.Name == "" {
				continue
			}
			sourceColumns := analysis.ColumnSet{}
			if measure.Expr != nil {
				if _, columns, err := q.extractExpr(measure.Expr); err == nil {
					sourceColumns = columns
				}
			}
			measures = append(measures, analysis.QuerySpanResult{Name: measure.Name, SourceColumns: sourceColumns})
			added.Columns = measures
		}
		q.tableSourcesFrom = oldFrom
		return measures
	}
	return nil
}

// databaseOf is the database a name reads from: its own schema, or the
// statement's default.
func (q *querySpanExtractor) databaseOf(name *oracleast.ObjectName) string {
	if name.Schema != "" {
		return name.Schema
	}
	return q.defaultDatabase
}

func extractInlineExternalTable(ref *oracleast.InlineExternalTable) spanTable {
	var columns []analysis.QuerySpanResult
	for _, node := range listItems(ref.Columns) {
		column, ok := node.(*oracleast.ColumnDef)
		if !ok {
			continue
		}
		columns = append(columns, analysis.QuerySpanResult{
			Name:          column.Name,
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  false,
		})
	}
	name := ""
	if ref.Alias != nil {
		name = ref.Alias.Name
	}
	return &pseudoTable{Name: name, Columns: columns}
}

func aliasTableSource(tableSource spanTable, alias *oracleast.Alias) spanTable {
	if tableSource == nil || alias == nil || alias.Name == "" {
		return tableSource
	}
	columns := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
	applyColumnAliases(columns, stringList(alias.Cols))
	return &pseudoTable{
		Name:    alias.Name,
		Columns: columns,
	}
}

func applyColumnAliases(columns []analysis.QuerySpanResult, names []string) {
	for i, name := range names {
		if i >= len(columns) {
			return
		}
		columns[i].Name = name
	}
}

func cloneQuerySpanResult(result analysis.QuerySpanResult) analysis.QuerySpanResult {
	return analysis.QuerySpanResult{
		Name:          result.Name,
		SourceColumns: cloneSourceColumnSet(result.SourceColumns),
		IsPlainField:  result.IsPlainField,
		Invisible:     result.Invisible,
	}
}

func cloneQuerySpanResults(results []analysis.QuerySpanResult) []analysis.QuerySpanResult {
	cloned := make([]analysis.QuerySpanResult, 0, len(results))
	for _, result := range results {
		cloned = append(cloned, cloneQuerySpanResult(result))
	}
	return cloned
}

func cloneSourceColumnSet(source analysis.ColumnSet) analysis.ColumnSet {
	cloned := make(analysis.ColumnSet, len(source))
	for column := range source {
		cloned[column] = true
	}
	return cloned
}

func excludeSourceColumnNames(excluded map[string]bool, source analysis.ColumnSet) {
	for column := range source {
		if column.Column == "" {
			continue
		}
		excluded[column.Column] = true
		excluded[strings.ToUpper(column.Column)] = true
	}
}

func excludeColumnRefNames(excluded map[string]bool, expr oracleast.ExprNode) {
	oracleast.Inspect(expr, func(node oracleast.Node) bool {
		columnRef, ok := node.(*oracleast.ColumnRef)
		if ok && columnRef.Schema == "" && columnRef.Table == "" && columnRef.Column != "*" {
			excluded[columnRef.Column] = true
			excluded[strings.ToUpper(columnRef.Column)] = true
		}
		return true
	})
}

func mergeSourceColumnsFromResults(results []analysis.QuerySpanResult) analysis.ColumnSet {
	merged := make(analysis.ColumnSet)
	for _, result := range results {
		merged, _ = mergeColumnSet(merged, result.SourceColumns)
	}
	return merged
}

func querySpanResultsEqual(left, right []analysis.QuerySpanResult) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i].Name != right[i].Name || left[i].IsPlainField != right[i].IsPlainField {
			return false
		}
		if !sourceColumnSetEqual(left[i].SourceColumns, right[i].SourceColumns) {
			return false
		}
	}
	return true
}

func sourceColumnSetEqual(left, right analysis.ColumnSet) bool {
	if len(left) != len(right) {
		return false
	}
	for column := range left {
		if !right[column] {
			return false
		}
	}
	return true
}

func listItems(list *oracleast.List) []oracleast.Node {
	if list == nil {
		return nil
	}
	return list.Items
}

func exprList(list *oracleast.List) []oracleast.ExprNode {
	var result []oracleast.ExprNode
	for _, node := range listItems(list) {
		expr, ok := node.(oracleast.ExprNode)
		if ok {
			result = append(result, expr)
		}
	}
	return result
}

func stringList(list *oracleast.List) []string {
	var result []string
	for _, node := range listItems(list) {
		switch node := node.(type) {
		case *oracleast.String:
			result = append(result, node.Str)
		case *oracleast.ColumnRef:
			result = append(result, node.Column)
		default:
		}
	}
	return result
}

func pivotInItemName(q *querySpanExtractor, item *oracleast.PivotInItem) string {
	if item == nil {
		return ""
	}
	if item.Alias != "" {
		return item.Alias
	}
	// An unaliased value names its column as written, a string literal's
	// case and spaces kept, unlike a select-list expression's name.
	var parts []string
	for _, expr := range exprList(item.Values) {
		loc := getExprFullLoc(expr)
		if !loc.IsUnknown() && loc.Start >= 0 && loc.End <= len(q.source) && loc.Start < loc.End {
			parts = append(parts, q.source[loc.Start:loc.End])
		}
	}
	return strings.Join(parts, "_")
}

func pivotColumnName(inName, aggregateAlias string, _ int) string {
	if aggregateAlias == "" {
		return inName
	}
	if inName == "" {
		return aggregateAlias
	}
	return inName + "_" + aggregateAlias
}

func isStar(expr oracleast.ExprNode) bool {
	_, ok := expr.(*oracleast.Star)
	return ok
}

func splitDBLink(dbLink string) []string {
	if dbLink == "" {
		return nil
	}
	return strings.Split(dbLink, ".")
}

func cloneTableSourceSlice(sources []spanTable) []spanTable {
	cloned := make([]spanTable, len(sources))
	copy(cloned, sources)
	return cloned
}

// exprName is the name Oracle gives a select-list expression with no alias:
// its text without whitespace, upper-cased, quoted identifiers and string
// literals too.
func (q *querySpanExtractor) exprName(loc oracleast.Loc, fallback string) string {
	if !loc.IsUnknown() && loc.Start >= 0 && loc.End <= len(q.source) && loc.Start < loc.End {
		return expressionName(q.source[loc.Start:loc.End])
	}
	return expressionName(fallback)
}

func expressionName(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, text)
}

func getExprFullLoc(expr oracleast.ExprNode) oracleast.Loc {
	switch expr := expr.(type) {
	case *oracleast.BinaryExpr:
		return mergeLoc(getExprFullLoc(expr.Left), getExprFullLoc(expr.Right), oracleast.NodeLoc(expr))
	case *oracleast.UnaryExpr:
		return mergeLoc(oracleast.NodeLoc(expr), getExprFullLoc(expr.Operand))
	case *oracleast.BoolExpr:
		return mergeListLoc(expr.Args, oracleast.NodeLoc(expr))
	case *oracleast.FuncCallExpr:
		return oracleast.NodeLoc(expr)
	case *oracleast.CaseExpr:
		return mergeLoc(oracleast.NodeLoc(expr), getListLastLoc(expr.Whens), getExprFullLoc(expr.Default))
	case *oracleast.CaseWhen:
		return mergeLoc(oracleast.NodeLoc(expr), getExprFullLoc(expr.Condition), getExprFullLoc(expr.Result))
	case *oracleast.DecodeExpr:
		return mergeLoc(oracleast.NodeLoc(expr), getListLastLoc(expr.Pairs), getExprFullLoc(expr.Default))
	case *oracleast.DecodePair:
		return mergeLoc(getExprFullLoc(expr.Search), getExprFullLoc(expr.Result), oracleast.NodeLoc(expr))
	case *oracleast.BetweenExpr:
		return mergeLoc(getExprFullLoc(expr.Expr), getExprFullLoc(expr.Low), getExprFullLoc(expr.High), oracleast.NodeLoc(expr))
	case *oracleast.InExpr:
		return mergeLoc(getExprFullLoc(expr.Expr), oracleast.NodeLoc(expr))
	case *oracleast.LikeExpr:
		return mergeLoc(getExprFullLoc(expr.Expr), getExprFullLoc(expr.Pattern), getExprFullLoc(expr.Escape), oracleast.NodeLoc(expr))
	case *oracleast.IsExpr:
		return mergeLoc(getExprFullLoc(expr.Expr), oracleast.NodeLoc(expr))
	case *oracleast.CastExpr:
		return mergeLoc(oracleast.NodeLoc(expr), getExprFullLoc(expr.Arg))
	case *oracleast.MultisetExpr:
		return mergeLoc(getExprFullLoc(expr.Left), getExprFullLoc(expr.Right), oracleast.NodeLoc(expr))
	case *oracleast.CursorExpr:
		return oracleast.NodeLoc(expr)
	case *oracleast.TreatExpr:
		return mergeLoc(oracleast.NodeLoc(expr), getExprFullLoc(expr.Expr))
	case *oracleast.ParenExpr:
		return mergeLoc(oracleast.NodeLoc(expr), getExprFullLoc(expr.Expr))
	default:
		return oracleast.NodeLoc(expr)
	}
}

func mergeListLoc(list *oracleast.List, fallback oracleast.Loc) oracleast.Loc {
	loc := fallback
	for _, node := range listItems(list) {
		loc = mergeLoc(loc, oracleast.NodeLoc(node))
	}
	return loc
}

func getListLastLoc(list *oracleast.List) oracleast.Loc {
	var loc oracleast.Loc
	for _, node := range listItems(list) {
		loc = mergeLoc(loc, oracleast.NodeLoc(node))
	}
	return loc
}

func mergeLoc(locs ...oracleast.Loc) oracleast.Loc {
	result := oracleast.NoLoc()
	for _, loc := range locs {
		if loc.IsUnknown() || loc.Start < 0 || loc.End < loc.Start {
			continue
		}
		if result.IsUnknown() || loc.Start < result.Start {
			result.Start = loc.Start
		}
		if result.IsUnknown() || loc.End > result.End {
			result.End = loc.End
		}
	}
	return result
}
