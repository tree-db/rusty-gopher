package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedV10Plan struct {
 child,target *types.Named
 childNode *ast.TypeSpec
 childFile IRFileID
 parent *types.Var
 derive,childClose,view,generated *typedIROwnedV7Operation
 contracts []*typedIROwnedLifecycleContract
 sourceViews *typedIROwnedTransientSourceViews
 irViews *typedIROwnedTransientIRProof
 dynamic *typedIROwnedV10DynamicProof
}

func typedIROwnedV10ValidateManifest(out typedIROwnedV7Manifest)(typedIROwnedV7Manifest,error){
 fail:=func()(typedIROwnedV7Manifest,error){return typedIROwnedV7Manifest{},fmt.Errorf("invalid explicit owned-resource v10 derived manifest")}
 ch:=out.Child
 if out.Schema!=typedIROwnedV10Schema||ch==nil||ch.Package!=out.Resource.Package||
 !token.IsIdentifier(ch.Type)||ch.Type=="_"||ch.Type==out.Resource.Type||
 !typedIRManualRelative(ch.GoFile,".go")||!typedIRManualCanonicalDigest(ch.GoSHA256)||!typedIRManualCanonicalDigest(ch.TypeSHA256)||
 !typedIROwnedLifecycleRustIdent(ch.State)||ch.State==out.Resource.State{return fail()}
 seen,hand:=map[string]bool{},map[string]bool{}
 counts:=map[string]int{}
 for _,a:=range out.Adapters{
  if a.ID==""||seen[a.ID]||!token.IsIdentifier(a.Function)||a.Function=="_"||a.Function=="main"||a.Function=="init"||
  !typedIRManualRelative(a.GoFile,".go")||!typedIRManualCanonicalDigest(a.GoSHA256)||
  !typedIRManualCanonicalDigest(a.DeclarationSHA256)||!typedIRManualCanonicalDigest(a.BodySHA256)||!typedIRManualCanonicalDigest(a.ABISHA256)||
  a.VisibleByte!=nil{return fail()}
  switch a.Owner{
  case "owner":
   switch a.Mode{case "construct_owned","read_owned","retire_idempotent","derive_owned_interface":default:return fail()}
  case "child":
   switch a.Mode{case "read_owned","read_view","write_error","retire_idempotent","generated_method":default:return fail()}
  default:return fail()
  }
  if a.Owner=="child"&&a.Mode=="read_owned"{
   if a.Delegate==""||len(a.DelegateFields)==0{return fail()}
   fields:=map[string]bool{}
   for _,f:=range a.DelegateFields{if !token.IsIdentifier(f)||f=="_"||fields[f]{return fail()};fields[f]=true}
  }else if a.Delegate!=""||a.DelegateFields!=nil{return fail()}
  if a.Mode=="generated_method"{if a.Hand!=""{return fail()}}else{
   if hand[a.Hand]||!typedIRManualLocalResourceRole(a.Hand)||!typedIROwnedLifecycleRustIdent(a.Hand){return fail()};hand[a.Hand]=true
  }
  seen[a.ID]=true;counts[a.Owner+":"+a.Mode]++
 }
 if counts["owner:construct_owned"]!=1||counts["owner:retire_idempotent"]!=1||counts["owner:read_owned"]==0||counts["owner:derive_owned_interface"]!=1||
 counts["child:retire_idempotent"]!=1||counts["child:read_owned"]==0||counts["child:read_view"]!=1||counts["child:write_error"]==0||counts["child:generated_method"]!=1{return fail()}
 rootNames:=map[string]bool{}
 for _,r:=range out.ErrorRoots{
  if !token.IsIdentifier(r.Variable)||!typedIROwnedLifecycleRustIdent(r.Variable)||rootNames[r.Variable]||
  !typedIRManualRelative(r.GoFile,".go")||!typedIRManualCanonicalDigest(r.GoSHA256)||
  !typedIRManualCanonicalDigest(r.DeclarationSHA256)||!typedIRManualCanonicalDigest(r.RHSSHA256){return fail()}
  rootNames[r.Variable]=true
 }
 if len(rootNames)==0{return fail()}
 return out,nil
}

func (in *typedIROwnedV7Input) bindDerivedSource(p *IRProgram,pkg *Package,owner *types.Named,nominal *ast.TypeSpec,fid IRFileID,physical string,hand []byte)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved exact v10 derived owned-resource source: %s",reason)}
 if in==nil||p==nil||pkg==nil||pkg.Type==nil||in.manifest.Child==nil||in.manifest.Schema!=typedIROwnedV10Schema{return fail("actual source input")}
 ch:=in.manifest.Child
 obj,_:=pkg.Type.Scope().Lookup(ch.Type).(*types.TypeName)
 if obj==nil||obj.IsAlias(){return fail("actual canonical derived nominal")}
 child,_:=obj.Type().(*types.Named)
 if _,ok:=typedIROwnedLifecycleNominal(child);!ok||child==owner||child.Obj().Pkg()!=pkg.Type{return fail("actual distinct child owner")}
 if _,ok:=child.Underlying().(*types.Struct);!ok{return fail("actual child record")}
 var childNode *ast.TypeSpec;var childFile IRFileID
 for _,f:=range pkg.Files{
  file:=p.fileIDs[f];if file==0||int(file)>=len(p.Files)||p.Files[file].AST!=f{return fail("actual child source roster")}
  for _,node:=range f.Decls{
   d,ok:=node.(*ast.GenDecl);if !ok||d.Tok!=token.TYPE{continue}
   for _,raw:=range d.Specs{
    t,ok:=raw.(*ast.TypeSpec);if !ok||pkg.Info.Defs[t.Name]!=obj{continue}
    if childNode!=nil||len(d.Specs)!=1||t.Assign.IsValid(){return fail("actual distinct standalone child TypeSpec")}
    childNode,childFile=t,file
   }
  }
 }
 if childNode==nil||p.Files[childFile].Path!=ch.GoFile||typedIRManualDigest(p.Files[childFile].Source)!=ch.GoSHA256{return fail("exact child nominal source file")}
 sha,err:=typedIRManualMaintenanceRegionSHA(p,childFile,childNode);if err!=nil||sha!=ch.TypeSHA256{return fail("exact original child TypeSpec pin")}
 plan:=&typedIROwnedV10Plan{child:child,childNode:childNode,childFile:childFile}
 ops:=[]*typedIROwnedV7Operation{}
 by:=map[*types.Func]*typedIROwnedV7Operation{}
 byID:=map[string]*typedIROwnedV7Operation{}
 var construct,retire *typedIROwnedV7Operation
 var childContracts []*typedIROwnedLifecycleContract
 for _,spec:=range in.manifest.Adapters{
  n:=owner;if spec.Owner=="child"{n=child}
  var fn *types.Func
  if spec.Mode=="construct_owned"{fn,_=pkg.Type.Scope().Lookup(spec.Function).(*types.Func)}else{
   sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,spec.Function)
   if sel!=nil&&len(sel.Index())==1{fn,_=sel.Obj().(*types.Func)}
  }
  var derived *types.Named
  if spec.Mode=="derive_owned_interface"{derived=child}
  c,err:=typedIROwnedLifecycleContractFor(p,n,fn,spec.Mode,derived);if err!=nil{return err}
  if c.Declaration.ID!=spec.ID||c.Declaration.GoFile!=spec.GoFile||c.Declaration.GoSHA256!=spec.GoSHA256||
  c.Declaration.DeclarationSHA256!=spec.DeclarationSHA256||c.Declaration.BodySHA256!=spec.BodySHA256||by[fn]!=nil||byID[spec.ID]!=nil{return fail("exact selected stable declaration and body")}
  if spec.Delegate==""&&c.ABI!=spec.ABISHA256{return fail("exact selected checked operation ABI")}
  // Old scalar/record ABI carriers only; generated Copy's []byte and
  // zero-argument child reads are separately exact transient proof.
  sig:=fn.Type().(*types.Signature)
  for j:=0;j<sig.Params().Len();j++{
   t:=sig.Params().At(j).Type()
   if spec.Mode=="generated_method"&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){continue}
   if _,ok:=typedIROwnedLifecycleRustScalar(t);ok{continue}
   if spec.Mode!="construct_owned"{return fail("actual scalar operation formal")}
   record,ok:=types.Unalias(t).(*types.Named);if !ok{return fail("actual scalar record constructor")}
   st,ok:=record.Underlying().(*types.Struct);if !ok||st.NumFields()==0{return fail("actual nonempty constructor scalar record")}
   for k:=0;k<st.NumFields();k++{
    field:=st.Field(k);if field.Embedded()||!field.Exported(){return fail("actual scalar record field")}
    if _,ok:=typedIROwnedLifecycleRustScalar(field.Type());!ok{return fail("actual scalar record ABI")}
   }
  }
  hasClosure:=false
  ast.Inspect(c.Declaration.decl.Body,func(node ast.Node)bool{if _,ok:=node.(*ast.FuncLit);ok{hasClosure=true;return false};return !hasClosure})
  if hasClosure{return fail("selected original resource body has closure capture")}
  op:=&typedIROwnedV7Operation{spec:spec,contract:c}
  by[fn]=op;byID[spec.ID]=op;plan.contracts=append(plan.contracts,c)
  if n==child{childContracts=append(childContracts,c)}
  switch spec.Mode{
  case "construct_owned":construct=op
  case "retire_idempotent":if n==owner{retire=op}else{plan.childClose=op}
  case "derive_owned_interface":plan.derive=op
  case "read_view":plan.view=op
  case "generated_method":plan.generated=op;continue
  }
  ops=append(ops,op)
 }
 if construct==nil||retire==nil||plan.childClose==nil||plan.derive==nil||plan.view==nil||plan.generated==nil{return fail("complete parent and child operation roster")}
 if err:=typedIROwnedLifecycleDerivedMethods(plan.derive.contract,childContracts);err!=nil{return err}
 target,ok:=types.Unalias(plan.derive.contract.Origin.Type().(*types.Signature).Results().At(0).Type()).(*types.Named)
 if !ok{return fail("actual canonical named derived interface")}
 plan.target=target
 parent,err:=typedIROwnedLifecycleDirectParentCapture(p,plan.derive.contract);if err!=nil{return err};plan.parent=parent
 closed,err:=typedIROwnedLifecycleGuardFor(p,retire.contract,nil,nil);if err!=nil{return err}
 childClosed,err:=typedIROwnedLifecycleGuardFor(p,plan.childClose.contract,nil,nil);if err!=nil{return err}
 for _,guard:=range []*typedIROwnedLifecycleGuard{closed,childClosed}{if err:=typedIROwnedLifecycleDirectBoolRetire(p,guard);err!=nil{return err}}
 retire.guard=closed;plan.childClose.guard=childClosed
 for _,op:=range ops{
  c:=op.contract
  if op.spec.Delegate!=""{
   parentOp:=byID[op.spec.Delegate]
   if parentOp==nil||parentOp.contract.Owner!=owner||parentOp.contract.Mode!="read_owned"||c.Owner!=child{return fail("actual selected parent delegate")}
   delegated,err:=typedIROwnedLifecycleDelegatedReadFor(p,plan.derive.contract,parentOp.contract,c,op.spec.DelegateFields)
   if err!=nil{return err}
   if delegated.ABISHA256!=op.spec.ABISHA256||delegated.parentField!=parent||delegated.childGuard.Closed!=childClosed.Closed||delegated.parentGuard.Closed!=closed.Closed{return fail("exact checked delegated ABI and lifecycle field identity")}
   op.delegated=delegated;op.guard=delegated.childGuard;op.roots=[]*types.Var{op.guard.SourceError}
   continue
  }
  if op!=construct&&op!=retire&&op!=plan.childClose{
   var g *typedIROwnedLifecycleGuard
   if c.Owner==child{g,err=typedIROwnedLifecycleGuardFor(p,c,parent,closed.Closed)}else{g,err=typedIROwnedLifecycleGuardFor(p,c,nil,nil)}
   if err!=nil{return err}
   expected:=closed.Closed;if c.Owner==child{expected=childClosed.Closed}
   if g.Closed!=expected||g.SourceError==nil{return fail("actual common closed-state and source root")}
   op.guard=g
  }
  roots,err:=typedIROwnedLifecycleReturnRoots(p,c);if err!=nil{return err};op.roots=roots
  if c.Mode=="read_owned"{
   t:=c.Origin.Type().(*types.Signature).Results().At(0).Type()
   if types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){
    if err:=typedIROwnedLifecycleFreshByteReturns(p,c);err!=nil{return err}
   }else if _,ok:=typedIROwnedLifecycleRustScalar(t);!ok{return fail("actual owned result scalar or fresh bytes")}
  }
 }
 if err:=typedIROwnedDerivedHandleFence(p,owner,child,target,plan.contracts,plan.derive.contract,plan.generated.contract);err!=nil{return err}
 if err:=typedIROwnedLifecycleStableFields(p,owner,child,plan.contracts,parent,closed,childClosed);err!=nil{return err}
 views,err:=typedIROwnedTransientViewSourceFence(p,plan.derive.contract,plan.view.contract,plan.generated.contract)
 if err!=nil{return err};plan.sourceViews=views
 rootBindings,err:=in.sourceErrorRoots(p,pkg,ops);if err!=nil{return err}
 sort.Slice(ops,func(i,j int)bool{
  a,b:=ops[i].contract.Declaration,ops[j].contract.Declaration
  if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.decl.Pos()<b.decl.Pos()
 })
 in.program,in.owner,in.typeNode,in.typeFile=p,owner,nominal,fid
 in.operations,in.byOrigin,in.construct,in.retire=ops,by,construct,retire
 in.physicalRust,in.rust=physical,append([]byte(nil),hand...)
 in.rootBindings=rootBindings;in.derived=plan
 return p.checkSourceSnapshot()
}
// Shared exact source initialization roster, no provider grant.
func (in *typedIROwnedV7Input) sourceErrorRoots(p *IRProgram,pkg *Package,ops []*typedIROwnedV7Operation)(map[*types.Var]*typedIROwnedV7ErrorRoot,error){
 fail:=func(reason string)error{return fmt.Errorf("unproved exact v7 owned-resource source: %s",reason)}
	neededRoots:=map[*types.Var]bool{}
	for _,op:=range ops{for _,v:=range op.roots{neededRoots[v]=true}}
	rootBindings:=map[*types.Var]*typedIROwnedV7ErrorRoot{}
	for _,spec:=range in.manifest.ErrorRoots{
		v,_:=pkg.Type.Scope().Lookup(spec.Variable).(*types.Var)
		if v==nil||!neededRoots[v]||rootBindings[v]!=nil||!types.Identical(v.Type(),types.Universe.Lookup("error").Type()){return nil,fail("exact selected returned source root roster")}
		var init *types.Initializer
		for _,x:=range pkg.Info.InitOrder{
			if x==nil{return nil,fail("actual checked source initializer")}
			for _,lhs:=range x.Lhs{if lhs==v{
				if init!=nil||len(x.Lhs)!=1{return nil,fail("exact single root initializer")};init=x
			}}
		}
		if init==nil||init.Rhs==nil{return nil,fail("actual selected source root initializer")}
		found:=false
		for _,f:=range pkg.Files{
			id:=p.fileIDs[f];if id==0||int(id)>=len(p.Files){return nil,fail("actual root source file")}
			for _,node:=range f.Decls{
				g,ok:=node.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
				for _,raw:=range g.Specs{
					d,ok:=raw.(*ast.ValueSpec);if !ok{continue}
					for _,name:=range d.Names{if pkg.Info.Defs[name]==v{
						if found||len(d.Names)!=1||len(d.Values)!=1||d.Values[0]!=init.Rhs||
							p.Files[id].Path!=spec.GoFile||typedIRManualDigest(p.Files[id].Source)!=spec.GoSHA256{return nil,fail("exact original root declaration file")}
						declSHA,e:=typedIRManualMaintenanceRegionSHA(p,id,d);if e!=nil{return nil,e}
						rhsSHA,e:=typedIRManualMaintenanceRegionSHA(p,id,init.Rhs);if e!=nil{return nil,e}
						if declSHA!=spec.DeclarationSHA256||rhsSHA!=spec.RHSSHA256{return nil,fail("exact original root declaration/RHS pins")}
						found=true
					}}
				}
			}
		}
		if !found{return nil,fail("actual original global root source")}
		rootBindings[v]=&typedIROwnedV7ErrorRoot{spec:spec,variable:v}
	}
	if len(rootBindings)!=len(neededRoots){return nil,fail("complete actual returned source error root roster")}
 return rootBindings,nil
}
