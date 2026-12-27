package compiler

import (
    "bytes"
    "context"
    "encoding/json"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
    "time"
)

// Isolated fresh ordinary source eligibility measurement for a
// canonical synchronous scalar Search predicate. This is not a
// stock provider implementation or a maintained expected-refusal
// test for the default branch, and no program is executed.
func TestTypedIROrdinaryScalarSortSearchSourceBoundary(t *testing.T){
    root:=t.TempDir()
    source:=filepath.Join(root,"source")
    if e:=os.Mkdir(source,0700);e!=nil{t.Fatal(e)}
    files:=map[string]string{
        "go.mod":"module example.test/ordinarysortsearchboundary\n\ngo 1.26.0\n",
        "main.go":`package main
import "sort"
func find(n,threshold int) int {
    return sort.Search(n,func(i int) bool { return i>=threshold })
}
func main(){println(find(0,2),find(8,3),find(8,10),find(8,-1))}
`,
    }
    for name,body:=range files{if e:=os.WriteFile(filepath.Join(source,name),[]byte(body),0600);e!=nil{t.Fatal(e)}}
    p,e:=loadTypedIR(source,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil{t.Fatal("actual checked ordinary Search source",e)}
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{t.Fatal("actual selected source package")}
    var sortPkg *types.Package
    for _,dep:=range owner.Type.Imports(){if dep.Path()=="sort"{if sortPkg!=nil{t.Fatal("duplicate actual sort owner")};sortPkg=dep}}
    if sortPkg==nil||!p.StockPaths["sort"]||p.packageIDs[sortPkg]!=0{t.Fatal("actual selected external standard sort identity")}
    meta,ok:=p.StockProfile.packages["sort"]
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!="sort"{t.Fatal("actual selected stock sort metadata")}
    search,ok:=sortPkg.Scope().Lookup("Search").(*types.Func)
    if !ok||search==nil||search.Pkg()!=sortPkg||search.Origin()!=search{t.Fatal("actual canonical Search object")}
    sig,ok:=search.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=2||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]){
        t.Fatal("actual canonical Search signature")
    }
    cb,ok:=sig.Params().At(1).Type().(*types.Signature)
    if !ok||cb.Recv()!=nil||cb.Variadic()||cb.Params().Len()!=1||cb.Results().Len()!=1||
        !types.Identical(cb.Params().At(0).Type(),types.Typ[types.Int])||
        !types.Identical(cb.Results().At(0).Type(),types.Typ[types.Bool]){t.Fatal("actual stock scalar predicate signature")}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary Search checked graph",e)}
    find:=typedIRNamedFunction(t,owner,"find")
    decl:=b.Graph.decls[find].decl
    if decl==nil||decl.Body==nil||len(decl.Type.Params.List)!=1||len(decl.Type.Params.List[0].Names)!=2||
        len(decl.Body.List)!=1{t.Fatal("actual checked helper source shape")}
    info:=owner.Info
    nObj,ok:=info.Defs[decl.Type.Params.List[0].Names[0]].(*types.Var)
    threshold,ok2:=info.Defs[decl.Type.Params.List[0].Names[1]].(*types.Var)
    ret,ok3:=decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||!ok2||!ok3||len(ret.Results)!=1||nObj==threshold{t.Fatal("actual distinct helper formals and return")}
    site,ok:=ret.Results[0].(*ast.CallExpr)
    if !ok||len(site.Args)!=2||site.Ellipsis.IsValid(){t.Fatal("actual direct source Search call")}
    selector,ok:=site.Fun.(*ast.SelectorExpr)
    if !ok||info.Uses[selector.Sel]!=search||info.Selections[selector]!=nil{t.Fatal("actual checked canonical selector")}
    qualifier,ok:=selector.X.(*ast.Ident)
    if !ok{t.Fatal("actual stock qualifier")}
    imported,ok:=info.Uses[qualifier].(*types.PkgName)
    nArg,ok2:=site.Args[0].(*ast.Ident)
    literal,ok3:=site.Args[1].(*ast.FuncLit)
    if !ok||imported.Imported()!=sortPkg||!ok2||info.Uses[nArg]!=nObj||!ok3||
        !types.Identical(info.TypeOf(literal),cb)||len(literal.Type.Params.List)!=1||
        len(literal.Type.Params.List[0].Names)!=1||len(literal.Body.List)!=1{
        t.Fatal("actual selected source n and local scalar predicate")
    }
    index,ok:=info.Defs[literal.Type.Params.List[0].Names[0]].(*types.Var)
    predRet,ok2:=literal.Body.List[0].(*ast.ReturnStmt)
    if !ok||!ok2||len(predRet.Results)!=1{t.Fatal("actual predicate parameter and return")}
    comparison,ok:=predRet.Results[0].(*ast.BinaryExpr)
    if !ok||comparison.Op!=token.GEQ{t.Fatal("actual checked scalar threshold relation")}
    left,ok:=comparison.X.(*ast.Ident)
    right,ok2:=comparison.Y.(*ast.Ident)
    if !ok||!ok2||info.Uses[left]!=index||info.Uses[right]!=threshold||
        !types.Identical(info.TypeOf(comparison),types.Typ[types.Bool]){
        t.Fatal("actual exact source comparison objects")
    }
    var inst *typedIRInstance
    for _,actual:=range b.Graph.Instances(){if actual!=nil&&actual.Origin==find{
        if inst!=nil{t.Fatal("actual unique ordinary helper frame")};inst=actual
    }}
    if inst==nil||inst.Decl!=decl{t.Fatal("actual selected helper graph frame")}
    reference,ok:=b.Graph.Resolve(inst.ID,site.Fun)
    if !ok||reference.Kind!=typedIRDirectFunction||reference.Origin!=search||!types.Identical(reference.Signature,sig){
        t.Fatal("actual checked direct external Search function reference")
    }
    external:=b.Graph.Instance(reference.Instance)
    if external==nil||!external.External||external.Origin!=search||!types.Identical(external.Signature,sig){
        t.Fatal("actual selected external stock callable")
    }
    closureID:=b.Graph.closureIDs[inst.ID][literal]
    closure:=b.Graph.Closure(closureID)
    if closure==nil||closure.Instance!=inst.ID||closure.Package!=owner||closure.Literal!=literal||
        closure.Parent!=0||len(closure.Captures)!=1||closure.Captures[0].Var!=threshold||
        !types.Identical(closure.Signature,cb){t.Fatal("actual exact selected synchronous scalar predicate capture")}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary Search lower before provider eligibility",e)}
    f:=p.Function(b.functions[inst.ID])
    cf:=p.Function(b.closures[closureID])
    if f==nil||f.Decl!=decl||len(f.Params)!=2||p.Symbols[f.Params[0]].Object!=nObj||
        p.Symbols[f.Params[1]].Object!=threshold||cf==nil||cf.Closure!=closureID||len(cf.Params)!=1||len(cf.Captures)!=1||
        p.Symbols[cf.Params[0]].Object!=index||p.Symbols[cf.Captures[0]].Object!=threshold{
        t.Fatal("actual selected concrete ordinary helper/predicate frames")
    }
    findOp:=func(frame *IRFunction,op IROp,node ast.Node)IRInstr{
        var found IRInstr
        count:=0
        for _,bb:=range frame.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Op==op&&i.Span==p.SpanNode(node){found=i;count++}
        }}
        if count!=1{t.Fatalf("actual unique source operation %v count %d",op,count)}
        return found
    }
    slotPlace:=func(frame *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
        if id==0||int(id)>=len(frame.Places){return false}
        pl:=frame.Places[id]
        return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0
    }
    callIR:=findOp(f,IRCall,site)
    nLoad:=findOp(f,IRLoad,nArg)
    closureIR:=findOp(f,IRMakeClosure,literal)
    if callIR.Symbol==0||p.Symbols[callIR.Symbol].Object!=search||callIR.Instance!=reference.Instance||callIR.Callee!=0||
        len(callIR.Inputs)!=2||len(callIR.Results)!=1||
        len(nLoad.Places)!=1||!slotPlace(f,nLoad.Places[0],f.Params[0])||len(nLoad.Results)!=1||nLoad.Results[0]!=callIR.Inputs[0]||
        closureIR.Closure!=closureID||len(closureIR.Results)!=1||closureIR.Results[0]!=callIR.Inputs[1]||
        len(closureIR.Places)!=1||!slotPlace(f,closureIR.Places[0],f.Params[1]){
        t.Fatal("actual Search direct call consumes sampled n and checked threshold predicate")
    }
    lLoad:=findOp(cf,IRLoad,left)
    rLoad:=findOp(cf,IRLoad,right)
    pred:=findOp(cf,IRBinary,comparison)
    if len(lLoad.Places)!=1||!slotPlace(cf,lLoad.Places[0],cf.Params[0])||
        len(rLoad.Places)!=1||!slotPlace(cf,rLoad.Places[0],cf.Captures[0])||
        len(lLoad.Results)!=1||len(rLoad.Results)!=1||pred.Token!=token.GEQ||
        len(pred.Inputs)!=2||len(pred.Results)!=1||pred.Inputs[0]!=lLoad.Results[0]||pred.Inputs[1]!=rLoad.Results[0]{
        t.Fatal("actual predicate comparison reads the checked index and captured threshold")
    }
    returns,callbackReturns:=0,0
    for _,bb:=range f.Blocks[1:]{if bb.Term.Kind==IRReturn&&bb.Term.Span==p.SpanNode(ret)&&
        len(bb.Term.Inputs)==1&&bb.Term.Inputs[0]==callIR.Results[0]{returns++}}
    for _,bb:=range cf.Blocks[1:]{if bb.Term.Kind==IRReturn&&bb.Term.Span==p.SpanNode(predRet)&&
        len(bb.Term.Inputs)==1&&bb.Term.Inputs[0]==pred.Results[0]{callbackReturns++}}
    if returns!=1||callbackReturns!=1||len(p.Compiler.files["src/go/main.rs"])!=0{
        t.Fatal("actual checked caller/predicate returns before any generated source")
    }

    // The current ordinary production CLI's source eligibility only.
    // This is a fresh compiler subprocess, never a generated or Go
    // application execution.
    binary,e:=os.Executable();if e!=nil{t.Fatal(e)}
    out:=filepath.Join(root,"output")
    ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
    cmd:=exec.CommandContext(ctx,binary,"-test.run=^TestTypedIROrdinaryScalarSortSearchBoundaryCLIChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
    cmd.Env=append(os.Environ(),"RG_ORDINARY_SCALAR_SORT_SEARCH_SOURCE_CHILD=1")
    var stdout,stderr bytes.Buffer
    cmd.Stdout,cmd.Stderr=&stdout,&stderr
    e=cmd.Run()
    status,ok:=e.(*exec.ExitError)
    if ctx.Err()!=nil||!ok||status.ExitCode()!=2||stdout.Len()!=0{
        t.Fatalf("different actual ordinary Search source eligibility outcome: %v %v %s %s",ctx.Err(),e,stdout.Bytes(),stderr.Bytes())
    }
    var refusal Reject
    if e=json.Unmarshal(stderr.Bytes(),&refusal);e!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="typed-ir external package initialization not yet lowered: sort"{
        t.Fatalf("different actual first Search source eligibility barrier: %v %s",e,stderr.Bytes())
    }
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("unexpected published generated output",e)}
    for path,body:=range files{
        actual,e:=os.ReadFile(filepath.Join(source,path));if e!=nil||string(actual)!=body{t.Fatal("actual unchanged authored input",path,e)}
    }
}

func TestTypedIROrdinaryScalarSortSearchBoundaryCLIChild(t *testing.T){
    if os.Getenv("RG_ORDINARY_SCALAR_SORT_SEARCH_SOURCE_CHILD")!="1"{return}
    for i,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[i+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}
