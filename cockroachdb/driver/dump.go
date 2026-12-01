package driver

import (
	"context"
	"database/sql"
	"io"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	"github.com/cockroachdb/cockroach-go/v2/crdb"
)

// Dump writes the database's DDL as CockroachDB states it. The server's own
// SHOW CREATE answers are the only DDL CockroachDB publishes for its objects,
// and the caller's metadata narrows nothing: the parameter is the contract's,
// not a source of text. Zone configurations are cluster configuration, which
// SHOW CREATE ALL TABLES leaves out and neither the dump nor the sync keeps.
func (d *Driver) Dump(ctx context.Context, w io.Writer, _ *metadatapb.DatabaseSchemaMetadata) error {
	sb := &strings.Builder{}
	if err := crdb.ExecuteTx(ctx, d.db, &sql.TxOptions{
		ReadOnly: true,
	}, func(txn *sql.Tx) error {
		sb.Reset()
		createSchemas, err := dumpCreateSchemas(ctx, txn)
		if err != nil {
			return err
		}
		_, _ = sb.WriteString(createSchemas)

		createTables, err := dumpCreateTables(ctx, txn)
		if err != nil {
			return err
		}
		_, _ = sb.WriteString(createTables)

		return nil
	}); err != nil {
		return err
	}

	_, err := w.Write([]byte(sb.String()))
	return err
}

// listIdentitySequencesQuery reads the sequences identity columns own.
const listIdentitySequencesQuery = `
SELECT n.nspname, s.relname
FROM pg_catalog.pg_depend d
JOIN pg_catalog.pg_class s ON s.oid = d.objid AND s.relkind = 'S'
JOIN pg_catalog.pg_namespace n ON n.oid = s.relnamespace
JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
WHERE d.deptype = 'a' AND a.attidentity IN ('a', 'd');`

func dumpCreateTables(ctx context.Context, txn *sql.Tx) (string, error) {
	identities, err := identitySequences(ctx, txn)
	if err != nil {
		return "", err
	}
	sb := &strings.Builder{}
	rows, err := txn.QueryContext(ctx, "SELECT create_statement FROM [SHOW CREATE ALL TABLES];")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return "", err
		}
		// SHOW CREATE ALL TABLES states an identity column's sequence too, which
		// the column's CREATE TABLE creates again under another name.
		if stmts, err := crparser.Parse(payload); err == nil && len(stmts) == 1 {
			if create, ok := stmts[0].AST.(*tree.CreateSequence); ok && identities[create.Name.Schema()+"."+create.Name.Object()] {
				continue
			}
		}
		_, _ = sb.WriteString(payload)
		_, _ = sb.WriteString("\n\n")
	}

	if err := rows.Err(); err != nil {
		return "", err
	}

	return sb.String(), nil
}

// identitySequences returns the sequences identity columns own, keyed by
// schema.name.
func identitySequences(ctx context.Context, txn *sql.Tx) (map[string]bool, error) {
	rows, err := txn.QueryContext(ctx, listIdentitySequencesQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	identities := make(map[string]bool)
	for rows.Next() {
		var schema, name string
		if err := rows.Scan(&schema, &name); err != nil {
			return nil, err
		}
		identities[schema+"."+name] = true
	}
	return identities, rows.Err()
}

func dumpCreateSchemas(ctx context.Context, txn *sql.Tx) (string, error) {
	sb := &strings.Builder{}
	rows, err := txn.QueryContext(ctx, "SELECT create_statement FROM [SHOW CREATE ALL SCHEMAS];")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return "", err
		}
		// Skip public schema
		if strings.HasSuffix(payload, " public;") {
			continue
		}
		_, _ = sb.WriteString(payload)
		_, _ = sb.WriteString("\n\n")
	}

	if err := rows.Err(); err != nil {
		return "", err
	}

	return sb.String(), nil
}
