package driver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/internal/testcontainer"
	"github.com/bytebase/omni/pg/parser"
)

// Bytebase supports PostgreSQL 12 and later, yet pg/catalog simulates two
// releases, 17 and 18: catalog.ParseVersion reads 12 to 16 as 17, so a
// migration asked for a PostgreSQL 12 server is planned as one for 17. The
// tests below run every output omni writes for a database on a server of each
// release from 12 to 16, and hold what that release refuses to releaseGaps.
//
// Each release gets a corpus of what it can hold (releaseCorpus): corpus.sql,
// which every release from 12 takes, and testdata/release/<major>.sql for
// each release after 12 up to it, the schema features that release added. The
// corpus is created and synced on the release, as Bytebase syncs it, and
// then:
//
//   - database/: the dump, the SDL and the multi-file SDL each run in an empty
//     database, which must then sync as the corpus did;
//   - definition/: the definition of each schema, table, view, materialized
//     view, function and sequence runs in the corpus's database, in a
//     transaction that first drops the object (CASCADE) and is rolled back.
//     A definition writes one object, which needs the rest of the database,
//     so it runs where the rest is; the dump writes each object with the same
//     writers and is the restore's judge of what they state;
//   - migration_from_empty/: the metadata migration and the SDL migration
//     from an empty database to the corpus run in an empty database, which
//     must then sync as the corpus did. The empty database holds the
//     corpus's collations and range types (releaseStart), which the metadata
//     migration refuses to create on every release. Where the corpus holds
//     what omni cannot load (unloadableMarker), which fails the migration
//     as a whole, the migrations to the corpus without it run too
//     (<kind>_loadable);
//   - migration/: the metadata migration, the SDL migration and, where the
//     target is written as SDL, the SDL migration to the DDL that made it run
//     between two schemas the release takes (releasePairs), both ways, on a
//     database holding the first, which must then sync as the second does;
//   - explain/: Explain's statement for each query of releaseQueries, in each
//     format, runs on the corpus;
//   - backup/: the prior-backup statements of each script of releaseBackups,
//     the backup table's comment and the restore run around the script, and
//     the restore must give the table's rows back;
//   - create_database: CreateDatabase's script runs, statement by statement.
//
// A migration is asked for the version SyncInstance records for the server,
// as Bytebase asks, and for an unknown one. While catalog.ParseVersion reads
// both as 17 they write the same text, and the case runs once; when they
// differ each runs under a name of its own (<case>/<version>, <case>/unknown).
func TestOutputsOnPG12(t *testing.T) { checkReleaseOutputs(t, "pg12") }

func TestOutputsOnPG13(t *testing.T) { checkReleaseOutputs(t, "pg13") }

func TestOutputsOnPG14(t *testing.T) { checkReleaseOutputs(t, "pg14") }

func TestOutputsOnPG15(t *testing.T) { checkReleaseOutputs(t, "pg15") }

func TestOutputsOnPG16(t *testing.T) { checkReleaseOutputs(t, "pg16") }

// A releaseGap is a case some releases refuse to run, or do not restore as
// they should: the releases, and each failure the case reports on them, in
// order, with its cause.
type releaseGap struct {
	// releases are the majors whose TestOutputsOnPG<n> fails so: "12", or
	// "12-15".
	releases string
	failures []gapFailure
}

// A gapFailure is one failure of a case, and why.
type gapFailure struct {
	// cause is one of the causes below.
	cause string
	// failure is as releaseFailure writes it: a refused statement as
	// "[SQLSTATE] message: statement", an error of omni's own as
	// "omni: ...", and an object a restore did not carry as
	// "differs: <path>".
	failure string
}

// The causes of the failures releaseGaps records. A cause of newerSyntax is
// the release's: the output uses what a later release added, and PostgreSQL
// 17.12 takes it. Every other cause was run on 17.12 too, with the same
// corpus, and failed there the same way: it is omni's, and the release only
// shows it.
const (
	newerSyntax  = "syntax newer than the release: "
	everyRelease = "not the release's, 17.12 fails the same way: "

	setExpression   = newerSyntax + "the planner changes a generation expression with ALTER COLUMN ... SET EXPRESSION, which 17 added"
	dropExpression  = newerSyntax + "the planner makes a generated column plain with ALTER COLUMN ... DROP EXPRESSION, which 13 added"
	setAccessMethod = newerSyntax + "the planner changes a table's access method with ALTER TABLE ... SET ACCESS METHOD, which 15 added"
	childGeneration = newerSyntax + "the SDL restates an inherited generated column's expression in the child, which 12 to 15 refuse and 16 takes"
	setLogged       = newerSyntax + "the catalog, reading the release as 17, makes an UNLOGGED table's serial sequence unlogged, as 15 does, and the planner writes ALTER SEQUENCE ... SET LOGGED, which 15 added"

	genericPlan    = everyRelease + "Explain drops the statement's GENERIC_PLAN option (16), so a query with a parameter no longer plans"
	rowTypeDomain  = everyRelease + "a domain over a table's row type goes between that table and a table using the domain, which no order by kind writes: the SDL writes it before the table, the SDL migration after its user"
	adoptedMissing = everyRelease + "the metadata migration writes no CREATE TABLE for a table whose column is a domain over a table's row type, yet alters its owner"
	sequenceDomain = everyRelease + "the SDL writes domains before sequences, so a domain defaulting to a sequence's nextval fails, and so does what uses the domain"
	triggerOrder   = everyRelease + "the SDL writes a table's triggers before the functions they execute"
	atomicOrder    = everyRelease + "the dump and the SDL write functions by name, so one whose BEGIN ATOMIC body (14) calls a function named after it comes first"
	atomicLoad     = everyRelease + "the catalog loads the SDL's functions in its order, so a BEGIN ATOMIC body (14) names a function before it exists, and the whole migration is refused"
	unloadable     = everyRelease + "the catalog cannot load a column of a user multirange type or a view with SEARCH ... SET (14), and the whole migration is refused"
	negativeScale  = everyRelease + "the sync reads numeric(5,-2) (a negative scale, 15) as numeric(5,2046)"
	sequenceOwner  = everyRelease + "SequenceDefinition writes OWNED BY a table of another owner, and no OWNER TO first"
	accessMethod   = everyRelease + "the sync records no access method, so the SDL migration to a DDL that creates one creates it again"
	withTies       = everyRelease + "the migration writes a view's FETCH FIRST n ROWS WITH TIES (13) as LIMIT n"
	castSubscript  = everyRelease + "the migration writes a view's subscript of a cast (14) without the parentheses it needs"
)

// releaseGaps lists, by case (the subtest name after TestOutputsOnPG<n>/),
// the cases whose output a release from 12 to 16 refuses or does not restore.
// A listed case passes only while it fails exactly as recorded on each
// release the entry names, so an entry cannot hide another failure and cannot
// outlive its gap: a fix fails the case until the entry is removed or
// narrowed, and so does an entry no case ran under. A new failure prints its
// entry; its causes are written by hand.
//
// This is the work list. An entry is not a way to make a new failure pass.
var releaseGaps = map[string][]releaseGap{
	"database/dump": {
		{releases: "14", failures: []gapFailure{
			{atomicOrder, "[42883] function r14.twice(integer) does not exist: CREATE OR REPLACE FUNCTION r14.pair(i integer, OUT a integer, OUT b integer) RETURNS record LANGUAGE sql BEGIN ATOMIC SELECT i AS i, r14.twice(i) AS twice; END ;"},
		}},
		{releases: "15-16", failures: []gapFailure{
			{atomicOrder, "[42883] function r14.twice(integer) does not exist: CREATE OR REPLACE FUNCTION r14.pair(i integer, OUT a integer, OUT b integer) RETURNS record LANGUAGE sql BEGIN ATOMIC SELECT i AS i, r14.twice(i) AS twice; END ;"},
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
			{negativeScale, "[42P01] relation \"r15.money\" does not exist: ALTER TABLE \"r15\".\"money\" OWNER TO \"postgres\";"},
		}},
	},
	"database/multi_file": {
		{releases: "12-14", failures: []gapFailure{
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer GENERATED ALWAYS AS ((x * 2)) STORED NOT NULL ) INHERITS (\"app\".\"gen_parent\");"},
		}},
		{releases: "15", failures: []gapFailure{
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer GENERATED ALWAYS AS ((x * 2)) STORED NOT NULL ) INHERITS (\"app\".\"gen_parent\");"},
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
		}},
		{releases: "16", failures: []gapFailure{
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
		}},
	},
	"database/sdl": {
		{releases: "12", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TYPE \"app\".\"adoption\" AS ( \"pet\" app.dog_row );"},
			{rowTypeDomain, "[42704] type \"app.dog\" does not exist: CREATE DOMAIN \"app\".\"dog_row\" AS app.dog;"},
			{sequenceDomain, "[42P01] relation \"app.raffle_seq\" does not exist: CREATE DOMAIN \"app\".\"raffle\" AS bigint DEFAULT nextval('app.raffle_seq'::regclass) CONSTRAINT \"raffle_even\" CHECK (app.is_even(VALUE));"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: COMMENT ON CONSTRAINT \"raffle_even\" ON DOMAIN \"app\".\"raffle\" IS 'even';"},
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch();"},
			{triggerOrder, "[42704] trigger \"customer_touch\" for table \"customer\" does not exist: COMMENT ON TRIGGER \"customer_touch\" ON \"app\".\"customer\" IS 'keeps updated_at';"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer GENERATED ALWAYS AS ((x * 2)) STORED NOT NULL ) INHERITS (\"app\".\"gen_parent\");"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE CONSTRAINT TRIGGER orders_touch AFTER INSERT ON app.orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION app.touch();"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: CREATE TABLE \"app\".\"raffled\" ( \"t\" app.raffle );"},
		}},
		{releases: "13", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TYPE \"app\".\"adoption\" AS ( \"pet\" app.dog_row );"},
			{rowTypeDomain, "[42704] type \"app.dog\" does not exist: CREATE DOMAIN \"app\".\"dog_row\" AS app.dog;"},
			{sequenceDomain, "[42P01] relation \"app.raffle_seq\" does not exist: CREATE DOMAIN \"app\".\"raffle\" AS bigint DEFAULT nextval('app.raffle_seq'::regclass) CONSTRAINT \"raffle_even\" CHECK (app.is_even(VALUE));"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: COMMENT ON CONSTRAINT \"raffle_even\" ON DOMAIN \"app\".\"raffle\" IS 'even';"},
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch();"},
			{triggerOrder, "[42704] trigger \"customer_touch\" for table \"customer\" does not exist: COMMENT ON TRIGGER \"customer_touch\" ON \"app\".\"customer\" IS 'keeps updated_at';"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer GENERATED ALWAYS AS ((x * 2)) STORED NOT NULL ) INHERITS (\"app\".\"gen_parent\");"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE CONSTRAINT TRIGGER orders_touch AFTER INSERT ON app.orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION app.touch();"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: CREATE TABLE \"app\".\"raffled\" ( \"t\" app.raffle );"},
			{triggerOrder, "[42883] function r13.stamp() does not exist: CREATE TRIGGER parted_stamp BEFORE INSERT ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();"},
		}},
		{releases: "14", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TYPE \"app\".\"adoption\" AS ( \"pet\" app.dog_row );"},
			{rowTypeDomain, "[42704] type \"app.dog\" does not exist: CREATE DOMAIN \"app\".\"dog_row\" AS app.dog;"},
			{sequenceDomain, "[42P01] relation \"app.raffle_seq\" does not exist: CREATE DOMAIN \"app\".\"raffle\" AS bigint DEFAULT nextval('app.raffle_seq'::regclass) CONSTRAINT \"raffle_even\" CHECK (app.is_even(VALUE));"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: COMMENT ON CONSTRAINT \"raffle_even\" ON DOMAIN \"app\".\"raffle\" IS 'even';"},
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch();"},
			{triggerOrder, "[42704] trigger \"customer_touch\" for table \"customer\" does not exist: COMMENT ON TRIGGER \"customer_touch\" ON \"app\".\"customer\" IS 'keeps updated_at';"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer GENERATED ALWAYS AS ((x * 2)) STORED NOT NULL ) INHERITS (\"app\".\"gen_parent\");"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE CONSTRAINT TRIGGER orders_touch AFTER INSERT ON app.orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION app.touch();"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: CREATE TABLE \"app\".\"raffled\" ( \"t\" app.raffle );"},
			{triggerOrder, "[42883] function r13.stamp() does not exist: CREATE TRIGGER parted_stamp BEFORE INSERT ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();"},
			{atomicOrder, "[42883] function r14.twice(integer) does not exist: CREATE OR REPLACE FUNCTION r14.pair(i integer, OUT a integer, OUT b integer) RETURNS record LANGUAGE sql BEGIN ATOMIC SELECT i AS i, r14.twice(i) AS twice; END;"},
		}},
		{releases: "15", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TYPE \"app\".\"adoption\" AS ( \"pet\" app.dog_row );"},
			{rowTypeDomain, "[42704] type \"app.dog\" does not exist: CREATE DOMAIN \"app\".\"dog_row\" AS app.dog;"},
			{sequenceDomain, "[42P01] relation \"app.raffle_seq\" does not exist: CREATE DOMAIN \"app\".\"raffle\" AS bigint DEFAULT nextval('app.raffle_seq'::regclass) CONSTRAINT \"raffle_even\" CHECK (app.is_even(VALUE));"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: COMMENT ON CONSTRAINT \"raffle_even\" ON DOMAIN \"app\".\"raffle\" IS 'even';"},
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch();"},
			{triggerOrder, "[42704] trigger \"customer_touch\" for table \"customer\" does not exist: COMMENT ON TRIGGER \"customer_touch\" ON \"app\".\"customer\" IS 'keeps updated_at';"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer GENERATED ALWAYS AS ((x * 2)) STORED NOT NULL ) INHERITS (\"app\".\"gen_parent\");"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE CONSTRAINT TRIGGER orders_touch AFTER INSERT ON app.orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION app.touch();"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: CREATE TABLE \"app\".\"raffled\" ( \"t\" app.raffle );"},
			{triggerOrder, "[42883] function r13.stamp() does not exist: CREATE TRIGGER parted_stamp BEFORE INSERT ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();"},
			{atomicOrder, "[42883] function r14.twice(integer) does not exist: CREATE OR REPLACE FUNCTION r14.pair(i integer, OUT a integer, OUT b integer) RETURNS record LANGUAGE sql BEGIN ATOMIC SELECT i AS i, r14.twice(i) AS twice; END;"},
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
		}},
		{releases: "16", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TYPE \"app\".\"adoption\" AS ( \"pet\" app.dog_row );"},
			{rowTypeDomain, "[42704] type \"app.dog\" does not exist: CREATE DOMAIN \"app\".\"dog_row\" AS app.dog;"},
			{sequenceDomain, "[42P01] relation \"app.raffle_seq\" does not exist: CREATE DOMAIN \"app\".\"raffle\" AS bigint DEFAULT nextval('app.raffle_seq'::regclass) CONSTRAINT \"raffle_even\" CHECK (app.is_even(VALUE));"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: COMMENT ON CONSTRAINT \"raffle_even\" ON DOMAIN \"app\".\"raffle\" IS 'even';"},
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch();"},
			{triggerOrder, "[42704] trigger \"customer_touch\" for table \"customer\" does not exist: COMMENT ON TRIGGER \"customer_touch\" ON \"app\".\"customer\" IS 'keeps updated_at';"},
			{triggerOrder, "[42883] function app.touch() does not exist: CREATE CONSTRAINT TRIGGER orders_touch AFTER INSERT ON app.orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION app.touch();"},
			{sequenceDomain, "[42704] type \"app.raffle\" does not exist: CREATE TABLE \"app\".\"raffled\" ( \"t\" app.raffle );"},
			{triggerOrder, "[42883] function r13.stamp() does not exist: CREATE TRIGGER parted_stamp BEFORE INSERT ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();"},
			{atomicOrder, "[42883] function r14.twice(integer) does not exist: CREATE OR REPLACE FUNCTION r14.pair(i integer, OUT a integer, OUT b integer) RETURNS record LANGUAGE sql BEGIN ATOMIC SELECT i AS i, r14.twice(i) AS twice; END;"},
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
		}},
	},
	"definition/schema/r14": {
		{releases: "14-16", failures: []gapFailure{
			{atomicOrder, "[42883] function r14.twice(integer) does not exist: CREATE OR REPLACE FUNCTION r14.pair(i integer, OUT a integer, OUT b integer) RETURNS record LANGUAGE sql BEGIN ATOMIC SELECT i AS i, r14.twice(i) AS twice; END ;"},
		}},
	},
	"definition/schema/r15": {
		{releases: "15-16", failures: []gapFailure{
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
			{negativeScale, "[42P01] relation \"r15.money\" does not exist: ALTER TABLE \"r15\".\"money\" OWNER TO \"postgres\";"},
		}},
	},
	"definition/sequence/app.owned_seq": {
		{releases: "12-16", failures: []gapFailure{
			{sequenceOwner, "[55000] sequence must have same owner as table it is linked to: ALTER SEQUENCE \"app\".\"owned_seq\" OWNED BY \"app\".\"customer\".\"owned\";"},
		}},
	},
	"definition/table/r15.money": {
		{releases: "15-16", failures: []gapFailure{
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
			{negativeScale, "[42P01] relation \"r15.money\" does not exist: ALTER TABLE \"r15\".\"money\" OWNER TO \"postgres\";"},
		}},
	},
	"explain/explain_generic_plan/json": {
		{releases: "16", failures: []gapFailure{
			{genericPlan, "omni: drops GENERIC_PLAN: EXPLAIN (FORMAT JSON) SELECT * FROM app.customer WHERE id = $1"},
		}},
	},
	"explain/explain_generic_plan/text": {
		{releases: "16", failures: []gapFailure{
			{genericPlan, "omni: drops GENERIC_PLAN: EXPLAIN SELECT * FROM app.customer WHERE id = $1"},
		}},
	},
	"explain/explain_generic_plan/xml": {
		{releases: "16", failures: []gapFailure{
			{genericPlan, "omni: drops GENERIC_PLAN: EXPLAIN (FORMAT XML) SELECT * FROM app.customer WHERE id = $1"},
		}},
	},
	"explain/explain_generic_plan/yaml": {
		{releases: "16", failures: []gapFailure{
			{genericPlan, "omni: drops GENERIC_PLAN: EXPLAIN (FORMAT YAML) SELECT * FROM app.customer WHERE id = $1"},
		}},
	},
	"migration/planner/forward/ddl": {
		{releases: "12", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap2\" already exists: CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;"},
			{setAccessMethod, "[42601] syntax error at or near \"ACCESS\": ALTER TABLE \"mig\".\"am\" SET ACCESS METHOD heap2;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{dropExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN z DROP EXPRESSION;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
		{releases: "13-14", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap2\" already exists: CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;"},
			{setAccessMethod, "[42601] syntax error at or near \"ACCESS\": ALTER TABLE \"mig\".\"am\" SET ACCESS METHOD heap2;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
		{releases: "15-16", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap2\" already exists: CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
	},
	"migration/planner/forward/metadata": {
		{releases: "12", failures: []gapFailure{
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{dropExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN z DROP EXPRESSION;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
		{releases: "13-16", failures: []gapFailure{
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
	},
	"migration/planner/forward/sdl": {
		{releases: "12", failures: []gapFailure{
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{dropExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN z DROP EXPRESSION;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
		{releases: "13-16", failures: []gapFailure{
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 3));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 4));"},
		}},
	},
	"migration/planner/reverse/ddl": {
		{releases: "12-14", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap2\" already exists: CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;"},
			{setAccessMethod, "[42601] syntax error at or near \"ACCESS\": ALTER TABLE \"mig\".\"am2\" SET ACCESS METHOD heap2;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
		}},
		{releases: "15-16", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap2\" already exists: CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
		}},
	},
	"migration/planner/reverse/metadata": {
		{releases: "12-16", failures: []gapFailure{
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
		}},
	},
	"migration/planner/reverse/sdl": {
		{releases: "12-16", failures: []gapFailure{
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_parent ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
			{setExpression, "[42601] syntax error at or near \"EXPRESSION\": ALTER TABLE mig.gen_child ALTER COLUMN y SET EXPRESSION AS ((x * 2));"},
		}},
	},
	"migration/r13/forward/ddl": {
		{releases: "13-16", failures: []gapFailure{
			{withTies, "differs: schemas/r13/views/top_docs"},
		}},
	},
	"migration/r13/forward/metadata": {
		{releases: "13-16", failures: []gapFailure{
			{withTies, "differs: schemas/r13/views/top_docs"},
		}},
	},
	"migration/r13/forward/sdl": {
		{releases: "13-16", failures: []gapFailure{
			{withTies, "differs: schemas/r13/views/top_docs"},
		}},
	},
	"migration/r13/reverse/ddl": {
		{releases: "13-16", failures: []gapFailure{
			{withTies, "differs: schemas/r13/views/top_docs"},
		}},
	},
	"migration/r13/reverse/metadata": {
		{releases: "13-16", failures: []gapFailure{
			{withTies, "differs: schemas/r13/views/top_docs"},
		}},
	},
	"migration/r13/reverse/sdl": {
		{releases: "13-16", failures: []gapFailure{
			{withTies, "differs: schemas/r13/views/top_docs"},
		}},
	},
	"migration/r14/forward/ddl": {
		{releases: "14-16", failures: []gapFailure{
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'] AS a, ranges FROM r14.spans"},
		}},
	},
	"migration/r14/forward/metadata": {
		{releases: "14-16", failures: []gapFailure{
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a, ranges FROM r14.spans"},
		}},
	},
	"migration/r14/forward/sdl": {
		{releases: "14-16", failures: []gapFailure{
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a, ranges FROM r14.spans"},
		}},
	},
	"migration/r14/reverse/ddl": {
		{releases: "14-16", failures: []gapFailure{
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'] AS a FROM r14.spans"},
		}},
	},
	"migration/r14/reverse/metadata": {
		{releases: "14-16", failures: []gapFailure{
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans"},
		}},
	},
	"migration/r14/reverse/sdl": {
		{releases: "14-16", failures: []gapFailure{
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans"},
		}},
	},
	"migration/r15/forward/ddl": {
		{releases: "15-16", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap3\" already exists: CREATE ACCESS METHOD heap3 TYPE TABLE HANDLER heap_tableam_handler;"},
		}},
	},
	"migration/r15/reverse/ddl": {
		{releases: "15-16", failures: []gapFailure{
			{accessMethod, "[42710] access method \"heap3\" already exists: CREATE ACCESS METHOD heap3 TYPE TABLE HANDLER heap_tableam_handler;"},
		}},
	},
	"migration_from_empty/metadata": {
		{releases: "12-13", failures: []gapFailure{
			{setLogged, "[42809] \"scratch_id_seq\" is not a table: ALTER SEQUENCE \"audit\".\"scratch_id_seq\" SET LOGGED;"},
			{adoptedMissing, "[42P01] relation \"app.adopted\" does not exist: ALTER TABLE \"app\".\"adopted\" OWNER TO postgres;"},
		}},
		{releases: "14-16", failures: []gapFailure{
			{unloadable, "omni: cannot generate a migration for objects whose definitions could not be loaded: rel:r14.floats: ERROR: type \"floatmr\" does not exist (SQLSTATE 42704); rel:r14.tree: ERROR: column \"is_cycle\" does not exist (SQLSTATE 42703)"},
		}},
	},
	"migration_from_empty/metadata_loadable": {
		{releases: "14", failures: []gapFailure{
			{setLogged, "[42809] \"scratch_id_seq\" is not a table: ALTER SEQUENCE \"audit\".\"scratch_id_seq\" SET LOGGED;"},
			{adoptedMissing, "[42P01] relation \"app.adopted\" does not exist: ALTER TABLE \"app\".\"adopted\" OWNER TO postgres;"},
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans;"},
		}},
		{releases: "15-16", failures: []gapFailure{
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
			{adoptedMissing, "[42P01] relation \"app.adopted\" does not exist: ALTER TABLE \"app\".\"adopted\" OWNER TO postgres;"},
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans;"},
			{negativeScale, "[42P01] relation \"r15.money\" does not exist: ALTER TABLE \"r15\".\"money\" OWNER TO postgres;"},
		}},
	},
	"migration_from_empty/sdl": {
		{releases: "12-13", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer NOT NULL GENERATED ALWAYS AS ((x * 2)) STORED ) INHERITS (\"app\".\"gen_parent\");"},
		}},
		{releases: "14-16", failures: []gapFailure{
			{atomicLoad, "omni: failed to load target schema: ERROR: function r14.twice(23) does not exist (SQLSTATE 42883)"},
		}},
	},
	"migration_from_empty/sdl_loadable": {
		{releases: "14", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer NOT NULL GENERATED ALWAYS AS ((x * 2)) STORED ) INHERITS (\"app\".\"gen_parent\");"},
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans;"},
		}},
		{releases: "15", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{childGeneration, "[42611] child column \"y\" specifies generation expression: CREATE TABLE \"app\".\"gen_child\" ( \"y\" integer NOT NULL GENERATED ALWAYS AS ((x * 2)) STORED ) INHERITS (\"app\".\"gen_parent\");"},
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans;"},
		}},
		{releases: "16", failures: []gapFailure{
			{rowTypeDomain, "[42704] type \"app.dog_row\" does not exist: CREATE TABLE \"app\".\"adopted\" ( \"d\" app.dog_row );"},
			{negativeScale, "[22023] NUMERIC scale 2046 must be between -1000 and 1000: CREATE TABLE \"r15\".\"money\" ( \"amount\" numeric(5,2046) );"},
			{castSubscript, "[42601] syntax error at or near \"'a'\": CREATE VIEW \"r14\".\"subscripted\" AS SELECT id, '{\"a\": 1}'::jsonb['a'::text] AS a FROM r14.spans;"},
		}},
	},
}

var releaseGapsSeen sync.Map

// releaseOf returns the case of t, its path below its top-level test, and the
// major release that test runs on.
func releaseOf(t *testing.T) (path string, major int) {
	top, path, _ := strings.Cut(t.Name(), "/")
	major, err := strconv.Atoi(strings.TrimPrefix(top, "TestOutputsOnPG"))
	if err != nil {
		t.Fatalf("%s is no TestOutputsOnPG<n>", top)
	}
	return path, major
}

// covers reports whether releases, "12" or "12-15", holds major.
func covers(t *testing.T, releases string, major int) bool {
	low, high, ranged := strings.Cut(releases, "-")
	if !ranged {
		high = low
	}
	from, err1 := strconv.Atoi(low)
	to, err2 := strconv.Atoi(high)
	if err1 != nil || err2 != nil || from > to {
		t.Fatalf("releaseGaps names releases %q", releases)
	}
	return from <= major && major <= to
}

// releaseGapOf returns the entry of releaseGaps for the case t, if any.
func releaseGapOf(t *testing.T) (releaseGap, bool) {
	path, major := releaseOf(t)
	for _, gap := range releaseGaps[path] {
		if covers(t, gap.releases, major) {
			return gap, true
		}
	}
	return releaseGap{}, false
}

// judgeRelease holds the failures of the case t to releaseGaps.
func judgeRelease(t *testing.T, failures []string) {
	t.Helper()
	gap, known := releaseGapOf(t)
	if !known {
		if len(failures) > 0 {
			path, major := releaseOf(t)
			var entry strings.Builder
			for _, failure := range failures {
				fmt.Fprintf(&entry, "\t\t{\"\", %q},\n", failure)
			}
			t.Errorf("the release refuses or does not restore the output; releaseGaps does not list it:\n\t%q: {{releases: \"%d\", failures: []gapFailure{\n%s\t}}},", path, major, entry.String())
		}
		return
	}
	releaseGapsSeen.Store(t.Name(), true)
	var want []string
	for _, f := range gap.failures {
		want = append(want, f.failure)
	}
	if len(failures) == 0 {
		t.Errorf("releaseGaps lists this case on %s, but the release takes and restores the output: remove the entry or narrow its releases", gap.releases)
		return
	}
	if !slices.Equal(failures, want) {
		t.Errorf("the output fails otherwise than releaseGaps records on %s:\n got:\n%s want:\n%s", gap.releases, quotedLines(failures), quotedLines(want))
		return
	}
	for _, f := range gap.failures {
		t.Logf("known gap: %s", f.cause)
	}
}

// checkReleaseGapsSeen fails each entry of releaseGaps for the release of the
// top-level test t that no case ran under.
func checkReleaseGapsSeen(t *testing.T, major int) {
	t.Helper()
	for _, path := range slices.Sorted(maps.Keys(releaseGaps)) {
		for _, gap := range releaseGaps[path] {
			if _, seen := releaseGapsSeen.Load(t.Name() + "/" + path); covers(t, gap.releases, major) && !seen {
				t.Errorf("releaseGaps lists %s on %s, but no such case ran: remove the entry or narrow its releases", path, gap.releases)
			}
		}
	}
}

func quotedLines(lines []string) string {
	var b strings.Builder
	for _, line := range lines {
		fmt.Fprintf(&b, "\t\t\t%q,\n", line)
	}
	return b.String()
}

// releaseFailure writes a refused statement as a releaseGap records it: its
// SQLSTATE and message, and its text on one line, cut at 200 bytes.
func releaseFailure(r refusal) string {
	statement := strings.Join(strings.Fields(r.statement), " ")
	if len(statement) > 200 {
		cut := 200
		for !utf8.RuneStart(statement[cut]) {
			cut--
		}
		statement = statement[:cut] + "..."
	}
	message := r.message
	if m := pgErrorText.FindStringSubmatch(message); m != nil {
		message = m[1]
	}
	return fmt.Sprintf("[%s] %s: %s", r.code, message, statement)
}

// pgErrorText matches the text of a *pgconn.PgError, whose message it holds.
var pgErrorText = regexp.MustCompile(`^ERROR: (.*) \(SQLSTATE \w{5}\)$`)

func releaseFailures(refused []refusal) []string {
	var out []string
	for _, r := range refused {
		out = append(out, releaseFailure(r))
	}
	return out
}

// releaseMajor is the major release of pin role pg<major>.
func releaseMajor(t *testing.T, role string) int {
	t.Helper()
	major, err := strconv.Atoi(strings.TrimPrefix(role, "pg"))
	if err != nil {
		t.Fatalf("pin role %q names no release", role)
	}
	return major
}

// unloadableMarker ends a line of a release's corpus that omni's catalog
// cannot load from the synced metadata, which a migration to the corpus
// refuses as a whole for. loadableCorpus leaves such lines out.
const unloadableMarker = "-- omni cannot load: releaseGaps"

// loadableCorpus is corpus without its unloadableMarker lines.
func loadableCorpus(corpus string) string {
	var kept []string
	for _, line := range strings.Split(corpus, "\n") {
		if !strings.HasSuffix(line, unloadableMarker) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// withoutRoles is corpus without its CREATE ROLE lines, for a second database
// of the corpus on a server where the first made the roles.
func withoutRoles(corpus string) string {
	var kept []string
	for _, line := range strings.Split(corpus, "\n") {
		if !strings.HasPrefix(line, "CREATE ROLE ") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// releaseCorpus is the corpus of release major: corpus.sql without what a
// dump cannot restore yet (TestDumpGaps), and testdata/release/<n>.sql for
// each n from 13 to major.
func releaseCorpus(t *testing.T, major int) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	corpus := restorable(string(b))
	for n := 13; n <= major; n++ {
		delta, err := os.ReadFile(filepath.Join("testdata", "release", strconv.Itoa(n)+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		corpus += "\n" + string(delta)
	}
	return corpus
}

// checkReleaseOutputs runs every output of the corpus of role's release on
// that release.
func checkReleaseOutputs(t *testing.T, role string) {
	ctx := context.Background()
	major := releaseMajor(t, role)
	t.Cleanup(func() { checkReleaseGapsSeen(t, major) })
	instance, err := openDriver(t, role).SyncInstance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	version := instance.Version

	const corpusName = "omni_release_corpus"
	source := &Driver{db: testcontainer.OpenDatabaseNumberingOIDs(t, role, corpusName), databaseName: corpusName}
	t.Cleanup(func() { source.db.Close() })
	corpus := releaseCorpus(t, major)
	mustExec(t, source.db, corpus)
	var native *metadatapb.DatabaseSchemaMetadata
	t.Run("sync", func(t *testing.T) {
		m, err := source.SyncDatabase(ctx)
		var failures []string
		if err != nil {
			failures = append(failures, "omni: "+err.Error())
		}
		judgeRelease(t, failures)
		native = m
	})
	if native == nil {
		return
	}
	startSetup := releaseStart(major)
	start := syncSetup(t, role, "omni_release_start", startSetup).meta

	t.Run("database", func(t *testing.T) {
		for _, form := range []struct {
			name      string
			sdl       bool
			unordered bool
			render    func(*metadatapb.DatabaseSchemaMetadata) (string, error)
		}{
			{name: "dump", render: dumpDefinition},
			{name: "sdl", sdl: true, render: sdlDefinition},
			{name: "multi_file", sdl: true, unordered: true, render: func(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
				files, err := catalog.MultiFileDefinition(m)
				var b strings.Builder
				for _, file := range files {
					b.WriteString(file.Content)
					b.WriteString("\n")
				}
				return b.String(), err
			}},
		} {
			t.Run(form.name, func(t *testing.T) {
				text, err := form.render(native)
				if err != nil {
					judgeRelease(t, []string{"omni: " + err.Error()})
					return
				}
				view := outputForm{sdl: form.sdl}.view
				judgeRelease(t, restoreFailures(t, role, "omni_release_"+form.name, text, form.unordered, view(native)))
			})
		}
	})

	t.Run("definition", func(t *testing.T) {
		checkReleaseDefinitions(t, source.db, native)
	})

	t.Run("migration_from_empty", func(t *testing.T) {
		targets := []struct {
			suffix string
			target *metadatapb.DatabaseSchemaMetadata
		}{{"", native}}
		if loadable := loadableCorpus(corpus); loadable != corpus {
			targets = append(targets, struct {
				suffix string
				target *metadatapb.DatabaseSchemaMetadata
			}{"_loadable", syncSetup(t, role, "omni_release_loadable", withoutRoles(loadable)).meta})
		}
		for _, target := range targets {
			migrations := []struct {
				name   string
				form   outputForm
				render func(version string) (string, error)
			}{
				{"metadata", outputForm{migration: true, noForeignTables: true}, func(version string) (string, error) {
					return pganalysis.Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{
						From:          &omnianalysis.Database{Metadata: start},
						To:            &omnianalysis.Database{Metadata: withoutForeignTables(target.target)},
						EngineVersion: version,
					})
				}},
				{"sdl", outputForm{migration: true, sdl: true}, func(version string) (string, error) {
					from, err := sdlDefinition(start)
					if err != nil {
						return "", err
					}
					to, err := sdlDefinition(target.target)
					if err != nil {
						return "", err
					}
					return pganalysis.Engine.SDLMigration(ctx, omnianalysis.SDLMigrationRequest{
						Source:        from,
						Target:        to,
						Current:       &omnianalysis.Database{Metadata: start},
						EngineVersion: version,
					})
				}},
			}
			for _, m := range migrations {
				eachVersion(t, m.name+target.suffix, version, m.render, func(t *testing.T, text string, suffix string) {
					name := "omni_release_from_empty_" + m.name + target.suffix + suffix
					db := testcontainer.OpenDatabase(t, role, name)
					t.Cleanup(func() { db.Close() })
					mustExec(t, db, startSetup)
					if refused := applyIn(t, db, text, false); len(refused) > 0 {
						t.Logf("the migration:\n%s", text)
						judgeRelease(t, releaseFailures(refused))
						return
					}
					judgeRelease(t, restoredDifferences(t, m.form.view(target.target), syncDatabase(t, role, name)))
				})
			}
		}
	})

	t.Run("migration", func(t *testing.T) {
		for _, pair := range releasePairs {
			if pair.since > major {
				continue
			}
			t.Run(pair.name, func(t *testing.T) {
				dirs := []struct{ name, from, to string }{
					{"forward", pair.from, pair.to},
					{"reverse", pair.to, pair.from},
				}
				if pair.oneWay {
					dirs = dirs[:1]
				}
				for _, dir := range dirs {
					t.Run(dir.name, func(t *testing.T) {
						checkReleaseMigrations(t, role, version, "omni_m_"+pair.name+"_"+dir.name[:1], pair.prelude, dir.from, dir.to, pair.ddl)
					})
				}
			})
		}
	})

	t.Run("explain", func(t *testing.T) {
		for _, q := range releaseQueries {
			if q.since > major {
				continue
			}
			for _, format := range []omnianalysis.ExplainFormat{omnianalysis.ExplainFormatText, omnianalysis.ExplainFormatJSON, omnianalysis.ExplainFormatXML, omnianalysis.ExplainFormatYAML} {
				t.Run(q.name+"/"+strings.ToLower(format.String()), func(t *testing.T) {
					statement, err := pganalysis.Engine.Explain(q.sql, format)
					if err != nil {
						judgeRelease(t, []string{"omni: " + err.Error()})
						return
					}
					if q.parameters {
						var failures []string
						if !strings.Contains(strings.ToUpper(statement), "GENERIC_PLAN") {
							failures = append(failures, "omni: drops GENERIC_PLAN: "+statement)
						}
						judgeRelease(t, failures)
						return
					}
					judgeRelease(t, releaseFailures(queryRefusals(ctx, source.db, statement)))
				})
			}
		}
	})

	t.Run("backup", func(t *testing.T) {
		checkReleaseBackups(t, role, version)
	})

	t.Run("create_database", func(t *testing.T) {
		db := testcontainer.OpenDatabase(t, role, "omni_release_create")
		t.Cleanup(func() { db.Close() })
		mustExec(t, db, `CREATE ROLE "release""owner"`)
		var collation string
		if err := db.QueryRowContext(ctx, "SELECT datcollate FROM pg_database WHERE datname = 'template1'").Scan(&collation); err != nil {
			t.Fatal(err)
		}
		var failures []string
		for i, request := range []omnianalysis.CreateDatabaseRequest{
			{Name: "omni_release_created", CharacterSet: "UTF8", Owner: `release"owner`},
			{Name: "omni_release_created_collated", CharacterSet: "UTF8", Collation: collation, Owner: `release"owner`},
		} {
			_, script, err := pganalysis.Engine.CreateDatabase(request)
			if err != nil {
				failures = append(failures, fmt.Sprintf("omni (request %d): %v", i, err))
				continue
			}
			// CREATE DATABASE runs outside a transaction, so Bytebase runs
			// the script a statement at a time.
			for _, statement := range strings.Split(script, "\n") {
				if _, err := db.ExecContext(ctx, statement); err != nil {
					failures = append(failures, releaseFailure(refusalOf(statement, err)))
				}
			}
		}
		judgeRelease(t, failures)
	})
}

// releaseStart creates the collations and range types of the corpus of
// release major, and their schemas. A migration from an empty database starts
// from them: the metadata migration refuses to create either, on every
// release.
func releaseStart(major int) string {
	start := "CREATE SCHEMA app;\n" +
		"CREATE COLLATION app.ci (provider = icu, locale = 'und-u-ks-level2', deterministic = false);\n" +
		"CREATE TYPE app.float_range AS RANGE (subtype = float8);\n"
	if major >= 14 {
		start += "CREATE SCHEMA r14;\nCREATE TYPE r14.floatr AS RANGE (subtype = float8, multirange_type_name = r14.floatmr);\n"
	}
	if major >= 16 {
		start += "CREATE SCHEMA r16;\nCREATE COLLATION r16.tailored (provider = icu, locale = 'und', rules = '&V << w <<< W');\n"
	}
	return start
}

// eachVersion renders a migration for version and for an unknown one, and
// runs check on each text: once, under name, when both are the same, and
// under name/<version> and name/unknown when they differ.
func eachVersion(t *testing.T, name, version string, render func(version string) (string, error), check func(t *testing.T, text, suffix string)) {
	t.Helper()
	versioned, err := render(version)
	unknown, unknownErr := render("")
	if versioned == unknown && errorText(err) == errorText(unknownErr) {
		t.Run(name, func(t *testing.T) {
			if err != nil {
				judgeRelease(t, []string{"omni: " + err.Error()})
				return
			}
			check(t, versioned, "")
		})
		return
	}
	for _, v := range []struct {
		label, text string
		err         error
	}{{version, versioned, err}, {"unknown", unknown, unknownErr}} {
		t.Run(name+"/"+v.label, func(t *testing.T) {
			if v.err != nil {
				judgeRelease(t, []string{"omni: " + v.err.Error()})
				return
			}
			check(t, v.text, "_"+strings.NewReplacer(".", "_").Replace(v.label))
		})
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// restoreFailures runs text in a new database name and returns its failures:
// each statement the server refuses, or, when it refuses none, each object of
// want the restored database does not hold as want does.
func restoreFailures(t *testing.T, role, name, text string, unordered bool, want *metadatapb.DatabaseSchemaMetadata) []string {
	t.Helper()
	if refused := applyOutput(t, role, name, text, unordered); len(refused) > 0 {
		t.Logf("the output:\n%s", text)
		return releaseFailures(refused)
	}
	return restoredDifferences(t, want, syncDatabase(t, role, name))
}

// restoredDifferences returns differences(want, got) as failures, and logs
// the whole difference.
func restoredDifferences(t *testing.T, want, got *metadatapb.DatabaseSchemaMetadata) []string {
	t.Helper()
	diff := restoreDiff(want, got)
	if diff == "" {
		return nil
	}
	t.Logf("the database differs (-want +restored):\n%s", diff)
	var out []string
	for _, d := range differences(want, got) {
		out = append(out, "differs: "+d)
	}
	return out
}

// differences names what tells got apart from want, compared as restoreDiff
// compares them: each element of a list of the database or of one of its
// schemas that one side lacks or the two hold differently, by its list and
// name (schemas/app/tables/customer), and each other field of the database or
// a schema that differs (schemas/app/owner).
func differences(want, got *metadatapb.DatabaseSchemaMetadata) []string {
	var out []string
	var walk func(path string, a, b protoreflect.Message, depth int)
	walk = func(path string, a, b protoreflect.Message, depth int) {
		fields := a.Descriptor().Fields()
		for i := 0; i < fields.Len(); i++ {
			f := fields.Get(i)
			if !f.IsList() || f.Message() == nil || depth > 1 {
				if !fieldEqual(a, b, f) {
					out = append(out, path+string(f.Name()))
				}
				continue
			}
			as, bs := keyed(a.Get(f).List()), keyed(b.Get(f).List())
			for _, key := range keysOf(a.Get(f).List(), b.Get(f).List()) {
				x, inA := as[key]
				y, inB := bs[key]
				at := path + string(f.Name()) + "/" + key
				switch {
				case !inB:
					out = append(out, at+" (missing)")
				case !inA:
					out = append(out, at+" (extra)")
				case f.Name() == "schemas":
					walk(at+"/", x, y, depth+1)
				case !proto.Equal(x.Interface(), y.Interface()):
					out = append(out, at)
				}
			}
		}
	}
	walk("", restoreNormalized(want).ProtoReflect(), restoreNormalized(got).ProtoReflect(), 0)
	return out
}

// restoreNormalized is m without what restoreDiff ignores.
func restoreNormalized(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	m.Name = ""
	for _, s := range m.Schemas {
		for _, table := range s.Tables {
			table.DataSize, table.IndexSize, table.RowCount = 0, 0, 0
			for _, column := range table.Columns {
				column.Position = 0
			}
		}
	}
	return m
}

// fieldEqual reports whether a and b hold the same value in f.
func fieldEqual(a, b protoreflect.Message, f protoreflect.FieldDescriptor) bool {
	x, y := a.New(), b.New()
	if a.Has(f) {
		x.Set(f, a.Get(f))
	}
	if b.Has(f) {
		y.Set(f, b.Get(f))
	}
	return proto.Equal(x.Interface(), y.Interface())
}

// elementKey names a list element by its signature, its name, or its place.
func elementKey(m protoreflect.Message, i int) string {
	for _, field := range []protoreflect.Name{"signature", "name"} {
		if f := m.Descriptor().Fields().ByName(field); f != nil && f.Kind() == protoreflect.StringKind && m.Get(f).String() != "" {
			return m.Get(f).String()
		}
	}
	return strconv.Itoa(i)
}

func keyed(list protoreflect.List) map[string]protoreflect.Message {
	out := map[string]protoreflect.Message{}
	for i := 0; i < list.Len(); i++ {
		m := list.Get(i).Message()
		out[elementKey(m, i)] = m
	}
	return out
}

// keysOf lists the keys of a's elements, then those of b's that a lacks.
func keysOf(a, b protoreflect.List) []string {
	var keys []string
	seen := map[string]bool{}
	for _, list := range []protoreflect.List{a, b} {
		for i := 0; i < list.Len(); i++ {
			if key := elementKey(list.Get(i).Message(), i); !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	return keys
}

// refusalOf is err, which the server answered statement with, as a refusal.
func refusalOf(statement string, err error) refusal {
	r := refusal{statement: strings.TrimSpace(statement), message: err.Error()}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		r.code, r.message = pgErr.Code, pgErr.Message
	}
	return r
}

// queryRefusals runs statement, which returns rows, and reads them all.
func queryRefusals(ctx context.Context, db *sql.DB, statement string) []refusal {
	rows, err := db.QueryContext(ctx, statement)
	if err != nil {
		return []refusal{refusalOf(statement, err)}
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		return []refusal{refusalOf(statement, err)}
	}
	return nil
}

// checkReleaseDefinitions runs the definition of each object of m in db, which
// holds m: in a transaction that drops the object first and is rolled back.
// An object an extension made (SkipDump) is the extension's to write.
func checkReleaseDefinitions(t *testing.T, db *sql.DB, m *metadatapb.DatabaseSchemaMetadata) {
	ctx := context.Background()
	type definition struct {
		name, drop string
		render     func() (string, error)
	}
	var definitions []definition
	for _, s := range m.GetSchemas() {
		schema := s.GetName()
		qualified := func(name string) string { return quoteIdent(schema) + "." + quoteIdent(name) }
		if s.GetSkipDump() {
			continue
		}
		// A schema's definition writes no CREATE SCHEMA for public, which
		// every database holds.
		dropSchema := "DROP SCHEMA " + quoteIdent(schema) + " CASCADE"
		if schema == "public" {
			dropSchema += "; CREATE SCHEMA public"
		}
		definitions = append(definitions, definition{"schema/" + schema, dropSchema, func() (string, error) { return catalog.SchemaDefinition(s) }})
		identity := map[string]bool{}
		for _, table := range s.GetTables() {
			for _, column := range table.GetColumns() {
				if column.GetIdentityGeneration() != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
					identity[table.GetName()+"."+column.GetName()] = true
				}
			}
		}
		for _, table := range s.GetTables() {
			if table.GetSkipDump() {
				continue
			}
			// A table's definition names the sequences its serial columns
			// own and creates none: they outlive the table here.
			var sequences []*metadatapb.SequenceMetadata
			drop := ""
			for _, seq := range s.GetSequences() {
				if seq.GetOwnerTable() == table.GetName() {
					sequences = append(sequences, seq)
					if !identity[seq.GetOwnerTable()+"."+seq.GetOwnerColumn()] {
						// As its SequenceDefinition leaves it: owned by
						// whoever runs it, which ALTER TABLE ... OWNER TO
						// then passes on.
						drop += "ALTER SEQUENCE " + qualified(seq.GetName()) + " OWNED BY NONE; ALTER SEQUENCE " + qualified(seq.GetName()) + " OWNER TO CURRENT_USER; "
					}
				}
			}
			drop += "DROP TABLE " + qualified(table.GetName()) + " CASCADE"
			definitions = append(definitions, definition{"table/" + schema + "." + table.GetName(), drop, func() (string, error) {
				return catalog.TableDefinition(schema, table, sequences)
			}})
		}
		for _, view := range s.GetViews() {
			if view.GetSkipDump() {
				continue
			}
			definitions = append(definitions, definition{"view/" + schema + "." + view.GetName(), "DROP VIEW " + qualified(view.GetName()) + " CASCADE", func() (string, error) {
				return catalog.ViewDefinition(schema, view)
			}})
		}
		for _, view := range s.GetMaterializedViews() {
			if view.GetSkipDump() {
				continue
			}
			definitions = append(definitions, definition{"materialized_view/" + schema + "." + view.GetName(), "DROP MATERIALIZED VIEW " + qualified(view.GetName()) + " CASCADE", func() (string, error) {
				return catalog.MaterializedViewDefinition(schema, view)
			}})
		}
		for _, function := range s.GetFunctions() {
			if function.GetSkipDump() {
				continue
			}
			signature := function.GetSignature()
			args := signature[strings.Index(signature, "("):]
			definitions = append(definitions, definition{"function/" + schema + "." + signature, "DROP ROUTINE " + qualified(function.GetName()) + args + " CASCADE", func() (string, error) {
				return catalog.FunctionDefinition(schema, function)
			}})
		}
		for _, seq := range s.GetSequences() {
			// An identity column's sequence is the column's: it is dropped
			// with the column alone, and its table's definition writes it.
			if seq.GetSkipDump() || identity[seq.GetOwnerTable()+"."+seq.GetOwnerColumn()] {
				continue
			}
			definitions = append(definitions, definition{"sequence/" + schema + "." + seq.GetName(), "DROP SEQUENCE " + qualified(seq.GetName()) + " CASCADE", func() (string, error) {
				return catalog.SequenceDefinition(schema, seq)
			}})
		}
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, d := range definitions {
		t.Run(d.name, func(t *testing.T) {
			text, err := d.render()
			if err != nil {
				judgeRelease(t, []string{"omni: " + err.Error()})
				return
			}
			if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
					t.Fatal(err)
				}
			}()
			if _, err := conn.ExecContext(ctx, d.drop); err != nil {
				t.Fatalf("%s: %v", d.drop, err)
			}
			mustExecConn(t, conn, "SAVEPOINT dropped")
			var failures []string
			if _, err := conn.ExecContext(ctx, text); err != nil {
				// Run it again statement by statement, to name each one the
				// release refuses, as applyIn does outside a transaction.
				t.Logf("the definition:\n%s", text)
				mustExecConn(t, conn, "ROLLBACK TO SAVEPOINT dropped")
				for _, segment := range parser.Split(text) {
					if segment.Empty() {
						continue
					}
					mustExecConn(t, conn, "SAVEPOINT statement")
					if _, err := conn.ExecContext(ctx, segment.Text); err != nil {
						failures = append(failures, releaseFailure(refusalOf(segment.Text, err)))
						mustExecConn(t, conn, "ROLLBACK TO SAVEPOINT statement")
					}
					mustExecConn(t, conn, "RELEASE SAVEPOINT statement")
				}
			}
			judgeRelease(t, failures)
		})
	}
}

// A releasePair is two schemas a release takes, from since on, that
// TestOutputsOnPG<n> migrates between both ways. ddl marks a pair whose
// schemas are written as SDL, so the SDL migration to the DDL itself runs too.
type releasePair struct {
	name  string
	since int
	// prelude runs in each database of the pair before its schema: what
	// both schemas need and neither states, as an access method, which the
	// sync does not record.
	prelude  string
	from, to string
	ddl      bool
	// oneWay marks a pair migrated forward only, as one adding enum values,
	// whose reverse omni refuses on every release.
	oneWay bool
}

// checkReleaseMigrations migrates a database holding from to to on the server
// of role: through the metadata migration, the SDL migration from the synced
// SDL to to's, and, with ddl, to the DDL of to itself, each asked for version
// and for an unknown release. Each runs on a database of its own holding
// from, which must then sync as to does.
func checkReleaseMigrations(t *testing.T, role, version, prefix, prelude, from, to string, ddl bool) {
	t.Helper()
	ctx := context.Background()
	target := syncSetup(t, role, prefix+"_to", prelude+to).meta
	source := syncSetup(t, role, prefix+"_from", prelude+from).meta
	sdlTo := func(want string) func(version string) (string, error) {
		return func(version string) (string, error) {
			have, err := sdlDefinition(source)
			if err != nil {
				return "", err
			}
			return pganalysis.Engine.SDLMigration(ctx, omnianalysis.SDLMigrationRequest{
				Source:        have,
				Target:        want,
				Current:       &omnianalysis.Database{Metadata: source},
				EngineVersion: version,
			})
		}
	}
	targetSDL, err := sdlDefinition(target)
	if err != nil {
		t.Fatal(err)
	}
	kinds := []struct {
		name   string
		render func(version string) (string, error)
	}{
		{"metadata", func(version string) (string, error) {
			return pganalysis.Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{
				From:          &omnianalysis.Database{Metadata: source},
				To:            &omnianalysis.Database{Metadata: target},
				EngineVersion: version,
			})
		}},
		{"sdl", sdlTo(targetSDL)},
	}
	if ddl {
		kinds = append(kinds, struct {
			name   string
			render func(version string) (string, error)
		}{"ddl", sdlTo("COMMENT ON SCHEMA public IS 'standard public schema';\n" + prelude + to)})
	}
	for _, kind := range kinds {
		eachVersion(t, kind.name, version, kind.render, func(t *testing.T, text, suffix string) {
			name := prefix + "_" + kind.name + suffix
			db := testcontainer.OpenDatabase(t, role, name)
			t.Cleanup(func() { db.Close() })
			mustExec(t, db, prelude+from)
			if refused := applyIn(t, db, text, false); len(refused) > 0 {
				t.Logf("the migration:\n%s", text)
				judgeRelease(t, releaseFailures(refused))
				return
			}
			judgeRelease(t, restoredDifferences(t, target, syncDatabase(t, role, name)))
		})
	}
}

// releasePairs are the schemas the migrations run between. planner holds a
// change of each kind the planner has a statement of its own for: a generated
// column's expression, on a table and on an inheritance parent, a generated
// column made plain, a trigger's events and WHEN, a table's access method, a
// partition detached and a table attached, a column's type under a view and
// a materialized view, a sequence's, a domain's, a CHECK's, an index's, an
// identity's and a foreign key's options, and a routine's body. enum adds
// values before, after and at the end of an enum a column uses. Each other
// pair changes objects of what its release added.
var releasePairs = []releasePair{
	{
		name:    "planner",
		since:   12,
		ddl:     true,
		prelude: "CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;\n",
		from: `CREATE SCHEMA mig;
CREATE TABLE mig.gen (id int PRIMARY KEY, x int, y int GENERATED ALWAYS AS (x * 2) STORED, z int GENERATED ALWAYS AS (x + 1) STORED);
CREATE TABLE mig.gen_parent (x int, y int GENERATED ALWAYS AS (x * 2) STORED);
CREATE TABLE mig.gen_child () INHERITS (mig.gen_parent);
CREATE FUNCTION mig.trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE TABLE mig.t (id int PRIMARY KEY, v text, n int);
CREATE TRIGGER t_ins BEFORE INSERT ON mig.t FOR EACH ROW EXECUTE FUNCTION mig.trg();
CREATE TRIGGER t_upd AFTER UPDATE ON mig.t FOR EACH ROW EXECUTE FUNCTION mig.trg();
CREATE INDEX t_v ON mig.t (v);
CREATE VIEW mig.v AS SELECT id, v FROM mig.t;
CREATE MATERIALIZED VIEW mig.mv AS SELECT id FROM mig.t;
CREATE TABLE mig.am (id int) USING heap;
CREATE TABLE mig.am2 (id int) USING heap2;
CREATE TABLE mig.p (id int, k int) PARTITION BY LIST (k);
CREATE TABLE mig.p1 PARTITION OF mig.p FOR VALUES IN (1);
CREATE TABLE mig.p2 PARTITION OF mig.p FOR VALUES IN (2);
CREATE TABLE mig.p3 (id int, k int);
CREATE SEQUENCE mig.s INCREMENT BY 1;
CREATE TABLE mig.cols (a int, b varchar(10), c text DEFAULT 'x', d int NOT NULL, e int);
CREATE FUNCTION mig.f(i int) RETURNS int LANGUAGE sql AS 'SELECT i';
CREATE DOMAIN mig.d AS int CONSTRAINT d_check CHECK (VALUE > 0);
CREATE TABLE mig.idx (a int, b int);
CREATE UNIQUE INDEX idx_a ON mig.idx (a);
CREATE TABLE mig.ident (id int GENERATED BY DEFAULT AS IDENTITY, v int);
CREATE TABLE mig.chk (a int, CONSTRAINT chk_a CHECK (a > 0));
CREATE TABLE mig.fk_target (id int PRIMARY KEY);
CREATE TABLE mig.fk (t int, CONSTRAINT fk_t FOREIGN KEY (t) REFERENCES mig.fk_target (id));
`,
		to: `CREATE SCHEMA mig;
CREATE TABLE mig.gen (id int PRIMARY KEY, x int, y int GENERATED ALWAYS AS (x * 3) STORED, z int);
CREATE TABLE mig.gen_parent (x int, y int GENERATED ALWAYS AS (x * 4) STORED);
CREATE TABLE mig.gen_child () INHERITS (mig.gen_parent);
CREATE FUNCTION mig.trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE TABLE mig.t (id int PRIMARY KEY, v text, n bigint);
CREATE TRIGGER t_ins BEFORE INSERT OR UPDATE ON mig.t FOR EACH ROW WHEN (NEW.v IS NOT NULL) EXECUTE FUNCTION mig.trg();
CREATE TRIGGER t_upd AFTER UPDATE OF v ON mig.t FOR EACH ROW EXECUTE FUNCTION mig.trg();
CREATE INDEX t_v ON mig.t (v, id);
CREATE VIEW mig.v AS SELECT id, v, n FROM mig.t;
CREATE MATERIALIZED VIEW mig.mv AS SELECT id, v FROM mig.t;
CREATE TABLE mig.am (id int) USING heap2;
CREATE TABLE mig.am2 (id int) USING heap;
CREATE TABLE mig.p (id int, k int) PARTITION BY LIST (k);
CREATE TABLE mig.p1 PARTITION OF mig.p FOR VALUES IN (1);
CREATE TABLE mig.p2 (id int, k int);
CREATE TABLE mig.p3 PARTITION OF mig.p FOR VALUES IN (3);
CREATE SEQUENCE mig.s INCREMENT BY 2;
CREATE TABLE mig.cols (a bigint, b varchar(20), c text DEFAULT 'y', d int, e int NOT NULL DEFAULT 0);
CREATE FUNCTION mig.f(i int) RETURNS int LANGUAGE sql AS 'SELECT i + 1';
CREATE DOMAIN mig.d AS int CONSTRAINT d_check CHECK (VALUE > 1);
CREATE TABLE mig.idx (a int, b int);
CREATE UNIQUE INDEX idx_a ON mig.idx (a, b);
CREATE TABLE mig.ident (id int GENERATED ALWAYS AS IDENTITY, v int);
CREATE TABLE mig.chk (a int, CONSTRAINT chk_a CHECK (a > 1));
CREATE TABLE mig.fk_target (id int PRIMARY KEY);
CREATE TABLE mig.fk (t int, CONSTRAINT fk_t FOREIGN KEY (t) REFERENCES mig.fk_target (id) ON DELETE CASCADE);
`,
	},
	{
		name:   "enum",
		since:  12,
		ddl:    true,
		oneWay: true,
		from: `CREATE SCHEMA mig;
CREATE TYPE mig.e AS ENUM ('a', 'b');
CREATE TABLE mig.uses_e (e mig.e DEFAULT 'a');
`,
		to: `CREATE SCHEMA mig;
CREATE TYPE mig.e AS ENUM ('a0', 'a', 'a1', 'b', 'c');
CREATE TABLE mig.uses_e (e mig.e DEFAULT 'a');
`,
	},
	{
		// A column under a view that FETCH FIRST ... WITH TIES reads, an
		// index's deduplicate_items, and a partitioned table's BEFORE row
		// trigger.
		name:  "r13",
		since: 13,
		ddl:   true,
		from: `CREATE SCHEMA r13;
CREATE TABLE r13.docs (id uuid DEFAULT gen_random_uuid() PRIMARY KEY, body text, n int);
CREATE INDEX docs_body ON r13.docs (body) WITH (deduplicate_items = off);
CREATE VIEW r13.top_docs AS SELECT id, n FROM r13.docs ORDER BY n FETCH FIRST 3 ROWS WITH TIES;
CREATE TABLE r13.parted (id int, k text, note text) PARTITION BY LIST (k);
CREATE TABLE r13.parted_a PARTITION OF r13.parted FOR VALUES IN ('a');
CREATE FUNCTION r13.stamp() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.note := coalesce(NEW.note, 'n'); RETURN NEW; END $$;
CREATE TRIGGER parted_stamp BEFORE INSERT ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();
`,
		to: `CREATE SCHEMA r13;
CREATE TABLE r13.docs (id uuid DEFAULT gen_random_uuid() PRIMARY KEY, body text, n bigint);
CREATE INDEX docs_body ON r13.docs (body) WITH (deduplicate_items = on);
CREATE VIEW r13.top_docs AS SELECT id, n FROM r13.docs ORDER BY n FETCH FIRST 5 ROWS WITH TIES;
CREATE TABLE r13.parted (id int, k text, note text) PARTITION BY LIST (k);
CREATE TABLE r13.parted_a PARTITION OF r13.parted FOR VALUES IN ('a');
CREATE FUNCTION r13.stamp() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.note := coalesce(NEW.note, 'n'); RETURN NEW; END $$;
CREATE TRIGGER parted_stamp BEFORE INSERT OR UPDATE ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();
`,
	},
	{
		// A multirange column added, the type of a column a BEGIN ATOMIC body
		// reads, SQL-standard bodies, a procedure's OUT parameters, and a
		// view of a jsonb subscript.
		name:  "r14",
		since: 14,
		ddl:   true,
		from: `CREATE SCHEMA r14;
CREATE TABLE r14.spans (id int PRIMARY KEY, ranges int4multirange, n int);
CREATE FUNCTION r14.twice(i int) RETURNS int LANGUAGE sql IMMUTABLE RETURN i * 2;
CREATE FUNCTION r14.total() RETURNS bigint LANGUAGE sql BEGIN ATOMIC SELECT sum(n) FROM r14.spans; END;
CREATE PROCEDURE r14.split(IN i int, OUT a int) LANGUAGE plpgsql AS $$ BEGIN a := i; END $$;
CREATE VIEW r14.subscripted AS SELECT id, ('{"a": 1}'::jsonb)['a'] AS a FROM r14.spans;
`,
		to: `CREATE SCHEMA r14;
CREATE TABLE r14.spans (id int PRIMARY KEY, ranges int4multirange, n bigint, more nummultirange);
CREATE FUNCTION r14.twice(i int) RETURNS int LANGUAGE sql IMMUTABLE RETURN i * 3;
CREATE FUNCTION r14.total() RETURNS numeric LANGUAGE sql BEGIN ATOMIC SELECT sum(n) FROM r14.spans; END;
CREATE PROCEDURE r14.split(IN i int, OUT a int, OUT b int) LANGUAGE plpgsql AS $$ BEGIN a := i; b := i; END $$;
CREATE VIEW r14.subscripted AS SELECT id, ('{"a": 1}'::jsonb)['a'] AS a, ranges FROM r14.spans;
`,
	},
	{
		// NULLS NOT DISTINCT moved from a key to an index, a view's
		// security_invoker, ON DELETE SET NULL's column list, and a table's
		// access method, which ALTER TABLE ... SET ACCESS METHOD sets from 15.
		name:    "r15",
		since:   15,
		ddl:     true,
		prelude: "CREATE ACCESS METHOD heap3 TYPE TABLE HANDLER heap_tableam_handler;\n",
		from: `CREATE SCHEMA r15;
CREATE TABLE r15.keys (a int, b int, CONSTRAINT keys_ab UNIQUE NULLS NOT DISTINCT (a, b));
CREATE UNIQUE INDEX keys_b ON r15.keys (b);
CREATE VIEW r15.invoker WITH (security_invoker = true) AS SELECT a FROM r15.keys;
CREATE TABLE r15.parent (id int PRIMARY KEY, tenant int, UNIQUE (tenant, id));
CREATE TABLE r15.child (id int, tenant int, parent_id int, CONSTRAINT child_parent_fk FOREIGN KEY (tenant, parent_id) REFERENCES r15.parent (tenant, id) ON DELETE SET NULL (parent_id));
CREATE TABLE r15.am (id int);
`,
		to: `CREATE SCHEMA r15;
CREATE TABLE r15.keys (a int, b int, CONSTRAINT keys_ab UNIQUE (a, b));
CREATE UNIQUE INDEX keys_b ON r15.keys (b) NULLS NOT DISTINCT;
CREATE VIEW r15.invoker AS SELECT a FROM r15.keys;
CREATE TABLE r15.parent (id int PRIMARY KEY, tenant int, UNIQUE (tenant, id));
CREATE TABLE r15.child (id int, tenant int, parent_id int, CONSTRAINT child_parent_fk FOREIGN KEY (tenant, parent_id) REFERENCES r15.parent (tenant, id) ON DELETE SET NULL);
CREATE TABLE r15.am (id int) USING heap3;
`,
	},
	{
		// An IS JSON check, a default written in hexadecimal, a view of
		// SQL/JSON constructors, and a column of a collation with rules.
		name:  "r16",
		since: 16,
		ddl:   true,
		from: `CREATE SCHEMA r16;
CREATE TABLE r16.j (id int PRIMARY KEY, doc text CONSTRAINT j_doc_check CHECK (doc IS JSON OBJECT), n int DEFAULT 1_000);
CREATE VIEW r16.jv AS SELECT id, JSON_OBJECT('id' VALUE id) AS o FROM r16.j;
CREATE COLLATION r16.tailored (provider = icu, locale = 'und', rules = '&V << w <<< W');
CREATE TABLE r16.st (a text COLLATE r16.tailored);
`,
		to: `CREATE SCHEMA r16;
CREATE TABLE r16.j (id int PRIMARY KEY, doc text CONSTRAINT j_doc_check CHECK (doc IS JSON ARRAY), n int DEFAULT 0x10);
CREATE VIEW r16.jv AS SELECT id, JSON_OBJECT('id' VALUE id) AS o, JSON_ARRAY(id, n) AS arr FROM r16.j;
CREATE COLLATION r16.tailored (provider = icu, locale = 'und', rules = '&V << w <<< W');
CREATE TABLE r16.st (a text COLLATE r16.tailored, b text COLLATE r16.tailored);
`,
	},
}

// releaseQueries are the statements Explain plans on the corpus, each from
// the release that first takes it: reads, writes, a statement that is already
// an EXPLAIN with options, and what each release added to a query.
var releaseQueries = []struct {
	name  string
	since int
	sql   string
	// parameters marks a statement of parameters ($1), which only GENERIC_PLAN
	// lets PostgreSQL 16 and later plan with no values: without it 16.16 and
	// 17.12 answer 42P02, there is no parameter $1 (measured). A client
	// cannot send such a statement with no values, so the case requires
	// Explain's statement to keep GENERIC_PLAN instead of running it.
	parameters bool
}{
	{name: "select", since: 12, sql: "SELECT * FROM app.customer WHERE id = 1"},
	{name: "join", since: 12, sql: "SELECT c.name, sum(o.total) FROM app.customer c JOIN app.orders o ON o.customer_id = c.id GROUP BY c.name"},
	{name: "view", since: 12, sql: "SELECT * FROM app.happy_customer"},
	{name: "partitions", since: 12, sql: "SELECT * FROM app.measurement WHERE logdate = '2025-06-01'"},
	{name: "materialized_cte", since: 12, sql: "WITH x AS MATERIALIZED (SELECT id FROM app.customer) SELECT * FROM x"},
	{name: "insert", since: 12, sql: "INSERT INTO app.orders (customer_id, placed_on) VALUES (1, '2025-01-01')"},
	{name: "update", since: 12, sql: "UPDATE app.customer SET flag = false WHERE id = 1"},
	{name: "delete", since: 12, sql: "DELETE FROM app.orders WHERE placed_on < '2025-01-01'"},
	{name: "explain_settings", since: 12, sql: "EXPLAIN (COSTS OFF, SETTINGS) SELECT * FROM app.ticket"},
	// Options of 16 and 17 Explain rebuilds the statement without, so its
	// statement runs on every release.
	{name: "explain_options", since: 12, sql: "EXPLAIN (GENERIC_PLAN, MEMORY) SELECT * FROM app.customer WHERE id = 1"},
	{name: "with_ties", since: 13, sql: "SELECT * FROM r13.docs ORDER BY n FETCH FIRST 2 ROWS WITH TIES"},
	{name: "search_cycle", since: 14, sql: "WITH RECURSIVE t(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM t WHERE n < 3) SEARCH BREADTH FIRST BY n SET o SELECT n FROM t"},
	{name: "multirange", since: 14, sql: "SELECT id, ('{\"a\": 1}'::jsonb)['a'] FROM r14.spans WHERE ranges @> 5"},
	{name: "merge", since: 15, sql: "MERGE INTO r15.keys k USING (VALUES (1, 2)) v(a, b) ON k.a = v.a WHEN MATCHED THEN UPDATE SET b = v.b WHEN NOT MATCHED THEN INSERT VALUES (v.a, v.b)"},
	{name: "sql_json", since: 16, sql: "SELECT JSON_OBJECT('id' VALUE id), any_value(n) FROM r16.j WHERE doc IS JSON GROUP BY id"},
	{name: "explain_generic_plan", since: 16, sql: "EXPLAIN (GENERIC_PLAN) SELECT * FROM app.customer WHERE id = $1", parameters: true},
}

// releaseBackupSetup is the database the backups of releaseBackups run on.
const releaseBackupSetup = `
CREATE SCHEMA bbdataarchive;
CREATE TABLE public.plain (id int PRIMARY KEY, a int);
INSERT INTO public.plain VALUES (1, 1), (2, 2), (3, 3);
CREATE TABLE public.ident (id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY, v int);
INSERT INTO public.ident (v) VALUES (1), (2), (3);
CREATE TABLE public.gen (id int PRIMARY KEY, x int, y int GENERATED ALWAYS AS (x * 2) STORED);
INSERT INTO public.gen (id, x) VALUES (1, 1), (2, 2);
CREATE SCHEMA app;
CREATE TABLE app.items (id int PRIMARY KEY, code int UNIQUE, note text);
INSERT INTO app.items VALUES (1, 10, 'a'), (2, 20, 'b'), (3, 30, 'c');
CREATE TABLE app.tags (item_id int REFERENCES app.items, tag text, PRIMARY KEY (item_id, tag));
INSERT INTO app.tags VALUES (1, 'x'), (2, 'y'), (3, 'x');
CREATE TABLE public.parted (id int, k int, v int, PRIMARY KEY (id, k)) PARTITION BY LIST (k);
CREATE TABLE public.parted_1 PARTITION OF public.parted FOR VALUES IN (1);
CREATE TABLE public.parted_2 PARTITION OF public.parted FOR VALUES IN (2);
INSERT INTO public.parted VALUES (1, 1, 0), (2, 2, 0), (3, 1, 0);
CREATE SCHEMA "Mixed";
CREATE TABLE "Mixed"."Q t" ("Id" int PRIMARY KEY, "V" text);
INSERT INTO "Mixed"."Q t" VALUES (1, 'a'), (2, 'b');
`

// releaseBackups are the scripts whose prior backups run on each release.
var releaseBackups = []struct{ name, script string }{
	{"delete", "DELETE FROM plain WHERE id = 1"},
	{"update", "UPDATE plain SET a = a + 10 WHERE id > 1"},
	{"update_from", "UPDATE app.items i SET note = 'z' FROM app.tags t WHERE t.item_id = i.id AND t.tag = 'x'"},
	{"delete_using", "DELETE FROM app.tags USING app.items WHERE app.tags.item_id = app.items.id AND app.items.code = 20"},
	{"cte", "WITH old AS (SELECT id FROM plain WHERE a < 3) DELETE FROM plain WHERE id IN (SELECT id FROM old)"},
	{"identity", "UPDATE ident SET v = v * 2 WHERE id = 2"},
	{"generated", "UPDATE gen SET x = 5 WHERE id = 1"},
	{"partitioned", "UPDATE parted SET v = 9 WHERE k = 1"},
	{"search_path", "SET search_path TO app; UPDATE items SET code = code + 1 WHERE id = 3"},
	{"quoted", `DELETE FROM "Mixed"."Q t" WHERE "Id" = 2`},
	{"two_tables", "DELETE FROM app.tags WHERE tag = 'y'; UPDATE app.items SET note = 'w' WHERE id = 2"},
}

// checkReleaseBackups runs the backups of releaseBackups on a database of
// releaseBackupSetup, the comment of each backup table, each script, and the
// restore of each backup, which must give each table's rows back.
func checkReleaseBackups(t *testing.T, role, version string) {
	ctx := context.Background()
	const name = "omni_release_backup"
	d := syncSetup(t, role, name, releaseBackupSetup)
	db := d.db
	catalog := omnianalysis.Catalog{GetDatabase: func(_ context.Context, database string) (*omnianalysis.Database, error) {
		if database != name {
			return nil, nil
		}
		return &omnianalysis.Database{Metadata: d.meta}, nil
	}}
	for i, c := range releaseBackups {
		t.Run(c.name, func(t *testing.T) {
			backups, err := pganalysis.Engine.Backups(ctx, omnianalysis.BackupRequest{
				DefaultDatabase: name,
				SourceDatabase:  name,
				BackupDatabase:  "bbdataarchive",
				TablePrefix:     fmt.Sprintf("_%d_", i),
				Version:         version,
				Catalog:         catalog,
			}, c.script)
			if err != nil {
				judgeRelease(t, []string{"omni: " + err.Error()})
				return
			}
			if len(backups) == 0 {
				t.Fatalf("no backup for %s", c.script)
			}
			// One connection, as Bytebase runs a task's statements: a
			// backup may set the search_path its statement reads.
			conn, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			defer func() {
				if _, err := conn.ExecContext(ctx, "DISCARD ALL"); err != nil {
					t.Fatal(err)
				}
			}()
			before := map[string][]string{}
			for _, b := range backups {
				before[b.SourceSchema+"."+b.SourceTable] = connRows(t, conn, b.SourceSchema, b.SourceTable)
			}
			var failures []string
			run := func(statement string) bool {
				if _, err := conn.ExecContext(ctx, statement); err != nil {
					failures = append(failures, releaseFailure(refusalOf(statement, err)))
					return false
				}
				return true
			}
			for _, b := range backups {
				if !run(b.Statement) {
					continue
				}
				comment, err := pganalysis.Engine.BackupComment(omnianalysis.BackupCommentRequest{
					BackupDatabase: "bbdataarchive", BackupTable: b.BackupTable, Label: "release audit",
					SourceDatabase: name, SourceSchema: b.SourceSchema, SourceTable: b.SourceTable,
				})
				if err != nil {
					failures = append(failures, "omni: "+err.Error())
					continue
				}
				run(comment)
			}
			if len(failures) > 0 {
				judgeRelease(t, failures)
				return
			}
			mustExecConn(t, conn, c.script)
			mustExecConn(t, conn, "RESET search_path")
			for _, b := range backups {
				restore, err := pganalysis.Engine.RestoreSQL(ctx, omnianalysis.RestoreRequest{
					Script: c.script, SourceDatabase: name, SourceSchema: b.SourceSchema, SourceTable: b.SourceTable,
					BackupDatabase: name, BackupSchema: "bbdataarchive", BackupTable: b.BackupTable,
					Start: b.Start, End: b.End, Catalog: catalog,
				})
				if err != nil {
					failures = append(failures, "omni: "+err.Error())
					continue
				}
				if !run(restore) {
					continue
				}
				if got := connRows(t, conn, b.SourceSchema, b.SourceTable); !slices.Equal(got, before[b.SourceSchema+"."+b.SourceTable]) {
					failures = append(failures, fmt.Sprintf("restore of %s.%s: rows %v, want %v", b.SourceSchema, b.SourceTable, got, before[b.SourceSchema+"."+b.SourceTable]))
				}
			}
			judgeRelease(t, failures)
		})
	}
}

func mustExecConn(t *testing.T, conn *sql.Conn, statement string) {
	t.Helper()
	if _, err := conn.ExecContext(context.Background(), statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

// connRows returns every row of schema.table, ordered, as text.
func connRows(t *testing.T, conn *sql.Conn, schema, table string) []string {
	t.Helper()
	rows, err := conn.QueryContext(context.Background(), fmt.Sprintf("SELECT x::text FROM %s.%s AS x ORDER BY 1", quoteIdent(schema), quoteIdent(table)))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
