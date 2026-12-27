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

// Fresh direct ordered source baseline for the selected IsSorted declaration. No provider/startup grant, no callback,
// allocation/capacity operation, Go or Rust application execution.
type typedIRIsSortedSourceCmpImporter struct{ checked *types.Package }
func (i typedIRIsSortedSourceCmpImporter) Import(path string)(*types.Package,error){
    if path!="cmp"||i.checked==nil{return nil,fmt.Errorf("unexpected selected IsSorted source import %s",path)}
    return i.checked,nil
}

func TestTypedIRSlicesIsSortedOrderedSourceBoundary(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "slices"
type ReachabilityField string
type Fields []ReachabilityField
func fields(x Fields){
    println(slices.IsSorted(x))
    slices.IsSorted(x)
}
func numbers(x []uint64){println(slices.IsSorted(x))}
func floats(x []float64){println(slices.IsSorted(x))}
func stringsValue(x []string){println(slices.IsSorted(x))}
func main(){
    backing:=Fields{"X","a","b","b","Y"}
    fields(backing[1:4])
    println(slices.IsSorted(backing[1:4]))
    var absent Fields
    fields(absent)
    fields(Fields{})
    numbers([]uint64{0,9223372036854775808,18446744073709551615})
    floats([]float64{-1.0,0.0,1.0})
    stringsValue([]string{"\x00","\xff","\xff"})
}
`
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.invalid/ordinary-slices-issorted-source\n\ngo 1.23\n","main.go":source}{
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
    for name,want:=range map[string]types.Type{"IsSorted":types.Typ[types.Bool]}{
        fn,ok:=stock.Scope().Lookup(name).(*types.Func)
        if !ok||fn.Pkg()!=stock||fn.Origin()!=fn||fn.Parent()!=stock.Scope(){t.Fatal("different actual checked ordered function",name)}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=2||sig.Params().Len()!=1||sig.Results().Len()!=1||
            !types.Identical(sig.Params().At(0).Type(),sig.TypeParams().At(0))||
            !types.Identical(sig.Results().At(0).Type(),want){t.Fatal("different checked ordered signature",name)}
        ordered,ok:=types.Unalias(sig.TypeParams().At(1).Constraint()).(*types.Named)
        if !ok||ordered.Obj()==nil||ordered.Obj().Pkg()==nil||ordered.Obj().Pkg().Path()!="cmp"||ordered.Obj().Name()!="Ordered"||ordered.Obj().Pkg().Scope().Lookup("Ordered")!=ordered.Obj(){t.Fatal("different actual checked cmp.Ordered constraint")}
        fnMap[name]=fn
    }

    // Exact selected installed file identities, not blanket package effects.
    fs:=token.NewFileSet()
    selected:=func(path,file,pin string)*ast.File{
        t.Helper()
        meta,ok:=profile.packages[path]
        root,err:=filepath.EvalSymlinks(profile.GoRoot)
        if err!=nil{t.Fatal(err)}
        expectedDir:=filepath.Join(root,"src",path)
        resolved,err:=filepath.EvalSymlinks(meta.Dir)
        if !ok||err!=nil||resolved!=expectedDir||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.Name!=path||meta.ForTest!=""||meta.Export==""{t.Fatal("different selected source metadata",path,err)}
        goFiles,err:=typedIRStockInventoryNames(expectedDir,meta.GoFiles,false)
        if err!=nil{t.Fatal(err)}
        compiled,err:=typedIRStockInventoryNames(expectedDir,profile.compiledGoFiles[path],true)
        if err!=nil{t.Fatal(err)}
        count:=func(files []string)int{n:=0;for _,name:=range files{if name==file{n++}};return n}
        if count(goFiles)!=1||count(compiled)!=1{t.Fatal("missing exact selected source",path,file)}
        filename:=filepath.Join(expectedDir,file)
        stat,err:=os.Lstat(filename)
        resolved,resErr:=filepath.EvalSymlinks(filename)
        if err!=nil||!stat.Mode().IsRegular()||resErr!=nil||resolved!=filename{t.Fatal("noncanonical selected source",path,file,err,resErr)}
        raw,err:=os.ReadFile(filename)
        if err!=nil{t.Fatal(err)}
        sum:=sha1.New();fmt.Fprintf(sum,"blob %d%c",len(raw),byte(0));sum.Write(raw)
        if fmt.Sprintf("%x",sum.Sum(nil))!=pin{t.Fatal("different pinned selected source bytes",path,file)}
        parsed,err:=parser.ParseFile(fs,filename,raw,parser.SkipObjectResolution)
        if err!=nil{t.Fatal(err)}
        return parsed
    }
    cmpFile:=selected("cmp","cmp.go","a13834c39858924ba9f1b4b57051124b8f3dc8bb")
    sortFile:=selected("slices","sort.go","4f66e7bb3952f2f522a2f05c4e9146be1bd88e51")
    newInfo:=func()*types.Info{return &types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}}
    cmpInfo:=newInfo()
    cmpConfig:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes}
    checkedCmp,err:=cmpConfig.Check("cmp",fs,[]*ast.File{cmpFile},cmpInfo)
    if err!=nil{t.Fatal(err)}
    find:=func(file *ast.File,name string)*ast.FuncDecl{
        for _,d:=range file.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&f.Name.Name==name&&f.Recv==nil&&f.Body!=nil{return f}}
        t.Fatal("missing selected actual declaration",name);return nil
    }
    less,nan:=find(cmpFile,"Less"),find(cmpFile,"isNaN")
    lessObj,ok:=checkedCmp.Scope().Lookup("Less").(*types.Func)
    if !ok||cmpInfo.Defs[less.Name]!=lessObj{t.Fatal("different checked cmp.Less source object")}
    nanObj,ok:=checkedCmp.Scope().Lookup("isNaN").(*types.Func)
    if !ok||cmpInfo.Defs[nan.Name]!=nanObj{t.Fatal("different checked cmp.isNaN source object")}
    lessSig:=lessObj.Type().(*types.Signature)
    nanSig:=nanObj.Type().(*types.Signature)
    uses:=func(info *types.Info,e ast.Expr,o types.Object)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&o!=nil&&info.Uses[id]==o}
    constant:=func(info *types.Info,e ast.Expr,v string)bool{c:=info.Types[e].Value;return c!=nil&&c.ExactString()==v}
    exprReturn:=func(f *ast.FuncDecl)ast.Expr{
        if len(f.Body.List)!=1{t.Fatal("different actual selected scalar comparison geometry")}
        ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1{t.Fatal("different actual selected scalar comparison return")}
        return ast.Unparen(ret.Results[0])
    }
    nx,ok:=exprReturn(nan).(*ast.BinaryExpr)
    if !ok||nx.Op!=token.NEQ||!uses(cmpInfo,nx.X,nanSig.Params().At(0))||!uses(cmpInfo,nx.Y,nanSig.Params().At(0)){t.Fatal("different selected cmp NaN identity")}
    lr,ok:=exprReturn(less).(*ast.BinaryExpr)
    if !ok||lr.Op!=token.LOR{t.Fatal("different selected cmp.Less disjunction")}
    order,ok:=ast.Unparen(lr.Y).(*ast.BinaryExpr)
    if !ok||order.Op!=token.LSS||!uses(cmpInfo,order.X,lessSig.Params().At(0))||!uses(cmpInfo,order.Y,lessSig.Params().At(1)){t.Fatal("different selected cmp natural comparison")}
    nanFirst,ok:=ast.Unparen(lr.X).(*ast.BinaryExpr)
    if !ok||nanFirst.Op!=token.LAND{t.Fatal("different selected cmp NaN precedence")}
    checkNaN:=func(e ast.Expr,o types.Object)bool{
        c,ok:=ast.Unparen(e).(*ast.CallExpr)
        return ok&&len(c.Args)==1&&!c.Ellipsis.IsValid()&&uses(cmpInfo,c.Fun,nanObj)&&uses(cmpInfo,c.Args[0],o)
    }
    not,ok:=ast.Unparen(nanFirst.Y).(*ast.UnaryExpr)
    if !ok||not.Op!=token.NOT||!checkNaN(nanFirst.X,lessSig.Params().At(0))||!checkNaN(not.X,lessSig.Params().At(1)){t.Fatal("different actual cmp NaN first rule")}

    // Check the actual IsSorted declaration using only its real selected
    // cmp dependency and the two independently pinned source files.
    isSorted:=find(sortFile,"IsSorted")
    var importDecl *ast.GenDecl
    var cmpImport *ast.ImportSpec
    for _,d:=range sortFile.Decls{
        if g,ok:=d.(*ast.GenDecl);ok&&g.Tok==token.IMPORT{for _,sp:=range g.Specs{
            if imp,ok:=sp.(*ast.ImportSpec);ok&&imp.Path.Value=="\"cmp\""{
                if cmpImport!=nil||imp.Name!=nil{t.Fatal("different actual cmp import")}
                clone:=*g;clone.Specs=[]ast.Spec{imp};importDecl=&clone;cmpImport=imp
            }
        }}
    }
    if cmpImport==nil||importDecl==nil{t.Fatal("missing actual selected cmp import")}
    only:=*sortFile
    only.Decls=[]ast.Decl{importDecl,isSorted}
    only.Imports=[]*ast.ImportSpec{cmpImport}
    sourceInfo:=newInfo()
    config:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRIsSortedSourceCmpImporter{checkedCmp}}
    checked,err:=config.Check("slices",fs,[]*ast.File{&only},sourceInfo)
    if err!=nil{t.Fatal(err)}
    obj,ok:=checked.Scope().Lookup("IsSorted").(*types.Func)
    if !ok||sourceInfo.Defs[isSorted.Name]!=obj{t.Fatal("different actual checked source IsSorted declaration")}
    srcSig:=obj.Type().(*types.Signature)
    if srcSig.TypeParams().Len()!=2||srcSig.Params().Len()!=1||srcSig.Results().Len()!=1||
        !types.Identical(srcSig.Params().At(0).Type(),srcSig.TypeParams().At(0))||
        !types.Identical(srcSig.Results().At(0).Type(),types.Typ[types.Bool])||
        !types.Identical(srcSig.TypeParams().At(1).Constraint(),checkedCmp.Scope().Lookup("Ordered").Type()){t.Fatal("different independently checked source IsSorted signature")}
    x:=srcSig.Params().At(0)
    if len(isSorted.Body.List)!=2{t.Fatal("different actual IsSorted source loop geometry")}
    loop,ok:=isSorted.Body.List[0].(*ast.ForStmt)
    if !ok||loop.Body==nil||len(loop.Body.List)!=1{t.Fatal("different actual IsSorted source loop")}
    init,ok:=loop.Init.(*ast.AssignStmt)
    if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1{t.Fatal("different actual IsSorted starting position")}
    id,ok:=init.Lhs[0].(*ast.Ident)
    if !ok||sourceInfo.Defs[id]==nil{t.Fatal("missing actual loop index identity")}
    pos:=sourceInfo.Defs[id]
    start,ok:=init.Rhs[0].(*ast.BinaryExpr)
    if !ok||start.Op!=token.SUB||!constant(sourceInfo,start.Y,"1"){t.Fatal("different actual last position")}
    length,ok:=start.X.(*ast.CallExpr)
    if !ok||len(length.Args)!=1||!uses(sourceInfo,length.Fun,types.Universe.Lookup("len"))||!uses(sourceInfo,length.Args[0],x){t.Fatal("different actual IsSorted descriptor len")}
    cond,ok:=loop.Cond.(*ast.BinaryExpr)
    if !ok||cond.Op!=token.GTR||!uses(sourceInfo,cond.X,pos)||!constant(sourceInfo,cond.Y,"0"){t.Fatal("different actual IsSorted reverse bound")}
    post,ok:=loop.Post.(*ast.IncDecStmt)
    if !ok||post.Tok!=token.DEC||!uses(sourceInfo,post.X,pos){t.Fatal("different actual IsSorted reverse step")}
    check,ok:=loop.Body.List[0].(*ast.IfStmt)
    if !ok||check.Init!=nil||check.Else!=nil||check.Body==nil||len(check.Body.List)!=1{t.Fatal("different actual IsSorted mismatch branch")}
    actualLess,ok:=check.Cond.(*ast.CallExpr)
    if !ok||len(actualLess.Args)!=2||actualLess.Ellipsis.IsValid(){t.Fatal("different actual IsSorted comparison")}
    callee,ok:=actualLess.Fun.(*ast.SelectorExpr)
    if !ok||sourceInfo.Uses[callee.Sel]!=lessObj{t.Fatal("different actual checked cmp.Less call")}
    imported,ok:=callee.X.(*ast.Ident)
    if !ok{t.Fatal("missing actual selected cmp source name")}
    owner,ok:=sourceInfo.Uses[imported].(*types.PkgName)
    if !ok||owner.Imported()!=checkedCmp{t.Fatal("different actual selected cmp source owner")}
    elem:=func(e ast.Expr,prior bool)bool{
        idx,ok:=e.(*ast.IndexExpr)
        if !ok||!uses(sourceInfo,idx.X,x){return false}
        if !prior{return uses(sourceInfo,idx.Index,pos)}
        prev,ok:=idx.Index.(*ast.BinaryExpr)
        return ok&&prev.Op==token.SUB&&uses(sourceInfo,prev.X,pos)&&constant(sourceInfo,prev.Y,"1")
    }
    if !elem(actualLess.Args[0],false)||!elem(actualLess.Args[1],true){t.Fatal("different actual adjacent descriptor pair order")}
    exactReturn:=func(stmt ast.Stmt,value string)bool{
        r,ok:=stmt.(*ast.ReturnStmt)
        return ok&&len(r.Results)==1&&constant(sourceInfo,r.Results[0],value)
    }
    if !exactReturn(check.Body.List[0],"false")||!exactReturn(isSorted.Body.List[1],"true"){t.Fatal("different actual IsSorted result branches")}

    // Same-pass actual authored call spans and result arity. Raw
    // string values use Go ordering, not a strings-package grant.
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
    fieldType:=pkg.Type.Scope().Lookup("ReachabilityField").Type()
    fieldsType:=pkg.Type.Scope().Lookup("Fields").Type()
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
        if !ok||!okSig||instance.TypeArgs.Len()!=2||!types.Identical(instance.Type,sig)||sig.Params().Len()!=1||sig.Results().Len()!=1{t.Fatal("different actual ordered concrete callable",fn)}
        args:=[]types.Type{instance.TypeArgs.At(0),instance.TypeArgs.At(1)}
        actual,err:=types.Instantiate(types.NewContext(),fn.Type(),args,true)
        slice,ok:=args[0].Underlying().(*types.Slice)
        if err!=nil||!types.Identical(actual,sig)||!ok||!types.Identical(slice.Elem(),args[1])||!types.Identical(sig.Params().At(0).Type(),args[0])||
            !types.Comparable(args[1]){t.Fatal("different actual ordered type arguments",args,err)}
        switch{
        case types.Identical(args[0],fieldsType)&&types.Identical(args[1],fieldType):counts["named"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Uint64]))&&types.Identical(args[1],types.Typ[types.Uint64]):counts["uint64"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Float64]))&&types.Identical(args[1],types.Typ[types.Float64]):counts["float64"]++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.String]))&&types.Identical(args[1],types.Typ[types.String]):counts["string"]++
        default:t.Fatal("unexpected ordered source instantiation",args)
        }
        k:=IRSpan{File:fileID,Start:tf.Offset(call.Pos()),End:tf.Offset(call.End())}
        if _,exists:=sites[k];exists{t.Fatal("duplicate actual source site")}
        results:=1;if discarded[call]{results=0}
        sites[k]=site{sig,fn,results}
        return true
    })
    if len(sites)!=6||counts["named"]!=3||counts["uint64"]!=1||counts["float64"]!=1||counts["string"]!=1{t.Fatal("different actual ordered source census",counts,len(sites))}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal("actual ordered reachability",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordered lowering",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordered verification",err)}
    live,discard:=0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
        if !ok||obj.Pkg()!=stock||fnMap[obj.Name()]!=obj{continue}
        expected,ok:=sites[i.Span]
        if !ok||expected.fn!=obj||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Type==0||int(i.Type)>=len(p.Types)||
            len(i.Inputs)!=1||len(i.Results)!=expected.results||!types.Identical(typedIRStockCallableSignature(p.Types[i.Type].Go),expected.sig){
            t.Fatal("different actual ordered direct IR site",i.Span)
        }
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        for j,id:=range i.Inputs{if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Params().At(j).Type()){t.Fatal("different actual ordered input type")}}
        for j,id:=range i.Results{if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[id].Type].Go,expected.sig.Results().At(j).Type()){t.Fatal("different actual ordered result type")}}
        if len(i.Results)==0{discard++}else{live++}
        delete(sites,i.Span)
    }}}
    if len(sites)!=0||live!=5||discard!=1{t.Fatal("different actual ordered direct IR census",live,discard,sites)}
    // Measure the normal typed source boundary. Unexpected admission
    // or a different refusal is a changed capability, not a reason
    // to synthesize the hoped-for diagnostic.
    defer func(){
        value:=recover();if value==nil{return}
        refusal,ok:=value.(Reject);if !ok{panic(value)}
        if refusal.Code!="typed-ir-unsupported"||refusal.Detail!="typed-ir external package initialization not yet lowered: slices"{t.Fatalf("different actual ordered source refusal: %+v",refusal)}
        t.Logf("actual ordered IsSorted source refusal: %+v",refusal)
    }()
    status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
    t.Fatalf("ordinary ordered IsSorted source emission returned %d; reassess actual boundary",status)
}
