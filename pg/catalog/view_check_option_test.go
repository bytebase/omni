package catalog

import (
	"fmt"
	"testing"
)

// TestViewCheckOption: a bare WITH CHECK OPTION is CASCADED (gram.y
// opt_check_option), and the view's check_option reloption says so. The
// answers are PostgreSQL 12.22's and 18.7's (the DDL corpus's
// cv.create.check_option records reloptions = {check_option=cascaded}).
func TestViewCheckOption(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		for sql, want := range map[string]byte{
			"CREATE VIEW v AS SELECT a FROM t WHERE a > 0 WITH CHECK OPTION":          'c',
			"CREATE VIEW v AS SELECT a FROM t WHERE a > 0 WITH CASCADED CHECK OPTION": 'c',
			"CREATE VIEW v AS SELECT a FROM t WHERE a > 0 WITH LOCAL CHECK OPTION":    'l',
			"CREATE VIEW v AS SELECT a FROM t WHERE a > 0":                            0,
		} {
			t.Run(fmt.Sprintf("%d/%s", v, sql), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, "CREATE TABLE t (a int); "+sql)
				if got := c.schemaByName["public"].Relations["v"].CheckOption; got != want {
					t.Errorf("check option %q, want %q", got, want)
				}
			})
		}
	}
}
