package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryByteWindowSignatureAdmission(t *testing.T) {
	const code = `package windows
type PublicByteSlice = []uint8
type DefinedByteSlice []byte
type DefinedByte byte
type DefinedResult uint32
type Exact func([]byte) uint32
type Alias func(PublicByteSlice) uint32
type SliceNamed func(DefinedByteSlice) uint32
type ElementNamed func([]DefinedByte) uint32
type ResultNamed func([]byte) DefinedResult
type OtherWidth func([]byte) uint64
type Variadic func(...byte) uint32
type TwoArguments func([]byte, bool) uint32
type PriorScalar func(string) uint32
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "scope.go", code, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("example.invalid/byte-window-shapes", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	cases := []struct {
		name string
		handle, window bool
	}{
		{"Exact", true, true}, {"Alias", true, true},
		{"SliceNamed", false, false}, {"ElementNamed", false, false}, {"ResultNamed", false, false},
		{"OtherWidth", false, false}, {"Variadic", false, false}, {"TwoArguments", false, false},
		{"PriorScalar", true, false},
	}
	for _, tc := range cases {
		_, sig := e.functionHandle(pkg.Scope().Lookup(tc.name).Type())
		if (sig != nil) != tc.handle || ordinaryByteWindowSignature(sig) != tc.window {
			t.Errorf("%s: handle %v, byte window %v, want %v/%v", tc.name,
				sig != nil, ordinaryByteWindowSignature(sig), tc.handle, tc.window)
		}
	}
}

func TestOrdinaryByteWindowConversionDoesNotInvokeAType(t *testing.T) {
	const code = `package windows
type Hash func([]byte) uint32
type Alias func([]byte) uint32
func take(data []byte) uint32 { return uint32(len(data)) }
func run(data []byte, old Alias) uint32 {
	f := Hash(take)
	var nilHandle = Hash(nil)
	g := Hash(old)
	if nilHandle != nil {
		return 0
	}
	return f(data) + g(data)
}
func testBare() bool {
	return Hash(nil) == nil && nil != Alias(take)
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "convert.go", code, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	pkg, err := (&types.Config{}).Check("example.invalid/byte-window-conversion", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info}
	c := &Compiler{fs: fset, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	var calls []*ast.CallExpr
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "run" {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					calls = append(calls, call)
				}
				return true
			})
		}
	}
	wantTypes := []bool{true, true, true, false, false}
	if len(calls) != len(wantTypes) {
		t.Fatalf("got %d call expressions, want %d", len(calls), len(wantTypes))
	}
	for i, call := range calls {
		if isType := info.Types[call.Fun].IsType(); isType != wantTypes[i] {
			t.Fatalf("call %d: IsType = %v, want %v", i, isType, wantTypes[i])
		}
		got, ok := e.callFunctionHandle(call)
		if !ok {
			t.Fatalf("call %d: exact byte-window syntax wasn't emitted", i)
		}
		switch i {
		case 0:
			named := e.valueType(info.TypeOf(call.Fun), call)
			want := "{ let _g_byte_window_handle: " + named + " = Some(" +
				e.object(pkg.Scope().Lookup("take"), "take") + "); _g_byte_window_handle }"
			if got != want {
				t.Errorf("direct conversion: got %q, want %q", got, want)
			}
		case 1:
			named := e.valueType(info.TypeOf(call.Fun), call)
			want := "{ let _g_byte_window_handle: " + named + " = None; _g_byte_window_handle }"
			if got != want {
				t.Errorf("nil conversion: got %q, want %q", got, want)
			}
		case 2:
			if want := e.eval(call.Args[0], nil); got != want {
				t.Errorf("named handle conversion: got %q, want %q", got, want)
			}
		default:
			if !strings.Contains(got, "_g_func_value.expect(\"call of nil Go function\")(_g_func_arg)") {
				t.Errorf("runtime invocation %d used the conversion path: %q", i, got)
			}
		}
	}
	wantNilTests := map[token.Token]string{
		token.EQL: " = None; _g_byte_window_handle }).is_none()",
		token.NEQ: " = Some(" + e.object(pkg.Scope().Lookup("take"), "take") + "); _g_byte_window_handle }).is_some()",
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "testBare" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if expr, ok := n.(*ast.BinaryExpr); ok && wantNilTests[expr.Op] != "" {
				got, handled := e.ordinaryByteWindowNilTest(expr)
				if !handled || !strings.HasSuffix(got, wantNilTests[expr.Op]) {
					t.Errorf("bare conversion nil test %s lost its target type: %q", expr.Op, got)
				}
				delete(wantNilTests, expr.Op)
			}
			return true
		})
	}
	if len(wantNilTests) != 0 {
		t.Fatal("fixture did not exercise both bare named conversions")
	}
}
