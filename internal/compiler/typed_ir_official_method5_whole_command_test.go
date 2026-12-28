package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// Untouched original method values across concrete widths, pointer/value
// receivers, interface dispatch, embedded pointer promotion and nil binding.
// Production source must admit before the single native command; this test
// creates no method, recovery, or provider authority.
func TestTypedIRUntouchedOfficialMethod5WholeCommandParity(t *testing.T){
 const module="example.test/official_method5"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"method5.go","d87bb6f5b27d0e586d57cff141d7bbbf852c34cb")
   f,err:=parser.ParseFile(token.NewFileSet(),"method5.go",raw,0)
   if err!=nil{t.Fatal("actual original method5 source parse",err)}
   declarations,methods:=[]string{},[]string{}
   typesCount,interfaces,pointerReceivers,literals,expectedPanic,expectedNoPanic,promotedPointers:=0,0,0,0,0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:
     if x.Recv==nil{declarations=append(declarations,x.Name.Name)}else{
      methods=append(methods,x.Name.Name)
      if len(x.Recv.List)==1{if _,ok:=x.Recv.List[0].Type.(*ast.StarExpr);ok{pointerReceivers++}}
     }
    case *ast.TypeSpec:
     typesCount++
     if _,ok:=x.Type.(*ast.InterfaceType);ok{interfaces++}
     if st,ok:=x.Type.(*ast.StructType);ok{
      for _,field:=range st.Fields.List{if len(field.Names)==0{if _,ok:=field.Type.(*ast.StarExpr);ok{promotedPointers++}}}
     }
    case *ast.FuncLit:literals++
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok&&len(x.Args)==1{
      if _,lit:=x.Args[0].(*ast.FuncLit);lit{
       switch id.Name{case "shouldPanic":expectedPanic++;case "shouldNotPanic":expectedNoPanic++}
      }
     }
    }
    return true
   })
   want:=[]string{"CheckI","CheckF","checkI","checkF","shouldPanic","shouldNotPanic","main"}
   wantMethods:=[]string{"M","M","M","M","M","M","m","m","m","m","m","m","M"}
   if len(declarations)!=len(want)||len(methods)!=len(wantMethods)||typesCount!=18||interfaces!=2||pointerReceivers!=6||literals!=20||expectedPanic!=12||expectedNoPanic!=7||promotedPointers!=2{
    t.Fatal("different original method5 checked source census",declarations,methods,typesCount,interfaces,pointerReceivers,literals,expectedPanic,expectedNoPanic,promotedPointers)
   }
   for i,n:=range want{if declarations[i]!=n{t.Fatal("different exact original receiverless declaration order",declarations)}}
   for i,n:=range wantMethods{if methods[i]!=n{t.Fatal("different exact original method order",methods)}}
   t.Log("exact untouched method5.go: 13 methods, six pointer receivers, two interfaces, two embedded pointer fields, 12 expected-panic and seven no-panic original method bindings; no execution inferred from source census")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_method5"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    for _,name:=range []string{"CheckI","CheckF","checkI","checkF","shouldPanic","shouldNotPanic","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1{t.Fatal("missing exact ordinary emitted method5 declaration",name)}
    }
   }
  },
 })
}
