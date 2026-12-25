package catalog

import (
	"fmt"
	"testing"
)

// TestLanguageComment: COMMENT ON LANGUAGE keeps a description of the
// language (CommentObject), COMMENT ... IS NULL removes it, and so does
// dropping the language (deleteComments in doDeletion). The DDL corpus
// records the description for cmt.language and cmt.language.procedural on
// 12 to 18.
func TestLanguageComment(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, `CREATE FUNCTION h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler';
CREATE LANGUAGE l HANDLER h; COMMENT ON LANGUAGE l IS 'mine'; COMMENT ON LANGUAGE plpgsql IS 'pl';`)
			l, pl := c.languages["l"], c.languages["plpgsql"]
			if got := c.comments[commentKey{ObjType: 'l', ObjOID: l.OID}]; got != "mine" {
				t.Errorf("comment on l %q, want mine", got)
			}
			if got := c.comments[commentKey{ObjType: 'l', ObjOID: pl.OID}]; got != "pl" {
				t.Errorf("comment on plpgsql %q, want pl", got)
			}
			execSQL(t, c, `COMMENT ON LANGUAGE plpgsql IS NULL; DROP LANGUAGE l;`)
			for _, oid := range []uint32{l.OID, pl.OID} {
				if got, ok := c.comments[commentKey{ObjType: 'l', ObjOID: oid}]; ok {
					t.Errorf("comment %q left on language %d", got, oid)
				}
			}
		})
	}
}
