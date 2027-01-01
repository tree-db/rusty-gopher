package compiler

// Actual source-only positive/adverse checks. The product renderer itself
// remains a separate owner and physical generated parity gate.
import (
 "go/ast"
 "go/types"
 "reflect"
 "strings"
 "testing"
)

const rgPrivateProjectedArraySource=`package main
type Hook func(*R,int) int
type R struct{guard int; table,other [256]Hook}
func plus(p *R,x int)int{return x+1}
func (p *R) direct(q *R,b,c byte)int{
 if p.guard<0{return -1}
 {b:=c;if b==255{return -2}}
 h:=p.table[b];if h==nil{return 0};return h(p,1)
}
func (p *R) nested(q *R,d,e []byte,i,j int)int{
 if p.guard<0{return -1}
 h:=p.table[d[i]];if h==nil{return 0};return h(p,2)
}
func (p *R) rebind(q *R,d []byte,i int)int{
 if p.guard<0{return -1}
 p=q;h:=p.table[d[i]];if h==nil{return 0};return h(p,3)
}
func (p *R) noGuard(d []byte,i int)int{
 h:=p.table[d[i]];if h==nil{return 0};return h(p,4)
}
func (p *R) lateGuard(d []byte,i int)int{
 h:=p.table[d[i]];if p.guard<0{return -1};if h==nil{return 0};return h(p,5)
}
func (p *R) address(d []byte,i int)int{
 if p.guard<0{return -1}
 pp:=&p;if *pp==nil{return -2}
 h:=p.table[d[i]];if h==nil{return 0};return h(p,6)
}
func main(){
 p,q:=&R{},&R{}
 p.table[0]=plus;q.table[0]=plus
 d,e:=[]byte{0},[]byte{1}
 println(p.direct(q,0,1),p.nested(q,d,e,0,1),p.rebind(q,d,0),p.noGuard(d,0),p.lateGuard(d,0),p.address(d,0))
}
`

func rgProjectedArrayTestFrame(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner,name string)(irRustEmitter,IRInstr){
 t.Helper()
 var f *IRFunction
 for _,x:=range p.Functions{if x.Decl!=nil&&x.Decl.Name!=nil&&x.Decl.Name.Name==name{if f!=nil{t.Fatal("duplicate test source declaration")};f=x}}
 if f==nil{t.Fatal("missing actual test frame")}
 e:=irRustEmitter{p:p,fn:f,interfaces:q}
 e.immediateSliceReads=newTypedIRImmediateSliceReadPlan(e)
 e.immediateFieldReads=newTypedIRImmediateFieldReadPlan(e)
 if !typedIRImmediateFieldStoreOrdinary(e){t.Fatal("missing actual ordinary scope")}
 var op IRInstr;count:=0
 for _,b:=range f.Blocks[1:]{for at,x:=range b.Instrs{
  if x.Op==IRLoad&&len(x.Places)==1{
   pl:=f.Places[x.Places[0]]
   if pl.Kind==IRPlaceIndex&&pl.Parent!=0&&f.Places[pl.Parent].Kind==IRPlaceField{op=x;count++;e.block=b.ID;e.instructionIndex=at}
  }
 }}
 if count!=1{t.Fatal("different actual selected outer terminal Place",name,count)}
 return e,op
}
func rgProjectedArrayTestProof(e irRustEmitter,i IRInstr)*typedIRProjectedArrayProof{
 if len(i.Places)!=1{return nil}
 legacy,handled,err:=e.memoryPlaceLoad(i.Places[0])
 if err!=nil||!handled{return nil}
 return typedIRProjectedArrayValueProof(e,i,legacy)
}
func TestTypedIRPrivateProjectedArrayValueSourceProof(t *testing.T){
 p:=typedIRStringIndexTestProgram(t,rgPrivateProjectedArraySource)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{t.Fatal("actual checked ordinary",err)}
 for _,name:=range []string{"direct","nested","rebind","noGuard","lateGuard","address"}{
  e,i:=rgProjectedArrayTestFrame(t,p,q,name);a:=rgProjectedArrayTestProof(e,i)
  want:=name=="direct"||name=="nested"
  if (a!=nil)!=want{t.Fatal("different actual projected array source theorem",name,want)}
  if a!=nil&&(a.nested!=(name=="nested")||a.receiver!=e.fn.Receiver||!strings.Contains(a.legacy,"Array::index_place")||!strings.HasSuffix(a.legacy,".load()")||!typedIRStaticCallableDominates(e.fn,a.priorRow,a.receiverRow)){t.Fatal("different actual sampled projected proof",name)}
 }
 if len(p.Compiler.files)!=0{t.Fatal("unhooked source theorem emitted a file")}
 // Exact same-type copied physical controls, restore each before next.
 for _,name:=range []string{"direct","nested"}{
  e,i:=rgProjectedArrayTestFrame(t,p,q,name);old:=rgProjectedArrayTestProof(e,i)
  if old==nil{t.Fatal("missing actual copied-control positive")}
  f:=e.fn
  check:=func(label string,change,restore func()){
   t.Helper();t.Run(name+"-"+label,func(t *testing.T){
    change();defer restore()
    if err:=verifyTypedIR(p);err!=nil{t.Fatal("different generic-valid copied control",err)}
    if rgProjectedArrayTestProof(e,i)!=nil{t.Fatal("copied source acquired array authority")}
   })
   if err:=verifyTypedIR(p);err!=nil||!reflect.DeepEqual(rgProjectedArrayTestProof(e,i),old){t.Fatal("restored original source proof",err)}
  }
  fld:=&f.Places[old.field];saved:=fld.Field
  check("same-array-field",func(){fld.Field=[]int{2}},func(){fld.Field=saved})
  pr:=f.Blocks[old.receiverRow.block].Instrs[old.receiverRow.index]
  root:=&f.Places[pr.Places[0]];sym:=root.Symbol
  check("same-type-receiver",func(){root.Symbol=f.Params[0]},func(){root.Symbol=sym})
  prior:=f.Blocks[old.priorReceiverRow.block].Instrs[old.priorReceiverRow.index]
  before:=&f.Places[prior.Places[0]];bs:=before.Symbol
  check("different-prior-receiver",func(){before.Symbol=f.Params[0]},func(){before.Symbol=bs})
  if old.nested{
   r:=f.Blocks[old.innerIndexRow.block].Instrs[old.innerIndexRow.index];pl:=&f.Places[r.Places[0]];sid:=pl.Symbol
   check("same-type-inner-index",func(){pl.Symbol=f.Params[4]},func(){pl.Symbol=sid})
   r=f.Blocks[old.innerBaseRow.block].Instrs[old.innerBaseRow.index];pl=&f.Places[r.Places[0]];sid=pl.Symbol
   check("same-type-inner-slice",func(){pl.Symbol=f.Params[2]},func(){pl.Symbol=sid})
  }else{
   r:=f.Blocks[old.indexRow.block].Instrs[old.indexRow.index];pl:=&f.Places[r.Places[0]];sid:=pl.Symbol
   check("same-type-byte-index",func(){pl.Symbol=f.Params[2]},func(){pl.Symbol=sid})
   // The same-name sibling is outside the selected index use. Copying
   // both checked Uses and physical slot identity must still refuse.
   src,inst,_:=typedIRMethodSiteSourceRoots(q.familyBindings,f)
   bi,ok:=old.outer.Index.(*ast.Ident)
   if src==nil||inst==nil||!ok{t.Fatal("missing actual lexical index root")}
   orig:=src.Info.Uses[bi]
   if orig==nil{t.Fatal("missing actual original source byte variable")}
   var shadow *types.Var;var shadowID IRSymbolID
   for _,id:=range f.Locals{if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v!=orig&&v.Name()==bi.Name&&types.Identical(v.Type(),orig.Type()){
    if shadow!=nil{t.Fatal("duplicate same-name nonenclosing control")};shadow=v;shadowID=id
   }}
   if shadow==nil||shadowID==0||shadowID==sid||!typedIRPrivatePointerLocalLexical(src,bi,orig){t.Fatal("missing actual same-name nonenclosing control")}
   check("same-name-outside-lexical-scope",func(){src.Info.Uses[bi]=shadow;pl.Symbol=shadowID},func(){src.Info.Uses[bi]=orig;pl.Symbol=sid})
  }
 }
 if len(p.Compiler.files)!=0{t.Fatal("unhooked copied proof emitted a file")}
 // Actual emit/linked fallback and runtime demand are the separate
 // product gate; this source proof itself never emits a target file.
}
