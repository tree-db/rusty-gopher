package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestBulkByteFillAdmitsOnlyStableParametersAndWholeLoop(t *testing.T) {
	const src = `package p
type B byte
type Bytes []byte
func Fill(dst []byte, v byte){for i:=range dst{dst[i]=v}}
func Renamed(a []uint8, val uint8){for z:=range a{a[z]=val}}
func Computed(dst []byte,v byte){for i:=range dst{dst[i]=v+1}}
func Index(dst []byte,v byte){for i:=range dst{dst[i]=byte(i)}}
func Other(dst []byte,v byte){for i:=range dst{dst[0]=v;_ = i}}
func ReadAfterWrite(dst []byte,v byte){for i:=range dst{dst[i]=dst[0]}}
func SourceRebind(dst []byte,v byte){for i:=range dst{dst[i]=v;v++}}
func Captured(dst []byte,v byte){defer func(){v++}();for i:=range dst{dst[i]=v}}
func NilPanic(dst []byte,v byte){for i:=range dst{dst[i]=dst[100]}}
func IndexAssigned(dst []byte,v byte){var i int;for i=range dst{dst[i]=v}}
func OuterLabel(dst []byte,v byte){x:for i:=range dst{dst[i]=v;break x}}
func Defined(dst []B,v B){for i:=range dst{dst[i]=v}}
func Header(dst Bytes,v byte){for i:=range dst{dst[i]=v}}
func WithCall(dst []byte,v byte){for i:=range dst{dst[i]=side(v)}}
func side(i byte)byte{return i}
func Reverse(dst []byte,v byte){for i:=range dst{dst[len(dst)-1-i]=v}}
func Aliased(d,s []byte){for i:=range d{d[i]=s[0]}}
func Extra(dst []byte,v byte){ _=dst;for i:=range dst{dst[i]=v} }
func FromOutside(dst []byte,v byte){for i:=range dst{external[i]=v}}
var external []byte
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "fill.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	i := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	conf := types.Config{}
	pk, err := conf.Check("fill", fs, []*ast.File{f}, i)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Info: i, Type: pk}
	for _, x := range f.Decls {
		fn, ok := x.(*ast.FuncDecl)
		if !ok {
			continue
		}
		s := i.Defs[fn.Name].Type().(*types.Signature)
		want := fn.Name.Name == "Fill" || fn.Name.Name == "Renamed"
		e := Emitter{p: p}
		if (e.planByteFill(fn, s) != nil) != want {
			t.Errorf("unexpected admission for %s", fn.Name)
		}
		e.test = true
		if e.planByteFill(fn, s) != nil {
			t.Fatalf("test emitter: %s", fn.Name)
		}
		e.test = false
		e.genericName = "inst"
		if e.planByteFill(fn, s) != nil {
			t.Fatalf("instantiated emitter: %s", fn.Name)
		}
	}
}
