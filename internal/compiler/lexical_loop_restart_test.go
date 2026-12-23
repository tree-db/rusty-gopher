package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestLexicalLoopRestartSeparatesPostBreakAndTail(t *testing.T) {
	// Authored ordinary control: the two gotos skip post, ordinary labeled
	// continue executes it, and only once after each arrival at pc == 1.
	const source = `package proof

func scan() (int, int, int) {
	pc, post, tails := 0, 0, 0
restart:
	for ; pc < 3; post++ {
		switch pc {
		case 0:
			pc = 1
			goto restart
		case 1:
			pc = 2
			continue restart
		case 2:
			pc = 3
			break restart
		}
	}
	if tails == 0 {
		tails++
		pc = 1
		goto restart
	}
	return pc, post, tails
}

func listed() {
	n := 0
again:
	for i := 0; i < 1; i++ {
		if n == 0 {
			n = 1
			goto again
		}
	}
}

func ordinary() int {
	n := 0
plain:
	for n != 2 {
		n++
		continue plain
	}
	return n
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "lexical_loop_restart.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}}
	const path = "example.invalid/lexical-loop-restart"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	e := Emitter{c: c, p: p}
	scan := f.Decls[0].(*ast.FuncDecl)
	plan := planLexicalLoopRestart(info, scan.Body)
	if plan == nil || plan.at != 1 || len(plan.jumps) != 2 ||
		plan.label != info.Defs[plan.first.Label] {
		t.Fatal("both exact backward branches should restart the same statement suffix")
	}
	restart := fmt.Sprintf("'go_restart_%d", plan.first.Pos())
	loop := plan.first.Stmt.(*ast.ForStmt)
	exit := fmt.Sprintf("'go_loop_%d", loop.Pos())
	step := fmt.Sprintf("'go_body_%d", loop.Pos())
	result := info.Defs[scan.Name].Type().(*types.Signature).Results()
	code := e.emitLexicalLoopRestart(scan.Body, result)
	if strings.Count(code, "continue "+restart+";\n") != 2 ||
		strings.Count(code, "break "+exit+";\n") != 1 ||
		strings.Count(code, "break "+step+";\n") != 1 ||
		strings.Count(code, "g_post = g_post.wrapping_add(1i64)") != 1 ||
		strings.Index(code, "let mut g_pc") < 0 ||
		strings.Index(code, "let mut g_pc") > strings.Index(code, restart+": loop") {
		t.Fatalf("restart, iteration post, and ordinary break must stay distinct: %s", code)
	}
	listed := f.Decls[1].(*ast.FuncDecl)
	plain := e.emitLexicalLoopRestart(listed.Body, nil)
	frame := strings.Index(plain, "'go_restart_")
	init := strings.Index(plain, "let mut g_i")
	if frame < 0 || init < frame || !strings.Contains(plain, "\nbreak 'go_restart_") {
		t.Fatalf("for init must rerun, and ordinary void fallthrough must leave the restart frame: %s", plain)
	}
	ordinary := f.Decls[2].(*ast.FuncDecl)
	if e.emitLexicalLoopRestart(ordinary.Body, types.Typ[types.Int]) != "" {
		t.Fatal("a loop with no goto must keep its original emitter")
	}
}
