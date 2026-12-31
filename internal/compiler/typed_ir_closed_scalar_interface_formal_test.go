package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Exact independent observed neutral, not original literal2 or a
// package-shaped grant. The finite source proof is rechecked on each use.
const typedIRClosedScalarPureNeutral=`package main
import "fmt"
func equal(x,y interface{})bool{
 if x!=y{fmt.Printf("%g != %g\n",x,y);return false}
 return true
}
func main(){
 if equal(float64(1.25),float64(2.5)){println("unexpected")}
 if !equal(float64(3),float64(3)){println("unexpected")}
}
`

// Distinguish conservative complex ownership from the proved float family.
const typedIRClosedScalarMixedNeutral=`package main
import "fmt"
func equal(x,y interface{})bool{
 if x!=y{fmt.Printf("%g != %g\n",x,y);return false}
 return true
}
func main(){
 if equal(float64(1.25),float64(2.5)){println("unexpected")}
 if equal(complex128(1+2i),complex128(1+3i)){println("unexpected")}
 if !equal(float64(3),float64(3)){println("unexpected")}
 if !equal(complex128(2+4i),complex128(2+4i)){println("unexpected")}
}
`

func typedIRClosedScalarPurePrepare(t *testing.T,raw string,readable bool)(*IRProgram,*typedIRInstanceBindings,*IRFunction,*IRBlock,int){
 t.Helper()
 p:=readableStraightActualSource(t,raw)
 p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
 b,e:=prepareTypedIRReachableFunctions(p)
 if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual scalar reachable",e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual scalar lowering",e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary lower verifier",e)}
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("missing actual entry")}
 src:=p.SourcePackage(entry.Package);if src==nil||src.Info==nil||src.Type==nil{t.Fatal("missing actual source")}
 origin,ok:=src.Type.Scope().Lookup("equal").(*types.Func);if !ok{t.Fatal("missing independent neutral target")}
 var printf types.Object
 for _,pkg:=range src.Type.Imports(){if pkg.Path()=="fmt"{printf=pkg.Scope().Lookup("Printf")}}
 if printf==nil{t.Fatal("missing actual native fmt identity")}
 var target *IRFunction;var block *IRBlock;position:=-1
 for _,f:=range p.Functions{
  if f.Decl==nil||src.Info.Defs[f.Decl.Name]!=origin{continue}
  if target!=nil{t.Fatal("duplicate actual neutral target")};target=f
  for k:=range f.Blocks{for j,i:=range f.Blocks[k].Instrs{
   if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=printf{continue}
   if block!=nil{t.Fatal("duplicate actual native fmt call")}
   block=&f.Blocks[k];position=j
  }}
 }
 if target==nil||block==nil||position<0{t.Fatal("missing actual neutral target/formatter")}
 return p,b,target,block,position
}

func typedIRClosedScalarPurePhysicalProducer(t *testing.T,f *IRFunction,value IRValueID)*IRInstr{
 t.Helper();var found *IRInstr
 for j:=range f.Blocks{for k:=range f.Blocks[j].Instrs{
  op:=&f.Blocks[j].Instrs[k]
  for _,result:=range op.Results{if result==value{
   if found!=nil{t.Fatal("duplicate actual producer")};found=op
  }}
 }}
 if found==nil{t.Fatal("missing actual producer",value)}
 return found
}
func typedIRClosedScalarPureExpectFamily(t *testing.T,p *IRProgram,family typedIRDirectFamily){
 t.Helper()
 if len(family)!=1{t.Fatal("different exact concrete scalar family",family)}
 seen:=map[types.BasicKind]bool{}
 for atom:=range family{
  if atom.kind!=directFamilyConcrete||atom.typ==0||int(atom.typ)>=len(p.Types){t.Fatal("different concrete atom",atom)}
  typ,ok:=p.Types[atom.typ].Go.(*types.Basic)
  if !ok||typ.Kind()!=types.Float64||seen[typ.Kind()]{t.Fatal("different actual scalar type",typ)}
  seen[typ.Kind()]=true
 }
}
func TestTypedIRClosedScalarPureFormalProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,readable:=range []bool{false,true}{
  label:="default";if readable{label="readable"}
  t.Run(label,func(t *testing.T){
   p,b,f,block,at:=typedIRClosedScalarPurePrepare(t,typedIRClosedScalarPureNeutral,readable)
   call:=&block.Instrs[at]
   if len(call.Inputs)!=2{t.Fatal("missing actual format/pack")}
   pack:=typedIRClosedScalarPurePhysicalProducer(t,f,call.Inputs[1])
   if pack.Op!=IRComposite||len(pack.Inputs)!=2{t.Fatal("missing actual ordered fmt pack")}
   selected:=append([]IRValueID(nil),pack.Inputs...)
   check:=func()bool{
    t.Helper()
    for _,v:=range selected{
     load:=typedIRClosedScalarPurePhysicalProducer(t,f,v)
     family,ok:=typedIRClosedScalarFormalFamily(p,b,f,v,*load)
     if !ok{return false}
     typedIRClosedScalarPureExpectFamily(t,p,family)
    }
    return true
   }
   if !check(){t.Fatal("actual pure finite scalar formal family not proved")}
   // Source/physical proof must be fresh for every call. The ordinary
   // verifier remains separately checked for same-type copied controls.
   copied:=func(label string,ordinaryValid bool,restore func()){
    t.Helper();ordinary:=verifyTypedIR(p);accepted:=check()
    var gate error
    if ordinaryValid&&ordinary==nil{
     inventory,err:=collectTypedIRInterfaceInventory(p,b)
     if err==nil{_,err=inventory.finish()}
     gate=err
    }
    restore()
    if ordinaryValid&&(ordinary!=nil||gate==nil)||accepted||verifyTypedIR(p)!=nil||!check(){t.Fatal(label,ordinary,accepted,gate)}
    t.Logf("copied scalar formal control %s ordinary=%v formatter=%v restored=true",label,ordinary,gate)
   }
   main:=p.Function(p.Entry)
   var incoming *IRInstr
   for j:=range main.Blocks{for k:=range main.Blocks[j].Instrs{
    op:=&main.Blocks[j].Instrs[k]
    if incoming==nil&&op.Op==IRCall&&op.Symbol==f.Symbol&&op.Instance==f.Instance{incoming=op}
   }}
   if incoming==nil||len(incoming.Inputs)!=2{t.Fatal("missing actual direct incoming control")}
   box0:=typedIRClosedScalarPurePhysicalProducer(t,main,incoming.Inputs[0])
   box1:=typedIRClosedScalarPurePhysicalProducer(t,main,incoming.Inputs[1])
   if box0.Op!=IRBox||box1.Op!=IRBox||len(box0.Inputs)!=1||len(box1.Inputs)!=1{t.Fatal("missing actual incoming boxes")}
   sample:=typedIRClosedScalarPurePhysicalProducer(t,main,box0.Inputs[0])
   if sample.Op!=IRConst||sample.Constant==nil||sample.Constant.Kind()!=constant.Float{t.Fatal("missing actual float sample")}
   old:=sample.Constant;sample.Constant=constant.MakeFloat64(6.25)
   copied("copied same-type original constant",true,func(){sample.Constant=old})
   orig0,orig1:=*box0,*box1
   clone0,clone1:=typedIRRecoverCopiedInstruction(orig0),typedIRRecoverCopiedInstruction(orig1)
   clone0.Inputs[0],clone1.Inputs[0]=clone1.Inputs[0],clone0.Inputs[0]
   *box0,*box1=clone0,clone1
   copied("copied whole-call boxes with exchanged same-type producer",true,func(){*box0,*box1=orig0,orig1})
   original:=*incoming;copyCall:=typedIRRecoverCopiedInstruction(original)
   copyCall.Inputs[0],copyCall.Inputs[1]=copyCall.Inputs[1],copyCall.Inputs[0];*incoming=copyCall
   copied("copied direct input order",true,func(){*incoming=original})
   oldSpan:=box0.Span;box0.Span=sample.Span
   copied("copied individual arg instead of whole call box span",false,func(){box0.Span=oldSpan})
   load:=typedIRClosedScalarPurePhysicalProducer(t,f,selected[0])
   if load.Op!=IRLoad||len(load.Places)!=1||len(f.Params)!=2{t.Fatal("missing actual formal load")}
   pid:=load.Places[0];place:=f.Places[pid]
   if place.Symbol!=f.Params[0]{t.Fatal("different actual first formal physical identity")}
   f.Places[pid].Symbol=f.Params[1]
   copied("copied same-interface formal slot",true,func(){f.Places[pid]=place})
   var cmp *IRInstr
   for j:=range f.Blocks{for k:=range f.Blocks[j].Instrs{
    op:=&f.Blocks[j].Instrs[k];if op.Op==IRBinary&&op.Token==token.NEQ{cmp=op}
   }}
   if cmp==nil{t.Fatal("missing actual comparison")}
   cmp.Token=token.EQL
   copied("copied comparison token",true,func(){cmp.Token=token.NEQ})
   pp:=*pack;pc:=typedIRRecoverCopiedInstruction(pp)
   pc.Inputs[0],pc.Inputs[1]=pc.Inputs[1],pc.Inputs[0];*pack=pc
   copied("copied same-interface pack order",true,func(){*pack=pp})
   source:=p.SourcePackage(f.Package)
   var sourceArg *ast.Ident
   ast.Inspect(f.Body,func(n ast.Node)bool{
    id,ok:=n.(*ast.Ident)
    if ok&&p.SpanNode(id)==load.Span{sourceArg=id}
    return true
   })
   if sourceArg==nil||source.Info.Uses[sourceArg]!=p.Symbols[f.Params[0]].Object{t.Fatal("missing exact source formal use")}
   origSource:=source.Info.Uses[sourceArg];source.Info.Uses[sourceArg]=p.Symbols[f.Params[1]].Object
   copied("copied checker source formal use",true,func(){source.Info.Uses[sourceArg]=origSource})
   // Actual installed formatter policy must join the same finite
   // family after the copied controls have been completely restored.
   inventory,e:=collectTypedIRInterfaceInventory(p,b)
   if e!=nil{t.Fatal("actual restored ordinary inventory",e)}
   planner,e:=inventory.finish()
   if e!=nil||planner==nil{t.Fatal("actual restored scalar formal formatter policy",e)}
   // Fresh ordinary preparation includes stock and concrete method
   // roots; no alternate planner or renderer admission is substituted.
   fresh:=readableStraightActualSource(t,typedIRClosedScalarPureNeutral)
   fresh.Compiler.typedIRReadableLocals=readable;fresh.Compiler.typedIRReadableModules=readable
   q,_,e:=typedIRErrorsJoinPrepareOrdinary(fresh)
   if e!=nil||q==nil||verifyTypedIR(fresh)!=nil{t.Fatal("actual fresh ordinary scalar formal source",e)}
   if e=emitTypedIR(fresh,q);e!=nil{t.Fatal("actual fresh scalar formal source emission",e)}
   if len(fresh.Files)!=2||string(fresh.Files[1].Source)!=typedIRClosedScalarPureNeutral||
    len(fresh.Compiler.files["src/go/"+strings.TrimSuffix(fresh.Files[1].Path,".go")+".rs"])==0{t.Fatal("different actual source counterpart")}
   t.Log("actual source admitted through existing formatter family")
  })
 }
}

func TestTypedIRClosedScalarFormalAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"mutable-formal",strings.Replace(typedIRClosedScalarPureNeutral," if x!=y"," x=y\n if x!=y",1)},
  {"retained-caller",strings.Replace(typedIRClosedScalarPureNeutral," if equal(float64(1.25),float64(2.5))"," g:=equal\n if g(float64(1.25),float64(2.5))",1)},
  {"nil-incoming",strings.Replace(typedIRClosedScalarPureNeutral,"func main(){","func main(){\n equal(nil,nil)",1)},
  {"named-incoming",strings.Replace(typedIRClosedScalarPureNeutral,"func main(){","type number float64\nfunc main(){\n equal(number(1),number(2))",1)},
  {"addressed-formal",strings.Replace(typedIRClosedScalarPureNeutral," if x!=y"," p:=&x;_ = p\n if x!=y",1)},
  {"mixed-complex-family",typedIRClosedScalarMixedNeutral},
  {"complex-only-family",strings.Replace(strings.Replace(strings.Replace(strings.Replace(typedIRClosedScalarPureNeutral,"float64(1.25)","complex128(1+2i)",1),"float64(2.5)","complex128(1+3i)",1),"float64(3)","complex128(2+4i)",1),"float64(3)","complex128(2+4i)",1)},
  {"complex-other-formal",strings.Replace(typedIRClosedScalarPureNeutral,"float64(2.5)","complex128(1+3i)",1)},
 }{
  for _,readable:=range []bool{false,true}{
   label:="default";if readable{label="readable"}
   t.Run(row.name+"/"+label,func(t *testing.T){
   p,b,f,block,at:=typedIRClosedScalarPurePrepare(t,row.source,readable)
   call:=block.Instrs[at]
   if len(call.Inputs)!=2{t.Fatal("different actual fmt pack shape")}
   pack:=typedIRClosedScalarPurePhysicalProducer(t,f,call.Inputs[1])
   if pack.Op!=IRComposite||len(pack.Inputs)==0{t.Fatal("different actual fmt pack")}
   for _,v:=range pack.Inputs{
    load:=typedIRClosedScalarPurePhysicalProducer(t,f,v)
    if _,ok:=typedIRClosedScalarFormalFamily(p,b,f,v,*load);ok{t.Fatal("out-of-scope formal acquired pure proof")}
   }
   inventory,e:=collectTypedIRInterfaceInventory(p,b)
   if e==nil{_,e=inventory.finish()}
   if e==nil{t.Fatal("out-of-scope formal acquired actual formatter policy")}
   t.Logf("actual out-of-scope ordinary formatter refusal %v",e)
   })
  }
 }
}

// Fresh hosted native and both naming layouts, each exact Debug/Release.
// Reuse the existing numeric production qualification path with actual
// stdout comparison; no retained-native or manual runtime substitute.
func TestTypedIRClosedScalarFloatFormalProductionParity(t *testing.T){
 for _,readable:=range []bool{false,true}{
  label:="default";if readable{label="readable"}
  t.Run(label,func(t *testing.T){
   const module="example.test/neutral-float-formals"
   stderr:=""
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,typedIRClosedScalarPureNeutral,nil,0,"1.25 != 2.5\n",&stderr,true,nil,"",readable)
  })
 }
}
