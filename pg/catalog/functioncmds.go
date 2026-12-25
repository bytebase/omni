package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
)

// UserProc represents a user-defined function or procedure.
type UserProc struct {
	OID        uint32
	Name       string
	Schema     *Schema
	OwnerName  string
	Kind       byte // 'f' or 'p'
	ArgTypes   []uint32
	RetType    uint32
	RetSet     bool
	Volatile   byte
	Parallel   byte
	IsStrict   bool
	SecDef     bool
	LeakProof  bool
	IsWindow   bool
	Cost       string
	Rows       string
	SetConfig  []string
	Support    string
	SupportOID uint32
	Language   string
	Body       string
	LinkSymbol string
	HasSqlBody bool // SQL-standard body (RETURN / BEGIN ATOMIC) without AS '...'
	// sqlBody is a SQL-standard body, which procBody prints with the names
	// of what it uses as they are now; nil for any other.
	sqlBody      *sqlBody
	ArgNames     []string // all parameter names (IN+OUT+INOUT+TABLE)
	ArgModes     []byte   // 'i','o','b','v','t' per parameter; nil if all IN
	AllArgTypes  []uint32 // all parameter types (IN+OUT+INOUT); nil if no OUT params
	NArgDefaults int16    // count of input parameters with defaults
	AggKind      byte     // for an aggregate, pg_aggregate.aggkind: 'n' normal, 'o' ordered-set, 'h' hypothetical-set
	// AggNumDirectArgs is pg_aggregate.aggnumdirectargs: the number of
	// direct arguments of an ordered-set or hypothetical-set aggregate.
	AggNumDirectArgs int16
	// ArgDefaultTypes is the type of each parameter default, for the last
	// NArgDefaults input parameters; nil when one could not be analyzed.
	ArgDefaultTypes []uint32
	// ArgDefaults stores deparsed default expressions parallel to ArgTypes.
	ArgDefaults []string
	// argDefaultExprs are the defaults as analyzed when the function was
	// created, parallel to ArgTypes: what the planner adds to a call, with
	// the objects they name resolved then.
	argDefaultExprs []AnalyzedExpr
	// sqlStandIn marks the stand-in of a SQL function a snapshot's load
	// could not install (declaredStandInFunctionStmt), whose body, which
	// the planner may inline, the catalog does not hold.
	sqlStandIn bool
	// signatureStandIn marks the stand-in a snapshot's load built from a
	// function's signature alone (standInFunctionStmt in metadata_load.go),
	// for a definition that does not parse or whose declared form does not
	// install. Only its argument types and whether it is a procedure are
	// the server's: its text result, its body and its attributes
	// (volatility, strictness, parallel safety, cost, SECURITY DEFINER, SET,
	// WINDOW, SETOF) are the stand-in's, so nothing is refused for them
	// (isSignatureStandIn).
	signatureStandIn bool
	// constructorOf is the range or multirange type the routine is a
	// constructor of, which CREATE TYPE AS RANGE made and which it depends
	// on internally; 0 for any other routine.
	constructorOf uint32
	// alteredVolatility and alteredStrictness mark a signature stand-in
	// whose volatility or strictness ALTER FUNCTION has set since, which
	// the catalog then knows (volatilityUnknown, strictnessUnknown).
	alteredVolatility, alteredStrictness bool
	// resultStandIn is, for an aggregate whose result a final function
	// that is a signature stand-in gave it, that function, until CREATE
	// OR REPLACE defines it (refreshStandInResults), and resultStandInArgs
	// the types the aggregate passes it, which settle a polymorphic result.
	resultStandIn     uint32
	resultStandInArgs []uint32
}

// isSignatureStandIn reports whether fn is a function a snapshot's load
// installed as the stand-in built from its signature alone
// (UserProc.signatureStandIn). The catalog does not know what the server's
// function returns or how it is marked, so a check that would refuse a
// statement for its result type or one of its attributes takes it, the
// refusal being one PostgreSQL may not make.
func (c *Catalog) isSignatureStandIn(fn uint32) bool {
	up := c.userProcs[fn]
	return up != nil && up.signatureStandIn
}

// volatilityUnknown reports whether fn is a stand-in built from a signature
// (isSignatureStandIn) whose volatility no ALTER FUNCTION has set since.
func (c *Catalog) volatilityUnknown(fn uint32) bool {
	up := c.userProcs[fn]
	return up != nil && up.signatureStandIn && !up.alteredVolatility
}

// strictnessUnknown reports whether fn is a stand-in built from a signature
// (isSignatureStandIn) whose strictness no ALTER FUNCTION has set since.
func (c *Catalog) strictnessUnknown(fn uint32) bool {
	up := c.userProcs[fn]
	return up != nil && up.signatureStandIn && !up.alteredStrictness
}

// mayReturn reports whether proc returns typ, or may: a stand-in built from
// a signature (isSignatureStandIn) may return any type.
func (c *Catalog) mayReturn(proc *BuiltinProc, typ uint32) bool {
	return proc.RetType == typ || c.isSignatureStandIn(proc.OID)
}

// refreshStandInResults gives what took its result from fn, a stand-in
// built from a signature that CREATE OR REPLACE has just defined, the result
// fn now returns: the operators that call it, and the aggregates whose final
// function it is (UserProc.resultStandIn), which settle a polymorphic one
// from the types they pass it.
func (c *Catalog) refreshStandInResults(fn, result uint32) {
	for _, op := range c.operByOID {
		if op.Code == fn && op.Result != result {
			op.Result = result
			c.removeDepsOf('O', op.OID)
			c.recordOperatorDependencies(op)
		}
	}
	var declared []uint32
	if f := c.userProcs[fn]; f != nil {
		declared = f.ArgTypes
	}
	for _, up := range c.userProcs {
		if up.resultStandIn != fn {
			continue
		}
		inputs := up.resultStandInArgs
		up.resultStandIn, up.resultStandInArgs = 0, nil
		result := result
		if isPolymorphicType(result) {
			settled, err := c.enforceGenericTypeConsistency(inputs, slices.Clone(declared), result, true)
			if err != nil || isPolymorphicType(settled) {
				continue
			}
			result = settled
		}
		up.RetType = result
		if bp := c.procByOID[up.OID]; bp != nil {
			bp.RetType = result
		}
		if result >= FirstNormalObjectId {
			c.recordDependency('f', up.OID, 0, 't', result, 0, DepNormal)
		}
	}
}

// operatorMayReturn reports whether op returns typ, or may: an operator
// whose function is a stand-in built from a signature takes its result from
// the stand-in's, which is not the server's.
func (c *Catalog) operatorMayReturn(op *BuiltinOperator, typ uint32) bool {
	return op.Result == typ || c.isSignatureStandIn(op.Code)
}

// CreateFunctionStmt creates a user-defined function or procedure from a pgparser AST.
//
// pg: src/backend/commands/functioncmds.c — CreateFunction
func (c *Catalog) CreateFunctionStmt(stmt *nodes.CreateFunctionStmt) error {
	// A shell the result type made goes with a statement that fails after.
	// pg: src/backend/commands/functioncmds.c — compute_return_type (TypeShellMake)
	firstOID := c.oidGen.next
	err := c.createFunction(stmt)
	if err != nil {
		for oid, t := range c.typeByOID {
			if oid >= firstOID && !t.IsDefined {
				delete(c.typeByOID, oid)
				if key := (typeKey{ns: t.Namespace, name: t.TypeName}); c.typeByName[key] == t {
					delete(c.typeByName, key)
				}
				delete(c.typeOwners, oid)
				delete(c.snapshotShells, oid)
			}
		}
	}
	return err
}

func (c *Catalog) createFunction(stmt *nodes.CreateFunctionStmt) error {
	// RETURNS TABLE takes no OUT or INOUT argument beside its columns,
	// which the grammar's action refuses.
	// pg: src/backend/parser/gram.y — mergeTableFuncParameters
	if stmt.Parameters != nil {
		table, out := false, false
		for _, item := range stmt.Parameters.Items {
			if fp, ok := item.(*nodes.FunctionParameter); ok {
				switch fp.Mode {
				case nodes.FUNC_PARAM_TABLE:
					table = true
				case nodes.FUNC_PARAM_OUT, nodes.FUNC_PARAM_INOUT:
					out = true
				}
			}
		}
		if table && out {
			return &Error{Code: CodeSyntaxError, Message: "OUT and INOUT arguments aren't allowed in TABLE functions"}
		}
	}
	schemaName, name := qualifiedName(stmt.Funcname)
	orReplace := stmt.IsOrReplace

	// Resolve schema.
	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	isProcedure := createFunctionStmtIsProcedure(stmt)

	// ---------------------------------------------------------------
	// Process options.
	// pg: src/backend/commands/functioncmds.c — compute_function_attributes
	// ---------------------------------------------------------------
	var language, body, linkSymbol, support string
	var supportOID uint32
	var volatile, parallel byte
	var isStrict, secDef, isLeakProof bool
	var isWindowFunc bool
	var costStr, rowsStr string
	var setConfig []string
	var asItems int
	var hasAsClause, rowsSet, seenVolatility, seenStrict, seenSecurity, seenParallel, seenLeakproof, seenWindow, seenCost, seenRows, seenSupport, seenLanguage bool
	var transformTypes *nodes.List

	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			switch strings.ToLower(de.Defname) {
			case "language":
				if seenLanguage {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenLanguage = true
				language = defElemString(de)
			case "transform":
				if transformTypes != nil {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				transformTypes, _ = de.Arg.(*nodes.List)
				if transformTypes == nil {
					transformTypes = &nodes.List{}
				}
			case "as":
				if hasAsClause {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				hasAsClause = true
				switch v := de.Arg.(type) {
				case *nodes.String:
					body = v.Str
					asItems = 1
				case *nodes.List:
					asItems = len(v.Items)
					if len(v.Items) > 0 {
						body = stringVal(v.Items[0])
					}
					if len(v.Items) > 1 {
						linkSymbol = stringVal(v.Items[1])
					}
				}
			case "volatility":
				// pg: compute_common_attribute — procedures cannot have volatility
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
				if seenVolatility {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenVolatility = true
				switch strings.ToLower(defElemString(de)) {
				case "immutable":
					volatile = 'i'
				case "stable":
					volatile = 's'
				case "volatile":
					volatile = 'v'
				}
			case "parallel":
				// pg: compute_common_attribute — procedures cannot have parallel
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
				if seenParallel {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenParallel = true
				switch strings.ToLower(defElemString(de)) {
				case "safe":
					parallel = 's'
				case "restricted":
					parallel = 'r'
				case "unsafe":
					parallel = 'u'
				default:
					return &Error{Code: CodeSyntaxError, Message: `parameter "parallel" must be SAFE, RESTRICTED, or UNSAFE`}
				}
			case "strict":
				// pg: compute_common_attribute — procedures cannot have strict
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
				if seenStrict {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenStrict = true
				isStrict = defElemBool(de)
			case "called_on_null_input":
				// pg: compute_common_attribute — same as strict (inverse), restricted for procedures
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
				if seenStrict {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenStrict = true
				isStrict = !defElemBool(de)
			case "security":
				// pg: SECURITY DEFINER → Boolean(true), SECURITY INVOKER → Boolean(false)
				// Also handle String("definer"/"invoker") for manually constructed AST.
				if seenSecurity {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenSecurity = true
				if s, ok := de.Arg.(*nodes.String); ok {
					secDef = strings.ToLower(s.Str) == "definer"
				} else {
					secDef = defElemBool(de)
				}
			case "leakproof":
				// pg: src/backend/commands/functioncmds.c — compute_common_attribute
				if seenLeakproof {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenLeakproof = true
				isLeakProof = defElemBool(de)
			case "window":
				// pg: compute_function_attributes — procedures cannot have WINDOW
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
				if seenWindow {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenWindow = true
				isWindowFunc = defElemBool(de)
			case "cost":
				// pg: src/backend/commands/functioncmds.c — compute_function_attributes
				if seenCost {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenCost = true
				raw, val, ok := defElemNumeric(de)
				if ok && val <= 0 {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "COST must be positive"}
				}
				if ok {
					costStr = raw
				}
			case "rows":
				// pg: src/backend/commands/functioncmds.c — compute_function_attributes
				if seenRows {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenRows = true
				raw, val, ok := defElemNumeric(de)
				if ok && val <= 0 {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "ROWS must be positive"}
				}
				if ok {
					rowsStr = raw
				}
				rowsSet = true
			case "set":
				if vs, ok := de.Arg.(*nodes.VariableSetStmt); ok {
					nextSet, err := c.applyFuncSetConfig(setConfig, vs)
					if err != nil {
						return err
					}
					setConfig = nextSet
				}
			case "support":
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
				if seenSupport {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenSupport = true
				sup, supOID, err := c.resolveRoutineRef(de, []uint32{INTERNALOID}, INTERNALOID, "internal")
				if err != nil {
					return err
				}
				support = sup
				supportOID = supOID
			}
		}
	}

	// ---------------------------------------------------------------
	// SQL body default language.
	// pg: src/backend/commands/functioncmds.c — CreateFunction (line 1084-1087)
	// If sql_body is present and no language specified, default to "sql".
	// ---------------------------------------------------------------
	hasSqlBody := stmt.SqlBody != nil
	if hasSqlBody && language == "" {
		language = "sql"
	}
	if language == "" {
		return errInvalidFunctionDefinition("no language specified")
	}

	// The language, by its exact name. What a built-in language does is
	// its OID's, whatever it is named now.
	// pg: src/backend/commands/functioncmds.c — CreateFunction (SearchSysCache1(LANGNAME))
	lang, err := c.lookupLanguage(language)
	if err != nil {
		return err
	}
	var langOID uint32
	if lang != nil {
		langOID = lang.OID
	}

	// Each type TRANSFORM FOR TYPE names, which must be no shell, and then
	// the transform of it (of its element type, for an array) for the
	// language. The catalog keeps no transform, so whether one exists is not
	// checked; a missing transform of an earlier type refuses the statement
	// as a missing later type does, as undefined_object. A type a snapshot
	// does not hold is not refused.
	// pg: src/backend/commands/functioncmds.c — CreateFunction (typenameTypeId, get_transform_oid)
	if transformTypes != nil {
		for _, item := range transformTypes.Items {
			tn, ok := item.(*nodes.TypeName)
			if !ok {
				continue
			}
			if _, err := c.typenameTypeID(tn); err != nil {
				if schema, _ := typeNameParts(tn); c.snapshotLacks(err, schema) {
					continue
				}
				return err
			}
		}
	}

	sqlStandardBody := hasSqlBody && !hasAsClause

	// ---------------------------------------------------------------
	// Resolve parameters and validate.
	// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list
	// ---------------------------------------------------------------
	var argOIDs []uint32
	var variadicOID uint32
	var varCount, outCount int
	var requiredResultType uint32 // 0 = InvalidOid
	var hasTableParams bool
	haveDefaults := false
	langIsSQL := langOID == sqlLanguageOID

	// Collectors for proargnames, proargmodes, proallargtypes, pronargdefaults.
	var allArgNames []string
	var allArgModes []byte
	var allArgTypes []uint32
	var nArgDefaults int16

	if stmt.Parameters != nil {
		for i, item := range stmt.Parameters.Items {
			fp, ok := item.(*nodes.FunctionParameter)
			if !ok {
				continue
			}

			fpmode := fp.Mode
			// For our purposes, a defaulted mode spec is identical to IN.
			if fpmode == nodes.FUNC_PARAM_DEFAULT {
				fpmode = nodes.FUNC_PARAM_IN
			}

			// Resolve the parameter type.
			argType := convertTypeNameToInternal(fp.ArgType)
			toid, _, err := c.ResolveType(argType)
			if err != nil {
				return err
			}

			// ---------------------------------------------------------------
			// Shell type detection for parameters.
			// pg: interpret_function_parameter_list (line 235-256)
			// SQL functions cannot accept shell types.
			// ---------------------------------------------------------------
			if bt := c.typeByOID[toid]; c.refusedShell(bt) {
				if langIsSQL {
					return errInvalidFunctionDefinition(
						fmt.Sprintf("SQL function cannot accept shell type %s", bt.TypeName))
				}
			}

			// ---------------------------------------------------------------
			// SETOF parameter rejection.
			// pg: interpret_function_parameter_list — "functions cannot accept set arguments"
			// ---------------------------------------------------------------
			if fp.ArgType != nil && fp.ArgType.Setof {
				if isProcedure {
					return errInvalidFunctionDefinition("procedures cannot accept set arguments")
				}
				return errInvalidFunctionDefinition("functions cannot accept set arguments")
			}
			// Before 14 a procedure has no OUT arguments; INOUT ones it may.
			// pg: src/backend/commands/functioncmds.c:288 (REL_13_23) — interpret_function_parameter_list
			if isProcedure && fpmode == nodes.FUNC_PARAM_OUT && !c.release.procedureOutArgs {
				return &Error{Code: CodeFeatureNotSupported, Message: "procedures cannot have OUT arguments"}
			}

			// Collect parameter metadata.
			// pg: interpret_function_parameter_list — argnames, argmodes, allargtypes
			allArgNames = append(allArgNames, fp.Name)
			allArgTypes = append(allArgTypes, toid)
			switch fpmode {
			case nodes.FUNC_PARAM_IN:
				allArgModes = append(allArgModes, 'i')
			case nodes.FUNC_PARAM_OUT:
				allArgModes = append(allArgModes, 'o')
			case nodes.FUNC_PARAM_INOUT:
				allArgModes = append(allArgModes, 'b')
			case nodes.FUNC_PARAM_VARIADIC:
				allArgModes = append(allArgModes, 'v')
			case nodes.FUNC_PARAM_TABLE:
				allArgModes = append(allArgModes, 't')
			default:
				allArgModes = append(allArgModes, 'i')
			}

			isInput := false

			// Handle input parameters.
			if fpmode != nodes.FUNC_PARAM_OUT && fpmode != nodes.FUNC_PARAM_TABLE {
				// ---------------------------------------------------------------
				// VARIADIC ordering: other input parameters can't follow a VARIADIC parameter.
				// pg: interpret_function_parameter_list
				// ---------------------------------------------------------------
				if varCount > 0 {
					return errInvalidFunctionDefinition("VARIADIC parameter must be the last input parameter")
				}
				argOIDs = append(argOIDs, toid)
				isInput = true
			}

			// Track TABLE parameters for RETURNS TABLE detection.
			if fpmode == nodes.FUNC_PARAM_TABLE {
				hasTableParams = true
			}

			// Handle output parameters.
			// pg: interpret_function_parameter_list (line 304-324)
			if fpmode != nodes.FUNC_PARAM_IN && fpmode != nodes.FUNC_PARAM_VARIADIC {
				if isProcedure {
					if varCount > 0 {
						return errInvalidFunctionDefinition("VARIADIC parameter must be the last parameter")
					}
					// Procedures with output parameters always return RECORD.
					requiredResultType = RECORDOID
				} else if outCount == 0 {
					// Save first output param's type.
					requiredResultType = toid
				}
				outCount++
			}

			// ---------------------------------------------------------------
			// VARIADIC type validation.
			// pg: interpret_function_parameter_list — "VARIADIC parameter must be an array"
			// ---------------------------------------------------------------
			if fpmode == nodes.FUNC_PARAM_VARIADIC {
				varCount++
				// provariadic is the element type the expanded arguments
				// take: anyelement for anyarray, anycompatible for
				// anycompatiblearray.
				// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
				switch toid {
				case ANYOID:
					variadicOID = ANYOID
				case ANYARRAYOID:
					variadicOID = ANYELEMENTOID
				case ANYCOMPATIBLEARRAYOID:
					variadicOID = ANYCOMPATIBLEOID
				default:
					bt := c.typeByOID[toid]
					if bt == nil || bt.Elem == 0 {
						return errInvalidFunctionDefinition("VARIADIC parameter must be an array")
					}
					variadicOID = bt.Elem
				}
			}

			// ---------------------------------------------------------------
			// Parameter name duplicate detection.
			// pg: interpret_function_parameter_list — "parameter name used more than once"
			// ---------------------------------------------------------------
			if fp.Name != "" {
				for j := 0; j < i; j++ {
					prevItem := stmt.Parameters.Items[j]
					prevFP, ok := prevItem.(*nodes.FunctionParameter)
					if !ok {
						continue
					}
					if prevFP.Name == "" {
						continue
					}
					if prevFP.Name != fp.Name {
						continue
					}

					prevMode := prevFP.Mode
					if prevMode == nodes.FUNC_PARAM_DEFAULT {
						prevMode = nodes.FUNC_PARAM_IN
					}

					// Pure IN doesn't conflict with pure OUT.
					if (fpmode == nodes.FUNC_PARAM_IN || fpmode == nodes.FUNC_PARAM_VARIADIC) &&
						(prevMode == nodes.FUNC_PARAM_OUT || prevMode == nodes.FUNC_PARAM_TABLE) {
						continue
					}
					if (prevMode == nodes.FUNC_PARAM_IN || prevMode == nodes.FUNC_PARAM_VARIADIC) &&
						(fpmode == nodes.FUNC_PARAM_OUT || fpmode == nodes.FUNC_PARAM_TABLE) {
						continue
					}

					return errInvalidFunctionDefinition(
						fmt.Sprintf("parameter name %q used more than once", fp.Name))
				}
			}

			// ---------------------------------------------------------------
			// Default parameter ordering.
			// pg: interpret_function_parameter_list — "input parameters after one with a
			// default value must also have defaults"
			// ---------------------------------------------------------------
			if fp.Defexpr != nil {
				if !isInput {
					return errInvalidFunctionDefinition("only input parameters can have default values")
				}
				// pg: interpret_function_parameter_list — transformExpr
				// (EXPR_KIND_FUNCTION_DEFAULT)
				if !c.installingSnapshot {
					analyzed, err := c.AnalyzeExprNoContext(fp.Defexpr)
					if err != nil && c.unknownOnSnapshot(err) {
						if _, cerr := c.writtenReads(fp.Defexpr, c.AnalyzeExprNoContext); cerr != nil {
							return cerr
						}
					} else if err != nil {
						return err
					}
					// pg: src/backend/parser/parse_coerce.c — coerce_to_specific_type
					if err == nil {
						if err := c.checkParamDefault(analyzed, toid); err != nil {
							return err
						}
					}
				}
				haveDefaults = true
				nArgDefaults++
			} else {
				if isInput && haveDefaults {
					return errInvalidFunctionDefinition(
						"input parameters after one with a default value must also have defaults")
				}
				// For procedures, OUT parameters after one with a default are also rejected.
				if isProcedure && haveDefaults {
					return errInvalidFunctionDefinition(
						"procedure OUT parameters cannot appear after one with a default value")
				}
			}
		}
	}

	// pg: interpret_function_parameter_list (line 467-468)
	// If multiple OUT params for a function, requiredResultType = RECORDOID.
	if outCount > 1 && !isProcedure {
		requiredResultType = RECORDOID
	}

	// ---------------------------------------------------------------
	// Resolve return type.
	// pg: src/backend/commands/functioncmds.c — CreateFunction (line 1171-1202)
	// ---------------------------------------------------------------
	var retOID uint32
	var returnSet bool
	if isProcedure {
		// pg: line 1174 — procedure returns requiredResultType or VOIDOID
		if requiredResultType != 0 {
			retOID = requiredResultType
		} else {
			retOID = VOIDOID
		}
	} else if stmt.ReturnType != nil {
		// Explicit RETURNS clause.
		retType := convertTypeNameToInternal(stmt.ReturnType)
		returnSet = stmt.ReturnType.Setof
		retOID, _, err = c.ResolveType(retType)
		if err != nil {
			// pg: compute_return_type (line 113-153)
			// Only C and internal language functions can auto-create shell
			// types, and only for a type name that is not found: a %TYPE
			// reference raises its lookup's error, and so does a schema
			// that does not exist. From 14 an array or a type modifier is
			// not found either; before, a modifier is refused as a shell's
			// and an array makes a shell of its element's name.
			// pg: src/backend/commands/functioncmds.c:114 (REL_14_25) — compute_return_type (attempt_shell_creation)
			// pg: src/backend/commands/functioncmds.c (REL_13_23) — compute_return_type
			rt := stmt.ReturnType
			hasArray := rt.ArrayBounds != nil && len(rt.ArrayBounds.Items) > 0
			hasTypmods := rt.Typmods != nil && len(rt.Typmods.Items) > 0
			var lookupErr *Error
			if langOID != cLanguageOID && langOID != internalLanguageOID || rt.PctType ||
				!errors.As(err, &lookupErr) || lookupErr.Code != CodeUndefinedObject ||
				c.release.returnShellPlainNameOnly && (hasArray || hasTypmods) {
				return err
			}
			if hasTypmods {
				return &Error{Code: CodeSyntaxError,
					Message: fmt.Sprintf("type modifier cannot be specified for shell type \"%s\"", nameListToString(rt.Names))}
			}
			// Auto-create shell type, in the namespace the type name
			// creates in.
			// pg: compute_return_type — QualifiedNameGetCreationNamespace, TypeShellMake
			typeSchema, schemaErr := c.creationSchema(retType.Schema)
			if schemaErr != nil {
				return schemaErr
			}
			retOID = c.typeShellMake(retType.Name, typeSchema.OID)
			c.addWarning(CodeUndefinedObject,
				fmt.Sprintf("type \"%s\" is not yet defined", retType.Name))
			err = nil
		}

		// ---------------------------------------------------------------
		// Shell type detection for return type.
		// pg: compute_return_type (line 88-164)
		// SQL functions cannot return shell types.
		// ---------------------------------------------------------------
		if bt := c.typeByOID[retOID]; c.refusedShell(bt) {
			if langIsSQL {
				return errInvalidFunctionDefinition(
					fmt.Sprintf("SQL function cannot return shell type %s", bt.TypeName))
			}
		}

		// pg: line 1182-1186 — validate against requiredResultType from OUT params
		if hasTableParams && outCount == 1 && requiredResultType != 0 && retOID == RECORDOID {
			retOID = requiredResultType
		}
		if requiredResultType != 0 && retOID != requiredResultType {
			return errInvalidFunctionDefinition(
				fmt.Sprintf("function result type must be %s because of OUT parameters",
					c.formatType(requiredResultType, -1)))
		}
	} else if requiredResultType != 0 {
		// pg: line 1188-1192 — default RETURNS clause from OUT parameters
		retOID = requiredResultType
		returnSet = false
	} else {
		// pg: line 1194-1201 — no return type specified and no OUT params
		return errInvalidFunctionDefinition("function result type must be specified")
	}

	// pgparser quirk: RETURNS TABLE(...) doesn't set ReturnType.Setof = true.
	// PG grammar's TableFuncTypeName() always sets setof = true.
	// pg: src/backend/parser/gram.y — TableFuncTypeName
	if !returnSet && hasTableParams {
		returnSet = true
	}

	if retOID == EVENTTRIGGEROID && !langIsSQL && len(allArgTypes) > 0 {
		return errInvalidFunctionDefinition("event trigger functions cannot have declared arguments")
	}

	// The routine has one body: AS or a SQL-standard one, read once the
	// parameters and the result type are.
	// pg: src/backend/commands/functioncmds.c:885 (REL_18_7) — interpret_AS_clause
	if !hasAsClause && !hasSqlBody {
		return errInvalidFunctionDefinition("no function body specified")
	}
	if hasAsClause && hasSqlBody {
		return errInvalidFunctionDefinition("duplicate function body specified")
	}
	// Only C reads a second AS item, its link symbol.
	// pg: src/backend/commands/functioncmds.c — interpret_AS_clause
	if hasAsClause && asItems > 1 && langOID != cLanguageOID {
		return errInvalidFunctionDefinition(fmt.Sprintf("only one AS item needed for language %q", language))
	}

	// A SQL-standard body is parsed and analyzed now, before the routine
	// exists, and records what it uses.
	// pg: src/backend/commands/functioncmds.c — interpret_AS_clause
	fnParams := sqlFnInputParams(name, stmt.Parameters, argOIDs)
	var parsedBody *sqlBody
	if sqlStandardBody {
		if !langIsSQL {
			return errInvalidFunctionDefinition("inline SQL function body only valid for language SQL")
		}
		for _, t := range argOIDs {
			if isPolymorphic(t) {
				return errInvalidFunctionDefinition("SQL function with unquoted function body cannot have polymorphic arguments")
			}
		}
		err = c.judgeBody(func() error {
			stmts, err := c.analyzeSQLStandardBody(sqlBodyStmts(stmt.SqlBody), fnParams)
			_, atomic := stmt.SqlBody.(*nodes.List)
			parsedBody = &sqlBody{atomic: atomic, stmts: stmts, fn: fnParams}
			return err
		})
		if err != nil {
			return err
		}
		body = c.deparseSQLBody(parsedBody)
	}

	// A SQL function may not return a pseudo-type but record, void or a
	// polymorphic one.
	// pg: src/backend/executor/functions.c — fmgr_sql_validator
	if langIsSQL && !isPolymorphic(retOID) && retOID != RECORDOID && retOID != VOIDOID {
		if bt := c.typeByOID[retOID]; bt != nil && bt.Type == 'p' {
			return errInvalidFunctionDefinition(fmt.Sprintf("SQL functions cannot return type %s", c.FormatType(retOID, -1)))
		}
	}
	// Nor take a pseudo-type argument but a polymorphic one, or from 14 a
	// record or record[] output column; before 14 only the input arguments
	// are read.
	// pg: src/backend/catalog/pg_proc.c — fmgr_sql_validator
	if langIsSQL && !c.release.sqlValidatorReadsAllArgs {
		for _, t := range argOIDs {
			if bt := c.typeByOID[t]; bt != nil && bt.Type == 'p' && !isPolymorphicType(t) {
				return errInvalidFunctionDefinition(fmt.Sprintf("SQL functions cannot have arguments of type %s", c.FormatType(t, -1)))
			}
		}
	}
	if langIsSQL && c.release.sqlValidatorReadsAllArgs {
		for i, t := range allArgTypes {
			bt := c.typeByOID[t]
			if bt == nil || bt.Type != 'p' || isPolymorphicType(t) {
				continue
			}
			if (t == RECORDOID || t == RECORDARRAYOID) && i < len(allArgModes) && (allArgModes[i] == 'o' || allArgModes[i] == 't') {
				continue
			}
			return errInvalidFunctionDefinition(fmt.Sprintf("SQL functions cannot have arguments of type %s", c.FormatType(t, -1)))
		}
	}
	var outTypes []uint32
	for i, mode := range allArgModes {
		if mode == 'o' || mode == 'b' || mode == 't' {
			outTypes = append(outTypes, allArgTypes[i])
		}
	}

	// ---------------------------------------------------------------
	// ROWS vs returnsSet validation.
	// pg: src/backend/commands/functioncmds.c (line 1248-1251)
	// ROWS is not applicable when function does not return a set.
	// ---------------------------------------------------------------
	if rowsSet && !returnSet {
		return &Error{Code: CodeInvalidParameterValue,
			Message: "ROWS is not applicable when function does not return a set"}
	}

	// ProcedureCreate checks the signature before it looks for a routine
	// to replace.
	// pg: src/backend/catalog/pg_proc.c:156 (REL_18_7) — ProcedureCreate
	if err := c.checkRoutineSignature(retOID, argOIDs, allArgTypes, allArgModes); err != nil {
		return err
	}

	kind := byte('f')
	if isProcedure {
		kind = 'p'
	} else if isWindowFunc {
		kind = PROKIND_WINDOW
	}

	if volatile == 0 {
		volatile = 'v'
	}
	if parallel == 0 {
		parallel = 'u'
	}

	// validateBody runs the validator over a string body once the routine
	// exists, so the body may call it.
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (OidFunctionCall1 of the validator)
	validateBody := func() error {
		if langOID == internalLanguageOID && !c.installingSnapshot {
			if err := checkInternalSymbol(body, name); err != nil {
				return err
			}
		}
		if !c.checkFunctionBodies() {
			return nil
		}
		if lang.validatesPLpgSQL() {
			// One returning opaque with no arguments is a trigger function.
			// pg: src/pl/plpgsql/src/pl_handler.c — plpgsql_validator (REL_12_22)
			plRet := retOID
			if plRet == OPAQUEOID && len(allArgTypes) == 0 {
				plRet = TRIGGEROID
			}
			return c.checkPLpgSQL(body, &plpgsqlRoutine{
				name: name, kind: kind, retType: plRet, retSet: returnSet,
				hasOut: len(outTypes) > 0, params: append(allArgNames, make([]string, len(allArgTypes)-len(allArgNames))...),
			})
		}
		if !langIsSQL {
			return nil
		}
		if sqlStandardBody {
			return c.judgeBody(func() error {
				if len(parsedBody.stmts) == 0 {
					return c.checkSQLFunctionResult(nil, kind, retOID, outTypes)
				}
				last := parsedBody.stmts[len(parsedBody.stmts)-1]
				if last.query == nil {
					return nil
				}
				return c.checkSQLFunctionResult(last.query, kind, retOID, outTypes)
			})
		}
		return c.checkSQLFunctionBody(body, fnParams, kind, retOID, outTypes)
	}

	argDefaults, argDefaultExprs := c.paramDefaults(stmt.Parameters, len(argOIDs), int(nArgDefaults))
	defaultTypes := c.paramDefaultTypes(stmt.Parameters, argOIDs, int(nArgDefaults))

	// PG convention: proargnames is NULL when no parameter has a name, and
	// proargmodes and proallargtypes are NULL when all params are IN.
	// pg: interpret_function_parameter_list — if (!have_names) *parameterNames = NIL
	// pg: interpret_function_parameter_list (line 467)
	if !slices.ContainsFunc(allArgNames, func(n string) bool { return n != "" }) {
		allArgNames = nil
	}
	var storedArgModes []byte
	var storedAllArgTypes []uint32
	if outCount > 0 || varCount > 0 || hasTableParams {
		storedArgModes = allArgModes
		storedAllArgTypes = allArgTypes
	}

	// Check for an existing routine of the name and input argument types in
	// the schema, a built-in one among them.
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (PROCNAMEARGSNSP)
	existing := c.procWithArgs(schema.OID, name, argOIDs)
	if existing != nil {
		if !orReplace {
			return errDuplicateFunction(name)
		}
		if existing.Kind != kind {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
				"cannot change routine kind of existing function %q", name)}
		}
		// OrReplace: verify return type and setof flag match. A stand-in
		// built from a signature has the result of none.
		standIn := c.isSignatureStandIn(existing.OID)
		if !standIn && (existing.RetType != retOID || existing.RetSet != returnSet) {
			if isProcedure {
				return errInvalidFunctionDefinition("cannot change whether a procedure has output parameters")
			}
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"cannot change return type of existing function %q", name))
		}
		up := c.userProcs[existing.OID]
		if up == nil {
			// A built-in routine is not the catalog's to rewrite. Its
			// argument names, defaults and output arguments are those of
			// the latest release, which an older one need not share, so
			// they are not compared.
			if err := c.checkFunctionReferences(stmt.Parameters, allArgTypes, parsedBody); err != nil {
				return err
			}
			return validateBody()
		}
		// A RECORD result may not change the row type its output arguments
		// make.
		// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (build_function_result_tupdesc_t)
		if retOID == RECORDOID && !standIn && !slices.EqualFunc(
			outArgRowType(existing.Kind, existing.AllArgTypes, existing.ArgModes, existing.ArgNames),
			outArgRowType(kind, storedAllArgTypes, storedArgModes, allArgNames),
			func(a, b outArgColumn) bool { return a == b }) {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"cannot change return type of existing function %q", name))
		}
		// Replace the body and attributes.
		if up != nil {
			// A replacement may not rename an input parameter.
			// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (proargnames)
			old := sqlFnInputParams(up.Name, nil, up.ArgTypes)
			old.names = old.names[:0]
			for i, n := range up.ArgNames {
				if up.ArgModes == nil || i < len(up.ArgModes) && up.ArgModes[i] != 'o' && up.ArgModes[i] != 't' {
					old.names = append(old.names, n)
				}
			}
			for i, n := range old.names {
				if n != "" && i < len(fnParams.names) && fnParams.names[i] != n {
					return errInvalidFunctionDefinition(fmt.Sprintf("cannot change name of input parameter %q", n))
				}
			}
		}
		if up != nil {
			// A replacement may add parameter defaults, but not remove one
			// or change one's type.
			// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (pronargdefaults)
			if old := int(up.NArgDefaults); old > 0 {
				if int(nArgDefaults) < old {
					return errInvalidFunctionDefinition("cannot remove parameter defaults from existing function")
				}
				if up.ArgDefaultTypes != nil && defaultTypes != nil {
					added := len(defaultTypes) - old
					for i, typ := range up.ArgDefaultTypes {
						if defaultTypes[added+i] != typ {
							return errInvalidFunctionDefinition("cannot change data type of existing parameter default value")
						}
					}
				}
			}
		}
		if err := c.checkFunctionReferences(stmt.Parameters, allArgTypes, parsedBody); err != nil {
			return err
		}
		// The body is validated against the replacement's defaults, as
		// PostgreSQL validates it after updating pg_proc.
		// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (validator call)
		oldNArgDefaults := existing.NArgDefaults
		existing.NArgDefaults = nArgDefaults
		if err := validateBody(); err != nil {
			existing.NArgDefaults = oldNArgDefaults
			return err
		}
		if up != nil {
			fnParams.procOID = existing.OID
			up.NArgDefaults = nArgDefaults
			up.ArgDefaultTypes = defaultTypes
			up.ArgDefaults = argDefaults
			up.argDefaultExprs = argDefaultExprs
			existing.NArgDefaults = nArgDefaults
			up.Volatile = volatile
			up.Parallel = parallel
			up.IsStrict = isStrict
			up.SecDef = secDef
			up.LeakProof = isLeakProof
			up.IsWindow = isWindowFunc
			up.Cost = costStr
			up.Rows = rowsStr
			up.SetConfig = slices.Clone(setConfig)
			up.Support = support
			up.SupportOID = supportOID
			up.Language = language
			up.Body = body
			up.LinkSymbol = linkSymbol
			up.HasSqlBody = sqlStandardBody
			up.sqlBody = parsedBody
			up.sqlStandIn = false
			up.signatureStandIn = false
			up.RetType, up.RetSet = retOID, returnSet
			up.ArgNames, up.ArgModes, up.AllArgTypes = allArgNames, storedArgModes, storedAllArgTypes
			if c.mayChangeSettings(up) {
				c.settingCode = true
			}
		}
		existing.ArgNames, existing.ArgModes, existing.AllArgTypes = allArgNames, storedArgModes, storedAllArgTypes
		existing.RetType, existing.RetSet = retOID, returnSet
		if standIn {
			c.refreshStandInResults(existing.OID, retOID)
		}
		existing.Volatile = volatile
		existing.Parallel = parallel
		existing.IsStrict = isStrict
		existing.SecDef = secDef
		existing.LeakProof = isLeakProof
		// Rebuild all normal dependencies (arg/return types, support, defaults, SQL body)
		// so dropped helpers/tables from replaced defaults or bodies are detached.
		c.removeDepsOf('f', existing.OID)
		c.recordFunctionDependencies(existing.OID, argOIDs, retOID, supportOID, stmt.Parameters, parsedBody)
		c.recordLanguageDependency(existing.OID, language)
		return nil
	}

	if err := c.checkFunctionReferences(stmt.Parameters, allArgTypes, parsedBody); err != nil {
		return err
	}

	// Allocate OID.
	procOID := c.oidGen.Next()

	// Register as BuiltinProc so resolveFunc works.
	bp := &BuiltinProc{
		OID:          procOID,
		Name:         name,
		Kind:         kind,
		SecDef:       secDef,
		LeakProof:    isLeakProof,
		IsStrict:     isStrict,
		RetSet:       returnSet,
		Volatile:     volatile,
		Parallel:     parallel,
		Variadic:     variadicOID,
		NArgs:        int16(len(argOIDs)),
		NArgDefaults: nArgDefaults,
		RetType:      retOID,
		ArgTypes:     argOIDs,
	}
	c.procByOID[procOID] = bp
	c.procByName[name] = append(c.procByName[name], bp)

	bp.ArgNames = allArgNames
	bp.ArgModes = storedArgModes
	bp.AllArgTypes = storedAllArgTypes

	// Create UserProc metadata.
	up := &UserProc{
		OID:             procOID,
		Name:            name,
		Schema:          schema,
		OwnerName:       c.currentOwner(),
		Kind:            kind,
		ArgTypes:        argOIDs,
		RetType:         retOID,
		RetSet:          returnSet,
		Volatile:        volatile,
		Parallel:        parallel,
		IsStrict:        isStrict,
		SecDef:          secDef,
		LeakProof:       isLeakProof,
		IsWindow:        isWindowFunc,
		Cost:            costStr,
		Rows:            rowsStr,
		SetConfig:       slices.Clone(setConfig),
		Support:         support,
		SupportOID:      supportOID,
		Language:        language,
		Body:            body,
		LinkSymbol:      linkSymbol,
		HasSqlBody:      sqlStandardBody,
		sqlBody:         parsedBody,
		ArgNames:        allArgNames,
		ArgModes:        storedArgModes,
		AllArgTypes:     storedAllArgTypes,
		ArgDefaultTypes: defaultTypes,
		ArgDefaults:     argDefaults,
		argDefaultExprs: argDefaultExprs,
		NArgDefaults:    nArgDefaults,
	}
	fnParams.procOID = procOID
	c.userProcs[procOID] = up

	c.recordFunctionDependencies(procOID, argOIDs, retOID, supportOID, stmt.Parameters, parsedBody)
	c.recordLanguageDependency(procOID, language)

	if err := validateBody(); err != nil {
		c.removeFunction(procOID, name)
		return err
	}
	if c.mayChangeSettings(up) {
		c.settingCode = true
	}
	return nil
}

// checkRoutineSignature refuses a routine signature ProcedureCreate refuses:
// more than FUNC_MAX_ARGS input arguments (54023), output arguments not
// counted; or a result or output argument of a polymorphic type the input
// arguments do not settle, or of type internal with no input argument of
// type internal (42P13).
//
// pg: src/backend/catalog/pg_proc.c:156 (REL_18_7) — ProcedureCreate
// pg: src/backend/catalog/pg_proc.c:182 (REL_12_22) — ProcedureCreate
func (c *Catalog) checkRoutineSignature(retType uint32, argTypes, allArgTypes []uint32, argModes []byte) error {
	if len(argTypes) > funcMaxArgs {
		return &Error{Code: CodeTooManyArguments, Message: fmt.Sprintf("functions cannot have more than %d arguments", funcMaxArgs)}
	}
	check := func(t uint32) error {
		if !c.routineResultSettles(t, argTypes) {
			return errInvalidFunctionDefinition("cannot determine result data type")
		}
		if t == INTERNALOID && !slices.Contains(argTypes, INTERNALOID) {
			return errInvalidFunctionDefinition(`unsafe use of pseudo-type "internal"`)
		}
		return nil
	}
	if err := check(retType); err != nil {
		return err
	}
	for i, mode := range argModes {
		if mode == 'o' || mode == 'b' || mode == 't' {
			if err := check(allArgTypes[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// routineResultSettles reports whether a routine of argument types args
// settles a result, or output argument, of type ret as ProcedureCreate
// wants: before 13, any polymorphic argument settles any polymorphic result
// but anyrange, which only an anyrange argument settles.
//
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (12: anyrangeInParam)
// pg: src/backend/parser/parse_coerce.c — check_valid_polymorphic_signature
func (c *Catalog) routineResultSettles(ret uint32, args []uint32) bool {
	if !c.release.polymorphicFamilies && ret == ANYRANGEOID && !slices.Contains(args, ANYRANGEOID) {
		return false
	}
	return c.polymorphicResultSettles(ret, args)
}

// outArgColumn is a column of the row type a routine's output arguments
// make.
type outArgColumn struct {
	name string
	typ  uint32
}

// outArgRowType is the row type the output arguments of a routine of kind
// make, as pg_proc stores them, or nil when they make none: a function's
// make one of two or more, a procedure's of one or more. An unnamed
// argument's column is named column<n>, for its place among them.
//
// pg: src/backend/utils/fmgr/funcapi.c — build_function_result_tupdesc_d
func outArgRowType(kind byte, allArgTypes []uint32, modes []byte, names []string) []outArgColumn {
	var cols []outArgColumn
	for i, mode := range modes {
		if mode == 'i' || mode == 'v' || i >= len(allArgTypes) {
			continue
		}
		name := ""
		if i < len(names) {
			name = names[i]
		}
		if name == "" {
			name = fmt.Sprintf("column%d", len(cols)+1)
		}
		cols = append(cols, outArgColumn{name: name, typ: allArgTypes[i]})
	}
	if len(cols) == 0 || len(cols) < 2 && kind != PROKIND_PROCEDURE {
		return nil
	}
	return cols
}

// checkFunctionReferences refuses the parameter defaults and SQL-standard
// body that recordFunctionDependencies could not record.
//
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (recordDependencyOnExpr)
func (c *Catalog) checkFunctionReferences(params *nodes.List, paramTypes []uint32, body *sqlBody) error {
	if params != nil {
		i := -1
		for _, item := range params.Items {
			fp, ok := item.(*nodes.FunctionParameter)
			if !ok {
				continue
			}
			i++
			if fp.Defexpr == nil {
				continue
			}
			analyzed, err := c.AnalyzeExprNoContext(fp.Defexpr)
			if err != nil || analyzed == nil {
				continue
			}
			var typeOID uint32
			if i < len(paramTypes) && !isPolymorphic(paramTypes[i]) {
				typeOID = paramTypes[i]
			}
			if err := c.checkCoercedReferences(analyzed, typeOID); err != nil {
				return err
			}
		}
	}
	if body != nil {
		for _, s := range body.stmts {
			if s != nil {
				if err := c.checkQueryReferences(s.query); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *Catalog) recordFunctionDependencies(
	procOID uint32,
	argOIDs []uint32,
	retOID uint32,
	supportOID uint32,
	params *nodes.List,
	body *sqlBody,
) {
	// Record dependencies on arg/return/support types/routines.
	for _, aoid := range argOIDs {
		if aoid >= FirstNormalObjectId {
			c.recordDependency('f', procOID, 0, 't', aoid, 0, DepNormal)
		}
	}
	if retOID >= FirstNormalObjectId {
		c.recordDependency('f', procOID, 0, 't', retOID, 0, DepNormal)
	}
	if supportOID >= FirstNormalObjectId {
		c.recordDependency('f', procOID, 0, 'f', supportOID, 0, DepNormal)
	}

	// Record dependencies from default expressions.
	// pg: src/backend/commands/functioncmds.c — CreateFunction (recordDependencyOnExpr for defaults)
	if params != nil {
		for _, item := range params.Items {
			fp, ok := item.(*nodes.FunctionParameter)
			if !ok || fp.Defexpr == nil {
				continue
			}
			analyzed, err := c.AnalyzeExprNoContext(fp.Defexpr)
			if err == nil && analyzed != nil {
				c.recordDependencyOnExpr('f', procOID, analyzed, DepNormal)
			} else if c.unknownOnSnapshot(err) {
				// One kept as written depends on what its parts call.
				if read, rerr := c.writtenReads(fp.Defexpr, c.AnalyzeExprNoContext); rerr == nil {
					for _, e := range read {
						c.recordDependencyOnExpr('f', procOID, e, DepNormal)
					}
				}
			}
		}
	}

	// A SQL-standard body depends on what it uses; a string body on
	// nothing.
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
	//   if (languageObjectId == SQLlanguageId && prosqlbody)
	//       recordDependencyOnExpr(&myself, prosqlbody, NIL, DEPENDENCY_NORMAL);
	if body != nil {
		c.recordStoredDeps('f', procOID, body.stmts)
	}
}

// paramDefaultTypes returns the type of each parameter default, in order,
// as PostgreSQL stores it: the parameter's type, or for a polymorphic
// parameter the default expression's own type. Defaults belong to the last
// nDefaults input parameters. It returns nil when a default cannot be
// analyzed.
//
// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list (coerce_to_specific_type)
func (c *Catalog) paramDefaultTypes(params *nodes.List, argOIDs []uint32, nDefaults int) []uint32 {
	if params == nil || nDefaults == 0 || nDefaults > len(argOIDs) {
		return nil
	}
	var types []uint32
	for _, item := range params.Items {
		fp, ok := item.(*nodes.FunctionParameter)
		if !ok || fp.Defexpr == nil {
			continue
		}
		analyzed, err := c.AnalyzeExprNoContext(fp.Defexpr)
		if err != nil || analyzed == nil {
			return nil
		}
		types = append(types, analyzed.exprType())
	}
	if len(types) != nDefaults {
		return nil
	}
	first := len(argOIDs) - nDefaults
	for i := range types {
		if pt := argOIDs[first+i]; !isPolymorphic(pt) {
			types[i] = pt
		}
	}
	return types
}

func (c *Catalog) paramDefaults(params *nodes.List, nInputArgs, nDefaults int) ([]string, []AnalyzedExpr) {
	if params == nil || nDefaults == 0 || nDefaults > nInputArgs {
		return nil, nil
	}
	defaults := make([]string, nInputArgs)
	exprs := make([]AnalyzedExpr, nInputArgs)
	inputIdx := 0
	for _, item := range params.Items {
		fp, ok := item.(*nodes.FunctionParameter)
		if !ok {
			continue
		}
		if fp.Mode == nodes.FUNC_PARAM_OUT || fp.Mode == nodes.FUNC_PARAM_TABLE {
			continue
		}
		if fp.Defexpr != nil && inputIdx < len(defaults) {
			analyzed, err := c.AnalyzeExprNoContext(fp.Defexpr)
			if err == nil && analyzed != nil {
				defaults[inputIdx] = c.DeparseExpr(analyzed, nil, false)
				exprs[inputIdx] = analyzed
			} else if c.unknownOnSnapshot(err) {
				// One naming what a snapshot lacks is kept as written.
				defaults[inputIdx] = c.writtenText(fp.Defexpr)
			}
		}
		inputIdx++
	}
	return defaults, exprs
}

// checkParamDefault checks that a parameter's DEFAULT casts to its type by
// assignment. A polymorphic type takes any value the call resolves.
//
// pg: src/backend/parser/parse_coerce.c — coerce_to_specific_type_typmod
func (c *Catalog) checkParamDefault(def AnalyzedExpr, typ uint32) error {
	if def == nil || typ == 0 || isPolymorphic(typ) {
		return nil
	}
	from := def.exprType()
	if from == typ || from == 0 {
		return nil
	}
	if from != UNKNOWNOID && !c.CanCoerce(from, typ, 'a') {
		return errDatatypeMismatch(fmt.Sprintf("argument of DEFAULT must be type %s, not type %s", c.formatType(typ, -1), c.formatType(from, -1)))
	}
	_, err := c.coerceToTargetTypeWithFormat(def, from, typ, 'a', 'i')
	return err
}

func createFunctionStmtIsProcedure(stmt *nodes.CreateFunctionStmt) bool {
	if stmt == nil || stmt.Options == nil {
		return false
	}
	for _, item := range stmt.Options.Items {
		de, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		if strings.EqualFold(de.Defname, "isProcedure") {
			return defElemBool(de)
		}
	}
	return false
}

// bodyOrderingDeps returns, for each SQL function with a string body, an
// entry on each table its body names. PostgreSQL records no dependency for
// such a body, so a DROP ignores them; they only order a migration, which
// must create a table before a function check_function_bodies reads it in.
func (c *Catalog) bodyOrderingDeps() []DepEntry {
	var out []DepEntry
	for _, up := range c.userProcs {
		if up.HasSqlBody || !c.writtenInSQL(up) || up.Body == "" {
			continue
		}
		stmts, err := parser.Parse(up.Body)
		if err != nil || stmts == nil {
			continue
		}
		seen := map[uint32]bool{}
		for _, stmt := range stmts.Items {
			nodes.Inspect(stmt, func(n nodes.Node) bool {
				if rv, ok := n.(*nodes.RangeVar); ok && rv != nil {
					if _, rel, err := c.findRelation(rv.Schemaname, rv.Relname); err == nil && rel != nil && !seen[rel.OID] {
						seen[rel.OID] = true
						out = append(out, DepEntry{ObjType: 'f', ObjOID: up.OID, RefType: 'r', RefOID: rel.OID, DepType: DepNormal})
					}
				}
				return true
			})
		}
	}
	return out
}

// CreateCast registers a user-defined cast, checking it as PostgreSQL does:
// neither type a shell or a pseudo-type; a cast function of one to three
// arguments, the first taking the source type and any second and third an
// integer and a boolean, returning the target type, and neither an
// aggregate, a window function nor one returning a set; a cast WITHOUT
// FUNCTION between types of one physical layout, neither a composite, an
// array, an enum nor a domain (nor, from 17, a range or multirange); and a
// type cast to itself only by a function of two or three arguments. The
// superuser and ownership checks are not made: the catalog keeps no roles'
// privileges.
//
// pg: src/backend/commands/functioncmds.c:1551 (REL_18_7) — CreateCast
// pg: src/backend/catalog/pg_cast.c — CastCreate
func (c *Catalog) CreateCast(stmt *nodes.CreateCastStmt) error {
	srcOID, err := c.typenameTypeID(stmt.Sourcetype)
	if err != nil {
		return err
	}
	tgtOID, err := c.typenameTypeID(stmt.Targettype)
	if err != nil {
		return err
	}
	srcBT := c.typeByOID[srcOID]
	tgtBT := c.typeByOID[tgtOID]
	var srcKind, tgtKind byte
	if srcBT != nil {
		srcKind = srcBT.Type
	}
	if tgtBT != nil {
		tgtKind = tgtBT.Type
	}

	if srcKind == 'p' {
		return &Error{Code: CodeWrongObjectType,
			Message: fmt.Sprintf("source data type %s is a pseudo-type", typeNameAsWritten(stmt.Sourcetype))}
	}
	if tgtKind == 'p' {
		return &Error{Code: CodeWrongObjectType,
			Message: fmt.Sprintf("target data type %s is a pseudo-type", typeNameAsWritten(stmt.Targettype))}
	}

	// Domains are allowed for historical reasons, but warned about.
	if srcKind == 'd' {
		c.addWarning(CodeWarning,
			"cast will be ignored because the source data type is a domain")
	} else if tgtKind == 'd' {
		c.addWarning(CodeWarning,
			"cast will be ignored because the target data type is a domain")
	}

	var method byte
	switch {
	case stmt.Func != nil:
		method = 'f'
	case stmt.Inout:
		method = 'i'
	default:
		method = 'b'
	}

	var funcOID uint32
	nargs := 0
	if method == 'f' {
		proc, err := c.lookupFuncWithArgs(nodes.OBJECT_FUNCTION, stmt.Func)
		if err != nil {
			return err
		}
		funcOID = proc.OID
		nargs = len(proc.ArgTypes)
		if nargs < 1 || nargs > 3 {
			return errInvalidObjectDefinition("cast function must take one to three arguments")
		}
		if !c.IsBinaryCoercible(srcOID, proc.ArgTypes[0]) {
			return errInvalidObjectDefinition("argument of cast function must match or be binary-coercible from source data type")
		}
		if nargs > 1 && proc.ArgTypes[1] != INT4OID {
			return errInvalidObjectDefinition("second argument of cast function must be type integer")
		}
		if nargs > 2 && proc.ArgTypes[2] != BOOLOID {
			return errInvalidObjectDefinition("third argument of cast function must be type boolean")
		}
		// A stand-in built from a signature has the result of none.
		if !c.IsBinaryCoercible(proc.RetType, tgtOID) && !c.isSignatureStandIn(proc.OID) {
			return errInvalidObjectDefinition("return data type of cast function must match or be binary-coercible to target data type")
		}
		if proc.Kind != 'f' {
			return errInvalidObjectDefinition("cast function must be a normal function")
		}
		if proc.RetSet {
			return errInvalidObjectDefinition("cast function must not return a set")
		}
	}

	if method == 'b' {
		// The types must agree in size, alignment and pass-by-value, a
		// crude check that they are laid out alike.
		if srcBT != nil && tgtBT != nil &&
			(srcBT.Len != tgtBT.Len || srcBT.ByVal != tgtBT.ByVal || srcBT.Align != tgtBT.Align) {
			return errInvalidObjectDefinition("source and target data types are not physically compatible")
		}
		// Composite, array, range and enum values embed OIDs, and a domain
		// is cast to its base type already and from it through its
		// constraints.
		if srcKind == 'c' || tgtKind == 'c' {
			return errInvalidObjectDefinition("composite data types are not binary-compatible")
		}
		if c.elementType(srcOID) != 0 || c.elementType(tgtOID) != 0 {
			return errInvalidObjectDefinition("array data types are not binary-compatible")
		}
		if c.release.binaryCastRefusesRanges &&
			(srcKind == 'r' || tgtKind == 'r' || srcKind == 'm' || tgtKind == 'm') {
			return errInvalidObjectDefinition("range data types are not binary-compatible")
		}
		if srcKind == 'e' || tgtKind == 'e' {
			return errInvalidObjectDefinition("enum data types are not binary-compatible")
		}
		if srcKind == 'd' || tgtKind == 'd' {
			return errInvalidObjectDefinition("domain data types must not be marked binary-compatible")
		}
	}

	// A type is cast to itself only by a length coercion function, which a
	// function of more than one argument is taken to be.
	if srcOID == tgtOID && nargs < 2 {
		return errInvalidObjectDefinition("source data type and target data type are the same")
	}

	var ctx byte
	switch stmt.Context {
	case nodes.COERCION_IMPLICIT:
		ctx = 'i'
	case nodes.COERCION_ASSIGNMENT:
		ctx = 'a'
	default:
		ctx = 'e'
	}

	key := castKey{source: srcOID, target: tgtOID}
	if c.castIndex[key] != nil {
		return &Error{Code: CodeDuplicateObject,
			Message: fmt.Sprintf("cast from type %s to type %s already exists",
				c.formatType(srcOID, -1), c.formatType(tgtOID, -1))}
	}

	c.castIndex[key] = &BuiltinCast{
		Source:  srcOID,
		Target:  tgtOID,
		Func:    funcOID,
		Context: ctx,
		Method:  method,
	}
	return nil
}

// CreateTransform checks CREATE TRANSFORM as PostgreSQL does, in its
// order: the type, which may be neither a shell, a pseudo-type nor a
// domain; the language; then each function, a normal function of one
// argument of type internal that is not volatile and returns no set, the
// FROM SQL one returning internal and the TO SQL one the type. The catalog
// keeps no transform, so whether one of the type and language exists, which
// refuses CREATE TRANSFORM without OR REPLACE, is not checked; nor are the
// ownership and privilege checks, the catalog keeping no roles' privileges.
// A type a snapshot does not hold is not refused, and with it the functions
// are not judged.
//
// pg: src/backend/commands/functioncmds.c — CreateTransform, check_transform_function
func (c *Catalog) CreateTransform(stmt *nodes.CreateTransformStmt) error {
	typeID, err := c.typenameTypeID(stmt.TypeName)
	if err != nil {
		if schema, _ := typeNameParts(stmt.TypeName); c.snapshotLacks(err, schema) {
			_, err := c.lookupLanguage(stmt.Lang)
			return err
		}
		return err
	}
	if t := c.typeByOID[typeID]; t != nil {
		switch t.Type {
		case 'p':
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("data type %s is a pseudo-type", typeNameAsWritten(stmt.TypeName))}
		case 'd':
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("data type %s is a domain", typeNameAsWritten(stmt.TypeName))}
		}
	}
	if _, err := c.lookupLanguage(stmt.Lang); err != nil {
		return err
	}
	if stmt.Fromsql != nil {
		proc, err := c.lookupFuncWithArgs(nodes.OBJECT_FUNCTION, stmt.Fromsql)
		if err != nil {
			return err
		}
		if !c.mayReturn(proc, INTERNALOID) {
			return errInvalidObjectDefinition("return data type of FROM SQL function must be internal")
		}
		if err := c.checkTransformFunction(proc); err != nil {
			return err
		}
	}
	if stmt.Tosql != nil {
		proc, err := c.lookupFuncWithArgs(nodes.OBJECT_FUNCTION, stmt.Tosql)
		if err != nil {
			return err
		}
		if !c.mayReturn(proc, typeID) {
			return errInvalidObjectDefinition("return data type of TO SQL function must be the transform data type")
		}
		if err := c.checkTransformFunction(proc); err != nil {
			return err
		}
	}
	return nil
}

// checkTransformFunction checks a transform's FROM SQL or TO SQL function:
// not volatile, a normal function, returning no set, of one argument of
// type internal. A stand-in built from a signature may not know its
// volatility (volatilityUnknown).
//
// pg: src/backend/commands/functioncmds.c — check_transform_function
func (c *Catalog) checkTransformFunction(proc *BuiltinProc) error {
	switch {
	case proc.Volatile == 'v' && !c.volatilityUnknown(proc.OID):
		return errInvalidObjectDefinition("transform function must not be volatile")
	case proc.Kind != PROKIND_FUNCTION:
		return errInvalidObjectDefinition("transform function must be a normal function")
	case proc.RetSet:
		return errInvalidObjectDefinition("transform function must not return a set")
	case len(proc.ArgTypes) != 1:
		return errInvalidObjectDefinition("transform function must take one argument")
	case proc.ArgTypes[0] != INTERNALOID:
		return errInvalidObjectDefinition("first argument of transform function must be type internal")
	}
	return nil
}

// typeShellMake creates a shell type entry (IsDefined=false).
//
// pg: src/backend/catalog/pg_type.c — TypeShellMake
func (c *Catalog) typeShellMake(name string, namespace uint32) uint32 {
	oid := c.oidGen.Next()
	bt := &BuiltinType{
		OID:       oid,
		TypeName:  name,
		Namespace: namespace,
		IsDefined: false,
		Type:      'p', // pseudo until defined
		Category:  'P', // TYPCATEGORY_PSEUDOTYPE
		Len:       4,
		ByVal:     true,
		Delim:     ',',
		Align:     'i',
		Storage:   'p',
		TypeMod:   -1,
	}
	c.typeByOID[oid] = bt
	c.typeByName[typeKey{ns: namespace, name: name}] = bt
	c.recordTypeOwner(oid)
	// A snapshot's load makes a shell for a type a synced C function returns
	// that the snapshot does not carry: the server's base type, which
	// Bytebase does not sync. It is a base type here too, so no check takes
	// it for a pseudo-type, it has the array type DefineType gives a base
	// type, and it is not refused as a shell (refusedShell). Its layout is
	// unknown, so it takes the one that admits every storage and
	// compression a column may set: variable length, extended storage.
	if c.installingSnapshot {
		bt.Type = TYPTYPE_BASE
		bt.Category = 'U'
		bt.Len = -1
		bt.ByVal = false
		bt.Storage = 'x'
		if c.snapshotShells == nil {
			c.snapshotShells = make(map[uint32]bool)
		}
		c.snapshotShells[oid] = true
		if arrayName, err := c.newArrayTypeName(name, namespace); err == nil {
			arrayOID := c.oidGen.Next()
			c.typeByOID[arrayOID] = &BuiltinType{
				OID:       arrayOID,
				TypeName:  arrayName,
				Namespace: namespace,
				Len:       -1,
				Type:      TYPTYPE_BASE,
				Category:  'A',
				IsDefined: true,
				Delim:     ',',
				Elem:      oid,
				Align:     'i',
				Storage:   'x',
				TypeMod:   -1,
			}
			c.typeByName[typeKey{ns: namespace, name: arrayName}] = c.typeByOID[arrayOID]
			c.recordTypeOwner(arrayOID)
			bt.Array = arrayOID
		}
	}
	return oid
}

// refusedShell reports whether t is a shell type, which a statement that
// uses the type refuses: one CREATE TYPE has not defined, unless a
// snapshot's load made it for a type the server defines (snapshotShells).
//
// pg: src/backend/parser/parse_type.c — typenameType
func (c *Catalog) refusedShell(t *BuiltinType) bool {
	return t != nil && !t.IsDefined && !c.snapshotShells[t.OID]
}

// removeFunction removes a function from all catalog maps.
func (c *Catalog) removeFunction(procOID uint32, name string) {
	delete(c.userProcs, procOID)
	delete(c.procByOID, procOID)
	delete(c.extensionMembers, procOID)

	// Remove from procByName.
	list := c.procByName[name]
	for i, p := range list {
		if p.OID == procOID {
			c.procByName[name] = append(list[:i], list[i+1:]...)
			break
		}
	}
	if len(c.procByName[name]) == 0 {
		delete(c.procByName, name)
	}

	for key, cast := range c.castIndex {
		if cast.Func == procOID {
			delete(c.castIndex, key)
			delete(c.extensionCasts, key)
		}
	}

	c.removeGrantsForObject('f', procOID)
	c.removeComments('f', procOID)
	c.removeDepsOf('f', procOID)
	c.removeDepsOn('f', procOID)
}

// resolveRoutineTarget finds the routine an ObjectWithArgs names, as
// lookupFuncWithArgs does, with its schema and, for a routine a statement
// made, its definition: up is nil for a built-in routine.
func (c *Catalog) resolveRoutineTarget(objType nodes.ObjectType, owa *nodes.ObjectWithArgs) (*Schema, *BuiltinProc, *UserProc, error) {
	bp, err := c.lookupFuncWithArgs(objType, owa)
	if err != nil {
		return nil, nil, nil, err
	}
	return c.schemas[c.procNamespace(bp.OID)], bp, c.userProcs[bp.OID], nil
}

// lookupFuncWithArgs finds the routine an ObjectWithArgs names, built-in
// or not, as LookupFuncWithArgs does. More than FUNC_MAX_ARGS arguments
// are refused before anything is looked up; then the argument types are
// looked up, then the schema the name gives. A list of argument types names
// the routine of exactly those input types, whatever its kind, which must
// then be of the kind objType names: FUNCTION takes any routine but a
// procedure, AGGREGATE an aggregate, PROCEDURE a procedure and ROUTINE any.
// A name with no list names the one routine of that name (funcLookupByKind:
// from 14, the one of the kind named).
//
// pg: src/backend/parser/parse_func.c — LookupFuncWithArgs, LookupFuncNameInternal
func (c *Catalog) lookupFuncWithArgs(objType nodes.ObjectType, owa *nodes.ObjectWithArgs) (*BuiltinProc, error) {
	if owa.Objargs != nil && len(owa.Objargs.Items) > funcMaxArgs {
		kinds := "functions"
		if objType == nodes.OBJECT_PROCEDURE {
			kinds = "procedures"
		}
		return nil, &Error{Code: CodeTooManyArguments, Message: fmt.Sprintf("%s cannot have more than %d arguments", kinds, funcMaxArgs)}
	}
	argOIDs, err := c.routineArgOIDs(owa)
	if err != nil {
		return nil, err
	}
	nargs := len(argOIDs)
	if owa.ArgsUnspecified {
		nargs = -1
	}
	candidates, err := c.funcCandidates(owa.Objname, nargs)
	if err != nil {
		return nil, err
	}
	var found *BuiltinProc
	ambiguous := false
	if nargs < 0 && !c.release.funcLookupByKind {
		// The name must give one routine, of any kind.
		switch len(candidates) {
		case 1:
			found = candidates[0]
		case 0:
		default:
			ambiguous = true
		}
	} else {
		for _, p := range candidates {
			if nargs >= 0 && !slices.Equal(p.ArgTypes, argOIDs) {
				continue
			}
			// Without an argument list only a routine of the kind named
			// counts; with one, the kind is checked once it is found.
			if nargs < 0 && !lookupKindAdmits(objType, p.Kind) {
				continue
			}
			if found != nil {
				found, ambiguous = nil, true
				break
			}
			found = p
		}
	}
	if c.release.procedureOutArgs && (objType == nodes.OBJECT_PROCEDURE || objType == nodes.OBJECT_ROUTINE) &&
		len(argOIDs) > 0 && !owa.ArgsUnspecified && !owa.ArgModesGiven && !ambiguous {
		all, allAmbiguous, err := c.lookupFuncByAllArgs(objType, owa.Objname, argOIDs)
		if err != nil {
			return nil, err
		}
		switch {
		case all != nil && found != nil && all != found:
			found, ambiguous = nil, true
		case all != nil:
			found = all
		case allAmbiguous:
			found, ambiguous = nil, true
		}
	}
	name := nameListToString(owa.Objname)
	if found != nil {
		sig := c.funcSignatureString(owa.Objname, nil, argOIDs)
		switch objType {
		case nodes.OBJECT_FUNCTION:
			// An aggregate or a window function is a function here.
			if found.Kind == PROKIND_PROCEDURE {
				return nil, &Error{Code: CodeWrongObjectType, Message: sig + " is not a function"}
			}
		case nodes.OBJECT_PROCEDURE:
			if found.Kind != PROKIND_PROCEDURE {
				return nil, &Error{Code: CodeWrongObjectType, Message: sig + " is not a procedure"}
			}
		case nodes.OBJECT_AGGREGATE:
			if found.Kind != PROKIND_AGGREGATE {
				return nil, &Error{Code: CodeWrongObjectType, Message: "function " + sig + " is not an aggregate"}
			}
		}
		return found, nil
	}
	kind := "function"
	switch objType {
	case nodes.OBJECT_PROCEDURE:
		kind = "procedure"
	case nodes.OBJECT_AGGREGATE:
		kind = "aggregate"
	case nodes.OBJECT_ROUTINE:
		if ambiguous {
			kind = "routine"
		}
	}
	if ambiguous {
		return nil, &Error{Code: CodeAmbiguousFunction, Message: fmt.Sprintf("%s name %q is not unique", kind, name)}
	}
	switch {
	case owa.ArgsUnspecified && objType == nodes.OBJECT_AGGREGATE:
		return nil, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("could not find an aggregate named %q", name)}
	case owa.ArgsUnspecified:
		return nil, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("could not find a %s named %q", kind, name)}
	case objType == nodes.OBJECT_AGGREGATE && len(argOIDs) == 0:
		return nil, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("aggregate %s(*) does not exist", name)}
	}
	return nil, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("%s %s does not exist", kind, c.funcSignatureString(owa.Objname, nil, argOIDs))}
}

// lookupFuncByAllArgs finds the routine of a qualified name whose arguments,
// OUT ones too, are of types argOIDs: for PROCEDURE a procedure, for
// ROUTINE any routine. The first schema of the search path that has a
// routine of those arguments, of any kind, answers, hiding the later
// schemas' before the kind is checked; two of the kind there are
// ambiguous.
//
// pg: src/backend/parser/parse_func.c — LookupFuncNameInternal (include_out_arguments)
// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates (include_out_arguments)
func (c *Catalog) lookupFuncByAllArgs(objType nodes.ObjectType, names *nodes.List, argOIDs []uint32) (*BuiltinProc, bool, error) {
	schemaName, name := qualifiedName(names)
	path := c.routineSearchPathWithCatalog()
	if schemaName != "" {
		s, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return nil, false, err
		}
		path = []uint32{s.OID}
	}
	for _, ns := range path {
		var found *BuiltinProc
		matched := false
		for _, p := range c.procByName[name] {
			if c.procNamespace(p.OID) != ns {
				continue
			}
			all := p.AllArgTypes
			if all == nil {
				all = p.ArgTypes
			}
			if !slices.Equal(all, argOIDs) {
				continue
			}
			matched = true
			if objType == nodes.OBJECT_PROCEDURE && p.Kind != PROKIND_PROCEDURE {
				continue
			}
			if found != nil {
				return nil, true, nil
			}
			found = p
		}
		if matched {
			return found, false, nil
		}
	}
	return nil, false, nil
}

// lookupKindAdmits reports whether a lookup by name for a routine of
// objType sees a routine of kind prokind: one for a function or an
// aggregate sees any but a procedure.
//
// pg: src/backend/parser/parse_func.c — LookupFuncNameInternal
func lookupKindAdmits(objType nodes.ObjectType, prokind byte) bool {
	switch objType {
	case nodes.OBJECT_FUNCTION, nodes.OBJECT_AGGREGATE:
		return prokind != PROKIND_PROCEDURE
	case nodes.OBJECT_PROCEDURE:
		return prokind == PROKIND_PROCEDURE
	}
	return true
}

// funcCandidates returns the routines of a qualified name a lookup sees:
// those in the schema the name gives, which must exist, or else those on
// the search path, where a routine hides one of the same argument types in
// a later schema. With nargs >= 0 only routines of that many input
// arguments count.
//
// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates
func (c *Catalog) funcCandidates(names *nodes.List, nargs int) ([]*BuiltinProc, error) {
	schemaName, name := qualifiedName(names)
	path := c.routineSearchPathWithCatalog()
	if schemaName != "" {
		s, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return nil, err
		}
		path = []uint32{s.OID}
	}
	var out []*BuiltinProc
	for _, ns := range path {
		for _, p := range c.procByName[name] {
			if c.procNamespace(p.OID) != ns || (nargs >= 0 && len(p.ArgTypes) != nargs) {
				continue
			}
			if slices.ContainsFunc(out, func(q *BuiltinProc) bool { return slices.Equal(q.ArgTypes, p.ArgTypes) }) {
				continue
			}
			out = append(out, p)
		}
	}
	return out, nil
}

// funcnameSignatureString writes a routine's name and argument types as a
// message names them: "fn.f(integer, text)".
//
// pg: src/backend/parser/parse_func.c — funcname_signature_string
func (c *Catalog) funcnameSignatureString(name string, argTypes []uint32) string {
	types := make([]string, len(argTypes))
	for i, t := range argTypes {
		types[i] = c.FormatType(t, -1)
	}
	return name + "(" + strings.Join(types, ", ") + ")"
}

// isThereFunctionInNamespace refuses a routine name and input types that a
// routine in schema ns already has, as a rename or a move would make.
//
// pg: src/backend/commands/functioncmds.c — IsThereFunctionInNamespace
func (c *Catalog) isThereFunctionInNamespace(name string, argTypes []uint32, ns *Schema) error {
	if c.procWithArgs(ns.OID, name, argTypes) == nil {
		return nil
	}
	return &Error{Code: CodeDuplicateFunction, Message: fmt.Sprintf("function %s already exists in schema %q",
		c.funcnameSignatureString(name, argTypes), ns.Name)}
}

// findExactProc finds a proc in a specific schema with exact arg type match.
func (c *Catalog) findExactProc(schema *Schema, name string, argOIDs []uint32) *BuiltinProc {
	for _, p := range c.procByName[name] {
		up := c.userProcs[p.OID]
		if up == nil || up.Schema.OID != schema.OID {
			continue
		}
		if int(p.NArgs) != len(argOIDs) {
			continue
		}
		match := true
		for i, a := range argOIDs {
			if p.ArgTypes[i] != a {
				match = false
				break
			}
		}
		if match {
			return p
		}
	}
	return nil
}

// findUserProcsByName finds all user procs with the given name in a schema.
func (c *Catalog) findUserProcsByName(schema *Schema, name string) []*UserProc {
	var result []*UserProc
	for _, up := range c.userProcs {
		if up.Name == name && up.Schema.OID == schema.OID {
			result = append(result, up)
		}
	}
	return result
}

// AlterFunction alters a function's attributes.
//
// pg: src/backend/commands/functioncmds.c — AlterFunction
func (c *Catalog) AlterFunction(stmt *nodes.AlterFunctionStmt) error {
	// Resolve function from ObjectWithArgs.
	if stmt.Func == nil {
		return errInvalidParameterValue("ALTER FUNCTION requires a function name")
	}

	objType := stmt.Objtype
	if objType == 0 {
		objType = nodes.OBJECT_ROUTINE
	}
	_, bp, up, err := c.resolveRoutineTarget(objType, stmt.Func)
	if err != nil {
		return err
	}
	// ALTER ROUTINE names an aggregate too, which this refuses; whether
	// an attribute fits is judged by the kind of routine found.
	// pg: src/backend/commands/functioncmds.c — AlterFunction
	if bp.Kind == PROKIND_AGGREGATE {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is an aggregate function", nameListToString(stmt.Func.Objname))}
	}
	isProcedure := bp.Kind == PROKIND_PROCEDURE

	nextVolatile := bp.Volatile
	nextStrict := bp.IsStrict
	nextSecDef := bp.SecDef
	nextParallel := bp.Parallel
	nextLeakProof := bp.LeakProof
	var nextCost, nextRows, nextSupport string
	var nextSupportOID uint32
	var nextSetConfig []string
	var hasSupport bool
	if up != nil {
		nextCost = up.Cost
		nextRows = up.Rows
		nextSetConfig = slices.Clone(up.SetConfig)
		nextSupport = up.Support
		nextSupportOID = up.SupportOID
	}

	// Validate every action before mutating bp, up, or catalog dependencies.
	var seenVolatility, seenStrict, seenSecurity, seenParallel, seenCost, seenRows, seenLeakproof, seenSupport bool
	if stmt.Actions != nil {
		for _, item := range stmt.Actions.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			// pg: src/backend/commands/functioncmds.c — compute_common_attribute (procedure_error)
			switch strings.ToLower(de.Defname) {
			case "volatility", "strict", "called_on_null_input", "leakproof", "cost", "rows", "support", "parallel":
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
			}
			switch strings.ToLower(de.Defname) {
			case "volatility":
				if seenVolatility {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenVolatility = true
				switch strings.ToLower(defElemString(de)) {
				case "immutable":
					nextVolatile = 'i'
				case "stable":
					nextVolatile = 's'
				case "volatile":
					nextVolatile = 'v'
				}
			case "strict":
				if seenStrict {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenStrict = true
				nextStrict = defElemBool(de)
			case "called_on_null_input":
				if seenStrict {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenStrict = true
				nextStrict = !defElemBool(de)
			case "security":
				if seenSecurity {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenSecurity = true
				// pg: SECURITY DEFINER → Boolean(true), SECURITY INVOKER → Boolean(false)
				if s, ok := de.Arg.(*nodes.String); ok {
					nextSecDef = strings.ToLower(s.Str) == "definer"
				} else {
					nextSecDef = defElemBool(de)
				}
			case "parallel":
				if seenParallel {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenParallel = true
				switch strings.ToLower(defElemString(de)) {
				case "safe":
					nextParallel = 's'
				case "restricted":
					nextParallel = 'r'
				case "unsafe":
					nextParallel = 'u'
				default:
					return &Error{Code: CodeSyntaxError, Message: `parameter "parallel" must be SAFE, RESTRICTED, or UNSAFE`}
				}
			case "cost":
				if seenCost {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenCost = true
				// pg: src/backend/commands/functioncmds.c — AlterFunction
				raw, val, ok := defElemNumeric(de)
				if ok && val <= 0 {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "COST must be positive"}
				}
				if ok {
					nextCost = raw
				}
			case "rows":
				if seenRows {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenRows = true
				// pg: src/backend/commands/functioncmds.c — AlterFunction (line 1429-1439)
				raw, val, ok := defElemNumeric(de)
				if ok && val <= 0 {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "ROWS must be positive"}
				}
				if !bp.RetSet && !c.isSignatureStandIn(bp.OID) {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "ROWS is not applicable when function does not return a set"}
				}
				if ok {
					nextRows = raw
				}
			case "leakproof":
				if seenLeakproof {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenLeakproof = true
				// pg: src/backend/commands/functioncmds.c — AlterFunction (line 1413-1420)
				nextLeakProof = defElemBool(de)
			case "set":
				if vs, ok := de.Arg.(*nodes.VariableSetStmt); ok {
					nextSet, err := c.applyFuncSetConfig(nextSetConfig, vs)
					if err != nil {
						return err
					}
					nextSetConfig = nextSet
				}
			case "support":
				if seenSupport {
					return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
				}
				seenSupport = true
				sup, supOID, err := c.resolveRoutineRef(de, []uint32{INTERNALOID}, INTERNALOID, "internal")
				if err != nil {
					return err
				}
				nextSupport = sup
				nextSupportOID = supOID
				hasSupport = true
			}
		}
	}

	if up == nil {
		// A built-in routine is shared by every catalog; what changes on
		// one is not kept.
		return nil
	}
	bp.Volatile = nextVolatile
	bp.IsStrict = nextStrict
	bp.SecDef = nextSecDef
	bp.Parallel = nextParallel
	bp.LeakProof = nextLeakProof
	up.Volatile = nextVolatile
	up.IsStrict = nextStrict
	up.alteredVolatility = up.alteredVolatility || seenVolatility
	up.alteredStrictness = up.alteredStrictness || seenStrict
	up.SecDef = nextSecDef
	up.Parallel = nextParallel
	up.LeakProof = nextLeakProof
	up.Cost = nextCost
	up.Rows = nextRows
	up.SetConfig = nextSetConfig
	if hasSupport {
		oldSupportOID := up.SupportOID
		up.Support = nextSupport
		up.SupportOID = nextSupportOID
		c.updateSupportDep(up.OID, oldSupportOID, nextSupportOID)
	}
	return nil
}

func (c *Catalog) updateSupportDep(procOID, oldSupportOID, newSupportOID uint32) {
	if procOID == 0 || oldSupportOID == newSupportOID {
		return
	}
	if oldSupportOID >= FirstNormalObjectId {
		for i, d := range c.deps {
			if d.ObjType == 'f' && d.ObjOID == procOID && d.RefType == 'f' && d.RefOID == oldSupportOID && d.DepType == DepNormal {
				c.deps = append(c.deps[:i], c.deps[i+1:]...)
				break
			}
		}
	}
	if newSupportOID >= FirstNormalObjectId {
		c.recordDependency('f', procOID, 0, 'f', newSupportOID, 0, DepNormal)
	}
}

func defElemNumeric(d *nodes.DefElem) (string, float64, bool) {
	if d == nil || d.Arg == nil {
		return "", 0, false
	}
	extract := func(n nodes.Node) (string, float64, bool) {
		switch v := n.(type) {
		case *nodes.Integer:
			return strconv.FormatInt(v.Ival, 10), float64(v.Ival), true
		case *nodes.Float:
			f, err := strconv.ParseFloat(v.Fval, 64)
			if err != nil {
				return "", 0, false
			}
			return v.Fval, f, true
		}
		return "", 0, false
	}
	if ac, ok := d.Arg.(*nodes.A_Const); ok {
		return extract(ac.Val)
	}
	return extract(d.Arg)
}

func (c *Catalog) applyFuncSetConfig(existing []string, vs *nodes.VariableSetStmt) ([]string, error) {
	if vs == nil {
		return existing, nil
	}
	if vs.Kind == nodes.VAR_RESET_ALL {
		return nil, nil
	}
	key := strings.ToLower(vs.Name)
	if key == "" {
		return existing, nil
	}
	removeVar := func(items []string) []string {
		out := make([]string, 0, len(items))
		for _, item := range items {
			if name, ok := funcSetConfigVarName(item); ok && name == key {
				continue
			}
			out = append(out, item)
		}
		return out
	}
	out := removeVar(existing)
	switch vs.Kind {
	case nodes.VAR_SET_DEFAULT:
		return out, nil
	case nodes.VAR_RESET:
		if len(out) == len(existing) && !strings.Contains(key, ".") && c.release.gucSettings().lookup(key) == nil {
			return nil, &Error{
				Code:    CodeUndefinedObject,
				Message: fmt.Sprintf("unrecognized configuration parameter %q", vs.Name),
			}
		}
		return out, nil
	case nodes.VAR_SET_CURRENT:
		resolved, err := c.currentSettingSQL(vs.Name)
		if err != nil {
			return nil, err
		}
		return append(out, fmt.Sprintf("SET %s = %s", quoteIdentAlways(vs.Name), resolved)), nil
	case nodes.VAR_SET_VALUE:
		if !c.snapshot {
			if err := c.checkRoutineSetting(vs); err != nil {
				return nil, err
			}
		}
		val := formatFuncSetArgs(vs.Args)
		if val == "" {
			return out, nil
		}
		return append(out, fmt.Sprintf("SET %s = %s", quoteIdentAlways(vs.Name), val)), nil
	default:
		return out, nil
	}
}

// checkRoutineSetting checks a routine's SET clause as GUCArrayAdd does
// before it stores the value as written: the release has the parameter, or
// its name has a dot; a superuser may set it in a session; and it takes the
// value.
//
// pg: src/backend/utils/misc/guc.c — validate_option_array_item
func (c *Catalog) checkRoutineSetting(vs *nodes.VariableSetStmt) error {
	g := c.release.gucSettings().lookup(vs.Name)
	value, ok, err := flattenGUCArgs(vs.Name, g, vs.Args)
	if err != nil {
		return err
	}
	if g == nil {
		if strings.Contains(vs.Name, ".") {
			return nil
		}
		return errUnrecognizedSetting(vs.Name)
	}
	if err := g.checkContext(); err != nil {
		return err
	}
	if !ok {
		return nil
	}
	_, err = g.parse(value)
	return err
}

// currentSettingSQL returns the value SET name FROM CURRENT freezes on a
// routine, written for the routine's SET clause: the session's, or else, on
// a catalog that is not a snapshot, the release's stock server's. A value
// the catalog does not know is refused as untracked: one a snapshot's
// server holds, a placeholder's the session did not set, or one that
// depends on the connection (gucConnectionSettings). Otherwise the clause is
// checked as GUCArrayAdd checks a value.
//
// pg: src/backend/utils/misc/guc_funcs.c — ExtractSetVariableArgs
func (c *Catalog) currentSettingSQL(name string) (string, error) {
	if resolved, ok := c.resolveCurrentSettingValue(gucKey(name)); ok {
		return resolved, nil
	}
	untracked := &Error{
		Code:    CodeFeatureNotSupported,
		Message: fmt.Sprintf("untracked configuration parameter %q in SET ... FROM CURRENT", name),
	}
	g := c.release.gucSettings().lookup(name)
	if g == nil {
		if v, ok := c.sessionSettings[gucKey(name)]; ok && v != untrackedSetting {
			return quoteLiteral(v), nil
		}
		if c.snapshot || strings.Contains(name, ".") {
			return "", untracked
		}
		return "", errUnrecognizedSetting(name)
	}
	value, ok := c.settingValue(g)
	if !c.snapshot {
		if err := g.checkContext(); err != nil {
			return "", err
		}
	}
	if !ok || value == untrackedSetting {
		return "", untracked
	}
	if !c.snapshot {
		if _, err := g.parse(value); err != nil {
			return "", err
		}
	}
	return gucValueSQL(g, value), nil
}

// settingValue returns a parameter's value in the session as SHOW writes
// it, and whether the catalog knows it: the value the session set, or else,
// on a catalog that is not a snapshot, the stock server's, unless the value
// depends on the connection, on a default the session set for its
// transaction, or on a statement the catalog does not run.
func (c *Catalog) settingValue(g *gucSetting) (string, bool) {
	key := gucKey(g.name)
	if v, ok := c.sessionSettings[key]; ok {
		return v, v != untrackedSetting
	}
	if def := gucTransactionDefaults[key]; def != "" {
		if _, ok := c.sessionSettings[def]; ok {
			return "", false
		}
	}
	if c.snapshot || c.settingsUnfollowed || gucConnectionSettings[key] {
		return "", false
	}
	return g.stock, true
}

// settingStatement matches what in a SQL or PL/pgSQL body may set a
// parameter: SET or RESET (so UPDATE ... SET too), set_config, and EXECUTE,
// which runs a statement the body builds.
var settingStatement = regexp.MustCompile(`(?i)\b(re)?set\b|set_config|\bexecute\b`)

// mayChangeSettings reports whether running the routine may set a session's
// parameters, as read from its definition: a SQL or PL/pgSQL body that may
// (settingStatement), an internal function that is set_config's, a C
// function in a library outside $libdir, and any function in another
// language, whose code the catalog does not read. A library in $libdir, or
// named without a directory, which the stock dynamic_library_path finds
// there, is a module the server ships, and none of those sets a parameter
// but a dotted one of its own.
func (c *Catalog) mayChangeSettings(up *UserProc) bool {
	switch {
	case c.writtenInSQL(up), c.runsPLpgSQL(up):
		return settingStatement.MatchString(up.Body)
	case c.routineLanguageIs(up, internalLanguageOID, "internal"):
		return strings.Contains(strings.ToLower(up.Body), "set_config")
	case c.routineLanguageIs(up, cLanguageOID, "c"):
		return strings.Contains(up.Body, "/") && !strings.HasPrefix(up.Body, "$libdir/")
	}
	return true
}

// resolveCurrentSettingValue returns, written for a SET clause, the value of
// a parameter the catalog models outside sessionSettings.
func (c *Catalog) resolveCurrentSettingValue(key string) (string, bool) {
	if c == nil {
		return "", false
	}
	switch key {
	case "search_path":
		if len(c.searchPath) == 0 {
			return "'$user', 'public'", true
		}
		parts := make([]string, 0, len(c.searchPath))
		for _, s := range c.searchPath {
			parts = append(parts, quoteLiteral(s))
		}
		return strings.Join(parts, ", "), true
	case "default_tablespace":
		return quoteLiteral(c.defaultTablespace), true
	case "default_table_access_method":
		if c.defaultTableAccessMethod == "" {
			return "'heap'", true
		}
		return quoteLiteral(c.defaultTableAccessMethod), true
	case "role":
		if c.currentUser == "" {
			return "'none'", true
		}
		return quoteLiteral(c.currentUser), true
	}
	return "", false
}

func funcSetConfigVarName(clause string) (string, bool) {
	rest, ok := strings.CutPrefix(clause, "SET ")
	if !ok {
		return "", false
	}
	var raw string
	if strings.HasPrefix(rest, `"`) {
		var b strings.Builder
		for i := 1; i < len(rest); i++ {
			if rest[i] == '"' {
				if i+1 < len(rest) && rest[i+1] == '"' {
					b.WriteByte('"')
					i++
					continue
				}
				return strings.ToLower(b.String()), true
			}
			b.WriteByte(rest[i])
		}
		return "", false
	}
	if idx := strings.IndexAny(rest, " ="); idx >= 0 {
		raw = rest[:idx]
	} else {
		raw = rest
	}
	return strings.ToLower(raw), raw != ""
}

func formatFuncSetArgs(args *nodes.List) string {
	if args == nil || len(args.Items) == 0 {
		return ""
	}
	parts := make([]string, 0, len(args.Items))
	for _, item := range args.Items {
		switch v := item.(type) {
		case *nodes.A_Const:
			switch val := v.Val.(type) {
			case *nodes.String:
				parts = append(parts, quoteLiteral(val.Str))
			case *nodes.Integer:
				parts = append(parts, strconv.FormatInt(val.Ival, 10))
			case *nodes.Float:
				parts = append(parts, val.Fval)
			case *nodes.Boolean:
				if val.Boolval {
					parts = append(parts, "true")
				} else {
					parts = append(parts, "false")
				}
			}
		case *nodes.String:
			parts = append(parts, quoteLiteral(v.Str))
		case *nodes.Integer:
			parts = append(parts, strconv.FormatInt(v.Ival, 10))
		case *nodes.Float:
			parts = append(parts, v.Fval)
		}
	}
	return strings.Join(parts, ", ")
}
