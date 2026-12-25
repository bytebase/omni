package catalog

import (
	"reflect"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// cloneExpr copies an expression tree node by node, so a rewrite of the copy
// leaves alone the tree a statement, a table and the tables copied from it
// share. Every pointer, slice, map and interface the tree holds is copied
// anew; a node two parents share stays shared in the copy.
func cloneExpr(expr nodes.ExprNode) nodes.ExprNode {
	if expr == nil {
		return nil
	}
	copied := cloneValue(reflect.ValueOf(expr), map[clonedPointer]reflect.Value{})
	return copied.Interface().(nodes.ExprNode)
}

// clonedPointer keys a copied pointer by its type as well as its address: a
// pointer to a struct and one to its first field share an address.
type clonedPointer struct {
	addr uintptr
	typ  reflect.Type
}

func cloneValue(v reflect.Value, seen map[clonedPointer]reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		key := clonedPointer{v.Pointer(), v.Type()}
		if c, ok := seen[key]; ok {
			return c
		}
		c := reflect.New(v.Elem().Type())
		seen[key] = c
		c.Elem().Set(cloneValue(v.Elem(), seen))
		return c
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		c := reflect.New(v.Type()).Elem()
		c.Set(cloneValue(v.Elem(), seen))
		return c
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		c := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			c.Index(i).Set(cloneValue(v.Index(i), seen))
		}
		return c
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		c := reflect.MakeMapWithSize(v.Type(), v.Len())
		for it := v.MapRange(); it.Next(); {
			c.SetMapIndex(it.Key(), cloneValue(it.Value(), seen))
		}
		return c
	case reflect.Struct:
		c := reflect.New(v.Type()).Elem()
		c.Set(v)
		for i := range c.NumField() {
			if f := c.Field(i); f.CanSet() {
				f.Set(cloneValue(v.Field(i), seen))
			}
		}
		return c
	case reflect.Array:
		c := reflect.New(v.Type()).Elem()
		for i := range v.Len() {
			c.Index(i).Set(cloneValue(v.Index(i), seen))
		}
		return c
	}
	return v
}
