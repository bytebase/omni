package driver

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"slices"
	"strconv"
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

// listSequencesQuery reads the database's sequences and, for one an identity
// column owns, the column and its table.
const listSequencesQuery = `
SELECT n.nspname, s.relname, COALESCE(t.relname, ''), COALESCE(a.attname, '')
FROM pg_catalog.pg_class s
JOIN pg_catalog.pg_namespace n ON n.oid = s.relnamespace
LEFT JOIN pg_catalog.pg_depend d ON d.objid = s.oid AND d.deptype = 'a'
LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid AND a.attidentity IN ('a', 'd')
LEFT JOIN pg_catalog.pg_class t ON t.oid = a.attrelid
WHERE s.relkind = 'S'
ORDER BY n.nspname, s.relname;`

// identitySequence is a sequence an identity column owns.
type identitySequence struct {
	schema, name, table, column string
}

func dumpCreateTables(ctx context.Context, txn *sql.Tx) (string, error) {
	sequences, identities, err := listSequences(ctx, txn)
	if err != nil {
		return "", err
	}
	rows, err := txn.QueryContext(ctx, "SELECT create_statement FROM [SHOW CREATE ALL TABLES];")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var payloads []string
	var asts []tree.Statement
	tables := make(map[string]int)
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return "", err
		}
		var ast tree.Statement
		if stmts, err := crparser.Parse(payload); err == nil && len(stmts) == 1 {
			ast = stmts[0].AST
			if create, ok := ast.(*tree.CreateTable); ok {
				tables[create.Table.Schema()+"."+create.Table.Object()] = len(payloads)
			}
		}
		payloads, asts = append(payloads, payload), append(asts, ast)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}

	sb := &strings.Builder{}
	written := make(map[int]bool)
	write := func(i int) {
		written[i] = true
		_, _ = sb.WriteString(payloads[i])
		_, _ = sb.WriteString("\n\n")
		create, ok := asts[i].(*tree.CreateTable)
		if !ok {
			return
		}
		// An identity's sequence renamed since its table was created is
		// renamed again from the name CREATE TABLE gives it.
		for _, identity := range identities {
			if identity.schema != create.Table.Schema() || identity.table != create.Table.Object() {
				continue
			}
			if created := createdSequenceName(identity, sequences); created != identity.name {
				fmt.Fprintf(sb, "ALTER SEQUENCE %s.%s RENAME TO %s.%s;\n\n", tree.NameString(identity.schema), tree.NameString(created), tree.NameString(identity.schema), tree.NameString(identity.name))
			}
		}
	}
	for i := range payloads {
		if written[i] {
			continue
		}
		// SHOW CREATE ALL TABLES states an identity column's sequence too,
		// before whatever calls it, which may precede the identity's own
		// table. The table, whose CREATE TABLE creates the sequence, goes there
		// instead.
		if create, ok := asts[i].(*tree.CreateSequence); ok {
			if j := slices.IndexFunc(identities, func(identity identitySequence) bool {
				return identity.schema == create.Name.Schema() && identity.name == create.Name.Object()
			}); j >= 0 {
				if owner, ok := tables[identities[j].schema+"."+identities[j].table]; ok && !written[owner] {
					write(owner)
				}
				continue
			}
		}
		write(i)
	}
	return sb.String(), nil
}

// listSequences returns the database's sequences, as schema.name, and those
// identity columns own.
func listSequences(ctx context.Context, txn *sql.Tx) (map[string]bool, []identitySequence, error) {
	rows, err := txn.QueryContext(ctx, listSequencesQuery)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	sequences := make(map[string]bool)
	var identities []identitySequence
	for rows.Next() {
		var i identitySequence
		if err := rows.Scan(&i.schema, &i.name, &i.table, &i.column); err != nil {
			return nil, nil, err
		}
		sequences[i.schema+"."+i.name] = true
		if i.column != "" {
			identities = append(identities, i)
		}
	}
	return sequences, identities, rows.Err()
}

// createdSequenceName is the name CREATE TABLE gives an identity column's
// sequence: <table>_<column>_seq, numbered past a name another sequence holds.
func createdSequenceName(i identitySequence, sequences map[string]bool) string {
	base := i.table + "_" + i.column + "_seq"
	name := base
	for n := 1; name != i.name && sequences[i.schema+"."+name]; n++ {
		name = base + strconv.Itoa(n)
	}
	return name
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
