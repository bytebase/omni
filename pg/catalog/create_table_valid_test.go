package catalog

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// TestCreateTableConstraintsValid: CREATE TABLE makes its CHECK constraints
// and foreign keys valid, NOT VALID or not, since a new table holds no rows
// (transformCheckConstraints, transformFKConstraints); a foreign table's
// CHECK keeps NOT VALID, a partition's and a partitioned table's are valid,
// and ALTER TABLE ... ADD ... NOT VALID still adds one not valid. The DDL
// corpus records convalidated true for ct.create.check_not_valid and
// ct.create.foreign_key_not_valid on 12 to 18. LoadSDL keeps a CHECK an
// SDL's CREATE TABLE declares NOT VALID so, since an SDL has no ALTER TABLE
// to add one after.
func TestCreateTableConstraintsValid(t *testing.T) {
	const sql = `CREATE TABLE r (id int PRIMARY KEY);
CREATE TABLE t (a int, CONSTRAINT c CHECK (a > 0) NOT VALID, CONSTRAINT f FOREIGN KEY (a) REFERENCES r NOT VALID);
CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w;
CREATE FOREIGN TABLE ft (a int, CONSTRAINT fc CHECK (a > 0) NOT VALID) SERVER s;
CREATE TABLE p (a int, CONSTRAINT pc CHECK (a > 0) NOT VALID) PARTITION BY RANGE (a);
CREATE TABLE p1 PARTITION OF p (CONSTRAINT p1c CHECK (a < 5) NOT VALID) FOR VALUES FROM (0) TO (10);
CREATE TABLE u (a int); ALTER TABLE u ADD CONSTRAINT uc CHECK (a > 0) NOT VALID;`
	const want = "c=true f=true fc=false p1c=true pc=true uc=false"
	validity := func(c *Catalog) string {
		var got []string
		for _, con := range c.constraints {
			if con.Type == ConstraintCheck || con.Type == ConstraintFK {
				if con.ConParentID == 0 && con.ConIsLocal {
					got = append(got, fmt.Sprintf("%s=%t", con.Name, con.Validated))
				}
			}
		}
		sort.Strings(got)
		return strings.Join(got, " ")
	}
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, sql)
			if got := validity(c); got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
	sdl, err := LoadSDL("CREATE TABLE t (a int, CONSTRAINT c CHECK (a > 0) NOT VALID);")
	if err != nil {
		t.Fatal(err)
	}
	if got := validity(sdl); got != "c=false" {
		t.Errorf("SDL: %s, want c=false", got)
	}
}
