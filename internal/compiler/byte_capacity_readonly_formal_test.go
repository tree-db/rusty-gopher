package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestByteCapacityReadOnlyFormal(t *testing.T) {
	const src = `package proof
func leaf(p []byte) int { q:=string(p[0:]); return len(q) }
func chain(p []byte) int { if len(p)==0 {return 0}; return leaf(p[1:]) }
func preCap(p []byte) int { return cap(p) }
func writes(p []byte) int { p[0]=0; return len(p) }
func high(p []byte) int { return leaf(p[:cap(p)]) }
func cycle(p []byte) int { if len(p)==0 {return 0}; return cycle(p[1:]) }
func leaks(p []byte) int { saved:=p; return cap(saved) }
func returns(p []byte) []byte { return p }
func Good(s string) int { return chain([]byte(s)) }
func Cap(s string) int { return preCap([]byte(s)) }
func Mutation(s string) int { return writes([]byte(s)) }
func High(s string) int { return high([]byte(s)) }
func Cycle(s string) int { return cycle([]byte(s)) }
func Alias(s string) int { return leaks([]byte(s)) }
func Returns(s string) []byte { return returns([]byte(s)) }
`
	fs:=token.NewFileSet()
	file,err:=parser.ParseFile(fs,"control.go",src,0); if err!=nil {t.Fatal(err)}
	info:=&types.Info{
		Types:map[ast.Expr]types.TypeAndValue{},
		Uses:map[*ast.Ident]types.Object{},
		Defs:map[*ast.Ident]types.Object{},
		Selections:map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg,err:=(&types.Config{}).Check("proof",fs,[]*ast.File{file},info)
	if err!=nil {t.Fatal(err)}
	p:=&Package{Type:pkg,Info:info,Files:[]*ast.File{file}}
	c:=&Compiler{pkgs:map[string]*Package{"proof":p}}
	cases:=0
	for _, raw:=range file.Decls {
		fn:=raw.(*ast.FuncDecl)
		if !ast.IsExported(fn.Name.Name) {continue}
		x:=fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
		conv:=x.Args[0].(*ast.CallExpr)
		if got,want:=c.byteCapacityReadOnlyConversion(p,conv,[]ast.Node{x}),fn.Name.Name=="Good"; got!=want {
			t.Errorf("%s: readonly conversion proof %v, want %v",fn.Name.Name,got,want)
		}
		cases++
	}
	if cases!=7 {t.Fatalf("checked %d cases; want 7",cases)}
}

// A small diamond checks that a completed leaf is consulted rather than
// traversed afresh, and that no result persists to a new conversion.
func TestByteCapacityReadOnlyFormalMemo(t *testing.T) {
	const src = `package proof
func leaf(p []byte) int { return len(p) }
func left(p []byte) int {return leaf(p)}
func right(p []byte) int {return leaf(p[0:])}
func diamond(p []byte) int {return left(p) + right(p)}
func First(s string) int {return diamond([]byte(s))}
func Second(s string) int {return diamond([]byte(s))}
func unchecked(p []byte) int {return cap(p)}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "diamond.go", src, 0)
	if err != nil {t.Fatal(err)}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{}).Check("proof", fs, []*ast.File{file}, info)
	if err != nil {t.Fatal(err)}
	p := &Package{Type:pkg,Info:info,Files:[]*ast.File{file}}
	c := &Compiler{pkgs:map[string]*Package{"proof":p}}
	decl := map[string]*ast.FuncDecl{}
	for _, raw := range file.Decls {
		f := raw.(*ast.FuncDecl)
		decl[f.Name.Name] = f
	}
	call := func(name string) (*ast.CallExpr, *ast.CallExpr) {
		f := decl[name].Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
		return f, f.Args[0].(*ast.CallExpr)
	}
	first, form := call("First")
	proof := newByteCapacityReadonlyProof()
	if !c.byteCapacityReadonlyArgument(p, form, first, proof) {
		t.Fatal("the small shared-read diamond refused")
	}
	if len(proof.active) != 0 || len(proof.completed) != 4 {
		t.Fatalf("unbalanced proof state: %d active, %d completed", len(proof.active), len(proof.completed))
	}
	for _, name := range []string{"leaf","left","right","diamond"} {
		obj := info.Defs[decl[name].Name].(*types.Func)
		formal := obj.Type().(*types.Signature).Params().At(0)
		if !proof.completed[formal] { t.Errorf("missing completed proof for %s", name) }
	}
	// Test-only invalidation of the leaf's typed len node to its sibling
	// cap builtin. The first proof must retain completed nodes, but the
	// next conversion must evaluate its own typed graph and refuse.
	lenCall := decl["leaf"].Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	id := lenCall.Fun.(*ast.Ident)
	info.Uses[id] = types.Universe.Lookup("cap")
	// Remove just the outer formal's positive result, so retained leaf
	// and branch entries are needed rather than the top-level cache.
	for _, name := range []string{"diamond","left","right"} {
		obj := info.Defs[decl[name].Name].(*types.Func)
		delete(proof.completed, obj.Type().(*types.Signature).Params().At(0))
	}
	if !c.byteCapacityReadonlyArgument(p, form, first, proof) {
		t.Fatal("shared completed leaf was re-walked")
	}
	second, form := call("Second")
	if c.byteCapacityReadOnlyConversion(p, form, []ast.Node{second}) {
		t.Fatal("completed proof escaped its conversion")
	}
}
