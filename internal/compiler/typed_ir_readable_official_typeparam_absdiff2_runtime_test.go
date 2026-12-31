package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "reflect"
 "testing"
)

// Untouched whole Go1.26.3 generic constrained-record command.
// Retain the actual updated default-layout source refusal. Require
// the same exact diagnostic on the readable route in fresh qualification;
// that route was not reached by the prior failed default expectation.
// No native or Rust execution or whole-command acceptance is claimed.
func TestTypedIRUntouchedOfficialTypeparamAbsDiff2CurrentSourceRefusal(t *testing.T){
 const module="example.test/official_typeparam_absdiff2"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/absdiff2.go","87a1ec6de1aa6c1224e9cb08f2f6112cde14ad42")
   if len(raw)!=3680{t.Fatal("different complete original generic constrained-record command")}
   f,err:=parser.ParseFile(token.NewFileSet(),"absdiff2.go",raw,0)
   if err!=nil||f.Name.Name!="main"{t.Fatal("different actual complete generic constrained-record source",err)}
   imports:=[]string{}
   for _,imp:=range f.Imports{imports=append(imports,imp.Path.Value)}
   mains,checks:=0,0
   for _,decl:=range f.Decls{
    fn,ok:=decl.(*ast.FuncDecl)
    if !ok||fn.Name.Name!="main"{continue}
    mains++
    for _,stmt:=range fn.Body.List{if _,ok:=stmt.(*ast.IfStmt);!ok{t.Fatal("different original self-check statement")};checks++}
   }
   if mains!=1||checks!=5||!reflect.DeepEqual(imports,[]string{`"fmt"`,`"math"`}){
    t.Fatal("different actual original generic constrained-record import/check roster",imports,checks)
   }
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","absdiff2.go":string(raw)}
  },
  aliases:map[string]string{module:"official_typeparam_absdiff2"},
  packages:map[string]string{"absdiff2.go":module},
  expectedSourceRefusal:&typedIRReadableNamingSourceRefusal{
   Code:"typed-ir-unsupported",Path:"absdiff2.go",Line:120,Column:3,
   Detail:"builtin panic with opaque imported package math requires the unwind owner",
  },
 })
}
