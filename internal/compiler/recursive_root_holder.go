package compiler

import (
	"go/ast"
	"go/types"
)

// A holder is a plain local record with private strong pointers into one
// admitted same-type node graph. Its graph cannot point back to the holder:
// recursive node fields are same-type edges or closed scalar payloads.
// None of these roots changes how a recursive node itself is represented.
func (c *Compiler) collectRecursiveRootHolders() {
	if len(c.recursiveRecords) == 0 {
		return
	}
	c.recursiveRootHolders = make(map[*types.Named]map[*types.Var]bool)
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		scope := p.Type.Scope()
		for _, name := range scope.Names() {
			obj, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || obj.IsAlias() {
				continue
			}
			named, ok := obj.Type().(*types.Named)
			if !ok || named.TypeParams().Len() != 0 || c.recursiveRecords[named] != nil {
				continue
			}
			record, ok := named.Underlying().(*types.Struct)
			if !ok {
				continue
			}
			fields := make(map[*types.Var]bool)
			var arena *recursiveRecordShape
			valid := true
			for i := 0; i < record.NumFields(); i++ {
				f := record.Field(i)
				if f.Name() == "_" || f.Embedded() || record.Tag(i) != "" {
					valid = false
					break
				}
				if root := e.recursivePointer(f.Type()); root != nil {
					if f.Exported() || root.named.Obj().Pkg() != p.Type || arena != nil && arena != root {
						valid = false
						break
					}
					arena = root
					fields[f] = true
				} else if !genericScalar(types.Unalias(f.Type())) {
					valid = false
					break
				}
			}
			if valid && len(fields) != 0 {
				c.recursiveRootHolders[named] = fields
			}
		}
	}
}

func (e Emitter) recursiveRootHolder(t types.Type) bool {
	if t == nil || e.c == nil {
		return false
	}
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	n, _ := t.(*types.Named)
	return e.c.recursiveRootHolders[n] != nil
}

func (e Emitter) recursiveRootHolderField(t types.Type, node *ast.Field) bool {
	n, _ := types.Unalias(t).(*types.Named)
	fields := e.c.recursiveRootHolders[n]
	if len(fields) == 0 || len(node.Names) == 0 {
		return false
	}
	for _, id := range node.Names {
		f, _ := e.p.Info.Defs[id].(*types.Var)
		if !fields[f] {
			return false
		}
	}
	return true
}
