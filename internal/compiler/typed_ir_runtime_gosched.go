package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
)

// Distinct from runtime target constants: an advisory scheduling
// operation in the actual Go<->OS-thread generated command profile.
// It does not grant tracing, timing, scheduler state, callbacks, or
// runtime initialization/implementation parity.
type typedIRRuntimeSchedulerSource struct {
    compiled string
    digest string
}

func authenticateTypedIRRuntimeScheduler(q *typedIRRuntimeTargetProvider)(*typedIRRuntimeSchedulerSource,error){
    if q==nil||q.program==nil||q.profile==nil||q.source==nil||q.stock==nil||
        q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil||
        q.profile.GoAMD64!="v1"||q.profile.GoExperiment!=""||q.profile.GoFlags!=""||os.Getenv("GOCOMPILEDEBUG")!=""{
        return nil,fmt.Errorf("runtime.Gosched requires the actual ordinary Go1.26.3 linux/amd64/v1 scheduler profile")
    }
    p:=q.program
    if !typedIRChannelOrdinaryOwnership(p)||p.Entry==0||p.Function(p.Entry)==nil||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||
        len(p.Files)<2||!typedIRHasGoSource(p){
        return nil,fmt.Errorf("runtime.Gosched requires an ordinary generated Go-thread command")
    }
    for _,file:=range p.Files[1:]{if file.AST==nil{return nil,fmt.Errorf("runtime.Gosched requires complete physical source")}}
    owners:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||owners[pkg.Source.Type]{return nil,fmt.Errorf("runtime.Gosched requires complete generated source ownership")}
        owners[pkg.Source.Type]=true
    }
    for _,pkg:=range p.Packages[1:]{for _,dep:=range pkg.Source.Type.Imports(){
        if !owners[dep]&&dep!=q.stock{return nil,fmt.Errorf("runtime.Gosched cannot own another opaque source import")}
    }}
    m,ok:=q.profile.packages["runtime"]
    dir:=filepath.Join(q.source.root,"src","runtime")
    if !ok||!m.Standard||!m.Goroot||m.ImportPath!="runtime"||m.Name!="runtime"||
        m.ForTest!=""||!typedIRRuntimeTargetSelectedOnce(m.GoFiles,"proc.go"){
        return nil,fmt.Errorf("missing actual selected runtime.Gosched definition")
    }
    actual,err:=filepath.EvalSymlinks(m.Dir);if err!=nil{return nil,err}
    if actual!=dir{return nil,fmt.Errorf("different actual runtime.Gosched source directory")}
    compiled,ok:=typedIRRuntimeTargetCompiledFile(dir,q.profile.compiledGoFiles["runtime"],"proc.go")
    if !ok{return nil,fmt.Errorf("missing actual compiled runtime.Gosched definition")}
    path:=filepath.Join(dir,"proc.go")
    info,err:=os.Lstat(path);if err!=nil{return nil,err}
    if !info.Mode().IsRegular(){return nil,fmt.Errorf("runtime.Gosched definition is not a regular source file")}
    raw,err:=os.ReadFile(path);if err!=nil{return nil,err}
    const want="b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6"
    digest:=fmt.Sprintf("%x",sha256.Sum256(raw))
    if len(raw)!=240698||digest!=want{return nil,fmt.Errorf("runtime.Gosched selected source digest differs")}
    return &typedIRRuntimeSchedulerSource{compiled:compiled,digest:digest},nil
}

func(q *typedIRRuntimeTargetProvider) schedulerObject(obj types.Object)bool{
    return q!=nil&&q.stock!=nil&&obj!=nil&&obj.Pkg()==q.stock&&obj.Name()=="Gosched"
}

func(q *typedIRRuntimeTargetProvider) checkedSchedulerFunction(obj types.Object)(*types.Func,error){
    fn,ok:=obj.(*types.Func)
    if !ok||fn==nil||!q.schedulerObject(fn)||q.stock.Scope().Lookup("Gosched")!=fn||fn.Origin()!=fn{
        return nil,fmt.Errorf("runtime.Gosched lacks the actual canonical scheduler function")
    }
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=0||
        (sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0){
        return nil,fmt.Errorf("runtime.Gosched checked scheduler signature differs")
    }
    return fn,nil
}

func(q *typedIRRuntimeTargetProvider) checkedSchedulerSourceUse(source *Package,parents map[ast.Node]ast.Node,expr ast.Expr,obj types.Object)error{
    fn,err:=q.checkedSchedulerFunction(obj);if err!=nil{return err}
    if source==nil||source.Info==nil{return fmt.Errorf("missing actual checked scheduler source package")}
    actual,known:=source.Info.Types[expr]
    if !known||actual.Type==nil||!types.Identical(actual.Type,fn.Type()){
        return fmt.Errorf("runtime.Gosched source callable type differs")
    }
    n:=ast.Node(expr)
    for{
        par,ok:=parents[n].(*ast.ParenExpr);if !ok{break}
        if par.X!=n{return fmt.Errorf("invalid actual runtime.Gosched callable expression")};n=par
    }
    call,ok:=parents[n].(*ast.CallExpr)
    if !ok||call.Fun!=n||len(call.Args)!=0||call.Ellipsis.IsValid(){
        return fmt.Errorf("runtime.Gosched requires an actual direct scheduler call")
    }
    n=call
    for{
        par,ok:=parents[n].(*ast.ParenExpr);if !ok{break}
        if par.X!=n{return fmt.Errorf("invalid actual runtime.Gosched call expression")};n=par
    }
    stmt,ok:=parents[n].(*ast.ExprStmt)
    if !ok||stmt.X!=n{return fmt.Errorf("runtime.Gosched requires an actual direct scheduler call")}
    if q.scheduler==nil{
        q.scheduler,err=authenticateTypedIRRuntimeScheduler(q)
        if err!=nil{return err}
    }
    if q.schedulerCalls==nil||q.schedulerCalls[call]!=nil{return fmt.Errorf("missing or duplicate actual runtime.Gosched call source")}
    q.schedulerCalls[call]=source.Type
    return nil
}

func(q *typedIRRuntimeTargetProvider) schedulerSymbol(id IRSymbolID)bool{
    return q!=nil&&q.schedulerObject(q.runtimeObject(id))
}

func(q *typedIRRuntimeTargetProvider) checkSchedulerCall(f *IRFunction,i IRInstr)error{
    bad:=func()error{return irUnsupported(i.Span,"runtime.Gosched lacks its actual prepared direct checked scheduler call")}
    if q==nil||q.scheduler==nil||q.bindings==nil||q.bindings.Program!=q.program||
        f==nil||q.program.Function(f.Symbol)!=f||i.Op!=IRCall||i.Callee!=0||i.Closure!=0||
        i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||i.Instance==0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
        len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return bad()}
    p,b:=q.program,q.bindings
    row:=p.Symbols[i.Symbol]
    fn,err:=q.checkedSchedulerFunction(row.Object);if err!=nil{return bad()}
    instance:=b.Graph.Instance(i.Instance)
    if !row.External||instance==nil||!instance.External||instance.Origin!=fn||
        b.functions[i.Instance]!=i.Symbol||instance.Signature==nil||
        !types.Identical(instance.Signature,fn.Type())||row.Type==0||int(row.Type)>=len(p.Types)||
        p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,fn.Type())||
        i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||!types.Identical(p.Types[i.Type].Go,fn.Type()){return bad()}
    var call *ast.CallExpr
    for candidate,pkg:=range q.schedulerCalls{
        if p.SpanNode(candidate)!=i.Span{continue}
        source,_:=typedIRMethodSiteSourceOwner(b,f,candidate)
        if source==nil||source.Type!=pkg||call!=nil{return bad()}
        call=candidate
    }
    if call==nil{return bad()}
    source,_:=typedIRMethodSiteSourceOwner(b,f,call)
    if source==nil||source.Type==nil{return bad()}
    receipt,ok:=q.owners[source.Type]
    if !ok||receipt.gosched==0{return bad()}
    ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Closure!=0||ref.Origin!=fn||ref.Instance!=i.Instance||
        ref.Signature==nil||!types.Identical(ref.Signature,fn.Type()){return bad()}
    return nil
}

func(q *typedIRRuntimeTargetProvider) schedulerInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    // Preserve the existing shared runtime-target dispatcher seam. Version
    // is a distinct checked compile-time value leaf, not a scheduler grant.
    if q.versionSymbol(i.Symbol){return q.versionInstruction(e,i)}
    if !q.schedulerSymbol(i.Symbol){return "",false,nil}
    if e.p!=q.program{return "",true,fmt.Errorf("different prepared runtime.Gosched scheduler program")}
    if err:=q.checkSchedulerCall(e.fn,i);err!=nil{return "",true,err}
    return "std::thread::yield_now();\n",true,nil
}

// Only the same prepared source/graph receipt may admit this particular
// non-callback stock leaf in an ordinary generated concurrency command.
func(q *typedIRRuntimeTargetProvider) ownsConcurrencyLeaf(p *IRProgram,source,dep *types.Package)bool{
    if q==nil||q.program!=p||q.scheduler==nil||q.bindings==nil||q.bindings.Program!=p||!q.ownsStandardImport(source,dep){return false}
    // Preserve the exact pre-Version concurrency ownership predicate.
    // A Version-only source import is not a scheduler/concurrency grant.
    r:=q.owners[source]
    return r.goos+r.goarch>0||r.gosched>0
}

func(e irRustEmitter) concurrencyRuntimeLeaf()*typedIRRuntimeTargetProvider{
    if e.interfaces==nil||e.interfaces.stock==nil{return nil}
    s:=e.interfaces.stock
    if !s.matches(e.p,e.interfaces)||s.runtimeTarget==nil||s.runtimeTarget.scheduler==nil{return nil}
    return s.runtimeTarget
}
