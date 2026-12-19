package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const plainSlicePrintGraph = "native plain slice Println"

type plainSlicePrintScope struct {
	fn       *ast.FuncDecl
	unstable map[*types.Var]bool
}

// Defined slices/elements may dispatch fmt methods; only the builtin
// representation is eligible (including aliases identical to it).
func plainSlicePrintElem(t types.Type) types.BasicKind {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return types.Invalid
	}
	for _, k := range []types.BasicKind{types.Int, types.String} {
		if types.Identical(s.Elem(), types.Typ[k]) {
			return k
		}
	}
	return types.Invalid
}

func plainPrintlnIdentity(f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" || f.Pkg().Scope().Lookup("Println") != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	return !(sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()))
}

func (e Emitter) plainPrintlnArgs(n *ast.CallExpr) (valid, hasSlice bool) {
	return e.plainPrintlnArgsWithRagged(n, false)
}

func (e Emitter) plainPrintlnArgsWithRagged(n *ast.CallExpr, ragged bool) (valid, hasSlice bool) {
	for _, a := range n.Args {
		t := e.p.Info.TypeOf(a)
		if plainSlicePrintElem(t) != types.Invalid || ragged && plainRaggedIntPrint(t) {
			hasSlice = true
			continue
		}
		b, ok := types.Unalias(t).(*types.Basic)
		if !ok || b.Kind() == types.Uintptr || b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) == 0 {
			return false, false
		}
	}
	return true, hasSlice
}

func (e Emitter) plainSlicePrintSite(n *ast.CallExpr) bool {
	if n.Ellipsis.IsValid() || len(n.Args) == 0 || e.c.pkgs["fmt"] != nil || !plainPrintlnIdentity(e.c.standardImportedFunc(e.p, n)) {
		return false
	}
	valid, hasSlice := e.plainPrintlnArgsWithRagged(n, true)
	return valid && hasSlice
}

func (c *Compiler) collectPlainSlicePrints() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.plainSlicePrints = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[p.ImportPath] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Name.Name == "init" {
					continue
				}
				obj, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					if stmt, ok := n.(*ast.ExprStmt); ok {
						if call, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && e.plainSlicePrintSite(call) {
							c.plainSlicePrints[call] = scope
						}
					}
					return true
				})
			}
		}
	}
}

// Go orders calls left-to-right but does not pin ordinary reads relative to
// those calls. A direct call cannot rebind another function's plain local
// unless its address or a capturing closure is available. Reading the
// backing contents, unlike copying this header, is deferred until after
// all Println operands have run.
func (s *plainSlicePrintScope) prepare(e Emitter) {
	if s.unstable != nil {
		return
	}
	s.unstable = map[*types.Var]bool{}
	check := func(x ast.Expr) {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v, ok := e.p.Info.ObjectOf(id).(*types.Var); ok {
				s.unstable[v] = true
			}
		}
	}
	ast.Inspect(s.fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				check(n.X)
			}
		case *ast.FuncLit:
			ast.Inspect(n.Body, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok {
					check(id)
				}
				return true
			})
			return false
		}
		return true
	})
}

func (s *plainSlicePrintScope) stable(e Emitter, x ast.Expr) bool {
	x = ast.Unparen(x)
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	id, ok := x.(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() &&
		v.Pos() > s.fn.Pos() && v.Pos() < s.fn.End() && !e.slots[v] && !s.unstable[v]
}

func (s *plainSlicePrintScope) directCall(e Emitter, x ast.Expr) bool {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := e.p.Info.ObjectOf(id).(*types.Func)
	if !ok || fn.Pkg() != e.p.Type || e.p.Type.Scope().Lookup(id.Name) != fn {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != len(call.Args) {
		return false
	}
	for _, a := range call.Args {
		if !s.stable(e, a) {
			return false
		}
	}
	return true
}

func (e Emitter) emitPlainSlicePrint(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	scope := e.c.plainSlicePrints[n]
	feature := plainSlicePrintGraph
	literalSiblings := false
	if alias := e.c.closedPrintlnCalls[n]; alias != nil {
		scope, feature = alias, closedPrintlnAliasFeature
		nonconstant := 0
		for _, a := range n.Args {
			if e.p.Info.Types[a].Value == nil {
				nonconstant++
			}
		}
		// With at most one nonconstant evaluation, a sibling constant
		// cannot read mutable state, trap, or introduce an ordering choice.
		literalSiblings = nonconstant <= 1
	}
	if scope == nil {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, feature+" mixes calls with potentially trapping operands")
	if len(n.Args) > 1 && !literalSiblings {
		for _, a := range n.Args {
			if arrayPrintEvaluatesCall(e.p, a) {
				scope.prepare(e)
				for _, sibling := range n.Args {
					if !scope.stable(e, sibling) && !scope.printTotalHeaderOperand(e, sibling) && !scope.directCall(e, sibling) && !e.c.exactRegexpPrintOperand(sibling) {
						e.reject(sibling, feature+" with sibling calls requires stable local operands or direct calls over them")
					}
				}
				break
			}
		}
	}
	e.c.usesSlice, e.c.usesPlainSlicePrint = true, true
	var out strings.Builder
	out.WriteString("{ ")
	for i, a := range n.Args {
		t := types.Default(types.Unalias(e.p.Info.TypeOf(a)))
		fmt.Fprintf(&out, "let _g_slice_arg%d = %s; ", i, e.eval(a, t))
	}
	out.WriteString("let mut _g_slice_stdout = Vec::<u8>::new(); ")
	for i, a := range n.Args {
		if i != 0 {
			out.WriteString("_g_slice_stdout.push(b' '); ")
		}
		t := e.p.Info.TypeOf(a)
		if plainRaggedIntPrint(t) {
			e.c.usesPlainRaggedIntPrint = true
			fmt.Fprintf(&out, "crate::go_slice::append_print_ragged_ints(&mut _g_slice_stdout, &_g_slice_arg%d); ", i)
			continue
		}
		switch plainSlicePrintElem(t) {
		case types.Int:
			fmt.Fprintf(&out, "crate::go_slice::append_print_ints(&mut _g_slice_stdout, &_g_slice_arg%d); ", i)
		case types.String:
			fmt.Fprintf(&out, "crate::go_slice::append_print_strings(&mut _g_slice_stdout, &_g_slice_arg%d); ", i)
		default:
			if goStr(t) {
				fmt.Fprintf(&out, "_g_slice_stdout.extend_from_slice(_g_slice_arg%d.bytes()); ", i)
			} else {
				fmt.Fprintf(&out, "crate::go_slice::append_print_scalar(&mut _g_slice_stdout, _g_slice_arg%d); ", i)
			}
		}
	}
	out.WriteString("_g_slice_stdout.push(b'\\n'); crate::go_slice::write_plain_slice_stdout(&_g_slice_stdout); };\n")
	return out.String()
}

const plainSlicePrintRuntime = `
fn append_plain_slice<T: Clone + Default>(out: &mut Vec<u8>, value: &Slice<T>, mut append: impl FnMut(&mut Vec<u8>, &T)) {
    out.push(b'[');
    value.with_values(|items| {
        for (i, item) in items.iter().enumerate() {
            if i != 0 { out.push(b' '); }
            append(out, item);
        }
    });
    out.push(b']');
}
pub(crate) fn append_print_scalar(out: &mut Vec<u8>, value: impl std::fmt::Display) {
    use std::io::Write as _;
    write!(out, "{}", value).unwrap();
}
pub(crate) fn append_print_ints(out: &mut Vec<u8>, value: &Slice<i64>) {
    append_plain_slice(out, value, |out, item| append_print_scalar(out, item));
}
pub(crate) fn append_print_strings(out: &mut Vec<u8>, value: &Slice<crate::go_string::Str>) {
    append_plain_slice(out, value, |out, item| out.extend_from_slice(item.bytes()));
}
pub(crate) fn write_plain_slice_stdout(bytes: &[u8]) {
    use std::io::Write as _;
    let _ = std::io::stdout().lock().write_all(bytes);
}
`
