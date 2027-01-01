package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Rebuild function shells from the real demand-expanded instance
// graph. The initial typed source registry may contain uninstantiated
// template types/parameters; those are not Rust storage declarations.
// Preserve actual source files, dependency init order, global objects
// and the selected entry, then intern the concrete function symbols.
func prepareTypedIRReachableFunctions(p *IRProgram,extraRoots ...typedIRRoot)(*typedIRInstanceBindings,error) {
	if p==nil || len(p.Packages)==0 || len(p.Symbols)==0 {return nil,fmt.Errorf("missing typed source registry")}
	order:=make([]*Package,0,len(p.Packages)-1)
	seen:=map[*Package]bool{}
	for _,id:=range p.InitPackages {
		source:=p.SourcePackage(id)
		if source==nil || seen[source] {return nil,fmt.Errorf("invalid package init order")}
		order=append(order,source);seen[source]=true
	}
	if len(order)!=len(p.Packages)-1 {return nil,fmt.Errorf("incomplete package init order")}
	globals:=make(map[IRPackageID][]types.Object,len(order))
	explicitInit:=make(map[IRPackageID][]*types.Func,len(order))
	for i:=1;i<len(p.Packages);i++ {
		pkg:=p.Packages[i]
		for _,id:=range pkg.Globals {
			if id==0 || int(id)>=len(p.Symbols) {return nil,fmt.Errorf("invalid existing global symbol")}
			v,ok:=p.Symbols[id].Object.(*types.Var)
			if !ok || v.Pkg()!=pkg.Source.Type {return nil,fmt.Errorf("package global identity mismatch")}
			if p.privateInitializerPartition!=nil&&p.privateInitializerPartition.omitsVar(pkg.Source,v){
				return nil,fmt.Errorf("source-only private initializer acquired an initial generated global")
			}
			globals[pkg.ID]=append(globals[pkg.ID],v)
		}
		for _,id:=range pkg.InitFuncs {
			if id==0 || int(id)>=len(p.Symbols) {return nil,fmt.Errorf("invalid existing init symbol")}
			f,ok:=p.Symbols[id].Object.(*types.Func)
			if !ok || f.Pkg()!=pkg.Source.Type {return nil,fmt.Errorf("package init identity mismatch")}
			explicitInit[pkg.ID]=append(explicitInit[pkg.ID],f)
		}
	}
	roots:=append([]typedIRRoot(nil),extraRoots...)
	if p.exampleSourceProofMode||p.exampleSourceRoot!=nil{
		if !p.exampleSourceProofMode || p.exampleSourceRoot==nil || len(roots)!=0{return nil,fmt.Errorf("different private Example root mode")}
		if err:=p.exampleSourceRoot.rejoinSource(p);err!=nil{return nil,err}
		roots=append(roots,typedIRRoot{Func:p.exampleSourceRoot.object})
	}
	var entry *types.Func
	if p.Entry!=0 {
		if int(p.Entry)>=len(p.Symbols) {return nil,fmt.Errorf("invalid entry symbol")}
		entry,_=p.Symbols[p.Entry].Object.(*types.Func)
		if entry==nil {return nil,fmt.Errorf("entry lacks checked function")}
		roots=append([]typedIRRoot{{Func:entry}},roots...)
	} else if len(roots)==0 {
		// A library has no command entry. Its concrete functions are
		// roots (including private functions in selected source packages),
		// while generic templates become bodies only at checked call sites.
		for _,f:=range p.Functions {
			if f==nil || f.Decl==nil {continue}
			pack:=p.SourcePackage(f.Package)
			if pack==nil || pack.DepOnly {continue}
			obj,_:=pack.Info.Defs[f.Decl.Name].(*types.Func)
			if obj==nil {return nil,fmt.Errorf("library declaration lacks checked function")}
			sig:=obj.Type().(*types.Signature)
			if typedIRParamLen(sig.TypeParams())==0 && typedIRParamLen(sig.RecvTypeParams())==0 {
				roots=append(roots,typedIRRoot{Func:obj})
			}
		}
		if len(roots)==0 {return nil,fmt.Errorf("typed IR library has no concrete function roots; provide checked generic instances")}
	}
	for _,f:=range p.Functions {
		if f==nil || f.Entry==0 || len(f.Blocks)!=2 || len(f.Blocks[f.Entry].Instrs)!=0 ||
			f.Blocks[f.Entry].Term.Kind!=IRTermInvalid {
			return nil,fmt.Errorf("cannot replace already-lowered IR function")
		}
	}
	if p.manualPlan!=nil&&p.manualPlan.program!=p{return nil,fmt.Errorf("different actual manual source plan")}
	var selectedSource *IRProgram
	if p.selectedSourceDispositions!=nil||p.privateInitializerPartition!=nil||p.manualOrdinaryResources!=nil||
		p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||p.archiveSource!=nil&&p.archiveSource.graph!=nil&&p.archiveSource.graph.ownedSource!=nil{selectedSource=p}
	var ordinaryConstantReturn *IRProgram
	if selectedSource==nil&&!p.exampleSourceProofMode&&typedIRCheckedConstantEarlyReturnOrdinaryProgram(p){ordinaryConstantReturn=p}
	var ordinaryLocalGeneric *IRProgram
	if selectedSource==nil&&p.manualPlan==nil&&!p.exampleSourceProofMode&&p.exampleSourceRoot==nil&&p.Entry!=0&&typedIRLocalGenericDeclarationOrdinary(p){
		ordinaryLocalGeneric=p
	}
	q,err:=buildTypedIRInstanceGraphWithLocalGenericProgram(order,roots,p.manualPlan,selectedSource,nil,ordinaryConstantReturn,nil,ordinaryLocalGeneric)
	if err!=nil {return nil,err}

	// Only concrete reachable declarations become Rust symbols. A
	// type parameter declaration by itself isn't a storage type.
	p.Types=make([]IRType,1)
	p.Symbols=make([]IRSymbol,1)
	p.symbolIDs=map[types.Object]IRSymbolID{}
	p.funcBySymbol=map[IRSymbolID]*IRFunction{}
	p.Functions=nil
	p.Entry=0
	for i:=1;i<len(p.Packages);i++ {
		pkg:=&p.Packages[i]
		pkg.Globals=nil
		pkg.InitFuncs=nil
		pkg.InitFunction=0
		for _,o:=range globals[pkg.ID] {pkg.Globals=append(pkg.Globals,p.SymbolID(o))}
	}
	b,err:=newTypedIRInstanceBindings(p,q)
	if err!=nil {return nil,err}
	if entry!=nil {
		id,ok:=q.concreteOrigin(entry,nil)
		if !ok {return nil,fmt.Errorf("reachable graph dropped command entry")}
		p.Entry,err=b.FunctionSymbol(id)
		if err!=nil {return nil,err}
	}
	for i:=1;i<len(p.Packages);i++ {
		pkg:=&p.Packages[i]
		for _,f:=range explicitInit[pkg.ID] {
			id,ok:=q.concreteOrigin(f,nil)
			if !ok {return nil,fmt.Errorf("reachable graph dropped explicit init")}
			s,err:=b.FunctionSymbol(id)
			if err!=nil {return nil,err}
			pkg.InitFuncs=append(pkg.InitFuncs,s)
		}
	}
	if err:=b.AddConcreteBodies();err!=nil {return nil,err}
	if p.exampleSourceRoot!=nil{if err:=p.exampleSourceRoot.bind(b);err!=nil{return nil,err}}
	return b,nil
}

func(q *typedIRInstanceGraph) concreteOrigin(f *types.Func,args []types.Type)(IRInstanceID,bool) {
	if q==nil || f==nil {return 0,false}
	for _,id:=range q.byOrigin[f.Origin()] {
		if typedIRSameArgs(q.Instance(id).Args,args) {return id,true}
	}
	return 0,false
}

// New actual dynamic method roots may be discovered from interface
// construction by the shared front end. Append only their new
// concrete bodies; never reset already-lowered IR.
func(b *typedIRInstanceBindings) AddConcreteBodies()error {
	if b==nil || b.Program==nil || b.Graph==nil {return fmt.Errorf("missing instance bindings")}
	for _,inst:=range b.Graph.Instances() {
		if inst.External {continue}
		symbol,err:=b.FunctionSymbol(inst.ID)
		if err!=nil {return err}
		if b.Program.Function(symbol)!=nil {continue}
		f,err:=b.functionShell(inst,symbol)
		if err!=nil {return err}
		b.Program.Functions=append(b.Program.Functions,f)
		b.Program.funcBySymbol[symbol]=f
		if inst.InitOwner {b.Program.Packages[f.Package].InitFunction=symbol}
	}
	for _,closure:=range b.Graph.Closures() {
		symbol,err:=b.ClosureSymbol(closure.ID)
		if err!=nil {return err}
		if b.Program.Function(symbol)!=nil {continue}
		f,err:=b.closureShell(closure,symbol)
		if err!=nil {return err}
		b.Program.Functions=append(b.Program.Functions,f)
		b.Program.funcBySymbol[symbol]=f
	}
	if err:=b.prepareRangeReturnPlans();err!=nil{return err}
	if err:=b.prepareRangeBranchPlans();err!=nil{return err}
	return b.prepareRangeDeferPlans()
}

func(b *typedIRInstanceBindings) sourceFile(p *Package,node ast.Node)IRFileID {
	if p==nil || node==nil {return 0}
	for _,f:=range p.Files {
		if f.Pos()<=node.Pos() && node.End()<=f.End() {return b.Program.fileIDs[f]}
	}
	return 0
}
func(b *typedIRInstanceBindings) ownCapturedCells(id IRInstanceID,owner ast.Node)([]IRSymbolID,error) {
	seen:=map[*types.Var]bool{}
	var out []IRSymbolID
	for _,closure:=range b.Graph.closures {
		if closure.Instance!=id {continue}
		for _,c:=range closure.Captures {
			if b.Graph.captureFrame(id,c)!=owner || seen[c.Var] {continue}
			seen[c.Var]=true
			s,err:=b.LocalSymbol(id,c.Var)
			if err!=nil {return nil,err}
			out=append(out,s)
		}
	}
	return out,nil
}
func(b *typedIRInstanceBindings) fillParams(f *IRFunction,sig *types.Signature)error {
	if sig==nil {return fmt.Errorf("instance has no original signature")}
	var err error
	if sig.Recv()!=nil {
		f.Receiver,err=b.LocalSymbol(f.Instance,sig.Recv())
		if err!=nil {return err}
	}
	for i:=0;i<sig.Params().Len();i++ {
		id,err:=b.LocalSymbol(f.Instance,sig.Params().At(i))
		if err!=nil {return err}
		f.Params=append(f.Params,id)
	}
	for i:=0;i<sig.Results().Len();i++ {
		id,err:=b.LocalSymbol(f.Instance,sig.Results().At(i))
		if err!=nil {return err}
		f.Results=append(f.Results,id)
	}
	return nil
}
func(b *typedIRInstanceBindings) functionShell(x *typedIRInstance,symbol IRSymbolID)(*IRFunction,error) {
	p:=b.Program
	if x==nil || x.Package==nil || symbol==0 {return nil,fmt.Errorf("invalid function instance shell")}
	var manual *typedIRManualDecl
	if p.manualPlan!=nil||x.Manual!=nil{
		if b.Graph==nil||b.Graph.Instance(x.ID)!=x||b.Graph.manualPlan!=p.manualPlan{
			return nil,fmt.Errorf("different actual function instance graph")
		}
		var err error
		manual,err=b.Graph.checkedManualInstance(x)
		if err!=nil{return nil,err}
	}
	var local *typedIRManualLocalResourceMember
	if p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||x.LocalResource!=nil{
		if b.Graph==nil||b.Graph.Instance(x.ID)!=x||b.Graph.selectedSourceProgram!=p{return nil,fmt.Errorf("different actual local resource instance graph")}
		var err error
		local,err=b.Graph.checkedLocalResourceInstance(x)
		if err!=nil{return nil,err}
	}
	f:=&IRFunction{Symbol:symbol,Instance:x.ID,Package:p.packageIDs[x.Package.Type],Decl:x.Decl,InitOwner:x.InitOwner,
		Values:make([]IRValue,1),Places:make([]IRPlace,1),Blocks:make([]IRBlock,1)}
	if x.InitOwner {
		if len(x.Package.Info.InitOrder)==0 {return nil,fmt.Errorf("empty initializer owner")}
        first:=x.Package.Info.InitOrder[0]
        if cut:=b.Graph.archiveCutObservation;cut!=nil&&cut.retainedStartup!=nil{
            if cut.retainedStartup.program!=b.Graph.selectedSourceProgram||b.Program==cut.retainedStartup.program||b.Program.archiveSource!=nil||b.Program.manualPlan!=nil||b.Program.archiveStartupPreview!=cut.retainedStartup{return nil,fmt.Errorf("different private retained startup projection shell")}
            first=nil
            for ordinal,init:=range x.Package.Info.InitOrder{
                selected,err:=cut.checkedProjectedInitializer(x.Package,ordinal,init);if err!=nil{return nil,err}
                if selected&&first==nil{first=init}
            }
            if first==nil{return nil,fmt.Errorf("private retained startup projection has no actual selected root")}
        }
		f.File=b.sourceFile(x.Package,first.Rhs)
		f.Signature=p.Symbols[symbol].Type
	} else {
		if x.Decl==nil || x.Origin==nil || x.Signature==nil || x.Decl.Body==nil&&(manual==nil||manual.foreignBodyless==nil||!p.manualPlan.validBodyless(manual)) {
			return nil,fmt.Errorf("unresolved concrete function shell")
		}
		f.File=b.sourceFile(x.Package,x.Decl)
		f.Body=x.Decl.Body
		f.Signature=p.TypeID(x.Signature)
		sig,_:=x.Origin.Type().(*types.Signature)
		if err:=b.fillParams(f,sig);err!=nil {return nil,err}
		owner,err:=b.ownCapturedCells(x.ID,x.Decl)
		if err!=nil {return nil,err}
		f.CapturedCells=owner
	}
	if manual!=nil{
		if manual.file==0||int(manual.file)>=len(p.Files)||
			f.Decl!=manual.decl||f.Body!=manual.decl.Body||f.File!=manual.file||
			f.Package!=p.Files[manual.file].Package||f.Closure!=0||
			(manual.receiver==nil)!=(f.Receiver==0)||
			f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0{
			return nil,fmt.Errorf("manual body lost its actual checked source shell")
		}
		if manual.receiver!=nil{
			if int(f.Receiver)>=len(p.Symbols)||manual.signature.Recv()==nil{return nil,fmt.Errorf("missing actual manual value receiver formal")}
			r:=p.Symbols[f.Receiver]
			if r.ID!=f.Receiver||r.Kind!=IRSymbolVar||r.Global||r.Object!=manual.signature.Recv()||
				r.Type==0||int(r.Type)>=len(p.Types)||p.Types[r.Type].Go==nil||
				!types.Identical(p.Types[r.Type].Go,manual.signature.Recv().Type()){
				return nil,fmt.Errorf("different actual manual value receiver formal")
			}
		}
		f.ManualAdapter=manual.id
	}
	if local!=nil{
		if manual!=nil||f.ManualAdapter!=0||f.Decl!=local.Decl||f.Body!=local.Decl.Body||
			f.Package!=p.packageIDs[local.Package.Type]||f.File!=b.sourceFile(local.Package,local.Decl)||
			f.Closure!=0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
			(local.Signature.Recv()==nil)!=(f.Receiver==0){return nil,fmt.Errorf("local opaque operation lost its actual checked source shell")}
		// The physical formals and result variables are ordinary typed
		// symbols. Its dedicated one-op shell is verified independently.
		f.localResource=local
	}
	if f.File==0 || f.Package==0 || f.Signature==0 {return nil,fmt.Errorf("incomplete function source/type shell")}
	f.Entry=f.NewBlock()
	return f,nil
}
func(b *typedIRInstanceBindings) closureShell(c *typedIRClosure,symbol IRSymbolID)(*IRFunction,error) {
	p:=b.Program
	if c==nil || c.Package==nil || c.Signature==nil || symbol==0 || (c.Literal==nil)==(c.Range==nil) {
		return nil,fmt.Errorf("invalid closure shell")
	}
	var owner ast.Node
	var body *ast.BlockStmt
	var sig *types.Signature
	if c.Range!=nil {
		owner,body,sig=c.Range,c.Range.Body,c.Signature
	} else {
		owner,body=c.Literal,c.Literal.Body
		sig,_=c.Package.Info.TypeOf(c.Literal).(*types.Signature)
	}
	f:=&IRFunction{Symbol:symbol,Instance:c.Instance,Closure:c.ID,
		Package:p.packageIDs[c.Package.Type],File:b.sourceFile(c.Package,owner),
		Signature:p.TypeID(c.Signature),Body:body,Values:make([]IRValue,1),Places:make([]IRPlace,1),Blocks:make([]IRBlock,1)}
	if err:=b.fillParams(f,sig);err!=nil {return nil,err}
	var err error
	f.Captures,err=b.ClosureCaptures(c.ID)
	if err!=nil {return nil,err}
	f.CapturedCells,err=b.ownCapturedCells(c.Instance,owner)
	if err!=nil {return nil,err}
	if f.File==0 || f.Package==0 || f.Signature==0 {return nil,fmt.Errorf("incomplete closure source/type shell")}
	f.Entry=f.NewBlock()
	return f,nil
}
