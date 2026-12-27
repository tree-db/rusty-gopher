package compiler

import (
    "crypto/sha1"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Neutral source characterization: a new heterogeneous comparator
// fixture, not a callback provider or an application run.
func TestTypedIRBinarySearchFuncHeterogeneousSourceBoundary(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "slices"
type Key int16
type Record struct{Key Key; Mark int64}
type Rows []Record
var trace int64
func compare(row Record,target Key)int{
    trace=trace*17+row.Mark
    if row.Key<target{return -1}
    if row.Key>target{return 1}
    return 0
}
func direct(rows Rows,target Key){
    i,found:=slices.BinarySearchFunc(rows,target,compare)
    println(i,found,trace)
    slices.BinarySearchFunc(rows,target,compare)
}
func local(rows []Record,target int64){
    cmp:=func(row Record,target int64)int{
        trace=trace*31+row.Mark
        if int64(row.Key)<target{return -1}
        if int64(row.Key)>target{return 1}
        return 0
    }
    i,found:=slices.BinarySearchFunc(rows,target,cmp)
    println(i,found,trace)
}
func main(){
    direct(Rows{{Key:-8,Mark:2},{Key:3,Mark:5},{Key:3,Mark:7},{Key:9,Mark:11}},3)
    local([]Record{{Key:-7,Mark:13},{Key:4,Mark:17},{Key:12,Mark:19}},5)
}
`
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.invalid/heterogeneous-binary-search-source\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual selected checked profile")}
    pkg:=p.SourcePackage(1)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Files)!=1{t.Fatal("missing actual checked source")}
    var stock *types.Package
    for _,dep:=range pkg.Type.Imports(){if dep.Path()=="slices"{stock=dep}}
    if stock==nil||!stock.Complete()||!p.StockPaths["slices"]{t.Fatal("missing actual checked slices import")}
    public,ok:=stock.Scope().Lookup("BinarySearchFunc").(*types.Func)
    if !ok||public.Pkg()!=stock||public.Origin()!=public||public.Parent()!=stock.Scope(){t.Fatal("missing canonical BinarySearchFunc")}
    sig,ok:=public.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=3||sig.Params().Len()!=3||sig.Results().Len()!=2||
        !types.Identical(sig.Params().At(0).Type(),sig.TypeParams().At(0))||!types.Identical(sig.Params().At(1).Type(),sig.TypeParams().At(2))||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(1).Type(),types.Typ[types.Bool]){
        t.Fatal("different actual canonical heterogeneous signature")
    }
    declaredCmp,ok:=sig.Params().At(2).Type().(*types.Signature)
    if !ok||declaredCmp.Variadic()||declaredCmp.Params().Len()!=2||declaredCmp.Results().Len()!=1||
        !types.Identical(declaredCmp.Params().At(0).Type(),sig.TypeParams().At(1))||
        !types.Identical(declaredCmp.Params().At(1).Type(),sig.TypeParams().At(2))||
        !types.Identical(declaredCmp.Results().At(0).Type(),types.Typ[types.Int]){t.Fatal("different actual canonical comparator signature")}

    // Pin the actual selected sort.go file only. Re-check the exact
    // self-contained source declaration against Go's checker; the
    // other package sources/startup obligations are deliberately not
    // projected or granted by this diagnostic.
    meta,ok:=profile.packages["slices"]
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{t.Fatal(err)}
    expectedDir:=filepath.Join(root,"src","slices")
    actualDir,err:=filepath.EvalSymlinks(meta.Dir)
    if !ok||err!=nil||actualDir!=expectedDir||!meta.Standard||!meta.Goroot||meta.ImportPath!="slices"||meta.Name!="slices"||meta.ForTest!=""||meta.Export==""{t.Fatal("different selected slices metadata",err)}
    goFiles,err:=typedIRStockInventoryNames(expectedDir,meta.GoFiles,false)
    if err!=nil{t.Fatal(err)}
    compiled,err:=typedIRStockInventoryNames(expectedDir,profile.compiledGoFiles["slices"],true)
    if err!=nil{t.Fatal(err)}
    countSort:=func(names []string)int{n:=0;for _,name:=range names{if name=="sort.go"{n++}};return n}
    if countSort(goFiles)!=1||countSort(compiled)!=1{t.Fatal("different actual selected sort.go custody")}
    filename:=filepath.Join(expectedDir,"sort.go")
    stat,err:=os.Lstat(filename)
    canonical,resolveErr:=filepath.EvalSymlinks(filename)
    if err!=nil||!stat.Mode().IsRegular()||resolveErr!=nil||canonical!=filename{t.Fatal("noncanonical selected sort.go",err,resolveErr)}
    raw,err:=os.ReadFile(filename)
    if err!=nil{t.Fatal(err)}
    sum:=sha1.New();fmt.Fprintf(sum,"blob %d%c",len(raw),byte(0));sum.Write(raw)
    if fmt.Sprintf("%x",sum.Sum(nil))!="4f66e7bb3952f2f522a2f05c4e9146be1bd88e51"{t.Fatal("different pinned selected sort.go bytes")}
    fs:=token.NewFileSet()
    parsed,err:=parser.ParseFile(fs,filename,raw,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    var declaration *ast.FuncDecl
    for _,d:=range parsed.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&f.Name.Name=="BinarySearchFunc"{declaration=f}}
    if declaration==nil||declaration.Body==nil||len(declaration.Body.List)!=4{t.Fatal("different checked BinarySearchFunc source geometry")}
    only:=*parsed;only.Decls=[]ast.Decl{declaration};only.Imports=nil
    sourceInfo:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
    conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes}
    checked,err:=conf.Check("slices",fs,[]*ast.File{&only},sourceInfo)
    if err!=nil{t.Fatal(err)}
    checkedFn,ok:=checked.Scope().Lookup("BinarySearchFunc").(*types.Func)
    if !ok||sourceInfo.Defs[declaration.Name]!=checkedFn||!types.Identical(checkedFn.Type(),public.Type()){
        t.Fatal("different selected checked source signature")
    }
    checkedSig:=checkedFn.Type().(*types.Signature)
    x,target,cmp:=checkedSig.Params().At(0),checkedSig.Params().At(1),checkedSig.Params().At(2)
    uses:=func(e ast.Expr,o types.Object)bool{id,ok:=e.(*ast.Ident);return ok&&o!=nil&&sourceInfo.Uses[id]==o}
    defines:=func(e ast.Expr)types.Object{id,ok:=e.(*ast.Ident);if !ok{return nil};return sourceInfo.Defs[id]}
    constant:=func(e ast.Expr,want string)bool{v:=sourceInfo.Types[e].Value;return v!=nil&&v.ExactString()==want}
    nDecl,ok:=declaration.Body.List[0].(*ast.AssignStmt)
    if !ok||nDecl.Tok!=token.DEFINE||len(nDecl.Lhs)!=1||len(nDecl.Rhs)!=1{t.Fatal("different checked length declaration")}
    n:=defines(nDecl.Lhs[0])
    length,ok:=nDecl.Rhs[0].(*ast.CallExpr)
    if n==nil||!ok||len(length.Args)!=1||!uses(length.Fun,types.Universe.Lookup("len"))||!uses(length.Args[0],x){t.Fatal("different checked slice length")}
    bounds,ok:=declaration.Body.List[1].(*ast.AssignStmt)
    if !ok||bounds.Tok!=token.DEFINE||len(bounds.Lhs)!=2||len(bounds.Rhs)!=2||!constant(bounds.Rhs[0],"0")||!uses(bounds.Rhs[1],n){t.Fatal("different checked initial search bounds")}
    lo,hi:=defines(bounds.Lhs[0]),defines(bounds.Lhs[1])
    loop,ok:=declaration.Body.List[2].(*ast.ForStmt)
    if lo==nil||hi==nil||!ok||loop.Init!=nil||loop.Post!=nil||loop.Body==nil||len(loop.Body.List)!=2{t.Fatal("different checked lower-bound loop")}
    ordered,ok:=loop.Cond.(*ast.BinaryExpr)
    if !ok||ordered.Op!=token.LSS||!uses(ordered.X,lo)||!uses(ordered.Y,hi){t.Fatal("different checked lower-bound condition")}
    mid,ok:=loop.Body.List[0].(*ast.AssignStmt)
    if !ok||mid.Tok!=token.DEFINE||len(mid.Lhs)!=1||len(mid.Rhs)!=1{t.Fatal("different checked midpoint declaration")}
    h:=defines(mid.Lhs[0])
    signedMid,ok:=mid.Rhs[0].(*ast.CallExpr)
    if !ok||!uses(signedMid.Fun,types.Universe.Lookup("int"))||len(signedMid.Args)!=1{t.Fatal("different checked signed midpoint conversion")}
    shifted,ok:=signedMid.Args[0].(*ast.BinaryExpr)
    if !ok||shifted.Op!=token.SHR||!constant(shifted.Y,"1"){t.Fatal("different checked unsigned midpoint shift")}
    unsignedMid,ok:=shifted.X.(*ast.CallExpr)
    if !ok||!uses(unsignedMid.Fun,types.Universe.Lookup("uint"))||len(unsignedMid.Args)!=1{t.Fatal("different checked unsigned midpoint conversion")}
    sumBounds,ok:=unsignedMid.Args[0].(*ast.BinaryExpr)
    if !ok||sumBounds.Op!=token.ADD||!uses(sumBounds.X,lo)||!uses(sumBounds.Y,hi){t.Fatal("different checked midpoint bound sum")}
    compareAt:=func(expr ast.Expr,index types.Object)bool{
        call,ok:=expr.(*ast.CallExpr)
        if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2||!uses(call.Fun,cmp)||!uses(call.Args[1],target){return false}
        read,ok:=call.Args[0].(*ast.IndexExpr)
        return ok&&uses(read.X,x)&&uses(read.Index,index)
    }
    branch,ok:=loop.Body.List[1].(*ast.IfStmt)
    if h==nil||!ok||branch.Init!=nil||branch.Body==nil||len(branch.Body.List)!=1{t.Fatal("different checked midpoint comparator branch")}
    condition,ok:=branch.Cond.(*ast.BinaryExpr)
    if !ok||condition.Op!=token.LSS||!compareAt(condition.X,h)||!constant(condition.Y,"0"){t.Fatal("different exact comparator midpoint call")}
    advance,ok:=branch.Body.List[0].(*ast.AssignStmt)
    if !ok||advance.Tok!=token.ASSIGN||len(advance.Lhs)!=1||len(advance.Rhs)!=1||!uses(advance.Lhs[0],lo){t.Fatal("different checked lower advance")}
    add,ok:=advance.Rhs[0].(*ast.BinaryExpr)
    if !ok||add.Op!=token.ADD||!uses(add.X,h)||!constant(add.Y,"1"){t.Fatal("different checked lower advance expression")}
    other,ok:=branch.Else.(*ast.BlockStmt)
    if !ok||len(other.List)!=1{t.Fatal("different checked upper branch")}
    shrink,ok:=other.List[0].(*ast.AssignStmt)
    if !ok||shrink.Tok!=token.ASSIGN||len(shrink.Lhs)!=1||len(shrink.Rhs)!=1||!uses(shrink.Lhs[0],hi)||!uses(shrink.Rhs[0],h){t.Fatal("different checked upper shrink")}
    returned,ok:=declaration.Body.List[3].(*ast.ReturnStmt)
    if !ok||len(returned.Results)!=2||!uses(returned.Results[0],lo){t.Fatal("different checked returned index")}
    found,ok:=returned.Results[1].(*ast.BinaryExpr)
    if !ok||found.Op!=token.LAND{t.Fatal("different checked short-circuit final comparator")}
    within,ok:=found.X.(*ast.BinaryExpr)
    if !ok||within.Op!=token.LSS||!uses(within.X,lo)||!uses(within.Y,n){t.Fatal("different checked final index guard")}
    equal,ok:=found.Y.(*ast.BinaryExpr)
    if !ok||equal.Op!=token.EQL||!compareAt(equal.X,lo)||!constant(equal.Y,"0"){t.Fatal("different exact fresh final comparator call")}
    // Exactly two static calls to this actual comparator object: one
    // per visited midpoint, then a separate final call if lo<n.
    cmpUses:=0
    ast.Inspect(declaration.Body,func(node ast.Node)bool{if c,ok:=node.(*ast.CallExpr);ok&&uses(c.Fun,cmp){cmpUses++};return true})
    if cmpUses!=2{t.Fatal("different selected comparator invocation census",cmpUses)}

    // Actual authored source-site identity and concrete heterogeneous
    // signatures are bound to the same checked source pass as IR.
    file:=pkg.Files[0]
    var fileID IRFileID
    for j:=1;j<len(p.Files);j++{if p.Files[j].AST==file{
        if fileID!=0||p.Files[j].ID!=IRFileID(j)||p.Files[j].Package!=1||string(p.Files[j].Source)!=source{t.Fatal("different actual parser source custody")}
        fileID=p.Files[j].ID
    }}
    if fileID==0||p.Compiler==nil||p.Compiler.fs==nil{t.Fatal("missing actual parser source row")}
    tokenFile:=p.Compiler.fs.File(file.Pos())
    if tokenFile==nil{t.Fatal("missing actual parser token file")}
    record:=pkg.Type.Scope().Lookup("Record").Type()
    rows:=pkg.Type.Scope().Lookup("Rows").Type()
    key:=pkg.Type.Scope().Lookup("Key").Type()
    type site struct{sig *types.Signature; results int; comparator types.Object}
    sites:=map[IRSpan]site{}
    named,local:=0,0
    compareObject:=pkg.Type.Scope().Lookup("compare")
    if compareObject==nil{t.Fatal("missing actual named comparator")}
    sourceCall:=func(e ast.Expr,results int){
        call,ok:=e.(*ast.CallExpr);if !ok{return}
        sourceSelector,ok:=call.Fun.(*ast.SelectorExpr)
        if !ok||pkg.Info.Uses[sourceSelector.Sel]!=public{return}
        instance,ok:=pkg.Info.Instances[sourceSelector.Sel]
        actualSig,okSig:=pkg.Info.TypeOf(call.Fun).(*types.Signature)
        if !ok||!okSig||!types.Identical(instance.Type,actualSig)||instance.TypeArgs.Len()!=3||
            actualSig.Params().Len()!=3||actualSig.Results().Len()!=2||!types.Identical(actualSig.Results().At(0).Type(),types.Typ[types.Int])||
            !types.Identical(actualSig.Results().At(1).Type(),types.Typ[types.Bool])||!types.Identical(instance.TypeArgs.At(1),record){t.Fatal("different actual heterogeneous source callable")}
        args:=[]types.Type{instance.TypeArgs.At(0),instance.TypeArgs.At(1),instance.TypeArgs.At(2)}
        instantiated,err:=types.Instantiate(types.NewContext(),sig,args,true)
        if err!=nil||!types.Identical(instantiated,actualSig){t.Fatal("different actual three checked type arguments",err)}
        comparator,ok:=actualSig.Params().At(2).Type().(*types.Signature)
        if !ok||comparator.Params().Len()!=2||comparator.Results().Len()!=1||
            !types.Identical(comparator.Params().At(0).Type(),record)||!types.Identical(comparator.Params().At(1).Type(),args[2])||
            !types.Identical(comparator.Results().At(0).Type(),types.Typ[types.Int]){t.Fatal("different actual heterogeneous comparator")}
        if len(call.Args)!=3{t.Fatal("different actual source comparator argument census")}
        compareArg,ok:=call.Args[2].(*ast.Ident)
        if !ok{t.Fatal("different actual comparator source operand")}
        compareUse:=pkg.Info.Uses[compareArg]
        switch{
        case types.Identical(args[0],rows)&&types.Identical(args[2],key):
            if compareUse!=compareObject{t.Fatal("different actual named comparator operand object")}
            named++
        case types.Identical(args[0],types.NewSlice(record))&&types.Identical(args[2],types.Typ[types.Int64]):
            variable,ok:=compareUse.(*types.Var)
            if !ok||variable.Name()!="cmp"||variable.Pkg()!=pkg.Type{t.Fatal("different actual local comparator operand object")}
            local++
        default:t.Fatal("different actual heterogeneous source type arguments",args)
        }
        k:=IRSpan{File:fileID,Start:tokenFile.Offset(call.Pos()),End:tokenFile.Offset(call.End())}
        if _,exists:=sites[k];exists{t.Fatal("duplicate actual source comparator site")}
        sites[k]=site{actualSig,results,compareUse}
    }
    ast.Inspect(file,func(node ast.Node)bool{
        switch x:=node.(type){case *ast.AssignStmt:if len(x.Rhs)==1&&len(x.Lhs)==2{sourceCall(x.Rhs[0],2)}
        case *ast.ExprStmt:sourceCall(x.X,0)}
        return true
    })
    if named!=2||local!=1||len(sites)!=3{t.Fatal("different actual heterogeneous source sites",named,local,len(sites))}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal("actual callback source reachability:",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual callback source lowering:",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual callback source verification:",err)}
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=public{continue}
        expected,ok:=sites[i.Span]
        if !ok||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Type==0||int(i.Type)>=len(p.Types)||len(i.Inputs)!=3||
            len(i.Results)!=expected.results||!types.Identical(typedIRStockCallableSignature(p.Types[i.Type].Go),expected.sig){
            t.Fatal("different actual direct heterogeneous IR site",i.Span)
        }
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        for j,id:=range i.Inputs{
            if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
                !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Params().At(j).Type()){t.Fatal("different actual heterogeneous operand type",j)}
        }
        for j,id:=range i.Results{
            if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
                !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Results().At(j).Type()){t.Fatal("different actual heterogeneous result type",j)}
        }
        // The sampled third input must come from the same checked
        // source operand, not merely have the same signature.
        var producer *IRInstr
        for _,candidateBlock:=range f.Blocks{for j:=range candidateBlock.Instrs{
            candidate:=&candidateBlock.Instrs[j]
            for _,id:=range candidate.Results{if id==i.Inputs[2]{if producer!=nil{t.Fatal("duplicate actual comparator producer")};producer=candidate}}
        }}
        if producer==nil{t.Fatal("missing actual comparator producer")}
        switch expected.comparator.(type){
        case *types.Func:
            if producer.Op!=IRFuncRef||producer.Symbol==0||int(producer.Symbol)>=len(p.Symbols)||p.Symbols[producer.Symbol].Object!=expected.comparator{t.Fatal("different actual named comparator IR binding")}
        case *types.Var:
            if producer.Op!=IRLoad||len(producer.Places)!=1||producer.Places[0]==0||int(producer.Places[0])>=len(f.Places){t.Fatal("different actual local comparator IR load")}
            place:=f.Places[producer.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=expected.comparator{t.Fatal("different actual local comparator IR place")}
        default:t.Fatal("different actual source comparator object")
        }
        delete(sites,i.Span)
    }}}
    if len(sites)!=0{t.Fatal("missing actual heterogeneous direct IR sites",sites)}
    // Current typed emitter is diagnostic-only for this operation.
    // No native executable or generated Rust program runs here.
    defer func(){
        value:=recover();if value==nil{return}
        refusal,ok:=value.(Reject);if !ok{panic(value)}
        if refusal.Code!="typed-ir-unsupported"||refusal.Detail!="typed-ir external package initialization not yet lowered: slices"{t.Fatalf("different actual heterogeneous callback source refusal: %+v",refusal)}
        t.Logf("actual heterogeneous BinarySearchFunc source refusal: %+v",refusal)
    }()
    status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
    t.Fatalf("heterogeneous callback baseline unexpectedly returned %d",status)
}
