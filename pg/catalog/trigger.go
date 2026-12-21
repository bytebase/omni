package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Trigger represents a trigger on a relation.
type Trigger struct {
	OID               uint32
	Name              string
	RelOID            uint32
	FuncOID           uint32
	Timing            TriggerTiming
	Events            TriggerEvent
	ForEachRow        bool
	WhenExpr          string
	Columns           []int16  // UPDATE OF columns; nil = all
	Enabled           byte     // 'O'=origin(enabled), 'D'=disabled, 'A'=always, 'R'=replica
	OldTransitionName string   // OLD TABLE AS name (transition tables)
	NewTransitionName string   // NEW TABLE AS name (transition tables)
	IsConstraint      bool     // constraint trigger (pg: tgconstraint != 0)
	Deferrable        bool     // constraint trigger is DEFERRABLE
	Initdeferred      bool     // constraint trigger is INITIALLY DEFERRED
	ConstraintRelOID  uint32   // referenced relation for FK constraint triggers
	Args              []string // trigger function arguments
	// ParentTriggerOID is the partitioned table's trigger a partition's
	// trigger was cloned from (pg: tgparentid), or 0.
	ParentTriggerOID uint32
}

// CreateTriggerStmt creates a new trigger on a relation from a pgparser AST.
//
// pg: src/backend/commands/trigger.c — CreateTrigger
func (c *Catalog) CreateTriggerStmt(stmt *nodes.CreateTrigStmt) error {
	// Map timing bitmask.
	var timing TriggerTiming
	switch {
	case stmt.Timing&nodes.TRIGGER_TYPE_BEFORE != 0:
		timing = TriggerBefore
	case stmt.Timing&nodes.TRIGGER_TYPE_INSTEAD != 0:
		timing = TriggerInsteadOf
	default:
		timing = TriggerAfter
	}

	// Map events bitmask.
	var events TriggerEvent
	if stmt.Events&nodes.TRIGGER_TYPE_INSERT != 0 {
		events |= TriggerEventInsert
	}
	if stmt.Events&nodes.TRIGGER_TYPE_UPDATE != 0 {
		events |= TriggerEventUpdate
	}
	if stmt.Events&nodes.TRIGGER_TYPE_DELETE != 0 {
		events |= TriggerEventDelete
	}
	if stmt.Events&nodes.TRIGGER_TYPE_TRUNCATE != 0 {
		events |= TriggerEventTruncate
	}

	// Relation.
	var relSchema, relName string
	if stmt.Relation != nil {
		relSchema = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	trigName := stmt.Trigname
	forEachRow := stmt.Row
	columnNames := stringListItems(stmt.Columns)
	orReplace := stmt.Replace
	isConstraint := stmt.IsConstraint

	if orReplace && isConstraint {
		return &Error{Code: CodeFeatureNotSupported, Message: "CREATE OR REPLACE CONSTRAINT TRIGGER is not supported"}
	}

	// Parse trigger arguments.
	// pg: src/backend/commands/trigger.c — CreateTrigger (trigger args)
	var trigArgs []string
	if stmt.Args != nil {
		for _, item := range stmt.Args.Items {
			trigArgs = append(trigArgs, stringVal(item))
		}
	}

	// A system catalog is a table: one INSTEAD OF trigger is refused for
	// that, and any other for the catalog, before the constraint's relation
	// is read.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
	if c.protectedSystemCatalog(relSchema, relName) {
		if timing == TriggerInsteadOf {
			return errWrongObjectType(relName, "a view")
		}
		return errSystemCatalog(relName)
	}

	// Parse constraint trigger referenced relation.
	// pg: src/backend/commands/trigger.c — CreateTrigger (constrrelid)
	var constraintRelOID uint32
	if isConstraint && stmt.Constrrel != nil {
		_, constrRel, constrErr := c.findRelation(stmt.Constrrel.Schemaname, stmt.Constrrel.Relname)
		if constrErr != nil {
			return constrErr
		}
		constraintRelOID = constrRel.OID
	}

	// Find relation.
	_, rel, err := c.findRelation(relSchema, relName)
	if err != nil {
		return err
	}

	// Relkind-specific validations.
	// pg: src/backend/commands/trigger.c — CreateTrigger (relkind switch)
	switch rel.RelKind {
	case 'r': // regular tables
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
	case 'p': // partitioned tables
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
		// Partitioned tables: ROW triggers with transition tables not supported.
		// pg: src/backend/commands/trigger.c — CreateTrigger (line 257-262)
		if forEachRow && stmt.TransitionRels != nil && len(stmt.TransitionRels.Items) > 0 {
			return &Error{Code: CodeFeatureNotSupported,
				Message: fmt.Sprintf("\"%s\" is a partitioned table\nDetail: ROW triggers with transition tables are not supported on partitioned tables.", rel.Name)}
		}
	case 'v': // views
		// Views can have INSTEAD OF (ROW) triggers and STATEMENT triggers.
		// ROW triggers with BEFORE/AFTER or CONSTRAINT triggers are not allowed on views.
		if timing != TriggerInsteadOf && (forEachRow || isConstraint) {
			return errWrongObjectType(rel.Name, "a table")
		}
	case 'f': // foreign tables
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
		if isConstraint {
			return c.refuseForeignConstraintTrigger(rel)
		}
	case 'm': // materialized views cannot have triggers in PG
		if !c.snapshot {
			return errWrongObjectType(rel.Name, "a table or view")
		}
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
	default: // composite types ('c'), etc. cannot have triggers
		return errWrongObjectType(rel.Name, "a table or view")
	}

	// Disallow ROW-level TRUNCATE triggers.
	// pg: src/backend/commands/trigger.c — CreateTrigger (line 377)
	if forEachRow && events&TriggerEventTruncate != 0 {
		return &Error{Code: CodeFeatureNotSupported, Message: "TRUNCATE FOR EACH ROW triggers are not supported"}
	}

	// TRUNCATE triggers on views and foreign tables are not supported.
	// pg: src/backend/commands/trigger.c — CreateTrigger (line 359-362)
	if events&TriggerEventTruncate != 0 && (rel.RelKind == 'v' || rel.RelKind == 'f') {
		return errWrongObjectType(rel.Name, "a table")
	}

	// INSTEAD OF triggers must be row-level, can't have WHEN or columns.
	// pg: src/backend/commands/trigger.c — CreateTrigger (line 383-397)
	if timing == TriggerInsteadOf {
		if !forEachRow {
			return &Error{Code: CodeFeatureNotSupported, Message: "INSTEAD OF triggers must be FOR EACH ROW"}
		}
		if stmt.WhenClause != nil {
			return errInvalidObjectDefinition("INSTEAD OF triggers cannot have WHEN conditions")
		}
		if len(columnNames) > 0 {
			return errInvalidObjectDefinition("INSTEAD OF triggers cannot have column lists")
		}
	}

	// Transition table validations (ROW transition variables are rejected before relkind/WHEN/timing).
	// pg: src/backend/commands/trigger.c — CreateTrigger (line 414-506)
	if stmt.TransitionRels != nil && len(stmt.TransitionRels.Items) > 0 {
		for _, item := range stmt.TransitionRels.Items {
			if tr, ok := item.(*nodes.TriggerTransition); ok && !tr.IsTable {
				return &Error{
					Code:    CodeFeatureNotSupported,
					Message: "ROW variable naming in the REFERENCING clause is not supported",
				}
			}
		}
		if rel.RelKind == 'f' {
			return errWrongObjectType(rel.Name, "a table")
		}
		if rel.RelKind == 'v' {
			return errWrongObjectType(rel.Name, "a table")
		}
	}

	// Analyze WHEN clause expression if present.
	// pg: src/backend/commands/trigger.c — CreateTrigger (WHEN clause setup)
	// PG creates two RTEs for OLD (varno=1) and NEW (varno=2).
	var whenExpr string
	var whenAnalyzed AnalyzedExpr
	if stmt.WhenClause != nil {
		analyzed, err := c.AnalyzeTriggerWhenExpr(stmt.WhenClause, rel)
		// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
		// (transformWhereClause coerces the condition to boolean)
		if err == nil && !c.installingSnapshot {
			analyzed, err = c.coerceToBoolean(analyzed, "WHEN")
		}
		if err == nil {
			err = checkTriggerWhenVars(analyzed, forEachRow, events, timing == TriggerBefore)
		}
		if err == nil {
			whenAnalyzed = analyzed
			oldRTE := c.buildRelationRTE(rel)
			oldRTE.ERef = "old"
			newRTE := c.buildRelationRTE(rel)
			newRTE.ERef = "new"
			whenExpr = c.DeparseExpr(analyzed, []*RangeTableEntry{oldRTE, newRTE}, true)
		} else {
			return err
		}
	}

	// Remaining transition table validations.
	if stmt.TransitionRels != nil && len(stmt.TransitionRels.Items) > 0 {
		// Inheritance children (non-partition) with ROW triggers + transition tables.
		// pg: src/backend/commands/trigger.c — CreateTrigger (line ~270)
		if rel.PartitionOf == 0 && rel.InhCount > 0 && forEachRow {
			return &Error{Code: CodeFeatureNotSupported,
				Message: "ROW triggers with transition tables are not supported on tables that have inheritance children"}
		}
		if timing != TriggerAfter {
			return errInvalidObjectDefinition("transition table name can only be specified for an AFTER trigger")
		}
		if events&TriggerEventTruncate != 0 {
			return errInvalidObjectDefinition("TRUNCATE triggers with transition tables are not supported")
		}
		// Count events — transition tables require single event.
		eventCount := 0
		if events&TriggerEventInsert != 0 {
			eventCount++
		}
		if events&TriggerEventUpdate != 0 {
			eventCount++
		}
		if events&TriggerEventDelete != 0 {
			eventCount++
		}
		if eventCount > 1 {
			return errInvalidObjectDefinition("transition tables cannot be specified for triggers with more than one event")
		}
		if len(columnNames) > 0 {
			return errInvalidObjectDefinition("transition tables cannot be specified for triggers with column lists")
		}

		// Validate OLD TABLE only for DELETE/UPDATE, NEW TABLE only for INSERT/UPDATE.
		// pg: src/backend/commands/trigger.c — CreateTrigger (line 517-548)
		for _, item := range stmt.TransitionRels.Items {
			tr, ok := item.(*nodes.TriggerTransition)
			if !ok {
				continue
			}
			if !tr.IsNew {
				// OLD TABLE: only for DELETE or UPDATE triggers
				if events&TriggerEventDelete == 0 && events&TriggerEventUpdate == 0 {
					return errInvalidObjectDefinition("OLD TABLE can only be specified for a DELETE or UPDATE trigger")
				}
			} else {
				// NEW TABLE: only for INSERT or UPDATE triggers
				if events&TriggerEventInsert == 0 && events&TriggerEventUpdate == 0 {
					return errInvalidObjectDefinition("NEW TABLE can only be specified for an INSERT or UPDATE trigger")
				}
			}
		}
	}

	// Find trigger function.
	funcBP, err := c.findTriggerFunc(stmt.Funcname, TRIGGEROID)
	if err != nil {
		return err
	}

	// Check for duplicate trigger name on this relation (and descendant partitions
	// before mutating anything).
	// pg: src/backend/commands/trigger.c — CreateTrigger (trigger replacement + partition recursion)
	var existingOnRel *Trigger
	for _, trig := range c.triggersByRel[rel.OID] {
		if trig.Name == trigName {
			if !orReplace {
				return errDuplicateObject("trigger", trigName)
			}
			if trig.ParentTriggerOID != 0 {
				return &Error{
					Code:    CodeDuplicateObject,
					Message: fmt.Sprintf("trigger %q for relation %q is an internal or a child trigger", trigName, rel.Name),
				}
			}
			if trig.IsConstraint {
				return errInvalidObjectDefinition(fmt.Sprintf(
					"cannot replace trigger %q because it is a constraint trigger", trigName))
			}
			existingOnRel = trig
			break
		}
	}
	if rel.RelKind == 'p' && forEachRow && !isConstraint {
		if err := c.checkPartitionTriggerName(rel, trigName, orReplace); err != nil {
			return err
		}
	}
	// A constraint trigger reaches each partition, where a foreign table
	// refuses it.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (recursion to partitions)
	if rel.RelKind == 'p' && isConstraint {
		if err := c.refuseForeignConstraintTrigger(rel); err != nil {
			return err
		}
	}

	// Resolve UPDATE OF columns.
	var cols []int16
	if len(columnNames) > 0 {
		cols, err = c.resolveColumnNames(rel, columnNames, "")
		if err != nil {
			return err
		}
	}

	// Extract transition table names.
	// pg: src/backend/commands/trigger.c — CreateTrigger (transition tables)
	var oldTransName, newTransName string
	if stmt.TransitionRels != nil {
		for _, item := range stmt.TransitionRels.Items {
			if tr, ok := item.(*nodes.TriggerTransition); ok {
				if tr.IsNew {
					newTransName = tr.Name
				} else {
					oldTransName = tr.Name
				}
			}
		}
	}

	// Check that OLD and NEW transition table names are different.
	// pg: src/backend/commands/trigger.c — CreateTrigger (line 549-553)
	if oldTransName != "" && newTransName != "" && oldTransName == newTransName {
		return errInvalidObjectDefinition(fmt.Sprintf("OLD TABLE name and NEW TABLE name cannot be the same"))
	}

	var trigOID uint32
	var trig *Trigger
	if existingOnRel != nil {
		trigOID = existingOnRel.OID
		c.removeDepsOf('g', trigOID)
		existingOnRel.FuncOID = funcBP.OID
		existingOnRel.Timing = timing
		existingOnRel.Events = events
		existingOnRel.ForEachRow = forEachRow
		existingOnRel.WhenExpr = whenExpr
		existingOnRel.Columns = cols
		existingOnRel.Enabled = 'O'
		existingOnRel.OldTransitionName = oldTransName
		existingOnRel.NewTransitionName = newTransName
		existingOnRel.IsConstraint = isConstraint
		existingOnRel.Deferrable = stmt.Deferrable
		existingOnRel.Initdeferred = stmt.Initdeferred
		existingOnRel.ConstraintRelOID = constraintRelOID
		existingOnRel.Args = trigArgs
		trig = existingOnRel
	} else {
		trigOID = c.oidGen.Next()
		trig = &Trigger{
			OID:               trigOID,
			Name:              trigName,
			RelOID:            rel.OID,
			FuncOID:           funcBP.OID,
			Timing:            timing,
			Events:            events,
			ForEachRow:        forEachRow,
			WhenExpr:          whenExpr,
			Columns:           cols,
			Enabled:           'O',
			OldTransitionName: oldTransName,
			NewTransitionName: newTransName,
			IsConstraint:      isConstraint,
			Deferrable:        stmt.Deferrable,
			Initdeferred:      stmt.Initdeferred,
			ConstraintRelOID:  constraintRelOID,
			Args:              trigArgs,
		}
		c.triggers[trigOID] = trig
		c.triggersByRel[rel.OID] = append(c.triggersByRel[rel.OID], trig)
	}

	// pg: src/backend/commands/trigger.c:1074 — trigger auto-drops with table
	c.recordDependency('g', trigOID, 0, 'r', rel.OID, 0, DepAuto)
	if constraintRelOID != 0 && constraintRelOID != rel.OID {
		// pg: src/backend/commands/trigger.c:1084 — auto-drop with referenced relation
		c.recordDependency('g', trigOID, 0, 'r', constraintRelOID, 0, DepAuto)
	}
	// pg: src/backend/commands/trigger.c:1049 — trigger depends on function
	c.recordDependency('g', trigOID, 0, 'f', funcBP.OID, 0, DepNormal)

	// pg: src/backend/commands/trigger.c:1110-1121 — per-column deps for UPDATE OF
	if len(cols) > 0 {
		for _, attnum := range cols {
			c.recordDependency('g', trigOID, 0, 'r', rel.OID, int32(attnum), DepNormal)
		}
	}

	// pg: src/backend/commands/trigger.c:1128-1130 — WHEN clause expression deps
	if whenAnalyzed != nil {
		c.recordDependencyOnSingleRelExpr('g', trigOID, whenAnalyzed, rel.OID,
			DepNormal, DepNormal)
	}

	// pg: src/backend/commands/trigger.c — CreateTrigger (pg_constraint for constraint triggers)
	if isConstraint {
		schema := rel.Schema
		if schema == nil {
			schema = c.schemaByName["public"]
		}
		conOID := c.oidGen.Next()
		con := &Constraint{
			OID:        conOID,
			Name:       trigName,
			Type:       ConstraintTrigger,
			RelOID:     rel.OID,
			Namespace:  schema.OID,
			Deferrable: stmt.Deferrable,
			Deferred:   stmt.Initdeferred,
			Validated:  true,
			ConIsLocal: true,
		}
		c.registerConstraint(rel.OID, con)
		// pg: trigger.c:893-905 — trigger depends on its constraint (internal)
		c.recordDependency('g', trigOID, 0, 'c', conOID, 0, DepInternal)
		// pg: trigger.c:855-867 — constraint depends on relation (auto)
		c.recordDependency('c', conOID, 0, 'r', rel.OID, 0, DepAuto)
	}

	// Clone FOR EACH ROW triggers onto any existing partitions.
	// pg: src/backend/commands/trigger.c — CreateTriggerRecurse (line 1143)
	if rel.RelKind == 'p' && forEachRow && !isConstraint {
		c.cloneSingleTriggerToPartitions(rel, trig)
	}

	return nil
}

// refuseForeignConstraintTrigger refuses a constraint trigger on rel, or on
// a partition below it, when that one is a foreign table.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
func (c *Catalog) refuseForeignConstraintTrigger(rel *Relation) error {
	if rel.RelKind == 'f' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"%q is a foreign table\nDetail: Foreign tables cannot have constraint triggers.", rel.Name)}
	}
	for _, oid := range c.findPartitionChildRelations(rel.OID) {
		if child := c.relationByOID[oid]; child != nil {
			if err := c.refuseForeignConstraintTrigger(child); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Catalog) checkPartitionTriggerName(parent *Relation, trigName string, orReplace bool) error {
	for _, childOID := range c.findPartitionChildRelations(parent.OID) {
		partition := c.relationByOID[childOID]
		if partition == nil {
			continue
		}
		for _, t := range c.triggersByRel[partition.OID] {
			if t.Name == trigName {
				if !orReplace {
					return errDuplicateObject("trigger", trigName)
				}
				if t.IsConstraint {
					return errInvalidObjectDefinition(fmt.Sprintf(
						"cannot replace trigger %q because it is a constraint trigger", trigName))
				}
			}
		}
		if partition.RelKind == 'p' {
			if err := c.checkPartitionTriggerName(partition, trigName, orReplace); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Catalog) cloneSingleTriggerToPartitions(parent *Relation, trig *Trigger) {
	for _, childOID := range c.findPartitionChildRelations(parent.OID) {
		partition := c.relationByOID[childOID]
		if partition == nil {
			continue
		}
		var partCols []int16
		if trig.Columns != nil {
			partCols = c.mapColumnAttnums(parent, partition, trig.Columns)
		}
		var partArgs []string
		if trig.Args != nil {
			partArgs = make([]string, len(trig.Args))
			copy(partArgs, trig.Args)
		}
		var existing *Trigger
		for _, t := range c.triggersByRel[partition.OID] {
			if t.Name == trig.Name {
				existing = t
				break
			}
		}
		var partTrig *Trigger
		if existing != nil {
			// pg: CreateTriggerFiringOn updates the existing pg_trigger tuple in place,
			// preserving its OID, comments, and extension membership.
			c.removeDepsOf('g', existing.OID)
			existing.FuncOID = trig.FuncOID
			existing.Timing = trig.Timing
			existing.Events = trig.Events
			existing.ForEachRow = true
			existing.WhenExpr = trig.WhenExpr
			existing.Columns = partCols
			existing.Enabled = trig.Enabled
			existing.OldTransitionName = trig.OldTransitionName
			existing.NewTransitionName = trig.NewTransitionName
			existing.Args = partArgs
			existing.ParentTriggerOID = trig.OID
			partTrig = existing
		} else {
			partTrig = &Trigger{
				OID:               c.oidGen.Next(),
				Name:              trig.Name,
				RelOID:            partition.OID,
				FuncOID:           trig.FuncOID,
				Timing:            trig.Timing,
				Events:            trig.Events,
				ForEachRow:        true,
				WhenExpr:          trig.WhenExpr,
				Columns:           partCols,
				Enabled:           trig.Enabled,
				OldTransitionName: trig.OldTransitionName,
				NewTransitionName: trig.NewTransitionName,
				Args:              partArgs,
				ParentTriggerOID:  trig.OID,
			}
			c.triggers[partTrig.OID] = partTrig
			c.triggersByRel[partition.OID] = append(c.triggersByRel[partition.OID], partTrig)
		}
		c.recordDependency('g', partTrig.OID, 0, 'r', partition.OID, 0, DepAuto)
		var colDeps, extDeps []DepEntry
		for _, d := range c.deps {
			if d.ObjType != 'g' || d.ObjOID != trig.OID {
				continue
			}
			if d.RefType == 'r' && d.RefOID == parent.OID && d.RefSubID > 0 {
				colDeps = append(colDeps, d)
			} else if d.DepType == DepNormal && !(d.RefType == 'r' && d.RefOID == parent.OID) {
				extDeps = append(extDeps, d)
			}
		}
		for _, d := range colDeps {
			if m := c.mapColumnAttnums(parent, partition, []int16{int16(d.RefSubID)}); len(m) == 1 && m[0] != 0 {
				c.recordDependency('g', partTrig.OID, 0, 'r', partition.OID, int32(m[0]), d.DepType)
			}
		}
		for _, d := range extDeps {
			c.recordDependency('g', partTrig.OID, 0, d.RefType, d.RefOID, d.RefSubID, DepNormal)
		}
		if partition.RelKind == 'p' {
			c.cloneSingleTriggerToPartitions(partition, partTrig)
		}
	}
}

// removeTrigger removes a trigger from all catalog maps.
func (c *Catalog) removeTrigger(trig *Trigger) {
	if trig == nil {
		return
	}
	// Recursively remove partition child triggers cloned from this trigger.
	var children []*Trigger
	for _, t := range c.triggers {
		if t.ParentTriggerOID == trig.OID {
			children = append(children, t)
		}
	}
	for _, child := range children {
		c.removeTrigger(child)
	}

	// Remove internal pg_constraint entry created for constraint triggers.
	if trig.IsConstraint {
		var conOIDs []uint32
		for _, d := range c.deps {
			if d.ObjType == 'g' && d.ObjOID == trig.OID && d.RefType == 'c' && d.DepType == DepInternal {
				conOIDs = append(conOIDs, d.RefOID)
			}
		}
		for _, conOID := range conOIDs {
			if con := c.constraints[conOID]; con != nil {
				var conSchema *Schema
				if rel := c.relationByOID[con.RelOID]; rel != nil {
					conSchema = rel.Schema
				}
				c.removeConstraint(conSchema, con)
			}
		}
	}

	delete(c.triggers, trig.OID)
	delete(c.extensionMembers, trig.OID)
	c.removeComments('g', trig.OID)
	c.removeDepsOf('g', trig.OID)
	c.removeDepsOn('g', trig.OID)

	// Remove from triggersByRel.
	list := c.triggersByRel[trig.RelOID]
	for i, t := range list {
		if t.OID == trig.OID {
			c.triggersByRel[trig.RelOID] = append(list[:i], list[i+1:]...)
			break
		}
	}
}

// findTriggerFunc finds the function of no arguments a trigger calls, which
// must return retType.
//
// pg: src/backend/parser/parse_func.c — LookupFuncName
func (c *Catalog) findTriggerFunc(name *nodes.List, retType uint32) (*BuiltinProc, error) {
	schemaName, funcName := qualifiedName(name)
	procs, err := c.procsNamed(schemaName, funcName)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(procs, func(p *BuiltinProc) bool { return p.NArgs == 0 })
	if i < 0 {
		return nil, errUndefinedFunction(funcName, nil)
	}
	if procs[i].RetType != retType {
		return nil, errInvalidObjectDefinition(fmt.Sprintf("function %s must return type %s", funcName, c.FormatType(retType, -1)))
	}
	return procs[i], nil
}

// TriggersOf returns all triggers on the given relation.
func (c *Catalog) TriggersOf(relOID uint32) []*Trigger {
	return c.triggersByRel[relOID]
}

// checkTriggerWhenVars refuses a WHEN condition that reads a row the
// trigger does not have: any row in a statement trigger, OLD in an INSERT
// trigger, NEW in a DELETE one; and one of a BEFORE trigger that reads a
// system column of NEW, which the row does not have yet.
//
// pg: src/backend/commands/trigger.c — CreateTrigger (pull_var_clause over whenClause)
func checkTriggerWhenVars(when AnalyzedExpr, forEachRow bool, events TriggerEvent, before bool) error {
	var err error
	WalkAnalyzedExpr(when, func(e AnalyzedExpr) bool {
		v, ok := e.(*VarExpr)
		if !ok || err != nil || v.LevelsUp != 0 {
			return err == nil
		}
		isOld := v.RangeIdx == 0
		switch {
		case !forEachRow:
			err = errInvalidObjectDefinition("statement trigger's WHEN condition cannot reference column values")
		case isOld && events&TriggerEventInsert != 0:
			err = errInvalidObjectDefinition("INSERT trigger's WHEN condition cannot reference OLD values")
		case !isOld && events&TriggerEventDelete != 0:
			err = errInvalidObjectDefinition("DELETE trigger's WHEN condition cannot reference NEW values")
		case !isOld && v.AttNum < 0 && before:
			err = &Error{Code: CodeFeatureNotSupported, Message: "BEFORE trigger's WHEN condition cannot reference NEW system columns"}
		}
		return err == nil
	})
	return err
}
