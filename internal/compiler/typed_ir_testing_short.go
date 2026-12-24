package compiler

import (
    "fmt"
    "go/types"
)

// The actual original unit-test driver explicitly selects this one
// post-init generated harness profile, paired with ordinary Go test
// flags (no -test.short). This is not a general Go flag parser or a
// command-mode constant.
type typedIRTestingFlagProfile uint8

const typedIRTestingDefaultFlags typedIRTestingFlagProfile = 1

type typedIRTestingShortSite struct {
    function *IRFunction
    result IRValueID
}

type typedIRTestingShortReceipt struct {
    fn *IRFunction
    symbol IRSymbolID
    instance IRInstanceID
    typ IRTypeID
    result IRValueID
    span IRSpan
    block,index int
}

type typedIRTestingShortPlan struct {
    program *IRProgram
    owner *typedIRInterfacePlanner
    stock *preparedTypedIRStock
    profile typedIRTestingFlagProfile
    sites map[typedIRTestingShortSite]*typedIRTestingShortReceipt
}

func typedIRTestingShortObject(p *IRProgram,id IRSymbolID)*types.Func{
    if testingNamedOwner(p)==nil||id==0||int(id)>=len(p.Symbols)||!p.StockPaths["testing"]{return nil}
    fn,_:=p.Symbols[id].Object.(*types.Func)
    canonical,_:=p.TestingPackage.Scope().Lookup("Short").(*types.Func)
    if fn==nil||canonical==nil||fn!=canonical||fn.Pkg()!=p.TestingPackage{return nil}
    return fn
}

func(r *typedIRTestingShortReceipt) sameOp(i IRInstr)bool{
    return r!=nil&&i.Op==IRCall&&i.Symbol==r.symbol&&i.Instance==r.instance&&i.Type==r.typ&&
        i.Span==r.span&&i.Callee==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&
        len(i.Inputs)==0&&len(i.Places)==0&&len(i.FieldPath)==0&&!i.Spread&&!i.Ellipsis&&
        len(i.Results)==1&&i.Results[0]==r.result
}

func(r *typedIRTestingShortReceipt) matches(p *IRProgram,f *IRFunction,i IRInstr)bool{
    return r!=nil&&p!=nil&&f!=nil&&p.Function(f.Symbol)==f&&r.fn==f&&r.sameOp(i)&&
        r.block>0&&r.block<len(f.Blocks)&&f.Blocks[r.block].ID==IRBlockID(r.block)&&
        r.index>=0&&r.index<len(f.Blocks[r.block].Instrs)&&
        r.sameOp(f.Blocks[r.block].Instrs[r.index])
}

// Check the original test-profile startup's possible ordinary local
// invocations. Direct calls, deferred calls and actual local callable
// constructors are edges (a constructed value may be invoked before
// flags are parsed). An unresolved invocation or external provider
// that might call back from startup is not an independence proof.
// Test-side traversal grants reachability only from the same actual
// local edges, never all methods by a matching type or name.
func typedIRTestingShortReach(p *IRProgram,roots []IRSymbolID,startup bool)(map[IRSymbolID]bool,bool,error){
    seen:=map[IRSymbolID]bool{}
    work:=append([]IRSymbolID(nil),roots...)
    unknown:=false
    push:=func(id IRSymbolID)bool{
        f:=p.Function(id)
        if f==nil||f.Symbol!=id{return false}
        if !seen[id]{work=append(work,id)}
        return true
    }
    knownBuiltin:=func(id IRSymbolID)bool{
        if id==0||int(id)>=len(p.Symbols){return false}
        b,_:=p.Symbols[id].Object.(*types.Builtin)
        if b==nil||types.Universe.Lookup(b.Name())!=b{return false}
        // These actual ordinary effect/value builtins cannot invoke
        // a Go callable. Other unresolved calls remain conservative.
        switch b.Name(){
        case "print","println","min","max","clear","copy","delete":return true
        }
        return false
    }
    for head:=0;head<len(work);head++{
        id:=work[head]
        if seen[id]{continue}
        f:=p.Function(id)
        if id==0||f==nil||f.Symbol!=id||f.Entry==0||int(f.Entry)>=len(f.Blocks){
            return nil,false,fmt.Errorf("testing.Short lacks actual reachable local body")
        }
        seen[id]=true
        if f.ManualAdapter!=0{
            // The selected existing ordinary test route excludes
            // manual bodies; never infer calls from their opaque ABI.
            if startup{unknown=true}
            continue
        }
        for j:=1;j<len(f.Blocks);j++{
            block:=f.Blocks[j]
            if block.ID!=IRBlockID(j){return nil,false,fmt.Errorf("testing.Short graph has invalid actual block")}
            for _,i:=range block.Instrs{
                switch i.Op{
                case IRCall,IRDefer:
                    if i.Callee==0&&(push(i.Symbol)||knownBuiltin(i.Symbol)){continue}
                    // Direct ordinary external effects might invoke a
                    // Go callback; no blanket native purity granted.
                    if startup{unknown=true}
                case IRFuncRef,IRMethodRef:
                    // Constructing a local callable makes its body a
                    // conservative possible callee. A native ref alone
                    // performs no invocation; a later indirect call
                    // is the unknown case above.
                    push(i.Symbol)
                case IRMakeClosure:
                    if !push(i.Symbol){
                        return nil,false,fmt.Errorf("testing.Short graph has missing actual closure body")
                    }
                case IRCallInterface,IRRangeFuncCall,IRManualInvoke:
                    if startup{unknown=true}
                }
            }
        }
    }
    return seen,unknown,nil
}

func typedIRTestingShortRoots(p *IRProgram)(tests,startup []IRSymbolID,err error){
    if p==nil||testingNamedOwner(p)==nil||len(p.TestRoots)==0||p.Entry!=0||
        p.manualPlan!=nil||p.TestingGoVersion!="go1.26.3"||len(p.TestingProfile)==0{
        return nil,nil,fmt.Errorf("testing.Short requires the actual original unit-test profile")
    }
    for _,test:=range p.TestRoots{
        f:=p.Function(test.Symbol)
        if test.Object==nil||test.Symbol==0||int(test.Symbol)>=len(p.Symbols)||f==nil||
            f.Symbol!=test.Symbol||f.Package!=test.Package||f.File!=test.File||
            len(f.Params)!=1||len(f.Results)!=0||f.Receiver!=0||
            p.Symbols[test.Symbol].Object!=test.Object||
            f.Params[0]==0||int(f.Params[0])>=len(p.Symbols)||p.Symbols[f.Params[0]].Type==0||
            int(p.Symbols[f.Params[0]].Type)>=len(p.Types)||
            !testingActualHandle(p,p.Types[p.Symbols[f.Params[0]].Type].Go){
            return nil,nil,fmt.Errorf("testing.Short lacks an actual bound Test root")
        }
        tests=append(tests,test.Symbol)
    }
    // These are the exact source package initializers and explicit
    // init functions executed by writePackageInitializers before the
    // generated ordinary active Test roots.
    for _,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages)||p.Packages[id].ID!=id{
            return nil,nil,fmt.Errorf("testing.Short lacks actual package initialization order")
        }
        pkg:=p.Packages[id]
        if pkg.InitFunction!=0{startup=append(startup,pkg.InitFunction)}
        startup=append(startup,pkg.InitFuncs...)
    }
    return tests,startup,nil
}

// Run after actual Test root binding and convergence of the dynamic
// source/callable graph. The normal unit-test driver alone selects the
// default-flags profile, never a general command or a -short request.
func prepareTypedIRTestingShort(q *typedIRInterfacePlanner,b *typedIRInstanceBindings,profile typedIRTestingFlagProfile)error{
    if q==nil||q.program==nil{return fmt.Errorf("missing actual testing.Short planner")}
    p:=q.program
    found:=false
    for _,row:=range p.Symbols{
        if typedIRTestingShortObject(p,row.ID)!=nil{found=true;break}
    }
    if !found{return nil} // unrelated test programs keep the existing route
    var pending []*typedIRTestingShortReceipt
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2{return fmt.Errorf("testing.Short graph differs from actual function table")}
        for bi,block:=range f.Blocks[1:]{for oi,i:=range block.Instrs{
            fn:=typedIRTestingShortObject(p,i.Symbol)
            if fn==nil{continue}
            if len(i.Results)!=1{
                return irUnsupported(i.Span,"testing.Short requires a checked direct bool result")
            }
            r:=&typedIRTestingShortReceipt{fn:f,symbol:i.Symbol,instance:i.Instance,typ:i.Type,
                result:i.Results[0],span:i.Span,block:bi+1,index:oi}
            if i.Instance==0||i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||
                !r.matches(p,f,i){
                return irUnsupported(i.Span,"testing.Short requires its actual direct canonical call")
            }
            declaration,actual:=typedIRStockFunctionSignatures(fn,p.Types[i.Type].Go)
            result,err:=irInterfaceValueType(p,f,r.result);if err!=nil{return err}
            if declaration==nil||actual==nil||declaration.Variadic()||
                declaration.Params().Len()!=0||declaration.Results().Len()!=1||
                !types.Identical(declaration.Results().At(0).Type(),types.Typ[types.Bool])||
                !types.Identical(declaration,actual)||!types.Identical(result,types.Typ[types.Bool]){
                return irUnsupported(i.Span,"testing.Short lacks its actual canonical signature")
            }
            pending=append(pending,r)
        }}
    }
    if len(pending)==0{return nil}
    if profile!=typedIRTestingDefaultFlags||q.testingShort!=nil||q.stock==nil||
        !q.stock.matches(p,q)||q.stock.bindings!=b||b==nil||b.Program!=p{
        return fmt.Errorf("testing.Short lacks the actual default original test profile")
    }
    tests,startup,err:=typedIRTestingShortRoots(p);if err!=nil{return err}
    fromTests,_,err:=typedIRTestingShortReach(p,tests,false);if err!=nil{return err}
    fromStartup,unknown,err:=typedIRTestingShortReach(p,startup,true);if err!=nil{return err}
    plan:=&typedIRTestingShortPlan{program:p,owner:q,stock:q.stock,profile:profile,
        sites:map[typedIRTestingShortSite]*typedIRTestingShortReceipt{}}
    for _,r:=range pending{
        f:=r.fn
        i:=f.Blocks[r.block].Instrs[r.index]
        if unknown||fromStartup[f.Symbol]||!fromTests[f.Symbol]{
            return irUnsupported(i.Span,"testing.Short requires proved post-initialization Test reachability")
        }
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil||!p.testingOwnsStandardImport(source.Type,p.TestingPackage){
            return irUnsupported(i.Span,"testing.Short lacks the actual original testing import")
        }
        if err=q.stock.checkExternalInstance(i);err!=nil{return err}
        site:=typedIRTestingShortSite{function:f,result:r.result}
        if plan.sites[site]!=nil{return fmt.Errorf("nonunique actual testing.Short call site")}
        plan.sites[site]=r
    }
    q.testingShort=plan
    return nil
}

func(e irRustEmitter) testingShortInstruction(i IRInstr)(string,bool,error){
    if typedIRTestingShortObject(e.p,i.Symbol)==nil{return "",false,nil}
    fail:=func()(string,bool,error){
        return "",true,irUnsupported(i.Span,"testing.Short lacks actual default post-init testing profile authority")
    }
    q:=e.interfaces
    if q==nil||q.testingShort==nil||q.stock==nil||!q.stock.matches(e.p,q)||e.fn==nil||
        len(i.Results)!=1{return fail()}
    plan:=q.testingShort
    if plan.program!=e.p||plan.owner!=q||plan.stock!=q.stock||plan.profile!=typedIRTestingDefaultFlags{return fail()}
    r:=plan.sites[typedIRTestingShortSite{function:e.fn,result:i.Results[0]}]
    if !r.matches(e.p,e.fn,i)||q.stock.checkExternalInstance(i)!=nil{return fail()}
    source:=e.p.SourcePackage(e.fn.Package)
    if source==nil||source.Type==nil||!e.p.testingOwnsStandardImport(source.Type,e.p.TestingPackage){return fail()}
    return e.value(r.result)+" = crate::go_testing::short_default();\n",true,nil
}
