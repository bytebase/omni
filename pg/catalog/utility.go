package catalog

import (
	"errors"
	"fmt"
	"maps"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ProcessUtility dispatches a utility (DDL) statement to the appropriate handler.
//
// pg: src/backend/tcop/utility.c — standard_ProcessUtility
func (c *Catalog) ProcessUtility(stmt nodes.Node) error {
	if c.inStatement {
		// A statement a routine body runs (DO, CALL) cascades as one the
		// client sends does.
		if dropsCascading(stmt) {
			return c.processCascading(stmt)
		}
		return c.processUtility(stmt)
	}
	// A statement PostgreSQL refuses changes nothing, being rolled back. The
	// catalog checks what it can before changing anything; the array types a
	// statement moves out of a new type's way before a later check refuses
	// it are renamed back here.
	c.inStatement = true
	defer func() { c.inStatement, c.typeRenames = false, nil }()
	hadTempSchema := c.schemaByName["pg_temp"] != nil
	var err error
	if dropsCascading(stmt) {
		err = c.processCascading(stmt)
	} else {
		err = c.processUtility(stmt)
	}
	if err != nil {
		c.undoTypeRenames()
		if !hadTempSchema {
			c.dropUnusedTempSchema()
		}
	}
	return err
}

// dropsCascading reports whether a statement drops, with CASCADE, what
// depends on what it drops.
func dropsCascading(stmt nodes.Node) bool {
	switch s := stmt.(type) {
	case *nodes.DropStmt:
		return s.Behavior == int(nodes.DROP_CASCADE)
	case *nodes.DropOwnedStmt:
		return s.Behavior == nodes.DROP_CASCADE
	case *nodes.AlterDomainStmt:
		return s.Behavior == nodes.DROP_CASCADE
	case *nodes.AlterTableStmt:
		if s.Cmds == nil {
			return false
		}
		for _, item := range s.Cmds.Items {
			if cmd, ok := item.(*nodes.AlterTableCmd); ok && cmd.Behavior == int(nodes.DROP_CASCADE) {
				return true
			}
		}
	}
	return false
}

// processCascading runs a statement that drops what depends on what it
// drops. A drop that reaches a member of an extension it does not drop
// takes the whole extension instead, with whatever that reaches in turn,
// and a statement any part of which may not go (an extension holding a
// pinned object) changes nothing. The catalog runs the statement on a copy
// of itself first, then drops there each extension the drop took a member
// of, until none is left, and repeats on itself only what the copy took.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_EXTENSION: "transform this deletion request into a delete of this owning object")
func (c *Catalog) processCascading(stmt nodes.Node) error {
	trial := c.Clone()
	trial.inStatement = true
	members := maps.Clone(trial.extensionMembers)
	if err := trial.processUtility(stmt); err != nil {
		return err
	}
	var taken [][]string
	for {
		exts := trial.extensionsLosingMembers(members)
		if len(exts) == 0 {
			break
		}
		members = maps.Clone(trial.extensionMembers)
		if err := trial.removeExtensionObjects(dropExtensionsCascade(exts)); err != nil {
			return err
		}
		taken = append(taken, exts)
	}
	if err := trial.refuseDroppedPinnedNsObjects(c); err != nil {
		return err
	}
	if err := c.processUtility(stmt); err != nil {
		return err
	}
	for _, exts := range taken {
		if err := c.removeExtensionObjects(dropExtensionsCascade(exts)); err != nil {
			return err
		}
	}
	return nil
}

// extensionsLosingMembers returns, sorted, the extensions still installed
// that lost a member of members, the membership the catalog had before.
func (c *Catalog) extensionsLosingMembers(members map[uint32]string) []string {
	seen := map[string]bool{}
	var out []string
	for oid, ext := range members {
		if _, kept := c.extensionMembers[oid]; kept || seen[ext] || c.extByName[ext] == nil {
			continue
		}
		seen[ext] = true
		out = append(out, ext)
	}
	sort.Strings(out)
	return out
}

// dropExtensionsCascade is DROP EXTENSION of the extensions named, CASCADE.
func dropExtensionsCascade(names []string) *nodes.DropStmt {
	list := &nodes.List{}
	for _, name := range names {
		list.Items = append(list.Items, &nodes.String{Str: name})
	}
	return &nodes.DropStmt{RemoveType: int(nodes.OBJECT_EXTENSION), Objects: list, Behavior: int(nodes.DROP_CASCADE)}
}

func (c *Catalog) processUtility(stmt nodes.Node) error {
	if c.release.refuseSyntax != nil && !c.installingSnapshot {
		if err := c.release.refuseSyntax(stmt); err != nil {
			return err
		}
	}
	if err := c.checkDatabaseQualifiers(stmt); err != nil {
		return err
	}
	switch s := stmt.(type) {
	case *nodes.CreateSchemaStmt:
		return c.CreateSchemaCommand(s)
	case *nodes.CreateStmt:
		return c.DefineRelation(s, 'r')
	case *nodes.ViewStmt:
		return c.DefineView(s)
	case *nodes.IndexStmt:
		return c.DefineIndex(s)
	case *nodes.CreateSeqStmt:
		return c.DefineSequence(s)
	case *nodes.AlterSeqStmt:
		return c.AlterSequenceStmt(s)
	case *nodes.CreateEnumStmt:
		return c.DefineEnum(s)
	case *nodes.AlterEnumStmt:
		return c.AlterEnumStmt(s)
	case *nodes.CreateDomainStmt:
		return c.DefineDomain(s)
	case *nodes.AlterDomainStmt:
		return c.AlterDomainStmt(s)
	case *nodes.CreateFunctionStmt:
		return c.CreateFunctionStmt(s)
	case *nodes.CreateTrigStmt:
		return c.CreateTriggerStmt(s)
	case *nodes.CommentStmt:
		return c.CommentObject(s)
	case *nodes.CompositeTypeStmt:
		return c.DefineCompositeType(s)
	case *nodes.CreateRangeStmt:
		return c.DefineRange(s)
	case *nodes.CreateTableAsStmt:
		objType := nodes.ObjectType(s.Objtype)
		if objType == nodes.OBJECT_MATVIEW || objType == nodes.OBJECT_TABLE {
			return c.ExecCreateTableAs(s)
		}
		return errInvalidParameterValue(fmt.Sprintf("unsupported CreateTableAsStmt objtype: %d", s.Objtype))
	case *nodes.RefreshMatViewStmt:
		return c.ExecRefreshMatView(s)
	case *nodes.DropStmt:
		return c.RemoveObjects(s)
	case *nodes.AlterTableStmt:
		return c.AlterTableStmt(s)
	case *nodes.RenameStmt:
		return c.ExecRenameStmt(s)
	case *nodes.GrantStmt:
		return c.ExecGrantStmt(s)
	case *nodes.CreatePolicyStmt:
		return c.CreatePolicy(s)
	case *nodes.AlterPolicyStmt:
		return c.AlterPolicy(s)
	case *nodes.AlterFunctionStmt:
		return c.AlterFunction(s)
	case *nodes.AlterObjectSchemaStmt:
		return c.ExecAlterObjectSchemaStmt(s)
	case *nodes.AlterOwnerStmt:
		return c.ExecAlterOwnerStmt(s)
	case *nodes.TruncateStmt:
		return c.ExecuteTruncate(s)
	case *nodes.AlterTypeStmt:
		// pg: src/backend/commands/typecmds.c — AlterType
		return c.AlterTypeStmt(s)
	case *nodes.DefineStmt:
		// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (DefineStmt cases)
		switch s.Kind {
		case nodes.OBJECT_TYPE:
			return c.DefineType(s)
		case nodes.OBJECT_OPERATOR:
			return c.DefineOperator(s)
		case nodes.OBJECT_AGGREGATE:
			return c.DefineAggregate(s)
		case nodes.OBJECT_COLLATION:
			schemaName, name := qualifiedName(s.Defnames)
			schema, err := c.creationSchema(schemaName)
			if err != nil {
				return err
			}
			defClause, err := c.validateAndFormatCollationDef(s.Definition)
			if err != nil {
				return err
			}
			if name != "" {
				if (schema.Collations != nil && schema.Collations[name] != nil) || (schema.OID == PGCatalogNamespace && isBuiltinCollationName(name)) {
					if s.IfNotExists {
						c.addWarning(CodeWarningSkip, fmt.Sprintf("collation %q already exists, skipping", name))
						return nil
					}
					return errDuplicateObject("collation", name)
				}
				if schema.Collations == nil {
					schema.Collations = make(map[string]*UserCollation)
				}
				schema.Collations[name] = &UserCollation{
					OID:       c.oidGen.Next(),
					Name:      name,
					DefClause: defClause,
					OwnerName: c.currentOwner(),
				}
			}
			return nil
		case nodes.OBJECT_TSPARSER, nodes.OBJECT_TSTEMPLATE, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSCONFIGURATION:
			return c.defineTextSearchObject(s)
		default:
			return nil
		}
	case *nodes.RuleStmt:
		return c.CreateRuleStmt(s)
	case *nodes.CreateCastStmt:
		return c.CreateCast(s)
	case *nodes.CreateForeignTableStmt:
		// CREATE FOREIGN TABLE: delegate to DefineRelation with relkind='f'
		// pg: src/backend/commands/tablecmds.c — DefineRelation (foreign table)
		var schemaName, relName string
		var targetSchema *Schema
		if s.Base.Relation != nil {
			schemaName, relName = s.Base.Relation.Schemaname, s.Base.Relation.Relname
			// DefineRelation reports a refused creation lookup.
			targetSchema, _ = c.relationCreationTarget(s.Base.Relation)
		}
		existed := s.Base.IfNotExists && targetSchema != nil && targetSchema.Relations[relName] != nil
		if !existed && !c.allowImplicitForeignServer {
			if s.Servername == "" || c.foreignServers[s.Servername] == nil {
				return errUndefinedObject("server", s.Servername)
			}
		}
		if err := validateCreateForeignTableConstraints(&s.Base); err != nil {
			return err
		}
		var foreignOpts []string
		if !existed && s.Options != nil {
			var err error
			foreignOpts, err = c.transformGenericOptions(nil, s.Options)
			if err != nil {
				return err
			}
		}
		if err := c.DefineRelation(&s.Base, 'f'); err != nil {
			return err
		}
		if !existed {
			var rel *Relation
			if targetSchema != nil {
				rel = targetSchema.Relations[relName]
			} else {
				rel = c.GetRelation(schemaName, relName)
			}
			if rel != nil && rel.RelKind == 'f' {
				rel.ForeignServer = s.Servername
				rel.ForeignOptions = foreignOpts
			}
		}
		return nil
	case *nodes.CreateStatsStmt:
		// The catalog checks CREATE STATISTICS and keeps no object.
		return c.CreateStatistics(s)
	case *nodes.AlterStatsStmt:
		return c.alterStatistics(s)
	case *nodes.AlterDefaultPrivilegesStmt:
		return c.execAlterDefaultPrivileges(s)
	case *nodes.AlterTSDictionaryStmt:
		return c.alterTSDictionary(s)
	case *nodes.AlterTSConfigurationStmt:
		return c.alterTSConfiguration(s)
	case *nodes.CreateExtensionStmt:
		return c.CreateExtension(s)
	case *nodes.ReindexStmt:
		// REINDEX: no-op for pgddl (physical index rebuild)
		// pg: src/backend/commands/indexcmds.c — ReindexTable etc.
		return nil
	case *nodes.CreateOpClassStmt:
		return c.DefineOpClass(s)
	case *nodes.CreateOpFamilyStmt:
		return c.CreateOpFamily(s)
	case *nodes.AlterOpFamilyStmt:
		return c.AlterOpFamily(s)
	case *nodes.CreateConversionStmt:
		return c.createConversion(s)
	case *nodes.CreateAmStmt:
		return c.CreateAccessMethod(s)
	case *nodes.CreatePublicationStmt:
		return c.CreatePublication(s)
	case *nodes.AlterPublicationStmt:
		return c.AlterPublication(s)
	case *nodes.CreateSubscriptionStmt:
		// CREATE SUBSCRIPTION: no-op for pgddl
		return nil
	case *nodes.AlterSubscriptionStmt:
		// ALTER SUBSCRIPTION: no-op for pgddl
		return nil
	case *nodes.DropSubscriptionStmt:
		// DROP SUBSCRIPTION: no-op for pgddl
		return nil
	case *nodes.CreateTransformStmt:
		return c.CreateTransform(s)
	case *nodes.CreateEventTrigStmt:
		return c.CreateEventTriggerStmt(s)
	case *nodes.AlterEventTrigStmt:
		return c.AlterEventTrigger(s)
	case *nodes.VariableSetStmt:
		// pg: src/backend/tcop/utility.c — standard_ProcessUtility (VariableSetStmt)
		return c.processVariableSet(s)
	case *nodes.TransactionStmt:
		// BEGIN/COMMIT/ROLLBACK: no-op for pgddl
		return nil
	// ---- Foreign data wrappers ----
	case *nodes.AlterExtensionStmt:
		return c.alterExtension(s)
	case *nodes.AlterExtensionContentsStmt:
		return c.alterExtensionContents(s)
	case *nodes.CreateFdwStmt:
		return c.CreateFdwStmt(s)
	case *nodes.AlterFdwStmt:
		return c.AlterFdwStmt(s)
	case *nodes.CreateForeignServerStmt:
		return c.CreateForeignServerStmt(s)
	case *nodes.AlterForeignServerStmt:
		return c.AlterForeignServerStmt(s)
	case *nodes.CreateUserMappingStmt:
		// The catalog keeps no user mapping. Its role and server are
		// checked, then its options unless IF NOT EXISTS may find the
		// mapping and skip them.
		// pg: src/backend/commands/foreigncmds.c — CreateUserMapping
		if _, err := c.checkUserMappingTarget(s.User, s.Servername, false); err != nil {
			return err
		}
		if s.IfNotExists || s.Options == nil {
			return nil
		}
		_, err := c.transformGenericOptions(nil, s.Options)
		return err
	case *nodes.AlterUserMappingStmt:
		// The catalog keeps no user mapping, so the options it holds are
		// unknown.
		// pg: src/backend/commands/foreigncmds.c — AlterUserMapping
		if _, err := c.checkUserMappingTarget(s.User, s.Servername, false); err != nil {
			return err
		}
		return c.checkUnknownGenericOptions(s.Options)
	case *nodes.DropUserMappingStmt:
		// pg: src/backend/commands/foreigncmds.c — RemoveUserMapping
		_, err := c.checkUserMappingTarget(s.User, s.Servername, s.MissingOk)
		return err
	case *nodes.ImportForeignSchemaStmt:
		// The schema to import into, which PostgreSQL looks up after the
		// server. The server is not checked: one of a wrapper an extension
		// the catalog does not bundle provides may be missing from it. What
		// the server answers is not known, so nothing is created.
		// pg: src/backend/commands/foreigncmds.c — ImportForeignSchema
		_, err := c.creationSchema(s.LocalSchema)
		return err

	// ---- Operators/Collations ----
	case *nodes.AlterCollationStmt:
		// ALTER COLLATION ... REFRESH VERSION.
		// pg: src/backend/commands/collationcmds.c — AlterCollation
		name, userOID, err := c.resolveCollationList(s.Collname)
		if err != nil {
			return err
		}
		if userOID == 0 && name == "default" && c.release.defaultCollationRefreshRefused {
			return &Error{Code: CodeInternalError, Message: "cannot refresh version of default collation"}
		}
		return nil
	case *nodes.AlterOperatorStmt:
		return c.AlterOperator(s)

	// ---- Tablespaces ----
	case *nodes.CreateTableSpaceStmt:
		return c.DefineTablespace(s)
	case *nodes.DropTableSpaceStmt:
		return c.RemoveTablespace(s)
	case *nodes.AlterTableSpaceOptionsStmt:
		return c.AlterTablespaceOptions(s)
	case *nodes.AlterTableMoveAllStmt:
		return c.MoveAllTablespaces(s)

	// ---- Roles/Databases ----
	case *nodes.CreateRoleStmt:
		return c.DefineRole(s)
	case *nodes.AlterRoleStmt:
		// ALTER ROLE: no-op for pgddl
		return nil
	case *nodes.AlterRoleSetStmt:
		// ALTER ROLE ... SET: no-op for pgddl
		return nil
	case *nodes.DropRoleStmt:
		return c.RemoveRoles(s)
	case *nodes.GrantRoleStmt:
		// GRANT role TO role: no-op for pgddl
		return nil
	case *nodes.CreatedbStmt:
		// CREATE DATABASE: no-op for pgddl
		return nil
	case *nodes.AlterDatabaseStmt:
		// ALTER DATABASE: no-op for pgddl
		return nil
	case *nodes.AlterDatabaseSetStmt:
		// ALTER DATABASE ... SET: no-op for pgddl
		return nil
	case *nodes.AlterDatabaseRefreshCollStmt:
		// ALTER DATABASE ... REFRESH COLLATION VERSION: no-op for pgddl
		return nil
	case *nodes.DropdbStmt:
		// DROP DATABASE: no-op for pgddl
		return nil

	// ---- Misc DDL ----
	case *nodes.AlterObjectDependsStmt:
		return c.ExecAlterObjectDependsStmt(s)
	case *nodes.CreatePLangStmt:
		return c.CreateProceduralLanguage(s)
	case *nodes.AlterSystemStmt:
		// ALTER SYSTEM: no-op for pgddl
		return nil
	case *nodes.DropOwnedStmt:
		return c.DropOwned(s)
	case *nodes.ReassignOwnedStmt:
		return c.ReassignOwned(s)
	case *nodes.SecLabelStmt:
		// SECURITY LABEL: no-op for pgddl
		return nil

	// ---- Non-DDL utility statements ----
	case *nodes.CopyStmt:
		// COPY: no-op for pgddl
		return nil
	case *nodes.DoStmt:
		return c.checkDo(s)
	case *nodes.ExplainStmt:
		// EXPLAIN: no-op for pgddl
		return nil
	case *nodes.VacuumStmt:
		return c.execVacuum(s)
	case *nodes.ClusterStmt:
		// CLUSTER: no-op for pgddl
		return nil
	case *nodes.CheckPointStmt:
		// CHECKPOINT: no-op for pgddl
		return nil
	case *nodes.DiscardStmt:
		if s.Target == nodes.DISCARD_TEMP || s.Target == nodes.DISCARD_ALL {
			if err := c.checkDiscardTemp(); err != nil {
				return err
			}
		}
		switch s.Target {
		case nodes.DISCARD_TEMP:
			c.discardTempObjects()
		case nodes.DISCARD_ALL:
			clear(c.preparedStmts)
			c.SetSearchPath([]string{"$user", "public"})
			c.defaultTablespace = ""
			c.defaultTableAccessMethod = ""
			c.ResetRole()
			clear(c.sessionSettings) // DISCARD ALL runs RESET ALL
			c.settingsUnfollowed = false
			c.discardTempObjects()
		}
		return nil
	case *nodes.LockStmt:
		// LOCK TABLE: no-op for pgddl
		return nil
	case *nodes.ListenStmt:
		// LISTEN: no-op for pgddl
		return nil
	case *nodes.UnlistenStmt:
		// UNLISTEN: no-op for pgddl
		return nil
	case *nodes.NotifyStmt:
		// NOTIFY: no-op for pgddl
		return nil
	case *nodes.LoadStmt:
		// LOAD: no-op for pgddl
		return nil
	case *nodes.ConstraintsSetStmt:
		// SET CONSTRAINTS: no-op for pgddl
		return nil
	case *nodes.VariableShowStmt:
		// SHOW: no-op for pgddl
		return nil
	case *nodes.CallStmt:
		if err := c.execCall(s.Funccall); !errors.Is(err, errNotRun) {
			return err
		}
		// A procedure the catalog does not run may have set any parameter.
		c.settingsUnfollowed = true
		return nil
	case *nodes.PrepareStmt:
		if s.Name != "" && c.preparedStmts[s.Name] != nil {
			return &Error{
				Code:    CodeDuplicatePstatement,
				Message: fmt.Sprintf("prepared statement %q already exists", s.Name),
			}
		}
		var argTypes []uint32
		fixedParams := s.Argtypes != nil && len(s.Argtypes.Items) > 0
		if s.Argtypes != nil {
			argTypes = make([]uint32, 0, len(s.Argtypes.Items))
			for _, item := range s.Argtypes.Items {
				tn, ok := item.(*nodes.TypeName)
				if !ok {
					continue
				}
				oid, _, err := c.resolveTypeName(tn)
				if err != nil {
					return err
				}
				argTypes = append(argTypes, oid)
			}
		}
		numParams := len(argTypes)
		maxParam := maxParamRefInNode(s.Query)
		const maxPreparedParams = 65535
		if fixedParams && maxParam > numParams && !c.snapshot {
			return &Error{
				Code:    CodeUndefinedParameter,
				Message: fmt.Sprintf("there is no parameter $%d", maxParam),
			}
		}
		if maxParam > maxPreparedParams {
			return &Error{
				Code:    CodeUndefinedParameter,
				Message: fmt.Sprintf("there is no parameter $%d", maxParam),
			}
		}
		if !fixedParams && maxParam > numParams {
			numParams = maxParam
		}
		paramTypes := make([]uint32, numParams)
		copy(paramTypes, argTypes)
		var resultCols []preparedResultCol
		var hasResultCols bool
		if s.Query != nil {
			q, err := c.analyzeStmt(s.Query, AnalyzeOptions{ParamTypes: paramTypes})
			if err != nil {
				return err
			}
			if err := collectQueryParamTypes(q, paramTypes, fixedParams); err != nil && !c.snapshot {
				return err
			}
			for i := range paramTypes {
				if (paramTypes[i] == 0 || paramTypes[i] == UNKNOWNOID) && !c.snapshot {
					return &Error{
						Code:    CodeIndeterminateDatatype,
						Message: fmt.Sprintf("could not determine data type of parameter $%d", i+1),
					}
				}
			}
			if q.DML == nil {
				hasResultCols = true
				for _, te := range q.output() {
					resultCols = append(resultCols, preparedResultCol{
						TypeOID: te.Expr.exprType(),
						TypeMod: te.Expr.exprTypMod(),
					})
				}
			}
		}
		if s.Name != "" {
			if c.preparedStmts == nil {
				c.preparedStmts = make(map[string]*preparedStmt)
			}
			c.preparedStmts[s.Name] = &preparedStmt{
				query:         s.Query,
				argTypes:      paramTypes,
				numParams:     numParams,
				hasResultCols: hasResultCols,
				resultCols:    resultCols,
			}
		}
		return nil
	case *nodes.ExecuteStmt:
		// EXECUTE changes no schema, but PostgreSQL still refuses one that
		// names no prepared statement or passes unfit arguments.
		if c.snapshot {
			return nil
		}
		_, err := c.checkExecuteStmt(s)
		return err
	case *nodes.DeallocateStmt:
		if s.IsAll || s.Name == "" {
			clear(c.preparedStmts)
			return nil
		}
		if c.preparedStmts[s.Name] == nil {
			return &Error{
				Code:    CodeInvalidSQLStatementName,
				Message: fmt.Sprintf("prepared statement %q does not exist", s.Name),
			}
		}
		delete(c.preparedStmts, s.Name)
		return nil

	default:
		return errInvalidParameterValue(fmt.Sprintf("unsupported utility statement: %T", stmt))
	}
}

func isTempSchemaName(name string) bool {
	return name == "pg_temp" || strings.HasPrefix(name, "pg_temp_")
}

func (c *Catalog) discardTempObjects() {
	var tempRels []*Relation
	for _, rel := range c.relationByOID {
		if rel == nil {
			continue
		}
		if rel.Persistence == 't' || (rel.Schema != nil && isTempSchemaName(rel.Schema.Name)) {
			tempRels = append(tempRels, rel)
		}
	}
	for _, rel := range tempRels {
		if c.relationByOID[rel.OID] != nil {
			c.cascadeDropRelation(rel)
		}
	}

	var tempSeqs []*Sequence
	for _, seq := range c.sequenceByOID {
		if seq == nil {
			continue
		}
		if seq.Persistence == 't' || (seq.Schema != nil && isTempSchemaName(seq.Schema.Name)) {
			tempSeqs = append(tempSeqs, seq)
		}
	}
	for _, seq := range tempSeqs {
		if c.sequenceByOID[seq.OID] == nil {
			continue
		}
		if len(c.findNormalDependents('s', seq.OID)) > 0 {
			c.dropDependents('s', seq.OID)
		}
		if c.sequenceByOID[seq.OID] != nil {
			c.removeSequence(seq.Schema, seq)
		}
	}

	for _, sc := range c.schemas {
		if sc == nil || !isTempSchemaName(sc.Name) {
			continue
		}
		c.dropNsObjectsIn(sc)
		c.removeFunctionsInSchema(sc)
		c.removeTypesInSchema(sc)
		for name, idx := range sc.Indexes {
			if idx != nil {
				c.removeIndex(sc, name, idx)
			}
		}
		for name, uc := range sc.Collations {
			if uc != nil {
				delete(sc.Collations, name)
				c.removeDepsOn('L', uc.OID)
			}
		}
	}
}

type maxParamVisitor struct {
	max int
}

func (v *maxParamVisitor) Visit(node nodes.Node) nodes.Visitor {
	if node == nil {
		return nil
	}
	if pr, ok := node.(*nodes.ParamRef); ok && pr.Number > v.max {
		v.max = pr.Number
	}
	return v
}

func maxParamRefInNode(node nodes.Node) int {
	if node == nil {
		return 0
	}
	var v maxParamVisitor
	nodes.Walk(&v, node)
	return v.max
}

// collectQueryParamTypes sets the type of each parameter without one to what
// a use of it in q gives, and refuses a parameter its uses give two types.
//
// pg: src/backend/parser/parse_param.c — variable_coerce_param_hook
func collectQueryParamTypes(q *Query, paramTypes []uint32, fixed bool) error {
	var err error
	walkQueryLevels(q, 0, func(e AnalyzedExpr, _ int) bool {
		p, ok := e.(*ParamExpr)
		if !ok || p.ParamNum < 1 || p.ParamNum > len(paramTypes) || p.ParamType == 0 || p.ParamType == UNKNOWNOID {
			return true
		}
		switch known := &paramTypes[p.ParamNum-1]; {
		case *known == 0 || *known == UNKNOWNOID:
			*known = p.ParamType
		case !fixed && *known != p.ParamType && err == nil:
			err = &Error{Code: CodeAmbiguousParameter, Message: fmt.Sprintf("could not determine data type of parameter $%d", p.ParamNum)}
		}
		return true
	})
	return err
}

func (c *Catalog) validateAndFormatCollationDef(def *nodes.List) (string, error) {
	if def == nil || len(def.Items) == 0 {
		return "", errInvalidObjectDefinition("parameter \"locale\" must be specified")
	}
	seen := make(map[string]bool, len(def.Items))
	var fromList *nodes.List
	var hasLocale, hasLCCollate, hasLCCtype, hasRules bool
	deterministic := true
	var provider, localeVal string
	var parts []string

	// Before 15, an option given again replaces the earlier one, whose
	// value is never read. FROM given twice is still refused below, as
	// FROM beside any other option is.
	//
	// pg: src/backend/commands/collationcmds.c:112 (REL_14_25) — DefineCollation
	last := map[string]int{}
	if !c.release.collationOptionsOnce {
		for i, item := range def.Items {
			if d, ok := item.(*nodes.DefElem); ok {
				last[strings.ToLower(d.Defname)] = i
			}
		}
	}

	for i, item := range def.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		opt := strings.ToLower(d.Defname)
		if j, replaced := last[opt]; replaced && j != i && opt != "from" {
			continue
		}
		if seen[opt] {
			return "", &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
		}
		seen[opt] = true

		switch opt {
		case "from":
			l, ok := d.Arg.(*nodes.List)
			if !ok || len(l.Items) == 0 {
				return "", &Error{Code: CodeSyntaxError, Message: "collation FROM requires a collation name"}
			}
			fromList = l
		case "deterministic":
			b, ok := parseDefElemBoolStrict(d)
			if !ok {
				return "", &Error{Code: CodeSyntaxError, Message: "deterministic requires a Boolean value"}
			}
			deterministic = b
			if b {
				parts = append(parts, "DETERMINISTIC = true")
			} else {
				parts = append(parts, "DETERMINISTIC = false")
			}
		case "rules":
			// RULES is 16's.
			// pg: src/backend/commands/collationcmds.c:50 (REL_16_16) — DefineCollation
			if !c.release.collationRules {
				return "", &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("collation attribute %q not recognized", d.Defname)}
			}
			fallthrough
		case "locale", "lc_collate", "lc_ctype", "provider", "version":
			val, ok := parseDefElemStringStrict(d)
			if !ok {
				return "", &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a string value", opt)}
			}
			switch opt {
			case "locale":
				hasLocale = true
				localeVal = val
			case "lc_collate":
				hasLCCollate = true
			case "lc_ctype":
				hasLCCtype = true
			case "provider":
				provider = strings.ToLower(val)
				val = provider
			case "rules":
				hasRules = true
			}
			parts = append(parts, strings.ToUpper(opt)+" = "+singleQuote(val))
		default:
			return "", &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("collation attribute %q not recognized", d.Defname)}
		}
	}

	// LOCALE beside LC_COLLATE or LC_CTYPE, and FROM beside anything, are
	// refused before any option is read.
	// pg: src/backend/commands/collationcmds.c:68 (REL_18_7) — DefineCollation
	if hasLocale && (hasLCCollate || hasLCCtype) || fromList != nil && len(seen) > 1 {
		return "", &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
	}
	if fromList != nil {
		srcName, srcUserOID, err := c.resolveCollationList(fromList)
		if err != nil {
			return "", err
		}
		if srcUserOID == 0 && srcName == "default" {
			return "", errInvalidObjectDefinition("collation \"default\" cannot be copied")
		}
		if srcUserOID != 0 {
			for _, sc := range c.schemas {
				for _, uc := range sc.Collations {
					if uc != nil && uc.OID == srcUserOID {
						return uc.DefClause, nil
					}
				}
			}
		}
		qParts := make([]string, 0, len(fromList.Items))
		for _, item := range fromList.Items {
			qParts = append(qParts, quoteIdentifier(stringVal(item)))
		}
		return "FROM " + strings.Join(qParts, "."), nil
	}

	// The builtin provider is 17's.
	// pg: src/backend/commands/collationcmds.c:164 (REL_17_12) — DefineCollation
	switch provider {
	case "", "libc", "icu":
	case "builtin":
		if !c.release.builtinCollationProvider {
			return "", errInvalidObjectDefinition(fmt.Sprintf("unrecognized collation provider: %s", provider))
		}
	default:
		return "", errInvalidObjectDefinition(fmt.Sprintf("unrecognized collation provider: %s", provider))
	}
	// The locale the provider reads must be given: the builtin provider's
	// and, from 15, ICU's is LOCALE; libc's, and before 15 ICU's too, are
	// LC_COLLATE and LC_CTYPE, which LOCALE sets both of.
	// pg: src/backend/commands/collationcmds.c:196 (REL_18_7) — DefineCollation
	// pg: src/backend/commands/collationcmds.c:187 (REL_15_20) — DefineCollation
	// pg: src/backend/commands/collationcmds.c:136 (REL_14_25) — DefineCollation
	switch {
	case provider == "builtin" || provider == "icu" && c.release.icuCollationLocale:
		if !hasLocale {
			return "", errInvalidObjectDefinition("parameter \"locale\" must be specified")
		}
	case !hasLocale && !hasLCCollate:
		return "", errInvalidObjectDefinition("parameter \"lc_collate\" must be specified")
	case !hasLocale && !hasLCCtype:
		return "", errInvalidObjectDefinition("parameter \"lc_ctype\" must be specified")
	}
	if provider == "builtin" {
		switch localeVal {
		case "C", "C.UTF-8", "PG_UNICODE_FAST":
		default:
			return "", errInvalidParameterValue(fmt.Sprintf("invalid locale name %q for builtin provider", localeVal))
		}
	}
	if !deterministic && provider != "icu" {
		return "", &Error{
			Code:    CodeFeatureNotSupported,
			Message: "nondeterministic collations not supported with this provider",
		}
	}
	if hasRules && provider != "icu" {
		return "", errInvalidObjectDefinition("ICU rules cannot be specified unless locale provider is ICU")
	}
	sort.Strings(parts)
	return "(" + strings.Join(parts, ", ") + ")", nil
}

// processVariableSet handles SET/RESET variable statements.
//
// pg: src/backend/utils/misc/guc.c — ExecSetVariableStmt
func (c *Catalog) processVariableSet(s *nodes.VariableSetStmt) error {
	if s.Kind == nodes.VAR_RESET_ALL {
		c.SetSearchPath([]string{"$user", "public"})
		c.defaultTablespace = ""
		c.defaultTableAccessMethod = ""
		clear(c.sessionSettings)
		c.settingsUnfollowed = false
		return nil
	}
	switch strings.ToLower(s.Name) {
	case "search_path":
		return c.processSetSearchPath(s)
	case "default_tablespace":
		return c.processSetDefaultTablespace(s)
	case "default_table_access_method":
		return c.processSetDefaultTableAccessMethod(s)
	case "role":
		return c.processSetRole(s)
	}
	return c.setSessionSetting(s)
}

// untrackedSetting is what sessionSettings holds for a parameter the session
// set to a value the catalog cannot write as SHOW would, an interval of SET
// TIME ZONE. No value of a parameter holds a NUL.
const untrackedSetting = "\x00"

// setSessionSetting runs SET, RESET or SET ... TO DEFAULT on a parameter the
// catalog does not model otherwise, and records what SHOW then writes for it
// in sessionSettings. A catalog that is not a snapshot refuses what a stock
// server refuses (gucSettings): an unknown name without a dot, a parameter a
// session cannot change, and a value of the wrong type or outside its range.
// A snapshot's server may hold parameters and values the release's table
// does not, so a snapshot refuses nothing and keeps a value it cannot read
// as written. Every statement runs as a superuser.
//
// pg: src/backend/utils/misc/guc_funcs.c — ExecSetVariableStmt
func (c *Catalog) setSessionSetting(s *nodes.VariableSetStmt) error {
	if s.Kind == nodes.VAR_SET_MULTI {
		return c.setTransactionCharacteristics(s)
	}
	if s.Name == "" {
		return nil
	}
	if c.sessionSettings == nil {
		c.sessionSettings = make(map[string]string)
	}
	g := c.release.gucSettings().lookup(s.Name)
	value, tracked := "", true
	if s.Kind == nodes.VAR_SET_VALUE {
		v, ok, err := flattenGUCArgs(s.Name, g, s.Args)
		if err != nil && !c.snapshot {
			return err
		}
		value, tracked = v, ok && err == nil
	}
	key := gucKey(s.Name)
	if g == nil {
		if !c.snapshot && !strings.Contains(s.Name, ".") {
			return errUnrecognizedSetting(s.Name)
		}
	} else {
		if !c.snapshot {
			if err := g.checkContext(); err != nil {
				return err
			}
		}
		key = gucKey(g.name)
		if s.Kind == nodes.VAR_SET_VALUE && tracked {
			shown, err := g.parse(value)
			switch {
			case err == nil && gucShownAsStock[key]:
				value = g.stock
			case err == nil:
				value = shown
			case !c.snapshot:
				return err
			}
		}
	}
	switch {
	case gucTransactionDefaults[key] != "" && s.Kind != nodes.VAR_SET_CURRENT:
		// Which transaction the setting holds for, the catalog does not see.
		c.sessionSettings[key] = untrackedSetting
	case s.Kind == nodes.VAR_SET_VALUE:
		if !tracked {
			value = untrackedSetting
		}
		c.sessionSettings[key] = value
	case s.Kind == nodes.VAR_SET_DEFAULT, s.Kind == nodes.VAR_RESET:
		delete(c.sessionSettings, key)
	}
	return nil
}

// setTransactionCharacteristics runs SET SESSION CHARACTERISTICS AS
// TRANSACTION, which sets default_transaction_isolation, _read_only and
// _deferrable, and SET TRANSACTION, which sets the current transaction's
// transaction_isolation, _read_only and _deferrable.
//
// pg: src/backend/utils/misc/guc_funcs.c — ExecSetVariableStmt (VAR_SET_MULTI)
func (c *Catalog) setTransactionCharacteristics(s *nodes.VariableSetStmt) error {
	prefix := ""
	switch s.Name {
	case "SESSION CHARACTERISTICS":
		prefix = "default_"
	case "TRANSACTION":
	default:
		return nil // TRANSACTION SNAPSHOT sets no parameter
	}
	if s.Args == nil {
		return nil
	}
	for _, item := range s.Args.Items {
		de, ok := item.(*nodes.DefElem)
		if !ok || de.Arg == nil {
			continue
		}
		set := &nodes.VariableSetStmt{Kind: nodes.VAR_SET_VALUE, Name: prefix + de.Defname, Args: &nodes.List{Items: []nodes.Node{de.Arg}}, IsLocal: s.IsLocal}
		if err := c.setSessionSetting(set); err != nil {
			return err
		}
	}
	return nil
}

// followUnrunCode follows, after the catalog ran or skipped stmt, the
// session's parameters through the code stmt may have run that the catalog
// does not run. A statement that evaluates its expressions once, as a query
// does, has its set_config calls noted (noteSetConfigCalls). Any other that
// calls set_config may store the call, in a view, a default or a prepared
// statement, to run on later statements (settingCode). Once the catalog
// holds such code, a statement that may run it leaves every parameter the
// session did not SET unknown.
func (c *Catalog) followUnrunCode(stmt nodes.Node) {
	switch stmt.(type) {
	case *nodes.SelectStmt, *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt, *nodes.MergeStmt,
		*nodes.CallStmt, *nodes.ExecuteStmt, *nodes.ExplainStmt, *nodes.CopyStmt:
		c.noteSetConfigCalls(stmt)
	default:
		if callsSetConfig(stmt) {
			c.settingCode = true
		}
	}
	if c.settingCode && c.mayRunCode(stmt) {
		c.settingsUnfollowed = true
	}
}

// followEventTriggers leaves every parameter the session did not SET
// unknown before a statement an event trigger may run on, as
// ddl_command_start fires before the statement reads a parameter's value,
// once the catalog holds code that may set one.
//
// pg: src/backend/commands/event_trigger.c — EventTriggerDDLCommandStart
func (c *Catalog) followEventTriggers(stmt nodes.Node) {
	if c.settingCode && len(c.eventTriggers) > 0 && c.mayRunCode(stmt) {
		c.settingsUnfollowed = true
	}
}

// mayRunCode reports whether stmt may run a routine or a stored expression:
// every statement but those that set, show or discard session state, and,
// while the catalog holds no event trigger, those that only define a
// routine, a trigger, a view or a rule, or comment on or grant an object.
func (c *Catalog) mayRunCode(stmt nodes.Node) bool {
	switch stmt.(type) {
	case *nodes.VariableSetStmt, *nodes.VariableShowStmt, *nodes.DiscardStmt:
		return false
	case *nodes.CreateFunctionStmt, *nodes.AlterFunctionStmt, *nodes.CreateTrigStmt,
		*nodes.ViewStmt, *nodes.RuleStmt, *nodes.CommentStmt, *nodes.GrantStmt:
		return len(c.eventTriggers) > 0
	}
	return true
}

// isSetConfigCall reports whether fc calls set_config.
func isSetConfigCall(fc *nodes.FuncCall) bool {
	if fc.Funcname == nil || len(fc.Funcname.Items) == 0 {
		return false
	}
	last, ok := fc.Funcname.Items[len(fc.Funcname.Items)-1].(*nodes.String)
	return ok && last.Str == "set_config"
}

// callsSetConfig reports whether stmt holds a call of set_config.
func callsSetConfig(stmt nodes.Node) bool {
	found := false
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		if fc, ok := n.(*nodes.FuncCall); ok && isSetConfigCall(fc) {
			found = true
		}
		return !found
	})
	return found
}

// noteSetConfigCalls follows a statement the catalog does not run (DML) as
// far as its calls of set_config go: whether and how often one runs depends
// on the rows, so a parameter it names loses the value the catalog knew, and
// a name it computes leaves every parameter unknown.
func (c *Catalog) noteSetConfigCalls(stmt nodes.Node) {
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		fc, ok := n.(*nodes.FuncCall)
		if !ok || !isSetConfigCall(fc) {
			return true
		}
		name := ""
		if fc.Args != nil && len(fc.Args.Items) > 0 {
			if ac, ok := fc.Args.Items[0].(*nodes.A_Const); ok {
				if str, ok := ac.Val.(*nodes.String); ok {
					name = str.Str
				}
			}
		}
		if name == "" {
			c.settingsUnfollowed = true
			return true
		}
		key := gucKey(name)
		if g := c.release.gucSettings().lookup(name); g != nil {
			key = gucKey(g.name)
		}
		if c.sessionSettings == nil {
			c.sessionSettings = make(map[string]string)
		}
		c.sessionSettings[key] = untrackedSetting
		return true
	})
}

// processSetSearchPath handles SET search_path = ...
//
// pg: src/backend/catalog/namespace.c — preprocessNamespacePath
func (c *Catalog) processSetSearchPath(s *nodes.VariableSetStmt) error {
	switch s.Kind {
	case nodes.VAR_SET_VALUE:
		if s.Args == nil {
			return nil
		}
		schemas := make([]string, 0, len(s.Args.Items))
		for _, arg := range s.Args.Items {
			ac, ok := arg.(*nodes.A_Const)
			if !ok {
				continue
			}
			sv, ok := ac.Val.(*nodes.String)
			if !ok {
				continue
			}
			schemas = append(schemas, sv.Str)
		}
		c.SetSearchPath(schemas)
	case nodes.VAR_SET_DEFAULT, nodes.VAR_RESET:
		// RESET search_path / SET search_path TO DEFAULT
		// pg: GUC default for search_path is '"$user", public'
		c.SetSearchPath([]string{"$user", "public"})
	}
	return nil
}

// processSetDefaultTablespace handles SET default_tablespace = ...
func (c *Catalog) processSetDefaultTablespace(s *nodes.VariableSetStmt) error {
	switch s.Kind {
	case nodes.VAR_SET_VALUE:
		if s.Args == nil {
			c.defaultTablespace = ""
			return nil
		}
		for _, arg := range s.Args.Items {
			ac, ok := arg.(*nodes.A_Const)
			if !ok {
				continue
			}
			sv, ok := ac.Val.(*nodes.String)
			if !ok {
				continue
			}
			if sv.Str != "" && c.checkTablespace(sv.Str) != nil {
				return errInvalidParameterValue(fmt.Sprintf("invalid value for parameter \"default_tablespace\": %q", sv.Str))
			}
			c.defaultTablespace = sv.Str
		}
	case nodes.VAR_SET_DEFAULT, nodes.VAR_RESET:
		c.defaultTablespace = ""
	}
	return nil
}

// processSetDefaultTableAccessMethod handles SET default_table_access_method.
func (c *Catalog) processSetDefaultTableAccessMethod(s *nodes.VariableSetStmt) error {
	switch s.Kind {
	case nodes.VAR_SET_VALUE:
		if s.Args == nil {
			c.defaultTableAccessMethod = ""
			return nil
		}
		for _, arg := range s.Args.Items {
			ac, ok := arg.(*nodes.A_Const)
			if !ok {
				continue
			}
			sv, ok := ac.Val.(*nodes.String)
			if !ok {
				continue
			}
			if sv.Str != "" && !c.snapshot {
				am := c.accessMethodByName[sv.Str]
				if am == nil || am.Type != 't' {
					return errInvalidParameterValue(fmt.Sprintf("invalid value for parameter \"default_table_access_method\": %q", sv.Str))
				}
			}
			c.defaultTableAccessMethod = sv.Str
		}
	case nodes.VAR_SET_DEFAULT, nodes.VAR_RESET:
		c.defaultTableAccessMethod = ""
	}
	return nil
}

// processSetRole handles SET ROLE, RESET ROLE, SET ROLE NONE.
//
// pg: src/backend/commands/variable.c — check_role, assign_role
// pg: src/backend/utils/init/miscinit.c — SetCurrentRoleId
func (c *Catalog) processSetRole(s *nodes.VariableSetStmt) error {
	switch s.Kind {
	case nodes.VAR_SET_VALUE:
		if s.Args == nil {
			return nil
		}
		// Extract the role name from the first argument.
		// SET ROLE rolename is parsed as SET role = 'rolename'.
		for _, arg := range s.Args.Items {
			ac, ok := arg.(*nodes.A_Const)
			if !ok {
				continue
			}
			sv, ok := ac.Val.(*nodes.String)
			if !ok {
				continue
			}
			roleName := sv.Str
			// pg: check_role — "none" maps to InvalidOid → reset
			if roleName == "none" {
				c.ResetRole()
			} else {
				if err := c.checkRole(roleName); err != nil {
					return err
				}
				c.SetRole(roleName)
			}
			return nil
		}
	case nodes.VAR_SET_DEFAULT, nodes.VAR_RESET:
		// RESET ROLE / SET ROLE TO DEFAULT → revert to session user.
		// pg: SetCurrentRoleId(InvalidOid, ...) → falls back to SessionUserId
		c.ResetRole()
	}
	return nil
}

func validateCreateForeignTableConstraints(stmt *nodes.CreateStmt) error {
	if stmt == nil {
		return nil
	}
	checkNode := func(n *nodes.Constraint) error {
		if n == nil {
			return nil
		}
		switch n.Contype {
		case nodes.CONSTR_PRIMARY:
			return validateForeignTableConstraintType(ConstraintPK)
		case nodes.CONSTR_UNIQUE:
			return validateForeignTableConstraintType(ConstraintUnique)
		case nodes.CONSTR_FOREIGN:
			return validateForeignTableConstraintType(ConstraintFK)
		case nodes.CONSTR_EXCLUSION:
			return validateForeignTableConstraintType(ConstraintExclude)
		}
		return nil
	}
	if stmt.TableElts != nil {
		for _, elt := range stmt.TableElts.Items {
			switch n := elt.(type) {
			case *nodes.ColumnDef:
				if n.Constraints != nil {
					for _, item := range n.Constraints.Items {
						if con, ok := item.(*nodes.Constraint); ok {
							if err := checkNode(con); err != nil {
								return err
							}
						}
					}
				}
			case *nodes.Constraint:
				if err := checkNode(n); err != nil {
					return err
				}
			}
		}
	}
	if stmt.Constraints != nil {
		for _, item := range stmt.Constraints.Items {
			if con, ok := item.(*nodes.Constraint); ok {
				if err := checkNode(con); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
