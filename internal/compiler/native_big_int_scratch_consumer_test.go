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

func TestNativeBigIntScratchConsumptionKeepsOwnerAndStagesOnce(t *testing.T) {
	src := `package role
import ("io"; "math/big")
type record struct {
	w interface { io.Writer; io.ByteWriter; io.StringWriter }
	buf [64]byte
	fn func([]byte, []byte)
}
func (e *record) direct(p, color []byte) {}
func palette() []byte { return []byte("one color") }
var color []byte
func abstract(e *record, n *big.Int) {
	e.w.Write(n.Append(e.buf[:0], 10))
}
func plain(e *record, n *big.Int) {
	e.direct(n.Append(e.buf[:0], 10), color)
}
func otherOwner(e, other *record, n *big.Int) {
	other.w.Write(n.Append(e.buf[:0], 10))
}
func dynamicTail(e *record, n *big.Int) {
	e.direct(n.Append(e.buf[:0], 10), palette())
}
func fieldCallable(e *record, n *big.Int) {
	e.fn(n.Append(e.buf[:0], 10), color)
}
func storedResult(e *record, n *big.Int) (int, error) {
	return e.w.Write(n.Append(e.buf[:0], 10))
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "encoder.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Implicits: map[ast.Node]types.Object{}}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := cfg.Check("example.invalid/encoder-scratch", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	shapes := proposeNativeBigIntShapes([]*Package{p})
	if len(shapes.scratch) != 6 || len(shapes.consumers) != 2 {
		t.Fatalf("expected all six inner capabilities but only two owned consumers, got %d and %d",
			len(shapes.scratch), len(shapes.consumers))
	}
	seen := map[string]bool{}
	for inner, plan := range shapes.consumers {
		left := ast.Unparen(plan.appendSite.window.X).(*ast.SelectorExpr)
		d := p.Info.Selections[left]
		if plan.appendSite != shapes.scratch[inner] || plan.scratch != d.Obj() || plan.owner != p.Info.Uses[left.X.(*ast.Ident)] ||
			plan.call.Args[0] != inner || p.Info.Selections[plan.selector].Obj() != plan.method {
			t.Fatal("consumer lost exact call, receiver or physical array binding")
		}
		tail := ""
		if plan.writerField != nil {
			if plan.writerField.Name() != "w" || plan.method.Name() != "Write" || plan.method.Pkg().Path() != "io" || plan.trailingBytes != nil {
				t.Fatal("interface consumer does not carry the original writer field and method")
			}
		} else {
			if plan.method.Name() != "direct" || plan.trailingBytes != pkg.Scope().Lookup("color") {
				t.Fatal("direct consumer does not carry the original concrete method and final Go argument")
			}
			tail = "capture_color_header()"
		}
		seen[plan.method.Name()] = true
		rust := renderNativeBigIntScratchConsumption(plan, "capture_writer_header()", "mutate_original_view()", tail,
			func(receiver, bytes, trailing string) string {
				if trailing != "" {
					trailing = ", " + trailing
				}
				return "deliver(" + receiver + ", " + bytes + trailing + ")"
			})
		want := "{ let _g_bigint_sink = capture_writer_header(); let _g_bigint_bytes = mutate_original_view(); "
		if tail != "" {
			want += "let _g_bigint_tail = capture_color_header(); "
		}
		want += "deliver(_g_bigint_sink, _g_bigint_bytes"
		if tail != "" {
			want += ", _g_bigint_tail"
		}
		if rust != want+") }" || strings.Count(rust, "mutate_original_view()") != 1 {
			t.Fatalf("receiver, original slice and dispatch were not staged exactly once: %q", rust)
		}
	}
	if !seen["Write"] || !seen["direct"] {
		t.Fatal("did not cover both admitted methods")
	}
}
