package catalog

import (
	"maps"
	"slices"
)

// Clone creates a deep copy of the Catalog.
//
// Builtin immutable data (casts, operators, builtin procs, builtin types) is shared
// by reference. All user-created objects are deep-copied so modifications to the
// clone do not affect the original, and vice versa.
func (c *Catalog) Clone() *Catalog {
	clone := &Catalog{
		version: c.version,
		release: c.release,
		oidGen:  &OIDGenerator{next: c.oidGen.next},
	}

	// --- Shared builtin indexes (immutable, pointer-safe) ---
	clone.operByOID = make(map[uint32]*BuiltinOperator, len(c.operByOID))
	clone.operByKey = make(map[operKey][]*BuiltinOperator, len(c.operByKey))
	opClones := make(map[uint32]*BuiltinOperator, len(c.operByOID))
	for oid, op := range c.operByOID {
		if oid < FirstNormalObjectId {
			clone.operByOID[oid] = op // builtin: share pointer
			opClones[oid] = op
			continue
		}
		copied := *op
		clone.operByOID[oid] = &copied
		opClones[oid] = &copied
	}
	for key, ops := range c.operByKey {
		list := make([]*BuiltinOperator, 0, len(ops))
		for _, op := range ops {
			if copied := opClones[op.OID]; copied != nil {
				list = append(list, copied)
			}
		}
		if len(list) > 0 {
			clone.operByKey[key] = list
		}
	}

	// Procs: start from builtin, user procs added below.
	clone.procByOID = make(map[uint32]*BuiltinProc, len(c.procByOID))
	for oid, p := range c.procByOID {
		if oid < FirstNormalObjectId {
			clone.procByOID[oid] = p // builtin: share pointer
		}
		// user procs handled after userProcs deep copy
	}

	// --- Types: builtin shared, user deep-copied ---
	clone.typeByOID = make(map[uint32]*BuiltinType, len(c.typeByOID))
	clone.typeByName = make(map[typeKey]*BuiltinType, len(c.typeByName))
	for oid, t := range c.typeByOID {
		if oid < FirstNormalObjectId {
			clone.typeByOID[oid] = t // builtin: share pointer
			clone.typeByName[typeKey{ns: t.Namespace, name: t.TypeName}] = t
		} else {
			ct := *t // deep copy struct
			clone.typeByOID[oid] = &ct
			clone.typeByName[typeKey{ns: ct.Namespace, name: ct.TypeName}] = &ct
		}
	}

	// --- Schemas: deep copy ---
	clone.schemas = make(map[uint32]*Schema, len(c.schemas))
	clone.schemaByName = make(map[string]*Schema, len(c.schemaByName))
	for oid, s := range c.schemas {
		var collations map[string]*UserCollation
		if len(s.Collations) > 0 {
			collations = make(map[string]*UserCollation, len(s.Collations))
			for k, v := range s.Collations {
				if v != nil {
					cp := *v
					collations[k] = &cp
				}
			}
		}
		cs := &Schema{
			OID:        s.OID,
			Name:       s.Name,
			Owner:      s.Owner,
			OwnerName:  s.OwnerName,
			Relations:  make(map[string]*Relation, len(s.Relations)),
			Indexes:    make(map[string]*Index, len(s.Indexes)),
			Sequences:  make(map[string]*Sequence, len(s.Sequences)),
			Collations: collations,
		}
		clone.schemas[oid] = cs
		clone.schemaByName[s.Name] = cs
	}

	// --- Relations: deep copy + fix Schema pointer ---
	clone.relationByOID = make(map[uint32]*Relation, len(c.relationByOID))
	clone.rules = make(map[uint32]*Rule, len(c.rules))
	for oid, r := range c.relationByOID {
		cr := *r // shallow copy struct
		// Deep copy slices.
		if r.Columns != nil {
			cr.Columns = make([]*Column, len(r.Columns))
			for i, col := range r.Columns {
				cc := *col
				cc.ForeignOptions = slices.Clone(col.ForeignOptions)
				cr.Columns[i] = &cc
			}
		}
		if r.colByName != nil {
			cr.colByName = make(map[string]int, len(r.colByName))
			for k, v := range r.colByName {
				cr.colByName[k] = v
			}
		}
		if r.Rules != nil {
			cr.Rules = make(map[string]*Rule, len(r.Rules))
			for k, v := range r.Rules {
				if v == nil {
					continue
				}
				rc := *v
				cr.Rules[k] = &rc
				if rc.OID != 0 {
					clone.rules[rc.OID] = &rc
				}
			}
		}
		if r.InhParents != nil {
			cr.InhParents = make([]uint32, len(r.InhParents))
			copy(cr.InhParents, r.InhParents)
		}
		// PartitionInfo: deep copy if non-nil.
		if r.PartitionInfo != nil {
			pi := *r.PartitionInfo
			if r.PartitionInfo.KeyAttNums != nil {
				pi.KeyAttNums = make([]int16, len(r.PartitionInfo.KeyAttNums))
				copy(pi.KeyAttNums, r.PartitionInfo.KeyAttNums)
			}
			pi.KeyExprs = slices.Clone(r.PartitionInfo.KeyExprs)
			cr.PartitionInfo = &pi
		}
		// PartitionBound: deep copy if non-nil.
		if r.PartitionBound != nil {
			pb := *r.PartitionBound
			pb.ListValues = slices.Clone(r.PartitionBound.ListValues)
			pb.ListKeywords = slices.Clone(r.PartitionBound.ListKeywords)
			pb.LowerBound = slices.Clone(r.PartitionBound.LowerBound)
			pb.LowerKeywords = slices.Clone(r.PartitionBound.LowerKeywords)
			pb.UpperBound = slices.Clone(r.PartitionBound.UpperBound)
			pb.UpperKeywords = slices.Clone(r.PartitionBound.UpperKeywords)
			cr.PartitionBound = &pb
		}
		cr.ForeignOptions = slices.Clone(r.ForeignOptions)
		cr.Options = slices.Clone(r.Options)
		// AnalyzedQuery: shallow copy (shared, not mutated by dry-run).
		// Fix Schema pointer.
		cr.Schema = clone.schemas[r.Schema.OID]
		clone.relationByOID[oid] = &cr
		// Register in schema.
		cr.Schema.Relations[cr.Name] = &cr
	}

	// --- Constraints: deep copy + rebuild consByRel ---
	clone.constraints = make(map[uint32]*Constraint, len(c.constraints))
	for oid, con := range c.constraints {
		cc := *con
		if con.Columns != nil {
			cc.Columns = make([]int16, len(con.Columns))
			copy(cc.Columns, con.Columns)
		}
		cc.IncludeColumns = slices.Clone(con.IncludeColumns)
		if con.FColumns != nil {
			cc.FColumns = make([]int16, len(con.FColumns))
			copy(cc.FColumns, con.FColumns)
		}
		if con.ExclOps != nil {
			cc.ExclOps = make([]string, len(con.ExclOps))
			copy(cc.ExclOps, con.ExclOps)
		}
		cc.ExclOpSchemas = slices.Clone(con.ExclOpSchemas)
		if con.PFEqOp != nil {
			cc.PFEqOp = make([]uint32, len(con.PFEqOp))
			copy(cc.PFEqOp, con.PFEqOp)
		}
		if con.PPEqOp != nil {
			cc.PPEqOp = make([]uint32, len(con.PPEqOp))
			copy(cc.PPEqOp, con.PPEqOp)
		}
		if con.FFEqOp != nil {
			cc.FFEqOp = make([]uint32, len(con.FFEqOp))
			copy(cc.FFEqOp, con.FFEqOp)
		}
		if con.FKDelSetCols != nil {
			cc.FKDelSetCols = make([]int16, len(con.FKDelSetCols))
			copy(cc.FKDelSetCols, con.FKDelSetCols)
		}
		clone.constraints[oid] = &cc
	}
	clone.consByRel = cloneOrderedIndex(c.consByRel, clone.constraints, func(con *Constraint) uint32 { return con.OID })
	clone.consByName = cloneOrderedIndex(c.consByName, clone.constraints, func(con *Constraint) uint32 { return con.OID })

	// --- Indexes: deep copy + fix Schema pointer + rebuild indexesByRel ---
	clone.indexes = make(map[uint32]*Index, len(c.indexes))
	for oid, idx := range c.indexes {
		ci := *idx
		if idx.Columns != nil {
			ci.Columns = make([]int16, len(idx.Columns))
			copy(ci.Columns, idx.Columns)
		}
		if idx.IndOption != nil {
			ci.IndOption = make([]int16, len(idx.IndOption))
			copy(ci.IndOption, idx.IndOption)
		}
		if idx.Exprs != nil {
			ci.Exprs = make([]string, len(idx.Exprs))
			copy(ci.Exprs, idx.Exprs)
		}
		ci.OpClasses = slices.Clone(idx.OpClasses)
		ci.OpClassOptions = slices.Clone(idx.OpClassOptions)
		ci.Options = slices.Clone(idx.Options)
		ci.Collations = cloneStringSlices(idx.Collations)
		ci.UserCollationOIDs = slices.Clone(idx.UserCollationOIDs)
		ci.AnalyzedExprs = slices.Clone(idx.AnalyzedExprs)
		ci.AnalyzedWhere = idx.AnalyzedWhere
		ci.ColumnNames = slices.Clone(idx.ColumnNames)
		ci.Schema = clone.schemas[idx.Schema.OID]
		clone.indexes[oid] = &ci
		// Register in schema.
		ci.Schema.Indexes[ci.Name] = &ci
	}
	clone.indexesByRel = cloneOrderedIndex(c.indexesByRel, clone.indexes, func(idx *Index) uint32 { return idx.OID })

	// --- Sequences: deep copy + fix Schema pointer ---
	clone.sequenceByOID = make(map[uint32]*Sequence, len(c.sequenceByOID))
	for oid, seq := range c.sequenceByOID {
		cs := *seq
		cs.Schema = clone.schemas[seq.Schema.OID]
		clone.sequenceByOID[oid] = &cs
		// Register in schema.
		cs.Schema.Sequences[cs.Name] = &cs
	}

	// --- Enum types: deep copy ---
	clone.enumTypes = make(map[uint32]*EnumType, len(c.enumTypes))
	for oid, et := range c.enumTypes {
		ce := EnumType{
			TypeOID: et.TypeOID,
		}
		if et.Values != nil {
			ce.Values = make([]*EnumValue, len(et.Values))
			ce.labelMap = make(map[string]*EnumValue, len(et.Values))
			for i, v := range et.Values {
				cv := *v
				ce.Values[i] = &cv
				ce.labelMap[cv.Label] = &cv
			}
		}
		clone.enumTypes[oid] = &ce
	}

	// --- Domain types: deep copy ---
	clone.domainTypes = make(map[uint32]*DomainType, len(c.domainTypes))
	for oid, dt := range c.domainTypes {
		cd := *dt
		if dt.Constraints != nil {
			cd.Constraints = make([]*DomainConstraint, len(dt.Constraints))
			for i, dc := range dt.Constraints {
				cc := *dc
				cd.Constraints[i] = &cc
			}
		}
		if dt.notNullConstraints != nil {
			cd.notNullConstraints = make([]*DomainConstraint, len(dt.notNullConstraints))
			for i, dc := range dt.notNullConstraints {
				cc := *dc
				cd.notNullConstraints[i] = &cc
			}
		}
		clone.domainTypes[oid] = &cd
	}

	// --- Range types: deep copy (all value types) ---
	clone.rangeTypes = make(map[uint32]*RangeType, len(c.rangeTypes))
	for oid, rt := range c.rangeTypes {
		cr := *rt
		clone.rangeTypes[oid] = &cr
	}

	// --- User procs: deep copy + fix Schema pointer + register in procByOID/procByName ---
	clone.userProcs = make(map[uint32]*UserProc, len(c.userProcs))
	for oid, up := range c.userProcs {
		cup := *up
		if up.ArgTypes != nil {
			cup.ArgTypes = make([]uint32, len(up.ArgTypes))
			copy(cup.ArgTypes, up.ArgTypes)
		}
		if up.ArgNames != nil {
			cup.ArgNames = make([]string, len(up.ArgNames))
			copy(cup.ArgNames, up.ArgNames)
		}
		if up.ArgModes != nil {
			cup.ArgModes = make([]byte, len(up.ArgModes))
			copy(cup.ArgModes, up.ArgModes)
		}
		if up.AllArgTypes != nil {
			cup.AllArgTypes = make([]uint32, len(up.AllArgTypes))
			copy(cup.AllArgTypes, up.AllArgTypes)
		}
		if up.ArgDefaultTypes != nil {
			cup.ArgDefaultTypes = make([]uint32, len(up.ArgDefaultTypes))
			copy(cup.ArgDefaultTypes, up.ArgDefaultTypes)
		}
		cup.ArgDefaults = slices.Clone(up.ArgDefaults)
		cup.argDefaultExprs = slices.Clone(up.argDefaultExprs)
		cup.SetConfig = slices.Clone(up.SetConfig)
		cup.Schema = clone.schemas[up.Schema.OID]
		clone.userProcs[oid] = &cup

		// Also deep-copy the corresponding BuiltinProc entry.
		origBP := c.procByOID[oid]
		if origBP != nil {
			cbp := *origBP
			if origBP.ArgTypes != nil {
				cbp.ArgTypes = make([]uint32, len(origBP.ArgTypes))
				copy(cbp.ArgTypes, origBP.ArgTypes)
			}
			if origBP.ArgNames != nil {
				cbp.ArgNames = make([]string, len(origBP.ArgNames))
				copy(cbp.ArgNames, origBP.ArgNames)
			}
			if origBP.ArgModes != nil {
				cbp.ArgModes = make([]byte, len(origBP.ArgModes))
				copy(cbp.ArgModes, origBP.ArgModes)
			}
			if origBP.AllArgTypes != nil {
				cbp.AllArgTypes = make([]uint32, len(origBP.AllArgTypes))
				copy(cbp.AllArgTypes, origBP.AllArgTypes)
			}
			clone.procByOID[oid] = &cbp
		}
	}
	clone.procByName = cloneOrderedIndex(c.procByName, clone.procByOID, func(p *BuiltinProc) uint32 { return p.OID })

	// --- Triggers: deep copy + rebuild triggersByRel ---
	clone.triggers = make(map[uint32]*Trigger, len(c.triggers))
	for oid, trig := range c.triggers {
		ct := *trig
		if trig.Columns != nil {
			ct.Columns = make([]int16, len(trig.Columns))
			copy(ct.Columns, trig.Columns)
		}
		if trig.Args != nil {
			ct.Args = make([]string, len(trig.Args))
			copy(ct.Args, trig.Args)
		}
		clone.triggers[oid] = &ct
	}
	clone.triggersByRel = cloneOrderedIndex(c.triggersByRel, clone.triggers, func(t *Trigger) uint32 { return t.OID })

	// --- Event triggers: deep copy + rebuild name index ---
	clone.eventTriggers = make(map[uint32]*EventTrigger, len(c.eventTriggers))
	clone.eventTriggerByName = make(map[string]*EventTrigger, len(c.eventTriggerByName))
	for oid, evt := range c.eventTriggers {
		ce := *evt
		if evt.Tags != nil {
			ce.Tags = make([]string, len(evt.Tags))
			copy(ce.Tags, evt.Tags)
		}
		clone.eventTriggers[oid] = &ce
		clone.eventTriggerByName[ce.Name] = &ce
	}

	// --- Comments: copy map ---
	clone.comments = make(map[commentKey]string, len(c.comments))
	for k, v := range c.comments {
		clone.comments[k] = v
	}

	// --- Grants: copy slice, deep copy Columns ---
	if c.grants != nil {
		clone.grants = make([]Grant, len(c.grants))
		for i, g := range c.grants {
			clone.grants[i] = g
			if g.Columns != nil {
				clone.grants[i].Columns = make([]string, len(g.Columns))
				copy(clone.grants[i].Columns, g.Columns)
			}
		}
	}

	// --- Policies: deep copy + rebuild policiesByRel ---
	clone.policies = make(map[uint32]*Policy, len(c.policies))
	for oid, p := range c.policies {
		cp := *p
		if p.Roles != nil {
			cp.Roles = make([]string, len(p.Roles))
			copy(cp.Roles, p.Roles)
		}
		clone.policies[oid] = &cp
	}
	clone.policiesByRel = cloneOrderedIndex(c.policiesByRel, clone.policies, func(p *Policy) uint32 { return p.OID })

	// --- Inheritance entries: copy slice (value types) ---
	if c.inhEntries != nil {
		clone.inhEntries = make([]InhEntry, len(c.inhEntries))
		copy(clone.inhEntries, c.inhEntries)
	}

	// --- Dependencies: copy slice (value types) ---
	if c.deps != nil {
		clone.deps = make([]DepEntry, len(c.deps))
		copy(clone.deps, c.deps)
	}

	// --- Extensions: deep copy ---
	clone.extensions = make(map[uint32]*Extension, len(c.extensions))
	clone.extByName = make(map[string]*Extension, len(c.extByName))
	for oid, ext := range c.extensions {
		ce := *ext
		clone.extensions[oid] = &ce
		clone.extByName[ce.Name] = &ce
	}
	clone.extensionMembers = make(map[uint32]string, len(c.extensionMembers))
	for k, v := range c.extensionMembers {
		clone.extensionMembers[k] = v
	}
	clone.extensionMembershipMoved = maps.Clone(c.extensionMembershipMoved)
	clone.extensionComments = make(map[commentKey]string, len(c.extensionComments))
	for k, v := range c.extensionComments {
		clone.extensionComments[k] = v
	}

	// --- Access methods: share built-in, deep copy user-created ---
	clone.tablespaces = make(map[string]bool, len(c.tablespaces))
	for name, exists := range c.tablespaces {
		clone.tablespaces[name] = exists
	}
	clone.tablespaceOwners = make(map[string]string, len(c.tablespaceOwners))
	for name, owner := range c.tablespaceOwners {
		clone.tablespaceOwners[name] = owner
	}
	clone.databaseName = c.databaseName
	clone.databaseOwners = make(map[string]string, len(c.databaseOwners))
	for name, owner := range c.databaseOwners {
		clone.databaseOwners[name] = owner
	}
	clone.languages = make(map[string]*procLanguage, len(c.languages))
	for name, l := range c.languages {
		cl := *l
		clone.languages[name] = &cl
	}
	clone.plpgsqlRoutinesFree = c.plpgsqlRoutinesFree
	if c.nsObjs != nil {
		clone.nsObjs = c.nsObjs.clone()
	}
	clone.fdws = make(map[string]*ForeignDataWrapper, len(c.fdws))
	for name, fdw := range c.fdws {
		if fdw == nil {
			continue
		}
		cf := *fdw
		cf.Options = slices.Clone(fdw.Options)
		clone.fdws[name] = &cf
	}
	clone.foreignServers = make(map[string]*ForeignServer, len(c.foreignServers))
	for name, srv := range c.foreignServers {
		if srv == nil {
			continue
		}
		cs := *srv
		cs.Type = cloneStringPtr(srv.Type)
		cs.Version = cloneStringPtr(srv.Version)
		cs.Options = slices.Clone(srv.Options)
		clone.foreignServers[name] = &cs
	}
	clone.defaultTablespace = c.defaultTablespace
	clone.defaultTableAccessMethod = c.defaultTableAccessMethod
	clone.settingsUnfollowed = c.settingsUnfollowed
	clone.settingCode = c.settingCode
	clone.sessionSettings = make(map[string]string, len(c.sessionSettings))
	for k, v := range c.sessionSettings {
		clone.sessionSettings[k] = v
	}
	clone.snapshot = c.snapshot
	clone.installingSnapshot = c.installingSnapshot
	clone.snapshotShells = maps.Clone(c.snapshotShells)
	clone.roles = make(map[string]bool, len(c.roles))
	for name, exists := range c.roles {
		clone.roles[name] = exists
	}
	clone.nonSuperusers = maps.Clone(c.nonSuperusers)
	clone.typeOwners = make(map[uint32]string, len(c.typeOwners))
	for oid, owner := range c.typeOwners {
		clone.typeOwners[oid] = owner
	}
	clone.operatorOwners = make(map[uint32]string, len(c.operatorOwners))
	for oid, owner := range c.operatorOwners {
		clone.operatorOwners[oid] = owner
	}
	clone.operatorSchemas = make(map[uint32]uint32, len(c.operatorSchemas))
	for oid, ns := range c.operatorSchemas {
		clone.operatorSchemas[oid] = ns
	}
	clone.extensionCasts = make(map[castKey]string, len(c.extensionCasts))
	for key, ext := range c.extensionCasts {
		clone.extensionCasts[key] = ext
	}
	clone.castIndex = make(map[castKey]*BuiltinCast, len(c.castIndex))
	for key, cast := range c.castIndex {
		if key.source < FirstNormalObjectId && key.target < FirstNormalObjectId &&
			cast.Func < FirstNormalObjectId && c.extensionCasts[key] == "" {
			clone.castIndex[key] = cast // builtin: share pointer
			continue
		}
		copied := *cast
		clone.castIndex[key] = &copied
	}

	clone.accessMethods = make(map[uint32]*AccessMethod, len(c.accessMethods))
	clone.accessMethodByName = make(map[string]*AccessMethod, len(c.accessMethodByName))
	for oid, am := range c.accessMethods {
		if oid < FirstNormalObjectId {
			clone.accessMethods[oid] = am // built-in: share
			clone.accessMethodByName[am.Name] = am
		} else {
			ca := *am
			clone.accessMethods[oid] = &ca
			clone.accessMethodByName[ca.Name] = &ca
		}
	}

	// --- OpFamilies: deep copy ---
	if c.builtinFamilyMembers != nil {
		clone.builtinFamilyMembers = make(map[builtinFamilyKey][]OpFamilyMember, len(c.builtinFamilyMembers))
		for k, v := range c.builtinFamilyMembers {
			clone.builtinFamilyMembers[k] = slices.Clone(v)
		}
	}
	clone.opFamilies = make(map[uint32]*OpFamily, len(c.opFamilies))
	for oid, fam := range c.opFamilies {
		cf := *fam
		cf.Operators = maps.Clone(fam.Operators)
		cf.Members = slices.Clone(fam.Members)
		clone.opFamilies[oid] = &cf
	}

	// --- OpClasses: deep copy + rebuild opClassByKey ---
	clone.opClasses = make(map[uint32]*OpClass, len(c.opClasses))
	clone.opClassByKey = make(map[opClassKey]*OpClass, len(c.opClassByKey))
	for oid, opc := range c.opClasses {
		cc := *opc
		cc.Operators = maps.Clone(opc.Operators)
		clone.opClasses[oid] = &cc
		if cc.IsDefault {
			clone.opClassByKey[opClassKey{amOID: cc.AMOID, typeOID: cc.TypeOID}] = &cc
		}
	}

	// --- Search path: copy slice ---
	if c.searchPath != nil {
		clone.searchPath = make([]string, len(c.searchPath))
		copy(clone.searchPath, c.searchPath)
	}

	// Session state.
	clone.sessionUser = c.sessionUser
	clone.currentUser = c.currentUser
	if len(c.preparedStmts) > 0 {
		clone.preparedStmts = make(map[string]*preparedStmt, len(c.preparedStmts))
		for k, v := range c.preparedStmts {
			if v != nil {
				cp := *v
				cp.argTypes = slices.Clone(v.argTypes)
				clone.preparedStmts[k] = &cp
			}
		}
	}

	// Warnings: start clean (not copied from source).
	// clone.warnings is nil by default.

	return clone
}

// cloneOrderedIndex rebuilds a secondary index from the clone's objects in the
// source's slice order, which callers rely on as creation order.
func cloneOrderedIndex[K comparable, T any](src map[K][]*T, byOID map[uint32]*T, oid func(*T) uint32) map[K][]*T {
	out := make(map[K][]*T, len(src))
	for key, list := range src {
		var cloned []*T
		for _, obj := range list {
			if cp := byOID[oid(obj)]; cp != nil {
				cloned = append(cloned, cp)
			}
		}
		if len(cloned) > 0 {
			out[key] = cloned
		}
	}
	return out
}

// ownType returns t for the catalog to write: t itself for a type a
// statement made, and for a built-in type a copy that takes its place in
// typeByOID and typeByName. Every catalog in the process shares the
// built-in types, which New indexes from BuiltinTypes and Clone passes on
// by pointer, so a statement that renames or moves one, as a superuser may,
// changes only its own catalog's copy. A copy a catalog made is shared with
// its clones in turn, so a built-in type is copied at each write.
func (c *Catalog) ownType(t *BuiltinType) *BuiltinType {
	if t == nil || t.OID >= FirstNormalObjectId {
		return t
	}
	copied := *t
	c.typeByOID[t.OID] = &copied
	if key := (typeKey{ns: t.Namespace, name: t.TypeName}); c.typeByName[key] == t {
		c.typeByName[key] = &copied
	}
	return &copied
}
