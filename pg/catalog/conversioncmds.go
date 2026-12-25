package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// createConversion runs CREATE CONVERSION as PostgreSQL does, in its
// order: the schema created in; the source and destination encodings,
// which must name encodings and, from 13, neither SQL_ASCII; the function,
// looked up by the arguments a conversion function takes, which must
// return the type it does; then the conversion, refused when the schema
// holds one of its name, or, for a DEFAULT one, a default one for the two
// encodings (42710). What the function does with an empty string, which
// PostgreSQL calls it with, is not checked.
//
// pg: src/backend/commands/conversioncmds.c — CreateConversionCommand
// pg: src/backend/catalog/pg_conversion.c — ConversionCreate, FindDefaultConversion
func (c *Catalog) createConversion(stmt *nodes.CreateConversionStmt) error {
	schemaName, name := qualifiedName(stmt.ConversionName)
	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}
	from, err := c.encodingByName(stmt.ForEncodingName)
	if err != nil {
		return err
	}
	if from == "" {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("source encoding \"%s\" does not exist", stmt.ForEncodingName)}
	}
	to, err := c.encodingByName(stmt.ToEncodingName)
	if err != nil {
		return err
	}
	if to == "" {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("destination encoding \"%s\" does not exist", stmt.ToEncodingName)}
	}
	if c.release.conversionRefusesSQLASCII && (from == "SQL_ASCII" || to == "SQL_ASCII") {
		return errInvalidObjectDefinition("encoding conversion to or from \"SQL_ASCII\" is not supported")
	}
	fn, err := c.checkConversionFunc(stmt.FuncName)
	if err != nil {
		return err
	}
	o := &nsObject{kind: nodes.OBJECT_CONVERSION, Namespace: schema.OID, Name: name, from: from, to: to, isDefault: stmt.Def}
	if fn != 0 {
		o.funcs = []uint32{fn}
	}
	if c.nsCollision(o.kind, o.Namespace, o.Name, nil) != nil {
		return errDuplicateObject("conversion", name)
	}
	if stmt.Def {
		for _, other := range c.namedObjects().byOID {
			if other.kind == nodes.OBJECT_CONVERSION && other.isDefault && other.Namespace == schema.OID &&
				other.from == from && other.to == to && !c.existenceUncertain(other) {
				return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("default conversion for %s to %s already exists", from, to)}
			}
		}
	}
	return c.storeNsObject(o)
}

// conversionFuncArgs are the argument types of a conversion function from
// 14; before, the first five (conversionFuncReturnsInteger).
var conversionFuncArgs = []uint32{INT4OID, INT4OID, CSTRINGOID, INTERNALOID, INT4OID, BOOLOID}

// checkConversionFunc looks up a conversion's function and checks the type
// it returns: integer from 14, void before. Before 14 a built-in conversion
// function took five arguments and returned void; the catalog holds those
// of 14, so a name that may resolve to one in pg_catalog is taken, as is,
// before 13, one of the conversion functions for SQL_ASCII 13 dropped. It
// returns the function's OID, 0 for such a one.
//
// pg: src/backend/commands/conversioncmds.c — CreateConversionCommand
func (c *Catalog) checkConversionFunc(names *nodes.List) (uint32, error) {
	args, ret, retName := conversionFuncArgs, INT4OID, "integer"
	if !c.release.conversionFuncReturnsInteger {
		args, ret, retName = conversionFuncArgs[:5], VOIDOID, "void"
		if c.builtinConversionFunc(names) {
			return 0, nil
		}
	}
	proc, err := c.lookupFuncName(names, args, false)
	if err != nil {
		return 0, err
	}
	if !c.mayReturn(proc, ret) {
		return 0, errInvalidObjectDefinition(fmt.Sprintf("encoding conversion function %s must return type %s",
			nameListToString(names), retName))
	}
	return proc.OID, nil
}

// builtinConversionFunc reports whether a conversion's function, before
// 14, may name a built-in conversion function in pg_catalog: a name with no
// schema or pg_catalog's, of a built-in function taking 14's conversion
// arguments, or before 13 of one of the four for SQL_ASCII.
func (c *Catalog) builtinConversionFunc(names *nodes.List) bool {
	schema, name := qualifiedName(names)
	if schema != "" && schema != "pg_catalog" {
		return false
	}
	if !c.release.conversionRefusesSQLASCII {
		switch name {
		case "ascii_to_mic", "ascii_to_utf8", "mic_to_ascii", "utf8_to_ascii":
			return true
		}
	}
	for _, p := range c.procByName[name] {
		if p.OID < FirstNormalObjectId && c.procNamespace(p.OID) == PGCatalogNamespace &&
			slices.Equal(p.ArgTypes, conversionFuncArgs) {
			return true
		}
	}
	return false
}

// encodingByName gives the encoding an encoding name names, by its
// canonical name, or "" for none: the name is read with case and every
// character but letters and digits ignored, as PostgreSQL's aliases are
// written. Before 13 a name of NAMEDATALEN (64) bytes or more is refused.
//
// pg: src/common/encnames.c — pg_char_to_encoding, clean_encoding_name
func (c *Catalog) encodingByName(name string) (string, error) {
	if name == "" {
		return "", nil
	}
	if len(name) > maxPGIdentifierBytes {
		if c.release.longEncodingNameRefused {
			return "", &Error{Code: CodeNameTooLong, Message: "encoding name too long"}
		}
		return "", nil
	}
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		ch := name[i]
		switch {
		case ch >= 'A' && ch <= 'Z':
			b.WriteByte(ch + 'a' - 'A')
		case ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9':
			b.WriteByte(ch)
		}
	}
	return encodingNames[b.String()], nil
}

// encodingNames maps each encoding name PostgreSQL knows, cleaned as
// encodingByName cleans it, to its encoding's canonical name. The table is
// the same on every release from 12 to 18.
//
// pg: src/common/encnames.c — pg_encname_tbl, pg_enc2name_tbl
var encodingNames = map[string]string{
	"abc": "WIN1258", "alt": "WIN866", "big5": "BIG5", "euccn": "EUC_CN",
	"eucjis2004": "EUC_JIS_2004", "eucjp": "EUC_JP", "euckr": "EUC_KR", "euctw": "EUC_TW",
	"gb18030": "GB18030", "gbk": "GBK",
	"iso88591": "LATIN1", "iso885910": "LATIN6", "iso885913": "LATIN7", "iso885914": "LATIN8",
	"iso885915": "LATIN9", "iso885916": "LATIN10", "iso88592": "LATIN2", "iso88593": "LATIN3",
	"iso88594": "LATIN4", "iso88595": "ISO_8859_5", "iso88596": "ISO_8859_6", "iso88597": "ISO_8859_7",
	"iso88598": "ISO_8859_8", "iso88599": "LATIN5",
	"johab": "JOHAB", "koi8": "KOI8R", "koi8r": "KOI8R", "koi8u": "KOI8U",
	"latin1": "LATIN1", "latin10": "LATIN10", "latin2": "LATIN2", "latin3": "LATIN3",
	"latin4": "LATIN4", "latin5": "LATIN5", "latin6": "LATIN6", "latin7": "LATIN7",
	"latin8": "LATIN8", "latin9": "LATIN9",
	"mskanji": "SJIS", "muleinternal": "MULE_INTERNAL", "shiftjis": "SJIS", "shiftjis2004": "SHIFT_JIS_2004",
	"sjis": "SJIS", "sqlascii": "SQL_ASCII", "tcvn": "WIN1258", "tcvn5712": "WIN1258",
	"uhc": "UHC", "unicode": "UTF8", "utf8": "UTF8", "vscii": "WIN1258",
	"win": "WIN1251", "win1250": "WIN1250", "win1251": "WIN1251", "win1252": "WIN1252",
	"win1253": "WIN1253", "win1254": "WIN1254", "win1255": "WIN1255", "win1256": "WIN1256",
	"win1257": "WIN1257", "win1258": "WIN1258", "win866": "WIN866", "win874": "WIN874",
	"win932": "SJIS", "win936": "GBK", "win949": "UHC", "win950": "BIG5",
	"windows1250": "WIN1250", "windows1251": "WIN1251", "windows1252": "WIN1252", "windows1253": "WIN1253",
	"windows1254": "WIN1254", "windows1255": "WIN1255", "windows1256": "WIN1256", "windows1257": "WIN1257",
	"windows1258": "WIN1258", "windows866": "WIN866", "windows874": "WIN874", "windows932": "SJIS",
	"windows936": "GBK", "windows949": "UHC", "windows950": "BIG5",
}
