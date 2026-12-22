package compiler

import (
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// The stock planners here receive Go-valid typed syntax, not executed
// fixtures. Variations below only edit compiler-owned AST and type facts.
func TestExamplePipeTypedRendezvousPlan(t *testing.T) {
	const source = `package ordinary
import (
	"fmt"
	"io"
	"log"
	"os"
)
func positive() {
	r, w := io.Pipe()
	go func() {
		fmt.Fprint(w, "abc")
		fmt.Fprint(w, "")
		fmt.Fprint(w, "猫x\n")
		w.Close()
	}()
	if _, err := io.CopyBuffer(os.Stdout, r, make([]byte, 2)); err != nil {
		log.Fatal(err)
	}
}
func countReads() {
	r, w := io.Pipe()
	go func() {
		fmt.Fprint(w, "abc")
		fmt.Fprint(w, "")
		fmt.Fprint(w, "猫x\n")
		w.Close()
	}()
	if n, err := r.Read(make([]byte, 2)); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
	if n, err := r.Read(make([]byte, 2)); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
	if n, err := r.Read(make([]byte, 2)); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
	if n, err := r.Read(make([]byte, 2)); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
	if n, err := r.Read(make([]byte, 2)); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
	if n, err := r.Read(make([]byte, 2)); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
	if n, err := r.Read(make([]byte, 2)); err != io.EOF {
		log.Fatal(err)
	} else {
		fmt.Println(n)
	}
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "pipe_order.go", source, parser.SkipObjectResolution)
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
	owner, err := cfg.Check("example.invalid/closed-io-pipe", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: owner.Path()}, Type: owner, Files: []*ast.File{file}, Info: info}
	c := &Compiler{root: ".", fs: fs, pkgs: map[string]*Package{p.ImportPath: p},
		stockRegularReadIO: true, stockProcessOS: true}
	e := Emitter{c: c, p: p}
	f := file.Decls[1].(*ast.FuncDecl)
	plan := e.planExamplePipe(f.Body)
	launch := f.Body.List[1].(*ast.GoStmt)
	if plan == nil || !plan.containsLaunch(launch) || plan.window != 2 || len(plan.chunks) != 3 ||
		plan.chunks[0] != "abc" || plan.chunks[1] != "" || plan.chunks[2] != "猫x\n" {
		t.Fatalf("ordinary exact pipe plan: %#v", plan)
	}

	branch := f.Body.List[2].(*ast.IfStmt)
	copier := branch.Init.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	size := copier.Args[2].(*ast.CallExpr).Args[1]
	saved := info.Types[size]
	noWindow := saved
	noWindow.Value = constant.MakeInt64(0)
	info.Types[size] = noWindow
	if e.planExamplePipe(f.Body) != nil {
		t.Fatal("an unproved CopyBuffer window entered the pipe adapter")
	}
	info.Types[size] = saved

	worker := launch.Call.Fun.(*ast.FuncLit)
	old := worker.Body.List
	worker.Body.List = old[:len(old)-1]
	if e.planExamplePipe(f.Body) != nil {
		t.Fatal("a producer without the original direct Close was retained")
	}
	worker.Body.List = old

	fprint := worker.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
	receiver := fprint.Args[0].(*ast.Ident)
	sink := info.Uses[receiver]
	binding := f.Body.List[0].(*ast.AssignStmt)
	info.Uses[receiver] = info.Defs[binding.Lhs[0].(*ast.Ident)]
	if e.planExamplePipe(f.Body) != nil {
		t.Fatal("a producer argument not owned by the exact pipe writer was retained")
	}
	info.Uses[receiver] = sink
	if e.planExamplePipe(f.Body) == nil {
		t.Fatal("restoring original typed operands did not restore admission")
	}

	direct := file.Decls[2].(*ast.FuncDecl)
	observe := e.planExamplePipe(direct.Body)
	if observe == nil || observe.stdout != nil || len(observe.reads) != 7 {
		t.Fatalf("typed direct-read scope: %#v", observe)
	}
	for i, step := range observe.reads {
		if step.size != 2 || step.eof != (i == len(observe.reads)-1) {
			t.Fatalf("wrong typed read %d: %#v", i, step)
		}
	}
	stmts := direct.Body.List
	direct.Body.List = append(append([]ast.Stmt(nil), stmts[:2]...), stmts[3:]...)
	if e.planExamplePipe(direct.Body) != nil {
		t.Fatal("the direct read selector omitted a pending acknowledgement")
	}
	direct.Body.List = stmts
}
