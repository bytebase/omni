package catalog

import (
	"slices"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// typeKey identifies a type by namespace and name.
type typeKey struct {
	ns   uint32
	name string
}

// castKey identifies a cast by source and target type.
type castKey struct {
	source, target uint32
}

// operKey identifies an operator by name and operand types.
type operKey struct {
	name  string
	left  uint32
	right uint32
}

type preparedResultCol struct {
	TypeOID uint32
	TypeMod int32
}

type preparedStmt struct {
	query         nodes.Node
	argTypes      []uint32
	numParams     int
	hasResultCols bool
	resultCols    []preparedResultCol
}

// Catalog is the in-memory PostgreSQL catalog.
type Catalog struct {
	version Version
	// release is what version does that another release does not
	// (release.go).
	release release
	oidGen  *OIDGenerator

	// Schema indexes.
	schemas      map[uint32]*Schema
	schemaByName map[string]*Schema

	// Type indexes (built-in + user-created row types).
	typeByOID  map[uint32]*BuiltinType
	typeByName map[typeKey]*BuiltinType

	// Cast index.
	castIndex map[castKey]*BuiltinCast

	// Operator indexes.
	operByOID map[uint32]*BuiltinOperator
	operByKey map[operKey][]*BuiltinOperator

	// Proc indexes.
	procByOID  map[uint32]*BuiltinProc
	procByName map[string][]*BuiltinProc

	// Relation index.
	relationByOID map[uint32]*Relation

	// Constraint indexes.
	constraints map[uint32]*Constraint   // OID → Constraint
	consByRel   map[uint32][]*Constraint // relOID → constraints
	// consByName finds the constraints of a name without reading them all, as
	// pg_constraint_conname_nsp_index does. It keeps the ones removed or
	// renamed since, so a reader checks each.
	consByName map[string][]*Constraint

	// Index indexes.
	indexes      map[uint32]*Index   // OID → Index
	indexesByRel map[uint32][]*Index // relOID → indexes

	// Sequence index.
	sequenceByOID map[uint32]*Sequence

	// Enum metadata.
	enumTypes map[uint32]*EnumType

	// Domain metadata.
	domainTypes map[uint32]*DomainType

	// Range type metadata.
	rangeTypes map[uint32]*RangeType

	// User-defined functions/procedures.
	userProcs map[uint32]*UserProc

	// Triggers and rewrite rules.
	triggers      map[uint32]*Trigger
	triggersByRel map[uint32][]*Trigger
	rules         map[uint32]*Rule

	// Event triggers.
	eventTriggers      map[uint32]*EventTrigger
	eventTriggerByName map[string]*EventTrigger

	// Foreign data wrappers and servers.
	fdws           map[string]*ForeignDataWrapper
	foreignServers map[string]*ForeignServer
	// allowImplicitForeignServer lets a server name a wrapper, and a foreign
	// table a server, that the catalog does not hold.
	allowImplicitForeignServer bool
	// sdlKeepsNotValid keeps NOT VALID a CHECK constraint CREATE TABLE
	// declares NOT VALID, which PostgreSQL makes valid: an SDL has no ALTER
	// TABLE to add one after, so LoadSDL reads the clause as written.
	sdlKeepsNotValid bool

	// Comments.
	comments map[commentKey]string

	// Grants (privilege tracking).
	grants []Grant

	// Row-level security policies.
	policies      map[uint32]*Policy
	policiesByRel map[uint32][]*Policy

	// Extensions.
	extensions map[uint32]*Extension
	extByName  map[string]*Extension
	// languages are the procedural languages, by name (proclang.go).
	languages map[string]*procLanguage
	// plpgsqlRoutinesFree marks pg_catalog's PL/pgSQL routines that a
	// release before 13 made from pg_pltemplate, outside the extension
	// plpgsql, which a DROP EXTENSION plpgsql leaves (hasPLpgSQLRoutines).
	plpgsqlRoutinesFree bool
	// nsObjs are the text search parsers, templates, dictionaries and
	// configurations (tsearch.go), made from the release's on first use.
	nsObjs *nsObjectSet
	// extensionMembers maps the OIDs of the objects that belong to an
	// extension to its name, "" when unknown (isExtensionMember).
	extensionMembers map[uint32]string
	// extensionMembershipMoved records the objects ALTER EXTENSION ADD or
	// DROP moved into or out of an extension, which Diff takes for the same
	// object on both sides (diffMemberFilters).
	extensionMembershipMoved map[uint32]bool
	// extensionsDropping holds the extensions a DROP EXTENSION in progress
	// removes, which a schema it drops on the way may hold again.
	extensionsDropping map[string]bool
	// extensionComments holds the comments extension scripts set, the
	// baseline a member's comment is compared with.
	extensionComments map[commentKey]string

	// Tablespaces: the two the server starts with and the ones CREATE
	// TABLESPACE names.
	tablespaces      map[string]bool
	tablespaceOwners map[string]string
	databaseName     string
	databaseOwners   map[string]string
	// typeOwners maps a user-defined type OID to its owner role. Composite
	// types are owned through their backing relation instead.
	typeOwners map[uint32]string
	// operatorOwners maps a user-defined operator OID to its owner role.
	operatorOwners map[uint32]string
	// operatorSchemas maps a user-defined operator OID to the namespace it
	// was created in, so a qualified ALTER OPERATOR finds the right one.
	operatorSchemas map[uint32]uint32
	// extensionCasts records the casts an extension script created, which
	// carry no object OID of their own to fall in extensionMembers.
	extensionCasts map[castKey]string
	// roles are the role names the catalog knows. CREATE ROLE records one;
	// a snapshot carries none, so an unknown role may still exist there.
	roles map[string]bool
	// nonSuperusers are the roles CREATE ROLE made without SUPERUSER that no
	// ALTER ROLE has made superusers since. Of any other role the catalog
	// does not know whether it is one.
	nonSuperusers map[string]bool
	// defaultTablespace is the session's default_tablespace setting, "" for
	// the database default.
	defaultTablespace string
	// defaultTableAccessMethod is the session's default_table_access_method
	// setting, "" for the server default (heap).
	defaultTableAccessMethod string
	// sessionSettings holds the parameters the session set that the catalog
	// models nowhere else, by lowercased name, each as SHOW writes it
	// (setSessionSetting), so CREATE/ALTER FUNCTION ... SET var FROM CURRENT
	// can freeze them. A parameter the session did not set has its stock
	// value (gucSettings).
	sessionSettings map[string]string
	// settingsUnfollowed marks a session that ran code the catalog does not
	// follow which may have set any parameter (set_config with a name it
	// computes, a DO block or CALL the catalog does not run, settingCode),
	// so no parameter the session did not SET has its stock value any
	// longer.
	settingsUnfollowed bool
	// settingCode marks a catalog that holds, or has held, code outside an
	// extension that may set a parameter whenever it runs: a routine whose
	// definition may (mayChangeSettings), or an expression a statement
	// stored that calls set_config, such as a view's or a default. A
	// trigger, a view or an event trigger runs such code on statements the
	// catalog does not follow into, so after one of those no parameter the
	// session did not SET has its stock value (followUnrunCode).
	settingCode bool
	// snapshot marks a catalog loaded from a live schema. A snapshot carries
	// no tablespace or access-method objects, so a name it does not hold may
	// still exist on the server the snapshot came from.
	snapshot           bool
	source             string // the SQL text the statement being run was parsed from, "" when unknown
	installingSnapshot bool
	// snapshotShells holds the shell types a snapshot's load made for a type
	// a synced C function returns that the snapshot does not carry. Bytebase
	// syncs no base type, an extension's (PostGIS's geometry, isn's isbn13)
	// among them, so a type the server defines is a shell here; it is not
	// refused as one (refusedShell). It holds too the shells LoadSDL makes
	// for the composite types an SDL declares, until each is defined.
	snapshotShells map[uint32]bool
	// inStatement is set while ProcessUtility runs a statement, through the
	// statements it runs inside it, and typeRenames lists the types the
	// statement renamed, which a refusal renames back (renameTypeEntry).
	inStatement bool
	typeRenames []typeRename
	// plRunDepth counts the PL/pgSQL bodies runPLpgSQL is running, one
	// inside another through CALL or DO.
	plRunDepth int

	// Access methods, operator families, and operator classes.
	accessMethods      map[uint32]*AccessMethod
	accessMethodByName map[string]*AccessMethod
	opFamilies         map[uint32]*OpFamily
	opClasses          map[uint32]*OpClass
	opClassByKey       map[opClassKey]*OpClass // (amOID, typeOID) → default OpClass

	// builtinFamilyMembers holds the members statements added to operator
	// families of pg_catalog's, whose own members the catalog does not hold.
	builtinFamilyMembers map[builtinFamilyKey][]OpFamilyMember

	// Inheritance entries (pg_inherits).
	inhEntries []InhEntry

	// Dependencies.
	deps []DepEntry
	// droppingObjects guards recursive CASCADE drops against cyclic dependencies.
	droppingObjects map[depKey]bool

	// Session and current user names.
	// pg: src/backend/utils/init/miscinit.c — SessionUserId, CurrentUserId
	//
	// sessionUser is the user that authenticated the session (SET SESSION AUTHORIZATION).
	// currentUser is the effective user (changed by SET ROLE).
	// When SET ROLE is not active, currentUser equals sessionUser.
	sessionUser string
	currentUser string

	// Search path (schema names). pg_catalog is always searched implicitly.
	// Names are stored without validation — non-existent schemas are skipped
	// at lookup time, matching PostgreSQL's behavior.
	searchPath []string

	// Warnings collected during the most recent statement execution.
	warnings []Warning

	// Session-local prepared statements registered via PREPARE.
	preparedStmts map[string]*preparedStmt

	// Temporary flag used by DefineRelation to defer implicit PK NOT NULL
	// constraint naming until all explicit table constraints have reserved
	// their names.
	deferImplicitNotNull bool

	// rowRewrites collects, while an ALTER TABLE runs, the tables whose
	// rows it rewrites, for the row type check of its last phase; it is nil
	// outside one.
	rowRewrites *[]*Relation

	// heapRewrites collects, while an ALTER TABLE runs, the tables it
	// certainly rewrites into new storage, which its last phase refuses for a
	// user catalog table; it is nil outside one.
	heapRewrites *[]*Relation
}

// New creates a fully initialized Catalog with all built-in data indexed.
func New() *Catalog {
	c := &Catalog{
		version:            defaultVersion,
		release:            newRelease(defaultVersion),
		oidGen:             NewOIDGenerator(),
		schemas:            make(map[uint32]*Schema),
		schemaByName:       make(map[string]*Schema),
		typeByOID:          make(map[uint32]*BuiltinType, len(BuiltinTypes)),
		typeByName:         make(map[typeKey]*BuiltinType, len(BuiltinTypes)),
		castIndex:          make(map[castKey]*BuiltinCast, len(BuiltinCasts)),
		operByOID:          make(map[uint32]*BuiltinOperator, len(BuiltinOperators)),
		operByKey:          make(map[operKey][]*BuiltinOperator, len(BuiltinOperators)),
		procByOID:          make(map[uint32]*BuiltinProc, len(BuiltinProcs)),
		procByName:         make(map[string][]*BuiltinProc),
		relationByOID:      make(map[uint32]*Relation),
		constraints:        make(map[uint32]*Constraint),
		consByRel:          make(map[uint32][]*Constraint),
		consByName:         make(map[string][]*Constraint),
		indexes:            make(map[uint32]*Index),
		indexesByRel:       make(map[uint32][]*Index),
		sequenceByOID:      make(map[uint32]*Sequence),
		enumTypes:          make(map[uint32]*EnumType),
		domainTypes:        make(map[uint32]*DomainType),
		rangeTypes:         make(map[uint32]*RangeType),
		userProcs:          make(map[uint32]*UserProc),
		triggers:           make(map[uint32]*Trigger),
		triggersByRel:      make(map[uint32][]*Trigger),
		rules:              make(map[uint32]*Rule),
		eventTriggers:      make(map[uint32]*EventTrigger),
		eventTriggerByName: make(map[string]*EventTrigger),
		fdws:               make(map[string]*ForeignDataWrapper),
		foreignServers:     make(map[string]*ForeignServer),
		comments:           make(map[commentKey]string),
		policies:           make(map[uint32]*Policy),
		policiesByRel:      make(map[uint32][]*Policy),
		extensions:         make(map[uint32]*Extension),
		extByName:          make(map[string]*Extension),
		extensionMembers:   make(map[uint32]string),
		extensionComments:  make(map[commentKey]string),
		tablespaces:        map[string]bool{"pg_default": true, "pg_global": true},
		tablespaceOwners:   make(map[string]string),
		databaseOwners:     make(map[string]string),
		typeOwners:         make(map[uint32]string),
		operatorOwners:     make(map[uint32]string),
		operatorSchemas:    make(map[uint32]uint32),
		extensionCasts:     make(map[castKey]string),
		roles:              map[string]bool{"postgres": true},
		nonSuperusers:      make(map[string]bool),
		accessMethods:      make(map[uint32]*AccessMethod),
		accessMethodByName: make(map[string]*AccessMethod),
		opFamilies:         make(map[uint32]*OpFamily),
		opClasses:          make(map[uint32]*OpClass),
		opClassByKey:       make(map[opClassKey]*OpClass),
		sessionSettings:    make(map[string]string),
	}

	// Index types.
	for i := range BuiltinTypes {
		t := &BuiltinTypes[i]
		c.typeByOID[t.OID] = t
		c.typeByName[typeKey{ns: t.Namespace, name: t.TypeName}] = t
	}

	// Index casts.
	for i := range BuiltinCasts {
		cast := &BuiltinCasts[i]
		c.castIndex[castKey{source: cast.Source, target: cast.Target}] = cast
	}

	// Index operators.
	for i := range BuiltinOperators {
		op := &BuiltinOperators[i]
		c.operByOID[op.OID] = op
		key := operKey{name: op.Name, left: op.Left, right: op.Right}
		c.operByKey[key] = append(c.operByKey[key], op)
	}

	// Index procs.
	for i := range BuiltinProcs {
		p := &BuiltinProcs[i]
		c.procByOID[p.OID] = p
		c.procByName[p.Name] = append(c.procByName[p.Name], p)
	}

	// Create built-in schemas.
	c.addBuiltinSchema(PGCatalogNamespace, "pg_catalog")
	c.addBuiltinSchema(PGToastNamespace, "pg_toast")
	c.addBuiltinSchema(PublicNamespace, "public")

	// Register the built-in plpgsql extension pre-installed by initdb.
	// Like addBuiltinSchema above, OwnerName stays "" because initdb creates
	// plpgsql (oid < FirstNormalObjectId) with zero pg_shdepend rows and pins
	// BOOTSTRAP_SUPERUSERID, so DROP OWNED / REASSIGN OWNED never drop or
	// reassign the built-in plpgsql extension.
	// pg: src/bin/initdb/initdb.c — setup_plpgsql
	// pg: src/backend/catalog/pg_shdepend.c — shdepDropOwned, shdepReassignOwned
	plpgsqlExt := &Extension{
		OID:         13667,
		Name:        "plpgsql",
		SchemaOID:   PGCatalogNamespace,
		Relocatable: false,
		Version:     "1.0",
	}
	c.extensions[plpgsqlExt.OID] = plpgsqlExt
	c.extByName[plpgsqlExt.Name] = plpgsqlExt
	c.addBuiltinLanguages()

	// Register built-in access methods using PG's real OIDs.
	// pg: src/include/catalog/pg_am.dat
	for _, am := range []AccessMethod{
		{OID: 2, Name: "heap", Type: 't'},
		{OID: 403, Name: "btree", Type: 'i'},
		{OID: 405, Name: "hash", Type: 'i'},
		{OID: 783, Name: "gist", Type: 'i'},
		{OID: 2742, Name: "gin", Type: 'i'},
		{OID: 4000, Name: "spgist", Type: 'i'},
		{OID: 3580, Name: "brin", Type: 'i'},
	} {
		a := am // copy for pointer stability
		c.accessMethods[a.OID] = &a
		c.accessMethodByName[a.Name] = &a
	}

	// Default search path: public, pg_catalog (implicit).
	c.searchPath = []string{"public"}

	return c
}

func (c *Catalog) addBuiltinSchema(oid uint32, name string) {
	s := &Schema{
		OID:       oid,
		Name:      name,
		Relations: make(map[string]*Relation),
		Indexes:   make(map[string]*Index),
		Sequences: make(map[string]*Sequence),
	}
	c.schemas[oid] = s
	c.schemaByName[name] = s
}

// ConstraintsOf returns all constraints on the given relation.
func (c *Catalog) ConstraintsOf(relOID uint32) []*Constraint {
	return c.consByRel[relOID]
}

// IndexesOf returns all indexes on the given relation.
func (c *Catalog) IndexesOf(relOID uint32) []*Index {
	return c.indexesByRel[relOID]
}

// GetIndexByOID returns the index with the given OID, or nil.
func (c *Catalog) GetIndexByOID(oid uint32) *Index {
	return c.indexes[oid]
}

// GetSequenceByOID returns the sequence with the given OID, or nil.
func (c *Catalog) GetSequenceByOID(oid uint32) *Sequence {
	return c.sequenceByOID[oid]
}

// TypeByOID returns the type with the given OID, or nil.
func (c *Catalog) TypeByOID(oid uint32) *BuiltinType {
	return c.typeByOID[oid]
}

// LookupCast returns the cast from source to target, or nil.
func (c *Catalog) LookupCast(source, target uint32) *BuiltinCast {
	return c.castIndex[castKey{source: source, target: target}]
}

// LookupOperatorExact returns the operators matching the exact signature.
func (c *Catalog) LookupOperatorExact(name string, left, right uint32) []*BuiltinOperator {
	return c.operByKey[operKey{name: name, left: left, right: right}]
}

// LookupProcByName returns all procs with the given name.
func (c *Catalog) LookupProcByName(name string) []*BuiltinProc {
	return c.procByName[name]
}

// LookupProcByOID returns the proc with the given OID, or nil.
func (c *Catalog) LookupProcByOID(oid uint32) *BuiltinProc {
	return c.procByOID[oid]
}

// GetSchema returns the schema with the given name, or nil.
func (c *Catalog) GetSchema(name string) *Schema {
	return c.schemaByName[name]
}

// GetRelationByOID returns the relation with the given OID, or nil.
func (c *Catalog) GetRelationByOID(oid uint32) *Relation {
	return c.relationByOID[oid]
}

// GetUserProcByOID returns the user-defined function/procedure with the given OID, or nil.
func (c *Catalog) GetUserProcByOID(oid uint32) *UserProc {
	return c.userProcs[oid]
}

// GetRelation returns the relation in the given schema, or nil.
// If schema is empty, the search path is used.
func (c *Catalog) GetRelation(schema, name string) *Relation {
	if schema != "" {
		s := c.schemaByName[schema]
		if s == nil {
			return nil
		}
		return s.Relations[name]
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if s == nil {
			continue
		}
		if r := s.Relations[name]; r != nil {
			return r
		}
	}
	return nil
}

// SetSessionUser sets the session user (the user that authenticated).
// This also resets the current user to match, equivalent to RESET ROLE.
//
// pg: src/backend/utils/init/miscinit.c — SetSessionAuthorization
func (c *Catalog) SetSessionUser(name string) {
	c.sessionUser = name
	c.currentUser = name
	if c.roles != nil {
		c.roles[name] = true
	}
}

// SetRole changes the current user to the given role name.
// In PostgreSQL this triggers search path recomputation when $user is present.
//
// pg: src/backend/commands/variable.c — assign_role
// pg: src/backend/utils/init/miscinit.c — SetCurrentRoleId
func (c *Catalog) SetRole(name string) {
	c.currentUser = name
}

// ResetRole reverts the current user to the session user.
// Equivalent to SET ROLE NONE or RESET ROLE.
//
// pg: src/backend/utils/init/miscinit.c — SetCurrentRoleId (InvalidOid case)
func (c *Catalog) ResetRole() {
	c.currentUser = c.sessionUser
}

// CurrentUser returns the effective current user name.
func (c *Catalog) CurrentUser() string {
	return c.currentUser
}

// SessionUser returns the session user name.
func (c *Catalog) SessionUser() string {
	return c.sessionUser
}

// SetSearchPath sets the schema search path by name.
// Non-existent schemas are accepted and silently skipped at lookup time,
// matching PostgreSQL's behavior.
//
// pg: src/backend/utils/init/postinit.c — InitializeSearchPath
func (c *Catalog) SetSearchPath(schemas []string) {
	c.searchPath = schemas
}

// searchPathWithCatalog resolves the search path to namespace OIDs for
// relation and data type lookups, prepending implicit pg_temp when a temp
// schema exists and pg_catalog if not explicitly listed, and expanding $user to
// the current user name. Non-existent schemas are silently skipped.
//
// pg: src/backend/catalog/namespace.c — preprocessNamespacePath, finalNamespacePath
func (c *Catalog) searchPathWithCatalog() []uint32 {
	return c.resolveSearchPath(true)
}

// routineSearchPathWithCatalog resolves the search path to namespace OIDs for
// function, procedure, aggregate, and operator lookups. Unlike relation/type
// lookup, PostgreSQL never searches the pg_temp schema for routines or
// operators, even where search_path lists it: one there is found only by a
// qualified name.
//
// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates, OpernameGetCandidates
func (c *Catalog) routineSearchPathWithCatalog() []uint32 {
	return c.resolveSearchPath(false)
}

func (c *Catalog) resolveSearchPath(withTemp bool) []uint32 {
	expanded := c.searchPathNames(withTemp)

	// Resolve to OIDs, skipping non-existent schemas and duplicates.
	seen := make(map[uint32]bool, len(expanded))
	oids := make([]uint32, 0, len(expanded))
	for _, name := range expanded {
		if !withTemp && name == "pg_temp" {
			continue
		}
		s := c.schemaByName[name]
		if s == nil {
			continue
		}
		if seen[s.OID] {
			continue
		}
		seen[s.OID] = true
		oids = append(oids, s.OID)
	}
	return oids
}

// searchPathNames returns the names in the search path, schemas that do not
// exist included: what it does not list but every path has, pg_temp and
// pg_catalog, comes first.
//
// pg: src/backend/catalog/namespace.c — finalNamespacePath
func (c *Catalog) searchPathNames(includeImplicitTemp bool) []string {
	names := make([]string, 0, len(c.searchPath)+2)
	if includeImplicitTemp && !slices.Contains(c.searchPath, "pg_temp") && c.schemaByName["pg_temp"] != nil {
		names = append(names, "pg_temp")
	}
	if !slices.Contains(c.searchPath, "pg_catalog") {
		names = append(names, "pg_catalog")
	}
	for _, name := range c.searchPath {
		if name == "$user" {
			// pg: preprocessNamespacePath — "$user" substitution using GetUserId()
			if c.currentUser != "" {
				names = append(names, c.currentUser)
			}
			continue
		}
		names = append(names, name)
	}
	return names
}

func (c *Catalog) ensureTempSchema() *Schema {
	if s := c.schemaByName["pg_temp"]; s != nil {
		return s
	}
	s := &Schema{
		OID:        c.oidGen.Next(),
		Name:       "pg_temp",
		Relations:  make(map[string]*Relation),
		Indexes:    make(map[string]*Index),
		Sequences:  make(map[string]*Sequence),
		Collations: make(map[string]*UserCollation),
	}
	c.schemas[s.OID] = s
	c.schemaByName[s.Name] = s
	return s
}

// creationSchema returns the schema an object qualified by schemaName is
// created in. pg_temp, named or first on the search path, is the session's
// temporary schema, which the first object created in it makes; any other
// name is resolveTargetSchema's.
//
// pg: src/backend/catalog/namespace.c — LookupCreationNamespace,
// QualifiedNameGetCreationNamespace, RangeVarGetCreationNamespace
func (c *Catalog) creationSchema(schemaName string) (*Schema, error) {
	if schemaName == "pg_temp" || schemaName == "" && c.searchPathMakesTempSchema() {
		return c.ensureTempSchema(), nil
	}
	return c.resolveTargetSchema(schemaName)
}

// relationCreationSchema returns the schema a new relation named by rv goes
// into and settles its persistence there: an unqualified temporary relation
// goes into the temporary schema, any relation created there is temporary,
// and no other persistence may go there or temporary one elsewhere. It sets
// rv.Relpersistence to what the relation gets.
//
// pg: src/backend/catalog/namespace.c — RangeVarGetCreationNamespace,
// RangeVarAdjustRelationPersistence
func (c *Catalog) relationCreationSchema(rv *nodes.RangeVar) (*Schema, error) {
	schema, err := c.relationCreationTarget(rv)
	if err != nil {
		return nil, err
	}
	if schema == nil {
		schema = c.ensureTempSchema()
	}
	if c.isTempSchema(schema) {
		rv.Relpersistence = 't'
	}
	return schema, nil
}

// relationCreationTarget is relationCreationSchema without its effects: it
// returns the schema a new relation named by rv would go into, nil for a
// temporary schema its creation would make, or the error the creation
// lookup gives.
func (c *Catalog) relationCreationTarget(rv *nodes.RangeVar) (*Schema, error) {
	var schema *Schema
	temp := rv.Schemaname == "pg_temp" || rv.Schemaname == "" && (rv.Relpersistence == 't' || c.searchPathMakesTempSchema())
	if temp {
		schema = c.schemaByName["pg_temp"]
	} else {
		var err error
		if schema, err = c.resolveTargetSchema(rv.Schemaname); err != nil {
			return nil, err
		}
		temp = c.isTempSchema(schema)
	}
	switch rv.Relpersistence {
	case 't':
		if !temp {
			return nil, &Error{Code: CodeInvalidTableDefinition,
				Message: "cannot create temporary relation in non-temporary schema"}
		}
	case 'u':
		if temp {
			return nil, &Error{Code: CodeInvalidTableDefinition,
				Message: "only temporary relations may be created in temporary schemas"}
		}
	}
	return schema, nil
}

// isTempSchema reports whether s is the session's temporary schema.
func (c *Catalog) isTempSchema(s *Schema) bool {
	return s != nil && s == c.schemaByName["pg_temp"]
}

// dropUnusedTempSchema removes the temporary schema a refused statement made
// and left empty: PostgreSQL rolls the schema's creation back with the
// statement, so a later explicit pg_temp lookup again finds no schema.
//
// pg: src/backend/catalog/namespace.c — AtEOXact_Namespace
func (c *Catalog) dropUnusedTempSchema() {
	s := c.schemaByName["pg_temp"]
	if s == nil || c.schemaHasObjects(s) {
		return
	}
	delete(c.schemas, s.OID)
	delete(c.schemaByName, s.Name)
}

// resolveTargetSchema determines the schema for a DDL operation.
// If schemaName is given, it must exist. Otherwise, the first existing schema in the search path is used.
func (c *Catalog) resolveTargetSchema(schemaName string) (*Schema, error) {
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, errUndefinedSchema(schemaName)
		}
		return s, nil
	}
	// First existing entry in search path, with $user expansion.
	for _, name := range c.searchPath {
		if name == "$user" {
			if c.currentUser != "" {
				name = c.currentUser
			} else {
				continue
			}
		}
		if s := c.schemaByName[name]; s != nil {
			return s, nil
		}
	}
	return nil, errUndefinedSchema("(none)")
}

// searchPathMakesTempSchema reports whether an object created unqualified
// goes into a temporary schema the session has not made yet: pg_temp comes
// before every existing schema on the search path. A lookup of an existing
// object passes over that schema.
//
// pg: src/backend/catalog/namespace.c — preprocessNamespacePath (temp_missing)
func (c *Catalog) searchPathMakesTempSchema() bool {
	for _, name := range c.searchPath {
		if name == "$user" {
			if c.currentUser == "" {
				continue
			}
			name = c.currentUser
		}
		if c.schemaByName[name] != nil {
			return false
		}
		if name == "pg_temp" {
			return true
		}
	}
	return false
}

// addWarning appends a warning to the internal buffer.
func (c *Catalog) addWarning(code, message string) {
	c.warnings = append(c.warnings, Warning{Code: code, Message: message})
}

// UserSchemas returns all user-created schemas (excludes pg_catalog, pg_toast).
// Schemas are returned sorted by OID.
func (c *Catalog) UserSchemas() []*Schema {
	result := make([]*Schema, 0, len(c.schemas))
	for _, s := range c.schemas {
		if s.OID == PGCatalogNamespace || s.OID == PGToastNamespace {
			continue
		}
		result = append(result, s)
	}
	// Sort by OID for deterministic output.
	sort.Slice(result, func(i, j int) bool {
		return result[i].OID < result[j].OID
	})
	return result
}

// AllProcNames returns all unique procedure/function names, sorted.
func (c *Catalog) AllProcNames() []string {
	names := make([]string, 0, len(c.procByName))
	for name := range c.procByName {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// FormatType formats a type OID and typmod into a human-readable type name.
func (c *Catalog) FormatType(typeOID uint32, typmod int32) string {
	return c.formatType(typeOID, typmod)
}

// DrainWarnings returns all accumulated warnings and clears the buffer.
func (c *Catalog) DrainWarnings() []Warning {
	w := c.warnings
	c.warnings = nil
	return w
}

// regclassin finds the relation, sequence or index a regclass literal names.
// It returns 0 for an OID in digits, "-" or a relation PostgreSQL itself
// defines.
//
// pg: src/backend/utils/adt/regproc.c — regclassin
func (c *Catalog) regclassin(text string) (uint32, error) {
	if text != "" && strings.Trim(text, "0123456789") == "" || text == "-" {
		return 0, nil
	}
	parts := regclassParts(text)
	switch {
	case len(parts) == 0:
		return 0, &Error{Code: CodeInvalidName, Message: "invalid name syntax"}
	case len(parts) > 3:
		return 0, &Error{Code: CodeSyntaxError, Message: "improper relation name (too many dotted names): " + text}
	case len(parts) == 3:
		if err := c.checkDatabaseQualifier(parts[0]); err != nil {
			return 0, err
		}
	}
	schema, name, _ := regclassName(text)
	schema = c.relationSchema(schema, name)
	if seq, err := c.findSequence(schema, name); err == nil {
		return seq.OID, nil
	}
	if _, idx, err := c.findIndexRelation(schema, name); err == nil {
		return idx.OID, nil
	}
	rel, err := c.readRelation(schema, name)
	if err != nil {
		// The catalog does not hold PostgreSQL's own indexes and TOAST tables.
		if schema == "pg_catalog" || schema == "pg_toast" || schema == "" && strings.HasPrefix(name, "pg_") {
			return 0, nil
		}
		return 0, err
	}
	if rel.OID < FirstNormalObjectId {
		return 0, nil
	}
	return rel.OID, nil
}

// regclassout formats the relation, sequence or index of oid, qualified
// when the search path does not find it first.
//
// pg: src/backend/utils/adt/regproc.c — regclassout
func (c *Catalog) regclassout(oid uint32) string {
	var schema *Schema
	var name string
	if rel := c.relationByOID[oid]; rel != nil {
		schema, name = rel.Schema, rel.Name
	} else if seq := c.sequenceByOID[oid]; seq != nil {
		schema, name = seq.Schema, seq.Name
	} else if idx := c.indexes[oid]; idx != nil {
		schema, name = idx.Schema, idx.Name
	}
	if found, err := c.regclassin(quoteIdentifier(name)); err == nil && found == oid {
		return quoteIdentifier(name)
	}
	if schema == nil {
		return quoteIdentifier(name)
	}
	return quoteIdentifier(schema.Name) + "." + quoteIdentifier(name)
}

// TypeIsVisible checks whether a type is visible in the current search path.
// A type is visible if its namespace is in the search path and no type with
// the same name appears in an earlier search path entry.
//
// pg: src/backend/catalog/namespace.c — TypeIsVisibleExt
func (c *Catalog) TypeIsVisible(typOID uint32) bool {
	t := c.typeByOID[typOID]
	if t == nil {
		return false
	}

	typNamespace := t.Namespace

	// Quick check: pg_catalog types are always visible.
	if typNamespace == PGCatalogNamespace {
		return true
	}

	// Check if the type's namespace is in the active search path at all.
	searchOIDs := c.searchPathWithCatalog()
	inPath := false
	for _, nsOID := range searchOIDs {
		if nsOID == typNamespace {
			inPath = true
			break
		}
	}
	if !inPath {
		return false
	}

	// It's in the path, but might be hidden by a same-named type earlier.
	// pg: TypeIsVisibleExt — slow check for conflicting types
	typName := t.TypeName
	for _, nsOID := range searchOIDs {
		if nsOID == typNamespace {
			// Found it first in path.
			return true
		}
		// Check if a different type with the same name exists in this namespace.
		if other := c.namedType(nsOID, typName); other != nil {
			// Found something else first in path — hidden.
			return false
		}
	}

	return false
}

// LoadSQL parses SQL and executes all statements into a new Catalog.
// Returns the catalog and the first error encountered (if any).
// On error, the catalog reflects all statements that succeeded before the failure.
func LoadSQL(sql string) (*Catalog, error) {
	return LoadSQLWithVersion(sql, defaultVersion)
}

// LoadSQLWithVersion parses SQL and executes all statements into a new Catalog
// configured for the given PostgreSQL major version.
func LoadSQLWithVersion(sql string, v Version) (*Catalog, error) {
	c := NewWithVersion(v)
	results, err := c.Exec(sql, nil)
	if err != nil {
		return nil, err
	}
	for _, r := range results {
		if r.Error != nil {
			return c, r.Error
		}
	}
	return c, nil
}

// RelationIsVisible checks whether a relation is visible in the current search
// path. A relation is visible if its schema is in the search path and no
// relation with the same name appears in an earlier search path entry.
//
// pg: src/backend/catalog/namespace.c — RelationIsVisibleExt
func (c *Catalog) RelationIsVisible(relOID uint32) bool {
	rel := c.relationByOID[relOID]
	if rel == nil {
		return false
	}
	if rel.Schema == nil {
		return false
	}

	relNamespace := rel.Schema.OID

	// Quick check: pg_catalog relations are always visible.
	if relNamespace == PGCatalogNamespace {
		return true
	}

	// Check if the relation's namespace is in the active search path.
	searchOIDs := c.searchPathWithCatalog()
	inPath := false
	for _, nsOID := range searchOIDs {
		if nsOID == relNamespace {
			inPath = true
			break
		}
	}
	if !inPath {
		return false
	}

	// Slow check for shadowing.
	// pg: RelationIsVisibleExt — check for conflicting relations
	relName := rel.Name
	for _, nsOID := range searchOIDs {
		if nsOID == relNamespace {
			return true
		}
		// Check if a relation with the same name exists in this namespace.
		schema := c.schemas[nsOID]
		if schema == nil {
			continue
		}
		for _, r := range schema.Relations {
			if r.Name == relName {
				return false
			}
		}
		// Also check sequences (they appear in pg_class too).
		for _, s := range schema.Sequences {
			if s.Name == relName {
				return false
			}
		}
	}

	return false
}
