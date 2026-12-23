package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A discarded stock fmt write into one exact local strings.Builder, not
// arbitrary io.Writer dispatch or a general formatting callback.
type localBuilderFormat struct {
	owner       *types.Var
	value       ast.Expr
	typ         *types.Basic
	left, right string
}

func stockLocalBuilderFprint(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Name() != "Fprint" || fn.Pkg().Scope().Lookup("Fprint") != fn {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()) {
		return false
	}
	w, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Named)
	return ok && w.Obj().Pkg() != nil && w.Obj().Pkg().Path() == "io" && w.Obj().Pkg().Scope().Lookup("Writer") == w.Obj()
}

func (c *Compiler) collectLocalBuilderFormats() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil || c.pkgs["strings"] != nil || c.pkgs["io"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if ok && fn.Body != nil && fn.Recv == nil && fn.Type.TypeParams == nil && fn.Name.Name != "init" {
					e.planLocalBuilderFormats(fn)
				}
			}
		}
	}
}

func (e Emitter) planLocalBuilderFormats(fn *ast.FuncDecl) {
	for stmt, plan := range e.checkedLocalBuilderFormats(fn, false) {
		if e.c.localBuilderFormats == nil {
			e.c.localBuilderFormats = make(map[*ast.ExprStmt]localBuilderFormat)
		}
		e.c.localBuilderFormats[stmt] = plan
	}
}

// The numeric extension is prepared per exact concrete emitter so one typed
// generic AST may use different scalar carriers in separately emitted bodies.
// Preparing it does not install a global site or activate the stock runtime.
func (e Emitter) prepareConcreteLocalBuilderFormats(fn *ast.FuncDecl) map[*ast.ExprStmt]localBuilderFormat {
	if fn == nil || fn.Body == nil || e.c == nil || e.p == nil || e.p.Info == nil ||
		!e.c.standardFmtErrors || e.p.rebuiltFmt != nil ||
		e.c.pkgs["fmt"] != nil || e.c.pkgs["strings"] != nil || e.c.pkgs["io"] != nil {
		return nil
	}
	return e.checkedLocalBuilderFormats(fn, true)
}

func (e Emitter) localBuilderScalarFormatType(x ast.Expr) *types.Basic {
	t := e.actualType(e.p.Info.TypeOf(x))
	if t == nil {
		return nil
	}
	b, _ := types.Unalias(types.Default(t)).(*types.Basic)
	if b == nil {
		return nil
	}
	switch b.Kind() {
	case types.String, types.Int, types.Uint8:
		return types.Typ[b.Kind()]
	}
	return nil
}

func localBuilderDirectWrite(call *ast.CallExpr, method string, sig *types.Signature, parents map[ast.Node]ast.Node) bool {
	if sig.Variadic() || call.Ellipsis.IsValid() || len(call.Args) != 1 || sig.Params().Len() != 1 {
		return false
	}
	stmt, _ := lexicalOwnedOuter(parents, call).(*ast.ExprStmt)
	if stmt == nil || ast.Unparen(stmt.X) != call {
		return false
	}
	p, r := sig.Params().At(0).Type(), sig.Results()
	switch method {
	case "WriteByte":
		return types.Identical(p, types.Typ[types.Byte]) && r.Len() == 1 && goError(r.At(0).Type())
	case "WriteString":
		return types.Identical(p, types.Typ[types.String]) && r.Len() == 2 &&
			types.Identical(r.At(0).Type(), types.Typ[types.Int]) && goError(r.At(1).Type())
	}
	return false
}

func (e Emitter) checkedLocalBuilderFormats(fn *ast.FuncDecl, concreteScalars bool) map[*ast.ExprStmt]localBuilderFormat {
	owners := map[*types.Var]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeclStmt:
			g, ok := x.Decl.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
				break
			}
			v := g.Specs[0].(*ast.ValueSpec)
			if len(v.Names) != 1 || v.Names[0].Name == "_" || len(v.Values) != 0 || v.Type == nil {
				break
			}
			if x, ok := e.p.Info.Defs[v.Names[0]].(*types.Var); ok && e.stringBuilderValue(x.Type()) {
				owners[x] = true
			}
		case *ast.AssignStmt:
			if v := e.zeroStringBuilderDefine(x); v != nil {
				owners[v] = true
			}
		}
		return true
	})
	if len(owners) == 0 {
		return nil
	}
	var parents map[ast.Node]ast.Node
	if concreteScalars {
		parents = lexicalOwnedNodes(fn.Body)
	}
	local := func(x ast.Expr) (*ast.Ident, *types.Var) {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil, nil
		}
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if !owners[v] {
			return nil, nil
		}
		return id, v
	}
	allowed := map[*ast.Ident]bool{}
	sites := map[*ast.ExprStmt]localBuilderFormat{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		case *ast.ExprStmt:
			call, ok := ast.Unparen(x.X).(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() || len(call.Args) < 2 {
				break
			}
			owner, ok := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
			if !ok || owner.Op != token.AND {
				break
			}
			id, v := local(owner.X)
			if v == nil || !types.Identical(e.p.Info.TypeOf(owner), types.NewPointer(v.Type())) {
				break
			}
			f := e.c.standardImportedFunc(e.p, call)
			plan := localBuilderFormat{owner: v}
			var value ast.Expr
			switch {
			case len(call.Args) == 2 && stockLocalBuilderFprint(f):
				value = call.Args[1]
				plan.typ = types.Typ[types.String]
				if concreteScalars {
					plan.typ = e.localBuilderScalarFormatType(value)
				}
			case len(call.Args) == 3 && freshBufferFprintfIdentity(f):
				format := e.p.Info.Types[ast.Unparen(call.Args[1])].Value
				if format == nil || format.Kind() != constant.String {
					break
				}
				literal := constant.StringVal(format)
				before, after, ok := strings.Cut(literal, "%")
				if !ok || len(literal) > 4096 || len(after) == 0 || strings.Contains(after[1:], "%") {
					break
				}
				switch after[0] {
				case 's':
					plan.typ = types.Typ[types.String]
				case 'd':
					plan.typ = types.Typ[types.Int]
				}
				plan.left, plan.right = before, after[1:]
				value = call.Args[2]
			}
			if plan.typ == nil || value == nil {
				break
			}
			t := e.p.Info.TypeOf(value)
			if concreteScalars {
				t = e.actualType(t)
			}
			if t == nil || !types.Identical(types.Default(t), plan.typ) {
				break
			}
			plan.value = value
			allowed[id], sites[x] = true, plan
		case *ast.CallExpr:
			s, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			if !ok || x.Ellipsis.IsValid() ||
				!concreteScalars && (len(x.Args) != 0 || s.Sel.Name != "String" && s.Sel.Name != "Len") {
				break
			}
			id, v := local(s.X)
			sel := e.p.Info.Selections[s]
			if v == nil || sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 ||
				sel.Obj().Pkg() == nil || sel.Obj().Pkg().Path() != "strings" {
				break
			}
			sig := sel.Obj().Type().(*types.Signature)
			if sig.Recv() == nil || e.readerKind(sig.Recv().Type()) != stringBuilder {
				break
			}
			if !concreteScalars {
				allowed[id] = true
				break
			}
			recv, direct := types.Unalias(sig.Recv().Type()).(*types.Pointer)
			if !direct || !types.Identical(recv.Elem(), v.Type()) || !types.Identical(sel.Recv(), v.Type()) {
				break
			}
			method := sel.Obj().Name()
			if len(x.Args) == 0 && (method == "String" || method == "Len") ||
				localBuilderDirectWrite(x, method, sig, parents) {
				allowed[id] = true
			}
		}
		return true
	})
	if len(sites) == 0 {
		return nil
	}
	// Every read of the owner must be one of the proven direct calls.
	// This also sees uses skipped in deferred work and closures, so no
	// copied, rebound, captured, or escaped Builder can enter this route.
	escaped := map[*types.Var]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, _ := e.p.Info.Uses[id].(*types.Var)
			if owners[v] && !allowed[id] {
				escaped[v] = true
			}
		}
		return true
	})
	for stmt, plan := range sites {
		if escaped[plan.owner] {
			delete(sites, stmt)
		}
	}
	return sites
}

func (e Emitter) emitLocalBuilderFormat(s *ast.ExprStmt) string {
	p, ok := e.c.localBuilderFormats[s]
	if !ok {
		return ""
	}
	return e.emitCheckedLocalBuilderFormat(s, p)
}

func (e Emitter) emitCheckedLocalBuilderFormat(s *ast.ExprStmt, p localBuilderFormat) string {
	if e.c.stdlibCallAudit != nil {
		e.reject(s, "local strings.Builder fmt write has no full stdlib adapter catalog entry")
	}
	e.checkSiblingTrapOrder([]ast.Expr{p.value}, "local Builder fmt write has an unproved operand effect")
	e.markStreamIO(stringBuilder)
	e.c.usesStringBuilderText = true
	value := e.eval(p.value, p.typ)
	if p.typ.Kind() == types.Int || p.typ.Kind() == types.Uint8 {
		value = "crate::go_string::display(" + value + ")"
	}
	// The exact receiver reference and constant format have no effects.
	// Evaluate the one value before mutating the owner. Stock Builder.Write
	// always writes every byte and returns nil for this fresh, uncopied sink.
	owner := e.object(p.owner, p.owner.Name())
	code := "{ let _g_builder_fmt = " + value + "; "
	if p.left == "" && p.right == "" {
		return code + "let _ = " + owner + ".write_string(_g_builder_fmt); }\n"
	}
	return code + "let _g_builder_fmt_parts: [&[u8]; 3] = [" + rustByteLiteral(p.left) +
		", _g_builder_fmt.bytes(), " + rustByteLiteral(p.right) + "]; let _ = " + owner +
		".write_string(crate::go_string::Str::new(&_g_builder_fmt_parts.concat())); }\n"
}
