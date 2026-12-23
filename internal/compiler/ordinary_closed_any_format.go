package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// An unbound singleton's typed value is available only at a proved use of
// that very local scrutinee. Restrict the proof to the arm's whole
// single-return computation, with no prior statement or effectful sibling.
// Do not synthesize runtime panic/recover behavior for unchecked assertions.
func (e Emitter) ordinaryAnyGuardedReturn(plan *ordinaryAnySwitch, arm *ordinaryAnyArm) *ast.TypeAssertExpr {
	if arm.binding != nil || len(arm.clause.List) != 1 || len(arm.clause.Body) != 1 {
		return nil
	}
	want := e.p.Info.TypeOf(arm.clause.List[0])
	if recursiveAnyScalarTag(want) == "" {
		return nil
	}
	src, _ := workerUse(e.p, plan.source).(*types.Var)
	if src == nil || src.Pkg() != e.p.Type || src.Parent() == e.p.Type.Scope() || e.slots[src] {
		return nil
	}
	ret, ok := arm.clause.Body[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	isAssertion := func(expr ast.Expr) *ast.TypeAssertExpr {
		x, _ := ast.Unparen(expr).(*ast.TypeAssertExpr)
		if x == nil || x.Type == nil || workerUse(e.p, x.X) != src ||
			!types.Identical(e.p.Info.TypeOf(x.Type), want) ||
			!types.Identical(e.p.Info.TypeOf(x), want) {
			return nil
		}
		return x
	}
	if x := isAssertion(ret.Results[0]); x != nil {
		return x
	}
	call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if call == nil || !e.ordinaryAnyFmtCall(call, "Sprint") {
		return nil
	}
	var found *ast.TypeAssertExpr
	for _, a := range call.Args {
		if x := isAssertion(a); x != nil && found == nil {
			found = x
		} else if e.p.Info.Types[a].Value == nil {
			return nil
		}
	}
	return found
}

// A mixed graph shares one runtime enum. Prove a locally boxed argument
// cannot have come from a recursive collection (including via a captured
// binding or an address-taken alias). This does not infer a restriction
// from a package name or from that package's other switches.
func (e Emitter) ordinaryAnyFmtScalarLocal(expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.slots[v] {
		return false
	}
	definedAt := e.c.fs.File(v.Pos())
	if definedAt == nil {
		return false
	}
	checked := e.p.Info
	isUse := func(x ast.Expr) bool {
		id, _ := ast.Unparen(x).(*ast.Ident)
		return id != nil && checked.ObjectOf(id) == v
	}
	var scalar, otherWrite bool
	for _, file := range e.p.Files {
		if e.c.fs.File(file.Pos()) != definedAt {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.ValueSpec:
				if len(n.Names) != 1 || checked.Defs[n.Names[0]] != v || len(n.Values) > 1 {
					break
				}
				if len(n.Values) == 0 || e.nilLiteral(n.Values[0]) {
					scalar = true
				} else if t := checked.TypeOf(n.Values[0]); t != nil {
					scalar = recursiveAnyScalarTag(types.Default(t)) != ""
				}
			case *ast.AssignStmt:
				for _, place := range n.Lhs {
					otherWrite = otherWrite || isUse(place)
				}
			case *ast.RangeStmt:
				if n.Tok == token.ASSIGN {
					otherWrite = otherWrite || isUse(n.Key) || isUse(n.Value)
				}
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					otherWrite = otherWrite || isUse(n.X)
				}
			}
			return !otherWrite
		})
	}
	return scalar && !otherWrite
}

func (e Emitter) ordinaryAnyFmtCall(n *ast.CallExpr, operation string) bool {
	// Match only the exact typed call; argument proof is done at emission.
	// A guarded scalar assertion must be recognized even in a mixed graph.
	if e.c.recursiveScalarAny || !e.c.ordinaryAnyPackages[e.p.Type] ||
		n.Ellipsis.IsValid() || len(n.Args) == 0 || len(n.Args) > 32 {
		return false
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" ||
		f.Pkg().Scope().Lookup(operation) != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) {
		return false
	}
	switch operation {
	case "Sprint":
		return sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
	case "Println":
		return sig.Results().Len() == 2 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) &&
			goError(sig.Results().At(1).Type())
	}
	return false
}

func (e Emitter) ordinaryAnyFmt(n *ast.CallExpr, operation string) string {
	if !e.ordinaryAnyFmtCall(n, operation) {
		return ""
	}
	mixed := len(e.c.ordinaryAnyCollectionPackages) != 0
	tagged := false
	for _, a := range n.Args {
		t := e.p.Info.TypeOf(a)
		if e.ordinaryAnyType(t) {
			if mixed && !e.ordinaryAnyFmtScalarLocal(a) {
				return ""
			}
			tagged = true
		} else if !e.nilLiteral(a) && (t == nil || recursiveAnyScalarTag(types.Default(t)) == "") {
			return ""
		}
	}
	if operation == "Println" && !tagged {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "ordinary closed any formatting mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(n.Args, "ordinary closed any formatting mixes calls with potentially trapping operands")
	e.checkStableScalarSnapshots(n.Args, "ordinary closed any formatting sibling effects require stable scalars")
	e.markFloat()
	e.c.usesGoShortestFloat, e.c.usesDefaultFloatPrint64 = true, true
	var out strings.Builder
	out.WriteString("{ ")
	// All argument values are captured before any output. Rendering this
	// exact builtin set has no user callbacks.
	for i, a := range n.Args {
		fmt.Fprintf(&out, "let _g_any_arg%d = %s; ", i, e.eval(a, types.Universe.Lookup("any").Type()))
	}
	for i := range n.Args {
		fmt.Fprintf(&out, "let (_g_any_str%d, _g_any_text%d) = match _g_any_arg%d { ", i, i, i)
		fmt.Fprintf(&out, "%s::Nil => (false, crate::go_string::Str::new(b\"<nil>\")),", ordinaryAnyRustType)
		for _, v := range recursiveAnyTags {
			render := "false, crate::go_string::display(value)"
			switch v.name {
			case "Str":
				render = "true, value"
			case "Float64":
				render = "false, { let mut bytes=Vec::new(); crate::go_string::append_go_shortest_f64(&mut bytes,value); crate::go_string::Str::new(&bytes) }"
			}
			fmt.Fprintf(&out, "%s::%s(value) => (%s),", ordinaryAnyRustType, v.name, render)
		}
		if mixed {
			out.WriteString("_ => unreachable!(\"checked scalar formatting value\"),")
		}
		out.WriteString("}; ")
	}
	if operation == "Println" {
		out.WriteString("crate::go_string::line(&[")
		for i := range n.Args {
			fmt.Fprintf(&out, "_g_any_text%d,", i)
		}
		out.WriteString("]); }\n")
		return out.String()
	}
	out.WriteString("let mut _g_any_bytes = Vec::new(); ")
	for i := range n.Args {
		if i > 0 {
			fmt.Fprintf(&out, "if !_g_any_str%d && !_g_any_str%d { _g_any_bytes.push(b' '); } ", i-1, i)
		}
		fmt.Fprintf(&out, "_g_any_bytes.extend_from_slice(_g_any_text%d.bytes()); ", i)
	}
	out.WriteString("crate::go_string::Str::new(&_g_any_bytes) }")
	return out.String()
}

