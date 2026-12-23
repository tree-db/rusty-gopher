package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Only an unexported, sole stock Builder field in a single test file.
// An addressable zero local owns one Builder. The only pointer alias is
// a lexical receiver borrow in a direct, string-only forwarding method.
type closedEmbeddedBuilder struct {
	typ *types.Named
	decl *ast.TypeSpec
	locals map[*types.Var]bool
	methods map[*types.Func]*ast.FuncDecl
	calls map[*ast.CallExpr]embeddedBuilderCall
}
type embeddedBuilderCall struct {
	receiver *types.Var
	pointer bool
	method string
	helper *ast.FuncDecl
}

func embeddedBuilderTypeOf(t types.Type, typ *types.Named) (encountered, pointer bool) {
	if t == nil {
		return false, false
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return types.Identical(p.Elem(), typ), true
	}
	return types.Identical(t, typ), false
}

func (c *Compiler) inspectClosedEmbeddedBuilder(p *Package, file *ast.File, decl *ast.TypeSpec) *closedEmbeddedBuilder {
	tn, ok := p.Info.Defs[decl.Name].(*types.TypeName)
	if !ok || tn.Exported() || tn.IsAlias() || tn.Parent() != p.Type.Scope() {
		return nil
	}
	n, ok := tn.Type().(*types.Named)
	if !ok || n.TypeParams().Len() != 0 {
		return nil
	}
	st, ok := n.Underlying().(*types.Struct)
	e := Emitter{c: c, p: p, test: true}
	if !ok || st.NumFields() != 1 || !st.Field(0).Embedded() || st.Tag(0) != "" ||
		!e.stringBuilderValue(st.Field(0).Type()) {
		return nil
	}
	stock := types.Unalias(st.Field(0).Type()).(*types.Named)
	proof := &closedEmbeddedBuilder{
		typ: n, decl: decl, locals: map[*types.Var]bool{},
		methods: map[*types.Func]*ast.FuncDecl{}, calls: map[*ast.CallExpr]embeddedBuilderCall{},
	}
	parents := map[ast.Node]ast.Node{}
	allowedTypes := map[*ast.Ident]bool{}
	receivers := map[*types.Var]*types.Func{}
	formals := map[*types.Func]*types.Var{}
	bodies := map[*ast.BlockStmt]*types.Func{}
	var stack []ast.Node
	var group *ast.FuncDecl
	var valid = true
	ast.Inspect(file, func(raw ast.Node) bool {
		if raw == nil {
			if _, fn := stack[len(stack)-1].(*ast.FuncDecl); fn {
				group = nil
			}
			stack = stack[:len(stack)-1]
			return true
		}
		if !valid {
			return false
		}
		if len(stack) != 0 {
			parents[raw] = stack[len(stack)-1]
		}
		stack = append(stack, raw)
		switch x := raw.(type) {
		case *ast.FuncDecl:
			group = x
			f, _ := p.Info.Defs[x.Name].(*types.Func)
			if f == nil {
				valid = false
				break
			}
			s := f.Type().(*types.Signature)
			if s.Recv() != nil {
				same, ptr := embeddedBuilderTypeOf(s.Recv().Type(), n)
				if same {
					if !ptr || f.Exported() || x.Body == nil || s.Variadic() ||
						s.Params().Len() != 1 || s.Results().Len() != 0 ||
						s.Recv().Name() == "" ||
						!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) {
						valid = false
						break
					}
					rec, ok := ast.Unparen(x.Recv.List[0].Type).(*ast.StarExpr)
					if !ok {
						valid = false
						break
					}
					id, ok := ast.Unparen(rec.X).(*ast.Ident)
					if !ok || p.Info.Uses[id] != tn {
						valid = false
						break
					}
					allowedTypes[id] = true
					proof.methods[f] = x
					receivers[s.Recv()] = f
					formals[f] = s.Params().At(0)
					bodies[x.Body] = f
				}
			}
		case *ast.ValueSpec:
			if same, ptr := embeddedBuilderTypeOf(p.Info.TypeOf(x.Type), n); same {
				_, inLocal := parents[parents[x]].(*ast.DeclStmt)
				id, ok := ast.Unparen(x.Type).(*ast.Ident)
				if ptr || group == nil || !inLocal || len(x.Values) != 0 || !ok || p.Info.Uses[id] != tn {
					valid = false
					break
				}
				allowedTypes[id] = true
				for _, id := range x.Names {
					v, ok := p.Info.Defs[id].(*types.Var)
					if !ok || id.Name == "_" || !types.Identical(v.Type(), n) {
						valid = false
						break
					}
					proof.locals[v] = true
				}
			}
		}
		return valid
	})
	if !valid || len(proof.locals) == 0 || len(proof.methods) != n.NumMethods() {
		return nil
	}

	// Check every object use in the loaded package, including other test
	// files. No copy, assignment, address-taking, method value, external
	// formal/return, interface coercion or direct field access is allowed.
	for id, obj := range p.Info.Uses {
		if obj == tn && !allowedTypes[id] {
			return nil
		}
		if g, ok := obj.(*types.Func); ok && proof.methods[g] != nil {
			sel, ok := parents[id].(*ast.SelectorExpr)
			if !ok || sel.Sel != id {
				return nil
			}
		}
		v, ok := obj.(*types.Var)
		if !ok {
			continue
		}
		same, _ := embeddedBuilderTypeOf(v.Type(), n)
		if !same {
			continue
		}
		f := receivers[v]
		if !proof.locals[v] && f == nil {
			return nil
		}
		child := ast.Node(id)
		for {
			par, ok := parents[child].(*ast.ParenExpr)
			if !ok {
				break
			}
			child = par
		}
		sel, ok := parents[child].(*ast.SelectorExpr)
		if !ok || sel.X != child {
			return nil
		}
		m := p.Info.Selections[sel]
		if m == nil || m.Kind() != types.MethodVal {
			return nil
		}
		var fun ast.Node = sel
		for {
			par, ok := parents[fun].(*ast.ParenExpr)
			if !ok {
				break
			}
			fun = par
		}
		call, ok := parents[fun].(*ast.CallExpr)
		if !ok || fun != call.Fun || call.Ellipsis.IsValid() {
			return nil
		}
		target, ok := m.Obj().(*types.Func)
		if !ok {
			return nil
		}
		site := embeddedBuilderCall{receiver: v, pointer: f != nil}
		switch indices := m.Index(); {
		case len(indices) == 1 && proof.locals[v] && proof.methods[target] != nil:
			site.helper = proof.methods[target]
		case len(indices) == 2 && indices[0] == 0 &&
			target.Pkg() == stock.Obj().Pkg() && stockBuilderForwardMethod(target, stock):
			switch target.Name() {
			case "WriteString":
				site.method = "write_string"
			case "WriteByte":
				site.method = "write_byte"
			case "String":
				site.method = "string"
			}
		default:
			return nil
		}
		proof.calls[call] = site
	}
	// A local helper receives a borrow, never stores it or calls code that
	// can retain it. This loop proves all original statements in order.
	for body, f := range bodies {
		for _, stmt := range body.List {
			s, ok := stmt.(*ast.ExprStmt)
			if !ok {
				return nil
			}
			call, ok := ast.Unparen(s.X).(*ast.CallExpr)
			site := proof.calls[call]
			if !ok || !site.pointer || receivers[site.receiver] != f || site.method != "write_string" || len(call.Args) != 1 {
				return nil
			}
			arg := ast.Unparen(call.Args[0])
			if p.Info.Types[arg].Value == nil {
				id, ok := arg.(*ast.Ident)
				if !ok || p.Info.ObjectOf(id) != formals[f] {
					return nil
				}
			}
		}
	}
	if len(proof.calls) == 0 {
		return nil
	}
	return proof
}

func stockBuilderForwardMethod(f *types.Func, stock *types.Named) bool {
	s := f.Type().(*types.Signature)
	if s.Recv() == nil || s.Variadic() || !types.Identical(s.Recv().Type(), types.NewPointer(stock)) {
		return false
	}
	switch f.Name() {
	case "WriteString":
		return sameWallStockTuple(s.Params(), []types.Type{types.Typ[types.String]}) &&
			s.Results().Len() == 2 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) &&
			goError(s.Results().At(1).Type())
	case "WriteByte":
		return sameWallStockTuple(s.Params(), []types.Type{types.Typ[types.Byte]}) &&
			s.Results().Len() == 1 && goError(s.Results().At(0).Type())
	case "String":
		return s.Params().Len() == 0 && sameWallStockTuple(s.Results(), []types.Type{types.Typ[types.String]})
	}
	return false
}

func (c *Compiler) collectClosedEmbeddedBuilders() {
	if c.wallStockFlow == nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if !c.testOnly[k] {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				decl, ok := raw.(*ast.GenDecl)
				if !ok || decl.Tok != token.TYPE {
					continue
				}
				for _, raw := range decl.Specs {
					if q := c.inspectClosedEmbeddedBuilder(p, file, raw.(*ast.TypeSpec)); q != nil {
						c.closedEmbeddedBuilders = append(c.closedEmbeddedBuilders, q)
					}
				}
			}
		}
	}
}

func (e Emitter) embeddedBuilderDecl(n *ast.TypeSpec) string {
	for _, proof := range e.c.closedEmbeddedBuilders {
		if proof.decl == n {
			e.markStreamIO(stringBuilder)
			return "#[allow(non_camel_case_types)]\npub type " + name(n.Name.Name) + " = crate::go_io::StringBuilder;\n"
		}
	}
	return ""
}

func (e Emitter) embeddedBuilderLocals(s *ast.ValueSpec) string {
	if len(s.Names) == 0 {
		return ""
	}
	first, _ := e.p.Info.Defs[s.Names[0]].(*types.Var)
	for _, p := range e.c.closedEmbeddedBuilders {
		if !p.locals[first] {
			continue
		}
		e.markStreamIO(stringBuilder)
		var out strings.Builder
		for _, id := range s.Names {
			fmt.Fprintf(&out, "let %s = crate::go_io::StringBuilder::new();\n", e.object(e.p.Info.Defs[id], id.Name))
		}
		return out.String()
	}
	return ""
}

func embeddedBuilderMethodName(f *ast.FuncDecl) string {
	return fmt.Sprintf("_rg_embedded_builder_method_%d", f.Pos())
}

func (e Emitter) embeddedBuilderMethod(f *ast.FuncDecl) string {
	fn, _ := e.p.Info.Defs[f.Name].(*types.Func)
	for _, q := range e.c.closedEmbeddedBuilders {
		if q.methods[fn] != f {
			continue
		}
		s := fn.Type().(*types.Signature)
		receiver, input := s.Recv(), s.Params().At(0)
		var out strings.Builder
		fmt.Fprintf(&out, "fn %s(%s: &crate::go_io::StringBuilder, %s: crate::go_string::Str) {\n",
			embeddedBuilderMethodName(f), e.object(receiver, receiver.Name()), e.object(input, input.Name()))
		for _, stmt := range f.Body.List {
			n := ast.Unparen(stmt.(*ast.ExprStmt).X).(*ast.CallExpr)
			out.WriteString("let _ = " + e.embeddedBuilderCall(n) + ";\n")
		}
		out.WriteString("}\n")
		return out.String()
	}
	return ""
}

func (e Emitter) closedEmbeddedBuilderBorrow(n *ast.CallExpr) bool {
	for _, proof := range e.c.closedEmbeddedBuilders {
		if site, ok := proof.calls[n]; ok && site.helper != nil &&
			!site.pointer && proof.locals[site.receiver] {
			return true
		}
	}
	return false
}

func (e Emitter) embeddedBuilderCall(n *ast.CallExpr) string {
	for _, q := range e.c.closedEmbeddedBuilders {
		site, ok := q.calls[n]
		if !ok {
			continue
		}
		e.markStreamIO(stringBuilder)
		owner := e.object(site.receiver, site.receiver.Name())
		if !site.pointer {
			owner = "&" + owner
		}
		out := "{ let _rg_builder_receiver = " + owner + "; "
		if site.helper != nil || site.method == "write_string" {
			out += "let _rg_builder_arg = " + e.eval(n.Args[0], types.Typ[types.String]) + "; "
		}
		switch {
		case site.helper != nil:
			return out + embeddedBuilderMethodName(site.helper) + "(_rg_builder_receiver, _rg_builder_arg) }"
		case site.method == "write_byte":
			e.c.usesStringBuilderByte = true
			return out + "let _rg_builder_byte = " + e.eval(n.Args[0], types.Typ[types.Byte]) +
				"; _rg_builder_receiver.write_byte(_rg_builder_byte) }"
		case site.method == "write_string":
			e.c.usesStringBuilderText = true
			return out + "_rg_builder_receiver.write_string(_rg_builder_arg) }"
		case site.method == "string":
			return out + "_rg_builder_receiver.string() }"
		}
	}
	return ""
}
