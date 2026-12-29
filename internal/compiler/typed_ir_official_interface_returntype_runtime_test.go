package compiler

import (
 "bytes"
 "go/constant"
 "go/types"
 "strings"
 "testing"
)

// A distinct generic-shape interface recovery neutral. The same
// exported method spelling does not make unequal result signatures
// compatible. Both concrete types are ordinary typed nil pointers;
// their methods are direct constant scalar-result leaves.
const typedIRRecoverNonemptyAssertionNeutral = `package main
type Small struct{ data int }
type Wide struct{ text string }
func (*Small) Read() int8 { return 7 }
func (*Wide) Read() int64 { return 91 }
type Narrow interface{ Read() int8 }
type Large interface{ Read() int64 }
func bad(){
 var p *Small
 var value Narrow
 value=p
 print(value.(Large).Read())
}
func catch(task func()){
 defer func(){
  if recover()!=nil{println("caught")}else{panic("missing assertion failure")}
 }()
 task()
}
func main(){catch(bad);println("done")}
`

// Keep the positive ordinary same-signature assertion, comma-ok
// mismatch and typed nil distinction separate from the recovery graph.
// A source admission failure in either cannot be counted as parity.
const typedIRNonemptyAssertionSuccessNeutral = `package main
type Small struct{ data int }
type Wide struct{ text string }
func (*Small) Read() int8 { return 7 }
func (*Wide) Read() int64 { return 91 }
type Narrow interface{ Read() int8 }
type Alternate interface{ Read() int8 }
type Large interface{ Read() int64 }
func main(){
 var p *Small
 var value Narrow=p
 println(value!=nil,value.(Alternate).Read())
 _,ok:=value.(Large)
 println(ok)
 var w *Wide
 var wide Large=w
 println(wide!=nil,wide.Read())
}
`

func TestTypedIRRecoverKnownNonemptyInterfaceAssertionNeutral(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-nonempty-interface-assertion",func(*testing.T)string{return typedIRRecoverNonemptyAssertionNeutral},"","caught\ndone\n")
}
func TestTypedIRKnownNonemptyInterfaceAssertionSuccessNeutral(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/nonempty-interface-assertion-success",func(*testing.T)string{return typedIRNonemptyAssertionSuccessNeutral},"","true 7\nfalse\ntrue 91\n")
}

func TestTypedIRRecoverKnownMissingMethodCopiedReceipts(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRRecoverNonemptyAssertionNeutral)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked nonempty assertion source",e)}
 owner:=readableStraightActualFunction(t,p,"bad")
 data,ok:=typedIRRecoverKnownMissingMethodFrame(p,q,owner)
 if !ok||data==nil||len(data.traps)!=1{t.Fatal("different actual finite nonempty interface assertion")}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||len(plan.interfaceTrapSites)!=1{t.Fatal("missing actual composed finite formal/receiver/method trap receipt")}
 var site typedIRRecoverSite
 var proof *typedIRRecoverInterfaceTrap
 for k,v:=range data.traps{site,proof=k,v}
 if proof==nil||proof.missing==nil||proof.missing.missing!="Read"||proof.missing.concreteName!="*main.Small"||proof.missing.targetName!="main.Large"{
  t.Fatal("different actual checked missing-method identity",proof)
 }
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh,ok:=typedIRRecoverKnownMissingMethodFrame(p,q,owner)
  current:=typedIRRecoverInterfaceTrapCurrent(p,q,plan,site,owner.Blocks[site.block].Instrs[site.index])
  enclosing:=prepareTypedIRRecover(p,q)
  restore()
  if ordinary!=nil||ok||fresh!=nil||current||enclosing!=nil||verifyTypedIR(p)!=nil||
     !typedIRRecoverInterfaceTrapCurrent(p,q,plan,site,owner.Blocks[site.block].Instrs[site.index])||prepareTypedIRRecover(p,q)==nil{
   t.Fatal(label,ordinary,ok,current)
  }
 }
 // Source position, SSA inputs and target typed method set are distinct.
 old:=owner.Blocks[site.block].Instrs[site.index]
 copied:=typedIRRecoverCopiedInstruction(old)
 copied.Span=owner.Blocks[site.block].Instrs[site.index+1].Span
 if copied.Span==old.Span{t.Fatal("missing distinct actual assertion/consumer spans")}
 owner.Blocks[site.block].Instrs[site.index]=copied
 check("copied same-typed assertion with different source position",func(){owner.Blocks[site.block].Instrs[site.index]=old})
 // Keep the real argument and same ordinary builtin family but retarget
 // the unreachable print to the independently existing println symbol.
 rows:=owner.Blocks[site.block].Instrs
 consumer:=len(rows)-1
 prior:=rows[consumer]
 var alternate IRSymbolID
 for _,row:=range p.Symbols[1:]{if row.Object==types.Universe.Lookup("println"){alternate=row.ID}}
 if alternate==0||alternate==prior.Symbol||p.Symbols[prior.Symbol].Object!=types.Universe.Lookup("print"){t.Fatal("different actual independent print symbols")}
 copied=typedIRRecoverCopiedInstruction(prior);copied.Symbol=alternate
 rows[consumer]=copied
 check("copied unrelated unreachable consumer builtin",func(){rows[consumer]=prior})
 // Method names alone do not authorize this missing-signature trap.
 // The ordinary IR itself remains unchanged while a checked target
 // method key receipt has been replaced by the source key.
 methodAt:=-1
 for j,row:=range q.methods{if row.ID==proof.missing.targetKey{methodAt=j}}
 if methodAt<0||proof.missing.targetKey==proof.missing.sourceKey{t.Fatal("different actual required method IDs")}
 saved:=q.methods[methodAt]
 q.methods[methodAt].ID=proof.missing.sourceKey
 check("copied same-name different-signature method key",func(){q.methods[methodAt]=saved})
}

// The known mismatched target never demands the wrong concrete
// method's body. Exercise the separate ordinary materialized receiver
// leaf on the independently successful interface source instead.
func TestTypedIRRecoverOrdinaryMaterializedConstantReceiverCopiedLeaf(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRNonemptyAssertionSuccessNeutral)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual successful ordinary method source",e)}
 seen:=0
 for _,f:=range p.Functions{
  if f==nil||f.Receiver==0{continue}
  leaf,ok:=typedIRRecoverConstantReceiverProof(p,q,f)
  if !ok||leaf==nil||!leaf.current(p,q){t.Fatal("different actual demanded ordinary method leaf")}
  seen++
  before:=f.Blocks[leaf.entry].Instrs[0]
  changed:=typedIRRecoverCopiedInstruction(before)
  changed.Constant=constant.MakeInt64(42)
  f.Blocks[leaf.entry].Instrs[0]=changed
  ordinary:=verifyTypedIR(p)
  stale:=leaf.current(p,q)
  fresh,ok:=typedIRRecoverConstantReceiverProof(p,q,f)
  f.Blocks[leaf.entry].Instrs[0]=before
  if ordinary!=nil||stale||ok||fresh!=nil||!leaf.current(p,q)||verifyTypedIR(p)!=nil{
   t.Fatal("copied same-typed method constant retained source leaf authority",ordinary,stale,ok)
  }
 }
 if seen==0{t.Fatal("no independently demanded ordinary receiver method")}
}

// Exact untouched Go1.26.3 witness after the measured source-only
// refusal retained on #2279. Native and Rust never execute until the
// whole original source is actually admitted by the ordinary path.
func TestTypedIRUntouchedOfficialInterfaceReturntypeWholeCommandParity(t *testing.T){
 const module="example.invalid/official-interface-returntype"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalRecover:true,
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"interface/returntype.go","4d86f39184090727a471f5881851d32f760310c4")
   if len(raw)!=670{t.Fatal("different exact original interface result-signature command")}
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_interface_returntype"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   marker:=[]byte(`crate::go_recover::recover_missing_interface_method("*main.S", "main.I2", "Name")`)
   for _,dir:=range []string{plain,readable}{
    if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=1{t.Fatal("different actual original missing-method marker",dir)}
   }
  },
 })
}

// The new private language marker has the exact missing-method panic
// text, not the older empty-interface assertion message or Rust expect.
// After one recovered assertion the same known source trap is called
// outside that deferred scope; GOTRACEBACK=none gives exact native text.
func TestTypedIRRecoverKnownMissingMethodFatalText(t *testing.T){
 source:=strings.Replace(typedIRRecoverNonemptyAssertionNeutral,
  "func main(){catch(bad);println(\"done\")}","func main(){catch(bad);bad()}",1)
 if source==typedIRRecoverNonemptyAssertionNeutral{t.Fatal("different exact neutral entry")}
 const module="example.test/recover-nonempty-interface-fatal"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalRecover:true,
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":source},
  aliases:map[string]string{module:"recover_nonempty_interface_fatal"},packages:map[string]string{"main.go":module},
  expectedExit:2,expectedStderr:"caught\npanic: interface conversion: *main.Small is not main.Large: missing method Read\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   marker:=[]byte(`crate::go_recover::recover_missing_interface_method("*main.Small", "main.Large", "Read")`)
   for _,dir:=range []string{plain,readable}{
    if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=1{t.Fatal("different actual fatal missing-method marker",dir)}
   }
  },
 })
}

// A locally valid missing-method trap is not sufficient authority for
// the finite callable owner. The direct call keeps the trap frame
// materialized, but only the unrelated explicit-panic function is
// selected by catch's checked nonnil callable formal.
func TestTypedIRRecoverKnownMissingMethodUnselectedOwner(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 source:=strings.Replace(typedIRRecoverNonemptyAssertionNeutral,
  "func main(){catch(bad);println(\"done\")}",
  "func other(){panic(\"other\")}\nfunc main(){catch(other);bad()}",1)
 if source==typedIRRecoverNonemptyAssertionNeutral{t.Fatal("different exact neutral entry")}
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different ordinary checked owner control",err)}
 bad:=readableStraightActualFunction(t,p,"bad")
 other:=readableStraightActualFunction(t,p,"other")
 catcher:=readableStraightActualFunction(t,p,"catch")
 entry:=readableStraightActualFunction(t,p,"main")
 direct:=0
 for _,block:=range entry.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op==IRCall&&typedIRRecoverDirect(p,q,entry,op)==bad{direct++}
  }
 }
 if direct!=1{t.Fatal("missing exact actual direct reachability of unselected trap",direct)}
 data,ok:=typedIRRecoverKnownMissingMethodFrame(p,q,bad)
 if !ok||data==nil||len(data.traps)!=1{t.Fatal("unselected owner did not retain the independent local trap receipt")}
 for site,trap:=range data.traps{
  if site.owner!=bad||trap==nil||trap.kind!=typedIRRecoverInterfaceMissingMethod||trap.missing==nil{
   t.Fatal("different actual known missing-method trap")
  }
 }
 formal,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||formal==nil||!formal.current(p,q)||len(formal.targets)!=1||len(formal.targets[catcher])!=1||
  formal.targets[catcher][0]!=other||other==bad{t.Fatal("different actual finite callable selection")}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("unselected missing-method trap obtained finite recovery authority")}
}
