package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// A separate ordinary trap-free constant scalar method frame. A typed nil
// receiver may be carried by the ordinary ABI, but this leaf never reads
// or dereferences it, never receives a recovery slot, and never supplies
// an arbitrary method or callable permission.
type typedIRRecoverConstantReceiver struct {
 owner *IRFunction
 origin *types.Func
 receiver,result IRSymbolID
 entry IRBlockID
 value IRValue
 instruction IRInstr
 term IRTerminator
}
func typedIRRecoverConstantReceiverProof(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(*typedIRRecoverConstantReceiver,bool){
 if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||f.Instance==0||
    f.InitOwner||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||f.Closure!=0||f.Decl==nil||f.Decl.Recv==nil||f.Decl.Type==nil||
    f.Body==nil||f.Decl.Body!=f.Body||len(f.Body.List)!=1||len(f.Params)!=0||len(f.Results)!=1||
    len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Locals)!=0||f.RangeDeferOwner!=0||f.ManualAdapter!=0||f.localResource!=nil||
    f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=1||len(f.Places)!=1||len(f.Values)!=2{return nil,false}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil||source.Type==nil{return nil,false}
 origin,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
 if !ok||origin==nil||origin.Origin()!=origin||source.Info.Defs[f.Decl.Name]!=origin||origin.Pkg()!=source.Type||
    q.familyBindings.functions[f.Instance]!=f.Symbol{return nil,false}
 sig,ok:=origin.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.RecvTypeParams().Len()!=0||sig.Params().Len()!=0||sig.Results().Len()!=1{return nil,false}
 recv:=sig.Recv()
 result:=sig.Results().At(0)
 if result==nil||result.Name()!=""||!typedIRRecoverScalar(result.Type()){return nil,false}
 if _,ok:=types.Unalias(result.Type()).(*types.Basic);!ok{return nil,false}
 ptr,ok:=types.Unalias(recv.Type()).(*types.Pointer)
 if !ok{return nil,false}
 named,ok:=types.Unalias(ptr.Elem()).(*types.Named)
 if !ok||named.Obj().Pkg()!=source.Type||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0{return nil,false}
 if _,ok:=named.Underlying().(*types.Struct);!ok{return nil,false}
 typ:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 if actual:=typ(f.Signature);actual==nil||!types.Identical(actual,sig){return nil,false}
 resultSlot:=f.Results[0]
 if resultSlot==0||resultSlot==f.Receiver||int(resultSlot)>=len(p.Symbols){return nil,false}
 for _,row:=range []struct{slot IRSymbolID;obj *types.Var}{{f.Receiver,recv},{resultSlot,result}}{
  s:=p.Symbols[row.slot]
  if s.ID!=row.slot||s.Object!=row.obj||s.Kind!=IRSymbolVar||s.Global||s.External||s.Package!=f.Package||
     q.familyBindings.locals[f.Instance][row.obj]!=row.slot||!types.Identical(typ(s.Type),row.obj.Type()){return nil,false}
 }
 ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return nil,false}
 expression:=ast.Unparen(ret.Results[0]);tv,ok:=source.Info.Types[expression]
 if !ok||tv.Type==nil||tv.Value==nil||!types.AssignableTo(tv.Type,result.Type()){return nil,false}
 // No receiver observation hidden in a folded source expression.
 unused:=true
 ast.Inspect(expression,func(node ast.Node)bool{
  if id,ok:=node.(*ast.Ident);ok&&source.Info.Uses[id]==recv{unused=false;return false};return unused
 })
 if !unused{return nil,false}
 block:=f.Blocks[1]
 if len(block.Instrs)!=1||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Targets)!=0||len(block.Term.Inputs)!=1||
    block.Term.Span!=p.SpanNode(ret){return nil,false}
 i:=block.Instrs[0];v:=f.Values[1]
 if i.Op!=IRConst||i.Symbol!=0||i.Instance!=0||i.Callee!=0||i.Closure!=0||len(i.Inputs)!=0||len(i.Places)!=0||
    len(i.Results)!=1||i.Results[0]!=v.ID||v.ID!=1||block.Term.Inputs[0]!=v.ID||i.Type!=v.Type||
    i.Span!=p.SpanNode(expression)||v.Span!=i.Span||!types.Identical(typ(v.Type),result.Type())||
    i.Constant==nil||i.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(i.Constant,token.EQL,tv.Value){return nil,false}
 term:=block.Term;term.Inputs=append([]IRValueID(nil),term.Inputs...);term.Targets=append([]IRBlockID(nil),term.Targets...)
 return &typedIRRecoverConstantReceiver{owner:f,origin:origin,receiver:f.Receiver,result:resultSlot,entry:f.Entry,value:v,instruction:typedIRRecoverCopiedInstruction(i),term:term},true
}
func(r *typedIRRecoverConstantReceiver) current(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if r==nil{return false}
 actual,ok:=typedIRRecoverConstantReceiverProof(p,q,r.owner)
 return ok&&actual!=nil&&reflect.DeepEqual(r,actual)
}
