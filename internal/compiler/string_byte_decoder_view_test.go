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
		{name: "parenthesized reverse cursor", old: "for end :=", new: "var end int; for ((end)) =", want: true},
		{name: "last reverse initializer is length", old: "for end := len(s)", new: "var end int; for end, (end) = n, len(s)", want: true},
		{name: "last reverse initializer is unbounded", old: "for end := len(s)", new: "var end int; for end, (end) = len(s), n"},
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
			var pass byteDecoderViewPass
			if got := c.byteCapacityDecoderViews(p, conversion, parents, &pass); got != tc.want {
				t.Fatalf("admission %t, want %t", got, tc.want)
			}
		})
	}
}

func TestStringByteDecoderViewSourceReceiver(t *testing.T) {
	source := strings.Replace(stringByteDecoderViewSource, "func scan(s, other string, n int)", `type text string
func (s *text) grow() { *s += "x" }
func (s text) size() int { return len(s) }
func scan(s text, other string, n int)`, 1)
	for _, tc := range []struct {
		name string
		use  string
		want bool
	}{
		{name: "direct pointer receiver", use: "((s)).grow()"},
		{name: "bound pointer receiver", use: "grow := s.grow; grow()"},
		{name: "direct value receiver", use: "_ = s.size()", want: true},
		{name: "bound value receiver", use: "size := s.size; _ = size()", want: true},
		{name: "pointer method expression", use: "_ = (*text).grow", want: true},
		{name: "unrelated pointer receiver", use: "{ s := text(other); s.grow() }", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := strings.Replace(source, "b := []byte(s)", "b := []byte(s)\n\t"+tc.use, 1)
			c, p, conversion, parents := stringByteDecoderViewFixture(t, source)
			var pass byteDecoderViewPass
			if got := c.byteCapacityDecoderViews(p, conversion, parents, &pass); got != tc.want {
				t.Fatalf("admission %t, want %t", got, tc.want)
			}
		})
	}
}

func TestStringByteDecoderViewCursorReceiver(t *testing.T) {
	// Go cannot assign the nonconstant int from len(s) to a defined cursor
	// type. Check the write scan directly, with naturally checked selections.
	_, p, _, parents := stringByteDecoderViewFixture(t, `package example
type cursor int
func (n *cursor) grow() { *n++ }
func (n cursor) size() int { return int(n) }
func scan(s string) {
	b := []byte(s)
	_ = b
	var end cursor
	end.grow()
	increase := ((end)).grow
	increase()
	_ = end.size()
	_ = (*cursor).grow
}
`)
	fn := parents[1].(*ast.FuncDecl)
	b := byteDecoderViewBounds{info: p.Info, parent: parentNodes(fn.Body)}
	writes := 0
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, _ := ast.Unparen(selector.X).(*ast.Ident)
		if id == nil {
			return true
		}
		if b.write(id) == selector {
			writes++
			if selector.Sel.Name != "grow" {
				t.Errorf("unexpected receiver write through %s", selector.Sel.Name)
			}
		}
		return true
	})
	if writes != 2 {
		t.Fatalf("found %d cursor receiver writes, want 2", writes)
	}
}

func TestStringByteDecoderViewRejectsPackageCursor(t *testing.T) {
	source := strings.Replace(stringByteDecoderViewSource, "func scan", "var end int\nfunc scan", 1)
	source = strings.Replace(source, "for end :=", "for end =", 1)
	c, p, conversion, parents := stringByteDecoderViewFixture(t, source)
	var pass byteDecoderViewPass
	if c.byteCapacityDecoderViews(p, conversion, parents, &pass) {
		t.Fatal("a package variable was used to prove the upper bound")
	}
}

func TestStringByteDecoderViewChecksCurrentAST(t *testing.T) {
	c, p, conversion, parents := stringByteDecoderViewFixture(t, stringByteDecoderViewSource)
	var first, second byteDecoderViewPass
	if !c.byteCapacityDecoderViews(p, conversion, parents, &first) {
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
	if c.byteCapacityDecoderViews(p, conversion, parents, &second) {
		t.Fatal("stale checked operand authorized a changed view")
	}
}

func TestStringByteDecoderViewSharesFunctionFacts(t *testing.T) {
	c, p, _, parents := stringByteDecoderViewFixture(t, `package example
import codec "unicode/utf8"
func scan(s, other string) {
	checked := []byte(s)
	exposed := []byte(s)
	unbounded := []byte(other)
	checkedCopy := checked
	exposedCopy := exposed
	for i := range s {
		_, _ = codec.DecodeRune(checkedCopy[i:])
		_, _ = codec.DecodeRune(exposedCopy[i:])
		_, _ = codec.DecodeRune(unbounded[i:])
	}
	_ = cap(exposedCopy)
}
`)
	file := p.Files[0]
	fn := parents[1].(*ast.FuncDecl)
	check := func(pass *byteDecoderViewPass, want []bool) *byteDecoderViewBounds {
		t.Helper()
		var facts *byteDecoderViewBounds
		for i, expected := range want {
			binding := fn.Body.List[i].(*ast.AssignStmt)
			conversion := binding.Rhs[0].(*ast.CallExpr)
			parents := []ast.Node{file, fn, fn.Body, binding}
			if got := c.byteCapacityDecoderViews(p, conversion, parents, pass); got != expected {
				t.Errorf("conversion %d admission %t, want %t", i, got, expected)
			}
			current := (*pass)[fn]
			if current == nil || len(*pass) != 1 {
				t.Fatal("expected one function's shared facts")
			}
			if facts != nil && current != facts {
				t.Fatal("facts were rebuilt for another conversion in the same function")
			}
			facts = current
		}
		return facts
	}
	var before, after byteDecoderViewPass
	first := check(&before, []bool{true, false, false})

	// Change which conversion feeds cap through a checked alias. Both
	// operands retain their checked object identities at the new use.
	checked := fn.Body.List[3].(*ast.AssignStmt)
	exposed := fn.Body.List[4].(*ast.AssignStmt)
	checked.Rhs[0], exposed.Rhs[0] = exposed.Rhs[0], checked.Rhs[0]
	if second := check(&after, []bool{false, true, false}); second == first {
		t.Fatal("a later traversal reused stale function facts")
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
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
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
