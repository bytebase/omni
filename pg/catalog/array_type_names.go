package catalog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// makeArrayTypeName names the array type of type typeName in namespace nsOID:
// an underscore and typeName, clipped to 63 bytes. While that name is taken,
// 16 and later append _1, _2, ... (as makeObjectName does), and 12 to 15
// prepend another underscore, failing once 62 underscores do not free one.
//
// A name is taken when PostgreSQL's lookup finds it, which does not find a
// type the statement created until the statement makes its changes visible
// (moveArrayTypeName does): unseen names the types of nsOID it created
// since, which do not take their names even where the catalog holds them,
// and seen the types it created before then that the catalog does not hold
// yet, which do.
//
// pg: src/backend/catalog/pg_type.c — makeArrayTypeName
func (c *Catalog) makeArrayTypeName(typeName string, nsOID uint32, unseen, seen []string) (string, error) {
	taken := func(name string) bool {
		if slices.Contains(unseen, name) {
			return false
		}
		return c.typeByName[typeKey{ns: nsOID, name: name}] != nil || slices.Contains(seen, name) ||
			c.sequenceRowTypeIn(nsOID, name)
	}
	if c.release.arrayNameSuffixes {
		name := makePGObjectName("", typeName, "")
		for pass := 1; taken(name); pass++ {
			name = makePGObjectName("", typeName, strconv.Itoa(pass))
		}
		return name, nil
	}
	for i := 1; i < maxPGIdentifierBytes; i++ {
		name := clipUTF8Bytes(strings.Repeat("_", i)+typeName, maxPGIdentifierBytes)
		if !taken(name) {
			return name, nil
		}
	}
	return "", &Error{
		Code:    CodeDuplicateObject,
		Message: fmt.Sprintf("could not form array type name for type %q", typeName),
	}
}

// newArrayTypeName names the array type of type typeName that a statement
// creates in namespace nsOID, or renames there, where unseen are the names
// its own types took since it last made its changes visible. The name
// makeArrayTypeName picks may be one of them, which pg_type's unique index
// then refuses, as it refuses an array of a type named with 63 underscores.
//
// pg: src/backend/catalog/pg_type.c — TypeCreate, RenameTypeInternal
func (c *Catalog) newArrayTypeName(typeName string, nsOID uint32, unseen ...string) (string, error) {
	name, err := c.makeArrayTypeName(typeName, nsOID, unseen, nil)
	if err != nil {
		return "", err
	}
	if slices.Contains(unseen, name) {
		return "", errTypeNameIndex()
	}
	return name, nil
}

// createdTypeName returns name, the name of the type a statement has just
// created, as a name PostgreSQL's lookups do not find yet, or nothing when
// the type filled shell, whose name they still find.
func createdTypeName(name string, shell *BuiltinType) []string {
	if shell != nil {
		return nil
	}
	return []string{name}
}

// errTypeNameIndex is pg_type's unique index refusing a type a name a type
// the same statement created holds.
func errTypeNameIndex() error {
	return &Error{
		Code:    CodeUniqueViolation,
		Message: `duplicate key value violates unique constraint "pg_type_typname_nsp_index"`,
	}
}

// errShellOID is TypeCreate refusing to fill a shell with a type whose OID
// the statement assigned already: a multirange or an array.
//
// pg: src/backend/catalog/pg_type.c — TypeCreate
func errShellOID() error {
	return &Error{Code: CodeInternalError, Message: "cannot assign new OID to existing shell type"}
}

// moveArrayTypeName gets type t, which holds name typeName in namespace
// nsOID, out of the way of a type about to take that name. A shell is left
// for the new type to fill, and an array type its element made is renamed
// as makeArrayTypeName names an array of typeName, where unseen are the
// names the statement's types took that its lookups do not find yet. It
// reports false for any other type, which keeps its name. A move makes the
// statement's changes visible.
//
// pg: src/backend/catalog/pg_type.c — moveArrayTypeName
func (c *Catalog) moveArrayTypeName(t *BuiltinType, typeName string, nsOID uint32, unseen ...string) (bool, error) {
	if !t.IsDefined {
		return true, nil
	}
	if !c.isImplicitArray(t) {
		return false, nil
	}
	newName, err := c.newArrayTypeName(typeName, nsOID, unseen...)
	if err != nil {
		return false, err
	}
	c.renameTypeEntry(t, newName)
	return true, nil
}

// isImplicitArray reports whether t is the array type its element type made.
func (c *Catalog) isImplicitArray(t *BuiltinType) bool {
	if t.Category != 'A' || t.Elem == 0 {
		return false
	}
	elem := c.typeByOID[t.Elem]
	return elem != nil && elem.Array == t.OID
}

// claimTypeName readies name in namespace nsOID for a type a statement is
// creating, as each statement that creates a type or a relation's row type
// does: an array type its element made is moved out of the way, a shell is
// returned for the new type to fill, and any other type refuses the name.
//
// pg: src/backend/commands/typecmds.c — DefineType, DefineDomain, DefineEnum, DefineRange
// pg: src/backend/catalog/heap.c — heap_create_with_catalog
func (c *Catalog) claimTypeName(nsOID uint32, name string) (shell *BuiltinType, err error) {
	t := c.typeByName[typeKey{ns: nsOID, name: name}]
	if t == nil {
		return nil, nil
	}
	moved, err := c.moveArrayTypeName(t, name, nsOID)
	if err != nil {
		return nil, err
	}
	if !moved {
		return nil, errDuplicateObject("type", name)
	}
	if !t.IsDefined {
		return t, nil
	}
	return nil, nil
}

// fillShell checks that the current role may fill shell, as TypeCreate does
// when a statement defines a type a shell holds the name of, and returns the
// OID the new type takes: the shell's, or a new one when shell is nil.
func (c *Catalog) fillShell(shell *BuiltinType) (uint32, error) {
	if err := c.checkShellOwner(shell); err != nil {
		return 0, err
	}
	return c.newTypeOID(shell), nil
}

// checkShellOwner refuses to fill a shell another role owns.
//
// pg: src/backend/catalog/pg_type.c — TypeCreate
func (c *Catalog) checkShellOwner(shell *BuiltinType) error {
	if shell == nil {
		return nil
	}
	if owner := c.typeOwners[shell.OID]; owner != "" && owner != c.currentOwner() {
		return &Error{
			Code:    CodeInsufficientPrivilege,
			Message: fmt.Sprintf("must be owner of type %s", shell.TypeName),
		}
	}
	return nil
}

// newTypeOID returns the OID of a type a statement creates: the shell's it
// fills, which TypeCreate keeps, or a new one when shell is nil.
func (c *Catalog) newTypeOID(shell *BuiltinType) uint32 {
	if shell != nil {
		return shell.OID
	}
	return c.oidGen.Next()
}

// renameTypeInternal renames type t to newName within its namespace: a
// defined array type its element made that holds newName moves out of the
// way, any other type of the name refuses it, t itself included, and t's
// array type takes the name makeArrayTypeName gives an array of newName.
// PostgreSQL's lookup names the array while it still finds t under its old
// name and not under newName.
//
// pg: src/backend/catalog/pg_type.c — RenameTypeInternal
func (c *Catalog) renameTypeInternal(t *BuiltinType, newName string) error {
	ns := t.Namespace
	old := c.typeByName[typeKey{ns: ns, name: newName}]
	if old != nil {
		moved := false
		if old.IsDefined {
			var err error
			if moved, err = c.moveArrayTypeName(old, newName, ns); err != nil {
				return err
			}
		}
		if !moved {
			return errDuplicateObject("type", newName)
		}
	}
	at := c.typeByOID[t.Array]
	if at == nil || t.Array == 0 || old != nil && at.OID == old.OID {
		c.renameTypeEntry(t, newName)
		return nil
	}
	arrayName, err := c.newArrayTypeName(newName, ns, newName)
	if err != nil {
		return err
	}
	c.renameTypeEntry(t, newName)
	return c.renameTypeInternal(at, arrayName)
}

// renameTypeEntry renames type t within its namespace, copying a built-in
// type first so that no other catalog sees the change. The statement
// running renames it back if it is refused.
func (c *Catalog) renameTypeEntry(t *BuiltinType, newName string) *BuiltinType {
	t = c.ownType(t)
	if c.inStatement {
		c.typeRenames = append(c.typeRenames, typeRename{oid: t.OID, name: t.TypeName})
	}
	delete(c.typeByName, typeKey{ns: t.Namespace, name: t.TypeName})
	t.TypeName = newName
	c.typeByName[typeKey{ns: t.Namespace, name: newName}] = t
	return t
}

// A typeRename is a type a statement renamed, and the name it had.
type typeRename struct {
	oid  uint32
	name string
}

// undoTypeRenames gives the types a refused statement renamed their names
// back, latest first, where no other type has taken the name meanwhile.
func (c *Catalog) undoTypeRenames() {
	for i := len(c.typeRenames) - 1; i >= 0; i-- {
		r := c.typeRenames[i]
		t := c.typeByOID[r.oid]
		if t == nil || c.typeByName[typeKey{ns: t.Namespace, name: r.name}] != nil {
			continue
		}
		if c.typeByName[typeKey{ns: t.Namespace, name: t.TypeName}] == t {
			delete(c.typeByName, typeKey{ns: t.Namespace, name: t.TypeName})
		}
		t.TypeName = r.name
		c.typeByName[typeKey{ns: t.Namespace, name: r.name}] = t
	}
}
