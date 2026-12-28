package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser/statements"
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

// listIdentitySequencesQuery reads the sequences identity columns own, with
// their columns and tables and the columns' defaults, in the order the columns
// are declared.
const listIdentitySequencesQuery = `
SELECT n.nspname, s.relname, t.relname, a.attname, COALESCE(cols.column_default, '')
FROM pg_catalog.pg_depend d
JOIN pg_catalog.pg_class s ON s.oid = d.objid AND s.relkind = 'S'
JOIN pg_catalog.pg_namespace n ON n.oid = s.relnamespace
JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
JOIN pg_catalog.pg_class t ON t.oid = a.attrelid
JOIN pg_catalog.pg_namespace tn ON tn.oid = t.relnamespace
LEFT JOIN information_schema.columns cols ON cols.table_schema = tn.nspname AND cols.table_name = t.relname AND cols.column_name = a.attname
WHERE d.deptype = 'a' AND a.attidentity IN ('a', 'd')
ORDER BY n.nspname, t.relname, a.attnum;`

// identitySequence is a sequence an identity column owns.
type identitySequence struct {
	schema, name, table, column string
}

func dumpCreateTables(ctx context.Context, txn *sql.Tx) (string, error) {
	identities, err := listIdentitySequences(ctx, txn)
	if err != nil {
		return "", err
	}
	created, err := listCreateStatements(ctx, txn)
	if err != nil {
		return "", err
	}
	var payloads []string
	var asts []tree.Statement
	var parsed []statements.Statements
	tables := make(map[string]int)
	// Every sequence the payloads create, identities' included, as schema
	// and name.
	var all [][2]string
	for _, payload := range created {
		// A table's payload holds its comments after its CREATE TABLE. A
		// first family that lost its columns is left out, as CREATE TABLE
		// refuses one stated empty.
		payload, _ = withoutEmptyFamily(payload)
		var ast tree.Statement
		stmts, err := crparser.Parse(payload)
		if err == nil && len(stmts) > 0 {
			ast = stmts[0].AST
			switch n := ast.(type) {
			case *tree.CreateTable:
				tables[n.Table.Schema()+"\x00"+n.Table.Object()] = len(payloads)
			case *tree.CreateSequence:
				all = append(all, [2]string{n.Name.Schema(), n.Name.Object()})
			}
		}
		payloads, asts, parsed = append(payloads, payload), append(asts, ast), append(parsed, stmts)
	}

	sb := &strings.Builder{}
	written := make(map[int]bool)
	// The sequences and tables the script has created so far, as
	// schema\x00name.
	sequences := make(map[string]bool)
	// The defaults taken out of a CREATE TABLE are set once every table
	// exists.
	var deferred []string
	write := func(i int) {
		written[i] = true
		payload, defaults := deferDefaults(payloads[i], parsed[i], all, sequences)
		deferred = append(deferred, defaults...)
		_, _ = sb.WriteString(payload)
		_, _ = sb.WriteString("\n\n")
		switch n := asts[i].(type) {
		case *tree.CreateSequence:
			sequences[n.Name.Schema()+"\x00"+n.Name.Object()] = true
		case *tree.CreateView:
			sequences[n.Name.Schema()+"\x00"+n.Name.Object()] = true
		case *tree.CreateTable:
			sequences[n.Table.Schema()+"\x00"+n.Table.Object()] = true
			// An identity's sequence renamed since its table was created is
			// renamed again from the name CREATE TABLE gives it.
			schema := n.Table.Schema()
			var renames [][2]string
			for _, identity := range identities {
				if identity.schema != schema || identity.table != n.Table.Object() {
					continue
				}
				created := createdSequenceName(identity, sequences)
				sequences[schema+"\x00"+created] = true
				if created != identity.name {
					renames = append(renames, [2]string{created, identity.name})
				}
			}
			taken := func(name string) bool { return sequences[schema+"\x00"+name] }
			for _, rename := range orderRenames(renames, taken) {
				fmt.Fprintf(sb, "ALTER SEQUENCE %s.%s RENAME TO %s.%s;\n\n", tree.NameString(schema), tree.NameString(rename[0]), tree.NameString(schema), tree.NameString(rename[1]))
				delete(sequences, schema+"\x00"+rename[0])
				sequences[schema+"\x00"+rename[1]] = true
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
				if owner, ok := tables[identities[j].schema+"\x00"+identities[j].table]; ok && !written[owner] {
					write(owner)
				}
				continue
			}
		}
		write(i)
	}
	for _, d := range deferred {
		_, _ = sb.WriteString(d)
		_, _ = sb.WriteString("\n\n")
	}
	return sb.String(), nil
}

// deferDefaults takes out of a CREATE TABLE payload each column default that
// calls a sequence not created yet, such as its own table's identity sequence
// or one an identity table moved ahead of creates later, and returns them as
// ALTER TABLE ... SET DEFAULT.
func deferDefaults(payload string, stmts statements.Statements, all [][2]string, sequences map[string]bool) (string, []string) {
	if len(stmts) == 0 {
		return payload, nil
	}
	create, ok := stmts[0].AST.(*tree.CreateTable)
	if !ok {
		return payload, nil
	}
	var defaults []string
	for _, def := range create.Defs {
		column, ok := def.(*tree.ColumnTableDef)
		if !ok {
			continue
		}
		for _, clause := range []struct {
			expr *tree.Expr
			set  string
		}{{&column.DefaultExpr.Expr, "SET DEFAULT"}, {&column.OnUpdateExpr.Expr, "SET ON UPDATE"}} {
			if *clause.expr == nil {
				continue
			}
			called := calledSequencesIn(*clause.expr)
			if !slices.ContainsFunc(all, func(sequence [2]string) bool {
				return !sequences[sequence[0]+"\x00"+sequence[1]] && slices.Contains(called, sequence[0]+"\x00"+sequence[1])
			}) {
				continue
			}
			defaults = append(defaults, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s %s %s;", create.Table.String(), column.Name.String(), clause.set, tree.AsString(*clause.expr)))
			*clause.expr = nil
		}
	}
	if len(defaults) == 0 {
		return payload, nil
	}
	text := tree.AsStringWithFlags(create, tree.FmtParsable) + ";"
	for _, stmt := range stmts[1:] {
		text += "\n" + stmt.SQL + ";"
	}
	return text, defaults
}

// listIdentitySequences returns the sequences identity columns own.
func listIdentitySequences(ctx context.Context, txn *sql.Tx) ([]identitySequence, error) {
	rows, err := txn.QueryContext(ctx, listIdentitySequencesQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var identities []identitySequence
	for rows.Next() {
		var i identitySequence
		var columnDefault string
		if err := rows.Scan(&i.schema, &i.name, &i.table, &i.column, &columnDefault); err != nil {
			return nil, err
		}
		// Another sequence OWNED BY the identity column is no identity's;
		// the column's nextval names its own.
		if !slices.Contains(calledSequences(columnDefault), i.schema+"\x00"+i.name) {
			continue
		}
		identities = append(identities, i)
	}
	return identities, rows.Err()
}

// createdSequenceName is the name CREATE TABLE gives an identity column's
// sequence: <table>_<column>_seq, numbered past a name a sequence that exists
// holds.
func createdSequenceName(i identitySequence, sequences map[string]bool) string {
	base := i.table + "_" + i.column + "_seq"
	name := base
	for n := 1; sequences[i.schema+"\x00"+name]; n++ {
		name = base + strconv.Itoa(n)
	}
	return name
}

// listCreateStatements returns the rows SHOW CREATE ALL TABLES answers, which
// TestCreateStatementsMatchShowCreateAllTables holds it to: the CREATE of each
// table, view and sequence after those it depends on, then the foreign keys,
// then their validation. SHOW CREATE ALL TABLES asks create_statements about
// each object again for each of the three, at about 25 ms an object; this reads
// it once.
func listCreateStatements(ctx context.Context, txn *sql.Tx) ([]string, error) {
	type object struct {
		create          string
		alter, validate []string
		dependsOn       []int64
	}
	objects := make(map[int64]*object)
	var ids []int64
	rows, err := txn.QueryContext(ctx, `
SELECT descriptor_id, create_nofks, array_to_json(alter_statements)::STRING, array_to_json(validate_statements)::STRING
FROM crdb_internal.create_statements
WHERE database_name = current_database() AND NOT is_virtual AND NOT is_temporary
ORDER BY descriptor_id;`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var o object
		var alter, validate string
		if err := rows.Scan(&id, &o.create, &alter, &validate); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(alter), &o.alter); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(validate), &o.validate); err != nil {
			return nil, err
		}
		objects[id] = &o
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	dependencies, err := txn.QueryContext(ctx, "SELECT descriptor_id, dependson_id FROM crdb_internal.backward_dependencies;")
	if err != nil {
		return nil, err
	}
	defer dependencies.Close()
	for dependencies.Next() {
		var id, dependsOn int64
		if err := dependencies.Scan(&id, &dependsOn); err != nil {
			return nil, err
		}
		if o := objects[id]; o != nil {
			o.dependsOn = append(o.dependsOn, dependsOn)
		}
	}
	if err := dependencies.Err(); err != nil {
		return nil, err
	}

	var creates, alters, validates []string
	visited := make(map[int64]bool)
	var visit func(id int64)
	visit = func(id int64) {
		o := objects[id]
		if o == nil || visited[id] {
			return
		}
		visited[id] = true
		for _, dependency := range o.dependsOn {
			visit(dependency)
		}
		creates = append(creates, o.create+";")
		for _, statement := range o.alter {
			alters = append(alters, statement+";")
		}
		for _, statement := range o.validate {
			validates = append(validates, statement+";")
		}
	}
	for _, id := range ids {
		visit(id)
	}
	if len(validates) > 0 {
		validates = append([]string{"-- Validate foreign key constraints. These can fail if there was unvalidated data during the SHOW CREATE ALL TABLES"}, validates...)
	}
	return slices.Concat(creates, alters, validates), nil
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

// orderRenames orders sequence renames, from and to, so that none renames to
// a name another still holds, moving one of a cycle aside to a free name.
func orderRenames(renames [][2]string, taken func(string) bool) [][2]string {
	var ordered [][2]string
	pending := slices.Clone(renames)
	// An aside name is free of the namespace and of every name a rename of
	// the batch holds or takes.
	used := func(name string) bool {
		return taken(name) || slices.ContainsFunc(renames, func(r [2]string) bool { return r[0] == name || r[1] == name }) ||
			slices.ContainsFunc(ordered, func(r [2]string) bool { return r[1] == name })
	}
	for len(pending) > 0 {
		i := slices.IndexFunc(pending, func(p [2]string) bool {
			return !slices.ContainsFunc(pending, func(q [2]string) bool { return q[0] == p[1] })
		})
		if i < 0 {
			aside := pending[0][0] + "_renaming"
			for n := 1; used(aside); n++ {
				aside = pending[0][0] + "_renaming" + strconv.Itoa(n)
			}
			ordered = append(ordered, [2]string{pending[0][0], aside})
			pending[0][0] = aside
			continue
		}
		ordered = append(ordered, pending[i])
		pending = slices.Delete(pending, i, i+1)
	}
	return ordered
}
