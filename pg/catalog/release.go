package catalog

import (
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Version identifies the PostgreSQL major release whose DDL and catalog
// semantics a Catalog simulates. Zero stands for defaultVersion.
type Version int

// The major releases Bytebase supports, from the oldest.
const (
	PG12 Version = 12
	PG13 Version = 13
	PG14 Version = 14
	PG15 Version = 15
	PG16 Version = 16
	PG17 Version = 17
	PG18 Version = 18
)

// defaultVersion is the release a catalog simulates when it is given none,
// as for a server whose version is unknown: the newest. A review then
// refuses no statement for syntax or behavior an older release lacks, which
// the server may well have, and what omni writes for such a server keeps to
// what every release takes wherever the facts allow it.
const defaultVersion = PG18

// A release is what a PostgreSQL major release does that another does not,
// in the terms the catalog's code asks. newRelease is the one place a
// release number decides anything: code reads c.release, and never compares
// c.Version() with a release.
//
// A difference between releases is written so:
//   - A field is named for the behavior, not the release. Its comment says
//     from which release it holds and where PostgreSQL made the change. The
//     statements the catalog runs and the migrations it writes read the same
//     field, so what the catalog refuses and what a migration avoids agree.
//   - The branch on a field goes where PostgreSQL made the change, in the
//     function that follows the one PostgreSQL changed.
//   - The catalog keeps one model, in the newest release's shape. An older
//     release restricts what a statement may write or see; it is not a second
//     model.
//   - Data that differs by release, such as the system relations or the
//     syntax a release added, is chosen here, not where it is read.
//
// The DDL corpus in testdata/exec holds what each release from 12 to 18 does
// with each statement, the evidence for each field.
type release struct {
	// notNullConstraints (18): a NOT NULL column holds a not-null constraint
	// of its own (pg_constraint.contype 'n'), with a name, NO INHERIT, NOT
	// VALID and the locality and inheritance count of its copies. SET and
	// DROP NOT NULL walk the inheritance tree by those constraints, a
	// primary key's columns get one, and merging a parent's into a child's
	// checks them. Before, NOT NULL is the column's attnotnull alone.
	// Parse analysis gives a serial, identity or primary key column the
	// not-null constraint it needs unless it writes one, so a NULL anywhere
	// beside one conflicts. Before, a serial appends NOT NULL after its
	// default, which conflicts with a NULL written ahead of it, and a primary
	// key takes NULL.
	//
	// pg: src/backend/catalog/heap.c — AddRelationNotNullConstraints
	// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull, dropNotNullConstraintTree, ATPrepAddPrimaryKey, MergeConstraintsIntoExisting
	// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition
	notNullConstraints bool

	// domainNotNullConstraints (17): a domain's NOT NULL is a constraint of
	// its own besides typnotnull (pg_constraint.contype 'n'), with a name
	// given or chosen as <domain>_not_null, which ALTER DOMAIN ... DROP and
	// RENAME CONSTRAINT and COMMENT ON CONSTRAINT find, VALIDATE CONSTRAINT
	// refuses (42809), and another constraint of the domain may not take
	// (42710). Before, NOT NULL is typnotnull alone.
	//
	// pg: src/backend/commands/typecmds.c — domainAddNotNullConstraint, AlterDomainNotNull, AlterDomainDropConstraint, AlterDomainValidateConstraint
	domainNotNullConstraints bool

	// opaquePseudoType (before 13): the pseudo-type opaque exists, and a
	// function that takes or returns it is given the type a type's input
	// or output, a trigger or a language handler needs, with a warning.
	//
	// pg: src/include/catalog/pg_type.dat:550 (REL_12_22) — opaque
	// pg: src/backend/commands/typecmds.c:1722 (REL_12_22) — findTypeInputFunction, findTypeOutputFunction
	// pg: src/backend/commands/trigger.c:716 (REL_12_22) — CreateTrigger
	opaquePseudoType bool

	// domainNotNullOnce (18): CREATE DOMAIN refuses a second NOT NULL and a
	// NOT NULL marked NO INHERIT.
	//
	// pg: src/backend/commands/typecmds.c — DefineDomain
	domainNotNullOnce bool

	// partitionCmdsCheckRelKind (18): ALTER TABLE checks, with the other
	// subcommands' relation kinds, that ATTACH and DETACH PARTITION name a
	// partitioned table and that SET LOGGED and SET UNLOGGED do not. Before,
	// later checks refused them, with other codes.
	//
	// pg: src/backend/commands/tablecmds.c — ATPrepCmd, ATSimplePermissions
	partitionCmdsCheckRelKind bool

	// alterConstraintClauses (18): ALTER CONSTRAINT changes a constraint's
	// enforceability and a not-null constraint's inheritability besides a
	// foreign key's deferrability, refuses ONLY on a partitioned table, and
	// refuses a partition's copy of a constraint with 55000. Before, it
	// altered a foreign key alone, and refused a copy with XX000.
	//
	// pg: src/backend/commands/tablecmds.c — ATExecAlterConstraint
	alterConstraintClauses bool

	// notEnforcedConstraints (18): attaching a partition refuses a foreign
	// key whose enforceability differs from the parent's.
	//
	// pg: src/backend/commands/tablecmds.c — tryAttachPartitionForeignKey
	notEnforcedConstraints bool

	// notValidPartitionedForeignKeys (18): a partitioned table takes a NOT
	// VALID foreign key, and attaching a partition takes the partition's NOT
	// VALID foreign key as the copy of the parent's, valid when the parent's
	// is. Before, the first is refused (42809), and the second is no copy, so
	// the parent's is copied beside it.
	//
	// pg: src/backend/commands/tablecmds.c — ATAddForeignKeyConstraint, tryAttachPartitionForeignKey
	notValidPartitionedForeignKeys bool

	// partitionForeignKeyNumberedNames (18): a partition's copy of a foreign
	// key whose name the partition holds already is named with _1, _2, ...
	// after the parent's name. Before, it is named from the partition and its
	// columns, as an unnamed foreign key is.
	//
	// pg: src/backend/commands/tablecmds.c — addFkConstraint
	partitionForeignKeyNumberedNames bool

	// addColumnTransformedAtRun (13): ALTER TABLE transforms ADD COLUMN when
	// the subcommand runs, after IF NOT EXISTS found the column missing, so a
	// column it skips has no name looked up. Before, every subcommand was
	// transformed before any ran: a skipped column's type and collation are
	// looked up, and its CHECK and FOREIGN KEY constraints run as subcommands
	// of their own; only its default is never read.
	//
	// pg: src/backend/commands/tablecmds.c — ATParseTransformCmd
	// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (12: transformAlterTableStmt)
	addColumnTransformedAtRun bool

	// addColumnRefusesSetof (17): ALTER TABLE ADD COLUMN and ALTER TYPE ADD
	// ATTRIBUTE build the column with BuildDescForRelation, which refuses a
	// SETOF column (42P16) as CREATE TABLE does. Before, ATExecAddColumn
	// looked the type up itself and ignored SETOF: the column takes the
	// element type.
	//
	// pg: src/backend/commands/tablecmds.c — ATExecAddColumn, BuildDescForRelation
	addColumnRefusesSetof bool

	// partitionGenerationExpressions (16): a column definition of CREATE
	// TABLE ... PARTITION OF may give a generation expression, which
	// MergeAttributes then holds to the parent's column. Before, parse
	// analysis refuses it (0A000).
	//
	// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition
	partitionGenerationExpressions bool

	// foldsNullIf (14): the planner folds a NULLIF: one whose first
	// argument is NULL to it, and one of constants under an immutable
	// equality to its value. Before, a NULLIF stays as written.
	//
	// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_NullIfExpr)
	foldsNullIf bool

	// restrictedIndexSearchPath (17): CREATE INDEX checks its expressions
	// and predicate with search_path set to pg_catalog, pg_temp, so the
	// string body of a SQL function the planner inlines there is analyzed
	// on that path, and one naming an object of another schema unqualified
	// fails as the lookup does (42883 for a function).
	//
	// pg: src/backend/commands/indexcmds.c — DefineIndex (RestrictSearchPath)
	restrictedIndexSearchPath bool

	// dependentTypesExtensionMembers (17): an implicit array type, a
	// multirange and a relation's row type are members of an extension of
	// their own, and ALTER EXTENSION ADD and DROP take a type's array and
	// multirange, and a relation's row type and its array, along with it.
	// Before, an implicit array and a relation's row type belong to no
	// extension but through their type or relation (a multirange is a
	// member from 14), and ADD and DROP change the object named alone.
	//
	// pg: src/backend/catalog/pg_type.c — GenerateTypeDependencies
	// pg: src/backend/commands/extension.c — ExecAlterExtensionContentsRecurse
	dependentTypesExtensionMembers bool

	// returningOldNew (18): OLD and NEW in a RETURNING list, or the aliases
	// RETURNING WITH (...) gives them, name the target's row before and after
	// the change.
	//
	// pg: src/backend/parser/parse_clause.c — transformReturningClause
	returningOldNew bool

	// arrayNameSuffixes (16): when _name is taken, makeArrayTypeName names
	// an array type _name_1, _name_2, ... Before, it prepends underscores
	// until the name is free, and fails 42710 when 62 do not free one.
	//
	// pg: src/backend/catalog/pg_type.c — makeArrayTypeName
	arrayNameSuffixes bool

	// renameTriggerRecurses (15): ALTER TRIGGER ... RENAME on a partitioned
	// table renames its partitions' clones of the trigger too, refuses to
	// rename a clone, and takes the trigger's own name as nothing to do.
	// Before, it renames the one trigger, a clone too, and looks for the new
	// name first, the trigger's own included (42710), then for the trigger.
	//
	// pg: src/backend/commands/trigger.c:1580 (REL_15_20) — renametrig
	// pg: src/backend/commands/trigger.c:1467 (REL_14_25) — renametrig
	renameTriggerRecurses bool

	// enableTriggerByParent (15): ENABLE and DISABLE TRIGGER on a
	// partitioned table pass the mode on to each partition's clones of the
	// table's row triggers, found by the trigger they were cloned from.
	// Before, they reach the partition's trigger of the same name, which
	// must exist (42704): a clone renamed, or the internal trigger of a
	// deferrable key, which each partition's key has under a name of its
	// own, refuses the statement.
	//
	// pg: src/backend/commands/trigger.c:1833 (REL_18_7) — EnableDisableTrigger
	// pg: src/backend/commands/trigger.c:1656 (REL_14_25) — EnableDisableTriggerNew
	enableTriggerByParent bool

	// userTriggersSkipClones (before 13): ENABLE and DISABLE TRIGGER USER
	// leave a trigger cloned to a partition, an internal one, which a
	// partitioned table's USER then fails to find on its partitions (42704).
	// From 13 an internal trigger cloned from another is no system trigger.
	//
	// pg: src/backend/commands/trigger.c:1855 (REL_12_22) — EnableDisableTriggerNew
	// pg: src/backend/commands/trigger.c:1517 (REL_13_23) — EnableDisableTriggerNew
	userTriggersSkipClones bool

	// triggerCloneRenameNotSupported (18): the refusal to rename a
	// partition's clone of a trigger carries 0A000; 15 to 17 raise it with
	// no SQLSTATE (XX000).
	//
	// pg: src/backend/commands/trigger.c:1540 (REL_18_7) — renametrig
	triggerCloneRenameNotSupported bool

	// partitionedBeforeRowTriggers (13): a partitioned table may have a
	// BEFORE ... FOR EACH ROW trigger. Before, it is refused (42809).
	//
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (12: CreateTrigger)
	partitionedBeforeRowTriggers bool

	// wholeRowTriggerWhenCloned (13): a partitioned table's row trigger
	// whose WHEN condition reads OLD or NEW as a whole row is created on its
	// partitions. Before, map_partition_varattnos finds the whole-row
	// reference and creating the trigger on a partition, by CREATE TRIGGER,
	// CREATE TABLE ... PARTITION OF or ATTACH PARTITION, fails (XX000).
	//
	// pg: src/backend/commands/trigger.c — CreateTrigger (12)
	// pg: src/backend/commands/tablecmds.c — CloneRowTriggersToPartition (12)
	wholeRowTriggerWhenCloned bool

	// sqlFunctionResultCoerced (13): a SQL function's result columns are
	// coerced to the types it returns by assignment, so a record becomes a
	// composite type field by field and may be refused for a field (42846).
	// Before, a column must be binary coercible to its type, which a record
	// never is to a composite type (42P13). omni holds other types to
	// assignment on every release.
	//
	// pg: src/backend/executor/functions.c — check_sql_fn_retval,
	// coerce_fn_result_column (13)
	sqlFunctionResultCoerced bool

	// foreignTableTruncateTriggers (16): a foreign table may have a TRUNCATE
	// trigger. Before, it is refused (42809).
	//
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
	foreignTableTruncateTriggers bool

	// unloggedSequences (15): a sequence may be unlogged. A serial or
	// identity column's sequence takes its table's persistence, or the one
	// LOGGED or UNLOGGED in its options gives. Before, it is permanent, and
	// temporary only when it is created in the temporary schema.
	//
	// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts
	unloggedSequences bool

	// matviewCreatedRestricted (12-16): CREATE MATERIALIZED VIEW creates its
	// relation inside the security-restricted operation that runs the query,
	// where DefineRelation refuses a temporary relation (42501): one in
	// pg_temp. From 17 it creates the relation with no data and then
	// refreshes it, so the relation is made outside the restriction.
	//
	// pg: src/backend/commands/createas.c — ExecCreateTableAs
	// pg: src/backend/commands/tablecmds.c — DefineRelation
	matviewCreatedRestricted bool

	// viewColumnCollationChecked (15): CREATE OR REPLACE VIEW refuses to
	// change an existing column's collation (42P16), as it refuses to change
	// its type. Before, it takes the new query and leaves the column's
	// collation as it was.
	//
	// pg: src/backend/commands/view.c:320 (REL_15_20) — checkViewTupleDesc
	viewColumnCollationChecked bool

	// postfixOperators (12-13): an operator may take a left argument alone,
	// a postfix operator (oprkind 'r'), and DefineOperator refuses one with
	// no argument as "at least one of leftarg or rightarg must be
	// specified". From 14 an operator needs its right argument, and
	// LookupOperName refuses a lookup without one with 42601 rather than
	// finding nothing (42883).
	//
	// pg: src/backend/commands/operatorcmds.c — DefineOperator
	// pg: src/backend/parser/parse_oper.c — LookupOperName
	postfixOperators bool

	// operatorLinkChecks (14): OperatorCreate keeps the commutator and
	// negator links of the shell it fills, refuses a link that would break
	// one another operator holds or join operators of different result
	// types, and refuses a shell as its own negator. Before, it checks the
	// attributes against the arguments before it looks anything up, fills a
	// shell's links in afresh, and links the other operators back only where
	// they hold no link, with no error.
	//
	// pg: src/backend/catalog/pg_operator.c — OperatorCreate, UpdateOperatorLinks
	operatorLinkChecks bool

	// conversionFuncReturnsInteger (14): CREATE CONVERSION looks its
	// function up by six arguments, (integer, integer, cstring, internal,
	// integer, boolean), and refuses one that does not return integer.
	// Before, by the first five, and one that does not return void. The
	// catalog holds the built-in conversion functions in 14's shape.
	//
	// pg: src/backend/commands/conversioncmds.c — CreateConversionCommand
	conversionFuncReturnsInteger bool

	// conversionRefusesSQLASCII (13): CREATE CONVERSION refuses SQL_ASCII
	// as either encoding (42P17). Before, it takes it, and pg_catalog holds
	// four conversion functions for it, which 13 dropped: ascii_to_mic,
	// ascii_to_utf8, mic_to_ascii and utf8_to_ascii.
	//
	// pg: src/backend/commands/conversioncmds.c — CreateConversionCommand
	// pg: src/include/catalog/pg_conversion.dat
	conversionRefusesSQLASCII bool

	// longEncodingNameRefused (before 13): an encoding name of NAMEDATALEN
	// bytes or more is refused as too long (42622). From 13 it names no
	// encoding.
	//
	// pg: src/backend/utils/mb/encnames.c:570 (REL_12_22) — pg_char_to_encoding
	longEncodingNameRefused bool

	// alterOperatorLinks (17): ALTER OPERATOR ... SET sets the commutator,
	// the negator, MERGES and HASHES where they are not set yet. Before,
	// only the estimators may change, and the others are refused (42601).
	//
	// pg: src/backend/commands/operatorcmds.c — AlterOperator
	alterOperatorLinks bool

	// funcLookupByKind (14): a lookup of a routine by name heeds the kind
	// of routine it wants. LookupFuncName, which finds the function of an
	// operator and of an estimator, finds functions alone, and a routine
	// named with no argument list (ALTER FUNCTION f OWNER TO r) is the one
	// routine of that name of the kind the statement names: a procedure of
	// the name is not a function, and does not make the name ambiguous.
	// Before, both find a routine of any kind, and the name with no list
	// must give one routine, which then fails as of the wrong kind (42809).
	//
	// pg: src/backend/parser/parse_func.c — LookupFuncName, LookupFuncWithArgs, LookupFuncNameInternal
	funcLookupByKind bool

	// procedureOutArgs (14): a procedure may have OUT arguments, and a
	// procedure or a routine named with a list of argument types and no
	// argument modes is looked for by all its arguments, OUT ones too, as
	// well as by its input arguments, so DROP PROCEDURE p(int, int) finds
	// p(IN int, OUT int); a hit both ways on two routines is ambiguous.
	// Before, a procedure's OUT argument is refused (0A000) and the list
	// names input arguments alone.
	//
	// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list
	// pg: src/backend/parser/parse_func.c — LookupFuncWithArgs (include_out_arguments)
	procedureOutArgs bool

	// parameterPrivileges (15): GRANT and REVOKE take ON PARAMETER and the
	// privileges SET and ALTER SYSTEM. Before, the grammar has neither, and
	// string_to_privilege does not know SET (42601).
	//
	// pg: src/backend/catalog/aclchk.c — string_to_privilege, ExecuteGrantStmt
	parameterPrivileges bool

	// maintainPrivilege (17): string_to_privilege knows MAINTAIN, a
	// relation's privilege. Before, it is unrecognized (42601).
	//
	// pg: src/backend/catalog/aclchk.c — string_to_privilege
	maintainPrivilege bool

	// rulePrivilegeIgnored (until 18): string_to_privilege reads RULE, the
	// privilege 8.2 removed, as no privilege, so granting or revoking it
	// does nothing. From 18 it is unrecognized (42601).
	//
	// pg: src/backend/catalog/aclchk.c — string_to_privilege (REL_17_12)
	rulePrivilegeIgnored bool

	// statisticsExpressions (14): CREATE STATISTICS takes expressions,
	// which transformStatsStmt analyzes before the relation's kind is
	// checked, counts its columns and expressions before it reads them,
	// and refuses two equal expressions (42701). Before, it takes simple
	// column references alone, refusing anything else unread (0A000), and
	// counts the columns as it reads them; it checks the number of them
	// and their duplicates before the statistics kinds.
	//
	// pg: src/backend/commands/statscmds.c — CreateStatistics
	// pg: src/backend/parser/parse_utilcmd.c — transformStatsStmt
	statisticsExpressions bool

	// multirangeOwnerFollowsRange (17): ALTER TYPE ... OWNER TO refuses a
	// multirange type (42809), whose owner its range type's sets. Before,
	// it changes the multirange type's alone, and a range's leaves its
	// multirange's as it was.
	//
	// pg: src/backend/commands/typecmds.c — AlterTypeOwner
	multirangeOwnerFollowsRange bool

	// multirangeConstructors (14): CREATE TYPE AS RANGE makes, beside the
	// range's two constructor functions, its multirange's three, named for
	// the multirange and put in the range's schema, which a routine of that
	// name and argument types there refuses (42723). Before, there is no
	// multirange.
	//
	// pg: src/backend/commands/typecmds.c — DefineRange, makeMultirangeConstructors
	multirangeConstructors bool

	// baseTypeShellRequired (13): a CREATE TYPE that defines a base type
	// fills the shell type its I/O functions were made for, and refuses a
	// missing one (42710), and each of the input, output, receive and send
	// functions has its result checked as it is found. Before, a missing
	// shell is made then, which no output function takes yet (42883), and
	// the four results are checked once all four are found.
	//
	// pg: src/backend/commands/typecmds.c — DefineType, findTypeInputFunction, findTypeOutputFunction
	baseTypeShellRequired bool

	// rangeCanonicalShellRequired (13): CREATE TYPE AS RANGE with a
	// CANONICAL function refuses a missing shell type (42P17). Before, the
	// range makes the shell then, which no function takes yet (42883).
	//
	// pg: src/backend/commands/typecmds.c — DefineRange
	rangeCanonicalShellRequired bool

	// typeSubscripting (14): a base type may name its subscripting function:
	// CREATE TYPE and ALTER TYPE ... SET take SUBSCRIPT, and a CREATE TYPE
	// with an ELEMENT and no SUBSCRIPT subscripts as raw arrays do, which
	// needs a fixed-length type passed by reference over a fixed-length
	// element (22023). Before, CREATE TYPE warns of SUBSCRIPT as of any
	// attribute it does not know, ALTER TYPE refuses it (42601), and any
	// type may name an ELEMENT.
	//
	// pg: src/backend/commands/typecmds.c — DefineType, AlterType
	typeSubscripting bool

	// renameRuleRefusesReturn (14): ALTER RULE ... RENAME TO "_RETURN"
	// refuses the name, which only a view's ON SELECT rule may have (42P17).
	// A later minor release of each brought it: the pinned 14.25 and 18.7
	// refuse, 14.20 and 17.7 do not.
	//
	// pg: src/backend/rewrite/rewriteDefine.c — RenameRewriteRule
	renameRuleRefusesReturn bool

	// tablesBecomeViews (before 16): an ON SELECT rule may be given to a
	// table, which then becomes a view, unless it is partitioned or a
	// partition (42809) or has rows, triggers, indexes, inheritance children
	// or parents, row security or policies (55000). From 16, only a view
	// takes an ON SELECT rule (42809).
	//
	// pg: src/backend/rewrite/rewriteDefine.c:402 (REL_15_20) — DefineQueryRewrite
	// pg: src/backend/rewrite/rewriteDefine.c:321 (REL_16_16) — DefineQueryRewrite
	tablesBecomeViews bool

	// oldViewRuleNames (before 14): an ON SELECT rule named "_RET" and its
	// relation's name, as views' rules were named before 7.3, is taken as
	// "_RETURN". A later minor release of 14 to 17 dropped it: the pinned
	// 14.25 refuses the name (42P17), 14.20 and 15.14 do not.
	//
	// pg: src/backend/rewrite/rewriteDefine.c:403 (REL_13_23) — DefineQueryRewrite
	oldViewRuleNames bool

	// indexAMs are what the handlers of PostgreSQL's index access methods
	// answer CREATE OPERATOR CLASS, ALTER OPERATOR FAMILY and the index
	// build, by handler name: 13 added the options support function to
	// every method and the equal-image function to btree; 14 added
	// amadjustmembers, a gist support function, spgist's storage type and
	// spgist's INCLUDE columns; 18 added btree's skip support and a gist
	// support function.
	//
	// pg: src/backend/access/nbtree/nbtree.c — bthandler (and the other handlers)
	indexAMs map[string]indexAMRoutine

	// amPropertySupportChecks (18): assignProcTypes checks the support
	// functions of an access method that orders or hashes by what its handler
	// answers (amcanorder, amcanhash), and its messages say "ordering".
	// Before, it checks those of the built-in btree and hash methods alone, by
	// their OIDs, and says "btree".
	//
	// pg: src/backend/commands/opclasscmds.c — assignProcTypes
	amPropertySupportChecks bool

	// builtinOpFamily reports whether pg_catalog has an operator family of
	// an access method and a name: 13 added xid8's, 14 multirange's, hash
	// record_ops and brin's bloom and minmax-multi families.
	//
	// pg: src/include/catalog/pg_opfamily.dat
	builtinOpFamily func(am, name string) bool

	// builtinOpClass reports whether pg_catalog has an operator class of an
	// access method and a name: 13 added xid8's, 14 multirange's, hash
	// record_ops and brin's bloom and minmax-multi classes.
	//
	// pg: src/include/catalog/pg_opclass.dat
	builtinOpClass func(am, name string) bool

	// publishPartitionedTables (13): a publication takes a partitioned
	// table, whose partitions it publishes without adding them, and the
	// option publish_via_partition_root. Before, it refuses a partitioned
	// table (0A000) and does not know the option (42601).
	//
	// pg: src/backend/catalog/pg_publication.c — check_publication_add_relation
	// pg: src/backend/commands/publicationcmds.c — parse_publication_options, OpenTableList
	publishPartitionedTables bool

	// publishGeneratedColumns (18): a publication's column list may name a
	// stored generated column, and the option publish_generated_columns
	// says whether one is published without a list. Before, a column list
	// refuses every generated column (42P10), and the option is unknown
	// (42601).
	//
	// pg: src/backend/catalog/pg_publication.c — pub_collist_validate
	// pg: src/backend/commands/publicationcmds.c — parse_publication_options
	publishGeneratedColumns bool

	// publicationSetChecksColumnLists (18): ALTER PUBLICATION ... SET TABLE
	// checks the column list of every table it names. Before, it keeps a
	// table the publication holds with the same columns and row filter
	// without checking its list, so a column the list names twice passes
	// there.
	//
	// pg: src/backend/commands/publicationcmds.c — AlterPublicationTables
	publicationSetChecksColumnLists bool

	// partitionBoundCollationChecked (12-13): a partition bound's datum under
	// COLLATE must name the key's collation, or the default one, and a key of
	// a type with no collation takes no COLLATE. From 14 the bound takes the
	// key's collation whatever COLLATE it has.
	//
	// pg: src/backend/parser/parse_utilcmd.c — transformPartitionBoundValue
	partitionBoundCollationChecked bool

	// absentRelOptions are the storage parameters the release does not
	// recognize (22023), which a later one added: deduplicate_items and the
	// insert autovacuum thresholds in 13, a view's security_invoker in 15,
	// and autovacuum_vacuum_max_threshold and
	// vacuum_max_eager_freeze_failure_rate in 18 (relOptionsAdded13...).
	//
	// pg: src/backend/access/common/reloptions.c — parseRelOptionsInternal
	absentRelOptions map[string]bool

	// vacuumIndexCleanupAuto (14): vacuum_index_cleanup is an enum taking
	// auto as well as a boolean. Before, it is a boolean.
	//
	// pg: src/backend/access/common/reloptions.c:505 (REL_14_25) — enumRelOpts
	vacuumIndexCleanupAuto bool

	// indexColumnOptions (12): ALTER INDEX ... ALTER COLUMN SET and RESET
	// set an index column's options as a table column's. From 13 ATPrepCmd
	// takes them on no index (42809).
	//
	// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_SetOptions, AT_ResetOptions)
	indexColumnOptions bool

	// alterForeignTableByRelKind (13): ALTER TABLE transforms a foreign
	// table's subcommands as a foreign table's whichever keyword names it,
	// so a key, unique or exclusion constraint or a foreign key is refused
	// as one a foreign table cannot have (0A000). Before, a foreign table is
	// one only under ALTER FOREIGN TABLE: under ALTER TABLE a key, unique or
	// exclusion constraint becomes an index, which ATPrepCmd refuses on a
	// foreign table, and ATAddForeignKeyConstraint refuses a foreign key
	// (42809 both).
	//
	// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt
	// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_AddIndex), addFkRecurseReferencing
	alterForeignTableByRelKind bool

	// rowTypeUsesWidened (14): changing a row type or domain is refused
	// also for a foreign table's column of it, whose statistics hold values
	// of it, and for an index expression yielding it. Before, the foreign
	// table's own row type is looked through instead, and index expressions
	// are not read.
	//
	// pg: src/backend/commands/tablecmds.c — check_composite_type_dependency, find_missing_composite_type_dependencies (14)
	// pg: src/backend/commands/tablecmds.c — find_composite_type_dependencies (13)
	rowTypeUsesWidened bool

	// usingIndexChecksCollation (13): a key or unique constraint USING
	// INDEX refuses an index whose column collation is not its column's
	// (42809), as it refuses a non-default operator class or ordering.
	// Before, the collation is not compared.
	//
	// pg: src/backend/parser/parse_utilcmd.c — transformIndexConstraint
	usingIndexChecksCollation bool

	// partitionedIdentity (17): a partitioned table's identity column is
	// its partitions' too. ADD, SET and DROP IDENTITY reach every
	// partition, and refuse ONLY on a partitioned table and a partition on
	// its own (42P16), and PARTITION OF copies it. Before, each table's
	// identity is its own.
	//
	// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity, ATExecSetIdentity, ATExecDropIdentity, MergeAttributes
	partitionedIdentity bool

	// persistenceChangedOnce (13): ALTER TABLE refuses a second SET LOGGED
	// or SET UNLOGGED after one that changes the table's persistence
	// (0A000). Before, the last one wins.
	//
	// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_SetLogged, AT_SetUnLogged)
	persistenceChangedOnce bool

	// statementTransitionTablesInherit (13): a table whose statement
	// trigger has transition tables may become an inheritance child or a
	// partition. Before, any trigger with transition tables prevents it
	// (0A000), as a row trigger's still does.
	//
	// pg: src/backend/commands/trigger.c — FindTriggerIncompatibleWithInheritance
	statementTransitionTablesInherit bool

	// primaryKeyRefusesNullsNotDistinct (16): ADD PRIMARY KEY USING INDEX
	// refuses a NULLS NOT DISTINCT index (42P16). Before, 15 takes one.
	//
	// pg: src/backend/catalog/index.c — index_check_primary_key
	primaryKeyRefusesNullsNotDistinct bool

	// childUsingReread (13): ALTER COLUMN TYPE reads its USING expression
	// again for each child table it reaches, against the child under the
	// child's name, as ATParseTransformCmd transforms the subcommand for
	// each table. Before, the expression read against the table ALTER names
	// is mapped to the child's columns, so that table's name still reads it.
	//
	// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_AlterColumnType), ATParseTransformCmd
	// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (12: transformAlterTableStmt)
	childUsingReread bool

	// partitionedDropOnlyRefused (12): ALTER TABLE ONLY on a partitioned
	// table that has partitions refuses DROP NOT NULL and the drop of a
	// CHECK constraint the partitions inherit (42P16). From 18, ONLY leaves
	// the partitions' copies as their own.
	//
	// pg: src/backend/commands/tablecmds.c — ATPrepDropNotNull, ATExecDropConstraint
	partitionedDropOnlyRefused bool

	// arrayDimensionsLimited (16): a column's type takes at most 32767
	// array bounds, as attndims holds them (54000). Before, any number is
	// taken.
	//
	// pg: src/backend/commands/tablecmds.c — BuildDescForRelation, ATExecAlterColumnType
	arrayDimensionsLimited bool

	// rewriteChecksRowTypeUses (12): every table rewrite, SET LOGGED and SET
	// UNLOGGED's too, refuses a table whose row type a stored column holds.
	// From 14 only a rewrite that changes column values does.
	//
	// pg: src/backend/commands/tablecmds.c — ATRewriteTables
	rewriteChecksRowTypeUses bool

	// alterTableTransformedFirst (12): ALTER TABLE transforms its
	// subcommands before it checks the kind of relation it alters. ATTACH
	// and DETACH PARTITION of an index that is not partitioned are refused
	// as such (42P17), and ALTER TABLE attaches to a partitioned index as
	// ALTER INDEX does; a USING expression of ALTER COLUMN TYPE is analyzed
	// against the relation's columns, whatever its kind. From 13 the kind is
	// checked first (42809), a bound refuses a partitioned index, and USING
	// is analyzed as its subcommand is prepared.
	//
	// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (12: transformAlterTableStmt)
	// pg: src/backend/parser/parse_utilcmd.c:3302 (REL_12_22) — transformAlterTableStmt, transformPartitionCmd
	alterTableTransformedFirst bool

	// polymorphicFamilies (13): a polymorphic result needs an argument of
	// its own family, anyelement's or anycompatible's, and an anyrange or
	// anymultirange result an argument of one of those two
	// (check_valid_polymorphic_signature); an unknown argument where no
	// range settles anyrange fails with 42804. A call passing an argument of
	// type anyarray itself settles anyarray only where no other argument
	// and no result of the family needs the element type, and one of type
	// anyrange settles nothing. Before, any polymorphic argument lets a
	// polymorphic result be, ProcedureCreate wants an anyrange argument for
	// an anyrange result, that unknown argument fails with 42704, and an
	// anyarray or anyrange argument settles its family wherever no
	// anyelement, anynonarray or anyenum parameter or result is.
	//
	// pg: src/backend/parser/parse_coerce.c — check_valid_polymorphic_signature, enforce_generic_type_consistency
	// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate (12: hasPolyArg)
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (12: anyrangeInParam)
	polymorphicFamilies bool

	// internalCallsRefused (14): a call of a function, or an operator, that
	// takes or returns type internal is refused (0A000) once its argument
	// and result types are settled. Before, nothing refuses it there, and
	// the internal value fails where it is used.
	//
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn
	// pg: src/backend/parser/parse_oper.c — make_op
	internalCallsRefused bool

	// sqlValidatorReadsAllArgs (14): the SQL function validator refuses a
	// pseudo-type among all the arguments, OUT ones too, but a record or
	// record[] output column. Before, it reads the input arguments alone.
	//
	// pg: src/backend/catalog/pg_proc.c — fmgr_sql_validator
	sqlValidatorReadsAllArgs bool

	// ctasNameCheckedFirst (14): CREATE TABLE AS and CREATE MATERIALIZED
	// VIEW refuse a name another relation holds (42P07) before the query
	// runs. Before, only IF NOT EXISTS looks first, and a name is found
	// taken when the relation is created, after each column's collation is
	// checked (42P22).
	//
	// pg: src/backend/commands/createas.c — ExecCreateTableAs (CreateTableAsRelExists)
	ctasNameCheckedFirst bool

	// alterTableForeignByRelkind (13): ALTER TABLE's parse analysis takes a
	// foreign table as one, refusing a key, unique or exclusion constraint
	// on it (0A000), whichever of ALTER TABLE and ALTER FOREIGN TABLE names
	// it. Before, only ALTER FOREIGN TABLE does, and ALTER TABLE goes on to
	// look at the index USING INDEX names.
	//
	// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt (cxt.isforeign)
	alterTableForeignByRelkind bool

	// enumLabelsMultiInsert (16): CREATE TYPE ... AS ENUM inserts its
	// labels in batches, checking each batch's lengths before inserting
	// it, so a label too long (42602) is refused ahead of a label written
	// twice before it (23505). Before, each label is checked and inserted
	// in turn.
	//
	// pg: src/backend/catalog/pg_enum.c — EnumValuesCreate
	enumLabelsMultiInsert bool

	// returnShellPlainNameOnly (14): CREATE FUNCTION in C or internal makes
	// a shell of a return type it does not find only when the name has no
	// array bounds and no type modifier; else the type does not exist
	// (42704). Before, a modifier is refused as a shell's (42601), and an
	// array makes a shell of its element's name.
	//
	// pg: src/backend/commands/functioncmds.c — compute_return_type
	returnShellPlainNameOnly bool

	// aggregateCTEAsVar (13 only): a reference, in a subquery of an
	// aggregate's arguments, to a CTE of the aggregate's query or one
	// above counts as a Var of the CTE's level, so it can lower the
	// aggregate's level and is an outer-level aggregate's lower-level
	// variable in its direct arguments (42803). 12 does not look at CTEs,
	// and 14 refuses them apart (aggregateNestedCTERefused).
	//
	// pg: src/backend/parser/parse_agg.c — check_agg_arguments_walker (13: RangeTblEntry)
	aggregateCTEAsVar bool

	// aggregateNestedCTERefused (14): an aggregate whose arguments, or
	// direct arguments, refer to a CTE below the aggregate's level is
	// refused (0A000 outer-level aggregate cannot use a nested CTE).
	// Recorded on 14.25; 14.20 still does what 13 does.
	//
	// pg: src/backend/parser/parse_agg.c — check_agg_arguments (min_ctelevel)
	aggregateNestedCTERefused bool

	// aggregateArgLimit (14): an aggregate call, as a window function too,
	// takes at most FUNC_MAX_ARGS - 1 (99) arguments (54023), as
	// AggregateCreate allows. Before, a call takes up to FUNC_MAX_ARGS.
	//
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn
	aggregateArgLimit bool

	// mergeAction (17): MERGE_ACTION() is the MERGE support function, a
	// keyword of the grammar. Before, it is a call of a function named
	// merge_action.
	//
	// pg: src/backend/parser/gram.y — func_expr_common_subexpr (MERGE_ACTION)
	mergeAction bool

	// jsonOutputRefusesPseudoTypes (17): a SQL/JSON function's RETURNING
	// clause refuses a pseudo-type. Before, the result is coerced to it, and
	// a coercion that does not exist is refused.
	//
	// pg: src/backend/parser/parse_expr.c — transformJsonOutput
	jsonOutputRefusesPseudoTypes bool

	// attachRefusesIdentity (17): ATTACH PARTITION refuses a table with an
	// identity column (55000), which a partition takes from its parent.
	// Before, it attaches one.
	//
	// pg: src/backend/commands/tablecmds.c:19365 (REL_17_12) — ATExecAttachPartition
	attachRefusesIdentity bool

	// childGeneratedIffParent (16): a column that becomes a parent's child
	// column by ATTACH PARTITION or INHERIT is generated exactly when the
	// parent's is (42804), and a generated one need not have the parent's
	// expression. CREATE TABLE ... INHERITS likewise refuses a generation
	// expression for a column of a plain parent column (42611). Before, a
	// child column may be generated under a plain parent column, two
	// generated columns' expressions must match (42804), and CREATE TABLE
	// refuses a generation expression for a column of a generated parent
	// column (42611), which the catalog judges only for one LIKE copies.
	//
	// pg: src/backend/commands/tablecmds.c — MergeAttributesIntoExisting, MergeAttributes
	childGeneratedIffParent bool

	// generationExpressionsInternal (15): a generated column's expression
	// (its pg_attrdef row) depends internally on the column, so nothing
	// drops it alone: CREATE TABLE ... LIKE, storing a copied default or
	// generation expression over the one a column inherits as generated,
	// fails (2BP01). Before, the dependency is automatic, and the copied
	// expression replaces the generation expression. From 15 the
	// expression depends normally on the columns and objects it uses, so
	// dropping one needs CASCADE (2BP01); before, the column itself depends
	// on them automatically, and a drop of one takes the column along
	// (recordGenerationDeps).
	//
	// pg: src/backend/catalog/pg_attrdef.c — StoreAttrDefault
	// pg: src/backend/catalog/heap.c:2756 (REL_14_25) — StoreAttrDefault
	generationExpressionsInternal bool

	// selfReferencingKeysCloned (13): a partition created or attached
	// under a partitioned table that a foreign key of its own tree
	// references gets that key's row, as for any other key referencing the
	// table, so dropping the partition needs the key gone. Before,
	// CloneFkReferenced skips a key whose table is the parent or the
	// partition, and the partition is dropped alone.
	//
	// pg: src/backend/commands/tablecmds.c:9188 (REL_12_22) — CloneFkReferenced
	selfReferencingKeysCloned bool

	// partitionedExclusion (17): a partitioned table takes an exclusion
	// constraint. Before, transformTableConstraint refuses one (0A000).
	//
	// pg: src/backend/parser/parse_utilcmd.c:904 (REL_12_22) — transformTableConstraint
	partitionedExclusion bool

	// partitionIndexByCompareType (18): DefineIndex matches a unique index
	// to the partition key by the equality operator its access method gives
	// for the compare type, so any method that takes unique indexes will do,
	// and an operator family without one is refused (42704). Before, a
	// unique index other than btree's is refused (0A000), and a btree family
	// without an equality operator just leaves the column unmatched.
	//
	// pg: src/backend/commands/indexcmds.c:1060 (REL_18_7) — DefineIndex
	// pg: src/backend/commands/indexcmds.c:1036 (REL_17_12) — DefineIndex
	partitionIndexByCompareType bool

	// indexClonedOntoPartitions (17): CREATE INDEX on a partitioned table
	// copies the index onto each partition through generateClonedIndexStmt,
	// from the index it made. That refuses one that reads the whole row
	// (0A000), and leaves out a key column's collation that is its type's
	// default, so the partition's column's applies. Before, DefineIndex
	// copies the statement and maps its Vars itself: it fails on a
	// whole-row reference with an internal error (XX000), and the copy keeps
	// the statement's COLLATE clauses.
	//
	// pg: src/backend/commands/indexcmds.c:1484 (REL_16_16) — DefineIndex
	// pg: src/backend/commands/indexcmds.c:1485 (REL_17_12) — DefineIndex
	indexClonedOntoPartitions bool

	// partitionedAccessMethod (17): a partitioned table takes a table access
	// method, which its partitions inherit. Before, DefineRelation refuses
	// USING on one (0A000), and ALTER TABLE its SET ACCESS METHOD (42809).
	//
	// pg: src/backend/commands/tablecmds.c:845 (REL_12_22) — DefineRelation
	// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_SetAccessMethod)
	partitionedAccessMethod bool

	// unloggedPartitionedRefused (18): DefineRelation refuses an UNLOGGED
	// partitioned table (0A000). Before, it makes one.
	//
	// pg: src/backend/commands/tablecmds.c:830 (REL_18_7) — DefineRelation
	unloggedPartitionedRefused bool

	// foreignTableLike (18): CREATE FOREIGN TABLE takes a LIKE clause. Before,
	// transformTableLikeClause refuses one (0A000).
	//
	// pg: src/backend/parser/parse_utilcmd.c:968 (REL_12_22) — transformTableLikeClause
	foreignTableLike bool

	// partitionedRelOptionsRefused (16): a partitioned table's storage
	// parameter is refused as one it cannot take (42809). Before, it is one
	// partitioned_table_reloptions does not know (22023).
	//
	// pg: src/backend/access/common/reloptions.c:2120 (REL_18_7) — partitioned_table_reloptions
	partitionedRelOptionsRefused bool

	// binaryCastRefusesRanges (17): CREATE CAST ... WITHOUT FUNCTION refuses
	// a range or multirange source or target (42P17), as it refuses arrays.
	// Before, one physically laid out as the other type is taken.
	//
	// pg: src/backend/commands/functioncmds.c:1735 (REL_17_12) — CreateCast
	binaryCastRefusesRanges bool

	// extensionSchemaNamesChecked (14): CREATE EXTENSION refuses a target
	// schema, or a required extension's schema, that a search path cannot
	// name as itself: "$user", pg_temp or a temporary schema (42939), and
	// ALTER EXTENSION UPDATE the schema of an extension whose script it
	// runs. Before, the script runs on such a search path.
	//
	// pg: src/backend/commands/extension.c:989 (REL_14_25) — extension_search_path_element_check
	extensionSchemaNamesChecked bool

	// extensionControlPath (18): CREATE EXTENSION and ALTER EXTENSION read
	// a control file through extension_control_path, whose directories must
	// be absolute. Before, the control file is in the installation's
	// directory.
	//
	// pg: src/backend/commands/extension.c:4169 (REL_18_7) — find_in_paths
	extensionControlPath bool

	// identitySequenceByDependency (13): an identity column's sequence is
	// the one its internal dependency names (getIdentitySequence). Before,
	// getOwnedSequence takes every sequence the column owns, so another one
	// OWNED BY the column makes DROP IDENTITY, ALTER COLUMN TYPE and LIKE
	// ... INCLUDING IDENTITY fail (XX000).
	//
	// pg: src/backend/catalog/pg_depend.c:880 (REL_12_22) — getOwnedSequence
	identitySequenceByDependency bool

	// partitionKeyWholeRow (13): a partition key expression may read the
	// table's whole row. Before, it is refused (42P17).
	//
	// pg: src/backend/commands/tablecmds.c:16034 (REL_12_22) — ComputePartitionAttrs
	partitionKeyWholeRow bool

	// sequenceRowTypes (before 14): a sequence has a row type of its name,
	// as a table does. A type name finds it, and ALTER TYPE and OF refuse it
	// as a table's row type (42809); renaming or moving the sequence moves
	// it, which a type of the name refuses (42710). From 14 a sequence has
	// none.
	//
	// pg: src/backend/catalog/heap.c (REL_13_23) — heap_create_with_catalog (reltype)
	sequenceRowTypes bool

	// languageTemplates (before 13): CREATE LANGUAGE of a name pg_pltemplate
	// holds makes that template's language, ignoring what the statement
	// says, and one without HANDLER of any other name is refused (42704).
	// From 13, pg_pltemplate is gone and the grammar reads CREATE LANGUAGE
	// without HANDLER as CREATE EXTENSION.
	//
	// pg: src/backend/commands/proclang.c:76 (REL_12_22) — CreateProceduralLanguage
	// pg: src/backend/parser/gram.y:4333 (REL_13_23) — CreatePLangStmt
	languageTemplates bool

	// dictOptionNumbersKept (from 13): a text search dictionary keeps an
	// option given as a number as one, which ALTER TEXT SEARCH DICTIONARY
	// then hands its template's init method; before 13 it keeps every
	// option as a string, so an Accept = 0 it kept is no longer a Boolean.
	//
	// pg: src/backend/commands/tsearchcmds.c:1568 (REL_12_22) — serialize_deflist
	// pg: src/backend/commands/tsearchcmds.c:1831 (REL_13_23) — buildDefItem
	dictOptionNumbersKept bool

	// collationOptionsOnce (15): CREATE COLLATION refuses an option given
	// twice (42601). Before, a later one replaces an earlier one, whose
	// value is never read; FROM is still refused beside any other option,
	// itself included.
	//
	// pg: src/backend/commands/collationcmds.c:112 (REL_15_20) — DefineCollation
	// pg: src/backend/commands/collationcmds.c:112 (REL_14_25) — DefineCollation
	collationOptionsOnce bool

	// defaultCollationRefreshRefused (15): ALTER COLLATION "default" REFRESH
	// VERSION is refused (XX000): 16 says it cannot refresh the default
	// collation, and 15 fails on the default collation's null locale. Before,
	// the default collation has no version, which has not changed.
	//
	// pg: src/backend/commands/collationcmds.c:421 (REL_16_16) — AlterCollation
	// pg: src/backend/commands/collationcmds.c:382 (REL_15_20) — AlterCollation
	defaultCollationRefreshRefused bool

	// icuCollationLocale (15): CREATE COLLATION of the ICU provider takes its
	// locale from LOCALE alone, which it must give. Before, ICU reads
	// LC_COLLATE and LC_CTYPE as libc does, which LOCALE sets.
	//
	// pg: src/backend/commands/collationcmds.c:187 (REL_15_20) — DefineCollation
	icuCollationLocale bool

	// collationRules (16): CREATE COLLATION takes RULES, an ICU tailoring.
	// Before, it is not a collation attribute (42601).
	//
	// pg: src/backend/commands/collationcmds.c:50 (REL_16_16) — DefineCollation
	collationRules bool

	// builtinCollationProvider (17): the builtin collation provider. Before,
	// PROVIDER = builtin is unrecognized (42P17).
	//
	// pg: src/backend/commands/collationcmds.c:164 (REL_17_12) — DefineCollation
	builtinCollationProvider bool

	// genericOptionNamesChecked (13): the OPTIONS of a foreign-data wrapper,
	// server, user mapping, foreign table or foreign table column refuse a
	// name holding "=" (22023), which the stored "name=value" text could not
	// tell from the value. Before, the name is stored as written and read
	// back up to its first "=".
	//
	// pg: src/backend/commands/foreigncmds.c:83 (REL_13_23) — optionListToArray
	genericOptionNamesChecked bool

	// domainGeneratedRefused (18): CREATE DOMAIN refuses a GENERATED or
	// identity constraint as not supported (0A000). Before, the constraint
	// falls through DefineDomain's switch to an internal error (XX000).
	//
	// pg: src/backend/commands/typecmds.c:1038 (REL_18_7) — DefineDomain
	domainGeneratedRefused bool

	// foreignKeyCollationsChecked (18): a foreign key refuses a pair of
	// columns whose collations differ where either is nondeterministic
	// (42P21). Before, any collations are taken.
	//
	// pg: src/backend/commands/tablecmds.c:11104 (REL_18_7) — ATAddForeignKeyConstraint
	foreignKeyCollationsChecked bool

	// absentTypes are the built-in types the release lacks, which a type
	// name does not find (42704): 13 added xid8, pg_snapshot, regcollation,
	// their arrays and the anycompatible family, and 14 the multirange types
	// and their arrays, anymultirange, anycompatiblemultirange, the BRIN
	// summary types and the arrays of the bootstrap catalogs' row types. The
	// catalog keeps them, as it keeps the routines that take them.
	//
	// pg: src/include/catalog/pg_type.dat (REL_12_22, REL_13_23, REL_14_25)
	absentTypes map[uint32]bool

	// predefinedRole reports whether a role of this name is one of the
	// release's predefined roles, which initdb makes and no statement can
	// drop or rename: 12's eight; from 14 pg_database_owner,
	// pg_read_all_data and pg_write_all_data; from 15 pg_checkpoint; from 16
	// pg_use_reserved_connections and pg_create_subscription; from 17
	// pg_maintain; from 18 pg_signal_autovacuum_worker.
	//
	// pg: src/include/catalog/pg_authid.dat
	predefinedRole func(name string) bool

	// extensionScripts are the scripts CREATE EXTENSION runs for the bundled
	// extensions whose default version on the release makes other objects
	// than on 18 (extension_scripts.go); the package's extensionScripts
	// serves the others. 14 dropped seg's @ and ~ and added postgres_fdw's
	// connection functions, 16 has earthdistance name cube's schema, and 18
	// changes postgres_fdw_get_connections.
	extensionScripts map[string]string

	// extensionControls are the control files and script directories of
	// the extensions the release's source tree builds
	// (extension_controls.tsv), which CREATE and ALTER EXTENSION read for
	// the default version, a fixed schema and the versions installation
	// and update scripts reach.
	extensionControls map[string]*extensionControl

	// systemRelations are the release's system catalogs and the views of
	// pg_catalog and information_schema (system_relations.tsv): 17's columns
	// stand for 12 to 16's, and 15 added pg_parameter_acl and
	// pg_publication_namespace. (12's pg_pltemplate is not held.)
	systemRelations func() *systemRelations

	// gucSettings are the release's configuration parameters
	// (guc_settings.tsv): the names SET takes, when a session may set each,
	// the values it takes and what SHOW writes for them, and the value of
	// each on a stock server, which SET ... FROM CURRENT freezes. Releases
	// add and drop parameters, and change their contexts (a superuser may
	// set allow_system_table_mods from 13) and defaults (password_encryption
	// is scram-sha-256 from 14); minor releases add some too (12.20's
	// restrict_nonsystem_relation_kind).
	gucSettings func() gucSettings

	// tsBuiltins are the text search objects initdb makes in the release
	// (tsearch_builtins.tsv): 13 added the configuration greek, 14 eight
	// more, and 18 estonian, each with its snowball dictionary.
	tsBuiltins func() *tsBuiltins

	// conversionBuiltins are the conversions initdb makes in the release
	// (conversion_builtins.tsv): 13 dropped the four between SQL_ASCII and
	// MULE_INTERNAL or UTF8.
	conversionBuiltins func() []conversionBuiltin

	// refuseSyntax refuses a statement written in syntax a later release
	// added, as this release's grammar does (pg18_syntax.go). It is nil for a
	// release that takes all the syntax the parser reads.
	refuseSyntax func(nodes.Node) error
}

// newRelease returns what release v does.
func newRelease(v Version) release {
	r := release{
		notNullConstraints:                v >= PG18,
		domainNotNullOnce:                 v >= PG18,
		domainNotNullConstraints:          v >= PG17,
		opaquePseudoType:                  v < PG13,
		domainGeneratedRefused:            v >= PG18,
		partitionCmdsCheckRelKind:         v >= PG18,
		alterConstraintClauses:            v >= PG18,
		notEnforcedConstraints:            v >= PG18,
		foreignKeyCollationsChecked:       v >= PG18,
		notValidPartitionedForeignKeys:    v >= PG18,
		partitionForeignKeyNumberedNames:  v >= PG18,
		returningOldNew:                   v >= PG18,
		publishGeneratedColumns:           v >= PG18,
		publicationSetChecksColumnLists:   v >= PG18,
		publishPartitionedTables:          v >= PG13,
		dependentTypesExtensionMembers:    v >= PG17,
		addColumnTransformedAtRun:         v >= PG13,
		polymorphicFamilies:               v >= PG13,
		internalCallsRefused:              v >= PG14,
		sqlValidatorReadsAllArgs:          v >= PG14,
		ctasNameCheckedFirst:              v >= PG14,
		alterTableForeignByRelkind:        v >= PG13,
		enumLabelsMultiInsert:             v >= PG16,
		returnShellPlainNameOnly:          v >= PG14,
		aggregateCTEAsVar:                 v == PG13,
		aggregateNestedCTERefused:         v >= PG14,
		aggregateArgLimit:                 v >= PG14,
		mergeAction:                       v >= PG17,
		jsonOutputRefusesPseudoTypes:      v >= PG17,
		addColumnRefusesSetof:             v >= PG17,
		arrayNameSuffixes:                 v >= PG16,
		matviewCreatedRestricted:          v < PG17,
		viewColumnCollationChecked:        v >= PG15,
		unloggedSequences:                 v >= PG15,
		partitionedBeforeRowTriggers:      v >= PG13,
		renameTriggerRecurses:             v >= PG15,
		enableTriggerByParent:             v >= PG15,
		userTriggersSkipClones:            v < PG13,
		triggerCloneRenameNotSupported:    v >= PG18,
		wholeRowTriggerWhenCloned:         v >= PG13,
		sqlFunctionResultCoerced:          v >= PG13,
		foreignTableTruncateTriggers:      v >= PG16,
		partitionBoundCollationChecked:    v < PG14,
		alterTableTransformedFirst:        v < PG13,
		attachRefusesIdentity:             v >= PG17,
		childGeneratedIffParent:           v >= PG16,
		generationExpressionsInternal:     v >= PG15,
		postfixOperators:                  v < PG14,
		operatorLinkChecks:                v >= PG14,
		conversionFuncReturnsInteger:      v >= PG14,
		conversionRefusesSQLASCII:         v >= PG13,
		longEncodingNameRefused:           v < PG13,
		alterOperatorLinks:                v >= PG17,
		funcLookupByKind:                  v >= PG14,
		procedureOutArgs:                  v >= PG14,
		parameterPrivileges:               v >= PG15,
		maintainPrivilege:                 v >= PG17,
		rulePrivilegeIgnored:              v < PG18,
		statisticsExpressions:             v >= PG14,
		multirangeOwnerFollowsRange:       v >= PG17,
		multirangeConstructors:            v >= PG14,
		renameRuleRefusesReturn:           v >= PG14,
		tablesBecomeViews:                 v < PG16,
		oldViewRuleNames:                  v < PG14,
		baseTypeShellRequired:             v >= PG13,
		rangeCanonicalShellRequired:       v >= PG13,
		typeSubscripting:                  v >= PG14,
		partitionGenerationExpressions:    v >= PG16,
		selfReferencingKeysCloned:         v >= PG13,
		partitionedExclusion:              v >= PG17,
		partitionIndexByCompareType:       v >= PG18,
		indexClonedOntoPartitions:         v >= PG17,
		partitionedAccessMethod:           v >= PG17,
		unloggedPartitionedRefused:        v >= PG18,
		foreignTableLike:                  v >= PG18,
		partitionedRelOptionsRefused:      v >= PG16,
		binaryCastRefusesRanges:           v >= PG17,
		extensionSchemaNamesChecked:       v >= PG14,
		extensionControlPath:              v >= PG18,
		languageTemplates:                 v < PG13,
		dictOptionNumbersKept:             v >= PG13,
		partitionKeyWholeRow:              v >= PG13,
		sequenceRowTypes:                  v < PG14,
		identitySequenceByDependency:      v >= PG13,
		collationOptionsOnce:              v >= PG15,
		icuCollationLocale:                v >= PG15,
		defaultCollationRefreshRefused:    v >= PG15,
		collationRules:                    v >= PG16,
		builtinCollationProvider:          v >= PG17,
		genericOptionNamesChecked:         v >= PG13,
		indexColumnOptions:                v < PG13,
		vacuumIndexCleanupAuto:            v >= PG14,
		alterForeignTableByRelKind:        v >= PG13,
		rowTypeUsesWidened:                v >= PG14,
		partitionedIdentity:               v >= PG17,
		usingIndexChecksCollation:         v >= PG13,
		rewriteChecksRowTypeUses:          v < PG14,
		arrayDimensionsLimited:            v >= PG16,
		persistenceChangedOnce:            v >= PG13,
		partitionedDropOnlyRefused:        v < PG18,
		statementTransitionTablesInherit:  v >= PG13,
		childUsingReread:                  v >= PG13,
		primaryKeyRefusesNullsNotDistinct: v >= PG16,
		restrictedIndexSearchPath:         v >= PG17,
		foldsNullIf:                       v >= PG14,
		systemRelations:                   systemRelations17,
		gucSettings:                       gucSettingsOf(int(v)),
		tsBuiltins:                        tsBuiltinsOf(int(v)),
		conversionBuiltins:                conversionBuiltinsOf(int(v)),
	}
	if v < PG15 {
		r.systemRelations = systemRelations14
	}
	r.absentRelOptions = map[string]bool{}
	for _, added := range []struct {
		from  Version
		names []string
	}{{PG13, relOptionsAdded13}, {PG15, relOptionsAdded15}, {PG18, relOptionsAdded18}} {
		if v < added.from {
			for _, name := range added.names {
				r.absentRelOptions[name] = true
			}
		}
	}
	if v < PG14 {
		r.absentTypes = map[uint32]bool{}
		for _, oid := range builtinTypesAdded14 {
			r.absentTypes[oid] = true
		}
		if v < PG13 {
			for _, oid := range builtinTypesAdded13 {
				r.absentTypes[oid] = true
			}
		}
	}
	r.extensionControls = extensionControls()[v]
	switch {
	case v < PG14:
		r.extensionScripts = extensionScripts13
	case v < PG16:
		r.extensionScripts = extensionScripts15
	case v < PG18:
		r.extensionScripts = extensionScripts17
	}
	if v >= PG18 {
		r.systemRelations = systemRelations18
	} else {
		r.refuseSyntax = refusePG18Syntax
	}

	r.amPropertySupportChecks = v >= PG18
	bt := indexAMRoutine{strategies: 5, support: 6, optsProc: 5, canOrder: true, canUnique: true, canMulticol: true,
		canInclude: true, canGetTuple: true, clusterable: true, adjust: amAdjustBtree}
	hash := indexAMRoutine{strategies: 1, support: 3, optsProc: 3, canHash: true, canGetTuple: true, adjust: amAdjustHash}
	gist := indexAMRoutine{support: 12, optsProc: 10, canOrderByOp: true, canMulticol: true, canInclude: true,
		canGetTuple: true, clusterable: true, storage: true, adjust: amAdjustGist}
	gin := indexAMRoutine{support: 7, optsProc: 7, canMulticol: true, storage: true, adjust: amAdjustGin}
	spgist := indexAMRoutine{support: 7, optsProc: 7, canOrderByOp: true, canInclude: true, canGetTuple: true,
		storage: true, adjust: amAdjustSpgist}
	brin := indexAMRoutine{support: 15, optsProc: 5, canMulticol: true, storage: true}
	if v < PG18 {
		bt.support, gist.support = 5, 11
	}
	if v < PG14 {
		gist.support, spgist.storage, spgist.canInclude = 10, false, false
		for _, am := range []*indexAMRoutine{&bt, &hash, &gist, &gin, &spgist} {
			am.adjust = amAdjustNone
		}
	}
	if v < PG13 {
		bt.support, hash.support, gist.support, gin.support, spgist.support = 3, 2, 9, 6, 6
		for _, am := range []*indexAMRoutine{&bt, &hash, &gist, &gin, &spgist, &brin} {
			am.optsProc = 0
		}
	}
	r.indexAMs = map[string]indexAMRoutine{
		"bthandler": bt, "hashhandler": hash, "gisthandler": gist,
		"ginhandler": gin, "spghandler": spgist, "brinhandler": brin,
	}
	r.predefinedRole = func(name string) bool {
		switch name {
		case "pg_monitor", "pg_read_all_settings", "pg_read_all_stats", "pg_stat_scan_tables",
			"pg_read_server_files", "pg_write_server_files", "pg_execute_server_program", "pg_signal_backend":
			return true
		case "pg_database_owner", "pg_read_all_data", "pg_write_all_data":
			return v >= PG14
		case "pg_checkpoint":
			return v >= PG15
		case "pg_use_reserved_connections", "pg_create_subscription":
			return v >= PG16
		case "pg_maintain":
			return v >= PG17
		case "pg_signal_autovacuum_worker":
			return v >= PG18
		}
		return false
	}
	r.builtinOpFamily = func(am, name string) bool {
		key := [2]string{am, name}
		return builtinOpFamilies12[key] || v >= PG13 && builtinOpFamiliesAdded13[key] ||
			v >= PG14 && builtinOpFamiliesAdded14[key]
	}
	r.builtinOpClass = func(am, name string) bool {
		key := [2]string{am, name}
		return builtinOpClasses[key] != nil && (v >= PG13 || !builtinOpClassesAdded13[key]) &&
			(v >= PG14 || !builtinOpClassesAdded14[key])
	}
	return r
}

// NewWithVersion creates a Catalog configured for the given PostgreSQL major
// version. Zero stands for defaultVersion.
func NewWithVersion(v Version) *Catalog {
	c := New()
	c.SetVersion(v)
	return c
}

// Version returns the PostgreSQL major version this catalog simulates.
func (c *Catalog) Version() Version {
	if c.version == 0 {
		return defaultVersion
	}
	return c.version
}

// SetVersion sets the PostgreSQL major version this catalog simulates.
// Zero resets to defaultVersion.
func (c *Catalog) SetVersion(v Version) {
	if v == 0 {
		v = defaultVersion
	}
	// The text search objects the catalog holds keep what statements did
	// to them, and the built-in ones become the new release's.
	var oldBuiltins *nsObjectSet
	if c.nsObjs != nil && v != c.version {
		oldBuiltins = c.builtinNsObjects()
	}
	c.version = v
	c.release = newRelease(v)
	c.setOpaqueType()
	if oldBuiltins != nil {
		c.rebaseNsObjects(oldBuiltins)
	}
}

// ParseVersion returns the release a catalog simulates for a server whose
// version is serverVersion, as pg/driver's SyncInstance records it: major,
// minor and patch from server_version_num, "18.0.7" for PostgreSQL 18.7. It
// also reads server_version's form ("18.7", "18beta1", "18.7 (Debian ...)")
// and a bare server_version_num ("180007"). A release from 12 to 18 is its
// own; one before 12 is PG12, and one after 18 PG18. It returns zero, which a
// catalog reads as defaultVersion and an option leaves unknown, for an empty
// or unreadable version.
func ParseVersion(serverVersion string) Version {
	s := strings.TrimSpace(serverVersion)
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	major, err := strconv.Atoi(s[:end])
	if err != nil || major == 0 {
		return 0
	}
	if end == len(s) && major >= 10000 {
		// server_version_num: 180007 for 18.7, 90624 for 9.6.24.
		major /= 10000
	}
	return min(max(Version(major), PG12), PG18)
}
