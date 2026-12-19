package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalBoolMarksEligibility(t *testing.T) {
	const pre = "package p; var G string; type NamedBool bool; func use([]bool){}; func Save(*bool){}; func test(s string, i int) bool {"
	positives := []string{
		"m:=make([]bool,len(s)); m[i]=true; if m[i]{return true}; return false",
		"m:=make([]bool,len(s)); const b=true; m[i]=b; for !m[i]{return false}; return true",
		"m:=make([]bool,len(s)); if m[i] && !m[i] {return true}; return false",
	}
	negatives := []string{
		"m:=make([]bool,len(s)); k:=m; k[i]=true; if m[i]{return true};return false",
		"m:=make([]bool,len(s)); use(m);if m[i]{return true};return false",
		"m:=make([]bool,len(s)); Save(&m[i]);if m[i]{return true};return false",
		"m:=make([]bool,len(s)); g:=func() bool {return m[i]};return g()",
		"m:=make([]bool,len(s)); m=append(m,true);if m[i]{return true};return false",
		"m:=make([]bool,len(s));if len(m)>0{return true};return false",
		"m:=make([]bool,len(s));if m[i+1]{return true};return false",
		"m:=make([]bool,len(s)); m[i]=len(s)>2;if m[i]{return true};return false",
		"m:=make([]bool,len(s)); i,m[i]=i,true;if m[i]{return true};return false",
		"m:=make([]bool,len(s),len(s)+1);if m[i]{return true};return false",
		"m:=make([]bool,len(G));if m[i]{return true};return false",
		"m:=make([]NamedBool,len(s));if m[i]{return true};return false",
		"m:=make([]bool,len(s));defer use(m);if m[i]{return true};return false",
		"m:=make([]bool,len(s));if m[i]{return true}; return m[i]",
		"m:=make([]bool,len(s)); q:=m[:];return len(q)>0",
		"m:=make([]bool,len(s));m=nil;if m[i]{return true};return false",
	}
	for _, group := range []struct {
		examples []string
		want     bool
	}{{positives, true}, {negatives, false}} {
		for _, s := range group.examples {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "input.go", pre+s+"}", 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}, Scopes: map[ast.Node]*types.Scope{}}
			conf := types.Config{}
			if _, err := conf.Check("example.test/p", fs, []*ast.File{f}, info); err != nil {
				t.Fatal(err)
			}
			fn := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			e := Emitter{p: &Package{Info: info}}
			plan := e.planLocalBoolMarks(fn)
			got := plan != nil && len(plan.makeLen) > 0
			if got != group.want {
				t.Errorf("%s: got %v, wanted %v", s, got, group.want)
			}
			for _, mode := range []Emitter{{p: e.p, test: true}, {p: e.p, genericName: "generic"}} {
				if plan := mode.planLocalBoolMarks(fn); plan != nil {
					t.Fatalf("ineligible emitter mode: %s", s)
				}
			}
		}
	}
}
