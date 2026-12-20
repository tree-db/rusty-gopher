package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

//go:embed runtime/json_v2_any.rs
var jsonV2AnyRuntime string

type jsonV2AnyKind uint8

const (
	anyDiscardDecl jsonV2AnyKind = iota + 1
	anyReadObject
	anyAssertList
	anyAssertFloat
	anyAssertString
	anyPrintObject
	anyPrintFloat
	anyPrintText
)

type jsonV2AnyOp struct {
	kind jsonV2AnyKind
	bind *types.Var
	host *types.Var
	arg  ast.Expr
	list bool // lookup on a checked []any rather than a map[string]any
}

func jsonAnyNil(p *Package, x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && p.Info.Uses[id] == types.Universe.Lookup("nil")
}

func jsonAnyVar(p *Package, x ast.Expr) (*ast.Ident, *types.Var) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil, nil
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	return id, v
}

func (c *Compiler) jsonV2TerminalPanicSafe() bool {
	for _, key := range c.keys() {
		pp := c.pkgs[key]
		for _, file := range pp.Files {
			safe := true
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.GoStmt, *ast.DeferStmt:
					safe = false
				case *ast.Ident:
					safe = safe && pp.Info.Uses[x] != types.Universe.Lookup("recover")
				}
				return safe
			})
			if !safe {
				return false
			}
		}
	}
	return true
}

func (c *Compiler) jsonV2AnySite(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) map[ast.Stmt]jsonV2AnyOp {
	if p.Name != "main" || call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() || !goBytes(p.Info.TypeOf(call.Args[0])) {
		return nil
	}
	v2 := c.standardImportedFunc(p, call)
	if v2 == nil || v2.Pkg().Path() != jsonV2BufferPath || v2.Pkg().Scope().Lookup("Unmarshal") != v2 {
		return nil
	}
	sig := v2.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 3 || !goBytes(sig.Params().At(0).Type()) ||
		sig.Results().Len() != 1 || !goError(sig.Results().At(0).Type()) {
		return nil
	}
	in, _ := parent[fixtureOuter(call, parent)].(*ast.AssignStmt)
	if in == nil || in.Tok != token.DEFINE || len(in.Lhs) != 1 || len(in.Rhs) != 1 || ast.Unparen(in.Rhs[0]) != call {
		return nil
	}
	bound, _ := ast.Unparen(in.Lhs[0]).(*ast.Ident)
	branch, _ := parent[in].(*ast.IfStmt)
	if bound == nil || branch == nil || branch.Init != in || branch.Else != nil || len(branch.Body.List) != 1 {
		return nil
	}
	errVar, _ := p.Info.Defs[bound].(*types.Var)
	body, _ := parent[branch].(*ast.BlockStmt)
	f, _ := parent[body].(*ast.FuncDecl)
	if errVar == nil || !goError(errVar.Type()) || f == nil || f.Body != body || f.Recv != nil || f.Name.Name != "main" {
		return nil
	}
	cond, _ := ast.Unparen(branch.Cond).(*ast.BinaryExpr)
	stop, _ := branch.Body.List[0].(*ast.ExprStmt)
	if cond == nil || cond.Op != token.NEQ || stop == nil {
		return nil
	}
	testID, testVar := jsonAnyVar(p, cond.X)
	if testVar != errVar || !jsonAnyNil(p, cond.Y) {
		return nil
	}
	panicCall, _ := ast.Unparen(stop.X).(*ast.CallExpr)
	if panicCall == nil || len(panicCall.Args) != 1 || panicCall.Ellipsis.IsValid() {
		return nil
	}
	panicName, _ := ast.Unparen(panicCall.Fun).(*ast.Ident)
	panicID, panicVar := jsonAnyVar(p, panicCall.Args[0])
	if panicName == nil || p.Info.Uses[panicName] != types.Universe.Lookup("panic") || panicVar != errVar {
		return nil
	}
	for id, obj := range p.Info.Uses {
		if obj == errVar && id != testID && id != panicID {
			return nil
		}
	}
	addr, _ := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil
	}
	id, object := jsonAnyVar(p, addr.X)
	any := types.Universe.Lookup("any").Type()
	if object == nil || !types.Identical(object.Type(), types.NewMap(types.Typ[types.String], any)) {
		return nil
	}
	// Terminal panic replay cannot skip deferred effects or recover.
	if !c.jsonV2TerminalPanicSafe() {
		return nil
	}

	ops := map[ast.Stmt]jsonV2AnyOp{}
	seen := map[*ast.Ident]bool{id: true}
	dynamic := map[*types.Var]jsonV2AnyKind{object: anyReadObject}
	before, zero := true, false
	for _, raw := range body.List {
		if raw == branch {
			if !zero {
				return nil
			}
			before = false
			ops[raw] = jsonV2AnyOp{kind: anyReadObject, bind: object, arg: call.Args[0]}
			continue
		}
		if before {
			decl, _ := raw.(*ast.DeclStmt)
			if decl == nil {
				continue
			}
			g, _ := decl.Decl.(*ast.GenDecl)
			if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
				continue
			}
			v, _ := g.Specs[0].(*ast.ValueSpec)
			if v != nil && len(v.Names) == 1 && len(v.Values) == 0 && p.Info.Defs[v.Names[0]] == object {
				zero, ops[raw] = true, jsonV2AnyOp{kind: anyDiscardDecl}
			}
			continue
		}
		switch n := raw.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
				continue
			}
			dst, _ := ast.Unparen(n.Lhs[0]).(*ast.Ident)
			assert, _ := ast.Unparen(n.Rhs[0]).(*ast.TypeAssertExpr)
			if dst == nil || assert == nil || assert.Type == nil {
				continue
			}
			out, _ := p.Info.Defs[dst].(*types.Var)
			at, _ := ast.Unparen(assert.X).(*ast.IndexExpr)
			if out == nil || at == nil || !types.Identical(p.Info.TypeOf(at), any) {
				continue
			}
			hid, host := jsonAnyVar(p, at.X)
			kind := dynamic[host]
			if host == nil || (kind != anyReadObject && kind != anyAssertList) {
				continue
			}
			list := kind == anyAssertList
			if list && !types.Identical(types.Default(p.Info.TypeOf(at.Index)), types.Typ[types.Int]) ||
				!list && !goStr(p.Info.TypeOf(at.Index)) {
				return nil
			}
			switch t := p.Info.TypeOf(assert.Type); {
			case types.Identical(t, types.Typ[types.Float64]):
				kind = anyAssertFloat
			case types.Identical(t, types.Typ[types.String]):
				kind = anyAssertString
			case types.Identical(t, types.NewSlice(any)):
				kind = anyAssertList
			default:
				return nil
			}
			seen[hid], dynamic[out] = true, kind
			ops[raw] = jsonV2AnyOp{kind: kind, bind: out, host: host, arg: at.Index, list: list}
		case *ast.ExprStmt:
			print, _ := ast.Unparen(n.X).(*ast.CallExpr)
			if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 || !plainPrintlnIdentity(c.standardImportedFunc(p, print)) {
				continue
			}
			pid, v := jsonAnyVar(p, print.Args[0])
			kind := jsonV2AnyKind(0)
			switch dynamic[v] {
			case anyReadObject:
				kind = anyPrintObject
			case anyAssertFloat:
				kind = anyPrintFloat
			case anyAssertString:
				kind = anyPrintText
			}
			if kind != 0 {
				seen[pid] = true
				ops[raw] = jsonV2AnyOp{kind: kind, host: v}
			}
		}
	}
	for id, obj := range p.Info.Uses {
		if v, ok := obj.(*types.Var); ok && dynamic[v] != 0 && !seen[id] {
			return nil
		}
	}
	return ops
}

func (e Emitter) emitJSONV2Any(s ast.Stmt) (string, bool) {
	p := e.c.jsonV2Buffer
	if p == nil {
		return "", false
	}
	op, ok := p.anyStmts[s]
	if !ok {
		return "", false
	}
	if !e.production() || e.genericName != "" {
		e.reject(s, "JSON v2 object decode requires the checked ordinary command")
	}
	e.c.usesGoShortestFloat, e.c.usesSlice, e.c.usesPtr, p.anyEmitted = true, true, true, true
	switch op.kind {
	case anyDiscardDecl:
		return "", true
	case anyReadObject:
		e.c.noteByteContentsArgument(op.arg)
		return fmt.Sprintf("let %s = crate::go_json_v2_record_decode::object_or_panic(%s);\n", e.object(op.bind, op.bind.Name()), e.evalReadOnlySlice(op.arg, types.NewSlice(types.Typ[types.Byte]))), true
	case anyPrintObject:
		return e.object(op.host, op.host.Name()) + ".print_map();\n", true
	case anyPrintFloat:
		return "crate::go_json_v2_record_decode::print_float(" + e.object(op.host, op.host.Name()) + ");\n", true
	case anyPrintText:
		return "crate::go_string::line(&[" + e.object(op.host, op.host.Name()) + ".clone()]);\n", true
	default:
		callee, t := "map_index", types.Typ[types.String]
		if op.list {
			callee, t = "index", types.Typ[types.Int]
		}
		var method string
		switch op.kind {
		case anyAssertFloat:
			method = "want_float"
		case anyAssertString:
			method = "want_string"
		case anyAssertList:
			method = "want_list"
		}
		return fmt.Sprintf("let %s = %s.%s(%s).%s();\n", e.object(op.bind, op.bind.Name()), e.object(op.host, op.host.Name()), callee, e.eval(op.arg, t), method), true
	}
}
