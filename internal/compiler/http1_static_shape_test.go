package compiler

import (
 "go/ast"
 "go/importer"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "strconv"
 "strings"
 "testing"
)
func TestTypedHTTP1Shape(t *testing.T) {
 fset:=token.NewFileSet()
 conf:=types.Config{Importer: importer.ForCompiler(fset,"source",nil)}
 read:=func(s string)(*http1StaticPlan,error) {
  f,e:=parser.ParseFile(fset,"fixture.go",s,parser.ParseComments);if e!=nil{t.Fatal(e)}
  info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
   Uses:map[*ast.Ident]types.Object{},Implicits:map[ast.Node]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
  if _,e=conf.Check("example.invalid/local",fset,[]*ast.File{f},info);e!=nil{t.Fatal(e)}
  return bindHTTP1Static([]*ast.File{f},info)
 }
 original,e:=os.ReadFile("testdata/http1_shape/pinned-http-server.go.txt");if e!=nil{t.Fatal(e)}
 base:=string(original)
 plan,e:=read(base);if e!=nil||len(plan.routes)!=2||plan.port!=8090||plan.host!="" {t.Fatalf("%+v: %v",plan,e)}
 html:=strings.Replace(base,"fmt.Fprintf(w, \"hello\\n\")","fmt.Fprintf(w, \"<html>hello\\n\")",1)
 plan,e=read(html);if e!=nil{t.Fatal(e)}
 if got:=plan.handlers[plan.declByFn[plan.routes[0].fn]].bodyType;got!="text/html; charset=utf-8"{t.Fatal(got)}
 alias:=strings.NewReplacer("\"net/http\"","n \"net/http\"","\"fmt\"","printer \"fmt\"","http.","n.","fmt.","printer.",
    "func hello(","func greeting(","\"/hello\", hello","\"/hello-2\", greeting","\":8090\"","\"127.0.0.1:0\"").Replace(base)
 plan,e=read(alias);if e!=nil||plan.routes[0].fn.Name()!="greeting"||plan.routes[0].path!="/hello-2"||plan.host!="127.0.0.1"||plan.port!=0{t.Fatalf("%+v: %v",plan,e)}
 codes:=plan.renderEntry("g_main",strconv.Quote,func(fn *types.Func)string{return "crate::g_"+fn.Name()})
 if !strings.Contains(codes,"g_greeting")||!strings.Contains(codes,"/hello-2")||!strings.Contains(codes,"127.0.0.1"){t.Fatal(codes)}
 for d,h:= range plan.handlers{
  code:=h.render("g_"+d.Name.Name,func(s string)string{return "b"+strconv.Quote(s)})
  if d.Name.Name=="headers"&&(!strings.Contains(code,"_rg_hdr_name.bytes()")||!strings.Contains(code,"_rg_hdr_val.bytes()")){t.Fatal(code)}
 }
 for _,which:=range []struct {from,to string}{
	  { "\"/headers\", headers","\"/hello\", headers" },
	  { "\"/hello\", hello", "\"/hello/\", hello" },
	  { "\"/hello\", hello", "\"%68ello\", hello" },
	  { "ListenAndServe(\":8090\", nil)", "ListenAndServe(\":8090\", http.HandlerFunc(hello))" },
	  { "ListenAndServe(\":8090\", nil)", "ListenAndServe(\"somehost:8090\", nil)" },
	  { "range req.Header", "range req.Trailer" },
	  { "\"%v: %v\\n\", name, h", "\"%[2]v: %[1]v\\n\", name, h" },
	  { "\"%v: %v\\n\", name, h", "\"%v: %v\\n\", h, name" },
	  { "fmt.Fprintf(w, \"hello\\n\")","_,_ = fmt.Fprintf(w, \"hello\\n\")" },
 }{
  t.Run(which.to,func(t *testing.T){
   s:=strings.Replace(base,which.from,which.to,1);if s==base{t.Fatal("mutator did not change source")}
   if got,e:=read(s); e==nil{t.Fatalf("unexpected admission: %+v",got)}
  })
 }
}

func TestTypedHTTP1ContextBufferedBodyBoundary(t *testing.T) {
	const source = `package main
import ("fmt"; "net/http"; "time")
func hello(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	fmt.Println("start")
	defer fmt.Println("end")
	select {
	case <-time.After(10 * time.Millisecond):
		fmt.Fprintf(w, "%s%s", FIRST, SECOND)
	case <-ctx.Done():
		err := ctx.Err()
		fmt.Println("canceled", err)
		status := http.StatusInternalServerError
		http.Error(w, err.Error(), status)
	}
}
func main() {
	http.HandleFunc("/hello", hello)
	http.ListenAndServe(":8090", nil)
}
`
	fset := token.NewFileSet()
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, tc := range []struct {
		name, first, second string
		want                bool
	}{
		{"hello", "he", "llo\n", true},
		{"2048-composed", strings.Repeat("é", 512), strings.Repeat("x", 1024), true},
		{"2049-composed", strings.Repeat("é", 512), strings.Repeat("x", 1025), false},
		{"8192-through-percent-s", strings.Repeat("x", 8192), "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.NewReplacer("FIRST", strconv.Quote(tc.first), "SECOND", strconv.Quote(tc.second)).Replace(source)
			f, err := parser.ParseFile(fset, "context.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Implicits:  map[ast.Node]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			if _, err := conf.Check("example.invalid/context", fset, []*ast.File{f}, info); err != nil {
				t.Fatalf("control is not valid Go: %v", err)
			}
			plan, err := bindHTTP1Static([]*ast.File{f}, info)
			if !tc.want {
				if err == nil || err.Error() != "unsupported handler hello" {
					t.Fatalf("expected refusal at Context handler, got plan=%+v err=%v", plan, err)
				}
				return
			}
			if err != nil || len(plan.routes) != 1 {
				t.Fatalf("expected one admitted route, got plan=%+v err=%v", plan, err)
			}
			handler := plan.handlers[plan.declByFn[plan.routes[0].fn]].context
			if handler == nil || handler.successBody != tc.first+tc.second {
				t.Fatal("admitted Context body differs from exact formatted bytes")
			}
		})
	}
}
