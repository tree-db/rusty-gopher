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

const stringByteDecoderViewSource = `package example
import codec "unicode/utf8"
func scan(s, other string, n int) {
	b := []byte(s)
	header := b
	for i := range s {
		at := i
		_, _ = codec.DecodeRune(header[at:])
	}
	for end := len(s); end > 0; {
		top := end
		_, width := codec.DecodeLastRune(b[:top])
		end -= width
	}
}
`

func TestStringByteDecoderViewBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{name: "both directions and immutable copies", want: true},
		{name: "explicit zero low bound", old: "b[:top]", new: "b[0:top]", want: true},
		{name: "existing reverse cursor", old: "for end :=", new: "var end int; for end =", want: true},
		{name: "conditional continue", old: "top := end", new: "if n == 0 { continue }; top := end", want: true},
		{name: "changed header", old: "header := b", new: "header := b; if n != 0 { header = []byte(other) }"},
		{name: "write through a copy", old: "header := b", new: "header := b; if n != 0 { header[0] = 0 }"},
		{name: "escaping header", old: "header := b", new: "header := b; defer func() { _ = len(header) }()"},
		{name: "visible capacity", old: "header := b", new: "header := b; _ = cap(header)"},
		{name: "different string", old: "range s", new: "range other"},
		{name: "source reassigned", old: "header := b", new: "header := b; if n != 0 { s = other }"},
		{name: "address of source", old: "header := b", new: "header := b; _ = &s"},
		{name: "changed range index", old: "at := i", new: "at := i; if n != 0 { at++ }"},
		{name: "unknown decoder", old: "at := i", new: "at := i; f := codec.DecodeRune; _, _ = f(header[at:])"},
		{name: "shadowed package", old: "at := i", new: "at := i; codec := struct{ DecodeRune func([]byte)(rune,int) }{codec.DecodeRune}"},
		{name: "nonzero low bound", old: "b[:top]", new: "b[1:top]"},
		{name: "full slice", old: "b[:top]", new: "b[:top:top]"},
		{name: "unconstrained upper bound", old: "top := end\n\t\t_, width := codec.DecodeLastRune(b[:top])", new: "_ = end; _, width := codec.DecodeLastRune(b[:n])"},
		{name: "unconstrained initial cursor", old: "end := len(s)", new: "end := n"},
		{name: "wrong initial string", old: "end := len(s)", new: "end := len(other)"},
		{name: "increasing upper bound", old: "end -= width", new: "end += width"},
		{name: "unconstrained width", old: "end -= width", new: "width = n; end -= width"},
		{name: "address of width", old: "end -= width", new: "_ = &width; end -= width"},
		{name: "loop condition lacks positivity", old: "end > 0", new: "end != n"},
		{name: "preloop upper bound copy", old: "for end := len(s); end > 0; {\n\t\ttop := end", new: "top := n; for end := len(s); end > 0; {"},
		{name: "in-loop upper bound rebind", old: "top := end", new: "top := end; if n != 0 { top = n }"},
		{name: "additional cursor write", old: "end -= width", new: "if n > 0 { end = n }; end -= width"},
		{name: "cursor address escapes before init", old: "for end := len(s); end > 0; {", new: "var end int; pointer := &end; for end = len(s); end > 0; { *pointer = n"},
		{name: "cursor changed in closure", old: "for end := len(s); end > 0; {", new: "var end int; set := func() { end = n }; for end = len(s); end > 0; { set()"},
		{name: "label can repeat decoder and update", old: "top := end", new: "again: top := end; if n != 0 { goto again }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := stringByteDecoderViewSource
			if tc.old != "" {
				source = strings.Replace(source, tc.old, tc.new, 1)
			}
			c, p, conversion, parents := stringByteDecoderViewFixture(t, source)
			if got := c.byteCapacityDecoderViews(p, conversion, parents); got != tc.want {
				t.Fatalf("admission %t, want %t", got, tc.want)
			}
		})
	}
}

func TestStringByteDecoderViewRejectsPackageCursor(t *testing.T) {
	source := strings.Replace(stringByteDecoderViewSource, "func scan", "var end int\nfunc scan", 1)
	source = strings.Replace(source, "for end :=", "for end =", 1)
	c, p, conversion, parents := stringByteDecoderViewFixture(t, source)
	if c.byteCapacityDecoderViews(p, conversion, parents) {
		t.Fatal("a package variable was used to prove the upper bound")
	}
}

func TestStringByteDecoderViewChecksCurrentAST(t *testing.T) {
	c, p, conversion, parents := stringByteDecoderViewFixture(t, stringByteDecoderViewSource)
	if !c.byteCapacityDecoderViews(p, conversion, parents) {
		t.Fatal("unmodified view was not proved")
	}
	ast.Inspect(p.Files[0], func(n ast.Node) bool {
		if s, ok := n.(*ast.SliceExpr); ok && s.High != nil {
			old := s.High.(*ast.Ident)
			// Same spelling and position, without a checked object at this
			// new AST operand. No stale site or name may authorize it.
			s.High = &ast.Ident{Name: old.Name, NamePos: old.NamePos}
		}
		return true
	})
	if c.byteCapacityDecoderViews(p, conversion, parents) {
		t.Fatal("stale checked operand authorized a changed view")
	}
}

func stringByteDecoderViewFixture(t *testing.T, source string) (*Compiler, *Package, *ast.CallExpr, []ast.Node) {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "scan.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	config := types.Config{Importer: importer.Default()}
	checked, err := config.Check("example.test/views", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	fn := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
	binding := fn.Body.List[0].(*ast.AssignStmt)
	call := binding.Rhs[0].(*ast.CallExpr)
	pkg := &Package{Type: checked, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, hasStandardAuditUTF8: true}
	return c, pkg, call, []ast.Node{file, fn, fn.Body, binding}
}
