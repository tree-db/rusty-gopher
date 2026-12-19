package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func typeLocalRuneMoveProbe(t *testing.T, filename string, src []byte) (*Package, map[string]*ast.FuncDecl) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	cfg := &types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := cfg.Check("example.invalid/rune-move", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	fns := map[string]*ast.FuncDecl{}
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok {
			fns[f.Name.Name] = f
		}
	}
	return &Package{Info: info, Type: pkg}, fns
}

func TestLocalRuneHeaderMoveTypedScope(t *testing.T) {
	p, fns := typeLocalRuneMoveProbe(t, "shape.go", []byte(`package test
type N int32
type Named []rune
type Record struct { Buffer []rune }
var Global []rune
var SharedRune rune
func sink() {}
func compute(r rune) rune { return r+1 }
func Direct(b []rune, r rune) []rune { b = append(b,r); return b }
func Repeated(b []int32, r int32, n int) []int32 {
 for i:=0;i<n;i++ { b = append(b,r) }; return b
}
func Fresh(r rune) []rune { var b []rune; b = append(b,r); return b }
func BackingCopy(b []int32, r int32) ([]int32,[]int32) {
 other := b; b = append(b,r); return b,other
}
func Shadow(b []rune, r rune) []rune {
 { var b []rune; b = append(b,r) }; return b
}
func Different(b, dst []rune, r rune) []rune { dst=append(b,r); return dst }
func DifferentShadow(b []rune,r rune) []rune {
 dst := b; { var b []rune; dst = append(b,r) }; return dst
}
func SelfRead(b []rune) []rune { b = append(b,b[0]); return b }
func Callback(b []rune,r rune) []rune { b=append(b,compute(r)); return b }
func NamedResult(r rune) (b []rune) { b=append(b,r); return }
func NamedSlice(b Named,r rune) Named { b=append(b,r); return b }
func NamedElem(b []N,r N) []N { b=append(b,r); return b }
func Literal(b []rune) []rune { b=append(b,1); return b }
func Constant(b []rune) []rune { const r rune=1; b=append(b,r); return b }
func GlobalHeader(r rune) { Global=append(Global,r) }
func GlobalValue(b []rune) []rune { b=append(b,SharedRune); return b }
func Conversion(b []rune,n int) []rune { b=append(b,rune(n)); return b }
func Spread(b,r []rune) []rune { b=append(b,r...); return b }
func Two(b []rune,r rune) []rune { b=append(b,r,r); return b }
func Parallel(b []rune,r rune,n int) []rune { b,n=append(b,r),n+1; return b }
func U32(b []uint32,r uint32) []uint32 { b=append(b,r); return b }
func Selector(s Record,r rune) Record { s.Buffer=append(s.Buffer,r); return s }
func Indexed(b [][]rune,r rune) [][]rune { b[0]=append(b[0],r); return b }
func ShadowBuiltin(b []rune,r rune,append func([]rune,rune)[]rune) []rune { b=append(b,r); return b }
func GroupedBuiltin(b []rune,r rune) []rune { b=(append)(b,r); return b }
func Addressed(b []rune,r rune) []rune { d:=&b; b=append(b,r); return *d }
func ScalarAddress(b []rune,r rune) []rune { d:=&r; b=append(b,r); _=d; return b }
func Capture(b []rune,r rune) []rune { d:=func(){ _=b }; b=append(b,r); d(); return b }
func Deferred(b []rune,r rune) []rune { defer sink(); b=append(b,r); return b }
func Concurrent(b []rune,r rune) []rune { go sink(); b=append(b,r); return b }
func Jump(b []rune,r rune) []rune { goto Next; Next: b=append(b,r); return b }
func (v Record) Method(b []rune,r rune) []rune { b=append(b,r); return b }
`))
	positive := map[string]bool{"Direct": true, "Repeated": true, "Fresh": true, "BackingCopy": true, "Shadow": true}
	if len(fns) != 34 {
		t.Fatalf("scope fixtures changed: got %d", len(fns))
	}
	for name, f := range fns {
		sig := p.Info.Defs[f.Name].Type().(*types.Signature)
		calls := planLocalRuneHeaderMoves(p, f, sig, nil)
		if (len(calls) == 1) != positive[name] || len(calls) > 1 {
			t.Errorf("%s: selected %d sites, want positive=%t", name, len(calls), positive[name])
		}
	}
	f := fns["Direct"]
	sig := p.Info.Defs[f.Name].Type().(*types.Signature)
	for i := 0; i < 2; i++ {
		if calls := planLocalRuneHeaderMoves(p, f, sig, map[*types.Var]bool{sig.Params().At(i): true}); len(calls) != 0 {
			t.Errorf("boxed parameter %d unexpectedly selected", i)
		}
	}
}

func TestLocalRuneHeaderMovePinnedSource(t *testing.T) {
	for _, one := range []struct {
		path string
		want string
	}{
		{filepath.Join(runtime.GOROOT(), "src", "unicode", "utf16", "utf16.go"), "decode"},
		{filepath.Join("..", "..", "upstream", "anchor-name-v100", "main.go"), ""},
	} {
		if one.want != "" && runtime.Version() != "go1.26.3" {
			// This source-layout assertion is for the supported heap profile.
			continue
		}
		src, err := os.ReadFile(one.path)
		if err != nil {
			t.Fatal(err)
		}
		p, fns := typeLocalRuneMoveProbe(t, one.path, src)
		found := 0
		for name, f := range fns {
			sig := p.Info.Defs[f.Name].Type().(*types.Signature)
			calls := planLocalRuneHeaderMoves(p, f, sig, nil)
			want := 0
			if name == one.want {
				want = 1
			}
			if len(calls) != want {
				t.Errorf("%s %s: selected %d sites want %d", one.path, name, len(calls), want)
			}
			for call, dst := range calls {
				v := ast.Unparen(call.Args[1]).(*ast.Ident)
				val := p.Info.Uses[v].(*types.Var)
				if dst.Name() != "buf" || val.Name() != "ar" {
					t.Errorf("pinned expected buf/ar binding; got %s/%s", dst.Name(), val.Name())
				}
				found++
			}
		}
		if (one.want != "") != (found == 1) {
			t.Errorf("%s: selected total = %d", one.path, found)
		}
	}
}
