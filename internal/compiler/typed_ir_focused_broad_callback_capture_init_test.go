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
