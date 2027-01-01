package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// The typed instance graph is independent of the Rust layout and
// syntax of the source function. Origin identity and actual Go type
// identity, never a formatted type string, determine specialization.
type typedIRRoot struct {
	Func *types.Func
	TypeArgs []types.Type // receiver parameters first, then function parameters
}
type typedIRInstance struct {
	ID IRInstanceID
	Origin *types.Func
	Args []types.Type
	Signature *types.Signature
	Package *Package
	Decl *ast.FuncDecl
	External bool
	// Explicit local manual body receipt; still a real source instance.
	// External remains reserved for a declaration without a local body.
	Manual *typedIRManualDecl
	// Explicit source-bound local opaque operation, not an external or
	// ordinary manual function. The original checked declaration remains.
	LocalResource *typedIRManualLocalResourceMember
	// A package initialization owner has no declared function but can
	// contain generic calls, method values and escaping closures.
	InitOwner bool
	constantEarlyReturn *typedIRCheckedConstantEarlyReturnSource // exact ordinary generated unreachable-tail source proof
	sub *typedIRSubstitution
}
type typedIRDeclaration struct {
	p *Package
	decl *ast.FuncDecl
}
type typedIRInstanceGraph struct {
    constantEarlyReturnProgram *IRProgram // exact explicitly eligible ordinary graph/lower program only
 archiveCutObservation *typedIROwnedV11GraphObservation // nonemitting exact source-cut probe only
	context *types.Context
	// One exact user-opt-in plan authenticated against this program.
	// A nil plan preserves ordinary reachability behavior.
	manualPlan *typedIRManualPlan
	selectedSourceProgram *IRProgram // immutable checked original plan; no foreign callable admission
	localGenericProgram *IRProgram // only explicitly admitted actual ordinary source program
	localResourceCallbacks []typedIRManualLocalResourceCallbackRoot // original owned source edges, not invented IR calls
	order []*Package
	packages map[*types.Package]*Package
	decls map[*types.Func]typedIRDeclaration
	instances []*typedIRInstance // ID-1 indexes this slice
	byOrigin map[*types.Func][]IRInstanceID
	initOwners map[*types.Package]IRInstanceID
	refs map[IRInstanceID]map[ast.Expr]typedIRCallableRef
	closures []*typedIRClosure
	closureIDs map[IRInstanceID]map[*ast.FuncLit]IRClosureID
	rangeIDs map[IRInstanceID]map[*ast.RangeStmt]IRClosureID
	owners map[*types.Var]typedIRVariableOwner
	// Actual raw local defined-type declarations in generic function
	// bodies (including their nested literals). A concrete caller type
	// is never owned by another instance merely because it is local.
	templateLocalOwners map[*types.TypeName]*ast.FuncDecl
	// Exact methods rebuilt by anonymous-interface substitution, not
	// Go checker's instantiated methods with their own Func.Origin.
	// The graph shares this provenance across all concrete instances.
	interfaceMethodOrigins map[*types.Func]*types.Func
	lexicalParent map[ast.Node]ast.Node
	captured map[IRInstanceID]map[*types.Var]bool
	expanded int
}

func buildTypedIRInstanceGraph(order []*Package,roots []typedIRRoot)(*typedIRInstanceGraph,error) {
	return buildTypedIRInstanceGraphWithManual(order,roots,nil)
}

func buildTypedIRInstanceGraphWithManual(order []*Package,roots []typedIRRoot,manual *typedIRManualPlan)(*typedIRInstanceGraph,error) {
	return buildTypedIRInstanceGraphWithSourcePolicies(order,roots,manual,nil)
}

func buildTypedIRInstanceGraphWithSourcePolicies(order []*Package,roots []typedIRRoot,manual *typedIRManualPlan,sourceProgram *IRProgram)(*typedIRInstanceGraph,error) {
 return buildTypedIRInstanceGraphWithArchiveCutObservation(order,roots,manual,sourceProgram,nil)
}

// Nonemitting observation of the actual shared demand graph. The cut
// is not a manual plan, terminal TypeID, native provider, or emitter
// authority. The ordinary graph path always supplies nil.
func buildTypedIRInstanceGraphWithArchiveCutObservation(order []*Package,roots []typedIRRoot,manual *typedIRManualPlan,sourceProgram *IRProgram,cut *typedIROwnedV11GraphObservation)(*typedIRInstanceGraph,error) {
 return buildTypedIRInstanceGraphWithOrdinaryProgram(order,roots,manual,sourceProgram,cut,nil)
}

// Existing source-policy and archive observers keep their original graph
// expansion. Only the actual ordinary program preparation may explicitly
// carry this matching ordinary-program eligibility, not a source policy.
func buildTypedIRInstanceGraphWithOrdinaryProgram(order []*Package,roots []typedIRRoot,manual *typedIRManualPlan,sourceProgram *IRProgram,cut *typedIROwnedV11GraphObservation,ordinaryProgram *IRProgram)(*typedIRInstanceGraph,error) {
 return buildTypedIRInstanceGraphWithFocusedLocal(order,roots,manual,sourceProgram,cut,ordinaryProgram,nil)
}

// Only the explicitly private, non-emitting focused diagnostic scope
// can build this separate single-root graph with no startup expansion.
func buildTypedIRInstanceGraphWithFocusedLocal(order []*Package,roots []typedIRRoot,manual *typedIRManualPlan,sourceProgram *IRProgram,cut *typedIROwnedV11GraphObservation,ordinaryProgram *IRProgram,focused *typedIRArchiveFocusLocalScope)(*typedIRInstanceGraph,error) {
 return buildTypedIRInstanceGraphWithLocalGenericProgram(order,roots,manual,sourceProgram,cut,ordinaryProgram,focused,nil)
}

// Only the actual ordinary source preparation route supplies the local
// concrete-family program; old source/diagnostic graph APIs retain the
// existing refusal for raw generic-local physical demand.
func buildTypedIRInstanceGraphWithLocalGenericProgram(order []*Package,roots []typedIRRoot,manual *typedIRManualPlan,sourceProgram *IRProgram,cut *typedIROwnedV11GraphObservation,ordinaryProgram *IRProgram,focused *typedIRArchiveFocusLocalScope,localGenericProgram *IRProgram)(*typedIRInstanceGraph,error) {
 if localGenericProgram!=nil{
  if manual!=nil||sourceProgram!=nil||cut!=nil||focused!=nil||localGenericProgram.exampleSourceProofMode||localGenericProgram.exampleSourceRoot!=nil||
     localGenericProgram.Entry==0||!typedIRLocalGenericDeclarationOrdinary(localGenericProgram){return nil,fmt.Errorf("different ordinary local generic family source program")}
  if len(order)!=len(localGenericProgram.InitPackages){return nil,fmt.Errorf("different complete ordinary local generic package order")}
  for j,id:=range localGenericProgram.InitPackages{if order[j]==nil||localGenericProgram.SourcePackage(id)!=order[j]{return nil,fmt.Errorf("different actual local generic source owner order")}}
 }
 if focused!=nil&&(manual!=nil||sourceProgram!=nil||cut!=nil||ordinaryProgram!=nil||!focused.matches(order,roots)){
  return nil,fmt.Errorf("different actual private focused local body diagnostic graph")
 }
 if ordinaryProgram!=nil{
  if !typedIRCheckedConstantEarlyReturnOrdinaryProgram(ordinaryProgram)||manual!=nil||sourceProgram!=nil||cut!=nil||
   len(order)!=len(ordinaryProgram.InitPackages){
   return nil,fmt.Errorf("different actual ordinary constant-return program eligibility")
  }
  for i,id:=range ordinaryProgram.InitPackages{
   if ordinaryProgram.SourcePackage(id)!=order[i]{return nil,fmt.Errorf("different actual ordinary constant-return package registry")}
  }
 }
 if cut!=nil{
  if cut.retainedStartup!=nil&&cut.deferredStartup!=nil{return nil,fmt.Errorf("typed IR: retained and projected deferred startup observations must be separate")}
  if c:=cut.combinedStartup;c!=nil{
   if c.source!=sourceProgram||c.graph!=nil||c.program!=nil||c.bindings!=nil||c.planner!=nil||c.failure!=""||
    c.disposition==nil||c.disposition.program!=sourceProgram||c.disposition.executionReady||c.disposition.selection==nil||
    cut.retainedStartup!=c.disposition.selection||cut.retainedStartup.program!=sourceProgram||
    cut.retainedStartup.Status!="source_only_retained_root_projection_no_omission_or_execution_authority"||
    cut.entryOnly||cut.deferredStartup!=nil||c.dynamic==nil||cut.dynamicRoots!=c.dynamic||c.dynamic.program!=sourceProgram||
    cut.startup!=c.startup||cut.registration!=c.registration||c.entry==nil||len(roots)!=1+len(c.dynamic.roots)||
    roots[0].Func!=c.entry||len(roots[0].TypeArgs)!=0{return nil,fmt.Errorf("different explicit private combined startup source candidate")}
   for j,root:=range c.dynamic.roots{if roots[j+1].Func!=root.Func||len(root.TypeArgs)!=0||len(roots[j+1].TypeArgs)!=0{return nil,fmt.Errorf("different actual combined dynamic root order")}}
  }else if cut.retainedStartup!=nil&&(cut.entryOnly||cut.startup!=nil||cut.registration!=nil||cut.dynamicRoots!=nil||
   cut.retainedStartup.program!=sourceProgram||cut.retainedStartup.Status!="source_only_retained_root_projection_no_omission_or_execution_authority"||len(roots)!=0){
   return nil,fmt.Errorf("different explicit nonemitting retained startup root projection")
  }
  if manual!=nil||sourceProgram==nil||sourceProgram.manualPlan!=nil||cut.program!=sourceProgram||
   sourceProgram.ownedV7==nil||!sourceProgram.ownedV7.archiveSourceIntent()||sourceProgram.ownedV7.program!=nil||len(cut.rows)==0{
   return nil,fmt.Errorf("different nonemitting actual archived owned cut observation")
  }
  if cut.deferredStartup!=nil&&(cut.entryOnly||cut.dynamicRoots!=nil||cut.deferredStartup.program!=sourceProgram){
   return nil,fmt.Errorf("different projected deferred startup source-only observation")
  }
 }
	if sourceProgram!=nil{
		plan:=sourceProgram.selectedSourceDispositions
		ordinary:=sourceProgram.manualOrdinaryResources
		capsule:=sourceProgram.manualLocalResourcePlan
		capsuleSource:=sourceProgram.manualLocalResourceSource
		ownedArchive:=sourceProgram.archiveSource!=nil&&sourceProgram.archiveSource.graph!=nil&&sourceProgram.archiveSource.graph.ownedSource!=nil&&sourceProgram.ownedV7!=nil&&sourceProgram.ownedV7.archiveSourceIntent()
		if sourceProgram.manualPlan!=manual||(plan==nil&&ordinary==nil&&capsule==nil&&!ownedArchive)||
			(plan!=nil&&!plan.matchesCompiler(sourceProgram.Compiler))||
			(capsule==nil)!=(capsuleSource==nil)||(ordinary!=nil&&capsule!=nil){
			return nil,fmt.Errorf("instance graph: different actual selected source disposition")
		}
		if plan!=nil{
			if err:=plan.revalidate();err!=nil{return nil,err}
		}
		if ordinary!=nil{
            // Existing ordinary/v2 plans retain their strict no-manual
            // source gate. Only the exact explicit archived v3 startup
            // transaction can coexist with its single checked bodyless
            // plan; the source-only and capsule policies stay disjoint.
            startup:=ordinary.manifest.Schema==typedIRManualArchivedStartupResourceSchema&&
                typedIRManualArchivedResourcePlanAllowed(sourceProgram)
			if ordinary.program!=sourceProgram||plan!=nil||sourceProgram.localSourceDisposition!=nil||
                (manual!=nil)!=startup||
                (ordinary.manifest.Schema==typedIRManualArchivedStartupResourceSchema)!=startup||
                typedIRManualArchiveResourceSchema(ordinary.manifest.Schema)!=(sourceProgram.archiveSource!=nil){
                return nil,fmt.Errorf("instance graph: different actual ordinary resource source plan")
            }
			for _,s:=range ordinary.sources{
				local:=sourceProgram.localResourcePlanForSource(s)
				if local==nil||local.program!=sourceProgram||local.source!=s{return nil,fmt.Errorf("instance graph: missing actual selected ordinary local source plan")}
				if err:=local.revalidateInputs();err!=nil{return nil,err}
			}
		}
		if capsule!=nil{
			// A separately selected v5 local resource is attached to
			// this same actual original source graph, not treated as an
			// ordinary resource owner or a foreign source disposition.
			if plan!=nil||sourceProgram.privateInitializerPartition!=nil||
				sourceProgram.dependencyCapsuleInput==nil||sourceProgram.dependencyCapsuleInput.plan==nil||
				!sourceProgram.dependencyCapsuleInput.plan.localV5()||
				sourceProgram.localSourceDisposition==nil||capsuleSource.disposition!=sourceProgram.localSourceDisposition||
				capsuleSource.ordinaryInput!=nil||capsuleSource.capsuleOwnedTypes==nil||
				capsule.program!=sourceProgram||capsule.source!=capsuleSource||capsule.ordinary!=nil||
				sourceProgram.localResourcePlanForSource(capsuleSource)!=capsule||!capsuleSource.matchesProgram(sourceProgram){
				return nil,fmt.Errorf("instance graph: different actual explicit capsule local resource source plan")
			}
			if err:=capsule.revalidateInputs();err!=nil{return nil,err}
		}
		if partition:=sourceProgram.privateInitializerPartition;partition!=nil{
			if sourceProgram.localSourceDisposition==nil||partition.disposition!=sourceProgram.localSourceDisposition||
				!partition.matchesCompiler(sourceProgram.Compiler){return nil,fmt.Errorf("instance graph: different actual private initializer partition")}
			if err:=partition.revalidate();err!=nil{return nil,err}
		}
	}
	if manual!=nil&&(manual.program==nil||manual.program.manualPlan!=manual){
		return nil,fmt.Errorf("instance graph: different actual manual source plan")
	}
	q:=&typedIRInstanceGraph{
		context:types.NewContext(),manualPlan:manual,selectedSourceProgram:sourceProgram,localGenericProgram:localGenericProgram,archiveCutObservation:cut,constantEarlyReturnProgram:ordinaryProgram,order:append([]*Package(nil),order...),
		packages:map[*types.Package]*Package{},decls:map[*types.Func]typedIRDeclaration{},
		byOrigin:map[*types.Func][]IRInstanceID{},initOwners:map[*types.Package]IRInstanceID{},
		refs:map[IRInstanceID]map[ast.Expr]typedIRCallableRef{},closureIDs:map[IRInstanceID]map[*ast.FuncLit]IRClosureID{},rangeIDs:map[IRInstanceID]map[*ast.RangeStmt]IRClosureID{},
		owners:map[*types.Var]typedIRVariableOwner{},templateLocalOwners:map[*types.TypeName]*ast.FuncDecl{},
		interfaceMethodOrigins:map[*types.Func]*types.Func{},
		lexicalParent:map[ast.Node]ast.Node{},
		captured:map[IRInstanceID]map[*types.Var]bool{},
	}
	for _,p:=range q.order {
		if p==nil || p.Type==nil || p.Info==nil || q.packages[p.Type]!=nil {
			return nil,fmt.Errorf("instance graph: missing or duplicate typed package")
		}
		q.packages[p.Type]=p
        if focused!=nil{
            for _,selected:=range focused.checkedDeclarations(){
                if selected==nil||selected.decl==nil||selected.origin==nil{return nil,fmt.Errorf("different actual focused local declaration")}
                d,fn:=selected.decl,selected.origin
                if p!=selected.owner{
                    if focused.ownerRegistry==nil{return nil,fmt.Errorf("different actual focused local declaration")}
                    continue // validated finite registry assigns each declaration only to its actual checked owner
                }
                if p.Info.Defs[d.Name]!=fn||fn.Origin()!=fn{return nil,fmt.Errorf("different actual focused local declaration")}
                if _,exists:=q.decls[fn];exists{return nil,fmt.Errorf("duplicate actual focused local declaration")}
                q.decls[fn]=typedIRDeclaration{p,d}
                if err:=q.collectTemplateLocalTypes(p,d,fn);err!=nil{return nil,err}
                if err:=q.collectLexicalOwnersIn(p,d);err!=nil{return nil,err}
            }
            continue
        }
		for _,f:=range p.Files {
			for _,raw:=range f.Decls {
				d,ok:=raw.(*ast.FuncDecl)
				if !ok {continue}
				fn,_:=p.Info.Defs[d.Name].(*types.Func)
				if fn==nil {return nil,fmt.Errorf("instance graph: untyped function declaration %s",d.Name.Name)}
				origin:=fn.Origin()
				if _,exists:=q.decls[origin];exists {return nil,fmt.Errorf("instance graph: two declarations of %s",fn.FullName())}
				q.decls[origin]=typedIRDeclaration{p,d}
				if err:=q.collectTemplateLocalTypes(p,d,origin);err!=nil{return nil,err}
			}
			if err:=q.collectLexicalOwners(p,f);err!=nil{return nil,err}
		}
	}
    if focused!=nil&&focused.ownerRegistry!=nil{
        selected:=focused.checkedDeclarations()
        if len(q.decls)!=len(selected){return nil,fmt.Errorf("different finite focused declaration census")}
        for _,row:=range selected{
            actual,ok:=q.decls[row.origin]
            if !ok||actual.p!=row.owner||actual.decl!=row.decl||q.packages[row.owner.Type]!=row.owner{
                return nil,fmt.Errorf("different exact finite focused owner declaration")
            }
        }
    }
	if sourceProgram!=nil&&sourceProgram.selectedSourceDispositions!=nil{
		for origin,receipt:=range sourceProgram.selectedSourceDispositions.bodylessOrigins{
			d,ok:=q.decls[origin]
			if !ok||receipt==nil||receipt.origin!=origin||receipt.pkg!=d.p||receipt.decl!=d.decl||q.packages[origin.Pkg()]!=d.p||
				!sourceProgram.selectedSourceDispositions.bodyless(d.p,d.decl,origin){return nil,fmt.Errorf("instance graph: different actual selected source-only bodyless declaration")}
		}
	}
	if sourceProgram!=nil&&sourceProgram.archiveSource!=nil&&sourceProgram.archiveSource.graph.resourceForeign!=nil{
        a:=sourceProgram.archiveSource.graph.resourceForeign
        if sourceProgram.manualOrdinaryResources==nil||a.compiler!=sourceProgram.Compiler{return nil,fmt.Errorf("different actual archived resource foreign graph")}
        for origin,receipt:=range a.bodylessOrigins{
            d,ok:=q.decls[origin]
            if !ok||receipt==nil||receipt.origin!=origin||receipt.pkg!=d.p||receipt.decl!=d.decl||q.packages[origin.Pkg()]!=d.p||
                !a.bodyless(d.p,d.decl,origin){return nil,fmt.Errorf("different actual archived resource bodyless declaration")}
        }
    }
	if sourceProgram!=nil&&sourceProgram.archiveSource!=nil&&sourceProgram.archiveSource.graph.ownedSource!=nil{
        a:=sourceProgram.archiveSource.graph.ownedSource
        if sourceProgram.ownedV7==nil||!sourceProgram.ownedV7.archiveSourceIntent()||a.compiler!=sourceProgram.Compiler{return nil,fmt.Errorf("different actual archived owned source foreign graph")}
        for origin,receipt:=range a.bodylessOrigins{
            d,ok:=q.decls[origin]
            if !ok||receipt==nil||receipt.origin!=origin||receipt.pkg!=d.p||receipt.decl!=d.decl||q.packages[origin.Pkg()]!=d.p||
                !a.bodyless(d.p,d.decl,origin){return nil,fmt.Errorf("different actual archived owned source bodyless declaration")}
        }
    }
	if err:=q.checkLocalResourceDeclarations();err!=nil{return nil,err}
	if manual!=nil {
		// Check the entire declared receipt set against the exact graph
		// declarations before any ordinary entry/root is expanded.
		for index,d:=range manual.decls {
			if d==nil||d.id!=index+1||d.program!=manual.program||d.origin==nil||
				manual.declaration(d.origin)!=d {
				return nil,fmt.Errorf("instance graph: different explicit manual declaration receipt")
			}
			source,ok:=q.decls[d.origin]
			if !ok||source.p!=d.pkg||source.decl!=d.decl||d.pkg==nil||q.packages[d.pkg.Type]!=d.pkg {
				return nil,fmt.Errorf("instance graph: manual declaration not in actual checked source graph")
			}
		}
	}
	// Initializers are actual package-checker initialization order.
	// Register one synthetic owner per selected package. Explicit init
	// functions are ordinary roots even without a direct call site.
 // Only the separately labeled source-only entry diagnostic can
 // omit startup expansion. The whole-program observation and every
 // ordinary graph still queue every actual original startup root.
 if focused==nil&&(cut==nil||!cut.entryOnly){
	for _,p:=range q.order {
        selectedInitializer:=len(p.Info.InitOrder)!=0
        if cut!=nil&&cut.retainedStartup!=nil{
            selectedInitializer=false
            for ordinal,root:=range p.Info.InitOrder{
                selected,err:=cut.checkedProjectedInitializer(p,ordinal,root);if err!=nil{return nil,err}
                if selected{selectedInitializer=true}
            }
        }
		if selectedInitializer {
			id:=q.add(&typedIRInstance{Package:p,InitOwner:true,sub:q.substitution(nil,nil)})
			q.initOwners[p.Type]=id
		}
        explicitOrdinal:=0
		for _,f:=range p.Files {
			for _,raw:=range f.Decls {
				d,ok:=raw.(*ast.FuncDecl)
				if !ok || d.Recv!=nil || d.Name.Name!="init" {continue}
				fn,_:=p.Info.Defs[d.Name].(*types.Func)
                ordinal:=explicitOrdinal;explicitOrdinal++
                if cut!=nil&&cut.retainedStartup!=nil{
                    selected,err:=cut.checkedProjectedExplicit(p,ordinal,fn,d);if err!=nil{return nil,err}
                    if !selected{continue}
                }
				if _,err:=q.intern(fn,nil);err!=nil {return nil,err}
			}
		}
	}
 }
	if manual!=nil {
		if err:=q.checkManualInitializerRoots();err!=nil{return nil,err}
	}
	for _,root:=range roots {
		if _,err:=q.intern(root.Func,root.TypeArgs);err!=nil {return nil,err}
	}
	if err:=q.expand();err!=nil {
  if cut!=nil{return q,err} // observed partial graph, never a successful executable graph
  return nil,err
 }
	return q,nil
}

// Collect nominal ownership from actual checker TypeSpec definitions,
// not their spelling, scope level, source position or represented fields.
// A function literal inside this body shares its enclosing generic
// declaration's concrete instance. Aliases introduce no nominal name.
func(q *typedIRInstanceGraph) collectTemplateLocalTypes(p *Package,d *ast.FuncDecl,fn *types.Func)error {
	sig,_:=fn.Type().(*types.Signature)
	if sig==nil{return fmt.Errorf("instance graph: missing declaration signature")}
	if d.Body==nil||typedIRParamLen(sig.RecvTypeParams())+typedIRParamLen(sig.TypeParams())==0{return nil}
	for n:=range ast.Preorder(d.Body){
		spec,ok:=n.(*ast.TypeSpec);if !ok{continue}
		// The blank identifier cannot own a referenced nominal identity.
		if spec.Name.Name=="_"{continue}
		obj,_:=p.Info.Defs[spec.Name].(*types.TypeName)
		if obj==nil{return fmt.Errorf("instance graph: missing checked local type declaration")}
		if obj.IsAlias(){continue}
		named,ok:=obj.Type().(*types.Named)
		if !ok||named.Obj()!=obj{return fmt.Errorf("instance graph: different checked local nominal declaration")}
		if old:=q.templateLocalOwners[obj];old!=nil&&old!=d{return fmt.Errorf("instance graph: conflicting local nominal owners")}
		q.templateLocalOwners[obj]=d
	}
	return nil
}
func(q *typedIRInstanceGraph) substitution(owner *ast.FuncDecl,bindings map[*types.TypeParam]types.Type)*typedIRSubstitution{
	s:=newTypedIRSubstitution(q.context,bindings)
	s.templateLocalOwners=q.templateLocalOwners
	s.interfaceMethodOrigins=q.interfaceMethodOrigins
	s.owner=owner
	return s
}

// Concrete interface method implementations discovered from the same
// checked dynamic-type graph can introduce additional real roots.
// Extend the original instance queue, rather than building a second
// monomorphizer or guessing a method from its name at invocation.
func(q *typedIRInstanceGraph) AddRoots(roots []typedIRRoot)error {
	if q==nil {return fmt.Errorf("missing typed instance graph")}
	for _,root:=range roots {
		if _,err:=q.intern(root.Func,root.TypeArgs);err!=nil {return err}
	}
	return q.expand()
}
// Manual ownership is a checked local source-body identity, not an
// external function or a missing body. Recheck the same original
// declaration and concrete signature before skipping any expansion.
func(q *typedIRInstanceGraph) checkedManualInstance(x *typedIRInstance)(*typedIRManualDecl,error) {
	if q==nil||x==nil{return nil,fmt.Errorf("instance graph: missing actual manual instance check")}
	var d *typedIRManualDecl
	if q.manualPlan!=nil&&x.Origin!=nil{d=q.manualPlan.declaration(x.Origin)}
	if x.Manual!=d{return nil,fmt.Errorf("instance graph: different manual body receipt")}
	if d==nil{return nil,nil}
	source,ok:=q.decls[x.Origin]
	if !ok||source.p!=d.pkg||source.decl!=d.decl||
		q.manualPlan.program==nil||q.manualPlan.program.manualPlan!=q.manualPlan||
		d.program!=q.manualPlan.program||d.id<=0||d.id>len(q.manualPlan.decls)||q.manualPlan.decls[d.id-1]!=d||
		x.Origin!=d.origin||x.Origin.Origin()!=d.origin||x.Package!=d.pkg||x.Decl!=d.decl||
		x.Decl==nil||(x.Decl.Body==nil)!=(d.foreignBodyless!=nil)||x.InitOwner||x.External||len(x.Args)!=0||
		x.Signature==nil||d.signature==nil||!types.Identical(x.Signature,d.signature){
		return nil,fmt.Errorf("instance graph: different actual local manual function instance")
	}
	if (d.foreignBodyless!=nil)!=q.manualPlan.bodylessOnly||d.foreignBodyless!=nil&&!q.manualPlan.validBodyless(d){return nil,fmt.Errorf("different actual checked bodyless manual instance")}
	if d.lifecycle!=nil{
		if q.manualPlan.ownedV7==nil{return nil,fmt.Errorf("missing actual v7 checked manual instance owner")}
		if err:=q.manualPlan.ownedV7.revalidateOperation(d);err!=nil{return nil,err}
		return d,nil
	}
	if d.receiver!=nil {
		if d.spec.ReceiverType!=d.receiver.Obj().Name() {
			return nil,fmt.Errorf("instance graph: different actual manual receiver declaration")
		}
		if err:=typedIRManualMethodSignature(x.Signature,d.receiver,d.spec.Args,d.spec.ReceiverMode);err!=nil{return nil,err}
	}else{
		if d.spec.ReceiverType!=""||d.spec.ReceiverMode!=""{return nil,fmt.Errorf("instance graph: receiverless manual declaration has receiver authority")}
		if err:=typedIRManualSignatureWithResultModes(x.Signature,d.spec.Args,d.spec.Results);err!=nil{return nil,err}
		if (d.spec.Results!=nil)!=(d.freshResult!=nil){return nil,fmt.Errorf("instance graph: missing actual explicit fresh-result proof")}
		if d.freshResult!=nil{if err:=d.freshResult.revalidate();err!=nil{return nil,err}}
	}
	return d,nil
}

func(q *typedIRInstanceGraph) expand()error {
	// Demand expansion is ordered. Recursion reuses the same actual
	// type identities; the same body with different actual type args
	// has a different node. The Go checker rejects expanding generic
	// cycles; no arbitrary silent recursion-depth cutoff is used.
	for q.expanded<len(q.instances) {
		x:=q.instances[q.expanded]
  if q.archiveCutObservation!=nil{
   selected,err:=q.archiveCutObservation.observe(q,x)
   if err!=nil{return err}
   if selected{q.expanded++;continue}
  }
		manual,err:=q.checkedManualInstance(x)
		if err!=nil{return err}
		if manual!=nil {
			// The explicit adapter owns only this source body. The
			// original package graph, initializers, signature and
			// caller reference remain ordinary checked Go metadata.
			q.expanded++;continue
		}
		local,err:=q.checkedLocalResourceInstance(x)
		if err!=nil{return err}
		if local!=nil{
			// Only actual declared generated callback roots in the exact
			// original owned body dependency graph are demanded. There is
			// no synthetic ordinary call from the replaced body.
			if err:=q.rootLocalResourceCallbacks(x,local);err!=nil{return err}
			q.expanded++;continue
		}
		if x.External {q.expanded++;continue}
		if x.InitOwner {
			for order,init:=range x.Package.Info.InitOrder {
				if init==nil || init.Rhs==nil {return fmt.Errorf("instance graph: absent initializer RHS")}
                if cut:=q.archiveCutObservation;cut!=nil&&cut.retainedStartup!=nil{
                    selected,err:=cut.checkedProjectedInitializer(x.Package,order,init);if err!=nil{return err}
                    if !selected{continue}
                }
				omitted:=q.selectedSourceProgram!=nil&&q.selectedSourceProgram.privateInitializerPartition!=nil&&
					q.selectedSourceProgram.privateInitializerPartition.omitsInitializer(x.Package,init,order)
				if q.manualPlan!=nil {
					owned,err:=q.checkedManualInitializer(x,init,order)
					if err!=nil{return err}
					// Only the explicit replacement owns this actual RHS.
					// The original checked package InitOrder, all other
					// initializer expressions and init bodies remain intact.
					if owned!=nil{
						if omitted{return fmt.Errorf("instance graph: conflicting manual initializer and source-only private initializer ownership")}
						continue
					}
				}
				// Keep the original initializer pointer and ordinal; only
				// an exact source-partition candidate does not root
				// its dormant closure. Final actual graph proof is required.
				if omitted{continue}
				if err:=q.scan(x,init.Rhs,0);err!=nil {return err}
			}
		} else if x.Decl!=nil && x.Decl.Body!=nil {
            proof,err:=q.selectConstantEarlyReturn(x)
            if err!=nil{return err}
            if proof!=nil{
                // The same checked pure first guard is still observed.
                // Its sole return makes every original subsequent source
                // statement unreachable in this ordinary instance.
                if err:=q.scan(x,proof.guard,0);err!=nil{return err}
                if err:=q.recordConstantEarlyReturn(x,proof);err!=nil{return err}
            }else if err:=q.scan(x,x.Decl.Body,0);err!=nil{return err}
		}
		q.expanded++
	}
	return nil
}

func(q *typedIRInstanceGraph) add(x *typedIRInstance)IRInstanceID {
	id:=IRInstanceID(len(q.instances)+1)
	x.ID=id
	q.instances=append(q.instances,x)
	q.refs[id]=map[ast.Expr]typedIRCallableRef{}
	q.closureIDs[id]=map[*ast.FuncLit]IRClosureID{}
	q.rangeIDs[id]=map[*ast.RangeStmt]IRClosureID{}
	q.captured[id]=map[*types.Var]bool{}
	return id
}
func(q *typedIRInstanceGraph) Instance(id IRInstanceID)*typedIRInstance {
	if q==nil || id==0 || uint64(id)>uint64(len(q.instances)) {return nil}
	return q.instances[int(id)-1]
}
func(q *typedIRInstanceGraph) Instances()[]*typedIRInstance {
	if q==nil {return nil}
	return append([]*typedIRInstance(nil),q.instances...)
}
func(q *typedIRInstanceGraph) Initializer(p *types.Package)IRInstanceID {
	if q==nil {return 0}
	return q.initOwners[p]
}
func typedIRParamLen(v *types.TypeParamList)int {
	if v==nil {return 0}
	return v.Len()
}
func typedIRArgLen(v *types.TypeList)int {
	if v==nil {return 0}
	return v.Len()
}
func typedIRCopyTypeArgs(v *types.TypeList)[]types.Type {
	r:=make([]types.Type,typedIRArgLen(v))
	for i:=range r {r[i]=v.At(i)}
	return r
}
func typedIRSameArgs(a,b []types.Type)bool {
	if len(a)!=len(b) {return false}
	for i:=range a {
		if !types.Identical(a[i],b[i]) {return false}
	}
	return true
}

// A selected foreign declaration remains in the checked original graph.
// Refuse every actual demand before the existing external-provider marker,
// and report the real original use when the caller supplies one.
func(q *typedIRInstanceGraph) foreignBodylessFailure(fn *types.Func,use ast.Node)error{
	if q==nil||q.selectedSourceProgram==nil||fn==nil{return nil}
	p:=q.selectedSourceProgram;plan:=p.selectedSourceDispositions
    if p.archiveSource!=nil&&p.archiveSource.graph.resourceForeign!=nil{
        a:=p.archiveSource.graph.resourceForeign;origin:=fn.Origin();row:=a.bodylessOrigins[origin]
        if row==nil{return nil}
        d,ok:=q.decls[origin]
        if !ok||row.origin!=origin||row.pkg!=d.p||row.decl!=d.decl||!a.bodyless(d.p,d.decl,origin){
            return fmt.Errorf("changed actual archived resource bodyless declaration")
        }
        if q.manualPlan!=nil&&typedIRManualArchivedStartupProfile(p){
            if manual:=q.manualPlan.declaration(origin);manual!=nil&&manual.foreignBodyless==row{
                if !q.manualPlan.validBodyless(manual){return fmt.Errorf("different actual archived startup bodyless manual receipt")}
                source,err:=typedIRManualArchivedStartupSourceFor(q.manualPlan,manual);if err!=nil{return err}
                if use==nil||use.Pos()>=source.call.Pos()&&use.End()<=source.call.End(){return nil}
            }
        }
        if use==nil{use=row.decl.Name}
        span:=p.SpanNode(use);pos:=p.Compiler.fs.PositionFor(use.Pos(),false)
        if span.File==0||!pos.IsValid(){return fmt.Errorf("archived resource foreign body is reached: %s",row.id)}
        return irLowerFailure{pos:use.Pos(),source:pos,span:span,reason:"archived resource foreign body is reached: "+row.id}
    }
    if p.archiveSource!=nil&&p.archiveSource.graph.ownedSource!=nil{
        a:=p.archiveSource.graph.ownedSource;origin:=fn.Origin();row:=a.bodylessOrigins[origin]
        if row==nil{return nil}
        d,ok:=q.decls[origin]
        if !ok||row.origin!=origin||row.pkg!=d.p||row.decl!=d.decl||!a.bodyless(d.p,d.decl,origin){
            return fmt.Errorf("changed actual archived owned source bodyless declaration")
        }
        // The separately authored startup supplement may mark only
        // the exact actual checked call operand in a nonemitting
        // whole-graph observation. A nil intern is allowed only after
        // observing that same source operand in this transaction.
        // Ordinary graphs and entry-only diagnostics retain refusal.
        // A V13 source-only opaque callable registration is not a
        // startup provider. Only its exact checked assignment operand
        // may be interned, once. Other uses still fail closed.
        if cut:=q.archiveCutObservation;cut!=nil&&!cut.entryOnly&&cut.registration!=nil{
            if id,selected:=cut.registration.matchOrigin(origin);selected&&id==row.id{
                if use==nil{
                    if cut.registrationUses[origin]==id&&cut.registrationPending[origin]{
                        delete(cut.registrationPending,origin)
                        return nil
                    }
                }else if observed,ok:=cut.registration.checkUse(origin,use);ok&&observed==id{
                    if cut.registrationUses[origin]!=""||cut.registrationPending[origin]{return fmt.Errorf("duplicate actual opaque registration use in one observation")}
                    cut.registrationUses[origin]=id
                    cut.registrationPending[origin]=true
                    return nil
                }
                return fmt.Errorf("unproved use of explicitly registered opaque callable: %s",row.id)
            }
        }
        if cut:=q.archiveCutObservation;cut!=nil&&!cut.entryOnly&&cut.startup!=nil{
            if id,selected:=cut.startup.matchOrigin(origin);selected&&id==row.id{
                if use==nil{
                    if cut.startupUses[origin]==id&&cut.startupPending[origin]{
                        delete(cut.startupPending,origin)
                        return nil
                    }
                }else if observed,ok:=cut.startup.checkUse(origin,use);ok&&observed==id{
                    if cut.startupUses[origin]!=""||cut.startupPending[origin]{return fmt.Errorf("duplicate actual bodyless startup use in one observation")}
                    cut.startupUses[origin]=id
                    cut.startupPending[origin]=true
                    return nil
                }
            }
        }
        if use==nil{use=row.decl.Name}
        span:=p.SpanNode(use);pos:=p.Compiler.fs.PositionFor(use.Pos(),false)
        if span.File==0||!pos.IsValid(){return fmt.Errorf("archived owned source foreign body is reached: %s",row.id)}
        return irLowerFailure{pos:use.Pos(),source:pos,span:span,reason:"archived owned source foreign body is reached: "+row.id}
    }
	if plan==nil{
		if p.manualOrdinaryResources==nil{
			// The pre-entry graph constructor authenticated the distinct
			// v5 local plan. It does not own a foreign bodyless source.
			local,source:=p.manualLocalResourcePlan,p.manualLocalResourceSource
			if local==nil||source==nil||local.program!=p||local.source!=source||local.ordinary!=nil||
				p.localResourcePlanForSource(source)!=local||source.ordinaryInput!=nil||
				p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||!p.dependencyCapsuleInput.plan.localV5(){
				return fmt.Errorf("instance graph: missing actual selected source disposition")
			}
		}
		// An exact local source plan does not create a foreign source
		// disposition or grant any bodyless callable.
		return nil
	}
	origin:=fn.Origin();r:=plan.bodylessOrigins[origin]
	if r==nil{return nil}
	d,ok:=q.decls[origin]
	if !ok||r.origin!=origin||r.pkg!=d.p||r.decl!=d.decl||!plan.bodyless(d.p,d.decl,origin){return fmt.Errorf("instance graph: changed selected source-only foreign declaration")}
	// Only the separate exact manual source receipt can replace a
	// bodyless callable. Its native assembly remains never entered.
	if q.manualPlan!=nil {
		if manual:=q.manualPlan.declaration(origin);manual!=nil&&manual.foreignBodyless!=nil{
			if manual.foreignBodyless!=r||!q.manualPlan.validBodyless(manual){return fmt.Errorf("different actual selected source bodyless manual receipt")}
			return nil
		}
	}
	if use==nil{use=r.decl.Name}
	span:=p.SpanNode(use);pos:=p.Compiler.fs.PositionFor(use.Pos(),false)
	if span.File==0||!pos.IsValid(){return fmt.Errorf("selected source-only foreign body is reached: %s",r.id)}
	return irLowerFailure{pos:use.Pos(),source:pos,span:span,reason:"selected source-only foreign body is reached: "+r.id}
}

func(q *typedIRInstanceGraph) intern(fn *types.Func,args []types.Type)(IRInstanceID,error) {
	if fn==nil {return 0,fmt.Errorf("instance graph: nil function")}
	if err:=q.foreignBodylessFailure(fn,nil);err!=nil{return 0,err}
	origin:=fn.Origin()
	if err:=q.localResourceOwnedBodyFailure(origin);err!=nil{return 0,err}
	sig,ok:=origin.Type().(*types.Signature)
	if !ok {return 0,fmt.Errorf("instance graph: no signature for %s",origin.FullName())}
	nr,nf:=typedIRParamLen(sig.RecvTypeParams()),typedIRParamLen(sig.TypeParams())
	if len(args)!=nr+nf {
		return 0,fmt.Errorf("instance graph: %s needs %d receiver/function type arguments, got %d",origin.FullName(),nr+nf,len(args))
	}
	bindings:=map[*types.TypeParam]types.Type{}
	actual:=make([]types.Type,len(args))
	// Actual arguments may contain concrete caller-owned local types,
	// but never an unmaterialized template-local declaration.
	plain:=q.substitution(nil,nil)
	for i,t:=range args {
		var err error
		actual[i],err=plain.Type(t)
		if err!=nil {return 0,fmt.Errorf("instance graph: %s type argument %d: %w",origin.FullName(),i,err)}
		if i<nr {bindings[sig.RecvTypeParams().At(i)]=actual[i]} else {
			bindings[sig.TypeParams().At(i-nr)]=actual[i]
		}
	}
	for _,id:=range q.byOrigin[origin] {
		if typedIRSameArgs(q.Instance(id).Args,actual) {return id,nil}
	}
	d,local:=q.decls[origin]
	sub:=q.substitution(d.decl,bindings)
	if q.localGenericProgram!=nil&&local&&d.p!=nil&&d.decl!=nil&&len(bindings)!=0{
		for _,source:=range d.p.typedIRLocalGenericRHS{if source.declaration==d.decl&&source.bodyReceipt!=nil{
			sub.localGenericProgram=q.localGenericProgram;sub.localGenericPackage=d.p;break
		}}
	}
	var concrete *types.Signature
	if nr==0 && nf!=0 {
		// Use the Go checker itself to instantiate and validate constraints;
		// do not approximate comparable or any other bound in the emitter.
		t,err:=types.Instantiate(q.context,sig,actual,true)
		if err!=nil {return 0,fmt.Errorf("instance graph: instantiate %s: %w",origin.FullName(),err)}
		concrete=t.(*types.Signature)
	} else {
		t,err:=sub.Type(sig)
		if err!=nil {return 0,fmt.Errorf("instance graph: instantiate receiver %s: %w",origin.FullName(),err)}
		concrete=t.(*types.Signature)
	}
	var manual *typedIRManualDecl
	if q.manualPlan!=nil{manual=q.manualPlan.declaration(origin)}
	adaptedBodyless:=local&&manual!=nil&&manual.foreignBodyless!=nil&&q.manualPlan.validBodyless(manual)
	x:=&typedIRInstance{Origin:origin,Args:actual,Signature:concrete,Package:d.p,Decl:d.decl,
		External:!local || d.decl.Body==nil&&!adaptedBodyless,sub:sub,Manual:manual}
	if !local {x.Package=q.packages[origin.Pkg()]}
	x.LocalResource=q.localResourceMember(origin)
	if _,err:=q.checkedManualInstance(x);err!=nil{return 0,err}
	if _,err:=q.checkedLocalResourceInstance(x);err!=nil{return 0,err}
	id:=q.add(x)
	q.byOrigin[origin]=append(q.byOrigin[origin],id)
	return id,nil
}
func(q *typedIRInstanceGraph) ActualType(id IRInstanceID,t types.Type)(types.Type,error) {
	x:=q.Instance(id)
	if x==nil {return nil,fmt.Errorf("instance graph: invalid instance %d",id)}
	return x.sub.Type(t)
}

// Substitute typed identities structurally, preserving a named type's
// origin and all actual type arguments. A named recursive type is not
// expanded into its underlying struct, avoiding infinite recursion
// and preserving Go nominal identity.
type typedIRSubstitution struct {
	context *types.Context
	bindings map[*types.TypeParam]types.Type
	memo map[types.Type]types.Type
	templateLocalOwners map[*types.TypeName]*ast.FuncDecl
	interfaceMethodOrigins map[*types.Func]*types.Func
	owner *ast.FuncDecl // exact template declaration; memo belongs to one concrete instance
	localGenericProgram *IRProgram
	localGenericPackage *Package
	localGenericBody *typedIRLocalGenericBodyReceipt
	localGenericFamilies []typedIRConcreteLocalGenericFamily
	localGenericActive map[*types.Named]bool
	localGenericUnderlying bool
	localGenericDepth int
}
func newTypedIRSubstitution(ctx *types.Context,mapOf map[*types.TypeParam]types.Type)*typedIRSubstitution {
	if ctx==nil {ctx=types.NewContext()}
	return &typedIRSubstitution{context:ctx,bindings:mapOf,memo:map[types.Type]types.Type{},
		interfaceMethodOrigins:map[*types.Func]*types.Func{}}
}

// The checker records Origin on its own instantiated methods, but a
// Func created by types.NewFunc has itself as Origin. Only our actual
// interface substitution construction establishes an alternative
// lineage; no matching by method name, signature, or source position.
func typedIRInterfaceMethodOrigin(origins map[*types.Func]*types.Func,fn *types.Func)*types.Func{
	if fn==nil{return nil}
	origin:=fn.Origin()
	if original:=origins[origin];original!=nil{return original}
	return origin
}
func(q *typedIRInstanceGraph) interfaceMethodOrigin(fn *types.Func)*types.Func{
	return typedIRInterfaceMethodOrigin(q.interfaceMethodOrigins,fn)
}
func(s *typedIRSubstitution) Type(t types.Type)(types.Type,error) {
	if t==nil {return nil,fmt.Errorf("missing Go type")}
	if s.localGenericProgram!=nil{
		// Rejoin the original body before any later memoized type can carry
		// a materialized family. Copied aliases/Types cannot renew custody.
		if s.localGenericDepth==0&&s.localGenericBody!=nil&&!s.localGenericBody.current(s.localGenericPackage,s.owner){
			return nil,fmt.Errorf("different original local generic family source")
		}
		s.localGenericDepth++
		defer func(){s.localGenericDepth--}()
		// Resolve checked own generic families before any generic memo hit.
		if n,ok:=types.Unalias(t).(*types.Named);ok&&n!=nil&&n.Origin()!=nil&&n.Origin().Obj()!=nil&&
			s.templateLocalOwners[n.Origin().Obj()]!=nil&&typedIRParamLen(n.TypeParams())!=0{
			return s.checkedLocalGenericFamily(n)
		}
	}
	if x:=s.memo[t];x!=nil {return x,nil}
	// An alias of an owned local nominal must reuse the same concrete
	// placeholder/memo, including during recursive underlying expansion.
	canonical:=types.Unalias(t)
	if x:=s.memo[canonical];x!=nil{s.memo[t]=x;return x,nil}
	r,err:=s.substitute(canonical)
	if err==nil {s.memo[t]=r;s.memo[canonical]=r}
	return r,err
}
func(s *typedIRSubstitution) varType(v *types.Var)(*types.Var,error) {
	if v==nil {return nil,nil}
	t,err:=s.Type(v.Type())
	if err!=nil {return nil,err}
	if t==v.Type() {return v,nil}
	if v.IsField() {return types.NewField(v.Pos(),v.Pkg(),v.Name(),t,v.Embedded()),nil}
	return types.NewVar(v.Pos(),v.Pkg(),v.Name(),t),nil
}
func(s *typedIRSubstitution) tuple(t *types.Tuple)(*types.Tuple,error) {
	if t==nil {return nil,nil}
	r:=make([]*types.Var,t.Len())
	same:=true
	for i:=range r {
		v,err:=s.varType(t.At(i));if err!=nil {return nil,err}
		r[i]=v;same=same&&v==t.At(i)
	}
	if same {return t,nil}
	return types.NewTuple(r...),nil
}
func(s *typedIRSubstitution) substitute(t types.Type)(types.Type,error) {
	switch x:=t.(type) {
	case *types.Basic:
		if x.Kind()==types.Invalid {return nil,fmt.Errorf("invalid Go type")}
		return x,nil
	case *types.TypeParam:
		v:=s.bindings[x]
		if v==nil {return nil,fmt.Errorf("unbound type parameter %s",x.Obj().Name())}
		return v,nil
	case *types.Named:
		// Only a raw local nominal physically declared by this generic
		// template belongs to this substitution. Concrete caller-owned
		// names (even non-package-scope ones), and another instance's
		// already materialized names, retain their exact Go identity.
		obj:=x.Origin().Obj()
		if owner:=s.templateLocalOwners[obj];owner!=nil{
			if s.owner!=owner||len(s.bindings)==0{
				return nil,fmt.Errorf("unmaterialized foreign local nominal type %s",obj.Name())
			}
			if typedIRParamLen(x.TypeParams())!=0||len(typedIRCopyTypeArgs(x.TypeArgs()))!=0{
				return nil,fmt.Errorf("generic local type with its own type parameters is not yet lowered: %s",obj.Name())
			}
			// Intern a fresh local nominal before substituting its
			// underlying type, so recursive *Local fields retain
			// exactly this same concrete identity.
			copyName:=types.NewTypeName(obj.Pos(),obj.Pkg(),obj.Name(),nil)
			concrete:=types.NewNamed(copyName,types.Typ[types.Invalid],nil)
			s.memo[x]=concrete
			underlying,err:=s.Type(x.Underlying())
			if err!=nil {delete(s.memo,x);return nil,err}
			concrete.SetUnderlying(underlying)
			return concrete,nil
		}
		args:=typedIRCopyTypeArgs(x.TypeArgs())
		if len(args)==0 {
			n:=typedIRParamLen(x.TypeParams())
			if n==0 {return x,nil}
			args=make([]types.Type,n)
			for i:=range args {args[i]=x.TypeParams().At(i)}
		}
		for i,t:=range args {
			v,err:=s.Type(t);if err!=nil {return nil,err}
			args[i]=v
		}
		if typedIRSameArgs(args,typedIRCopyTypeArgs(x.TypeArgs())) {return x,nil}
		return types.Instantiate(s.context,x.Origin(),args,true)
	case *types.Array:
		e,err:=s.Type(x.Elem());if err!=nil {return nil,err}
		if e==x.Elem() {return x,nil};return types.NewArray(e,x.Len()),nil
	case *types.Slice:
		e,err:=s.Type(x.Elem());if err!=nil {return nil,err}
		if e==x.Elem() {return x,nil};return types.NewSlice(e),nil
	case *types.Pointer:
		e,err:=s.Type(x.Elem());if err!=nil {return nil,err}
		if e==x.Elem() {return x,nil};return types.NewPointer(e),nil
	case *types.Chan:
		e,err:=s.Type(x.Elem());if err!=nil {return nil,err}
		if e==x.Elem() {return x,nil};return types.NewChan(x.Dir(),e),nil
	case *types.Map:
		k,err:=s.Type(x.Key());if err!=nil {return nil,err}
		e,err:=s.Type(x.Elem());if err!=nil {return nil,err}
		if k==x.Key() && e==x.Elem() {return x,nil};return types.NewMap(k,e),nil
	case *types.Tuple:return s.tuple(x)
	case *types.Struct:
		fields:=make([]*types.Var,x.NumFields())
		tags:=make([]string,x.NumFields())
		same:=true
		for i:=range fields {
			v,err:=s.varType(x.Field(i));if err!=nil {return nil,err}
			fields[i],tags[i]=v,x.Tag(i);same=same&&v==x.Field(i)
		}
		if same {return x,nil};return types.NewStruct(fields,tags),nil
	case *types.Signature:
		// A selected method's checked signature can keep its
		// declaration's RecvTypeParams as provenance even when the
		// actual receiver, parameters and results are already concrete.
		// Require genuine function type parameters; validate the
		// receiver/tuples structurally below. Any live unbound
		// receiver parameter still fails Type(*types.TypeParam).
		params:=x.TypeParams()
		for i:=0;i<typedIRParamLen(params);i++ {
			if s.bindings[params.At(i)]==nil {
				return nil,fmt.Errorf("unbound signature type parameter %s",params.At(i).Obj().Name())
			}
		}
		r,err:=s.varType(x.Recv());if err!=nil {return nil,err}
		p,err:=s.tuple(x.Params());if err!=nil {return nil,err}
		o,err:=s.tuple(x.Results());if err!=nil {return nil,err}
		if r==x.Recv() && p==x.Params() && o==x.Results() &&
			typedIRParamLen(x.TypeParams())==0 && typedIRParamLen(x.RecvTypeParams())==0 {return x,nil}
		// No reused bound TypeParam object: the resulting signature is
		// concrete, with the original variadic status and receiver.
		return types.NewSignatureType(r,nil,nil,p,o,x.Variadic()),nil
	case *types.Interface:
		methods:=make([]*types.Func,x.NumExplicitMethods())
		rebuiltOrigins:=make(map[*types.Func]*types.Func,len(methods))
		embedded:=make([]types.Type,x.NumEmbeddeds())
		same:=true
		for i:=range methods {
			f:=x.ExplicitMethod(i)
			sig,_:=f.Type().(*types.Signature)
			if sig==nil || typedIRParamLen(sig.TypeParams())!=0 {
				return nil,fmt.Errorf("unexpected generic interface method")
			}
			// The checker can attach the interface itself as a method
			// receiver. Do not recursively substitute that backedge.
			// A newly constructed interface receives its own methods
			// with the same actual parameter/result signatures.
			p,err:=s.tuple(sig.Params());if err!=nil {return nil,err}
			r,err:=s.tuple(sig.Results());if err!=nil {return nil,err}
			same=same&&p==sig.Params()&&r==sig.Results()
			methods[i]=types.NewFunc(f.Pos(),f.Pkg(),f.Name(),types.NewSignatureType(nil,nil,nil,p,r,sig.Variadic()))
			rebuiltOrigins[methods[i]]=typedIRInterfaceMethodOrigin(s.interfaceMethodOrigins,f)
		}
		for i:=range embedded {
			v,err:=s.Type(x.EmbeddedType(i));if err!=nil {return nil,err}
			embedded[i]=v;same=same&&v==x.EmbeddedType(i)
		}
		if same {return x,nil}
		concrete:=types.NewInterfaceType(methods,embedded).Complete()
		// NewInterfaceType reorders the input method slice and sets
		// each generated receiver. Register the exact constructed
		// object pairs, not their ordinal after sorting or embedding.
		for method,origin:=range rebuiltOrigins{s.interfaceMethodOrigins[method]=origin}
		return concrete,nil
	case *types.Union:
		terms:=make([]*types.Term,x.Len())
		same:=true
		for i:=range terms {
			old:=x.Term(i)
			t,err:=s.Type(old.Type());if err!=nil {return nil,err}
			if t==old.Type() {terms[i]=old} else {terms[i]=types.NewTerm(old.Tilde(),t);same=false}
		}
		if same {return x,nil};return types.NewUnion(terms),nil
	default:return nil,fmt.Errorf("unhandled Go type %T",t)
	}
}
