package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "strings"
    "testing"
)

func lowerOrdinaryIRSource(t *testing.T,path,source string)(*IRProgram,error){
    t.Helper()
    root:=t.TempDir()
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,filepath.Join(root,"ordinary.go"),source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=&types.Info{
        Types:make(map[ast.Expr]types.TypeAndValue),Defs:make(map[*ast.Ident]types.Object),
        Uses:make(map[*ast.Ident]types.Object),Selections:make(map[*ast.SelectorExpr]*types.Selection),
        Scopes:make(map[ast.Node]*types.Scope),Implicits:make(map[ast.Node]types.Object),
        Instances:make(map[*ast.Ident]types.Instance),FileVersions:make(map[*ast.File]string),
    }
    conf:=types.Config{Sizes:types.SizesFor("gc","amd64"),GoVersion:"go1.26"}
    pkg,err:=conf.Check(path,fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    q:=&Package{GoPackage:GoPackage{ImportPath:path,Name:pkg.Name(),Dir:root},
        Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
    c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{path:q}}
    ir,err:=newTypedIRProgram(c,map[*ast.File][]byte{file:[]byte(source)})
    if err!=nil{t.Fatal(err)}
    return ir,lowerTypedIR(ir)
}
func ordinaryIRFunction(t *testing.T,p *IRProgram,name string)*IRFunction{
    t.Helper()
    for _,f:=range p.Functions{if p.Symbols[f.Symbol].Name==name{return f}}
    t.Fatalf("missing lowered function %s",name);return nil
}
func checkOrdinaryIRGraph(t *testing.T,f *IRFunction){
    t.Helper()
    if f.Entry==0||int(f.Entry)>=len(f.Blocks){t.Fatal("missing entry")}
    defs:=map[IRValueID]bool{}
    for i:=1;i<len(f.Blocks);i++{
        b:=f.Blocks[i]
        if b.ID!=IRBlockID(i)||b.Term.Kind==IRTermInvalid{t.Fatalf("open or invalid block: %+v",b)}
        for _,target:=range b.Term.Targets{if target==0||int(target)>=len(f.Blocks){t.Fatal("invalid successor")}}
        for _,op:=range b.Instrs{
            if op.Op==IRInvalid{t.Fatal("invalid instruction")}
            for _,v:=range op.Results{
                if v==0||int(v)>=len(f.Values)||defs[v]||f.Values[v].ID!=v||f.Values[v].Type==0{t.Fatalf("invalid result %d",v)}
                defs[v]=true
            }
            for _,v:=range op.Inputs{if v==0||int(v)>=len(f.Values){t.Fatalf("invalid input %d",v)}}
            for _,p:=range op.Places{if p==0||int(p)>=len(f.Places)||f.Places[p].Type==0{t.Fatalf("invalid place %d",p)}}
        }
    }
    for i:=1;i<len(f.Values);i++{if !defs[IRValueID(i)]{t.Fatalf("value %d has no instruction",i)}}
}

const ordinaryCFGFixture = `package main
func pair(x int)(int,int){ return x*2,x+3 }
func positive(x int)bool { return x>0 }
func calculate(n int)(result int) {
    var a,b=2,5
    a,b=b,a
    x,y:=pair(a)
    result=x+y
outer:
    for i:=0;i<n;i++{
        if i==1 {continue}
        switch i {
        case 0:
            result+=b
            fallthrough
        case 2:
            result+=i+3
        default:
            result-=1
        }
        if result>30 {break outer}
    }
    for j:=range 3 {result+=j}
    if n<0||(n==4&&positive(result)){result++}
    return
}
func jump(x int)int { if x>=0 {goto done}; x+=2; done: return x }
var shared int
func change()int{shared=10;return 2}
func compound()int{shared=3;shared+=change();return shared}
func contextual(v int8)int8{if v==1.0{return v+2};return v-1}
func main(){println(calculate(4),calculate(0),calculate(-1),jump(1),jump(-4),compound(),contextual(1),contextual(4))}
`

func TestTypedIRGenericControlFlowAndSimultaneousAssignment(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/arbitrary/control",ordinaryCFGFixture)
    if err!=nil{t.Fatal(err)}
    for _,f:=range p.Functions{checkOrdinaryIRGraph(t,f)}
    f:=ordinaryIRFunction(t,p,"calculate")
    file:=p.Files[f.File]
    var swap *ast.AssignStmt
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
        a,ok:=n.(*ast.AssignStmt)
        if ok&&a.Tok==token.ASSIGN&&len(a.Lhs)==2{swap=a}
        return true
    })
    if swap==nil{t.Fatal("fixture has no simultaneous assignment")}
    span:=p.Span(f.File,swap)
    _=file
    seenSwap,seenTuple,branches:=false,false,0
    for _,block:=range f.Blocks{
        if block.Term.Kind==IRBranch{branches++}
        index:=map[IRValueID]int{}
        var stores []IRInstr
        var positions []int
        for i,op:=range block.Instrs{
            for _,v:=range op.Results{index[v]=i}
            if op.Op==IRStore&&op.Span==span{stores=append(stores,op);positions=append(positions,i)}
            if op.Op==IRCall&&op.Symbol!=0{
                switch p.Symbols[op.Symbol].Name{
                case "pair":
                    seenTuple=len(op.Results)==2
                }
            }
        }
        if len(stores)!=0{
            if len(stores)!=2{t.Fatal("same Go assignment did not produce two writes")}
            a,b:=stores[0],stores[1]
            first,ok1:=index[a.Inputs[0]];second,ok2:=index[b.Inputs[0]]
            if !ok1||!ok2||first>=positions[0]||second>=positions[0]{t.Fatal("an RHS was evaluated after an LHS write")}
            la,lb:=block.Instrs[first],block.Instrs[second]
            if la.Op!=IRLoad||lb.Op!=IRLoad||
                f.Places[la.Places[0]].Symbol!=f.Places[b.Places[0]].Symbol||
                f.Places[lb.Places[0]].Symbol!=f.Places[a.Places[0]].Symbol{
                t.Fatal("parallel swap lost original two live variable reads")
            }
            seenSwap=true
        }
    }
    if !seenSwap||!seenTuple||branches<7{t.Fatalf("missing generic CFG/tuple effects: %v %v %d",seenSwap,seenTuple,branches)}
    checkOrdinaryIRShortCircuitEdges(t,p,f)
    // Renaming the module path is not an admission criterion.
    changed,err:=lowerOrdinaryIRSource(t,"different/module",ordinaryCFGFixture)
    if err!=nil{t.Fatal(err)}
    g:=ordinaryIRFunction(t,changed,"calculate")
    if len(f.Blocks)!=len(g.Blocks)||len(f.Values)!=len(g.Values)||len(f.Places)!=len(g.Places){t.Fatal("module identity changed generic lowering")}
}

// Trace the fixture's actual logical expressions through the emitted
// CFG, checking branch polarity and merge/value flow rather than only
// counting branches or noticing that the RHS call is not in entry.
func checkOrdinaryIRShortCircuitEdges(t *testing.T,p *IRProgram,f *IRFunction){
    t.Helper()
    var or,and *ast.BinaryExpr
    var rhsCall *ast.CallExpr
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
        x,ok:=n.(*ast.BinaryExpr)
        if !ok||x.Op!=token.LOR{return true}
        y,ok:=ast.Unparen(x.Y).(*ast.BinaryExpr)
        if !ok||y.Op!=token.LAND{return true}
        call,ok:=ast.Unparen(y.Y).(*ast.CallExpr)
        if ok{or,and,rhsCall=x,y,call}
        return true
    })
    if or==nil||and==nil||rhsCall==nil{t.Fatal("fixture lost nested logical expressions")}
    type edge struct{branch,rhs,skip,merge IRBlockID;place IRPlaceID;merged IRValueID}
    inspect:=func(expr *ast.BinaryExpr)edge{
        var out edge
        span:=p.Span(f.File,expr)
        for _,block:=range f.Blocks{
            term:=block.Term
            if term.Kind!=IRBranch||term.Span!=span{continue}
            if out.branch!=0||len(term.Inputs)!=1||len(term.Targets)!=2{t.Fatal("logical expression needs one real two-way branch")}
            out.branch=block.ID
            left,ok:=ast.Unparen(expr.X).(*ast.BinaryExpr)
            if !ok{t.Fatal("fixture lost checked left comparison")}
            defining:=0
            for _,candidate:=range f.Blocks{for _,op:=range candidate.Instrs{
                for _,value:=range op.Results{
                    if value!=term.Inputs[0]{continue}
                    defining++
                    if op.Op!=IRBinary||op.Token!=left.Op||op.Span!=p.Span(f.File,left)||
                        len(op.Inputs)!=2||len(op.Results)!=1{
                        t.Fatal("logical branch does not test its actual left comparison")
                    }
                }
            }}
            if defining!=1{t.Fatal("logical left comparison lacks unique SSA definition")}
            out.rhs,out.skip=term.Targets[0],term.Targets[1]
            if expr.Op==token.LOR{out.rhs,out.skip=term.Targets[1],term.Targets[0]}
            if out.rhs==out.skip{t.Fatal("logical branch lost its conditional RHS edge")}
            skip:=f.Blocks[out.skip]
            if skip.Term.Kind!=IRJump||len(skip.Term.Targets)!=1{t.Fatal("short-circuit edge must bypass RHS and join")}
            out.merge=skip.Term.Targets[0]
            for _,op:=range skip.Instrs{
                if op.Op==IRCall{t.Fatal("short-circuit skip edge evaluates a call")}
                if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&op.Inputs[0]==term.Inputs[0]{
                    if out.place!=0{t.Fatal("ambiguous short-circuit result slot")}
                    out.place=op.Places[0]
                }
            }
            if out.place==0{t.Fatal("short-circuit skipped path does not preserve its actual left result")}
            for _,op:=range f.Blocks[out.merge].Instrs{
                if op.Op==IRLoad&&len(op.Places)==1&&op.Places[0]==out.place&&len(op.Results)==1{
                    if out.merged!=0{t.Fatal("ambiguous merged logical value")}
                    out.merged=op.Results[0]
                }
            }
            if out.merged==0{t.Fatal("logical merge does not read the actual result slot")}
        }
        if out.branch==0{t.Fatal("missing source-linked logical branch")}
        return out
    }
    outer,inner:=inspect(or),inspect(and)
    var callBlock IRBlockID
    var callValue IRValueID
    callee,_:=ast.Unparen(rhsCall.Fun).(*ast.Ident)
    if callee==nil{t.Fatal("fixture lost checked RHS callable")}
    expect:=p.SourcePackage(f.Package).Info.Uses[callee]
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Op==IRCall&&op.Span==p.Span(f.File,rhsCall){
            if callBlock!=0||op.Symbol==0||p.Symbols[op.Symbol].Object!=expect||len(op.Results)!=1{
                t.Fatal("logical RHS call lost actual source binding")
            }
            callBlock,callValue=block.ID,op.Results[0]
        }
    }}
    if callBlock==0{t.Fatal("missing actual logical RHS call")}
    reachable:=func(start,want,stop IRBlockID)bool{
        seen:=map[IRBlockID]bool{}
        todo:=[]IRBlockID{start}
        for len(todo)!=0{
            id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
            if id==stop||seen[id]{continue}
            if id==want{return true}
            seen[id]=true
            todo=append(todo,f.Blocks[id].Term.Targets...)
        }
        return false
    }
    if reachable(outer.skip,inner.branch,outer.merge)||reachable(outer.skip,callBlock,outer.merge)||
        !reachable(outer.rhs,inner.branch,outer.merge)||!reachable(outer.rhs,callBlock,outer.merge){
        t.Fatal("OR true edge must skip both nested AND and call; false edge must enter RHS")
    }
    if reachable(inner.skip,callBlock,inner.merge)||!reachable(inner.rhs,callBlock,inner.merge){
        t.Fatal("AND false edge must skip call; true edge must enter actual RHS")
    }
    storesActual:=func(block IRBlockID,place IRPlaceID,value IRValueID)bool{
        for _,op:=range f.Blocks[block].Instrs{
            if op.Op==IRStore&&len(op.Places)==1&&op.Places[0]==place&&len(op.Inputs)==1&&op.Inputs[0]==value{return true}
        }
        return false
    }
    if !storesActual(callBlock,inner.place,callValue)||!storesActual(inner.merge,outer.place,inner.merged){
        t.Fatal("RHS call result must join inner logical value and feed outer RHS")
    }
}

func TestTypedIRCompoundAssignmentReadsLivePlaceAfterRHS(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/reentrant",ordinaryCFGFixture)
    if err!=nil{t.Fatal(err)}
    f:=ordinaryIRFunction(t,p,"compound")
    found:=false
    for _,block:=range f.Blocks{
        call,load,store:=-1,-1,-1
        for i,op:=range block.Instrs{
            if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Name=="change"{
                if p.Types[op.Type].Kind!=IRTypeSignature||len(op.Results)!=1{t.Fatal("call signature was replaced by its result")}
                call=i
            }
            if op.Op==IRLoad&&len(op.Places)==1&&p.Symbols[f.Places[op.Places[0]].Symbol].Name=="shared"&&call>=0&&load<0{load=i}
            if op.Op==IRStore&&len(op.Places)==1&&p.Symbols[f.Places[op.Places[0]].Symbol].Name=="shared"&&load>=0{store=i;break}
        }
        if call>=0{
            if !(call<load&&load<store){t.Fatal("compound assignment does not read captured live storage after RHS invocation")}
            found=true
        }
    }
    if !found{t.Fatal("missing compound assignment invocation")}
}

func TestTypedIRContextualScalarOperands(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/constant-context",ordinaryCFGFixture)
    if err!=nil{t.Fatal(err)}
    f:=ordinaryIRFunction(t,p,"contextual")
    observed:=0
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Op==IRBinary{
            observed++
            if len(op.Inputs)!=2||p.Types[f.Values[op.Inputs[0]].Type].Basic!=types.Int8||
                p.Types[f.Values[op.Inputs[1]].Type].Basic!=types.Int8{t.Fatal("typed scalar operation has mismatched constant context")}
        }
    }}
    if observed!=3{t.Fatalf("expected equality, addition, subtraction; got %d",observed)}
}

func TestTypedIRGenericPlaceCaptureAndDefer(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/storage",`package main
func sink(int){}
func places(){
    var a [3]int
    var i int
    i,a[i]=1,8
    var x,y int
    p:=&x
    p,*p=&y,7
    defer sink(i)
    i=2
}
func main(){places()}
`)
    if err!=nil{t.Fatal(err)}
    f:=ordinaryIRFunction(t,p,"places")
    checkOrdinaryIRGraph(t,f)
    foundArray,foundPointer,foundDefer:=false,false,false
    for _,b:=range f.Blocks{
        defs:=map[IRValueID]int{}
        stores:=map[IRSpan][]int{}
        for i,op:=range b.Instrs{
            for _,v:=range op.Results{defs[v]=i}
            if op.Op==IRStore{stores[op.Span]=append(stores[op.Span],i)}
            if op.Op==IRDefer{
                foundDefer=op.Symbol!=0&&p.Symbols[op.Symbol].Name=="sink"&&len(op.Inputs)==1&&len(op.Results)==0
            }
        }
        for _,group:=range stores{
            if len(group)!=2{continue}
            old,new:=b.Instrs[group[0]],b.Instrs[group[1]]
            first,second:=f.Places[old.Places[0]],f.Places[new.Places[0]]
            if second.Kind==IRPlaceIndex{
                if second.Parent==0||second.Base!=0||second.Index==0||
                    f.Places[second.Parent].Kind!=IRPlaceSymbol||defs[second.Index]>=group[0]{
                    t.Fatal("array assignment did not capture its original slot and index")
                }
                foundArray=true
            }
            if second.Kind==IRPlaceDeref{
                d,ok:=defs[second.Base]
                if !ok||d>=group[0]{t.Fatal("pointer operand evaluated after assignment")}
                load:=b.Instrs[d]
                if load.Op!=IRLoad||f.Places[load.Places[0]].Symbol!=first.Symbol{t.Fatal("pointer place does not retain old pointee")}
                foundPointer=true
            }
        }
    }
    if !foundArray||!foundPointer||!foundDefer{t.Fatalf("missing place/call capture: %v %v %v",foundArray,foundPointer,foundDefer)}
}

func TestTypedIRUnsupportedFunctionRangeReportsSource(t *testing.T){
    _,err:=lowerOrdinaryIRSource(t,"example/unseen",`package main
func sequence(yield func(int) bool){yield(1)}
func main(){for v:=range sequence{println(v)}}
`)
    if err==nil||!strings.Contains(err.Error(),"yield/callback control runtime")||!strings.Contains(err.Error(),"ordinary.go:3:"){
        t.Fatalf("expected exact source diagnostic until function-yield control runtime exists: %v",err)
    }
}

func TestTypedIRGenericAggregateRangeAndMap(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/ordinary/storage",`package main
type item struct{ X int; Y []int }
func storage() {
    a:=[3]int{2:7}
    p:=&item{X:1,Y:a[1:3]}
    s:=[]int{1,2:3}
    s=append(s,4)
    s=append(s,p.Y...)
    m:=map[string]int{"a":1}
    v,ok:=m["a"]
    m["a"]+=v
    if ok{delete(m,"a")}
    clear(m)
    for i,x:=range s{println(i,x)}
    for range "é"{}
    var absent *[2]int
    for i:=range absent{println(i)}
}
func main(){storage()}
`)
    if err!=nil{t.Fatal(err)}
    f:=ordinaryIRFunction(t,p,"storage")
    checkOrdinaryIRGraph(t,f)
    var composite,view,spread,lookup,paired,deleted,cleared,initial,next int
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        switch op.Op{
        case IRComposite:
            composite++
            typ:=p.Types[f.Values[op.Results[0]].Type]
            if typ.Kind==IRTypeMap&&len(op.Inputs)!=2{t.Fatal("map did not retain key,value evaluation")}
        case IRSliceView:
            view++
            if len(op.Places)!=1||len(op.Inputs)!=2||op.BoundMask!=3{t.Fatal("addressable array slice lost real backing or bounds")}
        case IRAppend:
            if op.Spread{spread++}
        case IRMapLookup:
            lookup++
            if len(op.Results)==2{paired++}
            if len(op.Places)!=1||f.Places[op.Places[0]].Base==0{t.Fatal("map lookup lost captured map and key")}
        case IRDelete:deleted++
        case IRClear:cleared++
        case IRRangeInit:
            initial++
            if p.Types[f.Values[op.Results[0]].Type].Kind!=IRTypeRangeState{t.Fatal("range state masquerades as source Go value")}
        case IRRangeNext:
            next++
            if len(op.Results)!=op.Index+1||p.Types[f.Values[op.Results[0]].Type].Basic!=types.Bool{t.Fatal("range result arity or completion flag")}
        }
    }}
    if composite!=4||view!=1||spread!=1||lookup!=2||paired!=1||deleted!=1||cleared!=1||initial!=2||next!=2{
        t.Fatalf("unproved generic memory operations %d %d %d %d %d %d %d %d %d",composite,view,spread,lookup,paired,deleted,cleared,initial,next)
    }
}

func TestTypedIRGenericInterfaceBoxMethodAndTypeSwitch(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/ordinary/interface",`package main
type I interface{ Value() int }
func inspect(x I)int{
    f:=x.Value
    if f()<0{return 0}
    var empty any=nil
    var b any=x
    var p *int
    var boxed any=p
    if boxed==nil{return 77}
    if empty==nil {
        if v,ok:=b.(I);ok{return v.Value()}
    }
    switch y:=b.(type){
    case int:return y
    case I:return I.Value(y)
    case nil:return 0
    default:return -1
    }
}
func main(){}
`)
    if err!=nil{t.Fatal(err)}
    f:=ordinaryIRFunction(t,p,"inspect")
    checkOrdinaryIRGraph(t,f)
    var boxes,methods,calls,assertions,niltests int
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        switch op.Op{
        case IRBox:
            boxes++
            if len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("malformed interface box")}
        case IRIsNil:
            niltests++
            if len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("nil test lost typed single operand")}
        case IRMethodRef:
            methods++
            if len(op.Inputs)!=1||p.Symbols[op.Symbol].Name!="Value"{t.Fatal("interface method value did not sample receiver")}
        case IRCallInterface:
            calls++
            if len(op.Inputs)!=1||p.Symbols[op.Symbol].Name!="Value"{t.Fatal("interface call lost actual checked receiver")}
        case IRTypeAssert:
            assertions++
            if len(op.Results)!=2||op.Type==0||f.Values[op.Results[0]].Type!=op.Type{t.Fatal("comma-ok assertion lost checked target")}
        }
    }}
    if boxes!=2||methods!=1||calls!=2||assertions!=3||niltests!=3{t.Fatalf("missing generic interface operations %d %d %d %d %d",boxes,methods,calls,assertions,niltests)}
}

func TestTypedIRContextualNilPreservesDynamicIdentity(t *testing.T){
    p,err:=lowerOrdinaryIRSource(t,"example/nils",`package main
func nils(){
    var p *int=nil
    var s []int=nil
    var m map[string]int=nil
    var f func()=nil
    println(p==nil,s!=nil,m==nil,f==nil)
    if v:=any(p);v==nil{println(0)}
    var i any=nil
    println(i==nil)
}
func main(){nils()}
`)
    if err!=nil{t.Fatal(err)}
    f:=ordinaryIRFunction(t,p,"nils")
    checkOrdinaryIRGraph(t,f)
    var niltests,boxes int
    for _,v:=range f.Values[1:]{
        typ:=p.Types[v.Type]
        if typ.Kind==IRTypeBasic&&typ.Basic==types.UntypedNil{t.Fatal("untyped nil became a fabricated storage value")}
    }
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Op==IRIsNil{
            niltests++
            if len(op.Inputs)!=1||len(op.Results)!=1||op.Token!=token.EQL&&op.Token!=token.NEQ{t.Fatal("invalid typed nil comparison")}
        }
        if op.Op==IRBox{
            boxes++
            if p.Types[f.Values[op.Inputs[0]].Type].Kind!=IRTypePointer{t.Fatal("typed nil pointer lost concrete dynamic identity")}
        }
    }}
    if niltests!=6||boxes!=1{t.Fatalf("missing typed nil semantics %d %d",niltests,boxes)}
}
