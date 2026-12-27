package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// First whole-command qualification for the unchanged official map
// semantics program. No provider or map admission is granted here.
// Existing ordinary CLI admission must succeed before any application
// executes. A compiler refusal remains an actual source-only result.
func TestTypedIRUntouchedOfficialMapWholeCommandParity(t *testing.T) {
 const module = "example.test/official_map"
 typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
  layout: "readable", canonicalStockFmt: true,
  sourceLoader: func(t *testing.T) map[string]string {
   raw := typedIRReadablePinnedOfficialSource(t, "map.go", "b72fe59bd74b38b722fc22c978125395f46dd229")
   // A source census on the exact same input, not a separate compiler
   // attempt. It labels the grouped obligations even when the ordinary
   // compiler stops at its first distinct boundary.
   f, err := parser.ParseFile(token.NewFileSet(), "map.go", raw, 0)
   if err != nil { t.Fatal("actual original map source parse", err) }
   functions := []string{}
   maps, ranges, deletes, conversions := 0, 0, 0, 0
   ast.Inspect(f, func(n ast.Node) bool {
    switch x := n.(type) {
    case *ast.FuncDecl:
     functions = append(functions, x.Name.Name)
    case *ast.MapType:
     maps++
    case *ast.RangeStmt:
     ranges++
    case *ast.CallExpr:
     if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "delete" { deletes++ }
     if id, ok := x.Fun.(*ast.Ident); ok && (id.Name == "float32" || id.Name == "float64" || id.Name == "complex64" || id.Name == "complex128") { conversions++ }
    }
    return true
   })
   if len(functions)!=5 || functions[0]!="P" || functions[1]!="main" || functions[2]!="testbasic" || functions[3]!="testfloat" || functions[4]!="testnan" {
    t.Fatal("actual untouched official map declarations differ", functions)
   }
   t.Logf("exact untouched map.go source: functions=%v explicit-map-type-nodes=%d ranges=%d syntactic-delete-calls=%d syntactic-numeric-conversions=%d; source census only, not compiler admission", functions, maps, ranges, deletes, conversions)
   return map[string]string{"go.mod": "module "+module+"\n\ngo 1.26.0\n", "map.go": string(raw)}
  },
  aliases: map[string]string{module: "official_map"},
  packages: map[string]string{"map.go": module},
  expectedStderr: "",
  verifySources: func(t *testing.T, readFile func(string,string) []byte, plain, readable string) {
   for _,dir := range []string{plain,readable} {
    raw := readFile(dir,"src/go/map.rs")
    // The shared harness independently authenticates all corresponding
    // exported ABI names and source manifest/link paths. Require the
    // five ordinary source declarations, not a hand-built alternate.
    for _,name := range []string{"P","main","testbasic","testfloat","testnan"} {
     pattern := regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1 { t.Fatal("missing exact ordinary declared map function",name) }
    }
   }
  },
 })
}
