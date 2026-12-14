package catalog

// MaxHeapAttributeNumber is the maximum number of columns allowed in a table.
//
// pg: src/include/access/htup_details.h — MaxHeapAttributeNumber
const MaxHeapAttributeNumber = 1600

// TypeName identifies a type for resolution.
type TypeName struct {
	Schema  string // empty = use search path
	Name    string
	TypeMod int32 // -1 = no typmod
	IsArray bool
}
