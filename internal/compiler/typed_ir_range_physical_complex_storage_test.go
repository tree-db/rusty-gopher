package compiler

import (
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/constant"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "strings"
 "testing"
)

// Private source/physical graph-only regression. This deliberately
// requires the merged local-declaration fixture custody helper but
// does not depend on any of its particular fixture source.
func TestTypedIRRangePhysicalComplexStorageGraphOnly(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 t.Run("signature-metadata-storage",func(t *testing.T){
  const source=`package main
type Core interface{ M(complex64) }
type I interface{ Core }
type Row struct{ Values [2]I; N int }
func main(){
 var rows []Row
 var fixed [2]Row
 var ptr *[2]Row
 total:=0
 for i,r:=range rows { total+=i+r.N }
 for i,r:=range fixed { total+=i+r.N }
 for i:=range rows { total+=i }
 for i:=range ptr { total+=i }
 println(total)
}
`
  p,err:=typedIRLocalGenericDeclarationSource(t,source,"37e372b635f88cfece7caff5c497ade119bd2674fc3081fc018bc90fdbc6c358")
  if err!=nil{t.Fatal(err)}
  b,err:=prepareTypedIRReachableFunctions(p)
  if err!=nil||b==nil{t.Fatal("actual ordinary graph",err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual range source lower",err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal("actual physical range graph",err)}
  f:=p.Function(p.Entry)
  if f==nil||f.Body==nil{t.Fatal("missing actual ordinary range owner")}
  pkg:=p.SourcePackage(f.Package)
  if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked source")}
  var ranges []*ast.RangeStmt
  for _,stmt:=range f.Body.List{if x,ok:=stmt.(*ast.RangeStmt);ok{ranges=append(ranges,x)}}
  if len(ranges)!=4{t.Fatal("actual range source roster",len(ranges))}
  for _,x:=range ranges{
   tv,ok:=pkg.Info.Types[x.X]
   if !ok||!tv.IsValue()||tv.Type==nil||!typedIRContainsComplex(tv.Type,map[types.Type]bool{})||typedIRRangePhysicalContainsComplex(tv.Type){
    t.Fatal("actual source method-set metadata is not physical complex storage")
   }
  }
  ops:=func(x ast.Node,kind IROp)[]IRInstr{
   var out []IRInstr
   for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==kind&&op.Span==p.SpanNode(x){out=append(out,op)}}}
   return out
  }
  init,next:=ops(ranges[0],IRRangeInit),ops(ranges[0],IRRangeNext)
  if len(init)!=1||len(next)!=1||init[0].Index!=2||next[0].Index!=2||
     len(init[0].Inputs)!=1||len(init[0].Results)!=1||len(next[0].Inputs)!=1||
     next[0].Inputs[0]!=init[0].Results[0]||len(next[0].Results)!=3{t.Fatal("actual two-value slice iterator geometry")}
  value:=init[0].Inputs[0]
  if value==0||int(value)>=len(f.Values){t.Fatal("actual sampled slice value")}
  id:=f.Values[value].Type
  if id==0||int(id)>=len(p.Types)||!types.Identical(p.Types[id].Go,pkg.Info.TypeOf(ranges[0].X)){t.Fatal("actual iterator slice sample identity")}
  arrayInit,arrayNext:=ops(ranges[1],IRRangeInit),ops(ranges[1],IRRangeNext)
  if len(arrayInit)!=1||len(arrayNext)!=1||arrayInit[0].Index!=2||arrayNext[0].Index!=2||
     len(arrayInit[0].Inputs)!=1||len(arrayInit[0].Results)!=1||len(arrayNext[0].Inputs)!=1||
     arrayNext[0].Inputs[0]!=arrayInit[0].Results[0]||len(arrayNext[0].Results)!=3{t.Fatal("actual two-value array iterator geometry")}
  arrayValue:=arrayInit[0].Inputs[0]
  if arrayValue==0||int(arrayValue)>=len(f.Values){t.Fatal("actual sampled array value")}
  arrayID:=f.Values[arrayValue].Type
  if arrayID==0||int(arrayID)>=len(p.Types)||!types.Identical(p.Types[arrayID].Go,pkg.Info.TypeOf(ranges[1].X)){t.Fatal("actual iterator array sample identity")}
  lengths:=ops(ranges[2],IRLen)
  if len(lengths)!=1||len(lengths[0].Inputs)!=1||len(lengths[0].Results)!=1||len(ops(ranges[2],IRRangeInit))!=0{t.Fatal("actual index-only slice length geometry")}
  bounds:=0
  for _,op:=range ops(ranges[3],IRConst){
   if op.Constant!=nil&&op.Constant.Kind()==constant.Int{
    if n,exact:=constant.Int64Val(op.Constant);exact&&n==2{bounds++}
   }
  }
  if bounds!=1||len(ops(ranges[3].X,IRLoad))!=0||len(ops(ranges[3],IRRangeInit))!=0{t.Fatal("actual nil fixed-array pointer no-sample bound",bounds)}
  t.Log("RANGE_PHYSICAL_METADATA_SOURCE_ACTUAL ranges=4 iterator=2 length=1 no-sample-bound=1")
 })
 for _,c:=range []struct{name,source,pin string}{
  {"actual-complex-fixed-index",`package main
func main(){
 var fixed *[2]complex64
 for i:=range fixed { println(i) }
}
`,"4a0044a62f584146beeacc8ae2d5d2fa8b57564681e87cb9b79e97899963c0f3"},
  {"actual-complex-record-index",`package main
type Row struct{ V complex128 }
func main(){
 var rows []Row
 for i:=range rows { println(i) }
}
`,"113b7d796102d9a647907ed5cd077d5c040d730deed150bfbe55f6a6124ba79d"},
  {"callable-signature-shared-interface",`package main
type I interface{ M(complex64) }
type Row struct{ A I; F func(I) }
func main(){
 var rows []Row
 for i:=range rows { println(i) }
}
`,"da5f200fcfd61804d65ecbc7fd3f05971feb2e3193099c6a3f5b8a9eab269c65"},
  {"range-function-contract",`package main
type I interface{ M(complex64) }
func seq(yield func(I)bool){}
func main(){
 for range seq { println(1) }
}
`,"d30a727544362ec727a9df84fbc83705cceb73032fed5e8b3a7ca2622d8bd874"},
 }{t.Run(c.name,func(t *testing.T){
  p,err:=typedIRLocalGenericDeclarationSource(t,c.source,c.pin)
  if err!=nil{t.Fatal("source failed before range classifier",err)}
  b,err:=prepareTypedIRReachableFunctions(p)
  if err!=nil||b==nil{t.Fatal("source graph failed before range classifier",err)}
  pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
  if pkg==nil||pkg.Info==nil{t.Fatal("actual checked source")}
  origin,_:=pkg.Type.Scope().Lookup("main").(*types.Func)
  var found *ast.RangeStmt
  for _,inst:=range b.Graph.Instances(){if inst.Origin==origin&&inst.Decl!=nil&&inst.Decl.Body!=nil{
   for _,stmt:=range inst.Decl.Body.List{if x,ok:=stmt.(*ast.RangeStmt);ok{if found!=nil{t.Fatal("duplicate actual range")};found=x}}
  }}
  if found==nil||!typedIRRangePhysicalContainsComplex(pkg.Info.TypeOf(found.X)){t.Fatal("actual checked complex storage not classified")}
  err=lowerTypedIRInstances(p,b)
  if err==nil||!strings.Contains(err.Error(),"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"){t.Fatal("actual stored complex range did not retain old refusal",err)}
  t.Log("RANGE_PHYSICAL_COMPLEX_STORAGE_ACTUAL_REFUSAL",c.name)
 })}
 t.Run("dynamic-complex-call",func(t *testing.T){
  const source=`package main
type I interface{ M(complex64) }
type Num struct{ N int }
func(*Num) M(complex64){}
func main(){
 var rows []I
 for _,x:=range rows { _=x }
 var x I=&Num{N:1}
 x.M(complex64(1+2i))
}
`
  p,err:=typedIRLocalGenericDeclarationSource(t,source,"4605ffb8a86e7fb7e1d86ce435b1d3219ed07528572ce0b4579f3b708a7a872a")
  if err!=nil{t.Fatal(err)}
  // The downstream negative uses the complete actual ordinary fixed-point
  // interface planner, never a nil/missing planner as a refusal oracle.
  b,q:=typedIRLocalReusablePrepare(t,p)
  if b==nil||q==nil||q.program!=p||q.familyBindings!=b||verifyTypedIR(p)!=nil{t.Fatal("actual dynamic-call graph and planner")}
  f:=p.Function(p.Entry)
  if f==nil||f.Body==nil{t.Fatal("actual dynamic-call owner")}
  found:=0
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op!=IRCallInterface{continue}
   complexInput:=0
   for _,v:=range op.Inputs{
    if v==0||int(v)>=len(f.Values){t.Fatal("actual dynamic-call value")}
    id:=f.Values[v].Type
    if id==0||int(id)>=len(p.Types){t.Fatal("actual dynamic-call type")}
    if typedIRComplexKind(p.Types[id].Go)!=types.Invalid{complexInput++}
   }
   if complexInput!=1{t.Fatal("actual complex callable operand geometry",complexInput)}
   found++
  }}
  if found!=1{t.Fatal("actual complex interface invocation count",found)}
  admitted,err:=prepareTypedIRComplexScalarsWithInterfaces(p,nil,nil,q)
  if err==nil||admitted{t.Fatal("actual downstream complex method authority unexpectedly admitted",admitted,err)}
  t.Log("RANGE_PHYSICAL_COMPLEX_DYNAMIC_CALL_ACTUAL_REFUSAL",err)
 })
}

// Independent observation: the untouched official program is not an
// ordinary runtime qualification. The prior exact source STOP was
// range line 113. Prove the actual range operand is the selected checked
// []record carrying canonical reflect.Type metadata, then authenticate the
// actual next gate on the earlier textual local generic instance in F.
// Instance traversal order is not global source order. No runtime claim.
func TestTypedIRRangePhysicalComplexStorageOriginalNextGate(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 p,err:=typedIRLocalGenericDeclarationSource(t,typedIRLocalGenericDeclarationOriginalSource,"d5877d1c406147c4e9a7b549acc5e17daea98b4858322998e5f176d1cf584113")
 if err!=nil{t.Fatal("previously observed selected original source load regressed",err)}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil||b.Graph==nil{t.Fatal("previously observed selected original graph regressed",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual checked original source")}
 origin,ok:=pkg.Type.Scope().Lookup("main").(*types.Func)
 if !ok||origin==nil{t.Fatal("actual original entry")}
 var ranges []*ast.RangeStmt
 for _,inst:=range b.Graph.Instances(){
  if inst.Origin!=origin||inst.Decl==nil||inst.Decl.Body==nil{continue}
  for node:=range ast.Preorder(inst.Decl.Body){if x,ok:=node.(*ast.RangeStmt);ok{ranges=append(ranges,x)}}
 }
 if len(ranges)!=2{t.Fatal("different actual original source range roster",len(ranges))}
 first:=ranges[0]
 id,ok:=ast.Unparen(first.X).(*ast.Ident)
 sourceVar,got:=pkg.Type.Scope().Lookup("tests").(*types.Var)
 if !ok||id==nil||!got||sourceVar==nil||pkg.Info.Uses[id]!=sourceVar{t.Fatal("different actual original range source occurrence")}
 raw:=pkg.Info.TypeOf(first.X)
 if raw==nil||!types.Identical(raw,sourceVar.Type()){t.Fatal("different actual range checked type")}
 slice,ok:=types.Unalias(raw).Underlying().(*types.Slice)
 if !ok||slice==nil{t.Fatal("different actual original slice")}
 record,ok:=types.Unalias(slice.Elem()).Underlying().(*types.Struct)
 if !ok||record==nil||record.NumFields()!=2{t.Fatal("different actual original record")}
 array,ok:=types.Unalias(record.Field(0).Type()).Underlying().(*types.Array)
 if !ok||array==nil||array.Len()!=2||!types.Identical(array.Elem(),record.Field(1).Type()){t.Fatal("different actual original array/interface field")}
 named,ok:=types.Unalias(record.Field(1).Type()).(*types.Named)
 if !ok||named==nil||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Pkg().Path()!="reflect"||named.Obj().Name()!="Type"||named.Obj()!=named.Obj().Pkg().Scope().Lookup("Type"){t.Fatal("different actual canonical reflect.Type")}
 iface,ok:=named.Underlying().(*types.Interface)
 if !ok||iface==nil||!iface.IsMethodSet(){t.Fatal("different actual runtime interface")}
 methodCount:=0
 for j:=0;j<iface.NumMethods();j++{
  m:=iface.Method(j)
  if m==nil||m.Name()!="OverflowComplex"{continue}
  sig,ok:=m.Type().(*types.Signature)
  if !ok||sig==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||
     !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Complex128])||
     !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){t.Fatal("different actual latent complex signature")}
  methodCount++
 }
 if methodCount!=1{t.Fatal("missing actual latent complex signature")}
 for _,x:=range ranges{
  typ:=pkg.Info.TypeOf(x.X)
  if typ==nil||!types.Identical(raw,typ)||!typedIRContainsComplex(typ,map[types.Type]bool{})||typedIRRangePhysicalContainsComplex(typ){t.Fatal("actual original range metadata/storage classification")}
 }
 t.Log("RANGE_PHYSICAL_ORIGINAL_METADATA_ACTUAL ranges=2 latent-method=1 old=true physical=false")
 // Preserve the original checked local family source ownership as the
 // formerly refused demand now lowers through the ordinary graph.
 fOrigin,ok:=pkg.Type.Scope().Lookup("F").(*types.Func)
 if !ok||fOrigin==nil{t.Fatal("actual original generic function owner")}
 var fDecl *ast.FuncDecl
 for _,file:=range pkg.Files{for _,decl:=range file.Decls{
  if d,ok:=decl.(*ast.FuncDecl);ok&&pkg.Info.Defs[d.Name]==fOrigin{if fDecl!=nil{t.Fatal("duplicate actual original generic declaration")};fDecl=d}
 }}
 if fDecl==nil||fDecl.Body==nil{t.Fatal("actual original generic declaration")}
 var local *ast.TypeSpec
 var site *ast.IndexExpr
 for n:=range ast.Preorder(fDecl.Body){
  switch x:=n.(type){
  case *ast.TypeSpec:
   if x.Name!=nil&&x.Name.Name=="T"{if local!=nil{t.Fatal("duplicate original local generic type")};local=x}
  case *ast.IndexExpr:
   pos:=p.Compiler.fs.PositionFor(x.Pos(),false)
   if pos.Line==73&&pos.Column==14{if site!=nil{t.Fatal("duplicate original type demand")};site=x}
  }
 }
 if local==nil||local.TypeParams==nil||site==nil{t.Fatal("missing actual original local concrete TypeSpec demand")}
 owner,ownerOK:=pkg.Info.Defs[local.Name].(*types.TypeName)
 ident,identOK:=ast.Unparen(site.X).(*ast.Ident)
 if !ownerOK||owner==nil||!identOK||ident==nil||pkg.Info.Uses[ident]!=owner{t.Fatal("different original checked local type demand owner")}
 use,exists:=pkg.Info.Instances[ident]
 if !exists||!typedIRLocalGenericDeclarationTypePresent(use.Type)||!typedIRLocalGenericDeclarationTypePresent(pkg.Info.TypeOf(site)){
  t.Fatal("missing original concrete checked type demand")
 }
 named,namedOK:=types.Unalias(use.Type).(*types.Named)
 if !namedOK||named==nil||named.Origin().Obj()!=owner||typedIRArgLen(use.TypeArgs)!=1||!types.Identical(use.TypeArgs.At(0),types.Typ[types.Int])||
    !types.Identical(pkg.Info.TypeOf(site),use.Type){t.Fatal("different original concrete checked type demand")}
 prior:=p.Compiler.fs.PositionFor(first.Pos(),false)
 demand:=p.Compiler.fs.PositionFor(site.Pos(),false)
 if !prior.IsValid()||prior.Line!=113||!demand.IsValid()||demand.Line!=73||demand.Column!=14||demand.Filename!=prior.Filename{t.Fatal("different original source gate positions")}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual original graph lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("actual original physical graph verify",err)}
 concrete:=0
 for _,inst:=range b.Graph.Instances(){
  if inst.Origin!=fOrigin{continue}
  if inst.Decl!=fDecl||inst.Package!=pkg{t.Fatal("different actual original concrete owner")}
  actual,e:=b.Graph.ActualType(inst.ID,use.Type)
  if e!=nil||actual==nil{t.Fatal("actual original concrete type demand",e)}
  concrete++
 }
 if concrete!=11{t.Fatal("different original concrete F type count",concrete)}
 t.Log("RANGE_PHYSICAL_ORIGINAL_GRAPH_VERIFIED concrete=11")
}

// Independent checked-source storage classifier roster, not a claim that
// every map/channel/recursive aggregate is supported by ordinary rendering.
// This uses the actual parser and Go type checker, so the type graph
// contains real aliases, named recursive links, and runtime method sets.
func TestTypedIRRangePhysicalComplexCheckedStorageShapes(t *testing.T){
 const source=`package shapes
type Metadata interface{ Mix(complex128) }
type Alias = Metadata
type Rec struct { Next *Rec; Face Alias }
type Actual struct { Next *Actual; Face Alias; Payload complex64 }
type Callable struct { Face Alias; Call func(Alias) }
type Template[T any] []T
type Phantom[T any] struct{ N int }
type Constraint interface{ ~int }
func check(s []Rec, a [2]Alias, m map[int]Alias, k map[Alias]int, c chan Alias,
          x []Actual, y map[int]complex128, z map[complex64]Alias, w chan complex64, f []Callable) {
 for range s {}
 for range a {}
 for range m {}
 for range k {}
 for range c {}
 for range x {}
 for range y {}
 for range z {}
 for range w {}
 for range f {}
}
func probe[P any](p []Phantom[P], q []Phantom[complex64]) {
 for range p {}
 for range q {}
}
`
 if fmt.Sprintf("%x",sha256.Sum256([]byte(source)))!="7538990bac1ce689f98abb57be784c37a9661dd806b2e872d7f33f05bbc29f52"{t.Fatal("exact independent storage source")}
 fs:=token.NewFileSet()
 f,err:=parser.ParseFile(fs,"storage_shapes.go",source,0)
 if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Uses:map[*ast.Ident]types.Object{}}
 pkg,err:=(&types.Config{}).Check("example.test/storage-shapes",fs,[]*ast.File{f},info)
 if err!=nil||pkg==nil{t.Fatal("actual selected checked storage source",err)}
 var check *ast.FuncDecl
 for _,d:=range f.Decls{if x,ok:=d.(*ast.FuncDecl);ok&&x.Name.Name=="check"{check=x}}
 if check==nil||check.Body==nil{t.Fatal("missing exact checked storage function")}
 want:=[]struct{name string; complex bool}{
  {"s",false},{"a",false},{"m",false},{"k",false},{"c",false},
  {"x",true},{"y",true},{"z",true},{"w",true},{"f",true},
 }
 if len(check.Body.List)!=len(want){t.Fatal("exact checked range roster")}
 for j,stmt:=range check.Body.List{
  x,ok:=stmt.(*ast.RangeStmt);if !ok{t.Fatal("actual range syntax",j)}
  id,ok:=x.X.(*ast.Ident);if !ok||id.Name!=want[j].name{t.Fatal("actual checked range occurrence",j)}
  tv,ok:=info.Types[x.X]
  v,varOK:=info.Uses[id].(*types.Var)
  if !ok||!tv.IsValue()||!varOK||v==nil||tv.Type==nil||!types.Identical(tv.Type,v.Type())||!typedIRContainsComplex(tv.Type,map[types.Type]bool{}){t.Fatal("actual latent/physical complex source classification",want[j].name)}
  if got:=typedIRRangePhysicalContainsComplex(tv.Type);got!=want[j].complex{t.Fatal("actual physical storage result",want[j].name,got)}
 }
 for _,name:=range []string{"Template","Constraint"}{
  obj,ok:=pkg.Scope().Lookup(name).(*types.TypeName)
  if !ok||obj==nil||!typedIRRangePhysicalContainsComplex(obj.Type()){t.Fatal("unbound/constraint-only source incorrectly granted",name)}
 }
 var probe *ast.FuncDecl
 for _,d:=range f.Decls{if x,ok:=d.(*ast.FuncDecl);ok&&x.Name.Name=="probe"{probe=x}}
 if probe==nil||probe.Body==nil||len(probe.Body.List)!=2{t.Fatal("actual checked phantom argument roster")}
 for j,stmt:=range probe.Body.List{
  x,ok:=stmt.(*ast.RangeStmt);if !ok{t.Fatal("actual checked phantom range",j)}
  id,ok:=x.X.(*ast.Ident);if !ok{t.Fatal("actual checked phantom occurrence",j)}
  tv,ok:=info.Types[x.X];binding,bound:=info.Uses[id].(*types.Var)
  if !ok||!tv.IsValue()||!bound||binding==nil||!types.Identical(tv.Type,binding.Type()){t.Fatal("actual phantom source identity",j)}
  slice,ok:=types.Unalias(tv.Type).(*types.Slice);if !ok{t.Fatal("actual phantom slice",j)}
  named,ok:=types.Unalias(slice.Elem()).(*types.Named);if !ok||named.TypeArgs().Len()!=1||named.Origin().Obj()!=pkg.Scope().Lookup("Phantom"){t.Fatal("actual phantom nominal owner",j)}
  if j==0{if _,ok:=named.TypeArgs().At(0).(*types.TypeParam);!ok{t.Fatal("actual phantom unbound argument")}}else if !types.Identical(named.TypeArgs().At(0),types.Typ[types.Complex64]){t.Fatal("actual concrete phantom complex argument")}
  if got:=typedIRRangePhysicalContainsComplex(tv.Type);got!=(j==0){t.Fatal("phantom type argument closure versus storage",j,got)}
 }
 var typedNil *types.Named
 if !typedIRRangePhysicalContainsComplex(nil)||!typedIRRangePhysicalContainsComplex(typedNil){t.Fatal("absent or typed-nil type incorrectly granted")}
 t.Log("RANGE_PHYSICAL_CHECKED_STORAGE_SHAPES positive=5 negative=5 unbound=2 nil=2 phantom-unbound=1 phantom-concrete=1")
}
