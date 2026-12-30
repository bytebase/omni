package analysis

import (
	"strings"
	"sync"

	"github.com/bytebase/omni/redshift/ast"
)

// readsElsewhere reports whether node, a query run in the resolver's database,
// has a parameter, or calls a function that may return what the query names no
// table for: any that is not in valueFunctions, and one of a name the database
// defines a function of too, since a call takes that one where its arguments
// fit it better.
//
// https://docs.aws.amazon.com/redshift/latest/dg/udf-naming-udfs.html
func (q *querySpanResolver) readsElsewhere(node ast.Node) (bool, error) {
	calls := map[string]bool{}
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncCall:
			schema, name := functionCallName(n.Funcname)
			found = found || schema != "" && schema != "pg_catalog" || !valueFunctions()[name]
			calls[name] = calls[name] || schema == ""
		case *ast.ParamRef:
			found = true
		default:
		}
		return !found
	})
	if found || len(calls) == 0 {
		return found, nil
	}
	database, err := q.getDatabaseMetadata(q.defaultDatabase)
	if err != nil {
		return false, err
	}
	for _, schema := range database.GetSchemas() {
		for _, function := range schema.GetFunctions() {
			if calls[function.GetName()] {
				return true, nil
			}
		}
	}
	return false, nil
}

// valueFunctions holds the built-in functions whose result is made of their
// arguments, the clock, a random number or the session's names, among them the
// ones the parser calls for a construct with a syntax of its own, as EXTRACT.
//
// https://docs.aws.amazon.com/redshift/latest/dg/c_SQL_functions.html
var valueFunctions = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(valueFunctionNames) {
		names[name] = true
	}
	return names
})

const valueFunctionNames = `
abs acos add_months addbbox age any_value array array_concat array_contains array_distinct array_except array_flatten
array_intersection array_position array_positions array_sort array_union arrays_overlap ascii asin atan atan2 avg
bit_and bit_or bool_and bool_or bpcharcmp btrim bttext_pattern_cmp can_json_parse cbrt ceil ceiling char_length
character_length charindex checksum chr coalesce collate concat convert convert_timezone cos cot count crc32 cume_dist
current_database current_date current_schema current_schemas current_user current_user_id date_add date_cmp
date_cmp_timestamp date_cmp_timestamptz date_diff date_part date_part_year date_trunc dateadd datediff
decimal_precision decimal_scale decode degrees dense_rank dexp difference dlog1 dlog10 dropbbox exp extract
farmfingerprint64 first_value floor fnv_hash from_hex from_varbyte func_sha1 generate_series geometrytype
get_array_length get_number_attributes getbit getdate greatest h3_boundary h3_center h3_fromlonglat h3_frompoint
h3_isvalid h3_polyfill h3_resolution h3_tochildren h3_toparent hll hll_cardinality hll_combine hll_combine_sketches
hll_create_sketch iclike_escape initcap interval_cmp is_array is_bigint is_boolean is_char is_decimal is_float
is_integer is_object is_scalar is_smallint is_valid_json is_valid_json_array is_varchar isfinite json_array_length
json_extract_array_element_text json_extract_path_text json_parse json_serialize json_serialize_to_varbyte json_size
json_typeof lag last_day last_value lead least left len length like_escape listagg ln log lower lower_attribute_names
lpad ltrim max md5 median min mod months_between murmur3_32_hash next_day now nth_value ntile nullif nvl nvl2 object
object_transform octet_length octetindex overlay percent_rank percentile_cont percentile_disc pi position power
quote_ident quote_literal radians random rank ratio_to_report regexp_count regexp_instr regexp_replace regexp_substr
repeat replace replicate reverse right round row_number rpad rtrim sha sha1 sha2 sign similar_to_escape sin size
soundex split_part split_to_array sqrt st_addpoint st_angle st_area st_asbinary st_asewkb st_asewkt st_asgeojson
st_ashexewkb st_ashexwkb st_astext st_azimuth st_boundary st_buffer st_centroid st_collect st_contains
st_containsproperly st_convexhull st_coveredby st_covers st_crosses st_dimension st_disjoint st_distance
st_distancesphere st_dwithin st_endpoint st_envelope st_equals st_exteriorring st_force2d st_force3d st_force3dm
st_force3dz st_force4d st_geogfromtext st_geogfromwkb st_geohash st_geometryn st_geometrytype st_geomfromewkb
st_geomfromewkt st_geomfromgeohash st_geomfromgeojson st_geomfromgeosquare st_geomfromtext st_geomfromwkb st_geosquare
st_interiorringn st_intersection st_intersects st_isclosed st_iscollection st_isempty st_ispolygonccw st_ispolygoncw
st_isring st_issimple st_isvalid st_length st_length2d st_lengthsphere st_linefrommultipoint st_lineinterpolatepoint
st_m st_makeenvelope st_makeline st_makepoint st_makepolygon st_memsize st_mmax st_mmin st_multi st_ndims st_npoints
st_nrings st_numgeometries st_numinteriorrings st_numpoints st_perimeter st_perimeter2d st_point st_pointn st_points
st_polygon st_removepoint st_reverse st_setpoint st_setsrid st_simplify st_srid st_startpoint st_touches st_transform
st_union st_within st_x st_xmax st_xmin st_y st_ymax st_ymin st_z st_zmax st_zmin stddev stddev_pop stddev_samp strpos
strtol subarray substr substring sum supportsbbox sysdate tan text_to_int_alt text_to_numeric_alt textlen timeofday
timestamp_cmp timestamp_cmp_date timestamp_cmp_timestamptz timestamptz_cmp timestamptz_cmp_date
timestamptz_cmp_timestamp timezone to_char to_date to_hex to_number to_timestamp to_varbyte translate trim trunc upper
upper_attribute_names user var_pop var_samp variance version
`
