package analysis

import (
	"context"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/catalog"
)

var _ analysis.SDLMigrator = Engine

// SDLMigration returns the migration catalog.BuildSDLMigrationPlan plans.
func (engine) SDLMigration(_ context.Context, request analysis.SDLMigrationRequest) (string, error) {
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return "", err
	}
	return plan.SQL(), nil
}

// SDLChanges reports the drops and the function replacements in the plan. A
// function op's name is its schema-qualified signature.
func (engine) SDLChanges(_ context.Context, request analysis.SDLMigrationRequest) ([]analysis.SDLFinding, error) {
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return nil, err
	}
	var findings []analysis.SDLFinding
	for _, op := range plan.Ops {
		switch op.Type {
		case catalog.OpDropSchema:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping schema '%s' will result in data loss.", op.ObjectName)))
		case catalog.OpDropTable:
			findings = append(findings, analysis.SDLDropFinding(fmt.Sprintf("Dropping table '%s.%s' will result in data loss.", op.SchemaName, op.ObjectName)))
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
		case catalog.OpAlterFunction:
			findings = append(findings, analysis.SDLReplaceFinding(fmt.Sprintf("Function '%s' definition will be replaced.", op.ObjectName)))
		default:
		}
	}
	return findings, nil
}

func sdlMigrationPlan(request analysis.SDLMigrationRequest) (*catalog.MigrationPlan, error) {
	return catalog.BuildSDLMigrationPlan(request.Source, request.Target, catalog.SDLMigrationOptions{SkipSchemas: request.SkipSchemas})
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
