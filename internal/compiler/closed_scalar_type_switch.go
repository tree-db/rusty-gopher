package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Capture-free narrow scalar any switches only observe the dynamic type.
// Model that observation without opening an any ABI for unrelated code.
type closedScalarSwitchTag struct {
	kind types.BasicKind
	name string
}

type closedScalarSwitchBranch struct {
	tags []closedScalarSwitchTag // none is the default arm
	body string
}

type closedScalarSwitchDecl struct {
	local *types.Var
	arms  []closedScalarSwitchBranch
}

type closedScalarSwitchCall struct {
	local *types.Var
	tag   closedScalarSwitchTag
}

type closedScalarSwitchPlan struct {
	decls map[*ast.AssignStmt]*closedScalarSwitchDecl
	calls map[*ast.ExprStmt]closedScalarSwitchCall
}

func scalarSwitchBasic(t types.Type) (closedScalarSwitchTag, bool) {
	b, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return closedScalarSwitchTag{}, false
	}
	switch k := b.Kind(); k {
	case types.Bool, types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Float32, types.Float64, types.String:
		return closedScalarSwitchTag{k, types.Typ[k].Name()}, true
	}
	return closedScalarSwitchTag{}, false
}

func (e Emitter) scalarSwitchArgument(x ast.Expr) (closedScalarSwitchTag, bool) {
	if workerUse(e.p, x) == types.Universe.Lookup("nil") {
		return closedScalarSwitchTag{types.Invalid, "<nil>"}, true
	}
	tv := e.p.Info.Types[ast.Unparen(x)]
	if tv.Type == nil {
		return closedScalarSwitchTag{}, false
	}
	tag, ok := scalarSwitchBasic(types.Default(tv.Type))
	if !ok {
		return closedScalarSwitchTag{}, false
	}
	if tv.Value != nil {
		return tag, true
	}
	// Only discard a direct read of non-shared, statically-typed scalar
	// storage: no index, dereference, conversion with effects, or calls.
	v, _ := workerUse(e.p, x).(*types.Var)
	return tag, v != nil && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() && !e.slots[v]
}

func (e Emitter) scalarSwitchBranch(s ast.Stmt, witness *types.Var) (string, bool) {
	call := workerStmtCall(s)
	if workerStockCall(e.c, e.p, call, "fmt", "Println") &&
		plainPrintlnIdentity(e.c.standardImportedFunc(e.p, call)) && len(call.Args) == 1 {
		line, ok := workerConstString(e.p, call.Args[0])
		if ok && len(line) <= 4096 {
			return "{ let mut _g_out = std::io::stdout().lock(); let _ = _g_out.write_all(" +
				rustByteLiteral(line+"\n") + "); let _ = _g_out.flush(); }\n", true
		}
		return "", false
	}
	if witness == nil || !workerStockCall(e.c, e.p, call, "fmt", "Printf") ||
		len(call.Args) != 2 || workerUse(e.p, call.Args[1]) != witness {
		return "", false
	}
	f := e.c.standardImportedFunc(e.p, call)
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()) {
		return "", false
	}
	format, ok := workerConstString(e.p, call.Args[0])
	if !ok || len(format) > 4096 {
		return "", false
	}
	left, right, ok := strings.Cut(format, "%T")
	if !ok || strings.Contains(left, "%") || strings.Contains(right, "%") {
		return "", false
	}
	// Stock fmt renders the dynamic builtin name, not the Rust string type.
	// All data is ready before handing a single stable byte slice to stdout.
	return "{ let _g_parts: [&[u8]; 3] = [" + rustByteLiteral(left) + ", _g_scalar_type, " +
		rustByteLiteral(right) + "]; let _g_fmt = _g_parts.concat(); let mut _g_out = std::io::stdout().lock();" +
		" let _ = _g_out.write_all(&_g_fmt); let _ = _g_out.flush(); }\n", true
}

func (e Emitter) scalarSwitchDecl(s *ast.AssignStmt) *closedScalarSwitchDecl {
	if s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	local := workerDef(e.p, s.Lhs[0])
	lit, _ := ast.Unparen(s.Rhs[0]).(*ast.FuncLit)
	if local == nil || e.slots[local] || lit == nil || len(lit.Body.List) != 1 {
		return nil
	}
	sig, _ := e.p.Info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return nil
	}
	param := sig.Params().At(0)
	if param.Name() == "" || param.Name() == "_" || e.slots[param] {
		return nil
	}
	iface, _ := types.Unalias(param.Type()).(*types.Interface)
	if iface == nil || !iface.Complete().Empty() || !iface.IsMethodSet() {
		return nil
	}
	sw, _ := lit.Body.List[0].(*ast.TypeSwitchStmt)
	if sw == nil || sw.Init != nil || len(sw.Body.List) == 0 || len(sw.Body.List) > 32 {
		return nil
	}
	var assertion *ast.TypeAssertExpr
	binds := false
	switch guard := sw.Assign.(type) {
	case *ast.AssignStmt:
		if guard.Tok != token.DEFINE || len(guard.Lhs) != 1 || len(guard.Rhs) != 1 {
			return nil
		}
		id, _ := guard.Lhs[0].(*ast.Ident)
		if id == nil || id.Name == "_" {
			return nil
		}
		binds = true
		assertion, _ = ast.Unparen(guard.Rhs[0]).(*ast.TypeAssertExpr)
	case *ast.ExprStmt:
		assertion, _ = ast.Unparen(guard.X).(*ast.TypeAssertExpr)
	}
	if assertion == nil || assertion.Type != nil || workerUse(e.p, assertion.X) != param {
		return nil
	}
	out := &closedScalarSwitchDecl{local: local}
	for _, entry := range sw.Body.List {
		a, ok := entry.(*ast.CaseClause)
		if !ok || len(a.List) > 32 || len(a.Body) > 16 {
			return nil
		}
		branch := closedScalarSwitchBranch{}
		for _, x := range a.List {
			if workerUse(e.p, x) == types.Universe.Lookup("nil") {
				branch.tags = append(branch.tags, closedScalarSwitchTag{types.Invalid, "<nil>"})
			} else if e.p.Info.Types[x].IsType() {
				tag, ok := scalarSwitchBasic(e.p.Info.TypeOf(x))
				if !ok {
					return nil
				}
				branch.tags = append(branch.tags, tag)
			} else {
				return nil
			}
		}
		witness := param
		if binds {
			witness, _ = e.p.Info.Implicits[a].(*types.Var)
			if witness == nil {
				return nil
			}
		}
		var code strings.Builder
		for _, stmt := range a.Body {
			if _, ok := stmt.(*ast.EmptyStmt); ok {
				continue
			}
			s, ok := e.scalarSwitchBranch(stmt, witness)
			if !ok {
				return nil
			}
			code.WriteString(s)
		}
		branch.body = code.String()
		out.arms = append(out.arms, branch)
	}
	return out
}

func (e Emitter) planClosedScalarSwitches(f *ast.FuncDecl) *closedScalarSwitchPlan {
	if !e.production() || e.genericName != "" || !e.c.standardFmtErrors || f.Body == nil {
		return nil
	}
	potential := map[*types.Var]*ast.AssignStmt{}
	decls := map[*ast.AssignStmt]*closedScalarSwitchDecl{}
	for _, s := range f.Body.List {
		if a, ok := s.(*ast.AssignStmt); ok {
			if d := e.scalarSwitchDecl(a); d != nil {
				potential[d.local], decls[a] = a, d
			}
		}
	}
	if len(potential) == 0 {
		return nil
	}

	calls := map[*ast.ExprStmt]closedScalarSwitchCall{}
	allowed := map[*ast.Ident]bool{}
	used := map[*types.Var]bool{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ExprStmt:
			call := workerStmtCall(s)
			if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
				return true
			}
			id, _ := ast.Unparen(call.Fun).(*ast.Ident)
			if id == nil {
				return true
			}
			v, _ := e.p.Info.Uses[id].(*types.Var)
			if potential[v] == nil {
				return true
			}
			if tag, ok := e.scalarSwitchArgument(call.Args[0]); ok {
				calls[s], allowed[id], used[v] = closedScalarSwitchCall{v, tag}, true, true
			}
		}
		return true
	})
	// Include closures here: a hidden capture or sibling use is a real
	// function observation, even if the ordinary direct call looks fine.
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, _ := e.p.Info.Uses[id].(*types.Var)
			if potential[v] != nil && !allowed[id] {
				delete(decls, potential[v])
			}
		}
		return true
	})
	for v, decl := range potential {
		if !used[v] {
			delete(decls, decl)
		}
	}
	if len(decls) == 0 {
		return nil
	}
	for stmt, call := range calls {
		if decls[potential[call.local]] == nil {
			delete(calls, stmt)
		}
	}
	return &closedScalarSwitchPlan{decls, calls}
}

func (e Emitter) emitClosedScalarSwitch(s ast.Stmt) string {
	if e.closedScalarSwitches == nil {
		return ""
	}
	switch x := s.(type) {
	case *ast.AssignStmt:
		p := e.closedScalarSwitches.decls[x]
		if p == nil {
			return ""
		}
		var code strings.Builder
		fmt.Fprintf(&code, "let %s = |_g_scalar_kind: u8, _g_scalar_type: &[u8]| {\n", e.object(p.local, p.local.Name()))
		code.WriteString("use std::io::Write as _;\nmatch _g_scalar_kind {\n")
		var fallback string
		for _, c := range p.arms {
			if len(c.tags) == 0 {
				fallback = c.body
				continue
			}
			tags := make([]string, len(c.tags))
			for i, tag := range c.tags {
				tags[i] = fmt.Sprintf("%du8", tag.kind)
			}
			fmt.Fprintf(&code, "%s => {\n%s},\n", strings.Join(tags, " | "), c.body)
		}
		fmt.Fprintf(&code, "_ => {\n%s},\n}\n};\n", fallback)
		return code.String()
	case *ast.ExprStmt:
		if p, ok := e.closedScalarSwitches.calls[x]; ok {
			return fmt.Sprintf("%s(%du8, %s);\n", e.object(p.local, p.local.Name()), p.tag.kind, rustByteLiteral(p.tag.name))
		}
	}
	return ""
}
