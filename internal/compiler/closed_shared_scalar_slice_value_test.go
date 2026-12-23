package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestConcreteSharedScalarSliceValueRetainsDirectHeader(t *testing.T) {
	const src = `package source
type Plane[T any] struct { width int; storage []T; height int }
type Similar[T any] struct { width int; storage []T; height int }
type Duplicated[T any] struct { width int; left, right []T }
type Fixed[T any] struct { width int; storage []int }
type Pointer[T any] struct { width int; storage *[]T }
type Metadata int
type Nominal[T any] struct { width Metadata; storage []T }
type Visible[T any] struct { Width int; storage []T }
type HeaderOnly[T any] struct { storage []T }
type MetadataOnly[T any] struct { width, height int }
type DefinedByte uint8
func selectFields(p Plane[byte], other Similar[byte], pr *Plane[byte], ints Plane[int]) {
    _, _, _, _, _, _ = p.width, p.storage, p.height, other.storage, pr.storage, ints.storage
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "metadata.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}}
	p, err := (&types.Config{GoVersion: "go1.18"}).Check("example.invalid/metadata", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	inst := func(n string, arg types.Type) types.Type {
		t.Helper()
		typ, err := types.Instantiate(nil, p.Scope().Lookup(n).Type(), []types.Type{arg}, true)
		if err != nil {
			t.Fatal(err)
		}
		return typ
	}
	b := checkedConcreteSharedScalarSliceValue(inst("Plane", types.Universe.Lookup("byte").Type()))
	i := checkedConcreteSharedScalarSliceValue(inst("Plane", types.Typ[types.Int]))
	if b == nil || i == nil || b.sliceSlot != 1 || i.sliceSlot != 1 {
		t.Fatal("expected exact scalar slice between its two copied metadata fields")
	}
	for _, v := range []struct {
		layout *concreteSharedScalarSliceValue
		elem   string
	}{{b, "u8"}, {i, "i64"}} {
		body := v.layout.rustDecl("Plane")
		fields := "pub(crate) g_width: i64,\npub(crate) g_storage: crate::go_slice::Slice<" + v.elem + ">,\npub(crate) g_height: i64,\n"
		if !strings.Contains(body, "#[derive(Clone, Debug, Default)]") || !strings.Contains(body, fields) {
			t.Fatalf("expected value metadata and one shared slice header, got:\n%s", body)
		}
	}
	accepted, rejected := 0, 0
	for sel, pick := range info.Selections {
		field, slice := b.directField(pick)
		switch sel.X.(*ast.Ident).Name {
		case "p":
			if field == nil || field.Name() != sel.Sel.Name || slice != (sel.Sel.Name == "storage") {
				t.Fatal("wrong checked field")
			}
			accepted++
		default:
			if field != nil || slice {
				t.Fatal("foreign, implicit pointer, or other concrete receiver gained value field authority")
			}
			rejected++
		}
	}
	if accepted != 3 || rejected != 3 {
		t.Fatalf("tested %d admitted and %d refused typed selections", accepted, rejected)
	}
	for _, name := range []string{"Duplicated", "Fixed", "Pointer", "Nominal", "Visible", "HeaderOnly", "MetadataOnly"} {
		if checkedConcreteSharedScalarSliceValue(inst(name, types.Typ[types.Int])) != nil {
			t.Fatalf("admitted out-of-scope layout %s", name)
		}
	}
	if checkedConcreteSharedScalarSliceValue(inst("Plane", p.Scope().Lookup("DefinedByte").Type())) != nil ||
		checkedConcreteSharedScalarSliceValue(p.Scope().Lookup("Plane").Type()) != nil {
		t.Fatal("admitted named scalar element or unspecialized family")
	}
}

func TestConcreteSharedScalarSliceCountedLoopKeepsPostOutsideShadow(t *testing.T) {
	const src = `package source
func loop[E any](storage []E, limit, step int) {
	for i := 0; i < limit; i += step {
		i := storage[:]
		step := i[:]
		if len(i) < len(step) {
			return
		}
	}
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "shadow.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := (&types.Config{GoVersion: "go1.18"}).Check("example.invalid/shadow", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	f := file.Decls[0].(*ast.FuncDecl)
	loop := f.Body.List[0].(*ast.ForStmt)
	sig := info.Defs[f.Name].(*types.Func).Type().(*types.Signature)
	init := loop.Init.(*ast.AssignStmt)
	post := loop.Post.(*ast.AssignStmt)
	i := info.Defs[init.Lhs[0].(*ast.Ident)]
	if info.Uses[post.Lhs[0].(*ast.Ident)] != i ||
		info.Uses[post.Rhs[0].(*ast.Ident)] != sig.Params().At(2) ||
		info.Defs[loop.Body.List[0].(*ast.AssignStmt).Lhs[0].(*ast.Ident)] == i ||
		info.Defs[loop.Body.List[1].(*ast.AssignStmt).Lhs[0].(*ast.Ident)] == sig.Params().At(2) {
		t.Fatal("the typed control must have distinct inner bindings and original post variables")
	}
	leaf := &sharedValueLeaf{
		e:      Emitter{p: &Package{Type: pkg, Info: info}},
		formal: sig.TypeParams().At(0),
		locals: map[*types.Var]sharedValueKind{
			sig.Params().At(0): sharedValueSlice,
			sig.Params().At(1): sharedValueInt,
			sig.Params().At(2): sharedValueInt,
		},
	}
	out := leaf.countedLoop(loop)
	at := strings.Index(out, "while ")
	if at < 0 {
		t.Fatalf("an ordinary typed counted loop refused: %q", out)
	}
	scope := strings.Index(out[at:], "{")
	if scope < 0 || !strings.HasPrefix(out[at+scope+1:], "\n{\nlet g_i = ") ||
		!strings.Contains(out, "\nlet g_step = ") ||
		!strings.HasSuffix(out, "}\ng_i = g_i.wrapping_add(g_step);\n}\n}\n") {
		t.Fatalf("the iteration post must use the outer bindings after the body block, got:\n%s", out)
	}
}

func TestClosedSharedValueUnitChecksBuiltinFallbackInSelectedTests(t *testing.T) {
	const production = `package source
type Plane[E any] struct { width int; height int; storage []E }
func New[E any](width, height int) Plane[E] {
	return Plane[E]{width: width, height: height, storage: make([]E, width*height)}
}
func (a Plane[E]) Row() []E { return a.storage[:] }
`
	const selected = `package source
import "testing"
func TestDirect(t *testing.T) {
	a := New[int](2, 1)
	s := a.Row()
	_ = len(s)
}
func TestParenthesized(t *testing.T) {
	a := New[int](2, 1)
	s := a.Row()
	_ = (len)(s)
}
`
	const root = "/checked"
	fs := token.NewFileSet()
	prod, err := parser.ParseFile(fs, root+"/source.go", production, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	tests, err := parser.ParseFile(fs, root+"/source_test.go", selected, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	files := []*ast.File{prod, tests}
	pkg, err := (&types.Config{Importer: importer.Default(), GoVersion: "go1.18"}).Check(
		"example.invalid/source", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{
		GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name(), GoFiles: []string{"source.go"}},
		Type: pkg, Info: info, Files: files,
	}
	c := &Compiler{fs: fs, root: root, pkgs: map[string]*Package{p.ImportPath: p}}
	c.closedSharedValueUnit = c.prepareClosedSharedValueUnitKernel(p)
	c.usesSlice = true
	if q := c.closedSharedValueUnit; len(q.constructors) != 2 || len(q.methods) != 2 {
		t.Fatal("expected a real prepared factory and slice-producing method for each selected test")
	}
	call := func(decl ast.Decl) *ast.CallExpr {
		t.Helper()
		x := decl.(*ast.FuncDecl).Body.List[2].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		id := ast.Unparen(x.Fun).(*ast.Ident)
		if info.Uses[id] != types.Universe.Lookup("len") || info.Types[x].Value != nil {
			t.Fatal("need the same nonconstant Go builtin at both call sites")
		}
		return x
	}
	e := Emitter{c: c, p: p}
	if out := e.eval(call(tests.Decls[1]), nil); !strings.Contains(out, "g_s") || !strings.HasSuffix(out, ").len()") {
		t.Fatalf("direct slice length no longer uses the normal lowering: %q", out)
	}
	parenthesized := call(tests.Decls[2])
	defer func() {
		got, ok := recover().(Reject)
		want := "parenthesized builtin is not lowered with " + closedSharedValueUnitLoadMode + ": len"
		pos := fs.Position(parenthesized.Pos())
		if !ok || got.Code != "unsupported" || got.Path != "source_test.go" ||
			got.Line != pos.Line || got.Column != pos.Column || got.Detail != want {
			t.Fatalf("expected the exact closed-mode fallback rejection, got %#v", got)
		}
	}()
	e.eval(parenthesized, nil)
}

func TestPreparedSharedSliceBodyChecksEachOrdinaryOperandGroup(t *testing.T) {
	const src = `package source
type Plane[E any] struct { width, height int; cells []E }
func (a Plane[E]) Mark(i int, v E) int { a.cells[i] = v; return i }
func (a Plane[E]) Pick(item E, i int) int { return i }
func (a Plane[E]) WidthFor(v E) int { return a.width }
func (a Plane[E]) Echo(v E) E { return v }
func (a Plane[E]) One(i int) int { return a.WidthFor(a.cells[i]) }
func (a Plane[E]) Commit(i int, v E) { a.cells[i] = a.Echo(v) }
func (a Plane[E]) Short(i, j int, v E) bool {
	return len(a.cells[i:]) > 0 && a.Mark(j, v) > 0
}
func (a Plane[E]) CallPair(i, j int, v E) int {
	return a.Pick(a.cells[i], a.Mark(j, v))
}
func (a Plane[E]) BinaryPair(i, j int, v E) int {
	return len(a.cells[i:]) + a.Mark(j, v)
}
func (a Plane[E]) AssignPair(i, j int, v E) int {
	i, j = len(a.cells[i:]), a.Mark(j, v)
	return i + j
}
func (a Plane[E]) CopyPair(i, j int, v E) {
	copy(a.cells[i:], a.cells[:a.Mark(j, v)])
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "sibling_order.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	pkg, err := (&types.Config{GoVersion: "go1.18"}).Check("example.invalid/order", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	typ, err := types.Instantiate(nil, pkg.Scope().Lookup("Plane").Type(), []types.Type{types.Typ[types.Int]}, true)
	if err != nil {
		t.Fatal(err)
	}
	row := checkedConcreteSharedScalarSliceValue(typ)
	if row == nil {
		t.Fatal("expected same typed shape as the prepared methods")
	}
	bodies := e.prepareSharedValueSliceBodies(row, "ProbePlane")
	want := map[string]bool{
		"Mark": true, "Pick": true, "WidthFor": true, "Echo": true,
		"One": true, "Commit": true, "Short": true,
		"CallPair": false, "BinaryPair": false, "AssignPair": false, "CopyPair": false,
	}
	for _, d := range f.Decls {
		if m, ok := d.(*ast.FuncDecl); ok {
			supported, listed := want[m.Name.Name]
			if !listed || e.preparedSharedSliceOrder(m.Body) != supported || (bodies[m].code != "") != supported {
				t.Fatalf("wrong typed order admission for %s (want %t)", m.Name.Name, supported)
			}
			delete(want, m.Name.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing methods in order census: %v", want)
	}
}
