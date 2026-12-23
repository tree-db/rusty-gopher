package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A request to encode may recover only Go panic payloads from the real
// Preview call cone. Inventory every native call, index and callback before
// accepting any app process/Writer phase. Unknown cases fail closed.
func planClosedEncoderGoPanicDomain(p *Package, owners *closedEncoderWriterPlan,
	preview *encoderPreviewPlan) *closedEncoderGoPanicDomain {
	if p == nil || p.Info == nil || p.Type == nil || owners == nil || preview == nil || preview.encode == nil {
		return nil
	}
	info := p.Info
	root, _ := ast.Unparen(preview.encode.Fun).(*ast.SelectorExpr)
	if root == nil {
		return nil
	}
	initial := info.Selections[root]
	if initial == nil || initial.Kind() != types.MethodVal {
		return nil
	}
	launch, _ := initial.Obj().(*types.Func)
	if launch == nil {
		return nil
	}
	funcs := make(map[*types.Func]*ast.FuncDecl)
	for _, f := range p.Files {
		for _, d := range f.Decls {
			decl, _ := d.(*ast.FuncDecl)
			if decl == nil || decl.Recv == nil || decl.Body == nil {
				continue
			}
			m, _ := info.Defs[decl.Name].(*types.Func)
			if m == nil {
				return nil
			}
			sig, _ := m.Type().(*types.Signature)
			if sig != nil && sig.Recv() != nil && encoderOwnedPtr(sig.Recv().Type(), owners.owner) {
				funcs[m] = decl
			}
		}
	}
	if funcs[launch] == nil {
		return nil
	}
	plan := &closedEncoderGoPanicDomain{
		owners: owners, preview: preview, required: make(map[ast.Node]closedEncoderEdgeKind),
		confirmed: make(map[ast.Node]closedEncoderEdgeKind),
	}
	for marker := range preview.stop {
		// Already matched the actual copy/store, offset update, equality
		// and the exact private empty-struct stop before reaching here.
		plan.required[marker], plan.confirmed[marker] = encoderEdgeNative, encoderEdgeNative
	}
	seen := make(map[*types.Func]bool)
	matchedWriters := make(map[*ast.CallExpr]bool)
	queue := []*types.Func{launch}
	for len(queue) > 0 {
		fn := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if seen[fn] {
			continue
		}
		seen[fn] = true
		body := funcs[fn].Body
		parents := parentNodes(body)
		stringWindows := encoderStringCursorWindows(p, fn, body)
		if s := proveClosedEncoderMapSnapshot(p, fn, body); s != nil {
			if plan.mapSnapshot != nil {
				return nil
			}
			plan.mapSnapshot = s
		}
		for q := range ast.Preorder(body) {
			switch n := q.(type) {
			case *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt:
				return nil
			case *ast.UnaryExpr:
				if n.Op == token.ARROW {
					return nil
				}
			case *ast.StarExpr:
				if !info.Types[n].IsType() {
					plan.required[n] = encoderEdgeNil
				}
			case *ast.TypeAssertExpr:
				if n.Type != nil && !info.Types[n].HasOk() {
					plan.required[n] = encoderEdgeNative
				}
			case *ast.BinaryExpr:
				if n.Op == token.QUO || n.Op == token.REM || n.Op == token.SHL || n.Op == token.SHR {
					t := info.TypeOf(n.Y)
					if t == nil {
						return nil
					}
					if b, _ := types.Unalias(t).Underlying().(*types.Basic); b != nil && b.Info()&types.IsInteger != 0 {
						tv := info.Types[n.Y].Value
						if tv == nil || tv.Kind() != constant.Int || constant.Sign(tv) < 0 ||
							(n.Op == token.QUO || n.Op == token.REM) && constant.Sign(tv) == 0 {
							plan.required[n] = encoderEdgeNative
						}
					}
				}
			case *ast.IndexExpr:
				plan.required[n] = encoderEdgeBounds
				if stringWindows[n] || safeEncoderConstantIndex(info, n) {
					plan.confirmed[n] = encoderEdgeBounds
				}
			case *ast.SliceExpr:
				plan.required[n] = encoderEdgeBounds
				if stringWindows[n] {
					plan.confirmed[n] = encoderEdgeBounds
				}
				s := info.TypeOf(n.X)
				if !n.Slice3 && n.Low == nil && n.Max == nil && n.High != nil && s != nil &&
					info.Types[n.High].Value != nil && info.Types[n.High].Value.Kind() == constant.Int &&
					constant.Sign(info.Types[n.High].Value) == 0 {
					f, _ := ast.Unparen(n.X).(*ast.SelectorExpr)
					if f != nil {
						field := info.Selections[f]
						// The construction proof admitted only fresh
						// addressed owners, never a nil encoder ptr.
						if field != nil && field.Kind() == types.FieldVal && field.Obj() == owners.scratch &&
							encoderOwnedPtr(info.TypeOf(f.X), owners.owner) {
							plan.confirmed[n] = encoderEdgeBounds
						}
					}
				}
			case *ast.AssignStmt:
				for _, x := range n.Lhs {
					i, _ := ast.Unparen(x).(*ast.IndexExpr)
					if i == nil || info.TypeOf(i.X) == nil {
						continue
					}
					if _, m := info.TypeOf(i.X).Underlying().(*types.Map); m {
						plan.required[n] = encoderEdgeNative
					}
				}
			case *ast.CallExpr:
				if site := owners.calls[n]; site.method != nil {
					matchedWriters[n] = true
					continue
				}
				if info.Types[n.Fun].IsType() {
					continue
				}
				if id, _ := ast.Unparen(n.Fun).(*ast.Ident); id != nil {
					if built, _ := info.Uses[id].(*types.Builtin); built != nil {
						switch built.Name() {
						case "len", "cap", "min", "max":
							continue
						case "panic":
							status := encoderDefaultPanic(p, n, parents)
							if status == nil || plan.fallback != nil {
								return nil
							}
							plan.fallback, plan.statusSlot = n, status
							plan.required[n] = encoderEdgeExplicitDiagnostic
							continue
						}
						plan.required[n] = encoderEdgeNative
						continue
					}
					plan.required[n] = encoderEdgeCallback
					continue
				}
				sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
				if sel == nil {
					plan.required[n] = encoderEdgeCallback
					continue
				}
				selection := info.Selections[sel]
				var m *types.Func
				if selection != nil {
					m, _ = selection.Obj().(*types.Func)
				} else {
					m, _ = info.Uses[sel.Sel].(*types.Func)
				}
				if funcs[m] != nil && selection != nil && selection.Kind() == types.MethodVal {
					queue = append(queue, m)
					continue
				}
				if m != nil && m.Pkg() != nil {
					switch m.Pkg().Path() + "." + m.Name() {
					case "math.IsNaN", "math.Abs", "unicode/utf8.DecodeRuneInString":
						if selection == nil && exactEncoderForeignFunc(info, n, m.Pkg().Path(), m.Name()) == m {
							// These exact total scalar routines never
							// invoke a custom method or throw Go panic.
							continue
						}
					case "strconv.AppendInt", "strconv.AppendFloat", "math/big.Append", "fmt.Sprintf":
						plan.required[n] = encoderEdgeNative
						continue
					}
				}
				plan.required[n] = encoderEdgeCallback
			}
		}
	}
	if plan.fallback == nil || len(matchedWriters) != len(owners.calls) {
		return nil
	}
	return plan
}

func exactEncoderForeignFunc(info *types.Info, call *ast.CallExpr, path, name string) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil {
		return nil
	}
	base, _ := ast.Unparen(s.X).(*ast.Ident)
	if base == nil {
		return nil
	}
	pkg, _ := info.Uses[base].(*types.PkgName)
	f, _ := info.Uses[s.Sel].(*types.Func)
	if pkg == nil || f == nil || f.Pkg() == nil || f.Pkg() != pkg.Imported() || f.Pkg().Path() != path ||
		f.Pkg().Scope().Lookup(name) != f {
		return nil
	}
	return f
}

func encoderDefaultPanic(p *Package, n *ast.CallExpr, parents map[ast.Node]ast.Node) *types.Var {
	if len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return nil
	}
	info := p.Info
	format := previewCall(n.Args[0])
	if format == nil || len(format.Args) != 2 || exactEncoderForeignFunc(info, format, "fmt", "Sprintf") == nil {
		return nil
	}
	lit := info.Types[format.Args[0]].Value
	if lit == nil || lit.Kind() != constant.String || !checkedEncoderPanicFormat(constant.StringVal(lit)) {
		return nil
	}
	status, _ := previewID(info, format.Args[1], false).(*types.Var)
	stmt, _ := parents[fixtureOuter(n, parents)].(*ast.ExprStmt)
	if status == nil || stmt == nil {
		return nil
	}
	arm, _ := parents[stmt].(*ast.CaseClause)
	if arm == nil || len(arm.List) != 0 || len(arm.Body) != 1 || info.Implicits[arm] != status {
		return nil
	}
	arms, _ := parents[arm].(*ast.BlockStmt)
	if arms == nil {
		return nil
	}
	typ, _ := parents[arms].(*ast.TypeSwitchStmt)
	if typ == nil || typ.Body != arms {
		return nil
	}
	return status
}

func checkedEncoderPanicFormat(f string) bool {
	typ, value := 0, 0
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		if i+1 < len(f) && f[i+1] == '%' {
			i++
			continue
		}
		if i+5 > len(f) {
			return false
		}
		switch f[i : i+5] {
		case "%[1]T":
			typ++
		case "%[1]v":
			value++
		default:
			return false
		}
		i += 4
	}
	return typ == 1 && value == 1
}

func safeEncoderConstantIndex(info *types.Info, n *ast.IndexExpr) bool {
	raw := info.Types[n.X].Value
	if raw == nil || raw.Kind() != constant.String {
		return false
	}
	size := uint64(len(constant.StringVal(raw)))
	if v := info.Types[n.Index].Value; v != nil && v.Kind() == constant.Int {
		i, ok := constant.Uint64Val(v)
		return ok && i < size
	}
	x, _ := ast.Unparen(n.Index).(*ast.BinaryExpr)
	if x == nil || !types.Identical(info.TypeOf(x.X), types.Typ[types.Byte]) {
		return false
	}
	v := info.Types[x.Y].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	k, ok := constant.Uint64Val(v)
	if !ok {
		return false
	}
	switch x.Op {
	case token.AND:
		return k < size
	case token.SHR:
		return 255>>k < size
	default:
		return false
	}
}
