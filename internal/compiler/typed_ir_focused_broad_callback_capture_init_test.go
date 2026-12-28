package compiler

import(
 "go/ast"
 "go/types"
 "testing"
)

func TestTypedIRPrivateCapturedInitializationIterationAndReceiver(t *testing.T){
 const src=`package main
type Value struct{ID uint32}
type Walker struct{Values []Value}
func(w *Walker)Each(fn func(Value)error)error{for _,v:=range w.Values{if e:=fn(v);e!=nil{return e}};return nil}
func gather(batches []Walker)int{
 var outer []uint32
 total:=0
 for _,w:=range batches{
  var per []uint32
  _=w.Each(func(v Value)error{per=append(per,v.ID);outer=append(outer,v.ID);return nil})
  total+=len(per)
 };return total+len(outer)
}
func (w *Walker)Count()int{return len(w.Values)}
func pair(a,b Walker)int{return a.Count()+b.Count()}
func main(){_ = gather(nil);_ = pair(Walker{},Walker{})}
`
 p,_,_:=typedIRCheckedParentDynamicRegionCommand(t,src)
 if p==nil||verifyTypedIR(p)!=nil{t.Fatal("missing verified actual ordinary source graph")}
 var root,pair *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil{switch f.Decl.Name.Name{case "gather":root=f;case "pair":pair=f}}}
 if root==nil||pair==nil{t.Fatal("missing actual checked frames")}
 info:=p.SourcePackage(root.Package).Info
 defs:=map[string]*ast.Ident{};var literal *ast.FuncLit
 ast.Inspect(root.Body,func(n ast.Node)bool{
  if l,ok:=n.(*ast.FuncLit);ok{if literal!=nil{t.Fatal("duplicate literal")};literal=l}
  if id,ok:=n.(*ast.Ident);ok&&(id.Name=="outer"||id.Name=="per")&&info.Defs[id]!=nil{defs[id.Name]=id}
  return true
 })
 if literal==nil||len(defs)!=2{t.Fatal("missing actual lexical capture source")}
 slots:=map[string]IRSymbolID{};for _,id:=range root.CapturedCells{
  for name,source:=range defs{if p.Symbols[id].Object==info.Defs[source]{slots[name]=id}}
 }
 if len(slots)!=2{t.Fatal("different actual two captured object slots")}
 findCtor:=func()typedIRArchiveRootCutProducer{
  var ctor typedIRArchiveRootCutProducer
  for _,b:=range root.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRMakeClosure{
    if ctor.block!=0{t.Fatal("duplicate physical lexical closure constructor")}
    ctor=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
  }}}
  if ctor.block==0{t.Fatal("missing actual physical root closure constructor")}
  return ctor
 }
 a,e:=typedIRPrivateCallbackCaptureInitialization(p,root,defs["outer"],literal,slots["outer"],false,findCtor())
 if e!=nil{t.Fatal("outer actual captured initializer refused",e)}
 b,e:=typedIRPrivateCallbackCaptureInitialization(p,root,defs["per"],literal,slots["per"],true,findCtor())
 if e!=nil{t.Fatal("per-iteration actual captured initializer refused",e)}
 if a.DeclarationBlock==b.DeclarationBlock||b.DeclarationBlock==root.Entry||
    b.DeclarationIndex+1!=b.ZeroIndex||b.ZeroIndex+1!=b.StoreIndex{t.Fatal("different actual captured initializer geometry",a,b)}
 from:=root.Blocks[b.DeclarationBlock].Instrs;entry:=root.Blocks[root.Entry].Instrs
 moved:=append([]IRInstr{},entry...);moved=append(moved,from[b.DeclarationIndex:b.StoreIndex+1]...)
 remaining:=append([]IRInstr{},from[:b.DeclarationIndex]...);remaining=append(remaining,from[b.StoreIndex+1:]...)
 root.Blocks[root.Entry].Instrs=moved;root.Blocks[b.DeclarationBlock].Instrs=remaining
 ordinary:=verifyTypedIR(p);_,bad:=typedIRPrivateCallbackCaptureInitialization(p,root,defs["per"],literal,slots["per"],true,findCtor())
 root.Blocks[root.Entry].Instrs=entry;root.Blocks[b.DeclarationBlock].Instrs=from
 if ordinary!=nil||bad==nil{t.Fatalf("different actual verifier-valid hoisted per-iteration local init: ordinary=%v private=%v",ordinary,bad)}
 if verifyTypedIR(p)!=nil{t.Fatal("original restored IR refused")}
 if _,e:=typedIRPrivateCallbackCaptureInitialization(p,root,defs["per"],literal,slots["per"],true,findCtor());e!=nil{t.Fatal("restored original iteration proof",e)}
 // A second same-type consumer of the actual zero is physically
 // verifier-valid but cannot borrow the original per-iteration
 // initializer's sole SSA writeback. Use the distinct outer slot so
 // this negative specifically checks the zero-use census.
 outerStore:=typedIRRecoverCopiedInstruction(root.Blocks[a.DeclarationBlock].Instrs[a.StoreIndex])
 if len(outerStore.Inputs)!=1||root.Values[outerStore.Inputs[0]].Type!=root.Values[b.ZeroValue].Type{t.Fatal("different actual same-type outer writeback control")}
 outerStore.Inputs[0]=b.ZeroValue
 extra:=append([]IRInstr{},from[:b.StoreIndex+1]...);extra=append(extra,outerStore);extra=append(extra,from[b.StoreIndex+1:]...)
 root.Blocks[b.DeclarationBlock].Instrs=extra
 ordinary=verifyTypedIR(p);_,bad=typedIRPrivateCallbackCaptureInitialization(p,root,defs["per"],literal,slots["per"],true,findCtor())
 root.Blocks[b.DeclarationBlock].Instrs=from
 if ordinary!=nil||bad==nil||bad.Error()!="private callback captured initialization: different exact sole zero descriptor writeback"{t.Fatalf("different verifier-valid duplicated original zero consumer: ordinary=%v private=%v",ordinary,bad)}
 if _,e:=typedIRPrivateCallbackCaptureInitialization(p,root,defs["per"],literal,slots["per"],true,findCtor());e!=nil{t.Fatal("restored unique zero writeback proof",e)}
 // Two independently source-checked same-type method receiver samples;
 // changing the later physical MethodRef to the earlier valid value
 // cannot be authorized by type equality or a matching method symbol.
 var calls []*ast.CallExpr
 pi:=p.SourcePackage(pair.Package).Info
 ast.Inspect(pair.Body,func(n ast.Node)bool{if c,ok:=n.(*ast.CallExpr);ok{calls=append(calls,c)};return true})
 if len(calls)!=2{t.Fatal("different exact two checked bound method calls")}
 var first,second typedIRArchiveRootCutProducer
 for _,b:=range pair.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRMethodRef{
   if op.Span==p.SpanNode(calls[0].Fun){first=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}
   if op.Span==p.SpanNode(calls[1].Fun){second=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}
 }}}
 if first.block==0||first.block!=second.block||first.index>=second.index||len(first.op.Inputs)!=1||len(second.op.Inputs)!=1||
    pair.Values[first.op.Inputs[0]].Type!=pair.Values[second.op.Inputs[0]].Type{t.Fatal("different actual same-type bound method receiver samples")}
 sel,ok:=ast.Unparen(calls[1].Fun).(*ast.SelectorExpr);if !ok{t.Fatal("different actual checked bound selector")}
 selection:=pi.Selections[sel];if selection==nil||selection.Kind()!=types.MethodVal{t.Fatal("different original checked method selection")}
 row:=typedIRArchiveRootCallbackBroadCall{node:calls[1],selection:selection}
 proof:=func()*typedIRPrivateCallbackOperands{
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,b:=range pair.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{points[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
  return &typedIRPrivateCallbackOperands{p:p,f:pair,info:pi,block:second.block,points:points}
 }
 if !proof().receiver(calls[1],row,second.op.Inputs[0],second.index){t.Fatal("different actual original checked receiver proof")}
 old:=pair.Blocks[second.block].Instrs;copy:=typedIRRecoverCopiedInstruction(second.op);copy.Inputs[0]=first.op.Inputs[0]
 altered:=append([]IRInstr{},old...);altered[second.index]=copy;pair.Blocks[second.block].Instrs=altered
 ordinary=verifyTypedIR(p);accepted:=proof().receiver(calls[1],row,copy.Inputs[0],second.index)
 pair.Blocks[second.block].Instrs=old
 if ordinary!=nil||accepted{t.Fatalf("different actual verifier-valid receiver source substitution: ordinary=%v private=%v",ordinary,accepted)}
 if verifyTypedIR(p)!=nil||!proof().receiver(calls[1],row,second.op.Inputs[0],second.index){t.Fatal("restored actual checked receiver refused")}
}

func TestTypedIRPrivateCallbackIterationGateAndOuterHeaderWrites(t *testing.T){
 const src=`package main
type Value struct{ID uint32}
type Walker struct{Values []Value}
func(w *Walker)Each(fn func(Value)error)error{for _,v:=range w.Values{if e:=fn(v);e!=nil{return e}};return nil}
func gatherValue(batches []Walker,flag bool)int{
 var alternate Walker
 _=alternate
 var outer []uint32
 total:=0;if flag{total=1}
 for _,w:=range batches{
  var per []uint32
  _=w.Each(func(v Value)error{per=append(per,v.ID);outer=append(outer,v.ID);return nil})
  total+=len(per)
 };return total+len(outer)
}
func gatherIndex(batches []Walker,flag bool)int{
 var outer []uint32
 total:=0;if flag{total=1}
 for i:=range batches{
  w:=batches[i]
  var per []uint32
  _=w.Each(func(v Value)error{per=append(per,v.ID);outer=append(outer,v.ID);return nil})
  total+=len(per)
 };return total+len(outer)
}
func main(){_ = gatherValue(nil,false);_ = gatherIndex(nil,false)}
`
 p,_,_:=typedIRCheckedParentDynamicRegionCommand(t,src)
 if p==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual ordinary checked range frames")}
 for _,name:=range []string{"gatherValue","gatherIndex"}{t.Run(name,func(t *testing.T){
  var f *IRFunction
  for _,candidate:=range p.Functions{if candidate.Decl!=nil&&candidate.Decl.Name.Name==name{f=candidate}}
  if f==nil||len(f.Params)!=2{t.Fatal("different actual checked neutral root")}
  info:=p.SourcePackage(f.Package).Info
  var literal *ast.FuncLit;defs:=map[string]*ast.Ident{}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if x,ok:=n.(*ast.FuncLit);ok{if literal!=nil{t.Fatal("different exact one literal")};literal=x}
   if x,ok:=n.(*ast.Ident);ok&&(x.Name=="outer"||x.Name=="per")&&info.Defs[x]!=nil{defs[x.Name]=x}
   return true
  })
  slots:=map[string]IRSymbolID{}
  for _,id:=range f.CapturedCells{for name,node:=range defs{if p.Symbols[id].Object==info.Defs[node]{slots[name]=id}}}
  if literal==nil||len(slots)!=2{t.Fatal("different actual two captured source slots")}
  ctor:=func()typedIRArchiveRootCutProducer{
   var out typedIRArchiveRootCutProducer
   for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRMakeClosure{if out.block!=0{t.Fatal("duplicate constructor")};out=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
   if out.block==0{t.Fatal("missing actual closure constructor")};return out
  }
  a,e:=typedIRPrivateCallbackCaptureInitialization(p,f,defs["outer"],literal,slots["outer"],false,ctor())
  if e!=nil{t.Fatal("actual outer source gate",e)}
  b,e:=typedIRPrivateCallbackCaptureInitialization(p,f,defs["per"],literal,slots["per"],true,ctor())
  if e!=nil{t.Fatal("actual per-iteration source gate",e)}
  if b.LoopHeader!=a.LoopHeader||b.LoopHeader==0{t.Fatal("different shared actual iteration gate")}
  header:=f.Blocks[b.LoopHeader];term:=header.Term
  if len(term.Inputs)!=1{t.Fatal("different actual range condition")}
  gate:=term.Inputs[0];kind:=IROp(0);gateIndex:=-1
  for j,op:=range header.Instrs{for _,id:=range op.Results{if id==gate{kind=op.Op;gateIndex=j}}}
  if gateIndex<0{t.Fatal("missing exact actual range branch producer")}
  if name=="gatherValue"&&kind!=IRRangeNext||name=="gatherIndex"&&kind!=IRBinary{t.Fatal("different actual source range lowering",kind)}
  flag:=IRValueID(0)
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1&&f.Places[op.Places[0]].Symbol==f.Params[1]&&
      typedIRRootObservationProducerDominates(f,typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j},b.LoopHeader,gateIndex){flag=op.Results[0]}
  }}
  if flag==0||flag==gate{t.Fatal("different actual earlier unrelated dominating bool",flag,gate,gateIndex)}
  flagType,gateType:=p.Types[f.Values[flag].Type].Go,p.Types[f.Values[gate].Type].Go
  if !types.Identical(flagType,gateType)||!types.Identical(flagType,types.Typ[types.Bool]){t.Fatal("different actual earlier bool type",flagType,gateType)}
  changed:=term;changed.Inputs=[]IRValueID{flag};f.Blocks[b.LoopHeader].Term=changed
  ordinary:=verifyTypedIR(p)
  _,bad:=typedIRPrivateCallbackCaptureInitialization(p,f,defs["per"],literal,slots["per"],true,ctor())
  f.Blocks[b.LoopHeader].Term=term
  if ordinary!=nil||bad==nil||bad.Error()!="private callback captured initialization: different actual checked iteration branch operand"{t.Fatal("different verifier-valid unrelated iteration bool consumer",ordinary,bad)}
  points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
   out:=map[IRValueID]typedIRArchiveRootCutProducer{}
   for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,id:=range op.Results{out[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}}}}
   return out
  }
  rows:=points();gateRow:=rows[gate]
  var current IRValueID
  if name=="gatherValue"{
   if gateRow.op.Op!=IRRangeNext||len(gateRow.op.Results)!=3{t.Fatal("different actual range row value")}
   current=gateRow.op.Results[2]
  }else{
   if gateRow.op.Op!=IRBinary||len(gateRow.op.Inputs)!=2{t.Fatal("different actual counted range value")}
   current=gateRow.op.Inputs[0]
   // Move the actual checked source sample and its len snapshot into
   // the genuine condition header; ordinary SSA remains valid but
   // the source range no longer keeps its original once-sampled bound.
   bound:=rows[gateRow.op.Inputs[1]]
   if bound.op.Op!=IRLen||len(bound.op.Inputs)!=1{t.Fatal("different actual counted range len")}
   sample:=rows[bound.op.Inputs[0]]
   if sample.op.Op!=IRLoad||sample.block!=bound.block||sample.index+1!=bound.index||bound.block==b.LoopHeader{
    t.Fatal("different actual preceding source sample and length snapshot",sample,bound)
   }
   oldPre,oldHead:=f.Blocks[bound.block].Instrs,f.Blocks[b.LoopHeader].Instrs
   moved:=append([]IRInstr{},oldPre[:sample.index]...);moved=append(moved,oldPre[bound.index+1:]...)
   f.Blocks[bound.block].Instrs=moved
   newHead:=append([]IRInstr{},sample.op,bound.op);newHead=append(newHead,oldHead...)
   f.Blocks[b.LoopHeader].Instrs=newHead
   ordinary=verifyTypedIR(p)
   _,bad=typedIRPrivateCallbackCaptureInitialization(p,f,defs["per"],literal,slots["per"],true,ctor())
   f.Blocks[bound.block].Instrs=oldPre;f.Blocks[b.LoopHeader].Instrs=oldHead
   if ordinary!=nil||bad==nil||bad.Error()!="private callback captured initialization: different actual checked iteration branch operand"{t.Fatal("different verifier-valid reentered range length snapshot",ordinary,bad)}
   if verifyTypedIR(p)!=nil{t.Fatal("restored actual source sampled range")}
  }
  // Use an actual same-typed dominating zero from outside the loop
  // as the checked range destination write instead of the current row.
  if current==0||int(current)>=len(f.Values){t.Fatal("missing actual current range SSA value")}
  entry:=f.Blocks[b.IterationEntry]
  writeIndex:=-1
  for j,op:=range entry.Instrs{if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==current{if writeIndex>=0{t.Fatal("duplicate actual range write")};writeIndex=j}}
  if writeIndex<0{t.Fatal("missing actual current checked range destination store")}
  counterfeit:=IRValueID(0)
  for v,at:=range points(){
   if v!=current&&f.Values[v].Type==f.Values[current].Type&&
      (at.op.Op==IRZero||at.op.Op==IRConst&&at.op.Constant!=nil&&at.op.Constant.ExactString()=="0")&&
      at.block!=b.IterationEntry&&typedIRRootObservationProducerDominates(f,at,b.IterationEntry,writeIndex){
    if counterfeit==0||v<counterfeit{counterfeit=v}
   }
  }
  if counterfeit==0{t.Fatal("missing actual earlier same-typed zero range destination adverse")}
  originalWrite:=entry.Instrs[writeIndex];copiedWrite:=typedIRRecoverCopiedInstruction(originalWrite);copiedWrite.Inputs[0]=counterfeit
  f.Blocks[b.IterationEntry].Instrs[writeIndex]=copiedWrite
  ordinary=verifyTypedIR(p)
  _,bad=typedIRPrivateCallbackCaptureInitialization(p,f,defs["per"],literal,slots["per"],true,ctor())
  f.Blocks[b.IterationEntry].Instrs[writeIndex]=originalWrite
  if ordinary!=nil||bad==nil||bad.Error()!="private callback captured initialization: different actual checked iteration branch operand"{t.Fatal("different verifier-valid same-typed range destination substitution",ordinary,bad)}
  if verifyTypedIR(p)!=nil{t.Fatal("restored actual checked range destination")}
  // Independent, otherwise verifier-valid new whole-slot zero store
  // in the actual loop header. It uses its own SSA zero value, so
  // original outer initialization still has exactly one consumer.
  oldValues:=f.Values;oldHeader:=header.Instrs
  freshID:=IRValueID(len(oldValues));v:=oldValues[a.ZeroValue];v.ID=freshID
  z:=typedIRRecoverCopiedInstruction(f.Blocks[a.DeclarationBlock].Instrs[a.ZeroIndex]);z.Results=[]IRValueID{freshID}
  store:=typedIRRecoverCopiedInstruction(f.Blocks[a.DeclarationBlock].Instrs[a.StoreIndex]);store.Inputs=[]IRValueID{freshID}
  f.Values=append(append([]IRValue{},oldValues...),v)
  f.Blocks[b.LoopHeader].Instrs=append(append([]IRInstr{},oldHeader...),z,store)
  ordinary=verifyTypedIR(p)
  _,bad=typedIRPrivateCallbackCaptureInitialization(p,f,defs["outer"],literal,slots["outer"],false,ctor())
  f.Values=oldValues;f.Blocks[b.LoopHeader].Instrs=oldHeader
  if ordinary!=nil||bad==nil||bad.Error()!="private callback captured initialization: unregistered captured destination writer or alias formation"{t.Fatal("different verifier-valid header outer-capture store",ordinary,bad)}
  if verifyTypedIR(p)!=nil{t.Fatal("restored exact ordinary verified root")}
  if _,e:=typedIRPrivateCallbackCaptureInitialization(p,f,defs["outer"],literal,slots["outer"],false,ctor());e!=nil{t.Fatal("restored outer region gate",e)}
  if _,e:=typedIRPrivateCallbackCaptureInitialization(p,f,defs["per"],literal,slots["per"],true,ctor());e!=nil{t.Fatal("restored iteration source gate",e)}
 })}
}
