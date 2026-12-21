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
// pending names the types of nsOID the statement creates before this array,
// which hold their names by then.
//
// pg: src/backend/catalog/pg_type.c — makeArrayTypeName
func (c *Catalog) makeArrayTypeName(typeName string, nsOID uint32, pending ...string) (string, error) {
	taken := func(name string) bool {
		return c.typeByName[typeKey{ns: nsOID, name: name}] != nil || slices.Contains(pending, name)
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

// moveArrayTypeName gets type t, which holds name typeName in namespace
// nsOID, out of the way of a type about to take that name. A shell is left
// for the new type to fill, and an array type its element made is renamed
// as makeArrayTypeName names an array of typeName. It reports false for any
// other type, which keeps its name.
//
// pg: src/backend/catalog/pg_type.c — moveArrayTypeName
func (c *Catalog) moveArrayTypeName(t *BuiltinType, typeName string, nsOID uint32) (bool, error) {
	if !t.IsDefined {
		return true, nil
	}
	if !c.isImplicitArray(t) {
		return false, nil
	}
	newName, err := c.makeArrayTypeName(typeName, nsOID)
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
//
// pg: src/backend/catalog/pg_type.c — RenameTypeInternal
func (c *Catalog) renameTypeInternal(t *BuiltinType, newName string) error {
	ns := t.Namespace
	arrayOID := t.Array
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
	c.renameTypeEntry(t, newName)
	if at := c.typeByOID[arrayOID]; at != nil && arrayOID != 0 && (old == nil || at.OID != old.OID) {
		arrayName, err := c.makeArrayTypeName(newName, ns)
		if err != nil {
			return err
		}
		return c.renameTypeInternal(at, arrayName)
	}
	return nil
}

// renameTypeEntry renames type t within its namespace, copying a built-in
// type first so that no other catalog sees the change.
func (c *Catalog) renameTypeEntry(t *BuiltinType, newName string) *BuiltinType {
	t = c.ownType(t)
	delete(c.typeByName, typeKey{ns: t.Namespace, name: t.TypeName})
	t.TypeName = newName
	c.typeByName[typeKey{ns: t.Namespace, name: newName}] = t
	return t
}
