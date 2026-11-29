package analysis

import (
	"fmt"
	"strings"
)

// sdlLine is the 1-based line of byte offset start in text, counting CR, LF
// and CRLF each as one line break. An offset outside text is clamped to it.
func sdlLine(text string, start int) int {
	start = max(0, min(start, len(text)))
	line := 1
	for i := 0; i < start; i++ {
		switch text[i] {
		case '\r':
			line++
		case '\n':
			if i == 0 || text[i-1] != '\r' {
				line++
			}
		default:
		}
	}
	return line
}

// renderSDLStyleFinding sets the Line, Title and Content of a CheckSDLStyle
// finding in sql. A node's line counts CR as a line break, but a statement's
// counts only LF.
func renderSDLStyleFinding(sql string, f *SDLFinding) {
	if f.Start >= 0 {
		f.Line = sdlLine(sql, f.Start)
	} else {
		f.Line = strings.Count(sql[:f.StatementStart], "\n") + 1
	}
	f.Title = "sdl.require-schema-name"
	switch f.Code {
	case SDLTableWithoutSchema:
		f.Content = sdlObjectWithoutSchema("Table", f.Table, "created", "CREATE TABLE", " (...);")
	case SDLColumnForeignKeyWithoutSchema:
		f.Content = fmt.Sprintf(
			"Column '%s' in table '%s' has a foreign key reference to table '%s' without explicit schema name.\n\n"+
				"SDL requires all table references in foreign keys to specify their schema explicitly.\n"+
				"Note: Foreign keys should be defined at table level, not column level.\n\n"+
				"Example - Instead of:\n"+
				"  CREATE TABLE %s (\n"+
				"    %s INTEGER REFERENCES %s(id)\n"+
				"  );\n\n"+
				"Use table-level constraint with schema:\n"+
				"  CREATE TABLE %s (\n"+
				"    %s INTEGER,\n"+
				"    CONSTRAINT fk_name FOREIGN KEY (%s) REFERENCES schema_name.%s(id)\n"+
				"  );",
			f.Column, f.Table, f.RefTable,
			f.Table, f.Column, f.RefTable,
			f.Table, f.Column, f.Column, f.RefTable,
		)
	case SDLColumnConstraint:
		exampleConstraint := f.ConstraintTypes[0]
		f.Title = "sdl.disallow-column-constraint"
		f.Content = fmt.Sprintf(
			"Column '%s' in table '%s' has disallowed column-level constraint(s): %v.\n\n"+
				"SDL only allows NOT NULL, DEFAULT, and GENERATED constraints at the column level.\n"+
				"PRIMARY KEY, UNIQUE, CHECK, and FOREIGN KEY constraints must be defined at the table level.\n\n"+
				"Example - Instead of:\n"+
				"  CREATE TABLE %s (\n"+
				"    %s INTEGER %s\n"+
				"  );\n\n"+
				"Use table-level constraint:\n"+
				"  CREATE TABLE %s (\n"+
				"    %s INTEGER,\n"+
				"    CONSTRAINT constraint_name %s (%s)\n"+
				"  );",
			f.Column, f.Table, f.ConstraintTypes,
			f.Table, f.Column, exampleConstraint,
			f.Table, f.Column, exampleConstraint, f.Column,
		)
	case SDLUnnamedConstraint:
		constraintExample := sdlTableConstraintExample(f.ConstraintType)
		f.Title = "sdl.require-constraint-name"
		f.Content = fmt.Sprintf(
			"Table '%s' has a %s constraint without an explicit name.\n\n"+
				"SDL requires all table constraints to have explicit names using the CONSTRAINT keyword.\n\n"+
				"Example - Instead of:\n"+
				"  CREATE TABLE %s (\n"+
				"    id INTEGER,\n"+
				"    %s\n"+
				"  );\n\n"+
				"Use named constraint:\n"+
				"  CREATE TABLE %s (\n"+
				"    id INTEGER,\n"+
				"    CONSTRAINT constraint_name %s\n"+
				"  );",
			f.Table, f.ConstraintType,
			f.Table, constraintExample,
			f.Table, constraintExample,
		)
	case SDLForeignKeyWithoutSchema:
		f.Content = fmt.Sprintf(
			"Foreign key constraint in table '%s' references table '%s' without explicit schema name.\n\n"+
				"SDL requires all table references in foreign keys to specify their schema explicitly.\n\n"+
				"Example - Instead of:\n"+
				"  CREATE TABLE %s (\n"+
				"    ...\n"+
				"    CONSTRAINT fk_name FOREIGN KEY (column) REFERENCES %s(id)\n"+
				"  );\n\n"+
				"Use:\n"+
				"  CREATE TABLE %s (\n"+
				"    ...\n"+
				"    CONSTRAINT fk_name FOREIGN KEY (column) REFERENCES schema_name.%s(id)\n"+
				"  );",
			f.Table, f.RefTable,
			f.Table, f.RefTable,
			f.Table, f.RefTable,
		)
	case SDLUnnamedIndex:
		f.Title = "sdl.require-index-name"
		f.Content = "Index is created without an explicit name.\n\n" +
			"SDL requires all indexes to have explicit names.\n\n" +
			"Example - Instead of:\n" +
			"  CREATE INDEX ON table_name (column);\n\n" +
			"Use:\n" +
			"  CREATE INDEX idx_table_column ON table_name (column);"
	case SDLIndexWithoutSchema:
		if f.Name != "" {
			f.Content = fmt.Sprintf(
				"Index '%s' is created on table '%s' without explicit schema name.\n\n"+
					"SDL requires all objects to specify their schema explicitly.\n\n"+
					"Example - Instead of:\n"+
					"  CREATE INDEX %s ON %s (...);\n\n"+
					"Use:\n"+
					"  CREATE INDEX %s ON schema_name.%s (...);",
				f.Name, f.Table,
				f.Name, f.Table,
				f.Name, f.Table,
			)
		} else {
			f.Content = fmt.Sprintf(
				"Index is created on table '%s' without explicit schema name.\n\n"+
					"SDL requires all objects to specify their schema explicitly.\n\n"+
					"Example - Use:\n"+
					"  CREATE INDEX idx_name ON schema_name.%s (...);",
				f.Table,
				f.Table,
			)
		}
	case SDLViewWithoutSchema:
		f.Content = sdlObjectWithoutSchema("View", f.Name, "created", "CREATE VIEW", " AS ...;")
	case SDLSequenceWithoutSchema:
		f.Content = sdlObjectWithoutSchema("Sequence", f.Name, "created", "CREATE SEQUENCE", " ...;")
	case SDLFunctionWithoutSchema:
		f.Content = sdlObjectWithoutSchema("Function", f.Name, "created", "CREATE FUNCTION", "(...) ...;")
	case SDLAlterSequenceWithoutSchema:
		f.Content = sdlObjectWithoutSchema("Sequence", f.Name, "altered", "ALTER SEQUENCE", " ...;")
	default:
	}
}

func sdlObjectWithoutSchema(kind, name, action, stmtPrefix, stmtSuffix string) string {
	return fmt.Sprintf(
		"%s '%s' is %s without explicit schema name.\n\n"+
			"SDL requires all objects to specify their schema explicitly.\n\n"+
			"Example - Instead of:\n"+
			"  %s %s%s\n\n"+
			"Use:\n"+
			"  %s schema_name.%s%s",
		kind, name, action,
		stmtPrefix, name, stmtSuffix,
		stmtPrefix, name, stmtSuffix,
	)
}

func sdlTableConstraintExample(constraintType string) string {
	switch constraintType {
	case "PRIMARY KEY":
		return "PRIMARY KEY (id)"
	case "UNIQUE":
		return "UNIQUE (column)"
	case "CHECK":
		return "CHECK (condition)"
	case "FOREIGN KEY":
		return "FOREIGN KEY (column) REFERENCES other_table(id)"
	default:
		return "..."
	}
}

// renderSDLIntegrityFinding sets the Line, Title and Content of a
// CheckSDLIntegrity finding in the file at path; texts holds every file's
// text by path. A finding without a location is on line 1, and one without a
// first definition cites line 0 for it.
func renderSDLIntegrityFinding(texts map[string]string, path string, f *SDLFinding) {
	fileLine := func(path string, start int) int {
		if start < 0 {
			return 1
		}
		return sdlLine(texts[path], start)
	}
	line := fileLine(path, f.Start)
	firstLine := 0
	if f.First != nil {
		firstPath := f.First.Path
		if firstPath == "" {
			firstPath = path
		}
		firstLine = fileLine(firstPath, f.First.Start)
	}
	f.Line = line
	switch f.Code {
	case SDLSyntaxError:
		f.Line = 0
		f.Title = "SQL syntax error"
		f.Content = fmt.Sprintf("Failed to parse SQL in file '%s': %v", path, f.Detail)
	case SDLDuplicateTable:
		f.Title = "Duplicate table name"
		f.Content = fmt.Sprintf(
			"Table '%s.%s' is defined multiple times in the SDL.\n\n"+
				"First definition at line %d\n"+
				"Duplicate definition at line %d\n\n"+
				"Each table can only be defined once per schema.",
			f.Schema, f.Table, firstLine, line,
		)
	case SDLDuplicateColumn:
		f.Title = "Duplicate column name"
		f.Content = fmt.Sprintf(
			"Column '%s' is defined multiple times in table '%s.%s'.\n\n"+
				"Each column can only be defined once per table.",
			f.Column, f.Schema, f.Table,
		)
	case SDLDuplicateConstraint:
		scope := "table"
		scopeDetail := "PostgreSQL requires CHECK and FOREIGN KEY constraint names to be unique within a table."
		if f.ConstraintType == "PRIMARY KEY" || f.ConstraintType == "UNIQUE" {
			scope = "schema"
			scopeDetail = "PostgreSQL requires PRIMARY KEY and UNIQUE constraint names to be unique within a schema."
		}
		f.Title = "Duplicate constraint name"
		f.Content = fmt.Sprintf(
			"Constraint '%s' is defined multiple times in %s '%s'.\n\n"+
				"First definition: %s on table '%s' (line %d)\n"+
				"Duplicate definition: %s on table '%s' (line %d)\n\n"+
				"%s\n"+
				"Use different names or let PostgreSQL generate unique names automatically.",
			f.Name, scope, f.Schema,
			f.First.ConstraintType, f.First.Table, firstLine,
			f.ConstraintType, f.Table, line,
			scopeDetail,
		)
	case SDLDuplicateIndex:
		f.Title = "Duplicate index name"
		f.Content = fmt.Sprintf(
			"Index '%s.%s' is defined multiple times in the SDL.\n\n"+
				"First definition at line %d\n"+
				"Duplicate definition at line %d\n\n"+
				"Each index name must be unique within a schema.",
			f.Schema, f.Name, firstLine, line,
		)
	case SDLDuplicateTableAcrossFiles:
		f.Title, f.Content = sdlDuplicateAcrossFiles("Table", "table", f.Schema, f.Table, f.First.Path, firstLine, path, line)
	case SDLDuplicateIndexAcrossFiles:
		f.Title, f.Content = sdlDuplicateAcrossFiles("Index", "index", f.Schema, f.Name, f.First.Path, firstLine, path, line)
	case SDLDuplicateViewAcrossFiles:
		f.Title, f.Content = sdlDuplicateAcrossFiles("View", "view", f.Schema, f.Name, f.First.Path, firstLine, path, line)
	case SDLDuplicateConstraintAcrossFiles:
		f.Title = "Duplicate constraint name across files"
		f.Content = fmt.Sprintf(
			"Constraint '%s' in schema '%s' is defined in multiple SDL files.\n\n"+
				"First definition: %s on table '%s' in %s (line %d)\n"+
				"Duplicate definition: %s on table '%s' in %s (line %d)\n\n"+
				"PostgreSQL requires PRIMARY KEY and UNIQUE constraint names to be unique within a schema.\n"+
				"Each constraint must be defined in exactly one file in the SDL project.",
			f.Name, f.Schema,
			f.First.ConstraintType, f.First.Table, f.First.Path, firstLine,
			f.ConstraintType, f.Table, path, line,
		)
	case SDLMultiplePrimaryKeys:
		var pkDescriptions []string
		for i, pk := range f.PrimaryKeys {
			pkDescriptions = append(pkDescriptions, fmt.Sprintf("  %d. %s at line %d", i+1, sdlConstraintName(pk.Name), fileLine(path, pk.Start)))
		}
		f.Title = "Multiple primary keys defined"
		f.Content = fmt.Sprintf(
			"Table '%s.%s' has multiple PRIMARY KEY constraints defined.\n\n"+
				"Found %d primary key constraints:\n%s\n\n"+
				"A table can only have one PRIMARY KEY constraint.\n"+
				"If you need to enforce uniqueness on multiple column combinations, use UNIQUE constraints instead.",
			f.Schema, f.Table,
			len(f.PrimaryKeys),
			strings.Join(pkDescriptions, "\n"),
		)
	case SDLForeignKeyTableNotFound:
		f.Title = "Foreign key references non-existent table"
		f.Content = fmt.Sprintf(
			"Foreign key constraint '%s' on table '%s.%s' references table '%s.%s' which does not exist in any SDL file.\n\n"+
				"Foreign key columns: %s\n\n"+
				"Make sure the referenced table is defined in one of the SDL files.",
			sdlConstraintName(f.Name),
			f.Schema, f.Table,
			f.RefSchema, f.RefTable,
			sdlJoinOr(f.Columns, "<none>"),
		)
	case SDLForeignKeyColumnNotFound:
		f.Title = "Foreign key references non-existent column"
		f.Content = fmt.Sprintf(
			"Foreign key constraint '%s' on table '%s.%s' references column '%s' in table '%s.%s', but this column does not exist.\n\n"+
				"Foreign key definition:\n"+
				"  Source column: %s.%s.%s\n"+
				"  Referenced column: %s.%s.%s (DOES NOT EXIST)\n\n"+
				"Available columns in '%s.%s': %s",
			sdlConstraintName(f.Name),
			f.Schema, f.Table,
			f.RefColumn,
			f.RefSchema, f.RefTable,
			f.Schema, f.Table, f.Column,
			f.RefSchema, f.RefTable, f.RefColumn,
			f.RefSchema, f.RefTable,
			sdlJoinOr(f.Columns, "<no columns>"),
		)
	case SDLViewDependencyNotFound:
		objectType := "table or view"
		f.Title = "View references non-existent table or view"
		f.Content = fmt.Sprintf(
			"View '%s.%s' (line %d) references %s '%s.%s' which does not exist in any SDL file.\n\n"+
				"Views must reference tables or views that are defined in the SDL project.\n\n"+
				"Fix: Define %s '%s.%s' in one of the SDL files, or remove the view if the object is external.",
			f.Schema, f.Name, line,
			objectType, f.RefSchema, f.RefTable,
			objectType, f.RefSchema, f.RefTable,
		)
	default:
	}
}

func sdlDuplicateAcrossFiles(titleKind, lowerKind, schema, name, firstPath string, firstLine int, path string, line int) (string, string) {
	title := fmt.Sprintf("Duplicate %s name across files", lowerKind)
	content := fmt.Sprintf(
		"%s '%s.%s' is defined in multiple SDL files.\n\n"+
			"First definition: %s (line %d)\n"+
			"Duplicate definition: %s (line %d)\n\n"+
			"Each %s must be defined in exactly one file in the SDL project.",
		titleKind, schema, name,
		firstPath, firstLine,
		path, line,
		lowerKind,
	)
	return title, content
}

func sdlConstraintName(name string) string {
	if name != "" {
		return name
	}
	return "<unnamed>"
}

func sdlJoinOr(items []string, empty string) string {
	if len(items) == 0 {
		return empty
	}
	return strings.Join(items, ", ")
}
