package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"testing"
)

func TestBorrowedByteLeafTypedScope(t *testing.T) {
	const scope = `package p
type rec struct{ field []byte }
var shared []byte
var global byte
func bit(s []byte, i int) bool { return (s[i>>3] & (1<<uint(i&7))) != 0 }
func scalar(s []byte, i int) byte { return s[i] ^ 2 }
func extra(s []byte, i int) byte { return s[i] ^ s[i+1] }
func callbackBody(s []byte, i int) byte { return use(s, i) }
func use(s []byte, i int) byte { return s[i] }
func takesAddress(s []byte, i int) *byte { return &s[i] }
func escapes(s []byte, i int) []byte { return s[i:] }
func mutates(s []byte, i int) byte { s[i] = 1; return s[i] }
func rebound(s []byte, i int) byte { s = shared; return s[i] }
func globals(s []byte, i int) byte { return s[i] ^ global }
func noIndex(s []byte, i int) int { return cap(s) + i }
func Exported(s []byte,i int) byte { return s[i] }
func later(s *[]byte) int { *s=shared; return 0 }
func value(s []byte, i int) bool { return bit(s, i) }
func field(r rec, i int) bool { return bit(r.field, i) }
func aliases(s []byte, i int) bool { alias := s; alias[0] = 1; return (bit)(s, i) }
func constant(s []byte) byte { return scalar(s, 0) }
func dynamic(s []byte) bool { return bit(s, later(&s)) }
func globalArg(i int) bool { return bit(shared, i) }
func globalPeer(s []byte) bool { return bit(s, int(global)) }
func indirect(r *rec,i int) bool { return bit(r.field, i) }
func unstable(s []byte,i int) bool { return bit(s[0:], i) }
func shadowed(s []byte,i int) bool { bit := func(_ []byte,_ int) bool {return false}; return bit(s,i) }
func addressed(s []byte,i int) bool { f := bit; return f(s,i) }
func callback(s []byte,i int) bool { return func() bool { return bit(s,i) }() }
func deferred(s []byte,i int) { defer bit(s,i) }
`
	const external = `package p; func elsewhere(s []byte, i int) bool { return bit(s,i) }`
	fs := token.NewFileSet()
	a, err := parser.ParseFile(fs, "one.go", scope, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := parser.ParseFile(fs, "two.go", external, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{}
	pkg, err := cfg.Check("fixture.test/borrow", fs, []*ast.File{a, b}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, GoPackage: GoPackage{ImportPath: pkg.Path()}}
	plan := &borrowedByteLeaves{functions: map[*types.Func]*borrowedByteLeaf{}, calls: map[*ast.CallExpr]borrowedByteLeafCall{}}
	collectBorrowedByteLeavesInFile(p, a, plan)
	collectBorrowedByteLeavesInFile(p, b, plan)
	for _, d := range a.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		wants := map[string]bool{"bit": true, "scalar": true, "use": true}
		if got := planBorrowedByteLeaf(p, f) != nil; got != wants[f.Name.Name] {
			t.Errorf("%s leaf=%v, want %v", f.Name.Name, got, wants[f.Name.Name])
		}
	}
	selected := map[string]string{}
	for _, file := range []*ast.File{a, b} {
		for _, d := range file.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(f.Body, func(n ast.Node) bool {
				callExpr, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if call := plan.calls[callExpr]; call.leaf != nil {
					suffix := ""
					if call.field != nil {
						suffix = "." + call.field.Name()
					}
					selected[f.Name.Name] = call.leaf.fn.Name() + ":" + call.base.Name() + suffix
				}
				return true
			})
		}
	}
	want := map[string]string{"callbackBody": "use:s", "value": "bit:s", "field": "bit:r.field", "aliases": "bit:s", "constant": "scalar:s"}
	if !reflect.DeepEqual(want, selected) {
		t.Fatalf("borrowed calls %v, want %v", selected, want)
	}

	// The planner does not know emitter storage; a boxed caller variable
	// must fall back even if the AST call shape initially qualified.
	var snapshot *ast.CallExpr
	for _, d := range a.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == "value" {
			snapshot = f.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
		}
	}
	if snapshot == nil {
		t.Fatal("missing call fixture")
	}
	wantSig := info.TypeOf(snapshot.Fun).(*types.Signature)
	e := Emitter{c: &Compiler{borrowedByteLeaves: plan}, p: p}
	if got := e.borrowedByteLeafCall(snapshot, wantSig); got != "__rg_borrow_byte_leaf_g_bit(&g_s, g_i)" {
		t.Errorf("call emission %q contains a clone or the wrong place", got)
	}
	e.slots = map[*types.Var]bool{plan.calls[snapshot].base: true}
	if got := e.borrowedByteLeafCall(snapshot, wantSig); got != "" {
		t.Errorf("boxed source must preserve ordinary snapshot call, got %q", got)
	}
}
