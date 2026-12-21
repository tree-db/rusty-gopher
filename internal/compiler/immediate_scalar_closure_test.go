package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNestedImmediateScalarVoidAdmission(t *testing.T) {
	const input = `package sample

func direct() {
	total := 4
	func() {
		step := 3
		func() {
			shadow := 7
			func() {
				total += step
				step += shadow
				shadow++
			}()
			total *= 2
		}()
		total += step
	}()
	total++
	_ = total
}

func stored() {
	func() {
		f := func() {}
		f()
	}()
}

func explicitReturn() {
	func() {
		func() { return }()
	}()
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "immediate.go", input, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	pkg, err := (&types.Config{}).Check("example.invalid/sample", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	e := Emitter{c: &Compiler{}, p: &Package{Type: pkg, Info: info}}
	cases := 0
	for _, raw := range file.Decls {
		fn := raw.(*ast.FuncDecl)
		var lit *ast.FuncLit
		for _, s := range fn.Body.List {
			if expr, ok := s.(*ast.ExprStmt); ok {
				call, _ := ast.Unparen(expr.X).(*ast.CallExpr)
				lit = directVoidFunctionLiteral(call)
				if lit != nil {
					break
				}
			}
		}
		if lit == nil {
			t.Fatalf("%s has no outer direct literal", fn.Name.Name)
		}
		bad, reason := e.immediateScalarVoidIssue(lit)
		if fn.Name.Name == "direct" {
			if bad != nil {
				t.Fatalf("direct nested lexical scopes rejected: %s", reason)
			}
			if at, why := e.immediateScalarVoidIssueAt(lit, 2); at == nil || why != "immediate scalar closure nesting exceeds the lexical proof" {
				t.Fatalf("explicit proof budget was not enforced: %q", why)
			}
		} else if bad == nil || reason != "immediate scalar closure requires a simple local body" {
			t.Errorf("%s changed the stored/exit distinction: %q", fn.Name.Name, reason)
		}
		cases++
	}
	if cases != 3 {
		t.Fatalf("checked %d typed cases, want 3", cases)
	}
}
