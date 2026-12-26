package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

// Fresh typed ordinary source-only measurement for canonical sort.Slice.
// It isolates a function-local named record slice, exact boxed slice
// argument, and a direct indexed comparator capturing the live slice and
// calling an ordinary local helper. No sorting application is executed.
func TestTypedIROrdinaryIndexedSortSliceCurrentSourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    const fixture=`package main
import "sort"
func lessKey(a,b int)bool{return a<b}
func collect()int{
    type probeRef struct{key int; original int}
    refs:=[]probeRef{{key:7,original:1},{key:2,original:2},{key:4,original:3}}
    sort.Slice(refs,func(i,j int)bool{return lessKey(refs[i].key,refs[j].key)})
    return refs[0].original*100+refs[1].original*10+refs[2].original
}
func main(){println(collect())}
`
    files:=map[string]string{
        "go.mod":"module example.test/ordinaryindexedsortboundary\n\ngo 1.23\n",
        "main.go":fixture,
    }
    for path,body:=range files{
        if err=os.WriteFile(filepath.Join(source,path),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(source,".","omit")
    if err!=nil||p==nil||p.Compiler==nil||p.Entry==0||int(p.Entry)>=len(p.Symbols)||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.StockProfile==nil{
        t.Fatal("actual ordinary checked source",err)
    }
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil||len(owner.Files)!=1||len(owner.Type.Imports())!=1{
        t.Fatal("actual sole ordinary checked package and stock import")
    }
    stock:=owner.Type.Imports()[0]
    if stock==nil||stock.Path()!="sort"||!p.StockPaths["sort"]||p.packageIDs[stock]!=0{
        t.Fatal("actual canonical checked sort package")
    }
    sortSlice,ok:=stock.Scope().Lookup("Slice").(*types.Func)
    if !ok||sortSlice==nil||sortSlice.Origin()!=sortSlice||sortSlice.Pkg()!=stock{t.Fatal("actual canonical sort.Slice")}
    signature,ok:=sortSlice.Type().(*types.Signature)
    if !ok||signature.Recv()!=nil||signature.Variadic()||signature.Params().Len()!=2||signature.Results().Len()!=0{
        t.Fatal("actual sort.Slice signature")
    }
    boxed,ok:=types.Unalias(signature.Params().At(0).Type()).Underlying().(*types.Interface)
    comparator,ok2:=signature.Params().At(1).Type().(*types.Signature)
    if !ok||boxed.NumMethods()!=0||!boxed.IsMethodSet()||!ok2||comparator.Recv()!=nil||
        comparator.Variadic()||comparator.Params().Len()!=2||comparator.Results().Len()!=1||
        !types.Identical(comparator.Params().At(0).Type(),types.Typ[types.Int])||
        !types.Identical(comparator.Params().At(1).Type(),types.Typ[types.Int])||
        !types.Identical(comparator.Results().At(0).Type(),types.Typ[types.Bool]){
        t.Fatal("actual checked boxed and index comparator parameters")
    }
    collect,ok:=owner.Type.Scope().Lookup("collect").(*types.Func)
    helper,ok2:=owner.Type.Scope().Lookup("lessKey").(*types.Func)
    if !ok||!ok2||collect==nil||helper==nil||collect.Origin()!=collect||helper.Origin()!=helper{
        t.Fatal("actual ordinary local caller and comparator helper")
    }
    var decl *ast.FuncDecl
    for _,node:=range owner.Files[0].Decls{
        if f,ok:=node.(*ast.FuncDecl);ok&&owner.Info.Defs[f.Name]==collect{decl=f}
    }
    if decl==nil||decl.Body==nil{t.Fatal("actual local caller declaration")}
    var local *types.TypeName
    var data *types.Var
    var site *ast.CallExpr
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.TypeSpec:
            if x.Name.Name=="probeRef"{local,_=owner.Info.Defs[x.Name].(*types.TypeName)}
        case *ast.Ident:
            if x.Name=="refs"&&owner.Info.Defs[x]!=nil{data,_=owner.Info.Defs[x].(*types.Var)}
        case *ast.CallExpr:
            if sel,ok:=x.Fun.(*ast.SelectorExpr);ok&&owner.Info.Uses[sel.Sel]==sortSlice{
                if site!=nil{t.Fatal("duplicate actual sort.Slice source site")}
                site=x
                if owner.Info.Selections[sel]!=nil{t.Fatal("package function incorrectly represented as a method")}
            }
        }
        return true
    })
    if local==nil||local.Pkg()!=owner.Type||local.Parent()==owner.Type.Scope()||local.IsAlias()||data==nil||
        site==nil||len(site.Args)!=2||site.Ellipsis.IsValid(){
        t.Fatal("actual local nominal record, slice and direct sort source site")
    }
    nominal,ok:=local.Type().(*types.Named)
    slice,ok2:=data.Type().(*types.Slice)
    if !ok||!ok2||nominal.Obj()!=local||nominal.Origin()!=nominal||!types.Identical(slice.Elem(),nominal)||
        !types.AssignableTo(slice,signature.Params().At(0).Type()){
        t.Fatal("actual local named record slice assignable to boxed interface")
    }
    record,ok:=nominal.Underlying().(*types.Struct)
    if !ok||record.NumFields()!=2||record.Field(0).Name()!="key"||record.Field(1).Name()!="original"||
        !types.Identical(record.Field(0).Type(),types.Typ[types.Int])||
        !types.Identical(record.Field(1).Type(),types.Typ[types.Int]){
        t.Fatal("actual checked scalar record fields")
    }
    sliceArg,ok:=site.Args[0].(*ast.Ident)
    literal,ok2:=site.Args[1].(*ast.FuncLit)
    if !ok||owner.Info.Uses[sliceArg]!=data||!ok2||literal.Body==nil||len(literal.Body.List)!=1||
        !types.Identical(owner.Info.TypeOf(literal),comparator){
        t.Fatal("actual same live local slice and direct callback literal")
    }
    actualSig,ok:=owner.Info.TypeOf(literal).(*types.Signature)
    ret,ok2:=literal.Body.List[0].(*ast.ReturnStmt)
    if !ok||!ok2||len(ret.Results)!=1{t.Fatal("actual direct comparator return")}
    compare,ok:=ret.Results[0].(*ast.CallExpr)
    if !ok||len(compare.Args)!=2||compare.Ellipsis.IsValid(){t.Fatal("actual direct local helper call")}
    helperID,ok:=compare.Fun.(*ast.Ident)
    if !ok||owner.Info.Uses[helperID]!=helper{t.Fatal("actual local comparison helper identity")}
    for i,arg:=range compare.Args{
        field,ok:=arg.(*ast.SelectorExpr)
        if !ok||field.Sel.Name!="key"{t.Fatal("actual captured indexed key field")}
        selected:=owner.Info.Selections[field]
        indexed,ok:=field.X.(*ast.IndexExpr)
        if !ok||selected==nil||selected.Kind()!=types.FieldVal||selected.Obj()!=record.Field(0)||
            len(selected.Index())!=1||selected.Index()[0]!=0||selected.Indirect(){
            t.Fatal("actual checked direct record field")
        }
        array,ok:=indexed.X.(*ast.Ident)
        index,ok2:=indexed.Index.(*ast.Ident)
        if !ok||!ok2||owner.Info.Uses[array]!=data||owner.Info.Uses[index]!=actualSig.Params().At(i){
            t.Fatal("actual same checked lexical slice capture and exact index formal")
        }
    }

    // Observe source/IR only: the direct external call should receive an
    // actual interface box of the same checked local slice and direct
    // callback closure. No adapter, startup or output grant is made.
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil||bindings.Graph==nil{t.Fatal("actual normal concrete graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual normal source/IR lowering",err)}
    calls:=0
    for _,f:=range p.Functions{
        if f.Decl!=decl{continue}
        producers:=map[IRValueID]IRInstr{}
        for _,block:=range f.Blocks[1:]{
            for _,instr:=range block.Instrs{
                for _,id:=range instr.Results{
                    if id==0{t.Fatal("invalid actual IR result identity")}
                    if _,exists:=producers[id];exists{t.Fatal("duplicate actual IR result producer",id)}
                    producers[id]=instr
                }
            }
        }
        for _,block:=range f.Blocks[1:]{
            for _,instr:=range block.Instrs{
                if instr.Op!=IRCall||instr.Symbol==0||int(instr.Symbol)>=len(p.Symbols)||p.Symbols[instr.Symbol].Object!=sortSlice{continue}
                calls++
                if len(instr.Inputs)!=2||len(instr.Results)!=0{t.Fatal("actual typed direct sort.Slice call arity")}
                box:=producers[instr.Inputs[0]]
                closure:=producers[instr.Inputs[1]]
                if box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||
                    closure.Op!=IRMakeClosure||closure.Closure==0||len(closure.Results)!=1{
                    t.Fatal("actual direct boxed source slice and literal closure producers")
                }
                load:=producers[box.Inputs[0]]
                if load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1||
                    load.Places[0]==0||int(load.Places[0])>=len(f.Places)||
                    len(closure.Places)!=1||closure.Places[0]==0||int(closure.Places[0])>=len(f.Places){
                    t.Fatal("actual boxed slice load and capture places")
                }
                whole:=f.Places[load.Places[0]]
                captured:=f.Places[closure.Places[0]]
                if whole.Kind!=IRPlaceSymbol||whole.Symbol==0||int(whole.Symbol)>=len(p.Symbols)||
                    whole.Parent!=0||whole.Base!=0||whole.Index!=0||len(whole.Field)!=0||
                    p.Symbols[whole.Symbol].Object!=data||captured.Kind!=IRPlaceSymbol||
                    captured.Symbol!=whole.Symbol||captured.Parent!=0||captured.Base!=0||captured.Index!=0||len(captured.Field)!=0{
                    t.Fatal("actual box and callback share the same checked whole local slice")
                }
                fact:=bindings.Graph.Closure(closure.Closure)
                if fact==nil||fact.Instance!=f.Instance||fact.Package!=owner||fact.Literal!=literal||
                    len(fact.Captures)!=1||fact.Captures[0].Var!=data||
                    load.Span!=p.Span(f.File,sliceArg)||closure.Span!=p.Span(f.File,literal)||instr.Span!=p.Span(f.File,site){
                    t.Fatal("actual callback literal, capture and checked source span provenance")
                }
                checkedSlice,e:=bindings.Graph.ActualType(f.Instance,data.Type())
                if e!=nil||!types.Identical(p.Types[f.Values[box.Inputs[0]].Type].Go,checkedSlice)||
                    !types.Identical(p.Types[f.Values[instr.Inputs[0]].Type].Go,signature.Params().At(0).Type())||
                    !types.Identical(p.Types[f.Values[instr.Inputs[1]].Type].Go,signature.Params().At(1).Type()){
                    t.Fatal("actual typed call preserves checked boxed slice and index callback",e)
                }
            }
        }
    }
    if calls!=1{t.Fatal("different actual concrete sort.Slice call census",calls)}
    if len(p.Compiler.files["src/main.rs"])!=0{t.Fatal("source measurement unexpectedly emitted Rust")}

    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    out:=filepath.Join(root,"output")
    cmd:=exec.Command(binary,"-test.run=^TestTypedIROrdinaryIndexedSortSliceBoundaryCLIChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
    cmd.Env=append(os.Environ(),"RG_ORDINARY_INDEXED_SORT_BOUNDARY_CHILD=1")
    var stdout,stderr bytes.Buffer
    cmd.Stdout=&stdout;cmd.Stderr=&stderr
    err=cmd.Run()
    status,ok:=err.(*exec.ExitError)
    if !ok||status.ExitCode()!=2||stdout.Len()!=0{
        t.Fatalf("expected actual ordinary source eligibility refusal only: %v %s %s",err,stdout.String(),stderr.String())
    }
    var refusal Reject
    if err=json.Unmarshal(stderr.Bytes(),&refusal);err!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="typed-ir external package initialization not yet lowered: sort"{
        t.Fatalf("different actual first sort.Slice source eligibility barrier: %v %s",err,stderr.String())
    }
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected published Rust output",err)}
    for path,body:=range files{
        raw,e:=os.ReadFile(filepath.Join(source,path))
        if e!=nil||string(raw)!=body{t.Fatal("source changed",path,e)}
    }
}

func TestTypedIROrdinaryIndexedSortSliceBoundaryCLIChild(t *testing.T){
    if os.Getenv("RG_ORDINARY_INDEXED_SORT_BOUNDARY_CHILD")!="1"{return}
    for i,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[i+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}
