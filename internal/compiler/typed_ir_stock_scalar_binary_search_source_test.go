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

// Source-only characterization, not a provider or an import/startup
// grant. The old AST-oriented ordered-slice implementation is outside
// this ordinary checked typed-IR probe.
func TestTypedIRBinarySearchSelectedScalarSourceBaseline(t *testing.T) {
    typedIRMathPureTestProfile(t)
    const source = `package main
import "slices"
type Word int64
type Words []Word
func fileIDs(x []uint32, target uint32) {
    i, found := slices.BinarySearch(x, target)
    println(i, found)
    slices.BinarySearch(x, target)
}
func ordinals(x Words, target Word) {
    i, found := slices.BinarySearch[Words, Word](x, target)
    println(i, found)
}
func floats(x []float64, target float64) {
    i, found := slices.BinarySearch(x, target)
    println(i, found)
}
func main() {
    fileIDs([]uint32{2,2,9},2)
    ordinals(Words{-4,-4,6},-4)
    floats([]float64{-1,0,0,1},0)
}
`
    dir := t.TempDir()
    if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.invalid/scalar-binary-search\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.IntBits!=64{t.Fatal("different actual selected Go profile")}
    pkg:=p.SourcePackage(1)
    if pkg==nil||pkg.Type==nil{t.Fatal("missing actual source package")}
    var stock *types.Package
    for _,dep:=range pkg.Type.Imports(){if dep.Path()=="slices"{stock=dep}}
    if stock==nil||!stock.Complete()||!p.StockPaths["slices"]{t.Fatal("missing actual checked slices import")}
    fn,ok:=stock.Scope().Lookup("BinarySearch").(*types.Func)
    if !ok||fn.Pkg()!=stock||fn.Parent()!=stock.Scope()||fn.Origin()!=fn{t.Fatal("missing actual canonical BinarySearch")}
    declared,ok:=fn.Type().(*types.Signature)
    if !ok||declared.Recv()!=nil||declared.Variadic()||declared.TypeParams().Len()!=2||declared.Params().Len()!=2||declared.Results().Len()!=2||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(declared.Params().At(1).Type(),declared.TypeParams().At(1))||
        !types.Identical(declared.Results().At(0).Type(),types.Typ[types.Int])||
        !types.Identical(declared.Results().At(1).Type(),types.Typ[types.Bool]){
        t.Fatal("different canonical generic declaration signature")
    }
    // Export-data imports need not enumerate a complete transitive
    // source-import list. Use the actual checked declaration constraint
    // object instead; selected cmp source custody is separately below.
    ordered,ok:=types.Unalias(declared.TypeParams().At(1).Constraint()).(*types.Named)
    if !ok||ordered.Obj()==nil||ordered.Obj().Pkg()==nil||ordered.Obj().Pkg().Path()!="cmp"||ordered.Obj().Name()!="Ordered"||ordered.Obj().Pkg().Scope().Lookup("Ordered")!=ordered.Obj(){t.Fatal("different actual checked cmp.Ordered constraint",declared.TypeParams().At(1).Constraint())}

    // Pin only the selected two relevant source files for this
    // characterization; this is not a complete package-effect receipt.
    // Inventory names come from the same actual go-list profile.
    selected:=func(path,file,want string)*ast.File{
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
        if count(goFiles)!=1||count(compiled)!=1{t.Fatal("missing exact selected source file",path,file,goFiles,compiled)}
        filename:=filepath.Join(expectedDir,file)
        stat,err:=os.Lstat(filename)
        if err!=nil||!stat.Mode().IsRegular(){t.Fatal("nonregular selected source file",filename,err)}
        resolved,err=filepath.EvalSymlinks(filename)
        if err!=nil||resolved!=filename{t.Fatal("noncanonical selected source file",filename,err)}
        raw,err:=os.ReadFile(filename)
        if err!=nil{t.Fatal(err)}
        sum:=sha1.New()
        fmt.Fprintf(sum,"blob %d%c",len(raw),byte(0))
        sum.Write(raw)
        if fmt.Sprintf("%x",sum.Sum(nil))!=want{t.Fatal("different pinned selected source bytes",path,file)}
        out,err:=parser.ParseFile(token.NewFileSet(),filename,raw,parser.SkipObjectResolution)
        if err!=nil{t.Fatal(err)}
        return out
    }
    slicesFile:=selected("slices","sort.go","4f66e7bb3952f2f522a2f05c4e9146be1bd88e51")
    cmpFile:=selected("cmp","cmp.go","a13834c39858924ba9f1b4b57051124b8f3dc8bb")
    find:=func(f *ast.File,name string)*ast.FuncDecl{
        t.Helper()
        for _,d:=range f.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&f.Name.Name==name&&f.Recv==nil{return f}}
        t.Fatal("missing selected source declaration",name);return nil
    }
    search,less:=find(slicesFile,"BinarySearch"),find(cmpFile,"Less")
    if search.Body==nil||less.Body==nil||len(less.Body.List)!=1{t.Fatal("different selected scalar comparison bodies")}
    lowerBoundLoop,lessCalls,nanCalls:=0,0,0
    ast.Inspect(search.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.ForStmt);ok{lowerBoundLoop++}
        if call,ok:=n.(*ast.CallExpr);ok{
            if sel,ok:=call.Fun.(*ast.SelectorExpr);ok&&sel.Sel.Name=="Less"{if q,ok:=sel.X.(*ast.Ident);ok&&q.Name=="cmp"{lessCalls++}}
            if id,ok:=call.Fun.(*ast.Ident);ok&&id.Name=="isNaN"{nanCalls++}
        }
        return true
    })
    if lowerBoundLoop!=1||lessCalls!=1||nanCalls!=2{t.Fatal("different pinned lower-bound/equality source geometry",lowerBoundLoop,lessCalls,nanCalls)}

    // Use the very same actual checked source objects and type
    // identities as lowering, including defined slice/element names.
    info:=pkg.Info
    if info==nil||len(pkg.Files)!=1{t.Fatal("missing actual checked source information")}
    wordObj,wordsObj:=pkg.Type.Scope().Lookup("Word"),pkg.Type.Scope().Lookup("Words")
    if wordObj==nil||wordsObj==nil{t.Fatal("missing actual checked Word/Words declarations")}
    word,words:=wordObj.Type(),wordsObj.Type()
    wantArgs:=[][]types.Type{{types.NewSlice(types.Typ[types.Uint32]),types.Typ[types.Uint32]},{words,word},{types.NewSlice(types.Typ[types.Float64]),types.Typ[types.Float64]}}
    counts:=[]int{0,0,0}
    for id,instance:=range info.Instances{
        if info.Uses[id]!=fn{t.Fatal("unexpected authored instantiated declaration",id.Name)}
        sig,ok:=instance.Type.(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=2||sig.Results().Len()!=2||instance.TypeArgs.Len()!=2||
            !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(1).Type(),types.Typ[types.Bool]){
            t.Fatal("different actual concrete BinarySearch callable",instance.Type)
        }
        found:=false
        for j,args:=range wantArgs{
            if types.Identical(instance.TypeArgs.At(0),args[0])&&types.Identical(instance.TypeArgs.At(1),args[1]){
                actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
                if err!=nil||!types.Identical(actual,sig)||!types.Identical(sig.Params().At(0).Type(),args[0])||!types.Identical(sig.Params().At(1).Type(),args[1]){t.Fatal("different actual checked instantiation",err)}
                counts[j]++;found=true;break
            }
        }
        if !found{t.Fatal("unexpected actual source instantiation",instance.TypeArgs)}
    }
    if counts[0]!=2||counts[1]!=1||counts[2]!=1{t.Fatal("different authored direct scalar site census",counts)}
    // Bind each direct checked call expression to its exact original
    // source file and byte-span, and retain its checked result arity.
    // Source expressions are not interchangeable merely because their
    // external instantiated symbol and aggregate counts coincide.
    file:=pkg.Files[0]
    var fileID IRFileID
    for j:=1;j<len(p.Files);j++{
        if p.Files[j].AST==file{
            if fileID!=0||p.Files[j].ID!=IRFileID(j)||p.Files[j].Package!=1||string(p.Files[j].Source)!=source{t.Fatal("different actual parsed source custody")}
            fileID=p.Files[j].ID
        }
    }
    if fileID==0||p.Compiler==nil||p.Compiler.fs==nil{t.Fatal("missing actual parsed source row")}
    tf:=p.Compiler.fs.File(file.Pos())
    if tf==nil{t.Fatal("missing actual parsed source token file")}
    type sourceSite struct{signature *types.Signature; results int}
    sites:=map[IRSpan]sourceSite{}
    addSite:=func(e ast.Expr,results int){
        call,ok:=e.(*ast.CallExpr);if !ok{return}
        fun:=call.Fun
        switch x:=fun.(type){case *ast.IndexExpr:fun=x.X;case *ast.IndexListExpr:fun=x.X}
        sel,ok:=fun.(*ast.SelectorExpr)
        if !ok||info.Uses[sel.Sel]!=fn{return}
        inst,ok:=info.Instances[sel.Sel]
        sig,okSig:=info.TypeOf(call.Fun).(*types.Signature)
        if !ok||!okSig||!types.Identical(inst.Type,sig)||!types.Identical(info.TypeOf(call),sig.Results())||
            call.Pos()<file.Pos()||call.End()>file.End()||p.Compiler.fs.File(call.Pos())!=tf||p.Compiler.fs.File(call.End())!=tf{
            t.Fatal("different actual checked source call signature or span")
        }
        key:=IRSpan{File:fileID,Start:tf.Offset(call.Pos()),End:tf.Offset(call.End())}
        if _,exists:=sites[key];exists{t.Fatal("duplicate actual checked source site",key)}
        sites[key]=sourceSite{sig,results}
    }
    ast.Inspect(file,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.AssignStmt:if len(x.Rhs)==1&&len(x.Lhs)==2{addSite(x.Rhs[0],2)}
        case *ast.ExprStmt:addSite(x.X,0)
        }
        return true
    })
    if len(sites)!=4{t.Fatal("different actual source call-site census",len(sites))}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal("actual ordinary reachable preparation refusal:",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordinary lower refusal:",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary verification refusal:",err)}
    live,discard:=0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn{continue}
        if i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||len(i.Inputs)!=2||
            i.Type==0||int(i.Type)>=len(p.Types){t.Fatal("different actual direct typed scalar call")}
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        sig:=typedIRStockCallableSignature(p.Types[i.Type].Go)
        if sig==nil||sig.Params().Len()!=2||sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(1).Type(),types.Typ[types.Bool]){t.Fatal("different actual concrete IR callable")}
        expected,ok:=sites[i.Span]
        if !ok||!types.Identical(expected.signature,sig)||len(i.Results)!=expected.results{t.Fatal("missing/mismatched actual source call-site IR binding",i.Span,len(i.Results),expected)}
        for j,id:=range i.Results{
            if id==0||int(id)>=len(f.Values)||f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types)||!types.Identical(p.Types[f.Values[id].Type].Go,sig.Results().At(j).Type()){t.Fatal("different actual multi-result IR value type",j,id)}
        }
        delete(sites,i.Span)
        switch len(i.Results){case 0:discard++;case 2:live++;default:t.Fatal("different actual multi-result IR arity",len(i.Results))}
    }}}
    if live!=3||discard!=1||len(sites)!=0{t.Fatal("different actual lowered scalar call census",live,discard,sites)}
    // A normal typed emission attempt only. It may become supported in
    // a later compiler; record that as a capability change rather than
    // preserving a test-specific refusal as a permanent requirement.
    output:=filepath.Join(t.TempDir(),"generated")
    defer func(){
        v:=recover()
        if v==nil{return}
        refusal,ok:=v.(Reject)
        if !ok{panic(v)}
        if refusal.Code!="typed-ir-unsupported"||refusal.Detail!="typed-ir external package initialization not yet lowered: slices"{t.Fatalf("different actual source diagnostic: %+v",refusal)}
        t.Logf("actual ordinary source emission refusal after exact typed scalar call census: %+v",refusal)
    }()
    status:=runTypedIR(dir,".",output,"none","","omit")
    t.Fatalf("ordinary scalar BinarySearch source emission did not return the expected typed compiler refusal: status %d",status)
}
