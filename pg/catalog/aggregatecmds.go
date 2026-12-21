package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// funcMaxArgs is FUNC_MAX_ARGS, the most arguments a routine takes. An
// aggregate takes one fewer, so its transition function can take the state
// besides them.
//
// pg: src/include/pg_config_manual.h — FUNC_MAX_ARGS
const funcMaxArgs = 100

// aggregateDefinition is what CREATE AGGREGATE's definition list says.
type aggregateDefinition struct {
	transfn, finalfn, combinefn, serialfn, deserialfn *nodes.List
	mtransfn, minvtransfn, mfinalfn, sortop           *nodes.List
	finalExtra, mfinalExtra                           bool
	finalModify, mfinalModify                         byte
	baseType, transType, mtransType                   *nodes.TypeName
	transSpace, mtransSpace                           int
	initval, minitval, parallel                       *string
}

// aggregateArgs are an aggregate's input arguments as ProcedureCreate takes
// them.
type aggregateArgs struct {
	types []uint32
	// names and modes are proargnames and proargmodes: nil when no argument
	// has a name, and when every argument is a plain input.
	names []string
	modes []byte
	// variadic is the type of the VARIADIC argument, an array type or
	// "any", or 0.
	variadic uint32
}

// DefineAggregate creates a user-defined aggregate function.
//
// pg: src/backend/commands/aggregatecmds.c — DefineAggregate
func (c *Catalog) DefineAggregate(stmt *nodes.DefineStmt) error {
	schemaName, aggName := qualifiedName(stmt.Defnames)
	if aggName == "" {
		return errInvalidParameterValue("no aggregate name specified")
	}

	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	// aggr_args gives the arguments and the number of direct ones, which is
	// -1 for an aggregate that is not ordered-set.
	aggKind := byte('n')
	numDirectArgs := 0
	oldstyle := stmt.Oldstyle || stmt.Args == nil
	var params []nodes.Node
	if !oldstyle && len(stmt.Args.Items) == 2 {
		if l, ok := stmt.Args.Items[0].(*nodes.List); ok && l != nil {
			params = l.Items
		}
		if n, ok := stmt.Args.Items[1].(*nodes.Integer); ok && n.Ival >= 0 {
			aggKind = 'o'
			numDirectArgs = int(n.Ival)
		}
	}

	// The definition's options, by their exact names: the grammar folds an
	// unquoted one to lower case, and a quoted one in another case names
	// none.
	var def aggregateDefinition
	if stmt.Definition != nil {
		for _, item := range stmt.Definition.Items {
			d, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			var err error
			switch d.Defname {
			case "sfunc", "sfunc1":
				def.transfn, err = defGetQualifiedName(d)
			case "finalfunc":
				def.finalfn, err = defGetQualifiedName(d)
			case "combinefunc":
				def.combinefn, err = defGetQualifiedName(d)
			case "serialfunc":
				def.serialfn, err = defGetQualifiedName(d)
			case "deserialfunc":
				def.deserialfn, err = defGetQualifiedName(d)
			case "msfunc":
				def.mtransfn, err = defGetQualifiedName(d)
			case "minvfunc":
				def.minvtransfn, err = defGetQualifiedName(d)
			case "mfinalfunc":
				def.mfinalfn, err = defGetQualifiedName(d)
			case "finalfunc_extra":
				def.finalExtra, err = defGetBoolean(d)
			case "mfinalfunc_extra":
				def.mfinalExtra, err = defGetBoolean(d)
			case "finalfunc_modify":
				def.finalModify, err = extractModify(d)
			case "mfinalfunc_modify":
				def.mfinalModify, err = extractModify(d)
			case "sortop":
				def.sortop, err = defGetQualifiedName(d)
			case "basetype":
				def.baseType, err = defGetTypeName(d)
			case "hypothetical":
				var hypothetical bool
				if hypothetical, err = defGetBoolean(d); err == nil && hypothetical {
					if aggKind == 'n' {
						return errInvalidFunctionDefinition("only ordered-set aggregates can be hypothetical")
					}
					aggKind = 'h'
				}
			case "stype", "stype1":
				def.transType, err = defGetTypeName(d)
			case "sspace":
				def.transSpace, err = defGetInt32(d)
			case "mstype":
				def.mtransType, err = defGetTypeName(d)
			case "msspace":
				def.mtransSpace, err = defGetInt32(d)
			case "initcond", "initcond1":
				def.initval, err = defGetStringValue(d)
			case "minitcond":
				def.minitval, err = defGetStringValue(d)
			case "parallel":
				def.parallel, err = defGetStringValue(d)
			default:
				c.addWarning(CodeSyntaxError,
					fmt.Sprintf("aggregate attribute \"%s\" not recognized", d.Defname))
			}
			if err != nil {
				return err
			}
		}
	}

	if def.transType == nil {
		return errInvalidFunctionDefinition("aggregate stype must be specified")
	}
	if def.transfn == nil {
		return errInvalidFunctionDefinition("aggregate sfunc must be specified")
	}

	// A moving-aggregate implementation needs its state type and both its
	// transition functions, and its options need the state type.
	if def.mtransType != nil {
		if def.mtransfn == nil {
			return errInvalidFunctionDefinition("aggregate msfunc must be specified when mstype is specified")
		}
		if def.minvtransfn == nil {
			return errInvalidFunctionDefinition("aggregate minvfunc must be specified when mstype is specified")
		}
	} else {
		switch {
		case def.mtransfn != nil:
			return errInvalidFunctionDefinition("aggregate msfunc must not be specified without mstype")
		case def.minvtransfn != nil:
			return errInvalidFunctionDefinition("aggregate minvfunc must not be specified without mstype")
		case def.mfinalfn != nil:
			return errInvalidFunctionDefinition("aggregate mfinalfunc must not be specified without mstype")
		case def.mtransSpace != 0:
			return errInvalidFunctionDefinition("aggregate msspace must not be specified without mstype")
		case def.minitval != nil:
			return errInvalidFunctionDefinition("aggregate minitcond must not be specified without mstype")
		}
	}

	// The input types: an old-style aggregate's BASETYPE, "ANY" in any case
	// for none, or the argument list.
	var args aggregateArgs
	if oldstyle {
		if def.baseType == nil {
			return errInvalidFunctionDefinition("aggregate input type must be specified")
		}
		if !strings.EqualFold(typeNameAsWritten(def.baseType), "ANY") {
			t, err := c.typenameTypeID(def.baseType)
			if err != nil {
				return err
			}
			args.types = []uint32{t}
		}
	} else {
		if def.baseType != nil {
			return errInvalidFunctionDefinition("basetype is redundant with aggregate input type specification")
		}
		if args, err = c.aggregateParameters(params); err != nil {
			return err
		}
	}

	// The state type cannot be a pseudo-type, but for a polymorphic one,
	// which AggregateCreate checks, and internal.
	transType, err := c.aggregateStateType(def.transType)
	if err != nil {
		return err
	}
	if def.serialfn != nil && def.deserialfn != nil {
		if transType != INTERNALOID {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"serialization functions may be specified only when the aggregate transition data type is %s", c.formatType(INTERNALOID, -1)))
		}
	} else if def.serialfn != nil || def.deserialfn != nil {
		return errInvalidFunctionDefinition("must specify both or neither of serialization and deserialization functions")
	}
	var mtransType uint32
	if def.mtransType != nil {
		if mtransType, err = c.aggregateStateType(def.mtransType); err != nil {
			return err
		}
	}

	// PostgreSQL then reads INITCOND and MINITCOND with the state types'
	// input functions; the catalog does not run those.

	parallel := byte('u')
	if def.parallel != nil {
		switch *def.parallel {
		case "safe":
			parallel = 's'
		case "restricted":
			parallel = 'r'
		case "unsafe":
			parallel = 'u'
		default:
			return &Error{Code: CodeSyntaxError, Message: `parameter "parallel" must be SAFE, RESTRICTED, or UNSAFE`}
		}
	}

	return c.aggregateCreate(schema, aggName, stmt.Replace, aggKind, numDirectArgs, args, &def, transType, mtransType, parallel)
}

// aggregateCreate checks an aggregate's support functions against its
// argument and state types and creates it, or replaces the one of its
// argument types.
//
// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate
func (c *Catalog) aggregateCreate(schema *Schema, aggName string, replace bool, aggKind byte, numDirectArgs int, args aggregateArgs,
	def *aggregateDefinition, transType, mtransType uint32, parallel byte) error {
	argTypes := args.types
	numArgs := len(argTypes)
	if numDirectArgs > numArgs {
		return &Error{Code: CodeInternalError, Message: "incorrect number of direct arguments for aggregate"}
	}
	if numArgs > funcMaxArgs-1 {
		return &Error{Code: CodeTooManyArguments, Message: fmt.Sprintf("aggregates cannot have more than %d arguments", funcMaxArgs-1)}
	}

	// A polymorphic state type must be settled by the arguments.
	if !c.polymorphicResultSettles(transType, argTypes) {
		return errInvalidFunctionDefinition("cannot determine transition data type")
	}
	if mtransType != 0 && !c.polymorphicResultSettles(mtransType, argTypes) {
		return errInvalidFunctionDefinition("cannot determine transition data type")
	}

	if aggKind != 'n' && args.variadic != 0 && args.variadic != ANYOID {
		return &Error{Code: CodeFeatureNotSupported, Message: "a variadic ordered-set aggregate must use VARIADIC type ANY"}
	}

	// A hypothetical-set aggregate's last direct arguments are of its
	// aggregated arguments' types, unless one VARIADIC argument stands for
	// both lists.
	if aggKind == 'h' && numDirectArgs < numArgs {
		numAggregated := numArgs - numDirectArgs
		if args.variadic != 0 || numDirectArgs < numAggregated ||
			!slices.Equal(argTypes[numDirectArgs-numAggregated:numDirectArgs], argTypes[numDirectArgs:]) {
			return errInvalidFunctionDefinition("a hypothetical-set aggregate must have direct arguments matching its aggregated arguments")
		}
	}

	// The transition function takes the state and the arguments, or of an
	// ordered-set aggregate the aggregated arguments, which a trailing
	// VARIADIC argument may stand for alone.
	var transArgs []uint32
	if aggKind != 'n' {
		n := numArgs - numDirectArgs
		if n == 0 {
			n = min(numArgs, 1)
		}
		transArgs = append([]uint32{transType}, argTypes[numArgs-n:]...)
	} else {
		transArgs = append([]uint32{transType}, argTypes...)
	}
	transfn, rettype, err := c.lookupAggFunction(def.transfn.Items, transArgs, args.variadic)
	if err != nil {
		return err
	}
	if rettype != transType {
		return errDatatypeMismatch(fmt.Sprintf("return type of transition function %s is not %s",
			nameItemsString(def.transfn.Items), c.formatType(transType, -1)))
	}
	if transfn.IsStrict && def.initval == nil && (numArgs < 1 || !c.IsBinaryCoercible(argTypes[0], transType)) {
		return errInvalidFunctionDefinition("must not omit initial value when transition function is strict and transition type is not compatible with input type")
	}

	var mtransfn, minvtransfn *BuiltinProc
	if def.mtransfn != nil {
		mtransArgs := append([]uint32{mtransType}, transArgs[1:]...)
		if mtransfn, rettype, err = c.lookupAggFunction(def.mtransfn.Items, mtransArgs, args.variadic); err != nil {
			return err
		}
		if rettype != mtransType {
			return errDatatypeMismatch(fmt.Sprintf("return type of transition function %s is not %s",
				nameItemsString(def.mtransfn.Items), c.formatType(mtransType, -1)))
		}
		if mtransfn.IsStrict && def.minitval == nil && (numArgs < 1 || !c.IsBinaryCoercible(argTypes[0], mtransType)) {
			return errInvalidFunctionDefinition("must not omit initial value when transition function is strict and transition type is not compatible with input type")
		}
		if def.minvtransfn != nil {
			if minvtransfn, rettype, err = c.lookupAggFunction(def.minvtransfn.Items, mtransArgs, args.variadic); err != nil {
				return err
			}
			if rettype != mtransType {
				return errDatatypeMismatch(fmt.Sprintf("return type of inverse transition function %s is not %s",
					nameItemsString(def.minvtransfn.Items), c.formatType(mtransType, -1)))
			}
			if minvtransfn.IsStrict != mtransfn.IsStrict {
				return errInvalidFunctionDefinition("strictness of aggregate's forward and inverse transition functions must match")
			}
		}
	}

	// The final function decides the result type.
	finalType := transType
	var finalfn *BuiltinProc
	if def.finalfn != nil {
		if finalfn, finalType, err = c.lookupFinalFunction(def.finalfn.Items, transType, args, numDirectArgs, def.finalExtra); err != nil {
			return err
		}
	}

	var combinefn, serialfn, deserialfn *BuiltinProc
	if def.combinefn != nil {
		var combineType uint32
		if combinefn, combineType, err = c.lookupAggFunction(def.combinefn.Items, []uint32{transType, transType}, 0); err != nil {
			return err
		}
		if combineType != transType {
			return errDatatypeMismatch(fmt.Sprintf("return type of combine function %s is not %s",
				nameItemsString(def.combinefn.Items), c.formatType(transType, -1)))
		}
		if transType == INTERNALOID && combinefn.IsStrict {
			return errInvalidFunctionDefinition(fmt.Sprintf("combine function with transition type %s must not be declared STRICT", c.formatType(transType, -1)))
		}
	}
	if def.serialfn != nil {
		if serialfn, rettype, err = c.lookupAggFunction(def.serialfn.Items, []uint32{INTERNALOID}, 0); err != nil {
			return err
		}
		if rettype != BYTEAOID {
			return errDatatypeMismatch(fmt.Sprintf("return type of serialization function %s is not %s",
				nameItemsString(def.serialfn.Items), c.formatType(BYTEAOID, -1)))
		}
	}
	if def.deserialfn != nil {
		if deserialfn, rettype, err = c.lookupAggFunction(def.deserialfn.Items, []uint32{BYTEAOID, INTERNALOID}, 0); err != nil {
			return err
		}
		if rettype != INTERNALOID {
			return errDatatypeMismatch(fmt.Sprintf("return type of deserialization function %s is not %s",
				nameItemsString(def.deserialfn.Items), c.formatType(INTERNALOID, -1)))
		}
	}

	if !c.polymorphicResultSettles(finalType, argTypes) {
		return errDatatypeMismatch("cannot determine result data type")
	}
	if finalType == INTERNALOID && !slices.Contains(argTypes, INTERNALOID) {
		return errInvalidFunctionDefinition(`unsafe use of pseudo-type "internal"`)
	}

	// A moving-aggregate implementation returns what the plain one does.
	var mfinalfn *BuiltinProc
	if mtransType != 0 {
		mfinalType := mtransType
		if def.mfinalfn != nil {
			if mfinalfn, mfinalType, err = c.lookupFinalFunction(def.mfinalfn.Items, mtransType, args, numDirectArgs, def.mfinalExtra); err != nil {
				return err
			}
		}
		if mfinalType != finalType {
			return errInvalidFunctionDefinition(fmt.Sprintf("moving-aggregate implementation returns type %s, but plain implementation returns type %s",
				c.formatType(mfinalType, -1), c.formatType(finalType, -1)))
		}
	}

	var sortop uint32
	if def.sortop != nil {
		if numArgs != 1 {
			return errInvalidFunctionDefinition("sort operator can only be specified for single-argument aggregates")
		}
		if sortop, err = c.lookupOperName(def.sortop.Items, argTypes[0], argTypes[0]); err != nil {
			return err
		}
	}

	// ProcedureCreate refuses an anyrange result with no anyrange argument
	// where no family rule does.
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (12: anyrangeInParam)
	if !c.release.polymorphicFamilies && finalType == ANYRANGEOID && !slices.Contains(argTypes, ANYRANGEOID) {
		return errInvalidFunctionDefinition("cannot determine result data type")
	}

	support := []*BuiltinProc{transfn, finalfn, combinefn, serialfn, deserialfn, mtransfn, minvtransfn, mfinalfn}
	variadic := provariadic(args.variadic, c.typeByOID[args.variadic])

	// A routine of these argument types in the schema is refused, or
	// replaced by OR REPLACE when it is an aggregate of the same return type
	// and argument names, kind and number of direct arguments.
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
	if existing := c.procWithArgs(schema.OID, aggName, argTypes); existing != nil {
		if !replace {
			return &Error{Code: CodeDuplicateFunction, Message: fmt.Sprintf("function \"%s\" already exists with same argument types", aggName)}
		}
		if existing.Kind != PROKIND_AGGREGATE {
			return &Error{Code: CodeWrongObjectType, Message: "cannot change routine kind"}
		}
		if existing.RetType != finalType || existing.RetSet {
			return errInvalidFunctionDefinition("cannot change return type of existing function")
		}
		oldNames := inputArgNames(existing.ArgNames, existing.ArgModes)
		newNames := inputArgNames(args.names, args.modes)
		for i, name := range oldNames {
			if name != "" && (i >= len(newNames) || newNames[i] != name) {
				return errInvalidFunctionDefinition(fmt.Sprintf("cannot change name of input parameter \"%s\"", name))
			}
		}
		// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate (replace)
		if c.aggKind(existing) != aggKind {
			return &Error{Code: CodeWrongObjectType, Message: "cannot change routine kind"}
		}
		if max(c.aggNumDirectArgs(existing), 0) != numDirectArgs {
			return errInvalidFunctionDefinition("cannot change number of direct arguments of an aggregate function")
		}
		up := c.userProcs[existing.OID]
		if up == nil {
			// A built-in aggregate is not the catalog's to rewrite.
			return nil
		}
		existing.Parallel = parallel
		existing.Variadic = variadic
		existing.ArgNames, existing.ArgModes, existing.AllArgTypes = args.names, args.modes, args.allTypes()
		up.Parallel = parallel
		up.ArgNames, up.ArgModes, up.AllArgTypes = args.names, args.modes, args.allTypes()
		c.removeDepsOf('f', existing.OID)
		c.recordAggregateDependencies(existing.OID, argTypes, finalType, support, sortop)
		return nil
	}

	procOID := c.oidGen.Next()
	bp := &BuiltinProc{
		OID:         procOID,
		Name:        aggName,
		Kind:        PROKIND_AGGREGATE,
		NArgs:       int16(numArgs),
		RetType:     finalType,
		ArgTypes:    argTypes,
		AllArgTypes: args.allTypes(),
		ArgModes:    args.modes,
		ArgNames:    args.names,
		Variadic:    variadic,
		Volatile:    'i',
		Parallel:    parallel,
	}
	c.procByOID[procOID] = bp
	c.procByName[aggName] = append(c.procByName[aggName], bp)

	// PostgreSQL stores prosrc "aggregate_dummy" for every aggregate.
	up := &UserProc{
		OID:              procOID,
		Name:             aggName,
		Schema:           schema,
		OwnerName:        c.currentOwner(),
		Kind:             PROKIND_AGGREGATE,
		ArgTypes:         argTypes,
		RetType:          finalType,
		Volatile:         'i',
		Parallel:         parallel,
		Language:         "internal",
		Body:             "aggregate_dummy",
		ArgNames:         args.names,
		ArgModes:         args.modes,
		AllArgTypes:      args.allTypes(),
		AggKind:          aggKind,
		AggNumDirectArgs: int16(numDirectArgs),
	}
	c.userProcs[procOID] = up
	c.recordAggregateDependencies(procOID, argTypes, finalType, support, sortop)
	return nil
}

// recordAggregateDependencies records what an aggregate depends on: its
// argument and result types, as any routine does, its support functions and
// its sort operator. The state type is reached through the transition
// function.
//
// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate
func (c *Catalog) recordAggregateDependencies(procOID uint32, argTypes []uint32, retType uint32, support []*BuiltinProc, sortop uint32) {
	c.recordFunctionDependencies(procOID, argTypes, retType, 0, nil, nil)
	for _, fn := range support {
		if fn != nil && fn.OID >= FirstNormalObjectId {
			c.recordDependency('f', procOID, 0, 'f', fn.OID, 0, DepNormal)
		}
	}
	if sortop >= FirstNormalObjectId {
		c.recordDependency('f', procOID, 0, 'O', sortop, 0, DepNormal)
	}
}

// aggregateParameters reads an aggregate's argument list: each argument's
// type, which may be neither a shell type nor SETOF, a VARIADIC argument of
// an array type or "any" last, and no name twice.
//
// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list (OBJECT_AGGREGATE)
func (c *Catalog) aggregateParameters(params []nodes.Node) (aggregateArgs, error) {
	var args aggregateArgs
	haveNames := false
	var prev []*nodes.FunctionParameter
	for _, item := range params {
		fp, ok := item.(*nodes.FunctionParameter)
		if !ok {
			continue
		}
		t, _, err := c.resolveTypeName(fp.ArgType)
		if err != nil {
			return args, err
		}
		if bt := c.typeByOID[t]; bt != nil && !bt.IsDefined {
			return args, errInvalidFunctionDefinition(fmt.Sprintf("aggregate cannot accept shell type %s", typeNameAsWritten(fp.ArgType)))
		}
		if fp.ArgType.Setof {
			return args, errInvalidFunctionDefinition("aggregates cannot accept set arguments")
		}
		if args.variadic != 0 {
			return args, errInvalidFunctionDefinition("VARIADIC parameter must be the last input parameter")
		}
		args.types = append(args.types, t)
		mode := byte(nodes.FUNC_PARAM_IN)
		if fp.Mode == nodes.FUNC_PARAM_VARIADIC {
			mode = byte(nodes.FUNC_PARAM_VARIADIC)
			switch t {
			case ANYARRAYOID, ANYCOMPATIBLEARRAYOID, ANYOID:
			default:
				if !c.typeIsArray(t) {
					return args, errInvalidFunctionDefinition("VARIADIC parameter must be an array")
				}
			}
			args.variadic = t
		}
		args.modes = append(args.modes, mode)
		if fp.Name != "" {
			for _, p := range prev {
				if p.Name == fp.Name {
					return args, errInvalidFunctionDefinition(fmt.Sprintf("parameter name \"%s\" used more than once", fp.Name))
				}
			}
			haveNames = true
		}
		args.names = append(args.names, fp.Name)
		prev = append(prev, fp)
	}
	if args.variadic == 0 {
		args.modes = nil
	}
	if !haveNames {
		args.names = nil
	}
	return args, nil
}

// allTypes is proallargtypes: the argument types where proargmodes is set.
func (a aggregateArgs) allTypes() []uint32 {
	if a.modes == nil {
		return nil
	}
	return a.types
}

// provariadic is the type each argument a VARIADIC parameter of type t
// stands for takes: anyelement for anyarray, anycompatible for
// anycompatiblearray, "any" for "any", and an array's element type.
//
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
func provariadic(t uint32, bt *BuiltinType) uint32 {
	switch t {
	case 0:
		return 0
	case ANYOID:
		return ANYOID
	case ANYARRAYOID:
		return ANYELEMENTOID
	case ANYCOMPATIBLEARRAYOID:
		return ANYCOMPATIBLEOID
	}
	if bt != nil {
		return bt.Elem
	}
	return 0
}

// inputArgNames are the names of a routine's input arguments, "" for one
// without a name.
//
// pg: src/backend/utils/fmgr/funcapi.c — get_func_input_arg_names
func inputArgNames(names []string, modes []byte) []string {
	var out []string
	for i, name := range names {
		if modes == nil || i < len(modes) && (modes[i] == 'i' || modes[i] == 'b' || modes[i] == 'v') {
			out = append(out, name)
		}
	}
	return out
}

// aggregateStateType resolves STYPE or MSTYPE, which may be a polymorphic
// type or internal but no other pseudo-type.
//
// pg: src/backend/commands/aggregatecmds.c — DefineAggregate
func (c *Catalog) aggregateStateType(tn *nodes.TypeName) (uint32, error) {
	t, err := c.typenameTypeID(tn)
	if err != nil {
		return 0, err
	}
	// Creating an aggregate of state internal takes a superuser, which the
	// catalog takes the session to be.
	if bt := c.typeByOID[t]; bt != nil && bt.Type == 'p' && !isPolymorphicType(t) && t != INTERNALOID {
		return 0, errInvalidFunctionDefinition(fmt.Sprintf("aggregate transition data type cannot be %s", c.formatType(t, -1)))
	}
	return t, nil
}

// lookupFinalFunction finds a final function, which takes the state and the
// direct arguments, or with FINALFUNC_EXTRA every argument, and may not be
// strict then. It returns the function and the aggregate's result type.
//
// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate (finalfn, mfinalfn)
func (c *Catalog) lookupFinalFunction(name []nodes.Node, stateType uint32, args aggregateArgs, numDirectArgs int, extra bool) (*BuiltinProc, uint32, error) {
	fnArgs := append([]uint32{stateType}, args.types...)
	variadic := args.variadic
	if extra {
		fnArgs = fnArgs[:len(args.types)+1]
	} else {
		fnArgs = fnArgs[:numDirectArgs+1]
		if numDirectArgs < len(args.types) {
			// The aggregated arguments, VARIADIC among them, are not passed.
			variadic = 0
		}
	}
	fn, rettype, err := c.lookupAggFunction(name, fnArgs, variadic)
	if err != nil {
		return nil, 0, err
	}
	if extra && fn.IsStrict {
		return nil, 0, errInvalidFunctionDefinition("final function with extra arguments must not be declared STRICT")
	}
	return fn, rettype, nil
}

// lookupAggFunction finds an aggregate's support function for the argument
// types given, as the aggregate calls it: with exactly that many arguments,
// none of them spread by VARIADIC or filled by a default, and none needing a
// conversion at run time. It returns the function and its result type,
// settled from the argument types where it is polymorphic.
//
// pg: src/backend/catalog/pg_aggregate.c — lookup_agg_function
// pg: src/backend/parser/parse_func.c — func_get_detail
func (c *Catalog) lookupAggFunction(fnName []nodes.Node, inputTypes []uint32, variadic uint32) (*BuiltinProc, uint32, error) {
	schemaName, name := qualifiedName(&nodes.List{Items: fnName})
	procs, err := c.procsNamed(schemaName, name)
	if err != nil {
		return nil, 0, err
	}
	signature := func(types []uint32) string {
		names := make([]string, len(types))
		for i, t := range types {
			names[i] = c.formatType(t, -1)
		}
		return nameItemsString(fnName) + "(" + strings.Join(names, ", ") + ")"
	}

	// The candidates take exactly as many arguments; of two with the same
	// argument types, the one earlier in the search path hides the other.
	// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates
	var candidates []funcCandidate
	for _, p := range procs {
		if len(p.ArgTypes) != len(inputTypes) || slices.ContainsFunc(candidates, func(f funcCandidate) bool { return slices.Equal(f.argTypes, p.ArgTypes) }) {
			continue
		}
		candidates = append(candidates, funcCandidate{argTypes: p.ArgTypes, proc: p})
	}
	var best *funcCandidate
	for i := range candidates {
		if slices.Equal(candidates[i].argTypes, inputTypes) {
			best = &candidates[i]
			break
		}
	}
	if best == nil {
		var matched []funcCandidate
		for _, f := range candidates {
			if c.canCoerceArgs(inputTypes, f.argTypes) {
				matched = append(matched, f)
			}
		}
		best = c.funcSelectCandidate(inputTypes, matched)
	}
	if best == nil || best.proc.Kind != PROKIND_FUNCTION {
		return nil, 0, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s does not exist", signature(inputTypes))}
	}
	fn := best.proc
	if fn.RetSet {
		return nil, 0, errDatatypeMismatch(fmt.Sprintf("function %s returns a set", signature(inputTypes)))
	}
	// An aggregate of VARIADIC "any" passes its arguments unpacked, which
	// only a function of VARIADIC "any" takes.
	if variadic == ANYOID && fn.Variadic != ANYOID {
		return nil, 0, errDatatypeMismatch(fmt.Sprintf("function %s must accept VARIADIC ANY to be used in this aggregate", signature(inputTypes)))
	}
	declared := slices.Clone(best.argTypes)
	rettype, err := c.enforceGenericTypeConsistency(inputTypes, declared, fn.RetType)
	if err != nil {
		return nil, 0, err
	}
	for i, t := range inputTypes {
		if !c.IsBinaryCoercible(t, declared[i]) {
			return nil, 0, errDatatypeMismatch(fmt.Sprintf("function %s requires run-time type coercion", signature(declared)))
		}
	}
	return fn, rettype, nil
}

// lookupOperName finds the operator of a name that takes exactly the types
// given, in the schema named or the first schema of the search path that
// holds one. A schema that does not exist holds none.
//
// pg: src/backend/parser/parse_oper.c — LookupOperName
// pg: src/backend/catalog/namespace.c — OpernameGetOprid
func (c *Catalog) lookupOperName(opName []nodes.Node, left, right uint32) (uint32, error) {
	ref := opRefOf(&nodes.List{Items: opName})
	if ops := c.operatorsIn(ref.schema, c.operByKey[operKey{name: ref.name, left: left, right: right}]); len(ops) > 0 {
		return ops[0].OID, nil
	}
	return 0, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("operator does not exist: %s %s %s",
		c.formatType(left, -1), nameItemsString(opName), c.formatType(right, -1))}
}

// procWithArgs is the routine of a name and input types in a schema.
//
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (PROCNAMEARGSNSP)
func (c *Catalog) procWithArgs(ns uint32, name string, argTypes []uint32) *BuiltinProc {
	for _, p := range c.procByName[name] {
		if c.procNamespace(p.OID) == ns && slices.Equal(p.ArgTypes, argTypes) {
			return p
		}
	}
	return nil
}

// polymorphicResultSettles reports whether a routine of argument types args
// settles a result of type ret: one that is not polymorphic, or one the
// arguments determine.
//
// pg: src/backend/parser/parse_coerce.c — check_valid_polymorphic_signature
func (c *Catalog) polymorphicResultSettles(ret uint32, args []uint32) bool {
	if !c.release.polymorphicFamilies {
		// Any polymorphic argument settles any polymorphic result.
		// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate (12: hasPolyArg)
		return !isPolymorphicType(ret) || slices.ContainsFunc(args, isPolymorphicType)
	}
	switch {
	case ret == ANYRANGEOID || ret == ANYMULTIRANGEOID:
		// Of the range types over the element type, only a range argument
		// tells which.
		return slices.Contains(args, ANYRANGEOID) || slices.Contains(args, ANYMULTIRANGEOID)
	case ret == ANYCOMPATIBLERANGEOID || ret == ANYCOMPATIBLEMULTIRANGEOID:
		return slices.Contains(args, ANYCOMPATIBLERANGEOID) || slices.Contains(args, ANYCOMPATIBLEMULTIRANGEOID)
	case isPolymorphicFamily1(ret):
		return slices.ContainsFunc(args, isPolymorphicFamily1)
	case isPolymorphicFamily2(ret):
		return slices.ContainsFunc(args, isPolymorphicFamily2)
	}
	return true
}

// isPolymorphicType reports whether t is a polymorphic type, of either
// family. "any" is not one.
//
// pg: src/include/catalog/pg_type.h — IsPolymorphicType
func isPolymorphicType(t uint32) bool {
	return isPolymorphicFamily1(t) || isPolymorphicFamily2(t)
}

// isPolymorphicFamily1 reports whether t is anyelement or a type of its
// family, all of which settle on one element type.
//
// pg: src/include/catalog/pg_type.h — IsPolymorphicTypeFamily1
func isPolymorphicFamily1(t uint32) bool {
	switch t {
	case ANYELEMENTOID, ANYARRAYOID, ANYNONARRAYOID, ANYENUMOID, ANYRANGEOID, ANYMULTIRANGEOID:
		return true
	}
	return false
}

// isPolymorphicFamily2 reports whether t is anycompatible or a type of its
// family, which settle on a common type.
//
// pg: src/include/catalog/pg_type.h — IsPolymorphicTypeFamily2
func isPolymorphicFamily2(t uint32) bool {
	switch t {
	case ANYCOMPATIBLEOID, ANYCOMPATIBLEARRAYOID, ANYCOMPATIBLENONARRAYOID, ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID:
		return true
	}
	return false
}

// enforceGenericTypeConsistency settles the polymorphic parameters of a
// matched routine from the argument types, refusing arguments that do not
// agree, and returns its result type, settled the same way. An argument of
// a polymorphic type leaves its family unsettled, and an unsettled result
// stays polymorphic. It replaces each anycompatible parameter in declared
// by the common type, and each parameter an unknown argument meets by the
// type its family settled on.
//
// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency (allow_poly)
func (c *Catalog) enforceGenericTypeConsistency(actual, declared []uint32, rettype uint32) (uint32, error) {
	var elem, array, rng, mrng uint32
	var compat, compatArray, compatRange, compatRangeElem, compatMrange, compatMrangeRange uint32
	haveNonarray := rettype == ANYNONARRAYOID
	haveEnum := rettype == ANYENUMOID
	haveMrange := rettype == ANYMULTIRANGEOID
	haveCompatNonarray := rettype == ANYCOMPATIBLENONARRAYOID
	haveCompatArray := rettype == ANYCOMPATIBLEARRAYOID
	haveCompatRange := rettype == ANYCOMPATIBLERANGEOID
	haveCompatMrange := rettype == ANYCOMPATIBLEMULTIRANGEOID
	havePolyCompat, havePolyUnknowns := false, false
	nPolyArgs := 0
	var compatTypes []uint32

	mismatch := func(format string, a ...any) error {
		return errDatatypeMismatch(fmt.Sprintf(format, a...))
	}
	// settle settles *settled on the argument's type, refusing another.
	settle := func(settled *uint32, t uint32, family string) error {
		if *settled != 0 && t != *settled {
			return mismatch("arguments declared \"%s\" are not all alike", family)
		}
		*settled = t
		return nil
	}
	for j, decl := range declared {
		act := actual[j]
		switch decl {
		case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID, ANYARRAYOID, ANYRANGEOID, ANYMULTIRANGEOID:
			nPolyArgs++
			switch decl {
			case ANYNONARRAYOID:
				haveNonarray = true
			case ANYENUMOID:
				haveEnum = true
			case ANYMULTIRANGEOID:
				haveMrange = true
			}
			if act == UNKNOWNOID {
				havePolyUnknowns = true
				continue
			}
			if decl == act {
				continue
			}
			var err error
			switch decl {
			case ANYARRAYOID:
				err = settle(&array, c.getBaseType(act), "anyarray")
			case ANYRANGEOID:
				err = settle(&rng, c.getBaseType(act), "anyrange")
			case ANYMULTIRANGEOID:
				err = settle(&mrng, c.getBaseType(act), "anymultirange")
			default:
				err = settle(&elem, act, "anyelement")
			}
			if err != nil {
				return 0, err
			}
		case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID, ANYCOMPATIBLEARRAYOID, ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID:
			havePolyCompat = true
			switch decl {
			case ANYCOMPATIBLENONARRAYOID:
				haveCompatNonarray = true
			case ANYCOMPATIBLEARRAYOID:
				haveCompatArray = true
			case ANYCOMPATIBLERANGEOID:
				haveCompatRange = true
			case ANYCOMPATIBLEMULTIRANGEOID:
				haveCompatMrange = true
			}
			if act == UNKNOWNOID || decl == act {
				continue
			}
			switch decl {
			case ANYCOMPATIBLEARRAYOID:
				base := c.getBaseType(act)
				e := c.elementType(base)
				if e == 0 {
					return 0, mismatch("argument declared %s is not an array but type %s", "anycompatiblearray", c.formatType(base, -1))
				}
				compatTypes = append(compatTypes, e)
			case ANYCOMPATIBLERANGEOID:
				base := c.getBaseType(act)
				if compatRange != 0 {
					if base != compatRange {
						return 0, mismatch("arguments declared \"%s\" are not all alike", "anycompatiblerange")
					}
					continue
				}
				compatRange = base
				if compatRangeElem = c.rangeSubtype(base); compatRangeElem == 0 {
					return 0, mismatch("argument declared %s is not a range type but type %s", "anycompatiblerange", c.formatType(base, -1))
				}
				compatTypes = append(compatTypes, compatRangeElem)
			case ANYCOMPATIBLEMULTIRANGEOID:
				base := c.getBaseType(act)
				if compatMrange != 0 {
					if base != compatMrange {
						return 0, mismatch("arguments declared \"%s\" are not all alike", "anycompatiblemultirange")
					}
					continue
				}
				compatMrange = base
				if compatMrangeRange = c.multirangeRange(base); compatMrangeRange == 0 {
					return 0, mismatch("argument declared %s is not a multirange type but type %s", "anycompatiblemultirange", c.formatType(base, -1))
				}
			default:
				compatTypes = append(compatTypes, act)
			}
		}
	}
	if nPolyArgs == 0 && !havePolyCompat {
		return rettype, nil
	}

	if nPolyArgs > 0 {
		if array != 0 {
			arrayElem := c.elementType(array)
			if arrayElem == 0 {
				return 0, mismatch("argument declared %s is not an array but type %s", "anyarray", c.formatType(array, -1))
			}
			if elem == 0 {
				elem = arrayElem
			} else if arrayElem != elem {
				return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anyarray", "anyelement")
			}
		}
		if mrng != 0 {
			r := c.multirangeRange(mrng)
			if r == 0 {
				return 0, mismatch("argument declared %s is not a multirange type but type %s", "anymultirange", c.formatType(mrng, -1))
			}
			if rng == 0 {
				rng = r
			} else if r != rng {
				return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anymultirange", "anyrange")
			}
		} else if haveMrange && rng != 0 {
			mrng = c.rangeMultirange(rng)
		}
		if rng != 0 {
			sub := c.rangeSubtype(rng)
			if sub == 0 {
				return 0, mismatch("argument declared %s is not a range type but type %s", "anyrange", c.formatType(rng, -1))
			}
			if elem == 0 {
				elem = sub
			} else if sub != elem {
				return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anyrange", "anyelement")
			}
		}
		if elem == 0 {
			elem, array, rng, mrng = ANYELEMENTOID, ANYARRAYOID, ANYRANGEOID, ANYMULTIRANGEOID
		}
		if haveNonarray && elem != ANYELEMENTOID && c.typeIsArray(c.getBaseType(elem)) {
			return 0, mismatch("type matched to anynonarray is an array type: %s", c.formatType(elem, -1))
		}
		if haveEnum && elem != ANYELEMENTOID && !c.typeIsEnum(elem) {
			return 0, mismatch("type matched to anyenum is not an enum type: %s", c.formatType(elem, -1))
		}
	}

	if havePolyCompat {
		if compatMrange != 0 {
			if compatRange != 0 {
				if compatMrangeRange != compatRange {
					return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anycompatiblemultirange", "anycompatiblerange")
				}
			} else {
				compatRange = compatMrangeRange
				if compatRangeElem = c.rangeSubtype(compatRange); compatRangeElem == 0 {
					return 0, mismatch("argument declared %s is not a multirange type but type %s", "anycompatiblemultirange", c.formatType(compatMrange, -1))
				}
				haveCompatRange = true
				compatTypes = append(compatTypes, compatRangeElem)
			}
		} else if haveCompatMrange && compatRange != 0 {
			compatMrange = c.rangeMultirange(compatRange)
		}
		if len(compatTypes) > 0 {
			common, err := c.selectCommonTypeCore(compatTypes, "argument")
			if err != nil {
				return 0, err
			}
			for _, t := range compatTypes {
				if !c.CanCoerce(t, common, 'i') {
					return 0, mismatch("arguments of anycompatible family cannot be cast to a common type")
				}
			}
			compat = common
			if haveCompatArray {
				if compatArray = c.arrayTypeOf(compat); compatArray == 0 {
					return 0, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", c.formatType(compat, -1))}
				}
			}
			if haveCompatRange {
				if compatRange == 0 {
					return 0, mismatch("could not determine polymorphic type %s because input has type %s", "anycompatiblerange", "unknown")
				}
				if compatRangeElem != compat {
					return 0, mismatch("anycompatiblerange type %s does not match anycompatible type %s", c.formatType(compatRange, -1), c.formatType(compat, -1))
				}
			}
			if haveCompatMrange {
				if compatMrange == 0 {
					return 0, mismatch("could not determine polymorphic type %s because input has type %s", "anycompatiblemultirange", "unknown")
				}
				if compatRangeElem != compat {
					return 0, mismatch("anycompatiblemultirange type %s does not match anycompatible type %s", c.formatType(compatMrange, -1), c.formatType(compat, -1))
				}
			}
			if haveCompatNonarray && c.typeIsArray(c.getBaseType(compat)) {
				return 0, mismatch("type matched to anycompatiblenonarray is an array type: %s", c.formatType(compat, -1))
			}
		} else {
			compat, compatArray, compatRange, compatMrange = ANYCOMPATIBLEOID, ANYCOMPATIBLEARRAYOID, ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID
		}
		for j, decl := range declared {
			switch decl {
			case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
				declared[j] = compat
			case ANYCOMPATIBLEARRAYOID:
				declared[j] = compatArray
			case ANYCOMPATIBLERANGEOID:
				declared[j] = compatRange
			case ANYCOMPATIBLEMULTIRANGEOID:
				declared[j] = compatMrange
			}
		}
	}

	// An unknown argument takes the type its family settled on.
	noArrayType := func() error {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", c.formatType(elem, -1))}
	}
	unsettledRange := func() error {
		if !c.release.polymorphicFamilies {
			// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency (12)
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find range type for data type %s", c.formatType(elem, -1))}
		}
		return mismatch("could not determine polymorphic type %s because input has type %s", "anyrange", "unknown")
	}
	if havePolyUnknowns {
		for j, decl := range declared {
			if actual[j] != UNKNOWNOID {
				continue
			}
			switch decl {
			case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
				declared[j] = elem
			case ANYARRAYOID:
				if array == 0 {
					if array = c.arrayTypeOf(elem); array == 0 {
						return 0, noArrayType()
					}
				}
				declared[j] = array
			case ANYRANGEOID:
				if rng == 0 {
					return 0, unsettledRange()
				}
				declared[j] = rng
			case ANYMULTIRANGEOID:
				if mrng == 0 {
					return 0, mismatch("could not determine polymorphic type %s because input has type %s", "anymultirange", "unknown")
				}
				declared[j] = mrng
			}
		}
	}

	switch rettype {
	case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
		return elem, nil
	case ANYARRAYOID:
		if array == 0 {
			if array = c.arrayTypeOf(elem); array == 0 {
				return 0, noArrayType()
			}
		}
		return array, nil
	case ANYRANGEOID:
		if rng == 0 {
			return 0, unsettledRange()
		}
		return rng, nil
	case ANYMULTIRANGEOID:
		if mrng == 0 {
			return 0, mismatch("could not determine polymorphic type %s because input has type %s", "anymultirange", "unknown")
		}
		return mrng, nil
	case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
		return compat, nil
	case ANYCOMPATIBLEARRAYOID:
		return compatArray, nil
	case ANYCOMPATIBLERANGEOID:
		return compatRange, nil
	case ANYCOMPATIBLEMULTIRANGEOID:
		return compatMrange, nil
	}
	return rettype, nil
}

// elementType is an array type's element type, or 0 for a type that is no
// array.
//
// pg: src/backend/utils/cache/lsyscache.c — get_element_type
func (c *Catalog) elementType(t uint32) uint32 {
	if !c.typeIsArray(t) {
		return 0
	}
	return c.typeByOID[t].Elem
}

// typeNameAsWritten writes a type name as the statement did: its parts
// joined by dots, with %TYPE and [] where written.
//
// pg: src/backend/parser/parse_type.c — TypeNameToString
func typeNameAsWritten(tn *nodes.TypeName) string {
	var items []nodes.Node
	if tn.Names != nil {
		items = tn.Names.Items
	}
	s := nameItemsString(items)
	if tn.PctType {
		s += "%TYPE"
	}
	if tn.ArrayBounds != nil && len(tn.ArrayBounds.Items) > 0 {
		s += "[]"
	}
	return s
}

// defGetStringValue reads an option's value as text, which it must have: a
// type name or a qualified name written out with its dots.
//
// pg: src/backend/commands/define.c — defGetString
func defGetStringValue(d *nodes.DefElem) (*string, error) {
	var s string
	switch v := d.Arg.(type) {
	case nil:
		return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a parameter", d.Defname)}
	case *nodes.TypeName:
		s = typeNameAsWritten(v)
	case *nodes.List:
		var items []nodes.Node
		if v != nil {
			items = v.Items
		}
		s = nameItemsString(items)
	default:
		s = defGetString(d)
	}
	return &s, nil
}

// extractModify reads FINALFUNC_MODIFY or MFINALFUNC_MODIFY.
//
// pg: src/backend/commands/aggregatecmds.c — extractModify
func extractModify(d *nodes.DefElem) (byte, error) {
	v, err := defGetStringValue(d)
	if err != nil {
		return 0, err
	}
	switch *v {
	case "read_only":
		return 'r', nil
	case "shareable":
		return 's', nil
	case "read_write":
		return 'w', nil
	}
	return 0, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("parameter \"%s\" must be READ_ONLY, SHAREABLE, or READ_WRITE", d.Defname)}
}
