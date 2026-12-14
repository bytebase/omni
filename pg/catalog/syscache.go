package catalog

import (
	"sort"
)

// ---------------------------------------------------------------------------
// pg_catalog system table row types
//
// Each struct mirrors the columns of the corresponding PG system table.
// Query methods iterate in-memory catalog state and return rows.
//
// pg: src/include/catalog/pg_*.h
// ---------------------------------------------------------------------------

// PgNamespaceRow mirrors pg_namespace.
type PgNamespaceRow struct {
	OID     uint32
	NspName string
}

// PgTypeRow mirrors pg_type.
type PgTypeRow struct {
	OID          uint32
	TypName      string
	TypNamespace uint32
	TypLen       int16
	TypByVal     bool
	TypType      byte // 'b', 'c', 'd', 'e'
	TypCategory  byte
	TypIsDefined bool
	TypDelim     byte
	TypRelID     uint32 // for composite types
	TypElem      uint32 // array element type
	TypArray     uint32 // corresponding array type
	TypBaseType  uint32 // for domains
	TypTypMod    int32
	TypAlign     byte
	TypStorage   byte
	TypNotNull   bool
	TypCollation uint32
}

// PgEnumRow mirrors pg_enum.
type PgEnumRow struct {
	OID           uint32
	EnumTypID     uint32
	EnumSortOrder float32
	EnumLabel     string
}

// PgProcRow mirrors pg_proc (user-created only).
type PgProcRow struct {
	OID             uint32
	ProName         string
	ProNamespace    uint32
	ProKind         byte // 'f', 'p'
	ProArgTypes     []uint32
	ProRetType      uint32
	ProRetSet       bool
	ProIsStrict     bool
	ProVolatile     byte
	ProParallel     byte
	ProSecDef       bool
	ProLeakProof    bool
	ProLang         string   // language name
	ProSrc          string   // function body
	ProArgNames     []string // all parameter names; nil if no names
	ProArgModes     []byte   // parameter modes; nil if all IN
	ProAllArgTypes  []uint32 // all parameter types; nil if no OUT params
	ProNArgDefaults int16    // number of parameters with defaults
}

// ---------------------------------------------------------------------------
// Catalog class OID constants (pg_class OIDs for system tables)
// ---------------------------------------------------------------------------

const (
	RelationRelationID   uint32 = 1259 // pg_class
	TypeRelationID       uint32 = 1247 // pg_type
	ConstraintRelationID uint32 = 2606 // pg_constraint
	ProcedureRelationID  uint32 = 1255 // pg_proc
	TriggerRelationID    uint32 = 2620 // pg_trigger
	NamespaceRelationID  uint32 = 2615 // pg_namespace
	IndexRelationID      uint32 = 2610 // pg_index (catalog, not the index itself)
	AttrDefaultRelID     uint32 = 2604 // pg_attrdef
	SequenceRelationID   uint32 = 2224 // pg_sequence_rel (class of seq relations is pg_class)
	ExtensionRelationID  uint32 = 3079 // pg_extension
)

// ---------------------------------------------------------------------------
// Query methods
// ---------------------------------------------------------------------------

// QueryPgNamespace returns all user-created schemas as pg_namespace rows.
//
// (pgddl helper — PG uses ScanPgRelation/SearchSysCache with pg_namespace)
func (c *Catalog) QueryPgNamespace() []PgNamespaceRow {
	var rows []PgNamespaceRow
	for _, s := range c.schemaByName {
		// Skip built-in schemas.
		if s.OID < FirstNormalObjectId && s.OID != PublicNamespace {
			continue
		}
		rows = append(rows, PgNamespaceRow{
			OID:     s.OID,
			NspName: s.Name,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].OID < rows[j].OID })
	return rows
}

// QueryPgType returns pg_type rows for user-created types in a schema.
//
// (pgddl helper — PG uses SearchSysCache with pg_type)
func (c *Catalog) QueryPgType(schemaName string) []PgTypeRow {
	schema := c.schemaByName[schemaName]
	if schema == nil {
		return nil
	}

	var rows []PgTypeRow
	for _, bt := range c.typeByOID {
		if bt.Namespace != schema.OID {
			continue
		}
		// Only include user-created types (OID >= FirstNormalObjectId).
		if bt.OID < FirstNormalObjectId {
			continue
		}
		rows = append(rows, PgTypeRow{
			OID:          bt.OID,
			TypName:      bt.TypeName,
			TypNamespace: bt.Namespace,
			TypLen:       bt.Len,
			TypByVal:     bt.ByVal,
			TypType:      bt.Type,
			TypCategory:  bt.Category,
			TypIsDefined: bt.IsDefined,
			TypDelim:     bt.Delim,
			TypRelID:     bt.RelID,
			TypElem:      bt.Elem,
			TypArray:     bt.Array,
			TypBaseType:  bt.BaseType,
			TypTypMod:    bt.TypeMod,
			TypAlign:     bt.Align,
			TypStorage:   bt.Storage,
			TypNotNull:   bt.NotNull,
			TypCollation: bt.Collation,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].OID < rows[j].OID })
	return rows
}

// QueryPgEnum returns pg_enum rows for an enum type by OID.
//
// (pgddl helper — PG uses SearchSysCache with pg_enum)
func (c *Catalog) QueryPgEnum(typeOID uint32) []PgEnumRow {
	et := c.enumTypes[typeOID]
	if et == nil {
		return nil
	}

	rows := make([]PgEnumRow, len(et.Values))
	for i, ev := range et.Values {
		rows[i] = PgEnumRow{
			OID:           ev.OID,
			EnumTypID:     ev.EnumOID,
			EnumSortOrder: ev.SortOrder,
			EnumLabel:     ev.Label,
		}
	}
	return rows
}

// QueryPgProc returns pg_proc rows for user-created functions in a schema.
//
// (pgddl helper — PG uses SearchSysCache with pg_proc)
func (c *Catalog) QueryPgProc(schemaName string) []PgProcRow {
	schema := c.schemaByName[schemaName]
	if schema == nil {
		return nil
	}

	var rows []PgProcRow
	for _, up := range c.userProcs {
		if up.Schema.OID != schema.OID {
			continue
		}
		rows = append(rows, PgProcRow{
			OID:             up.OID,
			ProName:         up.Name,
			ProNamespace:    schema.OID,
			ProKind:         up.Kind,
			ProArgTypes:     up.ArgTypes,
			ProRetType:      up.RetType,
			ProRetSet:       up.RetSet,
			ProIsStrict:     up.IsStrict,
			ProVolatile:     up.Volatile,
			ProParallel:     up.Parallel,
			ProSecDef:       up.SecDef,
			ProLeakProof:    up.LeakProof,
			ProLang:         up.Language,
			ProSrc:          up.Body,
			ProArgNames:     up.ArgNames,
			ProArgModes:     up.ArgModes,
			ProAllArgTypes:  up.AllArgTypes,
			ProNArgDefaults: up.NArgDefaults,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].OID < rows[j].OID })
	return rows
}
