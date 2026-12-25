package catalog

import "fmt"

// OPAQUEOID is the OID of opaque, the pseudo-type PostgreSQL 12 still has
// for a function written before 7.3 that a type's I/O, a trigger or a
// language handler calls: what calls it then gives it its proper type.
const OPAQUEOID uint32 = 2282

// opaqueType is pg_type's opaque row on PostgreSQL 12.
//
// pg: src/include/catalog/pg_type.dat:550 (REL_12_22)
var opaqueType = BuiltinType{OID: OPAQUEOID, TypeName: "opaque", Namespace: PGCatalogNamespace, Len: 4, ByVal: true, Type: 'p',
	Category: 'P', IsDefined: true, Delim: ',', Align: 'i', Storage: 'p', TypeMod: -1}

// setOpaqueType adds opaque to the catalog's types when its release has it,
// and takes it out when not.
func (c *Catalog) setOpaqueType() {
	if c.typeByOID == nil {
		return
	}
	key := typeKey{ns: PGCatalogNamespace, name: opaqueType.TypeName}
	if c.release.opaquePseudoType {
		c.typeByOID[OPAQUEOID] = &opaqueType
		c.typeByName[key] = &opaqueType
		return
	}
	if c.typeByOID[OPAQUEOID] == &opaqueType {
		delete(c.typeByOID, OPAQUEOID)
		delete(c.typeByName, key)
	}
}

// retypeOpaqueResult returns what gives a function that returns opaque
// the result type what calls it needs, with the warning PostgreSQL 12
// gives, or nil for one that returns another type. The statement runs it
// once nothing it does is refused.
//
// pg: src/backend/commands/functioncmds.c — SetFunctionReturnType (REL_12_22)
func (c *Catalog) retypeOpaqueResult(proc *BuiltinProc, name string, to uint32) func() {
	if proc == nil || proc.RetType != OPAQUEOID {
		return nil
	}
	return func() {
		c.addWarning(CodeWarning, fmt.Sprintf("changing return type of function %s from %s to %s", name, "opaque", c.FormatType(to, -1)))
		proc.RetType = to
		if up := c.userProcs[proc.OID]; up != nil {
			up.RetType = to
		}
		c.recordRetypedDependency(proc, to)
	}
}

// recordRetypedDependency records that a retyped function depends on its
// new type, as the function's types are recorded: opaque is pinned, so no
// entry on it goes.
//
// pg: src/backend/commands/functioncmds.c — SetFunctionReturnType, SetFunctionArgType (REL_12_22)
func (c *Catalog) recordRetypedDependency(proc *BuiltinProc, to uint32) {
	if to >= FirstNormalObjectId {
		c.recordDependency('f', proc.OID, 0, 't', to, 0, DepNormal)
	}
}

// opaqueRetypes are the changes CREATE TYPE makes to functions of opaque
// once it can no longer be refused, and the functions whose first argument
// they retype, which a later lookup of the statement no longer finds taking
// opaque, as PostgreSQL 12, which retypes each as it finds it, does not.
type opaqueRetypes struct {
	fns  []func()
	args map[*BuiltinProc]bool
}

// argument stages the retype of proc's first argument, opaque, to to.
func (r *opaqueRetypes) argument(c *Catalog, proc *BuiltinProc, name, shown string, to uint32) {
	r.fns = append(r.fns, c.retypeOpaqueArgument(proc, name, shown, to))
	r.args[proc] = true
}

// retypeOpaqueArgument returns what gives a function's first argument,
// opaque, the type what calls it needs, with the warning PostgreSQL 12
// gives. The statement runs it once nothing it does is refused.
//
// pg: src/backend/commands/functioncmds.c — SetFunctionArgType (REL_12_22)
func (c *Catalog) retypeOpaqueArgument(proc *BuiltinProc, name, shown string, to uint32) func() {
	return func() {
		c.addWarning(CodeWarning, fmt.Sprintf("changing argument type of function %s from \"opaque\" to %s", name, shown))
		retype := func(types []uint32) []uint32 {
			if len(types) == 0 || types[0] != OPAQUEOID {
				return types
			}
			return append([]uint32{to}, types[1:]...)
		}
		proc.ArgTypes = retype(proc.ArgTypes)
		proc.AllArgTypes = retype(proc.AllArgTypes)
		if up := c.userProcs[proc.OID]; up != nil {
			up.ArgTypes = retype(up.ArgTypes)
			up.AllArgTypes = retype(up.AllArgTypes)
		}
		c.recordRetypedDependency(proc, to)
	}
}

// makeShellType makes the shell type name in schema.
//
// pg: src/backend/catalog/pg_type.c — TypeShellMake
func (c *Catalog) makeShellType(schema *Schema, name string) *BuiltinType {
	shellOID := c.oidGen.Next()
	shellType := &BuiltinType{
		OID:       shellOID,
		TypeName:  name,
		Namespace: schema.OID,
		Len:       4,
		ByVal:     true,
		Type:      'p', // pseudo until fully defined
		Category:  'P', // TYPCATEGORY_PSEUDOTYPE
		IsDefined: false,
		Delim:     ',',
		Align:     'i',
		Storage:   'p',
		TypeMod:   -1,
	}
	c.typeByOID[shellOID] = shellType
	c.typeByName[typeKey{ns: schema.OID, name: name}] = shellType
	c.recordTypeOwner(shellOID)
	return shellType
}

// dropMadeShellType takes back a shell type a refused statement made.
func (c *Catalog) dropMadeShellType(schema *Schema, shell *BuiltinType) {
	if c.typeByOID[shell.OID] != shell {
		return
	}
	delete(c.typeByOID, shell.OID)
	delete(c.typeByName, typeKey{ns: schema.OID, name: shell.TypeName})
	delete(c.typeOwners, shell.OID)
}
