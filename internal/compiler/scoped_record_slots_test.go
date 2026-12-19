package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

func TestScopedRecordSlotAdmission(t *testing.T) {
	const source = `package control
type row struct {
	s string
	b []byte
	i int
}
type alias = row
type public struct{ s string; i int }
type pointerField struct { s string; p *int }
type embedded struct { row; n int }
type tagged struct { s string ` + "`json:\"s\"`" + `; i int }
var saved *row
func (r *row) valid(word string) int { r.i++; r.b=append(r.b,byte(len(word))); return r.i }
func (r *row) read(n int) string { return r.s[n:] }
func (r *row) sliceAlias(b []byte) { r.b=b }
func (r *row) signed(n int) { r.i+=n }
func (r *row) address() *int { return &r.i }
func (r *row) escape() { saved=r }
func (r *row) forwarded() { r.valid("other") }
func (r *row) captured() { f:=func(){ r.i++ }; f() }
func (r *row) delayed() { defer func(){ r.i++ }() }
func (r *row) checked() bool { return r==nil }
func (r *row) whole() row { return *r }
func (r *row) ValueMethod() int { return r.i }
func (r row) value() int { return r.i }
func (r *pointerField) unsupported() int { return len(r.s) }
func (r *embedded) promoted() int { return r.n }
func (r *tagged) refuseTag() int { return r.i }
func helper(s string) string { return s }
func admit() string { x:=row{s:helper("abc")}; x.i=0; x.valid(x.s); return x.read(x.i-1) }
func parenthesized() int { x:=(row{s:"abc"}); return ((x).valid)("x") }
func shadowed() int { x:=row{s:"abc"}; { x:=row{s:"inner"}; _=x }; return x.valid("x") }
func fieldBacking() []byte { x:=row{s:"abc",b:make([]byte,1)}; x.valid(""); return x.b }
func two() int { x:=row{s:"a"}; y:=row{s:"b"}; return x.valid(y.s)+y.valid(x.s) }
func copied() int { x:=row{s:"abc"}; y:=x; return x.valid(y.s) }
func namedPointer() int { x:=row{s:"abc"}; p:=&x; return p.valid("x") }
func memberAddress() int { x:=row{s:"abc"}; p:=&x.i; return x.valid("x")+*p }
func memberSliceAddress() int { x:=row{s:"abc",b:make([]byte,1)}; p:=&x.b[0]; return x.valid("x")+int(*p) }
func methodValue() int { x:=row{s:"abc"}; f:=x.valid; return f("y") }
func assigns() int { x:=row{s:"abc"}; x=row{s:"xyz"}; return x.valid("x") }
func returns() row { x:=row{s:"abc"}; x.valid("x"); return x }
func deferUse() int { x:=row{s:"abc"}; defer helper("ignored"); return x.valid("x") }
func captureUse() int { x:=row{s:"abc"}; f:=func() string { return x.s }; return x.valid(f()) }
func gotoUse() int { x:=row{s:"abc"}; goto Target; Target: return x.valid("x") }
func callsMissingMethod() bool { x:=row{s:"abc"}; x.valid("x"); return x.checked() }
func valueCall() int { x:=row{s:"abc"}; x.valid("x"); return x.value() }
func aliases() int { x:=alias{s:"abc"}; return x.valid("x") }
func nested() int { { x:=row{s:"abc"}; return x.valid("x") } }
func multiDecl() int { x,y:=row{s:"abc"},7; return x.valid("x")+y }
func Box[T any](other T) int { x:=row{s:"abc"}; return x.valid("x") }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "proof.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{}
	pkg, err := cfg.Check("control", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Info: info, Type: pkg}
	proved := map[*types.Func]bool{}
	var methodNames []string
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok {
			if m := directScopedRecordMethod(p, f); m != nil {
				proved[m] = true
				methodNames = append(methodNames, m.Name())
			}
		}
	}
	if !slices.Equal(methodNames, []string{"valid", "read", "signed"}) {
		t.Fatalf("safe methods: %v", methodNames)
	}
	want := map[string][2]int{
		"admit": {1, 2}, "parenthesized": {1, 1}, "shadowed": {1, 1},
		"fieldBacking": {1, 1}, "two": {2, 2},
	}
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv != nil {
			continue
		}
		t.Run(f.Name.Name, func(t *testing.T) {
			pick := &scopedRecordSlots{
				decls: map[*ast.AssignStmt]*types.Var{}, calls: map[*ast.CallExpr]*types.Var{},
				methods: map[*types.Func]bool{},
			}
			pick.plan(p, f, proved)
			got := [2]int{len(pick.decls), len(pick.calls)}
			if got != want[f.Name.Name] {
				t.Fatalf("got scoped declaration/call counts %v; want %v", got, want[f.Name.Name])
			}
		})
	}
}
