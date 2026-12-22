package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// Only type-check and inspect safe Go shapes. The ordinary division is
// guarded and no witness in this unit is lowered, executed, or made to fail.
func TestReadAtLeastExactOrderPlan(t *testing.T) {
	const source = `package local
import (
	"io"
	"strings"
)
func take(n, _ int) int { return n }
func ReadAtLeast(_ io.Reader, _ []byte, min int) (int, error) { return min, nil }
func nameOnly(r io.Reader) int { n, _ := ReadAtLeast(r, make([]byte,1), 1); return n }
func zero(r io.Reader) int { n, _ := io.ReadAtLeast(r, make([]byte,1), 0); return n }
func short(r io.Reader) int { n, _ := io.ReadAtLeast(r, make([]byte,1), 2); return n }
func active(r io.Reader, min int) int { n, _ := io.ReadAtLeast(r, make([]byte,2), min); return n }
func hop(r io.Reader) int { return active(r, 1) }
func dynamicNil(r io.Reader, min int) int { n, _ := io.ReadAtLeast(r, nil, min); return n }
func dynamicLiteral(r io.Reader, min int) int { n, _ := io.ReadAtLeast(r, []byte{}, min); return n }
func dynamicMake(r io.Reader, min int) int { n, _ := io.ReadAtLeast(r, make([]byte,0,4), min); return n }
func dynamicEmptyEval(r io.Reader, min int) int {
	n, _ := io.ReadAtLeast(r, make([]byte, 0, hop(r)), min)
	return n
}
func dynamicEmptyOrder(divisor, min int) int {
	if divisor == 0 { return 0 }
	return take(120/divisor, dynamicMake(ordinaryReader(), min))
}
func stockReader() *strings.Reader { return strings.NewReader("abc") }
func guardedArray(n, _ int, _ *[2]int) int { return n }
func arrayOverlap(d int, a *[2]int) int {
	if d == 0 { return 0 }
	return guardedArray(takeReader(120/d, strings.NewReader("ordinary")), hop(ordinaryReader()), a)
}
func ordinaryReader() io.Reader { return stockReader() }
func emptyFullNil() int { n, _ := io.ReadFull(nil, nil); return n }
func emptyFullLiteral(r io.Reader) int { n, _ := io.ReadFull(r, []byte{}); return n }
func emptyFullMake(r io.Reader) int { n, _ := io.ReadFull(r, make([]byte, 0, 2)); return n }
func emptyFullEval(r io.Reader) int {
	n, _ := io.ReadFull(r, make([]byte, 0, hop(r)))
	return n
}
func nonemptyFull(r io.Reader) int { n, _ := io.ReadFull(r, make([]byte, 1)); return n }
func unknownFull(r io.Reader, window []byte) int { n, _ := io.ReadFull(r, window); return n }
func emptyFullOrder(divisor int) int {
	if divisor == 0 { return 0 }
	return take(120/divisor, emptyFullNil())
}
func emptyFullEvalOrder(divisor int) int {
	if divisor == 0 { return 0 }
	return take(120/divisor, emptyFullEval(ordinaryReader()))
}
func zeroEval(r io.Reader) int {
	n, _ := io.ReadAtLeast(r, make([]byte, hop(r)), 0)
	return n
}
func takeReader(n int, _ *strings.Reader) int { return n }
func nestedDetached(divisor int) int {
	if divisor == 0 { return 0 }
	return take(takeReader(120/divisor, strings.NewReader("ordinary")), hop(ordinaryReader()))
}
func mixed(divisor int) int {
	if divisor == 0 { return 0 }
	return take(120/divisor, hop(ordinaryReader()))
}
func isolated(divisor int) int {
	if divisor == 0 { return 0 }
	left := 120/divisor
	right := hop(ordinaryReader())
	return take(left, right)
}
func knownShort(divisor int) int {
	if divisor == 0 { return 0 }
	return take(120/divisor, short(ordinaryReader()))
}
func nonzero() int { return 2 }
var divisor = nonzero()
var packageMixed = take(120/divisor, hop(ordinaryReader()))
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "read_at_least_order.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default(), GoVersion: "go1.26"}
	owner, err := cfg.Check("example.invalid/read-at-least", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: owner, Files: []*ast.File{file}, Info: info}
	c := &Compiler{root: ".", fs: fs, pkgs: map[string]*Package{owner.Path(): p},
		stockRegularReadIO: true, stockStringByte: true}
	c.collectReadAtLeastOrder()
	e := Emitter{c: c, p: p}
	if c.readAtLeastCallees == nil || c.stringReaderSeekCallees != nil || c.byteSliceSortCallees != nil {
		t.Fatal("the new summary was not independently active")
	}
	for _, tc := range []struct {
		name  string
		reach bool
	}{
		{"nameOnly", false}, {"zero", false}, {"short", false},
		{"dynamicNil", false}, {"dynamicLiteral", false}, {"dynamicMake", false}, {"dynamicEmptyOrder", false},
		{"active", true}, {"hop", true}, {"zeroEval", true}, {"dynamicEmptyEval", true},
		{"stockReader", false}, {"ordinaryReader", false},
		{"emptyFullNil", false}, {"emptyFullLiteral", false}, {"emptyFullMake", false}, {"emptyFullOrder", false},
		{"emptyFullEval", true}, {"nonemptyFull", true}, {"unknownFull", true},
	} {
		f := owner.Scope().Lookup(tc.name).(*types.Func)
		if got, found := c.readAtLeastCallees[f]; !found || got != tc.reach {
			t.Errorf("%s: ReadAtLeast reachability = %t, found %t; want %t", tc.name, got, found, tc.reach)
		}
	}

	check := func(label string, root ast.Node, initializer, expected bool) {
		t.Helper()
		var division *ast.BinaryExpr
		ast.Inspect(root, func(n ast.Node) bool {
			if b, ok := n.(*ast.BinaryExpr); ok && b.Op == token.QUO {
				division = b
			}
			return true
		})
		if division == nil {
			t.Fatalf("%s: missing valid guarded shape", label)
		}
		got := func() (rejection any) {
			defer func() { rejection = recover() }()
			if initializer {
				e.checkClosedInitializerFeatureOrder(root.(ast.Expr))
			} else {
				e.checkMapOrder(root)
			}
			return nil
		}()
		if !expected {
			if got != nil {
				t.Fatalf("%s: disjoint or sequenced operands refused: %v", label, got)
			}
			return
		}
		r, ok := got.(Reject)
		pos := fs.Position(division.Pos())
		detail := readAtLeastOrderDiagnostic
		if label == "arrayOverlap" {
			detail = "array pointer sibling expressions mix calls with potentially trapping operands"
		}
		if !ok || r.Code != "unsupported" || r.Detail != detail ||
			r.Line != pos.Line || r.Column != pos.Column {
			t.Fatalf("%s: want checked I/O sibling diagnostic at %s; got %#v", label, pos, got)
		}
	}
	for _, node := range file.Decls {
		switch n := node.(type) {
		case *ast.FuncDecl:
			switch n.Name.Name {
			case "mixed", "arrayOverlap", "emptyFullEvalOrder":
				check(n.Name.Name, n.Body, false, true)
			case "isolated", "knownShort", "nestedDetached", "dynamicEmptyOrder", "emptyFullOrder":
				check(n.Name.Name, n.Body, false, false)
			}
		case *ast.GenDecl:
			if n.Tok == token.VAR {
				for _, raw := range n.Specs {
					v := raw.(*ast.ValueSpec)
					if v.Names[0].Name == "packageMixed" {
						check("packageMixed", v.Values[0], true, true)
					}
				}
			}
		}
	}
}
