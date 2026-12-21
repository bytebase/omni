package catalog

// builtinOpFamilies12 are the operator families of pg_catalog in PostgreSQL
// 12, as (access method, name); builtinOpFamiliesAdded13 and
// builtinOpFamiliesAdded14 are those 13 and 14 added. Releases 15 to 18 add
// none. newRelease chooses a release's families.
//
// pg: src/include/catalog/pg_opfamily.dat
var builtinOpFamilies12 = map[[2]string]bool{
	{"brin", "bit_minmax_ops"}:        true,
	{"brin", "box_inclusion_ops"}:     true,
	{"brin", "bpchar_minmax_ops"}:     true,
	{"brin", "bytea_minmax_ops"}:      true,
	{"brin", "char_minmax_ops"}:       true,
	{"brin", "datetime_minmax_ops"}:   true,
	{"brin", "float_minmax_ops"}:      true,
	{"brin", "integer_minmax_ops"}:    true,
	{"brin", "interval_minmax_ops"}:   true,
	{"brin", "macaddr8_minmax_ops"}:   true,
	{"brin", "macaddr_minmax_ops"}:    true,
	{"brin", "name_minmax_ops"}:       true,
	{"brin", "network_inclusion_ops"}: true,
	{"brin", "network_minmax_ops"}:    true,
	{"brin", "numeric_minmax_ops"}:    true,
	{"brin", "oid_minmax_ops"}:        true,
	{"brin", "pg_lsn_minmax_ops"}:     true,
	{"brin", "range_inclusion_ops"}:   true,
	{"brin", "text_minmax_ops"}:       true,
	{"brin", "tid_minmax_ops"}:        true,
	{"brin", "time_minmax_ops"}:       true,
	{"brin", "timetz_minmax_ops"}:     true,
	{"brin", "uuid_minmax_ops"}:       true,
	{"brin", "varbit_minmax_ops"}:     true,
	{"btree", "array_ops"}:            true,
	{"btree", "bit_ops"}:              true,
	{"btree", "bool_ops"}:             true,
	{"btree", "bpchar_ops"}:           true,
	{"btree", "bpchar_pattern_ops"}:   true,
	{"btree", "bytea_ops"}:            true,
	{"btree", "char_ops"}:             true,
	{"btree", "datetime_ops"}:         true,
	{"btree", "enum_ops"}:             true,
	{"btree", "float_ops"}:            true,
	{"btree", "integer_ops"}:          true,
	{"btree", "interval_ops"}:         true,
	{"btree", "jsonb_ops"}:            true,
	{"btree", "macaddr8_ops"}:         true,
	{"btree", "macaddr_ops"}:          true,
	{"btree", "money_ops"}:            true,
	{"btree", "network_ops"}:          true,
	{"btree", "numeric_ops"}:          true,
	{"btree", "oid_ops"}:              true,
	{"btree", "oidvector_ops"}:        true,
	{"btree", "pg_lsn_ops"}:           true,
	{"btree", "range_ops"}:            true,
	{"btree", "record_image_ops"}:     true,
	{"btree", "record_ops"}:           true,
	{"btree", "text_ops"}:             true,
	{"btree", "text_pattern_ops"}:     true,
	{"btree", "tid_ops"}:              true,
	{"btree", "time_ops"}:             true,
	{"btree", "timetz_ops"}:           true,
	{"btree", "tsquery_ops"}:          true,
	{"btree", "tsvector_ops"}:         true,
	{"btree", "uuid_ops"}:             true,
	{"btree", "varbit_ops"}:           true,
	{"gin", "array_ops"}:              true,
	{"gin", "jsonb_ops"}:              true,
	{"gin", "jsonb_path_ops"}:         true,
	{"gin", "tsvector_ops"}:           true,
	{"gist", "box_ops"}:               true,
	{"gist", "circle_ops"}:            true,
	{"gist", "network_ops"}:           true,
	{"gist", "point_ops"}:             true,
	{"gist", "poly_ops"}:              true,
	{"gist", "range_ops"}:             true,
	{"gist", "tsquery_ops"}:           true,
	{"gist", "tsvector_ops"}:          true,
	{"hash", "aclitem_ops"}:           true,
	{"hash", "array_ops"}:             true,
	{"hash", "bool_ops"}:              true,
	{"hash", "bpchar_ops"}:            true,
	{"hash", "bpchar_pattern_ops"}:    true,
	{"hash", "bytea_ops"}:             true,
	{"hash", "char_ops"}:              true,
	{"hash", "cid_ops"}:               true,
	{"hash", "date_ops"}:              true,
	{"hash", "enum_ops"}:              true,
	{"hash", "float_ops"}:             true,
	{"hash", "integer_ops"}:           true,
	{"hash", "interval_ops"}:          true,
	{"hash", "jsonb_ops"}:             true,
	{"hash", "macaddr8_ops"}:          true,
	{"hash", "macaddr_ops"}:           true,
	{"hash", "network_ops"}:           true,
	{"hash", "numeric_ops"}:           true,
	{"hash", "oid_ops"}:               true,
	{"hash", "oidvector_ops"}:         true,
	{"hash", "pg_lsn_ops"}:            true,
	{"hash", "range_ops"}:             true,
	{"hash", "text_ops"}:              true,
	{"hash", "text_pattern_ops"}:      true,
	{"hash", "tid_ops"}:               true,
	{"hash", "time_ops"}:              true,
	{"hash", "timestamp_ops"}:         true,
	{"hash", "timestamptz_ops"}:       true,
	{"hash", "timetz_ops"}:            true,
	{"hash", "uuid_ops"}:              true,
	{"hash", "xid_ops"}:               true,
	{"spgist", "box_ops"}:             true,
	{"spgist", "kd_point_ops"}:        true,
	{"spgist", "network_ops"}:         true,
	{"spgist", "poly_ops"}:            true,
	{"spgist", "quad_point_ops"}:      true,
	{"spgist", "range_ops"}:           true,
	{"spgist", "text_ops"}:            true,
}

var builtinOpFamiliesAdded13 = map[[2]string]bool{
	{"btree", "xid8_ops"}: true,
	{"hash", "xid8_ops"}:  true,
}

var builtinOpFamiliesAdded14 = map[[2]string]bool{
	{"brin", "bpchar_bloom_ops"}:          true,
	{"brin", "bytea_bloom_ops"}:           true,
	{"brin", "char_bloom_ops"}:            true,
	{"brin", "datetime_bloom_ops"}:        true,
	{"brin", "datetime_minmax_multi_ops"}: true,
	{"brin", "float_bloom_ops"}:           true,
	{"brin", "float_minmax_multi_ops"}:    true,
	{"brin", "integer_bloom_ops"}:         true,
	{"brin", "integer_minmax_multi_ops"}:  true,
	{"brin", "interval_bloom_ops"}:        true,
	{"brin", "interval_minmax_multi_ops"}: true,
	{"brin", "macaddr8_bloom_ops"}:        true,
	{"brin", "macaddr8_minmax_multi_ops"}: true,
	{"brin", "macaddr_bloom_ops"}:         true,
	{"brin", "macaddr_minmax_multi_ops"}:  true,
	{"brin", "name_bloom_ops"}:            true,
	{"brin", "network_bloom_ops"}:         true,
	{"brin", "network_minmax_multi_ops"}:  true,
	{"brin", "numeric_bloom_ops"}:         true,
	{"brin", "numeric_minmax_multi_ops"}:  true,
	{"brin", "oid_bloom_ops"}:             true,
	{"brin", "oid_minmax_multi_ops"}:      true,
	{"brin", "pg_lsn_bloom_ops"}:          true,
	{"brin", "pg_lsn_minmax_multi_ops"}:   true,
	{"brin", "text_bloom_ops"}:            true,
	{"brin", "tid_bloom_ops"}:             true,
	{"brin", "tid_minmax_multi_ops"}:      true,
	{"brin", "time_bloom_ops"}:            true,
	{"brin", "time_minmax_multi_ops"}:     true,
	{"brin", "timetz_bloom_ops"}:          true,
	{"brin", "timetz_minmax_multi_ops"}:   true,
	{"brin", "uuid_bloom_ops"}:            true,
	{"brin", "uuid_minmax_multi_ops"}:     true,
	{"btree", "multirange_ops"}:           true,
	{"gist", "multirange_ops"}:            true,
	{"hash", "multirange_ops"}:            true,
	{"hash", "record_ops"}:                true,
}

// builtinDefaultOpClasses names the default operator class of pg_catalog
// for each access method and input type that has one, as PostgreSQL 18
// holds them. An older release has those of its classes
// (release.builtinOpClass), and those alone: no default moved between
// classes from 12 to 18.
//
// pg: src/include/catalog/pg_opclass.dat
var builtinDefaultOpClasses = map[[2]uint32]string{
	{403, 16}:    "bool_ops",               // btree, bool
	{403, 17}:    "bytea_ops",              // btree, bytea
	{403, 18}:    "char_ops",               // btree, char
	{403, 19}:    "name_ops",               // btree, name
	{403, 20}:    "int8_ops",               // btree, int8
	{403, 21}:    "int2_ops",               // btree, int2
	{403, 23}:    "int4_ops",               // btree, int4
	{403, 25}:    "text_ops",               // btree, text
	{403, 26}:    "oid_ops",                // btree, oid
	{403, 27}:    "tid_ops",                // btree, tid
	{403, 30}:    "oidvector_ops",          // btree, oidvector
	{403, 700}:   "float4_ops",             // btree, float4
	{403, 701}:   "float8_ops",             // btree, float8
	{403, 774}:   "macaddr8_ops",           // btree, macaddr8
	{403, 790}:   "money_ops",              // btree, money
	{403, 829}:   "macaddr_ops",            // btree, macaddr
	{403, 869}:   "inet_ops",               // btree, inet
	{403, 1042}:  "bpchar_ops",             // btree, bpchar
	{403, 1082}:  "date_ops",               // btree, date
	{403, 1083}:  "time_ops",               // btree, time
	{403, 1114}:  "timestamp_ops",          // btree, timestamp
	{403, 1184}:  "timestamptz_ops",        // btree, timestamptz
	{403, 1186}:  "interval_ops",           // btree, interval
	{403, 1266}:  "timetz_ops",             // btree, timetz
	{403, 1560}:  "bit_ops",                // btree, bit
	{403, 1562}:  "varbit_ops",             // btree, varbit
	{403, 1700}:  "numeric_ops",            // btree, numeric
	{403, 2249}:  "record_ops",             // btree, record
	{403, 2277}:  "array_ops",              // btree, anyarray
	{403, 2950}:  "uuid_ops",               // btree, uuid
	{403, 3220}:  "pg_lsn_ops",             // btree, pg_lsn
	{403, 3500}:  "enum_ops",               // btree, anyenum
	{403, 3614}:  "tsvector_ops",           // btree, tsvector
	{403, 3615}:  "tsquery_ops",            // btree, tsquery
	{403, 3802}:  "jsonb_ops",              // btree, jsonb
	{403, 3831}:  "range_ops",              // btree, anyrange
	{403, 4537}:  "multirange_ops",         // btree, anymultirange
	{403, 5069}:  "xid8_ops",               // btree, xid8
	{405, 16}:    "bool_ops",               // hash, bool
	{405, 17}:    "bytea_ops",              // hash, bytea
	{405, 18}:    "char_ops",               // hash, char
	{405, 19}:    "name_ops",               // hash, name
	{405, 20}:    "int8_ops",               // hash, int8
	{405, 21}:    "int2_ops",               // hash, int2
	{405, 23}:    "int4_ops",               // hash, int4
	{405, 25}:    "text_ops",               // hash, text
	{405, 26}:    "oid_ops",                // hash, oid
	{405, 27}:    "tid_ops",                // hash, tid
	{405, 28}:    "xid_ops",                // hash, xid
	{405, 29}:    "cid_ops",                // hash, cid
	{405, 30}:    "oidvector_ops",          // hash, oidvector
	{405, 700}:   "float4_ops",             // hash, float4
	{405, 701}:   "float8_ops",             // hash, float8
	{405, 774}:   "macaddr8_ops",           // hash, macaddr8
	{405, 829}:   "macaddr_ops",            // hash, macaddr
	{405, 869}:   "inet_ops",               // hash, inet
	{405, 1033}:  "aclitem_ops",            // hash, aclitem
	{405, 1042}:  "bpchar_ops",             // hash, bpchar
	{405, 1082}:  "date_ops",               // hash, date
	{405, 1083}:  "time_ops",               // hash, time
	{405, 1114}:  "timestamp_ops",          // hash, timestamp
	{405, 1184}:  "timestamptz_ops",        // hash, timestamptz
	{405, 1186}:  "interval_ops",           // hash, interval
	{405, 1266}:  "timetz_ops",             // hash, timetz
	{405, 1700}:  "numeric_ops",            // hash, numeric
	{405, 2249}:  "record_ops",             // hash, record
	{405, 2277}:  "array_ops",              // hash, anyarray
	{405, 2950}:  "uuid_ops",               // hash, uuid
	{405, 3220}:  "pg_lsn_ops",             // hash, pg_lsn
	{405, 3500}:  "enum_ops",               // hash, anyenum
	{405, 3802}:  "jsonb_ops",              // hash, jsonb
	{405, 3831}:  "range_ops",              // hash, anyrange
	{405, 4537}:  "multirange_ops",         // hash, anymultirange
	{405, 5069}:  "xid8_ops",               // hash, xid8
	{783, 600}:   "point_ops",              // gist, point
	{783, 603}:   "box_ops",                // gist, box
	{783, 604}:   "poly_ops",               // gist, polygon
	{783, 718}:   "circle_ops",             // gist, circle
	{783, 3614}:  "tsvector_ops",           // gist, tsvector
	{783, 3615}:  "tsquery_ops",            // gist, tsquery
	{783, 3831}:  "range_ops",              // gist, anyrange
	{783, 4537}:  "multirange_ops",         // gist, anymultirange
	{2742, 2277}: "array_ops",              // gin, anyarray
	{2742, 3614}: "tsvector_ops",           // gin, tsvector
	{2742, 3802}: "jsonb_ops",              // gin, jsonb
	{3580, 17}:   "bytea_minmax_ops",       // brin, bytea
	{3580, 18}:   "char_minmax_ops",        // brin, char
	{3580, 19}:   "name_minmax_ops",        // brin, name
	{3580, 20}:   "int8_minmax_ops",        // brin, int8
	{3580, 21}:   "int2_minmax_ops",        // brin, int2
	{3580, 23}:   "int4_minmax_ops",        // brin, int4
	{3580, 25}:   "text_minmax_ops",        // brin, text
	{3580, 26}:   "oid_minmax_ops",         // brin, oid
	{3580, 27}:   "tid_minmax_ops",         // brin, tid
	{3580, 603}:  "box_inclusion_ops",      // brin, box
	{3580, 700}:  "float4_minmax_ops",      // brin, float4
	{3580, 701}:  "float8_minmax_ops",      // brin, float8
	{3580, 774}:  "macaddr8_minmax_ops",    // brin, macaddr8
	{3580, 829}:  "macaddr_minmax_ops",     // brin, macaddr
	{3580, 869}:  "inet_inclusion_ops",     // brin, inet
	{3580, 1042}: "bpchar_minmax_ops",      // brin, bpchar
	{3580, 1082}: "date_minmax_ops",        // brin, date
	{3580, 1083}: "time_minmax_ops",        // brin, time
	{3580, 1114}: "timestamp_minmax_ops",   // brin, timestamp
	{3580, 1184}: "timestamptz_minmax_ops", // brin, timestamptz
	{3580, 1186}: "interval_minmax_ops",    // brin, interval
	{3580, 1266}: "timetz_minmax_ops",      // brin, timetz
	{3580, 1560}: "bit_minmax_ops",         // brin, bit
	{3580, 1562}: "varbit_minmax_ops",      // brin, varbit
	{3580, 1700}: "numeric_minmax_ops",     // brin, numeric
	{3580, 2950}: "uuid_minmax_ops",        // brin, uuid
	{3580, 3220}: "pg_lsn_minmax_ops",      // brin, pg_lsn
	{3580, 3831}: "range_inclusion_ops",    // brin, anyrange
	{4000, 25}:   "text_ops",               // spgist, text
	{4000, 600}:  "quad_point_ops",         // spgist, point
	{4000, 603}:  "box_ops",                // spgist, box
	{4000, 604}:  "poly_ops",               // spgist, polygon
	{4000, 869}:  "inet_ops",               // spgist, inet
	{4000, 3831}: "range_ops",              // spgist, anyrange
}

// builtinOpClassesAdded13 and builtinOpClassesAdded14 are the operator
// classes of pg_catalog that 13 and 14 added to 12's, as (access method,
// name); builtinOpClasses holds 14's, which 15 to 18 keep. newRelease
// chooses a release's classes.
//
// pg: src/include/catalog/pg_opclass.dat
var builtinOpClassesAdded13 = map[[2]string]bool{
	{"btree", "xid8_ops"}: true,
	{"hash", "xid8_ops"}:  true,
}

var builtinOpClassesAdded14 = map[[2]string]bool{
	{"brin", "bpchar_bloom_ops"}:             true,
	{"brin", "bytea_bloom_ops"}:              true,
	{"brin", "char_bloom_ops"}:               true,
	{"brin", "date_bloom_ops"}:               true,
	{"brin", "date_minmax_multi_ops"}:        true,
	{"brin", "float4_bloom_ops"}:             true,
	{"brin", "float4_minmax_multi_ops"}:      true,
	{"brin", "float8_bloom_ops"}:             true,
	{"brin", "float8_minmax_multi_ops"}:      true,
	{"brin", "inet_bloom_ops"}:               true,
	{"brin", "inet_minmax_multi_ops"}:        true,
	{"brin", "int2_bloom_ops"}:               true,
	{"brin", "int2_minmax_multi_ops"}:        true,
	{"brin", "int4_bloom_ops"}:               true,
	{"brin", "int4_minmax_multi_ops"}:        true,
	{"brin", "int8_bloom_ops"}:               true,
	{"brin", "int8_minmax_multi_ops"}:        true,
	{"brin", "interval_bloom_ops"}:           true,
	{"brin", "interval_minmax_multi_ops"}:    true,
	{"brin", "macaddr8_bloom_ops"}:           true,
	{"brin", "macaddr8_minmax_multi_ops"}:    true,
	{"brin", "macaddr_bloom_ops"}:            true,
	{"brin", "macaddr_minmax_multi_ops"}:     true,
	{"brin", "name_bloom_ops"}:               true,
	{"brin", "numeric_bloom_ops"}:            true,
	{"brin", "numeric_minmax_multi_ops"}:     true,
	{"brin", "oid_bloom_ops"}:                true,
	{"brin", "oid_minmax_multi_ops"}:         true,
	{"brin", "pg_lsn_bloom_ops"}:             true,
	{"brin", "pg_lsn_minmax_multi_ops"}:      true,
	{"brin", "text_bloom_ops"}:               true,
	{"brin", "tid_bloom_ops"}:                true,
	{"brin", "tid_minmax_multi_ops"}:         true,
	{"brin", "time_bloom_ops"}:               true,
	{"brin", "time_minmax_multi_ops"}:        true,
	{"brin", "timestamp_bloom_ops"}:          true,
	{"brin", "timestamp_minmax_multi_ops"}:   true,
	{"brin", "timestamptz_bloom_ops"}:        true,
	{"brin", "timestamptz_minmax_multi_ops"}: true,
	{"brin", "timetz_bloom_ops"}:             true,
	{"brin", "timetz_minmax_multi_ops"}:      true,
	{"brin", "uuid_bloom_ops"}:               true,
	{"brin", "uuid_minmax_multi_ops"}:        true,
	{"btree", "multirange_ops"}:              true,
	{"gist", "multirange_ops"}:               true,
	{"hash", "multirange_ops"}:               true,
	{"hash", "record_ops"}:                   true,
}
