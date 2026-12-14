package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// userProc is what the catalog records of a function a script created, beside
// its BuiltinProc.
type userProc struct {
	schema *Schema
	// argDefaultTypes is the type of each parameter default, for the last
	// NArgDefaults input parameters; nil when one could not be analyzed.
	argDefaultTypes []uint32
}

// CreateFunctionStmt creates a user-defined function or procedure from a pgparser AST.
//
// pg: src/backend/commands/functioncmds.c — CreateFunction
func (c *Catalog) CreateFunctionStmt(stmt *nodes.CreateFunctionStmt) error {
	schemaName, name := qualifiedName(stmt.Funcname)
	orReplace := stmt.IsOrReplace

	// Resolve schema.
	schema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		return err
	}

	isProcedure := createFunctionStmtIsProcedure(stmt)

	// ---------------------------------------------------------------
	// Process options.
	// pg: src/backend/commands/functioncmds.c — compute_function_attributes
	// ---------------------------------------------------------------
	var language string
	hasAsClause := false
	rowsSet := false

	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			switch strings.ToLower(de.Defname) {
			case "language":
				language = defElemString(de)
			case "as":
				hasAsClause = true
			case "volatility", "parallel", "strict", "called_on_null_input", "window":
				// pg: compute_common_attribute, compute_function_attributes
				if isProcedure {
					return errInvalidFunctionDefinition("invalid attribute in procedure definition")
				}
			case "cost":
				// pg: src/backend/commands/functioncmds.c — compute_function_attributes
				if v, ok := defElemInt(de); ok && v <= 0 {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "COST must be positive"}
				}
			case "rows":
				// pg: src/backend/commands/functioncmds.c — compute_function_attributes
				if v, ok := defElemInt(de); ok && v <= 0 {
					return &Error{Code: CodeInvalidParameterValue,
						Message: "ROWS must be positive"}
				}
				rowsSet = true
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

	// Validate language name.
	// pg: src/backend/commands/functioncmds.c — CreateFunction (line 1095-1101)
	validLanguages := map[string]bool{
		"sql": true, "plpgsql": true, "c": true, "internal": true,
		"plperl": true, "plperlu": true, "pltcl": true, "pltclu": true,
		"plpythonu": true, "plpython2u": true, "plpython3u": true,
	}
	if language != "" && !validLanguages[strings.ToLower(language)] {
		return &Error{Code: CodeUndefinedObject,
			Message: fmt.Sprintf("language \"%s\" does not exist", language)}
	}

	// ---------------------------------------------------------------
	// Function body requirement.
	// pg: src/backend/commands/functioncmds.c — interpret_AS_clause
	// Either "as" or sql_body must be present.
	// ---------------------------------------------------------------
	if !hasAsClause && !hasSqlBody {
		return errInvalidFunctionDefinition("no function body specified")
	}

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
	langIsSQL := strings.ToLower(language) == "sql"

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
			if bt := c.typeByOID[toid]; bt != nil && !bt.IsDefined {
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
				switch toid {
				case ANYARRAYOID, ANYCOMPATIBLEARRAYOID, ANYOID:
					// These pseudo-types are okay for VARIADIC.
					variadicOID = ANYOID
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
			// Only C and internal language functions can auto-create shell types.
			langLower := strings.ToLower(language)
			if langLower != "c" && langLower != "internal" {
				return err // preserve original "type does not exist" error
			}
			// Auto-create shell type.
			// pg: compute_return_type — TypeShellMake
			retOID = c.typeShellMake(retType.Name, schema.OID)
		}

		// ---------------------------------------------------------------
		// Shell type detection for return type.
		// pg: compute_return_type (line 88-164)
		// SQL functions cannot return shell types.
		// ---------------------------------------------------------------
		if bt := c.typeByOID[retOID]; bt != nil && !bt.IsDefined {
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

	if retOID == EVENTTRIGGEROID {
		if strings.EqualFold(language, "sql") {
			return errInvalidFunctionDefinition("SQL functions cannot return type event_trigger")
		}
		if len(allArgTypes) > 0 {
			return errInvalidFunctionDefinition("event trigger functions cannot have declared arguments")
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

	kind := byte('f')
	if isProcedure {
		kind = 'p'
	}

	defaultTypes := c.paramDefaultTypes(stmt.Parameters, argOIDs, int(nArgDefaults))

	// Check for existing function with same signature.
	existing := c.findExactProc(schema, name, argOIDs)
	if existing != nil {
		if !orReplace {
			return errDuplicateFunction(name)
		}
		// OrReplace: verify return type and setof flag match.
		if existing.RetType != retOID || existing.RetSet != returnSet {
			return errInvalidObjectDefinition(fmt.Sprintf(
				"cannot change return type of existing function %q", name))
		}
		// A replacement may add parameter defaults, but not remove one or
		// change one's type.
		// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (pronargdefaults)
		up := c.userProcs[existing.OID]
		if old := int(existing.NArgDefaults); old > 0 {
			if int(nArgDefaults) < old {
				return errInvalidFunctionDefinition("cannot remove parameter defaults from existing function")
			}
			if up.argDefaultTypes != nil && defaultTypes != nil {
				added := len(defaultTypes) - old
				for i, typ := range up.argDefaultTypes {
					if defaultTypes[added+i] != typ {
						return errInvalidFunctionDefinition("cannot change data type of existing parameter default value")
					}
				}
			}
		}
		up.argDefaultTypes = defaultTypes
		existing.NArgDefaults = nArgDefaults
		return nil
	}

	// Allocate OID.
	procOID := c.oidGen.Next()

	// Register as BuiltinProc so resolveFunc works.
	bp := &BuiltinProc{
		OID:          procOID,
		Name:         name,
		Kind:         kind,
		RetSet:       returnSet,
		Variadic:     variadicOID,
		NArgs:        int16(len(argOIDs)),
		NArgDefaults: nArgDefaults,
		RetType:      retOID,
		ArgTypes:     argOIDs,
	}
	c.procByOID[procOID] = bp
	c.procByName[name] = append(c.procByName[name], bp)

	// PG convention: proargnames is NULL when no parameter has a name.
	// pg: interpret_function_parameter_list — if (!have_names) *parameterNames = NIL
	hasNames := false
	for _, n := range allArgNames {
		if n != "" {
			hasNames = true
			break
		}
	}
	if !hasNames {
		allArgNames = nil
	}

	// PG convention: proargmodes and proallargtypes are NULL when all params are IN.
	// pg: interpret_function_parameter_list (line 467)
	hasNonInParam := outCount > 0 || varCount > 0 || hasTableParams
	var storedArgModes []byte
	var storedAllArgTypes []uint32
	if hasNonInParam {
		storedArgModes = allArgModes
		storedAllArgTypes = allArgTypes
	}
	bp.ArgNames = allArgNames
	bp.ArgModes = storedArgModes
	bp.AllArgTypes = storedAllArgTypes

	c.userProcs[procOID] = &userProc{schema: schema, argDefaultTypes: defaultTypes}
	return nil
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
		Category:  'U', // user-defined
		Delim:     ',',
		Align:     'i',
		Storage:   'p',
		TypeMod:   -1,
	}
	c.typeByOID[oid] = bt
	c.typeByName[typeKey{ns: namespace, name: name}] = bt
	return oid
}

// findExactProc finds a proc in a specific schema with exact arg type match.
func (c *Catalog) findExactProc(schema *Schema, name string, argOIDs []uint32) *BuiltinProc {
	for _, p := range c.procByName[name] {
		up := c.userProcs[p.OID]
		if up == nil || up.schema.OID != schema.OID {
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
