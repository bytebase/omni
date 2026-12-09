package catalog

import (
	nodes "github.com/bytebase/omni/pg/ast"
)

// commandTag returns a raw statement's command tag, as PostgreSQL names it
// in messages such as "%s is not yet supported in unquoted SQL function
// body", or "???" for one it has no tag for.
//
// pg: src/backend/tcop/utility.c — CreateCommandTag
// pg: src/include/tcop/cmdtaglist.h
func commandTag(n nodes.Node) string {
	switch v := n.(type) {
	case *nodes.RawStmt:
		return commandTag(v.Stmt)
	case *nodes.InsertStmt:
		return "INSERT"
	case *nodes.DeleteStmt:
		return "DELETE"
	case *nodes.UpdateStmt:
		return "UPDATE"
	case *nodes.MergeStmt:
		return "MERGE"
	case *nodes.SelectStmt:
		return "SELECT"
	case *nodes.TransactionStmt:
		switch v.Kind {
		case nodes.TRANS_STMT_BEGIN:
			return "BEGIN"
		case nodes.TRANS_STMT_START:
			return "START TRANSACTION"
		case nodes.TRANS_STMT_COMMIT:
			return "COMMIT"
		case nodes.TRANS_STMT_ROLLBACK, nodes.TRANS_STMT_ROLLBACK_TO:
			return "ROLLBACK"
		case nodes.TRANS_STMT_SAVEPOINT:
			return "SAVEPOINT"
		case nodes.TRANS_STMT_RELEASE:
			return "RELEASE"
		case nodes.TRANS_STMT_PREPARE:
			return "PREPARE TRANSACTION"
		case nodes.TRANS_STMT_COMMIT_PREPARED:
			return "COMMIT PREPARED"
		case nodes.TRANS_STMT_ROLLBACK_PREPARED:
			return "ROLLBACK PREPARED"
		}
	case *nodes.DeclareCursorStmt:
		return "DECLARE CURSOR"
	case *nodes.ClosePortalStmt:
		if v.Portalname == "" {
			return "CLOSE CURSOR ALL"
		}
		return "CLOSE CURSOR"
	case *nodes.FetchStmt:
		if v.Ismove {
			return "MOVE"
		}
		return "FETCH"
	case *nodes.CreateDomainStmt:
		return "CREATE DOMAIN"
	case *nodes.CreateSchemaStmt:
		return "CREATE SCHEMA"
	case *nodes.CreateStmt:
		return "CREATE TABLE"
	case *nodes.CreateTableSpaceStmt:
		return "CREATE TABLESPACE"
	case *nodes.DropTableSpaceStmt:
		return "DROP TABLESPACE"
	case *nodes.AlterTableSpaceOptionsStmt:
		return "ALTER TABLESPACE"
	case *nodes.CreateExtensionStmt:
		return "CREATE EXTENSION"
	case *nodes.AlterExtensionStmt, *nodes.AlterExtensionContentsStmt:
		return "ALTER EXTENSION"
	case *nodes.CreateFdwStmt:
		return "CREATE FOREIGN DATA WRAPPER"
	case *nodes.AlterFdwStmt:
		return "ALTER FOREIGN DATA WRAPPER"
	case *nodes.CreateForeignServerStmt:
		return "CREATE SERVER"
	case *nodes.AlterForeignServerStmt:
		return "ALTER SERVER"
	case *nodes.CreateUserMappingStmt:
		return "CREATE USER MAPPING"
	case *nodes.AlterUserMappingStmt:
		return "ALTER USER MAPPING"
	case *nodes.DropUserMappingStmt:
		return "DROP USER MAPPING"
	case *nodes.CreateForeignTableStmt:
		return "CREATE FOREIGN TABLE"
	case *nodes.ImportForeignSchemaStmt:
		return "IMPORT FOREIGN SCHEMA"
	case *nodes.DropStmt:
		if tag := dropCommandTags[nodes.ObjectType(v.RemoveType)]; tag != "" {
			return tag
		}
	case *nodes.TruncateStmt:
		return "TRUNCATE TABLE"
	case *nodes.CommentStmt:
		return "COMMENT"
	case *nodes.SecLabelStmt:
		return "SECURITY LABEL"
	case *nodes.CopyStmt:
		return "COPY"
	case *nodes.RenameStmt:
		// A column's rename is tagged by its relation's type.
		if v.RenameType == nodes.OBJECT_COLUMN {
			return alterObjectTypeCommandTag(v.RelationType)
		}
		return alterObjectTypeCommandTag(v.RenameType)
	case *nodes.AlterObjectDependsStmt:
		return alterObjectTypeCommandTag(v.ObjectType)
	case *nodes.AlterObjectSchemaStmt:
		return alterObjectTypeCommandTag(v.ObjectType)
	case *nodes.AlterOwnerStmt:
		return alterObjectTypeCommandTag(v.ObjectType)
	case *nodes.AlterTableMoveAllStmt:
		return alterObjectTypeCommandTag(nodes.ObjectType(v.ObjType))
	case *nodes.AlterTableStmt:
		return alterObjectTypeCommandTag(nodes.ObjectType(v.ObjType))
	case *nodes.AlterDomainStmt:
		return "ALTER DOMAIN"
	case *nodes.AlterFunctionStmt:
		switch v.Objtype {
		case nodes.OBJECT_FUNCTION:
			return "ALTER FUNCTION"
		case nodes.OBJECT_PROCEDURE:
			return "ALTER PROCEDURE"
		case nodes.OBJECT_ROUTINE:
			return "ALTER ROUTINE"
		}
	case *nodes.GrantStmt:
		if v.IsGrant {
			return "GRANT"
		}
		return "REVOKE"
	case *nodes.GrantRoleStmt:
		if v.IsGrant {
			return "GRANT ROLE"
		}
		return "REVOKE ROLE"
	case *nodes.AlterDefaultPrivilegesStmt:
		return "ALTER DEFAULT PRIVILEGES"
	case *nodes.DefineStmt:
		switch v.Kind {
		case nodes.OBJECT_AGGREGATE:
			return "CREATE AGGREGATE"
		case nodes.OBJECT_OPERATOR:
			return "CREATE OPERATOR"
		case nodes.OBJECT_TYPE:
			return "CREATE TYPE"
		case nodes.OBJECT_TSPARSER:
			return "CREATE TEXT SEARCH PARSER"
		case nodes.OBJECT_TSDICTIONARY:
			return "CREATE TEXT SEARCH DICTIONARY"
		case nodes.OBJECT_TSTEMPLATE:
			return "CREATE TEXT SEARCH TEMPLATE"
		case nodes.OBJECT_TSCONFIGURATION:
			return "CREATE TEXT SEARCH CONFIGURATION"
		case nodes.OBJECT_COLLATION:
			return "CREATE COLLATION"
		case nodes.OBJECT_ACCESS_METHOD:
			return "CREATE ACCESS METHOD"
		}
	case *nodes.CompositeTypeStmt, *nodes.CreateEnumStmt, *nodes.CreateRangeStmt:
		return "CREATE TYPE"
	case *nodes.AlterEnumStmt:
		return "ALTER TYPE"
	case *nodes.ViewStmt:
		return "CREATE VIEW"
	case *nodes.CreateFunctionStmt:
		if v.Options != nil {
			for _, item := range v.Options.Items {
				if d, ok := item.(*nodes.DefElem); ok && d.Defname == "isProcedure" {
					return "CREATE PROCEDURE"
				}
			}
		}
		return "CREATE FUNCTION"
	case *nodes.IndexStmt:
		return "CREATE INDEX"
	case *nodes.RuleStmt:
		return "CREATE RULE"
	case *nodes.CreateSeqStmt:
		return "CREATE SEQUENCE"
	case *nodes.AlterSeqStmt:
		return "ALTER SEQUENCE"
	case *nodes.DoStmt:
		return "DO"
	case *nodes.CreatedbStmt:
		return "CREATE DATABASE"
	case *nodes.AlterDatabaseStmt, *nodes.AlterDatabaseRefreshCollStmt, *nodes.AlterDatabaseSetStmt:
		return "ALTER DATABASE"
	case *nodes.DropdbStmt:
		return "DROP DATABASE"
	case *nodes.NotifyStmt:
		return "NOTIFY"
	case *nodes.ListenStmt:
		return "LISTEN"
	case *nodes.UnlistenStmt:
		return "UNLISTEN"
	case *nodes.LoadStmt:
		return "LOAD"
	case *nodes.CallStmt:
		return "CALL"
	case *nodes.ClusterStmt:
		return "CLUSTER"
	case *nodes.VacuumStmt:
		if v.IsVacuumCmd {
			return "VACUUM"
		}
		return "ANALYZE"
	case *nodes.ExplainStmt:
		return "EXPLAIN"
	case *nodes.CreateTableAsStmt:
		switch v.Objtype {
		case nodes.OBJECT_TABLE:
			if v.IsSelectInto {
				return "SELECT INTO"
			}
			return "CREATE TABLE AS"
		case nodes.OBJECT_MATVIEW:
			return "CREATE MATERIALIZED VIEW"
		}
	case *nodes.RefreshMatViewStmt:
		return "REFRESH MATERIALIZED VIEW"
	case *nodes.AlterSystemStmt:
		return "ALTER SYSTEM"
	case *nodes.VariableSetStmt:
		switch v.Kind {
		case nodes.VAR_SET_VALUE, nodes.VAR_SET_CURRENT, nodes.VAR_SET_DEFAULT, nodes.VAR_SET_MULTI:
			return "SET"
		case nodes.VAR_RESET, nodes.VAR_RESET_ALL:
			return "RESET"
		}
	case *nodes.VariableShowStmt:
		return "SHOW"
	case *nodes.DiscardStmt:
		switch v.Target {
		case nodes.DISCARD_ALL:
			return "DISCARD ALL"
		case nodes.DISCARD_PLANS:
			return "DISCARD PLANS"
		case nodes.DISCARD_TEMP:
			return "DISCARD TEMP"
		case nodes.DISCARD_SEQUENCES:
			return "DISCARD SEQUENCES"
		}
	case *nodes.CreateTransformStmt:
		return "CREATE TRANSFORM"
	case *nodes.CreateTrigStmt:
		return "CREATE TRIGGER"
	case *nodes.CreateEventTrigStmt:
		return "CREATE EVENT TRIGGER"
	case *nodes.AlterEventTrigStmt:
		return "ALTER EVENT TRIGGER"
	case *nodes.CreatePLangStmt:
		return "CREATE LANGUAGE"
	case *nodes.CreateRoleStmt:
		return "CREATE ROLE"
	case *nodes.AlterRoleStmt, *nodes.AlterRoleSetStmt:
		return "ALTER ROLE"
	case *nodes.DropRoleStmt:
		return "DROP ROLE"
	case *nodes.DropOwnedStmt:
		return "DROP OWNED"
	case *nodes.ReassignOwnedStmt:
		return "REASSIGN OWNED"
	case *nodes.LockStmt:
		return "LOCK TABLE"
	case *nodes.ConstraintsSetStmt:
		return "SET CONSTRAINTS"
	case *nodes.CheckPointStmt:
		return "CHECKPOINT"
	case *nodes.ReindexStmt:
		return "REINDEX"
	case *nodes.CreateConversionStmt:
		return "CREATE CONVERSION"
	case *nodes.CreateCastStmt:
		return "CREATE CAST"
	case *nodes.CreateOpClassStmt:
		return "CREATE OPERATOR CLASS"
	case *nodes.CreateOpFamilyStmt:
		return "CREATE OPERATOR FAMILY"
	case *nodes.AlterOpFamilyStmt:
		return "ALTER OPERATOR FAMILY"
	case *nodes.AlterOperatorStmt:
		return "ALTER OPERATOR"
	case *nodes.AlterTypeStmt:
		return "ALTER TYPE"
	case *nodes.AlterTSDictionaryStmt:
		return "ALTER TEXT SEARCH DICTIONARY"
	case *nodes.AlterTSConfigurationStmt:
		return "ALTER TEXT SEARCH CONFIGURATION"
	case *nodes.CreatePolicyStmt:
		return "CREATE POLICY"
	case *nodes.AlterPolicyStmt:
		return "ALTER POLICY"
	case *nodes.CreateAmStmt:
		return "CREATE ACCESS METHOD"
	case *nodes.CreatePublicationStmt:
		return "CREATE PUBLICATION"
	case *nodes.AlterPublicationStmt:
		return "ALTER PUBLICATION"
	case *nodes.CreateSubscriptionStmt:
		return "CREATE SUBSCRIPTION"
	case *nodes.AlterSubscriptionStmt:
		return "ALTER SUBSCRIPTION"
	case *nodes.DropSubscriptionStmt:
		return "DROP SUBSCRIPTION"
	case *nodes.AlterCollationStmt:
		return "ALTER COLLATION"
	case *nodes.PrepareStmt:
		return "PREPARE"
	case *nodes.ExecuteStmt:
		return "EXECUTE"
	case *nodes.CreateStatsStmt:
		return "CREATE STATISTICS"
	case *nodes.AlterStatsStmt:
		return "ALTER STATISTICS"
	case *nodes.DeallocateStmt:
		if v.IsAll || v.Name == "" {
			return "DEALLOCATE ALL"
		}
		return "DEALLOCATE"
	}
	return "???"
}

// dropCommandTags are DROP's command tags by the type of object dropped.
//
// pg: src/backend/tcop/utility.c — CreateCommandTag (T_DropStmt)
var dropCommandTags = map[nodes.ObjectType]string{
	nodes.OBJECT_TABLE:           "DROP TABLE",
	nodes.OBJECT_SEQUENCE:        "DROP SEQUENCE",
	nodes.OBJECT_VIEW:            "DROP VIEW",
	nodes.OBJECT_MATVIEW:         "DROP MATERIALIZED VIEW",
	nodes.OBJECT_INDEX:           "DROP INDEX",
	nodes.OBJECT_TYPE:            "DROP TYPE",
	nodes.OBJECT_DOMAIN:          "DROP DOMAIN",
	nodes.OBJECT_COLLATION:       "DROP COLLATION",
	nodes.OBJECT_CONVERSION:      "DROP CONVERSION",
	nodes.OBJECT_SCHEMA:          "DROP SCHEMA",
	nodes.OBJECT_TSPARSER:        "DROP TEXT SEARCH PARSER",
	nodes.OBJECT_TSDICTIONARY:    "DROP TEXT SEARCH DICTIONARY",
	nodes.OBJECT_TSTEMPLATE:      "DROP TEXT SEARCH TEMPLATE",
	nodes.OBJECT_TSCONFIGURATION: "DROP TEXT SEARCH CONFIGURATION",
	nodes.OBJECT_FOREIGN_TABLE:   "DROP FOREIGN TABLE",
	nodes.OBJECT_EXTENSION:       "DROP EXTENSION",
	nodes.OBJECT_FUNCTION:        "DROP FUNCTION",
	nodes.OBJECT_PROCEDURE:       "DROP PROCEDURE",
	nodes.OBJECT_ROUTINE:         "DROP ROUTINE",
	nodes.OBJECT_AGGREGATE:       "DROP AGGREGATE",
	nodes.OBJECT_OPERATOR:        "DROP OPERATOR",
	nodes.OBJECT_LANGUAGE:        "DROP LANGUAGE",
	nodes.OBJECT_CAST:            "DROP CAST",
	nodes.OBJECT_TRIGGER:         "DROP TRIGGER",
	nodes.OBJECT_EVENT_TRIGGER:   "DROP EVENT TRIGGER",
	nodes.OBJECT_RULE:            "DROP RULE",
	nodes.OBJECT_FDW:             "DROP FOREIGN DATA WRAPPER",
	nodes.OBJECT_FOREIGN_SERVER:  "DROP SERVER",
	nodes.OBJECT_OPCLASS:         "DROP OPERATOR CLASS",
	nodes.OBJECT_OPFAMILY:        "DROP OPERATOR FAMILY",
	nodes.OBJECT_POLICY:          "DROP POLICY",
	nodes.OBJECT_TRANSFORM:       "DROP TRANSFORM",
	nodes.OBJECT_ACCESS_METHOD:   "DROP ACCESS METHOD",
	nodes.OBJECT_PUBLICATION:     "DROP PUBLICATION",
	nodes.OBJECT_STATISTIC_EXT:   "DROP STATISTICS",
}

// alterObjectTypeCommandTag returns ALTER's command tag for an object type.
//
// pg: src/backend/tcop/utility.c — AlterObjectTypeCommandTag
func alterObjectTypeCommandTag(t nodes.ObjectType) string {
	switch t {
	case nodes.OBJECT_AGGREGATE:
		return "ALTER AGGREGATE"
	case nodes.OBJECT_ATTRIBUTE, nodes.OBJECT_TYPE:
		return "ALTER TYPE"
	case nodes.OBJECT_CAST:
		return "ALTER CAST"
	case nodes.OBJECT_COLLATION:
		return "ALTER COLLATION"
	case nodes.OBJECT_COLUMN, nodes.OBJECT_TABLE, nodes.OBJECT_TABCONSTRAINT:
		return "ALTER TABLE"
	case nodes.OBJECT_CONVERSION:
		return "ALTER CONVERSION"
	case nodes.OBJECT_DATABASE:
		return "ALTER DATABASE"
	case nodes.OBJECT_DOMAIN, nodes.OBJECT_DOMCONSTRAINT:
		return "ALTER DOMAIN"
	case nodes.OBJECT_EXTENSION:
		return "ALTER EXTENSION"
	case nodes.OBJECT_FDW:
		return "ALTER FOREIGN DATA WRAPPER"
	case nodes.OBJECT_FOREIGN_SERVER:
		return "ALTER SERVER"
	case nodes.OBJECT_FOREIGN_TABLE:
		return "ALTER FOREIGN TABLE"
	case nodes.OBJECT_FUNCTION:
		return "ALTER FUNCTION"
	case nodes.OBJECT_INDEX:
		return "ALTER INDEX"
	case nodes.OBJECT_LANGUAGE:
		return "ALTER LANGUAGE"
	case nodes.OBJECT_LARGEOBJECT:
		return "ALTER LARGE OBJECT"
	case nodes.OBJECT_OPCLASS:
		return "ALTER OPERATOR CLASS"
	case nodes.OBJECT_OPERATOR:
		return "ALTER OPERATOR"
	case nodes.OBJECT_OPFAMILY:
		return "ALTER OPERATOR FAMILY"
	case nodes.OBJECT_POLICY:
		return "ALTER POLICY"
	case nodes.OBJECT_PROCEDURE:
		return "ALTER PROCEDURE"
	case nodes.OBJECT_ROLE:
		return "ALTER ROLE"
	case nodes.OBJECT_ROUTINE:
		return "ALTER ROUTINE"
	case nodes.OBJECT_RULE:
		return "ALTER RULE"
	case nodes.OBJECT_SCHEMA:
		return "ALTER SCHEMA"
	case nodes.OBJECT_SEQUENCE:
		return "ALTER SEQUENCE"
	case nodes.OBJECT_TABLESPACE:
		return "ALTER TABLESPACE"
	case nodes.OBJECT_TRIGGER:
		return "ALTER TRIGGER"
	case nodes.OBJECT_EVENT_TRIGGER:
		return "ALTER EVENT TRIGGER"
	case nodes.OBJECT_TSCONFIGURATION:
		return "ALTER TEXT SEARCH CONFIGURATION"
	case nodes.OBJECT_TSDICTIONARY:
		return "ALTER TEXT SEARCH DICTIONARY"
	case nodes.OBJECT_TSPARSER:
		return "ALTER TEXT SEARCH PARSER"
	case nodes.OBJECT_TSTEMPLATE:
		return "ALTER TEXT SEARCH TEMPLATE"
	case nodes.OBJECT_VIEW:
		return "ALTER VIEW"
	case nodes.OBJECT_MATVIEW:
		return "ALTER MATERIALIZED VIEW"
	case nodes.OBJECT_PUBLICATION:
		return "ALTER PUBLICATION"
	case nodes.OBJECT_SUBSCRIPTION:
		return "ALTER SUBSCRIPTION"
	case nodes.OBJECT_STATISTIC_EXT:
		return "ALTER STATISTICS"
	}
	return "???"
}
