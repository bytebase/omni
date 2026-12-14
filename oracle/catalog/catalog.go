package catalog

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/oracle/parser"
	"github.com/bytebase/omni/review"
)

// ServerConfig models Oracle database instance and container settings that
// gate feature-specific DDL validation in Exec.
//
// The zero value keeps LoadSQL and GetDatabaseMetadata permissive for schema
// dumps from extended-collation, sharded, application-common, TDE-enabled, or
// cross-schema databases, while StandardOracle23ServerConfig matches a default
// Oracle 23ai Free PDB.
type ServerConfig struct {
	// MaxStringSize models Oracle's MAX_STRING_SIZE parameter. When set to
	// "STANDARD", column COLLATE and table/view DEFAULT COLLATION clauses are
	// refused with ORA-43929 before table/column/view existence checks.
	MaxStringSize string

	// DisableShardDDL models a non-sharded Oracle database (SHARD DDL disabled,
	// toggled via ALTER SESSION ENABLE/DISABLE SHARD DDL). When true, sequence
	// SHARD/NOSHARD clauses fail with ORA-02511.
	DisableShardDDL bool

	// NonApplicationRoot models a standard PDB outside an Oracle Application
	// Root container. When true, SHARING = METADATA | DATA | EXTENDED DATA
	// clauses fail with ORA-65021.
	NonApplicationRoot bool

	// KeystoreClosed models a database whose TDE keystore/wallet is not open.
	// When true, column ENCRYPT clauses fail with ORA-28365 after
	// table/column/foreign-key validation.
	KeystoreClosed bool

	// ValidateExternalSchemaRefs, when true, refuses foreign-key REFERENCES
	// targeting an external schema (other than the catalog owner) with
	// ORA-00942 instead of preserving unvalidated cross-schema foreign keys.
	ValidateExternalSchemaRefs bool

	// ValidateEditions, when true, validates named editions referenced by
	// virtual-column EVALUATE USING / UNUSABLE clauses against the catalog's
	// tracked editions (seeded with ORA$BASE), returning ORA-38802 when absent.
	// When false, schema dumps referencing pre-existing database editions load
	// permissively.
	ValidateEditions bool

	// ApplySetUnused, when true, executes ALTER TABLE ... SET UNUSED COLUMN by
	// marking the columns unused (removing them and their dependent indexes
	// and constraints from visible table metadata). When false, LoadSQL keeps
	// its legacy refusal of SET UNUSED.
	ApplySetUnused bool

	// ValidateViewQueries, when true, refuses a CREATE VIEW whose query
	// Oracle refuses (ORA-00942, ORA-00904, ORA-00918, ...). When false, a
	// view whose query names objects the catalog does not hold keeps its
	// text without derived columns.
	ValidateViewQueries bool

	// FlashbackSCNFloor is the lowest system change number a flashback
	// query (AS OF SCN, VERSIONS BETWEEN SCN) may name as a literal; a
	// lower one predates the database and fails with ORA-08181. Zero
	// checks none.
	FlashbackSCNFloor int64
}

// StandardOracle23ServerConfig returns the instance configuration of a default
// Oracle 23ai Free pluggable database (MAX_STRING_SIZE=STANDARD, non-sharded,
// non-application-root, TDE keystore closed, isolated schema without external
// grants, database edition validation, and live SET UNUSED execution).
func StandardOracle23ServerConfig() ServerConfig {
	return ServerConfig{
		MaxStringSize:              "STANDARD",
		DisableShardDDL:            true,
		NonApplicationRoot:         true,
		KeystoreClosed:             true,
		ValidateExternalSchemaRefs: true,
		ValidateEditions:           true,
		ApplySetUnused:             true,
		ValidateViewQueries:        true,
		// SCN 1 predates the pinned database (ORA-08181); its actual
		// floor is not tracked, so only that is refused.
		FlashbackSCNFloor: 2,
	}
}

// Catalog is the in-memory Oracle catalog. Oracle has one schema per user, so a
// snapshot is normally one schema; the metadata type still carries the list.
type Catalog struct {
	meta                 *metadatapb.DatabaseSchemaMetadata
	serverConfig         ServerConfig
	namedNotNull         map[string]bool
	primaryKeyNotNull    map[string]bool
	syntheticConstraints map[string]bool
	viewConstraints      map[string][]viewConstraint
	editioningViews      map[string]bool
	encryptedColumns     map[string]bool
	domains              map[string]bool
	editions             map[string]bool
	sequenceCurrent      map[string]*big.Int
	// units is what the catalog knows of its PL/SQL units beyond their
	// text: which are invalid, what each reads, and the object types.
	units *unitBook
}

// New returns an empty catalog.
func New() *Catalog {
	return &Catalog{
		meta:                 &metadatapb.DatabaseSchemaMetadata{},
		namedNotNull:         map[string]bool{},
		primaryKeyNotNull:    map[string]bool{},
		syntheticConstraints: map[string]bool{},
		viewConstraints:      map[string][]viewConstraint{},
		editioningViews:      map[string]bool{},
		encryptedColumns:     map[string]bool{},
		domains:              map[string]bool{},
		editions:             map[string]bool{"ORA$BASE": true},
		sequenceCurrent:      map[string]*big.Int{},
		units:                newUnitBook(),
	}
}

// ServerConfig returns the catalog's active Oracle server configuration.
func (c *Catalog) ServerConfig() ServerConfig {
	if c == nil {
		return ServerConfig{}
	}
	return c.serverConfig
}

// SetServerConfig replaces the catalog's Oracle server configuration.
func (c *Catalog) SetServerConfig(cfg ServerConfig) {
	if c == nil {
		return
	}
	c.serverConfig = cfg
}

// Metadata returns the catalog's snapshot.
func (c *Catalog) Metadata() *metadatapb.DatabaseSchemaMetadata {
	if c == nil || c.meta == nil {
		return &metadatapb.DatabaseSchemaMetadata{}
	}
	return c.meta
}

// SetMetadata replaces the catalog's snapshot.
func (c *Catalog) SetMetadata(meta *metadatapb.DatabaseSchemaMetadata) {
	if meta == nil {
		meta = &metadatapb.DatabaseSchemaMetadata{}
	}
	c.meta = meta
	c.namedNotNull = map[string]bool{}
	c.primaryKeyNotNull = map[string]bool{}
	c.syntheticConstraints = map[string]bool{}
	c.viewConstraints = map[string][]viewConstraint{}
	c.editioningViews = map[string]bool{}
	c.encryptedColumns = map[string]bool{}
	c.domains = map[string]bool{}
	c.editions = map[string]bool{"ORA$BASE": true}
	c.sequenceCurrent = map[string]*big.Int{}
	c.units = newUnitBook()
	c.units.typesUnknown = len(meta.GetSchemas()) > 0
}

// LoadMetadataReport lists snapshot objects that could not be installed as
// defined. The current catalog stores the snapshot rather than re-executing it,
// so both maps are empty; they exist for the driver contract and for callers
// that inspect a report.
type LoadMetadataReport struct {
	Degraded map[string]error
	Missing  map[string]error
}

// LoadMetadata installs a synced snapshot into the catalog.
func (c *Catalog) LoadMetadata(ctx context.Context, meta *metadatapb.DatabaseSchemaMetadata) (*LoadMetadataReport, error) {
	report := &LoadMetadataReport{Degraded: map[string]error{}, Missing: map[string]error{}}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	c.namedNotNull = map[string]bool{}
	c.primaryKeyNotNull = map[string]bool{}
	c.syntheticConstraints = map[string]bool{}
	c.viewConstraints = map[string][]viewConstraint{}
	c.editioningViews = map[string]bool{}
	c.encryptedColumns = map[string]bool{}
	c.domains = map[string]bool{}
	c.editions = map[string]bool{"ORA$BASE": true}
	c.sequenceCurrent = map[string]*big.Int{}
	c.units = newUnitBook()
	c.units.typesUnknown = len(meta.GetSchemas()) > 0
	if meta == nil {
		c.meta = &metadatapb.DatabaseSchemaMetadata{}
		return report, nil
	}
	c.meta = cloneMetadata(meta)
	return report, nil
}

// ExecOptions controls Exec.
type ExecOptions struct {
	ContinueOnError bool
}

// ExecResult is the outcome of one statement.
type ExecResult struct {
	Index   int
	SQL     string
	Line    int
	Skipped bool
	Error   error
}

// Exec parses and applies one or more DDL statements. DML and transaction
// statements are skipped.
func (c *Catalog) Exec(sql string, opts *ExecOptions) ([]ExecResult, error) {
	stmts, err := parser.ParseScript(sql)
	if err != nil {
		return nil, err
	}
	continueOnError := opts != nil && opts.ContinueOnError
	lines := review.Index(sql)
	results := make([]ExecResult, 0, len(stmts))
	for i, stmt := range stmts {
		line, _ := lines.Position(stmt.ByteEnd - len(strings.TrimLeft(stmt.Text, " \t\n\r\f")))
		result := ExecResult{Index: i, SQL: stmt.Text, Line: line}
		node, ok := stmt.Node.(ast.StmtNode)
		if !ok || node == nil {
			result.Skipped = true
			results = append(results, result)
			continue
		}
		if isDML(node) {
			result.Skipped = true
			results = append(results, result)
			continue
		}
		result.Error = c.applyStatement(node, sql)
		results = append(results, result)
		if result.Error != nil && !continueOnError {
			break
		}
	}
	return results, nil
}

// LoadSQL returns a catalog built from sql.
func LoadSQL(sql string) (*Catalog, error) {
	c := New()
	results, err := c.Exec(sql, nil)
	if err != nil {
		return nil, err
	}
	for _, result := range results {
		if result.Error != nil {
			return c, result.Error
		}
	}
	return c, nil
}

func isDML(stmt ast.StmtNode) bool {
	switch stmt.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.MergeStmt,
		*ast.CommitStmt, *ast.RollbackStmt, *ast.SavepointStmt, *ast.SetTransactionStmt,
		*ast.ExplainPlanStmt, *ast.LockTableStmt, *ast.CallStmt:
		return true
	default:
		return false
	}
}

// CheckView reports what Exec would refuse a CREATE VIEW with, without
// changing the catalog: v is a statement the caller has parsed, and sql the
// text its positions index.
func (c *Catalog) CheckView(v *ast.CreateViewStmt, sql string) error {
	if v == nil {
		return nil
	}
	e := c.extractor(sql)
	e.extractStatement(v)
	return e.err
}

// extractor seeds a metadata extractor with the catalog's state, for a
// statement of source.
func (c *Catalog) extractor(source string) *oracleMetadataExtractor {
	extractor := newMetadataExtractorFromMetadata(c.meta, source)
	extractor.serverConfig = c.serverConfig
	for key := range c.namedNotNull {
		extractor.namedNotNull[key] = true
	}
	for key := range c.primaryKeyNotNull {
		extractor.primaryKeyNotNull[key] = true
	}
	for key := range c.syntheticConstraints {
		extractor.syntheticConstraints[key] = true
	}
	for viewName, constraints := range c.viewConstraints {
		extractor.viewConstraints[viewName] = cloneViewConstraints(constraints)
	}
	for viewName := range c.editioningViews {
		extractor.editioningViews[viewName] = true
	}
	for key := range c.encryptedColumns {
		extractor.encryptedColumns[key] = true
	}
	for dom := range c.domains {
		extractor.domains[dom] = true
	}
	if len(c.editions) > 0 {
		extractor.editions = make(map[string]bool, len(c.editions))
		for ed := range c.editions {
			extractor.editions[ed] = true
		}
	}
	for seqName, val := range c.sequenceCurrent {
		if val != nil {
			extractor.sequenceCurrent[seqName] = new(big.Int).Set(val)
		}
	}
	extractor.units = c.units.clone()
	return extractor
}

func (c *Catalog) applyStatement(stmt ast.StmtNode, source string) error {
	extractor := c.extractor(source)
	extractor.extractStatement(stmt)
	if extractor.err != nil {
		return extractor.err
	}
	meta := extractor.databaseMetadata()
	// Keep any additional schemas the catalog already carried; Oracle's DDL
	// names one schema at a time.
	result := cloneMetadata(c.meta)
	result.Name = meta.GetName()
	if len(meta.GetSchemas()) > 0 {
		if len(result.GetSchemas()) == 0 {
			result.Schemas = meta.Schemas
		} else {
			oldSchema, newSchema := result.Schemas[0], meta.Schemas[0]
			merged := cloneSchema(oldSchema)
			merged.Name = oldSchema.GetName()
			if merged.Name == "" && extractor.explicitSchema {
				merged.Name = newSchema.GetName()
			}
			merged.Tables = newSchema.GetTables()
			merged.Views = newSchema.GetViews()
			merged.MaterializedViews = newSchema.GetMaterializedViews()
			merged.Functions = newSchema.GetFunctions()
			merged.Procedures = newSchema.GetProcedures()
			merged.Sequences = newSchema.GetSequences()
			merged.Packages = newSchema.GetPackages()
			merged.Synonyms = newSchema.GetSynonyms()
			result.Schemas[0] = merged
		}
	}
	result.PublicSynonyms = meta.GetPublicSynonyms()
	c.meta = result
	c.serverConfig = extractor.serverConfig
	c.namedNotNull = extractor.namedNotNull
	c.primaryKeyNotNull = extractor.primaryKeyNotNull
	c.syntheticConstraints = extractor.syntheticConstraints
	c.viewConstraints = extractor.viewConstraints
	c.editioningViews = extractor.editioningViews
	c.encryptedColumns = extractor.encryptedColumns
	c.domains = extractor.domains
	c.editions = extractor.editions
	c.sequenceCurrent = extractor.sequenceCurrent
	c.units = extractor.units
	return nil
}

// Error is an Oracle catalog error.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	if e.Code == "" {
		return e.Message
	}
	return fmt.Sprintf("ORA-%s: %s", e.Code, e.Message)
}
