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

func TestLocalSwitchRestartKeepsOuterAndInnerControl(t *testing.T) {
	const source = `package probe
func count() int {
	total := 0
Outer:
	for i := 0; i < 2; i++ {
		k := 0
		if i < 2 {
		Restart:
			switch k {
			case 0:
				k++
				goto Restart
			case 1:
			Inner:
				for j := 0; j < 2; j++ {
					total += 1
					break Inner
				}
			case 2:
				if i == 0 {
					continue Outer
				}
				if i > 0 {
					goto Exit
				}
				break
			}
			if k == 1 {
				k++
				goto Restart
			}
			total += 10
		}
		total += 100
	}
	return total
Exit:
	return total + 1
}
`
	fs := token.NewFileSet()
	a, err := parser.ParseFile(fs, "ordinary-restart.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: make(map[*ast.Ident]types.Object), Uses: make(map[*ast.Ident]types.Object),
		Types: make(map[ast.Expr]types.TypeAndValue), Selections: make(map[*ast.SelectorExpr]*types.Selection)}
	const path = "example.invalid/local-restart"
	cfg := types.Config{}
	actual, err := cfg.Check(path, fs, []*ast.File{a}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: actual.Name()}, Type: actual, Info: info, Files: []*ast.File{a}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	f := a.Decls[0].(*ast.FuncDecl)
	q := planLocalSwitchRestart(info, f)
	if q == nil || len(q.jumps) != 2 || len(q.suffix) != 3 || !q.starts(q.suffix) || q.starts(q.suffix[:1]) {
		t.Fatal("expected exactly the original labeled switch plus both following statements and two entries")
	}
	var outer, inner *ast.ForStmt
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if l, ok := node.(*ast.LabeledStmt); ok {
			switch l.Label.Name {
			case "Outer":
				outer = l.Stmt.(*ast.ForStmt)
			case "Inner":
				inner = l.Stmt.(*ast.ForStmt)
			}
		}
		return true
	})
	tail := planForwardLocalLabels(info,f)
	if tail==nil || len(tail.labels)!=1 || len(tail.jumps)!=1 {
		t.Fatal("expected the separate forward exit outside the outer loop")
	}
	e := Emitter{c: c, p: p, localSwitchRestart: q, forwardLocalLabels: tail}
	if c.plannedFrontendFeatureFor(plannedByteCapacity,nil)!=nil {
		t.Fatal("an unused lexical plan must not activate the graph validation")
	}
	code := e.seq(f.Body.List, types.Typ[types.Int])
	if selected:=c.plannedFrontendFeatureFor(plannedByteCapacity,nil); selected==nil || selected.capacityRank!=27 {
		t.Fatal("emitted lexical control must select the scoped capacity fence")
	}
	orders := []string{
		fmt.Sprintf("'go_loop_%d:", outer.Pos()),
		q.rustLabel()+": loop {",
		fmt.Sprintf("'go_loop_%d:", inner.Pos()),
		fmt.Sprintf("break 'go_loop_%d;", inner.Pos()),
		fmt.Sprintf("break 'go_body_%d;", outer.Pos()),
		"break "+forwardLocalRustLabel(tail.labels[0].label)+";",
		"break "+q.rustLabel()+";",
	}
	for at, rest := 0, code; at < len(orders); at++ {
		x := strings.Index(rest, orders[at])
		if x < 0 {
			t.Fatalf("missing ordered destination %q in:\n%s", orders[at], code)
		}
		rest = rest[x+len(orders[at]):]
	}
	if strings.Count(code,"continue "+q.rustLabel()+";")!=2 ||
		!strings.Contains(code,fmt.Sprintf("break 'go_switch_%d;", q.label.Stmt.Pos())) {
		t.Fatalf("restart did not preserve both gotos and normal switch break:\n%s",code)
	}
}

func TestForwardLocalLabelsKeepNumericalCarryAndPrefix(t *testing.T) {
	const source = `package probe
func parse(n int) int {
	acc := 1
	if n >= 1000 { goto Thousands }
	if n >= 100 { goto Hundreds }
	if n >= 10 { goto Tens }
	goto Units
Thousands:
	acc += 1000
Hundreds:
	acc += 100
Tens:
	acc += 10
Units:
	return acc + n
}
`
	fs := token.NewFileSet()
	f,err:=parser.ParseFile(fs,"ordinary-continuations.go",source,parser.SkipObjectResolution)
	if err!=nil {t.Fatal(err)}
	i:=&types.Info{Defs:make(map[*ast.Ident]types.Object),Uses:make(map[*ast.Ident]types.Object),
		Types:make(map[ast.Expr]types.TypeAndValue),Selections:make(map[*ast.SelectorExpr]*types.Selection)}
	const path="example.invalid/forward-continuation"
	cfg:=types.Config{}
	pkg,err:=cfg.Check(path,fs,[]*ast.File{f},i)
	if err!=nil {t.Fatal(err)}
	p:=&Package{GoPackage:GoPackage{ImportPath:path,Name:pkg.Name()},Type:pkg,Info:i,Files:[]*ast.File{f}}
	c:=&Compiler{fs:fs,pkgs:map[string]*Package{path:p}}
	fdecl:=f.Decls[0].(*ast.FuncDecl)
	plan:=planForwardLocalLabels(i,fdecl)
	if plan==nil || plan.cut!=1 || len(plan.labels)!=4 || len(plan.jumps)!=4 {
		t.Fatal("expected four forward-only carry slots with acc declared before the earliest jump")
	}
	e:=Emitter{c:c,p:p,forwardLocalLabels:plan}
	code:=e.seq(fdecl.Body.List,types.Typ[types.Int])
	last:=-1
	for j:=len(plan.labels)-1;j>=0;j-- {
		label:=forwardLocalRustLabel(plan.labels[j].label)
		at:=strings.Index(code,label+": {")
		if at<=last || strings.Count(code,"break "+label+";")!=1 {
			t.Fatalf("expected nested forward exits in reverse target order: %q:\n%s",label,code)
		}
		last=at
	}
	if !strings.HasPrefix(code,"let mut g_acc: i64 = ") || !strings.Contains(code,"return ") {
		t.Fatalf("prefix and final return must remain in function scope:\n%s",code)
	}
}
