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

// A checked positive reader shape used only as compiler input.
const localContextReaderPlanSource = `package reader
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

func checkedLocalContextTest(t *testing.T, source string) (*Compiler, *Package, *ast.File, *types.Config) {
	t.Helper()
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
	cfg := &types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check("example.invalid/reader", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}

	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stockSignalContext: true, files: map[string][]byte{}}
	return c, p, f, cfg
}

func TestLocalContextTypedReaderPlan(t *testing.T) {
	c, _, _, cfg := checkedLocalContextTest(t, localContextReaderPlanSource)
	fs := c.fs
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

// An additional valid positive: both cancelables have their own direct
// Background parent and retain the same ordinary Reader path.
const localContextSiblingPlanSource = `
func checkSiblings(delegate io.Reader) {
	first, stopFirst := context.WithCancel(context.Background())
	second, stopSecond := context.WithCancel(context.Background())
	_ = wrap(first, delegate)
	_ = wrap(second, delegate)
	stopFirst()
	stopSecond()
}
`

// The only source parsed here is the valid positive Reader and its ordinary
// sibling case. Vary one typed relation in memory and query the full
// collector. Do not create, translate or execute a negative program.
func TestLocalContextCollectorBoundaries(t *testing.T) {
	for _, name := range []string{
		"direct Background parent only",
		"cancel out of direct invocation",
		"explicit cancel placement",
		"exact Context method",
	} {
		t.Run(name, func(t *testing.T) {
			c, p, f, _ := checkedLocalContextTest(t, localContextReaderPlanSource+localContextSiblingPlanSource)
			c.collectLocalContext()
			plan := c.localContext
			if plan == nil || len(plan.cancelVars) != 3 || len(plan.bindings) != 4 || len(plan.calls) != 10 ||
				len(plan.fields) != 1 || len(plan.imports) != 1 {
				t.Fatalf("real collector must first admit both independent siblings and the original Reader: %#v", plan)
			}
			var pair, read *ast.FuncDecl
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok {
					switch fn.Name.Name {
					case "checkSiblings":
						pair = fn
					case "Read":
						read = fn
					}
				}
			}
			if pair == nil || read == nil {
				t.Fatal("checked positive AST declarations not found")
			}
			statements := pair.Body.List
			left := statements[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			right := statements[1].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			leftParent := left.Args[0].(*ast.CallExpr)
			rightParent := right.Args[0].(*ast.CallExpr)
			stop := statements[4].(*ast.ExprStmt).X.(*ast.CallExpr)
			if leftParent == rightParent || plan.calls[leftParent] != localContextBackground ||
				plan.calls[rightParent] != localContextBackground || plan.calls[left] != localContextWithCancel ||
				plan.calls[right] != localContextWithCancel || plan.calls[stop] != localContextCancel {
				t.Fatal("positive must retain two separately typed direct parents and an explicit known CancelFunc")
			}
			cloneUse := func(old *ast.Ident) *ast.Ident {
				// Preserve checked identity without sharing one AST node
				// between two parents in the compiler's parent map.
				copy := *old
				p.Info.Uses[&copy] = p.Info.Uses[old]
				p.Info.Types[&copy] = p.Info.Types[old]
				return &copy
			}
			switch name {
			case "direct Background parent only":
				use := statements[2].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr).Args[0].(*ast.Ident)
				v, _ := p.Info.Uses[use].(*types.Var)
				if !plan.bindings[v] || !types.Identical(p.Info.TypeOf(use), p.Info.TypeOf(rightParent)) {
					t.Fatal("use an already checked local Context of the same parent type")
				}
				right.Args[0] = cloneUse(use)
			case "cancel out of direct invocation":
				cancel := stop.Fun.(*ast.Ident)
				v, _ := p.Info.Uses[cancel].(*types.Var)
				if !plan.cancelVars[v] || plan.kind(p.Info.TypeOf(cancel)) != "Cancel" {
					t.Fatal("use a reference to the actual checked CancelFunc, not a same-named stand-in")
				}
				pair.Body.List = append(statements, &ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN,
					Rhs: []ast.Expr{cloneUse(cancel)},
				})
			case "explicit cancel placement":
				statements[4] = &ast.DeferStmt{Defer: stop.Pos(), Call: stop}
			case "exact Context method":
				call := read.Body.List[0].(*ast.IfStmt).Init.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
				selected := call.Fun.(*ast.SelectorExpr)
				old := p.Info.Selections[selected]
				other := types.NewMethodSet(p.Info.TypeOf(selected.X)).Lookup(nil, "Done")
				if plan.calls[call] != localContextErr || old == nil || other == nil ||
					old.Kind() != types.MethodVal || other.Kind() != old.Kind() ||
					len(old.Index()) != 1 || len(other.Index()) != 1 ||
					old.Obj().Name() != "Err" || other.Obj().Name() != "Done" {
					t.Fatal("vary only the exact standard Context method identity in typed metadata")
				}
				p.Info.Selections[selected] = other
			}

			// Never reuse the positive's sealed result. The actual whole
			// collector must publish nothing for the altered metadata.
			trial := &Compiler{fs: c.fs, pkgs: c.pkgs, stockSignalContext: true}
			trial.collectLocalContext()
			if trial.localContext != nil {
				t.Fatal("unsupported Context relation must not register a plan or import")
			}
		})
	}
}
