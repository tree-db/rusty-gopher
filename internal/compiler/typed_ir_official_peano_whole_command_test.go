package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "os"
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
  verifyCheckedSources:func(t *testing.T,input string,goEnv []string,readFile func(string,string)[]byte,plain,readable string){
   roster:=typedIRPeanoCheckedEntryRoster(t,input,module,goEnv)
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
    call,export,ok:=typedIRPeanoEntryMatches(root,wrapper,leaf,wrapperName,roster)
    if !ok{t.Errorf("%s executable entry does not call its exact generated Peano main",dir);continue}
    if _,_,bad:=typedIRPeanoEntryMatches(strings.Replace(root,call,"",1),wrapper,leaf,wrapperName,roster);bad{
     t.Errorf("%s copied removed executable entry call retained source authority",dir)
    }
    if _,_,bad:=typedIRPeanoEntryMatches(root,strings.Replace(wrapper,export,"",1),leaf,wrapperName,roster);bad{
     t.Errorf("%s copied removed package export retained source authority",dir)
    }
    prefix:="    crate::"+wrapperName+"::"
    a,b:=prefix+roster.global+"();\n",prefix+roster.explicit+"();\n"
    if _,_,bad:=typedIRPeanoEntryMatches(strings.Replace(root,a+b,b+a,1),wrapper,leaf,wrapperName,roster);bad{t.Errorf("%s copied reversed checked initializer order retained authority",dir)}
    if _,_,bad:=typedIRPeanoEntryMatches(strings.Replace(root,a,prefix+roster.other+"();\n",1),wrapper,leaf,wrapperName,roster);bad{t.Errorf("%s copied substituted ordinary source function retained initializer authority",dir)}
    // The old matcher also accepted an initializer export from any
    // module. Keep the actual root calls intact and copy only that
    // export into a different source module name.
    for _,initSymbol:=range []string{roster.global,roster.explicit}{
     pattern:=regexp.MustCompile("(?m)^pub use self::[a-zA-Z_][a-zA-Z0-9_]*::"+regexp.QuoteMeta(initSymbol)+";$")
     original:=pattern.FindString(wrapper)
     if original==""{t.Fatalf("%s missing checked initializer export %s",dir,initSymbol)}
     wrong:="pub use self::wrong_peano_source_module::"+initSymbol+";"
     if _,_,bad:=typedIRPeanoEntryMatches(root,strings.Replace(wrapper,original,wrong,1),leaf,wrapperName,roster);bad{t.Errorf("%s copied substituted initializer export retained authority",dir)}
    }
    t.Logf("%s exact executable Peano source entry %s; checked initializers %s then %s",dir,strings.TrimSpace(call),roster.global,roster.explicit)
   }
   if t.Failed(){t.FailNow()}
  },
 })
}

type typedIRPeanoEntryRoster struct{global,explicit,entry,other string}
func typedIRPeanoCheckedEntryRoster(t *testing.T,input,module string,goEnv []string)typedIRPeanoEntryRoster{
 t.Helper()
 // Sequential test: re-use exactly the actual controlled production CLI
 // environment, restore the process environment before either runtime.
 originalEnv:=os.Environ()
 apply:=func(env []string){os.Clearenv();for _,entry:=range env{name,value,ok:=strings.Cut(entry,"=");if !ok||os.Setenv(name,value)!=nil{t.Fatal("cannot apply exact Peano source qualifier environment",name)}}}
 defer apply(originalEnv);apply(goEnv)
 p,err:=loadTypedIR(input,".","omit")
 if err!=nil||p==nil||p.Compiler==nil||p.Entry==0{t.Fatal("different actual checked Peano source graph",err)}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil||len(p.InitPackages)!=1{t.Fatal("different actual prepared Peano initialization graph",err)}
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Decl==nil||entry.Decl.Name.Name!="main"||entry.Package!=p.InitPackages[0]||entry.File==0||int(entry.File)>=len(p.Files)||p.Files[entry.File].Path!="main.go"{t.Fatal("different actual checked command entry")}
 pkg:=p.Packages[entry.Package];owner:=p.SourcePackage(entry.Package)
 if owner==nil||owner.Type==nil||owner.Info==nil||pkg.Path!=module||len(pkg.InitOrder)!=1||len(owner.Info.InitOrder)!=1||pkg.InitFunction==0||len(pkg.InitFuncs)!=1||
  pkg.InitOrder[0]!=owner.Info.InitOrder[0]||len(pkg.InitOrder[0].Lhs)!=1{t.Fatal("different exact checked Peano initializer roster")}
 initialized:=pkg.InitOrder[0].Lhs[0]
 lit,ok:=pkg.InitOrder[0].Rhs.(*ast.CompositeLit)
 if initialized==nil||initialized.Name()!="results"||initialized.Pkg()!=owner.Type||owner.Type.Scope().Lookup("results")!=initialized||!ok||len(lit.Elts)!=13{t.Fatal("different actual checked original results initializer")}
 global,explicit:=p.Function(pkg.InitFunction),p.Function(pkg.InitFuncs[0])
 if global==nil||explicit==nil||!global.InitOwner||global.Decl!=nil||global.Package!=pkg.ID||global.File!=entry.File||explicit.InitOwner||explicit.Decl==nil||explicit.Decl.Name.Name!="init"||explicit.Package!=pkg.ID||explicit.File!=entry.File||
  len(global.Params)!=0||len(global.Results)!=0||global.Receiver!=0||len(explicit.Params)!=0||len(explicit.Results)!=0||explicit.Receiver!=0{t.Fatal("different synthetic/source checked initializer owners")}
 for _,f:=range []*IRFunction{explicit,entry}{
  obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
  if !ok||owner.Info.Defs[f.Decl.Name]!=obj||obj.Pkg()!=owner.Type{t.Fatal("different actual explicit checked source function object")}
 }
 other:=readableStraightActualFunction(t,p,"zero")
 e:=irRustEmitter{p:p}
 r:=typedIRPeanoEntryRoster{e.unqualified(global.Symbol),e.unqualified(explicit.Symbol),e.unqualified(entry.Symbol),e.unqualified(other.Symbol)}
 if r.global==r.explicit||r.global==r.entry||r.explicit==r.entry||r.other==r.global||r.other==r.explicit||r.other==r.entry{t.Fatal("different distinct checked startup and ordinary function symbols")}
 return r
}

// Exact source link from checked startup order and source object roster
// through the actual generated wrapper to the emitted original command.
func typedIRPeanoEntryMatches(root,wrapper,leaf,module string,roster typedIRPeanoEntryRoster)(string,string,bool){
 defs:=func(text,symbol string)int{return len(regexp.MustCompile("(?m)^pub fn "+regexp.QuoteMeta(symbol)+"\\(").FindAllStringIndex(text,-1))}
 if defs(leaf,roster.entry)!=1||defs(leaf,roster.explicit)!=1||defs(leaf,roster.global)!=1||defs(wrapper,roster.global)!=0||defs(wrapper,roster.entry)!=0||defs(wrapper,roster.explicit)!=0||
  strings.Count(root,"fn main() {\n")!=1||strings.Count(root,"pub mod "+module+";\n")!=1{return "","",false}
 exported:=regexp.MustCompile("(?m)^pub use self::([a-zA-Z_][a-zA-Z0-9_]*)::"+regexp.QuoteMeta(roster.entry)+";$").FindAllStringSubmatch(wrapper,-1)
 if len(exported)!=1{return "","",false}
 modLine:="#[path = \"go/main.rs\"]\nmod "+exported[0][1]+";\n"
 if strings.Count(wrapper,modLine)!=1{return "","",false}
 for _,symbol:=range []string{roster.global,roster.explicit}{
  ev:=regexp.MustCompile("(?m)^pub use self::([a-zA-Z_][a-zA-Z0-9_]*)::"+regexp.QuoteMeta(symbol)+";$").FindAllStringSubmatch(wrapper,-1)
  if len(ev)!=1||ev[0][1]!=exported[0][1]{return "","",false}
 }
 prefix:="    crate::"+module+"::";call:=prefix+roster.entry+"();\n"
 start:=strings.Index(root,"fn main() {\n")+len("fn main() {\n")
 want:=prefix+roster.global+"();\n"+prefix+roster.explicit+"();\n"+call+"}\n"
 if root[start:]!=want||strings.Count(root,call)!=1{return "","",false}
 return call,exported[0][0],true
}
