package compiler

import (
 "crypto/sha256"
 "fmt"
 "go/types"
 "strings"
 "testing"
)

// Independent generic callers have unequal concrete choices even at the
// same instantiation. Both same-type formals are fresh independent backing.
const typedIRClosedIndexedFormalNeutral = `package main
import "fmt"
func dump[T comparable](tag T, xs, spare []any) {
 for i:=0; i<len(xs); i++ {
  j:=i
  fmt.Printf("%v=%v|%v\n",tag,xs[i],spare[j])
 }
}
func main(){
 dump(7,[]any{12,"a",nil},[]any{"x",23,true})
 dump(8,[]any{false,"b"},[]any{nil,4})
 dump("next",[]any{"yes",9},[]any{11,false})
}
`

func TestTypedIRClosedIndexedInterfaceFormalActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRClosedIndexedFormalNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual independently checked interface slice formal",err)}
 hits:=0
 for _,f:=range p.Functions{
  if f==nil{continue}
  for _,block:=range f.Blocks{for _,op:=range block.Instrs{
   if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1{continue}
   pl:=f.Places[op.Places[0]]
   if pl.Kind!=IRPlaceIndex{continue}
   family,ok:=q.closedIndexedInterfaceFormalFamily(f,op.Results[0],op)
   if !ok{t.Fatal("missing actual indexed element family")}
   if f.Instance==0||len(f.Params)!=3{t.Fatal("wrong instantiated source body")}
   for atom:=range family{
    if atom.kind==directFamilyNil{continue}
    if atom.kind!=directFamilyConcrete||atom.typ==0||int(atom.typ)>=len(p.Types){t.Fatal("non-concrete closed element family",atom)}
    typ:=p.Types[atom.typ].Go
    if !types.Identical(typ,types.Typ[types.Int])&&!types.Identical(typ,types.Typ[types.String])&&!types.Identical(typ,types.Typ[types.Bool]){t.Fatal("unexpected element family",typ)}
   }
   if len(family)<2{t.Fatal("lost independent caller family union",family)}
   hits++
  }}
 }
 if hits!=4{t.Fatal("different actual two instantiated/two formal index roster",hits)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked neutral Rust emission",err)}
}

func TestTypedIRClosedIndexedInterfaceFormalCopiedSamples(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "fmt"
func show[T comparable](tag T,xs,spare []any,i,j int){
 fmt.Printf("%v:%v|%v|%v",tag,j,xs[i],spare[j])
}
func main(){show(1,[]any{11,12},[]any{"other",false},0,1)}
`
 p:=readableStraightActualSource(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{t.Fatal("actual source before copied controls",err)}
 var f *IRFunction
 var load IRInstr
 for _,fn:=range p.Functions{if fn==nil||len(fn.Params)!=5{continue};for _,b:=range fn.Blocks{for _,op:=range b.Instrs{
  if load.Op==0&&op.Op==IRLoad&&len(op.Places)==1&&fn.Places[op.Places[0]].Kind==IRPlaceIndex{f=fn;load=op}
 }}}
 if f==nil||len(load.Results)!=1{t.Fatal("missing actual selected source index")}
 selected:=load.Results[0]
 if _,ok:=q.closedIndexedInterfaceFormalFamily(f,selected,load);!ok{t.Fatal("unmodified family absent")}
 ix:=newTypedIRStaticCallableIndex(q.familyBindings,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("missing actual source physical index")}
 pl:=f.Places[load.Places[0]]
 base,ok:=ix.producer(pl.Base)
 if !ok||len(base.Places)!=1{t.Fatal("different actual base")}
 baseID:=base.Places[0]
 baseOriginal:=f.Places[baseID]
 if baseOriginal.Symbol!=f.Params[1]||f.Params[1]==f.Params[2]{t.Fatal("wrong distinct formal controls")}
 rejectRestore:=func(t *testing.T,restore func()){
  t.Helper()
  if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("ordinary-valid copied control required",e)}
  _,ok:=q.closedIndexedInterfaceFormalFamily(f,selected,load)
  restore()
  if ok{t.Fatal("copied physical source sample retained closed family")}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("restored ordinary typed verifier",e)}
  if _,ok:=q.closedIndexedInterfaceFormalFamily(f,selected,load);!ok{t.Fatal("restored family refused")}
 }
 t.Run("different-formal",func(t *testing.T){
  f.Places[baseID].Symbol=f.Params[2]
  rejectRestore(t,func(){f.Places[baseID]=baseOriginal})
 })
 t.Run("different-index",func(t *testing.T){
  index,ok:=ix.producer(pl.Index)
  if !ok||len(index.Places)!=1{t.Fatal("missing actual original index")}
  id:=index.Places[0];old:=f.Places[id]
  if old.Symbol!=f.Params[3]||f.Params[3]==f.Params[4]||p.Symbols[f.Params[3]].Type!=p.Symbols[f.Params[4]].Type{t.Fatal("different same-type index formals")}
  f.Places[id].Symbol=f.Params[4]
  rejectRestore(t,func(){f.Places[id]=old})
 })
 var caller *IRFunction
 var call *IRInstr
 for _,fn:=range p.Functions{if fn==nil{continue};for j:=range fn.Blocks{for k:=range fn.Blocks[j].Instrs{
  op:=&fn.Blocks[j].Instrs[k]
  if op.Op==IRCall&&op.Symbol==f.Symbol{if call!=nil{t.Fatal("unexpected distinct caller")};caller,call=fn,op}
 }}}
 if caller==nil||call==nil||len(call.Inputs)!=5{t.Fatal("no exact direct caller row")}
 t.Run("different-caller-literal",func(t *testing.T){
  prev:=call.Inputs[1]
  call.Inputs[1]=call.Inputs[2]
  rejectRestore(t,func(){call.Inputs[1]=prev})
 })
 t.Run("different-member-sample",func(t *testing.T){
  cix:=newTypedIRStaticCallableIndex(q.familyBindings,caller,newTypedIRRecursiveMethodFileIndex(p))
  if cix==nil{t.Fatal("missing caller index")}
  lit,ok:=cix.producer(call.Inputs[1])
  if !ok||lit.Op!=IRComposite||len(lit.Inputs)!=2{t.Fatal("missing caller literal")}
  first,ok:=cix.producer(lit.Inputs[0]);if !ok||first.Op!=IRBox||len(first.Inputs)!=1{t.Fatal("first member not actual box")}
  second,ok:=cix.producer(lit.Inputs[1]);if !ok||second.Op!=IRBox||len(second.Inputs)!=1{t.Fatal("second member not actual box")}
  pos:=cix.positions[lit.Inputs[1]]
  row:=&caller.Blocks[pos.block].Instrs[pos.index]
  original:=row.Inputs[0];row.Inputs[0]=first.Inputs[0]
  rejectRestore(t,func(){row.Inputs[0]=original})
 })
}

func TestTypedIRClosedIndexedInterfaceFormalAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,code string}{
  {"forwarded",`func dump(xs []any){fmt.Printf("%v",xs[0])};func main(){xs:=[]any{1};dump(xs)}`},
  {"alias",`func dump(xs []any){z:=xs;fmt.Printf("%v",xs[0]);_ = z};func main(){dump([]any{1})}`},
  {"rebind",`func dump(xs []any){xs=[]any{2};fmt.Printf("%v",xs[0])};func main(){dump([]any{1})}`},
  {"write-element",`func dump(xs []any){xs[0]="x";fmt.Printf("%v",xs[0])};func main(){dump([]any{1})}`},
  {"address-element",`func dump(xs []any){a:=&xs[0];fmt.Printf("%v",xs[0]);_ = a};func main(){dump([]any{1})}`},
  {"retained-call",`func dump(xs []any){fmt.Printf("%v",xs[0])};func main(){f:=dump;f([]any{1});dump([]any{2})}`},
  {"unsupported-concrete",`func dump(xs []any){fmt.Printf("%v",xs[0])};func main(){dump([]any{struct{ A int }{1}})}`},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,"package main\nimport \"fmt\"\n"+row.code+"\n")
  _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil||!strings.Contains(err.Error(),"native fmt dynamic nonlocal storage is not yet proved"){t.Fatal("different adjacent indexed family boundary",err)}
 })}
}

func TestTypedIRClosedIndexedInterfaceFormalNilIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,program string;nilFamily bool}{
  {"universe-nil",`package main
import "fmt"
func dump(xs []any){fmt.Printf("%v",xs[0])}
func main(){dump([]any{nil})}
`,true},
  {"shadowed-nil",`package main
import "fmt"
func dump(xs []any){fmt.Printf("%v",xs[0])}
func main(){nil:=5;dump([]any{nil})}
`,false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.program)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil{t.Fatal("exact actual source nil identity",err)}
  var f *IRFunction;var load IRInstr
  for _,fn:=range p.Functions{if fn==nil{continue};for _,block:=range fn.Blocks{for _,op:=range block.Instrs{
   if op.Op==IRLoad&&len(op.Places)==1&&fn.Places[op.Places[0]].Kind==IRPlaceIndex{f,load=fn,op}
  }}}
  if f==nil||len(load.Results)!=1{t.Fatal("missing actual formal read")}
  family,ok:=q.closedIndexedInterfaceFormalFamily(f,load.Results[0],load)
  if !ok||len(family)!=1||family[typedIRDirectAtom{kind:directFamilyNil}]!=row.nilFamily{t.Fatal("wrong source nil family",family)}
  if row.nilFamily{return}
  var caller *IRFunction;var box *IRInstr
  for _,fn:=range p.Functions{if fn==nil{continue};for j:=range fn.Blocks{for k:=range fn.Blocks[j].Instrs{
   i:=&fn.Blocks[j].Instrs[k];if i.Op==IRBox{if box!=nil{t.Fatal("multiple candidate boxes")};caller,box=fn,i}
  }}}
  if caller==nil||box==nil||len(box.Inputs)!=1{t.Fatal("missing actual checked concrete box")}
  prev:=*box
  box.Op=IRZero;box.Inputs=nil
  if e:=verifyTypedIR(p);e!=nil{*box=prev;t.Fatal("forged contextual zero is not ordinary-valid",e)}
  _,admitted:=q.closedIndexedInterfaceFormalFamily(f,load.Results[0],load)
  *box=prev
  if admitted{t.Fatal("shadowed source identifier acquired true nil family")}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("restored typed verifier",e)}
  if restored,ok:=q.closedIndexedInterfaceFormalFamily(f,load.Results[0],load);!ok||restored[typedIRDirectAtom{kind:directFamilyNil}]{t.Fatal("restored concrete not recovered",restored)}
 })}
}

func TestTypedIRClosedIndexedInterfaceFormalProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const expected="7=12|x\n7=a|23\n7=<nil>|true\n8=false|<nil>\n8=b|4\nnext=yes|11\nnext=9|false\n"
 const module="example.test/indexed-interface-formals"
 load:=func(t *testing.T)string{
  t.Helper()
  if len(typedIRClosedIndexedFormalNeutral)!=307||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRClosedIndexedFormalNeutral)))!="c8df76f3b5ac45a21cecb265a7e91ba3dd76ea261c5bcb2b2e57911c95e091b5"||len(expected)!=72||fmt.Sprintf("%x",sha256.Sum256([]byte(expected)))!="0b10beae2ce17530080421bddba7e8815e039d4deaa4c361790a1c7874ce50ab"{t.Fatal("different exact independently measured complete source/native oracle")}
  return typedIRClosedIndexedFormalNeutral
 }
 // Existing source-first full command parity owns native Go execution,
 // Cargo debug/release and actual linked counterpart without Go on
 // either build or runtime paths, in each original naming layout.
 for _,row:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(row.name,func(t *testing.T){
   stderr:=""
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,"",load,0,expected,&stderr,true,nil,"",row.readable)
  })
 }
}

const typedIRClosedIndexedSelectedNeutral = `package main
import "fmt"
func report[T comparable](tag T,xs []any){
 for i:=0;i<len(xs);i++{fmt.Printf("%v:%v\n",tag,xs[i])}
}
func enter[T comparable](tag T){report(tag,[]any{11,"x"})}
func DormantFamily(){report(7,[]any{struct{N int}{9}})}
func DormantRetained(){f:=report[int];f(7,[]any{1})}
func main(){enter(7);enter("next")}
`

func TestTypedIRClosedIndexedSelectedSourceOccurrences(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRClosedIndexedSelectedNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual selected caller source with independent dormant family",err)}
 var target *IRFunction;var load IRInstr
 var otherCaller *IRFunction
 for _,f:=range p.Functions{
  if f==nil||f.Decl==nil{continue}
  if f.Decl.Name.Name=="DormantFamily"||f.Decl.Name.Name=="DormantRetained"{t.Fatal("different demand graph, dormant owner selected")}
  if f.Decl.Name.Name=="enter"&&len(f.Params)==1&&types.Identical(p.Types[p.Symbols[f.Params[0]].Type].Go,types.Typ[types.String]){otherCaller=f}
  if f.Decl.Name.Name!="report"||len(f.Params)!=2||!types.Identical(p.Types[p.Symbols[f.Params[0]].Type].Go,types.Typ[types.Int]){continue}
  for _,b:=range f.Blocks{for _,op:=range b.Instrs{if op.Op==IRLoad&&len(op.Places)==1&&f.Places[op.Places[0]].Kind==IRPlaceIndex{target,load=f,op}}}
 }
 if target==nil||otherCaller==nil||len(load.Results)!=1{t.Fatal("different two-instantiation selected source roster")}
 family,ok:=q.closedIndexedInterfaceFormalFamily(target,load.Results[0],load)
 if !ok||len(family)!=2{t.Fatal("dormant disjoint family included or selected family lost",family)}
 // A physical caller list copied without one demanded specialization
 // does not make that lexical owner unentered. Its other selected
 // specialization shares the same lexical direct call identifier.
 original:=p.Functions
 copied:=make([]*IRFunction,0,len(original)-1)
 for _,f:=range original{if f!=otherCaller{copied=append(copied,f)}}
 if len(copied)!=len(original)-1{t.Fatal("different copied selected caller inventory")}
 p.Functions=copied
 _,admitted:=q.closedIndexedInterfaceFormalFamily(target,load.Results[0],load)
 p.Functions=original
 if admitted{t.Fatal("missing demanded physical specialization accepted as unentered")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual selected graph",err)}
 if _,ok:=q.closedIndexedInterfaceFormalFamily(target,load.Results[0],load);!ok{t.Fatal("restored source family refused")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual selected source Rust emission",err)}
}

func TestTypedIRClosedIndexedSelectedSourceAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"entered-disjoint-family",strings.Replace(typedIRClosedIndexedSelectedNeutral,`enter("next")`,`enter("next");DormantFamily()`,1)},
  {"entered-retained-reference",strings.Replace(typedIRClosedIndexedSelectedNeutral,`enter("next")`,`enter("next");DormantRetained()`,1)},
  {"unresolved-nested-literal",typedIRClosedIndexedSelectedNeutral+"func dormantNested(){_=func(){report(7,[]any{1})}}\n"},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil||!strings.Contains(err.Error(),"native fmt dynamic nonlocal storage is not yet proved"){t.Fatal("different selected source occurrence boundary",err)}
  })
 }
}

func TestTypedIRClosedIndexedSelectedSourceProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const expected="7:11\n7:x\nnext:11\nnext:x\n"
 const module="example.test/selected-indexed-interface-source"
 load:=func(t *testing.T)string{return typedIRClosedIndexedSelectedNeutral}
 for _,row:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(row.name,func(t *testing.T){
   stderr:=""
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,"",load,0,expected,&stderr,true,nil,"",row.readable)
  })
 }
}

const typedIRClosedIndexedSelectedNoDormantNeutral = `package main
import "fmt"
func report[T comparable](tag T,xs []any){
 for i:=0;i<len(xs);i++{fmt.Printf("%v:%v\n",tag,xs[i])}
}
func enter[T comparable](tag T){report(tag,[]any{11,"x"})}
func main(){enter(7);enter("next")}
`

// Independent copied selected inventory: one lexical report call is
// present in two actual enter specializations, with no dormant caller
// that could independently make the old all-source fallback refuse.
// The copied inventory is intentionally incomplete, not claimed to
// pass the ordinary verifier.
func TestTypedIRClosedIndexedSelectedSourceIncompleteInventory(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRClosedIndexedSelectedNoDormantNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual selected source with no dormant caller",err)}
 var target,integerCaller,stringCaller *IRFunction
 var load IRInstr
 for _,f:=range p.Functions{
  if f==nil||f.Decl==nil{continue}
  if f.Decl.Name.Name=="enter"&&len(f.Params)==1{
   actual:=p.Types[p.Symbols[f.Params[0]].Type].Go
   if types.Identical(actual,types.Typ[types.Int]){integerCaller=f}
   if types.Identical(actual,types.Typ[types.String]){stringCaller=f}
  }
  if f.Decl.Name.Name!="report"||len(f.Params)!=2||!types.Identical(p.Types[p.Symbols[f.Params[0]].Type].Go,types.Typ[types.Int]){continue}
  for _,b:=range f.Blocks{for _,op:=range b.Instrs{if op.Op==IRLoad&&len(op.Places)==1&&f.Places[op.Places[0]].Kind==IRPlaceIndex{target,load=f,op}}}
 }
 if target==nil||integerCaller==nil||stringCaller==nil||integerCaller==stringCaller||
  integerCaller.Decl!=stringCaller.Decl||integerCaller.Body!=stringCaller.Body||integerCaller.Instance==stringCaller.Instance||
  len(load.Results)!=1{t.Fatal("different shared lexical actual specialization roster")}
 inst:=q.familyBindings.Graph.Instance(target.Instance)
 missing:=q.familyBindings.Graph.Instance(stringCaller.Instance)
 if inst==nil||inst.Origin==nil||inst.Package==nil||missing==nil||missing.Decl!=stringCaller.Decl{t.Fatal("missing actual selected source graph")}
 uses:=0
 for _,obj:=range inst.Package.Info.Uses{if obj==inst.Origin{uses++}}
 if uses!=1{t.Fatal("expected sole shared lexical report call",uses)}
 if family,ok:=q.closedIndexedInterfaceFormalFamily(target,load.Results[0],load);!ok||len(family)!=2{t.Fatal("actual complete selected family",family)}
 original:=p.Functions
 copied:=make([]*IRFunction,0,len(original)-1)
 for _,f:=range original{if f!=stringCaller{copied=append(copied,f)}}
 if len(copied)!=len(original)-1{t.Fatal("different copied selected inventory")}
 p.Functions=copied
 selectedStillDemanded:=q.familyBindings.Graph.Instance(stringCaller.Instance)==missing
 _,sourceAdmitted:=typedIRClosedIndexedSourceOccurrences(p,q.familyBindings,inst.Package,target.Package,inst.Origin)
 _,familyAdmitted:=q.closedIndexedInterfaceFormalFamily(target,load.Results[0],load)
 p.Functions=original
 if !selectedStillDemanded{t.Fatal("copied physical omission changed the actual demand graph")}
 // Once the selected inventory applies, neither the source census
 // nor the downstream family may accept the omitted specialization.
 if sourceAdmitted||familyAdmitted{t.Fatal("incomplete selected inventory admitted",sourceAdmitted,familyAdmitted)}
 t.Log("incomplete selected inventory rejected with shared lexical source and no dormant caller")
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual selected graph",err)}
 if family,ok:=q.closedIndexedInterfaceFormalFamily(target,load.Results[0],load);!ok||len(family)!=2{t.Fatal("restored source family",family)}
}

const typedIRSelectedReviewEntryRangeNeutral = `package main
import "fmt"
func report(xs []any){for i:=0;i<len(xs);i++{fmt.Printf("%v\n",xs[i])}}
func enter(){report([]any{11,"x"})}
func seq(yield func(int)bool){yield(5)}
func note(n int){println(n)}
func main(){enter(); for n:=range seq{defer note(n)}}
`

const typedIRSelectedReviewArchiveNeutral = `package main
import (
 "fmt"
 "example.test/middle"
)
func report(xs []any){for i:=0;i<len(xs);i++{fmt.Printf("%v\n",xs[i])}}
func enter(){report([]any{11,"x"})}
func dormant(){report([]any{struct{N int}{9}})}
func main(){middle.Marker();enter()}
`

func typedIRSelectedReviewArchiveFixture(t *testing.T,source string)*IRProgram{
 t.Helper()
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{
  base:"package base\nfunc Marker() {}\n",
  middle:"package middle\nimport \"example.test/base\"\nfunc Marker(){base.Marker()}\n",
  main:source,
 })
 p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
 if err!=nil||p==nil||p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource!=nil||p.Entry==0{t.Fatal("different actual plain archive command",err)}
 return p
}

func typedIRSelectedReviewTarget(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,archive bool,expected int)(*IRFunction,*types.Func,*Package){
 t.Helper()
 entry:=p.Function(p.Entry)
 if entry==nil||b==nil||b.Graph==nil||b.Graph.selectedSourceProgram!=nil||b.Graph.manualPlan!=nil{t.Fatal("different actual ordinary entry graph")}
 if archive!=(p.archiveSource!=nil)||archive!=(entry.RangeDeferOwner==0){t.Fatal("different actual independent range-defer/archive custody",archive,entry.RangeDeferOwner)}
 var target *IRFunction
 for _,f:=range p.Functions{
  if f!=nil&&f.Decl!=nil&&f.Decl.Name.Name=="report"{
   if target!=nil{t.Fatal("duplicate actual report")}
   target=f
  }
 }
 if target==nil||target.Package!=entry.Package{t.Fatal("missing actual direct target")}
 inst:=b.Graph.Instance(target.Instance)
 if inst==nil||inst.Origin==nil||inst.Package==nil{t.Fatal("missing actual direct checked origin")}
 count:=0
 for _,obj:=range inst.Package.Info.Uses{if obj==inst.Origin{count++}}
  if count!=expected{t.Fatal("different actual lexical source roster",count,expected)}
 return target,inst.Origin,inst.Package
}


func TestTypedIRClosedIndexedSelectedSourceEntryAndArchiveProfiles(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 directRange:=strings.Replace(typedIRSelectedReviewEntryRangeNeutral,"main(){enter();","main(){report([]any{11,\"x\"});",1)
 archiveNoDormant:=strings.Replace(typedIRSelectedReviewArchiveNeutral,"func dormant(){report([]any{struct{N int}{9}})}\n","",1)
 if directRange==typedIRSelectedReviewEntryRangeNeutral||archiveNoDormant==typedIRSelectedReviewArchiveNeutral{t.Fatal("different actual independent source variants")}
 for _,row:=range []struct{name,source string;archive,admit bool;lexical,active int}{
  {"unrelated-entry-range-defer",typedIRSelectedReviewEntryRangeNeutral,false,true,1,1},
  {"actual-range-defer-caller",directRange,false,false,2,1},
  {"plain-archive-dormant",typedIRSelectedReviewArchiveNeutral,true,false,2,2},
  {"plain-archive-only-active",archiveNoDormant,true,true,1,1},
 }{
  t.Run(row.name,func(t *testing.T){
   load:=func()*IRProgram{
    if row.archive{return typedIRSelectedReviewArchiveFixture(t,row.source)}
    return readableStraightActualSource(t,row.source)
   }
   // Observe the actual source census independently of later
   // formatter preparation. The dormant archive call remains in the
   // all-source roster, whereas an unrelated entry range-defer does
   // not qualify its actual helper caller as a range-defer owner.
   p:=load()
   b,e:=prepareTypedIRReachableFunctions(p)
   if e!=nil{t.Fatal("actual demand graph",e)}
   if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual lower",e)}
   target,origin,source:=typedIRSelectedReviewTarget(t,p,b,row.archive,row.lexical)
   uses,ok:=typedIRClosedIndexedSourceOccurrences(p,b,source,target.Package,origin)
   if !ok||len(uses)!=row.active{t.Fatal("different actual selected/all-source roster",ok,len(uses),row.active)}
   if !row.archive{
    actualEntry:=p.Entry
    p.Entry=target.Symbol
    _,forgedEntry:=typedIRClosedIndexedSourceOccurrences(p,b,source,target.Package,origin)
    p.Entry=actualEntry
    p.archiveSource=&typedIROrdinaryArchivedSource{}
    _,forgedArchive:=typedIRClosedIndexedSourceOccurrences(p,b,source,target.Package,origin)
    p.archiveSource=nil
    if forgedEntry||forgedArchive{t.Fatal("forged entry or malformed archive profile acquired fallback")}
    if restored,ok:=typedIRClosedIndexedSourceOccurrences(p,b,source,target.Package,origin);!ok||len(restored)!=row.active{t.Fatal("restored actual profile roster",ok,len(restored))}
   }
   actual:=load()
   q,stock,e:=typedIRErrorsJoinPrepareOrdinary(actual)
   if row.admit{
    if e!=nil||q==nil||stock==nil||!stock.matches(actual,q){t.Fatal("actual supported profile refused",e)}
   }else if e==nil||!strings.Contains(e.Error(),"native fmt dynamic nonlocal storage is not yet proved"){
    t.Fatal("different actual unsupported caller/profile boundary",e)
   }
  })
 }
}
