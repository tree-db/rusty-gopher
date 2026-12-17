package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Only require the additional enclosing-operand guard for the newly
// admitted standard operations. Other unrelated programs keep their
// existing acceptance scope. This runs on checked Go selections, before
// emitting the runtime choice, including local implicit address taking.
func (e Emitter) needsBufferOrder(call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	// Fast skip for unrelated calls; the selected go/types object still
	// decides every actual classification below.
	switch sel.Sel.Name {
	case "IsSpace", "ReadFull", "ReadAll", "ReadUvarint":
		id, _ := ast.Unparen(sel.X).(*ast.Ident)
		pkg, _ := e.p.Info.Uses[id].(*types.PkgName)
		fn, _ := e.p.Info.Uses[sel.Sel].(*types.Func)
		if pkg == nil || fn == nil || fn.Pkg() != pkg.Imported() || e.c.pkgs[fn.Pkg().Path()] != nil {
			return false
		}
		switch fn.Pkg().Path() + "." + fn.Name() {
		case "unicode.IsSpace":
			return true
		case "io.ReadFull", "io.ReadAll", "encoding/binary.ReadUvarint":
			return e.c.addressedBufferOrder
		}
		return false
	case "NewBuffer":
		return e.checkedBufferConstructor(call) != nil &&
			(e.c.ownedBufferConsumes[call] != nil || e.emptyBufferCapacity(call.Args[0]) != nil)
	case "WriteTo", "WriteRune", "Len", "Reset", "Read", "ReadByte", "Write", "String":
		s := e.p.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return false
		}
		f, _ := s.Obj().(*types.Func)
		if f == nil || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] != nil {
			return false
		}
		if f.Pkg().Path() == "io" && e.c.addressedBufferOrder {
			switch e.readerKind(s.Recv()) {
			case streamReader:
				return f.Name() == "Read"
			case streamByteReader:
				return f.Name() == "ReadByte"
			case streamWriter:
				return f.Name() == "Write"
			}
		}
		if f.Pkg().Path() != "bytes" {
			return false
		}
		recv := f.Type().(*types.Signature).Recv()
		if recv == nil || e.readerKind(recv.Type()) != byteBuffer {
			return false
		}
		switch f.Name() {
		case "Read", "ReadByte", "Write", "String":
			// A direct value receiver became possible with zero
			// locals. If a graph also takes such a local's address,
			// its existing pointer methods may see that handle via a
			// rebinding, interface adapter, parameter, or return.
			if e.c.addressedBufferOrder {
				return true
			}
			id, _ := ast.Unparen(sel.X).(*ast.Ident)
			v, _ := e.p.Info.ObjectOf(id).(*types.Var)
			return v != nil && e.byteBufferValue(s.Recv())
		}
		return true
	}
	return false
}

// Match just the new addressable zero-local declarations. Once their addresses
// are used, do not guess which exact buffer/closed stream operands can receive
// them across aliases or calls. Constructor-only graphs retain the old scope.
func (c *Compiler) collectAddressedBufferOrder() {
	if c.pkgs["bytes"] != nil {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			var locals map[*types.Var]bool
			ast.Inspect(file, func(n ast.Node) bool {
				if c.addressedBufferOrder {
					return false
				}
				switch n := n.(type) {
				case *ast.DeclStmt:
					d, ok := n.Decl.(*ast.GenDecl)
					if !ok || d.Tok != token.VAR {
						break
					}
					for _, spec := range d.Specs {
						v := spec.(*ast.ValueSpec)
						if v.Type == nil || len(v.Values) != 0 || !e.byteBufferValue(p.Info.TypeOf(v.Type)) {
							continue
						}
						if locals == nil {
							locals = map[*types.Var]bool{}
						}
						for _, id := range v.Names {
							obj, _ := p.Info.Defs[id].(*types.Var)
							if obj != nil {
								locals[obj] = true
							}
						}
					}
				case *ast.UnaryExpr:
					if n.Op == token.AND {
						id, _ := ast.Unparen(n.X).(*ast.Ident)
						v, _ := p.Info.ObjectOf(id).(*types.Var)
						c.addressedBufferOrder = locals[v]
					}
				}
				return true
			})
			if c.addressedBufferOrder {
				return
			}
		}
	}
}
