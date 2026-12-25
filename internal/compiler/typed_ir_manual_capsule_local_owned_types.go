package compiler

// Explicit capsule-v5 nested private layout source proof for a single
// actual generated-local opaque resource. A private TypeSpec may be
// retained as original checked source metadata without becoming an
// independent generated type. Other original functions mentioning
// that type are recorded as checked source candidates: they are not
// called "dead" until the actual complete graph and all retained
// source/IR observers independently prove that they are unentered.
// No package-wide body, provider, effect or startup grant follows.

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
)

type typedIRManualCapsuleLocalOwnedTypeUse struct{
	node ast.Node
	object types.Object
	expression types.Type
	start,end int
	digest string
}
type typedIRManualCapsuleLocalOwnedDormantBody struct{
	origin *types.Func
	decl *ast.FuncDecl
	file *ast.File
	id,goFile,goSHA,declSHA,bodySHA string
	start,end,bodyStart,bodyEnd int
	uses []typedIRManualCapsuleLocalOwnedTypeUse
}
type typedIRManualCapsuleLocalOwnedTypes struct{
	compiler *Compiler
	disposition *typedIRDependencyCapsuleLocalDisposition
	source *typedIRManualLocalResourceSource
	layout *typedIRManualOrdinaryOwnedTypes
	candidates []*typedIRManualCapsuleLocalOwnedDormantBody
	byOrigin map[*types.Func]*typedIRManualCapsuleLocalOwnedDormantBody
	verifiedProgram *IRProgram
	verifiedBindings *typedIRInstanceBindings
	verifiedPlanner *typedIRInterfacePlanner
	verifiedUse *typedIRManualLocalResourceUseProof
	verifiedDual *typedIRManualDualResourceUseProof
}

// Use actual nominal source owner/method-set identity to label these
// source regions. A label does not classify its original behavior or
// authorize entering/excluding a newly demanded callable.
func typedIRManualCapsuleLocalDormantID(pkg *Package,fn *types.Func)(string,bool){
	if pkg==nil||pkg.Type==nil||fn==nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type{return "",false}
	sig,_:=fn.Type().(*types.Signature)
	if sig==nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return "",false}
	if sig.Recv()==nil{
		if fn.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(fn.Name())!=fn{return "",false}
		return "go.func/v1:"+pkg.ImportPath+"#"+fn.Name(),true
	}
	t:=types.Unalias(sig.Recv().Type())
	if ptr,ok:=t.(*types.Pointer);ok{t=types.Unalias(ptr.Elem())}
	named,_:=t.(*types.Named)
	if named==nil||named.Origin()!=named||named.Obj()==nil||named.Obj().Pkg()!=pkg.Type||
		named.Obj().Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(named.Obj().Name())!=named.Obj(){
		return "",false
	}
	sel:=types.NewMethodSet(sig.Recv().Type()).Lookup(pkg.Type,fn.Name())
	if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=fn||len(sel.Index())!=1||
		!types.Identical(sel.Recv(),sig.Recv().Type()){return "",false}
	return "go.method/v1:"+pkg.ImportPath+"#"+named.Obj().Name()+"."+fn.Name(),true
}

func prepareTypedIRManualCapsuleLocalOwnedTypesSource(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	source *typedIRManualLocalResourceSource,rows []typedIRManualOrdinaryOwnedTypeSpec)(
	*typedIRManualCapsuleLocalOwnedTypes,error){
	fail:=func()(*typedIRManualCapsuleLocalOwnedTypes,error){return nil,fmt.Errorf("different actual explicit capsule local private layout source")}
	if c==nil||d==nil||d.compiler!=c||source==nil||source.compiler!=c||source.disposition!=d||
		source.ordinaryInput!=nil||source.owner==nil||source.owner.Type==nil||d.checked(source.spec.Package)!=source.owner||
		!d.generated(source.owner)||rows==nil||!reflect.DeepEqual(source.spec.OwnedTypes,rows){
		return fail()
	}
	if err:=d.revalidate();err!=nil{return nil,err}
	// The canonical source binder already captured the whole actual
	// selected owner. Rejoin that exact checked source file identity,
	// not a second source checker or an inferred host library layout.
	return typedIRManualCapsuleLocalOwnedTypesCheckedSource(c,d,source,rows,source.files)
}

// Pure source candidate census, independent of any grant. The outer
// actual capsule binder authenticates d and exact explicit rows.
func typedIRManualCapsuleLocalOwnedTypesCheckedSource(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	source *typedIRManualLocalResourceSource,rows []typedIRManualOrdinaryOwnedTypeSpec,
	files map[*ast.File]typedIRManualResourceSourceFile)(*typedIRManualCapsuleLocalOwnedTypes,error){
	fail:=func(reason string)(*typedIRManualCapsuleLocalOwnedTypes,error){
		return nil,fmt.Errorf("unproved actual capsule local private layout source: %s",reason)
	}
	layout,err:=typedIRManualLocalResourceOwnedTypesCheckedSource(c,nil,source,rows,files,false)
	if err!=nil{return nil,err}
	r:=&typedIRManualCapsuleLocalOwnedTypes{compiler:c,disposition:d,source:source,layout:layout,
		candidates:[]*typedIRManualCapsuleLocalOwnedDormantBody{},
		byOrigin:map[*types.Func]*typedIRManualCapsuleLocalOwnedDormantBody{}}
	except:=map[ast.Node]bool{source.typeSpec:true}
	for _,row:=range layout.rows{except[row.node]=true}
	for _,m:=range source.members{except[m.Decl]=true}
	for _,m:=range source.ownedBodies{except[m.Decl]=true}
	pkg:=source.owner
	info:=pkg.Info
	ordered:=append([]*ast.File(nil),pkg.Files...)
	sort.Slice(ordered,func(i,j int)bool{return files[ordered[i]].Path<files[ordered[j]].Path})
	containsCache:=map[types.Type]bool{}
	contains:=func(t types.Type)bool{
		if got,ok:=containsCache[t];ok{return got}
		got:=layout.contains(t);containsCache[t]=got;return got
	}
	seenID:=map[string]bool{}
	for _,file:=range ordered{
		row,ok:=files[file]
		if file==nil||!ok||row.Source==nil{return fail("complete actual original owner source")}
		for _,node:=range file.Decls{
			decl,isFunc:=node.(*ast.FuncDecl)
			if !isFunc{
				// No unrelated type/var/constant/init metadata may be
				// silently classified as an opaque private layout.
				if err:=layout.scan(pkg,node,except);err!=nil{return nil,err}
				continue
			}
			if except[decl]{continue}
			uses:=[]typedIRManualCapsuleLocalOwnedTypeUse{}
			var problem error
			ast.Inspect(decl,func(n ast.Node)bool{
				if n==nil||problem!=nil{return false}
				var obj types.Object
				var exprType types.Type
				if id,ok:=n.(*ast.Ident);ok{
					if x:=info.ObjectOf(id);x!=nil&&contains(x.Type()){obj=x}
				}
				if x,ok:=n.(ast.Expr);ok{
					if tv,ok:=info.Types[x];ok&&contains(tv.Type){exprType=tv.Type}
				}
				if obj==nil&&exprType==nil{return true}
				start,end,digest,err:=typedIRManualResourceRegion(c,file,row.Source,n)
				if err!=nil{problem=err;return false}
				uses=append(uses,typedIRManualCapsuleLocalOwnedTypeUse{n,obj,exprType,start,end,digest})
				return true
			})
			if problem!=nil{return nil,problem}
			if len(uses)==0{continue}
			if decl.Name==nil||decl.Body==nil{return fail("bodyless/foreign original layout observer")}
			origin,_:=info.Defs[decl.Name].(*types.Func)
			id,ok:=typedIRManualCapsuleLocalDormantID(pkg,origin)
			if !ok||source.members[origin]!=nil||source.ownedBodies[origin]!=nil||
				source.callbacks[origin]!=nil||r.byOrigin[origin]!=nil||seenID[id]{
				return fail("noncanonical, generated callback or duplicate original layout observer")
			}
			start,end,declSHA,err:=typedIRManualResourceRegion(c,file,row.Source,decl)
			if err!=nil{return nil,err}
			bs,be,bodySHA,err:=typedIRManualResourceRegion(c,file,row.Source,decl.Body)
			if err!=nil{return nil,err}
			for _,u:=range uses{
				if u.start<start||u.end>end||u.end<=u.start{return fail("private source use outside its actual original declaration")}
			}
			candidate:=&typedIRManualCapsuleLocalOwnedDormantBody{origin:origin,decl:decl,file:file,id:id,
				goFile:row.Path,goSHA:typedIRManualDigest(row.Source),declSHA:declSHA,bodySHA:bodySHA,
				start:start,end:end,bodyStart:bs,bodyEnd:be,uses:uses}
			r.candidates=append(r.candidates,candidate);r.byOrigin[origin]=candidate;seenID[id]=true
		}
	}
	return r,nil
}

func(r *typedIRManualCapsuleLocalOwnedTypes) sameSource(now *typedIRManualCapsuleLocalOwnedTypes)bool{
	if r==nil||now==nil{return r==now}
	return r.compiler==now.compiler&&r.disposition==now.disposition&&
		r.source!=nil&&now.source!=nil&&r.source.owner==now.source.owner&&r.source.named==now.source.named&&
		r.layout!=nil&&now.layout!=nil&&reflect.DeepEqual(r.layout.specs,now.layout.specs)&&
		reflect.DeepEqual(r.layout.rows,now.layout.rows)&&reflect.DeepEqual(r.layout.types,now.layout.types)&&
		reflect.DeepEqual(r.layout.nodes,now.layout.nodes)&&reflect.DeepEqual(r.candidates,now.candidates)&&
		reflect.DeepEqual(r.byOrigin,now.byOrigin)
}

// Only exact explicitly bound TypeSpec metadata may be skipped in
// the early registry pass. No dormant-body candidate authorizes
// skipping a graph instance or selected source observer.
func(s *typedIRManualLocalResourceSource) ownedTypeSpec(node *ast.TypeSpec)bool{
	return s!=nil&&s.capsuleOwnedTypes!=nil&&s.capsuleOwnedTypes.source==s&&s.capsuleOwnedTypes.ownedTypeSpec(node)
}
func(r *typedIRManualCapsuleLocalOwnedTypes) ownedTypeSpec(node *ast.TypeSpec)bool{
	return r!=nil&&r.layout!=nil&&r.layout.ownedTypeSpec(node)
}
func(r *typedIRManualCapsuleLocalOwnedTypes) containsNode(node ast.Node)bool{
	return r!=nil&&r.layout!=nil&&r.layout.containsNode(node)
}

func(r *typedIRManualCapsuleLocalOwnedTypes) verifyProgram(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
	local *typedIRManualLocalResourceUseProof,dual *typedIRManualDualResourceUseProof)error{
	fail:=func(reason string)error{return fmt.Errorf("capsule owned private resource layout has an independent actual retained observer: %s",reason)}
	if r==nil||r.source==nil||r.layout==nil||r.source.capsuleOwnedTypes!=r||r.source.ordinaryInput!=nil||
		p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||p.Compiler!=r.compiler||
		p.localSourceDisposition!=r.disposition||p.dependencyCapsuleInput==nil||
		p.dependencyCapsuleInput.plan==nil||!p.dependencyCapsuleInput.plan.localV5()||
		p.manualOrdinaryResources!=nil||p.manualLocalResourceSource!=r.source||!r.source.matchesProgram(p)||
		p.manualLocalResourcePlan==nil||p.manualLocalResourcePlan.source!=r.source||
		local==nil||local.program!=p||local.bindings!=b||local.planner!=q||local.source!=r.source||
		p.manualLocalResourcePlan.use!=local||dual==nil||dual.program!=p||dual.bindings!=b||
		dual.planner!=q||dual.local!=local||p.manualLocalResourcePlan.dual!=dual{
		return fail("actual complete capsule-v5 local source/use/dual owner")
	}
	// The existing exact dual revalidation independently revalidates
	// the same local use (and its original source candidate roster)
	// and the separate readonly outer owner. Do not replace either
	// theorem with a private TypeSpec count.
	if err:=dual.revalidate();err!=nil{return err}
	if r.verifiedProgram!=nil&&(r.verifiedProgram!=p||r.verifiedBindings!=b||r.verifiedPlanner!=q||
		r.verifiedUse!=local||r.verifiedDual!=dual){return fail("different actual final local resource proof")}
	// The common exact private-layout fence checks every actual
	// retained Go type/symbol/instance/ref, interface registry and
	// original reached body/initializer. It never exempts a package.
	if err:=r.layout.verifyRetainedProgram(p,b,q);err!=nil{return err}
	if err:=r.verifyDormantOriginalObservers(p,b,q);err!=nil{return err}
	r.verifiedProgram,r.verifiedBindings,r.verifiedPlanner=p,b,q
	r.verifiedUse,r.verifiedDual=local,dual
	return nil
}


// Reusable pure actual original declaration/graph fence. The capsule
// caller separately checks the selected local/dual resource authority
// and the complete private type registry before this no-entry proof.
// Ordinary checked/lowered source can exercise this exact graph
// boundary without fabricating any resource shell or grant.
func(r *typedIRManualCapsuleLocalOwnedTypes) verifyDormantOriginalObservers(p *IRProgram,b *typedIRInstanceBindings,
	q *typedIRInterfacePlanner)error{
	fail:=func(reason string)error{return fmt.Errorf("capsule owned private resource layout has an independent actual retained observer: %s",reason)}
	if r==nil||r.source==nil||r.compiler==nil||p==nil||p.Compiler!=r.compiler||
		r.source.owner==nil||r.source.owner.Type==nil||p.packageIDs[r.source.owner.Type]==0||
		p.SourcePackage(p.packageIDs[r.source.owner.Type])!=r.source.owner||
		b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending{return fail("actual completed checked source graph")}
	for _,sym:=range p.Symbols[1:]{
		if fn,ok:=sym.Object.(*types.Func);ok&&r.byOrigin[fn.Origin()]!=nil{
			return fail("original candidate observer has independent actual symbol")
		}
	}
	for _,inst:=range b.Graph.instances{
		if inst==nil{continue}
		if inst.Origin!=nil&&r.byOrigin[inst.Origin.Origin()]!=nil{
			return fail("original candidate observer has entered actual instance")
		}
		for _,candidate:=range r.candidates{
			if inst.Decl==candidate.decl{return fail("original candidate declaration appears in actual instance")}
		}
	}
	for _,refs:=range b.Graph.refs{for _,ref:=range refs{
		if ref.Origin!=nil&&r.byOrigin[ref.Origin.Origin()]!=nil{
			return fail("original candidate observer has actual callable reference")
		}
	}}
	for sel:=range q.methodSymbols{
		if sel==nil{return fail("actual selected method source missing")}
		if fn,ok:=sel.Obj().(*types.Func);ok&&r.byOrigin[fn.Origin()]!=nil{
			return fail("original candidate observer selected by actual dynamic method")
		}
	}
	for _,d:=range q.dynamic{
		if d==nil{return fail("actual dynamic source missing")}
		if !q.boxed[d.ID]&&q.fmtNestedMethods[d.ID]==0{continue}
		for _,m:=range d.Methods{
			if m.Method!=nil&&r.byOrigin[m.Method.Origin()]!=nil&&
				(q.boxed[d.ID]||q.fmtNestedMethods[d.ID]==m.ID){
				return fail("original candidate observer materialized in actual boxed/formatter family")
			}
		}
	}
	// Even a retained lexical frame originating inside the actual
	// candidate declaration is an entry. Do not infer nil Origin
	// means a harmless lexical closure or independent generated body.
	for _,f:=range p.Functions{
		if f==nil{return fail("actual retained function missing")}
		if f.Body==nil{continue}
		span:=p.SpanNode(f.Body)
		for _,candidate:=range r.candidates{
			file:=p.fileIDs[candidate.file]
			if file==0{return fail("actual original candidate physical source missing")}
			if f.Decl==candidate.decl||
				(span.File==file&&span.Start>=candidate.start&&span.End<=candidate.end&&span.End>span.Start){
				return fail("original candidate declaration/lexical body actually retained")
			}
		}
	}
	return nil
}

// Report original exact physical TypeSpec and every actual dormant
// declaration and its typed-use spans only after the same completed
// checked no-independent-observer theorem. A source-only candidate
// census never emits these affirmative flags.
func(r *typedIRManualCapsuleLocalOwnedTypes) receipt()(any,error){
	if r==nil||r.verifiedProgram==nil||r.verifiedBindings==nil||r.verifiedPlanner==nil||
		r.verifiedUse==nil||r.verifiedDual==nil{return nil,fmt.Errorf("missing actual verified capsule local private layout proof")}
	if err:=r.verifyProgram(r.verifiedProgram,r.verifiedBindings,r.verifiedPlanner,r.verifiedUse,r.verifiedDual);err!=nil{
		return nil,err
	}
	type tr struct{
		Type string `json:"type"`
		GoFile string `json:"go_file"`
		GoSHA256 string `json:"go_sha256"`
		TypeSHA256 string `json:"type_sha256"`
		GoSpan IRSpan `json:"go_span"`
		NoIndependentObserver bool `json:"no_independent_observer"`
	}
	type ur struct{
		GoSpan IRSpan `json:"go_span"`
		SHA256 string `json:"sha256"`
		CheckedObject bool `json:"checked_object"`
		CheckedExpression bool `json:"checked_expression"`
	}
	type dr struct{
		ID string `json:"id"`
		GoFile string `json:"go_file"`
		GoSHA256 string `json:"go_sha256"`
		DeclarationSHA256 string `json:"declaration_sha256"`
		BodySHA256 string `json:"body_sha256"`
		GoSpan IRSpan `json:"go_span"`
		BodySpan IRSpan `json:"body_span"`
		TypeUses []ur `json:"type_uses"`
		Unentered bool `json:"unentered"`
	}
	p:=r.verifiedProgram
	typesRows:=[]tr{}
	for _,row:=range r.layout.rows{
		span:=p.SpanNode(row.node)
		if span.File!=p.fileIDs[row.file]||span.File==0||span.Start!=row.start||span.End!=row.end{
			return nil,fmt.Errorf("different actual capsule owned TypeSpec source span")
		}
		typesRows=append(typesRows,tr{row.spec.Type,row.spec.GoFile,row.spec.GoSHA256,row.spec.TypeSHA256,span,true})
	}
	bodies:=[]dr{}
	for _,row:=range r.candidates{
		span,body:=p.SpanNode(row.decl),p.SpanNode(row.decl.Body)
		file:=p.fileIDs[row.file]
		if file==0||span.File!=file||body.File!=file||span.Start!=row.start||span.End!=row.end||
			body.Start!=row.bodyStart||body.End!=row.bodyEnd{
			return nil,fmt.Errorf("different actual capsule unentered original source region")
		}
		uses:=[]ur{}
		for _,u:=range row.uses{
			at:=p.SpanNode(u.node)
			if at.File!=file||at.Start!=u.start||at.End!=u.end{return nil,fmt.Errorf("different actual capsule unentered original type-use span")}
			uses=append(uses,ur{at,u.digest,u.object!=nil,u.expression!=nil})
		}
		bodies=append(bodies,dr{row.id,row.goFile,row.goSHA,row.declSHA,row.bodySHA,span,body,uses,true})
	}
	return struct{
		Schema string `json:"schema"`
		OwnedTypes []tr `json:"owned_types"`
		UnenteredOriginalObservers []dr `json:"unentered_original_observers"`
	}{"go2rust-capsule-local-owned-types/v1",typesRows,bodies},nil
}
