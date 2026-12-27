package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/types"
)

// Diagnostic results are not an emission or admission receipt. Only a
// completely locally lowered and verified declaration gets its actual
// scratch bindings and frames; a failed scratch exposes no partial IR.
type typedIRBodyDiagnosticResult struct {
	stage string
	failure error
	span IRSpan
	frameSpan IRSpan
	function *IRFunction
	frames []*IRFunction
	bindings *typedIRInstanceBindings
}

type typedIRBodyDiagnosticScratch struct {
	p *IRProgram
	b *typedIRInstanceBindings
	concrete *typedIRDiagnosticConcreteRoot
	focusedExtent *typedIRArchiveFocusLocalScope // exact disposable one-root bound before verify
	used bool
}

// Rebuild the ordinary checked source registry and its actual demand
// graph. The existing Compiler supplies read-only checked source and
// the original parser/Go object identities. Never copy a live IR table,
// binding map, generic substitution memo, or partially lowered shell.
// A scratch is single-use, including on success, and never emitted.
func typedIRNewBodyDiagnosticScratch(checked *IRProgram,roots []typedIRRoot)(*typedIRBodyDiagnosticScratch,error){
	return typedIRNewBodyDiagnosticScratchWithConcrete(checked,roots,nil)
}

func typedIRNewConcreteBodyDiagnosticScratch(checked *IRProgram,root typedIRDiagnosticConcreteRoot)(*typedIRBodyDiagnosticScratch,error){
	return typedIRNewBodyDiagnosticScratchWithConcrete(checked,nil,&root)
}

func typedIRNewBodyDiagnosticScratchWithConcrete(checked *IRProgram,roots []typedIRRoot,concrete *typedIRDiagnosticConcreteRoot)(*typedIRBodyDiagnosticScratch,error){
	if checked==nil||checked.Compiler==nil||len(checked.Files)<2||len(checked.Packages)<2||
		checked.Entry==0||int(checked.Entry)>=len(checked.Symbols)||
		len(checked.TestRoots)!=0||checked.TestingPackage!=nil||checked.TestingType!=nil||
		checked.externalPlan!=nil||checked.externalValueStartup!=nil||checked.externalManualProvider!=nil||
		checked.dependencyCapsuleInput!=nil||checked.dependencyCapsuleProgram!=nil||
		checked.manualUnsafeRegions!=nil||checked.Compiler.heapProfileName!=""||
		(checked.IntBits!=32&&checked.IntBits!=64)||checked.GoSizes==nil{
		return nil,fmt.Errorf("body diagnostics require an ordinary checked command without external/capsule, test, heap, or omission authority")
	}
	entry,_:=checked.Symbols[checked.Entry].Object.(*types.Func)
	if entry==nil||entry.Origin()!=entry||entry.Pkg()==nil{
		return nil,fmt.Errorf("body diagnostics lack the actual checked entry")
	}
	if checked.manualPlan!=nil{
		spec,err:=typedIRManualDecode(checked.manualPlan.manifest)
		if err!=nil{return nil,err}
		if spec.Schema!="go2rust-manual-adapters/v1"||len(spec.Initializers)!=0||len(spec.Omissions)!=0||
			len(checked.manualInitializers)!=0||len(checked.manualInitializerOwners)!=0{
			return nil,fmt.Errorf("body diagnostics support only the existing explicit local v1 body manifest")
		}
		if err=checked.recheckManualInput();err!=nil{return nil,err}
	}else if checked.manualManifestPath!=""||len(checked.manualBodies)!=0||len(checked.manualInitializers)!=0||
		len(checked.manualInitializerOwners)!=0{
		return nil,fmt.Errorf("different actual diagnostic manual state")
	}
	captured:=make(map[*ast.File][]byte,len(checked.Files)-1)
	for _,file:=range checked.Files[1:]{
		if file.AST==nil||file.Source==nil||file.ID==0||checked.fileIDs[file.AST]!=file.ID||
			captured[file.AST]!=nil{
			return nil,fmt.Errorf("missing exact checked diagnostic parser source")
		}
		captured[file.AST]=file.Source
	}
	for _,root:=range roots{
		fn:=root.Func
		if fn==nil||fn.Origin()!=fn||fn.Pkg()==nil||checked.packageIDs[fn.Pkg()]==0||len(root.TypeArgs)!=0{
			return nil,fmt.Errorf("diagnostic root is not an actual ordinary local declaration")
		}
		sig,_:=fn.Type().(*types.Signature)
		if sig==nil||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
			fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
			return nil,fmt.Errorf("diagnostic root currently requires an ordinary receiverless nongeneric declaration")
		}
		// An expanded normal demand graph can prove another actual
		// receiverless declaration reached through a separately checked
		// method body. Re-root only this exact original declaration in
		// the fresh graph; never import mutable dynamic binding state.
		owner:=checked.SourcePackage(checked.packageIDs[fn.Pkg()])
		if owner==nil||owner.Type!=fn.Pkg()||owner.Info==nil{
			return nil,fmt.Errorf("different actual checked diagnostic root package")
		}
		count:=0
		for _,file:=range checked.Files[1:]{
			if file.Package!=checked.packageIDs[fn.Pkg()]{continue}
			for _,node:=range file.AST.Decls{
				decl,ok:=node.(*ast.FuncDecl)
				if !ok||owner.Info.Defs[decl.Name]!=fn{continue}
				row,err:=typedIRDiagnosticDeclarationFor(checked,file.ID,decl)
				if err!=nil||row.origin!=fn||row.decl!=decl||!row.ProbeEligible{
					return nil,fmt.Errorf("different actual checked diagnostic root declaration")
				}
				count++
			}
		}
		if count!=1{return nil,fmt.Errorf("missing exact checked diagnostic root declaration")}
	}
	if concrete!=nil{
		if len(roots)!=0||concrete.reason!=""{return nil,fmt.Errorf("different independent concrete diagnostic root scope")}
		if err:=concrete.validate(checked);err!=nil{return nil,err}
		roots=[]typedIRRoot{{Func:concrete.decl.origin,TypeArgs:append([]types.Type(nil),concrete.args...)}}
	}
	if checked.selectedSourceDispositions!=nil{if err:=checked.checkSourceSnapshot();err!=nil{return nil,err}}
	p,err:=newTypedIRProgramWithSourceCustody(checked.Compiler,nil,checked.selectedSourceDispositions,nil,nil,checked.archiveSource,captured)
	if err!=nil{return nil,err}
	if p.Entry==0||int(p.Entry)>=len(p.Symbols)||p.Symbols[p.Entry].Object!=entry||
		len(p.Packages)!=len(checked.Packages)||len(p.Files)!=len(checked.Files){
		return nil,fmt.Errorf("different fresh checked diagnostic source registry")
	}
	for i:=1;i<len(p.Packages);i++{
		if p.Packages[i].Source!=checked.Packages[i].Source||p.Packages[i].Path!=checked.Packages[i].Path{
			return nil,fmt.Errorf("different fresh diagnostic package identity")
		}
	}
	for i:=1;i<len(p.Files);i++{
		x,y:=p.Files[i],checked.Files[i]
		if x.AST!=y.AST||x.ID!=y.ID||x.Package!=y.Package||x.Path!=y.Path||x.Physical!=y.Physical||
			!bytes.Equal(x.Source,y.Source){
			return nil,fmt.Errorf("different fresh diagnostic physical source")
		}
	}
	p.IntBits,p.GoSizes=checked.IntBits,checked.GoSizes
	p.selectedSourceModules=checked.selectedSourceModules // immutable original module custody, not a live graph
	p.StockPaths=make(map[string]bool,len(checked.StockPaths))
	for path,value:=range checked.StockPaths{p.StockPaths[path]=value}
	// The loader's authenticated stock source metadata is an input,
	// not mutable provider/operation state. No provider is prepared here.
	p.StockProfile=checked.StockProfile
	if checked.manualPlan!=nil{
		if err=prepareTypedIRManualInput(p,checked.manualManifestPath);err!=nil{return nil,err}
		if p.manualPlan==nil||p.manualPlan.program!=p||p.manualManifestPath!=checked.manualManifestPath||
			!bytes.Equal(p.manualPlan.manifest,checked.manualPlan.manifest){
			return nil,fmt.Errorf("different fresh diagnostic explicit manual input")
		}
	}
	b,err:=prepareTypedIRReachableFunctions(p,roots...)
	if err!=nil{return nil,err}
	return &typedIRBodyDiagnosticScratch{p:p,b:b,concrete:concrete},nil
}

type typedIRDiagnosticFrame struct {
	fn *IRFunction
	span IRSpan
}

func typedIRDiagnosticPristine(f *IRFunction)bool{
	return f!=nil&&f.Entry!=0&&int(f.Entry)<len(f.Blocks)&&len(f.Blocks)==2&&
		len(f.Values)==1&&len(f.Places)==1&&f.Blocks[f.Entry].Term.Kind==IRTermInvalid&&
		len(f.Blocks[f.Entry].Instrs)==0
}

// The first profile probes a reached ordinary receiverless nongeneric
// original body and its own actual lexical closure/range frames. A
// caller may request the exact checked declaration as an additional
// root in a fresh scratch; this is not a claim it was reached normally.
// A nested source failure belongs to that original declaration.
func(s *typedIRBodyDiagnosticScratch) probe(origin *types.Func)(typedIRBodyDiagnosticResult,error){
	return s.probeWithConcrete(origin,nil)
}

func(s *typedIRBodyDiagnosticScratch) probeConcrete(root typedIRDiagnosticConcreteRoot)(typedIRBodyDiagnosticResult,error){
	return s.probeWithConcrete(root.decl.origin,&root)
}

func(s *typedIRBodyDiagnosticScratch) probeWithConcrete(origin *types.Func,concrete *typedIRDiagnosticConcreteRoot)(typedIRBodyDiagnosticResult,error){
    return s.probeWithFocusedMethod(origin,concrete,nil)
}

// Only the existing private focused-local diagnostic scope can probe an
// unowned method without an ordinary command/observed-instance receipt.
func(s *typedIRBodyDiagnosticScratch) probeFocusedMethod(scope *typedIRArchiveFocusLocalScope)(typedIRBodyDiagnosticResult,error){
    if s==nil||scope==nil||scope.root==nil||!scope.matchesBoundMethod(s.p,s.b,scope.root.origin)||
        (s.focusedExtent!=nil&&s.focusedExtent!=scope){
        return typedIRBodyDiagnosticResult{},fmt.Errorf("different exact focused local method scope")
    }
    s.focusedExtent=scope
    return s.probeWithFocusedMethod(scope.root.origin,nil,scope)
}

func(s *typedIRBodyDiagnosticScratch) probeWithFocusedMethod(origin *types.Func,concrete *typedIRDiagnosticConcreteRoot,focused *typedIRArchiveFocusLocalScope)(result typedIRBodyDiagnosticResult,err error){
	if s==nil||s.used||s.p==nil||s.b==nil||s.b.Program!=s.p||s.b.Graph==nil{
		return result,fmt.Errorf("body diagnostic scratch is missing or already used")
	}
	if focused!=nil&&(concrete!=nil||!focused.matchesBoundMethod(s.p,s.b,origin)){return result,fmt.Errorf("different exact focused local method body")}
	s.used=true
	p,b:=s.p,s.b
	// Only a successful result may retain the scratch graph. The
	// scratch itself cannot expose or reuse a partly lowered probe.
	s.p,s.b=nil,nil
	selected:=s.concrete
	s.concrete=nil
	extentScope:=s.focusedExtent
	s.focusedExtent=nil
	if focused!=nil&&extentScope!=focused{return result,fmt.Errorf("different actual focused method extent scope")}
	if (selected==nil)!=(concrete==nil)||concrete!=nil&&
		(selected.program!=concrete.program||selected.decl.origin!=concrete.decl.origin||
			selected.decl.ID!=concrete.decl.ID||selected.row.Instance!=concrete.row.Instance||
			!typedIRSameArgs(selected.args,concrete.args)||
			!typedIRDiagnosticSameConcreteSignature(selected.signature,concrete.signature)){
		return result,fmt.Errorf("different single-use concrete diagnostic root")
	}
	if origin==nil||origin.Origin()!=origin||origin.Pkg()==nil||p.packageIDs[origin.Pkg()]==0{
		return result,fmt.Errorf("body diagnostic origin is not an actual local declaration")
	}
	sig,_:=origin.Type().(*types.Signature)
	if sig==nil{return result,fmt.Errorf("body diagnostic lacks checked declaration signature")}
	var args []types.Type
	expectedSignature:=sig
	if concrete==nil{
		if (sig.Recv()!=nil)!=(focused!=nil)||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
			return result,fmt.Errorf("body diagnostic requires an ordinary receiverless nongeneric declaration or exact focused local method")
		}
	}else{
		if concrete.reason!=""||concrete.decl.origin!=origin||concrete.validate(concrete.program)!=nil{
			return result,fmt.Errorf("body diagnostic lacks exact observed concrete root")
		}
		args=concrete.args
		expectedSignature=concrete.signature
	}
	id,ok:=b.Graph.concreteOrigin(origin,args)
	if !ok{return result,fmt.Errorf("body diagnostic declaration is not in the fresh concrete graph")}
	inst:=b.Graph.Instance(id)
	root:=p.Function(b.functions[id])
	if inst==nil||inst.Origin!=origin||inst.External||inst.InitOwner||inst.Manual!=nil||
		!typedIRSameArgs(inst.Args,args)||inst.Decl==nil||inst.Decl.Body==nil||inst.Signature==nil||inst.Package==nil||inst.Package.Info==nil||
		inst.Package.Type!=origin.Pkg()||root==nil||root.Instance!=id||root.Closure!=0||
		root.Decl!=inst.Decl||root.Body!=inst.Decl.Body||root.InitOwner||(root.Receiver==0)!=(sig.Recv()==nil)||
		root.ManualAdapter!=0||root.Symbol==0||int(root.Symbol)>=len(p.Symbols)||
		p.Symbols[root.Symbol].Object!=origin||!typedIRDiagnosticSameConcreteSignature(inst.Signature,expectedSignature)||
		inst.Package.Info.Defs[root.Decl.Name]!=origin{
		return result,fmt.Errorf("body diagnostic lacks the exact unowned original concrete body")
	}
	if focused!=nil&&!typedIRDiagnosticConcreteReceiver(p,root,inst){return result,fmt.Errorf("different focused local actual receiver identity")}
	if concrete!=nil{
		row,err:=typedIRDiagnosticInstanceForFunction(b,root)
		if err!=nil||!typedIRDiagnosticConcreteReceiver(p,root,inst)||row.origin!=concrete.decl.origin||row.DeclarationID!=concrete.decl.ID||
			row.GoFile!=concrete.row.GoFile||row.Span!=concrete.row.Span||row.Role!=concrete.row.Role{
			return result,fmt.Errorf("fresh concrete body differs from actual observed declaration identity")
		}
	}
	var frames []typedIRDiagnosticFrame
	for _,f:=range p.Functions{
		if f==nil{return result,fmt.Errorf("missing fresh diagnostic function shell")}
		if f.Instance!=id{continue}
		if !typedIRDiagnosticPristine(f)||p.Function(f.Symbol)!=f||f.Package!=root.Package||
			f.InitOwner||f.ManualAdapter!=0{
			return result,fmt.Errorf("body diagnostic frame is not an actual pristine ordinary shell")
		}
		var node ast.Node
		if f==root{
			node=root.Decl
		}else{
			c:=b.Graph.Closure(f.Closure)
			if f.Closure==0||f.Decl!=nil||c==nil||c.Instance!=id||c.Package!=inst.Package||
				(c.Literal==nil)==(c.Range==nil){
				return result,fmt.Errorf("different fresh diagnostic lexical frame")
			}
			if c.Literal!=nil{
				node=c.Literal
				if f.Body!=c.Literal.Body{return result,fmt.Errorf("different fresh diagnostic literal body")}
			}else{
				node=c.Range
				if f.Body!=c.Range.Body{return result,fmt.Errorf("different fresh diagnostic range body")}
			}
		}
		span:=p.SpanNode(node)
		if span.File==0||span.File!=f.File||int(span.File)>=len(p.Files)||
			span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source){
			return result,fmt.Errorf("different fresh diagnostic frame source span")
		}
		frames=append(frames,typedIRDiagnosticFrame{fn:f,span:span})
	}
	if len(frames)==0||frames[0].fn!=root{
		return result,fmt.Errorf("missing exact original diagnostic frame order")
	}
	expectedFocusedFrames:=1
    if extentScope!=nil&&extentScope.rootCallback!=nil{
        if !extentScope.rootCallback.matchesGraph(b.Graph,extentScope.root){return result,fmt.Errorf("different actual focused callback extent graph")}
        expectedFocusedFrames=2
    }
    if extentScope!=nil&&extentScope.rootCallbackBroad!=nil{
        if !extentScope.rootCallbackBroad.matchesGraph(b.Graph,extentScope.root){return result,fmt.Errorf("different actual broad focused callback extent graph")}
        expectedFocusedFrames=2
    }
    if extentScope!=nil&&(concrete!=nil||extentScope.program!=p||extentScope.root==nil||
		extentScope.root.owner==nil||extentScope.root.origin!=origin||extentScope.root.decl!=root.Decl||
		p.SourcePackage(root.Package)!=extentScope.root.owner||p.Entry!=0||len(p.InitPackages)!=0||
		len(p.Functions)!=expectedFocusedFrames||len(frames)!=expectedFocusedFrames){
		return result,fmt.Errorf("different actual focused local extent owner")
	}
	// Only the existing typed source failure is recoverable here. A
	// backend invariant panic is not reclassified as an unsupported
	// user function. Never continue mutating this scratch after a fault.
	var active typedIRDiagnosticFrame
	lowering:=false
	defer func(){
		if x:=recover();x!=nil{
			if failure,ok:=x.(irLowerFailure);ok&&lowering{
				result=typedIRBodyDiagnosticResult{stage:"lower",failure:failure,
					span:failure.span,frameSpan:active.span}
				err=nil
			}else{panic(x)}
		}
	}()
	for _,frame:=range frames{
		active=frame
		lowering=true
		if err:=lowerIRFunction(p,b,frame.fn);err!=nil{return result,err}
		lowering=false
		// The focused diagnostic cap must precede the shared verifier's
		// dominator allocation, not merely bound the later JSON receipt.
		if extentScope!=nil{
			if e:=typedIRFocusedLocalExtent(frame.fn);e!=nil{
				return typedIRBodyDiagnosticResult{stage:"extent",failure:e,span:frame.span,frameSpan:frame.span},nil
			}
		}
		if err:=verifyTypedIRFunction(p,frame.fn);err!=nil{
			if failure,ok:=err.(*irRustError);ok{
				return typedIRBodyDiagnosticResult{stage:"verify",failure:failure,
					span:failure.span,frameSpan:frame.span},nil
			}
			return result,err
		}
	}
	verified:=make([]*IRFunction,0,len(frames))
	for _,frame:=range frames{verified=append(verified,frame.fn)}
	return typedIRBodyDiagnosticResult{stage:"local_ir_checked",frameSpan:frames[0].span,function:root,frames:verified,bindings:b},nil
}

// The optional focused local diagnostic has four physical IR bounds.
// Count actual lowered rows (sentinels excluded) before verification;
// ordinary scratch callers never receive this additional restriction.
func typedIRFocusedLocalExtent(f *IRFunction)error{
    if f==nil||len(f.Blocks)==0||len(f.Blocks)>257{return fmt.Errorf("focused local typed IR block extent exceeds bound")}
    if len(f.Values)==0||len(f.Values)>8193{return fmt.Errorf("focused local typed IR value extent exceeds bound")}
    if len(f.Places)==0||len(f.Places)>8193{return fmt.Errorf("focused local typed IR place extent exceeds bound")}
    total:=0
    for _,block:=range f.Blocks[1:]{
        if len(block.Instrs)>8192-total{return fmt.Errorf("focused local typed IR instruction extent exceeds bound")}
        total+=len(block.Instrs)
    }
    return nil
}
