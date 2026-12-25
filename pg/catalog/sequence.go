package catalog

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// defElemInt64Strict parses a sequence integer option value like PostgreSQL's
// defGetInt64 (including rejecting non-integer FCONST values such as 1.5 with
// 22P02 and out-of-range integers with 22003). Returns (_, false, nil) when
// d.Arg is nil (e.g. NO MINVALUE, NO MAXVALUE, bare RESTART).
func defElemInt64Strict(d *nodes.DefElem) (int64, bool, error) {
	if d == nil || d.Arg == nil {
		return 0, false, nil
	}
	switch v := d.Arg.(type) {
	case *nodes.Integer:
		return v.Ival, true, nil
	case *nodes.Float:
		n, err := strconv.ParseInt(v.Fval, 10, 64)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return 0, false, &Error{
					Code:    CodeNumericValueOutOfRange,
					Message: fmt.Sprintf("value %q is out of range for type bigint", v.Fval),
				}
			}
			return 0, false, &Error{
				Code:    CodeInvalidTextRepresentation,
				Message: fmt.Sprintf("invalid input syntax for type bigint: %q", v.Fval),
			}
		}
		return n, true, nil
	default:
		return 0, false, &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("%s requires a numeric value", d.Defname),
		}
	}
}

// Sequence represents a PostgreSQL sequence.
type Sequence struct {
	OID         uint32
	Name        string
	Schema      *Schema
	OwnerName   string
	Persistence byte   // 'p'=permanent, 'u'=unlogged, 't'=temp (default 'p')
	TypeOID     uint32 // int2/int4/int8
	Start       int64
	Increment   int64
	MinValue    int64
	MaxValue    int64
	CacheValue  int64
	Cycle       bool
	OwnerRelOID uint32 // 0 if not owned
	OwnerAttNum int16
	Identity    bool // the owner column's identity sequence, not one OWNED BY it
}

// relation is the sequence as the one-row relation a query reads.
//
// pg: src/include/commands/sequence.h — FormData_pg_sequence_data
func (s *Sequence) relation() *Relation {
	return &Relation{OID: s.OID, Name: s.Name, Schema: s.Schema, RelKind: 'S', Columns: []*Column{
		{AttNum: 1, Name: "last_value", TypeOID: INT8OID, TypeMod: -1, NotNull: true},
		{AttNum: 2, Name: "log_cnt", TypeOID: INT8OID, TypeMod: -1, NotNull: true},
		{AttNum: 3, Name: "is_called", TypeOID: BOOLOID, TypeMod: -1, NotNull: true},
	}}
}

// sequence type bounds
var seqBounds = map[uint32][2]int64{
	INT2OID: {math.MinInt16, math.MaxInt16},
	INT4OID: {math.MinInt32, math.MaxInt32},
	INT8OID: {math.MinInt64, math.MaxInt64},
}

// DefineSequence creates a new sequence from a parsed CREATE SEQUENCE statement.
//
// pg: src/backend/commands/sequence.c — DefineSequence
func (c *Catalog) DefineSequence(stmt *nodes.CreateSeqStmt) error {
	// pg: src/backend/commands/sequence.c — DefineSequence (12-14: relpersistence)
	if !c.release.unloggedSequences && stmt.Sequence != nil && stmt.Sequence.Relpersistence == 'u' {
		return &Error{Code: CodeFeatureNotSupported, Message: "unlogged sequences are not supported"}
	}
	return c.defineSequenceWithOwner(stmt, "")
}

// defineSequenceWithOwner creates a sequence as DefineSequence does: a name
// IF NOT EXISTS finds taken skips the statement, the options are checked
// (init_params), the relation is created, and its OWNED BY is processed.
func (c *Catalog) defineSequenceWithOwner(stmt *nodes.CreateSeqStmt, ownerName string) error {
	var seqName string
	if stmt.Sequence != nil {
		seqName = stmt.Sequence.Relname
	}
	rv := stmt.Sequence
	if rv == nil {
		rv = &nodes.RangeVar{}
	}

	// pg: src/backend/commands/sequence.c — DefineSequence (if_not_exists)
	if stmt.IfNotExists {
		schema, err := c.relationCreationSchema(rv)
		if err != nil {
			return err
		}
		if _, held := relationNamespaceKind(schema, seqName); held {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", seqName))
			return nil
		}
	}

	opts, err := readSeqOptions(stmt.Options)
	if err != nil {
		return err
	}
	seq := &Sequence{}
	if err := c.initSeqParams(opts, stmt.ForIdentity, true, seq); err != nil {
		return err
	}

	schema, err := c.relationCreationSchema(rv)
	if err != nil {
		return err
	}
	// pg: src/backend/commands/sequence.c — DefineSequence (DefineRelation)
	if err := c.checkDefaultRelationTablespace(rv.Relpersistence); err != nil {
		return err
	}

	// Check name conflicts in the relation and type namespaces.
	// pg: src/backend/commands/sequence.c — DefineSequence → DefineRelation → heap_create_with_catalog
	// Relation conflicts (including composite types, which have a RelKind='c'
	// relation) return 42P07; standalone non-relation types (enums, domains,
	// ranges) fail in heap_create_with_catalog's TYPENAMENSP check with 42710.
	if _, held := relationNamespaceKind(schema, seqName); held {
		return errDuplicateTable(seqName)
	}
	// An array type its element made moves out of the way of the name, and
	// a shell is left, as a sequence has no row type to fill it.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (moveArrayTypeName)
	if _, err := c.claimTypeName(schema.OID, seqName); err != nil {
		return err
	}

	// pg: src/backend/commands/sequence.c — DefineSequence (DefineRelation → heap_create)
	if err := c.checkRelationCreatable(schema, seqName); err != nil {
		return err
	}

	if ownerName == "" {
		ownerName = c.currentOwner()
	}
	persistence := byte('p')
	if stmt.Sequence != nil && stmt.Sequence.Relpersistence != 0 {
		persistence = stmt.Sequence.Relpersistence
	}
	seq.OID = c.oidGen.Next()
	seq.Name = seqName
	seq.Schema = schema
	seq.OwnerName = ownerName
	seq.Persistence = persistence

	schema.Sequences[seqName] = seq
	c.sequenceByOID[seq.OID] = seq

	// pg: src/backend/commands/sequence.c — DefineSequence (process_owned_by)
	if opts.ownedBy != nil {
		if err := c.processOwnedBy(seq, opts.ownedBy, stmt.ForIdentity); err != nil {
			delete(schema.Sequences, seqName)
			delete(c.sequenceByOID, seq.OID)
			return err
		}
	}

	return nil
}

// seqOptions are the options of a CREATE or ALTER SEQUENCE, each as the
// statement wrote it, or nil.
type seqOptions struct {
	asType, increment, start, restart, maxValue, minValue, cache, cycle *nodes.DefElem
	// ownedBy is OWNED BY's name list, or nil when the statement has none.
	ownedBy []string
}

// readSeqOptions reads a sequence's options as init_params's loop does:
// each may be written once (42601), SEQUENCE NAME belongs to an identity
// column (42601), and an option init_params does not know is an internal
// error (XX000), as LOGGED and UNLOGGED are outside an identity column.
//
// pg: src/backend/commands/sequence.c — init_params
func readSeqOptions(options *nodes.List) (seqOptions, error) {
	var o seqOptions
	if options == nil {
		return o, nil
	}
	redundant := &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
	for _, item := range options.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		var slot **nodes.DefElem
		switch d.Defname {
		case "as":
			slot = &o.asType
		case "increment":
			slot = &o.increment
		case "start":
			slot = &o.start
		case "restart":
			slot = &o.restart
		case "maxvalue":
			slot = &o.maxValue
		case "minvalue":
			slot = &o.minValue
		case "cache":
			slot = &o.cache
		case "cycle":
			slot = &o.cycle
		case "owned_by":
			if o.ownedBy != nil {
				return o, redundant
			}
			list, _ := d.Arg.(*nodes.List)
			o.ownedBy = append([]string{}, stringListItems(list)...)
			continue
		case "sequence_name":
			return o, &Error{Code: CodeSyntaxError, Message: "invalid sequence option SEQUENCE NAME"}
		default:
			return o, &Error{Code: CodeInternalError, Message: fmt.Sprintf("option %q not recognized", d.Defname)}
		}
		if *slot != nil {
			return o, redundant
		}
		*slot = d
	}
	return o, nil
}

// initSeqParams sets seq's parameters from the options and checks them, as
// init_params does for a new sequence (isInit), which starts from the
// defaults, or for an existing one, whose stored definition seq holds. The
// catalog keeps no sequence's current value, so an ALTER that does not
// RESTART leaves it unchecked against the new bounds.
//
// pg: src/backend/commands/sequence.c — init_params
func (c *Catalog) initSeqParams(o seqOptions, forIdentity, isInit bool, seq *Sequence) error {
	// AS type. Changing the type resets a bound that was the old type's.
	var resetMax, resetMin bool
	if o.asType != nil {
		typeOID, err := c.seqTypeOID(o.asType)
		if err != nil {
			return err
		}
		if typeOID != INT2OID && typeOID != INT4OID && typeOID != INT8OID {
			if forIdentity {
				return errInvalidParameterValue("identity column type must be smallint, integer, or bigint")
			}
			return errInvalidParameterValue("sequence type must be smallint, integer, or bigint")
		}
		if old, ok := seqBounds[seq.TypeOID]; ok && !isInit {
			resetMax = seq.MaxValue == old[1]
			resetMin = seq.MinValue == old[0]
		}
		seq.TypeOID = typeOID
	} else if isInit {
		seq.TypeOID = INT8OID
	}
	bounds := seqBounds[seq.TypeOID]

	// INCREMENT BY
	if o.increment != nil {
		v, _, err := defElemInt64Strict(o.increment)
		if err != nil {
			return err
		}
		if v == 0 {
			return errInvalidParameterValue("INCREMENT must not be zero")
		}
		seq.Increment = v
	} else if isInit {
		seq.Increment = 1
	}

	// CYCLE
	if o.cycle != nil {
		seq.Cycle = defElemBool(o.cycle)
	} else if isInit {
		seq.Cycle = false
	}

	// MAXVALUE (NO MAXVALUE has no value)
	if o.maxValue != nil && o.maxValue.Arg != nil {
		v, _, err := defElemInt64Strict(o.maxValue)
		if err != nil {
			return err
		}
		seq.MaxValue = v
	} else if isInit || o.maxValue != nil || resetMax {
		if seq.Increment > 0 || resetMax {
			seq.MaxValue = bounds[1]
		} else {
			seq.MaxValue = -1
		}
	}
	if seq.TypeOID != INT8OID && (seq.MaxValue < bounds[0] || seq.MaxValue > bounds[1]) {
		return errInvalidParameterValue(fmt.Sprintf("MAXVALUE (%d) is out of range for sequence data type %s",
			seq.MaxValue, c.seqTypeName(seq.TypeOID)))
	}

	// MINVALUE (NO MINVALUE has no value)
	if o.minValue != nil && o.minValue.Arg != nil {
		v, _, err := defElemInt64Strict(o.minValue)
		if err != nil {
			return err
		}
		seq.MinValue = v
	} else if isInit || o.minValue != nil || resetMin {
		if seq.Increment < 0 || resetMin {
			seq.MinValue = bounds[0]
		} else {
			seq.MinValue = 1
		}
	}
	if seq.TypeOID != INT8OID && (seq.MinValue < bounds[0] || seq.MinValue > bounds[1]) {
		return errInvalidParameterValue(fmt.Sprintf("MINVALUE (%d) is out of range for sequence data type %s",
			seq.MinValue, c.seqTypeName(seq.TypeOID)))
	}

	if seq.MinValue >= seq.MaxValue {
		return errInvalidParameterValue(fmt.Sprintf("MINVALUE (%d) must be less than MAXVALUE (%d)",
			seq.MinValue, seq.MaxValue))
	}

	// START WITH
	if o.start != nil {
		v, _, err := defElemInt64Strict(o.start)
		if err != nil {
			return err
		}
		seq.Start = v
	} else if isInit {
		if seq.Increment > 0 {
			seq.Start = seq.MinValue
		} else {
			seq.Start = seq.MaxValue
		}
	}
	if seq.Start < seq.MinValue {
		return errInvalidParameterValue(fmt.Sprintf("START value (%d) cannot be less than MINVALUE (%d)",
			seq.Start, seq.MinValue))
	}
	if seq.Start > seq.MaxValue {
		return errInvalidParameterValue(fmt.Sprintf("START value (%d) cannot be greater than MAXVALUE (%d)",
			seq.Start, seq.MaxValue))
	}

	// RESTART [WITH]: the value the sequence goes on from, START without
	// one. A new sequence goes on from START.
	var next int64
	nextKnown := true
	switch {
	case o.restart != nil && o.restart.Arg != nil:
		v, _, err := defElemInt64Strict(o.restart)
		if err != nil {
			return err
		}
		next = v
	case o.restart != nil || isInit:
		next = seq.Start
	default:
		nextKnown = false
	}
	if nextKnown && next < seq.MinValue {
		return errInvalidParameterValue(fmt.Sprintf("RESTART value (%d) cannot be less than MINVALUE (%d)",
			next, seq.MinValue))
	}
	if nextKnown && next > seq.MaxValue {
		return errInvalidParameterValue(fmt.Sprintf("RESTART value (%d) cannot be greater than MAXVALUE (%d)",
			next, seq.MaxValue))
	}

	// CACHE
	if o.cache != nil {
		v, _, err := defElemInt64Strict(o.cache)
		if err != nil {
			return err
		}
		if v <= 0 {
			return errInvalidParameterValue(fmt.Sprintf("CACHE (%d) must be greater than zero", v))
		}
		seq.CacheValue = v
	} else if isInit {
		seq.CacheValue = 1
	}
	return nil
}

// seqTypeOID resolves an AS type as typenameTypeId does: a missing type or
// a shell is 42704, a type modifier the type takes none of 42601.
//
// pg: src/backend/parser/parse_type.c — typenameTypeId
func (c *Catalog) seqTypeOID(d *nodes.DefElem) (uint32, error) {
	tn, ok := d.Arg.(*nodes.TypeName)
	if !ok {
		// A type given as a bare name, which the grammar would have
		// written as a type: SMALLINT, INTEGER and BIGINT name pg_catalog's.
		name := defElemString(d)
		names := &nodes.List{Items: []nodes.Node{&nodes.String{Str: name}}}
		switch strings.ToLower(name) {
		case "smallint":
			names = qualifiedNameList("pg_catalog", "int2")
		case "integer", "int":
			names = qualifiedNameList("pg_catalog", "int4")
		case "bigint":
			names = qualifiedNameList("pg_catalog", "int8")
		}
		tn = &nodes.TypeName{Names: names}
	}
	// resolveTypeName drops a pg_catalog qualification and looks the name
	// up on the search path, where a type of the same name in a schema
	// ahead of pg_catalog would come first. PostgreSQL looks a qualified
	// name up in its schema alone, and the grammar writes SMALLINT, INTEGER
	// and BIGINT, as serial and identity columns name their sequence's
	// type, as pg_catalog.int2, int4 and int8: those are pg_catalog's types
	// whatever the search path holds.
	schema, name := typeNameParts(tn)
	if schema == "pg_catalog" && !tn.PctType && (tn.Typmods == nil || len(tn.Typmods.Items) == 0) && (tn.ArrayBounds == nil || len(tn.ArrayBounds.Items) == 0) {
		oid, _, err := c.lookupType(schema, name, schema+"."+name, false, -1)
		if err != nil {
			return 0, err
		}
		if t := c.typeByOID[oid]; c.refusedShell(t) {
			return 0, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", nameListToString(tn.Names))}
		}
		return oid, nil
	}
	return c.typenameTypeID(tn)
}

// AlterSequenceStmt alters an existing sequence from a parsed ALTER SEQUENCE statement.
//
// pg: src/backend/commands/sequence.c — AlterSequence
func (c *Catalog) AlterSequenceStmt(stmt *nodes.AlterSeqStmt) error {
	var schemaName, seqName string
	if stmt.Sequence != nil {
		schemaName = stmt.Sequence.Schemaname
		seqName = stmt.Sequence.Relname
	}
	// pg: src/backend/commands/sequence.c — AlterSequence (RangeVarCallbackOwnsRelation)
	if c.protectedSystemCatalog(schemaName, seqName) {
		return errSystemCatalog(seqName)
	}

	// If MissingOk is set and the sequence doesn't exist, silently succeed.
	// A name that holds another kind of relation is not missing.
	if stmt.MissingOk {
		_, err := c.findSequence(schemaName, seqName)
		if err != nil {
			if !missingObject(err) {
				return err
			}
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q does not exist, skipping", seqName))
			return nil
		}
	}

	seq, err := c.findSequence(schemaName, seqName)
	if err != nil {
		return err
	}

	// SET LOGGED and SET UNLOGGED, which the parser writes as one "logged"
	// option holding a Boolean.
	if stmt.Options != nil && len(stmt.Options.Items) == 1 {
		if d, ok := stmt.Options.Items[0].(*nodes.DefElem); ok && d.Defname == "logged" && d.Arg != nil {
			// SET LOGGED and SET UNLOGGED are ALTER TABLE subcommands,
			// which take a sequence from 15.
			// pg: src/backend/commands/tablecmds.c — ATPrepCmd, ATSimplePermissions
			if err := c.atSimplePermissions(seq.Name, 'S', nodes.AT_SetLogged); err != nil {
				return err
			}
			if seq.Persistence == 't' {
				return &Error{
					Code:    CodeWrongObjectType,
					Message: fmt.Sprintf("cannot change logged status of table %q because it is temporary", seq.Name),
				}
			}
			if defElemBool(d) {
				seq.Persistence = 'p'
			} else {
				seq.Persistence = 'u'
			}
			return nil
		}
	}

	opts, err := readSeqOptions(stmt.Options)
	if err != nil {
		return err
	}
	next := *seq
	if err := c.initSeqParams(opts, stmt.ForIdentity, false, &next); err != nil {
		return err
	}
	orig := *seq
	*seq = next
	// pg: src/backend/commands/sequence.c — AlterSequence (process_owned_by)
	if opts.ownedBy != nil {
		if err := c.processOwnedBy(seq, opts.ownedBy, stmt.ForIdentity); err != nil {
			*seq = orig
			return err
		}
	}
	return nil
}

// findSequence locates a sequence by schema (or search path) and name. A
// sequence is a relation in PostgreSQL: a name no relation holds is 42P01,
// and a name a table, view or index holds is 42809.
func (c *Catalog) findSequence(schemaName, seqName string) (*Sequence, error) {
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, errUndefinedSchema(schemaName)
		}
		return sequenceInSchema(s, seqName)
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if s == nil {
			continue
		}
		if seq := s.Sequences[seqName]; seq != nil {
			return seq, nil
		}
		if _, ok := relationNamespaceKind(s, seqName); ok {
			return nil, errWrongObjectType(seqName, "a sequence")
		}
	}
	return nil, errUndefinedTable(seqName)
}

// sequenceInSchema finds a sequence in one schema, or says why the name is
// not one.
func sequenceInSchema(s *Schema, name string) (*Sequence, error) {
	if seq := s.Sequences[name]; seq != nil {
		return seq, nil
	}
	if _, ok := relationNamespaceKind(s, name); ok {
		return nil, errWrongObjectType(name, "a sequence")
	}
	return nil, errUndefinedTable(name)
}

// findIdentitySequence returns the identity sequence of rel's column
// attNum. An identity column whose sequence another schema's table took
// (linkIdentitySequence) has none, which getIdentitySequence reports with
// an elog.
//
// pg: src/backend/catalog/pg_depend.c — getIdentitySequence
func (c *Catalog) findIdentitySequence(rel *Relation, attNum int16) (*Sequence, error) {
	if err := c.checkOneOwnedSequence(rel, attNum); err != nil {
		return nil, err
	}
	if seq := c.identitySequenceOf(rel, attNum); seq != nil {
		return seq, nil
	}
	return nil, &Error{Code: CodeInternalError, Message: "no owned sequence found"}
}

// sequenceRowType returns, before 14, the sequence whose row type a type
// name of schemaName and name finds where no type is found first: in the
// schema named, or the first schema of the search path holding either.
//
// pg: src/backend/parser/parse_type.c — LookupTypeNameExtended
func (c *Catalog) sequenceRowType(schemaName, name string) *Sequence {
	if !c.release.sequenceRowTypes {
		return nil
	}
	if schemaName != "" {
		if s := c.schemaByName[schemaName]; s != nil && c.namedType(s.OID, name) == nil {
			return s.Sequences[name]
		}
		return nil
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		if c.namedType(nsOID, name) != nil {
			return nil
		}
		if s := c.schemas[nsOID]; s != nil && s.Sequences[name] != nil {
			return s.Sequences[name]
		}
	}
	return nil
}

// sequenceRowTypeIn reports, before 14, whether a sequence of schema nsOID
// holds name for its row type.
func (c *Catalog) sequenceRowTypeIn(nsOID uint32, name string) bool {
	s := c.schemas[nsOID]
	return c.release.sequenceRowTypes && s != nil && s.Sequences[name] != nil
}

// errSequenceRowType refuses ALTER TYPE of a sequence's row type, which
// follows its sequence, and ALTER DOMAIN of it, which is no domain.
//
// pg: src/backend/commands/typecmds.c — RenameType, AlterTypeOwner, AlterTypeNamespace
func errSequenceRowType(name string, objType nodes.ObjectType) error {
	if objType == nodes.OBJECT_DOMAIN {
		return errWrongObjectType(name, "a domain")
	}
	return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s is a table's row type\nHint: Use ALTER TABLE instead.", name)}
}

// checkOneOwnedSequence refuses, before 13, to find the identity sequence of
// rel's column attNum when another sequence is OWNED BY the column too:
// getOwnedSequence takes every sequence the column owns and cannot choose.
//
// pg: src/backend/catalog/pg_depend.c:880 (REL_12_22) — getOwnedSequence
func (c *Catalog) checkOneOwnedSequence(rel *Relation, attNum int16) error {
	if c.release.identitySequenceByDependency {
		return nil
	}
	owned := 0
	for _, seq := range c.sequenceByOID {
		if seq.OwnerRelOID == rel.OID && seq.OwnerAttNum == attNum {
			owned++
		}
	}
	if owned > 1 {
		return &Error{Code: CodeInternalError, Message: "more than one owned sequence found"}
	}
	return nil
}

// identitySequenceOf returns the identity sequence of rel's column attNum,
// or nil. Another sequence may be OWNED BY the same column.
func (c *Catalog) identitySequenceOf(rel *Relation, attNum int16) *Sequence {
	for _, seq := range c.sequenceByOID {
		if seq.Identity && seq.OwnerRelOID == rel.OID && seq.OwnerAttNum == attNum {
			return seq
		}
	}
	return nil
}

// removeSequence removes a sequence from the catalog.
func (c *Catalog) removeSequence(schema *Schema, seq *Sequence) {
	delete(schema.Sequences, seq.Name)
	delete(c.sequenceByOID, seq.OID)
	delete(c.extensionMembers, seq.OID)
	c.removeGrantsForObject('s', seq.OID)
	c.removeComments('s', seq.OID)
	c.removeDepsOf('s', seq.OID)
	c.removeDepsOn('s', seq.OID)
}

// seqTypeName returns the display name for a sequence type OID.
// (pgddl helper — PG uses format_type_be)
func (c *Catalog) seqTypeName(typeOID uint32) string {
	switch typeOID {
	case INT2OID:
		return "smallint"
	case INT4OID:
		return "integer"
	default:
		return "bigint"
	}
}

// processOwnedBy links seq to the column an OWNED BY names, or unlinks it
// for OWNED BY NONE, as process_owned_by does. Only an identity column's own
// statements (forIdentity) change an identity sequence's link (0A000).
//
// pg: src/backend/commands/sequence.c — process_owned_by
func (c *Catalog) processOwnedBy(seq *Sequence, ownedBy []string, forIdentity bool) error {
	rel, attnum, err := c.ownedByColumn(seq, ownedBy)
	if err != nil {
		return err
	}

	if !forIdentity && seq.Identity {
		table := ""
		if owner := c.relationByOID[seq.OwnerRelOID]; owner != nil {
			table = owner.Name
		}
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
			"cannot change ownership of identity sequence\nDetail: Sequence %q is linked to table %q.", seq.Name, table)}
	}

	c.removeDepsOf('s', seq.OID)
	seq.OwnerRelOID = 0
	seq.OwnerAttNum = 0
	// A relation PostgreSQL defines is not one the catalog keeps, and a
	// sequence linked to one is left unlinked here.
	if rel != nil && c.relationByOID[rel.OID] == rel {
		seq.OwnerRelOID = rel.OID
		seq.OwnerAttNum = attnum
		c.recordDependency('s', seq.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
	}
	return nil
}

// ownedByColumn finds the column an OWNED BY names for seq, or nil for
// OWNED BY NONE, checking it as process_owned_by does. The relation is
// opened as relation_openrv opens it, through the search path when
// unqualified, and must be a table, foreign table, view or partitioned
// table (42809), with the sequence's owner and in its schema (55000); the
// column may be a system column.
//
// pg: src/backend/commands/sequence.c — process_owned_by
func (c *Catalog) ownedByColumn(seq *Sequence, ownedBy []string) (*Relation, int16, error) {
	if len(ownedBy) <= 1 {
		if len(ownedBy) == 0 || ownedBy[0] != "none" {
			return nil, 0, &Error{Code: CodeSyntaxError,
				Message: "invalid OWNED BY option\nHint: Specify OWNED BY table.column or OWNED BY NONE."}
		}
		return nil, 0, nil
	}
	attName := ownedBy[len(ownedBy)-1]
	rel, err := c.openOwnedByRelation(ownedBy[:len(ownedBy)-1])
	if err != nil {
		return nil, 0, err
	}
	switch rel.RelKind {
	case 'r', 'f', 'v', 'p':
	default:
		return nil, 0, &Error{Code: CodeWrongObjectType,
			Message: fmt.Sprintf("sequence cannot be owned by relation %q", rel.Name)}
	}
	if seq.OwnerName != "" && rel.OwnerName != "" && seq.OwnerName != rel.OwnerName {
		return nil, 0, &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: "sequence must have same owner as table it is linked to"}
	}
	if seq.Schema == nil || rel.Schema == nil || seq.Schema.Name != rel.Schema.Name {
		return nil, 0, &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: "sequence must be in same schema as table it is linked to"}
	}
	// pg: src/backend/utils/cache/lsyscache.c — get_attnum (system columns too)
	for _, col := range rel.Columns {
		if col.Name == attName {
			return rel, col.AttNum, nil
		}
	}
	if attnum := systemColumnAttNum(rel, attName); attnum != 0 {
		return rel, attnum, nil
	}
	return nil, 0, &Error{Code: CodeUndefinedColumn,
		Message: fmt.Sprintf("column %q of relation %q does not exist", attName, rel.Name)}
}

// openOwnedByRelation finds the relation of any kind an OWNED BY's name
// list less its column names, as makeRangeVarFromNameList and
// relation_openrv do. An index or a sequence comes back as a relation of its
// kind.
//
// pg: src/backend/catalog/namespace.c — makeRangeVarFromNameList, RangeVarGetRelidExtended
func (c *Catalog) openOwnedByRelation(names []string) (*Relation, error) {
	var schemaName, relName string
	switch len(names) {
	case 1:
		relName = names[0]
	case 2:
		schemaName, relName = names[0], names[1]
	case 3:
		// The database part names this database: checkDatabaseQualifiers
		// refused another's.
		schemaName, relName = names[1], names[2]
	default:
		return nil, &Error{Code: CodeSyntaxError,
			Message: fmt.Sprintf("improper relation name (too many dotted names): %s", strings.Join(names, "."))}
	}
	if sys := c.systemRelationNamed(schemaName, relName); sys != nil {
		return sys, nil
	}
	if schemaName == "" {
		if schemaName = c.relationSchema("", relName); schemaName == "" {
			return nil, errUndefinedTable(relName)
		}
	}
	s := c.schemaByName[schemaName]
	if s == nil {
		return nil, errUndefinedSchema(schemaName)
	}
	if rel := s.Relations[relName]; rel != nil {
		return rel, nil
	}
	if s.Indexes[relName] != nil {
		return &Relation{Name: relName, Schema: s, RelKind: 'i'}, nil
	}
	if seq := s.Sequences[relName]; seq != nil {
		return seq.relation(), nil
	}
	return nil, &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation \"%s.%s\" does not exist", schemaName, relName)}
}

type identitySequenceSpec struct {
	// schemaName is the schema the sequence is created in: the one its
	// SEQUENCE NAME gives, unresolved, or the table's.
	schemaName   string
	name         string
	options      *nodes.List
	explicitName bool
	// sequenceNames is the name SEQUENCE NAME writes, as written.
	sequenceNames []string
	// logged is "logged" or "unlogged" when the options set the sequence's
	// persistence.
	logged string
}

// createIdentitySequence creates the sequence of an identity column of the
// table relName in tableSchema, whose persistence is tablePersistence.
//
// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts
func (c *Catalog) createIdentitySequence(tableSchema *Schema, relName, colName, ownerName string, colTypeOID uint32, seqOptions *nodes.List, tablePersistence byte) (*Sequence, *nodes.RangeVar, bool, error) {
	seqTypeOID, err := identitySequenceTypeOID(colTypeOID)
	if err != nil {
		return nil, nil, false, err
	}

	spec, err := c.identitySequenceSpec(tableSchema, relName, colName, seqOptions)
	if err != nil {
		return nil, nil, false, err
	}
	// The sequence is created with a serial's persistence, or the one
	// LOGGED or UNLOGGED gives a table that is not temporary.
	persistence := c.serialSequencePersistence(tablePersistence)
	if c.release.unloggedSequences {
		if spec.logged != "" {
			if persistence == 't' {
				return nil, nil, false, &Error{Code: CodeInvalidTableDefinition,
					Message: "cannot set logged status of a temporary sequence"}
			}
			persistence = 'p'
			if spec.logged == "unlogged" {
				persistence = 'u'
			}
		}
	}

	createOptions := prependSequenceTypeOption(seqTypeOID, spec.options)
	stmt := &nodes.CreateSeqStmt{
		Sequence:    &nodes.RangeVar{Schemaname: spec.schemaName, Relname: spec.name, Relpersistence: persistence},
		Options:     createOptions,
		ForIdentity: true,
	}
	if err := c.defineSequenceWithOwner(stmt, ownerName); err != nil {
		return nil, nil, false, err
	}
	seqSchema, err := c.creationSchema(spec.schemaName)
	if err != nil {
		return nil, nil, false, err
	}
	seq := seqSchema.Sequences[spec.name]

	// The sequence is marked owned by the column of the table its own schema
	// holds under the table's name, so a sequence another schema holds finds
	// no table there, or another table, which must take the link as OWNED BY
	// requires. PostgreSQL links the sequence, as an identity sequence, to
	// that table's column, and the identity column is left with none: the
	// sequence goes with the other table, and DROP IDENTITY finds no
	// sequence (linkIdentitySequence leaves it so).
	// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts (altseqstmt)
	// pg: src/backend/commands/sequence.c — process_owned_by
	if seqSchema.OID != tableSchema.OID {
		owner, attnum, err := c.ownedByColumn(seq, []string{seqSchema.Name, relName, colName})
		if err != nil {
			c.removeSequence(seqSchema, seq)
			return nil, nil, false, err
		}
		if owner != nil && c.relationByOID[owner.OID] == owner {
			seq.OwnerRelOID = owner.OID
			seq.OwnerAttNum = attnum
			c.recordDependency('s', seq.OID, 0, 'r', owner.OID, int32(attnum), DepAuto)
		}
	}

	seq.Identity = true
	return seq, stmt.Sequence, spec.explicitName, nil
}

// serialSequencePersistence is the persistence the CREATE SEQUENCE of a
// serial or identity column of a table of persistence p names, before any
// LOGGED or UNLOGGED option: from 15 the table's; before, permanent, as
// makeRangeVar makes it, and temporary only when the sequence is created in
// the temporary schema.
//
// pg: src/backend/parser/parse_utilcmd.c:469 (REL_15_20) — generateSerialExtraStmts (seqpersistence)
// pg: src/backend/parser/parse_utilcmd.c:454 (REL_14_25) — generateSerialExtraStmts (makeRangeVar)
func (c *Catalog) serialSequencePersistence(p byte) byte {
	if c.release.unloggedSequences && p != 0 {
		return p
	}
	return 'p'
}

// linkIdentitySequence links seq, which createIdentitySequence made for
// rel's column attNum, to that column, as the OWNED BY that
// generateSerialExtraStmts writes with the sequence's schema does. A
// sequence another schema holds was linked to the column of that schema's
// table of rel's name instead, and stays so.
//
// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts (altseqstmt)
func (c *Catalog) linkIdentitySequence(seq *Sequence, rel *Relation, attNum int16) {
	if seq.Schema == nil || rel.Schema == nil || seq.Schema.OID != rel.Schema.OID {
		return
	}
	seq.OwnerRelOID = rel.OID
	seq.OwnerAttNum = attNum
	c.recordDependency('s', seq.OID, 0, 'r', rel.OID, int32(attNum), DepAuto)
}

func (c *Catalog) identitySequenceSpec(tableSchema *Schema, relName, colName string, seqOptions *nodes.List) (identitySequenceSpec, error) {
	spec, err := readIdentitySequenceOptions(seqOptions)
	if err != nil {
		return identitySequenceSpec{}, err
	}
	if !spec.explicitName {
		spec.name = fmt.Sprintf("%s_%s_seq", relName, colName)
	}
	if spec.schemaName == "" {
		spec.schemaName = tableSchema.Name
	}
	return spec, nil
}

// readIdentitySequenceOptions reads an identity column's sequence options
// as generateSerialExtraStmts does, at parse analysis: SEQUENCE NAME and
// LOGGED or UNLOGGED may each be written once, and the name is a relation
// name of at most three parts, whose catalog part is dropped. The spec it
// returns names no schema or sequence the options do not.
//
// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts
// pg: src/backend/catalog/namespace.c — makeRangeVarFromNameList
func readIdentitySequenceOptions(seqOptions *nodes.List) (identitySequenceSpec, error) {
	var spec identitySequenceSpec
	if seqOptions == nil {
		return spec, nil
	}

	filtered := make([]nodes.Node, 0, len(seqOptions.Items))
	for _, item := range seqOptions.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			filtered = append(filtered, item)
			continue
		}
		switch d.Defname {
		case "sequence_name":
			if spec.explicitName {
				return identitySequenceSpec{}, &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
			}
			parts, ok := d.Arg.(*nodes.List)
			if !ok {
				return identitySequenceSpec{}, &Error{Code: CodeSyntaxError, Message: "invalid sequence name option"}
			}
			names := stringListItems(parts)
			if len(names) == 0 {
				return identitySequenceSpec{}, &Error{Code: CodeSyntaxError, Message: "invalid sequence name option"}
			}
			spec.explicitName = true
			spec.sequenceNames = names
			spec.name = names[len(names)-1]
			if len(names) >= 2 {
				spec.schemaName = names[len(names)-2]
			}
		case "logged", "unlogged":
			// They set the sequence's persistence, not an option of it.
			if spec.logged != "" {
				return identitySequenceSpec{}, &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
			}
			spec.logged = d.Defname
			continue
		default:
			filtered = append(filtered, item)
		}
	}
	if len(filtered) > 0 {
		spec.options = &nodes.List{Items: filtered}
	}
	// The name is read after every option.
	if len(spec.sequenceNames) > 3 {
		return identitySequenceSpec{}, &Error{Code: CodeSyntaxError,
			Message: "improper relation name (too many dotted names): " + strings.Join(spec.sequenceNames, ".")}
	}
	return spec, nil
}

// identityNamesSequence reports whether an identity column's sequence
// options name its sequence (SEQUENCE NAME).
func identityNamesSequence(seqOptions *nodes.List) bool {
	if seqOptions == nil {
		return false
	}
	for _, item := range seqOptions.Items {
		if d, ok := item.(*nodes.DefElem); ok && d.Defname == "sequence_name" {
			return true
		}
	}
	return false
}

func identitySequenceTypeOID(colTypeOID uint32) (uint32, error) {
	switch colTypeOID {
	case INT2OID, INT4OID, INT8OID:
		return colTypeOID, nil
	default:
		return 0, errInvalidParameterValue("identity column type must be smallint, integer, or bigint")
	}
}

// likeSequenceOptions are the options that make a sequence of seq's parameters
// but its type: CACHE, CYCLE, INCREMENT, MAXVALUE, MINVALUE and START.
//
// pg: src/backend/commands/sequence.c — sequence_options
func likeSequenceOptions(seq *Sequence) *nodes.List {
	num := func(name string, v int64) nodes.Node {
		return &nodes.DefElem{Defname: name, Arg: &nodes.Float{Fval: strconv.FormatInt(v, 10)}, Loc: nodes.NoLoc()}
	}
	return &nodes.List{Items: []nodes.Node{
		num("cache", seq.CacheValue),
		&nodes.DefElem{Defname: "cycle", Arg: &nodes.Boolean{Boolval: seq.Cycle}, Loc: nodes.NoLoc()},
		num("increment", seq.Increment),
		num("maxvalue", seq.MaxValue),
		num("minvalue", seq.MinValue),
		num("start", seq.Start),
	}}
}

// prependSequenceTypeOption puts AS the integer type typeOID ahead of a
// serial or identity column's sequence options, as generateSerialExtraStmts
// does with makeTypeNameFromOid.
func prependSequenceTypeOption(typeOID uint32, options *nodes.List) *nodes.List {
	typeName := "int8"
	switch typeOID {
	case INT2OID:
		typeName = "int2"
	case INT4OID:
		typeName = "int4"
	}
	items := []nodes.Node{&nodes.DefElem{
		Defname: "as",
		Arg:     &nodes.TypeName{Names: qualifiedNameList("pg_catalog", typeName)},
		Loc:     nodes.NoLoc(),
	}}
	if options != nil {
		items = append(items, options.Items...)
	}
	return &nodes.List{Items: items}
}

func identitySequenceDefault(tableSchema, seqSchema *Schema, seqName string, explicitName bool) string {
	target := seqName
	if explicitName || seqSchema.Name != tableSchema.Name {
		target = fmt.Sprintf("%s.%s", seqSchema.Name, seqName)
	}
	return fmt.Sprintf("nextval('%s'::regclass)", target)
}

// relKindDescription returns a human-readable description of a relation kind.
// (pgddl helper)
func relKindDescription(relkind byte) string {
	switch relkind {
	case 'r':
		return "table"
	case 'v':
		return "view"
	case 'm':
		return "materialized view"
	case 'c':
		return "composite type"
	case 'S':
		return "sequence"
	case 'f':
		return "foreign table"
	case 'p':
		return "partitioned table"
	case 'i':
		return "index"
	case 'I':
		return "partitioned index"
	default:
		return fmt.Sprintf("unknown (%c)", relkind)
	}
}

// createSequenceInternal creates an implicit sequence for SERIAL columns.
func (c *Catalog) createSequenceInternal(schema *Schema, name string, typeOID uint32) *Sequence {
	bounds := seqBounds[typeOID]
	seqOID := c.oidGen.Next()
	seq := &Sequence{
		OID:        seqOID,
		Name:       name,
		Schema:     schema,
		OwnerName:  c.currentOwner(),
		TypeOID:    typeOID,
		Start:      1,
		Increment:  1,
		MinValue:   1,
		MaxValue:   bounds[1],
		CacheValue: 1,
	}
	if c.isTempSchema(schema) {
		seq.Persistence = 't'
	}
	schema.Sequences[name] = seq
	c.sequenceByOID[seqOID] = seq
	return seq
}

// SequencesOf returns all sequences in the given schema.
func (c *Catalog) SequencesOf(schemaName string) []*Sequence {
	s := c.schemaByName[schemaName]
	if s == nil {
		return nil
	}
	result := make([]*Sequence, 0, len(s.Sequences))
	for _, seq := range s.Sequences {
		result = append(result, seq)
	}
	return result
}
