package compiler

import(
 "strings"
 "go/types"
 "testing"
)

// A distinct checked one-local-package command joins the existing
// trap-bounded scalar recovery transaction to the already sealed
// canonical raw-byte strings.Index provider. No stock startup-order
// or other imported operation is granted by this source receipt.
func TestTypedIRRecoverCanonicalIndexSource(t *testing.T){
 const source=`package main
import "strings"
func ordinary(){println(recover()==nil)}
func observe(s string){
 ordinary()
 first:=recover()
 println(strings.Index(s,"\xff"),first!=nil)
 println(recover()==nil)
}
func normal(){defer observe("a\xffb")}
func crash(){defer observe("xx\xff");panic("stop")}
func main(){normal();crash();println(strings.Index("a\xffb","\xffb"))}
`
 p:=typedIRStringIndexTestProgram(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary checked canonical Index receipt",err)}
 provider:=stock.stringIndex
 if len(p.Packages)!=2||!provider.sealed||len(provider.sites)!=2||
    len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Source.Info.InitOrder)!=0{
  t.Fatal("different actual singleton imported recovery source and exact Index roster")
 }
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||len(plan.named)!=1||len(plan.namedRegistrations)!=2||len(plan.recoverCalls)!=3{
  t.Fatal("different actual scoped canonical Index recovery receipt")
 }
 for _,site:=range provider.sites{
  op:=site.caller.Blocks[site.block].Instrs[site.index]
  if op.Op!=IRCall||len(op.Inputs)!=2||len(op.Results)!=1||op.Inputs[0]==op.Inputs[1]{
   t.Fatal("different actual independent canonical Index physical operands")
  }
  wrong:=typedIRRecoverCopiedInstruction(op)
  wrong.Inputs[0],wrong.Inputs[1]=wrong.Inputs[1],wrong.Inputs[0]
  site.caller.Blocks[site.block].Instrs[site.index]=wrong
  mutatedErr:=verifyTypedIR(p)
  admitted:=prepareTypedIRRecover(p,q)!=nil
  site.caller.Blocks[site.block].Instrs[site.index]=op
  if mutatedErr!=nil||admitted||prepareTypedIRRecover(p,q)==nil{
   t.Fatal("same-typed changed physical Index order was not refused and restored",mutatedErr)
  }
 }
 provider.sealed=false
 pending:=prepareTypedIRRecover(p,q)
 provider.sealed=true
 if pending!=nil||prepareTypedIRRecover(p,q)==nil{
  t.Fatal("pending ordinary stock receipt acquired recovery authority")
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual source-only imported recovery emission",err)}
 raw:=string(p.Compiler.files["src/go/main.rs"])
 if strings.Count(raw,"__rg_needle.is_empty()")!=2||!strings.Contains(raw,"observe_recovery(go_recovery)")||
    !strings.Contains(raw,"move |go_recovery|"){
  t.Fatal("different actual stock scan and named recovery source counterpart")
 }
 // Same exact physical stock provider and named source remain legal;
 // explicit local startup is excluded from this new imported recovery
 // transaction. Ordinary provider preparation must still succeed.
 startup:=typedIRStringIndexTestProgram(t,source+"\nfunc init(){println(\"start\")}\n")
 sq,ss,e:=typedIRErrorsJoinPrepareOrdinary(startup)
 if e!=nil||sq==nil||ss==nil||ss.stringIndex==nil||!ss.stringIndex.sealed||
    len(startup.Packages)!=2||len(startup.Packages[1].InitFuncs)!=1{
  t.Fatal("different actual independently valid local startup source control",e)
 }
 if prepareTypedIRRecover(startup,sq)!=nil{t.Fatal("unproved local initialization acquired imported recovery authority")}
 // Independently isolate checked package-variable initialization:
 // no explicit init function and no additional canonical stock site.
 variable:=typedIRStringIndexTestProgram(t,source+"\nvar startupScalar int=7\n")
 vq,vs,e:=typedIRErrorsJoinPrepareOrdinary(variable)
 if e!=nil||vq==nil||vs==nil||vs.stringIndex==nil||!vs.stringIndex.sealed||
    len(variable.Packages)!=2||len(variable.Packages[1].InitFuncs)!=0||
    len(variable.Packages[1].Source.Info.InitOrder)!=1||len(vs.stringIndex.sites)!=2{
  t.Fatal("different actual independently valid package initializer source control",e)
 }
 if !vs.stringIndex.owns(variable.Packages[1].Source.Type,vs.stringIndex.origin.Pkg())||
    prepareTypedIRRecover(variable,vq)!=nil{
  t.Fatal("checked package-variable initialization acquired imported recovery authority")
 }
}

 // Separate canonical Cut ordinary source must not become part of the
 // existing Index-only recovery contract, regardless of used results.
func TestTypedIRRecoverCanonicalIndexRejectsCut(t *testing.T){
 const prefix=`package main
import "strings"
func observe(){println(recover()!=nil)}
func crash(){defer observe();panic("stop")}
func main(){crash();println(strings.Index("a:b",":"))
`
 for _,row:=range []struct{name,cut,index string; results int}{
  {"discarded",`strings.Cut("x:y",":")`,`strings.Index("x:y",":")`,0},
  {"live",`a,b,ok:=strings.Cut("x:y",":");println(a,b,ok)`,`println(strings.Index("x:y",":"))`,3},
 }{
  t.Run(row.name,func(t *testing.T){
   // Actual independently valid ordinary mixed-source provider first.
   p:=typedIRStringIndexTestProgram(t,prefix+row.cut+"}\n")
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{
    t.Fatal("missing actual ordinary canonical Index/Cut source",err)
   }
   provider:=stock.stringIndex
   if !provider.sealed||!provider.indexActive||provider.cut==nil||len(provider.sites)!=2{
    t.Fatal("different actual mixed ordinary source roster")
   }
   cuts:=0
   for _,site:=range provider.sites{
    if site.origin==provider.cut{
     cuts++
     if len(site.instruction.Results)!=row.results{t.Fatal("different actual Cut result arity",len(site.instruction.Results))}
    }
   }
   if cuts!=1{t.Fatal("missing independently checked Cut site")}
   if sites,ok:=typedIRRecoverIndexSitesWithInit(p,q,nil);ok||sites!=nil||prepareTypedIRRecover(p,q)!=nil{
    t.Fatal("canonical Cut acquired Index-only recovery authority")
   }

   // A real same-arity Index source still prepares recovery. A copied
   // site origin cannot substitute canonical Cut, even if all values
   // are ignored. The ordinary physical graph remains verifier-valid.
   original:=typedIRStringIndexTestProgram(t,prefix+row.index+"}\n")
   iq,is,e:=typedIRErrorsJoinPrepareOrdinary(original)
   if e!=nil||iq==nil||is==nil||is.stringIndex==nil||prepareTypedIRRecover(original,iq)==nil{
    t.Fatal("different actual adjacent canonical Index recovery source",e)
   }
   ip:=is.stringIndex
   canonicalCut,_:=ip.origin.Pkg().Scope().Lookup("Cut").(*types.Func)
   if !typedIRStringCutSignature(canonicalCut)||len(ip.sites)!=2{t.Fatal("missing actual canonical adjacent source objects")}
   var copied *typedIRCheckedExternalFunctionSite
   for _,site:=range ip.sites{
    if site.origin==ip.origin&&len(site.instruction.Results)==min(row.results,1){
     copied=site
    }
   }
   if copied==nil{t.Fatal("missing actual Index same-use result site")}
   copied.origin=canonicalCut
   ordinary:=verifyTypedIR(original)
   roster,accepted:=typedIRRecoverIndexSitesWithInit(original,iq,nil)
   copied.origin=ip.origin
   if ordinary!=nil||accepted||roster!=nil||verifyTypedIR(original)!=nil||prepareTypedIRRecover(original,iq)==nil{
    t.Fatal("different canonical recovery operation custody",ordinary)
   }
  })
 }
}
