package compiler

import (
    "bytes"
    "crypto/sha1"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Fresh direct comparable source baseline for the selected Equal declaration. No provider/startup grant, no callback,
// allocation/capacity operation, Go or Rust application execution.
func TestTypedIRSlicesEqualComparableSourceBoundary(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "slices"
type Sequence uint64
type Sequences []Sequence
type Key string
func seqs(x,y Sequences){
    println(slices.Equal(x,y))
    slices.Equal(x,y)
}
func runes(x,y []rune){println(slices.Equal(x,y))}
func floats(x,y []float64){println(slices.Equal(x,y))}
func stringsValue(x,y []string){println(slices.Equal(x,y))}
func keys(x,y []Key){println(slices.Equal(x,y))}
func bools(x,y []bool){println(slices.Equal(x,y))}
func main(){
    backing:=Sequences{0,3,3,9,11}
    seqs(backing[1:4],Sequences{3,3,9})
    println(slices.Equal(backing[1:4],backing[1:4]))
    var absent Sequences
    seqs(absent,Sequences{})
    runes([]rune{65,65533,66},[]rune{65,65533,66})
    floats([]float64{-1.0,0.0,1.0},[]float64{-1.0,0.0,1.0})
    stringsValue([]string{"a","\xff","a"},[]string{"a","\xff","a"})
    keys([]Key{"\x00","a"},[]Key{"\x00","a"})
    bools([]bool{true,false},[]bool{true,false})
}
`
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.invalid/ordinary-slices-equal-source\n\ngo 1.23\n","main.go":source}{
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
    for name,want:=range map[string]types.Type{"Equal":types.Typ[types.Bool]}{
        fn,ok:=stock.Scope().Lookup(name).(*types.Func)
        if !ok||fn.Pkg()!=stock||fn.Origin()!=fn||fn.Parent()!=stock.Scope(){t.Fatal("different actual checked comparable function",name)}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=2||sig.Params().Len()!=2||sig.Results().Len()!=1||
            !types.Identical(sig.Params().At(0).Type(),sig.TypeParams().At(0))||!types.Identical(sig.Params().At(1).Type(),sig.TypeParams().At(0))||
            !types.Identical(sig.TypeParams().At(1).Constraint(),types.Universe.Lookup("comparable").Type())||
            !types.Identical(sig.Results().At(0).Type(),want){t.Fatal("different checked comparable signature",name)}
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
    equal:=bodies["Equal"]
    es:=checked.Scope().Lookup("Equal").Type().(*types.Signature)
    if len(equal.Body.List)!=3{t.Fatal("different actual Equal declaration geometry")}
    exactReturn:=func(block *ast.BlockStmt,value string)bool{
        if block==nil||len(block.List)!=1{return false}
        ret,ok:=block.List[0].(*ast.ReturnStmt)
        return ok&&len(ret.Results)==1&&constant(ret.Results[0],value)
    }
    length:=func(e ast.Expr,formal types.Object)bool{
        call,ok:=e.(*ast.CallExpr)
        return ok&&len(call.Args)==1&&!call.Ellipsis.IsValid()&&uses(call.Fun,types.Universe.Lookup("len"))&&uses(call.Args[0],formal)
    }
    lengths,ok:=equal.Body.List[0].(*ast.IfStmt)
    if !ok||lengths.Init!=nil||lengths.Else!=nil||!exactReturn(lengths.Body,"false"){t.Fatal("different actual Equal length refusal")}
    diff,ok:=lengths.Cond.(*ast.BinaryExpr)
    if !ok||diff.Op!=token.NEQ||!length(diff.X,es.Params().At(0))||!length(diff.Y,es.Params().At(1)){t.Fatal("different actual Equal descriptor lengths")}
    loop,ok:=equal.Body.List[1].(*ast.RangeStmt)
    if !ok||loop.Tok!=token.DEFINE||loop.Value!=nil||!uses(loop.X,es.Params().At(0))||loop.Body==nil||len(loop.Body.List)!=1{t.Fatal("different actual checked Equal range")}
    pos,ok:=loop.Key.(*ast.Ident)
    if !ok||info.Defs[pos]==nil{t.Fatal("different actual checked Equal position")}
    condition,ok:=loop.Body.List[0].(*ast.IfStmt)
    if !ok||condition.Init!=nil||condition.Else!=nil||!exactReturn(condition.Body,"false"){t.Fatal("different actual checked Equal pair branch")}
    inequality,ok:=condition.Cond.(*ast.BinaryExpr)
    if !ok||inequality.Op!=token.NEQ{t.Fatal("different actual checked Go inequality")}
    element:=func(e ast.Expr,formal types.Object)bool{
        idx,ok:=e.(*ast.IndexExpr)
        return ok&&uses(idx.X,formal)&&uses(idx.Index,info.Defs[pos])
    }
    if !element(inequality.X,es.Params().At(0))||!element(inequality.Y,es.Params().At(1)){t.Fatal("different actual selected pair geometry")}
    matched,ok:=equal.Body.List[2].(*ast.ReturnStmt)
    if !ok||len(matched.Results)!=1||!constant(matched.Results[0],"true"){t.Fatal("different actual Equal terminal return")}

    // Same-pass actual authored call spans and result arity. Plain
    // strings here are Go value equality, not a strings-package grant.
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
    keyType:=pkg.Type.Scope().Lookup("Key").Type()
    sequence:=pkg.Type.Scope().Lookup("Sequence").Type()
    seqs:=pkg.Type.Scope().Lookup("Sequences").Type()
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
        if !ok||!okSig||instance.TypeArgs.Len()!=2||!types.Identical(instance.Type,sig)||sig.Params().Len()!=2||sig.Results().Len()!=1{t.Fatal("different actual comparable concrete callable",fn)}
        args:=[]types.Type{instance.TypeArgs.At(0),instance.TypeArgs.At(1)}
        actual,err:=types.Instantiate(types.NewContext(),fn.Type(),args,true)
        slice,ok:=args[0].Underlying().(*types.Slice)
        if err!=nil||!types.Identical(actual,sig)||!ok||!types.Identical(slice.Elem(),args[1])||!types.Identical(sig.Params().At(0).Type(),args[0])||
            !types.Identical(sig.Params().At(1).Type(),args[0])||!types.Comparable(args[1]){t.Fatal("different actual comparable type arguments",args,err)}
        switch{
        case types.Identical(args[0],seqs)&&types.Identical(args[1],sequence):counts["named"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Int32]))&&types.Identical(args[1],types.Typ[types.Int32]):counts["rune"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Float64]))&&types.Identical(args[1],types.Typ[types.Float64]):counts["float64"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.String]))&&types.Identical(args[1],types.Typ[types.String]):counts["string"]++
        case types.Identical(args[0],types.NewSlice(keyType))&&types.Identical(args[1],keyType):counts["key"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Bool]))&&types.Identical(args[1],types.Typ[types.Bool]):counts["bool"]++
        default:t.Fatal("unexpected comparable source instantiation",args)
        }
        k:=IRSpan{File:fileID,Start:tf.Offset(call.Pos()),End:tf.Offset(call.End())}
        if _,exists:=sites[k];exists{t.Fatal("duplicate actual source site")}
        results:=1;if discarded[call]{results=0}
        sites[k]=site{sig,fn,results}
        return true
    })
    if len(sites)!=8||counts["named"]!=3||counts["rune"]!=1||counts["float64"]!=1||counts["string"]!=1||counts["key"]!=1||counts["bool"]!=1{t.Fatal("different actual comparable source census",counts,len(sites))}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal("actual comparable reachability",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual comparable lowering",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual comparable verification",err)}
    // Initial neutral observation on 813b1f50: actual source/IR checks
    // passed and ordinary emission returned 0 (not the hypothesized
    // refusal). Qualify the existing native provider, not a new one.
    inventory,err:=collectTypedIRInterfaceInventory(p,b)
    if err!=nil{t.Fatal(err)}
    q,err:=inventory.finishWithDiagnostics(nil)
    if err!=nil{t.Fatal(err)}
    prepared,err:=prepareTypedIRStock(q,b)
    if err!=nil{t.Fatal(err)}
    if prepared.slices==nil||prepared.slices.program!=p||len(prepared.slices.calls)!=6{t.Fatal("different existing actual Equal receipt")}
    live,discard:=0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
        if !ok||obj.Pkg()!=stock||fnMap[obj.Name()]!=obj{continue}
        expected,ok:=sites[i.Span]
        if !ok||expected.fn!=obj||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Type==0||int(i.Type)>=len(p.Types)||
            len(i.Inputs)!=2||len(i.Results)!=expected.results||!types.Identical(typedIRStockCallableSignature(p.Types[i.Type].Go),expected.sig){
            t.Fatal("different actual comparable direct IR site",i.Span)
        }
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        actual:=prepared.slices.calls[i.Symbol]
        if actual==nil||actual.kind!=typedIRSlicesEqual||actual.instance!=i.Instance||!prepared.slices.usedBy[f][i.Symbol]{t.Fatal("missing actual existing Equal owner for checked site")}
        if err:=prepared.slices.validate(f,i,actual);err!=nil{t.Fatal(err)}
        for j,id:=range i.Inputs{if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Params().At(j).Type()){t.Fatal("different actual comparable input type")}}
        for j,id:=range i.Results{if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Results().At(j).Type()){t.Fatal("different actual comparable result type")}}
        if len(i.Results)==0{discard++}else{live++}
        delete(sites,i.Span)
    }}}
    if len(sites)!=0||live!=7||discard!=1{t.Fatal("different actual comparable direct IR census",live,discard,sites)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("existing ordinary Equal source emission",status)}
    generated,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    if count:=strings.Count(string(generated),"go_slices_equal::equal_by(");count!=8{t.Fatal("different actual ordinary Equal emitted call count",count)}
    asset,err:=os.ReadFile(filepath.Join(out,"src","go_slices_equal.rs"))
    if err!=nil{t.Fatal(err)}
    if !bytes.Equal(asset,typedIRSlicesEqualRuntime){t.Fatal("different actual emitted existing Equal helper")}
    // Confirm existing helper's actual length gate and ordered pair
    // reads. This is static source evidence, not application parity.
    want:=[]string{"let n = left.len();","if n != right.len()","for i in 0..n","let a = left.get(i);","let b = right.get(i);","if !equal(a, b)"}
    remaining:=string(asset)
    for _,token:=range want{
        pos:=strings.Index(remaining,token)
        if pos<0{t.Fatal("existing Equal helper lacks ordered source fragment",token)}
        remaining=remaining[pos+len(token):]
    }
}
