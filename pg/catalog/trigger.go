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
	// whenWholeRow is set when the WHEN condition reads OLD or NEW as a
	// whole row, which PostgreSQL 12 cannot map onto a partition.
	whenWholeRow bool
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

	// Find relation.
	_, rel, err := c.findRelation(relSchema, relName)
	if err != nil {
		return err
	}

	// Relkind-specific validations.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (relkind checks)
	hasTransitions := stmt.TransitionRels != nil && len(stmt.TransitionRels.Items) > 0
	switch rel.RelKind {
	case 'r': // regular tables
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
	case 'p': // partitioned tables
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
		if forEachRow {
			if !c.release.partitionedBeforeRowTriggers && timing != TriggerAfter {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
					"%q is a partitioned table\nDetail: Partitioned tables cannot have BEFORE / FOR EACH ROW triggers.", rel.Name)}
			}
			if hasTransitions {
				return &Error{Code: CodeFeatureNotSupported,
					Message: fmt.Sprintf("\"%s\" is a partitioned table\nDetail: ROW triggers with transition tables are not supported on partitioned tables.", rel.Name)}
			}
		}
	case 'v': // views
		// Views can have INSTEAD OF (ROW) triggers and STATEMENT triggers,
		// and no TRUNCATE trigger.
		if timing != TriggerInsteadOf && forEachRow {
			return errWrongObjectType(rel.Name, "a table")
		}
		if events&TriggerEventTruncate != 0 {
			return errWrongObjectType(rel.Name, "a table")
		}
	case 'f': // foreign tables
		if timing == TriggerInsteadOf {
			return errWrongObjectType(rel.Name, "a view")
		}
		if !c.release.foreignTableTruncateTriggers && events&TriggerEventTruncate != 0 {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
				"%q is a foreign table\nDetail: Foreign tables cannot have TRUNCATE triggers.", rel.Name)}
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

	// The constraint trigger's referenced relation is read after the
	// relation the trigger is on has passed its checks.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (constrrelid)
	var constraintRelOID uint32
	if isConstraint && stmt.Constrrel != nil {
		_, constrRel, constrErr := c.findRelation(stmt.Constrrel.Schemaname, stmt.Constrrel.Relname)
		if constrErr != nil {
			return constrErr
		}
		constraintRelOID = constrRel.OID
	}

	// Disallow ROW-level TRUNCATE triggers.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
	if forEachRow && events&TriggerEventTruncate != 0 {
		return &Error{Code: CodeFeatureNotSupported, Message: "TRUNCATE FOR EACH ROW triggers are not supported"}
	}

	// INSTEAD OF triggers must be row-level, can't have WHEN or columns.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
	if timing == TriggerInsteadOf {
		if !forEachRow {
			return &Error{Code: CodeFeatureNotSupported, Message: "INSTEAD OF triggers must be FOR EACH ROW"}
		}
		if stmt.WhenClause != nil {
			return &Error{Code: CodeFeatureNotSupported, Message: "INSTEAD OF triggers cannot have WHEN conditions"}
		}
		if len(columnNames) > 0 {
			return &Error{Code: CodeFeatureNotSupported, Message: "INSTEAD OF triggers cannot have column lists"}
		}
	}

	// Each REFERENCING item is checked in turn, every check on one item
	// before the next item's.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (transitionRels)
	var oldTransName, newTransName string
	if hasTransitions {
		var sawOld, sawNew bool
		for _, item := range stmt.TransitionRels.Items {
			tr, ok := item.(*nodes.TriggerTransition)
			if !ok {
				continue
			}
			if err := c.checkTriggerTransition(rel, tr, timing, events, forEachRow, len(columnNames) > 0); err != nil {
				return err
			}
			if tr.IsNew {
				if sawNew {
					return errInvalidObjectDefinition("NEW TABLE cannot be specified multiple times")
				}
				sawNew, newTransName = true, tr.Name
			} else {
				if sawOld {
					return errInvalidObjectDefinition("OLD TABLE cannot be specified multiple times")
				}
				sawOld, oldTransName = true, tr.Name
			}
		}
		if sawOld && sawNew && oldTransName == newTransName {
			return errInvalidObjectDefinition("OLD TABLE name and NEW TABLE name cannot be the same")
		}
	}

	// Analyze WHEN clause expression if present.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (WHEN clause setup)
	// PG creates two RTEs for OLD (varno=1) and NEW (varno=2).
	var whenExpr string
	var whenAnalyzed AnalyzedExpr
	var whenRead []AnalyzedExpr // what a WHEN kept as written reads
	if stmt.WhenClause != nil {
		analyzed, err := c.AnalyzeTriggerWhenExpr(stmt.WhenClause, rel)
		// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
		// (transformWhereClause coerces the condition to boolean)
		if err == nil && !c.installingSnapshot {
			analyzed, err = c.coerceToBoolean(analyzed, "WHEN")
		}
		if err == nil {
			err = checkTriggerWhenVars(analyzed, rel, forEachRow, events, timing == TriggerBefore)
		}
		if err == nil {
			whenAnalyzed = analyzed
			oldRTE := c.buildRelationRTE(rel)
			oldRTE.ERef = "old"
			newRTE := c.buildRelationRTE(rel)
			newRTE.ERef = "new"
			whenExpr = c.DeparseExpr(analyzed, []*RangeTableEntry{oldRTE, newRTE}, true)
		} else if c.unknownOnSnapshot(err) {
			whenRead, err = c.writtenReads(stmt.WhenClause, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.AnalyzeTriggerWhenExpr(n, rel)
			})
			for _, v := range whenRead {
				if err == nil {
					err = checkTriggerWhenVars(v, rel, forEachRow, events, timing == TriggerBefore)
				}
			}
			if err != nil {
				return err
			}
			whenExpr = c.writtenText(stmt.WhenClause)
		} else {
			return err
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
				return errConstraintTriggerExists(trigName, rel.Name)
			}
			existingOnRel = trig
			break
		}
	}
	// Resolve UPDATE OF columns: no system column, and none twice.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (tgattr)
	var cols []int16
	for _, name := range columnNames {
		attnum, err := c.resolveColumnNames(rel, []string{name}, "")
		if err != nil {
			return err
		}
		if slices.Contains(cols, attnum[0]) {
			return errDuplicateColumn(name)
		}
		cols = append(cols, attnum[0])
	}

	// A row trigger of a partitioned table is then created on each of its
	// partitions.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (partition_recurse)
	whenWholeRow := hasWholeRowVar(whenAnalyzed) || slices.ContainsFunc(whenRead, hasWholeRowVar)
	if rel.RelKind == 'p' && forEachRow {
		if err := c.refuseWholeRowTriggerClone(rel, whenWholeRow); err != nil {
			return err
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

	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (recordDependencyOnExpr)
	if err := c.checkExprReferences(whenAnalyzed); err != nil {
		return err
	}

	if retype := c.retypeOpaqueResult(funcBP, nameListToString(stmt.Funcname), TRIGGEROID); retype != nil {
		retype()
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
		existingOnRel.whenWholeRow = whenWholeRow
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
			whenWholeRow:      whenWholeRow,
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
	for _, v := range whenRead {
		c.recordDependencyOnSingleRelExpr('g', trigOID, v, rel.OID, DepNormal, DepNormal)
	}

	// pg: src/backend/commands/trigger.c — CreateTrigger (pg_constraint for constraint triggers)
	if isConstraint {
		c.makeTriggerConstraint(rel, trig)
	}

	// Clone FOR EACH ROW triggers, constraint triggers too, onto any
	// existing partitions.
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (partition_recurse)
	if rel.RelKind == 'p' && forEachRow {
		c.cloneSingleTriggerToPartitions(rel, trig)
	}

	return nil
}

// makeTriggerConstraint makes the pg_constraint entry of the constraint
// trigger trig on rel, which depends internally on the trigger and
// automatically on rel.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (CreateConstraintEntry)
func (c *Catalog) makeTriggerConstraint(rel *Relation, trig *Trigger) {
	schema := rel.Schema
	if schema == nil {
		schema = c.schemaByName["public"]
	}
	con := &Constraint{
		OID:        c.oidGen.Next(),
		Name:       trig.Name,
		Type:       ConstraintTrigger,
		RelOID:     rel.OID,
		Namespace:  schema.OID,
		Deferrable: trig.Deferrable,
		Deferred:   trig.Initdeferred,
		Validated:  true,
		ConIsLocal: true,
	}
	c.registerConstraint(rel.OID, con)
	// pg: trigger.c:893-905 — trigger depends on its constraint (internal)
	c.recordDependency('g', trig.OID, 0, 'c', con.OID, 0, DepInternal)
	// pg: trigger.c:855-867 — constraint depends on relation (auto)
	c.recordDependency('c', con.OID, 0, 'r', rel.OID, 0, DepAuto)
}

// cloneTriggerDeps records what partTrig, cloned from a trigger to
// partition, depends on: the partition and the table a constraint trigger
// names, automatically; its function and the columns it is UPDATE OF; and
// for a constraint trigger, its own constraint. The clone takes its WHEN
// condition already analyzed, so what the condition reads gives it no
// dependency; its partition dependencies on the trigger it was cloned from
// and on the partition are ParentTriggerOID's.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (whenRtable is NIL for a clone's cooked WHEN)
func (c *Catalog) cloneTriggerDeps(partition *Relation, partTrig *Trigger) {
	c.recordDependency('g', partTrig.OID, 0, 'r', partition.OID, 0, DepAuto)
	if partTrig.ConstraintRelOID != 0 {
		c.recordDependency('g', partTrig.OID, 0, 'r', partTrig.ConstraintRelOID, 0, DepAuto)
	}
	if partTrig.FuncOID != 0 {
		c.recordDependency('g', partTrig.OID, 0, 'f', partTrig.FuncOID, 0, DepNormal)
	}
	for _, attnum := range partTrig.Columns {
		if attnum > 0 {
			c.recordDependency('g', partTrig.OID, 0, 'r', partition.OID, int32(attnum), DepNormal)
		}
	}
	if partTrig.IsConstraint {
		c.makeTriggerConstraint(partition, partTrig)
	}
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
					return errConstraintTriggerExists(trigName, partition.Name)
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
			existing.whenWholeRow = trig.whenWholeRow
			partTrig = existing
		} else {
			partTrig = c.newClonedTrigger(trig, partition, partCols, partArgs)
		}
		c.cloneTriggerDeps(partition, partTrig)
		if partition.RelKind == 'p' {
			c.cloneSingleTriggerToPartitions(partition, partTrig)
		}
	}
}

// newClonedTrigger makes and registers the clone of trig on partition,
// whose UPDATE OF columns are partCols.
//
// pg: src/backend/commands/tablecmds.c — CloneRowTriggersToPartition
func (c *Catalog) newClonedTrigger(trig *Trigger, partition *Relation, partCols []int16, partArgs []string) *Trigger {
	partTrig := &Trigger{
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
		IsConstraint:      trig.IsConstraint,
		Deferrable:        trig.Deferrable,
		Initdeferred:      trig.Initdeferred,
		ConstraintRelOID:  trig.ConstraintRelOID,
		Args:              partArgs,
		ParentTriggerOID:  trig.OID,
		whenWholeRow:      trig.whenWholeRow,
	}
	c.triggers[partTrig.OID] = partTrig
	c.triggersByRel[partition.OID] = append(c.triggersByRel[partition.OID], partTrig)
	return partTrig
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
		return nil, c.errUndefinedFunction(funcName, nil)
	}
	// Before 13, one that returns opaque is taken for a trigger, and made to
	// return trigger once the trigger is made.
	// pg: src/backend/commands/trigger.c:716 (REL_12_22) — CreateTrigger
	if !c.mayReturn(procs[i], retType) && !(retType == TRIGGEROID && procs[i].RetType == OPAQUEOID) {
		return nil, errInvalidObjectDefinition(fmt.Sprintf("function %s must return type %s", funcName, c.FormatType(retType, -1)))
	}
	return procs[i], nil
}

// TriggersOf returns all triggers on the given relation.
func (c *Catalog) TriggersOf(relOID uint32) []*Trigger {
	return c.triggersByRel[relOID]
}

// errConstraintTriggerExists refuses replacing a constraint trigger.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (existing_constraint_oid)
func errConstraintTriggerExists(trigName, relName string) error {
	return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf(
		"trigger %q for relation %q is a constraint trigger", trigName, relName)}
}

// checkTriggerTransition checks one item of a trigger's REFERENCING clause,
// a transition table, against the trigger it names one for.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (transitionRels)
func (c *Catalog) checkTriggerTransition(rel *Relation, tr *nodes.TriggerTransition, timing TriggerTiming, events TriggerEvent, forEachRow, hasColumns bool) error {
	if !tr.IsTable {
		return &Error{Code: CodeFeatureNotSupported,
			Message: "ROW variable naming in the REFERENCING clause is not supported"}
	}
	switch rel.RelKind {
	case 'f':
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"%q is a foreign table\nDetail: Triggers on foreign tables cannot have transition tables.", rel.Name)}
	case 'v':
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
			"%q is a view\nDetail: Triggers on views cannot have transition tables.", rel.Name)}
	}
	// A partition or an inheritance child has a superclass in pg_inherits.
	if forEachRow {
		if rel.PartitionOf != 0 {
			return &Error{Code: CodeFeatureNotSupported,
				Message: "ROW triggers with transition tables are not supported on partitions"}
		}
		if rel.InhCount > 0 || len(rel.InhParents) > 0 {
			return &Error{Code: CodeFeatureNotSupported,
				Message: "ROW triggers with transition tables are not supported on inheritance children"}
		}
	}
	if timing != TriggerAfter {
		return errInvalidObjectDefinition("transition table name can only be specified for an AFTER trigger")
	}
	if events&TriggerEventTruncate != 0 {
		return &Error{Code: CodeFeatureNotSupported, Message: "TRUNCATE triggers with transition tables are not supported"}
	}
	n := 0
	for _, e := range []TriggerEvent{TriggerEventInsert, TriggerEventUpdate, TriggerEventDelete} {
		if events&e != 0 {
			n++
		}
	}
	if n != 1 {
		return &Error{Code: CodeFeatureNotSupported,
			Message: "transition tables cannot be specified for triggers with more than one event"}
	}
	if hasColumns {
		return &Error{Code: CodeFeatureNotSupported,
			Message: "transition tables cannot be specified for triggers with column lists"}
	}
	if tr.IsNew && events&(TriggerEventInsert|TriggerEventUpdate) == 0 {
		return errInvalidObjectDefinition("NEW TABLE can only be specified for an INSERT or UPDATE trigger")
	}
	if !tr.IsNew && events&(TriggerEventDelete|TriggerEventUpdate) == 0 {
		return errInvalidObjectDefinition("OLD TABLE can only be specified for a DELETE or UPDATE trigger")
	}
	return nil
}

// refuseWholeRowTriggerClone refuses, before PostgreSQL 13, to create a
// row trigger whose WHEN condition reads OLD or NEW as a whole row on a
// partition of rel: PostgreSQL 12 cannot map such a reference onto the
// partition's row.
//
// pg: src/backend/commands/trigger.c — CreateTrigger (12: map_partition_varattnos, found_whole_row)
// pg: src/backend/commands/tablecmds.c — CloneRowTriggersToPartition (12)
func (c *Catalog) refuseWholeRowTriggerClone(rel *Relation, wholeRow bool) error {
	if c.release.wholeRowTriggerWhenCloned || !wholeRow || len(c.findPartitionChildRelations(rel.OID)) == 0 {
		return nil
	}
	return &Error{Code: CodeInternalError, Message: "unexpected whole-row reference found in trigger WHEN clause"}
}

// checkTriggerWhenVars refuses a WHEN condition that reads a row the
// trigger does not have: any row in a statement trigger, OLD in an INSERT
// trigger, NEW in a DELETE one; and one of a BEFORE trigger that reads a
// system column of NEW, which the row does not have yet, or a generated
// column of NEW, which is computed after the trigger, alone or in the whole
// row.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn (pull_var_clause over whenClause)
func checkTriggerWhenVars(when AnalyzedExpr, rel *Relation, forEachRow bool, events TriggerEvent, before bool) error {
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
		case !isOld && v.AttNum == 0 && before && slices.ContainsFunc(rel.Columns, func(col *Column) bool { return col.Generated != 0 }):
			err = errInvalidObjectDefinition("BEFORE trigger's WHEN condition cannot reference NEW generated columns\nDetail: A whole-row reference is used and the table contains generated columns.")
		case !isOld && v.AttNum > 0 && before && int(v.AttNum) <= len(rel.Columns) && rel.Columns[v.AttNum-1].Generated != 0:
			err = errInvalidObjectDefinition(fmt.Sprintf("BEFORE trigger's WHEN condition cannot reference NEW generated columns\nDetail: Column %q is a generated column.", rel.Columns[v.AttNum-1].Name))
		}
		return err == nil
	})
	return err
}
