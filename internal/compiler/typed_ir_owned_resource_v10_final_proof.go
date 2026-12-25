package compiler

import (
 "fmt"
 "go/ast"
 "reflect"
)

func(in *typedIROwnedV7Input) recheckDerivedSource()error{
 fail:=func()error{return fmt.Errorf("different actual retained derived owned-resource source proof")}
 if in==nil||in.program==nil||in.derived==nil||in.manifest.Schema!=typedIROwnedV10Schema||
 in.forwardSource!=nil||in.forwardIR!=nil||in.typeNode==nil||in.typeFile==0||int(in.typeFile)>=len(in.program.Files){return fail()}
 p:=in.program
 pkg:=p.SourcePackage(p.Files[in.typeFile].Package)
 if pkg==nil{return fail()}
 fresh:=&typedIROwnedV7Input{manifest:in.manifest,path:in.path,root:in.root,raw:in.raw}
 if err:=fresh.bindDerivedSource(p,pkg,in.owner,in.typeNode,in.typeFile,in.physicalRust,in.rust);err!=nil{return err}
 a,z:=in.derived,fresh.derived
 if a.child!=z.child||a.target!=z.target||a.childNode!=z.childNode||a.childFile!=z.childFile||a.parent!=z.parent||
 len(in.operations)!=len(fresh.operations)||len(in.byOrigin)!=len(fresh.byOrigin)||len(in.rootBindings)!=len(fresh.rootBindings)||
 !reflect.DeepEqual(a.contracts,z.contracts)||!reflect.DeepEqual(a.sourceViews,z.sourceViews){return fail()}
 for j,op:=range in.operations{
  if !reflect.DeepEqual(op,fresh.operations[j])||in.byOrigin[op.contract.Origin]!=op{return fail()}
 }
 if !reflect.DeepEqual(a.generated,z.generated){return fail()}
 for variable,root:=range in.rootBindings{
  other:=fresh.rootBindings[variable]
  if root==nil||other==nil||root.variable!=other.variable||root.spec!=other.spec{return fail()}
 }
 return p.checkSourceSnapshot()
}

func(proof *typedIROwnedV10DynamicProof) dispatch(f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string)error{
 fail:=func()error{return fmt.Errorf("different actual transient child method dispatch")}
 if proof==nil||proof.program==nil||proof.bindings==nil||proof.planner==nil||f==nil||call==nil||block==0||int(block)>=len(f.Blocks)||
 index<0||index>=len(f.Blocks[block].Instrs){return fail()}
 p,b:=proof.program,proof.bindings
 inst:=f.Blocks[block].Instrs[index]
 if p.SpanNode(call)!=inst.Span{return fail()}
 if inst.Op==IRCallInterface{
  count:=0
  for _,site:=range proof.sites{if site.function==f&&site.Block==block&&site.Index==index&&site.call==call&&site.Declaration==declaration{count++}}
  if count!=1{return fail()};return nil
 }
 if inst.Op!=IRCall||inst.Callee==0{return fail()}
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
 if !ok||ref.Origin==nil||ref.Instance==0||ref.DynamicInterface{return fail()}
 sym,err:=b.FunctionSymbol(ref.Instance);if err!=nil{return err}
 own:=p.manualBodies[sym]
 if own==nil||own.function==nil||own.decl==nil||own.decl.lifecycle==nil||
 own.decl.lifecycle.contract.Declaration.ID!=declaration||!typedIRManualMethodRefMatches(ref,own){return fail()}
 producer,pb,pi,ok:=typedIRManualMethodValueProducer(f,inst.Callee)
 if !ok||pb!=block||pi>=index||producer.Op!=IRMethodRef{return fail()}
 key,err:=typedIRCheckedManualValueMethodUse(p,b,f,pb,pi,own);if err!=nil{return err}
 if key.instance!=f.Instance||key.selector!=ast.Unparen(call.Fun){return fail()}
 return nil
}

func(in *typedIROwnedV7Input) bindDerivedFinal(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
 if in==nil||in.derived==nil||in.program!=p{return fmt.Errorf("missing actual final derived scope")}
 if err:=verifyTypedIRManualMethodInterfaceScope(p,b,q);err!=nil{return err}
 if in.derived.dynamic==nil||in.derived.dynamic.planner!=q||in.derived.dynamic.bindings!=b{return fmt.Errorf("missing actual final derived scope")}
 if err:=in.recheckDerivedSource();err!=nil{return err}
 plan:=in.derived
 bound,err:=typedIROwnedTransientCopyBoundFor(p,in.construct.contract,plan.derive.contract,plan.view.contract,plan.sourceViews)
 if err!=nil{return err}
 proof,err:=typedIROwnedTransientViewIRFence(p,b,plan.derive.contract,plan.view.contract,plan.generated.contract,plan.sourceViews,bound,plan.dynamic.dispatch)
 if err!=nil{return err}
 if plan.irViews!=nil&&!reflect.DeepEqual(plan.irViews,proof){return fmt.Errorf("different actual retained transient child view proof")}
 plan.irViews=proof
 return nil
}
