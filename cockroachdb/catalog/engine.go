package catalog

import (
	"context"
	"fmt"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Engine is CockroachDB's metadata migrator and definition writer. It lives
// here rather than in cockroachdb/analysis because this package imports that
// one.
var Engine engine

type engine struct{}

var _ omnianalysis.MetadataMigrator = Engine

func (engine) MetadataMigration(_ context.Context, request omnianalysis.MetadataMigrationRequest) (string, error) {
	return MetadataMigration(databaseMetadata(request.From), databaseMetadata(request.To), MetadataMigrationOptions{SkipSchemas: request.SkipSchemas})
}

func databaseMetadata(database *omnianalysis.Database) *metadatapb.DatabaseSchemaMetadata {
	if database == nil {
		return nil
	}
	return database.Metadata
}

var _ omnianalysis.SDLMigrator = Engine

// SDLMigration returns the migration BuildSDLMigrationPlan plans.
func (engine) SDLMigration(_ context.Context, request omnianalysis.SDLMigrationRequest) (string, error) {
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return "", err
	}
	return plan.SQL(), nil
}

// SDLChanges reports the drops and the function replacements in the plan.
func (engine) SDLChanges(_ context.Context, request omnianalysis.SDLMigrationRequest) ([]omnianalysis.SDLFinding, error) {
	plan, err := sdlMigrationPlan(request)
	if err != nil || plan == nil {
		return nil, err
	}
	var findings []omnianalysis.SDLFinding
	// A routine dropped and created again holds two ops; it is one replacement.
	replaced := make(map[string]bool)
	// Dropping an index the plan creates again on the same table rebuilds
	// it; index names are scoped to their table.
	recreated := make(map[string]bool)
	for _, op := range plan.Ops {
		if op.Type == OpCreateIndex {
			recreated[op.SchemaName+"."+op.ParentObject+"@"+op.ObjectName] = true
		}
	}
	for _, op := range plan.Ops {
		switch op.Type {
		case OpDropSchema:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping schema '%s' will result in data loss.", op.ObjectName)))
		case OpDropTable:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping table '%s.%s' will result in data loss.", op.SchemaName, op.ObjectName)))
		case OpDropColumn:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping column from table '%s.%s' will result in data loss.", op.SchemaName, op.ParentObject)))
		case OpDropView:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping view '%s.%s' will affect dependent objects.", op.SchemaName, op.ObjectName)))
		case OpDropFunction:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping function '%s.%s' will affect dependent objects.", op.SchemaName, op.ObjectName)))
		case OpDropSequence:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping sequence '%s.%s' may affect auto-increment columns.", op.SchemaName, op.ObjectName)))
		case OpDropType:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping type '%s.%s' will affect columns using this type.", op.SchemaName, op.ObjectName)))
		case OpDropConstraint:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping constraint from table '%s.%s'.", op.SchemaName, op.ParentObject)))
		case OpDropIndex:
			if !recreated[op.SchemaName+"."+op.ParentObject+"@"+op.ObjectName] {
				findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping index '%s.%s@%s'.", op.SchemaName, op.ParentObject, op.ObjectName)))
			}
		case OpDropExtension:
			findings = append(findings, omnianalysis.SDLDropFinding(fmt.Sprintf("Dropping extension '%s' will affect objects that use it.", op.ObjectName)))
		case OpAlterFunction:
			key := op.SchemaName + "." + op.ObjectName
			if replaced[key] {
				continue
			}
			replaced[key] = true
			findings = append(findings, omnianalysis.SDLReplaceFinding(fmt.Sprintf("Function '%s.%s' definition will be replaced.", op.SchemaName, op.ObjectName)))
		default:
		}
	}
	return findings, nil
}

func sdlMigrationPlan(request omnianalysis.SDLMigrationRequest) (*MigrationPlan, error) {
	return BuildSDLMigrationPlan(request.Source, request.Target, SDLMigrationOptions{SkipSchemas: request.SkipSchemas})
}

var (
	_ omnianalysis.DatabaseDefiner         = Engine
	_ omnianalysis.MultiFileDefiner        = Engine
	_ omnianalysis.SchemaDefiner           = Engine
	_ omnianalysis.TableDefiner            = Engine
	_ omnianalysis.ViewDefiner             = Engine
	_ omnianalysis.MaterializedViewDefiner = Engine
	_ omnianalysis.FunctionDefiner         = Engine
	_ omnianalysis.SequenceDefiner         = Engine
)

func (engine) DatabaseDefinition(database *metadatapb.DatabaseSchemaMetadata, options omnianalysis.DefinitionOptions) (string, error) {
	return DatabaseDefinition(database, DefinitionOptions{SDLFormat: options.SDLFormat})
}

func (engine) MultiFileDefinition(database *metadatapb.DatabaseSchemaMetadata) ([]omnianalysis.DefinitionFile, error) {
	return omnianalysis.DefinitionFiles(MultiFileDefinition(database))
}

func (engine) SchemaDefinition(schema *metadatapb.SchemaMetadata) (string, error) {
	return SchemaDefinition(schema)
}

func (engine) TableDefinition(schema string, table *metadatapb.TableMetadata, sequences []*metadatapb.SequenceMetadata) (string, error) {
	return TableDefinition(schema, table, sequences)
}

func (engine) ViewDefinition(schema string, view *metadatapb.ViewMetadata) (string, error) {
	return ViewDefinition(schema, view)
}

func (engine) MaterializedViewDefinition(schema string, view *metadatapb.MaterializedViewMetadata) (string, error) {
	return MaterializedViewDefinition(schema, view)
}

func (engine) FunctionDefinition(schema string, function *metadatapb.FunctionMetadata) (string, error) {
	return FunctionDefinition(schema, function)
}

func (engine) SequenceDefinition(schema string, sequence *metadatapb.SequenceMetadata) (string, error) {
	return SequenceDefinition(schema, sequence)
}
