package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const jsonV1AnyErrorPullRust = "crate::go_json_v1_stream::AnyErrorPull"

type jsonV1OwnedPull struct {
	plan *jsonV1NumberedSource
	fn   *ast.FuncLit
	name *types.Var
}

func exactJSONV1PullSignature(t types.Type) bool {
	s, _ := types.Unalias(t).(*types.Signature)
	return s != nil && s.Recv() == nil && !s.Variadic() && s.Params().Len() == 0 && s.Results().Len() == 2 &&
		exactRecursiveEmptyInterface(s.Results().At(0).Type()) &&
		types.Identical(s.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}

// Recognize a live TeeReader over the only known, still unread stock
// StringReader. The buffer is an actual local zero bytes.Buffer, not a
// stand-in capture or a shadow copy. Certificate checks compile-time input
// validity only; Rust consumes the actual Reader/Tee on each call.
func jsonV1NumberedClosedTee(info *types.Info, body *ast.BlockStmt, at int, plan *jsonV1NumberedSource) bool {
	if plan == nil {
		return false
	}
	t, _ := ast.Unparen(plan.reader).(*ast.CallExpr)
	if jsonV1NumberedPackageCall(info, t, "io", "TeeReader") == nil || len(t.Args) != 2 {
		return false
	}
	base, _ := ast.Unparen(t.Args[0]).(*ast.Ident)
	dest, _ := ast.Unparen(t.Args[1]).(*ast.UnaryExpr)
	if base == nil || dest == nil || dest.Op != token.AND {
		return false
	}
	buf, _ := ast.Unparen(dest.X).(*ast.Ident)
	if buf == nil {
		return false
	}
	orig, _ := info.Uses[base].(*types.Var)
	sink, _ := info.Uses[buf].(*types.Var)
	if orig == nil || sink == nil {
		return false
	}
	n, _ := types.Unalias(sink.Type()).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "bytes" ||
		n.Obj().Pkg().Scope().Lookup("Buffer") != n.Obj() {
		return false
	}
	hasBuf, hasInput := false, false
	for _, stmt := range body.List[:at] {
		if v, _ := jsonV1Decl(stmt, token.VAR).(*ast.ValueSpec); v != nil &&
			len(v.Names) == 1 && len(v.Values) == 0 && info.Defs[v.Names[0]] == sink {
			hasBuf = true
		}
		id, r := jsonV1Define(stmt)
		if id == nil || info.Defs[id] != orig || jsonV1NumberedPackageCall(info, r, "strings", "NewReader") == nil ||
			len(r.Args) != 1 {
			continue
		}
		arg := info.Types[r.Args[0]].Value
		hasInput = arg != nil && arg.Kind() == constant.String && jsonV1NumberedProveInput(constant.StringVal(arg))
	}
	if !hasBuf || !hasInput {
		return false
	}
	intact := true
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == orig && id != base {
			intact = false
		}
		return intact
	})
	return intact
}

// The closure value may flow directly into a private field, or be called
// directly. More general escape is not covered. Its Go signature stays
// independent of E's any-bearing general function-value packet.
func planJSONV1OwnedPull(info *types.Info, f *ast.FuncDecl, plan *jsonV1NumberedSource) (
	map[*ast.FuncLit]*jsonV1OwnedPull, map[*types.Var]bool,
) {
	owned := make(map[*ast.FuncLit]*jsonV1OwnedPull)
	fields := make(map[*types.Var]bool)
	parents := parentNodes(f.Body)
	for fn := range plan.pullClosures {
		as, _ := parents[fixtureOuter(fn, parents)].(*ast.AssignStmt)
		if as == nil || len(as.Lhs) != 1 {
			return nil, nil
		}
		id, _ := ast.Unparen(as.Lhs[0]).(*ast.Ident)
		if id == nil {
			return nil, nil
		}
		v, _ := info.Defs[id].(*types.Var)
		if v == nil || !exactJSONV1PullSignature(v.Type()) {
			return nil, nil
		}
		ok, used := true, false
		ast.Inspect(f.Body, func(n ast.Node) bool {
			id, _ := n.(*ast.Ident)
			if !ok || id == nil || info.Uses[id] != v {
				return ok
			}
			used = true
			x := fixtureOuter(id, parents)
			switch par := parents[x].(type) {
			case *ast.CallExpr:
				ok = par.Fun == x && len(par.Args) == 0 && !par.Ellipsis.IsValid()
			case *ast.KeyValueExpr:
				key, _ := ast.Unparen(par.Key).(*ast.Ident)
				if par.Value != x || key == nil {
					ok = false
					return false
				}
				field, _ := info.Uses[key].(*types.Var)
				ok = field != nil && field.IsField() && !field.Exported() &&
					field.Pkg() == v.Pkg() && exactJSONV1PullSignature(field.Type())
				if ok {
					fields[field] = true
				}
			default:
				ok = false
			}
			return ok
		})
		if !ok || !used {
			return nil, nil
		}
		owned[fn] = &jsonV1OwnedPull{plan: plan, fn: fn, name: v}
	}
	return owned, fields
}

// Fields are a closed ABI only when every explicit initializer assigns a
// proven captured pull, and every field use directly calls it. No general
// func values, setters, addresses, or unrelated decoded contexts enter.
func validateJSONV1PullFields(p *Package, tracked map[*types.Var]bool, values map[*types.Var]bool) bool {
	if len(tracked) == 0 {
		return true
	}
	marks := 0
	ok := true
	for _, file := range p.Files {
		parents := parentNodes(file)
		ast.Inspect(file, func(n ast.Node) bool {
			if !ok {
				return false
			}
			switch q := n.(type) {
			case *ast.SelectorExpr:
				sel := p.Info.Selections[q]
				if sel == nil || sel.Kind() != types.FieldVal {
					return true
				}
				field, _ := sel.Obj().(*types.Var)
				if !tracked[field] {
					return true
				}
				host := fixtureOuter(q, parents)
				call, _ := parents[host].(*ast.CallExpr)
				ok = call != nil && call.Fun == host && len(call.Args) == 0 && !call.Ellipsis.IsValid()
			case *ast.CompositeLit:
				t := p.Info.TypeOf(q)
				if t == nil {
					return true
				}
				st, _ := t.Underlying().(*types.Struct)
				if st == nil {
					return true
				}
				owns := false
				for i := 0; i < st.NumFields(); i++ {
					owns = owns || tracked[st.Field(i)]
				}
				if !owns {
					return true
				}
				for _, elt := range q.Elts {
					item, _ := elt.(*ast.KeyValueExpr)
					if item == nil {
						ok = false
						return false
					}
					key, _ := ast.Unparen(item.Key).(*ast.Ident)
					if key == nil {
						ok = false
						return false
					}
					field, _ := p.Info.Uses[key].(*types.Var)
					if !tracked[field] {
						continue
					}
					id, _ := ast.Unparen(item.Value).(*ast.Ident)
					if id == nil {
						ok = false
						return false
					}
					value, _ := p.Info.Uses[id].(*types.Var)
					if !values[value] {
						ok = false
						return false
					}
					marks++
				}
			}
			return ok
		})
	}
	return ok && marks > 0
}

func (e Emitter) emitJSONV1OwnedPullInit(a *ast.AssignStmt) string {
	if len(a.Rhs) != 1 {
		return ""
	}
	fn, _ := ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
	owned := e.c.jsonV1PullNodes[fn]
	if owned == nil {
		return ""
	}
	name := e.object(owned.name, owned.name.Name())
	dec := e.object(owned.plan.decoder, owned.plan.decoder.Name())
	return "let " + name + " = " + jsonV1AnyErrorPullRust + "::from_numbered((" + dec + ").clone());\n"
}

func (e Emitter) jsonV1OwnedPullValue(x ast.Expr) string {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if e.c.jsonV1PullVars[v] {
			return "(" + e.object(v, v.Name()) + ").clone()"
		}
	}
	return ""
}

func (e Emitter) emitJSONV1OwnedPullCall(call *ast.CallExpr) string {
	if len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return ""
	}
	if v := e.jsonV1OwnedPullValue(call.Fun); v != "" {
		return "(" + v + ").call()"
	}
	if s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		sel := e.p.Info.Selections[s]
		if sel != nil && sel.Kind() == types.FieldVal {
			f, _ := sel.Obj().(*types.Var)
			if e.c.jsonV1PullFields[f] {
				if !exactJSONV1PullSignature(f.Type()) {
					e.reject(call, "stateful pull selector lost its checked go signature")
				}
				return "(" + e.eval(s, nil) + ").call()"
			}
		}
	}
	return ""
}

func (e Emitter) jsonV1OwnedPullField(f *ast.Field) bool {
	if len(f.Names) != 1 || f.Tag != nil {
		return false
	}
	obj, _ := e.p.Info.Defs[f.Names[0]].(*types.Var)
	return e.c.jsonV1PullFields[obj] && exactJSONV1PullSignature(obj.Type())
}
