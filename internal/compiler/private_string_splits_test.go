package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPrivateStringSplitProof(t *testing.T) {
	const source = `package p
import s "strings"
func accept(x string, i int) string {
	p:=s.Split(x,"x"+"y"); if len(p) == 0 { return "" }; return ((p[i]))
}
func alias(x string) string { p:=s.Split(x,"-"); q:=p; q[0]="changed"; return p[0] }
func capacity(x string) string { p:=s.Split(x,"-"); _=cap(p); return p[0] }
func address(x string, i int) string { p:=s.Split(x,"-"); _=&((p[i])); return p[0] }
func write(x string) string { p:=s.Split(x,"-"); ((p[0]))="changed"; return p[0] }
func reassign(x string) string { p:=s.Split(x,"-"); p=nil; if len(p)>0 { return p[0] }; return "" }
func captured(x string) string { p:=s.Split(x,"-"); return func() string { return p[0] }() }
func reslice(x string) string { p:=s.Split(x,"-"); _=p[:1]; return p[0] }
func escaping(x string) ([]string, string) { p:=s.Split(x,"-"); return p,p[0] }
func rangeOver(x string) string { p:=s.Split(x,"-"); for range p{}; return p[0] }
func dynamic(x, sep string) string { p:=s.Split(x,sep); return p[0] }
func empty(x string) string { p:=s.Split(x,""); return p[0] }
func appendThrough(x string) string { p:=s.Split(x,"-"); p=append(p,"x"); return p[0] }
func substitute(p []string) int { return len(p) }
func shadowlen(x string) string { p:=s.Split(x,"-"); len:=substitute; _=len(p); return p[0] }
func shadowowner(x string) string { p:=s.Split(x,"-"); {p:=[]int{7}; p[0]=8}; return p[0] }
func both(x string) string { p:=s.Split(x,"-"); q:=s.Split(x,"+"); q[0]="changed"; return p[0]+q[0] }
func nested(x string) string { if len(x)>0 {p:=s.Split(x,"-"); return p[0]}; return "" }
func headerOnly(x string) int { p:=s.Split(x,"-"); return len(p) }
func goTo(x string) string { p:=s.Split(x,"-"); goto label; label: return p[0] }
type mimic struct {}
func (_ mimic) Split(string,string) []string { return []string{"wrong"} }
func fake(x string, local mimic) string { p:=local.Split(x,"-"); return p[0] }
`
	files := token.NewFileSet()
	f, err := parser.ParseFile(files, "split.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(files, "source", nil)}
	pkg, err := conf.Check("splitproof", files, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	emit := Emitter{c: &Compiler{}, p: &Package{Info: info, Type: pkg, GoPackage: GoPackage{ImportPath: pkg.Path()}}}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		plan := emit.planPrivateStringSplits(fn)
		want := fn.Name.Name == "accept" || fn.Name.Name == "shadowowner" || fn.Name.Name == "both"
		if (plan != nil) != want {
			t.Errorf("%s: plan=%v; wanted live plan %v", fn.Name.Name, plan != nil, want)
			continue
		}
		if plan != nil && (len(plan.seeds) != 1 || len(plan.reads) != 1) {
			t.Errorf("%s: want exactly one private owner and read, got %d/%d", fn.Name.Name, len(plan.seeds), len(plan.reads))
		}
	}
}
