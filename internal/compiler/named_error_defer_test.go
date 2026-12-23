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

func TestNamedErrorDeferCommitsLiveResultBeforeWrapping(t *testing.T) {
	const source = `package demo
import (
	"errors"
	"fmt"
)
func parse(input string, useNamed bool) (answer int, err error) {
	n := 2
	defer func() {
		if err != nil {
			err = fmt.Errorf("input %q: %w", input, err)
		}
	}()
	if useNamed {
		answer = n
		err = errors.New("ordinary")
		return
	}
	if input != "" {
		answer := n + 4
		err := errors.New("shadowed")
		return answer, err
	}
	return n, errors.New("separate")
}
`
	fs := token.NewFileSet()
	a,err:=parser.ParseFile(fs,"ordinary-named-wrap.go",source,parser.SkipObjectResolution)
	if err!=nil {t.Fatal(err)}
	i:=&types.Info{Defs:make(map[*ast.Ident]types.Object),Uses:make(map[*ast.Ident]types.Object),
		Types:make(map[ast.Expr]types.TypeAndValue),Implicits:make(map[ast.Node]types.Object),
		Selections:make(map[*ast.SelectorExpr]*types.Selection)}
	const path="example.invalid/named-wrap"
	conf:=types.Config{Importer:importer.ForCompiler(fs,"source",nil)}
	pkg,err:=conf.Check(path,fs,[]*ast.File{a},i)
	if err!=nil {t.Fatal(err)}
	p:=&Package{GoPackage:GoPackage{ImportPath:path,Name:pkg.Name()},Type:pkg,Info:i,Files:[]*ast.File{a}}
	c:=&Compiler{fs:fs,pkgs:map[string]*Package{pkg.Path():p},standardFmtErrors:true,wallCalendarUTCProfile:true}
	c.collectWrappedErrorOrder()
	e:=Emitter{c:c,p:p}
	f:=a.Decls[1].(*ast.FuncDecl)
	fn:=i.Defs[f.Name].(*types.Func)
	plan:=e.planNamedErrorDefer(f,fn.Type().(*types.Signature))
	if plan==nil || len(plan.before)!=1 || len(plan.body)!=3 || len(plan.results)!=2 {
		t.Fatal("source did not select its one live named-error epilogue")
	}
	shadow := plan.body[1].(*ast.IfStmt).Body.List
	ret := shadow[2].(*ast.ReturnStmt)
	for idx, expr := range ret.Results {
		decl := shadow[idx].(*ast.AssignStmt).Lhs[0]
		local := namedResultDeferVar(p, decl)
		if local == nil || local == plan.results[idx] || local.Name() != plan.results[idx].Name() ||
			namedResultDeferVar(p, expr) != local {
			t.Fatal("shadowed return must read a distinct local with the named result's spelling")
		}
	}
	code,_:=e.fun(f)
	shape:=[]string{
		"let mut _rg_named_error_slot_0: i64",
		"let mut _rg_named_error_slot_1: crate::go_error::GoError",
		"let mut g_n: i64",
		"std::panic::catch_unwind",
		"_rg_named_error_slot_0 = g_n;",
		"_rg_named_error_slot_1 = ",
		"let mut g_answer: i64",
		"let mut g_err: crate::go_error::GoError",
		"let (_rg_defer_result_0, _rg_defer_result_1) = (g_answer, (g_err).clone());\n" +
			"_rg_named_error_slot_0 = _rg_defer_result_0;\n" +
			"_rg_named_error_slot_1 = _rg_defer_result_1;\nreturn;\n",
		"}));\n{\n",
		"_rg_named_error_slot_1 = ",
		"std::panic::resume_unwind(_rg_deferred_payload);",
		"return (_rg_named_error_slot_0, _rg_named_error_slot_1);",
	}
	for _, fragment:=range shape {
		x:=strings.Index(code,fragment)
		if x<0 {t.Fatalf("missing ordered frame phase %q:\n%s",fragment,code)}
		code=code[x+len(fragment):]
	}
	if !c.wrappedErrorSites[wrapFormat].IsValid() {t.Fatal("cleanup didn't reach the existing wrapped-error ABI")}
	// A named string has different formatting-method semantics. Change
	// only the checked type in memory and test that normal admission is
	// not inferred for that interface-value formatting route.
	call:=plan.cleanup.List[0].(*ast.IfStmt).Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	arg:=call.Args[1]
	saved:=i.Types[arg]
	changed:=saved
	changed.Type=types.NewNamed(types.NewTypeName(token.NoPos,pkg,"NominalText",nil),types.Typ[types.String],nil)
	i.Types[arg]=changed
	if e.planNamedErrorDefer(f,fn.Type().(*types.Signature))!=nil {
		t.Fatal("an unrelated nominal string must not inherit the stock formatting scope")
	}
	i.Types[arg]=saved
}
