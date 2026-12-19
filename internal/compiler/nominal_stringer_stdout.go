package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

const nominalStringerStdoutFeature = "native total nominal integer Stringer stdout"

type nominalStringerPrintSite struct {
	scope   *plainSlicePrintScope
	methods []*types.Func
}

// Prove a real direct value method on a package-local nominal integer.
// There is no new interface representation, implicit pointer dispatch or
// support for formatting hooks that can execute arbitrary code.
func (e Emitter) productionNominalStringer(t types.Type) *types.Func {
	if t == nil {
		return nil
	}
	n := e.nominalScalar(types.Unalias(t))
	if n == nil || n.Obj().Pkg() != e.p.Type {
		return nil
	}
	b := n.Underlying().(*types.Basic)
	if b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
		return nil
	}
	set := types.NewMethodSet(n)
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil {
		return nil
	}
	sel := set.Lookup(nil, "String")
	if sel == nil || sel.Indirect() || len(sel.Index()) != 1 {
		return nil
	}
	f, ok := sel.Obj().(*types.Func)
	if !ok || f.Pkg() != e.p.Type {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), n) || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	d, production := e.staticFormatBody(f, true)
	if d == nil || !production || len(d.Body.List) != 1 {
		return nil
	}
	r, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil
	}
	x := ast.Unparen(r.Results[0])
	if v := e.p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		return f
	}
	ix, _ := x.(*ast.IndexExpr)
	table, ok := e.c.staticNominalStringReads[ix]
	if ok && table.key == n && e.recoverRef(ix.Index, sig.Recv()) {
		return f
	}
	return nil
}

func (c *Compiler) collectNominalStringerPrints() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.nominalStringerPrints = make(map[*ast.CallExpr]*nominalStringerPrintSite)
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[path] {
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
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, closure := node.(*ast.FuncLit); closure {
						return false
					}
					stmt, ok := node.(*ast.ExprStmt)
					if !ok {
						return true
					}
					n, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
					if !ok || n.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, n)) {
						return true
					}
					methods := make([]*types.Func, len(n.Args))
					hasStringer := false
					for i, a := range n.Args {
						t := p.Info.TypeOf(a)
						if recordStdoutScalar(t) {
							continue
						}
						m := e.productionNominalStringer(t)
						if m == nil {
							return true
						}
						methods[i] = m
						hasStringer = true
					}
					if hasStringer {
						c.nominalStringerPrints[n] = &nominalStringerPrintSite{scope, methods}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitNominalStringerPrintln(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	plan := e.c.nominalStringerPrints[n]
	if plan == nil {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, nominalStringerStdoutFeature+" mixes calls with potentially trapping operands")
	if len(n.Args) > 1 {
		for _, a := range n.Args {
			if arrayPrintEvaluatesCall(e.p, a) {
				plan.scope.prepare(e)
				for _, sibling := range n.Args {
					if !plan.scope.stable(e, sibling) && !plan.scope.directCall(e, sibling) {
						e.reject(sibling, nominalStringerStdoutFeature+" with sibling calls requires stable locals or direct calls over them")
					}
				}
				break
			}
		}
	}
	// First evaluate all the Go operands exactly once. Rendering starts
	// only after this succeeds: later arguments may trap or print.
	var b strings.Builder
	b.WriteString("{ ")
	for i, a := range n.Args {
		t := types.Default(types.Unalias(e.p.Info.TypeOf(a)))
		fmt.Fprintf(&b, "let _g_nominal_print_arg%d = %s; ", i, e.eval(a, t))
	}
	b.WriteString("let mut _g_nominal_print_out = Vec::<u8>::new(); ")
	for i, a := range n.Args {
		if i != 0 {
			b.WriteString("_g_nominal_print_out.push(b' '); ")
		}
		t := types.Default(types.Unalias(e.p.Info.TypeOf(a)))
		arg := fmt.Sprintf("_g_nominal_print_arg%d", i)
		switch {
		case plan.methods[i] != nil:
			render := e.emitStaticTestStringer(a, t, plan.methods[i], arg)
			fmt.Fprintf(&b, "_g_nominal_print_out.extend_from_slice((%s).bytes()); ", render)
		case goStr(t):
			fmt.Fprintf(&b, "_g_nominal_print_out.extend_from_slice(%s.bytes()); ", arg)
		default:
			fmt.Fprintf(&b, "_g_nominal_print_out.extend_from_slice(%s.to_string().as_bytes()); ", arg)
		}
	}
	b.WriteString("_g_nominal_print_out.push(b'\\n'); use std::io::Write as _; ")
	b.WriteString("let mut _g_nominal_print_dst = std::io::stdout().lock(); ")
	b.WriteString("let _ = _g_nominal_print_dst.write_all(&_g_nominal_print_out); let _ = _g_nominal_print_dst.flush(); }\n")
	return b.String()
}
