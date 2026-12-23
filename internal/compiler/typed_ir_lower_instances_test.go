package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "testing"
)

func lowerConcreteIRSource(t *testing.T,source string)*IRProgram{
    return lowerConcreteIRSourceVersion(t,source,"go1.26")
}
func lowerConcreteIRSourceVersion(t *testing.T,source,version string)*IRProgram{
    t.Helper()
    root:=t.TempDir()
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,filepath.Join(root,"program.go"),source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
        Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
    conf:=types.Config{GoVersion:version,Sizes:types.SizesFor("gc","amd64")}
    pkg,err:=conf.Check("arbitrary/concrete/program",fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    q:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:root},
        Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
    c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{pkg.Path():q}}
    p,err:=newTypedIRProgram(c,map[*ast.File][]byte{file:[]byte(source)})
    if err!=nil{t.Fatal(err)}
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal(err)}
    for _,f:=range p.Functions{checkOrdinaryIRGraph(t,f)}
    return p
}

func TestTypedIRConcreteInstancesAndRealPackageInitializer(t *testing.T){
    p:=lowerConcreteIRSource(t,`package main
func id[T any](x T)T{return x}
var initialized=id(4)
func init(){initialized++}
func main(){println(id(1),id("two"),initialized)}
`)
    seen:=map[types.BasicKind]IRSymbolID{}
    for _,f:=range p.Functions{
        obj,_:=p.Symbols[f.Symbol].Object.(*types.Func)
        if obj==nil||obj.Origin().Name()!="id"{continue}
        s:=p.Types[f.Signature]
        if f.Instance==0||len(s.Params)!=1||len(s.Results)!=1||s.Params[0]!=s.Results[0]{t.Fatal("generic body has no concrete checker signature")}
        kind:=p.Types[s.Params[0]].Basic
        if kind!=types.Int&&kind!=types.String{t.Fatalf("unproved generic argument %d",kind)}
        if seen[kind]!=0{t.Fatal("duplicated concrete generic instance")}
        seen[kind]=f.Symbol
    }
    if len(seen)!=2||seen[types.Int]==seen[types.String]{t.Fatal("distinct concrete instances lost identity")}
    pack:=p.Packages[1]
    init:=p.Function(pack.InitFunction)
    if init==nil||!init.InitOwner||len(pack.InitFuncs)!=1{t.Fatal("checked package initialization owner missing")}
    called,stored:=false,false
    for _,b:=range init.Blocks{for _,op:=range b.Instrs{
        if op.Op==IRCall&&op.Symbol==seen[types.Int]{called=true}
        if op.Op==IRStore&&len(op.Places)==1&&p.Symbols[init.Places[op.Places[0]].Symbol].Name=="initialized"{
            if !called{t.Fatal("global store precedes concrete initializer call")}
            stored=true
        }
    }}
    if !called||!stored{t.Fatal("original checker InitOrder was not lowered")}
}

func TestTypedIRConcreteClosureMethodAndVariadicTuples(t *testing.T){
    p:=lowerConcreteIRSource(t,`package main
type wrap struct{ x int }
func (w wrap) Get()int{return w.x}
func counter(n int)func()int{return func()int{n++;return n}}
func sum(x int,xs ...int)int{for _,v:=range xs{x+=v};return x}
func main(){
    f:=counter(4)
    println(f(),f())
    w:=wrap{x:3}
    m:=w.Get
    println(m(),wrap.Get(w))
    s:=[]int{2,3}
    println(sum(1),sum(1,2,3),sum(1,s...))
}
`)
    counter:=ordinaryIRFunction(t,p,"counter")
    foundCapture:=false
    for _,b:=range counter.Blocks{for _,op:=range b.Instrs{
        if op.Op!=IRMakeClosure{continue}
        target:=p.Function(op.Symbol)
        if target==nil||target.Closure==0||len(target.Captures)!=1||len(op.Places)!=1||
            counter.Places[op.Places[0]].Symbol!=target.Captures[0]||target.Captures[0]!=counter.Params[0]{
            t.Fatal("closure did not capture actual parameter cell")
        }
        foundCapture=true
    }}
    main:=ordinaryIRFunction(t,p,"main")
    modes:=map[IRReceiverMode]int{}
    packaging:=map[IROp]int{}
    for _,b:=range main.Blocks{
        defs:=map[IRValueID]IROp{}
        for _,op:=range b.Instrs{
            for _,v:=range op.Results{defs[v]=op.Op}
            if op.Op==IRMethodRef{
                modes[op.Receiver]++
                if op.Receiver==IRReceiverCopy&&len(op.Inputs)!=1||
                    op.Receiver==IRReceiverExplicit&&len(op.Inputs)!=0{t.Fatal("method value/expression receiver timing differs")}
            }
            if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Name=="sum"{
                if len(op.Inputs)!=2||p.Types[main.Values[op.Inputs[1]].Type].Kind!=IRTypeSlice{t.Fatal("variadic input is not the actual final slice")}
                packaging[defs[op.Inputs[1]]]++
            }
        }
    }
    if !foundCapture||modes[IRReceiverCopy]!=1||modes[IRReceiverExplicit]!=1||
        packaging[IRZero]!=1||packaging[IRComposite]!=1||packaging[IRLoad]!=1{
        t.Fatalf("missing concrete callable/variadic ownership %v %v %v",foundCapture,modes,packaging)
    }
}

func TestTypedIRLoopSlotIdentityFollowsCheckedFileVersion(t *testing.T){
    const source=`package main
func main(){
    var callbacks []func()int
    for i:=0;i<2;i++{callbacks=append(callbacks,func()int{return i})}
    var addresses []*int
    for _,v:=range []int{1,2}{addresses=append(addresses,&v)}
    println(callbacks[0](),callbacks[1](),*addresses[0],*addresses[1])
}
`
    for _,version:=range []string{"go1.21","go1.22"}{
        t.Run(version,func(t *testing.T){
            p:=lowerConcreteIRSourceVersion(t,source,version)
            f:=ordinaryIRFunction(t,p,"main")
            classic,rangeDecl:=0,0
            var declarationBlock,initBlock IRBlockID
            rangeDeclBeforeInit:=false
            for _,block:=range f.Blocks{
                for i,op:=range block.Instrs{
                    if op.Op==IRDeclare&&op.Symbol!=0{
                        switch p.Symbols[op.Symbol].Name{
                        case "i":classic++
                        case "v":rangeDecl++;declarationBlock=block.ID
                        }
                    }
                    if op.Op==IRRangeInit{
                        initBlock=block.ID
                        for j:=0;j<i;j++{prior:=block.Instrs[j];if prior.Op==IRDeclare&&p.Symbols[prior.Symbol].Name=="v"{rangeDeclBeforeInit=true}}
                    }
                }
            }
            if rangeDecl!=1||initBlock==0||declarationBlock==0{t.Fatal("missing actual range declaration")}
            if version=="go1.21"{
                if classic!=1||declarationBlock!=initBlock||!rangeDeclBeforeInit{t.Fatal("old Go loop variables must reuse their one declaration slot")}
            }else{
                if classic!=2||declarationBlock==initBlock||rangeDeclBeforeInit{t.Fatal("modern Go loop variables must establish each iteration's fresh slot")}
            }
        })
    }
}
