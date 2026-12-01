package catalog

import "testing"

// TestDropPlacementPolicyInUse answers as v8.5.5 does, naming no reference.
func TestDropPlacementPolicyInUse(t *testing.T) {
	for name, use := range map[string]string{
		"database":  "ALTER DATABASE testdb PLACEMENT POLICY = p",
		"table":     "CREATE TABLE t (id INT) PLACEMENT POLICY = p",
		"partition": "CREATE TABLE pt (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p)",
		"range":     "ALTER RANGE global PLACEMENT POLICY = p",
	} {
		t.Run(name, func(t *testing.T) {
			c := setupWithDB(t)
			mustExec(t, c, "CREATE PLACEMENT POLICY p FOLLOWERS = 1")
			mustExec(t, c, use)
			err := execOne(t, c, "DROP PLACEMENT POLICY p")
			if err == nil || err.Error() != "ERROR 8241 (HY000): Placement policy 'p' is still in use" {
				t.Errorf("DROP PLACEMENT POLICY: %v", err)
			}
		})
	}
}
