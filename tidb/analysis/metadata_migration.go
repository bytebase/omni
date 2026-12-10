package analysis

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/catalog"
)

var (
	_ analysis.MetadataMigrator  = Engine
	_ analysis.MetadataExtractor = Engine
)

var metadataMigration = metadataMigrator{
	load: func(ctx context.Context, meta *metadata.DatabaseSchemaMetadata, database string) (*catalog.Catalog, []map[string]error, error) {
		c := catalog.New()
		report, err := c.LoadMetadataInto(ctx, meta, database)
		if err != nil {
			return nil, nil, err
		}
		return c, []map[string]error{report.Degraded, report.Missing, report.Incomplete}, nil
	},
	migration: func(from, to *catalog.Catalog) string {
		diff := catalog.Diff(from, to)
		if diff.IsEmpty() {
			return ""
		}
		return catalog.GenerateMigration(from, to, diff).SQL()
	},
}

// scratchDatabase names the database a schema script runs in when it selects
// none of its own. ExtractMetadata adds a numeric suffix when the script
// mentions the name, so it never collides with a user's database or alias.
const scratchDatabase = "_bytebase_schema_scratch"

// MetadataMigration renders the migration between two snapshots, after the
// checks metadataMigrator.metadataMigration documents.
func (engine) MetadataMigration(ctx context.Context, request analysis.MetadataMigrationRequest) (string, error) {
	return metadataMigration.metadataMigration(ctx, request)
}

// ExtractMetadata runs a schema script on an empty catalog and returns the
// database it leaves selected.
func (engine) ExtractMetadata(ctx context.Context, script string) (*metadata.DatabaseSchemaMetadata, error) {
	return metadataExtractor{
		database:   nameAbsentFrom(scratchDatabase, script),
		newCatalog: func() scriptCatalog { return walkThroughCatalog{catalog.New()} },
	}.extractMetadata(ctx, script)
}

// baseMigrationDatabase names the database both snapshots of a migration load
// under, so that snapshots of differently named databases compare object by
// object. The generated DDL then qualifies objects with it, and
// stripDatabaseQualifier removes that qualifier: the migration runs in a
// connection already scoped to the target database. migrationDatabase picks
// the name for each migration.
const baseMigrationDatabase = "bbcatalog"

// metadataMigrator is the metadata migration on the catalog load returns.
type metadataMigrator struct {
	// load installs a snapshot into a new catalog under the database named
	// database. It returns the objects the catalog could not install as the
	// snapshot defines them, keyed as the catalog's LoadMetadataReport is.
	load func(ctx context.Context, meta *metadata.DatabaseSchemaMetadata, database string) (*catalog.Catalog, []map[string]error, error)
	// migration renders the DDL that takes from to to, "" when they agree.
	migration func(from, to *catalog.Catalog) string
}

// metadataMigration loads both snapshots and renders the migration between
// them. It refuses relation names that differ only by case when either side
// is case-sensitive, since the catalogs key relations by lower-cased name.
// An object a load could not install as defined is safe to leave only when it
// is the same on both sides, so a migration that changes one is refused.
func (m metadataMigrator) metadataMigration(ctx context.Context, request analysis.MetadataMigrationRequest) (string, error) {
	fromMeta := analysis.WithoutSchemas(migrationSnapshot(request.From), request.SkipSchemas)
	toMeta := analysis.WithoutSchemas(migrationSnapshot(request.To), request.SkipSchemas)
	fromCaseSensitive := request.From != nil && request.From.ObjectCaseSensitive
	toCaseSensitive := request.To != nil && request.To.ObjectCaseSensitive
	if err := rejectCaseOnlyIdentities(fromMeta, toMeta, fromCaseSensitive, toCaseSensitive); err != nil {
		return "", err
	}
	database := migrationDatabase(fromMeta, toMeta)
	from, fromProblems, err := m.load(ctx, fromMeta, database)
	if err != nil {
		return "", fmt.Errorf("failed to load source schema: %w", err)
	}
	to, toProblems, err := m.load(ctx, toMeta, database)
	if err != nil {
		return "", fmt.Errorf("failed to load target schema: %w", err)
	}
	if err := unloadableChanges(fromMeta, toMeta, slices.Concat(fromProblems, toProblems)); err != nil {
		return "", err
	}
	return stripDatabaseQualifier(m.migration(from, to), database), nil
}

// migrationDatabase returns baseMigrationDatabase, or that name with the
// first numeric suffix, that no text of either snapshot holds in any letter
// case. Every qualifier of that name in the generated DDL is then one the load
// added, never an alias of a view or routine body.
func migrationDatabase(fromMeta, toMeta *metadata.DatabaseSchemaMetadata) string {
	return nameAbsentFrom(baseMigrationDatabase, prototext.Format(fromMeta)+prototext.Format(toMeta))
}

// nameAbsentFrom returns base, or base with the first numeric suffix, that
// text does not contain in any letter case. base is lower case.
func nameAbsentFrom(base, text string) string {
	text = strings.ToLower(text)
	name := base
	for i := 1; strings.Contains(text, name); i++ {
		name = fmt.Sprintf("%s_%d", base, i)
	}
	return name
}

func migrationSnapshot(database *analysis.Database) *metadata.DatabaseSchemaMetadata {
	if database == nil || database.Metadata == nil {
		return &metadata.DatabaseSchemaMetadata{}
	}
	return database.Metadata
}

// rejectCaseOnlyIdentities refuses a snapshot whose table or view names
// differ only by case, and a case-only rename between the snapshots.
func rejectCaseOnlyIdentities(fromMeta, toMeta *metadata.DatabaseSchemaMetadata, fromCaseSensitive, toCaseSensitive bool) error {
	if !fromCaseSensitive && !toCaseSensitive {
		return nil
	}
	for _, meta := range []*metadata.DatabaseSchemaMetadata{fromMeta, toMeta} {
		for _, schema := range meta.GetSchemas() {
			seen := make(map[string]string)
			for _, name := range relationNames(schema) {
				lower := strings.ToLower(name)
				if previous, ok := seen[lower]; ok && previous != name {
					return fmt.Errorf("case-sensitive schema has %q and %q, which the catalog cannot distinguish", previous, name)
				}
				seen[lower] = name
			}
		}
	}
	fromNames := make(map[string]string)
	for _, schema := range fromMeta.GetSchemas() {
		for _, name := range relationNames(schema) {
			fromNames[strings.ToLower(name)] = name
		}
	}
	for _, schema := range toMeta.GetSchemas() {
		for _, name := range relationNames(schema) {
			if previous, ok := fromNames[strings.ToLower(name)]; ok && previous != name {
				return fmt.Errorf("case-only rename %q to %q is not supported by the catalog diff", previous, name)
			}
		}
	}
	return nil
}

func relationNames(schema *metadata.SchemaMetadata) []string {
	names := make([]string, 0, len(schema.GetTables())+len(schema.GetViews()))
	for _, table := range schema.GetTables() {
		names = append(names, table.GetName())
	}
	for _, view := range schema.GetViews() {
		names = append(names, view.GetName())
	}
	return names
}

// unloadableChanges returns an error naming each object a load could not
// install as defined that differs between the snapshots. An object in several
// problem maps takes the error of the first.
func unloadableChanges(fromMeta, toMeta *metadata.DatabaseSchemaMetadata, problems []map[string]error) error {
	reasons := make(map[string]error)
	for _, objects := range problems {
		for key, err := range objects {
			if _, seen := reasons[key]; !seen {
				reasons[key] = err
			}
		}
	}
	var changed []string
	for key, err := range reasons {
		if !proto.Equal(snapshotObject(fromMeta, key), snapshotObject(toMeta, key)) {
			changed = append(changed, key+": "+err.Error())
		}
	}
	if len(changed) == 0 {
		return nil
	}
	slices.Sort(changed)
	return fmt.Errorf("cannot generate a migration for objects whose definitions could not be loaded: %s", strings.Join(changed, "; "))
}

// snapshotObject finds the object a LoadMetadataReport key names, or nil.
func snapshotObject(meta *metadata.DatabaseSchemaMetadata, key string) proto.Message {
	kind, name, _ := strings.Cut(key, ":")
	for _, s := range meta.GetSchemas() {
		switch kind {
		case "table":
			for _, t := range s.GetTables() {
				if t.GetName() == name {
					// Statistics change with the data, not the definition.
					t = proto.CloneOf(t)
					t.RowCount, t.DataSize, t.IndexSize, t.DataFree = 0, 0, 0, 0
					return t
				}
			}
		case "view":
			for _, v := range s.GetViews() {
				if v.GetName() == name {
					return v
				}
			}
		case "sequence":
			for _, sequence := range s.GetSequences() {
				if sequence.GetName() == name {
					clone := proto.CloneOf(sequence)
					clone.LastValue = ""
					return clone
				}
			}
		case "function":
			for _, f := range s.GetFunctions() {
				if f.GetName() == name {
					return f
				}
			}
		case "procedure":
			for _, p := range s.GetProcedures() {
				if p.GetName() == name {
					return p
				}
			}
		case "trigger":
			table, trigger, _ := strings.Cut(name, ".")
			for _, t := range s.GetTables() {
				if t.GetName() != table {
					continue
				}
				for _, trg := range t.GetTriggers() {
					if trg.GetName() == trigger {
						return trg
					}
				}
			}
		case "event":
			for _, e := range s.GetEvents() {
				if e.GetName() == name {
					return e
				}
			}
		default:
		}
	}
	return nil
}

// stripDatabaseQualifier removes the qualifier naming database from SQL.
// The scan copies string literals and the identifier after a removed qualifier
// whole, so only qualifiers in identifier position go, even for an object
// named like the database. It copies #, "-- " and /*...*/ comments whole too,
// since routine bodies are emitted verbatim and a quote in a comment would
// otherwise open a phantom literal; the inside of an executable /*!...*/
// comment is live SQL and is scanned.
func stripDatabaseQualifier(sql, database string) string {
	quoted := "`" + database + "`"
	if !strings.Contains(sql, quoted+".") {
		return sql
	}
	var out strings.Builder
	out.Grow(len(sql))
	for i := 0; i < len(sql); {
		c := sql[i]
		if isSpaceByte(c) {
			out.WriteByte(c)
			i++
			continue
		}
		if end, isComment := scanComment(sql, i); isComment {
			out.WriteString(sql[i:end])
			i = end
			continue
		}
		end := scanToken(sql, i)
		if sql[i:end] == quoted && end+1 < len(sql) && sql[end] == '.' && sql[end+1] == '`' {
			identEnd := scanToken(sql, end+1)
			out.WriteString(sql[end+1 : identEnd])
			i = identEnd
			continue
		}
		out.WriteString(sql[i:end])
		i = end
	}
	return out.String()
}

// scanComment reports whether a comment that is not executable starts at
// i and, if so, the offset just past it. "#" and "-- " (a double dash followed
// by whitespace or the end) run to the end of the line, "/*" to its "*/".
func scanComment(sql string, i int) (int, bool) {
	switch sql[i] {
	case '#':
		return lineEnd(sql, i), true
	case '-':
		if i+1 < len(sql) && sql[i+1] == '-' && (i+2 >= len(sql) || isSpaceByte(sql[i+2])) {
			return lineEnd(sql, i), true
		}
	case '/':
		if i+1 < len(sql) && sql[i+1] == '*' && (i+2 >= len(sql) || sql[i+2] != '!') {
			if idx := strings.Index(sql[i+2:], "*/"); idx >= 0 {
				return i + 2 + idx + 2, true
			}
			return len(sql), true
		}
	default:
	}
	return 0, false
}

// lineEnd returns the offset of the newline ending the line at i, or the
// end of sql.
func lineEnd(sql string, i int) int {
	for i < len(sql) && sql[i] != '\n' {
		i++
	}
	return i
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// scanToken returns the end offset of the token starting at the
// non-space byte i: a whole '...' or "..." literal, a whole `...` identifier,
// a word, or one punctuation byte. Literals honor backslash escapes and
// doubled delimiters, identifiers doubled backticks; an unterminated one runs
// to the end.
func scanToken(sql string, i int) int {
	switch c := sql[i]; c {
	case '\'', '"':
		for j := i + 1; j < len(sql); {
			switch {
			case sql[j] == '\\' && j+1 < len(sql):
				j += 2
			case sql[j] == c:
				if j+1 < len(sql) && sql[j+1] == c {
					j += 2
					continue
				}
				return j + 1
			default:
				j++
			}
		}
		return len(sql)
	case '`':
		for j := i + 1; j < len(sql); {
			if sql[j] == '`' {
				if j+1 < len(sql) && sql[j+1] == '`' {
					j += 2
					continue
				}
				return j + 1
			}
			j++
		}
		return len(sql)
	default:
		if !isBareWordByte(sql[i]) {
			return i + 1
		}
		j := i + 1
		for j < len(sql) && isBareWordByte(sql[j]) {
			j++
		}
		return j
	}
}

// isBareWordByte reports whether b can be part of a bare word; a byte of a
// multibyte character can.
func isBareWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '$' || b >= 0x80
}

// metadataExtractor runs a schema script in database on the catalog
// newCatalog returns, and exports the database the script leaves selected.
type metadataExtractor struct {
	// database is the database the script runs in.
	database   string
	newCatalog func() scriptCatalog
}

// scriptCatalog is the catalog a schema script runs on.
type scriptCatalog interface {
	// Run executes a script, continuing past a statement that fails.
	Run(script string) ([]catalogResult, error)
	CurrentDatabase() string
	DatabaseMetadata(database string) *metadata.DatabaseSchemaMetadata
}

// extractMetadata runs the script in database on a new catalog and exports
// the database it leaves selected. The first statement that fails fails the
// extraction.
func (x metadataExtractor) extractMetadata(_ context.Context, script string) (*metadata.DatabaseSchemaMetadata, error) {
	if strings.TrimSpace(script) == "" {
		return &metadata.DatabaseSchemaMetadata{}, nil
	}
	c := x.newCatalog()
	setup := fmt.Sprintf("SET foreign_key_checks = 0;\nCREATE DATABASE IF NOT EXISTS `%s`;\nUSE `%s`;", x.database, x.database)
	if _, err := c.Run(setup); err != nil {
		return nil, fmt.Errorf("failed to initialize catalog: %w", err)
	}
	results, err := c.Run(script)
	if err != nil {
		return nil, fmt.Errorf("failed to parse schema DDL: %w", err)
	}
	for _, r := range results {
		if r.Error != nil {
			return nil, fmt.Errorf("failed to execute schema DDL: %w", r.Error)
		}
	}
	return exportCurrentDatabase(c, x.database), nil
}

// exportCurrentDatabase returns the database the script left selected. The
// scratch database is returned schema-relative: unnamed, and with its
// qualifier off view bodies. A database the script names keeps its
// qualifiers, as information_schema.VIEWS syncs them.
func exportCurrentDatabase(c scriptCatalog, scratch string) *metadata.DatabaseSchemaMetadata {
	database := c.CurrentDatabase()
	meta := c.DatabaseMetadata(database)
	if database == scratch {
		meta.Name = ""
		for _, s := range meta.GetSchemas() {
			for _, v := range s.GetViews() {
				v.Definition = stripDatabaseQualifier(v.Definition, scratch)
			}
		}
	}
	return meta
}
