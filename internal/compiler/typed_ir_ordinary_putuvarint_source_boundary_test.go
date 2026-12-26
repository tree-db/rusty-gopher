package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

// Source-only ordinary boundary: the existing canonical read provider
// must own the stock binary import independently of a direct mutating
// PutUvarint call on a sampled sub-slice. No writes are executed here.
func TestTypedIROrdinaryPutUvarintCurrentSourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    const fixture=`package main
import "encoding/binary"
func exercise()int{
    buf:=[]byte{0xaa,0xbb,0,0,0,0,0,0,0,0xcc}
    n:=binary.PutUvarint(buf[2:9],300)
    value,used:=binary.Uvarint(buf[2:2+n])
    return n+int(value)+used+int(buf[0])+int(buf[9])
}
func main(){println(exercise())}
`
    files:=map[string]string{
        "go.mod":"module example.test/ordinaryputuvarintboundary\n\ngo 1.23\n",
        "main.go":fixture,
    }
    for path,body:=range files{
        if err=os.WriteFile(filepath.Join(source,path),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
        t.Fatal("could not establish actual ordinary Go profile",err)
    }
    if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
        t.Skip("ordinary exact binary source boundary requires Go 1.26.3 linux/amd64")
    }
    p,err:=loadTypedIR(source,".","omit")
    if err!=nil||p==nil||p.Compiler==nil||p.Entry==0||int(p.Entry)>=len(p.Symbols)||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.StockProfile==nil||p.IntBits!=64{
        t.Fatal("actual ordinary checked source",err)
    }
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil||len(owner.Files)!=1||len(owner.Type.Imports())!=1{
        t.Fatal("actual sole local package and checked stock import")
    }
    binaryPkg:=owner.Type.Imports()[0]
    if binaryPkg==nil||binaryPkg.Path()!="encoding/binary"||!p.StockPaths["encoding/binary"]||p.packageIDs[binaryPkg]!=0{
        t.Fatal("actual ordinary canonical encoding/binary")
    }
    put,ok:=binaryPkg.Scope().Lookup("PutUvarint").(*types.Func)
    read,ok2:=binaryPkg.Scope().Lookup("Uvarint").(*types.Func)
    if !ok||!ok2||put==nil||read==nil||put.Pkg()!=binaryPkg||read.Pkg()!=binaryPkg||
        put.Origin()!=put||read.Origin()!=read{
        t.Fatal("actual original canonical stock functions")
    }
    byts:=types.NewSlice(types.Typ[types.Uint8])
    ps,ok:=put.Type().(*types.Signature)
    if !ok||ps.Recv()!=nil||ps.Variadic()||ps.Params().Len()!=2||ps.Results().Len()!=1||
        !types.Identical(ps.Params().At(0).Type(),byts)||
        !types.Identical(ps.Params().At(1).Type(),types.Typ[types.Uint64])||
        !types.Identical(ps.Results().At(0).Type(),types.Typ[types.Int]){
        t.Fatal("different actual mutating PutUvarint declaration")
    }
    if _,matched,e:=typedIRVarintSignature(read);e!=nil||!matched{
        t.Fatal("actual read declaration no longer owns established varint provider",e)
    }
    if _,matched,e:=typedIRVarintSignature(put);e!=nil||matched{
        t.Fatal("actual PutUvarint is no longer the unowned mutating source boundary",e)
    }
    exercise,ok:=owner.Type.Scope().Lookup("exercise").(*types.Func)
    if !ok||exercise==nil{t.Fatal("actual local caller")}
    var decl *ast.FuncDecl
    for _,node:=range owner.Files[0].Decls{
        if f,ok:=node.(*ast.FuncDecl);ok&&owner.Info.Defs[f.Name]==exercise{decl=f}
    }
    if decl==nil||decl.Body==nil{t.Fatal("actual local caller declaration")}
    var local *types.Var
    sites:=map[*types.Func]*ast.CallExpr{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.Ident:
            if x.Name=="buf"&&owner.Info.Defs[x]!=nil{local,_=owner.Info.Defs[x].(*types.Var)}
        case *ast.CallExpr:
            sel,ok:=x.Fun.(*ast.SelectorExpr);if !ok{return true}
            fn,_:=owner.Info.Uses[sel.Sel].(*types.Func)
            if fn!=put&&fn!=read{return true}
            if sites[fn]!=nil||owner.Info.Selections[sel]!=nil||x.Ellipsis.IsValid(){
                t.Fatal("different checked direct package function source")
            }
            sites[fn]=x
        }
        return true
    })
    if local==nil||!types.Identical(local.Type(),byts)||len(sites)!=2||
        len(sites[put].Args)!=2||len(sites[read].Args)!=1{
        t.Fatal("actual local byte slice and independent exact direct calls")
    }
    for _,fn:=range []*types.Func{put,read}{
        view,ok:=sites[fn].Args[0].(*ast.SliceExpr)
        if !ok||view.Slice3||view.Low==nil||view.High==nil{
            t.Fatal("actual explicitly bounded sampled slice",fn.Name())
        }
        id,ok:=view.X.(*ast.Ident)
        if !ok||owner.Info.Uses[id]!=local||!types.Identical(owner.Info.TypeOf(view),byts){
            t.Fatal("actual same local slice backing source",fn.Name())
        }
        low,ok:=constant.Int64Val(owner.Info.Types[view.Low].Value)
        if !ok||low!=2{t.Fatal("actual nonzero lower bound",fn.Name())}
        if fn==put{
            high,ok:=constant.Int64Val(owner.Info.Types[view.High].Value)
            value,ok2:=constant.Uint64Val(owner.Info.Types[sites[put].Args[1]].Value)
            if !ok||high!=9||!ok2||value!=300{t.Fatal("actual checked upper bound and fixed scalar value")}
        }
    }
    // Inspect only the normal typed source graph and existing stock
    // preparation. The source command and eventual Rust never run.
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil||bindings.Graph==nil{t.Fatal("actual ordinary concrete graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual ordinary typed lowering",err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,bindings)
    if err!=nil{t.Fatal("actual checked ordinary interface inventory",err)}
    roots,err:=inventory.localRoots()
    if err!=nil||len(roots)!=0{t.Fatal("unexpected local dynamic method roots",err)}
    planner,err:=inventory.finish()
    if err!=nil{t.Fatal("actual checked ordinary interface planner",err)}
    stock,err:=prepareTypedIRStock(planner,bindings)
    if err!=nil||stock==nil||stock.varints==nil||stock.varints.profile==nil||
        !stock.varints.ownsStandardImport(owner.Type,binaryPkg)||!planner.ownsStandardImport(owner.Type,binaryPkg){
        t.Fatal("existing Uvarint owner must independently prepare actual binary startup",err)
    }
    calls:=map[*types.Func]int{}
    for _,f:=range p.Functions{
        if f.Decl!=decl{continue}
        producers:=map[IRValueID]IRInstr{}
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                for _,id:=range i.Results{
                    if id==0{t.Fatal("invalid actual IR result")}
                    if _,exists:=producers[id];exists{t.Fatal("duplicate actual result producer",id)}
                    producers[id]=i
                }
            }
        }
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
                if fn!=put&&fn!=read{continue}
                calls[fn]++
                if i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||i.Spread||i.Ellipsis||
                    len(i.Places)!=0||len(i.Inputs)==0||i.Span!=p.Span(f.File,sites[fn]){
                    t.Fatal("actual direct stock call identity",fn.Name())
                }
                if fn==put&&(len(i.Inputs)!=2||len(i.Results)!=1||stock.varints.matchesSymbol(i.Symbol))||
                    fn==read&&(len(i.Inputs)!=1||len(i.Results)!=2||!stock.varints.matchesSymbol(i.Symbol)){
                    t.Fatal("actual unowned mutating versus independently owned read call",fn.Name())
                }
                v:=producers[i.Inputs[0]]
                if v.Op!=IRSliceView||v.BoundMask!=3||len(v.Places)!=0||len(v.Inputs)!=3||
                    len(v.Results)!=1||v.Span!=p.Span(f.File,sites[fn].Args[0]){
                    t.Fatal("actual sampled checked slice view",fn.Name())
                }
                low:=producers[v.Inputs[1]]
                if low.Op!=IRConst||low.Constant==nil{
                    t.Fatal("actual sampled low bound constant producer",fn.Name())
                }
                if value,ok:=constant.Int64Val(low.Constant);!ok||value!=2{
                    t.Fatal("different actual sampled low bound",fn.Name())
                }
                if fn==put{
                    high:=producers[v.Inputs[2]]
                    if high.Op!=IRConst||high.Constant==nil{t.Fatal("actual sampled high bound constant producer")}
                    if value,ok:=constant.Int64Val(high.Constant);!ok||value!=9{
                        t.Fatal("different actual sampled PutUvarint high bound")
                    }
                }
                input:=producers[v.Inputs[0]]
                if input.Op!=IRLoad||len(input.Places)!=1||input.Places[0]==0||int(input.Places[0])>=len(f.Places){
                    t.Fatal("actual sampled whole local slice load",fn.Name())
                }
                place:=f.Places[input.Places[0]]
                if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
                    place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
                    p.Symbols[place.Symbol].Object!=local||
                    !types.Identical(p.Types[f.Values[i.Inputs[0]].Type].Go,byts){
                    t.Fatal("actual same whole local slice source and sampled typed view",fn.Name())
                }
                if fn==put&&(!types.Identical(p.Types[f.Values[i.Inputs[1]].Type].Go,types.Typ[types.Uint64])||
                    !types.Identical(p.Types[f.Values[i.Results[0]].Type].Go,types.Typ[types.Int])){
                    t.Fatal("actual mutating call scalar input/result types")
                }
            }
        }
    }
    if calls[put]!=1||calls[read]!=1{t.Fatal("different actual typed stock call census",calls)}
    if len(p.Compiler.files["src/main.rs"])!=0{t.Fatal("source measurement unexpectedly emitted Rust")}
    // Independent ordinary production compiler only: the already
    // admitted binary startup must not disguise the absent mutating call.
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    out:=filepath.Join(root,"output")
    cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintBoundaryCLIChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
    cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_BOUNDARY_CHILD=1")
    var stdout,stderr bytes.Buffer
    cmd.Stdout=&stdout;cmd.Stderr=&stderr
    err=cmd.Run()
    status,ok:=err.(*exec.ExitError)
    if !ok||status.ExitCode()!=2||stdout.Len()!=0{
        t.Fatalf("expected actual ordinary compiler refusal only: %v %s %s",err,stdout.String(),stderr.String())
    }
    var refusal Reject
    if err=json.Unmarshal(stderr.Bytes(),&refusal);err!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="external call PutUvarint needs a generic standard-library adapter"||
        refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
        t.Fatalf("different actual first mutating varint boundary: %v %s",err,stderr.String())
    }
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected published Rust output",err)}
    for path,body:=range files{
        raw,e:=os.ReadFile(filepath.Join(source,path))
        if e!=nil||string(raw)!=body{t.Fatal("source changed",path,e)}
    }
}

func TestTypedIROrdinaryPutUvarintBoundaryCLIChild(t *testing.T){
    if os.Getenv("RG_ORDINARY_PUTUVARINT_BOUNDARY_CHILD")!="1"{return}
    for i,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[i+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}
