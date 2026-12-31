package compiler

import (
    "go/ast"
    "go/types"
    "strings"
    "testing"
    "reflect"
)

const typedIRRecursiveCallableNeutralSource=`package main
type F func(string) F
type L func(string) R
type R func(string) L
type Plain func(int) int
var log string
func first(s string) F { log+="f("+s+")"; return F(first) }
func other(s string) F { log+="o("+s+")"; return F(other) }
func left(s string) R { log+="l("+s+")"; return R(right) }
func right(s string) L { log+="r("+s+")"; return L(left) }
func argument(s string)string { log+="a("+s+")"; return s }
func ordinary(x int)int{return x+1}
func take(n int) F{return F(first)}
func main(){
    var zero F
    f:=F(first)
    g:=F(other)
    var raw func(string)F=f
    f=F(raw)
    f(argument("1"))(argument("2"))
    g("3")
    L(left)("4")("5")("6")
    take(0)("7")
    var plain Plain=ordinary
    println(zero==nil,f!=nil,plain(9),log)
}
`
const typedIRRecursiveCallableExpected="true true 10 a(1)f(1)a(2)f(2)o(3)l(4)r(5)l(6)f(7)\n"

func TestTypedIRRecursiveNamedCallableSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRRecursiveCallableNeutralSource)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings
    plan,err:=prepareTypedIRRecursiveCallables(p,b)
    if err!=nil||plan==nil||len(plan.members)!=3{t.Fatal("actual recursive callable SCC",err)}
    e:=irRustEmitter{p:p,recursiveCallables:plan}
    module,err:=e.recursiveCallableModule()
    if err!=nil||strings.Count(module,"pub struct RecursiveCallable_")!=3||strings.Count(module,"impl Clone for RecursiveCallable_")!=3{t.Fatal("actual nominal callable module",module,err)}
    for id,m:=range plan.members{
        x,err:=e.rustType(id)
        if err!=nil||x!=e.recursiveCallableCarrier(id){t.Fatal("different actual nominal callable shell",m.named,err)}
        y,err:=e.rustType(m.signature)
        if err!=nil||!strings.Contains(y,"crate::go_callable::Func<"){t.Fatal("unproved finite underlying callable signature",y,err)}
    }
    // This related anonymous signature is not an SCC member's
    // underlying row. Preserve its checked Go signature, but corrupt
    // one physical parameter ID. The nominal plan must reject the
    // mismatch independently of ordinary IR verification.
    var anon,wrong IRTypeID
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="take"{anon=fn.Signature}}
    for _,row:=range p.Types{if row.Kind==IRTypeBasic&&row.Go!=nil&&row.Go.String()=="string"{wrong=row.ID;break}}
    if anon==0||wrong==0||p.Types[anon].Kind!=IRTypeSignature||len(p.Types[anon].Params)!=1||p.Types[anon].Params[0]==wrong||!plan.signature(anon){t.Fatal("missing actual anonymous signature control")}
    original:=p.Types[anon]
    copied:=original;copied.Params=append([]IRTypeID(nil),original.Params...);copied.Params[0]=wrong;p.Types[anon]=copied
    bad:=plan.signature(anon);_,badPrepare:=prepareTypedIRRecursiveCallables(p,b)
    p.Types[anon]=original
    if bad||badPrepare==nil||!plan.signature(anon){t.Fatal("copied anonymous checker/IR ABI contradiction admitted",bad,badPrepare)}
    // Initial qualification is deliberately default-only. Readable
    // modules and readable locals each need their own verified route.
    p.Compiler.typedIRReadableModules=true;_,badModules:=prepareTypedIRRecursiveCallables(p,b);p.Compiler.typedIRReadableModules=false
    p.Compiler.typedIRReadableLocals=true;_,badLocals:=prepareTypedIRRecursiveCallables(p,b);p.Compiler.typedIRReadableLocals=false
    if badModules==nil||badLocals==nil{t.Fatal("unproved readable recursive callable profile admitted")}
    var first,other *IRInstr
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{_ = block
        for j:=range f.Blocks[block.ID].Instrs{
            i:=&f.Blocks[block.ID].Instrs[j]
            if i.Op!=IRFuncRef||i.Symbol==0||f.Decl==nil||f.Decl.Name.Name!="main"{continue}
            switch p.Symbols[i.Symbol].Name{case "first":first=i;case "other":other=i}
        }
    }}
    if first==nil||other==nil||first.Symbol==other.Symbol{t.Fatal("missing actual distinct checked formation")}
    old:=*first;copyInstr:=typedIRRecoverCopiedInstruction(old);copyInstr.Symbol=other.Symbol;copyInstr.Instance=other.Instance;*first=copyInstr
    ordinary:=verifyTypedIR(p);_,reject:=prepareTypedIRRecursiveCallables(p,b)
    *first=old
    if ordinary!=nil||reject==nil||verifyTypedIR(p)!=nil{t.Fatal("copied same-signature function target not refused",ordinary,reject)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual recursive named callable emission",err)}
}

func TestTypedIRRecursiveNamedCallableAdjacentRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string}{
        {"aggregate",`package main
type F func()F
func f()F{return F(f)}
func main(){var x []F; x=append(x,F(f));println(x[0]!=nil)}
`},
        {"interface",`package main
type F func()F
func f()F{return F(f)}
func main(){var x any=F(f);println(x!=nil)}
`},
        {"captured",`package main
type F func()F
func f()F{return F(f)}
func main(){x:=F(f);g:=func()F{return x};println(g()!=nil)}
`},
        {"defer",`package main
type F func()F
func f()F{return F(f)}
func main(){x:=F(f);defer x()}
`},
    }{
        t.Run(tc.name,func(t *testing.T){
            p:=readableStraightActualSource(t,tc.source)
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil{t.Fatal("adjacent unsupported recursive callable admitted")}
        })
    }
}
func TestTypedIRRecursiveNamedCallableProductionParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-recursive-callable",func(*testing.T)string{return typedIRRecursiveCallableNeutralSource},"",typedIRRecursiveCallableExpected)
}

func TestTypedIRRecursiveNamedCallableValueSpecSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
type F func(string) F
func first(s string) F { return F(first) }
func second(s string) F { return F(second) }
func main(){
    f,g:=F(first),F(second)
    var x,y func(string) F=f,g
    println(x!=nil,y!=nil)
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    if err!=nil||plan==nil{t.Fatal("actual implicit ValueSpec proof",err)}
    var main *IRFunction
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="main"{main=fn}}
    if main==nil{t.Fatal("missing physical main")}
    var spec *ast.ValueSpec
    ast.Inspect(main.Body,func(n ast.Node)bool{
        if v,ok:=n.(*ast.ValueSpec);ok&&len(v.Names)==2&&v.Names[0].Name=="x"&&v.Names[1].Name=="y"{spec=v}
        return true
    })
    if spec==nil{t.Fatal("missing actual two-name declaration")}
    var converts,stores []*IRInstr
    span:=p.SpanNode(spec)
    for _,block:=range main.Blocks[1:]{for j:=range main.Blocks[block.ID].Instrs{
        i:=&main.Blocks[block.ID].Instrs[j]
        if i.Span!=span{continue}
        if i.Op==IRConvert{converts=append(converts,i)}
        if i.Op==IRStore{stores=append(stores,i)}
    }}
    if len(converts)!=2||len(stores)!=2||converts[0].Inputs[0]==converts[1].Inputs[0]||
        converts[0].Type!=converts[1].Type||!plan.convert(main,*converts[0])||!plan.convert(main,*converts[1])||
        stores[0].Inputs[0]!=converts[0].Results[0]||stores[1].Inputs[0]!=converts[1].Results[0]||
        stores[0].Places[0]==stores[1].Places[0]{t.Fatal("different actual two-ordinal source/physical roster")}
    old:=*converts[1];copyOp:=typedIRRecoverCopiedInstruction(old);copyOp.Inputs[0]=converts[0].Inputs[0];*converts[1]=copyOp
    ordinary:=verifyTypedIR(p);bad:=plan.convert(main,*converts[1]);_,refuse:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    *converts[1]=old
    if ordinary!=nil||bad||refuse==nil||!plan.convert(main,*converts[1])||verifyTypedIR(p)!=nil{t.Fatal("copied earlier same-type ValueSpec sample not refused",ordinary,bad,refuse)}
    old=*stores[1];copyOp=typedIRRecoverCopiedInstruction(old);copyOp.Places[0]=stores[0].Places[0];*stores[1]=copyOp
    ordinary=verifyTypedIR(p);bad=plan.convert(main,*converts[1]);_,refuse=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    *stores[1]=old
    if ordinary!=nil||bad||refuse==nil||!plan.convert(main,*converts[1])||verifyTypedIR(p)!=nil{t.Fatal("copied same-type ValueSpec destination ordinal not refused",ordinary,bad,refuse)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual two-name ValueSpec source emission",err)}
}

func TestTypedIRRecursiveNamedCallableLocalCalleeSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
type F func(string) F
func first(s string) F { println("first",s);return F(first) }
func second(s string) F { println("second",s);return F(second) }
func main(){
    f,g:=F(first),F(second)
    f("a")
    g("b")
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    if err!=nil||plan==nil{t.Fatal("actual local callee proof",err)}
    var main *IRFunction
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="main"{main=fn}}
    if main==nil{t.Fatal("missing actual main")}
    calls:=map[string]IRInstr{}
    for _,block:=range main.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRCall||op.Callee==0{continue}
        expr,_,_,ok:=typedIRWorkerLocalSource(q.familyBindings,main,op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
        if !ok{t.Fatal("missing checked call")}
        id,ok:=expr.(*ast.CallExpr).Fun.(*ast.Ident)
        if !ok||id.Name!="f"&&id.Name!="g"{continue}
        if _,exists:=calls[id.Name];exists{t.Fatal("duplicate checked local call")}
        calls[id.Name]=op
    }}
    if len(calls)!=2||calls["f"].Callee==calls["g"].Callee||!plan.call(main,calls["f"])||!plan.call(main,calls["g"]){t.Fatal("missing distinct actual local invocation")}
    places:=map[string]IRPlaceID{}
    for name,call:=range calls{
        count:=0
        for _,block:=range main.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
            if v!=call.Callee{continue}
            if op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("missing actual local load")}
            places[name]=op.Places[0];count++
        }}}
        if count!=1||places[name]==0{t.Fatal("different actual local load roster")}
    }
    fp,gp:=places["f"],places["g"]
    fPlace,gPlace:=main.Places[fp],main.Places[gp]
    if fp==gp||fPlace.Symbol==gPlace.Symbol||fPlace.Type!=gPlace.Type||fPlace.Kind!=IRPlaceSymbol||gPlace.Kind!=IRPlaceSymbol{t.Fatal("missing distinct same-typed local places")}
    copied:=fPlace;copied.Symbol=gPlace.Symbol;main.Places[fp]=copied
    ordinary:=verifyTypedIR(p);accepted:=plan.call(main,calls["f"]);_,refused:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    main.Places[fp]=fPlace
    if ordinary!=nil{t.Fatal("copied same-typed local callee unexpectedly ordinary-invalid",ordinary)}
    if accepted||refused==nil{t.Fatalf("ordinary-valid copied local callee admitted: call=%v prepare=%v",accepted,refused)}
    if verifyTypedIR(p)!=nil||!plan.call(main,calls["f"])||!plan.call(main,calls["g"]){t.Fatal("exact inverse did not restore local calls")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual local callee emission",err)}
}

func TestTypedIRRecursiveNamedCallableDormantRootSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string;all,active int}{
        {"package",`package main
type Dormant func() Dormant
func main(){println(1)}
`,0,0},
        {"local",`package main
func main(){
    type Dormant func() Dormant
    println(1)
}
`,1,0},
        {"active",`package main
type Active func() Active
func f() Active {return Active(f)}
func main(){var x Active=Active(f);println(x!=nil)}
`,1,1},
    }{
        for _,readable:=range []bool{false,true}{
            name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
            t.Run(name,func(t *testing.T){
                p:=readableStraightActualSource(t,tc.source)
                p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
                all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=tc.all{t.Fatal("different actual registry census",len(all),err)}
                roots:=typedIRRecursiveCallableActiveMembers(p,q.familyBindings,all)
                if len(roots)!=tc.active{t.Fatal("different actual emitted recursive type roots",len(roots))}
                plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
                if readable&&tc.active!=0{
                    if err==nil||plan!=nil{t.Fatal("active recursive readable scope unexpectedly admitted")}
                    return
                }
                if err!=nil||(plan!=nil)!=(tc.active!=0){t.Fatal("different actual nominal plan activation",err)}
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual dormant/active source emission",err)}
            })
        }
    }
}

func TestTypedIRRecursiveNamedCallableLocalOperandSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
type F func(string) F
func first(s string) F { println("first",s);return F(first) }
func second(s string) F { println("second",s);return F(second) }
func consume(x F){x("arg")}
func main(){
    f,g:=F(first),F(second)
    var raw1,raw2 func(string)F=f,g
    f=F(raw1)
    g=F(raw2)
    consume(f)
    consume(g)
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    if err!=nil||plan==nil{t.Fatal("actual checked operand fixture",err)}
    var main *IRFunction
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="main"{main=fn}}
    if main==nil{t.Fatal("missing actual main")}
    ops:=map[string]IRInstr{}
    for _,block:=range main.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRCall&&op.Op!=IRConvert{continue}
        if len(op.Inputs)!=1{continue}
        expr,_,_,ok:=typedIRWorkerLocalSource(q.familyBindings,main,op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
        if !ok{continue}
        c:=expr.(*ast.CallExpr);if len(c.Args)!=1{continue}
        fun,ok:=c.Fun.(*ast.Ident);if !ok{continue}
        arg,ok:=c.Args[0].(*ast.Ident);if !ok{continue}
        name:=""
        if op.Op==IRConvert&&fun.Name=="F"&&(arg.Name=="raw1"||arg.Name=="raw2"){name=arg.Name}
        if op.Op==IRCall&&fun.Name=="consume"&&(arg.Name=="f"||arg.Name=="g"){name=arg.Name}
        if name==""{continue}
        if _,exists:=ops[name];exists{t.Fatal("duplicate checked operand")}
        ops[name]=op
    }}
    if len(ops)!=4{t.Fatal("missing actual operand roster",len(ops))}
    loadPlace:=func(i IRInstr)IRPlaceID{
        var id IRPlaceID;count:=0
        for _,block:=range main.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
            if v!=i.Inputs[0]{continue}
            if op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("missing actual operand load")}
            id=op.Places[0];count++
        }}}
        if count!=1||id==0{t.Fatal("different actual physical operand load roster")}
        return id
    }
    for _,tc:=range []struct{name,a,b string;check func(*IRFunction,IRInstr)bool}{
        {"conversion","raw1","raw2",plan.convert},
        {"argument","f","g",plan.call},
    }{
        t.Run(tc.name,func(t *testing.T){
            a,b:=ops[tc.a],ops[tc.b]
            if !tc.check(main,a)||!tc.check(main,b){t.Fatal("unproved authentic original operand")}
            ap,bp:=loadPlace(a),loadPlace(b)
            first,second:=main.Places[ap],main.Places[bp]
            if ap==bp||first.Symbol==second.Symbol||first.Type!=second.Type||first.Kind!=IRPlaceSymbol||second.Kind!=IRPlaceSymbol{t.Fatal("missing distinct same-type actual local operands")}
            copied:=first;copied.Symbol=second.Symbol;main.Places[ap]=copied
            ordinary:=verifyTypedIR(p);accepted:=tc.check(main,a);_,refused:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
            main.Places[ap]=first
            if ordinary!=nil{t.Fatal("copied local operand unexpectedly ordinary-invalid",ordinary)}
            if accepted||refused==nil{t.Errorf("ordinary-valid copied %s local operand admitted: operation=%v prepare=%v",tc.name,accepted,refused)}
            if verifyTypedIR(p)!=nil||!tc.check(main,a)||!tc.check(main,b){t.Fatal("exact inverse did not restore source operands")}
        })
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("original operand source emission",err)}
}

func TestTypedIRRecursiveNamedCallableRelatedInertSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string;inert,refuse bool}{
        {"active",`package main
type F func() F
func f() F { return F(f) }
func main(){
    var x F=F(f)
    println(x!=nil)
}
`,false,false},
        {"inert",`package main
type F func() F
func f() F { return F(f) }
func main(){
    type Unused []F
    var x F=F(f)
    println(x!=nil)
}
`,true,false},
        {"used",`package main
type F func() F
func f() F {return F(f)}
func main(){
    type Used []F
    var x Used
    x=append(x,F(f))
    println(x[0]!=nil)
}
`,false,true},
    }{t.Run(tc.name,func(t *testing.T){
        p:=readableStraightActualSource(t,tc.source)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
        all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("different actual SCC census",len(all),err)}
        active,reachable:=typedIRRecursiveCallableRootProjection(p,q.familyBindings,all)
        if len(active)!=1||reachable==nil{t.Fatal("different actual active SCC or unknown projection")}
        var named,underlying IRTypeID
        for _,row:=range p.Types[1:]{
            n,ok:=row.Go.(*types.Named)
            if !ok||n.Obj()==nil{continue}
            if n.Obj().Name()=="Unused"||n.Obj().Name()=="Used"{named=row.ID;underlying=row.Underlying}
        }
        if tc.inert||tc.refuse{
            if named==0||underlying==0||reachable[named]!=tc.refuse||reachable[underlying]!=tc.refuse{t.Fatal("different actual related aggregate reach",named,underlying,reachable[named],reachable[underlying])}
        }
        plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
        if tc.refuse{if err==nil||plan!=nil{t.Fatal("used recursive aggregate unexpectedly admitted")};return}
        if err!=nil||plan==nil||len(plan.members)!=1{t.Fatal("actual active callable plan",err)}
        if tc.inert&&(plan.related[named]||plan.related[underlying]){t.Fatal("inert related rows reached proof inputs")}
        if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual active callable source emission",err)}
    })}
}

func TestTypedIRRecursiveNamedCallableDormantRangeSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string;dormant bool}{
        {"ordinary",`package main
func main(){
    xs:=[]int{3,5}
    for i,v:=range xs {println(i,v)}
}
`,false},
        {"dormant",`package main
func main(){
    type Dormant func() Dormant
    xs:=[]int{3,5}
    for i,v:=range xs {println(i,v)}
}
`,true},
    }{
        for _,readable:=range []bool{false,true}{
            name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
            t.Run(name,func(t *testing.T){
                p:=readableStraightActualSource(t,tc.source)
                p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
                b:=q.familyBindings
                want:=0;if tc.dormant{want=1}
                all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=want{t.Fatal("different actual dormant SCC census",len(all),err)}
                var fn *IRFunction
                var state IRValue
                count:=0
                for _,f:=range p.Functions{for _,v:=range f.Values[1:]{
                    if p.Types[v.Type].Kind==IRTypeRangeState{state=v;fn=f;count++}
                }}
                if count!=1||fn==nil||!typedIRClosedOrdinaryRangeState(p,b,fn,state)||!typedIRRecursiveCallableSyntheticRange(p,b,state.Type){t.Fatal("missing actual closed synthetic range")}
                active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
                if len(active)!=0||tc.dormant&&(reached==nil||!reached[state.Type]){t.Fatal("dormant SCC activated by authentic synthetic range",len(active))}
                plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("authentic ordinary range dormant plan",err)}
                if tc.dormant{
                    fullFallback:=func()bool{
                        active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
                        return len(active)==1&&reached==nil
                    }
                    id:=state.Type
                    old:=p.Types[id];copyRow:=old;copyRow.RangeKey=old.RangeSource;p.Types[id]=copyRow
                    fallback:=fullFallback();p.Types[id]=old
                    if !fallback{t.Fatal("malformed synthetic range did not preserve full fallback")}
                    if !typedIRRecursiveCallableSyntheticRange(p,b,id){t.Fatal("restored actual range row")}
                    // An otherwise unrelated instruction mentioning the
                    // synthetic type is not an authenticated state use.
                    var extra *IRInstr
                    for _,block:=range fn.Blocks[1:]{for j:=range fn.Blocks[block.ID].Instrs{
                        op:=&fn.Blocks[block.ID].Instrs[j]
                        if op.Type!=id&&op.Op!=IRRangeInit&&op.Op!=IRRangeNext&&extra==nil{extra=op}
                    }}
                    if extra==nil{t.Fatal("missing independent physical instruction")}
                    original:=*extra;copied:=typedIRRecoverCopiedInstruction(original);copied.Type=id;*extra=copied
                    fallback=fullFallback();*extra=original
                    if !fallback{t.Fatal("unaccounted synthetic instruction type did not preserve full fallback")}
                    if !typedIRRecursiveCallableSyntheticRange(p,b,id){t.Fatal("restored actual range uses")}
                    // A copied physical type edge into a synthetic cursor
                    // is not a source Go signature or storage relation.
                    child:=old.RangeKey
                    prior:=p.Types[child];wrong:=prior;wrong.Elem=id;p.Types[child]=wrong
                    fallback=fullFallback();p.Types[child]=prior
                    if !fallback{t.Fatal("unaccounted synthetic type edge did not preserve full fallback")}
                    if !typedIRRecursiveCallableSyntheticRange(p,b,id)||verifyTypedIR(p)!=nil{t.Fatal("exact synthetic range inverse")}
                    active,reached=typedIRRecursiveCallableRootProjection(p,b,all)
                    if len(active)!=0||reached==nil{t.Fatal("restored dormant range activation")}
                }
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual dormant range source emission",err)}
            })
        }
    }
}


func TestTypedIRRecursiveNamedCallableDormantRangeFamilySource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string;dormant,slice bool;states int}{
        {"string-ordinary",`package main
func main(){
    s:="a雪"
    for range s {println("tick")}
    for i:=range s {println(i)}
    for i,v:=range s {println(i,v)}
}
`,false,false,3},
        {"string-dormant",`package main
func main(){
    type Dormant func() Dormant
    s:="a雪"
    for range s {println("tick")}
    for i:=range s {println(i)}
    for i,v:=range s {println(i,v)}
}
`,true,false,3},
        {"map-ordinary",`package main
func main(){
    m:=map[int]int{3:5}
    for range m {println("tick")}
    for k:=range m {println(k)}
    for k,v:=range m {println(k,v)}
}
`,false,false,3},
        {"map-dormant",`package main
func main(){
    type Dormant func() Dormant
    m:=map[int]int{3:5}
    for range m {println("tick")}
    for k:=range m {println(k)}
    for k,v:=range m {println(k,v)}
}
`,true,false,3},
        {"slice1-ordinary",`package main
func main(){
    xs:=[]int{3,5}
    for i:=range xs {println(i)}
}
`,false,false,0},
        {"slice1-dormant",`package main
func main(){
    type Dormant func() Dormant
    xs:=[]int{3,5}
    for i:=range xs {println(i)}
}
`,true,false,0},
        {"slice2-ordinary",`package main
func main(){
    xs:=[]int{3,5}
    for i,v:=range xs {println(i,v)}
}
`,false,true,1},
        {"slice2-dormant",`package main
func main(){
    type Dormant func() Dormant
    xs:=[]int{3,5}
    for i,v:=range xs {println(i,v)}
}
`,true,true,1},
        {"array-ordinary",`package main
func main(){
    a:=[2]int{3,5}
    for i,v:=range a {println(i,v)}
}
`,false,false,1},
        {"array-dormant",`package main
func main(){
    type Dormant func() Dormant
    a:=[2]int{3,5}
    for i,v:=range a {println(i,v)}
}
`,true,false,1},
        {"pointer-array-ordinary",`package main
func main(){
    a:=[2]int{3,5}
    p:=&a
    for i,v:=range p {println(i,v)}
}
`,false,false,1},
        {"pointer-array-dormant",`package main
func main(){
    type Dormant func() Dormant
    a:=[2]int{3,5}
    p:=&a
    for i,v:=range p {println(i,v)}
}
`,true,false,1},
    }{
        for _,readable:=range []bool{false,true}{
            name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
            t.Run(name,func(t *testing.T){
                p:=readableStraightActualSource(t,tc.source)
                p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
                b:=q.familyBindings
                want:=0;if tc.dormant{want=1}
                all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=want{t.Fatal("different actual SCC census",len(all),err)}
                var fn *IRFunction
                var states []IRValue
                for _,f:=range p.Functions{for _,v:=range f.Values[1:]{
                    if p.Types[v.Type].Kind==IRTypeRangeState{
                        if fn!=nil&&fn!=f{t.Fatal("unexpected multiple range frames")};fn=f;states=append(states,v)
                    }
                }}
                if len(states)!=tc.states{t.Fatal("different actual state census",len(states))}
                for _,state:=range states{
                    if typedIRClosedOrdinaryRangeState(p,b,fn,state)!=tc.slice||
                        typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,state)==tc.slice||
                        !typedIRRecursiveCallableSyntheticRange(p,b,state.Type){t.Fatal("actual canonical range state not closed",state)}
                }
                active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
                if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("dormant range activated recursive type",len(active))}
                plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("unexpected nominal plan",err)}
                if tc.dormant&&!tc.slice&&len(states)>0{
                    // Test every actual state, including each distinct
                    // arity sharing one type row. Mutations are malformed
                    // proof controls; no ordinary-valid or runtime claim.
                    for _,state:=range states{
                        id:=state.Type
                        fallback:=func()bool{
                            a,r:=typedIRRecursiveCallableRootProjection(p,b,all)
                            return !typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,state)&&
                                !typedIRRecursiveCallableSyntheticRange(p,b,id)&&len(a)==1&&r==nil
                        }
                        restored:=func(){
                            if !typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,state)||
                                !typedIRRecursiveCallableSyntheticRange(p,b,id)||verifyTypedIR(p)!=nil{t.Fatal("range exact inverse")}
                            a,r:=typedIRRecursiveCallableRootProjection(p,b,all)
                            if len(a)!=0||r==nil{t.Fatal("restored range projection")}
                        }
                        row:=p.Types[id];wrong:=row;wrong.RangeValue=row.RangeSource;p.Types[id]=wrong
                        refused:=fallback();p.Types[id]=row
                        if !refused{t.Fatal("copied range type tuple accepted")};restored()
                        var init,next,extra *IRInstr
                        var nextBlock IRBlockID
                        for bi:=1;bi<len(fn.Blocks);bi++{for j:=range fn.Blocks[bi].Instrs{
                            op:=&fn.Blocks[bi].Instrs[j]
                            if op.Op==IRRangeInit&&len(op.Results)==1&&op.Results[0]==state.ID{init=op}
                            if op.Op==IRRangeNext&&len(op.Inputs)==1&&op.Inputs[0]==state.ID{next=op;nextBlock=IRBlockID(bi)}
                            if extra==nil&&op.Type!=id&&op.Op!=IRRangeInit&&op.Op!=IRRangeNext{extra=op}
                        }}
                        if init==nil||next==nil||extra==nil||nextBlock==0{t.Fatal("missing actual range geometry")}
                        originalInit,originalNext:=*init,*next
                        init.Index=(init.Index+1)%3;next.Index=init.Index
                        refused=fallback();*init=originalInit;*next=originalNext
                        if !refused{t.Fatal("copied common arity accepted")};restored()
                        copiedNext:=typedIRRecoverCopiedInstruction(originalNext)
                        copiedNext.Results=append(copiedNext.Results,copiedNext.Results[0]);*next=copiedNext
                        refused=fallback();*next=originalNext
                        if !refused{t.Fatal("copied duplicate range result accepted")};restored()
                        originalExtra:=*extra;copiedExtra:=typedIRRecoverCopiedInstruction(originalExtra)
                        copiedExtra.Inputs=append(copiedExtra.Inputs,state.ID);*extra=copiedExtra
                        refused=fallback();*extra=originalExtra
                        if !refused{t.Fatal("copied extra state consumer accepted")};restored()
                        originalTerm:=fn.Blocks[nextBlock].Term
                        reversed:=originalTerm;reversed.Targets=append([]IRBlockID(nil),originalTerm.Targets...)
                        if len(reversed.Targets)!=2{t.Fatal("missing actual branch targets")}
                        reversed.Targets[0],reversed.Targets[1]=reversed.Targets[1],reversed.Targets[0]
                        fn.Blocks[nextBlock].Term=reversed
                        refused=fallback();fn.Blocks[nextBlock].Term=originalTerm
                        if !refused{t.Fatal("copied range CFG order accepted")};restored()
                    }
                }
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary range family source emission",err)}
            })
        }
    }
}


// Snapshot the type-dependency roster, including every real typed reference.
// Same-type source semantic mutations below are intentionally not accepted
// by the strict sample receipt. They must not hide or manufacture a type
// dependency in the independent projection, and must never reach emission.
func typedIRRecursiveCallableProjectionTypeRoster(p *IRProgram)[]IRTypeID{
 var out []IRTypeID
 sym:=func(id IRSymbolID){if id!=0{out=append(out,p.Symbols[id].Type)}}
 for _,row:=range p.Types[1:]{
  out=append(out,row.ID,row.Underlying,row.Elem,row.Key,row.Receiver,row.RangeSource,row.RangeKey,row.RangeValue)
  out=append(out,row.Params...);out=append(out,row.Results...)
  for _,field:=range row.Fields{out=append(out,field.Type)}
 }
 for _,f:=range p.Functions{
  out=append(out,f.Signature);sym(f.Symbol);sym(f.Receiver)
  for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range group{sym(id)}}
  val:=func(id IRValueID){if id!=0{out=append(out,f.Values[id].Type)}}
  place:=func(id IRPlaceID){if id!=0{out=append(out,f.Places[id].Type)}}
  for _,v:=range f.Values[1:]{out=append(out,v.Type)}
  for _,pl:=range f.Places[1:]{out=append(out,pl.Type);sym(pl.Symbol);place(pl.Parent);val(pl.Base);val(pl.Index)}
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   out=append(out,op.Type,op.DeclaringReceiver);sym(op.Symbol);val(op.Callee)
   for _,ids:=range [][]IRValueID{op.Inputs,op.Results}{for _,id:=range ids{val(id)}}
   for _,id:=range op.Places{place(id)}
   for _,choice:=range op.SelectCases{out=append(out,choice.ChannelType);val(choice.Channel);val(choice.Send)}
  };for _,id:=range block.Term.Inputs{val(id)}}
 }
 for _,pkg:=range p.Packages[1:]{for _,id:=range pkg.Globals{sym(id)}}
 return out
}

// For copied ordinary producers, compare the distinct complete physical
// type references: extra references to an already enumerated type do
// not change type reachability. Invalid ordinary frames must retain
// full fallback. Strict source-value validation is independent.
func typedIRRecursiveCallableProjectionTypeSet(roster []IRTypeID)map[IRTypeID]bool{
 out:=map[IRTypeID]bool{}
 for _,id:=range roster{out[id]=true}
 return out
}
func typedIRRecursiveCallableProjectionCopyCustody(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,state IRValue,all map[IRTypeID]typedIRRecursiveCallableMember,before []IRTypeID,roots map[IRTypeID]bool)bool{
 if typedIRRecursiveCallableClosedRangeState(p,b,f,state){return false}
 active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
 if verifyTypedIR(p)!=nil{return len(active)==len(all)&&reached==nil}
 after:=typedIRRecursiveCallableProjectionTypeRoster(p)
 if !reflect.DeepEqual(typedIRRecursiveCallableProjectionTypeSet(before),typedIRRecursiveCallableProjectionTypeSet(after)){return false}
 return len(active)==0&&reached!=nil&&reflect.DeepEqual(roots,reached)&&typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,true)
}

func TestTypedIRRecursiveNamedCallableRangeFamilySampleIdentity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
func main(){
    type Dormant func() Dormant
    a,b:="a","b"
    for _,v:=range a {println(v)}
    for _,v:=range b {println(v)}
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings
    all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant census",err)}
    var fn *IRFunction
    var states []IRValue
    var places []IRPlaceID
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRRangeInit{continue}
        if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("invalid actual range init")}
        var place IRPlaceID
        for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
            if len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
            if op.Op!=IRLoad||len(op.Places)!=1||place!=0{t.Fatal("different actual sampled load")}
            place=op.Places[0]
        }}
        if place==0{t.Fatal("missing source load")}
        if fn!=nil&&fn!=f{t.Fatal("different frame")};fn=f
        states=append(states,f.Values[i.Results[0]]);places=append(places,place)
    }}}
    if len(states)!=2||len(places)!=2||fn==nil||places[0]==places[1]{t.Fatal("different actual range source roster")}
    for _,state:=range states{if !typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,state){t.Fatal("authentic sampled source not closed")}}
    first,second:=fn.Places[places[0]],fn.Places[places[1]]
    if first.Kind!=IRPlaceSymbol||second.Kind!=IRPlaceSymbol||first.Symbol==second.Symbol||first.Type!=second.Type{t.Fatal("different actual local identity")}
    before:=typedIRRecursiveCallableProjectionTypeRoster(p)
    _,rootsBefore:=typedIRRecursiveCallableRootProjection(p,b,all)
    copied:=first;copied.Symbol=second.Symbol;fn.Places[places[0]]=copied
    ordinary:=verifyTypedIR(p)
    accepted:=typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,states[0])
    active,reachable:=typedIRRecursiveCallableRootProjection(p,b,all)
    same:=reflect.DeepEqual(before,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(rootsBefore,reachable)&&typedIRRecursiveCallableRangeStateReceipt(p,b,fn,states[0],true)
    fn.Places[places[0]]=first
    if ordinary!=nil{t.Fatal("copied sampled local unexpectedly ordinary-invalid",ordinary)}
    if accepted||len(active)!=0||reachable==nil||!same{t.Fatal("semantic receipt must reject same-type copy without changing dependency projection")}
    if verifyTypedIR(p)!=nil||!typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,states[0])||
        !typedIRRecursiveCallableClosedNonSliceRangeState(p,b,fn,states[1]){t.Fatal("exact sample inverse")}
    active,reachable=typedIRRecursiveCallableRootProjection(p,b,all)
    if len(active)!=0||reachable==nil{t.Fatal("restored sample projection")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("authentic actual sampled source",err)}
}


func TestTypedIRRecursiveNamedCallableComputedLiteralRangeSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string;dormant,literal bool;states int}{
        {"helper-string-ordinary",`package main
func text()string{return "a雪"}
func main(){
    for _,r:=range text(){println(r)}
}
`,false,false,1},
        {"helper-string-dormant",`package main
func text()string{return "a雪"}
func main(){
    type Dormant func([]int) Dormant
    for _,r:=range text(){println(r)}
}
`,true,false,1},
        {"helper-slice-ordinary",`package main
func nums()[]int{return []int{3,5}}
func main(){
    for i,v:=range nums(){println(i,v)}
}
`,false,false,1},
        {"helper-slice-dormant",`package main
func nums()[]int{return []int{3,5}}
func main(){
    type Dormant func([]int) Dormant
    for i,v:=range nums(){println(i,v)}
}
`,true,false,1},
        {"literal-string-ordinary",`package main
func main(){
    run:=func(){
        s:="a雪"
        for range s {println("tick")}
        for i:=range s {println(i)}
        for i,r:=range s {println(i,r)}
    }
    run()
}
`,false,true,3},
        {"literal-string-dormant",`package main
func main(){
    type Dormant func([]int) Dormant
    run:=func(){
        s:="a雪"
        for range s {println("tick")}
        for i:=range s {println(i)}
        for i,r:=range s {println(i,r)}
    }
    run()
}
`,true,true,3},
        {"literal-others-ordinary",`package main
func main(){
    run:=func(){
        m:=map[int]int{3:5}
        for range m{println("map")}
        for k:=range m{println(k)}
        for k,v:=range m{println(k,v)}
        s:=[]int{3,5}
        for i,v:=range s{println(i,v)}
        a:=[2]int{3,5}
        for i,v:=range a{println(i,v)}
        p:=&a
        for i,v:=range p{println(i,v)}
    }
    run()
}
`,false,true,6},
        {"literal-others-dormant",`package main
func main(){
    type Dormant func([]int) Dormant
    run:=func(){
        m:=map[int]int{3:5}
        for range m{println("map")}
        for k:=range m{println(k)}
        for k,v:=range m{println(k,v)}
        s:=[]int{3,5}
        for i,v:=range s{println(i,v)}
        a:=[2]int{3,5}
        for i,v:=range a{println(i,v)}
        p:=&a
        for i,v:=range p{println(i,v)}
    }
    run()
}
`,true,true,6},
    }{
        for _,readable:=range []bool{false,true}{
            name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
            t.Run(name,func(t *testing.T){
                p:=readableStraightActualSource(t,tc.source)
                p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
                b:=q.familyBindings
                want:=0;if tc.dormant{want=1}
                all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=want{t.Fatal("different actual dormant roster",len(all),err)}
                count:=0
                for _,f:=range p.Functions{for _,state:=range f.Values[1:]{
                    if p.Types[state.Type].Kind!=IRTypeRangeState{continue};count++
                    if (f.Closure!=0)!=tc.literal||typedIRClosedOrdinaryRangeState(p,b,f,state)||
                        !typedIRRecursiveCallableClosedRangeState(p,b,f,state)||
                        !typedIRRecursiveCallableSyntheticRange(p,b,state.Type){t.Fatal("unproved actual new range frame/source",state.ID,f.Closure)}
                    if tc.dormant{
                        // A copied foreign consumer of the actual sampled
                        // source value is not the original RangeInit use.
                        var init,extra *IRInstr
                        for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{
                            op:=&f.Blocks[bi].Instrs[j]
                            if op.Op==IRRangeInit&&len(op.Results)==1&&op.Results[0]==state.ID{init=op}
                            if extra==nil&&op.Op!=IRRangeInit&&op.Op!=IRRangeNext{extra=op}
                        }}
                        if init==nil||len(init.Inputs)!=1||extra==nil{t.Fatal("missing actual sample and independent operation")}
                        old:=*extra;copied:=typedIRRecoverCopiedInstruction(old);copied.Inputs=append(copied.Inputs,init.Inputs[0]);*extra=copied
                        accepted:=typedIRRecursiveCallableClosedRangeState(p,b,f,state)
                        active,reachable:=typedIRRecursiveCallableRootProjection(p,b,all)
                        *extra=old
                        if accepted||len(active)!=1||reachable!=nil{t.Fatal("copied extra source use accepted")}
                        if !typedIRRecursiveCallableClosedRangeState(p,b,f,state)||verifyTypedIR(p)!=nil{t.Fatal("sample extra-use inverse")}
                    }
                }}
                if count!=tc.states{t.Fatal("different actual range state roster",count)}
                active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
                if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("dormant recursive type activated",len(active))}
                plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("unexpected nominal plan",err)}
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary actual range source emission",err)}
            })
        }
    }
    t.Run("active-related",func(t *testing.T){
        p:=readableStraightActualSource(t,`package main
type F func([]int) F
func f(x []int) F{return F(f)}
func main(){
    var active F=F(f)
    for _,v:=range nums(){println(v)}
    println(active!=nil)
}
func nums()[]int{return []int{3,5}}
`)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
        b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p)
        if err!=nil||len(all)!=1{t.Fatal("missing actual recursive member",err)}
        active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
        if len(active)!=1||reached==nil{t.Fatal("actual related child root not retained")}
        plan,err:=prepareTypedIRRecursiveCallables(p,b)
        if err==nil||plan!=nil{t.Fatal("active unsupported recursive signature admitted")}
    })
}

func TestTypedIRRecursiveNamedCallableComputedRangeTargetIdentity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
func a()string{return "a"}
func b()string{return "b"}
func main(){
    type Dormant func([]int) Dormant
    for _,v:=range a(){println(v)}
    for _,v:=range b(){println(v)}
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    bind:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant census",err)}
    var fn *IRFunction
    var states []IRValue
    var calls []*IRInstr
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRRangeInit{continue}
        if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("different actual init")}
        var producer *IRInstr
        for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{
            op:=&f.Blocks[bi].Instrs[j]
            if len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
            if producer!=nil||op.Op!=IRCall||op.Callee!=0{t.Fatal("different actual direct sample")}
            producer=op
        }}
        if producer==nil||fn!=nil&&fn!=f{t.Fatal("missing actual sample/frame")}
        fn=f;calls=append(calls,producer);states=append(states,f.Values[i.Results[0]])
    }}}
    if len(calls)!=2||len(states)!=2||calls[0].Symbol==calls[1].Symbol||calls[0].Instance==calls[1].Instance||calls[0].Type!=calls[1].Type{t.Fatal("missing distinct actual same-ABI targets")}
    for _,state:=range states{if !typedIRRecursiveCallableClosedRangeState(p,bind,fn,state){t.Fatal("actual computed source not closed")}}
    before:=typedIRRecursiveCallableProjectionTypeRoster(p);_,rootsBefore:=typedIRRecursiveCallableRootProjection(p,bind,all)
    old:=*calls[0];copied:=typedIRRecoverCopiedInstruction(old);copied.Symbol=calls[1].Symbol;copied.Instance=calls[1].Instance;*calls[0]=copied
    ordinary:=verifyTypedIR(p);accepted:=typedIRRecursiveCallableClosedRangeState(p,bind,fn,states[0]);active,reached:=typedIRRecursiveCallableRootProjection(p,bind,all)
    same:=reflect.DeepEqual(before,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(rootsBefore,reached)&&typedIRRecursiveCallableRangeStateReceipt(p,bind,fn,states[0],true)
    *calls[0]=old
    if ordinary!=nil{t.Fatal("same-ABI computed target copy unexpectedly invalid",ordinary)}
    if accepted||len(active)!=0||reached==nil||!same{t.Fatal("strict target receipt must reject while type dependencies remain unchanged")}
    for _,state:=range states{if !typedIRRecursiveCallableClosedRangeState(p,bind,fn,state)||verifyTypedIR(p)!=nil{t.Fatal("computed target inverse")}}
    active,reached=typedIRRecursiveCallableRootProjection(p,bind,all);if len(active)!=0||reached==nil{t.Fatal("restored projected roots")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored source",err)}
}

func TestTypedIRRecursiveNamedCallableLiteralRangeOwnerIdentity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
func main(){
    type Dormant func([]int) Dormant
    first:=func(){
        a,b:="a","b"
        for _,v:=range a{println(v)}
        for _,v:=range b{println(v)}
    }
    second:=func(){
        c:="c"
        for _,v:=range c{println(v)}
    }
    first()
    second()
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    bind:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant census",err)}
    var first,second *IRFunction
    var states []IRValue
    var places []IRPlaceID
    for _,f:=range p.Functions{
        var localStates []IRValue;var localPlaces []IRPlaceID
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRRangeInit{continue}
            if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("different actual literal init")}
            var place IRPlaceID
            for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
                if len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
                if op.Op!=IRLoad||len(op.Places)!=1||place!=0{t.Fatal("different actual literal sampled load")}
                place=op.Places[0]
            }}
            if place==0||f.Closure==0{t.Fatal("missing actual literal sampled place")}
            localStates=append(localStates,f.Values[i.Results[0]]);localPlaces=append(localPlaces,place)
        }}
        if len(localStates)==2{if first!=nil{t.Fatal("duplicate literal owner")};first=f;states,places=localStates,localPlaces}
        if len(localStates)==1{if second!=nil{t.Fatal("duplicate second literal")};second=f}
    }
    if first==nil||second==nil||first.Closure==second.Closure||len(states)!=2||places[0]==places[1]{t.Fatal("missing distinct literal and source samples")}
    for _,state:=range states{if !typedIRRecursiveCallableClosedRangeState(p,bind,first,state){t.Fatal("actual literal source not closed")}}
    // Malformed copied literal ID, not asserted verifier-valid.
    oldClosure:=first.Closure;first.Closure=second.Closure
    accepted:=typedIRRecursiveCallableClosedRangeState(p,bind,first,states[0]);active,reached:=typedIRRecursiveCallableRootProjection(p,bind,all)
    first.Closure=oldClosure
    if accepted||len(active)!=1||reached!=nil{t.Fatal("copied foreign closure owner accepted")}
    if verifyTypedIR(p)!=nil||!typedIRRecursiveCallableClosedRangeState(p,bind,first,states[0]){t.Fatal("literal owner inverse")}
    a,z:=first.Places[places[0]],first.Places[places[1]]
    if a.Kind!=IRPlaceSymbol||z.Kind!=IRPlaceSymbol||a.Symbol==z.Symbol||a.Type!=z.Type{t.Fatal("missing same-type distinct literal locals")}
    before:=typedIRRecursiveCallableProjectionTypeRoster(p);_,rootsBefore:=typedIRRecursiveCallableRootProjection(p,bind,all)
    copied:=a;copied.Symbol=z.Symbol;first.Places[places[0]]=copied
    ordinary:=verifyTypedIR(p);accepted=typedIRRecursiveCallableClosedRangeState(p,bind,first,states[0]);active,reached=typedIRRecursiveCallableRootProjection(p,bind,all)
    same:=reflect.DeepEqual(before,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(rootsBefore,reached)&&typedIRRecursiveCallableRangeStateReceipt(p,bind,first,states[0],true)
    first.Places[places[0]]=a
    if ordinary!=nil{t.Fatal("same-type literal local copy unexpectedly invalid",ordinary)}
    if accepted||len(active)!=0||reached==nil||!same{t.Fatal("strict local receipt must reject while type dependencies remain unchanged")}
    for _,state:=range states{if !typedIRRecursiveCallableClosedRangeState(p,bind,first,state)||verifyTypedIR(p)!=nil{t.Fatal("literal sampled local inverse")}}
    active,reached=typedIRRecursiveCallableRootProjection(p,bind,all);if len(active)!=0||reached==nil{t.Fatal("restored literal roots")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored literal source",err)}
}


func TestTypedIRRecursiveNamedCallableRangeStringSamplesSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string;dormant bool;states int}{
        {"literal-ordinary",`package main
func main(){
    for range "a雪" {println("tick")}
    for i:=range "a雪" {println(i)}
    for i,r:=range "a雪" {println(i,r)}
}
`,false,3},
        {"literal-dormant",`package main
func main(){
    type Dormant func() Dormant
    for range "a雪" {println("tick")}
    for i:=range "a雪" {println(i)}
    for i,r:=range "a雪" {println(i,r)}
}
`,true,3},
        {"defer-helper-ordinary",`package main
func text()string{return "a雪"}
func done(){println("done")}
func main(){
    defer done()
    for _,r:=range text(){println(r)}
}
`,false,1},
        {"defer-helper-dormant",`package main
func text()string{return "a雪"}
func done(){println("done")}
func main(){
    type Dormant func() Dormant
    defer done()
    for _,r:=range text(){println(r)}
}
`,true,1},
        {"concat-ordinary",`package main
func main(){
    s,t:="a","雪"
    for _,r:=range s+t {println(r)}
}
`,false,1},
        {"concat-dormant",`package main
func main(){
    type Dormant func([]int) Dormant
    s,t:="a","雪"
    for _,r:=range s+t {println(r)}
}
`,true,1},
    }{
        for _,readable:=range []bool{false,true}{
            name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
            t.Run(name,func(t *testing.T){
                p:=readableStraightActualSource(t,tc.source)
                p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
                b:=q.familyBindings
                want:=0;if tc.dormant{want=1}
                all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=want{t.Fatal("different actual dormant roster",len(all),err)}
                states:=0
                for _,f:=range p.Functions{for _,v:=range f.Values[1:]{
                    if p.Types[v.Type].Kind!=IRTypeRangeState{continue};states++
                    if !typedIRRecursiveCallableClosedRangeState(p,b,f,v)||!typedIRRecursiveCallableSyntheticRange(p,b,v.Type){t.Fatal("unproved actual string source sample",v.ID)}
                }}
                if states!=tc.states{t.Fatal("different actual range state census",states)}
                active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
                if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("dormant recursive type activated",len(active))}
                plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("unexpected nominal plan",err)}
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual string range source emission",err)}
            })
        }
    }
}

func TestTypedIRRecursiveNamedCallableRangeDefaultedConstantIdentity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
func main(){
    type Dormant func() Dormant
    for _,r:=range "a雪"{println(r)}
    for _,r:=range "other"{println(r)}
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant census",err)}
    var fn *IRFunction
    var states []IRValue
    var converts,constants []*IRInstr
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRRangeInit{continue}
        if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("different actual range init")}
        producer:=func(id IRValueID)*IRInstr{
            var out *IRInstr
            for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{
                op:=&f.Blocks[bi].Instrs[j];for _,v:=range op.Results{if v==id{
                    if out!=nil{t.Fatal("multiple actual producers")};out=op
                }}
            }}
            return out
        }
        cv:=producer(i.Inputs[0])
        if cv==nil||cv.Op!=IRConvert||len(cv.Inputs)!=1{t.Fatal("missing actual defaulting conversion")}
        cn:=producer(cv.Inputs[0]);if cn==nil||cn.Op!=IRConst||cn.Constant==nil{t.Fatal("missing actual string constant")}
        if fn!=nil&&fn!=f{t.Fatal("different frame")};fn=f
        states=append(states,f.Values[i.Results[0]]);converts=append(converts,cv);constants=append(constants,cn)
    }}}
    if len(states)!=2||len(converts)!=2||len(constants)!=2||constants[0].Constant.ExactString()==constants[1].Constant.ExactString()||constants[0].Type!=constants[1].Type{t.Fatal("missing distinct same-type string constants")}
    good:=func(){
        for _,state:=range states{if !typedIRRecursiveCallableClosedRangeState(p,b,fn,state)||verifyTypedIR(p)!=nil{t.Fatal("actual defaulting sample inverse")}}
        active,reached:=typedIRRecursiveCallableRootProjection(p,b,all);if len(active)!=0||reached==nil{t.Fatal("restored constant roots")}
    }
    good()
    before:=typedIRRecursiveCallableProjectionTypeRoster(p);_,rootsBefore:=typedIRRecursiveCallableRootProjection(p,b,all)
    old:=*constants[0];copyConstant:=typedIRRecoverCopiedInstruction(old);copyConstant.Constant=constants[1].Constant;*constants[0]=copyConstant
    ordinary:=verifyTypedIR(p);active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
    refused:=!typedIRRecursiveCallableClosedRangeState(p,b,fn,states[0])&&len(active)==0&&reached!=nil&&
        reflect.DeepEqual(before,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(rootsBefore,reached)&&typedIRRecursiveCallableRangeStateReceipt(p,b,fn,states[0],true)
    *constants[0]=old
    if ordinary!=nil{t.Fatal("same-type copied constant unexpectedly ordinary-invalid",ordinary)}
    if !refused{t.Fatal("strict copied constant receipt or unchanged type projection")};good()
    // These copies are never value authority. Ordinary-invalid copies
    // fall back; ordinary-valid copies with the same distinct physical
    // type dependencies are invariant in type projection.
    copyCustody:=func()bool{return typedIRRecursiveCallableProjectionCopyCustody(p,b,fn,states[0],all,before,rootsBefore)}
    old=*converts[0];copied:=typedIRRecoverCopiedInstruction(old);copied.Span=constants[0].Span;*converts[0]=copied
    refused=copyCustody();*converts[0]=old
    if !refused{t.Fatal("copied operand-span defaulting type/strict separation")};good()
    copied=typedIRRecoverCopiedInstruction(old);copied.Type=constants[0].Type;*converts[0]=copied
    refused=copyCustody();*converts[0]=old
    if !refused{t.Fatal("copied untyped defaulting target type/strict separation")};good()
    copied=typedIRRecoverCopiedInstruction(old);copied.Inputs[0]=converts[1].Inputs[0];*converts[0]=copied
    refused=copyCustody();*converts[0]=old
    if !refused{t.Fatal("copied other constant producer type/strict separation")};good()
    other:=*converts[1];copied=typedIRRecoverCopiedInstruction(other);copied.Inputs[0]=old.Inputs[0];*converts[1]=copied
    refused=copyCustody();*converts[1]=other
    if !refused{t.Fatal("extra copied inner constant consumer type/strict separation")};good()
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored defaulting source",err)}
}

func TestTypedIRRecursiveNamedCallableRangeConcatOperandIdentity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
func main(){
    type Dormant func([]int) Dormant
    s,t,u:="a","雪","z"
    for _,r:=range s+t{println(r)}
    for _,r:=range (s+t)+u{println(r)}
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant census",err)}
    var fn *IRFunction
    var states []IRValue
    var binaries []*IRInstr
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRRangeInit{continue}
        if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("different actual range init")}
        var bin *IRInstr
        for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{
            op:=&f.Blocks[bi].Instrs[j]
            if len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
            if bin!=nil||op.Op!=IRBinary||len(op.Inputs)!=2{t.Fatal("different actual binary producer")}
            bin=op
        }}
        if bin==nil||fn!=nil&&fn!=f{t.Fatal("missing actual binary/frame")}
        fn=f;binaries=append(binaries,bin);states=append(states,f.Values[i.Results[0]])
    }}}
    if len(states)!=2||len(binaries)!=2{t.Fatal("missing simple and nested actual string trees")}
    good:=func(){
        for _,state:=range states{if !typedIRRecursiveCallableClosedRangeState(p,b,fn,state)||verifyTypedIR(p)!=nil{t.Fatal("actual string tree inverse")}}
        active,reached:=typedIRRecursiveCallableRootProjection(p,b,all);if len(active)!=0||reached==nil{t.Fatal("restored string roots")}
    }
    bad:=func()bool{
        active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
        return !typedIRRecursiveCallableClosedRangeState(p,b,fn,states[0])&&len(active)==1&&reached==nil
    }
    good()
    before:=typedIRRecursiveCallableProjectionTypeRoster(p);_,rootsBefore:=typedIRRecursiveCallableRootProjection(p,b,all)
    semanticCopy:=func()bool{
        active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
        return !typedIRRecursiveCallableClosedRangeState(p,b,fn,states[0])&&len(active)==0&&reached!=nil&&
            reflect.DeepEqual(before,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(rootsBefore,reached)&&typedIRRecursiveCallableRangeStateReceipt(p,b,fn,states[0],true)
    }
    old:=*binaries[0];copied:=typedIRRecoverCopiedInstruction(old)
    copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0];*binaries[0]=copied
    ordinary:=verifyTypedIR(p);refused:=semanticCopy();*binaries[0]=old
    if ordinary!=nil{t.Fatal("same-type copied concat order unexpectedly invalid",ordinary)}
    if !refused{t.Fatal("copied concat operand order accepted")};good()
    var places []IRPlaceID
    for _,id:=range old.Inputs{
        var place IRPlaceID
        for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
            if len(op.Results)!=1||op.Results[0]!=id{continue}
            if op.Op!=IRLoad||len(op.Places)!=1||place!=0{t.Fatal("different actual sampled local")}
            place=op.Places[0]
        }}
        if place==0{t.Fatal("missing actual sampled place")};places=append(places,place)
    }
    a,z:=fn.Places[places[0]],fn.Places[places[1]]
    if a.Kind!=IRPlaceSymbol||z.Kind!=IRPlaceSymbol||a.Symbol==z.Symbol||a.Type!=z.Type{t.Fatal("missing distinct same-type local source")}
    other:=a;other.Symbol=z.Symbol;fn.Places[places[0]]=other
    ordinary=verifyTypedIR(p);refused=semanticCopy();fn.Places[places[0]]=a
    if ordinary!=nil{t.Fatal("same-type copied concat local unexpectedly invalid",ordinary)}
    if !refused{t.Fatal("copied concat source local accepted")};good()
    copied=typedIRRecoverCopiedInstruction(old);copied.Token=0;*binaries[0]=copied
    refused=bad();*binaries[0]=old
    if !refused{t.Fatal("copied malformed concat token accepted")};good()
    // Extra internal operand use is not a new physical type root.
    // Keep strict refusal and require ordinary validity or fallback.
    nested:=*binaries[1];copied=typedIRRecoverCopiedInstruction(nested);copied.Inputs[1]=old.Inputs[0];*binaries[1]=copied
    refused=typedIRRecursiveCallableProjectionCopyCustody(p,b,fn,states[0],all,before,rootsBefore);*binaries[1]=nested
    if !refused{t.Fatal("copied extra concat operand type/strict separation")};good()
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored concat source",err)}
}

func TestTypedIRRecursiveNamedCallableIndirectRangeProjection(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;dormant bool}{
  {"indirect-ordinary",`package main
func text()string{return "a雪"}
func main(){
    src:=text
    for _,r:=range src(){println(r)}
}
`,false},
  {"indirect-dormant",`package main
func text()string{return "a雪"}
func main(){
    type Dormant func([]int) Dormant
    src:=text
    for _,r:=range src(){println(r)}
}
`,true},
 }{for _,readable:=range []bool{false,true}{
  name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,tc.source)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
   b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p)
   want:=0;if tc.dormant{want=1};if err!=nil||len(all)!=want{t.Fatal("actual member roster",err)}
   states:=0
   for _,fn:=range p.Functions{for _,v:=range fn.Values[1:]{
    if p.Types[v.Type].Kind!=IRTypeRangeState{continue};states++
    if typedIRRecursiveCallableClosedRangeState(p,b,fn,v){t.Fatal("unexpected strict indirect sample admission")}
    if !typedIRRecursiveCallableRangeStateReceipt(p,b,fn,v,true)||!typedIRRecursiveCallableSyntheticRange(p,b,v.Type){t.Fatal("independent type-only synthetic descriptor refused")}
   }}
   if states!=1{t.Fatal("different actual state count",states)}
   active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
   if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("unexpected active callable root")}
   plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("ordinary existing route",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary indirect range source",err)}
  })
 }}
}
func TestTypedIRRecursiveNamedCallableIndirectRangeActiveProjection(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func text()string{return "a"}
func other()string{return "b"}
func main(){
 type Active func([]int) Active
 var keep Active
 if keep!=nil{keep(nil)}
 first,second:=text,other
 for _,r:=range first(){println(r)}
 for _,r:=range second(){println(r)}
}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual active roster",err)}
 var fn *IRFunction;var states []IRValue;var places []IRPlaceID
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRRangeInit{continue}
  if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("different actual range geometry")}
  var callee IRValueID;var place IRPlaceID
  for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
   if len(op.Results)==1&&op.Results[0]==i.Inputs[0]{if op.Op!=IRCall||op.Callee==0||callee!=0{t.Fatal("expected actual indirect sample")};callee=op.Callee}
  }}
  for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
   if len(op.Results)==1&&op.Results[0]==callee{if op.Op!=IRLoad||len(op.Places)!=1||place!=0{t.Fatal("expected actual local callee")};place=op.Places[0]}
  }}
  if callee==0||place==0||fn!=nil&&fn!=f{t.Fatal("missing actual sample locals")}
  fn=f;states=append(states,f.Values[i.Results[0]]);places=append(places,place)
 }}}
 if fn==nil||len(states)!=2||len(places)!=2{t.Fatal("different actual indirect roster")}
 roots:=func()map[IRTypeID]bool{
  for _,state:=range states{if typedIRRecursiveCallableClosedRangeState(p,b,fn,state)||!typedIRRecursiveCallableRangeStateReceipt(p,b,fn,state,true){t.Fatal("strict/typed receipt separation")}}
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
  if len(active)!=1||reached==nil{t.Fatal("active physical callable root lost")}
  for id:=range all{if _,ok:=active[id];!ok||!reached[id]{t.Fatal("actual related root pruned")}}
  return reached
 }
 actual:=roots()
 before:=typedIRRecursiveCallableProjectionTypeRoster(p)
 first,second:=fn.Places[places[0]],fn.Places[places[1]]
 if first.Kind!=IRPlaceSymbol||second.Kind!=IRPlaceSymbol||first.Symbol==second.Symbol||first.Type!=second.Type{t.Fatal("distinct same-type indirect callee sources required")}
 copied:=first;copied.Symbol=second.Symbol;fn.Places[places[0]]=copied
 ordinary:=verifyTypedIR(p);after:=roots()
 same:=reflect.DeepEqual(before,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(actual,after)
 fn.Places[places[0]]=first
 if ordinary!=nil||!same{t.Fatal("same-type indirect source copy changed active dependencies",ordinary)}
 roots()
 if verifyTypedIR(p)!=nil{t.Fatal("exact inverse")}
 var call *IRInstr
 for bi:=1;bi<len(fn.Blocks);bi++{for j:=range fn.Blocks[bi].Instrs{
  op:=&fn.Blocks[bi].Instrs[j]
  if op.Op==IRCall&&op.Callee!=0&&p.Types[fn.Values[op.Callee].Type].Go!=nil&&
      types.Identical(p.Types[fn.Values[op.Callee].Type].Go,p.Types[first.Type].Go){
   if call==nil{call=op}
  }
 }}
 if call==nil{t.Fatal("missing actual projected call row")}
 fallback:=func()bool{
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
  return len(active)==len(all)&&reached==nil
 }
 oldCall:=*call;badCall:=typedIRRecoverCopiedInstruction(oldCall);badCall.Callee=IRValueID(len(fn.Values));*call=badCall
 refused:=fallback();*call=oldCall
 if !refused{t.Fatal("copied unrostered indirect callee did not fail projection")};roots()
 badCall=typedIRRecoverCopiedInstruction(oldCall);badCall.Inputs=append(badCall.Inputs,oldCall.Callee);*call=badCall
 // A malformed extra call argument never gets value authority. If
 // accepted by the ordinary physical verifier, it still cannot hide
 // the actual active member or change the distinct type-root closure.
 activeAfter,reachedAfter:=typedIRRecursiveCallableRootProjection(p,b,all)
 ordinaryAfter:=verifyTypedIR(p)
 refused=ordinaryAfter!=nil&&len(activeAfter)==len(all)&&reachedAfter==nil||
  ordinaryAfter==nil&&reflect.DeepEqual(actual,reachedAfter)&&len(activeAfter)==1&&
  reflect.DeepEqual(typedIRRecursiveCallableProjectionTypeSet(before),typedIRRecursiveCallableProjectionTypeSet(typedIRRecursiveCallableProjectionTypeRoster(p)))
 *call=oldCall
 if !refused{t.Fatal("copied extra indirect callee type-root custody")};roots()
 if verifyTypedIR(p)!=nil{t.Fatal("exact malformed-copy inverse")}
 plan,err:=prepareTypedIRRecursiveCallables(p,b);if err==nil||plan!=nil{t.Fatal("active unsupported recursive callable incorrectly admitted")}
}

func TestTypedIRRecursiveNamedCallableRangeFrameProjection(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;dormant bool}{
  {"slice-ordinary",`package main
func main(){
 s:="ab"
 for _,r:=range s[1:]{println(r)}
}
`,false},
  {"slice-dormant",`package main
func main(){
 type Dormant func([]int) Dormant
 s:="ab"
 for _,r:=range s[1:]{println(r)}
}
`,true},
  {"callback-ordinary",`package main
func seq(yield func(int)bool){yield(1)}
func main(){
 for x:=range seq{
  s:="ab"
  for _,r:=range s{println(x,r)}
 }
}
`,false},
  {"callback-dormant",`package main
func seq(yield func(int)bool){yield(1)}
func main(){
 type Dormant func([]int) Dormant
 for x:=range seq{
  s:="ab"
  for _,r:=range s{println(x,r)}
 }
}
`,true},
 }{for _,readable:=range []bool{false,true}{
  name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,tc.source)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
   b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p)
   want:=0;if tc.dormant{want=1};if err!=nil||len(all)!=want{t.Fatal("actual member roster",err)}
   states:=0
   for _,fn:=range p.Functions{for _,v:=range fn.Values[1:]{
    if p.Types[v.Type].Kind!=IRTypeRangeState{continue};states++
    if typedIRRecursiveCallableClosedRangeState(p,b,fn,v){t.Fatal("unexpected strict new sample/frame admission")}
    if !typedIRRecursiveCallableRangeStateReceipt(p,b,fn,v,true)||!typedIRRecursiveCallableSyntheticRange(p,b,v.Type){t.Fatal("independent type-only synthetic descriptor refused")}
   }}
   if states!=1{t.Fatal("different actual state count",states)}
   active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
   if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("unexpected active callable root")}
   plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("ordinary existing route",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary range frame/source",err)}
  })
 }}
}
func TestTypedIRRecursiveNamedCallableRangeCallbackFrameIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func seq(yield func(int)bool){yield(1)}
func main(){
 type Dormant func([]int) Dormant
 for x:=range seq{
  s:="a";for _,r:=range s{println(x,r)}
  for y:=range seq{
   s:="b";for _,r:=range s{println(x,y,r)}
  }
 }
}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant roster",err)}
 var frames []*IRFunction;var states []IRValue
 for _,f:=range p.Functions{for _,v:=range f.Values[1:]{
  if p.Types[v.Type].Kind==IRTypeRangeState{frames=append(frames,f);states=append(states,v)}
 }}
 if len(states)!=2||frames[0]==frames[1]{t.Fatal("different actual nested frame roster")}
 outer,inner:=0,1
 c0,c1:=b.Graph.Closure(frames[0].Closure),b.Graph.Closure(frames[1].Closure)
 if c0==nil||c1==nil{t.Fatal("missing actual callbacks")}
 if c0.Parent==c1.ID{outer,inner=1,0}
 c,d:=b.Graph.Closure(frames[outer].Closure),b.Graph.Closure(frames[inner].Closure)
 if c.Range==nil||d.Range==nil||c.Parent!=0||d.Parent!=c.ID{t.Fatal("different lexical callback relationship")}
 f:=frames[inner];state:=states[inner]
 good:=func(){
  for j,frame:=range frames{
   if typedIRRecursiveCallableClosedRangeState(p,b,frame,states[j])||!typedIRRecursiveCallableRangeStateReceipt(p,b,frame,states[j],true)||
      !typedIRRecursiveCallableSyntheticRange(p,b,states[j].Type){t.Fatal("actual strict/projection frame inverse")}
  }
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
  if len(active)!=0||reached==nil||verifyTypedIR(p)!=nil{t.Fatal("actual dormant nested frame projection inverse")}
 }
 bad:=func()bool{
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
  return !typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,true)&&len(active)==1&&reached==nil
 }
 good()
 // Exact graph and source frame inverse, no verifier-valid mutation claim.
 oldClosure:=f.Closure;f.Closure=c.ID;refused:=bad();f.Closure=oldClosure
 if !refused{t.Fatal("foreign callback ID admitted")};good()
 oldParent:=d.Parent;d.Parent=d.ID;refused=bad();d.Parent=oldParent
 if !refused{t.Fatal("cyclic callback parent admitted")};good()
 oldRange:=d.Range;d.Range=c.Range;refused=bad();d.Range=oldRange
 if !refused{t.Fatal("foreign checked outer range admitted")};good()
 oldLexical:=d.LexicalOwner;d.LexicalOwner=c.Range;refused=bad();d.LexicalOwner=oldLexical
 if !refused{t.Fatal("foreign lexical source admitted")};good()
 oldBody:=f.Body;f.Body=c.Range.Body;refused=bad();f.Body=oldBody
 if !refused{t.Fatal("foreign callback body admitted")};good()
 owner,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 copiedRoots:=append([]ast.Node(nil),roots...);copiedRoots[2]=c.Range.Body
 if typedIRRecursiveCallableProjectionRangeFrame(p,b,f,d,owner,inst,copiedRoots,state.Span.File){t.Fatal("copied root roster admitted")}
 good()
 oldSignature:=d.Signature;d.Signature=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(),false)
 refused=bad();d.Signature=oldSignature
 if !refused{t.Fatal("different checked yield signature admitted")};good()
 oldPhysical:=f.Signature;f.Signature=p.Function(b.functions[f.Instance]).Signature
 refused=bad();f.Signature=oldPhysical
 if !refused{t.Fatal("different registered callback signature admitted")};good()
 // This nested-parent fixture tests source/physical frame identity only;
 // no separate ordinary emitter or runtime authority is asserted here.
}
func TestTypedIRRecursiveNamedCallableRangeCallbackActiveProjection(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func seq(yield func(int)bool){yield(1)}
func main(){
 type Active func([]int) Active
 var keep Active
 for x:=range seq{
  if keep!=nil{keep(nil)}
  s:="a";for _,r:=range s{println(x,r)}
 }
}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual active roster",err)}
 stateCount:=0;capturedRelated:=false
 for _,f:=range p.Functions{for _,v:=range f.Values[1:]{
  if p.Types[v.Type].Kind!=IRTypeRangeState{continue};stateCount++
  if !typedIRRecursiveCallableRangeStateReceipt(p,b,f,v,true){t.Fatal("actual callback descriptor refused")}
  actual:=&typedIRRecursiveCallablePlan{program:p,bindings:b,members:all}
  for _,id:=range f.Captures{if actual.relatedGo(p.Types[p.Symbols[id].Type].Go,map[types.Type]bool{}){capturedRelated=true}}
 }}
 if stateCount!=1||!capturedRelated{t.Fatal("actual active captured dependency missing")}
 active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
 if len(active)!=1||reached==nil{t.Fatal("actual active captured root pruned")}
 for id:=range all{if _,ok:=active[id];!ok||!reached[id]{t.Fatal("actual captured related root missing")}}
 plan,err:=prepareTypedIRRecursiveCallables(p,b);if err==nil||plan!=nil{t.Fatal("active unsupported callable incorrectly admitted")}
}

func TestTypedIRRecursiveNamedCallableSpecializedRangeDestinations(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;dormant bool}{
  {"key-ordinary",`package main
func scan[K comparable](m map[K]int){for k:=range m{println(k)}}
func main(){scan(map[int]int{3:7})}
`,false},
  {"key-dormant",`package main
func scan[K comparable](m map[K]int){for k:=range m{println(k)}}
func main(){type Dormant func([]int) Dormant;scan(map[int]int{3:7})}
`,true},
  {"key-value-ordinary",`package main
func scan[K comparable,V any](m map[K]V){for k,v:=range m{println(k,v)}}
func main(){scan(map[int]string{3:"seven"})}
`,false},
  {"key-value-dormant",`package main
func scan[K comparable,V any](m map[K]V){for k,v:=range m{println(k,v)}}
func main(){type Dormant func([]int) Dormant;scan(map[int]string{3:"seven"})}
`,true},
  {"assign-ordinary",`package main
func scan[K comparable,V any](m map[K]V){var k K;var v V;for k,v=range m{println(k,v)}}
func main(){scan(map[int]string{3:"seven"})}
`,false},
  {"assign-dormant",`package main
func scan[K comparable,V any](m map[K]V){var k K;var v V;for k,v=range m{println(k,v)}}
func main(){type Dormant func([]int) Dormant;scan(map[int]string{3:"seven"})}
`,true},
 }{for _,readable:=range []bool{false,true}{
  name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,tc.source)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
   b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p)
   want:=0;if tc.dormant{want=1};if err!=nil||len(all)!=want{t.Fatal("actual member roster",err)}
   stateCount:=0
   for _,f:=range p.Functions{for _,s:=range f.Values[1:]{
    row:=p.Types[s.Type];if row.Kind!=IRTypeRangeState{continue};stateCount++
    owner,parent,roots:=typedIRMethodSiteSourceRoots(b,f)
    if owner==nil||parent==nil||len(roots)!=1||roots[0]!=f.Body{t.Fatal("missing actual specialized source frame")}
    var source *ast.RangeStmt;occurrences:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.FuncLit);ok{return false};if r,ok:=n.(*ast.RangeStmt);ok&&p.SpanNode(r)==s.Span{source=r;occurrences++};return true})
    if occurrences!=1||source==nil{t.Fatal("missing actual range occurrence",occurrences)}
    var next IRInstr;nextCount:=0
    for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{if op.Op==IRRangeNext&&len(op.Inputs)==1&&op.Inputs[0]==s.ID{next=op;nextCount++}}}
    if nextCount!=1||len(next.Results)!=irRangeArity(source)+1{t.Fatal("different actual range-next roster")}
    good:=func(){
     if !typedIRRecursiveCallableRangeStateReceipt(p,b,f,s,true)||!typedIRRecursiveCallableSyntheticRange(p,b,s.Type)||verifyTypedIR(p)!=nil{t.Fatal("actual specialized descriptor inverse refused")}
     active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
     if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("unexpected dormant projection")}
    }
    bad:=func()bool{
     if typedIRRecursiveCallableClosedRangeState(p,b,f,s)||typedIRRecursiveCallableRangeStateReceipt(p,b,f,s,true)||typedIRRecursiveCallableSyntheticRange(p,b,s.Type){return false}
     active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
     return len(active)==len(all)&&reached==nil
    }
    good()
    destinations:=0
    for i,dst:=range []ast.Expr{source.Key,source.Value}{
     if !irRangeVar(dst){continue};destinations++
     do,di:=typedIRMethodSiteSourceOwner(b,f,dst)
     if do!=owner||di!=parent{t.Fatal("different actual destination owner")}
     expected:=p.Types[row.RangeKey].Go;if i==1{expected=p.Types[row.RangeValue].Go}
     raw:=owner.Info.TypeOf(dst);if raw==nil{t.Fatal("missing raw checker destination")}
     actual,err:=b.Graph.ActualType(f.Instance,raw)
     id:=next.Results[i+1];value:=f.Values[id]
     if err!=nil||actual==nil||types.Identical(raw,actual)||types.AssignableTo(expected,raw)||
      !types.AssignableTo(expected,actual)||!types.Identical(expected,p.Types[value.Type].Go){t.Fatal("different measured specialized destination geometry",raw,actual,err)}
     // Copied malformed checker metadata must not establish a specialized
     // destination, even though the genuine physical row is unchanged.
     before,had:=owner.Info.Types[dst];wrong:=before;wrong.Type=types.Typ[types.Bool];owner.Info.Types[dst]=wrong
     refused:=types.Identical(owner.Info.TypeOf(dst),types.Typ[types.Bool])&&bad()
     if had{owner.Info.Types[dst]=before}else{delete(owner.Info.Types,dst)}
     if !refused{t.Fatal("different checker destination type admitted")};good()
     // Copied malformed physical result must also fail the independent
     // row/ordinal proof. No ordinary-valid mutation claim.
     copied:=value;copied.Type=f.Values[next.Results[0]].Type;f.Values[id]=copied
     refused=bad();f.Values[id]=value
     if !refused{t.Fatal("different physical destination type admitted")};good()
    }
    if destinations!=irRangeArity(source){t.Fatal("different actual destination roster",destinations)}
   }}
   if stateCount!=1{t.Fatal("different actual state roster",stateCount)}
   plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("ordinary existing route",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary specialized range source",err)}
  })
 }}
}

func TestTypedIRRecursiveNamedCallableProjectionGraphSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;dormant,detached bool}{
  {"disconnected-string-ordinary",`package main
func main(){println(7);return;for range "x"{println(9)}}
`,false,true},
  {"disconnected-string-dormant",`package main
func main(){type Dormant func([]int) Dormant;println(7);return;for range "x"{println(9)}}
`,true,true},
  {"shared-tuple-ordinary",`package main
func pair(s string)(string,string){return s,s}
func join(a,b string)string{return a+b}
func main(){for _,r:=range join(pair("x")){println(r)}}
`,false,false},
  {"shared-tuple-dormant",`package main
func pair(s string)(string,string){return s,s}
func join(a,b string)string{return a+b}
func main(){type Dormant func([]int) Dormant;for _,r:=range join(pair("x")){println(r)}}
`,true,false},
 }{for _,readable:=range []bool{false,true}{
  name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,tc.source)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
   b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p)
   want:=0;if tc.dormant{want=1};if err!=nil||len(all)!=want{t.Fatal("actual recursive type roster",err)}
   states:=0
   for _,f:=range p.Functions{for _,state:=range f.Values[1:]{
    if p.Types[state.Type].Kind!=IRTypeRangeState{continue};states++
    ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil{t.Fatal("actual frame")}
    init,ok:=ix.producer(state.ID);at:=ix.positions[state.ID]
    if !ok||init.Op!=IRRangeInit||len(init.Inputs)!=1||ix.reachable[at.block]==tc.detached{t.Fatal("different observed range component")}
    if typedIRRecursiveCallableClosedRangeState(p,b,f,state)||
       !typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,true)||!typedIRRecursiveCallableSyntheticRange(p,b,state.Type){t.Fatal("strict vs independent projected type proof")}
   }}
   if states!=1{t.Fatal("different state roster",states)}
   active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
   if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("dormant projection regression")}
   plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("ordinary existing route",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary graph source",err)}
  })
 }}
}
func TestTypedIRRecursiveNamedCallableProjectionDetachedGraphIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func main(){type Dormant func([]int) Dormant;println(7);return;for range "x"{println(9)}}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant member",err)}
 var fn *IRFunction;var state IRValue;var initAt,nextAt typedIRStaticCallablePosition;states:=0
 for _,f:=range p.Functions{for _,s:=range f.Values[1:]{if p.Types[s.Type].Kind!=IRTypeRangeState{continue};states++;fn=f;state=s
  for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
   if op.Op==IRRangeInit&&len(op.Results)==1&&op.Results[0]==s.ID{initAt=typedIRStaticCallablePosition{bb.ID,j}}
   if op.Op==IRRangeNext&&len(op.Inputs)==1&&op.Inputs[0]==s.ID{nextAt=typedIRStaticCallablePosition{bb.ID,j}}
  }}
 }}
 if states!=1||initAt.block==0||nextAt.block==0{t.Fatal("actual detached state")}
 good:=func(){
  if typedIRRecursiveCallableClosedRangeState(p,b,fn,state)||!typedIRRecursiveCallableRangeStateReceipt(p,b,fn,state,true)||!typedIRRecursiveCallableSyntheticRange(p,b,state.Type)||verifyTypedIR(p)!=nil{t.Fatal("actual detached inverse")}
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all);if len(active)!=0||reached==nil{t.Fatal("dormant inverse")}
 }
 good()
 before:=typedIRRecursiveCallableProjectionTypeRoster(p);_,roots:=typedIRRecursiveCallableRootProjection(p,b,all)
 copyCustody:=func()bool{return typedIRRecursiveCallableProjectionCopyCustody(p,b,fn,state,all,before,roots)}
 done:=fn.Blocks[nextAt.block].Term.Targets[1];oldTerm:=fn.Blocks[done].Term
 if oldTerm.Kind!=IRReturn{t.Fatal("actual closed detached exit")}
 // No semantic component dominance is required for type custody.
 // Ordinary-invalid CFG mutations retain full fallback; ordinary-valid
 // CFG mutations with unchanged type dependencies remain invariant.
 fn.Blocks[done].Term=IRTerminator{Kind:IRJump,Targets:[]IRBlockID{fn.Entry},Span:oldTerm.Span}
 refused:=copyCustody();fn.Blocks[done].Term=oldTerm
 if !refused{t.Fatal("cross-component type/strict separation")};good()
 oldBlocks:=fn.Blocks
 added:=IRBlock{ID:IRBlockID(len(oldBlocks)),Term:IRTerminator{Kind:IRJump,Targets:[]IRBlockID{nextAt.block},Span:state.Span}}
 fn.Blocks=append(append([]IRBlock(nil),oldBlocks...),added)
 refused=copyCustody();fn.Blocks=oldBlocks
 if !refused{t.Fatal("ambiguous disconnected root type/strict separation")};good()
 // The cursor's actual canonical branch still may not be retargeted.
 oldNext:=fn.Blocks[nextAt.block].Term
 malformed:=oldNext;malformed.Targets=append([]IRBlockID(nil),oldNext.Targets...);malformed.Targets[0]=malformed.Targets[1]
 fn.Blocks[nextAt.block].Term=malformed
 active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
 refused=!typedIRRecursiveCallableRangeStateReceipt(p,b,fn,state,true)&&len(active)==1&&reached==nil
 fn.Blocks[nextAt.block].Term=oldNext
 if !refused{t.Fatal("malformed canonical range branch admitted")};good()
}
func TestTypedIRRecursiveNamedCallableProjectionSharedProducerIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func pair(s string)(string,string){return s,s}
func join(a,b string)string{return a+b}
func main(){type Dormant func([]int) Dormant;for _,r:=range join(pair("x")){println(r)}}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual dormant member",err)}
 var fn *IRFunction;var state IRValue;var pair,join *IRInstr;var next IRInstr;states:=0
 for _,f:=range p.Functions{for _,s:=range f.Values[1:]{if p.Types[s.Type].Kind!=IRTypeRangeState{continue};states++;fn=f;state=s
  var init IRInstr
  for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{op:=&f.Blocks[bi].Instrs[j]
   if op.Op==IRRangeInit&&len(op.Results)==1&&op.Results[0]==s.ID{init=*op}
   if op.Op==IRRangeNext&&len(op.Inputs)==1&&op.Inputs[0]==s.ID{next=*op}
  }}
  if len(init.Inputs)!=1{t.Fatal("actual sample")}
  for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{op:=&f.Blocks[bi].Instrs[j]
   if op.Op==IRCall&&len(op.Results)==1&&op.Results[0]==init.Inputs[0]{join=op}
  }}
  if join==nil||len(join.Inputs)!=2{t.Fatal("actual join result call")}
  for bi:=1;bi<len(f.Blocks);bi++{for j:=range f.Blocks[bi].Instrs{op:=&f.Blocks[bi].Instrs[j]
   if op.Op==IRCall&&reflect.DeepEqual(op.Results,join.Inputs){if pair!=nil{t.Fatal("duplicate pair row")};pair=op}
  }}
 }}
 if states!=1||pair==nil||join==nil||len(pair.Inputs)!=1||len(pair.Results)!=2||pair.Results[0]==pair.Results[1]||len(next.Results)==0{t.Fatal("actual shared producer roster")}
 good:=func()map[IRTypeID]bool{
  if typedIRRecursiveCallableClosedRangeState(p,b,fn,state)||!typedIRRecursiveCallableRangeStateReceipt(p,b,fn,state,true)||!typedIRRecursiveCallableSyntheticRange(p,b,state.Type)||verifyTypedIR(p)!=nil{t.Fatal("actual shared DAG inverse")}
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all);if len(active)!=0||reached==nil{t.Fatal("dormant inverse")};return reached
 }
 bad:=func()bool{
  active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
  return !typedIRRecursiveCallableRangeStateReceipt(p,b,fn,state,true)&&len(active)==1&&reached==nil
 }
 reached:=good();roster:=typedIRRecursiveCallableProjectionTypeRoster(p)
 oldJoin:=*join;oldPair:=*pair
 // Only type projection can be invariant under an ordinary-valid
 // same-typed semantic reorder. The strict receipt remains refused.
 copied:=typedIRRecoverCopiedInstruction(oldJoin)
 copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0];*join=copied
 after:=good();same:=reflect.DeepEqual(roster,typedIRRecursiveCallableProjectionTypeRoster(p))&&reflect.DeepEqual(reached,after)
 *join=oldJoin
 if !same{t.Fatal("same-type projection changed physical dependencies")};good()
 copied=typedIRRecoverCopiedInstruction(oldJoin);copied.Inputs[1]=copied.Inputs[0];*join=copied
 refused:=typedIRRecursiveCallableProjectionCopyCustody(p,b,fn,state,all,roster,reached);*join=oldJoin
 if !refused{t.Fatal("duplicate same-typed result edge type/strict separation")};good()
 copied=typedIRRecoverCopiedInstruction(oldPair);copied.Results[1]=copied.Results[0];*pair=copied
 refused=bad();*pair=oldPair
 if !refused{t.Fatal("duplicate physical result ordinal admitted")};good()
 copied=typedIRRecoverCopiedInstruction(oldPair);copied.Inputs[0]=copied.Results[0];*pair=copied
 refused=bad();*pair=oldPair
 if !refused{t.Fatal("cyclic producer dependency admitted")};good()
 id:=oldPair.Results[1];value:=fn.Values[id];wrong:=value;wrong.Type=fn.Values[next.Results[0]].Type;fn.Values[id]=wrong
 // This forged value changes a physical type slot. Do not claim
 // unchanged value geometry; require fallback or both the changed
 // physical type and the actual checked callee signature still rooted.
 activeAfter,rootsAfter:=typedIRRecursiveCallableRootProjection(p,b,all)
 refused=!typedIRRecursiveCallableClosedRangeState(p,b,fn,state)&&
  (verifyTypedIR(p)!=nil&&len(activeAfter)==len(all)&&rootsAfter==nil||
   verifyTypedIR(p)==nil&&(rootsAfter==nil&&len(activeAfter)==len(all)||rootsAfter!=nil&&rootsAfter[wrong.Type]&&rootsAfter[p.Symbols[oldPair.Symbol].Type]))
 fn.Values[id]=value
 if !refused{t.Fatal("foreign tuple physical type root not preserved")};good()
}
func TestTypedIRRecursiveNamedCallableProjectionDetachedActiveRoot(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func main(){
 type Active func([]int) Active
 return
 var keep Active
 if keep!=nil{keep(nil)}
 for range "x"{println(1)}
}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual active member",err)}
 states:=0
 for _,f:=range p.Functions{for _,state:=range f.Values[1:]{
  if p.Types[state.Type].Kind!=IRTypeRangeState{continue};states++
  ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil||ix.reachable[ix.positions[state.ID].block]||
     !typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,true){t.Fatal("actual detached active state")}
 }}
 if states!=1{t.Fatal("different state roster")}
 active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
 if len(active)!=1||reached==nil{t.Fatal("actual detached related physical type pruned")}
 for id:=range all{if _,ok:=active[id];!ok||!reached[id]{t.Fatal("missing actual active type")}}
 plan,err:=prepareTypedIRRecursiveCallables(p,b);if err==nil||plan!=nil{t.Fatal("active unsupported callable admitted")}
}

func TestTypedIRRecursiveNamedCallableRangeTypeCustodySource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;dormant,detached bool}{
  {"detached-live-exit-ordinary",`package main
func main(){goto live;for range "x"{println(9)};live:println(7)}
`,false,true},
  {"detached-live-exit-dormant",`package main
func main(){type Dormant func([]int) Dormant;goto live;for range "x"{println(9)};live:println(7)}
`,true,true},
  {"detached-break-tail-ordinary",`package main
func main(){println(7);return;for range "x"{break;println(9)}}
`,false,true},
  {"detached-break-tail-dormant",`package main
func main(){type Dormant func([]int) Dormant;println(7);return;for range "x"{break;println(9)}}
`,true,true},
  {"reachable-break-tail-ordinary",`package main
func main(){for range "x"{break;println(9)};println(7)}
`,false,false},
  {"reachable-break-tail-dormant",`package main
func main(){type Dormant func([]int) Dormant;for range "x"{break;println(9)};println(7)}
`,true,false},
 }{for _,readable:=range []bool{false,true}{
  name:=tc.name+"/default";if readable{name=tc.name+"/readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,tc.source)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
   b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p)
   want:=0;if tc.dormant{want=1};if err!=nil||len(all)!=want{t.Fatal("actual recursive type roster",err)}
   states:=0
   for _,f:=range p.Functions{for _,state:=range f.Values[1:]{
    if p.Types[state.Type].Kind!=IRTypeRangeState{continue};states++
    ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil{t.Fatal("actual frame")}
    init,ok:=ix.producer(state.ID);at:=ix.positions[state.ID]
    if !ok||init.Op!=IRRangeInit||len(init.Inputs)!=1||ix.reachable[at.block]==tc.detached{t.Fatal("different observed range component")}
    if typedIRRecursiveCallableClosedRangeState(p,b,f,state)==tc.detached||
       !typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,true)||!typedIRRecursiveCallableSyntheticRange(p,b,state.Type){t.Fatal("strict vs independent projected type proof")}
   }}
   if states!=1||verifyTypedIR(p)!=nil{t.Fatal("different state or ordinary frame roster",states)}
   active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
   if len(active)!=0||tc.dormant&&reached==nil{t.Fatal("dormant projection regression")}
   plan,err:=prepareTypedIRRecursiveCallables(p,b);if err!=nil||plan!=nil{t.Fatal("ordinary existing route",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary graph source",err)}
  })
 }}
}
func TestTypedIRRecursiveNamedCallableRangeTypeCustodyActiveDeadRoots(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
func main(){
 type Active func([]int) Active
 goto live
 {
  var keep Active
  if keep!=nil{keep(nil)}
  for range "x"{println(9)}
 }
 live:println(7)
}
`)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 b:=q.familyBindings;all,err:=typedIRRecursiveCallableMembers(p);if err!=nil||len(all)!=1{t.Fatal("actual active member",err)}
 states:=0;deadRelated:=false
 for _,f:=range p.Functions{
  ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil{t.Fatal("actual checked frame")}
  for _,state:=range f.Values[1:]{
   if p.Types[state.Type].Kind!=IRTypeRangeState{continue};states++
   if ix.reachable[ix.positions[state.ID].block]||typedIRRecursiveCallableClosedRangeState(p,b,f,state)||
      !typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,true){t.Fatal("actual detached state must own only types")}
  }
  for _,state:=range f.Values[1:]{
   if _,ok:=all[state.Type];ok&&!ix.reachable[ix.positions[state.ID].block]{deadRelated=true}
  }
 }
 if states!=1||!deadRelated||verifyTypedIR(p)!=nil{t.Fatal("missing actual detached related type root")}
 active,reached:=typedIRRecursiveCallableRootProjection(p,b,all)
 if len(active)!=1||reached==nil{t.Fatal("active related root was pruned")}
 for id:=range all{if _,ok:=active[id];!ok||!reached[id]{t.Fatal("related root not visited")}}
 plan,err:=prepareTypedIRRecursiveCallables(p,b);if err==nil||plan!=nil{t.Fatal("active unsupported callable incorrectly admitted")}
}

const typedIRConcreteGenericRecursiveOriginal=`// compile

// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

type F func() F

func do[T any]() F {
	return nil
}

type G[T any] func() G[T]

//go:noinline
func dog[T any]() G[T] {
	return nil
}

func main() {
	do[int]()
	dog[int]()
}
`
const typedIRConcreteGenericRecursiveDistinct=`package main
type G[T any] func() G[T]
type H[T any] func() H[T]
func dog[T any]() G[T]{return nil}
func doh[T any]() H[T]{return nil}
func main(){dog[int]();dog[string]();doh[int]();doh[string]()}
`
const typedIRConcreteGenericRecursiveObservable=`package main
type G[T any] func() G[T]
func firstInt() G[int]{println(1);return G[int](secondInt)}
func secondInt() G[int]{println(2);return nil}
func firstString() G[string]{println("a");return G[string](secondString)}
func secondString() G[string]{println("b");return nil}
func main(){
 g:=G[int](firstInt)
 h:=G[string](firstString)
 println(g()()==nil,h()()==nil)
}
`
func TestTypedIRConcreteGenericRecursiveCallableSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;members int}{
    {"original",typedIRConcreteGenericRecursiveOriginal,2},
    {"distinct",typedIRConcreteGenericRecursiveDistinct,4},
    {"observable",typedIRConcreteGenericRecursiveObservable,2},
 }{t.Run(tc.name,func(t *testing.T){
    p:=readableStraightActualSource(t,tc.source)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    r,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    if err!=nil||r==nil||len(r.members)!=tc.members{t.Fatal("actual concrete generic nominal SCC",err)}
    for id,m:=range r.members{
        if typedIRParamLen(m.named.TypeParams())!=0&&!r.concreteGenericMember(id,m){t.Fatal("missing exact generic member proof",id)}
    }
    if tc.name=="distinct"{
        var gi,gs,hi typedIRRecursiveCallableMember
        for _,m:=range r.members{
            a:=typedIRCopyTypeArgs(m.named.TypeArgs())
            if len(a)!=1{t.Fatal("different actual generic member args")}
            switch {case m.named.Obj().Name()=="G"&&types.Identical(a[0],types.Typ[types.Int]):gi=m
            case m.named.Obj().Name()=="G"&&types.Identical(a[0],types.Typ[types.String]):gs=m
            case m.named.Obj().Name()=="H"&&types.Identical(a[0],types.Typ[types.Int]):hi=m}
        }
        if gi.id==0||gs.id==0||hi.id==0||gi.named.Origin()!=gs.named.Origin()||gi.named.Origin()==hi.named.Origin()||
            types.Identical(gi.named,gs.named)||types.Identical(gi.named,hi.named){t.Fatal("missing distinct actual specialization controls")}
        // Copied actual checker member with raw origin, differently
        // instantiated arguments or same-shape different nominal origin.
        for _,wrong:=range []*types.Named{gi.named.Origin(),gs.named,hi.named}{
            c:=gi;c.named=wrong
            if r.concreteGenericMember(gi.id,c){t.Fatal("retargeted generic nominal identity admitted",wrong)}
        }
        // Same visible name and ABI never establish a source declaration.
        fakeName:=types.NewTypeName(gi.named.Obj().Pos(),gi.named.Obj().Pkg(),gi.named.Obj().Name(),nil)
        fake:=types.NewNamed(fakeName,gi.named.Underlying(),nil)
        c:=gi;c.named=fake
        if r.concreteGenericMember(gi.id,c){t.Fatal("forged same-name nominal admitted")}
        // Replace a physical self-edge result with another actual
        // specialization. This is a malformed type-row control, not an
        // assertion that the ordinary verifier accepts the copy.
        savedSig:=p.Types[gi.signature]
        badSig:=savedSig;badSig.Results=append([]IRTypeID(nil),savedSig.Results...);badSig.Results[0]=gs.id
        p.Types[gi.signature]=badSig
        bad:=r.concreteGenericMember(gi.id,gi)
        p.Types[gi.signature]=savedSig
        if bad||!r.concreteGenericMember(gi.id,gi){t.Fatal("copied specialization row identity or inverse")}
        // A duplicate actual type identity at a different physical ID
        // fails the independently checked nominal registry census.
        saved:=p.Types[gs.id];badRow:=p.Types[gi.id];badRow.ID=gs.id;p.Types[gs.id]=badRow
        bad=r.concreteGenericMember(gi.id,gi)
        p.Types[gs.id]=saved
        if bad||!r.concreteGenericMember(gi.id,gi)||!r.concreteGenericMember(gs.id,gs)||!r.concreteGenericMember(hi.id,hi)||verifyTypedIR(p)!=nil{t.Fatal("duplicate specialization identity or inverse")}
        restored,e:=prepareTypedIRRecursiveCallables(p,q.familyBindings);if e!=nil||restored==nil||len(restored.members)!=4{t.Fatal("actual restored nominal plan",e)}
    }
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual generic recursive callable source emission",err)}
    p.Compiler.typedIRReadableLocals=true
    _,bad:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    p.Compiler.typedIRReadableLocals=false
    if bad==nil{t.Fatal("generic recursive readable profile broadened")}
 })}
}
func TestTypedIRConcreteGenericRecursiveCallableAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string}{
  {"named-argument",`package main
type Int int
type G[T any] func() G[T]
func dog() G[Int]{return nil}
func main(){dog()}
`},
  {"aggregate-argument",`package main
type G[T any] func() G[T]
func dog() G[[]int]{return nil}
func main(){dog()}
`},
  {"unproved-local",`package main
type G[T any] func() G[T]
func main(){var g G[int];println(g==nil)}
`},
 }{t.Run(tc.name,func(t *testing.T){
    p:=readableStraightActualSource(t,tc.source)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err==nil{
        plan,e:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
        if e==nil||plan!=nil{t.Fatal("outside concrete generic witness admitted",tc.name)}
    }
 })}
}

/*
Untouched upstream Staticcheck source:
dominikh/go-tools@8371db75e9daf10073dc2ba684c2a24a1d6ead95
unused/testdata/src/example.com/functions/functions.go
Copyright (c) 2016 Dominik Honnef

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE
LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION
WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
*/
const typedIRRecursiveContextualReturnOriginal=`package main

type state func() state //@ used("state", true)

func a() state { //@ used("a", true)
	return a
}

func main() { //@ used("main", true)
	st := a //@ used("st", true)
	_ = st()
}

type t1 struct{} //@ used("t1", false)
type t2 struct{} //@ used("t2", true)
type t3 struct{} //@ used("t3", true)

func fn1() t1     { return t1{} } //@ used("fn1", false)
func fn2() (x t2) { return }      //@ used("fn2", true), used("x", true)
func fn3() *t3    { return nil }  //@ used("fn3", true)

func fn4() { //@ used("fn4", true)
	const x = 1  //@ used("x", true)
	const y = 2  //@ used("y", false)
	type foo int //@ used("foo", false)
	type bar int //@ used("bar", true)

	_ = x
	_ = bar(0)
}

func init() { //@ used("init", true)
	fn2()
	fn3()
	fn4()
}
`
const typedIRRecursiveContextualReturnObservable=`package main
type state func() state
func first() state{println("first");return second}
func second() state{println("second");return nil}
func main(){st:=first;next:=st();println(next()==nil)}
`
func TestTypedIRRecursiveContextualReturnSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string;implicit bool}{
    {"original",typedIRRecursiveContextualReturnOriginal,true},
    {"observable",typedIRRecursiveContextualReturnObservable,true},
    {"explicit",`package main
type state func() state
func a() state{return state(a)}
func main(){st:=a;_=st()}
`,false},
 }{t.Run(tc.name,func(t *testing.T){
    p:=readableStraightActualSource(t,tc.source)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    r,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    if err!=nil||r==nil||len(r.members)!=1{t.Fatal("actual contextual return nominal SCC",err)}
    var fn,mainFn *IRFunction
    var conv,producer *IRInstr
    // Keep physical reference pointers in the actual owning frame.
    for _,f:=range p.Functions{
        if f.Decl==nil{continue}
        if f.Decl.Name.Name=="main"{mainFn=f}
        for _,block:=range f.Blocks[1:]{for j:=range f.Blocks[block.ID].Instrs{
            op:=&f.Blocks[block.ID].Instrs[j]
            if op.Op==IRConvert&&r.related[op.Type]{if conv!=nil{t.Fatal("ambiguous actual conversion")};fn,conv=f,op}
        }}
    }
    if fn==nil||conv==nil||mainFn==nil||len(conv.Inputs)!=1||len(conv.Results)!=1{t.Fatal("missing actual related conversion")}
    a,z:=typedIRRecursiveCallableType(p,fn.Values[conv.Inputs[0]].Type),typedIRRecursiveCallableType(p,fn.Values[conv.Results[0]].Type)
    if r.returnConvert(fn,*conv,a,z)!=tc.implicit||!r.convert(fn,*conv){t.Fatal("actual context-specific conversion proof differs")}
    if tc.name=="observable"{
        var target *IRInstr
        for _,block:=range fn.Blocks[1:]{for j:=range fn.Blocks[block.ID].Instrs{
            op:=&fn.Blocks[block.ID].Instrs[j]
            for _,v:=range op.Results{if v==conv.Inputs[0]{if producer!=nil{t.Fatal("duplicate actual producer")};producer=op}}
        }}
        if producer==nil{t.Fatal("missing actual source producer")}
        for _,block:=range mainFn.Blocks[1:]{for j:=range mainFn.Blocks[block.ID].Instrs{
            op:=&mainFn.Blocks[block.ID].Instrs[j]
            if op.Op==IRFuncRef&&op.Symbol!=producer.Symbol{if target!=nil{t.Fatal("duplicate actual copy target")};target=op}
        }}
        if producer==nil||target==nil||producer.Op!=IRFuncRef||producer.Type!=target.Type{t.Fatal("missing same-typed direct producer retarget control")}
        initial:=*producer
        copy:=typedIRRecoverCopiedInstruction(initial);copy.Symbol=target.Symbol;copy.Instance=target.Instance;*producer=copy
        ordinary:=verifyTypedIR(p);wrong:=r.returnConvert(fn,*conv,a,z);_,bad:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
        *producer=initial
        if ordinary!=nil||wrong||bad==nil||verifyTypedIR(p)!=nil||!r.returnConvert(fn,*conv,a,z){t.Fatal("ordinary-valid copied same-signature return target or inverse",ordinary,bad)}
        var term *IRTerminator
        for _,block:=range fn.Blocks[1:]{if block.Term.Kind==IRReturn&&len(block.Term.Inputs)==1&&block.Term.Inputs[0]==conv.Results[0]{term=&fn.Blocks[block.ID].Term}}
        if term==nil{t.Fatal("missing actual sole return term")}
        oldTerm:=*term
        for _,mutate:=range []func(*IRTerminator){
            func(x *IRTerminator){x.UseResultSlots=true},
            func(x *IRTerminator){x.Inputs=[]IRValueID{conv.Inputs[0]}},
            func(x *IRTerminator){x.Inputs=[]IRValueID{conv.Results[0],conv.Results[0]}},
            func(x *IRTerminator){x.Span=producer.Span},
        }{
            v:=oldTerm;mutate(&v);*term=v;bad:=r.returnConvert(fn,*conv,a,z);*term=oldTerm
            if bad||!r.returnConvert(fn,*conv,a,z){t.Fatal("copied malformed return consumer or inverse")}
        }
        // Same physical value and type are not sufficient to replace
        // the actual unique owning checked ReturnStmt.
        oldList:=fn.Body.List
        var ret *ast.ReturnStmt
        ast.Inspect(fn.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.ReturnStmt);ok&&p.SpanNode(x)==conv.Span{ret=x};return true})
        if ret==nil{t.Fatal("missing exact checked ReturnStmt")}
        fn.Body.List=append(append([]ast.Stmt(nil),oldList...),ret)
        badOwner:=r.returnConvert(fn,*conv,a,z);fn.Body.List=oldList
        if badOwner||!r.returnConvert(fn,*conv,a,z)||verifyTypedIR(p)!=nil{t.Fatal("ambiguous checked return owner or inverse")}
        oldValue:=fn.Values[conv.Results[0]]
        alteredValue:=oldValue;alteredValue.Type=fn.Values[conv.Inputs[0]].Type;fn.Values[conv.Results[0]]=alteredValue
        badDestination:=r.returnConvert(fn,*conv,a,z);fn.Values[conv.Results[0]]=oldValue
        if badDestination||!r.returnConvert(fn,*conv,a,z){t.Fatal("copied wrong physical destination or inverse")}
        oldConv:=*conv;alter:=typedIRRecoverCopiedInstruction(oldConv);alter.Span=producer.Span;*conv=alter
        badSpan:=r.returnConvert(fn,*conv,a,z);*conv=oldConv
        if badSpan||!r.returnConvert(fn,*conv,a,z){t.Fatal("copied conversion context span or inverse")}
        restored,e:=prepareTypedIRRecursiveCallables(p,q.familyBindings);if e!=nil||restored==nil{t.Fatal("restored actual plan",e)}
    }
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual contextual return source emission",err)}
    p.Compiler.typedIRReadableLocals=true
    _,badReadable:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    p.Compiler.typedIRReadableLocals=false
    if badReadable==nil{t.Fatal("broadened readable recursive return")}
 })}
}
func TestTypedIRRecursiveContextualReturnAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string}{
    {"named-result",`package main
type state func() state
func a()(ret state){return a}
func main(){st:=a;_=st()}
`},
    {"multi-result",`package main
type state func()(state,int)
func a()(state,int){return a,1}
func main(){st:=a;_,_=st()}
`},
 }{t.Run(tc.name,func(t *testing.T){
    p:=readableStraightActualSource(t,tc.source)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err==nil{
        plan,e:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
        if e==nil||plan!=nil{t.Fatal("outside single unnamed return scope admitted",tc.name)}
    }
 })}
}

const typedIRConcreteGenericContextualReturnInteraction=`package main
type G[T any] func() G[T]
func firstInt() G[int]{println(1);return secondInt}
func secondInt() G[int]{println(2);return nil}
func firstString() G[string]{println("a");return secondString}
func secondString() G[string]{println("b");return nil}
func main(){
 g:=G[int](firstInt)
 h:=G[string](firstString)
 println(g()()==nil,h()()==nil)
}
`
func TestTypedIRConcreteGenericContextualReturnInteractionSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRConcreteGenericContextualReturnInteraction)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
 r,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
 if err!=nil||r==nil||len(r.members)!=2{t.Fatal("actual composed nominal specialization and return context",err)}
 var intMember,stringMember typedIRRecursiveCallableMember
 for id,m:=range r.members{
    args:=typedIRCopyTypeArgs(m.named.TypeArgs())
    if len(args)!=1||!r.concreteGenericMember(id,m){t.Fatal("missing actual concrete generic member",id)}
    if types.Identical(args[0],types.Typ[types.Int]){intMember=m}
    if types.Identical(args[0],types.Typ[types.String]){stringMember=m}
 }
 if intMember.id==0||stringMember.id==0||intMember.named.Origin()!=stringMember.named.Origin()||types.Identical(intMember.named,stringMember.named){t.Fatal("distinct actual specialization identities")}
 var intFrame,mainFrame *IRFunction
 var intConv,intProducer *IRInstr
 count:=0
 for _,f:=range p.Functions{
    if f.Decl==nil{continue}
    name:=f.Decl.Name.Name
    if name=="main"{mainFrame=f}
    if name!="firstInt"&&name!="firstString"{continue}
    var conversion *IRInstr
    for _,block:=range f.Blocks[1:]{for j:=range f.Blocks[block.ID].Instrs{
        i:=&f.Blocks[block.ID].Instrs[j]
        if i.Op==IRConvert{if conversion!=nil{t.Fatal("duplicate contextual conversion")};conversion=i}
    }}
    if conversion==nil||len(conversion.Inputs)!=1||len(conversion.Results)!=1{t.Fatal("missing contextual conversion",name)}
    from,to:=f.Values[conversion.Inputs[0]],f.Values[conversion.Results[0]]
    a,z:=typedIRRecursiveCallableType(p,from.Type),typedIRRecursiveCallableType(p,to.Type)
    target:=intMember.id;if name=="firstString"{target=stringMember.id}
    if to.Type!=target||!r.returnConvert(f,*conversion,a,z)||!r.convert(f,*conversion){t.Fatal("exact composed contextual return receipt",name)}
    count++
    if name=="firstInt"{
        intFrame,intConv=f,conversion
        for _,block:=range f.Blocks[1:]{for j:=range f.Blocks[block.ID].Instrs{
            i:=&f.Blocks[block.ID].Instrs[j]
            for _,result:=range i.Results{if result==from.ID{if intProducer!=nil{t.Fatal("duplicate producer")};intProducer=i}}
        }}
    }
 }
 if count!=2||intFrame==nil||intConv==nil||intProducer==nil||mainFrame==nil||intProducer.Op!=IRFuncRef{t.Fatal("missing actual interaction operands")}
 var retarget *IRInstr
 for _,block:=range mainFrame.Blocks[1:]{for j:=range mainFrame.Blocks[block.ID].Instrs{
    i:=&mainFrame.Blocks[block.ID].Instrs[j]
    if i.Op==IRFuncRef&&i.Type==intProducer.Type&&i.Symbol!=intProducer.Symbol{if retarget!=nil{t.Fatal("ambiguous same-specialization retarget")};retarget=i}
 }}
 if retarget==nil{t.Fatal("missing actual same-specialization target")}
 a,z:=typedIRRecursiveCallableType(p,intFrame.Values[intConv.Inputs[0]].Type),typedIRRecursiveCallableType(p,intFrame.Values[intConv.Results[0]].Type)
 saved:=*intProducer;wrong:=typedIRRecoverCopiedInstruction(saved);wrong.Symbol=retarget.Symbol;wrong.Instance=retarget.Instance;*intProducer=wrong
 ordinary:=verifyTypedIR(p);bad:=r.returnConvert(intFrame,*intConv,a,z);_,badPlan:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
 *intProducer=saved
 if ordinary!=nil||bad||badPlan==nil||verifyTypedIR(p)!=nil||!r.returnConvert(intFrame,*intConv,a,z){t.Fatal("same-specialization ordinary-valid copied target or inverse",ordinary,badPlan)}
 oldValue:=intFrame.Values[intConv.Results[0]];copyValue:=oldValue;copyValue.Type=stringMember.id;intFrame.Values[intConv.Results[0]]=copyValue
 bad=r.returnConvert(intFrame,*intConv,a,z)
 intFrame.Values[intConv.Results[0]]=oldValue
 if bad||!r.returnConvert(intFrame,*intConv,a,z)||verifyTypedIR(p)!=nil{t.Fatal("wrong concrete specialization destination or inverse")}
 restored,e:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
 if e!=nil||restored==nil||len(restored.members)!=2{t.Fatal("restored actual composed plan",e)}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual composed source emission",e)}
 p.Compiler.typedIRReadableLocals=true
 _,badReadable:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
 p.Compiler.typedIRReadableLocals=false
 if badReadable==nil{t.Fatal("unproved readable composed profile")}
}

// The existing source-first parity helper exercises the ordinary default
// layout only. The two unchanged upstream sources retain their provenance
// and license notices above; the third crosses both proof paths with
// observable concrete int and string recursive transitions.
func TestTypedIRConcreteGenericContextualReturnProductionParity(t *testing.T){
    const module="example.invalid/recursivecallableunion"
    for _,row:=range []struct{name,source,stderr string;bytes int}{
        {"official-issue51832",typedIRConcreteGenericRecursiveOriginal,"",359},
        {"staticcheck-functions",typedIRRecursiveContextualReturnOriginal,"",756},
        {"interaction",typedIRConcreteGenericContextualReturnInteraction,"1\n2\na\nb\ntrue true\n",351},
    }{
        t.Run(row.name,func(t *testing.T){
            if len(row.source)!=row.bytes{t.Fatal("different exact pinned source size",row.name)}
            typedIRNumericProductionParityExactSourceFirst(t,module,func(*testing.T)string{return row.source},"",row.stderr)
        })
    }
}

const typedIRRecursiveCallableEquivalentFormsSource=`package main
type state func() state
type G[T any] (func() G[T])
func aliasByte() G[byte]{return nil}
func canonicalByte() G[uint8]{return nil}
func aliasRune() G[rune]{return nil}
func canonicalRune() G[int32]{return nil}
func plainNext() state{println("plain");return nil}
func genericNext[T any]() state{println("single");return nil}
func genericOther[T any]() state{println("alt");return nil}
func genericPair[T,U any]() state{println("pair");return nil}
func beginPlain() state{return (plainNext)}
func beginOne() state{return genericNext[int]}
func beginParen() state{return (genericNext[string])}
func beginPair() state{return genericPair[int,string]}
func main(){
 p:=beginPlain()
 a:=beginOne()
 b:=beginParen()
 c:=beginPair()
 alt:=genericOther[int]
 sameOrigin:=genericNext[uint8]
 println(p()==nil,a()==nil,b()==nil,c()==nil,alt()==nil,sameOrigin()==nil)
 println(aliasByte()==nil,canonicalByte()==nil,aliasRune()==nil,canonicalRune()==nil)
}
`
func typedIRRecursiveCallableEquivalentCanonicalSource()string{
    return strings.NewReplacer("type G[T any] (func() G[T])","type G[T any] func() G[T]",
        "G[byte]","G[uint8]","G[rune]","G[int32]","return (plainNext)","return plainNext",
        "return (genericNext[string])","return genericNext[string]").Replace(typedIRRecursiveCallableEquivalentFormsSource)
}
const typedIRRecursiveCallableEquivalentFormsExpected="plain\nsingle\nsingle\npair\nalt\nsingle\ntrue true true true true true\ntrue true true true\n"

func TestTypedIRRecursiveCallableEquivalentFormsSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string}{
        {"equivalent",typedIRRecursiveCallableEquivalentFormsSource},
        {"canonical",typedIRRecursiveCallableEquivalentCanonicalSource()},
    }{t.Run(tc.name,func(t *testing.T){
        p:=readableStraightActualSource(t,tc.source)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
        b:=q.familyBindings
        r,err:=prepareTypedIRRecursiveCallables(p,b)
        if err!=nil||r==nil||len(r.members)!=3{t.Fatal("actual normalized nominal SCC identities",err)}
        byteMember,runeMember:=IRTypeID(0),IRTypeID(0)
        for id,m:=range r.members{
            if typedIRParamLen(m.named.TypeParams())==0{continue}
            args:=typedIRCopyTypeArgs(m.named.TypeArgs())
            if len(args)!=1||!r.concreteGenericMember(id,m){t.Fatal("actual checked scalar alias member")}
            switch{
            case types.Identical(args[0],types.Typ[types.Uint8]):if byteMember!=0{t.Fatal("duplicate byte/uint8 nominal")};byteMember=id
            case types.Identical(args[0],types.Typ[types.Int32]):if runeMember!=0{t.Fatal("duplicate rune/int32 nominal")};runeMember=id
            default:t.Fatal("unexpected specialization",args[0])
            }
        }
        if byteMember==0||runeMember==0||byteMember==runeMember{t.Fatal("distinct actual nominal scalar identities")}
        var first,mainFrame *IRFunction
        var conversion,producer,sameOrigin *IRInstr
        conversions:=0
        for _,f:=range p.Functions{
            if f.Decl==nil{continue}
            name:=f.Decl.Name.Name
            if name=="main"{mainFrame=f}
            if name!="beginPlain"&&name!="beginOne"&&name!="beginParen"&&name!="beginPair"{continue}
            var cv,pr *IRInstr
            for _,block:=range f.Blocks[1:]{for j:=range f.Blocks[block.ID].Instrs{
                i:=&f.Blocks[block.ID].Instrs[j]
                if i.Op==IRConvert&&r.related[i.Type]{if cv!=nil{t.Fatal("duplicate actual contextual conversion",name)};cv=i}
            }}
            if cv==nil||len(cv.Inputs)!=1||len(cv.Results)!=1{t.Fatal("missing actual contextual conversion",name)}
            for _,block:=range f.Blocks[1:]{for j:=range f.Blocks[block.ID].Instrs{
                i:=&f.Blocks[block.ID].Instrs[j]
                for _,v:=range i.Results{if v==cv.Inputs[0]{if pr!=nil{t.Fatal("duplicate actual direct function producer")};pr=i}}
            }}
            a,z:=typedIRRecursiveCallableType(p,f.Values[cv.Inputs[0]].Type),typedIRRecursiveCallableType(p,f.Values[cv.Results[0]].Type)
            if pr==nil||pr.Op!=IRFuncRef||!r.returnConvert(f,*cv,a,z)||!r.convert(f,*cv){t.Fatal("actual equivalent direct return receipt",name)}
            conversions++
            if name=="beginOne"{first,conversion,producer=f,cv,pr}
            if name=="beginParen"{sameOrigin=pr}
        }
        if conversions!=4||first==nil||conversion==nil||producer==nil||sameOrigin==nil||mainFrame==nil{t.Fatal("actual normalized return site roster")}
        var other *IRInstr
        for _,block:=range mainFrame.Blocks[1:]{for j:=range mainFrame.Blocks[block.ID].Instrs{
            i:=&mainFrame.Blocks[block.ID].Instrs[j]
            if i.Op!=IRFuncRef||i.Type!=producer.Type{continue}
            target:=b.Graph.Instance(i.Instance)
            if target!=nil&&target.Origin!=nil&&target.Origin.Name()=="genericOther"{
                if other!=nil{t.Fatal("ambiguous actual different-origin target")};other=i
            }
        }}
        if other==nil||sameOrigin.Type!=producer.Type||sameOrigin.Instance==producer.Instance||
            b.Graph.Instance(sameOrigin.Instance).Origin!=b.Graph.Instance(producer.Instance).Origin{t.Fatal("actual equal ABI origin and distinct argument target controls")}
        a,z:=typedIRRecursiveCallableType(p,first.Values[conversion.Inputs[0]].Type),typedIRRecursiveCallableType(p,first.Values[conversion.Results[0]].Type)
        saved:=*producer
        for _,target:=range []*IRInstr{other,sameOrigin}{
            wrong:=typedIRRecoverCopiedInstruction(saved);wrong.Symbol=target.Symbol;wrong.Instance=target.Instance;*producer=wrong
            ordinary:=verifyTypedIR(p);admitted:=r.returnConvert(first,*conversion,a,z);_,bad:=prepareTypedIRRecursiveCallables(p,b)
            *producer=saved
            if ordinary!=nil||admitted||bad==nil||verifyTypedIR(p)!=nil||!r.returnConvert(first,*conversion,a,z){t.Fatal("ordinary-valid copied target/specialization or inverse",ordinary,bad)}
        }
        // The actual checker metadata is separately authenticated: copying
        // another real instance of the same origin cannot retarget this
        // source's checked explicit type operand.
        src:=p.SourcePackage(first.Package)
        var ident,alternate *ast.Ident
        ast.Inspect(first.Body,func(n ast.Node)bool{
            if x,ok:=n.(*ast.IndexExpr);ok{ident,_=ast.Unparen(x.X).(*ast.Ident)}
            return true
        })
        for _,f:=range p.Functions{
            if f.Decl==nil||f.Decl.Name.Name!="beginParen"{continue}
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if x,ok:=n.(*ast.IndexExpr);ok{alternate,_=ast.Unparen(x.X).(*ast.Ident)}
                return true
            })
        }
        savedInstance,found:=src.Info.Instances[ident];wrongInstance,otherFound:=src.Info.Instances[alternate]
        if ident==nil||alternate==nil||!found||!otherFound||savedInstance.TypeArgs.Len()!=1||wrongInstance.TypeArgs.Len()!=1||
            types.Identical(savedInstance.TypeArgs.At(0),wrongInstance.TypeArgs.At(0)){t.Fatal("actual distinct checker instance metadata")}
        src.Info.Instances[ident]=wrongInstance
        wrong:=r.returnConvert(first,*conversion,a,z)
        src.Info.Instances[ident]=savedInstance
        if wrong||!r.returnConvert(first,*conversion,a,z)||verifyTypedIR(p)!=nil{t.Fatal("copied checker type argument receipt or inverse")}
        if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual equivalent source emission",err)}
        p.Compiler.typedIRReadableLocals=true
        _,bad:=prepareTypedIRRecursiveCallables(p,b)
        p.Compiler.typedIRReadableLocals=false
        if bad==nil{t.Fatal("readable recursive profile unexpectedly broadened")}
    })}
}

func TestTypedIRRecursiveCallableRuntimeIndexReturnRefusal(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
type state func() state
func next() state{return nil}
func bad() state{refs:=[1]func() state{next};return refs[0]}
func main(){bad()}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal("actual ordinary runtime-index lower",err)}
    b:=q.familyBindings
    members,err:=typedIRRecursiveCallableMembers(p)
    if err!=nil||len(members)!=1{t.Fatal("actual adjacent nominal member census",err)}
    r:=&typedIRRecursiveCallablePlan{program:p,bindings:b,members:members}
    checked:=0
    for _,f:=range p.Functions{
        if f.Decl==nil||f.Decl.Name.Name!="bad"{continue}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRConvert||len(i.Inputs)!=1||len(i.Results)!=1{continue}
            a,z:=typedIRRecursiveCallableType(p,f.Values[i.Inputs[0]].Type),typedIRRecursiveCallableType(p,f.Values[i.Results[0]].Type)
            if _,ok:=members[i.Type];!ok{continue}
            if r.returnConvert(f,i,a,z){t.Fatal("runtime container index borrowed generic direct function context")}
            checked++
        }}
    }
    if checked!=1||verifyTypedIR(p)!=nil{t.Fatal("actual exact runtime-index contextual conversion control")}
    if plan,e:=prepareTypedIRRecursiveCallables(p,b);e==nil||plan!=nil{t.Fatal("unproved aggregate/direct return admitted")}
}

func TestTypedIRRecursiveCallableEquivalentFormsProductionParity(t *testing.T){
    for _,tc:=range []struct{name,source string}{
        {"equivalent",typedIRRecursiveCallableEquivalentFormsSource},
        {"canonical",typedIRRecursiveCallableEquivalentCanonicalSource()},
    }{t.Run(tc.name,func(t *testing.T){
        typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/recursivecallableforms",func(*testing.T)string{return tc.source},"",typedIRRecursiveCallableEquivalentFormsExpected)
    })}
}

const typedIRRecursiveCallableInferredReturnSource=`package main
type state func(int) state
func next[T any](v T) state{return nil}
func inferred() state{return next}
func explicit() state{return next[int]}
func main(){
 a:=inferred()
 b:=explicit()
 println(a(7)==nil,b(8)==nil,next[string]("other")==nil)
}
`
const typedIRRecursiveCallableInferredReturnExpected="true true true\n"

func TestTypedIRRecursiveCallableInferredReturnIdentity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRRecursiveCallableInferredReturnSource)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings
    r,err:=prepareTypedIRRecursiveCallables(p,b)
    if err!=nil||r==nil||len(r.members)!=1{t.Fatal("actual inferred contextual recursive return",err)}
    var frame *IRFunction
    var convert *IRInstr
    var ident,other *ast.Ident
    for _,f:=range p.Functions{
        if f.Decl==nil{continue}
        switch f.Decl.Name.Name{
        case "inferred":
            frame=f
            ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
            if !ok||len(ret.Results)!=1{t.Fatal("actual bare return")}
            ident,_=ret.Results[0].(*ast.Ident)
            for _,block:=range f.Blocks[1:]{for j:=range f.Blocks[block.ID].Instrs{
                i:=&f.Blocks[block.ID].Instrs[j]
                if i.Op==IRConvert&&r.related[i.Type]{if convert!=nil{t.Fatal("ambiguous inferred conversion")};convert=i}
            }}
        case "main":
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if x,ok:=n.(*ast.IndexExpr);ok{
                    if id,ok:=x.X.(*ast.Ident);ok&&id.Name=="next"{other=id}
                }
                return true
            })
        }
    }
    if frame==nil||convert==nil||ident==nil||other==nil||len(convert.Inputs)!=1||len(convert.Results)!=1{t.Fatal("actual checked inferred operand roster")}
    src:=p.SourcePackage(frame.Package)
    saved,yes:=src.Info.Instances[ident];wrong,otherYes:=src.Info.Instances[other]
    if !yes||!otherYes||saved.TypeArgs.Len()!=1||wrong.TypeArgs.Len()!=1||
        !types.Identical(saved.TypeArgs.At(0),types.Typ[types.Int])||!types.Identical(wrong.TypeArgs.At(0),types.Typ[types.String]){
        t.Fatal("actual contextual inference and independent explicit checker instance")
    }
    a,z:=typedIRRecursiveCallableType(p,frame.Values[convert.Inputs[0]].Type),typedIRRecursiveCallableType(p,frame.Values[convert.Results[0]].Type)
    if !r.returnConvert(frame,*convert,a,z)||!r.convert(frame,*convert){t.Fatal("actual inferred return proof")}
    src.Info.Instances[ident]=wrong
    copyAccepted:=r.returnConvert(frame,*convert,a,z)
    src.Info.Instances[ident]=saved
    if copyAccepted||!r.returnConvert(frame,*convert,a,z){t.Fatal("copied inferred checker metadata or restore")}
    delete(src.Info.Instances,ident)
    missingAccepted:=r.returnConvert(frame,*convert,a,z)
    src.Info.Instances[ident]=saved
    if missingAccepted||!r.returnConvert(frame,*convert,a,z)||verifyTypedIR(p)!=nil{t.Fatal("deleted inferred checker metadata or restore")}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual inferred source emission",err)}
    p.Compiler.typedIRReadableLocals=true
    _,bad:=prepareTypedIRRecursiveCallables(p,b)
    p.Compiler.typedIRReadableLocals=false
    if bad==nil{t.Fatal("readable recursive profile unexpectedly broadened")}
}

func TestTypedIRRecursiveCallableInferredReturnProductionParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/recursivecallableinferred",func(*testing.T)string{return typedIRRecursiveCallableInferredReturnSource},"",typedIRRecursiveCallableInferredReturnExpected)
}
