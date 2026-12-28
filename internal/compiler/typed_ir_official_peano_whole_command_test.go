package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "strings"
 "testing"
)

// First untouched original recursive pointer-arithmetic command.
// Exact SDK input and ordinary production layouts must admit the
// source before native execution. No recursion, pointer or runtime
// provider authority is created by this acceptance test.
func TestTypedIRUntouchedOfficialPeanoWholeCommandParity(t *testing.T){
 const module="example.test/official_peano"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  observeBothLayouts:true,
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"peano.go","1102a972444b8f6e1dd39795d93c35ff13a99f78")
   f,err:=parser.ParseFile(token.NewFileSet(),"peano.go",raw,0)
   if err!=nil{t.Fatal("actual original peano source parse",err)}
   funcs:=[]string{}
   recursiveType,arch,newNumber,results:=0,0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:funcs=append(funcs,x.Name.Name)
    case *ast.TypeSpec:
     if x.Name.Name=="Number"{if p,ok:=x.Type.(*ast.StarExpr);ok{if id,ok:=p.X.(*ast.Ident);ok&&id.Name=="Number"{recursiveType++}}}
    case *ast.SelectorExpr:
     if id,ok:=x.X.(*ast.Ident);ok&&id.Name=="runtime"&&x.Sel.Name=="GOARCH"{arch++}
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok&&id.Name=="new"&&len(x.Args)==1{if a,ok:=x.Args[0].(*ast.Ident);ok&&a.Name=="Number"{newNumber++}}
    case *ast.ValueSpec:
     if len(x.Names)==1&&x.Names[0].Name=="results"&&len(x.Values)==1{
      if lit,ok:=x.Values[0].(*ast.CompositeLit);ok{results=len(lit.Elts)}
     }
    }
    return true
   })
   want:=[]string{"zero","is_zero","add1","sub1","add","mul","fact","gen","count","check","init","main"}
   if len(funcs)!=len(want)||recursiveType!=1||arch!=1||newNumber!=1||results!=13{t.Fatal("different original recursive pointer census",funcs,recursiveType,arch,newNumber,results)}
   for i,n:=range want{if funcs[i]!=n{t.Fatal("different actual original declaration order",funcs)}}
   t.Log("exact untouched peano.go: recursive named pointer, original init and factorial main, actual runtime.GOARCH source and thirteen expected factorial rows; no execution inferred from census")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_peano"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    leaf:=string(readFile(dir,"src/go/main.rs"))
    for _,name:=range []string{"zero","is_zero","add1","sub1","add","mul","fact","gen","count","check","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllStringIndex(leaf,-1))!=1{t.Errorf("%s missing exact ordinary emitted peano declaration %s",dir,name)}
    }
    root:=string(readFile(dir,"src/main.rs"))
    wrapperName:="official_peano"
    if dir==plain{
     wrappers:=regexp.MustCompile("(?m)^pub mod (ir_pkg_[0-9]+_[a-zA-Z0-9_]+);$").FindAllStringSubmatch(root,-1)
     if len(wrappers)!=1{t.Error("different actual default single Peano wrapper");continue}
     wrapperName=wrappers[0][1]
    }
    wrapper:=string(readFile(dir,"src/"+wrapperName+".rs"))
    call,export,ok:=typedIRPeanoEntryMatches(root,wrapper,leaf,wrapperName)
    if !ok{t.Errorf("%s executable entry does not call its exact generated Peano main",dir);continue}
    if _,_,bad:=typedIRPeanoEntryMatches(strings.Replace(root,call,"",1),wrapper,leaf,wrapperName);bad{
     t.Errorf("%s copied removed executable entry call retained source authority",dir)
    }
    if _,_,bad:=typedIRPeanoEntryMatches(root,strings.Replace(wrapper,export,"",1),leaf,wrapperName);bad{
     t.Errorf("%s copied removed package export retained source authority",dir)
    }
    t.Logf("%s exact executable Peano source entry %s",dir,strings.TrimSpace(call))
   }
   if t.Failed(){t.FailNow()}
  },
 })
}

// Exact source link from the single executable main through the
// ordinary package wrapper to the emitted original command body.
// The only earlier executable statements are the actual package-global
// and explicit source init calls; no branch can bypass the main call.
func typedIRPeanoEntryMatches(root,wrapper,leaf,module string)(string,string,bool){
 symbol:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_main)\\(").FindAllStringSubmatch(leaf,-1)
 if len(symbol)!=1||strings.Count(root,"fn main() {\n")!=1||strings.Count(root,"pub mod "+module+";\n")!=1{return "","",false}
 exported:=regexp.MustCompile("(?m)^pub use self::([a-zA-Z_][a-zA-Z0-9_]*)::"+regexp.QuoteMeta(symbol[0][1])+";$").FindAllStringSubmatch(wrapper,-1)
 if len(exported)!=1{return "","",false}
 modLine:="#[path = \"go/main.rs\"]\nmod "+exported[0][1]+";\n"
 if strings.Count(wrapper,modLine)!=1{return "","",false}
 prefix:="    crate::"+module+"::"
 call:=prefix+symbol[0][1]+"();\n"
 if strings.Count(root,call)!=1{return "","",false}
 start:=strings.Index(root,"fn main() {\n")+len("fn main() {\n")
 body:=root[start:]
 if !strings.HasSuffix(body,call+"}\n"){return "","",false}
 prior:=strings.TrimSuffix(body,call+"}\n")
 lines:=strings.Split(strings.TrimSuffix(prior,"\n"),"\n")
 if len(lines)!=2{return "","",false}
 seen:=map[string]bool{}
 initCall:=regexp.MustCompile("^"+regexp.QuoteMeta(prefix)+"(s_[0-9]+_[a-zA-Z0-9_]+)\\(\\);$")
 for _,line:=range lines{
  match:=initCall.FindStringSubmatch(line)
  if len(match)!=2||match[1]==symbol[0][1]||seen[match[1]]{return "","",false}
  seen[match[1]]=true
  // A synthetic global initializer may be physically defined in the
  // package wrapper itself, while the source init may be reexported.
  def:=regexp.MustCompile("(?m)^pub fn "+regexp.QuoteMeta(match[1])+"\\(")
  exportedInit:=regexp.MustCompile("(?m)^pub use self::[a-zA-Z_][a-zA-Z0-9_]*::"+regexp.QuoteMeta(match[1])+";$")
  if len(def.FindAllStringIndex(wrapper,-1))+len(exportedInit.FindAllStringIndex(wrapper,-1))!=1{return "","",false}
 }
 return call,exported[0][0],true
}
