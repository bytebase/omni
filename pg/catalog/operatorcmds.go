package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// DefineOperator creates an operator, or fills in the shell of one that an
// earlier operator's commutator or negator link made.
//
// pg: src/backend/commands/operatorcmds.c — DefineOperator
func (c *Catalog) DefineOperator(stmt *nodes.DefineStmt) error {
	schemaName, oprName := qualifiedName(stmt.Defnames)
	opSchema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}
	if oprName == "" {
		return errInvalidParameterValue("no operator name specified")
	}

	var (
		functionName, commutatorName, negatorName *nodes.List
		restrictionName, joinName                 *nodes.List
		typeName1, typeName2                      *nodes.TypeName
		canMerge, canHash                         bool
	)
	if stmt.Definition != nil {
		for _, item := range stmt.Definition.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			var err error
			switch de.Defname {
			case "leftarg":
				if typeName1, err = defGetTypeName(de); err == nil && typeName1.Setof {
					err = errInvalidFunctionDefinition("SETOF type not allowed for operator argument")
				}
			case "rightarg":
				if typeName2, err = defGetTypeName(de); err == nil && typeName2.Setof {
					err = errInvalidFunctionDefinition("SETOF type not allowed for operator argument")
				}
			case "function", "procedure":
				functionName, err = defGetQualifiedName(de)
			case "commutator":
				commutatorName, err = defGetQualifiedName(de)
			case "negator":
				negatorName, err = defGetQualifiedName(de)
			case "restrict":
				restrictionName, err = defGetQualifiedName(de)
			case "join":
				joinName, err = defGetQualifiedName(de)
			case "hashes":
				canHash, err = defGetBoolean(de)
			case "merges":
				canMerge, err = defGetBoolean(de)
			case "sort1", "sort2", "ltcmp", "gtcmp":
				// These obsolete options are taken as meaning MERGES.
				canMerge = true
			default:
				// A warning, not an error, for historical compatibility.
				c.addWarning(CodeSyntaxError,
					fmt.Sprintf("operator attribute \"%s\" not recognized", de.Defname))
			}
			if err != nil {
				return err
			}
		}
	}

	if functionName == nil {
		return errInvalidFunctionDefinition("operator function must be specified")
	}
	var typeID1, typeID2 uint32
	if typeName1 != nil {
		if typeID1, err = c.typenameTypeID(typeName1); err != nil {
			return err
		}
	}
	if typeName2 != nil {
		if typeID2, err = c.typenameTypeID(typeName2); err != nil {
			return err
		}
	}
	if typeID1 == 0 && typeID2 == 0 {
		if c.release.postfixOperators {
			return errInvalidFunctionDefinition("at least one of leftarg or rightarg must be specified")
		}
		return errInvalidFunctionDefinition("operator argument types must be specified")
	}
	if typeID2 == 0 && !c.release.postfixOperators {
		// pg: the detail reads "Postfix operators are not supported."
		return errInvalidFunctionDefinition("operator right argument type must be specified")
	}

	argTypes := []uint32{typeID1, typeID2}
	switch {
	case typeID1 == 0:
		argTypes = []uint32{typeID2}
	case typeID2 == 0:
		argTypes = []uint32{typeID1}
	}
	proc, err := c.lookupFuncName(functionName, argTypes, false)
	if err != nil {
		return err
	}

	var restrictOID, joinOID uint32
	if restrictionName != nil {
		if restrictOID, err = c.validateRestrictionEstimator(restrictionName); err != nil {
			return err
		}
	}
	if joinName != nil {
		if joinOID, err = c.validateJoinEstimator(joinName); err != nil {
			return err
		}
	}
	return c.operatorCreate(oprName, opSchema, typeID1, typeID2, proc,
		commutatorName, negatorName, restrictOID, joinOID, canMerge, canHash)
}

// operatorCreate makes the operator DefineOperator describes, filling in a
// shell of its name and types in its schema when there is one, and makes a
// shell of a commutator or negator it names that does not exist yet. It
// checks everything before it changes anything, as PostgreSQL's rollback of
// a refused statement would leave nothing changed.
//
// pg: src/backend/catalog/pg_operator.c — OperatorCreate
func (c *Catalog) operatorCreate(name string, ns *Schema, left, right uint32, proc *BuiltinProc,
	commutatorName, negatorName *nodes.List, restrictOID, joinOID uint32, canMerge, canHash bool) error {
	if !validOperatorName(name) {
		return &Error{Code: CodeInvalidName, Message: fmt.Sprintf("\"%s\" is not a valid operator name", name)}
	}
	result := proc.RetType
	boolean := c.mayReturn(proc, BOOLOID)
	linkChecks := c.release.operatorLinkChecks
	if !linkChecks {
		// pg (12-13): OperatorCreate checks the attributes against the
		// operator's arguments and result before it looks the operator up.
		if err := operatorValidateParams(left, right, boolean, commutatorName != nil, negatorName != nil,
			restrictOID != 0, joinOID != 0, canMerge, canHash); err != nil {
			return err
		}
	}
	shell := c.operatorGet(name, ns.OID, left, right)
	if shell != nil && shell.Code != 0 {
		return &Error{Code: CodeDuplicateFunction, Message: fmt.Sprintf("operator %s already exists", name)}
	}
	// From 14 a shell's links are kept: they are the other side of a link
	// another operator holds.
	var oldCom, oldNeg uint32
	if shell != nil && linkChecks {
		oldCom, oldNeg = shell.Com, shell.Negate
	}

	var shells []plannedShell
	var com, neg *BuiltinOperator
	selfCommutator := false
	if commutatorName != nil {
		// A commutator takes the arguments the other way round.
		other, self, err := c.getOtherOperator(commutatorName, right, left, name, ns, left, right, &shells)
		if err != nil {
			return err
		}
		com, selfCommutator = other, self
	}
	if negatorName != nil {
		other, self, err := c.getOtherOperator(negatorName, left, right, name, ns, left, right, &shells)
		if err != nil {
			return err
		}
		if self && !linkChecks {
			// pg (12-13): get_other_operator
			return errInvalidFunctionDefinition("operator cannot be its own negator or sort operator")
		}
		// From 14 a negator that is the operator itself is refused also when
		// the operator fills a shell its own NEGATOR names.
		if self || linkChecks && shell != nil && other == shell {
			return errInvalidFunctionDefinition("operator cannot be its own negator")
		}
		neg = other
	}

	// The links the new operator gets: the ones named, else (from 14) the
	// shell's. A planned shell has no OID yet; a link to one is set below.
	var comOID, negOID uint32
	if com != nil {
		comOID = com.OID
	}
	if neg != nil {
		negOID = neg.OID
	}
	if oldCom != 0 {
		if com == nil {
			comOID = oldCom
		} else if comOID != oldCom {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"commutator operator %s is already the commutator of operator %s", c.operatorName(oldCom), name))
		}
	}
	if oldNeg != 0 {
		if neg == nil {
			negOID = oldNeg
		} else if negOID != oldNeg {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"negator operator %s is already the negator of operator %s", c.operatorName(oldNeg), name))
		}
	}
	if linkChecks {
		// A self-commutator is not set yet here, as in PostgreSQL.
		if err := operatorValidateParams(left, right, boolean, com != nil || comOID != 0, neg != nil || negOID != 0,
			restrictOID != 0, joinOID != 0, canMerge, canHash); err != nil {
			return err
		}
	}

	// The operator as stored, and the links UpdateOperatorLinks then sets
	// on its commutator and negator.
	op := shell
	if op == nil {
		op = &BuiltinOperator{Name: name}
	}
	stored := *op
	stored.Kind = operatorKind(left, right)
	stored.CanMerge, stored.CanHash = canMerge, canHash
	stored.Left, stored.Right, stored.Result = left, right, result
	stored.Com, stored.Negate = comOID, negOID
	stored.Code, stored.Rest, stored.Join = proc.OID, restrictOID, joinOID

	comTarget, negTarget := com, neg
	if selfCommutator {
		comTarget = &stored
	} else if com == nil && comOID != 0 {
		comTarget = c.operByOID[comOID]
	}
	if neg == nil && negOID != 0 {
		negTarget = c.operByOID[negOID]
	}
	if linkChecks {
		// pg: src/backend/catalog/pg_operator.c — UpdateOperatorLinks
		if err := c.checkOperatorLinks(&stored, op, comTarget, negTarget); err != nil {
			return err
		}
	}

	// Everything is checked: make the shells, then the operator.
	for _, s := range shells {
		c.registerOperator(s.op, s.nsOID)
		if com == s.op {
			stored.Com = s.op.OID
		}
		if neg == s.op {
			stored.Negate = s.op.OID
		}
	}
	if shell == nil {
		op.OID = c.oidGen.Next()
		stored.OID = op.OID
		*op = stored
		c.registerOperator(op, ns.OID)
	} else {
		*op = stored
		c.removeDepsOf('O', op.OID)
		c.recordOperatorDependencies(op)
	}
	if selfCommutator {
		comTarget = op
	}
	c.linkOperator(op, comTarget, negTarget)
	return nil
}

// plannedShell is a shell operator operatorCreate makes once every check
// has passed, and the schema it goes in.
type plannedShell struct {
	op    *BuiltinOperator
	nsOID uint32
}

// getOtherOperator finds the commutator or negator an operator names, with
// the argument types it must take. One that does not exist is the operator
// being made itself when its name, schema and types are the operator's
// (self is set), and is otherwise to be made a shell, which is added to
// shells for operatorCreate to make once everything is checked. A shell
// already planned is found again, as PostgreSQL finds the one it just made.
//
// pg: src/backend/catalog/pg_operator.c — get_other_operator, OperatorShellMake
func (c *Catalog) getOtherOperator(otherName *nodes.List, otherLeft, otherRight uint32,
	name string, ns *Schema, left, right uint32, shells *[]plannedShell) (*BuiltinOperator, bool, error) {
	if other := c.opernameGetOprid(otherName, otherLeft, otherRight); other != nil {
		return other, false, nil
	}
	otherSchema, otherOpName := qualifiedName(otherName)
	otherNS, err := c.creationSchema(otherSchema)
	if err != nil {
		return nil, false, err
	}
	for _, s := range *shells {
		if s.op.Name == otherOpName && s.op.Left == otherLeft && s.op.Right == otherRight && s.nsOID == otherNS.OID {
			return s.op, false, nil
		}
	}
	if otherOpName == name && otherNS.OID == ns.OID && otherLeft == left && otherRight == right {
		return nil, true, nil
	}
	if !validOperatorName(otherOpName) {
		return nil, false, &Error{Code: CodeInvalidName, Message: fmt.Sprintf("\"%s\" is not a valid operator name", otherOpName)}
	}
	s := &BuiltinOperator{Name: otherOpName, Kind: operatorKind(otherLeft, otherRight), Left: otherLeft, Right: otherRight}
	*shells = append(*shells, plannedShell{op: s, nsOID: otherNS.OID})
	return s, false, nil
}

// checkOperatorLinks makes the checks UpdateOperatorLinks makes as it links
// an operator's commutator and negator back to it: neither may link to a
// third operator already, and each, once linked, must return what the
// operator returns, unless one of them is a shell. base is the operator as
// it will be stored, with no OID yet when it is new, and baseEntry the shell
// it fills, if any, which a link to the operator itself finds.
//
// pg: src/backend/catalog/pg_operator.c — UpdateOperatorLinks
func (c *Catalog) checkOperatorLinks(base, baseEntry, com, neg *BuiltinOperator) error {
	asStored := func(o *BuiltinOperator) *BuiltinOperator {
		if baseEntry != nil && o == baseEntry {
			return base
		}
		return o
	}
	if com != nil {
		t := asStored(com)
		if t.Com != 0 && t.Com != base.OID {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"commutator operator %s is already the commutator of operator %s", t.Name, c.operatorName(t.Com)))
		}
		if c.resultsDiffer(base, t) {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"commutator operator %s does not return the same data type as operator %s", t.Name, base.Name))
		}
	}
	if neg != nil {
		t := asStored(neg)
		if t.Negate != 0 && t.Negate != base.OID {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"negator operator %s is already the negator of operator %s", t.Name, c.operatorName(t.Negate)))
		}
		if c.resultsDiffer(base, t) {
			return errInvalidFunctionDefinition(fmt.Sprintf(
				"negator operator %s does not return the same data type as operator %s", t.Name, base.Name))
		}
	}
	return nil
}

// resultsDiffer reports whether operators a and b are known to return
// different types: a shell returns none yet, and an operator whose function
// is a stand-in built from a signature (isSignatureStandIn) may return any.
func (c *Catalog) resultsDiffer(a, b *BuiltinOperator) bool {
	return a.Result != 0 && b.Result != 0 && a.Result != b.Result &&
		!c.isSignatureStandIn(a.Code) && !c.isSignatureStandIn(b.Code)
}

// linkOperator links an operator's commutator and negator back to it where
// they hold no link. From 14 checkOperatorLinks has refused one that links
// to a third operator; before, such a link stays as it is. A built-in
// operator is shared by every catalog and is never changed.
//
// pg: src/backend/catalog/pg_operator.c — UpdateOperatorLinks, OperatorUpd
func (c *Catalog) linkOperator(op, com, neg *BuiltinOperator) {
	if com != nil && com.OID >= FirstNormalObjectId && com.Com == 0 {
		com.Com = op.OID
	}
	if neg != nil && neg.OID >= FirstNormalObjectId && neg.Negate == 0 {
		neg.Negate = op.OID
	}
}

// registerOperator adds a new operator or shell to the catalog, owned by the
// current role, in schema nsOID.
func (c *Catalog) registerOperator(op *BuiltinOperator, nsOID uint32) {
	if op.OID == 0 {
		op.OID = c.oidGen.Next()
	}
	c.operByOID[op.OID] = op
	c.operatorOwners[op.OID] = c.currentOwner()
	c.operatorSchemas[op.OID] = nsOID
	key := operKey{name: op.Name, left: op.Left, right: op.Right}
	c.operByKey[key] = append(c.operByKey[key], op)
	c.recordOperatorDependencies(op)
}

// recordOperatorDependencies records what an operator depends on: its
// function and estimators, and its argument and result types. A shell has
// its argument types alone.
//
// pg: src/backend/catalog/pg_operator.c — makeOperatorDependencies
func (c *Catalog) recordOperatorDependencies(op *BuiltinOperator) {
	for _, fnOID := range []uint32{op.Code, op.Rest, op.Join} {
		if fnOID != 0 {
			c.recordDependency('O', op.OID, 0, 'f', fnOID, 0, DepNormal)
		}
	}
	for _, typeOID := range []uint32{op.Left, op.Right, op.Result} {
		if typeOID != 0 {
			c.recordDependency('O', op.OID, 0, 't', typeOID, 0, DepNormal)
		}
	}
}

// operatorValidateParams checks that an operator with the given arguments
// may have the attributes asked for: a commutator, join selectivity, MERGES
// and HASHES only when it is binary, and a negator, estimators, MERGES and
// HASHES only when it returns boolean, or may (operatorMayReturn).
//
// pg: src/backend/catalog/pg_operator.c — OperatorValidateParams
func operatorValidateParams(left, right uint32, boolean bool, hasCommutator, hasNegator,
	hasRestriction, hasJoin, canMerge, canHash bool) error {
	if left == 0 || right == 0 {
		switch {
		case hasCommutator:
			return errInvalidFunctionDefinition("only binary operators can have commutators")
		case hasJoin:
			return errInvalidFunctionDefinition("only binary operators can have join selectivity")
		case canMerge:
			return errInvalidFunctionDefinition("only binary operators can merge join")
		case canHash:
			return errInvalidFunctionDefinition("only binary operators can hash")
		}
	}
	if !boolean {
		switch {
		case hasNegator:
			return errInvalidFunctionDefinition("only boolean operators can have negators")
		case hasRestriction:
			return errInvalidFunctionDefinition("only boolean operators can have restriction selectivity")
		case hasJoin:
			return errInvalidFunctionDefinition("only boolean operators can have join selectivity")
		case canMerge:
			return errInvalidFunctionDefinition("only boolean operators can merge join")
		case canHash:
			return errInvalidFunctionDefinition("only boolean operators can hash")
		}
	}
	return nil
}

// operatorKind is the oprkind of an operator with these arguments: 'b' for
// a binary operator, 'l' for a prefix one, and 'r' for a postfix one, which
// releases before 14 allow.
func operatorKind(left, right uint32) byte {
	switch {
	case left == 0:
		return 'l'
	case right == 0:
		return 'r'
	}
	return 'b'
}

// AlterOperator changes what ALTER OPERATOR ... SET may change: the
// estimators and, from 17, the commutator, the negator, MERGES and HASHES
// where they are not set yet.
//
// pg: src/backend/commands/operatorcmds.c — AlterOperator
func (c *Catalog) AlterOperator(stmt *nodes.AlterOperatorStmt) error {
	op, err := c.lookupOperWithArgs(stmt.Opername)
	if err != nil {
		// A snapshot holds no operators: one it does not know is not refused.
		if c.snapshot && missingObject(err) {
			return nil
		}
		return err
	}

	var (
		restrictionName, joinName     *nodes.List
		updateRestriction, updateJoin bool
		commutatorName, negatorName   *nodes.List
		canMerge, canHash             bool
		updateMerges, updateHashes    bool
	)
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			// NONE (no argument) removes an estimator.
			var param *nodes.List
			if de.Arg != nil {
				if param, err = defGetQualifiedName(de); err != nil {
					return err
				}
			}
			links := c.release.alterOperatorLinks
			switch {
			case de.Defname == "restrict":
				restrictionName, updateRestriction = param, true
			case de.Defname == "join":
				joinName, updateJoin = param, true
			case links && de.Defname == "commutator":
				commutatorName, err = defGetQualifiedName(de)
			case links && de.Defname == "negator":
				negatorName, err = defGetQualifiedName(de)
			case links && de.Defname == "merges":
				canMerge, err = defGetBoolean(de)
				updateMerges = true
			case links && de.Defname == "hashes":
				canHash, err = defGetBoolean(de)
				updateHashes = true
			case slices.Contains([]string{"leftarg", "rightarg", "function", "procedure",
				"commutator", "negator", "merges", "hashes"}, de.Defname):
				err = &Error{Code: CodeSyntaxError,
					Message: fmt.Sprintf("operator attribute \"%s\" cannot be changed", de.Defname)}
			default:
				err = &Error{Code: CodeSyntaxError,
					Message: fmt.Sprintf("operator attribute \"%s\" not recognized", de.Defname)}
			}
			if err != nil {
				return err
			}
		}
	}

	var restrictOID, joinOID uint32
	if restrictionName != nil {
		if restrictOID, err = c.validateRestrictionEstimator(restrictionName); err != nil {
			return err
		}
	}
	if joinName != nil {
		if joinOID, err = c.validateJoinEstimator(joinName); err != nil {
			return err
		}
	}
	var com, neg *BuiltinOperator
	if commutatorName != nil {
		// A commutator takes the arguments the other way round; a
		// self-commutator exists already, so it needs nothing special.
		if com, err = c.validateOperatorReference(commutatorName, op.Right, op.Left); err != nil {
			return err
		}
	}
	if negatorName != nil {
		if neg, err = c.validateOperatorReference(negatorName, op.Left, op.Right); err != nil {
			return err
		}
		if neg == op {
			return errInvalidFunctionDefinition("operator cannot be its own negator")
		}
	}
	// Nothing a plan may rely on changes once it is set.
	alreadySet := func(attr string) error {
		return errInvalidFunctionDefinition(fmt.Sprintf(
			"operator attribute \"%s\" cannot be changed if it has already been set", attr))
	}
	switch {
	case com != nil && op.Com != 0 && com.OID != op.Com:
		return alreadySet("commutator")
	case neg != nil && op.Negate != 0 && neg.OID != op.Negate:
		return alreadySet("negator")
	case updateMerges && op.CanMerge && !canMerge:
		return alreadySet("merges")
	case updateHashes && op.CanHash && !canHash:
		return alreadySet("hashes")
	}
	// Before 17 only the estimators reach here, and these are the checks
	// AlterOperator makes on them.
	if err := operatorValidateParams(op.Left, op.Right, c.operatorMayReturn(op, BOOLOID), com != nil, neg != nil,
		restrictOID != 0, joinOID != 0, canMerge, canHash); err != nil {
		return err
	}

	stored := *op
	if updateRestriction {
		stored.Rest = restrictOID
	}
	if updateJoin {
		stored.Join = joinOID
	}
	if com != nil {
		stored.Com = com.OID
	}
	if neg != nil {
		stored.Negate = neg.OID
	}
	if updateMerges {
		stored.CanMerge = canMerge
	}
	if updateHashes {
		stored.CanHash = canHash
	}
	comTarget := com
	if com == op {
		comTarget = &stored
	}
	negTarget := neg
	if err := c.checkOperatorLinks(&stored, op, comTarget, negTarget); err != nil {
		return err
	}
	if op.OID < FirstNormalObjectId {
		// A built-in operator is shared by every catalog; what changes on
		// one is not kept.
		return nil
	}
	*op = stored
	c.removeDepsOf('O', op.OID)
	c.recordOperatorDependencies(op)
	if com == op {
		comTarget = op
	}
	c.linkOperator(op, comTarget, negTarget)
	return nil
}

// lookupOperWithArgs finds the operator an ObjectWithArgs names: one of
// exactly its name and argument types, a shell included.
//
// pg: src/backend/parser/parse_oper.c — LookupOperWithArgs, LookupOperName
// operArgTypes returns the operand types an ObjectWithArgs names for an
// operator, or false when one of them does not resolve.
func (c *Catalog) operArgTypes(owa *nodes.ObjectWithArgs) (left, right uint32, ok bool) {
	if owa.Objargs == nil || len(owa.Objargs.Items) != 2 {
		return 0, 0, false
	}
	for i, item := range owa.Objargs.Items {
		tn, isType := item.(*nodes.TypeName)
		if !isType || tn == nil {
			continue // NONE
		}
		oid, _, err := c.resolveTypeName(tn)
		if err != nil {
			return 0, 0, false
		}
		if i == 0 {
			left = oid
		} else {
			right = oid
		}
	}
	return left, right, true
}

func (c *Catalog) lookupOperWithArgs(owa *nodes.ObjectWithArgs) (*BuiltinOperator, error) {
	var left, right uint32
	if owa.Objargs != nil && len(owa.Objargs.Items) == 2 {
		for i, item := range owa.Objargs.Items {
			tn, ok := item.(*nodes.TypeName)
			if !ok || tn == nil {
				continue // NONE
			}
			oid, _, err := c.resolveTypeName(tn)
			if err != nil {
				return nil, err
			}
			if i == 0 {
				left = oid
			} else {
				right = oid
			}
		}
	}
	if op := c.opernameGetOprid(owa.Objname, left, right); op != nil {
		return op, nil
	}
	if right == 0 && !c.release.postfixOperators {
		return nil, &Error{Code: CodeSyntaxError, Message: "postfix operators are not supported"}
	}
	return nil, &Error{Code: CodeUndefinedFunction,
		Message: "operator does not exist: " + c.opSignatureString(owa.Objname, left, right)}
}

// validateOperatorReference finds the commutator or negator ALTER OPERATOR
// names, which must exist and not be a shell.
//
// pg: src/backend/commands/operatorcmds.c — ValidateOperatorReference
func (c *Catalog) validateOperatorReference(name *nodes.List, left, right uint32) (*BuiltinOperator, error) {
	op := c.opernameGetOprid(name, left, right)
	if op == nil {
		return nil, &Error{Code: CodeUndefinedFunction,
			Message: "operator does not exist: " + c.opSignatureString(name, left, right)}
	}
	if op.Code == 0 {
		return nil, &Error{Code: CodeUndefinedFunction,
			Message: "operator is only a shell: " + c.opSignatureString(name, left, right), shell: true}
	}
	return op, nil
}

// opernameGetOprid finds the operator of exactly this name and these
// argument types, a shell included: in the schema the name gives, or the
// first on the search path that has one. A schema that does not exist has
// none.
//
// pg: src/backend/catalog/namespace.c — OpernameGetOprid
func (c *Catalog) opernameGetOprid(names *nodes.List, left, right uint32) *BuiltinOperator {
	schemaName, name := qualifiedName(names)
	ops := c.operByKey[operKey{name: name, left: left, right: right}]
	if len(ops) == 0 {
		return nil
	}
	path := c.routineSearchPathWithCatalog()
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil
		}
		path = []uint32{s.OID}
	}
	for _, nsOID := range path {
		for _, op := range ops {
			if c.operatorNamespace(op) == nsOID {
				return op
			}
		}
	}
	return nil
}

// operatorGet finds the operator of this name and these argument types in
// a schema, a shell included.
//
// pg: src/backend/catalog/pg_operator.c — OperatorGet
func (c *Catalog) operatorGet(name string, nsOID, left, right uint32) *BuiltinOperator {
	for _, op := range c.operByKey[operKey{name: name, left: left, right: right}] {
		if c.operatorNamespace(op) == nsOID {
			return op
		}
	}
	return nil
}

// operatorNamespace is the OID of the schema an operator is in.
func (c *Catalog) operatorNamespace(op *BuiltinOperator) uint32 {
	if op.OID < FirstNormalObjectId {
		return PGCatalogNamespace
	}
	return c.operatorSchemas[op.OID]
}

// operatorName is an operator's name, as get_opname gives it.
func (c *Catalog) operatorName(oid uint32) string {
	if op := c.operByOID[oid]; op != nil {
		return op.Name
	}
	return fmt.Sprint(oid)
}

// opSignatureString writes an operator and its argument types as an error
// message names them: "integer op.=## integer".
//
// pg: src/backend/parser/parse_oper.c — op_signature_string
func (c *Catalog) opSignatureString(names *nodes.List, left, right uint32) string {
	var b strings.Builder
	if left != 0 {
		b.WriteString(c.FormatType(left, -1))
		b.WriteByte(' ')
	}
	b.WriteString(nameListToString(names))
	if right != 0 {
		b.WriteByte(' ')
		b.WriteString(c.FormatType(right, -1))
	}
	return b.String()
}

// nameListToString writes a qualified name as its parts joined by dots.
//
// pg: src/backend/catalog/namespace.c — NameListToString
func nameListToString(names *nodes.List) string {
	if names == nil {
		return ""
	}
	parts := make([]string, 0, len(names.Items))
	for _, item := range names.Items {
		parts = append(parts, stringVal(item))
	}
	return strings.Join(parts, ".")
}

// validOperatorName reports whether a name may name an operator: up to 63
// operator characters, holding no comment start, ending in + or - only
// when a character outside SQL's operators comes before, and not !=, which
// the parser reads as <>.
//
// pg: src/backend/catalog/pg_operator.c — validOperatorName
func validOperatorName(name string) bool {
	if len(name) == 0 || len(name) >= 64 { // NAMEDATALEN
		return false
	}
	for i := 0; i < len(name); i++ {
		if !strings.ContainsRune("~!@#^&|`?+-*/%<>=", rune(name[i])) {
			return false
		}
	}
	if strings.Contains(name, "/*") || strings.Contains(name, "--") {
		return false
	}
	if n := len(name); n > 1 && (name[n-1] == '+' || name[n-1] == '-') {
		if !strings.ContainsAny(name[:n-1], "~!@#^&|`?%") {
			return false
		}
	}
	return name != "!="
}

// lookupFuncName finds the function of a name that takes exactly these
// argument types: the one in the schema the name gives, or the first on the
// search path. From 14 a procedure is not one. A function that is not found
// is an error unless missingOK, when the result is nil.
//
// pg: src/backend/parser/parse_func.c — LookupFuncName
func (c *Catalog) lookupFuncName(names *nodes.List, argTypes []uint32, missingOK bool) (*BuiltinProc, error) {
	schemaName, name := qualifiedName(names)
	procs, err := c.procsNamed(schemaName, name)
	if err != nil {
		if missingOK {
			return nil, nil
		}
		return nil, err
	}
	for _, p := range procs {
		if !slices.Equal(p.ArgTypes, argTypes) {
			continue
		}
		// A procedure in an earlier schema hides a function of the same
		// arguments in a later one.
		if p.Kind == 'p' && c.release.funcLookupByKind {
			break
		}
		return p, nil
	}
	if missingOK {
		return nil, nil
	}
	types := make([]string, len(argTypes))
	for i, t := range argTypes {
		types[i] = c.FormatType(t, -1)
	}
	return nil, &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s(%s) does not exist",
		nameListToString(names), strings.Join(types, ", "))}
}

// validateRestrictionEstimator finds an operator's restriction estimator,
// a function (internal, oid, internal, integer) returning float8.
//
// pg: src/backend/commands/operatorcmds.c — ValidateRestrictionEstimator
func (c *Catalog) validateRestrictionEstimator(names *nodes.List) (uint32, error) {
	proc, err := c.lookupFuncName(names, []uint32{INTERNALOID, OIDOID, INTERNALOID, INT4OID}, false)
	if err != nil {
		return 0, err
	}
	if !c.mayReturn(proc, FLOAT8OID) {
		return 0, errInvalidObjectDefinition(fmt.Sprintf(
			"restriction estimator function %s must return type float8", nameListToString(names)))
	}
	return proc.OID, nil
}

// validateJoinEstimator finds an operator's join estimator, a function
// (internal, oid, internal, smallint, internal) or, in the older form,
// (internal, oid, internal, smallint), returning float8. A name with both
// is ambiguous.
//
// pg: src/backend/commands/operatorcmds.c — ValidateJoinEstimator
func (c *Catalog) validateJoinEstimator(names *nodes.List) (uint32, error) {
	args := []uint32{INTERNALOID, OIDOID, INTERNALOID, INT2OID, INTERNALOID}
	proc, err := c.lookupFuncName(names, args, true)
	if err != nil {
		return 0, err
	}
	proc2, err := c.lookupFuncName(names, args[:4], true)
	if err != nil {
		return 0, err
	}
	switch {
	case proc != nil && proc2 != nil:
		return 0, &Error{Code: CodeAmbiguousFunction, Message: fmt.Sprintf(
			"join estimator function %s has multiple matches", nameListToString(names))}
	case proc == nil && proc2 != nil:
		proc = proc2
	case proc == nil:
		// The error names the five-argument form.
		if _, err := c.lookupFuncName(names, args, false); err != nil {
			return 0, err
		}
	}
	if !c.mayReturn(proc, FLOAT8OID) {
		return 0, errInvalidObjectDefinition(fmt.Sprintf(
			"join estimator function %s must return type float8", nameListToString(names)))
	}
	return proc.OID, nil
}

// defGetQualifiedName reads an option's value as a qualified name: a bare
// or quoted name, or one with a schema.
//
// pg: src/backend/commands/define.c — defGetQualifiedName
func defGetQualifiedName(de *nodes.DefElem) (*nodes.List, error) {
	switch v := de.Arg.(type) {
	case nil:
		return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a parameter", de.Defname)}
	case *nodes.TypeName:
		return v.Names, nil
	case *nodes.List:
		return v, nil
	case *nodes.String:
		// A quoted name, for backward compatibility.
		return &nodes.List{Items: []nodes.Node{v}}, nil
	}
	return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("argument of %s must be a name", de.Defname)}
}

// defGetTypeName reads an option's value as a type name, which may be
// quoted.
//
// pg: src/backend/commands/define.c — defGetTypeName
func defGetTypeName(de *nodes.DefElem) (*nodes.TypeName, error) {
	switch v := de.Arg.(type) {
	case nil:
		return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a parameter", de.Defname)}
	case *nodes.TypeName:
		return v, nil
	case *nodes.String:
		// A quoted type name, for backward compatibility.
		return &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{v}}, Loc: nodes.NoLoc()}, nil
	}
	return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("argument of %s must be a type name", de.Defname)}
}

func (c *Catalog) alterOperatorNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	owa, ok := stmt.Object.(*nodes.ObjectWithArgs)
	if !ok {
		return nil
	}
	op, err := c.lookupOperWithArgs(owa)
	if err != nil {
		// A snapshot holds no operator; the schema it moves to is checked,
		// and an operator of its name and types there refuses the move.
		if opSchema, opName := qualifiedName(owa.Objname); c.snapshotLacks(err, opSchema) {
			if err := c.checkSetNamespace(nil, newSchema); err != nil {
				return err
			}
			if left, right, ok := c.operArgTypes(owa); ok && c.operatorGet(opName, newSchema.OID, left, right) != nil {
				return &Error{Code: CodeUniqueViolation, Message: `duplicate key value violates unique constraint "pg_operator_oprname_l_r_n_index"`}
			}
			return nil
		}
		return err
	}
	oldNS := c.operatorNamespace(op)
	if oldNS == newSchema.OID {
		return nil
	}
	// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
	if err := c.checkSetNamespace(c.schemas[oldNS], newSchema); err != nil {
		return err
	}
	// PostgreSQL makes no friendlier check for an operator than the unique
	// index on name, arguments and schema.
	// pg: src/include/catalog/pg_operator.h — pg_operator_oprname_l_r_n_index
	if c.operatorGet(op.Name, newSchema.OID, op.Left, op.Right) != nil {
		return &Error{Code: CodeUniqueViolation, Message: `duplicate key value violates unique constraint "pg_operator_oprname_l_r_n_index"`}
	}
	if op.OID < FirstNormalObjectId {
		// A built-in operator is shared by every catalog; what changes on
		// one is not kept.
		return nil
	}
	c.operatorSchemas[op.OID] = newSchema.OID
	return nil
}

// removeOperator forgets a user-defined operator, clearing the commutator and
// negator links other operators hold on it.
func (c *Catalog) removeOperator(oid uint32) {
	op := c.operByOID[oid]
	if op == nil || oid < FirstNormalObjectId {
		return
	}
	for otherOID, other := range c.operByOID {
		if otherOID < FirstNormalObjectId {
			continue
		}
		if other.Com == oid {
			other.Com = 0
		}
		if other.Negate == oid {
			other.Negate = 0
		}
	}
	delete(c.operByOID, oid)
	delete(c.operatorOwners, oid)
	delete(c.operatorSchemas, oid)
	delete(c.extensionMembers, oid)
	c.removeComments('O', oid)
	c.removeDepsOf('O', oid)
	c.removeDepsOn('O', oid)
	for key, ops := range c.operByKey {
		n := ops[:0]
		for _, item := range ops {
			if item.OID != oid {
				n = append(n, item)
			}
		}
		if len(n) == 0 {
			delete(c.operByKey, key)
			continue
		}
		c.operByKey[key] = n
	}
}

// defElemQualifiedName extracts a qualified name from a DefElem as a simple string.
// Handles both String arg and List of Strings (schema.name).
//
// (pgddl helper)
func defElemQualifiedName(de *nodes.DefElem) string {
	if de.Arg == nil {
		return ""
	}
	switch v := de.Arg.(type) {
	case *nodes.String:
		return v.Str
	case *nodes.List:
		// Take the last element as the function name.
		if len(v.Items) > 0 {
			return stringVal(v.Items[len(v.Items)-1])
		}
	case *nodes.TypeName:
		_, n := typeNameParts(v)
		return n
	}
	return fmt.Sprintf("%v", de.Arg)
}
