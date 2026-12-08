package analysis

import (
	"context"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/catalog"
)

var _ analysis.SDLMigrator = Engine

// SDLMigration returns the migration catalog.BuildSDLMigrationPlan plans, in
// catalogs of the release request.EngineVersion names (catalog.ParseVersion):
// PostgreSQL 18's for an 18 server, 17's for an earlier or unknown one.
func (engine) SDLMigration(_ context.Context, request analysis.SDLMigrationRequest) (string, error) {
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return "", err
	}
	return plan.SQL(), nil
}

// SDLChanges reports the drops and the view and function replacements in the
// plan. A function op's name is its schema-qualified signature.
func (engine) SDLChanges(_ context.Context, request analysis.SDLMigrationRequest) ([]analysis.SDLFinding, error) {
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return nil, err
	}
	recreated := recreatedIndexes(plan.Ops)
	var findings []analysis.SDLFinding
	for _, op := range plan.Ops {
		switch op.Type {
		case catalog.OpDropSchema:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping schema '%s' will result in data loss.", op.ObjectName)))
		case catalog.OpDropTable:
			switch {
			case strings.HasPrefix(op.SQL, "DROP SERVER "):
				findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping server '%s' will drop the foreign tables and user mappings that use it.", op.ObjectName)))
			case strings.HasPrefix(op.SQL, "DROP FOREIGN DATA WRAPPER "):
				findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping foreign data wrapper '%s' will drop the servers that use it.", op.ObjectName)))
			default:
				findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping table '%s.%s' will result in data loss.", op.SchemaName, op.ObjectName)))
			}
		case catalog.OpDropColumn:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping column from table '%s.%s' will result in data loss.", op.SchemaName, opTable(op))))
		case catalog.OpDropView:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping view '%s.%s' will affect dependent objects.", op.SchemaName, op.ObjectName)))
		case catalog.OpDropFunction:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping function '%s' will affect dependent objects.", op.ObjectName)))
		case catalog.OpDropSequence:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping sequence '%s.%s' may affect auto-increment columns.", op.SchemaName, op.ObjectName)))
		case catalog.OpDropType:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping type '%s.%s' will affect columns using this type.", op.SchemaName, op.ObjectName)))
		case catalog.OpDropTrigger:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping trigger '%s' on '%s.%s'.", op.ObjectName, op.SchemaName, op.ParentObject)))
		case catalog.OpDropConstraint:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping constraint from table '%s.%s'.", op.SchemaName, opTable(op))))
		case catalog.OpDropIndex:
			if !recreated[op.SchemaName+"."+op.ObjectName] {
				findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping index '%s.%s'.", op.SchemaName, op.ObjectName)))
			}
		case catalog.OpDropPolicy:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping policy '%s' on '%s.%s'.", op.ObjectName, op.SchemaName, op.ParentObject)))
		case catalog.OpDropRule:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping rule '%s' on '%s.%s'.", op.ObjectName, op.SchemaName, op.ParentObject)))
		case catalog.OpDropExtension:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping extension '%s' will affect objects that use it.", op.ObjectName)))
		case catalog.OpDropEventTrigger:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping event trigger '%s'.", op.ObjectName)))
		case catalog.OpDropCollation:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping collation '%s.%s' will affect columns using it.", op.SchemaName, op.ObjectName)))
		case catalog.OpDropAccessMethod:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping access method '%s'.", op.ObjectName)))
		case catalog.OpAlterView:
			// The other view alters change a materialized view in place or
			// carry only a warning.
			if strings.HasPrefix(op.SQL, "CREATE OR REPLACE") {
				findings = append(findings, analysis.SDLReplaceFinding(fmt.Sprintf("View '%s.%s' definition will be replaced.", op.SchemaName, op.ObjectName)))
			}
		case catalog.OpAlterFunction:
			findings = append(findings, analysis.SDLReplaceFinding(fmt.Sprintf("Function '%s' definition will be replaced.", op.ObjectName)))
		default:
		}
	}
	return findings, nil
}

func sdlMigrationPlan(request analysis.SDLMigrationRequest) (*catalog.MigrationPlan, error) {
	return catalog.BuildSDLMigrationPlan(request.Source, request.Target, catalog.SDLMigrationOptions{
		SkipSchemas: request.SkipSchemas,
		Version:     catalog.ParseVersion(request.EngineVersion),
	})
}

// opTable returns the table a column or constraint op changes: some ops name
// it in ParentObject and the constraint in ObjectName, others name the table
// in ObjectName alone.
func opTable(op catalog.MigrationOp) string {
	if op.ParentObject != "" {
		return op.ParentObject
	}
	return op.ObjectName
}

// recreatedIndexes returns the schema-qualified names of the indexes the plan
// creates; dropping one of those rebuilds it rather than removing it.
func recreatedIndexes(ops []catalog.MigrationOp) map[string]bool {
	created := make(map[string]bool)
	for _, op := range ops {
		if op.Type == catalog.OpCreateIndex {
			created[op.SchemaName+"."+op.ObjectName] = true
		}
	}
	return created
}
