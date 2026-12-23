package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPreparedConcreteLocalBuilderFormatsOwnsOnlyTypedScalarSinks(t *testing.T) {
	const source = `package builder
import (
    "fmt"
    "strings"
)
type Box[T any] struct { value T }
type Custom int
func (Custom) String() string { return "text, not a number" }
func (x Box[T]) Render() string {
    var b strings.Builder
    b.WriteByte('[')
    fmt.Fprint(&b, x.value)
    b.WriteString("]")
    return b.String()
}
func (x Box[T]) Capture() string {
    var b strings.Builder
    call := func(){ b.WriteString("other") }
    fmt.Fprint(&b, x.value)
    call()
    return b.String()
}
func (x Box[T]) Forward(out func(*strings.Builder)) string {
    var b strings.Builder
    fmt.Fprint(&b, x.value)
    out(&b)
    return b.String()
}
func Legacy(x string) string {
    var b strings.Builder
    fmt.Fprint(&b, x)
    return b.String()
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "builder.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	p, err := (&types.Config{Importer: importer.Default(), GoVersion: "go1.18"}).Check("example.invalid/builder", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	pkg := &Package{GoPackage: GoPackage{ImportPath: p.Path(), Name: p.Name()}, Type: p, Info: info, Files: []*ast.File{file}}
	c := &Compiler{pkgs: map[string]*Package{p.Path(): pkg}, standardFmtErrors: true}
	e := Emitter{p: pkg, c: c}
	methods := map[string]*ast.FuncDecl{}
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok {
			methods[f.Name.Name] = f
		}
	}
	for _, arg := range []types.BasicKind{types.Int, types.Uint8} {
		for _, method := range []string{"Render", "Capture", "Forward"} {
			fn := methods[method]
			param := info.Defs[fn.Name].(*types.Func).Type().(*types.Signature).RecvTypeParams().At(0)
			special := e
			special.genericActual = map[*types.TypeParam]types.Type{param: types.Typ[arg]}
			plans := special.prepareConcreteLocalBuilderFormats(fn)
			if method != "Render" {
				if len(plans) != 0 {
					t.Fatalf("%s acquired a captured or forwarded Builder", method)
				}
				continue
			}
			if len(plans) != 1 {
				t.Fatalf("expected exactly one checked scalar fmt write, got %d", len(plans))
			}
			for _, x := range plans {
				if x.typ != types.Typ[arg] || x.owner.Name() != "b" {
					t.Fatal("lost exact local owner or instantiated scalar type")
				}
			}
		}
	}
	fn := methods["Render"]
	param := info.Defs[fn.Name].(*types.Func).Type().(*types.Signature).RecvTypeParams().At(0)
	nominal := e
	nominal.genericActual = map[*types.TypeParam]types.Type{param: p.Scope().Lookup("Custom").Type()}
	if len(nominal.prepareConcreteLocalBuilderFormats(fn)) != 0 || len(e.prepareConcreteLocalBuilderFormats(fn)) != 0 {
		t.Fatal("formatted a nominal Stringer or an unsubstituted type formal as an intrinsic scalar")
	}
	if len(c.localBuilderFormats) != 0 || c.usesStringBuilder || c.usesStringBuilderText {
		t.Fatal("preview registered ordinary sites or activated the runtime")
	}
	e.planLocalBuilderFormats(methods["Legacy"])
	if len(c.localBuilderFormats) != 1 {
		t.Fatalf("legacy exact string route changed: %d plans", len(c.localBuilderFormats))
	}
}
