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

// Neutral direct Sort source boundary. No mutation provider or
// application execution; no float-order/equal-bit identity claim.
func TestTypedIRStockScalarSortDescriptorSourceBoundary(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "slices"
type Identifier uint64
type IDs []Identifier
func numeric(data []uint64){
    view:=data[1:4]
    alias:=view
    slices.Sort(view)
    println(data[0],alias[0],data[4])
}
func nominal(data IDs){
    slices.Sort[IDs,Identifier](data)
    println(data[0])
}
func names(data []string){
    slices.Sort(data)
    println(data[0])
}
func main(){
    numeric([]uint64{99,8,3,8,77})
    nominal(IDs{9,2,7})
    names([]string{"z","\xff\x00","a","a"})
    var absent []uint64
    slices.Sort(absent)
    slices.Sort([]uint64{})
}
`
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.invalid/ordinary-scalar-sort-source\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual selected sort profile")}
    pkg:=p.SourcePackage(1)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Files)!=1{t.Fatal("missing actual checked source")}
    var stock *types.Package
    for _,dep:=range pkg.Type.Imports(){if dep.Path()=="slices"{stock=dep}}
    if stock==nil||!stock.Complete()||!p.StockPaths["slices"]{t.Fatal("missing actual checked slices import")}
    public,ok:=stock.Scope().Lookup("Sort").(*types.Func)
    if !ok||public.Pkg()!=stock||public.Origin()!=public||public.Parent()!=stock.Scope(){t.Fatal("missing actual canonical Sort")}
    sig,ok:=public.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=2||sig.Params().Len()!=1||sig.Results().Len()!=0||
        !types.Identical(sig.Params().At(0).Type(),sig.TypeParams().At(0)){t.Fatal("different actual canonical Sort signature")}
    ordered,ok:=types.Unalias(sig.TypeParams().At(1).Constraint()).(*types.Named)
    if !ok||ordered.Obj()==nil||ordered.Obj().Pkg()==nil||ordered.Obj().Pkg().Path()!="cmp"||ordered.Obj().Name()!="Ordered"||
        ordered.Obj().Pkg().Scope().Lookup("Ordered")!=ordered.Obj(){t.Fatal("different actual checked cmp.Ordered constraint")}

    // Selected actual source custody for the wrapper and relevant
    // private ordered implementation file. This is not a complete
    // package initialization/algorithm or mutation authority receipt.
    meta,ok:=profile.packages["slices"]
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{t.Fatal(err)}
    expectedDir:=filepath.Join(root,"src","slices")
    resolved,err:=filepath.EvalSymlinks(meta.Dir)
    if !ok||err!=nil||resolved!=expectedDir||!meta.Standard||!meta.Goroot||meta.ImportPath!="slices"||meta.Name!="slices"||meta.ForTest!=""||meta.Export==""{t.Fatal("different actual selected slices metadata",err)}
    selected,err:=typedIRStockInventoryNames(expectedDir,meta.GoFiles,false)
    if err!=nil{t.Fatal(err)}
    compiled,err:=typedIRStockInventoryNames(expectedDir,profile.compiledGoFiles["slices"],true)
    if err!=nil{t.Fatal(err)}
    pins:=map[string]string{"sort.go":"4f66e7bb3952f2f522a2f05c4e9146be1bd88e51","zsortordered.go":"0822dbc6de837bd2a63fd7e7e52f09c256d316ec"}
    actualSource:=map[string]*ast.File{}
    for name,pin:=range pins{
        count:=func(files []string)int{n:=0;for _,x:=range files{if x==name{n++}};return n}
        if count(selected)!=1||count(compiled)!=1{t.Fatal("missing exact selected/compiled source",name)}
        filename:=filepath.Join(expectedDir,name)
        stat,err:=os.Lstat(filename)
        resolved,resErr:=filepath.EvalSymlinks(filename)
        if err!=nil||!stat.Mode().IsRegular()||resErr!=nil||resolved!=filename{t.Fatal("noncanonical selected source",name,err,resErr)}
        raw,err:=os.ReadFile(filename)
        if err!=nil{t.Fatal(err)}
        sum:=sha1.New();fmt.Fprintf(sum,"blob %d%c",len(raw),byte(0));sum.Write(raw)
        if fmt.Sprintf("%x",sum.Sum(nil))!=pin{t.Fatal("different pinned selected source bytes",name)}
        parsed,err:=parser.ParseFile(token.NewFileSet(),filename,raw,parser.SkipObjectResolution)
        if err!=nil{t.Fatal(err)}
        actualSource[name]=parsed
    }
    find:=func(file,name string)*ast.FuncDecl{
        for _,d:=range actualSource[file].Decls{if f,ok:=d.(*ast.FuncDecl);ok&&f.Name.Name==name&&f.Recv==nil{return f}}
        t.Fatal("missing actual selected declaration",name);return nil
    }
    sortDecl,orderedDecl:=find("sort.go","Sort"),find("zsortordered.go","pdqsortOrdered")
    if sortDecl.Body==nil||len(sortDecl.Body.List)!=2||orderedDecl.Body==nil||orderedDecl.Type.Results!=nil{t.Fatal("different actual selected wrapper/ordered source")}
    ident:=func(e ast.Expr,name string)bool{id,ok:=e.(*ast.Ident);return ok&&id.Name==name}
    length,ok:=sortDecl.Body.List[0].(*ast.AssignStmt)
    if !ok||length.Tok!=token.DEFINE||len(length.Lhs)!=1||len(length.Rhs)!=1||!ident(length.Lhs[0],"n"){t.Fatal("different pinned wrapper length")}
    lenCall,ok:=length.Rhs[0].(*ast.CallExpr)
    if !ok||!ident(lenCall.Fun,"len")||len(lenCall.Args)!=1||!ident(lenCall.Args[0],"x"){t.Fatal("different pinned wrapper length call")}
    invoke,ok:=sortDecl.Body.List[1].(*ast.ExprStmt)
    if !ok{t.Fatal("different pinned direct mutating wrapper")}
    call,ok:=invoke.X.(*ast.CallExpr)
    if !ok||!ident(call.Fun,"pdqsortOrdered")||len(call.Args)!=4||!ident(call.Args[0],"x")||!ident(call.Args[2],"n"){t.Fatal("different pinned wrapper actual descriptor/range forwarding")}
    zero,ok:=call.Args[1].(*ast.BasicLit)
    if !ok||zero.Kind!=token.INT||zero.Value!="0"{t.Fatal("different pinned lower bound")}
    bound,ok:=call.Args[3].(*ast.CallExpr)
    if !ok||len(bound.Args)!=1{t.Fatal("different pinned ordered sort budget")}
    bitsLen,ok:=bound.Fun.(*ast.SelectorExpr)
    if !ok||!ident(bitsLen.X,"bits")||bitsLen.Sel.Name!="Len"{t.Fatal("different pinned ordered sort budget function")}
    unsigned,ok:=bound.Args[0].(*ast.CallExpr)
    if !ok||!ident(unsigned.Fun,"uint")||len(unsigned.Args)!=1||!ident(unsigned.Args[0],"n"){t.Fatal("different pinned length conversion")}
    // The actual source delegates the same descriptor to the ordered
    // implementation; it is not merely a return of a detached array.
    // Do not infer native output or unrelated effect authority here.
    orderedCalls:=map[string]int{}
    ast.Inspect(orderedDecl.Body,func(n ast.Node)bool{if c,ok:=n.(*ast.CallExpr);ok{if id,ok:=c.Fun.(*ast.Ident);ok{orderedCalls[id.Name]++}};return true})
    if orderedCalls["insertionSortOrdered"]==0||orderedCalls["heapSortOrdered"]==0||orderedCalls["partitionOrdered"]==0{
        t.Fatal("different pinned ordered sort algorithm geometry",orderedCalls)
    }

    file:=pkg.Files[0];var fileID IRFileID
    for j:=1;j<len(p.Files);j++{if p.Files[j].AST==file{
        if fileID!=0||p.Files[j].ID!=IRFileID(j)||p.Files[j].Package!=1||string(p.Files[j].Source)!=source{t.Fatal("different actual original parser source")}
        fileID=p.Files[j].ID
    }}
    if fileID==0||p.Compiler==nil||p.Compiler.fs==nil{t.Fatal("missing actual source file")}
    tf:=p.Compiler.fs.File(file.Pos());if tf==nil{t.Fatal("missing actual source token file")}
    ids:=pkg.Type.Scope().Lookup("IDs").Type()
    idType:=pkg.Type.Scope().Lookup("Identifier").Type()
    type site struct{sig *types.Signature; argument types.Object}
    sites:=map[IRSpan]site{}
    plain,named,rawStrings:=0,0,0
    var viewObject,aliasObject types.Object
    var viewSpan IRSpan
    ast.Inspect(file,func(n ast.Node)bool{
        if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE&&len(a.Lhs)==1&&len(a.Rhs)==1{
            if id,ok:=a.Lhs[0].(*ast.Ident);ok{
                if id.Name=="view"{
                    viewObject=pkg.Info.Defs[id]
                    if sx,ok:=a.Rhs[0].(*ast.SliceExpr);ok{
                        lo,hi:=pkg.Info.Types[sx.Low].Value,pkg.Info.Types[sx.High].Value
                        if sx.Slice3||lo==nil||hi==nil||lo.ExactString()!="1"||hi.ExactString()!="4"{t.Fatal("different actual source subview")}
                        viewSpan=IRSpan{File:fileID,Start:tf.Offset(sx.Pos()),End:tf.Offset(sx.End())}
                    }else{t.Fatal("missing actual source subview")}
                }
                if id.Name=="alias"{
                    aliasObject=pkg.Info.Defs[id]
                    rhs,ok:=a.Rhs[0].(*ast.Ident)
                    if !ok||pkg.Info.Uses[rhs]!=viewObject{t.Fatal("different actual source descriptor alias")}
                }
            }
        }
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        fun:=call.Fun
        switch x:=fun.(type){case *ast.IndexExpr:fun=x.X;case *ast.IndexListExpr:fun=x.X}
        sel,ok:=fun.(*ast.SelectorExpr)
        if !ok||pkg.Info.Uses[sel.Sel]!=public{return true}
        inst,ok:=pkg.Info.Instances[sel.Sel]
        actualSig,okSig:=pkg.Info.TypeOf(call.Fun).(*types.Signature)
        if !ok||!okSig||!types.Identical(inst.Type,actualSig)||inst.TypeArgs.Len()!=2||actualSig.Params().Len()!=1||actualSig.Results().Len()!=0||len(call.Args)!=1||call.Ellipsis.IsValid(){t.Fatal("different actual direct void Sort site")}
        args:=[]types.Type{inst.TypeArgs.At(0),inst.TypeArgs.At(1)}
        actual,err:=types.Instantiate(types.NewContext(),sig,args,true)
        slice,ok:=args[0].Underlying().(*types.Slice)
        if err!=nil||!types.Identical(actual,actualSig)||!ok||!types.Identical(slice.Elem(),args[1])||
            !types.Identical(actualSig.Params().At(0).Type(),args[0]){t.Fatal("different actual descriptor type args",args)}
        switch{
        case types.Identical(args[0],types.NewSlice(types.Typ[types.Uint64]))&&types.Identical(args[1],types.Typ[types.Uint64]):plain++
        case types.Identical(args[0],ids)&&types.Identical(args[1],idType):named++
        case types.Identical(args[0],types.NewSlice(types.Typ[types.String]))&&types.Identical(args[1],types.Typ[types.String]):rawStrings++
        default:t.Fatal("unexpected actual direct Sort instantiation",args)
        }
        var arg types.Object
        if id,ok:=ast.Unparen(call.Args[0]).(*ast.Ident);ok{arg=pkg.Info.Uses[id]}
        key:=IRSpan{File:fileID,Start:tf.Offset(call.Pos()),End:tf.Offset(call.End())}
        if _,exists:=sites[key];exists{t.Fatal("duplicate actual direct source site")}
        sites[key]=site{actualSig,arg}
        return true
    })
    numeric,ok:=pkg.Type.Scope().Lookup("numeric").(*types.Func)
    if !ok||numeric.Pkg()!=pkg.Type{t.Fatal("missing actual checked numeric descriptor caller")}
    numericSig,ok:=numeric.Type().(*types.Signature)
    if !ok||numericSig.Params().Len()!=1{t.Fatal("different actual numeric descriptor caller")}
    dataParameter:=numericSig.Params().At(0)
    if viewObject==nil||aliasObject==nil||viewSpan.File==0||!types.Identical(viewObject.Type(),aliasObject.Type())||plain!=3||named!=1||rawStrings!=1||len(sites)!=5{
        t.Fatal("different actual source descriptor/sort site census",plain,named,rawStrings,len(sites))
    }
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal("actual Sort source reachability:",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual Sort source lower:",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual Sort source verify:",err)}
    viewSeen:=0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=public{continue}
        expected,ok:=sites[i.Span]
        if !ok||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Type==0||int(i.Type)>=len(p.Types)||len(i.Inputs)!=1||len(i.Results)!=0||
            !types.Identical(typedIRStockCallableSignature(p.Types[i.Type].Go),expected.sig){t.Fatal("different actual direct void Sort IR site",i.Span)}
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        v:=i.Inputs[0]
        if v==0||int(v)>=len(f.Values)||f.Values[v].Type==0||int(f.Values[v].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[v].Type].Go,expected.sig.Params().At(0).Type()){t.Fatal("different actual sampled descriptor type")}
        if expected.argument==viewObject{
            viewSeen++
            var loaded,viewed *IRInstr
            for _,candidateBlock:=range f.Blocks{for j:=range candidateBlock.Instrs{
                candidate:=&candidateBlock.Instrs[j]
                for _,id:=range candidate.Results{if id==v{if loaded!=nil{t.Fatal("duplicate descriptor producer")};loaded=candidate}}
                if candidate.Op==IRSliceView&&candidate.Span==viewSpan{if viewed!=nil{t.Fatal("duplicate actual source view")};viewed=candidate}
            }}
            if loaded==nil||loaded.Op!=IRLoad||len(loaded.Places)!=1||loaded.Places[0]==0||int(loaded.Places[0])>=len(f.Places)||viewed==nil||len(viewed.Results)!=1{
                t.Fatal("missing actual sampled subview descriptor producer")
            }
            // The actual same-span view must retain the checked base
            // parameter and both original constant value operands;
            // a source span alone would not catch a wrong lower bound.
            producer:=func(id IRValueID)*IRInstr{
                var found *IRInstr
                for _,cb:=range f.Blocks{for j:=range cb.Instrs{candidate:=&cb.Instrs[j];for _,v:=range candidate.Results{
                    if v==id{if found!=nil{return nil};found=candidate}
                }}}
                return found
            }
            exactView:=func(candidate IRInstr)bool{
                if candidate.Op!=IRSliceView||candidate.BoundMask!=3||len(candidate.Places)!=0||len(candidate.Inputs)!=3||len(candidate.Results)!=1{return false}
                base:=producer(candidate.Inputs[0])
                if base==nil||base.Op!=IRLoad||len(base.Places)!=1||base.Places[0]==0||int(base.Places[0])>=len(f.Places){return false}
                basePlace:=f.Places[base.Places[0]]
                if basePlace.Kind!=IRPlaceSymbol||basePlace.Symbol==0||int(basePlace.Symbol)>=len(p.Symbols)||p.Symbols[basePlace.Symbol].Object!=dataParameter{return false}
                for j,want:=range []string{"1","4"}{
                    value:=candidate.Inputs[j+1]
                    bound:=producer(value)
                    if bound==nil||bound.Op!=IRConst||bound.Constant==nil||bound.Constant.ExactString()!=want||
                        len(bound.Inputs)!=0||len(bound.Places)!=0||len(bound.Results)!=1||bound.Results[0]!=value||
                        value==0||int(value)>=len(f.Values)||f.Values[value].Type==0||int(f.Values[value].Type)>=len(p.Types)||
                        !types.Identical(p.Types[f.Values[value].Type].Go,types.Typ[types.Int]){return false}
                }
                return true
            }
            if !exactView(*viewed){t.Fatal("different actual lowered original Sort subview operands")}
            wrong:=*viewed;wrong.Inputs=append([]IRValueID(nil),viewed.Inputs...);wrong.Inputs[1]=wrong.Inputs[2]
            if exactView(wrong){t.Fatal("wrong lower bound mistaken for checked Sort subview")}
            wrong=*viewed;wrong.BoundMask=2
            if exactView(wrong){t.Fatal("missing lower bound mistaken for checked Sort subview")}
            wrong=*viewed;wrong.Inputs=append([]IRValueID(nil),viewed.Inputs...);wrong.Inputs[0]=v
            if exactView(wrong){t.Fatal("wrong local base mistaken for checked Sort subview")}
            place:=f.Places[loaded.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=viewObject{t.Fatal("different actual loaded view symbol")}
            stores:=0
            for _,candidateBlock:=range f.Blocks{for _,candidate:=range candidateBlock.Instrs{
                if candidate.Op==IRStore&&len(candidate.Places)==1&&candidate.Places[0]!=0&&int(candidate.Places[0])<len(f.Places)&&f.Places[candidate.Places[0]].Symbol==place.Symbol&&
                    len(candidate.Inputs)==1&&candidate.Inputs[0]==viewed.Results[0]{stores++}
            }}
            if stores!=1{t.Fatal("missing exact actual view descriptor initialization",stores)}
        }
        delete(sites,i.Span)
    }}}
    if len(sites)!=0||viewSeen!=1{t.Fatal("missing actual direct void Sort sites",len(sites),viewSeen)}
    defer func(){
        value:=recover();if value==nil{return}
        refusal,ok:=value.(Reject);if !ok{panic(value)}
        if refusal.Code!="typed-ir-unsupported"||refusal.Detail!="typed-ir external package initialization not yet lowered: slices"{t.Fatalf("different actual direct Sort source refusal: %+v",refusal)}
        t.Logf("actual direct Sort source refusal: %+v",refusal)
    }()
    status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
    t.Fatalf("ordinary direct Sort source emission returned %d; reassess actual boundary",status)
}
