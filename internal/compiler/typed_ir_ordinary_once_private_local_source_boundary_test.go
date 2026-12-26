package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "slices"
    "testing"
)

// This checked-source measurement is independent of TreeDB's actual
// snapshot iterator close routine. It isolates the reusable standard
// Once method and direct captured scalar callback in a private local
// ordinary owner. It never executes the source command or emitted Rust.
func TestTypedIROrdinaryOncePrivateLocalCurrentSourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    const fixture=`package main
import "sync"
func exercise() int {
    var once sync.Once
    var second sync.Once
    score:=10
    once.Do(func(){ score += 7 })
    once.Do(func(){ score += 100 })
    second.Do(func(){ score -= 2 })
    return score
}
func main(){ println(exercise()) }
`
    files:=map[string]string{
        "go.mod":"module example.test/ordinaryonceboundary\n\ngo 1.23\n",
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
        t.Fatal("actual sole ordinary command and one checked stock import")
    }
    stock:=owner.Type.Imports()[0]
    if stock==nil||stock.Path()!="sync"||!p.StockPaths["sync"]||p.packageIDs[stock]!=0{
        t.Fatal("actual canonical stock sync import identity")
    }
    obj,ok:=stock.Scope().Lookup("Once").(*types.TypeName)
    if !ok||obj==nil||obj.IsAlias(){t.Fatal("actual stock nominal Once")}
    once,ok:=obj.Type().(*types.Named)
    if !ok||once.Obj()!=obj||once.Origin()!=once||obj.Pkg()!=stock{
        t.Fatal("actual canonical Once nominal origin")
    }
    doSel:=types.NewMethodSet(types.NewPointer(once)).Lookup(stock,"Do")
    if doSel==nil{t.Fatal("actual canonical Once pointer method")}
    method,ok:=doSel.Obj().(*types.Func)
    if !ok||method.Pkg()!=stock||method.Origin()!=method||method.Name()!="Do"{t.Fatal("actual checked Once.Do")}
    sig,ok:=method.Type().(*types.Signature)
    if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(once))||
        sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0{
        t.Fatal("actual canonical receiver and one void callback parameter")
    }
    cb,ok:=sig.Params().At(0).Type().(*types.Signature)
    if !ok||cb.Recv()!=nil||cb.Params().Len()!=0||cb.Results().Len()!=0||cb.Variadic(){
        t.Fatal("actual canonical empty callback signature")
    }
    exercise,ok:=owner.Type.Scope().Lookup("exercise").(*types.Func)
    if !ok||exercise==nil{t.Fatal("actual local exercise declaration")}
    var decl *ast.FuncDecl
    for _,node:=range owner.Files[0].Decls{
        if f,ok:=node.(*ast.FuncDecl);ok&&owner.Info.Defs[f.Name]==exercise{decl=f}
    }
    if decl==nil||decl.Body==nil{t.Fatal("actual checked exercise body")}
    vars:=map[string]*types.Var{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok{
            if v,ok:=owner.Info.Defs[id].(*types.Var);ok&&v!=nil{vars[id.Name]=v}
        }
        return true
    })
    if len(vars)!=3||vars["once"]==nil||vars["second"]==nil||vars["score"]==nil||
        vars["once"]==vars["second"]||!types.Identical(vars["once"].Type(),once)||
        !types.Identical(vars["second"].Type(),once)||!types.Identical(vars["score"].Type(),types.Typ[types.Int]){
        t.Fatal("actual independent local Once owners and captured scalar")
    }
    owners:=[]string{}
    literals:=map[*ast.FuncLit]bool{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        sel,ok:=call.Fun.(*ast.SelectorExpr)
        if !ok{t.Fatal("unexpected actual call shape")}
        selection:=owner.Info.Selections[sel]
        id,ok:=sel.X.(*ast.Ident)
        if !ok||selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=method||
            !types.Identical(selection.Recv(),once)||owner.Info.Uses[sel.Sel]!=method||
            owner.Info.Uses[id]!=vars[id.Name]||len(call.Args)!=1||call.Ellipsis.IsValid(){
            t.Fatal("actual checked direct Once.Do method/call and local owner")
        }
        literal,ok:=call.Args[0].(*ast.FuncLit)
        if !ok||literals[literal]||!types.Identical(owner.Info.TypeOf(literal),cb)||literal.Body==nil||
            len(literal.Body.List)!=1{
            t.Fatal("actual independent direct void callback")
        }
        mutation,ok:=literal.Body.List[0].(*ast.AssignStmt)
        if !ok||len(mutation.Lhs)!=1||len(mutation.Rhs)!=1{t.Fatal("actual callback scalar mutation")}
        captured,ok:=mutation.Lhs[0].(*ast.Ident)
        if !ok||owner.Info.Uses[captured]!=vars["score"]{t.Fatal("actual checked same lexically captured scalar")}
        literals[literal]=true
        owners=append(owners,id.Name)
        return true
    })
    if len(literals)!=3||!slices.Equal(owners,[]string{"once","once","second"}){
        t.Fatal("different actual sequential source call/owner census",owners)
    }
    // Run only the ordinary compiler for the independently identical
    // source. The current stock initialization fence precedes any
    // claim about whether the Once method itself can be emitted.
    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    out:=filepath.Join(root,"output")
    cmd:=exec.Command(binary,"-test.run=^TestTypedIROrdinaryOnceBoundaryCLIChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
    cmd.Env=append(os.Environ(),"RG_ORDINARY_ONCE_BOUNDARY_CHILD=1")
    var stdout,stderr bytes.Buffer
    cmd.Stdout=&stdout;cmd.Stderr=&stderr
    err=cmd.Run()
    status,ok:=err.(*exec.ExitError)
    if !ok||status.ExitCode()!=2||stdout.Len()!=0{
        t.Fatalf("expected actual ordinary source eligibility refusal only: %v %s %s",err,stdout.String(),stderr.String())
    }
    var refusal Reject
    if err=json.Unmarshal(stderr.Bytes(),&refusal);err!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="typed-ir external package initialization not yet lowered: sync"{
        t.Fatalf("different actual first Once source eligibility barrier: %v %s",err,stderr.String())
    }
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected published Rust output",err)}
    for path,body:=range files{
        raw,e:=os.ReadFile(filepath.Join(source,path))
        if e!=nil||string(raw)!=body{t.Fatal("source changed",path,e)}
    }
}

func TestTypedIROrdinaryOnceBoundaryCLIChild(t *testing.T){
    if os.Getenv("RG_ORDINARY_ONCE_BOUNDARY_CHILD")!="1"{return}
    for i,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[i+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}
