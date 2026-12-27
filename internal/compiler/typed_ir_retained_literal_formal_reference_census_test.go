package compiler

import(
 "go/ast"
 "testing"
)

// A valid independently checked retained literal transfer is not
// authority for an unregistered extra direct helper reference. This
// checks the completed incoming census rather than the earlier
// singleton guard that rejects a second registered literal.
func TestTypedIRRetainedLiteralFormalRejectsUnregisteredHelperReference(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func apply(op func([]int)[]int,v []int)[]int{return op(v)}
func named(v []int)[]int{v[0]+=3;return v}
func worker(out chan any){out<-uint16(1)}
func main(){
 rows:=[]int{4,7}
 f:=func(v []int)[]int{v[0]++;return v}
 copied:=f
 out:=make(chan any,1);go worker(out)
 first:=apply(copied,rows)
 second:=apply(named,rows)
 println(first[0],second[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual complete checked caller source frame missing")}
 var ctor IRInstr;var formation typedIRStaticCallablePosition
 var helper,named *IRFunction
 for _,f:=range p.Functions{
  if f.Decl!=nil&&f.Decl.Name.Name=="named"{if named!=nil{t.Fatal("actual named source target not unique")};named=f}
 }
 var first,second typedIRStaticCallablePosition
 var direct,extra IRInstr
 var firstID,secondID *ast.Ident
 ctors:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMakeClosure{ctors++;ctor=i;formation=at}
  if i.Op!=IRCall||i.Callee!=0||i.Symbol==0{continue}
  selected,ok:=typedIRRegionDirectTarget(b,entry,i)
  if !ok||selected==nil||selected.Decl==nil||selected.Decl.Name.Name!="apply"{continue}
  if helper!=nil&&helper!=selected{t.Fatal("actual distinct helper target appeared")};helper=selected
  if len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("actual helper direct argument/result roster differs")}
  expr,source,_,ok:=ix.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||source!=ix.base.source{t.Fatal("actual direct helper source expression missing")}
  ce:=expr.(*ast.CallExpr)
  fun,ok:=ast.Unparen(ce.Fun).(*ast.Ident);arg,yes:=ast.Unparen(ce.Args[0]).(*ast.Ident)
  if !ok||!yes||source.Info.Uses[fun]!=source.Info.Defs[helper.Decl.Name]{t.Fatal("actual checked direct helper source object differs")}
  value,ok:=ix.producer(i.Inputs[0])
  if !ok{t.Fatal("actual direct callback operand missing")}
  switch arg.Name{
  case "copied":
   if first.block!=0||value.Op!=IRLoad||len(value.Places)!=1||value.Span!=p.SpanNode(arg)||
      p.Symbols[entry.Places[value.Places[0]].Symbol].Object!=source.Info.Uses[arg]{t.Fatal("actual independently valid copied literal direct operand differs")}
   first,direct,firstID=at,i,fun
  case "named":
   if second.block!=0||named==nil||value.Op!=IRFuncRef||value.Symbol!=named.Symbol||
      value.Span!=p.SpanNode(arg)||source.Info.Uses[arg]!=source.Info.Defs[named.Decl.Name]{
    t.Fatal("actual extra direct helper reference is not the distinct checked named function operand")
   }
   second,extra,secondID=at,i,fun
  default:t.Fatal("unexpected actual checked direct callback source")
  }
 }}
 if ctors!=1||helper==nil||named==nil||first.block==0||second.block==0||firstID==nil||secondID==nil||
    firstID==secondID||!ix.dominates(first,second)||!frame.once(first.block)||!frame.once(second.block)||
    direct.Inputs[0]==extra.Inputs[0]{t.Fatal("actual one literal construction and two distinct reachable direct helper sites differ")}
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil{t.Fatal("actual independent private helper source frame missing")}
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b,literal:true,frame:func(f *IRFunction)*typedIRRetainedMethodFrame{
  if f==entry{return frame};if f==helper{return hf};return nil
 }}
 receipt,ok:=frame.proveLocalCallableWithTransfer(ctor,formation,typedIRRetainedCapturefreeLiteralConstructor,typedIRRetainedCapturefreeLiteralInvocation,tx)
 if !ok||receipt==nil||receipt.method||receipt.target==nil||receipt.owner!=entry||receipt.formation!=formation||
    receipt.transfer==nil||receipt.transfer.helper!=helper||receipt.transfer.call!=first||
    receipt.transfer.load!=ix.positions[direct.Inputs[0]]||receipt.transfer.argument!=0{
  t.Fatal("actual independently valid original single literal transfer did not register")
 }
 group:=receipt.transfer.group
 site:=typedIRParentRegionSite{entry,first.block,first.index}
 unregistered:=typedIRParentRegionSite{entry,second.block,second.index}
 if group==nil||tx.groups[helper]!=group||len(tx.groups)!=1||len(group.incoming)!=1||
    group.incoming[site]!=receipt.transfer||group.incoming[unregistered]!=nil||
    len(group.lexical)!=1||!group.lexical[firstID]||group.lexical[secondID]{
  t.Fatal("actual one receipt must not register the extra named reference")
 }
 source:=ix.base.source
 lexical:=census.checkedUses(source,source.Info.Uses[firstID])
 seen:=map[*ast.Ident]bool{}
 for _,id:=range lexical{seen[id]=true}
 references:=tx.references[helper.Symbol]
 if !tx.actualReference(helper,site)||!tx.actualReference(helper,unregistered)||
    len(references)!=2||len(lexical)!=2||!seen[firstID]||!seen[secondID]||
    !references[site]||!references[unregistered]{
  t.Fatal("actual independent complete physical and lexical incoming rosters must both contain the unregistered reference")
 }
 if tx.completeDirectGroups(){t.Fatal("unregistered actual second direct helper reference acquired completed literal target authority")}
 // Keep the actual source and physical IR unchanged. Independently
 // substitute only one test-local census at a time: the other original
 // count must still reject the registered singleton. The doubly reduced
 // proof-state control is intentionally artificial, validates the
 // isolating oracle only, and is never consumed by a planner.
 checkedObject:=source.Info.Uses[firstID]
 lexicalRows:=census.uses[source]
 if lexicalRows==nil||len(lexicalRows[checkedObject])!=2||len(lexical)!=2{t.Fatal("actual full lexical census cache missing")}
 originalRefs:=tx.references[helper.Symbol]
 originalLex:=lexicalRows[checkedObject]
 restoreCensuses:=func(){
  tx.references[helper.Symbol]=originalRefs
  lexicalRows[checkedObject]=originalLex
 }
 defer restoreCensuses()
 tx.references[helper.Symbol]=map[typedIRParentRegionSite]bool{site:true}
 if tx.completeDirectGroups(){t.Fatal("unregistered checked lexical use was hidden by a reduced physical reference census")}
 restoreCensuses()
 lexicalRows[checkedObject]=[]*ast.Ident{firstID}
 if tx.completeDirectGroups(){t.Fatal("unregistered actual physical reference was hidden by a reduced lexical census")}
 tx.references[helper.Symbol]=map[typedIRParentRegionSite]bool{site:true}
 if !tx.completeDirectGroups(){t.Fatal("isolating artificial census-pair control could not complete the registered single known site")}
 restoreCensuses()
 if len(tx.references[helper.Symbol])!=2||len(census.checkedUses(source,checkedObject))!=2||
    tx.completeDirectGroups(){t.Fatal("actual complete independent rosters not restored")}
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{
  t.Fatal("closure stage published terminal effects despite the unregistered actual incoming helper reference")
 }
}
