package compiler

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
			return e.c.newBufferHandleOrder
		}
		return false
	case "NewBuffer":
		return e.checkedBufferConstructor(call) != nil &&
			(e.c.ownedBufferConsumes[call] != nil || e.emptyBufferCapacity(call.Args[0]) != nil)
	case "Seek":
		// A typed strings.Reader.Seek can intervene inside tuple forwarding.
		// Its method emitter fences its own operands, not surrounding calls.
		s := e.p.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return false
		}
		f, _ := s.Obj().(*types.Func)
		return e.exactStringReaderSeek(call, f)
	case "WriteTo", "WriteRune", "Len", "Reset", "Read", "ReadByte", "Write", "WriteByte", "String":
		s := e.p.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return false
		}
		f, _ := s.Obj().(*types.Func)
		if f == nil || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] != nil {
			return false
		}
		if f.Pkg().Path() == "io" && e.c.newBufferHandleOrder {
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
			// locals. Addressed locals and fresh owned constructors
			// can reach existing methods through rebinding, a closed
			// interface adapter, a parameter, or a return.
			if e.c.newBufferHandleOrder {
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

// Match only the new buffer handle origins. Once either is present, do not
// guess which exact buffer/closed stream operands can receive it across aliases
// or calls. Older constructors retain their scope when neither origin occurs.
func (c *Compiler) collectNewBufferHandleOrder() {
	if c.pkgs["bytes"] != nil {
		return
	}
	if len(c.ownedBufferConsumes) != 0 {
		c.newBufferHandleOrder = true
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			var locals map[*types.Var]bool
			var ownedFormatDestinations map[*ast.UnaryExpr]bool
			ast.Inspect(file, func(n ast.Node) bool {
				if c.newBufferHandleOrder {
					return false
				}
				switch n := n.(type) {
				case *ast.CallExpr:
					c.newBufferHandleOrder = e.checkedBufferConstructor(n) != nil &&
						e.emptyBufferCapacity(n.Args[0]) != nil
					// Exact Fprintf destinations use Diff's exclusive
					// write lowering, not an escaping shared handle.
					if len(n.Args) >= 2 {
						if fn := c.standardImportedFunc(p, n); fn != nil && fn.Pkg().Path() == "fmt" && fn.Name() == "Fprintf" {
							if arg, ok := ast.Unparen(n.Args[0]).(*ast.UnaryExpr); ok && arg.Op == token.AND {
								if ownedFormatDestinations == nil {
									ownedFormatDestinations = map[*ast.UnaryExpr]bool{}
								}
								ownedFormatDestinations[arg] = true
							}
						}
					}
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
					if n.Op == token.AND && !ownedFormatDestinations[n] {
						id, _ := ast.Unparen(n.X).(*ast.Ident)
						v, _ := p.Info.ObjectOf(id).(*types.Var)
						c.newBufferHandleOrder = locals[v]
					}
				}
				return true
			})
			if c.newBufferHandleOrder {
				return
			}
		}
	}
}
