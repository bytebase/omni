package ddlcorpus

import (
	"maps"
	"testing"
)

// TestNameMade numbers two keys of one table by their columns, whichever was
// made first, and keeps the number a key had.
func TestNameMade(t *testing.T) {
	const y, z = "UQ__empty__0AD2A005DB5E1F2C", "UQ__empty__0AD2A006AB3E1F2D"
	key := func(name, id, index, column string) map[string][]raw {
		return map[string][]raw{
			"objects":         {{"object_id": id, "schema_id": "1", "name": name}},
			"key_constraints": {{"object_id": id, "parent_object_id": "7", "unique_index_id": index}},
			"index_columns":   {{"object_id": "7", "index_id": index, "index_column_id": "1", "column_id": column}},
		}
	}
	both := map[string][]raw{}
	for _, rows := range []map[string][]raw{key(y, "9", "3", "5"), key(z, "8", "2", "6")} {
		for view, r := range rows {
			both[view] = append(both[view], r...)
		}
	}
	for _, tc := range []struct {
		name    string
		numbers map[string]int
		want    map[string]string
	}{
		{"neither had one", map[string]int{}, map[string]string{y: "UQ__empty__<generated>", z: "UQ__empty__<generated>#2"}},
		{"the later one had", map[string]int{z: 1}, map[string]string{z: "UQ__empty__<generated>", y: "UQ__empty__<generated>#2"}},
	} {
		n := &names{made: map[string]string{}}
		n.nameMade(both, tc.numbers)
		if !maps.Equal(n.made, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, n.made, tc.want)
		}
		if tc.numbers[y] == 0 || tc.numbers[z] == 0 {
			t.Errorf("%s: the numbers are not kept: %v", tc.name, tc.numbers)
		}
	}
}

// TestUnhash takes the ids out of the names the server makes, alone or in a
// message, and leaves a user's name as it is.
func TestUnhash(t *testing.T) {
	for in, want := range map[string]string{
		"DF__plain__z__4AB81AF0":                             "DF__plain__z__<generated>",
		"PK__par__3213E83F4F7CD00D":                          "PK__par__<generated>",
		"TT_tt_35BCFE0A":                                     "TT_tt_<generated>",
		"PK__TT_tt_35__3213E83F4F7CD00D":                     "PK__TT_tt_<generated>__<generated>",
		"PK__TT_t_new__3213E83F4F7CD00D":                     "PK__TT_t_new__<generated>",
		"PK__#B459665__3213E83F4F7CD00D":                     "PK__#<generated>__<generated>",
		"MSSQL_TemporalHistoryFor_1125579048":                "MSSQL_TemporalHistoryFor_<generated>",
		"ix_MSSQL_TemporalHistoryFor_1125579048_3E52440B":    "ix_MSSQL_TemporalHistoryFor_<generated>",
		"change_tracking_1125579048":                         "change_tracking_<generated>",
		"json_index_1125579048_1216000":                      "json_index_<generated>_1216000",
		"xml_index_nodes_1125579048_256000":                  "xml_index_nodes_<generated>_256000",
		"vector_index_Graph_Edge_table_2053582354_1152000":   "vector_index_Graph_Edge_table_<generated>_1152000",
		"quantization_table_2053582354_delete_marker":        "quantization_table_<generated>_delete_marker",
		"Cannot drop 'PK__par__3213E83F4F7CD00D' of 'dbo.x'": "Cannot drop 'PK__par__<generated>' of 'dbo.x'",
		"$node_id_3951BABB417B4104948A970950C666C8":          "$node_id_<generated>",
		"k_x_00000001":                                       "k_x_00000001",
		"pk_par2":                                            "pk_par2",

		"MSSQL_DroppedLedgerConstraint_PK__x__3213E83F815CD517_88A4D72591B846C885CDC61C639D2C65": "MSSQL_DroppedLedgerConstraint_PK__x__<generated>_<generated>",
	} {
		if got := unhash(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
