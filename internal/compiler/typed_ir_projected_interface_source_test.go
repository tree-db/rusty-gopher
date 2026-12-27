package compiler

import (
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// New ordinary source fixture, distinct from the diagnostic. Its two
// factory alternatives preserve nominal identity and two same-typed
// formals in different source field orders. No native/hand lifecycle.
func TestTypedIRProjectedInterfaceSourceReceipt(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type Status int
func (Status) Error() string {return "inactive"}
type View interface { Value() int }
type Full interface { View; Extra() int }
type Machine struct { serial int; reverse bool }
type Forward struct { parent *Machine; x,y int; flag bool }
type Reverse struct { y int; parent *Machine; x int; flag bool }
func (x *Forward) Value() int {return x.parent.serial + 2*x.x + x.y}
func (x *Forward) Extra() int {return x.y}
func (x *Reverse) Value() int {return x.parent.serial - 2*x.x - x.y}
func (x *Reverse) Extra() int {return x.x}
func (m *Machine) Build(x,y int,flag bool) Full {
    if m.reverse {return &Reverse{y:y,parent:m,x:x,flag:flag}}
    return &Forward{parent:m,x:x,y:y,flag:flag}
}
type Gate struct { stopped bool; machine *Machine }
func NewGate(serial int,reverse bool) *Gate {return &Gate{machine:&Machine{serial:serial,reverse:reverse}}}
func (g *Gate) Open(x,y int,flag bool)(View,error){
    if g==nil||g.stopped {return nil,Status(7)}
    return g.machine.Build(x,y,flag),nil
}
func main(){
    a,b:=NewGate(20,false),NewGate(40,true)
    first,e:=a.Open(3,4,true)
    var distractor View
    *(&distractor)=nil
    println(first!=nil,e==nil,first.Value())
    first.Value()
    second,e:=b.Open(5,6,false)
    println(second!=nil,e==nil,second.Value())
    a.stopped=true
    first,e=a.Open(7,8,true)
    println(first==nil,e!=nil)
    var absent *Gate
    second,e=absent.Open(9,10,false)
    println(second==nil,e!=nil)
}
`
    p,q,spec:=typedIRProjectedInterfaceSourceFixture(t,root,source)
    forward,reverse:=spec.Selected,spec.Alternate
    receipt,e:=typedIRProjectedInterfaceSourceFor(p,q,spec)
    if e!=nil||receipt==nil||receipt.program!=p||receipt.planner!=q||
        !receipt.NeedsIndependentOwnerAndClassAdmission||receipt.WrapperDeclaration==""||
        receipt.LowerDeclaration==""||receipt.ConstructorDeclaration==""||receipt.WrapperSHA==""||receipt.LowerSHA==""||receipt.ConstructorSHA==""||
        len(receipt.ProjectionSites)!=2{t.Fatal("actual neutral source-only receipt",e,receipt)}
    if receipt.Selected.Concrete!=forward||receipt.Alternate.Concrete!=reverse||
        receipt.Selected.Block==receipt.Alternate.Block||receipt.Selected.Box==receipt.Alternate.Box||
        receipt.GuardReturn==receipt.DelegatedReturn||len(receipt.Selected.AdapterSymbols)!=1||len(receipt.Alternate.AdapterSymbols)!=1{
        t.Fatal("actual distinct candidate identities/guard/adapter evidence",receipt)
    }
    fr,rr:=forward.Underlying().(*types.Struct),reverse.Underlying().(*types.Struct)
    if receipt.Selected.ParentField!=fr.Field(0)||receipt.Alternate.ParentField!=rr.Field(1)||
        len(receipt.Selected.FormalFields)!=3||len(receipt.Alternate.FormalFields)!=3||
        receipt.Selected.FormalFields[0]!=fr.Field(1)||receipt.Selected.FormalFields[1]!=fr.Field(2)||
        receipt.Alternate.FormalFields[0]!=rr.Field(2)||receipt.Alternate.FormalFields[1]!=rr.Field(0)||
        receipt.Selected.FormalFields[2]!=fr.Field(3)||receipt.Alternate.FormalFields[2]!=rr.Field(3){
        t.Fatal("actual original owner and distinct keyed formal mapping",receipt)
    }
    if v:=receipt.Selected.AdapterSymbols;len(v)!=1{t.Fatal("actual selected method adapter")}
    for key,firstSymbol:=range receipt.Selected.AdapterSymbols{
        secondSymbol:=receipt.Alternate.AdapterSymbols[key]
        if firstSymbol==0||secondSymbol==0||firstSymbol==secondSymbol{t.Fatal("actual shared method key and distinct concrete symbols",key)}
    }
    wrong:=spec;wrong.ErrorValue=constant.MakeInt64(8)
    if r,e:=typedIRProjectedInterfaceSourceFor(p,q,wrong);r!=nil||e==nil||!strings.Contains(e.Error(),"source error sentinel"){
        t.Fatal("different selected checked sentinel must not certify",r,e)
    }
    b:=q.familyBindings
    lower:=p.Function(b.functions[b.Graph.byOrigin[spec.Factory][0]])
    parent:=p.Function(b.functions[b.Graph.byOrigin[spec.Wrapper][0]])
    if lower==nil||parent==nil{t.Fatal("actual neutral method frames")}
    checkMutation:=func(label,want string,mutate func()func()){
        t.Helper()
        undo:=mutate()
        defer undo()
        if e:=verifyTypedIR(p);e!=nil{t.Fatal(label,"mutation must remain valid ordinary IR",e)}
        if r,e:=typedIRProjectedInterfaceSourceFor(p,q,spec);r!=nil||e==nil||!strings.Contains(e.Error(),want){
            t.Fatal(label,"actual structurally valid mutation must fail selected proof",r,e)
        }
    }
    checkMutation("opposite alternative branch","alternative",func()func(){
        term:=&lower.Blocks[lower.Entry].Term
        term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
        return func(){term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]}
    })
    checkMutation("swap original formals","constructor operand",func()func(){
        for at:=range lower.Blocks[receipt.Selected.Block].Instrs{
            op:=&lower.Blocks[receipt.Selected.Block].Instrs[at]
            if op.Op==IRComposite&&len(op.Inputs)==4{
                op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]
                return func(){op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]}
            }
        }
        t.Fatal("actual selected constructor");return func(){}
    })
    checkMutation("different guard sentinel","concrete error value",func()func(){
        for at:=range parent.Blocks[receipt.GuardReturn].Instrs{
            op:=&parent.Blocks[receipt.GuardReturn].Instrs[at]
            if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.Int{
                saved:=op.Constant;op.Constant=constant.MakeInt64(8)
                return func(){op.Constant=saved}
            }
        }
        t.Fatal("actual selected guard sentinel");return func(){}
    })
    // Redirect only the actual compiler OR temporary declaration
    // and place symbols to the real same-typed forwarded bool formal.
    // The generic verifier accepts frame-owned symbols; the semantic
    // receipt must refuse modifying the source formal before sampling.
    if len(parent.Params)!=3||!types.Identical(p.Symbols[parent.Params[2]].Object.Type(),types.Typ[types.Bool]){
        t.Fatal("actual forwarded bool formal")
    }
    checkMutation("source formal substituted for OR temporary","fresh generated OR temporary",func()func(){
        var decl *IRInstr
        for at:=range parent.Blocks[parent.Entry].Instrs{
            op:=&parent.Blocks[parent.Entry].Instrs[at]
            if op.Op==IRDeclare&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==nil{
                if decl!=nil{t.Fatal("actual unique OR generated temp declaration")}
                decl=op
            }
        }
        if decl==nil{t.Fatal("actual OR generated local")}
        saved:=decl.Symbol
        var slots []IRPlaceID
        for i:=range parent.Places{
            place:=&parent.Places[i]
            if place.Kind==IRPlaceSymbol&&place.Symbol==saved{slots=append(slots,place.ID);place.Symbol=parent.Params[2]}
        }
        if len(slots)==0{t.Fatal("actual OR temp places")}
        decl.Symbol=parent.Params[2]
        return func(){decl.Symbol=saved;for _,id:=range slots{parent.Places[id].Symbol=saved}}
    })
    checkMutation("OR initialization storage zero","pure OR temporary zero",func()func(){
        for at:=range parent.Blocks[parent.Entry].Instrs{
            op:=&parent.Blocks[parent.Entry].Instrs[at]
            if op.Op==IRZero&&len(op.Results)==1&&types.Identical(p.Types[parent.Values[op.Results[0]].Type].Go,types.Typ[types.Bool]){
                saved:=op.Symbol;op.Symbol=parent.Params[2]
                return func(){op.Symbol=saved}
            }
        }
        t.Fatal("actual OR boolean value-only zero")
        return func(){}
    })
    // Actual renderer targets are separate from the result table:
    // mutate each instruction Type without changing its SSA result.
    targetType:=func(wantType types.Type)IRTypeID{
        for _,row:=range p.Types{if row.ID!=0&&row.Go!=nil&&types.Identical(row.Go,wantType){return row.ID}}
        t.Fatal("existing actual type row",wantType);return 0
    }
    valueProducer:=func(f *IRFunction,v IRValueID)*IRInstr{
        var found *IRInstr
        for bi:=range f.Blocks{for at:=range f.Blocks[bi].Instrs{
            op:=&f.Blocks[bi].Instrs[at]
            for _,out:=range op.Results{if out==v{
                if found!=nil{t.Fatal("actual unique value producer",v)}
                found=op
            }}
        }}
        if found==nil{t.Fatal("actual producer missing",v)}
        return found
    }
    publicType:=targetType(spec.Wrapper.Type().(*types.Signature).Results().At(0).Type())
    wideType:=targetType(spec.Factory.Type().(*types.Signature).Results().At(0).Type())
    errorType:=targetType(types.Universe.Lookup("error").Type())
    failureTerm,successTerm:=parent.Blocks[receipt.GuardReturn].Term,parent.Blocks[receipt.DelegatedReturn].Term
    for _,row:=range []struct{label,want string;f *IRFunction;v IRValueID;wrong IRTypeID}{
        {"guard error box target","error box instruction target",parent,failureTerm.Inputs[1],publicType},
        {"success public box target","public box instruction target",parent,successTerm.Inputs[0],wideType},
        {"selected wide box target","wide box instruction target",lower,receipt.Selected.Box,publicType},
        {"alternate wide box target","wide box instruction target",lower,receipt.Alternate.Box,errorType},
    }{
        checkMutation(row.label,row.want,func()func(){
            op:=valueProducer(row.f,row.v)
            if op.Op!=IRBox||op.Type==row.wrong{t.Fatal("actual box target to mutate",op)}
            saved:=op.Type;op.Type=row.wrong
            return func(){op.Type=saved}
        })
    }
    for _,alt:=range []typedIRProjectedInterfaceAlternative{receipt.Selected,receipt.Alternate}{
        checkMutation("candidate pointer allocation type","concrete pointer allocation instruction type",func()func(){
            box:=valueProducer(lower,alt.Box)
            ctor:=valueProducer(lower,box.Inputs[0])
            wrong:=targetType(alt.Concrete)
            if ctor.Op!=IRComposite||ctor.Type==wrong{t.Fatal("actual pointer allocation instruction")}
            saved:=ctor.Type;ctor.Type=wrong
            return func(){ctor.Type=saved}
        })
    }
    for _,row:=range []struct{label,want string;v IRValueID}{
        {"guard zero storage destination","pure public return zero",failureTerm.Inputs[0]},
        {"success zero storage destination","pure nil error return zero",successTerm.Inputs[1]},
    }{
        checkMutation(row.label,row.want,func()func(){
            op:=valueProducer(parent,row.v)
            if op.Op!=IRZero||op.Symbol!=0{t.Fatal("actual pure return zero")}
            op.Symbol=parent.Params[2]
            return func(){op.Symbol=0}
        })
    }
    // An unrelated address/indirect write exists between the original
    // wrapper store and the first consumer. Redirect that existing
    // actual pointer sample to the same-typed first-result local:
    // ordinary structural verification still succeeds but the source
    // receipt must refuse the possible local clobber.
    mainFrame:=p.Function(p.Entry)
    if mainFrame==nil{t.Fatal("actual ordinary caller frame")}
    var firstSymbol,distractorSymbol IRSymbolID
    for _,id:=range mainFrame.Locals{
        obj,ok:=p.Symbols[id].Object.(*types.Var)
        if !ok{continue}
        switch obj.Name(){case "first":firstSymbol=id;case "distractor":distractorSymbol=id}
    }
    if firstSymbol==0||distractorSymbol==0||firstSymbol==distractorSymbol||
        !types.Identical(p.Symbols[firstSymbol].Object.Type(),p.Symbols[distractorSymbol].Object.Type()){
        t.Fatal("actual distinct same-typed checked source locals")
    }
    var firstPlace IRPlaceID
    for _,place:=range mainFrame.Places[1:]{if place.Kind==IRPlaceSymbol&&place.Symbol==firstSymbol{
        firstPlace=place.ID;break
    }}
    if firstPlace==0{t.Fatal("actual first caller result slot")}
    var address *IRInstr
    var addressBlock IRBlockID
    var addressAt int
    for bi:=range mainFrame.Blocks{
        bb:=&mainFrame.Blocks[bi]
        for at:=range bb.Instrs{
            op:=&bb.Instrs[at]
            if op.Op==IRAddress&&len(op.Places)==1&&len(op.Results)==1{
                place:=mainFrame.Places[op.Places[0]]
                if place.Kind==IRPlaceSymbol&&place.Symbol==distractorSymbol{
                    if address!=nil{t.Fatal("duplicate actual unrelated address sample")}
                    address,addressBlock,addressAt=op,bb.ID,at
                }
            }
        }
    }
    if address==nil{t.Fatal("actual unrelated pointer sample")}
    var indirectStore *IRInstr
    for at:=addressAt+1;at<len(mainFrame.Blocks[addressBlock].Instrs);at++{
        op:=&mainFrame.Blocks[addressBlock].Instrs[at]
        if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1{
            place:=mainFrame.Places[op.Places[0]]
            if place.Kind==IRPlaceDeref&&place.Base==address.Results[0]{
                if indirectStore!=nil{t.Fatal("duplicate actual unrelated indirect store")}
                indirectStore=op
            }
        }
    }
    if indirectStore==nil{t.Fatal("actual unrelated pointer write")}
    checkMutation("redirect intervening pointer write","IR address-taken caller local",func()func(){
        saved:=address.Places[0];address.Places[0]=firstPlace
        return func(){address.Places[0]=saved}
    })
    checkMutation("add caller result to intervening multi-store","multi-destination",func()func(){
        places,inputs:=indirectStore.Places,indirectStore.Inputs
        indirectStore.Places=append(append([]IRPlaceID(nil),places...),firstPlace)
        indirectStore.Inputs=append(append([]IRValueID(nil),inputs...),inputs[0])
        return func(){indirectStore.Places=places;indirectStore.Inputs=inputs}
    })
    checkMutation("symbol-form zero clobbers caller result","unaccounted symbol-based caller local operation",func()func(){
        bb:=&mainFrame.Blocks[addressBlock]
        saved:=bb.Instrs
        zero:=IRInstr{Op:IRZero,Symbol:firstSymbol,Type:p.Symbols[firstSymbol].Type,Span:address.Span}
        next:=append(append([]IRInstr(nil),saved[:addressAt]...),zero)
        bb.Instrs=append(next,saved[addressAt:]...)
        return func(){bb.Instrs=saved}
    })
    checkMutation("retarget one checked standalone consumer to distractor","tracked source consumer receiver differs",func()func(){
        var span IRSpan
        ast.Inspect(mainFrame.Body,func(n ast.Node)bool{
            stmt,ok:=n.(*ast.ExprStmt);if !ok{return true}
            call,ok:=ast.Unparen(stmt.X).(*ast.CallExpr);if !ok{return true}
            selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
            base,ok:=ast.Unparen(selector.X).(*ast.Ident)
            if ok&&base.Name=="first"&&selector.Sel.Name=="Value"{
                if span.File!=0{t.Fatal("duplicate actual standalone source call")}
                span=p.SpanNode(call)
            }
            return true
        })
        if span.File==0{t.Fatal("actual standalone source call")}
        var sample *IRInstr
        for bi:=range mainFrame.Blocks{for j:=range mainFrame.Blocks[bi].Instrs{
            call:=&mainFrame.Blocks[bi].Instrs[j]
            if call.Op!=IRCallInterface||call.Span!=span||len(call.Inputs)==0{continue}
            for bj:=range mainFrame.Blocks{for at:=range mainFrame.Blocks[bj].Instrs{
                op:=&mainFrame.Blocks[bj].Instrs[at]
                if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==call.Inputs[0]{
                    if sample!=nil{t.Fatal("duplicate actual standalone receiver producer")}
                    sample=op
                }
            }}
        }}
        if sample==nil||len(sample.Places)!=1||mainFrame.Places[sample.Places[0]].Symbol!=firstSymbol{
            t.Fatal("actual checked tracked receiver")
        }
        saved:=sample.Places[0];sample.Places[0]=address.Places[0]
        return func(){sample.Places[0]=saved}
    })
    checkMutation("extra actual public method argument","public method consumer argument and result arity",func()func(){
        var scalar IRValueID
        for bi:=range mainFrame.Blocks{
            bb:=&mainFrame.Blocks[bi]
            for at:=range bb.Instrs{
                op:=&bb.Instrs[at]
                if op.Op==IRConst&&len(op.Results)==1&&types.Identical(p.Types[mainFrame.Values[op.Results[0]].Type].Go,types.Typ[types.Int]){
                    scalar=op.Results[0]
                }
                if op.Op==IRCallInterface&&scalar!=0{
                    saved:=op.Inputs
                    op.Inputs=append(append([]IRValueID(nil),saved...),scalar)
                    return func(){op.Inputs=saved}
                }
            }
            scalar=0
        }
        t.Fatal("actual same-block integer and public method call")
        return func(){}
    })
    // The original verified source receipt is reconstructed after each
    // mutation has been restored. No retained acceptance token survives.
    if r,e:=typedIRProjectedInterfaceSourceFor(p,q,spec);e!=nil||r==nil||r.Selected.Box!=receipt.Selected.Box{
        t.Fatal("actual restored ordinary source-only proof",e,r)
    }
    // The actual checked source family is retained; only client escape
    // and structural entry reachability differ in these independent
    // ordinary source/IR controls.
    prefix:=source[:strings.Index(source,"func main(){")]
    original:=source[strings.Index(source,"func main(){"):]
    tail:=`a:=NewGate(20,false); first,e:=a.Open(3,4,true); println(first!=nil,e==nil,first.Value())`
    for _,control:=range []struct{name,source,want string}{
        {"detached helper",prefix+"func hidden(){"+tail+"}\nfunc main(){return;hidden()}","entry reachable"},
        {"dead entry tail",prefix+"func main(){return;"+tail+"}","entry reachable"},
        {"retained method",prefix+strings.Replace(original,"    first.Value()","    first.Value(); saved := first.Value; println(saved())",1),"method values and expressions"},
        {"method expression",prefix+strings.Replace(original,"    first.Value()","    first.Value(); println(View.Value(first))",1),"method values and expressions"},
        {"recipient alias",prefix+strings.Replace(original,"    first.Value()","    first.Value(); copied := first; println(copied.Value())",1),"recipient beyond nil or direct public method"},
        {"synthetic package initializer",prefix+"var startupView,startupErr=NewGate(20,false).Open(3,4,true)\n"+original,"entry reachable"},
        {"demanded dynamic wrapper route",prefix+"type Opener interface {Open(int,int,bool)(View,error)}\nvar escapedView View\n"+
            strings.Replace(original,"    first.Value()","    first.Value(); var route Opener=a; escapedView,e=route.Open(3,4,true);println(escapedView!=nil,e==nil)",1),"demanded dynamic wrapper adapter"},
    }{
        t.Run(control.name,func(t *testing.T){
            p,q,spec:=typedIRProjectedInterfaceSourceFixture(t,t.TempDir(),control.source)
            if r,e:=typedIRProjectedInterfaceSourceFor(p,q,spec);r!=nil||e==nil||!strings.Contains(e.Error(),control.want){
                t.Fatal("actual unsupported checked caller custody",control.name,r,e)
            }
        })
    }

}

func typedIRProjectedInterfaceSourceFixture(t *testing.T,root,source string)(*IRProgram,*typedIRInterfacePlanner,typedIRProjectedInterfaceSourceSpec){
    t.Helper()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/projectedinterfacereceipt\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil{t.Fatal("actual neutral projected source",e)}
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil{t.Fatal("actual neutral ordinary graph fixed point",e)}
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Type==nil{t.Fatal("actual original source package")}
    named:=func(name string)*types.Named{
        obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok{t.Fatal("actual checked source type",name)}
        n,ok:=obj.Type().(*types.Named)
        if !ok{t.Fatal("actual checked source nominal",name)}
        return n
    }
    method:=func(n *types.Named,name string)*types.Func{
        s:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,name)
        if s==nil{t.Fatal("actual checked method",name)}
        return s.Obj().(*types.Func)
    }
    gate,machine,forward,reverse,status:=named("Gate"),named("Machine"),named("Forward"),named("Reverse"),named("Status")
    gr,mr:=gate.Underlying().(*types.Struct),machine.Underlying().(*types.Struct)
    constructor,ok:=pkg.Type.Scope().Lookup("NewGate").(*types.Func)
    if !ok{t.Fatal("actual original owner constructor")}
    spec:=typedIRProjectedInterfaceSourceSpec{Wrapper:method(gate,"Open"),Factory:method(machine,"Build"),
        Constructor:constructor,Projection:gr.Field(1),Closed:gr.Field(0),AlternateFlag:mr.Field(1),
        Selected:forward,Alternate:reverse,ErrorType:status,ErrorValue:constant.MakeInt64(7)}
    return p,q,spec
}
