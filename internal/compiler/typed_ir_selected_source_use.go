package compiler

// A selected unentered assembly file is not a provider. Its original
// checked bodyless declarations remain in the source graph, but no
// concrete callable, retained source use, or dynamic method may cross
// that boundary. This final check independently rejoins the original
// source and the actual finished demand graph. The pre-graph source
// disposition and early graph refusal are additional required checks.
import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
)

type typedIRSelectedSourceBodylessUseRow struct {
	ID string `json:"id"`
	Package string `json:"package"`
	GoFile string `json:"go_file"`
	DeclarationStart int `json:"declaration_start"`
	DeclarationEnd int `json:"declaration_end"`
	DeclarationSHA256 string `json:"declaration_sha256"`
}
type typedIRSelectedSourceAdaptedBodylessUseRow struct {
	typedIRSelectedSourceBodylessUseRow
	ManualAdapter int `json:"manual_adapter"`
	Instance IRInstanceID `json:"instance"`
	Symbol IRSymbolID `json:"symbol"`
}
type typedIRSelectedSourceInitUseRow struct {
	Ordinal int `json:"ordinal"`
	GoFile string `json:"go_file"`
	Start int `json:"start"`
	End int `json:"end"`
	RHSSHA256 string `json:"rhs_sha256"`
	LHS []string `json:"lhs"`
	Disposition string `json:"disposition,omitempty"`
	OmittedID string `json:"omitted_id,omitempty"`
}
type typedIRSelectedSourceExplicitInitUseRow struct {
	GoFile string `json:"go_file"`
	Start int `json:"start"`
	End int `json:"end"`
	DeclarationSHA256 string `json:"declaration_sha256"`
}
type typedIRSelectedSourcePackageUseRow struct {
	Package string `json:"package"`
	Globals []string `json:"globals"`
	OmittedGlobals []string `json:"omitted_globals,omitempty"`
	Initializers []typedIRSelectedSourceInitUseRow `json:"initializers"`
	ExplicitInits []typedIRSelectedSourceExplicitInitUseRow `json:"explicit_inits"`
	InitOwnerInstance IRInstanceID `json:"init_owner_instance"`
	InitOwnerSymbol IRSymbolID `json:"init_owner_symbol"`
}
type typedIRSelectedSourceUseReceipt struct {
	ManifestSHA256 string `json:"manifest_sha256"`
	PrivateInitializerPartitionSHA256 string `json:"private_initializer_partition_sha256,omitempty"`
	UnenteredBodyless []typedIRSelectedSourceBodylessUseRow `json:"unentered_bodyless"`
	AdaptedBodyless []typedIRSelectedSourceAdaptedBodylessUseRow `json:"adapted_bodyless,omitempty"`
	UnenteredUnsafe []typedIRManualOmissionEntry `json:"unentered_unsafe,omitempty"`
	CheckedInstances int `json:"checked_instances"`
	CheckedCallableReferences int `json:"checked_callable_references"`
	CheckedSymbols int `json:"checked_symbols"`
	CheckedFunctions int `json:"checked_functions"`
	CheckedDynamicTypes int `json:"checked_dynamic_types"`
	Packages []typedIRSelectedSourcePackageUseRow `json:"packages"`
}
type typedIRSelectedSourceUseProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	source *typedIRSelectedSourceDispositions
	archive *typedIRArchivedResourceForeign // explicit archived resource v2 unentered foreign source only
	partition *typedIRSelectedPrivateInitializerPartition // nil ordinary full-source mode
	checked typedIRSelectedSourceUseReceipt
}

// Physical spans must belong to the actual checked package/file, not
// a path guessed from a symbol name or a clamped token position.
func typedIRSelectedSourceUseRegion(p *IRProgram, pkg *Package, n ast.Node) (IRFile, IRSpan, string, error) {
	fail:=func()(IRFile,IRSpan,string,error){return IRFile{},IRSpan{},"",fmt.Errorf("different actual selected-source physical use region")}
	if p==nil||p.Compiler==nil||p.Compiler.fs==nil||pkg==nil||pkg.Type==nil||n==nil||
		!n.Pos().IsValid()||!n.End().IsValid(){return fail()}
	tf:=p.Compiler.fs.File(n.Pos())
	if tf==nil||tf!=p.Compiler.fs.File(n.End()){return fail()}
	var file IRFile
	for j:=1;j<len(p.Files);j++{
		candidate:=p.Files[j]
		if candidate.AST==nil{return fail()}
		if p.Compiler.fs.File(candidate.AST.Pos())!=tf{continue}
		if file.ID!=0||candidate.ID!=IRFileID(j){return fail()}
		file=candidate
	}
	span:=IRSpan{File:file.ID,Start:int(n.Pos())-tf.Base(),End:int(n.End())-tf.Base()}
	if span.File==0{return fail()}
	if file.ID!=span.File||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=file.ID||
		p.SourcePackage(file.Package)!=pkg||tf==nil||tf!=p.Compiler.fs.File(n.End())||
		tf!=p.Compiler.fs.File(file.AST.Pos())||tf.Size()!=len(file.Source)||
		span.Start!=int(n.Pos())-tf.Base()||span.End!=int(n.End())-tf.Base()||
		span.Start<0||span.End<=span.Start||span.End>len(file.Source){return fail()}
	return file,span,typedIRManualDigest(file.Source[span.Start:span.End]),nil
}

func prepareTypedIRSelectedSourceUse(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRSelectedSourceUseProof,error){
	if p==nil{return nil,fmt.Errorf("missing actual selected-source program")}
	if p.privateInitializerPartition!=nil||p.selectedSourceDispositions!=nil&&p.dependencyCapsuleInput!=nil{
		return nil,fmt.Errorf("selected capsule source partition requires completed subset use proof")
	}
	if p.selectedSourceDispositions==nil{return nil,nil}
	r:=&typedIRSelectedSourceUseProof{program:p,bindings:b,planner:q,source:p.selectedSourceDispositions}
	checked,err:=r.collect()
	if err!=nil{return nil,err}
	r.checked=checked
	return r,nil
}

// Visit the original checked source objects in exactly the order used
// by the final selected-source observer. This is only a source-use
// walk, not authority to omit storage or bypass the full graph proof.
func typedIRSelectedVisitSourceObjects(info *types.Info,n ast.Node,visit func(types.Object,ast.Node)error)error{
	if info==nil||n==nil||visit==nil{return fmt.Errorf("missing actual selected-source checked object visitor")}
	var rejected error
	ast.Inspect(n,func(node ast.Node)bool{
		if rejected!=nil{return false}
		switch x:=node.(type){
		case *ast.Ident:
			rejected=visit(info.Uses[x],x)
		case *ast.SelectorExpr:
			if sel:=info.Selections[x];sel!=nil{
				rejected=visit(sel.Obj(),x.Sel)
			}
		}
		return rejected==nil
	})
	return rejected
}

// The v2 archive-resource proof also inspects source that the hand replacement
// removed from demand expansion. A concrete call or callable reference in such
// a body can enter a private helper (including one in another selected package)
// that the actual instance graph never expands. Traverse only exact checked
// source declarations, without creating demand roots. When dispatch or source
// ownership is unknown, no original-source no-entry proof is available.
func typedIRSelectedSourceV2ReplacedClosure(g *typedIRInstanceGraph, pkg *Package, root *ast.FuncDecl, origin *types.Func, sourceUses func(*Package,ast.Node)error)error{
	fail:=func(n ast.Node)error{
		if n==nil{return fmt.Errorf("unproved v2 replaced-source callable closure")}
		return fmt.Errorf("unproved v2 replaced-source callable closure at checked source position %d",n.Pos())
	}
	if g==nil||pkg==nil||root==nil||origin==nil||sourceUses==nil{return fail(nil)}
	type work struct{p *Package;d *ast.FuncDecl;fn *types.Func}
	queue:=[]work{{pkg,root,origin}}
	seen:=map[*types.Func]bool{origin:true}
	for i:=0;i<len(queue);i++{
		x:=queue[i]
		if x.p==nil||x.p.Type==nil||x.p.Info==nil||x.d==nil||x.d.Body==nil||x.d.Name==nil||
			x.fn==nil||x.fn.Origin()!=x.fn||x.fn.Pkg()!=x.p.Type||x.p.Info.Defs[x.d.Name]!=x.fn||
			g.packages[x.p.Type]!=x.p{return fail(nil)}
		decl,ok:=g.decls[x.fn]
		if !ok||decl.p!=x.p||decl.decl!=x.d{return fail(x.d)}
		// Rejoin the physical checked source and run the existing selected-bodyless
		// and private-global refusal before adding any proof-only source edges.
		if err:=sourceUses(x.p,x.d.Body);err!=nil{return err}
		var invalid error
		ast.Inspect(x.d.Body,func(n ast.Node)bool{
			if invalid!=nil{return false}
			switch expr:=n.(type){
			case *ast.CallExpr:
				if !typedIRSelectedSourceV2DirectSourceCall(x.p.Info,expr){invalid=fail(expr)}
			case *ast.RangeStmt:
				// Range over a function invokes a callable without a CallExpr.
				// This additional source proof has no iterator callback dispatch.
				typ:=x.p.Info.TypeOf(expr.X)
				if typ==nil{invalid=fail(expr);break}
				if _,ok:=typ.Underlying().(*types.Signature);ok{invalid=fail(expr)}
				if _,ok:=typ.(*types.TypeParam);ok{invalid=fail(expr)}
			}
			return invalid==nil
		})
		if invalid!=nil{return invalid}
		if err:=typedIRSelectedVisitSourceObjects(x.p.Info,x.d.Body,func(obj types.Object,n ast.Node)error{
			fn,ok:=obj.(*types.Func)
			if !ok{return nil}
			fn=fn.Origin()
			if fn==nil{return fail(n)}
			if seen[fn]{return nil}
			target,ok:=g.decls[fn]
			if !ok||target.p==nil||target.decl==nil||target.decl.Body==nil{return fail(n)}
			seen[fn]=true
			queue=append(queue,work{target.p,target.decl,fn})
			return nil
		});err!=nil{return err}
	}
	return nil
}

// Conversions and actual universe builtins do not invoke a callable's source.
// All other calls require a statically checked concrete function or method.
// In particular a variable/field of function type, interface dispatch, generic
// call instantiation, or immediate function literal is not a v2 proof edge.
func typedIRSelectedSourceV2DirectSourceCall(info *types.Info,call *ast.CallExpr)bool{
	if info==nil||call==nil||call.Fun==nil{return false}
	if tv,ok:=info.Types[call.Fun];ok&&tv.IsType(){return true}
	var e ast.Expr=call.Fun
	for{
		p,ok:=e.(*ast.ParenExpr)
		if !ok{break}
		e=p.X
	}
	var obj types.Object
	switch f:=e.(type){
	case *ast.Ident:
		obj=info.Uses[f]
	case *ast.SelectorExpr:
		if sel:=info.Selections[f];sel!=nil{
			if sel.Kind()!=types.MethodVal&&sel.Kind()!=types.MethodExpr||sel.Recv()==nil{return false}
			if _,ok:=sel.Recv().Underlying().(*types.Interface);ok{return false}
			obj=sel.Obj()
		}else{obj=info.Uses[f.Sel]}
	default:return false
	}
	switch fn:=obj.(type){
	case *types.Builtin:
		if types.Universe.Lookup(fn.Name())!=fn{return false}
		if fn.Name()=="panic"{
			// Native fatal panic reporting can implicitly invoke a payload's
			// Error or String method even without a source CallExpr for it.
			// Prove this payload has no user-defined method set; keep ordinary
			// nested evaluation calls in the checked closure visitor.
			if len(call.Args)!=1||call.Ellipsis.IsValid(){return false}
			payload:=info.TypeOf(call.Args[0])
			if payload==nil{return false}
			basic,ok:=types.Unalias(payload).(*types.Basic)
			return ok&&basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)!=0
		}
		return true
	case *types.Func:
		sig,ok:=fn.Type().(*types.Signature)
		original,found:=fn.Origin().Type().(*types.Signature)
		return ok&&found&&sig!=nil&&original!=nil&&
			(sig.TypeParams()==nil||sig.TypeParams().Len()==0)&&(sig.RecvTypeParams()==nil||sig.RecvTypeParams().Len()==0)&&
			(original.TypeParams()==nil||original.TypeParams().Len()==0)&&(original.RecvTypeParams()==nil||original.RecvTypeParams().Len()==0)
	}
	return false
}

func (r *typedIRSelectedSourceUseProof) collect()(typedIRSelectedSourceUseReceipt,error){
	var out typedIRSelectedSourceUseReceipt
	fail:=func()(typedIRSelectedSourceUseReceipt,error){return typedIRSelectedSourceUseReceipt{},fmt.Errorf("different actual selected-source no-enter use proof")}
	if r==nil||r.program==nil||r.bindings==nil||r.planner==nil||(r.source==nil)==(r.archive==nil){return fail()}
	p,b,q,d:=r.program,r.bindings,r.planner,r.source
	partition:=r.partition
	g:=b.Graph
    var origins map[*types.Func]*typedIRSelectedBodylessReceipt
    var bodyless func(*Package,*ast.FuncDecl,*types.Func)bool
    var manifestSHA string
    if d!=nil{
        if p.selectedSourceDispositions!=d||d.compiler!=p.Compiler{return fail()}
        if err:=d.revalidate();err!=nil{return out,err}
        origins,bodyless,manifestSHA=d.bodylessOrigins,d.bodyless,d.manifestSHA
    }else{
        a:=r.archive
        if partition!=nil||p.selectedSourceDispositions!=nil||p.ownedV7!=nil||!typedIRManualArchivedResourcePlanAllowed(p)||p.archiveSource==nil||
            p.archiveSource.graph==nil||p.archiveSource.graph.resourceForeign!=a||a.compiler!=p.Compiler||
            p.manualOrdinaryResources==nil||!typedIRManualArchiveResourceSchema(p.manualOrdinaryResources.manifest.Schema)||
            p.manualOrdinaryResources.program!=p{return fail()}
        if err:=p.archiveSource.verify(p);err!=nil{return out,err}
        origins,bodyless,manifestSHA=a.bodylessOrigins,a.bodyless,externalSHA(p.manualOrdinaryResources.raw)
    }
	if p.privateInitializerPartition!=partition||p.Compiler==nil||
		b.Program!=p||g==nil||g.selectedSourceProgram!=p||g.expanded!=len(g.instances)||
		q.program!=p||q.inventoryPending||(q.familyBindings!=nil&&q.familyBindings!=b)||
		(q.stock!=nil&&(q.stock.program!=p||q.stock.owner!=q||q.stock.bindings!=b))||
		len(p.Packages)<2||len(p.Files)<2||len(p.Symbols)==0||len(origins)==0{return fail()}
	omittedNodes:=map[ast.Node]*typedIRSelectedPrivateInitializerReceipt{}
	omittedSpans:=map[IRFileID][]IRSpan{}
	omittedRows:=map[*types.Initializer]bool{}
	if partition!=nil{
		if !partition.matchesCompiler(p.Compiler)||len(partition.byVar)==0||len(partition.byVar)!=len(partition.byInitializer)||
			p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan!=partition.capsule{return fail()}
		if err:=partition.revalidate();err!=nil{return out,err}
		out.PrivateInitializerPartitionSHA256=partition.sourceSHA
		for init,row:=range partition.byInitializer{
			if row==nil||init==nil||row.initializer!=init||row.pkg==nil||
				!partition.omitsInitializer(row.pkg,init,row.ordinal)||!partition.omitsVar(row.pkg,row.variable)||
				g.packages[row.pkg.Type]!=row.pkg||p.packageIDs[row.pkg.Type]==0||
				row.callback==nil||init.Rhs!=row.literal{return fail()}
			_,span,sha,err:=typedIRSelectedSourceUseRegion(p,row.pkg,init.Rhs)
			if err!=nil{return out,err}
			if span.Start!=row.spec.RHSStart||span.End!=row.spec.RHSEnd||sha!=row.spec.RHSSHA256{return fail()}
			omittedSpans[span.File]=append(omittedSpans[span.File],span)
			overlap:=false
			ast.Inspect(init.Rhs,func(n ast.Node)bool{
				if n==nil{return true}
				if omittedNodes[n]!=nil{overlap=true;return false}
				omittedNodes[n]=row;return true
			})
			if overlap{return fail()}
		}
	}
	out.ManifestSHA256=manifestSHA
	out.UnenteredBodyless=make([]typedIRSelectedSourceBodylessUseRow,0,len(origins))
	out.Packages=make([]typedIRSelectedSourcePackageUseRow,0,len(p.Packages)-1)
	// In the explicit combined capsule v4 scope, the existing
	// manual unsafe omission entries are also source-only original
	// declarations, not a callable or import grant. Resolve their
	// exact checked origin before using the same original-source,
	// graph, IR, and final dynamic observer visitor below. The
	// final unsafe source scanner still independently accounts for
	// every actual original unsafe use and region.
	unsafeOrigins:=map[*types.Func]*typedIRManualUnsafeOmission{}
	if input:=p.dependencyCapsuleInput;input!=nil&&input.plan!=nil&&
		input.plan.manifest.Schema=="go2rust-dependency-capsules/v4"&&p.manualPlan!=nil{
		if p.manualPlan.program!=p||g.manualPlan!=p.manualPlan{return fail()}
		for _,entry:=range p.manualPlan.omissions{
			row,err:=typedIRManualUnsafeOmissionSource(p,g,entry)
			if err!=nil{return out,err}
			if row==nil||row.origin==nil||row.decl==nil||row.pkg==nil||
				row.origin.Origin()!=row.origin||origins[row.origin]!=nil||
				unsafeOrigins[row.origin]!=nil{return fail()}
			unsafeOrigins[row.origin]=row
			out.UnenteredUnsafe=append(out.UnenteredUnsafe,entry)
		}
	}
	adapted:=map[*types.Func]*typedIRManualDecl{}
	if m:=p.manualPlan;m!=nil&&m.bodylessOnly{
		if partition!=nil||m!=g.manualPlan||m.program!=p||!typedIRManualBodylessProfile(p)||len(m.decls)==0{return fail()}
		for _,manual:=range m.decls{
			if !m.validBodyless(manual)||m.declaration(manual.origin)!=manual||adapted[manual.origin]!=nil{return fail()}
			adapted[manual.origin]=manual
		}
	}
	bad:=func(fn *types.Func)bool{
		return fn!=nil&&(origins[fn.Origin()]!=nil&&adapted[fn.Origin()]==nil||unsafeOrigins[fn.Origin()]!=nil)
	}
	badVar:=func(v *types.Var)bool{return partition!=nil&&v!=nil&&partition.byVar[v]!=nil}
	badObject:=func(obj types.Object)bool{
		switch x:=obj.(type){
		case *types.Func:return bad(x)
		case *types.Var:return badVar(x)
		}
		return false
	}
	refuse:=func(fn *types.Func,n ast.Node)error{
		if !bad(fn){return nil}
		if row:=unsafeOrigins[fn.Origin()];row!=nil{
			id:="go.func/v1:"+row.entry.Package+"#"+row.entry.Function
			if row.entry.ReceiverType!=""{id="go.method/v1:"+row.entry.Package+"#"+row.entry.ReceiverType+"."+row.entry.Function}
			if n==nil||!n.Pos().IsValid(){return fmt.Errorf("explicit omitted unsafe function is reached: %s",id)}
			return irLowerFailure{source:p.Compiler.fs.PositionFor(n.Pos(),false),pos:n.Pos(),span:p.SpanNode(n),
				reason:"explicit omitted unsafe function is reached: "+id}
		}
		if err:=g.foreignBodylessFailure(fn,n);err!=nil{return err}
		return fmt.Errorf("different actual selected-source bodyless failure owner")
	}
	refuseObject:=func(obj types.Object,n ast.Node)error{
		switch x:=obj.(type){
		case *types.Func:return refuse(x,n)
		case *types.Var:
			if badVar(x){
				row:=partition.byVar[x]
				return irLowerFailure{source:p.Compiler.fs.PositionFor(n.Pos(),false),pos:n.Pos(),span:p.SpanNode(n),
					reason:"selected source-only private initializer is observed: "+row.id}
			}
		}
		return nil
	}
	// First join the complete opt-in bodyless roster to original
	// source declarations still retained by the actual graph.
	for origin,row:=range origins{
		if row==nil||origin==nil||origin!=origin.Origin()||row.origin!=origin||
			row.pkg==nil||row.pkg.Type!=origin.Pkg()||row.pkg.Info==nil||row.decl==nil||
			row.decl.Body!=nil||row.decl.Name==nil||row.pkg.Info.Defs[row.decl.Name]!=origin||
			row.file==nil||p.packageIDs[row.pkg.Type]==0||g.packages[row.pkg.Type]!=row.pkg||
			!bodyless(row.pkg,row.decl,origin){return fail()}
		source,ok:=g.decls[origin]
		if !ok||source.p!=row.pkg||source.decl!=row.decl{return fail()}
		file,span,sha,err:=typedIRSelectedSourceUseRegion(p,row.pkg,row.decl)
		if err!=nil{return out,err}
		if file.AST!=row.file||file.Path!=row.goFile||typedIRManualDigest(file.Source)!=row.goSHA256||
			span.Start!=row.declarationStart||span.End!=row.declarationEnd||sha!=row.declarationSHA256{return fail()}
		useRow:=typedIRSelectedSourceBodylessUseRow{ID:row.id,Package:row.pkg.Type.Path(),GoFile:file.Path,
			DeclarationStart:span.Start,DeclarationEnd:span.End,DeclarationSHA256:sha}
		if manual:=adapted[origin];manual!=nil{
			inst,ok:=g.concreteOrigin(origin,nil);symbol:=b.functions[inst];f:=p.Function(symbol)
			if !ok||len(g.byOrigin[origin])!=1||symbol==0||f==nil||f.ManualAdapter!=manual.id||
				f.Decl!=row.decl||f.Body!=nil||f.Instance!=inst||f.Symbol!=symbol||
				p.manualBodies[symbol]==nil||p.manualBodies[symbol].decl!=manual||
				g.Instance(inst)==nil||g.Instance(inst).Manual!=manual||g.Instance(inst).External{return fail()}
			if err:=verifyTypedIRManualBody(p,f);err!=nil{return out,err}
			out.AdaptedBodyless=append(out.AdaptedBodyless,typedIRSelectedSourceAdaptedBodylessUseRow{
				typedIRSelectedSourceBodylessUseRow:useRow,ManualAdapter:manual.id,Instance:inst,Symbol:symbol})
		}else{
			if len(g.byOrigin[origin])!=0{return out,refuse(origin,row.decl.Name)}
			out.UnenteredBodyless=append(out.UnenteredBodyless,useRow)
		}
	}
	sort.Slice(out.UnenteredBodyless,func(i,j int)bool{return out.UnenteredBodyless[i].ID<out.UnenteredBodyless[j].ID})
	for j:=1;j<len(out.UnenteredBodyless);j++{if out.UnenteredBodyless[j-1].ID==out.UnenteredBodyless[j].ID{return fail()}}
	if len(out.AdaptedBodyless)!=len(adapted)||len(out.AdaptedBodyless)+len(out.UnenteredBodyless)!=len(origins){return fail()}
	sort.Slice(out.AdaptedBodyless,func(i,j int)bool{return out.AdaptedBodyless[i].ID<out.AdaptedBodyless[j].ID})
	for j:=1;j<len(out.AdaptedBodyless);j++{if out.AdaptedBodyless[j-1].ID==out.AdaptedBodyless[j].ID{return fail()}}

	// Independently inspect the original source of each actual
	// reached instance, not just already-lowered direct call sites.
	// Even a replaced hand-owned body remains an original native
	// source effect; do not hide a foreign use in such a body.
	sourceUses:=func(pkg *Package,n ast.Node)error{
		if pkg==nil||pkg.Info==nil||n==nil{return fmt.Errorf("missing actual selected-source reached source")}
		if _,_,_,err:=typedIRSelectedSourceUseRegion(p,pkg,n);err!=nil{return err}
		return typedIRSelectedVisitSourceObjects(pkg.Info,n,refuseObject)
	}
	if len(g.refs)!=len(g.instances){return fail()}
	for j,x:=range g.instances{
		if x==nil||x.ID!=IRInstanceID(j+1)||g.Instance(x.ID)!=x{return fail()}
		if bad(x.Origin){
			if row:=unsafeOrigins[x.Origin.Origin()];row!=nil{return out,refuse(x.Origin,row.decl.Name)}
			return out,refuse(x.Origin,origins[x.Origin.Origin()].decl.Name)
		}
		refs,ok:=g.refs[x.ID]
		if !ok||refs==nil{return fail()}
		if x.External{
			if len(refs)!=0||x.InitOwner{return fail()}
		}else{
			if x.Package==nil||g.packages[x.Package.Type]!=x.Package||p.packageIDs[x.Package.Type]==0{return fail()}
			symbol:=b.functions[x.ID]
			f:=p.Function(symbol)
			if symbol==0||f==nil||f.Symbol!=symbol||f.Instance!=x.ID||f.Closure!=0||
				f.Package!=p.packageIDs[x.Package.Type]||f.InitOwner!=x.InitOwner||f.Decl!=x.Decl{return fail()}
			if x.InitOwner{
				if x.Origin!=nil||g.Initializer(x.Package.Type)!=x.ID||len(x.Package.Info.InitOrder)==0{return fail()}
				for ordinal,init:=range x.Package.Info.InitOrder{
					if init==nil||init.Rhs==nil{return fail()}
					if partition!=nil&&partition.byInitializer[init]!=nil{
						if omittedRows[init]||!partition.omitsInitializer(x.Package,init,ordinal){return fail()}
						omittedRows[init]=true
						continue // exact source-only inert construction; not entered
					}
					if err:=sourceUses(x.Package,init.Rhs);err!=nil{return out,err}
				}
			}else{
				if x.Decl==nil||x.Origin==nil||f.Body!=x.Decl.Body{return fail()}
				if x.Decl.Body==nil{
					if manual:=adapted[x.Origin];manual==nil||x.Manual!=manual||f.ManualAdapter!=manual.id||len(refs)!=0{return fail()}
				}else if err:=sourceUses(x.Package,x.Decl.Body);err!=nil{return out,err}
				// Only the original ordinary archive-resource v2 proof gets this
				// extra replaced-source closure. It creates no actual graph roots.
				if r.archive!=nil&&p.manualOrdinaryResources.manifest.Schema==typedIRManualArchivedResourceSchema&&
					(x.Manual!=nil||x.LocalResource!=nil)&&x.Decl.Body!=nil{
					if err:=typedIRSelectedSourceV2ReplacedClosure(g,x.Package,x.Decl,x.Origin,sourceUses);err!=nil{return out,err}
				}
			}
		}
		out.CheckedInstances++
		// The per-instance reference table already includes the
		// actual nested closure/range frame and specialized calls.
		exprs:=make([]ast.Expr,0,len(refs))
		for e:=range refs{if e==nil||omittedNodes[e]!=nil{return fail()};exprs=append(exprs,e)}
		for lit:=range g.closureIDs[x.ID]{if omittedNodes[lit]!=nil{return fail()}}
		for rng:=range g.rangeIDs[x.ID]{if omittedNodes[rng]!=nil{return fail()}}
		sort.Slice(exprs,func(i,j int)bool{
			if exprs[i].Pos()!=exprs[j].Pos(){return exprs[i].Pos()<exprs[j].Pos()}
			if exprs[i].End()!=exprs[j].End(){return exprs[i].End()<exprs[j].End()}
			return fmt.Sprintf("%T",exprs[i])<fmt.Sprintf("%T",exprs[j])
		})
		for _,e:=range exprs{
			ref:=refs[e]
			if err:=refuse(ref.Origin,e);err!=nil{return out,err}
			if ref.Selection!=nil{
				fn,_:=ref.Selection.Obj().(*types.Func)
				if err:=refuse(fn,e);err!=nil{return out,err}
			}
			if ref.Instance!=0{
				target:=g.Instance(ref.Instance)
				if target==nil{return fail()}
				if err:=refuse(target.Origin,e);err!=nil{return out,err}
			}
			if ref.Closure!=0&&g.Closure(ref.Closure)==nil{return fail()}
			out.CheckedCallableReferences++
		}
	}
	if partition!=nil&&len(omittedRows)!=len(partition.byInitializer){return fail()}
	for j,c:=range g.closures{
		if c==nil||c.ID!=IRClosureID(j+1)||g.Closure(c.ID)!=c||c.Package==nil||
			(c.Literal==nil)==(c.Range==nil)||omittedNodes[c.Literal]!=nil||omittedNodes[c.Range]!=nil{return fail()}
		x:=g.Instance(c.Instance);symbol:=b.closures[c.ID];f:=p.Function(symbol)
		if x==nil||x.External||x.Package!=c.Package||symbol==0||f==nil||f.Symbol!=symbol||
			f.Instance!=c.Instance||f.Closure!=c.ID||f.Package!=p.packageIDs[c.Package.Type]{return fail()}
		if c.Literal!=nil&&f.Body!=c.Literal.Body||c.Range!=nil&&f.Body!=c.Range.Body{return fail()}
	}
	// Preserve the complete original InitOrder and explicit init
	// bodies. Ordinary mode requires every global storage row; only
	// the separate exact source partition may omit a private inert
	// singleton. All remaining storage and original row order remain.
	if len(p.InitPackages)!=len(p.Packages)-1||len(g.order)!=len(p.InitPackages){return fail()}
	seenPackages:=map[IRPackageID]bool{}
	seenPartitionOwners:=map[*typedIRSelectedPrivateInitializerOwner]bool{}
	for j,id:=range p.InitPackages{
		if id==0||int(id)>=len(p.Packages)||seenPackages[id]{return fail()}
		seenPackages[id]=true
		pack:=p.Packages[id]
		pkg:=pack.Source
		if pack.ID!=id||pkg==nil||pkg.Type==nil||pkg.Info==nil||p.packageIDs[pkg.Type]!=id||
			g.order[j]!=pkg||g.packages[pkg.Type]!=pkg||len(pack.Files)!=len(pkg.Files)||
			len(pack.InitOrder)!=len(pkg.Info.InitOrder){return fail()}
		row:=typedIRSelectedSourcePackageUseRow{Package:pkg.Type.Path(),Globals:[]string{},
			Initializers:[]typedIRSelectedSourceInitUseRow{},ExplicitInits:[]typedIRSelectedSourceExplicitInitUseRow{}}
		globalObjects:=map[*types.Var]bool{}
		var partOwner *typedIRSelectedPrivateInitializerOwner
		partGlobals:=map[*types.Var]*typedIRSelectedPrivateGlobalRow{}
		partInits:=map[*types.Func]*typedIRSelectedPrivateExplicitInit{}
		if partition!=nil{
			partOwner=partition.owners[pkg.ImportPath]
			if partOwner!=nil{
				if seenPartitionOwners[partOwner]||partOwner.pkg!=pkg||partOwner.info!=pkg.Info||
					partOwner.checked!=pkg.Type||len(partOwner.initializers)!=len(pkg.Info.InitOrder){return fail()}
				seenPartitionOwners[partOwner]=true
				for k:=range partOwner.globals{
					g:=&partOwner.globals[k]
					if g.variable==nil||partGlobals[g.variable]!=nil{return fail()}
					partGlobals[g.variable]=g
				}
				for k:=range partOwner.explicitInits{
					x:=&partOwner.explicitInits[k]
					if x.origin==nil||partInits[x.origin]!=nil{return fail()}
					partInits[x.origin]=x
				}
			}
		}
		gidx,iidx:=0,0
		for k,fid:=range pack.Files{
			if fid==0||int(fid)>=len(p.Files){return fail()}
			file:=p.Files[fid]
			if file.ID!=fid||file.Package!=id||file.AST!=pkg.Files[k]||p.fileIDs[file.AST]!=fid{return fail()}
			for _,raw:=range file.AST.Decls{
				switch decl:=raw.(type){
				case *ast.GenDecl:
					for _,spec:=range decl.Specs{
						value,ok:=spec.(*ast.ValueSpec);if !ok{continue}
						for _,name:=range value.Names{
							v,ok:=pkg.Info.Defs[name].(*types.Var);if !ok{continue}
							if v.Pkg()!=pkg.Type||globalObjects[v]{return fail()}
							globalObjects[v]=true
							if partOwner!=nil{
								g:=partGlobals[v]
								if g==nil||g.variable!=v||g.name!=name||g.valueSpec!=value||g.file!=file.AST{return fail()}
								if badVar(v){
									if g.receipt.Disposition!=typedIRSelectedPrivateInitializerDisposition||!partition.omitsVar(pkg,v)||
										p.symbolIDs[v]!=0{return fail()}
									row.OmittedGlobals=append(row.OmittedGlobals,v.Name())
									delete(partGlobals,v)
									continue
								}
								if g.receipt.Disposition!=typedIRSelectedPrivateInitializerRepresented{return fail()}
								delete(partGlobals,v)
							}else if badVar(v){return fail()}
							if gidx>=len(pack.Globals){return fail()}
							symbol:=pack.Globals[gidx]
							if symbol==0||int(symbol)>=len(p.Symbols)||p.symbolIDs[v]!=symbol||
								p.Symbols[symbol].Object!=v||p.Symbols[symbol].Kind!=IRSymbolVar||
								p.Symbols[symbol].Package!=id{return fail()}
							gidx++;row.Globals=append(row.Globals,v.Name())
						}
					}
				case *ast.FuncDecl:
					origin,_:=pkg.Info.Defs[decl.Name].(*types.Func)
					if decl.Body==nil{
						if origin==nil||!bodyless(pkg,decl,origin){return fail()}
						continue
					}
					if decl.Recv!=nil||decl.Name.Name!="init"{continue}
					if origin==nil||iidx>=len(pack.InitFuncs){return fail()}
					if partOwner!=nil{
						x:=partInits[origin]
						if x==nil||x.decl!=decl||x.file!=file.AST{return fail()}
						delete(partInits,origin)
					}
					inst,ok:=g.concreteOrigin(origin,nil)
					symbol:=pack.InitFuncs[iidx]
					f:=p.Function(symbol)
					if !ok||b.functions[inst]!=symbol||f==nil||f.Instance!=inst||f.Package!=id||
						f.Decl!=decl||f.Body!=decl.Body||f.InitOwner||f.Closure!=0{return fail()}
					physical,span,sha,err:=typedIRSelectedSourceUseRegion(p,pkg,decl)
					if err!=nil{return out,err}
					row.ExplicitInits=append(row.ExplicitInits,typedIRSelectedSourceExplicitInitUseRow{
						GoFile:physical.Path,Start:span.Start,End:span.End,DeclarationSHA256:sha})
					iidx++
				}
			}
		}
		if gidx!=len(pack.Globals)||iidx!=len(pack.InitFuncs)||len(partGlobals)!=0||len(partInits)!=0{return fail()}
		for k,init:=range pkg.Info.InitOrder{
			if init==nil||pack.InitOrder[k]!=init||init.Rhs==nil||len(init.Lhs)==0{return fail()}
			physical,span,sha,err:=typedIRSelectedSourceUseRegion(p,pkg,init.Rhs)
			if err!=nil{return out,err}
			lhs:=make([]string,0,len(init.Lhs))
			for _,v:=range init.Lhs{
				if v==nil||v.Pkg()!=pkg.Type||!globalObjects[v]{return fail()}
				lhs=append(lhs,v.Name())
			}
			irRow:=typedIRSelectedSourceInitUseRow{Ordinal:k,GoFile:physical.Path,Start:span.Start,End:span.End,RHSSHA256:sha,LHS:lhs}
			if partition!=nil{
				irRow.Disposition=typedIRSelectedPrivateInitializerRepresented
				var omission *typedIRSelectedPrivateInitializerReceipt
				if partOwner!=nil{
					source:=partOwner.initializers[k]
					if source.initializer!=init||source.ordinal!=k||source.rhs!=init.Rhs||source.file!=physical.AST||
						len(source.lhs)!=len(init.Lhs)||source.receipt.RHS.GoFile!=physical.Path||
						source.receipt.RHS.GoSHA256!=typedIRManualDigest(physical.Source)||
						source.receipt.RHS.Start!=span.Start||source.receipt.RHS.End!=span.End||source.receipt.RHS.SHA256!=sha{return fail()}
					for j,v:=range source.lhs{if v!=init.Lhs[j]{return fail()}}
					omission=source.omitted
					if omission!=nil{
						if partition.byInitializer[init]!=omission||!partition.omitsInitializer(pkg,init,k)||
							!omittedRows[init]||len(init.Lhs)!=1||!badVar(init.Lhs[0])||
							source.receipt.Disposition!=typedIRSelectedPrivateInitializerDisposition||
							source.receipt.OmittedID!=omission.id{return fail()}
						irRow.Disposition,irRow.OmittedID=typedIRSelectedPrivateInitializerDisposition,omission.id
					}else if source.receipt.Disposition!=typedIRSelectedPrivateInitializerRepresented||source.receipt.OmittedID!=""{return fail()}
				}
				if omission==nil{
					if partition.byInitializer[init]!=nil{return fail()}
					for _,v:=range init.Lhs{if badVar(v){return fail()}}
				}
			}
			row.Initializers=append(row.Initializers,irRow)
		}
		init:=g.Initializer(pkg.Type)
		if len(row.Initializers)==0{
			if init!=0||pack.InitFunction!=0{return fail()}
		}else{
			x:=g.Instance(init);symbol:=pack.InitFunction;f:=p.Function(symbol)
			if init==0||symbol==0||x==nil||!x.InitOwner||x.Package!=pkg||b.functions[init]!=symbol||
				f==nil||f.Instance!=init||!f.InitOwner||f.Package!=id||f.Decl!=nil||f.Body!=nil{return fail()}
			row.InitOwnerInstance,row.InitOwnerSymbol=init,symbol
		}
		out.Packages=append(out.Packages,row)
	}
	if partition!=nil&&len(seenPartitionOwners)!=len(partition.owners){return fail()}

	// A type/signature is not itself a function object. However,
	// no final symbol, callable, capture, operation, or selected
	// dynamic method may name an admitted-unentered declaration.
	checkSymbol:=func(id IRSymbolID)bool{
		return id==0||int(id)<len(p.Symbols)&&p.Symbols[id].ID==id&&!badObject(p.Symbols[id].Object)
	}
	checkSelection:=func(sel *types.Selection)bool{
		return sel!=nil&&!badObject(sel.Obj())
	}
	omittedSpan:=func(span IRSpan)bool{
		for _,source:=range omittedSpans[span.File]{
			if span.Start<source.End&&source.Start<span.End{return true}
		}
		return false
	}
	for j,s:=range p.Symbols[1:]{
		if s.ID!=IRSymbolID(j+1)||badObject(s.Object)||omittedSpan(s.Span){return fail()}
		out.CheckedSymbols++
	}
	for obj,id:=range p.symbolIDs{if badObject(obj)||id==0||!checkSymbol(id){return fail()}}
	for inst,symbol:=range b.functions{
		x:=g.Instance(inst)
		if x==nil||bad(x.Origin)||symbol==0||!checkSymbol(symbol){return fail()}
	}
	for inst,slots:=range b.locals{
		if g.Instance(inst)==nil{return fail()}
		for obj,symbol:=range slots{if badObject(obj)||symbol==0||!checkSymbol(symbol){return fail()}}
	}
	for id,symbol:=range b.closures{
		if g.Closure(id)==nil||symbol==0||!checkSymbol(symbol){return fail()}
	}
	for _,m:=range b.interfaceMethods{if bad(m.origin)||m.symbol==0||!checkSymbol(m.symbol){return fail()}}
	for a,z:=range g.interfaceMethodOrigins{if bad(a)||bad(z){return fail()}}
	for _,f:=range p.Functions{
		if f==nil||f.Symbol==0||!checkSymbol(f.Symbol)||p.Function(f.Symbol)!=f||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Places)==0||len(f.Values)==0||
			g.Instance(f.Instance)==nil{return fail()}
		if f.Closure==0{
			if b.functions[f.Instance]!=f.Symbol{return fail()}
		}else if b.closures[f.Closure]!=f.Symbol||g.Closure(f.Closure)==nil{return fail()}
		if !checkSymbol(f.Receiver)||!checkSymbol(f.RangeDeferOwner){return fail()}
		for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
			for _,id:=range ids{if !checkSymbol(id){return fail()}}
		}
		for _,value:=range f.Values[1:]{if omittedSpan(value.Span){return fail()}}
		for _,place:=range f.Places[1:]{if !checkSymbol(place.Symbol)||omittedSpan(place.Span){return fail()}}
		for _,block:=range f.Blocks[1:]{
			if omittedSpan(block.Term.Span){return fail()}
			for _,i:=range block.Instrs{
				if !checkSymbol(i.Symbol)||omittedSpan(i.Span){return fail()}
				if i.Instance!=0{
					x:=g.Instance(i.Instance)
					if x==nil||bad(x.Origin){return fail()}
				}
				if i.Closure!=0&&g.Closure(i.Closure)==nil{return fail()}
			}
		}
		out.CheckedFunctions++
	}
	for _,dynamic:=range q.dynamic{
		if dynamic==nil{return fail()}
		for _,method:=range dynamic.Methods{
			if bad(method.Method)||!checkSelection(method.Selection){return fail()}
		}
		out.CheckedDynamicTypes++
	}
	for sel,symbol:=range q.methodSymbols{if !checkSelection(sel)||symbol==0||!checkSymbol(symbol){return fail()}}
	for sel:=range q.nativeStringReaderMethods{if !checkSelection(sel){return fail()}}
	for sel:=range q.nativeNumErrorMethods{if !checkSelection(sel){return fail()}}
	return out,nil
}

func(r *typedIRSelectedSourceUseProof)revalidate()error{
	if r==nil{return fmt.Errorf("missing actual selected-source no-enter receipt")}
	now,err:=r.collect();if err!=nil{return err}
	if !reflect.DeepEqual(now,r.checked){return fmt.Errorf("different actual selected-source no-enter census")}
	return nil
}
func(r *typedIRSelectedSourceUseProof)receipt()(any,error){
	if r==nil{return nil,fmt.Errorf("missing actual selected-source no-enter receipt")}
	now,err:=r.collect();if err!=nil{return nil,err}
	if !reflect.DeepEqual(now,r.checked){return nil,fmt.Errorf("different actual selected-source no-enter census")}
	// Newly collected slices, not mutable data owned by r.
	return now,nil
}
