package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/metadata"
)

// DefinitionFile is one file of a multi-file SDL rendering.
type DefinitionFile struct {
	// Name is the file's path, such as "tables/t.sql".
	Name string
	// Content is the file's SDL.
	Content string
}

// MultiFileDefinition renders the database schema as one SDL file per object,
// using a FLAT layout (MariaDB has no schema namespace — schema == database):
//
//	tables/{table}.sql        CREATE TABLE + inline indexes/FKs/checks/generated cols/partitions/options
//	views/{view}.sql          CREATE OR REPLACE VIEW (own-database qualifier stripped)
//	functions/{fn}.sql        CREATE FUNCTION
//	procedures/{proc}.sql     CREATE PROCEDURE
//	packages/{pkg}.sql        CREATE PACKAGE and CREATE PACKAGE BODY
//	triggers/{trigger}.sql    CREATE TRIGGER
//	events/{event}.sql        CREATE EVENT
//
// Each file's content is byte-identical to that object's slice of the single-file SDL
// (getSDLFormat): the SAME per-object writers (writeTableSDL, writeRoutineSDL,
// writeViewSDL, writeTriggerSDL, writeEventSDL) produce the content, so single-file and
// multi-file always agree. Objects are emitted sorted by name for deterministic output,
// so concatenating the files in order yields the statement set the single-file SDL
// carries. A snapshot with no schema yields an empty, non-nil slice.
func MultiFileDefinition(meta *metadata.DatabaseSchemaMetadata) ([]DefinitionFile, error) {
	if len(meta.Schemas) == 0 {
		return []DefinitionFile{}, nil
	}

	// Every writer below only reads the snapshot, so a caller may pass a shared pointer.
	sm := meta.Schemas[0]

	var files []DefinitionFile
	names := newFileNameAllocator()

	// Sequences (sorted by name), ahead of the tables whose defaults may read them.
	sequences := make([]*metadata.SequenceMetadata, 0, len(sm.Sequences))
	for _, sequence := range sm.Sequences {
		if !sequence.SkipDump {
			sequences = append(sequences, sequence)
		}
	}
	slices.SortFunc(sequences, func(a, b *metadata.SequenceMetadata) int { return cmp.Compare(a.Name, b.Name) })
	for _, sequence := range sequences {
		var buf strings.Builder
		if err := writeCreateSequence(&buf, sequence); err != nil {
			return nil, err
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("sequences", sequence.Name),
			Content: buf.String(),
		})
	}

	// Tables (sorted by name). Each file is the writeTableSDL output — CREATE TABLE with
	// inline indexes / foreign keys / checks / generated columns / partitions / options.
	tables := make([]*metadata.TableMetadata, 0, len(sm.Tables))
	for _, table := range sm.Tables {
		if table.SkipDump {
			continue
		}
		tables = append(tables, table)
	}
	slices.SortFunc(tables, func(a, b *metadata.TableMetadata) int { return cmp.Compare(a.Name, b.Name) })
	for _, table := range tables {
		var buf strings.Builder
		if err := writeTableSDL(&buf, meta.Name, table); err != nil {
			return nil, err
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("tables", table.Name),
			Content: buf.String(),
		})
	}

	// Functions (sorted by name). writeRoutineSDL emits the canonical CREATE FUNCTION.
	functions := make([]*metadata.FunctionMetadata, 0, len(sm.Functions))
	for _, function := range sm.Functions {
		if function.SkipDump {
			continue
		}
		functions = append(functions, function)
	}
	slices.SortFunc(functions, func(a, b *metadata.FunctionMetadata) int { return cmp.Compare(a.Name, b.Name) })
	for _, function := range functions {
		var buf strings.Builder
		if err := writeRoutineSDL(&buf, function.Definition, function.SqlMode); err != nil {
			return nil, err
		}
		// A routine whose definition is empty produces no content; skip its file so the
		// concatenation stays byte-identical to the single-file dump.
		if buf.Len() == 0 {
			continue
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("functions", function.Name),
			Content: buf.String(),
		})
	}

	// Procedures (sorted by name). writeRoutineSDL emits the canonical CREATE PROCEDURE.
	procedures := make([]*metadata.ProcedureMetadata, 0, len(sm.Procedures))
	for _, procedure := range sm.Procedures {
		if procedure.SkipDump {
			continue
		}
		procedures = append(procedures, procedure)
	}
	slices.SortFunc(procedures, func(a, b *metadata.ProcedureMetadata) int { return cmp.Compare(a.Name, b.Name) })
	for _, procedure := range procedures {
		var buf strings.Builder
		if err := writeRoutineSDL(&buf, procedure.Definition, procedure.SqlMode); err != nil {
			return nil, err
		}
		if buf.Len() == 0 {
			continue
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("procedures", procedure.Name),
			Content: buf.String(),
		})
	}

	for _, pkg := range sortedPackages(sm) {
		var buf strings.Builder
		if err := writePackageSDL(&buf, pkg); err != nil {
			return nil, err
		}
		if buf.Len() == 0 {
			continue
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("packages", pkg.Name),
			Content: buf.String(),
		})
	}

	// Views (sorted by name). writeViewSDL strips the dumped database's own qualifier from
	// the body, matching the single-file form.
	views := make([]*metadata.ViewMetadata, 0, len(sm.Views))
	for _, view := range sm.Views {
		if view.SkipDump {
			continue
		}
		views = append(views, view)
	}
	slices.SortFunc(views, func(a, b *metadata.ViewMetadata) int { return cmp.Compare(a.Name, b.Name) })
	for _, view := range views {
		var buf strings.Builder
		if err := writeViewSDL(&buf, meta.Name, view); err != nil {
			return nil, err
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("views", view.Name),
			Content: buf.String(),
		})
	}

	// Triggers hang off tables (TableMetadata.Triggers); emit them in deterministic
	// order — the same traversal getSDLFormat uses. Each file carries a
	// single CREATE TRIGGER.
	for _, table := range tables {
		triggers := make([]*metadata.TriggerMetadata, 0, len(table.Triggers))
		for _, trigger := range table.Triggers {
			if trigger.SkipDump {
				continue
			}
			triggers = append(triggers, trigger)
		}
		follows := sortTriggersSDL(triggers)
		for _, trigger := range triggers {
			var buf strings.Builder
			if err := writeTriggerSDL(&buf, table.Name, trigger, follows[trigger]); err != nil {
				return nil, err
			}
			files = append(files, DefinitionFile{
				Name:    names.alloc("triggers", trigger.Name),
				Content: buf.String(),
			})
		}
	}

	// Events (sorted by name). writeEventSDL strips the DEFINER and emits the canonical
	// CREATE EVENT.
	events := make([]*metadata.EventMetadata, 0, len(sm.Events))
	events = append(events, sm.Events...)
	slices.SortFunc(events, func(a, b *metadata.EventMetadata) int { return cmp.Compare(a.Name, b.Name) })
	for _, event := range events {
		var buf strings.Builder
		if err := writeEventSDL(&buf, event); err != nil {
			return nil, err
		}
		if buf.Len() == 0 {
			continue
		}
		files = append(files, DefinitionFile{
			Name:    names.alloc("events", event.Name),
			Content: buf.String(),
		})
	}

	return files, nil
}

// fileNameAllocator maps object names to safe, unique "<dir>/<name>.sql" file paths.
// MariaDB identifiers permit characters that are unsafe or ambiguous in a file path — '/'
// (path separator), backticks, spaces, dots, control chars — and are case sensitive on
// some platforms while file systems may be case insensitive. The allocator sanitizes the
// name into a safe stem and appends a numeric suffix on any collision (within a
// directory, case-insensitively) so distinct objects never share a path.
type fileNameAllocator struct {
	// taken holds every lower-cased "<dir>/<stem>" already handed out — both base stems
	// and generated "<stem>_N" suffixes — so a real object whose sanitized name equals a
	// previously generated suffix (e.g. tables `Foo`, `foo`, `foo_1`) cannot be assigned a
	// colliding path.
	taken map[string]bool
}

func newFileNameAllocator() *fileNameAllocator {
	return &fileNameAllocator{taken: make(map[string]bool)}
}

// alloc returns a unique "<dir>/<safe-name>.sql" path for objectName within dir. Every
// returned stem — the base stem AND any generated "<stem>_N" — is reserved, and generation
// retries until a truly-unused stem is found, so two objects never share a path even when a
// real name sanitizes to a value equal to another object's generated suffix.
func (a *fileNameAllocator) alloc(dir, objectName string) string {
	base := sanitizeFileStem(objectName)
	stem := base
	for n := 1; a.taken[strings.ToLower(dir+"/"+stem)]; n++ {
		stem = fmt.Sprintf("%s_%d", base, n)
	}
	a.taken[strings.ToLower(dir+"/"+stem)] = true
	return fmt.Sprintf("%s/%s.sql", dir, stem)
}

// sanitizeFileStem turns an object name into a file-name-safe stem. It replaces every
// character that is not a portable file-name character (ASCII letter, digit, '-', '_') —
// including '/', '\\', backticks, spaces, dots, and control bytes — with '_', collapses
// runs of '_' introduced by the replacement, and falls back to "_" for a name that
// sanitizes to empty. De-duplication of the resulting stems is handled by the caller.
func sanitizeFileStem(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	prevUnderscore := false
	for _, r := range name {
		safe := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_'
		if safe {
			b.WriteRune(r)
			prevUnderscore = false
			continue
		}
		// Collapse consecutive replacements so "a b" and "a  b" do not both become "a_b"
		// while "a__b" (a real name) is preserved as-is above.
		if !prevUnderscore {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	stem := b.String()
	// Trim replacement underscores that landed at the very edges (e.g. a leading '.' or a
	// trailing space) so the stem is tidy; interior and originally-present underscores stay.
	stem = strings.Trim(stem, "_")
	if stem == "" {
		return "_"
	}
	return stem
}
