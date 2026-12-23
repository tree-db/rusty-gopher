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

const nativeCommandContextTestSource = `package main
import stock "context"
type cursor struct{ ctx stock.Context }
func open(ctx stock.Context) *cursor { return &cursor{ctx: ctx} }
func relay(ctx stock.Context) *cursor { return open(ctx) }
func (s *cursor) next() (error, bool) {
	if s.ctx != stock.Background() {
		select {
		case <-s.ctx.Done():
			return s.ctx.Err(), true
		default:
		}
	}
	return nil, false
}
func main() { relay(stock.Background()).next() }
`

func nativeContextTypedSource(t *testing.T, source string) *nativeCommandContextPlan {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "main.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check("example.invalid/context-command", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
	q := newNativeCommandContextPlan(nil, "")
	im := file.Imports[0]
	b := checkedInitImport(p, im)
	if b == nil || b.Imported().Path() != "context" {
		t.Fatal("no canonical context binding")
	}
	q.provider = b.Imported()
	q.typ = q.provider.Scope().Lookup("Context").Type().(*types.Named)
	q.imports[im] = nativeContextImport{p, file, b}
	parents := parentNodes(file)
	if !q.discoverDecls(p, file) || !q.discoverQualifiers(p, file, parents) ||
		!q.collectUses(p, file, parents) || !q.accountUses(p, file, parents) || !q.closeValueFlow() {
		return nil
	}
	return q
}

func TestNativeContextProvesBothArmsOfStockDoneCheck(t *testing.T) {
	q := nativeContextTypedSource(t, nativeCommandContextTestSource)
	if q == nil || len(q.selects) != 1 || len(q.receive) != 1 || len(q.bg) != 2 ||
		len(q.eq) != 1 || len(q.err) != 1 || len(q.param) != 2 || len(q.fields) != 1 {
		t.Fatalf("lost proven original flow: %#v", q)
	}
	for _, row := range q.selects {
		if len(row.active) != 1 || len(row.idle) != 0 || row.recv == nil {
			t.Fatal("the original select branches and live receiver must remain intact")
		}
	}
}

func TestNativeContextCannotAdmitOpaqueOrUninitializedState(t *testing.T) {
	for _, tc := range []struct{ label, before, after string }{
		{"unseeded nil context", "relay(stock.Background()).next()", "relay(nil).next()"},
		{"omitted field", "&cursor{ctx: ctx}", "&cursor{}"},
		{"retained function", "func main()", "var escape = relay\nfunc main()"},
		{"context escape", "if s.ctx !=", "_ = s.ctx\nif s.ctx !="},
		{"additional Done observer", "if s.ctx !=", "_ = s.ctx.Done()\nif s.ctx !="},
		{"package initializer", "func main()", "var eager = relay(stock.Background())\nfunc main()"},
		{"escaping select branch", "return s.ctx.Err(), true", "break"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s := strings.Replace(nativeCommandContextTestSource, tc.before, tc.after, 1)
			if nativeContextTypedSource(t, s) != nil {
				t.Fatal("must not activate outside the complete supported context flow")
			}
		})
	}
}
