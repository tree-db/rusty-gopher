package compiler

import (
	"bytes"
	"fmt"
	"go/types"
)

const typedIROwnedV7ReceiverMode="owned_resource_pointer"

func (in *typedIROwnedV7Input) prepareManualPlan(p *IRProgram)(*typedIRManualPlan,error){
	if in==nil||p==nil||p.ownedV7!=in||in.program!=p||p.Entry==0||len(p.TestRoots)!=0||
		p.manualPlan!=nil||len(in.operations)==0{return nil,fmt.Errorf("missing actual prebound v7 manual resource")}
	plan:=&typedIRManualPlan{program:p,root:in.root,manifest:append([]byte(nil),in.raw...),
		byOrigin:map[*types.Func]*typedIRManualDecl{},ownedV7:in}
	for _,op:=range in.operations{
		c:=op.contract;pkg,file,decl,err:=typedIROwnedLifecycleSource(p,c.Origin)
		if err!=nil{return nil,err}
		if c.Declaration.decl!=decl||in.byOrigin[c.Origin]!=op||plan.byOrigin[c.Origin]!=nil{return nil,fmt.Errorf("different actual v7 manual operation source")}
		sig:=c.Origin.Type().(*types.Signature)
		spec:=typedIRManualEntry{Package:c.Declaration.Package,GoFile:c.Declaration.GoFile,GoSHA256:c.Declaration.GoSHA256,
			Function:c.Declaration.Function,RustFile:in.manifest.Resource.RustFile,RustSHA256:in.manifest.Resource.RustSHA256,
			Args:make([]typedIRManualArgMode,sig.Params().Len())}
		for j:=range spec.Args{spec.Args[j]=typedIRManualValueArg}
		var recv *types.Named
		if sig.Recv()!=nil{recv=c.Owner;spec.ReceiverType=c.Owner.Obj().Name();spec.ReceiverMode=typedIROwnedV7ReceiverMode}
		d:=&typedIRManualDecl{program:p,spec:spec,id:len(plan.decls)+1,pkg:pkg,file:file,origin:c.Origin,decl:decl,
			signature:sig,receiver:recv,physicalRust:in.physicalRust,rust:in.rust,lifecycle:op}
		plan.decls=append(plan.decls,d);plan.byOrigin[d.origin]=d
	}
	return plan,nil
}

func (in *typedIROwnedV7Input) revalidateOperation(d *typedIRManualDecl)error{
	if in==nil||in.program==nil||in.program.ownedV7!=in||d==nil||d.program!=in.program||
		d.lifecycle==nil||in.byOrigin[d.origin]!=d.lifecycle||d.lifecycle.contract==nil||!in.terminal(in.program,d.lifecycle.contract.Owner){
		return fmt.Errorf("different actual retained v7 operation")
	}
	c:=d.lifecycle.contract
	now,err:=typedIROwnedLifecycleContractFor(in.program,c.Owner,d.origin,c.Mode,c.Derived)
	if err!=nil{return err}
	if now.ABI!=c.ABI||now.Declaration.ID!=c.Declaration.ID||now.Declaration.GoSHA256!=c.Declaration.GoSHA256||
		now.Declaration.DeclarationSHA256!=c.Declaration.DeclarationSHA256||now.Declaration.BodySHA256!=c.Declaration.BodySHA256||
		now.Declaration.decl!=d.decl||d.physicalRust!=in.physicalRust||!bytes.Equal(d.rust,in.rust){
		return fmt.Errorf("different actual retained checked v7 declaration/ABI/hand asset")
	}
	if in.manifest.Schema==typedIROwnedV10Schema{
  if in.derived==nil||d.lifecycle==in.derived.generated||d.lifecycle.visibleByte!=nil{return fmt.Errorf("different actual retained derived operation")}
  if d.lifecycle.delegated!=nil{
   if d.lifecycle.spec.Delegate==""||d.lifecycle.spec.ABISHA256!=d.lifecycle.delegated.ABISHA256{return fmt.Errorf("different retained delegated owner ABI")}
  }else if d.lifecycle.spec.Delegate!=""||d.lifecycle.spec.ABISHA256!=now.ABI{return fmt.Errorf("different actual derived source ABI")}
  return nil
 }
 if spec:=d.lifecycle.spec.VisibleByte;spec!=nil{
		if in.manifest.Schema!=typedIROwnedV8Schema&&in.manifest.Schema!=typedIROwnedV9Schema||d.lifecycle.visibleByte==nil||d.lifecycle.visibleByte.mode!=*spec||typedIROwnedVisibleByteABISHA(now.ABI,*spec)!=d.lifecycle.spec.ABISHA256{return fmt.Errorf("different actual retained visible-byte hand ABI")}
	}else if d.lifecycle.visibleByte!=nil||d.lifecycle.spec.ABISHA256!=now.ABI{return fmt.Errorf("different actual retained direct hand ABI")}
	return nil
}
func (in *typedIROwnedV7Input) recheckPlan(m *typedIRManualPlan)error{
	if in==nil||m==nil||m.ownedV7!=in||m.program!=in.program||m.root!=in.root||
		!bytes.Equal(m.manifest,in.raw)||len(m.decls)!=len(in.operations){return fmt.Errorf("different actual retained v7 manual plan")}
	path,raw,err:=typedIRManualInputBytes(in.program,in.path)
	if err!=nil||path!=in.path||!bytes.Equal(raw,in.raw){return fmt.Errorf("v7 manual manifest changed")}
	physical,hand,err:=typedIRManualRustBytes(in.root,in.manifest.Resource.RustFile)
	if err!=nil||physical!=in.physicalRust||!bytes.Equal(hand,in.rust){return fmt.Errorf("v7 shared manual source changed")}
	sha,err:=typedIRManualMaintenanceRegionSHA(in.program,in.typeFile,in.typeNode)
	if err!=nil||sha!=in.manifest.Resource.TypeSHA256{return fmt.Errorf("v7 original TypeSpec changed")}
	contracts:=make([]*typedIROwnedLifecycleContract,0,len(m.decls))
	for j,d:=range m.decls{
		if d==nil||d.id!=j+1||d.lifecycle!=in.operations[j]||m.byOrigin[d.origin]!=d{return fmt.Errorf("different actual v7 declaration order")}
		if err:=in.revalidateOperation(d);err!=nil{return err}
		contracts=append(contracts,d.lifecycle.contract)
	}
	if in.manifest.Schema==typedIROwnedV10Schema{return in.recheckDerivedSource()}
 if in.manifest.Schema==typedIROwnedV9Schema{
		if in.forwardSource==nil{return fmt.Errorf("missing retained actual ordinary owner forwarding proof")}
		if err:=in.forwardSource.revalidate(in.program,contracts);err!=nil{return err}
	}else{
		if in.forwardSource!=nil||in.forwardIR!=nil{return fmt.Errorf("unexpected owner forwarding in direct-only schema")}
		if err:=typedIROwnedLifecycleDirectHandleFence(in.program,in.owner,contracts);err!=nil{return err}
	}
	if in.retire==nil||in.retire.guard==nil{return fmt.Errorf("missing retained actual owner retirement guard")}
	closed,err:=typedIROwnedLifecycleGuardFor(in.program,in.retire.contract,nil,nil);if err!=nil{return err}
	if closed.Closed!=in.retire.guard.Closed||closed.Receiver!=in.retire.guard.Receiver||closed.Guard!=in.retire.guard.Guard{return fmt.Errorf("different retained actual owner lifecycle guard")}
	if err:=typedIROwnedLifecycleDirectBoolRetire(in.program,closed);err!=nil{return err}
	if err:=typedIROwnedLifecycleStableFields(in.program,in.owner,nil,contracts,nil,closed,nil);err!=nil{return err}
	for _,d:=range m.decls{if d.lifecycle.visibleByte!=nil{
		if err:=d.lifecycle.visibleByte.revalidate(in.program,d.lifecycle.contract,contracts);err!=nil{return err}
	}}
	return in.program.checkSourceSnapshot()
}

// Exact final original initialized error root proof. First v7 direct
// profile admits only actual canonical errors.New package startups;
// hand functions are never entered during that startup. The shared
// stock provider is already fully prepared, and every returned role
// joins an actual observed generated global root load.
func(in *typedIROwnedV7Input) bindErrorRoots(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
	fail:=func(reason string)error{return fmt.Errorf("unproved actual v7 initialized error root: %s",reason)}
	if in==nil||p==nil||p.ownedV7!=in||in.program!=p||p.manualPlan==nil||p.manualPlan.ownedV7!=in||
		b==nil||b.Program!=p||q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||
		q.stock==nil||!q.stock.matches(p,q)||len(in.rootBindings)==0{return fail("actual final checked Go/stock graph")}
	if p.externalValueStartup!=nil||p.dependencyCapsuleInput!=nil{return fail("unproved external startup authority")}
	for _,binding:=range in.rootBindings{
		v:=binding.variable;sym:=p.symbolIDs[v]
		if sym==0||int(sym)>=len(p.Symbols)||p.Symbols[sym].Object!=v||!p.Symbols[sym].Global||
			!typedIRImmutableTextErrorType(p,p.Symbols[sym].Type){return fail("actual generated source error slot")}
		var root *typedIRImmutableTextErrorGlobalRoot
		for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
			if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places)||
				f.Places[i.Places[0]].Symbol!=sym{continue}
			if root!=nil{continue}
			got,ok,err:=prepareTypedIRImmutableTextErrorGlobalLoad(q,f,i,i.Results[0])
			if err!=nil{return err}
			if !ok||got==nil||got.variable!=v||got.symbol!=sym{return fail("actual observed original source error root")}
			root=got
		}}}
		if root==nil||len(root.manualStartup)!=0||root.declaration==nil||root.declarationFile==0{return fail("actual immutable source root and ordinary startup")}
		pkg,err:=q.actualStockPackage("errors");if err!=nil{return err}
		if pkg==nil||root.constructor.Pkg()!=pkg||pkg.Scope().Lookup("New")!=root.constructor{return fail("exact canonical stock errors.New")}
		for _,site:=range root.externalStartup{
			if site==nil||site.origin!=root.constructor||site.source==nil||!q.ownsStandardImport(site.source.Type,pkg){return fail("unproved external source startup operation")}
			if init,err:=typedIRSelectedTextErrorInit(site);err!=nil||init==nil{return fail("actual canonical source startup Store")}
		}
		spec:=binding.spec
		file:=p.Files[root.declarationFile]
		declSHA,err:=typedIRManualMaintenanceRegionSHA(p,root.declarationFile,root.declaration);if err!=nil{return err}
		rhsSHA,err:=typedIRManualMaintenanceRegionSHA(p,root.declarationFile,root.init.initializer.Rhs);if err!=nil{return err}
		if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256||declSHA!=spec.DeclarationSHA256||rhsSHA!=spec.RHSSHA256{return fail("exact source root declaration/RHS")}
		if binding.root!=nil&&(binding.root.variable!=v||binding.root.symbol!=sym||binding.root.planner!=q||binding.root.bindings!=b){return fail("different actual retained source root")}
		binding.root=root
	}
	if in.manifest.Schema==typedIROwnedV10Schema{return in.bindDerivedFinal(p,b,q)}
 if in.manifest.Schema==typedIROwnedV9Schema{
		if in.forwardSource==nil{return fmt.Errorf("missing actual ordinary owner forwarding source")}
		var contracts []*typedIROwnedLifecycleContract
		for _,op:=range in.operations{if op==nil{return fmt.Errorf("missing actual owned resource operation")};contracts=append(contracts,op.contract)}
		proof,err:=prepareTypedIROwnedForwardedIR(p,b,in.forwardSource,contracts);if err!=nil{return err}
		if in.forwardIR!=nil&&!in.forwardIR.sameCurrent(proof){return fmt.Errorf("different retained actual ordinary owner forwarding IR")}
		in.forwardIR=proof
	}else if in.forwardSource!=nil||in.forwardIR!=nil{return fmt.Errorf("unexpected ordinary owner forwarding in direct schema")}
	return nil
}
