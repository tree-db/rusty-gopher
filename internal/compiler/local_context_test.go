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

func TestLocalContextTypedReaderPlan(t *testing.T) {
	// Pure compiler input, not executed: a fresh local cancellation
	// state retained by an ordinary Reader while the caller uses its
	// typed CancelFunc.
	const source = `package reader
import (
	"context"
	"io"
)
type reader struct {
	ctx context.Context
	delegate io.Reader
}
func wrap(ctx context.Context, delegate io.Reader) io.Reader {
	return &reader{ctx: ctx, delegate: delegate}
}
func (r *reader) Read(buf []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.delegate.Read(buf)
}
func probe(delegate io.Reader) {
	ctx, cancel := context.WithCancel(context.Background())
	wrapped := wrap(ctx, delegate)
	_ = wrapped
	cancel()
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "reader.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check("example.invalid/reader", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}

	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stockSignalContext: true, files: map[string][]byte{}}
	c.collectLocalContext()
	q := c.localContext
	if q == nil || len(q.imports) != 1 || len(q.bindings) != 2 || len(q.fields) != 1 || len(q.cancelVars) != 1 {
		t.Fatalf("expected only one exact stock Context import, two value origins, field and cancel: %#v", q)
	}
	seen := map[localContextOp]int{}
	for _, op := range q.calls {
		seen[op]++
	}
	if len(seen) != 4 || seen[localContextBackground] != 1 || seen[localContextWithCancel] != 1 ||
		seen[localContextErr] != 1 || seen[localContextCancel] != 1 {
		t.Fatalf("stock constructor/method/closure dispatch not retained: %v", seen)
	}
	// A plain comparable record and an exported I/O record are both
	// ordinary valid type shapes, but not eligible for Context's private
	// Reader carrier. Inspect types only, without emitting either shape.
	typeFile, err := parser.ParseFile(fs, "holder_types.go", `package guard
import ("context"; "io")
type plain struct { ctx context.Context }
type Public struct { ctx context.Context; delegate io.Reader }
func (*Public) Read(p []byte) (int, error) { return 0, nil }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	guardPkg, err := cfg.Check("example.invalid/guard", fs, []*ast.File{typeFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	guard := &Package{Type: guardPkg}
	for _, n := range []string{"plain", "Public"} {
		name := guardPkg.Scope().Lookup(n).(*types.TypeName)
		field := name.Type().Underlying().(*types.Struct).Field(0)
		if q.ioHolder(c, guard, name, field) != nil {
			t.Fatalf("unproved Context holder %s admitted", n)
		}
	}
	if got := c.emitLocalContext(); got != "pub mod go_context;\n" {
		t.Fatalf("missing local Context runtime module: %q", got)
	}
	rust := string(c.files["src/go_context.rs"])
	if !strings.Contains(rust, "Context(State::Leaf(shared.clone())), Cancel(shared)") ||
		!strings.Contains(rust, "flag.load(Ordering::Acquire)") ||
		!strings.Contains(rust, "self.0.store(true, Ordering::Release)") {
		t.Fatal("retained Context and Cancel must refer to one live cancellation flag")
	}
}
