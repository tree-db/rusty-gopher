package compiler

import(
 "go/ast"
 "go/constant"
 "go/types"
 "reflect"
)

// Explicit combined authority for an otherwise already qualified local
// descriptor initialization and canonical stock scan. No stock invocation
// can occur during initialization, and the initializer body has no other
// effect. The existing recovery gates independently retain their complete
// ordinary function and descriptor-use checks.
type typedIRRecoverComposedInit struct {
 program *IRProgram
 planner *typedIRInterfacePlanner
 source *Package
 dependency *types.Package
 initializer *types.Initializer
 frame *IRFunction
 global IRSymbolID
 typ IRTypeID
 ops []IRInstr
}

func typedIRPrepareRecoverComposedInit(p *IRProgram,q *typedIRInterfacePlanner)*typedIRRecoverComposedInit{
 if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||q.familyBindings.Program!=p||
    len(p.Packages)!=2||len(p.InitPackages)!=1||p.InitPackages[0]!=1{return nil}
 pkg:=p.Packages[1];src:=p.SourcePackage(1)
 if src==nil||pkg.Source!=src||src.Type==nil||src.Info==nil||!src.Type.Complete()||
    len(src.Type.Imports())!=1||len(pkg.InitFuncs)!=0||len(pkg.InitOrder)!=1||len(src.Info.InitOrder)!=1||
    pkg.InitOrder[0]==nil||pkg.InitOrder[0]!=src.Info.InitOrder[0]{return nil}
 dep:=src.Type.Imports()[0];provider:=q.stock.stringIndex
 if provider==nil||!provider.sealed||provider.program!=p||provider.bindings!=q.familyBindings||
    provider.origin==nil||provider.origin.Pkg()!=dep||!provider.owns(src.Type,dep)||!q.ownsStandardImport(src.Type,dep)||len(provider.sites)==0{return nil}
 seen:=map[typedIRRecoverSite]bool{}
 for _,site:=range provider.sites{
    if site==nil||site.caller==nil||site.caller.InitOwner||site.source!=src||!provider.owns(site.source.Type,dep){return nil}
    k:=typedIRRecoverSite{site.caller,site.block,site.index}
    if seen[k]{return nil};seen[k]=true
    actual,err:=provider.checkedSite(site.caller,site.block,site.index)
    if err!=nil||!site.same(actual){return nil}
 }
 init:=pkg.InitOrder[0]
 if len(init.Lhs)!=1||init.Lhs[0]==nil||init.Lhs[0].Pkg()!=src.Type||src.Type.Scope().Lookup(init.Lhs[0].Name())!=init.Lhs[0]{return nil}
 obj:=init.Lhs[0];global:=p.symbolIDs[obj]
 if global==0||int(global)>=len(p.Symbols){return nil}
 row:=p.Symbols[global]
 if len(pkg.Globals)!=1||pkg.Globals[0]!=global||row.ID!=global||row.Object!=obj||row.Kind!=IRSymbolVar||!row.Global||row.External||row.Package!=1||
    row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,obj.Type()){return nil}
 sl,ok:=p.Types[row.Type].Go.(*types.Slice)
 if !ok||!typedIRRecoverScalar(sl.Elem()){return nil}
 basic,ok:=types.Unalias(sl.Elem()).(*types.Basic)
 if !ok||basic.Info()&types.IsUntyped!=0{return nil}
 call,ok:=init.Rhs.(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||(len(call.Args)!=2&&len(call.Args)!=3){return nil}
 callee,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||src.Info.Uses[callee]!=types.Universe.Lookup("make"){return nil}
 for _,arg:=range call.Args[1:]{
    v:=src.Info.Types[arg].Value
    if v==nil||v.Kind()!=constant.Int{return nil}
    n,ok:=constant.Int64Val(v);if !ok||n<0||n>65536{return nil}
 }
 f:=p.Function(pkg.InitFunction)
 if f==nil||!f.InitOwner||f.Package!=1||f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=f.Entry||
    len(f.Params)!=0||len(f.Results)!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Receiver!=0||f.Closure!=0{return nil}
 b:=f.Blocks[1];n:=len(call.Args)-1
 if len(b.Instrs)!=n+2||b.Term.Kind!=IRReturn||len(b.Term.Inputs)!=0||len(b.Term.Targets)!=0||b.Term.UseResultSlots{return nil}
 capacity:=newTypedIRSliceDiagnosticCapacityProof(irRustEmitter{p:p,fn:f})
 if !capacity.globalDescriptor(row,row.Type){return nil}
 // Independent complete entry-frame census, with no calls, extra writes,
 // stores/re-declarations, branch paths or other startup effects.
 makeOp,store:=b.Instrs[n],b.Instrs[n+1]
 if makeOp.Op!=IRMake||makeOp.Symbol==0||int(makeOp.Symbol)>=len(p.Symbols)||p.Symbols[makeOp.Symbol].Object!=types.Universe.Lookup("make")||
    makeOp.Type!=row.Type||makeOp.Span!=p.SpanNode(call)||len(makeOp.Inputs)!=n||len(makeOp.Results)!=1||
    len(makeOp.Places)!=0||makeOp.Callee!=0||store.Op!=IRStore||store.Symbol!=0||store.Callee!=0||
    len(store.Results)!=0||len(store.Places)!=1||len(store.Inputs)!=1||store.Inputs[0]!=makeOp.Results[0]||
    store.Places[0]==0||int(store.Places[0])>=len(f.Places)||!typedIRDiagnosticGlobalHeaderPlace(f.Places[store.Places[0]],global,row.Type){return nil}
 for _,i:=range b.Instrs{
    if len(i.SelectCases)!=0||i.SelectDefault||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
       i.Spread||i.Ellipsis||len(i.CompositeKeys)!=0||i.BoundMask!=0{return nil}
 }
 for j,i:=range b.Instrs[:n]{
    if i.Op!=IRConst||i.Symbol!=0||i.Callee!=0||len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||
       i.Results[0]!=makeOp.Inputs[j]||i.Span!=p.SpanNode(call.Args[j+1])||i.Constant==nil||i.Constant.Kind()!=constant.Int||
       i.Constant.ExactString()!=src.Info.Types[call.Args[j+1]].Value.ExactString(){return nil}
 }
 ops:=make([]IRInstr,len(b.Instrs))
 for j,i:=range b.Instrs{ops[j]=typedIRRecoverCopiedInstruction(i)}
 return &typedIRRecoverComposedInit{program:p,planner:q,source:src,dependency:dep,initializer:init,frame:f,global:global,typ:row.Type,ops:ops}
}

func(s *typedIRRecoverComposedInit) matches(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if s==nil||s.program!=p||s.planner!=q{return false}
 fresh:=typedIRPrepareRecoverComposedInit(p,q)
 return fresh!=nil&&fresh.source==s.source&&fresh.dependency==s.dependency&&fresh.initializer==s.initializer&&fresh.frame==s.frame&&
    fresh.global==s.global&&fresh.typ==s.typ&&reflect.DeepEqual(fresh.ops,s.ops)
}
