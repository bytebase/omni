package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// atTargets are the kinds of relation an ALTER TABLE subcommand may alter,
// as ATSimplePermissions' allowed_targets name them.
//
// pg: src/backend/commands/tablecmds.c — ATT_TABLE, ATT_VIEW, ...
type atTargets uint16

const (
	attTable atTargets = 1 << iota
	attView
	attMatview
	attIndex
	attCompositeType
	attForeignTable
	attPartitionedIndex
	attSequence
	attPartitionedTable
)

// atTarget is the target a relation of kind relkind is to ATSimplePermissions.
// Before 18 a partitioned table is a table there; from 18 it is a target of
// its own, which every subcommand that takes a table takes too but ATTACH
// and DETACH PARTITION, which take it alone, and SET LOGGED and SET UNLOGGED,
// which do not take it.
//
// pg: src/backend/commands/tablecmds.c — ATSimplePermissions
func (c *Catalog) atTarget(relkind byte) atTargets {
	switch relkind {
	case 'r':
		return attTable
	case 'p':
		if c.release.partitionCmdsCheckRelKind {
			return attPartitionedTable
		}
		return attTable
	case 'v':
		return attView
	case 'm':
		return attMatview
	case 'i':
		return attIndex
	case 'I':
		return attPartitionedIndex
	case 'c':
		return attCompositeType
	case 'f':
		return attForeignTable
	case 'S':
		return attSequence
	}
	return 0
}

// atAllowedTargets returns the kinds of relation ATPrepCmd lets subtype
// alter, and false for a subcommand it checks no kind for (OWNER TO, and the
// subcommands ALTER TABLE makes for itself).
//
// pg: src/backend/commands/tablecmds.c — ATPrepCmd
func (c *Catalog) atAllowedTargets(subtype nodes.AlterTableType) (atTargets, bool) {
	const table = attTable | attPartitionedTable
	switch subtype {
	case nodes.AT_AddColumn, nodes.AT_DropColumn, nodes.AT_AlterColumnType:
		return table | attCompositeType | attForeignTable, true
	case nodes.AT_AddColumnToView:
		return attView, true
	case nodes.AT_ColumnDefault, nodes.AT_AddIdentity, nodes.AT_SetIdentity, nodes.AT_DropIdentity:
		return table | attView | attForeignTable, true
	case nodes.AT_CookedColumnDefault, nodes.AT_DropNotNull, nodes.AT_SetNotNull, nodes.AT_CheckNotNull,
		nodes.AT_SetExpression, nodes.AT_DropExpression,
		nodes.AT_AddConstraint, nodes.AT_DropConstraint, nodes.AT_ValidateConstraint,
		nodes.AT_DropOids, nodes.AT_AddInherit, nodes.AT_DropInherit,
		nodes.AT_EnableTrig, nodes.AT_EnableAlwaysTrig, nodes.AT_EnableReplicaTrig, nodes.AT_EnableTrigAll,
		nodes.AT_EnableTrigUser, nodes.AT_DisableTrig, nodes.AT_DisableTrigAll, nodes.AT_DisableTrigUser:
		return table | attForeignTable, true
	case nodes.AT_SetStatistics:
		// 12's ATPrepSetStatistics checks the same kinds itself.
		return table | attMatview | attIndex | attPartitionedIndex | attForeignTable, true
	case nodes.AT_SetOptions, nodes.AT_ResetOptions:
		if c.release.indexColumnOptions {
			return table | attMatview | attIndex | attForeignTable, true
		}
		return table | attMatview | attForeignTable, true
	case nodes.AT_SetStorage:
		return table | attMatview | attForeignTable, true
	case nodes.AT_SetCompression, nodes.AT_ClusterOn, nodes.AT_DropCluster, nodes.AT_SetAccessMethod, nodes.AT_ReplicaIdentity:
		return table | attMatview, true
	case nodes.AT_AddIndex, nodes.AT_AddIndexConstraint, nodes.AT_AlterConstraint,
		nodes.AT_EnableRule, nodes.AT_EnableAlwaysRule, nodes.AT_EnableReplicaRule, nodes.AT_DisableRule,
		nodes.AT_AddOf, nodes.AT_DropOf,
		nodes.AT_EnableRowSecurity, nodes.AT_DisableRowSecurity, nodes.AT_ForceRowSecurity, nodes.AT_NoForceRowSecurity:
		return table, true
	case nodes.AT_AlterColumnGenericOptions, nodes.AT_GenericOptions:
		return attForeignTable, true
	case nodes.AT_SetLogged, nodes.AT_SetUnLogged:
		if c.release.unloggedSequences {
			return attTable | attSequence, true
		}
		return attTable, true
	case nodes.AT_SetTableSpace:
		return table | attMatview | attIndex | attPartitionedIndex, true
	case nodes.AT_SetRelOptions, nodes.AT_ResetRelOptions, nodes.AT_ReplaceRelOptions:
		return table | attView | attMatview | attIndex, true
	case nodes.AT_AttachPartition:
		if c.release.partitionCmdsCheckRelKind {
			return attPartitionedTable | attPartitionedIndex, true
		}
		return attTable | attPartitionedIndex, true
	case nodes.AT_DetachPartition, nodes.AT_DetachPartitionFinalize:
		if c.release.partitionCmdsCheckRelKind {
			return attPartitionedTable, true
		}
		return attTable, true
	}
	return 0, false
}

// atSimplePermissions refuses subtype on a relation of kind relkind named
// relName when ATPrepCmd does not let the subcommand alter that kind.
//
// pg: src/backend/commands/tablecmds.c — ATSimplePermissions, ATWrongRelkindError
func (c *Catalog) atSimplePermissions(relName string, relkind byte, subtype nodes.AlterTableType) error {
	allowed, ok := c.atAllowedTargets(subtype)
	if !ok || c.atTarget(relkind)&allowed != 0 {
		return nil
	}
	return errWrongObjectType(relName, atTargetsText(allowed))
}

// atTargetsText names the kinds of relation in targets as
// ATWrongRelkindError lists them: "a table, view, or foreign table".
func atTargetsText(targets atTargets) string {
	names := []struct {
		t    atTargets
		name string
	}{
		{attTable, "table"}, {attPartitionedTable, "partitioned table"}, {attView, "view"},
		{attMatview, "materialized view"}, {attIndex, "index"}, {attPartitionedIndex, "partitioned index"},
		{attCompositeType, "composite type"}, {attForeignTable, "foreign table"}, {attSequence, "sequence"},
	}
	var kinds []string
	for _, n := range names {
		// A table takes in its partitioned kind.
		if targets&n.t == 0 || n.t == attPartitionedTable && targets&attTable != 0 {
			continue
		}
		kinds = append(kinds, n.name)
	}
	switch len(kinds) {
	case 0:
		return "of the wrong type"
	case 1:
		return "a " + kinds[0]
	case 2:
		return "a " + kinds[0] + " or " + kinds[1]
	}
	return "a " + strings.Join(kinds[:len(kinds)-1], ", ") + ", or " + kinds[len(kinds)-1]
}
