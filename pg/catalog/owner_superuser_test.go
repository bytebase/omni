package catalog

import "testing"

// TestOwnerMustBeSuperuser holds the refusal (42501) of a role known to be
// no superuser as the new owner of a foreign-data wrapper, even the one it
// has, or of an event trigger, unless it owns it already. CREATE ROLE
// without SUPERUSER, and ALTER ROLE ... NOSUPERUSER, make a role one; a
// superuser role it is a member of does not. The new owner is looked up
// before the object. Every code here is what postgres:12.22 and
// postgres:18.7 answered.
func TestOwnerMustBeSuperuser(t *testing.T) {
	const base = `CREATE FOREIGN DATA WRAPPER w; CREATE FUNCTION evf() RETURNS event_trigger LANGUAGE plpgsql AS $$BEGIN END$$; CREATE EVENT TRIGGER e ON ddl_command_start EXECUTE FUNCTION evf();
`
	tests := []dependencyCase{
		{name: "fdw nonsuper", setup: `CREATE ROLE r_0;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_0`, pg12: "42501", pg18: "42501"},
		{name: "fdw nosuperuser option", setup: `CREATE ROLE r_1 NOSUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_1`, pg12: "42501", pg18: "42501"},
		{name: "fdw super", setup: `CREATE ROLE r_2 SUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_2`, pg12: "", pg18: ""},
		{name: "fdw user with superuser", setup: `CREATE USER u_3 WITH SUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO u_3`, pg12: "", pg18: ""},
		{name: "fdw altered super", setup: `CREATE ROLE r_4; ALTER ROLE r_4 SUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_4`, pg12: "", pg18: ""},
		{name: "fdw altered user super", setup: `CREATE ROLE r_5; ALTER USER r_5 WITH SUPERUSER LOGIN;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_5`, pg12: "", pg18: ""},
		{name: "fdw altered nosuper", setup: `CREATE ROLE r_6 SUPERUSER; ALTER ROLE r_6 NOSUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_6`, pg12: "42501", pg18: "42501"},
		{name: "fdw renamed", setup: `CREATE ROLE r_7; ALTER ROLE r_7 RENAME TO r2_7;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r2_7`, pg12: "42501", pg18: "42501"},
		{name: "fdw same owner", setup: `CREATE ROLE s_8 SUPERUSER; ALTER FOREIGN DATA WRAPPER w OWNER TO s_8; ALTER ROLE s_8 NOSUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO s_8`, pg12: "42501", pg18: "42501"},
		{name: "fdw missing role and fdw", sql: `ALTER FOREIGN DATA WRAPPER nosuch OWNER TO nosuchrole`, pg12: "42704", pg18: "42704"},
		{name: "fdw missing fdw", setup: `CREATE ROLE r_10;`, sql: `ALTER FOREIGN DATA WRAPPER nosuch OWNER TO r_10`, pg12: "42704", pg18: "42704"},
		{name: "fdw current user", sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO CURRENT_USER`, pg12: "", pg18: ""},
		{name: "fdw inherits super member", setup: `CREATE ROLE s_12 SUPERUSER; CREATE ROLE r_12 IN ROLE s_12;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_12`, pg12: "42501", pg18: "42501"},
		{name: "evt nonsuper", setup: `CREATE ROLE r_13;`, sql: `ALTER EVENT TRIGGER e OWNER TO r_13`, pg12: "42501", pg18: "42501"},
		{name: "evt super", setup: `CREATE ROLE r_14 SUPERUSER;`, sql: `ALTER EVENT TRIGGER e OWNER TO r_14`, pg12: "", pg18: ""},
		{name: "evt missing role and trigger", sql: `ALTER EVENT TRIGGER nosuch OWNER TO nosuchrole`, pg12: "42704", pg18: "42704"},
		{name: "server nonsuper", setup: `CREATE SERVER sv FOREIGN DATA WRAPPER w; CREATE ROLE r_16;`, sql: `ALTER SERVER sv OWNER TO r_16`, pg12: "", pg18: ""},
		{name: "fdw dropped recreated super", setup: `CREATE ROLE r_17; DROP ROLE r_17; CREATE ROLE r_17 SUPERUSER;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_17`, pg12: "", pg18: ""},
		{name: "evt same owner", setup: `CREATE ROLE s_90 SUPERUSER; ALTER EVENT TRIGGER e OWNER TO s_90; ALTER ROLE s_90 NOSUPERUSER;`, sql: `ALTER EVENT TRIGGER e OWNER TO s_90`, pg12: "", pg18: ""},
		{name: "fdw owner role in role super", setup: `CREATE ROLE s_91 SUPERUSER; CREATE ROLE r_91; GRANT s_91 TO r_91;`, sql: `ALTER FOREIGN DATA WRAPPER w OWNER TO r_91`, pg12: "42501", pg18: "42501"},
	}
	runDependencyCases(t, base, tests)
}
