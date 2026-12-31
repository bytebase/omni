package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"
	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

// bigAccount answers the statements a test expects and counts them. It stands in
// for an account with more objects than a tape can hold.
type bigAccount struct {
	answer func(query string) (columns []string, rows [][]string, err error)
	mu     sync.Mutex
	asked  []string
}

func (a *bigAccount) Connect(context.Context) (sqldriver.Conn, error) { return a, nil }
func (*bigAccount) Driver() sqldriver.Driver                          { return nil }
func (*bigAccount) Prepare(string) (sqldriver.Stmt, error)            { return nil, sqldriver.ErrSkip }
func (*bigAccount) Close() error                                      { return nil }
func (*bigAccount) Begin() (sqldriver.Tx, error)                      { return nil, sqldriver.ErrSkip }

func (a *bigAccount) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	a.mu.Lock()
	a.asked = append(a.asked, query)
	a.mu.Unlock()
	columns, rows, err := a.answer(query)
	return &bigRows{columns: columns, rows: rows}, err
}

type bigRows struct {
	columns []string
	rows    [][]string
}

func (r *bigRows) Columns() []string { return r.columns }
func (*bigRows) Close() error        { return nil }

func (r *bigRows) Next(dest []sqldriver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	for i, value := range r.rows[0] {
		dest[i] = value
	}
	r.rows = r.rows[1:]
	return nil
}

func openBig(t *testing.T, account *bigAccount, schemas ...string) *databaseSync {
	t.Helper()
	db := sql.OpenDB(account)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	s := &databaseSync{Driver: &Driver{db: db, databaseName: "D"}, db: &metadatapb.DatabaseSchemaMetadata{Name: "D"}, schemas: map[string]*metadatapb.SchemaMetadata{}}
	for _, name := range schemas {
		schema := &metadatapb.SchemaMetadata{Name: name}
		s.db.Schemas = append(s.db.Schemas, schema)
		s.schemas[name] = schema
	}
	return s
}

// TestShowPages reads a kind of which a schema has more objects than SHOW
// answers. A page of streams starts at the name it is given, and one of tables
// after it; a kind without pages answers the same rows again.
func TestShowPages(t *testing.T) {
	names := make([]string, 25000)
	for i := range names {
		names[i] = fmt.Sprintf("N%05d", i)
	}
	from := regexp.MustCompile(`FROM 'N(\d+)'`)
	for _, tc := range []struct {
		name        string
		start       func(named int) int
		want, asked int
	}{
		{"after the name", func(named int) int { return named + 1 }, 25000, 4},
		{"at the name", func(named int) int { return named }, 25000, 4},
		{"without pages", func(int) int { return 0 }, 10000, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := &bigAccount{answer: func(query string) ([]string, [][]string, error) {
				start := 0
				if m := from.FindStringSubmatch(query); m != nil {
					named, err := strconv.Atoi(m[1])
					if err != nil {
						return nil, nil, err
					}
					start = tc.start(named)
				}
				var rows [][]string
				for _, name := range names[start:min(start+showLimit, len(names))] {
					rows = append(rows, []string{"S", name})
				}
				return []string{"schema_name", "name"}, rows, nil
			}}
			rows, err := openBig(t, account, "S").show(t.Context(), "THINGS")
			require.NoError(t, err)
			require.Len(t, account.asked, tc.asked)
			seen := map[string]bool{}
			for _, r := range rows {
				seen[r["name"]] = true
			}
			require.Len(t, seen, len(rows))
			require.Len(t, seen, tc.want)
		})
	}
}

// TestShowPagesOfIndexes reads the indexes of a schema with more than SHOW
// answers. Two tables have indexes of the same name, a page is of the tables after
// the one it is given, and the first page ends within a table.
func TestShowPagesOfIndexes(t *testing.T) {
	var indexes [][]string
	for i := range 5000 {
		for _, name := range []string{"SYS_INDEX_PRIMARY", "IX", "IY"} {
			indexes = append(indexes, []string{"S", fmt.Sprintf("T%04d", i), name})
		}
	}
	from := regexp.MustCompile(`FROM '(\w+)'`)
	account := &bigAccount{answer: func(query string) ([]string, [][]string, error) {
		rows := indexes
		if m := from.FindStringSubmatch(query); m != nil {
			for len(rows) > 0 && rows[0][1] <= m[1] {
				rows = rows[1:]
			}
		}
		return []string{"schema_name", "table", "name"}, rows[:min(showLimit, len(rows))], nil
	}}
	rows, err := openBig(t, account, "S").show(t.Context(), "INDEXES")
	require.NoError(t, err)
	require.Len(t, account.asked, 3)
	require.Len(t, rows, len(indexes))
	seen := map[[2]string]bool{}
	for _, r := range rows {
		seen[[2]string{r["table"], r["name"]}] = true
	}
	require.Len(t, seen, len(indexes))
}

// TestShowKeysCompletes reads the keys of more tables than SHOW answers: 10,100
// tables of one schema with a key of two columns but the first, and one table of another.
func TestShowKeysCompletes(t *testing.T) {
	const tables = 10100
	table := regexp.MustCompile(`IN TABLE "D"."BIG"."(T\d+)"`)
	keys := func(schema, name string) [][]string {
		return [][]string{{schema, name, "A", "1"}, {schema, name, "B", "2"}}
	}
	account := &bigAccount{answer: func(query string) ([]string, [][]string, error) {
		var rows [][]string
		if strings.HasPrefix(query, "SELECT DISTINCT TABLE_SCHEMA") {
			for i := range tables {
				rows = append(rows, []string{"BIG", fmt.Sprintf("T%05d", i)})
			}
			return []string{"TABLE_SCHEMA", "TABLE_NAME"}, append(rows, []string{"SMALL", "T"}), nil
		}
		columns := []string{"schema_name", "table_name", "column_name", "key_sequence"}
		if m := table.FindStringSubmatch(query); m != nil {
			return columns, keys("BIG", m[1]), nil
		}
		if strings.Contains(query, `"SMALL"`) {
			return columns, keys("SMALL", "T"), nil
		}
		// The first key has one column, so the answer ends within the last one.
		rows = append(rows, []string{"BIG", "T00000", "A", "1"})
		for i := 1; len(rows) < showLimit; i++ {
			rows = append(rows, keys("BIG", fmt.Sprintf("T%05d", i))...)
		}
		return columns, rows[:showLimit], nil
	}}
	rows, err := openBig(t, account, "BIG", "SMALL").showKeys(t.Context(), "PRIMARY KEYS", "PRIMARY KEY", "")
	require.NoError(t, err)
	require.Equal(t, 2*(tables+1)-1, len(rows))
	require.Equal(t, tables+1, len(constraintsOf(rows, "", "constraint_name")))
}

// TestInBatchesHalves leaves out only the objects the role may not read, and
// does not ask for each of the others.
func TestInBatchesHalves(t *testing.T) {
	objects := make([]int, batchSize)
	for i := range objects {
		objects[i] = i
	}
	asked := 0
	var read []int
	require.NoError(t, inBatches(t.Context(), objects, func(_ context.Context, batch []int) error {
		asked++
		for _, object := range batch {
			if object == 7 {
				return &gosnowflake.SnowflakeError{Number: 2043, SQLState: "02000"}
			}
		}
		read = append(read, batch...)
		return nil
	}))
	require.Len(t, read, batchSize-1)
	require.Less(t, asked, 15)
}

// TestInParallel calls the function for every item, or stops at an error.
func TestInParallel(t *testing.T) {
	items := make([]int, 1000)
	var mu sync.Mutex
	calls := 0
	require.NoError(t, inParallel(t.Context(), items, func(context.Context, int) error {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return nil
	}))
	require.Equal(t, len(items), calls)
	calls = 0
	require.ErrorIs(t, inParallel(t.Context(), items, func(context.Context, int) error {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return io.ErrUnexpectedEOF
	}), io.ErrUnexpectedEOF)
	require.LessOrEqual(t, calls, maxParallel)
}

// TestReadCatalogBySchema asks for each schema when Snowflake refuses a query of
// the whole database.
func TestReadCatalogBySchema(t *testing.T) {
	account := &bigAccount{answer: func(query string) ([]string, [][]string, error) {
		if !strings.Contains(query, "TABLE_SCHEMA = ") {
			return nil, nil, &gosnowflake.SnowflakeError{Message: "Information schema query returned too much data. Please repeat query with more selective predicates."}
		}
		return []string{"N"}, [][]string{{query[strings.Index(query, "'"):]}}, nil
	}}
	var read []string
	require.NoError(t, openBig(t, account, "A", "B").readCatalog(t.Context(), "SELECT N FROM %s.T WHERE %s", func(rows *sql.Rows) error {
		var name string
		err := rows.Scan(&name)
		read = append(read, name)
		return err
	}))
	require.Equal(t, []string{"'A'", "'B'"}, read)
}

// TestReadTagsPastAsked reads the tags of more tables than a sync asks about. It
// takes those of the tables it asks from their own answers, columns included, and
// not from ACCOUNT_USAGE, which can hold an old value, and the others' from there.
func TestReadTagsPastAsked(t *testing.T) {
	const tables = maxAsked + 1
	call := regexp.MustCompile(`SELECT (\d+) AS N, \* FROM TABLE\("D"\.INFORMATION_SCHEMA\.TAG_REFERENCES_ALL_COLUMNS\('"D"\."S"\."(\w+)"'`)
	for _, tc := range []struct {
		name    string
		refused bool
		last    []string
	}{
		{"ACCOUNT_USAGE is readable", false, []string{`SET TAG D.S.TG='usage'`}},
		{"ACCOUNT_USAGE is refused", true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := &bigAccount{answer: func(query string) ([]string, [][]string, error) {
				switch {
				case query == "SHOW TAGS IN ACCOUNT":
					return []string{"database_name"}, [][]string{{"D"}}, nil
				case strings.Contains(query, "ACCOUNT_USAGE"):
					if tc.refused {
						return nil, nil, &gosnowflake.SnowflakeError{Number: 2003, SQLState: "02000"}
					}
					return []string{"tag_database", "tag_schema", "tag_name", "tag_value", "object_schema", "object_name", "column_name"}, [][]string{
						{"D", "S", "TG", "old", "S", "T00000", ""},
						{"D", "S", "TG", "usage", "S", fmt.Sprintf("T%05d", tables-1), ""},
					}, nil
				}
				var rows [][]string
				for _, m := range call.FindAllStringSubmatch(query, -1) {
					rows = append(rows,
						[]string{m[1], "D", "S", "TG", "table", "TABLE", "A"},
						[]string{m[1], "D", "S", "TG", "column", "COLUMN", "B"})
				}
				return []string{"n", "tag_database", "tag_schema", "tag_name", "tag_value", "level", "column_name"}, rows, nil
			}}
			s := openBig(t, account, "S")
			s.db.Snowflake = &metadatapb.SnowflakeMetadata{}
			schema := s.schemas["S"]
			schema.Snowflake = &metadatapb.SnowflakeMetadata{}
			for i := range tables {
				schema.Tables = append(schema.Tables, &metadatapb.TableMetadata{
					Name:      fmt.Sprintf("T%05d", i),
					Columns:   []*metadatapb.ColumnMetadata{{Name: "A"}, {Name: "B"}},
					Snowflake: &metadatapb.SnowflakeMetadata{},
				})
			}
			require.NoError(t, s.readTags(t.Context()))
			for _, table := range schema.Tables[:maxAsked] {
				require.Equal(t, []string{`SET TAG D.S.TG='table'`}, table.Snowflake.Attachments, table.Name)
				require.Equal(t, []string{`SET TAG D.S.TG='column'`}, table.Columns[1].GetSnowflake().GetAttachments(), table.Name)
			}
			require.Equal(t, tc.last, schema.Tables[maxAsked].Snowflake.Attachments)
		})
	}
}
