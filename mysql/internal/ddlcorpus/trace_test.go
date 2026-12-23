package ddlcorpus

import (
	"slices"
	"strings"
	"testing"
)

func TestSiteOf(t *testing.T) {
	// A strict session turns a warning into the error the client reads,
	// which passes no my_message_sql.
	warned := `    sql_parse.cc: >mysql_execute_command
    sql_table.cc: | >copy_data_between_tables
    sql_error.cc: | | >push_warning_printf
    sql_error.cc: | | | >push_warning
    sql_class.cc: | | | | >THD::raise_condition
    sql_error.cc: | | | | | >Diagnostics_area::set_error_status
    sql_error.cc: | | | | | <Diagnostics_area::set_error_status
    sql_class.cc: | | | | <THD::raise_condition
    sql_error.cc: | | | <push_warning
    sql_error.cc: | | <push_warning_printf
    sql_table.cc: | <copy_data_between_tables
`
	fn, file, stack, ok := siteOf(readTrace(warned), 1406)
	if !ok || fn != "copy_data_between_tables" || file != "sql_table.cc" || len(stack) != 2 {
		t.Errorf("warned: got %q %q %v %v", fn, file, stack, ok)
	}
	// 5.7 enters set_error_status by its bare name.
	warned57 := strings.ReplaceAll(warned, "Diagnostics_area::set_error_status", "set_error_status")
	if fn, _, _, ok := siteOf(readTrace(warned57), 1406); !ok || fn != "copy_data_between_tables" {
		t.Errorf("warned on 5.7: got %q %v", fn, ok)
	}
	// An error an internal handler swallows passes my_message_sql and sets
	// no diagnostics area; the one after it is the client's.
	handled := `    sql_parse.cc: >mysql_execute_command
     sql_base.cc: | >open_table
      mysqld.cc: | | >my_message_sql
      mysqld.cc: | | | error: error: 1146  message: 'Table 'rel.x' doesn't exist'
      mysqld.cc: | | <my_message_sql
     sql_base.cc: | <open_table
    sql_table.cc: | >prepare_fields_and_keys
      my_error.cc: | | >my_error
      mysqld.cc: | | | >my_message_sql
      mysqld.cc: | | | | error: error: 1091  message: 'Can't DROP 'zz'; check that column/key exists'
     sql_class.cc: | | | | >THD::raise_condition
     sql_error.cc: | | | | | >Diagnostics_area::set_error_status
`
	fn, _, _, ok = siteOf(readTrace(handled), 1091)
	if !ok || fn != "prepare_fields_and_keys" {
		t.Errorf("handled: got %q %v", fn, ok)
	}
	// A stored function's error is raised into its own diagnostics area,
	// and sp_head::execute, which the trace does not show, copies it into
	// the caller's: the site is where the function raised it.
	copied := `    sql_parse.cc: >mysql_execute_command
     sp_head.cc: | >sp_head::execute_function
          sp.cc: | | >sp_setup_routine
      my_error.cc: | | | >my_error
        mysqld.cc: | | | | >my_message_sql
        mysqld.cc: | | | | | error: error: 1424  message: 'Recursive stored functions and triggers are not allowed.'
     sql_class.cc: | | | | | >THD::raise_condition
     sql_error.cc: | | | | | | >Diagnostics_area::set_error_status
     sql_error.cc: | | | | | | <Diagnostics_area::set_error_status
     sql_class.cc: | | | | | <THD::raise_condition
        mysqld.cc: | | | | <my_message_sql
      my_error.cc: | | | <my_error
          sp.cc: | | <sp_setup_routine
     sql_error.cc: | | >Diagnostics_area::set_error_status
     sql_error.cc: | | <Diagnostics_area::set_error_status
     sp_head.cc: | <sp_head::execute_function
`
	fn, _, _, ok = siteOf(readTrace(copied), 1424)
	if !ok || fn != "sp_setup_routine" {
		t.Errorf("copied: got %q %v", fn, ok)
	}
	// A copy of an error no raise printed stays the site.
	if fn, _, _, ok = siteOf(readTrace(copied), 1146); !ok || fn != "sp_head::execute_function" {
		t.Errorf("copied, another number: got %q %v", fn, ok)
	}
}

func TestReductions(t *testing.T) {
	log := `Starting parse
Reducing stack by rule 2300 (line 14881):
   $1 = nterm ident (: )
   $2 = token '.' (: )
   $3 = nterm ident (: )
-> $$ = nterm table_ident (: )
Entering state 1199
Reducing stack by rule 1 (line 2):
-> $$ = nterm opt_place (: )
Reducing stack by rule 7 (line 9):
-> $$ = nterm $@12 (: )
Reducing stack by rule 8 (line 9):
   $1 = token CREATE (: )
   $2 = nterm $@12 (: )
   $3 = nterm ident (: )
-> $$ = nterm create (: )
`
	got := reductions(log)
	want := []string{"table_ident: ident '.' ident", "opt_place: %empty", "create: CREATE ident"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReadsAs(t *testing.T) {
	for stmt, want := range map[string]bool{
		"SET SESSION sql_mode = 'ANSI_QUOTES'":   true,
		"SET NAMES utf8":                         true,
		"use rel":                                true,
		"SET GLOBAL read_only = 1":               false,
		"SET SESSION TRANSACTION READ ONLY":      false,
		"SET autocommit = 0":                     false,
		"CREATE TABLE rel.t (a INT)":             false,
		"LOCK TABLES rel.t_plain READ":           false,
		"SET @@global.innodb_file_per_table = 0": false,
	} {
		if got := readsAs(stmt); got != want {
			t.Errorf("readsAs(%q) = %v, want %v", stmt, got, want)
		}
	}
}
