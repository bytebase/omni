package analysis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/bytebase/omni/v1review/code"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mysql/catalog"
)

var _ analysis.SDLMigrator = Engine

// SDLMigration loads both texts under catalog.DefaultSDLDatabase, recreates
// routines, triggers and events under the session context request.Current
// records, and strips the synthetic qualifier from the result.
func (engine) SDLMigration(_ context.Context, request analysis.SDLMigrationRequest) (string, error) {
	if reason := unsupportedSDLVersion(request.EngineVersion); reason != "" {
		return "", errors.New(reason)
	}
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return "", err
	}
	return catalog.StripDatabaseContext(plan.SQL(), catalog.DefaultSDLDatabase), nil
}

// SDLChanges reports drops, column changes and object replacements. The
// catalog writes a view or event redefinition as a lone create and a routine
// or trigger redefinition as a drop and a create, so a create is a
// replacement when its object is dropped too or exists in request.Current.
func (engine) SDLChanges(_ context.Context, request analysis.SDLMigrationRequest) ([]analysis.SDLFinding, error) {
	if reason := unsupportedSDLVersion(request.EngineVersion); reason != "" {
		return []analysis.SDLFinding{{
			Code:    code.Unsupported,
			Error:   true,
			Title:   "MySQL version not supported",
			Content: reason,
		}}, nil
	}
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return nil, err
	}
	dropped := make(map[opName]bool)
	created := make(map[opName]bool)
	for _, op := range plan.Ops {
		if createOp, ok := dropToCreate[op.Type]; ok {
			dropped[opName{createOp, strings.ToLower(op.ObjectName)}] = true
		}
		if _, ok := replaceLabels[op.Type]; ok {
			created[opName{op.Type, strings.ToLower(op.ObjectName)}] = true
		}
	}
	var findings []analysis.SDLFinding
	for _, op := range plan.Ops {
		if op.Type == catalog.OpDropTable {
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping table '%s' will result in data loss.", op.ObjectName)))
			continue
		}
		if format, ok := tableDropMessages[op.Type]; ok {
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf(format, op.ParentObject, catalog.StripDatabaseContext(op.SQL, catalog.DefaultSDLDatabase))))
			continue
		}
		if createOp, ok := dropToCreate[op.Type]; ok {
			if !created[opName{createOp, strings.ToLower(op.ObjectName)}] {
				findings = append(findings, analysis.SDLDropFinding(dropObjectMessage(op)))
			}
			continue
		}
		if label, ok := replaceLabels[op.Type]; ok {
			if dropped[opName{op.Type, strings.ToLower(op.ObjectName)}] || objectExists(request.Current, op.Type, op.ObjectName) {
				findings = append(findings, analysis.SDLReplaceFinding(fmt.Sprintf("%s '%s' definition will be replaced.", label, op.ObjectName)))
			}
		}
	}
	return findings, nil
}

// unsupportedSDLVersion returns why the declarative path refuses a server
// older than 8.0, whose stored forms the catalog does not model, or "" when
// it accepts the version. An empty or unparsable version is accepted.
func unsupportedSDLVersion(engineVersion string) string {
	version := strings.TrimSpace(engineVersion)
	major, _, _ := strings.Cut(version, ".")
	if n, err := strconv.Atoi(major); err == nil && n < 8 {
		return fmt.Sprintf("declarative schema change requires MySQL 8.0 or later, but this instance runs MySQL %s", version)
	}
	return ""
}

func sdlMigrationPlan(request analysis.SDLMigrationRequest) (*catalog.MigrationPlan, error) {
	options := catalog.SDLMigrationOptions{Database: catalog.DefaultSDLDatabase}
	if request.Current != nil {
		options.SourceSessionContext = catalog.SessionContextMapFromMetadata(request.Current.Metadata)
	}
	return catalog.BuildSDLMigrationPlan(request.Source, request.Target, options)
}

// tableDropMessages covers the table-scoped ops, whose MigrationOp names the
// table in ParentObject and the sub-object only in its SQL.
var tableDropMessages = map[catalog.MigrationOpType]string{
	catalog.OpDropColumn:     "Dropping a column from table '%s' will result in data loss. (%s)",
	catalog.OpModifyColumn:   "Modifying a column on table '%s' may result in data loss. (%s)",
	catalog.OpDropIndex:      "Dropping an index on table '%s'. (%s)",
	catalog.OpDropConstraint: "Dropping a constraint on table '%s'. (%s)",
	catalog.OpDropForeignKey: "Dropping a foreign key on table '%s'. (%s)",
	catalog.OpDropCheck:      "Dropping a check constraint on table '%s'. (%s)",
}

var dropToCreate = map[catalog.MigrationOpType]catalog.MigrationOpType{
	catalog.OpDropView:      catalog.OpCreateView,
	catalog.OpDropFunction:  catalog.OpCreateFunction,
	catalog.OpDropProcedure: catalog.OpCreateProcedure,
	catalog.OpDropTrigger:   catalog.OpCreateTrigger,
	catalog.OpDropEvent:     catalog.OpCreateEvent,
}

var replaceLabels = map[catalog.MigrationOpType]string{
	catalog.OpCreateView:      "View",
	catalog.OpCreateFunction:  "Function",
	catalog.OpCreateProcedure: "Procedure",
	catalog.OpCreateTrigger:   "Trigger",
	catalog.OpCreateEvent:     "Event",
}

type opName struct {
	op   catalog.MigrationOpType
	name string
}

func dropObjectMessage(op catalog.MigrationOp) string {
	switch op.Type {
	case catalog.OpDropView:
		return fmt.Sprintf("Dropping view '%s' will affect dependent objects.", op.ObjectName)
	case catalog.OpDropFunction:
		return fmt.Sprintf("Dropping function '%s' will affect dependent objects.", op.ObjectName)
	case catalog.OpDropProcedure:
		return fmt.Sprintf("Dropping procedure '%s' will affect dependent objects.", op.ObjectName)
	case catalog.OpDropTrigger:
		return fmt.Sprintf("Dropping trigger '%s' on table '%s'.", op.ObjectName, op.ParentObject)
	case catalog.OpDropEvent:
		return fmt.Sprintf("Dropping event '%s'.", op.ObjectName)
	default:
		return ""
	}
}

// objectExists reports whether the current schema holds the object a create
// op makes. Routine, trigger and event names are case-insensitive.
func objectExists(current *analysis.Database, createOp catalog.MigrationOpType, name string) bool {
	if current == nil {
		return false
	}
	schema := current.Lookup(false).Schema("")
	if schema == nil {
		return false
	}
	switch createOp {
	case catalog.OpCreateView:
		return schema.View(name) != nil
	case catalog.OpCreateFunction:
		return schema.Function(name) != nil
	case catalog.OpCreateProcedure:
		// Matched by lower-cased name, as a procedure index keyed that way is.
		key := strings.ToLower(name)
		for _, procedure := range schema.Proto().GetProcedures() {
			if strings.ToLower(procedure.GetName()) == key {
				return true
			}
		}
		return false
	case catalog.OpCreateTrigger:
		for _, table := range schema.Proto().GetTables() {
			for _, trigger := range table.GetTriggers() {
				if strings.EqualFold(trigger.GetName(), name) {
					return true
				}
			}
		}
		return false
	case catalog.OpCreateEvent:
		for _, event := range schema.Proto().GetEvents() {
			if strings.EqualFold(event.GetName(), name) {
				return true
			}
		}
		return false
	default:
		return false
	}
}
