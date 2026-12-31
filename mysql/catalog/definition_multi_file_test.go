package catalog

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/metadata"
)

// Unit tests for the multi-file SDL file-name sanitization + de-duplication. These need no
// live database — they pin the safe-file-name behavior for MySQL identifiers that contain
// path-unsafe or ambiguous characters.

func TestSanitizeFileStem(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "users", want: "users"},
		{name: "with_underscore_preserved", in: "user_roles", want: "user_roles"},
		{name: "double_underscore_preserved", in: "a__b", want: "a__b"},
		{name: "slash_replaced", in: "a/b", want: "a_b"},
		{name: "backslash_replaced", in: `a\b`, want: "a_b"},
		{name: "backtick_replaced", in: "a`b", want: "a_b"},
		{name: "space_replaced", in: "my table", want: "my_table"},
		{name: "runs_collapsed", in: "a  b", want: "a_b"},
		{name: "dot_replaced", in: "a.b", want: "a_b"},
		{name: "leading_dot_trimmed", in: ".hidden", want: "hidden"},
		{name: "trailing_space_trimmed", in: "trail ", want: "trail"},
		{name: "unicode_replaced", in: "café", want: "caf"},
		{name: "all_unsafe_falls_back", in: "///", want: "_"},
		{name: "empty_falls_back", in: "", want: "_"},
		{name: "digits_and_dash", in: "v1-2", want: "v1-2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, sanitizeFileStem(tc.in))
		})
	}
}

func TestFileNameAllocatorDedup(t *testing.T) {
	a := newFileNameAllocator()

	// Distinct sanitized-equal names must get distinct paths within a dir.
	require.Equal(t, "tables/a_b.sql", a.alloc("tables", "a/b"))
	require.Equal(t, "tables/a_b_1.sql", a.alloc("tables", "a.b"))
	require.Equal(t, "tables/a_b_2.sql", a.alloc("tables", "a b"))

	// Case-only collisions collide case-insensitively (file systems may be case-insensitive).
	require.Equal(t, "tables/Foo.sql", a.alloc("tables", "Foo"))
	require.Equal(t, "tables/foo_1.sql", a.alloc("tables", "foo"))

	// Same stem in a DIFFERENT directory does not collide.
	require.Equal(t, "views/a_b.sql", a.alloc("views", "a/b"))
}

// TestFileNameAllocatorReservesGeneratedSuffix pins the fix for a real object whose
// sanitized name equals a suffix the allocator would generate. With `Foo`, `foo`, `foo_1`
// (lower_case_table_names=0, so all three are distinct MySQL objects), the naive allocator
// hands `foo` the generated stem `foo_1` AND later hands the real `foo_1` the same `foo_1`
// — two DefinitionFile entries with identical paths, so on zip extraction one silently
// overwrites the other and an object's DDL vanishes from the exported SDL. Every returned
// stem must be reserved so all three paths stay DISTINCT.
func TestFileNameAllocatorReservesGeneratedSuffix(t *testing.T) {
	a := newFileNameAllocator()

	got := []string{
		a.alloc("tables", "Foo"),
		a.alloc("tables", "foo"),
		a.alloc("tables", "foo_1"),
	}
	require.Equal(t, []string{"tables/Foo.sql", "tables/foo_1.sql", "tables/foo_1_1.sql"}, got)

	// No path is handed out twice — the property that prevents silent overwrite.
	seen := map[string]bool{}
	for _, p := range got {
		require.False(t, seen[p], "duplicate path %q", p)
		seen[p] = true
	}

	// A real object literally named like an already-generated suffix also stays distinct.
	b := newFileNameAllocator()
	require.Equal(t, "tables/t.sql", b.alloc("tables", "t"))
	require.Equal(t, "tables/t_1.sql", b.alloc("tables", "t/"))    // sanitizes to "t", bumped to t_1
	require.Equal(t, "tables/t_1_1.sql", b.alloc("tables", "t_1")) // real "t_1" cannot reuse the generated t_1
}

// TestMultiFileViewSDLPretty proves the multi-file export emits the identical pretty
// view content as the single-file dump (both share writeViewSDL — the multi-file ≡
// single-file concat invariant the live suite checks at scale).
func TestMultiFileViewSDLPretty(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{
		Name: "testdb",
		Schemas: []*metadata.SchemaMetadata{{
			Views: []*metadata.ViewMetadata{{
				Name:       "v_pretty",
				Definition: "select `testdb`.`t1`.`a` AS `a` from `testdb`.`t1`",
			}},
		}},
	}
	files, err := MultiFileDefinition(meta)
	require.NoError(t, err)
	require.Len(t, files, 1)
	require.Equal(t, "views/v_pretty.sql", files[0].Name)
	require.Equal(t, "CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_pretty` AS\nselect\n  `t1`.`a` AS `a`\nfrom `t1`;\n\n", files[0].Content)

	single, err := getSDLFormat(meta)
	require.NoError(t, err)
	require.Contains(t, single, files[0].Content, "single-file dump must contain the identical view slice")
}

func TestMultiFileDefinition_AllObjectKindsAndConcatEquivalence(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{
				Name:      "audit_log",
				Engine:    "InnoDB",
				Charset:   "utf8mb4",
				Collation: "utf8mb4_0900_ai_ci",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Position: 1, Type: "int", Default: "AUTO_INCREMENT"},
					{Name: "msg", Position: 2, Type: "varchar(200)", CharacterSet: "utf8mb4", Collation: "utf8mb4_0900_ai_ci"},
					{Name: "created_at", Position: 3, Type: "timestamp", Default: "CURRENT_TIMESTAMP"},
				},
				Indexes: []*metadata.IndexMetadata{{
					Name:        "PRIMARY",
					Expressions: []string{"id"},
					KeyLength:   []int64{-1},
					Descending:  []bool{false},
					Type:        "BTREE",
					Unique:      true,
					Primary:     true,
					Visible:     true,
				}},
				Triggers: []*metadata.TriggerMetadata{{
					Name:   "audit_log_bi",
					Timing: "BEFORE",
					Event:  "INSERT",
					Body:   "SET NEW.msg = TRIM(NEW.msg)",
				}},
			}},
			Views: []*metadata.ViewMetadata{{
				Name:       "recent_audit",
				Definition: "select `audit_log`.`id` AS `id`,`audit_log`.`msg` AS `msg` from `audit_log`",
			}},
			Functions: []*metadata.FunctionMetadata{{
				Name:       "audit_count",
				Definition: "CREATE FUNCTION `audit_count`() RETURNS int\n    DETERMINISTIC\nBEGIN\n\tRETURN 1;\nEND",
			}},
			Procedures: []*metadata.ProcedureMetadata{{
				Name:       "touch_audit",
				Definition: "CREATE PROCEDURE `touch_audit`()\nBEGIN\n\tSELECT 1;\nEND",
			}},
			Events: []*metadata.EventMetadata{{
				Name:          "purge_audit",
				IntervalValue: "1",
				IntervalField: "DAY",
				Body:          "DELETE FROM audit_log WHERE created_at < (NOW() - INTERVAL 30 DAY)",
				TimeZone:      "SYSTEM",
			}},
		}},
	}

	files, err := MultiFileDefinition(meta)
	require.NoError(t, err)
	require.Len(t, files, 6)

	byDir := map[string][]DefinitionFile{}
	for _, f := range files {
		require.True(t, strings.HasSuffix(f.Name, ".sql"), "file %q must end with .sql", f.Name)
		require.NotEmpty(t, strings.TrimSpace(f.Content), "file %q must be non-empty", f.Name)
		dir, _, ok := strings.Cut(f.Name, "/")
		require.True(t, ok, "file %q must be under a directory", f.Name)
		byDir[dir] = append(byDir[dir], f)
	}
	for _, dir := range []string{"tables", "views", "functions", "procedures", "triggers", "events"} {
		require.Len(t, byDir[dir], 1, "expected 1 file in %s/", dir)
	}

	// Lexical concatenation places events/ before tables/; SDL diffing must stay
	// order-independent and equivalent to the single-file SDL dump.
	sorted := slices.Clone(files)
	slices.SortFunc(sorted, func(a, b DefinitionFile) int { return cmp.Compare(a.Name, b.Name) })
	var b strings.Builder
	for i, f := range sorted {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(f.Content)
	}
	concat := b.String()
	require.Less(t, strings.Index(concat, "CREATE EVENT"), strings.Index(concat, "CREATE TABLE"))

	single, err := DatabaseDefinition(meta, DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)

	planVsSingle, err := BuildSDLMigrationPlan(concat, single, SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, planVsSingle)

	selfPlan, err := BuildSDLMigrationPlan(concat, concat, SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, selfPlan)

	createPlan, err := BuildSDLMigrationPlan("", concat, SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, createPlan)
	sql := StripDatabaseContext(createPlan.SQL(), "")
	require.Contains(t, sql, "CREATE TABLE")
	require.Contains(t, sql, "EVENT")
	require.NotContains(t, sql, DefaultSDLDatabase)
}
