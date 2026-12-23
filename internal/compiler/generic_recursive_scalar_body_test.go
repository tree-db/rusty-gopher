package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func recursiveBodyTestPackage(t *testing.T, path, nodeName, ownerName, ctorName, source string) (*Package, *recursiveScalarBodyFamily, *ast.FuncDecl) {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "component.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	list := []*ast.File{file}
	tp, err := (&types.Config{GoVersion: "go1.18"}).Check(path, fs, list, info)
	if err != nil {
		t.Fatal(err)
	}
	named := func(s string) *types.Named {
		x, err := types.Instantiate(nil, tp.Scope().Lookup(s).Type(), []types.Type{types.Typ[types.Int]}, true)
		if err != nil {
			t.Fatal(err)
		}
		return x.(*types.Named)
	}
	nd := checkedConcreteRecursiveScalarLayout(named(nodeName))
	od := checkedConcreteRecursiveScalarOwnerLayout(named(ownerName), nd)
	if nd == nil || od == nil {
		t.Fatal("expected the exact concrete node and strong outside owner")
	}
	q := &recursiveScalarBodyFamily{node: nd, owner: od, nodeSymbol: "ProbeNode", ownerSymbol: "ProbeOwner"}
	var ctor *ast.FuncDecl
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && info.Defs[f.Name] == tp.Scope().Lookup(ctorName) {
			ctor = f
		}
	}
	if ctor == nil {
		t.Fatal("constructor declaration is missing")
	}
	return &Package{GoPackage: GoPackage{ImportPath: path, Name: tp.Name()}, Type: tp, Info: info, Files: list}, q, ctor
}

func bodyForRecursiveTest(t *testing.T, lowered map[*ast.FuncDecl]string, s string) string {
	t.Helper()
	for f, x := range lowered {
		if f.Name.Name == s {
			return x
		}
	}
	t.Fatalf("missing compiler-owned body for %s", s)
	return ""
}

func assertRecursiveBodyOrder(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		i := strings.Index(body, p)
		if i < 0 {
			t.Fatalf("missing ordered body marker %q in remaining:\n%s", p, body)
		}
		body = body[i+len(p):]
	}
}

func TestConcreteRecursiveScalarBodyAliasesAndCallbackOrder(t *testing.T) {
	const source = `package probe
type Cell[V any] struct { Entry V; Prior, Later *Cell[V] }
type Owner[V any] struct { Start, End *Cell[V] }
func Start[V any]() *Owner[V] { return &Owner[V]{} }
func (h *Owner[V]) Add(x V) { h.Link(&Cell[V]{Entry: x}) }
func (h *Owner[V]) Link(n *Cell[V]) {
    n.Prior = h.End
    if h.End != nil { h.End.Later = n } else { h.Start = n }
    h.End = n
}
func (h *Owner[V]) First() *Cell[V] { return h.Start }
func (h *Owner[V]) Once(n *Cell[V]) {
    for n != nil { h.Add(n.Entry); return }
}
func (n *Cell[V]) Walk(cb func(*Cell[V])) {
    here := n
    for here != nil {
        cb(here)
        here = here.Later
    }
}
func (n *Cell[V]) WalkValue(cb func(V)) {
    here := n
    for here != nil {
        cb(here.Entry)
        here = here.Prior
    }
}
`
	check := func(s string) (map[*ast.FuncDecl]string, ast.Node) {
		p, q, ctor := recursiveBodyTestPackage(t, "example.invalid/component", "Cell", "Owner", "Start", s)
		return q.prepareRecursiveScalarBodies(p, ctor, "g_start_probe")
	}
	got, bad := check(source)
	if bad != nil || len(got) != 7 {
		t.Fatalf("complete renderer should return seven original typed bodies, got %d; rejection %T", len(got), bad)
	}
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Start"), "g_start_probe", "::new(ProbeOwner")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Add"), "let _g_graph_call_host", "::new_with(|| ProbeNode", "g_Entry:", "ProbeOwner::g_Link")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Link"), "let _g_graph_host", "let _g_graph_rhs", "g_End.clone()", "update_edge", "g_Prior",
		"if !", "g_End.clone()", "g_Later", " else ", "with_mut", "g_Start = _g_graph_rhs", "g_End = _g_graph_rhs")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "First"), "with", "g_Start.clone()")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Once"), "while !", "ProbeOwner::g_Add", "return;")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Walk"), "Option<&mut dyn FnMut(crate::go_recursive_record::RecursivePtr<ProbeNode>)>", "while !", "let _g_graph_arg", "as_deref_mut()", "load_edge", "g_Later")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "WalkValue"), "Option<&mut dyn FnMut(i64)>", "while !", "let _g_graph_arg", "g_Entry", "as_deref_mut()", "load_edge", "g_Prior")

	for _, negative := range []string{
		`func (h Owner[V]) ByValue() {}`,
		`func (n *Cell[V]) Store(cb func(*Cell[V])) { saved := cb; saved(n) }`,
		`func (n *Cell[V]) Snapshot() { _ = *n }`,
		`func (n *Cell[V]) Escape() { var v any = n; _ = v }`,
		`func (n *Cell[V]) Parallel(other *Cell[V]) { n.Prior, n.Later = other.Later, other.Prior }`,
		`func (n *Cell[V]) Deferred(cb func(*Cell[V])) { defer cb(n) }`,
	} {
		if x, at := check(source + "\n" + negative + "\n"); x != nil || at == nil {
			t.Fatalf("unsupported affected producer must block the whole family: %s", negative)
		}
	}
	for _, negative := range []string{
		`func (h *Owner[V]) TransitiveAlloc(n *Cell[V]) { for n != nil { h.Add(n.Entry); n = n.Later } }`,
		`func (n *Cell[V]) DirectAlloc() { for n != nil { scratch := &Cell[V]{Entry:n.Entry}; scratch.Prior = n; n = n.Later } }`,
		`func (n *Cell[V]) ConditionAlloc() { for (&Cell[V]{Entry:n.Entry}) != nil { n = n.Later } }`,
		`func (h *Owner[V]) RecursiveAlloc(x V) { h.Add(x); h.RecursiveAlloc(x) }`,
	} {
		p, q, ctor := recursiveBodyTestPackage(t, "example.invalid/component", "Cell", "Owner", "Start",
			source + "\n" + negative + "\n")
		var bodies []*ast.FuncDecl
		for _, d := range p.Files[0].Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
				bodies = append(bodies, fn)
			}
		}
		effect := q.unboundedRecursiveScalarResource(p, bodies)
		compiled, rejected := q.prepareRecursiveScalarBodies(p, ctor, "g_start_probe")
		if effect == nil || compiled != nil || rejected != effect {
			t.Fatalf("expected the actual arena-effect refusal, not unrelated shape rejection: %s (%T vs %T)", negative, rejected, effect)
		}
	}

}

func TestConcreteRecursiveScalarBodyRequiresAcyclicMethodCalls(t *testing.T) {
	const acyclic = `package probe
type Cell[V any] struct { Entry V; Prior, Later *Cell[V] }
type Owner[V any] struct { Start, End *Cell[V] }
func Start[V any]() *Owner[V] { return &Owner[V]{} }
func (n *Cell[V]) Walk(cb func(V)) {
    n.CheckNext()
    if n != nil { cb(n.Entry) }
}
func (n *Cell[V]) CheckNext() {
    if n != nil { n.Later.Right() }
}
func (n *Cell[V]) Right() {}
`
	check := func(s string) (map[*ast.FuncDecl]string, ast.Node) {
		p, q, ctor := recursiveBodyTestPackage(t, "example.invalid/component", "Cell", "Owner", "Start", s)
		return q.prepareRecursiveScalarBodies(p, ctor, "g_start_probe")
	}
	got, at := check(acyclic)
	if at != nil || len(got) != 4 {
		t.Fatalf("finite call nesting should preserve the complete typed family: bodies=%d, rejection=%T", len(got), at)
	}
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Walk"), "ProbeNode::g_CheckNext", "as_deref_mut()")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "CheckNext"), "load_edge", "ProbeNode::g_Right")
	for _, test := range []struct{ name, source string }{
		{"direct", strings.Replace(acyclic, "n.Later.Right()", "n.Later.CheckNext()", 1)},
		{"mutual", strings.Replace(acyclic, "Right() {}", "Right() { n.CheckNext() }", 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, at := check(test.source)
			d, ok := at.(*ast.FuncDecl)
			if got != nil || !ok || d.Name.Name != "CheckNext" {
				t.Fatalf("expected nonallocating method cycle refused at CheckNext, got %T (%v)", at, got)
			}
		})
	}
}
