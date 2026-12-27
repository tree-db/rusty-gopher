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

// Fresh direct comparable source baseline for the selected Compact declaration. No provider/startup grant, no callback,
// allocation/capacity operation, Go or Rust application execution.
func TestTypedIRSlicesCompactComparableSourceBoundary(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "slices"
type FileID uint32
type IDs []FileID
func compactIDs(x IDs) IDs{
    y:=slices.Compact(x)
    slices.Compact(x)
    return y
}
func compactWide(x []uint64) []uint64{return slices.Compact(x)}
func compactSigned(x []int64) []int64{return slices.Compact(x)}
func main(){
    backing:=IDs{99,3,3,7,7,88}
    returned:=slices.Compact(backing[1:5])
    println(len(returned),cap(returned),backing[0],backing[5])
    var absent IDs
    println(len(compactIDs(absent)),len(compactIDs(IDs{})))
    println(len(compactWide([]uint64{9223372036854775808,9223372036854775808,18446744073709551615})))
    println(len(compactSigned([]int64{-9,-9,0,4})))
}
`
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.invalid/ordinary-slices-compact-source\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual selected Go profile")}
    pkg:=p.SourcePackage(1)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Files)!=1{t.Fatal("missing actual checked source")}
    var stock *types.Package
    for _,dep:=range pkg.Type.Imports(){if dep.Path()=="slices"{stock=dep}}
    if stock==nil||!stock.Complete()||!p.StockPaths["slices"]{t.Fatal("missing actual checked slices import")}
    fnMap:=map[string]*types.Func{}
    for _,name:=range []string{"Compact"}{
        fn,ok:=stock.Scope().Lookup(name).(*types.Func)
        if !ok||fn.Pkg()!=stock||fn.Origin()!=fn||fn.Parent()!=stock.Scope(){t.Fatal("different actual checked comparable function",name)}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=2||sig.Params().Len()!=1||sig.Results().Len()!=1||
            !types.Identical(sig.Params().At(0).Type(),sig.TypeParams().At(0))||
            !types.Identical(sig.TypeParams().At(1).Constraint(),types.Universe.Lookup("comparable").Type())||
            !types.Identical(sig.Results().At(0).Type(),sig.TypeParams().At(0)){t.Fatal("different checked comparable signature",name)}
        fnMap[name]=fn
    }

    // Pin and check only the actual selected source file and its one
    // self-contained declaration; this is not package effect custody.
    meta,ok:=profile.packages["slices"]
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{t.Fatal(err)}
    expectedDir:=filepath.Join(root,"src","slices")
    resolved,err:=filepath.EvalSymlinks(meta.Dir)
    if !ok||err!=nil||resolved!=expectedDir||!meta.Standard||!meta.Goroot||meta.ImportPath!="slices"||meta.Name!="slices"||meta.ForTest!=""||meta.Export==""{t.Fatal("different selected slices metadata",err)}
    selected,err:=typedIRStockInventoryNames(expectedDir,meta.GoFiles,false)
    if err!=nil{t.Fatal(err)}
    compiled,err:=typedIRStockInventoryNames(expectedDir,profile.compiledGoFiles["slices"],true)
    if err!=nil{t.Fatal(err)}
    count:=func(files []string)int{n:=0;for _,name:=range files{if name=="slices.go"{n++}};return n}
    if count(selected)!=1||count(compiled)!=1{t.Fatal("missing exact selected slices.go")}
    filename:=filepath.Join(expectedDir,"slices.go")
    stat,err:=os.Lstat(filename)
    resolved,resErr:=filepath.EvalSymlinks(filename)
    if err!=nil||!stat.Mode().IsRegular()||resErr!=nil||resolved!=filename{t.Fatal("noncanonical selected slices.go",err,resErr)}
    raw,err:=os.ReadFile(filename)
    if err!=nil{t.Fatal(err)}
    sum:=sha1.New();fmt.Fprintf(sum,"blob %d%c",len(raw),byte(0));sum.Write(raw)
    if fmt.Sprintf("%x",sum.Sum(nil))!="c68962a9f6c2358e1ba2190e79f3cd216e4a36c6"{t.Fatal("different pinned selected slices.go bytes")}
    fs:=token.NewFileSet()
    selectedFile,err:=parser.ParseFile(fs,filename,raw,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    var decls []ast.Decl
    bodies:=map[string]*ast.FuncDecl{}
    for _,d:=range selectedFile.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&fnMap[f.Name.Name]!=nil{
        if f.Recv!=nil||f.Body==nil||bodies[f.Name.Name]!=nil{t.Fatal("different selected direct source declaration")}
        bodies[f.Name.Name]=f;decls=append(decls,f)
    }}
    if len(decls)!=1{t.Fatal("missing exact selected comparable roots")}
    only:=*selectedFile;only.Decls=decls;only.Imports=nil
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
    config:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes}
    checked,err:=config.Check("slices",fs,[]*ast.File{&only},info)
    if err!=nil{t.Fatal(err)}
    for name,decl:=range bodies{
        obj,ok:=checked.Scope().Lookup(name).(*types.Func)
        if !ok||info.Defs[decl.Name]!=obj||!types.Identical(obj.Type(),fnMap[name].Type()){t.Fatal("different source checked generic identity",name)}
    }
    uses:=func(e ast.Expr,o types.Object)bool{id,ok:=e.(*ast.Ident);return ok&&o!=nil&&info.Uses[id]==o}
    constant:=func(e ast.Expr,v string)bool{c:=info.Types[e].Value;return c!=nil&&c.ExactString()==v}
    compact:=bodies["Compact"]
    cs:=checked.Scope().Lookup("Compact").Type().(*types.Signature)
    rootSlice:=cs.Params().At(0)
    if len(compact.Body.List)!=3{t.Fatal("different actual Compact declaration geometry")}
    returned:=func(stmt ast.Stmt,formal types.Object)bool{
        r,ok:=stmt.(*ast.ReturnStmt)
        return ok&&len(r.Results)==1&&uses(r.Results[0],formal)
    }
    length:=func(e ast.Expr,formal types.Object)bool{
        call,ok:=e.(*ast.CallExpr)
        return ok&&len(call.Args)==1&&!call.Ellipsis.IsValid()&&uses(call.Fun,types.Universe.Lookup("len"))&&uses(call.Args[0],formal)
    }
    short,ok:=compact.Body.List[0].(*ast.IfStmt)
    if !ok||short.Init!=nil||short.Else!=nil||short.Body==nil||len(short.Body.List)!=1||!returned(short.Body.List[0],rootSlice){t.Fatal("different actual Compact short identity return")}
    n,ok:=short.Cond.(*ast.BinaryExpr)
    if !ok||n.Op!=token.LSS||!length(n.X,rootSlice)||!constant(n.Y,"2"){t.Fatal("different actual Compact short length condition")}
    loopIndex:=func(loop *ast.ForStmt,formal types.Object) types.Object{
        if loop==nil||loop.Body==nil{return nil}
        init,ok:=loop.Init.(*ast.AssignStmt)
        if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1||!constant(init.Rhs[0],"1"){return nil}
        id,ok:=init.Lhs[0].(*ast.Ident)
        if !ok{return nil}
        obj:=info.Defs[id]
        cond,ok:=loop.Cond.(*ast.BinaryExpr)
        if !ok||cond.Op!=token.LSS||!uses(cond.X,obj)||!length(cond.Y,formal){return nil}
        post,ok:=loop.Post.(*ast.IncDecStmt)
        if !ok||post.Tok!=token.INC||!uses(post.X,obj){return nil}
        return obj
    }
    pair:=func(e ast.Expr,formal,pos types.Object,previous bool)bool{
        idx,ok:=e.(*ast.IndexExpr)
        if !ok||!uses(idx.X,formal){return false}
        if !previous{return uses(idx.Index,pos)}
        prev,ok:=idx.Index.(*ast.BinaryExpr)
        return ok&&prev.Op==token.SUB&&uses(prev.X,pos)&&constant(prev.Y,"1")
    }
    checkedCompare:=func(e ast.Expr,op token.Token,formal,pos types.Object)bool{
        b,ok:=e.(*ast.BinaryExpr)
        return ok&&b.Op==op&&pair(b.X,formal,pos,false)&&pair(b.Y,formal,pos,true)
    }
    tail:=func(e ast.Expr,formal,pos types.Object,low bool)bool{
        v,ok:=e.(*ast.SliceExpr)
        if !ok||v.Slice3||v.Max!=nil||!uses(v.X,formal){return false}
        if low{return v.High==nil&&uses(v.Low,pos)}
        return v.Low==nil&&uses(v.High,pos)
    }
    scan,ok:=compact.Body.List[1].(*ast.ForStmt)
    if !ok{t.Fatal("missing checked Compact scan")}
    k:=loopIndex(scan,rootSlice)
    if k==nil||len(scan.Body.List)!=1{t.Fatal("different actual Compact outer scan")}
    duplicate,ok:=scan.Body.List[0].(*ast.IfStmt)
    if !ok||duplicate.Init!=nil||duplicate.Else!=nil||duplicate.Body==nil||len(duplicate.Body.List)!=4||
        !checkedCompare(duplicate.Cond,token.EQL,rootSlice,k){t.Fatal("different actual first adjacent duplicate branch")}
    rest,ok:=duplicate.Body.List[0].(*ast.AssignStmt)
    if !ok||rest.Tok!=token.DEFINE||len(rest.Lhs)!=1||len(rest.Rhs)!=1||!tail(rest.Rhs[0],rootSlice,k,true){t.Fatal("different actual Compact remainder descriptor")}
    restID,ok:=rest.Lhs[0].(*ast.Ident)
    if !ok||info.Defs[restID]==nil{t.Fatal("missing checked Compact remainder identity")}
    remainder:=info.Defs[restID]
    second,ok:=duplicate.Body.List[1].(*ast.ForStmt)
    if !ok{t.Fatal("missing actual Compact second scan")}
    k2:=loopIndex(second,remainder)
    if k2==nil||len(second.Body.List)!=1{t.Fatal("different actual Compact remainder scan")}
    distinct,ok:=second.Body.List[0].(*ast.IfStmt)
    if !ok||distinct.Init!=nil||distinct.Else!=nil||distinct.Body==nil||len(distinct.Body.List)!=2||
        !checkedCompare(distinct.Cond,token.NEQ,remainder,k2){t.Fatal("different actual Compact survivor comparison")}
    assign,ok:=distinct.Body.List[0].(*ast.AssignStmt)
    if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||
        !pair(assign.Lhs[0],rootSlice,k,false)||!pair(assign.Rhs[0],remainder,k2,false){t.Fatal("different actual Compact same backing survivor move")}
    increment,ok:=distinct.Body.List[1].(*ast.IncDecStmt)
    if !ok||increment.Tok!=token.INC||!uses(increment.X,k){t.Fatal("different checked Compact kept position")}
    clearStmt,ok:=duplicate.Body.List[2].(*ast.ExprStmt)
    if !ok{t.Fatal("missing actual Compact clearing")}
    clearCall,ok:=clearStmt.X.(*ast.CallExpr)
    if !ok||len(clearCall.Args)!=1||clearCall.Ellipsis.IsValid()||!uses(clearCall.Fun,types.Universe.Lookup("clear"))||
        !tail(clearCall.Args[0],rootSlice,k,true){t.Fatal("different actual Compact obsolete in-view clear")}
    result,ok:=duplicate.Body.List[3].(*ast.ReturnStmt)
    if !ok||len(result.Results)!=1||!tail(result.Results[0],rootSlice,k,false){
        t.Fatal("different actual Compact shortened return descriptor")
    }
    if !returned(compact.Body.List[2],rootSlice){t.Fatal("different actual Compact unmodified return")}

    // Same-pass actual authored call spans and result arity. No application execution or legacy provider assumption.
    file:=pkg.Files[0];var fileID IRFileID
    for j:=1;j<len(p.Files);j++{if p.Files[j].AST==file{
        if fileID!=0||p.Files[j].ID!=IRFileID(j)||p.Files[j].Package!=1||string(p.Files[j].Source)!=source{t.Fatal("different actual original parser input")}
        fileID=p.Files[j].ID
    }}
    if fileID==0||p.Compiler==nil||p.Compiler.fs==nil{t.Fatal("missing actual source file row")}
    tf:=p.Compiler.fs.File(file.Pos())
    if tf==nil{t.Fatal("missing actual source token file")}
    discarded:=map[*ast.CallExpr]bool{}
    ast.Inspect(file,func(n ast.Node)bool{if stmt,ok:=n.(*ast.ExprStmt);ok{if call,ok:=ast.Unparen(stmt.X).(*ast.CallExpr);ok{discarded[call]=true}};return true})
    fileIDType:=pkg.Type.Scope().Lookup("FileID").Type()
    idsType:=pkg.Type.Scope().Lookup("IDs").Type()
    type site struct{sig *types.Signature;fn *types.Func;results int}
    sites:=map[IRSpan]site{}
    counts:=map[string]int{}
    ast.Inspect(file,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        sel,ok:=call.Fun.(*ast.SelectorExpr);if !ok{return true}
        fn:=fnMap[sel.Sel.Name]
        if fn==nil||pkg.Info.Uses[sel.Sel]!=fn{return true}
        instance,ok:=pkg.Info.Instances[sel.Sel]
        sig,okSig:=pkg.Info.TypeOf(call.Fun).(*types.Signature)
        if !ok||!okSig||instance.TypeArgs.Len()!=2||!types.Identical(instance.Type,sig)||sig.Params().Len()!=1||sig.Results().Len()!=1{t.Fatal("different actual comparable concrete callable",fn)}
        args:=[]types.Type{instance.TypeArgs.At(0),instance.TypeArgs.At(1)}
        actual,err:=types.Instantiate(types.NewContext(),fn.Type(),args,true)
        slice,ok:=args[0].Underlying().(*types.Slice)
        if err!=nil||!types.Identical(actual,sig)||!ok||!types.Identical(slice.Elem(),args[1])||!types.Identical(sig.Params().At(0).Type(),args[0])||
            !types.Identical(sig.Results().At(0).Type(),args[0])||!types.Comparable(args[1]){t.Fatal("different actual comparable type arguments",args,err)}
        switch{
        case types.Identical(args[0],idsType)&&types.Identical(args[1],fileIDType):counts["named"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Uint64]))&&types.Identical(args[1],types.Typ[types.Uint64]):counts["uint64"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Int64]))&&types.Identical(args[1],types.Typ[types.Int64]):counts["int64"]++
        default:t.Fatal("unexpected comparable source instantiation",args)
        }
        k:=IRSpan{File:fileID,Start:tf.Offset(call.Pos()),End:tf.Offset(call.End())}
        if _,exists:=sites[k];exists{t.Fatal("duplicate actual source site")}
        results:=1;if discarded[call]{results=0}
        sites[k]=site{sig,fn,results}
        return true
    })
    if len(sites)!=5||counts["named"]!=3||counts["uint64"]!=1||counts["int64"]!=1{t.Fatal("different actual comparable source census",counts,len(sites))}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal("actual comparable reachability",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual comparable lowering",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual comparable verification",err)}
    live,discard:=0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
        if !ok||obj.Pkg()!=stock||fnMap[obj.Name()]!=obj{continue}
        expected,ok:=sites[i.Span]
        if !ok||expected.fn!=obj||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Type==0||int(i.Type)>=len(p.Types)||
            len(i.Inputs)!=1||len(i.Results)!=expected.results||!types.Identical(typedIRStockCallableSignature(p.Types[i.Type].Go),expected.sig){
            t.Fatal("different actual comparable direct IR site",i.Span)
        }
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        for j,id:=range i.Inputs{if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Params().At(j).Type()){t.Fatal("different actual comparable input type")}}
        for j,id:=range i.Results{if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Results().At(j).Type()){t.Fatal("different actual comparable result type")}}
        if len(i.Results)==0{discard++}else{live++}
        delete(sites,i.Span)
    }}}
    if len(sites)!=0||live!=4||discard!=1{t.Fatal("different actual comparable direct IR census",live,discard,sites)}
    // Measure the normal typed source boundary. Unexpected admission
    // or a different refusal is a changed capability, not a reason
    // to synthesize the hoped-for diagnostic.
    defer func(){
        value:=recover();if value==nil{return}
        refusal,ok:=value.(Reject);if !ok{panic(value)}
        if refusal.Code!="typed-ir-unsupported"||refusal.Detail!="typed-ir external package initialization not yet lowered: slices"{t.Fatalf("different actual comparable source refusal: %+v",refusal)}
        t.Logf("actual comparable Compact source refusal: %+v",refusal)
    }()
    status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
    t.Fatalf("ordinary comparable Compact source emission returned %d; reassess actual boundary",status)
}
