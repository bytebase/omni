package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/pg/ast"
)

// columnDefinitionContext is what parse analysis reads of the statement a
// column definition stands in, from its CreateStmtContext.
type columnDefinitionContext struct {
	relName     string // the table's name, as the messages give it
	partitioned bool   // a partitioned table, whose not-null constraints cannot be NO INHERIT
	ofType      bool   // CREATE TABLE ... OF a type
	partition   bool   // CREATE TABLE ... PARTITION OF a table
}

// transformColumnDefinition refuses what PostgreSQL's parse analysis
// refuses of a column definition of CREATE TABLE or ALTER TABLE ADD COLUMN,
// in its order, and returns the width of the serial the column declares (2,
// 4 or 8), or 0.
//
// A type is a serial when it is written as one unqualified name, so
// pg_catalog.serial is a type that does not exist; serial[] is refused, and
// so is serial(n), the integer type taking no modifier. Any other type is
// looked up, and a shell refused, before a constraint is read. A serial appends a
// DEFAULT drawing on its sequence to the constraints the column writes, so a
// DEFAULT or IDENTITY of its own conflicts with it, and makes the column NOT
// NULL: from PostgreSQL 18 a NULL anywhere beside it conflicts, before 18 a
// NULL ahead of the NOT NULL the serial appends after its default. Then each
// constraint is read in order: NULL and NOT NULL conflict, a second DEFAULT,
// IDENTITY or generation expression is refused, and so are a DEFAULT and an
// IDENTITY, a DEFAULT and a generation expression, or an IDENTITY and a
// generation expression on one column. An IDENTITY makes the column NOT
// NULL, and from 18 so does a PRIMARY KEY, which then conflicts with a NULL
// before or after it. A typed table takes no IDENTITY or generation
// expression, and a partition no IDENTITY, nor before 16 a generation
// expression.
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition, transformConstraintAttrs
// pg: src/backend/parser/parse_type.c — typenameTypeMod
func (c *Catalog) transformColumnDefinition(cd *nodes.ColumnDef, cxt columnDefinitionContext) (byte, error) {
	serial := isSerialType(cd.TypeName)
	if serial != 0 {
		if cd.TypeName.ArrayBounds != nil && len(cd.TypeName.ArrayBounds.Items) > 0 {
			return 0, &Error{Code: CodeFeatureNotSupported, Message: "array of serial is not implemented"}
		}
		if cd.TypeName.Typmods != nil && len(cd.TypeName.Typmods.Items) > 0 {
			return 0, &Error{Code: CodeSyntaxError,
				Message: fmt.Sprintf("type modifier is not allowed for type %q", serialTypeName(serial))}
		}
	} else if cd.TypeName != nil {
		// transformColumnType looks the type up, refusing a shell, before
		// any constraint is read.
		// pg: src/backend/parser/parse_utilcmd.c — transformColumnType
		if _, err := c.typenameTypeID(cd.TypeName); err != nil {
			return 0, err
		}
	}

	var constraints []*nodes.Constraint
	if cd.Constraints != nil {
		for _, item := range cd.Constraints.Items {
			if con, ok := item.(*nodes.Constraint); ok {
				constraints = append(constraints, con)
			}
		}
	}
	notNullConstraints := c.release.notNullConstraints
	needNotNull, disallowNoInherit := false, false
	if serial != 0 {
		// The serial's DEFAULT, and before 18 its NOT NULL, follow the
		// constraints the column writes.
		constraints = append(constraints, &nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, Loc: nodes.NoLoc()})
		if notNullConstraints {
			needNotNull, disallowNoInherit = true, true
		} else {
			constraints = append(constraints, &nodes.Constraint{Contype: nodes.CONSTR_NOTNULL, Loc: nodes.NoLoc()})
		}
	}
	if err := checkConstraintAttrs(constraints); err != nil {
		return 0, err
	}
	if notNullConstraints {
		for _, con := range constraints {
			if con.Contype == nodes.CONSTR_IDENTITY || con.Contype == nodes.CONSTR_PRIMARY {
				disallowNoInherit = true
			}
		}
	}

	refuse := func(format string) error {
		return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf(format, cd.Colname, cxt.relName)}
	}
	const conflictingNull = "conflicting NULL/NOT NULL declarations for column %q of table %q"
	isNotNull := cd.IsNotNull
	var sawNullable, sawDefault, sawIdentity, sawGenerated bool
	// The first NOT NULL the column writes, and the name it takes: its own,
	// or the first a later one gives.
	var notNull *nodes.Constraint
	var notNullName string
	for _, con := range constraints {
		switch con.Contype {
		case nodes.CONSTR_NULL:
			if sawNullable && isNotNull || needNotNull {
				return 0, refuse(conflictingNull)
			}
			isNotNull, sawNullable = false, true
		case nodes.CONSTR_NOTNULL:
			if notNullConstraints && cxt.partitioned && con.IsNoInherit {
				return 0, errPartitionedNoInheritNotNull()
			}
			if sawNullable && !isNotNull {
				return 0, refuse(conflictingNull)
			}
			if !notNullConstraints {
				isNotNull, sawNullable = true, true
				break
			}
			conflictingNoInherit := &Error{Code: CodeSyntaxError,
				Message: fmt.Sprintf("conflicting NO INHERIT declarations for not-null constraints on column %q", cd.Colname)}
			if disallowNoInherit && con.IsNoInherit {
				return 0, conflictingNoInherit
			}
			if !isNotNull {
				isNotNull, sawNullable, needNotNull = true, true, false
				notNull, notNullName = con, con.Conname
			} else if notNull != nil {
				if con.Conname != "" && notNullName != "" && con.Conname != notNullName {
					// An elog, which carries no SQLSTATE of its own.
					return 0, &Error{Code: CodeInternalError,
						Message: fmt.Sprintf("conflicting not-null constraint names %q and %q", notNullName, con.Conname)}
				}
				if con.IsNoInherit != notNull.IsNoInherit {
					return 0, conflictingNoInherit
				}
				if notNullName == "" {
					notNullName = con.Conname
				}
			}
		case nodes.CONSTR_DEFAULT:
			if sawDefault {
				return 0, refuse("multiple default values specified for column %q of table %q")
			}
			sawDefault = true
		case nodes.CONSTR_IDENTITY:
			if cxt.ofType {
				return 0, &Error{Code: CodeFeatureNotSupported, Message: "identity columns are not supported on typed tables"}
			}
			if cxt.partition {
				return 0, &Error{Code: CodeFeatureNotSupported, Message: "identity columns are not supported on partitions"}
			}
			if sawIdentity {
				return 0, refuse("multiple identity specifications for column %q of table %q")
			}
			// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts
			if _, err := readIdentitySequenceOptions(con.Options); err != nil {
				return 0, err
			}
			sawIdentity = true
			if notNullConstraints {
				if !sawNullable {
					needNotNull = true
				} else if !isNotNull {
					return 0, refuse(conflictingNull)
				}
				break
			}
			if sawNullable && !isNotNull {
				return 0, refuse(conflictingNull)
			}
			isNotNull, sawNullable = true, true
		case nodes.CONSTR_GENERATED:
			if cxt.ofType {
				return 0, &Error{Code: CodeFeatureNotSupported, Message: "generated columns are not supported on typed tables"}
			}
			if cxt.partition && !c.release.partitionGenerationExpressions {
				return 0, &Error{Code: CodeFeatureNotSupported, Message: "generated columns are not supported on partitions"}
			}
			if sawGenerated {
				return 0, refuse("multiple generation clauses specified for column %q of table %q")
			}
			sawGenerated = true
		case nodes.CONSTR_PRIMARY:
			if notNullConstraints {
				if sawNullable && !isNotNull {
					return 0, refuse(conflictingNull)
				}
				needNotNull = true
			}
		}
		switch {
		case sawDefault && sawIdentity:
			return 0, refuse("both default and identity specified for column %q of table %q")
		case sawDefault && sawGenerated:
			return 0, refuse("both default and generation expression specified for column %q of table %q")
		case sawIdentity && sawGenerated:
			return 0, refuse("both identity and generation expression specified for column %q of table %q")
		}
	}
	return serial, nil
}

// checkConstraintAttrs refuses a DEFERRABLE, INITIALLY, ENFORCED or NOT
// ENFORCED clause of a column's constraints that follows no constraint
// taking it, or repeats one, as transformConstraintAttrs does before the
// constraints are read.
//
// pg: src/backend/parser/parse_utilcmd.c — transformConstraintAttrs
func checkConstraintAttrs(constraints []*nodes.Constraint) error {
	var deferrable, enforceable *ConstraintDef
	var sawDeferrability, sawInitially, sawEnforced bool
	for _, con := range constraints {
		switch con.Contype {
		case nodes.CONSTR_ATTR_DEFERRABLE, nodes.CONSTR_ATTR_NOT_DEFERRABLE, nodes.CONSTR_ATTR_DEFERRED, nodes.CONSTR_ATTR_IMMEDIATE:
			if err := applyConstraintAttr(deferrable, con.Contype, &sawDeferrability, &sawInitially); err != nil {
				return err
			}
		case nodes.CONSTR_ATTR_ENFORCED, nodes.CONSTR_ATTR_NOT_ENFORCED:
			if err := applyEnforcedAttr(enforceable, con.Contype, &sawEnforced); err != nil {
				return err
			}
		default:
			deferrable, enforceable = nil, nil
			sawDeferrability, sawInitially, sawEnforced = false, false, false
			switch con.Contype {
			case nodes.CONSTR_PRIMARY, nodes.CONSTR_UNIQUE, nodes.CONSTR_EXCLUSION:
				deferrable = &ConstraintDef{}
			case nodes.CONSTR_FOREIGN:
				deferrable, enforceable = &ConstraintDef{}, &ConstraintDef{}
			case nodes.CONSTR_CHECK:
				enforceable = &ConstraintDef{}
			}
		}
	}
	return nil
}

// serialTypeName is the name format_type_be gives the integer type a serial
// of the width stands for.
func serialTypeName(width byte) string {
	switch width {
	case 2:
		return "smallint"
	case 4:
		return "integer"
	default:
		return "bigint"
	}
}

// serialType is the integer type a serial of the width stands for, which its
// column and its sequence take: its OID and its catalog name.
func serialType(width byte) (uint32, string) {
	switch width {
	case 2:
		return INT2OID, "int2"
	case 4:
		return INT4OID, "int4"
	default:
		return INT8OID, "int8"
	}
}

// transformAddColumn transforms an ADD COLUMN as transformAlterTableStmt does
// before the column is added: it refuses what transformColumnDefinition
// refuses of the definition and, for a serial, creates the sequence
// generateSerialExtraStmts names (CREATE SEQUENCE runs before the column is
// added), returning the subcommand with the column of the serial's integer
// type, its default drawing on the sequence and NOT NULL, as rel and its
// descendants add it. The sequence it returns is owned by the column once
// the subcommand has run (ALTER SEQUENCE ... OWNED BY runs after it).
//
// From PostgreSQL 13 a column of the name is found first: ADD COLUMN refuses
// it, or skips it with IF NOT EXISTS, untransformed. Before, every subcommand
// is transformed first, so an IF NOT EXISTS that skips the column still
// creates the sequence, which the column of the name then owns.
//
// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt, generateSerialExtraStmts
// pg: src/backend/commands/tablecmds.c — ATExecAddColumn, ATParseTransformCmd
func (c *Catalog) transformAddColumn(schema *Schema, rel *Relation, atc *nodes.AlterTableCmd) (*nodes.AlterTableCmd, *Sequence, error) {
	cd, ok := atc.Def.(*nodes.ColumnDef)
	if !ok {
		return atc, nil, nil
	}
	if _, exists := rel.colByName[cd.Colname]; exists && c.release.addColumnTransformedAtRun {
		return atc, nil, nil
	}
	serial, err := c.transformColumnDefinition(cd, columnDefinitionContext{relName: rel.Name, partitioned: rel.RelKind == 'p'})
	if err != nil || serial == 0 {
		return atc, nil, err
	}

	typeOID, typeName := serialType(serial)
	seqName := c.chooseRelationName(schema, rel.Name, cd.Colname, "seq")
	persistence := rel.Persistence
	if persistence == 0 {
		persistence = 'p'
	}
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Schemaname: schema.Name, Relname: seqName, Relpersistence: persistence, Loc: nodes.NoLoc()},
		Options:  prependSequenceTypeOption(typeOID, nil),
	}
	if err := c.defineSequenceWithOwner(seqStmt, rel.OwnerName); err != nil {
		return nil, nil, err
	}
	seq := schema.Sequences[seqName]

	// The column takes the integer type, a DEFAULT nextval('schema.seq')
	// and a NOT NULL after the constraints it writes. Only the type's name
	// changes: a SETOF stays for ADD COLUMN to judge.
	def := *cd
	tn := *cd.TypeName
	tn.Names = qualifiedNameList("pg_catalog", typeName)
	def.TypeName = &tn
	var items []nodes.Node
	if cd.Constraints != nil {
		items = append(items, cd.Constraints.Items...)
	}
	nextval := &nodes.FuncCall{
		Funcname: qualifiedNameList("pg_catalog", "nextval"),
		Args: &nodes.List{Items: []nodes.Node{&nodes.TypeCast{
			Arg:      &nodes.A_Const{Val: &nodes.String{Str: quoteIdentifier(schema.Name) + "." + quoteIdentifier(seqName)}, Loc: nodes.NoLoc()},
			TypeName: &nodes.TypeName{Names: qualifiedNameList("pg_catalog", "regclass"), Loc: nodes.NoLoc()},
			Loc:      nodes.NoLoc(),
		}}},
		Loc: nodes.NoLoc(),
	}
	items = append(items,
		&nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, RawExpr: nextval, Loc: nodes.NoLoc()},
		&nodes.Constraint{Contype: nodes.CONSTR_NOTNULL, Loc: nodes.NoLoc()})
	def.Constraints = &nodes.List{Items: items}
	transformed := *atc
	transformed.Def = &def
	return &transformed, seq, nil
}

// ownSerialSequence makes the sequence of a serial ADD COLUMN created owned
// by the column of rel the subcommand named, as the ALTER SEQUENCE ...
// OWNED BY that follows the subcommand does. It refuses a relation that is
// not a table, foreign table, view or partitioned table: ALTER TYPE ... ADD
// ATTRIBUTE of a serial adds the attribute, and then fails here.
//
// pg: src/backend/commands/sequence.c — process_owned_by
func (c *Catalog) ownSerialSequence(seq *Sequence, rel *Relation, colName string) error {
	switch rel.RelKind {
	case 'r', 'f', 'v', 'p':
	default:
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("sequence cannot be owned by relation %q", rel.Name)}
	}
	idx, ok := rel.colByName[colName]
	if !ok || c.sequenceByOID[seq.OID] == nil {
		return nil
	}
	attnum := rel.Columns[idx].AttNum
	seq.OwnerRelOID = rel.OID
	seq.OwnerAttNum = attnum
	c.recordDependency('s', seq.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
	return nil
}

// qualifiedNameList is the name list of a qualified name.
func qualifiedNameList(parts ...string) *nodes.List {
	items := make([]nodes.Node, len(parts))
	for i, part := range parts {
		items[i] = &nodes.String{Str: part}
	}
	return &nodes.List{Items: items}
}
