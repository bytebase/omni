package catalog_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/cockroachdb/catalog"
	"github.com/bytebase/omni/cockroachdb/driver"
	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/metadata"
)

// migrationCase is a source and a target schema, each written as CockroachDB
// DDL. The test syncs both from the server, generates the migration between
// the snapshots, runs it on the source, and requires the result to sync to
// the target. A column a target adds comes last, where CockroachDB adds it.
// Each query of unchanged must return no rows after the migration.
type migrationCase struct {
	name      string
	source    string
	target    string
	unchanged []string
}

func migrationCases() []migrationCase {
	return []migrationCase{
		{
			name: "tables",
			source: `CREATE SCHEMA fid_m;
CREATE TYPE fid_m.status AS ENUM ('new', 'done');
CREATE TYPE fid_m.level AS ENUM ('high');
CREATE SEQUENCE fid_m.ids START WITH 10;
CREATE TABLE fid_m.customers (
    id INT8 PRIMARY KEY,
    email STRING NOT NULL,
    nick STRING,
    age INT4 DEFAULT 0,
    legacy STRING,
    CONSTRAINT customers_age_check CHECK (age >= 0)
);
COMMENT ON TABLE fid_m.customers IS 'old';
COMMENT ON COLUMN fid_m.customers.legacy IS 'going';
CREATE INDEX customers_nick_idx ON fid_m.customers (nick);
CREATE INDEX customers_email_idx ON fid_m.customers (email);
CREATE TABLE fid_m.orders (
    id INT8 NOT NULL,
    customer_id INT8 REFERENCES fid_m.customers (id),
    status fid_m.status DEFAULT 'new',
    CONSTRAINT orders_pkey PRIMARY KEY (id)
);
CREATE TABLE fid_m.gone (id INT8 PRIMARY KEY, customer_id INT8 REFERENCES fid_m.customers (id));
CREATE TYPE fid_m."Mood" AS ENUM ('ok');
CREATE TABLE fid_m.rekey (id INT8 PRIMARY KEY, replacement INT8 NOT NULL);
CREATE SEQUENCE fid_m.ticket_seq;
CREATE TABLE fid_m.tickets (id INT8 PRIMARY KEY, n INT8 DEFAULT nextval('fid_m.ticket_seq'));
CREATE TABLE fid_m.codes (id INT8 PRIMARY KEY, code STRING NOT NULL, label STRING, UNIQUE INDEX codes_code_key (code));
CREATE TABLE fid_m.uses (id INT8 PRIMARY KEY, code STRING REFERENCES fid_m.codes (code));
CREATE TABLE fid_m.amounts (id INT8 PRIMARY KEY, amount DECIMAL, INDEX amounts_amount_idx (amount));
CREATE TABLE fid_m.prices (id INT8 PRIMARY KEY, price DECIMAL, CONSTRAINT prices_price_check CHECK (price > 0));
COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive';
CREATE FUNCTION fid_m.price_text() RETURNS STRING LANGUAGE SQL STABLE AS $$ SELECT max(price)::STRING FROM fid_m.prices $$;
CREATE TABLE fid_m.owners (id INT8 PRIMARY KEY, a INT8, b INT8);
CREATE SEQUENCE fid_m.owned_seq OWNED BY fid_m.owners.a;
CREATE TABLE fid_m.gone_owner (id INT8 PRIMARY KEY, n INT8);
CREATE SEQUENCE fid_m.gone_owner_seq OWNED BY fid_m.gone_owner.n;
CREATE TABLE fid_m.calc (id INT8 PRIMARY KEY, a INT8, b INT8 AS (a + 1) STORED);
CREATE TYPE fid_m.shade AS ENUM ('light', 'dark');
CREATE TABLE fid_m.paints (id INT8 PRIMARY KEY, shade fid_m.shade);
CREATE SEQUENCE fid_m.cached_seq CACHE 4;
CREATE SEQUENCE fid_m.reset_seq CACHE 4;
CREATE SEQUENCE fid_m.sk_seq;
CREATE TABLE fid_m.seqkey (id INT8 PRIMARY KEY DEFAULT nextval('fid_m.sk_seq'), replacement INT8 NOT NULL);
CREATE TYPE fid_m.st AS ENUM ('old', 'new');
CREATE TABLE fid_m.stt (id INT8 PRIMARY KEY, s fid_m.st DEFAULT 'old');
CREATE TABLE fid_m.parent2 (id INT8 PRIMARY KEY, replacement INT8 NOT NULL);
CREATE TABLE fid_m.child2 (id INT8 PRIMARY KEY, pid INT8 REFERENCES fid_m.parent2 (id));
CREATE TABLE fid_m.rekey2 (id INT8 PRIMARY KEY, replacement INT8 NOT NULL);
CREATE SCHEMA fid_gone;
CREATE TYPE fid_gone.kind AS ENUM ('x');
`,
			target: `CREATE SCHEMA fid_m;
CREATE SCHEMA fid_new;
COMMENT ON SCHEMA fid_m IS 'migrated';
CREATE TYPE fid_m.status AS ENUM ('new', 'paid', 'done', 'void');
CREATE TYPE fid_m.level AS ENUM ('low', 'mid', 'high');
CREATE SEQUENCE fid_m.ids START WITH 10 INCREMENT BY 2 CACHE 4;
CREATE TABLE fid_m.customers (
    id INT8 PRIMARY KEY,
    email STRING,
    nick STRING NOT VISIBLE,
    age INT8 DEFAULT 18 NOT NULL,
    joined TIMESTAMPTZ DEFAULT now(),
    CONSTRAINT customers_age_check CHECK (age >= 18),
    CONSTRAINT customers_email_check CHECK (email != '')
);
COMMENT ON TABLE fid_m.customers IS 'new';
COMMENT ON COLUMN fid_m.customers.email IS 'login';
CREATE INDEX customers_nick_idx ON fid_m.customers (nick DESC);
CREATE UNIQUE INDEX customers_joined_key ON fid_m.customers (joined) STORING (email);
COMMENT ON INDEX fid_m.customers@customers_joined_key IS 'joins';
CREATE TABLE fid_m.orders (
    id INT8 NOT NULL,
    customer_id INT8,
    status fid_m.status DEFAULT 'paid',
    line INT8 NOT NULL DEFAULT 1,
    CONSTRAINT orders_pkey PRIMARY KEY (id, line),
    CONSTRAINT orders_customer_fk FOREIGN KEY (customer_id) REFERENCES fid_m.customers (id) ON DELETE CASCADE
);
CREATE TABLE fid_new.audit (at TIMESTAMPTZ, customer_id INT8 REFERENCES fid_m.customers (id), id INT8 DEFAULT nextval('fid_m.ids'));
COMMENT ON TABLE fid_new.audit IS e'first;\n\nsecond';
CREATE TYPE fid_m."Mood" AS ENUM ('ok');
CREATE TABLE fid_m.moods (id INT8 PRIMARY KEY, m fid_m."Mood" DEFAULT 'ok');
CREATE TABLE fid_m.rekey (replacement INT8 PRIMARY KEY);
CREATE TABLE fid_m.tickets (id INT8 PRIMARY KEY, n INT8);
CREATE TABLE fid_m.codes (id INT8 PRIMARY KEY, code STRING NOT NULL, label STRING, UNIQUE INDEX codes_code_key (code) STORING (label));
CREATE TABLE fid_m.uses (id INT8 PRIMARY KEY, code STRING REFERENCES fid_m.codes (code));
CREATE TABLE fid_m.amounts (id INT8 PRIMARY KEY, amount STRING, INDEX amounts_amount_idx (amount));
CREATE TABLE fid_m.prices (id INT8 PRIMARY KEY, price FLOAT8, CONSTRAINT prices_price_check CHECK (price > 0));
COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive';
CREATE FUNCTION fid_m.price_text() RETURNS STRING LANGUAGE SQL STABLE AS $$ SELECT max(price)::STRING FROM fid_m.prices $$;
CREATE TABLE fid_m.owners (id INT8 PRIMARY KEY, b INT8);
CREATE SEQUENCE fid_m.owned_seq OWNED BY fid_m.owners.b;
CREATE TABLE fid_m.calc (id INT8 PRIMARY KEY);
CREATE TABLE fid_m.paints (id INT8 PRIMARY KEY, shade STRING);
CREATE SEQUENCE fid_m.cached_seq CACHE 8;
CREATE SEQUENCE fid_m.reset_seq;
CREATE TABLE fid_m.seqkey (replacement INT8 PRIMARY KEY);
CREATE TYPE fid_m.st AS ENUM ('new');
CREATE TABLE fid_m.stt (id INT8 PRIMARY KEY, s fid_m.st DEFAULT 'new');
CREATE TABLE fid_m.parent2 (id INT8 NOT NULL, replacement INT8 PRIMARY KEY, UNIQUE INDEX parent2_id_key (id));
CREATE TABLE fid_m.child2 (id INT8 PRIMARY KEY, pid INT8 REFERENCES fid_m.parent2 (id));
CREATE TABLE fid_m.rekey2 (id INT8, replacement INT8 PRIMARY KEY);
`,
		},
		{
			name: "views-routines",
			source: `CREATE SCHEMA fid_v;
CREATE TABLE fid_v.items (id INT8 PRIMARY KEY, name STRING, price DECIMAL(10, 2), legacy INT8, bonus INT8);
CREATE VIEW fid_v.priced AS SELECT id, name, legacy FROM fid_v.items WHERE price > 0;
CREATE VIEW fid_v.priced_names AS SELECT name FROM fid_v.priced;
CREATE VIEW fid_v.unchanged AS SELECT id FROM fid_v.items;
CREATE VIEW fid_v.dropped AS SELECT name FROM fid_v.items;
CREATE MATERIALIZED VIEW fid_v.totals AS SELECT name, sum(price) AS total FROM fid_v.items GROUP BY name;
CREATE INDEX totals_name_idx ON fid_v.totals (name);
CREATE FUNCTION fid_v.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b $$;
CREATE FUNCTION fid_v.gone() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
CREATE FUNCTION fid_v.count_items() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.items $$;
CREATE TABLE fid_v.tagged (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.gone());
CREATE TABLE fid_v.old_items (id INT8 PRIMARY KEY);
CREATE FUNCTION fid_v.count_old() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.old_items $$;
CREATE VIEW fid_v.named (renamed) AS SELECT id FROM fid_v.items;
CREATE FUNCTION fid_v.ra() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
CREATE FUNCTION fid_v.rb() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.ra() $$;
CREATE FUNCTION fid_v.c_const() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
CREATE TABLE fid_v.ct1 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.c_const());
CREATE FUNCTION fid_v.cz_read() RETURNS INT8 LANGUAGE SQL AS $$ SELECT count(*) FROM fid_v.ct1 $$;
CREATE TABLE fid_v.ct2 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.cz_read());
CREATE FUNCTION fid_v.colfn() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 3 $$;
CREATE TABLE fid_v.keep (id INT8 PRIMARY KEY, x INT8 DEFAULT fid_v.colfn());
CREATE FUNCTION fid_v.callee() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
CREATE FUNCTION fid_v.caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.callee() $$;
CREATE FUNCTION fid_v.count_old_caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.count_old() $$;
CREATE TABLE fid_v.ab (id INT8 PRIMARY KEY, a INT8, b INT8);
CREATE FUNCTION fid_v.read_ab() RETURNS INT8 LANGUAGE SQL AS $$ SELECT max(a) FROM fid_v.ab $$;
CREATE FUNCTION fid_v.rt() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
CREATE TABLE fid_v.pab (id INT8 PRIMARY KEY, a INT8, b INT8);
CREATE MATERIALIZED VIEW fid_v.m_named (before_name) AS SELECT id FROM fid_v.items;
CREATE TABLE fid_v.grow (id INT8 PRIMARY KEY);
INSERT INTO fid_v.grow VALUES (1), (2);
CREATE FUNCTION fid_v.nine() RETURNS INT8 LANGUAGE SQL AS $$ SELECT NULL::INT8 $$;
CREATE TABLE fid_v.keyed (id INT8 PRIMARY KEY);
INSERT INTO fid_v.keyed VALUES (1), (2);
CREATE SEQUENCE fid_v.pseq;
CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT nextval('fid_v.pseq')) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$;
CREATE FUNCTION fid_v.ov() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
CREATE FUNCTION fid_v.ov(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.ov() + n $$;
CREATE FUNCTION fid_v.seven() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 7 $$;
CREATE FUNCTION fid_v.pf() RETURNS INT8 LANGUAGE SQL AS $$ SELECT COALESCE(max(a), 0) FROM fid_v.pab $$;
CREATE TABLE fid_v.puse (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.pf(), CONSTRAINT puse_v_check CHECK (v >= fid_v.pf() - 1000));
`,
			target: `CREATE SCHEMA fid_v;
CREATE TABLE fid_v.items (id INT8 PRIMARY KEY, name STRING, price DECIMAL(10, 2), bonus INT8);
CREATE VIEW fid_v.priced AS SELECT id, name FROM fid_v.items WHERE price > 1;
CREATE VIEW fid_v.priced_names AS SELECT name FROM fid_v.priced;
CREATE VIEW fid_v.unchanged AS SELECT id FROM fid_v.items;
CREATE MATERIALIZED VIEW fid_v.totals AS SELECT name, sum(price) AS total FROM fid_v.items GROUP BY name;
CREATE INDEX totals_total_idx ON fid_v.totals (total);
CREATE FUNCTION fid_v.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b + 0 $$;
CREATE FUNCTION fid_v.count_items() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.priced $$;
CREATE FUNCTION fid_v.touch() RETURNS INT8 LANGUAGE PLPGSQL AS $$ BEGIN RETURN (SELECT count(*) FROM fid_v.items); END $$;
CREATE FUNCTION fid_v.bonus() RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT 5 $$;
ALTER TABLE fid_v.items ALTER COLUMN bonus SET DEFAULT fid_v.bonus();
CREATE TABLE fid_v.tagged (id INT8 PRIMARY KEY, v INT8);
CREATE FUNCTION fid_v.count_old() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.items $$;
CREATE VIEW fid_v.named (other) AS SELECT id FROM fid_v.items;
CREATE TABLE fid_v.keep (id INT8 PRIMARY KEY);
CREATE FUNCTION fid_v.callee() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 2 $$;
CREATE FUNCTION fid_v.caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.callee() $$;
CREATE FUNCTION fid_v.count_old_caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.count_old() $$;
CREATE TABLE fid_v.ab (id INT8 PRIMARY KEY, b INT8);
CREATE FUNCTION fid_v.read_ab() RETURNS INT8 LANGUAGE SQL AS $$ SELECT max(b) FROM fid_v.ab $$;
CREATE FUNCTION fid_v.xa() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 7 $$;
ALTER TABLE fid_v.ab ADD COLUMN x INT8;
ALTER TABLE fid_v.ab ALTER COLUMN x SET DEFAULT fid_v.xa();
CREATE FUNCTION fid_v.xb() RETURNS INT8 LANGUAGE SQL AS $$ SELECT max(x) FROM fid_v.ab $$;
CREATE FUNCTION fid_v.rt() RETURNS STRING LANGUAGE SQL AS $$ SELECT 'x' $$;
CREATE TABLE fid_v.pab (id INT8 PRIMARY KEY, b INT8);
CREATE FUNCTION fid_v.seven() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 7 $$;
CREATE FUNCTION fid_v.eight() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 8 $$;
CREATE FUNCTION fid_v.nine() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 10 $$;
CREATE TABLE fid_v.grow (id INT8 PRIMARY KEY, s INT8 DEFAULT fid_v.seven(), e INT8 NOT NULL DEFAULT fid_v.eight(), z INT8 NOT NULL DEFAULT fid_v.nine());
CREATE MATERIALIZED VIEW fid_v.grown AS SELECT id, s FROM fid_v.grow;
CREATE FUNCTION fid_v.next_id() RETURNS INT8 LANGUAGE SQL VOLATILE AS $$ SELECT unique_rowid() $$;
CREATE TABLE fid_v.keyed (id INT8 NOT NULL, n INT8 NOT NULL DEFAULT fid_v.next_id(), CONSTRAINT keyed_pkey PRIMARY KEY (n));
CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT 0) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$;
CREATE MATERIALIZED VIEW fid_v.m_named (after_name) AS SELECT id FROM fid_v.items;
CREATE FUNCTION fid_v.pf() RETURNS INT8 LANGUAGE SQL AS $$ SELECT COALESCE(max(b), 0) FROM fid_v.pab $$;
CREATE TABLE fid_v.puse (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.pf(), CONSTRAINT puse_v_check CHECK (v >= fid_v.pf() - 1000));
ALTER TABLE fid_v.items ADD COLUMN doubled DECIMAL AS (price * 2) VIRTUAL;
CREATE TABLE fid_v.scored (id INT8 PRIMARY KEY, score INT8 DEFAULT fid_v.add(1, 2));
CREATE VIEW fid_v.cheap AS SELECT p.id FROM fid_v.priced AS p JOIN fid_v.items AS i ON i.id = p.id;
`,
			unchanged: []string{"SELECT id FROM fid_v.grown WHERE s IS NULL"},
		},
		{
			name: "identity-families",
			source: `CREATE SCHEMA fid_i;
CREATE TABLE fid_i.t (
    id INT8 PRIMARY KEY,
    a INT8 GENERATED ALWAYS AS IDENTITY,
    b INT8 GENERATED BY DEFAULT AS IDENTITY (START WITH 5),
    c INT8 NOT NULL DEFAULT 0,
    d INT8 GENERATED BY DEFAULT AS IDENTITY,
    x STRING,
    FAMILY f1 (id, a, b, c, d),
    FAMILY f2 (x)
);
CREATE TABLE fid_i.refill (id INT8 PRIMARY KEY, y STRING, FAMILY p (id), FAMILY q (y));
CREATE TABLE fid_i.plain (id INT8 PRIMARY KEY, n INT4 NOT NULL);
CREATE TABLE fid_i.owner_gone (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY);
CREATE TABLE fid_i.keeps (id INT8 PRIMARY KEY, v INT8 DEFAULT nextval('fid_i.owner_gone_id_seq'));
`,
			target: `CREATE SCHEMA fid_i;
CREATE TABLE fid_i.t (
    id INT8 PRIMARY KEY,
    a INT8 GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY 3 MAXVALUE 500 CACHE 10),
    b INT8 NOT NULL DEFAULT 7,
    c INT8 GENERATED ALWAYS AS IDENTITY (START WITH 100),
    d INT8 GENERATED BY DEFAULT AS IDENTITY (MINVALUE 0 START WITH 0),
    x STRING,
    y STRING,
    z STRING,
    w STRING,
    v STRING,
    FAMILY f1 (id, a, b, c, d, y),
    FAMILY f2 (x, z),
    FAMILY f3 (w, v)
);
CREATE TABLE fid_i.refill (id INT8 PRIMARY KEY, y2 STRING, FAMILY p (id), FAMILY q (y2));
CREATE TABLE fid_i.plain (id INT8 PRIMARY KEY, n INT4 GENERATED BY DEFAULT AS IDENTITY, s STRING, FAMILY "primary" (id, n), FAMILY side (s));
ALTER SEQUENCE fid_i.t_d_seq RENAME TO fid_i.d_numbers;
ALTER SEQUENCE fid_i.plain_n_seq RENAME TO fid_i.plain_numbers;
CREATE TABLE fid_i.keeps (id INT8 PRIMARY KEY, v INT8);
`,
		},
		{
			name: "storage-on-update",
			source: `CREATE SCHEMA fid_o;
CREATE TABLE fid_o.add_ttl (id INT8 PRIMARY KEY);
CREATE TABLE fid_o.change_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days', ttl_job_cron = '@daily');
CREATE TABLE fid_o.drop_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days', ttl_select_batch_size = 50);
CREATE TABLE fid_o.drop_batch (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days', ttl_select_batch_size = 50);
CREATE TABLE fid_o.tuned (id INT8 PRIMARY KEY) WITH (sql_stats_automatic_collection_enabled = false);
CREATE TABLE fid_o.touched (id INT8 PRIMARY KEY, a TIMESTAMPTZ, b TIMESTAMPTZ ON UPDATE now(), c INT8 ON UPDATE 1);
CREATE TABLE fid_o.switch_ttl (id INT8 PRIMARY KEY, expires TIMESTAMPTZ NOT NULL) WITH (ttl_expire_after = '3 days');
`,
			target: `CREATE SCHEMA fid_o;
CREATE TABLE fid_o.add_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '1 day');
CREATE TABLE fid_o.change_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '5 days');
CREATE TABLE fid_o.drop_ttl (id INT8 PRIMARY KEY);
CREATE TABLE fid_o.drop_batch (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
CREATE TABLE fid_o.tuned (id INT8 PRIMARY KEY) WITH (exclude_data_from_backup = true);
CREATE TABLE fid_o.touched (id INT8 PRIMARY KEY, a TIMESTAMPTZ ON UPDATE now(), b TIMESTAMPTZ, c INT8 ON UPDATE 2);
CREATE TABLE fid_o.created (id INT8 PRIMARY KEY, x INT8 ON UPDATE 3) WITH (ttl_expire_after = '2 days');
CREATE TABLE fid_o.switch_ttl (id INT8 PRIMARY KEY, expires TIMESTAMPTZ NOT NULL) WITH (ttl_expiration_expression = 'expires');
`,
		},
		{
			name: "sequence-defaults",
			source: `CREATE SCHEMA fid_s;
CREATE SEQUENCE fid_s.n_seq;
CREATE TABLE fid_s.filled (id INT8 PRIMARY KEY);
INSERT INTO fid_s.filled VALUES (1), (2);
CREATE TABLE fid_s.empty (id INT8 PRIMARY KEY);
CREATE TABLE fid_s.touched (id INT8 PRIMARY KEY, u INT8 ON UPDATE 0) WITH (ttl_expire_after = '3 days');
INSERT INTO fid_s.touched (id, u, crdb_internal_expiration) VALUES (1, 1, '2999-01-01'), (2, 2, '2999-01-01');
CREATE TABLE fid_s.ttl_new (id INT8 PRIMARY KEY);
INSERT INTO fid_s.ttl_new VALUES (1);
`,
			target: `CREATE SCHEMA fid_s;
CREATE SEQUENCE fid_s.n_seq;
CREATE SEQUENCE fid_s.m_seq START WITH 100;
CREATE TABLE fid_s.filled (
    id INT8 PRIMARY KEY,
    n INT8 DEFAULT nextval('fid_s.n_seq'),
    m INT8 NOT NULL DEFAULT nextval('fid_s.m_seq') + 1,
    k INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'),
    UNIQUE INDEX filled_k_key (k)
);
CREATE TABLE fid_s.empty (id INT8 PRIMARY KEY, n INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'));
CREATE TABLE fid_s.touched (id INT8 PRIMARY KEY, u INT8 ON UPDATE 0, n INT8 DEFAULT nextval('fid_s.n_seq')) WITH (ttl_expire_after = '3 days');
CREATE MATERIALIZED VIEW fid_s.filled_n AS SELECT id, n FROM fid_s.filled;
CREATE VIEW fid_s.filled_v AS SELECT id, m FROM fid_s.filled;
CREATE MATERIALIZED VIEW fid_s.filled_m AS SELECT id, m FROM fid_s.filled_v;
CREATE MATERIALIZED VIEW fid_s.inverse AS SELECT id, 1000 // COALESCE(n, 0) AS q FROM fid_s.filled;
CREATE TABLE fid_s.ttl_new (id INT8 PRIMARY KEY, n INT8 DEFAULT nextval('fid_s.n_seq')) WITH (ttl_expire_after = '3 days');
`,
			unchanged: []string{
				"SELECT id FROM fid_s.filled_n WHERE n IS NULL",
				"SELECT id FROM fid_s.filled_m WHERE m IS NULL",
				"SELECT id FROM fid_s.touched WHERE u IS DISTINCT FROM id OR crdb_internal_expiration <> '2999-01-01' OR n IS NULL",
			},
		},
		{
			name: "constraints-sequences",
			source: `CREATE SCHEMA fid_c;
SET experimental_enable_unique_without_index_constraints = true;
CREATE TABLE fid_c.t (
    id INT8 PRIMARY KEY,
    a INT8,
    b INT8,
    c INT8,
    gone INT8,
    CONSTRAINT dropped UNIQUE WITHOUT INDEX (a, b),
    CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
    CONSTRAINT changed UNIQUE WITHOUT INDEX (b),
    CONSTRAINT indexed UNIQUE WITHOUT INDEX (c),
    CONSTRAINT unindexed UNIQUE (c, a),
    CONSTRAINT with_column UNIQUE WITHOUT INDEX (gone)
);
COMMENT ON CONSTRAINT kept ON fid_c.t IS 'before';
COMMENT ON CONSTRAINT t_pkey ON fid_c.t IS 'before';
CREATE TABLE fid_c.child (id INT8 PRIMARY KEY, b INT8 REFERENCES fid_c.t (b));
CREATE TABLE fid_c.keyless (a INT8);
COMMENT ON COLUMN fid_c.keyless.rowid IS 'before';
COMMENT ON CONSTRAINT keyless_pkey ON fid_c.keyless IS 'before';
COMMENT ON INDEX fid_c.keyless@keyless_pkey IS 'before';
CREATE TABLE fid_c.keyless2 (a INT8);
CREATE SEQUENCE fid_c.to_node CACHE 3;
CREATE SEQUENCE fid_c.to_session PER NODE CACHE 7;
CREATE SEQUENCE fid_c.to_default PER NODE CACHE 7;
CREATE SEQUENCE fid_c.to_virtual;
CREATE TABLE fid_c.numbered (id INT8 PRIMARY KEY, n INT8 GENERATED BY DEFAULT AS IDENTITY (CACHE 4), m INT8 GENERATED BY DEFAULT AS IDENTITY);
`,
			target: `CREATE SCHEMA fid_c;
SET experimental_enable_unique_without_index_constraints = true;
CREATE TABLE fid_c.t (
    id INT8 PRIMARY KEY,
    a INT8,
    b INT8,
    c INT8,
    d INT8,
    CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
    CONSTRAINT changed UNIQUE WITHOUT INDEX (b) WHERE a > 0,
    CONSTRAINT indexed UNIQUE (c),
    CONSTRAINT unindexed UNIQUE WITHOUT INDEX (c, a),
    CONSTRAINT added UNIQUE WITHOUT INDEX (d)
);
COMMENT ON CONSTRAINT kept ON fid_c.t IS 'after';
COMMENT ON CONSTRAINT added ON fid_c.t IS 'after';
COMMENT ON CONSTRAINT indexed ON fid_c.t IS 'after';
CREATE TABLE fid_c.child (id INT8 PRIMARY KEY, b INT8, d INT8 REFERENCES fid_c.t (d));
CREATE TABLE fid_c.keyless (a INT8);
CREATE TABLE fid_c.keyless2 (a INT8);
COMMENT ON COLUMN fid_c.keyless2.rowid IS 'after';
COMMENT ON CONSTRAINT keyless2_pkey ON fid_c.keyless2 IS 'after';
COMMENT ON INDEX fid_c.keyless2@keyless2_pkey IS 'after';
CREATE SEQUENCE fid_c.to_node PER NODE CACHE 9;
CREATE SEQUENCE fid_c.to_session CACHE 5;
CREATE SEQUENCE fid_c.to_default PER NODE CACHE 1;
CREATE SEQUENCE fid_c.to_virtual VIRTUAL;
CREATE TABLE fid_c.numbered (id INT8 PRIMARY KEY, n INT8 GENERATED BY DEFAULT AS IDENTITY (PER NODE CACHE 6), m INT8 GENERATED BY DEFAULT AS IDENTITY (VIRTUAL));
CREATE TABLE fid_c.created (id INT8 PRIMARY KEY, a INT8 UNIQUE WITHOUT INDEX);
`,
		},
		{
			name: "policies-triggers",
			source: `CREATE SCHEMA fid_g;
CREATE TABLE fid_g.log (op STRING);
CREATE TABLE fid_g.docs (id INT8 PRIMARY KEY, owner STRING, legacy INT8, size INT4);
INSERT INTO fid_g.docs VALUES (1, 'a', 1, 1), (2, 'b', 2, 2);
CREATE FUNCTION fid_g.log_it() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN INSERT INTO fid_g.log VALUES (TG_OP); RETURN NEW; END $$;
CREATE FUNCTION fid_g.replaced() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN NEW; END $$;
CREATE FUNCTION fid_g.gone() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN NEW; END $$;
CREATE FUNCTION fid_g.may(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'x' $$;
CREATE FUNCTION fid_g.may_gone(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'x' $$;
CREATE TRIGGER kept AFTER UPDATE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
CREATE TRIGGER dropped BEFORE DELETE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.gone();
ALTER TABLE fid_g.docs ENABLE ROW LEVEL SECURITY;
CREATE POLICY kept ON fid_g.docs FOR SELECT USING (fid_g.may(owner));
CREATE POLICY dropped ON fid_g.docs FOR DELETE USING (fid_g.may_gone(owner));
CREATE POLICY on_column ON fid_g.docs FOR UPDATE USING (legacy > 0);
CREATE POLICY on_type ON fid_g.docs FOR INSERT WITH CHECK (size > 0);
CREATE TABLE fid_g.notes (id INT8 PRIMARY KEY, body STRING);
CREATE TRIGGER replaced BEFORE INSERT ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.replaced();
CREATE TRIGGER changed BEFORE UPDATE ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
CREATE POLICY changed ON fid_g.notes USING (id > 0);
ALTER TABLE fid_g.notes FORCE ROW LEVEL SECURITY;
CREATE TABLE fid_g.old_table (id INT8 PRIMARY KEY, owner STRING);
CREATE TRIGGER t BEFORE INSERT ON fid_g.old_table FOR EACH ROW EXECUTE FUNCTION fid_g.gone();
CREATE POLICY p ON fid_g.old_table USING (fid_g.may_gone(owner));
`,
			target: `CREATE SCHEMA fid_g;
CREATE TABLE fid_g.log (op STRING);
CREATE SEQUENCE fid_g.numbers;
CREATE TABLE fid_g.docs (id INT8 PRIMARY KEY, owner STRING, size INT8, n INT8 NOT NULL DEFAULT nextval('fid_g.numbers'));
CREATE FUNCTION fid_g.log_it() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN INSERT INTO fid_g.log VALUES (TG_OP); RETURN NEW; END $$;
CREATE FUNCTION fid_g.replaced() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN OLD; END $$;
CREATE FUNCTION fid_g.may(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'y' $$;
CREATE TRIGGER kept AFTER UPDATE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
CREATE POLICY kept ON fid_g.docs FOR SELECT USING (fid_g.may(owner));
CREATE POLICY on_column ON fid_g.docs FOR UPDATE USING (n > 0);
CREATE POLICY on_type ON fid_g.docs FOR INSERT WITH CHECK (size > 0);
CREATE TABLE fid_g.notes (id INT8 PRIMARY KEY, body STRING);
CREATE TRIGGER replaced BEFORE INSERT ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.replaced();
CREATE TRIGGER changed BEFORE UPDATE ON fid_g.notes FOR EACH ROW WHEN ((NEW).id > 1) EXECUTE FUNCTION fid_g.log_it();
CREATE POLICY changed ON fid_g.notes AS RESTRICTIVE USING (id > 1);
ALTER TABLE fid_g.notes ENABLE ROW LEVEL SECURITY;
CREATE TABLE fid_g.new_table (id INT8 PRIMARY KEY);
ALTER TABLE fid_g.new_table ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
CREATE POLICY p ON fid_g.new_table USING (id > 0);
CREATE TRIGGER t AFTER INSERT ON fid_g.new_table FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
`,
			// No trigger fires for the UPDATE that fills docs.n.
			unchanged: []string{"SELECT op FROM fid_g.log"},
		},
	}
}

func TestMigrationFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	sync := func(t *testing.T) *metadata.DatabaseSchemaMetadata {
		t.Helper()
		synced, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
		require.NoError(t, err)
		return filterTo(synced, caseSchemas(synced))
	}
	definition := func(t *testing.T, snapshot *metadata.DatabaseSchemaMetadata) string {
		t.Helper()
		def, err := catalog.DatabaseDefinition(snapshot, catalog.DefinitionOptions{})
		require.NoError(t, err)
		return def
	}
	for _, tc := range migrationCases() {
		t.Run(tc.name, func(t *testing.T) {
			execScript(t, db, tc.target)
			target := sync(t)
			execScript(t, db, dropScript(target))
			execScript(t, db, tc.source)
			source := sync(t)

			same, err := catalog.MetadataMigration(source, source, catalog.MetadataMigrationOptions{})
			require.NoError(t, err)
			require.Empty(t, same)

			migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
			require.NoError(t, err)
			t.Logf("migration:\n%s", migration)
			execScript(t, db, migration+";")
			requireNoRows(t, db, tc.unchanged)
			migrated := sync(t)
			require.Equal(t, definition(t, target), definition(t, migrated), "migration:\n%s", migration)
			rest, err := catalog.MetadataMigration(migrated, target, catalog.MetadataMigrationOptions{})
			require.NoError(t, err)
			require.Empty(t, rest, "migration:\n%s", migration)
			execScript(t, db, dropScript(migrated))
			execScript(t, db, dropScript(target))
		})
	}
}

// TestSDLMigrationFidelity is TestMigrationFidelity through SDL: the source
// is the SDL rendered from the source's sync, the target is the case's own
// DDL as a user writes it, and after the migration the target SDL must hold
// nothing more to change.
func TestSDLMigrationFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	sync := func(t *testing.T) *metadata.DatabaseSchemaMetadata {
		t.Helper()
		synced, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
		require.NoError(t, err)
		return filterTo(synced, caseSchemas(synced))
	}
	render := func(t *testing.T, snapshot *metadata.DatabaseSchemaMetadata, opts catalog.DefinitionOptions) string {
		t.Helper()
		def, err := catalog.DatabaseDefinition(snapshot, opts)
		require.NoError(t, err)
		return def
	}
	for _, tc := range migrationCases() {
		t.Run(tc.name, func(t *testing.T) {
			execScript(t, db, tc.target)
			target := sync(t)
			execScript(t, db, dropScript(target))
			execScript(t, db, tc.source)
			source := sync(t)

			sourceSDL := render(t, source, catalog.DefinitionOptions{SDLFormat: true})
			same, err := catalog.BuildSDLMigrationPlan(sourceSDL, sourceSDL, catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.Nil(t, same)
			plan, err := catalog.BuildSDLMigrationPlan(sourceSDL, tc.target, catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			migration := plan.SQL()
			t.Logf("migration:\n%s", migration)
			execScript(t, db, migration+";")
			requireNoRows(t, db, tc.unchanged)
			migrated := sync(t)
			require.Equal(t, render(t, target, catalog.DefinitionOptions{}), render(t, migrated, catalog.DefinitionOptions{}), "migration:\n%s", migration)
			rest, err := catalog.BuildSDLMigrationPlan(render(t, migrated, catalog.DefinitionOptions{SDLFormat: true}), tc.target, catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.Nil(t, rest, "left over:\n%s", rest.SQL())
			execScript(t, db, dropScript(migrated))
			execScript(t, db, dropScript(target))
		})
	}
}

func requireNoRows(t *testing.T, db *sql.DB, queries []string) {
	t.Helper()
	for _, query := range queries {
		rows, err := db.QueryContext(context.Background(), query)
		require.NoError(t, err)
		found := rows.Next()
		require.NoError(t, rows.Close())
		require.False(t, found, query)
	}
}
