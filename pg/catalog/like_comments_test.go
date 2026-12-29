package catalog

import (
	"fmt"
	"testing"
)

// TestLikeConstraintComments: LIKE ... INCLUDING COMMENTS gives a CHECK
// constraint INCLUDING CONSTRAINTS copies its source's comment, and from 18
// a not-null constraint, which LIKE copies whatever it includes, too. The
// DDL corpus records the comments for ct.create.like_including_all (the
// CHECK's on 12 to 18, the not-null constraint's on 18) and
// ct.create.like_comments (the not-null constraint's on 18).
func TestLikeConstraintComments(t *testing.T) {
	const src = `CREATE TABLE src (a int, d text NOT NULL, CONSTRAINT ck CHECK (a > 0));
COMMENT ON CONSTRAINT ck ON src IS 'check';`
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range []struct {
			like      string
			check, nn bool
		}{
			{"INCLUDING ALL", true, v >= PG18},
			{"INCLUDING COMMENTS", false, v >= PG18},
			{"INCLUDING CONSTRAINTS", false, false},
		} {
			t.Run(fmt.Sprintf("%d/%s", v, tc.like), func(t *testing.T) {
				c := NewWithVersion(v)
				sql := src
				if v >= PG18 {
					sql += " COMMENT ON CONSTRAINT src_d_not_null ON src IS 'not null';"
				}
				execSQL(t, c, sql+" CREATE TABLE t (LIKE src "+tc.like+");")
				var check, nn bool
				for _, con := range c.consByRel[c.schemaByName["public"].Relations["t"].OID] {
					if _, ok := c.comments[commentKey{ObjType: 'c', ObjOID: con.OID}]; ok {
						check = check || con.Type == ConstraintCheck
						nn = nn || con.Type == ConstraintNotNull
					}
				}
				if check != tc.check || nn != tc.nn {
					t.Errorf("CHECK comment copied %t, not-null comment %t; want %t, %t", check, nn, tc.check, tc.nn)
				}
			})
		}
	}
}
