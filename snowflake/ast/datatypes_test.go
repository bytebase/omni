package ast

import (
	"reflect"
	"testing"
)

func TestTypeKind_String(t *testing.T) {
	cases := []struct {
		kind TypeKind
		want string
	}{
		{TypeUnknown, "Unknown"},
		{TypeInt, "Int"},
		{TypeNumber, "Number"},
		{TypeFloat, "Float"},
		{TypeBoolean, "Boolean"},
		{TypeDate, "Date"},
		{TypeDateTime, "DateTime"},
		{TypeTime, "Time"},
		{TypeTimestamp, "Timestamp"},
		{TypeTimestampLTZ, "TimestampLTZ"},
		{TypeTimestampNTZ, "TimestampNTZ"},
		{TypeTimestampTZ, "TimestampTZ"},
		{TypeChar, "Char"},
		{TypeVarchar, "Varchar"},
		{TypeBinary, "Binary"},
		{TypeVarbinary, "Varbinary"},
		{TypeVariant, "Variant"},
		{TypeObject, "Object"},
		{TypeArray, "Array"},
		{TypeGeography, "Geography"},
		{TypeGeometry, "Geometry"},
		{TypeVector, "Vector"},
		{TypeDecfloat, "Decfloat"},
		{TypeUUID, "UUID"},
		{TypeInterval, "Interval"},
		{TypeMap, "Map"},
		{TypePeriod, "Period"},
		{TypeFile, "File"},
		{TypeIPAddress, "IPAddress"},
		{TypeUserDefined, "UserDefined"},
		{TypeTable, "Table"},
		{TypeKind(999), "Unknown"},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			if got := c.kind.String(); got != c.want {
				t.Errorf("TypeKind(%d).String() = %q, want %q", c.kind, got, c.want)
			}
		})
	}
}

func TestTypeName_WalkerVisitsElementType(t *testing.T) {
	// Verify the walker descends into ElementType.
	inner := &TypeName{Kind: TypeVarchar, Name: "VARCHAR"}
	outer := &TypeName{Kind: TypeArray, Name: "ARRAY", ElementType: inner, VectorDim: -1}

	var visited []reflect.Type
	Inspect(outer, func(n Node) bool {
		if n != nil {
			visited = append(visited, reflect.TypeOf(n))
		}
		return true
	})

	// Should visit outer (TypeName) then inner (TypeName).
	if len(visited) != 2 {
		t.Fatalf("visited %d nodes, want 2: %+v", len(visited), visited)
	}
	if visited[0] != reflect.TypeFor[*TypeName]() || visited[1] != reflect.TypeFor[*TypeName]() {
		t.Errorf("visited = %+v, want [*TypeName, *TypeName]", visited)
	}
}

func TestTypeName_WalkerVisitsNestedTypes(t *testing.T) {
	typ := &TypeName{
		Kind:        TypeMap,
		KeyType:     &TypeName{Kind: TypeVarchar},
		ElementType: &TypeName{Kind: TypeObject, Fields: []*ObjectTypeField{{Type: &TypeName{Kind: TypeUserDefined, UserType: &ObjectName{}}}}},
	}
	var types, fields, names int
	Inspect(typ, func(n Node) bool {
		switch n.(type) {
		case *TypeName:
			types++
		case *ObjectTypeField:
			fields++
		case *ObjectName:
			names++
		}
		return true
	})
	if types != 4 || fields != 1 || names != 1 {
		t.Errorf("visited %d types, %d fields, %d names; want 4, 1, 1", types, fields, names)
	}
}
