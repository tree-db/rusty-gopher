package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// The lowered zero value local already has a single addressable byte buffer.
// Permit its implicit Bytes call only at typed immediate test consumers,
// selecting the existing live-view buffer runtime instead of a snapshot.
func (c *Compiler) collectLocalTestBufferContents() {
	if c.heapClasses == "" || c.pkgs["bytes"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
				continue
			}
			for _, item := range file.Decls {
				f, ok := item.(*ast.FuncDecl)
				if !ok || f.Body == nil || !looksLikeGoTest(f.Name.Name, "Test") ||
					!testingParam(p, f, "T") || !goTestSyntax(f, "T") {
					continue
				}
				sig := p.Info.Defs[f.Name].Type().(*types.Signature)
				up := parentNodes(f.Body)
				locals := map[*types.Var]bool{}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					switch n := n.(type) {
					case *ast.DeclStmt:
						d, _ := n.Decl.(*ast.GenDecl)
						if d == nil || d.Tok != token.VAR {
							break
						}
						for _, x := range d.Specs {
							v := x.(*ast.ValueSpec)
							if v.Type != nil && len(v.Values) == 0 && e.byteBufferValue(p.Info.TypeOf(v.Type)) {
								for _, id := range v.Names {
									if obj, _ := p.Info.Defs[id].(*types.Var); obj != nil && id.Name != "_" {
										locals[obj] = true
									}
								}
							}
						}
					case *ast.CallExpr:
						if len(n.Args) != 0 || n.Ellipsis.IsValid() {
							break
						}
						s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
						if s == nil || s.Sel.Name != "Bytes" {
							break
						}
						id, _ := ast.Unparen(s.X).(*ast.Ident)
						v, _ := p.Info.Uses[id].(*types.Var)
						sel := p.Info.Selections[s]
						if !locals[v] || sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 ||
							sel.Obj().Pkg() == nil || sel.Obj().Pkg().Path() != "bytes" || !e.byteBufferValue(sel.Recv()) {
							break
						}
						arg := fixtureOuter(n, up)
						consumer, ok := up[arg].(*ast.CallExpr)
						if !ok {
							break
						}
						equal := e.localTestBufferEqual(consumer, arg)
						if !equal && !e.localTestBufferFormat(consumer, arg, sig.Params().At(0)) {
							break
						}
						if c.localTestBufferReads == nil {
							c.localTestBufferReads = map[*ast.CallExpr]bool{}
							c.localTestBufferEquals = map[*ast.CallExpr]bool{}
						}
						c.localTestBufferReads[n] = true
						c.usesByteBufferViews = true
						if equal {
							c.localTestBufferEquals[consumer] = true
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) localTestBufferEqual(n *ast.CallExpr, arg ast.Expr) bool {
	if n.Ellipsis.IsValid() || len(n.Args) != 2 {
		return false
	}
	fn := e.c.standardBytesFunc(e.p, n)
	if fn == nil || fn.Name() != "Equal" || fn.Pkg().Scope().Lookup("Equal") != fn {
		return false
	}
	for i, a := range n.Args {
		if a == arg {
			other := n.Args[1-i]
			_, id := ast.Unparen(other).(*ast.Ident)
			return id && exactFixtureBytes(e.p.Info.TypeOf(other))
		}
	}
	return false
}

func (e Emitter) localTestBufferFormat(n *ast.CallExpr, arg ast.Expr, test *types.Var) bool {
	if e.c.pkgs["testing"] != nil || n.Ellipsis.IsValid() || len(n.Args) < 2 {
		return false
	}
	info := e.p.Info
	host, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if host == nil {
		return false
	}
	id, _ := ast.Unparen(host.X).(*ast.Ident)
	sel := info.Selections[host]
	if info.Uses[id] != test || sel == nil || sel.Kind() != types.MethodVal ||
		!standardTestT(sel.Recv()) || sel.Obj().Pkg() == nil || sel.Obj().Pkg().Path() != "testing" ||
		(sel.Obj().Name() != "Errorf" && sel.Obj().Name() != "Fatalf") {
		return false
	}
	f := info.Types[n.Args[0]].Value
	if f == nil || f.Kind() != constant.String {
		return false
	}
	format := constant.StringVal(f)
	return e.localTestBufferFormatOperands(n, arg, format, false) ||
		e.localTestBufferFormatOperands(n, arg, format, true)
}

// The existing %s shape is unchanged. Bare %v renders an exact byte
// slice's live contents with the same native diagnostic. Its siblings
// may additionally read one plain field of a local value record; no
// pointer traversal, callbacks, or custom formatting hooks are added.
func (e Emitter) localTestBufferFormatOperands(n *ast.CallExpr, arg ast.Expr, format string, list bool) bool {
	info := e.p.Info
	pos, found := 1, false
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return false
		}
		if format[i] == '%' {
			continue
		}
		if pos == len(n.Args) {
			return false
		}
		x := n.Args[pos]
		pos++
		if x == arg {
			want := byte('s')
			if list {
				want = 'v'
			}
			if format[i] != want {
				return false
			}
			found = true
			continue
		}
		switch x := ast.Unparen(x).(type) {
		case *ast.Ident, *ast.BasicLit:
		case *ast.SelectorExpr:
			if !list || !e.localTestBufferPlainField(x) {
				return false
			}
		default:
			return false
		}
		ty := info.TypeOf(x)
		switch format[i] {
		case 'd':
			b, ok := types.Unalias(ty).(*types.Basic)
			if !ok || b.Info()&types.IsInteger == 0 {
				return false
			}
		case 's':
			b, ok := types.Unalias(ty).(*types.Basic)
			if !(ok && b.Info()&types.IsString != 0 || exactFixtureBytes(ty)) {
				return false
			}
		case 'q', 'v':
			if !list || !types.Identical(types.Default(ty), types.Typ[types.String]) && !exactFixtureBytes(ty) {
				return false
			}
		default:
			return false
		}
	}
	return found && pos == len(n.Args)
}

func (e Emitter) localTestBufferPlainField(x *ast.SelectorExpr) bool {
	m := e.p.Info.Selections[x]
	if m == nil || m.Kind() != types.FieldVal || m.Indirect() || len(m.Index()) != 1 {
		return false
	}
	id, ok := ast.Unparen(x.X).(*ast.Ident)
	if !ok {
		return false
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() {
		return false
	}
	_, value := v.Type().Underlying().(*types.Struct)
	return value
}
