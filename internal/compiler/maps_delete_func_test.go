package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestMapsDeleteFuncClosedTotalAdmission(t *testing.T) {
	const prefix = `package example
import stock "maps"
var global = map[string]int{"one": 1}
func named(k string, v int) bool { return v > 0 }
func run(m map[string]int, limit int) {
	`
	fset := token.NewFileSet()
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, tc := range []struct {
		name, call string
		want       bool
	}{
		{"stock_remainder", "stock.DeleteFunc(m,func(k string,v int)bool{return v%2!=0})", true},
		{"branch_composition", "stock.DeleteFunc[map[string]int,string,int](m,func(k string,v int)bool{return k!=\"keep\" && (v < -2 || v%3==1)})", true},
		{"constant", "stock.DeleteFunc(m,func(k string,v int)bool{return false})", true},
		{"outer_local", "stock.DeleteFunc(m,func(k string,v int)bool{return v>limit})", false},
		{"call", "stock.DeleteFunc(m,func(k string,v int)bool{return len(k)>0})", false},
		{"named_callback", "stock.DeleteFunc(m,named)", false},
		{"package_header", "stock.DeleteFunc(global,func(k string,v int)bool{return false})", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(fset, tc.name+".go", prefix+tc.call+"\n}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Types:     map[ast.Expr]types.TypeAndValue{},
				Instances: map[*ast.Ident]types.Instance{},
			}
			typed, err := cfg.Check("example.invalid/map-delete-func-admission", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: typed, Info: info}
			c := &Compiler{}
			run := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			call := run.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
			if plan := c.exactMapsDeleteFunc(p, call); (plan != nil) != tc.want {
				t.Errorf("admitted = %v, want %v", plan != nil, tc.want)
			}
		})
	}
}
