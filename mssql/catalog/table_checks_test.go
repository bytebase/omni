package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/metadata"
)

const tableChecksFixture = `CREATE TABLE dbo.par (id INT NOT NULL CONSTRAINT pk_par PRIMARY KEY);
CREATE TABLE dbo.t (id INT NOT NULL, a INT NULL, x XML NULL);
CREATE TABLE dbo.k (id INT NOT NULL CONSTRAINT pk_k PRIMARY KEY CLUSTERED, a INT NULL CONSTRAINT uq_k UNIQUE NONCLUSTERED);
CREATE TABLE dbo.i (i INT IDENTITY(5, 2) NOT NULL, a INT NULL);
CREATE TYPE dbo.it FROM INT NOT NULL;
CREATE TYPE dbo.nt FROM BIGINT NULL;
CREATE TYPE dbo.dt FROM DECIMAL(10, 0) NOT NULL;
CREATE TYPE dbo.st FROM DECIMAL(10, 2) NOT NULL;
CREATE TYPE dbo.vt FROM VARCHAR(10);`

// TestTableChecks holds what the pinned SQL Server 2022 answers for the
// clauses of a column and a key (measured), 0 being an acceptance.
func TestTableChecks(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		code int
	}{
		{`ALTER TABLE dbo.t ADD z INT IDENTITY(-1, -1) NOT FOR REPLICATION`, 0},
		{`ALTER TABLE dbo.t ADD z INT IDENTITY(1.0, 1)`, ErrIdentitySeed},
		{`ALTER TABLE dbo.t ADD z INT IDENTITY(2147483648, 1)`, ErrIdentitySeed},
		{`ALTER TABLE dbo.t ADD z TINYINT IDENTITY(-1, 1)`, ErrIdentitySeed},
		{`ALTER TABLE dbo.t ADD z BIGINT IDENTITY(-9223372036854775808, 1)`, 0},
		{`ALTER TABLE dbo.t ADD z BIGINT IDENTITY(9223372036854775808, 1)`, ErrIdentitySeed},
		{`ALTER TABLE dbo.t ADD z DECIMAL(38) IDENTITY(9223372036854775808, 1)`, 0},
		{`ALTER TABLE dbo.t ADD z DECIMAL(38) IDENTITY(-1.0, 2)`, ErrIdentitySeed},
		{`ALTER TABLE dbo.t ADD z DECIMAL(38, 1) IDENTITY(1.5, 1)`, ErrIdentityColumnType},
		{`ALTER TABLE dbo.t ADD z INT IDENTITY(1., .5)`, ErrIdentityIncrement},
		{`ALTER TABLE dbo.t ADD z INT IDENTITY(1, 0)`, ErrIdentityIncrement},
		{`CREATE TABLE dbo.n (z INT IDENTITY(1, 0))`, ErrIdentityIncrement},

		// An alias type counts as the type it is made from, and one made NULL
		// gives a column that is NOT NULL.
		{`ALTER TABLE dbo.t ADD z it IDENTITY(1, 1)`, 0},
		{`ALTER TABLE dbo.t ADD z nt IDENTITY(1, 1)`, 0},
		{`ALTER TABLE dbo.t ADD z nt NOT NULL IDENTITY(1, 1)`, 0},
		{`ALTER TABLE dbo.t ADD z dt IDENTITY(1, 1)`, 0},
		{`ALTER TABLE dbo.t ADD z st IDENTITY(1, 1)`, ErrIdentityColumnType},
		{`ALTER TABLE dbo.t ADD z vt IDENTITY(1, 1)`, ErrIdentityColumnType},
		{`ALTER TABLE dbo.i ALTER COLUMN i it NOT NULL`, 0},
		{`ALTER TABLE dbo.i ALTER COLUMN i nt`, 0},
		{`ALTER TABLE dbo.i ALTER COLUMN i dt`, 0},
		{`ALTER TABLE dbo.i ALTER COLUMN i st`, ErrIdentityColumnType},
		{`ALTER TABLE dbo.i ALTER COLUMN i vt NOT NULL`, ErrIdentityColumnType},

		{`ALTER TABLE dbo.t ADD z sys.XML(dbo.xs)`, 0},
		{`ALTER TABLE dbo.t ADD z dbo.XML(xs)`, ErrUnknownColumnType},
		{`ALTER TABLE dbo.t ADD z dbo.XML`, ErrUnknownColumnType},
		{`ALTER TABLE dbo.t ADD z XML(1)`, ErrTypeWidth},
		{`CREATE TABLE dbo.n (z XML(1))`, ErrTypeWidth},
		{`CREATE TYPE dbo.xt FROM XML(dbo.xs)`, ErrAliasTypeFromXML},

		{`ALTER TABLE dbo.t ADD z AS id * 1 PERSISTED REFERENCES dbo.par (id) NOT FOR REPLICATION`, 0},
		{`ALTER TABLE dbo.t ADD z AS id * 1 PERSISTED REFERENCES dbo.par (id) ON DELETE CASCADE`, 0},
		{`ALTER TABLE dbo.t ADD z AS id * 1 PERSISTED REFERENCES dbo.par (id) ON UPDATE CASCADE`, ErrFKComputedOnUpdate},
		{`ALTER TABLE dbo.t ADD z AS id * 1 PERSISTED REFERENCES dbo.par (id) ON DELETE SET NULL`, ErrFKComputedOnDelete},
		{`CREATE TABLE dbo.n (id INT, z AS id * 1 PERSISTED REFERENCES dbo.par (id) ON DELETE SET DEFAULT)`, ErrFKComputedOnDelete},
		{`CREATE TABLE dbo.n (id INT, z AS id * 1 PERSISTED, FOREIGN KEY (z) REFERENCES dbo.par (id) ON DELETE SET NULL)`, ErrFKComputedOnDelete},
		{`CREATE TABLE dbo.n (id INT, z AS id * 1, FOREIGN KEY (z) REFERENCES dbo.par (id))`, ErrFKComputedNotPersisted},

		{`ALTER TABLE dbo.t ADD CONSTRAINT pk_t PRIMARY KEY (id) ON [PRIMARY] FILESTREAM_ON nope`, 0},
		{`ALTER TABLE dbo.t ADD CONSTRAINT pk_t PRIMARY KEY NONCLUSTERED (id) FILESTREAM_ON [PRIMARY]`, ErrFilestreamOnNonclustered},
		{`CREATE TABLE dbo.n (id INT PRIMARY KEY FILESTREAM_ON nope)`, 0},
		{`CREATE TABLE dbo.n (id INT, UNIQUE (id) FILESTREAM_ON "NULL")`, ErrFilestreamOnNonclustered},
		// A CLUSTERED index beside it leaves a PRIMARY KEY nonclustered.
		{`CREATE TABLE dbo.n (id INT NOT NULL PRIMARY KEY FILESTREAM_ON [PRIMARY], b INT INDEX ix CLUSTERED)`, ErrFilestreamOnNonclustered},
		{`CREATE TABLE dbo.n (id INT NOT NULL PRIMARY KEY FILESTREAM_ON [PRIMARY], b INT, INDEX ix CLUSTERED COLUMNSTORE)`, ErrFilestreamOnNonclustered},
		{`CREATE TABLE dbo.n (id INT NOT NULL, b INT UNIQUE CLUSTERED, CONSTRAINT pk_n PRIMARY KEY (id) FILESTREAM_ON [PRIMARY])`, ErrFilestreamOnNonclustered},
		{`CREATE TABLE dbo.n (id INT NOT NULL PRIMARY KEY FILESTREAM_ON [PRIMARY], b INT INDEX ix NONCLUSTERED)`, 0},
		{`CREATE FUNCTION dbo.f() RETURNS @r TABLE (id INT PRIMARY KEY FILESTREAM_ON [PRIMARY], b INT, INDEX ix CLUSTERED (b)) AS BEGIN RETURN END`, ErrFilestreamOnNonclustered},

		{`ALTER TABLE dbo.k DROP CONSTRAINT pk_k WITH (DATA_COMPRESSION = PAGE, MAXDOP = 1, ONLINE = ON)`, 0},
		{`ALTER TABLE dbo.k DROP CONSTRAINT pk_k WITH (MOVE TO [PRIMARY], FILESTREAM_ON nope)`, 0},
		{`ALTER TABLE dbo.k DROP CONSTRAINT pk_k WITH (FILESTREAM_ON "NULL")`, ErrDropIndexFilestreamOn},
		{`ALTER TABLE dbo.k DROP CONSTRAINT uq_k WITH (DATA_COMPRESSION = ROW)`, 0},
		{`ALTER TABLE dbo.k DROP CONSTRAINT uq_k WITH (MAXDOP = 1)`, ErrDropIndexClusteredOpt},
		{`ALTER TABLE dbo.k DROP CONSTRAINT uq_k WITH (ONLINE = ON)`, ErrOnlineDropNonClustered},
		{`ALTER TABLE dbo.k DROP CONSTRAINT nope WITH (DATA_COMPRESSION = ROW)`, ErrConstraintNotFound},
		{`ALTER TABLE dbo.k DROP CONSTRAINT nope WITH (ONLINE = ON, XML_COMPRESSION = OFF)`, ErrConstraintNotFound},
		{`CREATE TABLE dbo.n (id INT, UNIQUE (id) FILESTREAM_ON n) FILESTREAM_ON n`, ErrDropIndexFilestreamOn},
		{`CREATE FUNCTION dbo.f() RETURNS @r TABLE (b INT, UNIQUE (b) FILESTREAM_ON b) AS BEGIN RETURN END`, ErrFilestreamOnNonclustered},
		{`CREATE FUNCTION dbo.f() RETURNS @r TABLE (b INT PRIMARY KEY FILESTREAM_ON b) AS BEGIN RETURN END`, 0},

		{`CREATE TABLE dbo.n (id INT NOT NULL, PRIMARY KEY)`, ErrAlterTableAddIndexSyntax},
		{`CREATE TABLE dbo.n (id INT NOT NULL, UNIQUE NONCLUSTERED)`, ErrAlterTableAddIndexSyntax},
		{`CREATE TABLE dbo.t (id INT NOT NULL, PRIMARY KEY, x nope)`, ErrAlterTableAddIndexSyntax},
		{`CREATE TABLE nope.n (id INT NOT NULL, PRIMARY KEY)`, ErrAlterTableAddIndexSyntax},
		{`CREATE TABLE dbo.n (id INT NOT NULL, INDEX i)`, ErrAlterTableAddIndexSyntax},
		{`CREATE TYPE dbo.y AS TABLE (id INT NOT NULL, PRIMARY KEY)`, ErrAlterTableAddIndexSyntax},
		{`CREATE TYPE dbo.y AS TABLE (id INT NOT NULL, INDEX i)`, ErrAlterTableAddIndexSyntax},
		{`CREATE FUNCTION dbo.f() RETURNS @t TABLE (id INT, UNIQUE) AS BEGIN RETURN END`, ErrAlterTableAddIndexSyntax},
		{`ALTER TABLE dbo.t ADD PRIMARY KEY`, ErrAlterTableAddIndexSyntax},

		{`CREATE TYPE dbo.y AS TABLE (id INT, INDEX i (id) WITH (IGNORE_DUP_KEY = ON (SUPPRESS_MESSAGES = OFF)))`, ErrIgnoreDupKeyNonunique},
		{`CREATE TYPE dbo.y AS TABLE (id INT, INDEX i UNIQUE (id) WITH (IGNORE_DUP_KEY = ON))`, 0},
		{`CREATE TYPE dbo.y AS TABLE (id INT, INDEX i (id) FILESTREAM_ON a)`, ErrFilestreamOnNonclustered},
		{`CREATE TABLE dbo.n (id INT, INDEX i (id) FILESTREAM_ON [PRIMARY])`, ErrFilestreamOnNonclustered},

		{`CREATE TABLE dbo.n (id INT NOT NULL PRIMARY KEY NONCLUSTERED HASH WITH (BUCKET_COUNT = 8))`, ErrHashIndexDiskTable},
		{`CREATE TABLE dbo.n (id INT NOT NULL, UNIQUE HASH (id) WITH (BUCKET_COUNT = 8))`, ErrHashIndexDiskTable},
		{`CREATE TABLE dbo.n (id INT NOT NULL INDEX i HASH WITH (BUCKET_COUNT = 8))`, ErrHashIndexDiskTable},
		{`CREATE TYPE dbo.y AS TABLE (id INT NOT NULL INDEX i HASH WITH (BUCKET_COUNT = 8))`, ErrHashIndexDiskTable},
		{`ALTER TABLE dbo.k ADD CONSTRAINT c UNIQUE HASH (id) WITH (BUCKET_COUNT = 8)`, ErrHashIndexDiskTable},
		{`ALTER TABLE dbo.t ADD z INT NOT NULL UNIQUE HASH WITH (BUCKET_COUNT = 8)`, ErrHashIndexDiskTable},

		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1, 2), DATA_COMPRESSION = ROW ON PARTITIONS (3))`, 0},
		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1), XML_COMPRESSION = ON ON PARTITIONS (1))`, 0},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1 + 0))`, ErrRebuildPartitionInvalid},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (3 TO 1))`, ErrRebuildPartitionInvalid},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (XML_COMPRESSION = ON ON PARTITIONS (1))`, ErrRebuildPartitionInvalid},
		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (3 TO 1))`, ErrPartitionRangeReversed},
		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (XML_COMPRESSION = ON ON PARTITIONS (3 TO 1))`, ErrXMLPartitionRangeReversed},
		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (2, 1 TO 3))`, ErrCompressionTwice},
		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1 TO 2), DATA_COMPRESSION = ROW ON PARTITIONS (2))`, ErrCompressionTwice},
		{`CREATE TABLE dbo.n (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1), DATA_COMPRESSION = ROW)`, ErrCompressionTwice},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (DATA_COMPRESSION = PAGE, DATA_COMPRESSION = PAGE)`, ErrCompressionTwice},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (XML_COMPRESSION = ON, XML_COMPRESSION = OFF)`, ErrXMLCompressionTwice},

		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (LEDGER = ON)`, ErrLedgerNoVersioning},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (LEDGER = ON (LEDGER_VIEW = a.dbo.v, APPEND_ONLY = OFF))`, ErrLedgerNoVersioning},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (SYSTEM_VERSIONING = OFF, LEDGER = ON (APPEND_ONLY = ON))`, 0},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (SYSTEM_VERSIONING = ON, LEDGER = ON (APPEND_ONLY = ON))`, ErrLedgerAppendOnlyVersioned},
		{`CREATE TABLE dbo.n (id INT NOT NULL) WITH (LEDGER = ON (APPEND_ONLY = ON, LEDGER_VIEW = v))`, ErrLedgerViewOnePart},
		{`CREATE TABLE dbo.t (id INT NOT NULL) WITH (LEDGER = ON)`, ErrLedgerNoVersioning},

		{`ALTER TABLE dbo.k ALTER INDEX nope REBUILD WITH (BUCKET_COUNT = 16)`, ErrAlterTableIndexDiskTable},
		{`ALTER TABLE dbo.nope ALTER INDEX i REBUILD WITH (BUCKET_COUNT = 16)`, ErrAlterTableNotFound},
	} {
		c, err := LoadSQL(tableChecksFixture)
		require.NoError(t, err)
		if tc.code != 0 {
			execExpectCode(t, c, tc.sql, tc.code)
			continue
		}
		results, err := c.Exec(tc.sql, nil)
		require.NoError(t, err, tc.sql)
		require.NoError(t, results[0].Error, tc.sql)
	}
}

// TestTableFormsStored holds what the catalog keeps of the forms.
func TestTableFormsStored(t *testing.T) {
	c, err := LoadSQL(tableChecksFixture)
	require.NoError(t, err)
	results, err := c.Exec(`ALTER TABLE dbo.t ADD w INT NULL CONSTRAINT df_w DEFAULT 7 WITH VALUES, z INT IDENTITY(100, -5), y XML(DOCUMENT xs) NOT NULL, v XML(CONTENT dbo.xs), u AS id * 1 PERSISTED NOT NULL CONSTRAINT fk_u FOREIGN KEY REFERENCES dbo.par (id) ON DELETE CASCADE;
ALTER TABLE dbo.par ADD d DECIMAL(38) IDENTITY(12345678901234567890, -12345678901234567890)`, nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error, result.SQL)
	}
	table := c.GetTable("dbo", "t")
	column := func(table *metadata.TableMetadata, name string) *metadata.ColumnMetadata {
		found := columnByName(table, name)
		require.NotNil(t, found, name)
		return found
	}
	w := column(table, "w")
	require.Equal(t, []string{"7", "df_w"}, []string{w.Default, w.DefaultConstraintName})
	z := column(table, "z")
	require.Equal(t, []int64{100, -5}, []int64{z.IdentitySeed, z.IdentityIncrement})
	require.False(t, z.Nullable)
	require.Equal(t, "xml(DOCUMENT [dbo].[xs])", column(table, "y").Type)
	require.Equal(t, "xml([dbo].[xs])", column(table, "v").Type)
	u := column(table, "u")
	require.False(t, u.Nullable)
	require.Len(t, table.ForeignKeys, 1)
	require.Equal(t, "fk_u", table.ForeignKeys[0].Name)
	require.Equal(t, []string{"u"}, table.ForeignKeys[0].Columns)
	require.Equal(t, "CASCADE", table.ForeignKeys[0].OnDelete)

	// metadata holds 64 bits of a decimal identity.
	d := column(c.GetTable("dbo", "par"), "d")
	require.Equal(t, []int64{1<<63 - 1, -1 << 63}, []int64{d.IdentitySeed, d.IdentityIncrement})
}

// TestTableOptionsStored holds what the catalog keeps of a table's options and
// of the keys and indexes of a memory-optimized table and a table type.
func TestTableOptionsStored(t *testing.T) {
	c := New()
	results, err := c.Exec(`CREATE TABLE dbo.mem (id INT NOT NULL PRIMARY KEY NONCLUSTERED HASH WITH (BUCKET_COUNT = 8)) WITH (MEMORY_OPTIMIZED = ON);
CREATE TABLE dbo.part (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1));
CREATE TABLE dbo.whole (id INT NOT NULL) ON ps(id) WITH (DATA_COMPRESSION = PAGE);
CREATE TYPE dbo.y AS TABLE (id INT NOT NULL, a INT NULL, INDEX i UNIQUE (a) INCLUDE (id) WHERE a IS NOT NULL);`, nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error, result.SQL)
	}
	require.Equal(t, "NONCLUSTERED HASH", c.GetTable("dbo", "mem").Indexes[0].Type)
	// Metadata has one compression for a table, so that of some partitions is
	// left out.
	require.Empty(t, c.GetTable("dbo", "part").DataCompression)
	require.Equal(t, "PAGE", c.GetTable("dbo", "whole").DataCompression)
	index := c.GetSchema("dbo").UserDefinedTypes[0].Indexes[0]
	require.Equal(t, []string{"id"}, index.StoringColumns)
	require.Equal(t, "a IS NOT NULL", index.Predicate)
}
