package catalog

import (
	"fmt"
	"testing"
)

// TestLikeCompression: from 14 LIKE ... INCLUDING COMPRESSION (or ALL)
// copies each column's compression method, and without it the column
// takes the default. The DDL corpus records attcompression p for the
// ct.create.like_compression, like_including_all and like_excluding cases
// on 14 to 18; a release before 14 has no compression to copy.
func TestLikeCompression(t *testing.T) {
	const src = "CREATE TABLE src (a int, d text); ALTER TABLE src ALTER COLUMN d SET COMPRESSION pglz;"
	for _, v := range []Version{PG14, PG18} {
		for sql, want := range map[string]byte{
			"CREATE TABLE t (LIKE src INCLUDING COMPRESSION)": 'p',
			"CREATE TABLE t (LIKE src INCLUDING ALL)":         'p',
			"CREATE TABLE t (LIKE src)":                       0,
		} {
			t.Run(fmt.Sprintf("%d/%s", v, sql), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, src+sql)
				rel := c.schemaByName["public"].Relations["t"]
				if got := rel.Columns[1].Compression; got != want {
					t.Errorf("attcompression %q, want %q", got, want)
				}
			})
		}
	}
}
