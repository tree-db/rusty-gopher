package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestImmediateFreshInterfaceReceiverAdmission(t *testing.T) {
	// These are typed source shapes only. Do not translate or execute
	// cases outside the proved fresh receiver boundary.
	const src = `package sample

type I interface{ M() }
type S struct{ n int }
func (*S) M() {}

type named struct{}
func (receiver *named) M() { _ = receiver }

type J interface{ N() int }
type result struct{}
func (*result) N() int { return 1 }

func direct() { func(){ I(&S{}).M() }() }
func withParens() { func(){ (I((&S{}))).M() }() }
func fromLocal() { var x S; func(){ I(&x).M() }() }
func namedReceiver() { func(){ I(&named{}).M() }() }
func populatedLiteral() { func(){ I(&S{n:1}).M() }() }
func materialized() { func(){ v := I(&S{}); v.M() }() }
func returnedResult() { func(){ _ = J(&result{}).N() }() }
func retainsOtherAddressCheck() { var x S; func(){ I(&S{}).M(); I(&x).M() }() }
func nestedDirect() { func(){ func(){ I(&S{}).M() }() }() }
func noParentPlanInChild() { var x S; func(){ I(&S{}).M(); func(){ I(&x).M() }() }() }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "production.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	pkg, err := (&types.Config{}).Check("example.invalid/closedreceiver", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Files: []*ast.File{file}, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectScalarInterfaces()
	e := Emitter{c: c, p: p}
	want := map[string]bool{
		"direct": true, "withParens": true, "fromLocal": false, "namedReceiver": false,
		"populatedLiteral": false, "materialized": false, "returnedResult": false, "retainsOtherAddressCheck": false,
		"nestedDirect": true, "noParentPlanInChild": false,
	}
	checked := 0
	for _, item := range file.Decls {
		decl, ok := item.(*ast.FuncDecl)
		if !ok || decl.Recv != nil {
			continue
		}
		expect, known := want[decl.Name.Name]
		if !known {
			t.Fatalf("unexpected declaration %s", decl.Name.Name)
		}
		stmt := decl.Body.List[len(decl.Body.List)-1].(*ast.ExprStmt)
		lit := directVoidFunctionLiteral(ast.Unparen(stmt.X).(*ast.CallExpr))
		if lit == nil {
			t.Fatalf("missing direct literal in %s", decl.Name.Name)
		}
		plans := e.planImmediateFreshInterfaceCalls(lit)
		for call, plan := range plans {
			if call != plan.call || info.Selections[plan.selector] != plan.selection ||
				ast.Unparen(plan.selector.X) != plan.cast || ast.Unparen(plan.cast.Args[0]) != plan.address {
				t.Errorf("%s: changed spelling or lost exact typed call custody", decl.Name.Name)
			}
		}
		bad, detail := e.immediateScalarVoidIssue(lit)
		if (bad == nil) != expect {
			t.Errorf("%s: admitted=%t, want %t (%s)", decl.Name.Name, bad == nil, expect, detail)
		}
		wantPlans := 0
		if decl.Name.Name == "direct" || decl.Name.Name == "withParens" ||
			decl.Name.Name == "retainsOtherAddressCheck" || decl.Name.Name == "noParentPlanInChild" {
			wantPlans = 1
		}
		if len(plans) != wantPlans {
			t.Errorf("%s: planned %d exact calls, want %d", decl.Name.Name, len(plans), wantPlans)
		}
		checked++
	}
	if checked != len(want) {
		t.Errorf("checked %d declarations, want %d", checked, len(want))
	}
	c.collectImmediateScalarVoidOrder()
	if !c.immediateScalarVoidOrder {
		t.Error("fresh proved receiver did not engage the ordinary surrounding order preflight")
	}
}
