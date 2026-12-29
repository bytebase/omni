package mysqlsource

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestInventory(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"share/messages_to_clients.txt": `languages eng=English
start-error-number 1050
ER_TABLE_EXISTS_ERROR
  eng "Table '%-.192s' already exists"
ER_BAD_TABLE_ERROR,
  eng "Unknown table '%-.129s'"
ER_PARSE_ERROR
  eng "%s near '%-.80s' at line %d"
`,
		"sql/sql_table.cc": `
// my_error(ER_PARSE_ERROR) in a comment raises nothing.
static bool check_name(const char *n) {
  if (!n) {
    my_error(ER_BAD_TABLE_ERROR, MYF(0), n);
    return true;
  }
  return false;
}

bool mysql_create_table(THD *thd, bool exists) {
  DBUG_TRACE;
  if (check_name(thd->name)) return true;
  my_error(exists ? ER_TABLE_EXISTS_ERROR : ER_BAD_TABLE_ERROR, MYF(0));
  return false;
}

Viability get_viability(const handlerton &hton) {
  DBUG_TRACE;
  if (hton.flags) {
    return {[](const char *en) -> void {
      my_error(ER_PARSE_ERROR, MYF(0), en);
    }};
  }
  if (hton.other) {
    return {[] { my_error(ER_BAD_TABLE_ERROR, MYF(0)); }};
  }
  if (hton.more) { my_error(ER_TABLE_EXISTS_ERROR, MYF(0)); }
  return {};
}

namespace {
void helper(THD *thd) {
  uint code = 0;
  if (thd) code = ER_TABLE_EXISTS_ERROR;
  my_error(code, MYF(0));
}
}  // namespace

class Item_field : public Item {
  bool replace_field_processor(uchar *arg) override;
};
bool Item_field::replace_field_processor(uchar *arg) {
  my_error(ER_PARSE_ERROR, MYF(0));
  return true;
}

bool orphan() { my_error(ER_PARSE_ERROR, MYF(0)); return true; }

bool prepare_fields(Item *expr) {
  DBUG_TRACE;
  return expr->walk(&Item::replace_field_processor, nullptr);
}

bool Sql_cmd_x::execute(THD *thd) {
  DBUG_ENTER("Sql_cmd_x::execute");
  helper(thd);
  thd->push_warning(thd, Sql_condition::SL_WARNING, ER_BAD_TABLE_ERROR, "w");
  DBUG_RETURN(false);
}
`,
		"storage/innobase/handler/handler0alter.cc": `
static MY_ATTRIBUTE((nonnull(1,2), warn_unused_result))
bool
innobase_check(
	THD*	thd,
	int	n)
{
	DBUG_ENTER("innobase_check");
	my_error(ER_TABLE_EXISTS_ERROR, MYF(0));
	DBUG_RETURN(false);
}
`,
		"sql/parse_tree_node_base.h": `
template <typename Context>
class Parse_tree_node_tmpl {
 public:
  bool contextualize(Context *pc) {
    if (do_contextualize(pc)) return true;
    return false;
  }
 protected:
  virtual bool do_contextualize(Context *) { return false; }
};
typedef Parse_tree_node_tmpl<Parse_context> Parse_tree_node;
`,
		"sql/parse_tree_nodes.cc": `
class PT_rename : public Parse_tree_node {
  bool do_contextualize(Parse_context *pc) override;
};
bool PT_rename::do_contextualize(Parse_context *pc) {
  my_error(ER_BAD_TABLE_ERROR, MYF(0));
  return true;
}
`,
		"sql/other.cc": `
bool other() {
  DBUG_TRACE;
  check_name("x");  // another file's static check_name
  return false;
}
`,
		"sql/sql_parse.cc": `
bool parse_sql(THD *thd) {
  DBUG_TRACE;
  return thd->sql_parser();
}
bool THD::sql_parser() { return MYSQLparse(this); }
`,
		"sql/sql_yacc.yy": `
%{
void MYSQLerror(THD *thd, const char *s) {
  my_error(ER_PARSE_ERROR, MYF(0), s);
}
%}
%token CREATE
%%
create:
          CREATE TABLE ident
          {
            if ($3) my_error(ER_TABLE_EXISTS_ERROR, MYF(0));
          }
        ;
drop:
          DROP ident { my_error(ER_BAD_TABLE_ERROR, MYF(0)); }
        ;
rename:
          RENAME ident { if ($2->contextualize(pc)) MYSQL_YYABORT; }
        ;
%%
`,
		"sql/sql_yacc.cc": "void generated() { my_error(ER_PARSE_ERROR, MYF(0)); }\n",
		"include/mysys_err.h": `#define EE_ERROR_FIRST          1 /*Copy first error nr.*/
#define EE_CANTCREATEFILE	1
#define EE_STAT			13
#define EE_OUT_OF_FILERESOURCES	23
#define EE_ERROR_LAST           34 /* Copy last error nr */
`,
		// A global error, and one whose code the caller passes.
		"mysys/my_open.c": `
File my_register_filename(File fd, const char *name, uint error_message_number) {
  DBUG_ENTER("my_register_filename");
  if (my_errno() == EMFILE) error_message_number = EE_OUT_OF_FILERESOURCES;
  my_error(error_message_number, MYF(0), name);
  DBUG_RETURN(-1);
}
MY_STAT *my_stat(const char *path) {
  DBUG_ENTER("my_stat");
  my_error(EE_STAT, MYF(0), path);
  DBUG_RETURN(NULL);
}
`,
	}
	for name, text := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sites, err := Inventory(root, func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range sites {
		fn := s.Func
		if s.Rule != "" {
			fn += "/" + s.Rule
		}
		warns := ""
		if s.Warns {
			warns = " warns"
		}
		name := s.Name
		if s.Errno == 0 {
			name = s.Code
		}
		got = append(got, s.File+" "+fn+" "+name+warns+" <- "+strings.Join(s.Frames, ", "))
	}
	want := []string{
		"sql/sql_table.cc check_name ER_BAD_TABLE_ERROR <- mysql_create_table (sql_table.cc)",
		"sql/sql_table.cc mysql_create_table ER_TABLE_EXISTS_ERROR <- mysql_create_table (sql_table.cc)",
		"sql/sql_table.cc mysql_create_table ER_BAD_TABLE_ERROR <- mysql_create_table (sql_table.cc)",
		"sql/sql_table.cc helper ER_TABLE_EXISTS_ERROR <- Sql_cmd_x::execute (sql_table.cc)",
		"sql/sql_table.cc Item_field::replace_field_processor ER_PARSE_ERROR <- prepare_fields (sql_table.cc)",
		"sql/sql_table.cc orphan ER_PARSE_ERROR <- *",
		// A lambda runs where it is called.
		"sql/sql_table.cc get_viability ER_PARSE_ERROR <- *",
		"sql/sql_table.cc get_viability ER_BAD_TABLE_ERROR <- *",
		"sql/sql_table.cc get_viability ER_TABLE_EXISTS_ERROR <- get_viability (sql_table.cc)",
		"sql/sql_table.cc Sql_cmd_x::execute ER_BAD_TABLE_ERROR warns <- Sql_cmd_x::execute (sql_table.cc)",
		"storage/innobase/handler/handler0alter.cc innobase_check ER_TABLE_EXISTS_ERROR <- innobase_check (handler0alter.cc)",
		"sql/sql_yacc.yy MYSQLerror ER_PARSE_ERROR <- parse_sql (sql_parse.cc)",
		"sql/sql_yacc.yy MYSQLparse/create ER_TABLE_EXISTS_ERROR <- parse_sql (sql_parse.cc)",
		"sql/sql_yacc.yy MYSQLparse/drop ER_BAD_TABLE_ERROR <- parse_sql (sql_parse.cc)",
		// Through the base's contextualize, which an alias names.
		"sql/parse_tree_nodes.cc PT_rename::do_contextualize ER_BAD_TABLE_ERROR <- parse_sql (sql_parse.cc)",
		"mysys/my_open.c my_register_filename EE_OUT_OF_FILERESOURCES <- my_register_filename (my_open.c)",
		"mysys/my_open.c my_register_filename error_message_number <- my_register_filename (my_open.c)",
		"mysys/my_open.c my_stat EE_STAT <- my_stat (my_open.c)",
	}
	var ordered []string
	for _, w := range want {
		for _, g := range got {
			if g == w {
				ordered = append(ordered, g)
			}
		}
	}
	if len(got) != len(want) || len(ordered) != len(want) {
		t.Errorf("sites (-want +got):\n%s", cmp.Diff(want, got))
	}
	// ER_BAD_TABLE_ERROR's trailing comma still ends a name, as in
	// 5.7.16's message file, so ER_PARSE_ERROR is the third error.
	for _, s := range sites {
		if s.Name == "ER_PARSE_ERROR" && s.Errno != 1052 {
			t.Errorf("%s %s is error %d, want 1052", s.File, s.Func, s.Errno)
		}
		// mysys_err.h numbers the global errors.
		if s.Name == "EE_STAT" && s.Errno != 13 {
			t.Errorf("%s %s is error %d, want 13", s.File, s.Func, s.Errno)
		}
	}
}

// TestMariaDBInventory reads what MariaDB's source writes in its own way: the
// raisers of its grammar's actions, the gap in its message file, and the two
// parsers generated from the one grammar.
func TestMariaDBInventory(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"sql/share/errmsg-utf8.txt": `languages english=eng latin1
start-error-number 1064
ER_PARSE_ERROR 42000
  eng "%s near '%-.80sT' at line %d"
skip-to-error-number 4000
ER_COMMULTI_BADCONTEXT 0A000
  eng "COM_MULTI can't return a result set in the given context"
ER_BAD_COMMAND_IN_MULTI
  eng "Command '%s' is not allowed for COM_MULTI"
`,
		"sql/sql_yacc.yy": `
%token DROP
%%
drop:
          DROP ident
          {
            if ($2) my_yyabort_error((ER_BAD_COMMAND_IN_MULTI, MYF(0), $2));
            thd->parse_error(ER_COMMULTI_BADCONTEXT);
          }
        ;
%%
`,
		"sql/yy_mariadb.cc":   "void generated() { my_error(ER_PARSE_ERROR, MYF(0)); }\n",
		"sql/yy_oracle.cc":    "void generated() { my_error(ER_PARSE_ERROR, MYF(0)); }\n",
		"include/mysys_err.h": "#define EE_ERROR_FIRST 1\n#define EE_ERROR_LAST 34\n",
	} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sites, err := Inventory(root, func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range sites {
		got = append(got, fmt.Sprintf("%s %s/%s %s %d", s.File, s.Func, s.Rule, s.Name, s.Errno))
	}
	want := []string{
		"sql/sql_yacc.yy MYSQLparse/drop ER_BAD_COMMAND_IN_MULTI 4001",
		"sql/sql_yacc.yy MYSQLparse/drop ER_PARSE_ERROR 1064",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("sites (-want +got):\n%s", diff)
	}
}

func TestFrameKey(t *testing.T) {
	for in, want := range map[string]string{
		"bool Sql_cmd_create_trigger::execute (sql_trigger.cc)": "Sql_cmd_create_trigger::execute (sql_trigger.cc)",
		"mysql_alter_table (sql_table.cc)":                      "mysql_alter_table (sql_table.cc)",
		"bool {anonymous}::check<Foo>::run (x.cc)":              "check::run (x.cc)",
		"TYPE_OK (sql/dd/impl/raw/raw_record.cc:159)":           "TYPE_OK (sql/dd/impl/raw/raw_record.cc:159)",
	} {
		if got := FrameKey(in); got != want {
			t.Errorf("FrameKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGrammarPrefix(t *testing.T) {
	for prefix, yy := range map[string]string{
		"MYSQL":          "%token DROP\n%%\ndrop: DROP { f(); } ;\n",
		"my_sql_parser_": "%define api.prefix {my_sql_parser_}\n%token DROP\n%%\ndrop: DROP { f(); } ;\n",
	} {
		var got []string
		for _, f := range grammarActions(lex(yy)) {
			var body []string
			for _, tok := range f.body {
				body = append(body, tok.text)
			}
			got = append(got, f.Name+"/"+f.Rule+" "+strings.Join(body, " "))
		}
		want := []string{
			prefix + "parse/drop drop : DROP { f ( ) ; } ;",
			prefix + "parse/ " + prefix + "error ( )",
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", prefix, diff)
		}
	}
}
