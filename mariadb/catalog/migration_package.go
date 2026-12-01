package catalog

import "fmt"

// generatePackageDDL turns SchemaDiff.Packages into DROP and CREATE ops. A
// package changes by DROP and CREATE: replacing a specification drops its body
// (mariadb:11.4.13), so a changed specification recreates both, and a body
// that alone changed is dropped and recreated. Each CREATE is the text the
// catalog holds, qualified by its database and run under the session it
// records. Drops and creates take a routine's phases and priorities:
// a view body may call a package's function.
func generatePackageDDL(diff *SchemaDiff) []MigrationOp {
	if diff == nil {
		return nil
	}
	var ops []MigrationOp
	for _, e := range diff.Packages {
		name := routineSortName(e.Database, e.Name)
		drop := func(body bool) {
			kw := "PACKAGE"
			if body {
				kw = "PACKAGE BODY"
			}
			ops = append(ops, MigrationOp{
				Type: OpDropPackage, Database: e.Database, ObjectName: e.Name,
				SQL:   fmt.Sprintf("DROP %s %s", kw, routineIdent(e.Database, e.Name)),
				Phase: PhasePre, Priority: priorityRoutineDrop, sortName: name,
			})
		}
		create := func(part *PackagePart) {
			if part == nil {
				return
			}
			sql := qualifiedText(part.Definition, e.Database)
			if part.HasSessionContext && sqlModeReadsAsText(part.SQLMode) {
				sql = delimitedText(sql)
			}
			if part.HasSessionContext {
				sql = renderWithSessionContext(sql, SessionContext{
					SQLMode:             part.SQLMode,
					CharacterSetClient:  part.CharacterSetClient,
					CollationConnection: part.CollationConnection,
				}, false)
			}
			ops = append(ops, MigrationOp{
				Type: OpCreatePackage, Database: e.Database, ObjectName: e.Name,
				SQL: sql, Phase: PhaseMain, Priority: priorityRoutine, sortName: name,
			})
		}
		switch {
		case e.Action == DiffDrop:
			drop(false)
		case e.Action == DiffAdd || packagePartChanged(e.From.Spec, e.To.Spec):
			if e.From != nil {
				drop(false)
			}
			create(e.To.Spec)
			create(e.To.Body)
		default:
			if e.From.Body != nil {
				drop(true)
			}
			create(e.To.Body)
		}
	}
	return ops
}
