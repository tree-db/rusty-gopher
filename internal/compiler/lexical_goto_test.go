package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func lexicalGotoCheckedFunction(t *testing.T, raw string) (Emitter, *ast.BlockStmt) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "goto_scope.go", raw, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Scopes: map[ast.Node]*types.Scope{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := cfg.Check("example.invalid/goto-scope", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	body := file.Decls[len(file.Decls)-1].(*ast.FuncDecl).Body
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Info: info, Type: pkg, Files: []*ast.File{file}}
	return Emitter{c: &Compiler{fs: fset}, p: p}, body
}

func TestLexicalGotoUsesCheckedLabelsAndSharedPrefix(t *testing.T) {
	e, body := lexicalGotoCheckedFunction(t, `package main
const transition = 99
func main() {
	n := 0
	if n == 0 { goto transition }
again:
	n = n + 1
	if n < 3 { goto again }
	return
transition:
	if n == 0 { goto again }
}
`)
	p := planLexicalGoto(body, e.p.Info)
	if p == nil || len(p.prefix) != 1 || len(p.regions) != 3 ||
		p.regions[1].label.Name() != "again" || p.regions[2].label.Name() != "transition" ||
		len(p.jumps) != 3 || lexicalGotoFallsThrough(p.regions[1]) {
		t.Fatalf("lost prefix or lexical typed states: %+v", p)
	}
	want := e.p.Type.Scope().Lookup("transition")
	if p.regions[2].label == want {
		t.Fatal("label was conflated with the distinct package constant")
	}
	seen := map[int]int{}
	for branch, state := range p.jumps {
		if e.p.Info.Uses[branch.Label] != p.regions[state].label {
			t.Fatalf("wrong identity for jump %v", branch.Label)
		}
		seen[state]++
	}
	if seen[1] != 2 || seen[2] != 1 {
		t.Fatalf("wrong exact typed destinations: %v", seen)
	}
	code, ok := e.lexicalGotoSequence(body.List, nil)
	prefix, dispatch := strings.Index(code, "let mut g_n"), strings.Index(code, "enum GoGotoState")
	if !ok || !strings.Contains(code, "// Go label transition") ||
		strings.Count(code, "continue 'go_goto_dispatch_") != 3 ||
		prefix < 0 || dispatch < 0 || prefix >= dispatch {
		t.Fatalf("lost real transitions or prefix initialization:\n%s", code)
	}
	if _, ok := e.lexicalGotoSequence(body.List[1:], nil); ok {
		t.Fatal("a projected suffix was accepted as a complete Go block")
	}
}

func TestLexicalGotoPreservesNestedLoopPostAndBreak(t *testing.T) {
	e, body := lexicalGotoCheckedFunction(t, `package main
func main() {
	sum := 0
	for i := 0; i < 4; i++ {
		local := i + 1
		turn := false
		if i % 2 == 0 { goto end }
	start:
		sum += local * 10
		if i == 1 { continue }
	end:
		sum += local
		if i == 0 && !turn { turn = true; goto start }
		if i == 2 { break }
	}
	println(sum)
}
`)
	forStmt := body.List[1].(*ast.ForStmt)
	p := planLexicalGoto(forStmt.Body, e.p.Info)
	if p == nil || len(p.prefix) != 2 || len(p.regions) != 3 || len(p.jumps) != 2 {
		t.Fatalf("did not distinguish loop setup and dispatch: %+v", p)
	}
	for gotoStmt := range p.jumps {
		if gotoStmt.Tok != token.GOTO {
			t.Fatal("ordinary break or continue was consumed by goto")
		}
	}
	// Emit the real checked for statement in memory only; no program runs.
	code := e.forStmt(forStmt, nil, nil)
	if strings.Count(code, "continue 'go_goto_dispatch_") != 2 ||
		strings.Count(code, "break 'go_body_") != 1 ||
		strings.Count(code, "break 'go_loop_") != 1 ||
		strings.Count(code, "g_i = g_i.wrapping_add(1i64)") != 1 ||
		strings.LastIndex(code, "g_i = g_i.wrapping_add(1i64)") <= strings.LastIndex(code, "break 'go_goto_dispatch_") {
		t.Fatalf("lost Go post or confused loop and goto branches:\n%s", code)
	}
}
