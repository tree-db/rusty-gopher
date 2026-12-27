package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// Retained-native continuation for the original ordinary buffered two-arm
// select and nil-channel/default behavior. First witness #1909 admitted both
// layouts and passed native status/empty streams before the exact generated
// roster blocked Rust compilation. No native rerun or scheduler grant.
func TestTypedIRUntouchedOfficialChanSelectRetainedNativeParity(t *testing.T) {
 const module = "example.test/official_chan_select"
 typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
  layout: "readable",
  sourceLoader: func(t *testing.T) map[string]string {
   raw := typedIRReadablePinnedOfficialSource(t, "chan/select.go", "38fa7e1e3f8708c0871402def9778e43f93928b5")
   f, err := parser.ParseFile(token.NewFileSet(), "select.go", raw, 0)
   if err != nil { t.Fatal("actual original select source parse", err) }
   functions := []string{}
   selects, sends, rhsCalls, defaults := 0, 0, 0, 0
   ast.Inspect(f, func(n ast.Node) bool {
    switch x := n.(type) {
    case *ast.FuncDecl:
     functions = append(functions,x.Name.Name)
    case *ast.SelectStmt:
     selects++
    case *ast.SendStmt:
     sends++
     if call,ok:=x.Value.(*ast.CallExpr);ok {
      if id,ok:=call.Fun.(*ast.Ident);ok&&id.Name=="GetValue"&&len(call.Args)==0 {rhsCalls++}
     }
    case *ast.CommClause:
     if x.Comm==nil {defaults++}
    }
    return true
   })
   if len(functions)!=3||functions[0]!="GetValue"||functions[1]!="Send"||functions[2]!="main"||
      selects!=1||sends!=2||rhsCalls!=2||defaults!=1 {
    t.Fatal("actual original select source census differs",functions,selects,sends,rhsCalls,defaults)
   }
   t.Logf("exact untouched chan/select.go: one select, two send arms with original GetValue RHS and one default; original runtime asserts counter==10 and combined buffered values; source census only")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","select.go":string(raw)}
  },
  aliases:map[string]string{module:"official_chan_select"},
  packages:map[string]string{"select.go":module},
  expectedStderr:"",
  retainedNative:&typedIRReadableRetainedNativeObservation{jobID:161356696038,head:"95de92dc74da15d9f9088efc513bf67aa42ef64d",sourcePath:"select.go",sourceSHA256:"0e24f058be8f05ab8fe63d5c6d99903a70c7802e1004287294ce5a0d199a75e9",status:0,stdout:"",stderr:"",canonicalChannel:true},
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/select.rs")
    for _,name:=range []string{"GetValue","Send","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1 {t.Fatal("missing exact ordinary source select declaration",name)}
    }
   }
  },
 })
}
