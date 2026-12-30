package driver

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"

	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// CockroachDB 26.1 and later refuse a session crdb_internal unless it sets
// allow_unsafe_internals, which CockroachDB advises against. The sync reads
// what it has there from SHOW statements and pg_catalog instead. An earlier
// release keeps crdb_internal: SHOW CREATE ALL TABLES takes ten times as long,
// and 25.2's pg_get_functiondef answers a procedure with its body alone.

// release matches the major and minor version SHOW CLUSTER SETTING version
// begins with: 26.1, or 25.4-upgrading-to-26.1-step-012.
var release = regexp.MustCompile(`^v?(\d+)\.(\d+)`)

// releaseAtLeast reports whether version is major.minor or later. A version it
// cannot read is not.
func releaseAtLeast(version string, major, minor int) bool {
	m := release.FindStringSubmatch(version)
	if m == nil {
		return false
	}
	gotMajor, err := strconv.Atoi(m[1])
	if err != nil {
		return false
	}
	gotMinor, err := strconv.Atoi(m[2])
	if err != nil {
		return false
	}
	return gotMajor > major || gotMajor == major && gotMinor >= minor
}

// internalsBlocked reports whether the server refuses crdb_internal. A cluster
// states its old version until an upgrade is finalized, so one a newer server
// may be running is asked for the setting, which has no value on a server
// without it.
func internalsBlocked(txn *sql.Tx, version string) (bool, error) {
	if releaseAtLeast(version, 26, 1) {
		return true, nil
	}
	if !releaseAtLeast(version, 25, 4) {
		return false, nil
	}
	var allowed sql.NullString
	if err := txn.QueryRow("SELECT current_setting('allow_unsafe_internals', true)").Scan(&allowed); err != nil {
		return false, err
	}
	return allowed.String == "off", nil
}

// statedRelation is a table or sequence and the CREATE statement the server
// writes for it.
type statedRelation struct {
	key       tableKey
	sequence  bool
	statement string
}

// createdRelation matches the kind and name a CREATE statement begins with.
var createdRelation = regexp.MustCompile(`^CREATE (TABLE|SEQUENCE) ((?:"(?:[^"]|"")*"|[^\s"(.]+)(?:\.(?:"(?:[^"]|"")*"|[^\s"(.]+))*)`)

// getShownRelations reads the CREATE statements from SHOW CREATE ALL TABLES,
// which unlike SHOW CREATE TABLE answers a login with no privilege on a table
// too. It states foreign keys, whose ON UPDATE is an action, in statements of
// their own.
func getShownRelations(txn *sql.Tx) ([]statedRelation, error) {
	rows, err := txn.Query("SHOW CREATE ALL TABLES")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var relations []statedRelation
	for rows.Next() {
		var statement string
		if err := rows.Scan(&statement); err != nil {
			return nil, err
		}
		m := createdRelation.FindStringSubmatch(statement)
		if m == nil {
			// A view, or a statement on a table made before it.
			continue
		}
		name, err := crparser.ParseQualifiedTableName(m[2])
		if err != nil {
			return nil, fmt.Errorf("the name in %q: %w", m[0], err)
		}
		relations = append(relations, statedRelation{
			key:       tableKey{Schema: name.Schema(), Table: name.Table()},
			sequence:  m[1] == "SEQUENCE",
			statement: statement,
		})
	}
	return relations, rows.Err()
}

// getShownIndex reads an index's CREATE statement from SHOW CREATE INDEXES.
func getShownIndex(txn *sql.Tx, table tableKey, index string) (string, error) {
	var statement string
	err := txn.QueryRow("SELECT create_statement FROM [SHOW CREATE INDEXES FROM "+qualifiedName(table)+"] WHERE index_name = $1", index).Scan(&statement)
	return statement, err
}

// listOwnedSequenceQuery reads the sequences of 25.4 and later, where the row of
// every sequence an identity column owns is of type 'i', the identity's own or
// not, and 26.4 states no default that calls the identity's own. That one is
// what pg_get_serial_sequence answers, and any other is read unowned.
const listOwnedSequenceQuery = `
SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option, o.relname, o.attname
FROM information_schema.sequences s
LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
LEFT JOIN (
	SELECT d.objid, t.relname, a.attname
	FROM pg_catalog.pg_depend d
	JOIN pg_catalog.pg_class sc ON sc.oid = d.objid AND sc.relkind = 'S'
	JOIN pg_catalog.pg_class t ON t.oid = d.refobjid AND t.relkind = 'r'
	JOIN pg_catalog.pg_namespace tn ON tn.oid = t.relnamespace
	JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
	WHERE d.deptype = 'a' OR d.deptype = 'i'
		AND pg_get_serial_sequence(quote_ident(tn.nspname) || '.' || quote_ident(t.relname), a.attname)::REGCLASS::OID = d.objid
) o ON o.objid = c.oid
ORDER BY s.sequence_schema, s.sequence_name;`

// listTriggerQuery reads every trigger, whatever its name and the login's
// privileges. pg_get_triggerdef is new in 26.2.
var listTriggerQuery = fmt.Sprintf(`
SELECT n.nspname, c.relname, t.tgname, pg_get_triggerdef(t.oid)
FROM pg_catalog.pg_trigger t
JOIN pg_catalog.pg_class c ON c.oid = t.tgrelid
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE NOT t.tgisinternal AND n.nspname NOT IN (%s)
ORDER BY n.nspname, c.relname, t.tgname;`, crrawanalysis.SystemSchemaWhereClause)

func getCatalogTriggers(txn *sql.Tx) (map[tableKey][]*metadatapb.TriggerMetadata, error) {
	rows, err := txn.Query(listTriggerQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	triggers := make(map[tableKey][]*metadatapb.TriggerMetadata)
	for rows.Next() {
		var key tableKey
		var name, statement string
		if err := rows.Scan(&key.Schema, &key.Table, &name, &statement); err != nil {
			return nil, err
		}
		triggers[key] = append(triggers[key], triggerMetadata(name, strings.TrimSuffix(statement, ";")))
	}
	return triggers, rows.Err()
}
