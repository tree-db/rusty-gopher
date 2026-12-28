package compiler

import(
    "bytes"
    "go/ast"
    "go/constant"
    "go/token"
    "strings"
    "testing"
)

// Distinct fresh direct result-producing formatting, not an application
// source exception. Sprintln returns the complete newline-terminated raw
// bytes and never writes them until the explicit Print below. The
// existing scalar Sprint path remains separately constrained.
const typedIRSprintlnFreshSource=`package main
import "fmt"
type Badge struct{Label string;Code int}
func(b Badge)String()string{return fmt.Sprintf("%s=%d",b.Label,b.Code)}
type Parcel struct{Left,Right string;Code int}
func(p Parcel)String()string{return fmt.Sprintf("%s/%s=%d",p.Left,p.Right,p.Code)}
type Message string
func(m Message)Error()string{return string(m)}
func(m Message)String()string{return "wrong"}
var sequence int
func sample(n int,s string)string{sequence=sequence*10+n;return s}
func join(x,y string)string{return x+y}
func alternate(x,y string)string{return y+x}
func main(){
 println("empty",fmt.Sprintln()=="\n")
 println("spaces",fmt.Sprintln("left","right")=="left right\n")
 left,right:="varA","varB"
 println("vars",fmt.Sprintln(left,right)=="varA varB\n")
 a,b:=9,4
 println("computed",fmt.Sprintln(join(left,right),a-b)=="varAvarB 5\n")
 println("alternate",alternate(left,right)=="varBvarA")
 textA,textB:="abc","\xffa"
 println("lengths",fmt.Sprintln(len(textA),len(textB))=="3 2\n")
 println("record",fmt.Sprintln(Parcel{Code:8,Right:"right",Left:"left"})=="left/right=8\n")
 println("scalar",fmt.Sprintln("x",2,true,"","q")=="x 2 true  q\n")
 println("nil",fmt.Sprintln(nil)=="<nil>\n",fmt.Sprintln((nil))=="<nil>\n")
 fmt.Print(fmt.Sprintln(Badge{"a",3},Message("error"),"raw\xff"))
 got:=fmt.Sprintln(sample(1,"a"),sample(2,"b"))
 println("sampled",got=="a b\n",sequence)
 fmt.Sprintln(sample(3,"discard"),sample(4,"unused"))
 println("order",sequence)
 println("sprint",fmt.Sprint("left","right")=="leftright")
}
`
func TestTypedIRDirectSprintlnFreshNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-fresh",func(*testing.T)string{return typedIRSprintlnFreshSource},
        "a=3 error raw\xff\n","empty true\nspaces true\nvars true\ncomputed true\nalternate true\nlengths true\nrecord true\nscalar true\nnil true true\nsampled true 12\norder 1234\nsprint true\n")
}

func TestTypedIRDirectSprintlnExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRSprintlnFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked direct Sprintln source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    var selectedBlock IRBlockID
    selectedRow,variableRow,computedRow,lenRow,recordRow:=-1,-1,-1,-1,-1
    var variableBlock,computedBlock,lenBlock,recordBlock IRBlockID
    var alternateCall IRInstr
    var selectedPlan *typedIRStdCallPlan
    var sprint IRInstr
    count,discarded:=0,0
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Op!=IRCall{continue}
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Name=="alternate"{alternateCall=i}
            plan,e:=q.standardInterfaceCall(i.Symbol)
            if e!=nil{t.Fatal(e)}
            if plan==nil{continue}
            switch plan.kind{
            case typedIRStdSprint:sprint=i
            case typedIRStdSprintln:
                count++;if len(i.Results)==0{discarded++}
                call:=q.directStringPrintSite(f,i,nil,"Sprintln",false)
                if call==nil||q.proveNativeFmtDomain(f,i,plan)!=nil{t.Fatal("different actual direct source/pack receipt")}
                if len(call.Args)==1{if literal,ok:=ast.Unparen(call.Args[0]).(*ast.CompositeLit);ok{if id,yes:=ast.Unparen(literal.Type).(*ast.Ident);yes&&id.Name=="Parcel"{recordBlock,recordRow=block.ID,j}}}
                if len(call.Args)==2{
                    lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
                    if ok&&lit.Value=="\"left\""{selectedBlock,selectedRow,selectedPlan=block.ID,j,plan}
                    ident,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
                    if ok&&ident.Name=="left"{variableBlock,variableRow=block.ID,j}
                    nested,ok:=ast.Unparen(call.Args[0]).(*ast.CallExpr)
                    if ok{if id,yes:=ast.Unparen(nested.Fun).(*ast.Ident);yes{switch id.Name{case "join":computedBlock,computedRow=block.ID,j;case "len":lenBlock,lenRow=block.ID,j}}}
                }
            }
        }
    }
    if count!=12||discarded!=1||selectedBlock==0||selectedRow<0||variableBlock==0||variableRow<0||computedBlock==0||computedRow<0||lenBlock==0||lenRow<0||recordBlock==0||recordRow<0||selectedPlan==nil||sprint.Symbol==0||alternateCall.Symbol==0{
        t.Fatal("different exact direct Sprintln/Sprint source roster",count,discarded)
    }
    block:=&f.Blocks[selectedBlock];original:=block.Instrs[selectedRow]
    refuse:=func(reason string,restore func(),check func()error){
        t.Helper()
        ordinary:=verifyTypedIR(p);e:=check()
        restore()
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||q.proveNativeFmtDomain(f,block.Instrs[selectedRow],selectedPlan)!=nil{
            t.Fatal(reason,ordinary,e)
        }
    }
    copied:=typedIRRecoverCopiedInstruction(original)
    copied.Symbol,copied.Instance,copied.Type=sprint.Symbol,sprint.Instance,sprint.Type
    block.Instrs[selectedRow]=copied
    refuse("ordinary-valid copied same-signature Sprint borrowed Sprintln source",func(){block.Instrs[selectedRow]=original},func()error{
        plan,e:=q.standardInterfaceCall(copied.Symbol);if e!=nil{return e}
        if plan==nil||plan.kind!=typedIRStdSprint{t.Fatal("missing actual adjacent Sprint adapter")}
        return q.proveNativeFmtDomain(f,copied,plan)
    })
    at:=func(id IRValueID)int{
        for j,op:=range block.Instrs{for _,v:=range op.Results{if v==id{return j}}}
        return -1
    }
    packRow:=at(original.Inputs[0])
    if packRow<0{t.Fatal("missing actual private pack")}
    pack:=block.Instrs[packRow]
    if pack.Op!=IRComposite||len(pack.Inputs)!=2{t.Fatal("different actual private two-value pack")}
    leftBox,rightBox:=at(pack.Inputs[0]),at(pack.Inputs[1])
    if leftBox<0||rightBox<=leftBox||block.Instrs[leftBox].Op!=IRBox||block.Instrs[rightBox].Op!=IRBox{t.Fatal("different exact box order")}
    left,right:=at(block.Instrs[leftBox].Inputs[0]),at(block.Instrs[rightBox].Inputs[0])
    if left<0||right<=left||right>=leftBox||block.Instrs[left].Op!=IRConst||block.Instrs[right].Op!=IRConst{t.Fatal("different exact source sample order")}
    check:=func()error{return q.proveNativeFmtDomain(f,block.Instrs[selectedRow],selectedPlan)}
    reordered:=typedIRRecoverCopiedInstruction(pack)
    reordered.Inputs[0],reordered.Inputs[1]=reordered.Inputs[1],reordered.Inputs[0]
    block.Instrs[packRow]=reordered
    refuse("ordinary-valid copied same-type boxed operand reorder",func(){block.Instrs[packRow]=pack},check)
    sourceConstant:=block.Instrs[left]
    wrongConstant:=sourceConstant;wrongConstant.Constant=constant.MakeString("other")
    block.Instrs[left]=wrongConstant
    refuse("ordinary-valid copied same-type constant source",func(){block.Instrs[left]=sourceConstant},check)
    block.Instrs[left],block.Instrs[right]=block.Instrs[right],block.Instrs[left]
    refuse("ordinary-valid copied source sample execution reorder",func(){block.Instrs[left],block.Instrs[right]=block.Instrs[right],block.Instrs[left]},check)
    vb:=&f.Blocks[variableBlock];vc:=vb.Instrs[variableRow]
    vAt:=func(id IRValueID)int{for j,op:=range vb.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
    vp:=vAt(vc.Inputs[0]);if vp<0||len(vb.Instrs[vp].Inputs)!=2{t.Fatal("missing actual variable private pack")}
    vlb,vrb:=vAt(vb.Instrs[vp].Inputs[0]),vAt(vb.Instrs[vp].Inputs[1])
    if vlb<0||vrb<0||len(vb.Instrs[vlb].Inputs)!=1||len(vb.Instrs[vrb].Inputs)!=1{t.Fatal("missing actual variable boxes")}
    vl,vr:=vAt(vb.Instrs[vlb].Inputs[0]),vAt(vb.Instrs[vrb].Inputs[0])
    if vl<0||vr<0||vb.Instrs[vl].Op!=IRLoad||vb.Instrs[vr].Op!=IRLoad||len(vb.Instrs[vl].Places)!=1||len(vb.Instrs[vr].Places)!=1{t.Fatal("missing actual variable loads")}
    // Copy the source place row while preserving its original source
    // span and physical ID; borrow only the alternate canonical slot.
    lp,rp:=vb.Instrs[vl].Places[0],vb.Instrs[vr].Places[0]
    oldPlace:=f.Places[lp];wrongPlace:=oldPlace;wrongPlace.Symbol=f.Places[rp].Symbol
    f.Places[lp]=wrongPlace
    refuse("ordinary-valid copied same-type variable slot",func(){f.Places[lp]=oldPlace},func()error{
        plan,e:=q.standardInterfaceCall(vc.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,vc,plan)
    })
    cb:=&f.Blocks[computedBlock];cc:=cb.Instrs[computedRow]
    cAt:=func(id IRValueID)int{for j,op:=range cb.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
    cp:=cAt(cc.Inputs[0]);if cp<0||len(cb.Instrs[cp].Inputs)!=2{t.Fatal("missing actual computed private pack")}
    cb0,cb1:=cAt(cb.Instrs[cp].Inputs[0]),cAt(cb.Instrs[cp].Inputs[1])
    if cb0<0||cb1<0||len(cb.Instrs[cb0].Inputs)!=1||len(cb.Instrs[cb1].Inputs)!=1{t.Fatal("missing actual computed boxes")}
    nestedRow,binaryRow:=cAt(cb.Instrs[cb0].Inputs[0]),cAt(cb.Instrs[cb1].Inputs[0])
    if nestedRow<0||binaryRow<0{t.Fatal("missing actual computed scalar producers")}
    nested,binary:=cb.Instrs[nestedRow],cb.Instrs[binaryRow]
    if nested.Op!=IRCall||len(nested.Inputs)!=2||binary.Op!=IRBinary||binary.Token!=token.SUB||len(binary.Inputs)!=2{t.Fatal("different actual nested call/arithmetic source")}
    computedCheck:=func()error{plan,e:=q.standardInterfaceCall(cc.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,cc,plan)}
    wrongNested:=typedIRRecoverCopiedInstruction(nested)
    wrongNested.Inputs[0],wrongNested.Inputs[1]=wrongNested.Inputs[1],wrongNested.Inputs[0]
    cb.Instrs[nestedRow]=wrongNested
    refuse("ordinary-valid copied nested same-type call inputs",func(){cb.Instrs[nestedRow]=nested},computedCheck)
    if computedCheck()!=nil{t.Fatal("restored nested argument proof")}
    wrongNested=typedIRRecoverCopiedInstruction(nested)
    wrongNested.Symbol,wrongNested.Instance,wrongNested.Type=alternateCall.Symbol,alternateCall.Instance,alternateCall.Type
    cb.Instrs[nestedRow]=wrongNested
    refuse("ordinary-valid copied nested same-signature call target",func(){cb.Instrs[nestedRow]=nested},computedCheck)
    if computedCheck()!=nil{t.Fatal("restored nested target proof")}
    wrongBinary:=binary;wrongBinary.Token=token.ADD;cb.Instrs[binaryRow]=wrongBinary
    refuse("ordinary-valid copied computed binary operator",func(){cb.Instrs[binaryRow]=binary},computedCheck)
    if computedCheck()!=nil{t.Fatal("restored computed operator proof")}
    // Keep every checked argument and result unchanged while moving
    // the later source sample before its earlier nested sibling.
    n0,n1:=cAt(nested.Inputs[0]),cAt(nested.Inputs[1])
    if n0<0||n1<=n0||n1>=nestedRow||cb.Instrs[n0].Op!=IRLoad||cb.Instrs[n1].Op!=IRLoad{t.Fatal("different nested checked sample geometry")}
    cb.Instrs[n0],cb.Instrs[n1]=cb.Instrs[n1],cb.Instrs[n0]
    refuse("ordinary-valid copied nested source sample chronology",func(){cb.Instrs[n0],cb.Instrs[n1]=cb.Instrs[n1],cb.Instrs[n0]},computedCheck)
    if computedCheck()!=nil{t.Fatal("restored computed chronology proof")}
    lb:=&f.Blocks[lenBlock];lc:=lb.Instrs[lenRow]
    lAt:=func(id IRValueID)int{for j,op:=range lb.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
    lengthPackRow:=lAt(lc.Inputs[0])
    if lengthPackRow<0||len(lb.Instrs[lengthPackRow].Inputs)!=2{t.Fatal("different actual runtime length pack")}
    aBox,bBox:=lAt(lb.Instrs[lengthPackRow].Inputs[0]),lAt(lb.Instrs[lengthPackRow].Inputs[1])
    if aBox<0||bBox<0||len(lb.Instrs[aBox].Inputs)!=1||len(lb.Instrs[bBox].Inputs)!=1{t.Fatal("different actual runtime length boxes")}
    aLen,bLen:=lAt(lb.Instrs[aBox].Inputs[0]),lAt(lb.Instrs[bBox].Inputs[0])
    if aLen<0||bLen<0||lb.Instrs[aLen].Op!=IRLen||lb.Instrs[bLen].Op!=IRLen||
        len(lb.Instrs[aLen].Inputs)!=1||len(lb.Instrs[bLen].Inputs)!=1{t.Fatal("different actual canonical runtime lengths")}
    aText,bText:=lAt(lb.Instrs[aLen].Inputs[0]),lAt(lb.Instrs[bLen].Inputs[0])
    if aText<0||bText<0||lb.Instrs[aText].Op!=IRLoad||lb.Instrs[bText].Op!=IRLoad||
        len(lb.Instrs[aText].Places)!=1||len(lb.Instrs[bText].Places)!=1{t.Fatal("different actual independent runtime length operands")}
    aPlace,bPlace:=lb.Instrs[aText].Places[0],lb.Instrs[bText].Places[0]
    oldText:=f.Places[aPlace];wrongText:=oldText;wrongText.Symbol=f.Places[bPlace].Symbol
    lengthCheck:=func()error{
        plan,e:=q.standardInterfaceCall(lc.Symbol);if e!=nil{return e}
        return q.proveNativeFmtDomain(f,lc,plan)
    }
    f.Places[aPlace]=wrongText
    refuse("ordinary-valid copied runtime len string slot",func(){f.Places[aPlace]=oldText},lengthCheck)
    if lengthCheck()!=nil{t.Fatal("restored actual runtime length operand refused")}
    oldLen:=lb.Instrs[aLen];wrongLen:=oldLen
    wrongLen.Op=IRConst;wrongLen.Symbol=0;wrongLen.Inputs=nil;wrongLen.Constant=constant.MakeInt64(3)
    lb.Instrs[aLen]=wrongLen
    refuse("ordinary-valid copied runtime len replaced by constant",func(){lb.Instrs[aLen]=oldLen},lengthCheck)
    if lengthCheck()!=nil{t.Fatal("restored actual runtime length producer refused")}
    rb:=&f.Blocks[recordBlock];rc:=rb.Instrs[recordRow]
    rAt:=func(id IRValueID)int{for j,op:=range rb.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
    rPack:=rAt(rc.Inputs[0])
    if rPack<0||len(rb.Instrs[rPack].Inputs)!=1{t.Fatal("different exact parcel private pack")}
    rBox:=rAt(rb.Instrs[rPack].Inputs[0])
    if rBox<0||rb.Instrs[rBox].Op!=IRBox||len(rb.Instrs[rBox].Inputs)!=1{t.Fatal("different exact parcel value box")}
    rComposite:=rAt(rb.Instrs[rBox].Inputs[0])
    if rComposite<0{t.Fatal("missing exact actual parcel constructor")}
    originalRecord:=rb.Instrs[rComposite]
    if originalRecord.Op!=IRComposite||len(originalRecord.Inputs)!=3||len(originalRecord.CompositeKeys)!=3{t.Fatal("different actual parcel source field roster")}
    for i,ordinal:=range []int{2,1,0}{if len(originalRecord.CompositeKeys[i])!=1||originalRecord.CompositeKeys[i][0]!=ordinal{t.Fatal("different actual keyed source order",i)}}
    recordCheck:=func()error{
        plan,e:=q.standardInterfaceCall(rc.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,rc,plan)
    }
    wrongRecord:=typedIRRecoverCopiedInstruction(originalRecord)
    wrongRecord.CompositeKeys=make([][]int,len(originalRecord.CompositeKeys))
    for i,key:=range originalRecord.CompositeKeys{wrongRecord.CompositeKeys[i]=append([]int(nil),key...)}
    wrongRecord.CompositeKeys[1][0],wrongRecord.CompositeKeys[2][0]=wrongRecord.CompositeKeys[2][0],wrongRecord.CompositeKeys[1][0]
    rb.Instrs[rComposite]=wrongRecord
    refuse("ordinary-valid copied same-type record field keys",func(){rb.Instrs[rComposite]=originalRecord},recordCheck)
    if recordCheck()!=nil{t.Fatal("restored actual record keys refused")}
    wrongRecord=typedIRRecoverCopiedInstruction(originalRecord)
    wrongRecord.Inputs[1],wrongRecord.Inputs[2]=wrongRecord.Inputs[2],wrongRecord.Inputs[1]
    rb.Instrs[rComposite]=wrongRecord
    refuse("ordinary-valid copied same-type record field operand order",func(){rb.Instrs[rComposite]=originalRecord},recordCheck)
    if recordCheck()!=nil{t.Fatal("restored actual record operands refused")}
    rRight,rLeft:=rAt(originalRecord.Inputs[1]),rAt(originalRecord.Inputs[2])
    if rRight<0||rLeft<0{t.Fatal("missing actual distinct sampled string fields")}
    innerConstant:=func(row int)int{
        op:=rb.Instrs[row]
        if op.Op==IRConvert&&len(op.Inputs)==1{return rAt(op.Inputs[0])}
        return row
    }
    rRight,rLeft=innerConstant(rRight),innerConstant(rLeft)
    if rRight<0||rLeft<=rRight||rb.Instrs[rRight].Op!=IRConst||rb.Instrs[rLeft].Op!=IRConst||
        rb.Instrs[rRight].Constant==nil||rb.Instrs[rLeft].Constant==nil||
        constant.StringVal(rb.Instrs[rRight].Constant)!="right"||constant.StringVal(rb.Instrs[rLeft].Constant)!="left"{t.Fatal("different exact actual source field constants")}
    originalField:=rb.Instrs[rRight];wrongField:=originalField;wrongField.Constant=constant.MakeString("other")
    rb.Instrs[rRight]=wrongField
    refuse("ordinary-valid copied same-type record field constant",func(){rb.Instrs[rRight]=originalField},recordCheck)
    if recordCheck()!=nil{t.Fatal("restored actual record field constant refused")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual direct Sprintln ordinary source emission",err)}
    emitted:=0
    for path,raw:=range p.Compiler.files{if strings.HasSuffix(path,".rs"){
        emitted+=bytes.Count(raw,[]byte("checked direct Go fmt.Sprintln domain"))
    }}
    if emitted!=count{t.Fatal("different actual direct Sprintln byte-return emitter roster",emitted,count)}
    const spread=`package main
import "fmt"
func main(){v:=[]any{"x",1};println(fmt.Sprintln(v...))}
`
    fresh:=readableStraightActualSource(t,spread);fq,_,e:=typedIRErrorsJoinPrepareOrdinary(fresh)
    if e==nil&&fq!=nil{e=emitTypedIR(fresh,fq)}
    if e==nil{t.Fatal("unproved adjacent Sprintln spread acquired direct authority")}
}

func TestTypedIRDirectSprintlnSourceDisjointEffectOrder(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
func sample()int{println("inside");return 7}
func main(){
    x:=1
    x=2
    println(fmt.Sprintln(x))
    println("before")
    println(fmt.Sprintln(sample()))
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual source-disjoint Sprintln preparation",err)}
    f:=readableStraightActualFunction(t,p,"main")
    var printSpan IRSpan
    ast.Inspect(f.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr);if !ok||len(call.Args)!=1{return true}
        name,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||name.Name!="println"{return true}
        lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
        if ok&&lit.Kind==token.STRING&&lit.Value=="\"before\""{printSpan=p.SpanNode(call)}
        return true
    })
    if printSpan.File==0{t.Fatal("missing exact source println statement")}
    var selected *IRBlock
    var variableCall,nestedCall IRInstr
    lastStore,loadRow,priorPrint,nestedRow:=-1,-1,-1,-1
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        def:=func(id IRValueID)int{for j,op:=range block.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
        for _,op:=range block.Instrs{
            if op.Op!=IRCall{continue}
            plan,e:=q.standardInterfaceCall(op.Symbol);if e!=nil{t.Fatal(e)}
            if plan==nil||plan.kind!=typedIRStdSprintln{continue}
            if len(op.Inputs)!=1{t.Fatal("different actual private source pack")}
            pr:=def(op.Inputs[0]);if pr<0||len(block.Instrs[pr].Inputs)!=1{t.Fatal("different actual single source pack")}
            br:=def(block.Instrs[pr].Inputs[0]);if br<0||len(block.Instrs[br].Inputs)!=1{t.Fatal("different actual source box")}
            sr:=def(block.Instrs[br].Inputs[0]);if sr<0{t.Fatal("missing actual scalar source sample")}
            if selected!=nil&&selected!=block{t.Fatal("different actual straight-line source block")}
            selected=block
            switch sample:=block.Instrs[sr];sample.Op{
            case IRLoad:
                if loadRow>=0||len(sample.Places)!=1{t.Fatal("different actual scalar variable sample")}
                variableCall=op;loadRow=sr
                slot:=f.Places[sample.Places[0]].Symbol
                stores:=0
                for k,other:=range block.Instrs[:sr]{
                    if other.Op==IRStore&&len(other.Places)==1&&f.Places[other.Places[0]].Symbol==slot{lastStore=k;stores++}
                }
                if stores!=2{t.Fatal("different actual source variable write roster")}
            case IRCall:
                if nestedRow>=0||len(sample.Inputs)!=0||sample.Symbol==0||p.Symbols[sample.Symbol].Name!="sample"{t.Fatal("different actual nested source call")}
                nestedCall=op;nestedRow=sr
                for k,other:=range block.Instrs[:sr]{
                    if other.Op==IRCall&&other.Symbol!=0&&p.Symbols[other.Symbol].Name=="println"&&len(other.Inputs)==1&&other.Span==printSpan{priorPrint=k}
                }
            default:t.Fatal("different actual scalar source producer",sample.Op)
            }
        }
    }
    if selected==nil||lastStore<0||loadRow<=lastStore||priorPrint<0||nestedRow<=priorPrint{t.Fatal("missing actual source-disjoint chronology rows")}
    check:=func(call IRInstr)error{plan,e:=q.standardInterfaceCall(call.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,call,plan)}
    if check(variableCall)!=nil||check(nestedCall)!=nil{t.Fatal("actual source-disjoint formatter proof refused")}
    original:=append([]IRInstr(nil),selected.Instrs...)
    refuse:=func(label string,rows []IRInstr,call IRInstr){
        t.Helper();selected.Instrs=rows
        ordinary,e:=verifyTypedIR(p),check(call)
        selected.Instrs=original
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||check(call)!=nil{t.Fatal(label,ordinary,e)}
    }
    // The second source Store can move past the exact checked Load
    // without violating ordinary SSA. The receipt must still refuse.
    moved:=append([]IRInstr(nil),original...)
    copy(moved[lastStore:loadRow],moved[lastStore+1:loadRow+1]);moved[loadRow]=original[lastStore]
    refuse("ordinary-valid copied source Store moved past its scalar Load",moved,variableCall)
    // A zero-argument call can move before the previous independent
    // println while preserving every argument and box use. This
    // changes observable behavior yet stays within ordinary SSA.
    moved=append([]IRInstr(nil),original...)
    copy(moved[priorPrint+1:nestedRow+1],moved[priorPrint:nestedRow]);moved[priorPrint]=original[nestedRow]
    refuse("ordinary-valid copied nested call moved before previous println",moved,nestedCall)
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual source-disjoint ordinary fmt emission",err)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-effect-order",func(*testing.T)string{return source},"","2\n\nbefore\ninside\n7\n\n")
}

func TestTypedIRDirectSprintlnOutsideScalarRecordProof(t *testing.T){
    // The direct proof is intentionally limited to flat bool/int/string
    // named value records. The existing default formatter already
    // handles this distinct float-containing record; it must not be
    // rejected merely because it falls outside the new proof's scope.
    const source=`package main
import "fmt"
type Reading struct{Value float64}
func main(){fmt.Print(fmt.Sprintln(Reading{1.5}));r:=Reading{1.5};fmt.Print(fmt.Sprintln(r))}
`
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-float-record",func(*testing.T)string{return source},"{1.5}\n{1.5}\n","")
}

func TestTypedIRDirectSprintlnBoundedAssignmentAndEffectReceipt(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
var table map[int]int
var global int
func readMap()int{return table[1]}
func setGlobal(){global=9}
func main(){
    x:=1
    text:=""
    x,text=2,fmt.Sprintln(x)
    println("assignment",x==2&&text=="1\n")
    table=map[int]int{1:7}
    delete(table,1)
    println("map",fmt.Sprintln(readMap())=="0\n")
    setGlobal()
    println("global",fmt.Sprintln(global)=="9\n")
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual bounded surrounding effects formatter source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    type observed struct{block *IRBlock;call IRInstr;sample,other int}
    var assignment,deleted,shared observed
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        def:=func(id IRValueID)int{for j,op:=range block.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
        for j,op:=range block.Instrs{
            if op.Op!=IRCall{continue}
            plan,e:=q.standardInterfaceCall(op.Symbol);if e!=nil{t.Fatal(e)}
            if plan==nil||plan.kind!=typedIRStdSprintln{continue}
            if len(op.Inputs)!=1{t.Fatal("different bounded effect private pack")}
            pr:=def(op.Inputs[0]);if pr<0||len(block.Instrs[pr].Inputs)!=1{t.Fatal("different exact effect source pack")}
            br:=def(block.Instrs[pr].Inputs[0]);if br<0||len(block.Instrs[br].Inputs)!=1{t.Fatal("different exact effect source box")}
            sr:=def(block.Instrs[br].Inputs[0]);if sr<0{t.Fatal("missing actual sampled argument")}
            sample:=block.Instrs[sr]
            if sample.Op==IRLoad&&len(sample.Places)==1{
                slot:=f.Places[sample.Places[0]].Symbol
                switch p.Symbols[slot].Name{
                case "x":
                    for k:=j+1;k<len(block.Instrs);k++{
                        v:=block.Instrs[k]
                        if v.Op==IRStore&&len(v.Places)==1&&f.Places[v.Places[0]].Symbol==slot{
                            assignment=observed{block,op,sr,k};break
                        }
                    }
                case "global":
                    for k:=0;k<sr;k++{v:=block.Instrs[k];if v.Op==IRCall&&v.Symbol!=0&&p.Symbols[v.Symbol].Name=="setGlobal"{shared=observed{block,op,sr,k}}}
                }
            }else if sample.Op==IRCall&&sample.Symbol!=0&&p.Symbols[sample.Symbol].Name=="readMap"{
                for k:=0;k<sr;k++{if block.Instrs[k].Op==IRDelete{deleted=observed{block,op,sr,k}}}
            }
        }
    }
    if assignment.block==nil||assignment.other<=assignment.sample||deleted.block==nil||deleted.other>=deleted.sample||
        shared.block==nil||shared.other>=shared.sample{t.Fatal("missing actual assignment/map/global observation geometry")}
    check:=func(call IRInstr)error{plan,e:=q.standardInterfaceCall(call.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,call,plan)}
    refuse:=func(label string,row observed,from,to int){
        t.Helper()
        original:=append([]IRInstr(nil),row.block.Instrs...)
        if check(row.call)!=nil||from<0||to<0||from==to||from>=len(original)||to>=len(original){t.Fatal("different actual source effect proof",label)}
        moved:=append([]IRInstr(nil),original...)
        switch {
        case from<to:copy(moved[from:to],moved[from+1:to+1])
        case from>to:copy(moved[to+1:from+1],moved[to:from])
        }
        moved[to]=original[from]
        row.block.Instrs=moved;ordinary,e:=verifyTypedIR(p),check(row.call)
        row.block.Instrs=original
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||check(row.call)!=nil{t.Fatal(label,ordinary,e)}
    }
    refuse("ordinary-valid copied enclosing assignment Store before RHS Load",assignment,assignment.other,assignment.sample)
    refuse("ordinary-valid copied delete moved after nested call",deleted,deleted.other,deleted.sample)
    refuse("ordinary-valid copied global Load moved before setter",shared,shared.sample,shared.other)
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual bounded effect formatter source emission",err)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-bounded-effects",func(*testing.T)string{return source},"","assignment true\nmap true\nglobal true\n")
}

func TestTypedIRDirectSprintlnFieldAndRemainingBoundedEffects(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Fields struct{Left,Right int}
type Payload struct{N int}
type Reading struct{V float64}
func main(){
    src:=Fields{3,9}
    alternate:=Fields{5,7}
    println("field",fmt.Sprintln(src.Left)=="3\n")
    println("record-field",fmt.Sprintln(Payload{N:src.Right})=="{9}\n")
    println("other",alternate.Left==5)
    d:=2
    println("before-div")
    println("div",fmt.Sprintln(8/d)=="4\n")
    r:=Reading{1.5}
    r=Reading{2.5}
    println("record",fmt.Sprintln(r)=="{2.5}\n")
    s:=[]int{1}
    s[0]=2
    text:=fmt.Sprintln(s)
    println("slice",text=="[2]\n")
}
`
    // This previously admitted ordinary source has direct scalar fields,
    // a flat record field expression, an ordinary float record variable
    // and shared slice backing. Every copied contradiction changes only
    // an actual same-block receipt without changing ordinary SSA validity.
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual direct field and bounded effects formatter source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    var markerSpan,sliceStoreSpan IRSpan
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.CallExpr:
            if name,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&name.Name=="println"&&len(x.Args)==1{
                if lit,ok:=ast.Unparen(x.Args[0]).(*ast.BasicLit);ok&&lit.Kind==token.STRING&&lit.Value=="\"before-div\""{markerSpan=p.SpanNode(x)}
            }
        case *ast.AssignStmt:
            if x.Tok==token.ASSIGN&&len(x.Lhs)==1{
                if index,ok:=ast.Unparen(x.Lhs[0]).(*ast.IndexExpr);ok{
                    if id,ok:=ast.Unparen(index.X).(*ast.Ident);ok&&id.Name=="s"{sliceStoreSpan=p.SpanNode(x)}
                }
            }
        }
        return true
    })
    if markerSpan.File==0||sliceStoreSpan.File==0{t.Fatal("missing exact surrounding source spans")}
    type observation struct{block *IRBlock;call IRInstr;sample,other,callRow int;field IRPlaceID}
    var direct,constructor,division,record,slice observation
    var alternateSlot IRSymbolID
    for _,id:=range f.Locals{if p.Symbols[id].Name=="alternate"{if alternateSlot!=0{t.Fatal("duplicate actual alternate record slot")};alternateSlot=id}}
    if alternateSlot==0{t.Fatal("missing actual alternate record slot")}
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        def:=func(id IRValueID)int{for j,op:=range block.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
        for j,op:=range block.Instrs{
            if op.Op!=IRCall{continue}
            plan,e:=q.standardInterfaceCall(op.Symbol);if e!=nil{t.Fatal(e)}
            if plan==nil||plan.kind!=typedIRStdSprintln{continue}
            if len(op.Inputs)!=1{t.Fatal("different exact new source private pack")}
            pr:=def(op.Inputs[0]);if pr<0||len(block.Instrs[pr].Inputs)!=1{t.Fatal("different exact new source single pack")}
            br:=def(block.Instrs[pr].Inputs[0]);if br<0||len(block.Instrs[br].Inputs)!=1{t.Fatal("different actual new source box")}
            sr:=def(block.Instrs[br].Inputs[0]);if sr<0{t.Fatal("missing actual new source sample")}
            sample:=block.Instrs[sr]
            row:=observation{block:block,call:op,sample:sr,other:-1,callRow:j}
            switch sample.Op{
            case IRLoad:
                if len(sample.Places)!=1{t.Fatal("different actual sampled load")}
                place:=f.Places[sample.Places[0]]
                if place.Kind==IRPlaceField{
                    if direct.block!=nil||len(place.Field)!=1||place.Field[0]!=0{t.Fatal("different direct source field")}
                    row.field=sample.Places[0];direct=row;continue
                }
                if place.Kind!=IRPlaceSymbol||place.Symbol==0{t.Fatal("different ordinary identifier source")}
                switch p.Symbols[place.Symbol].Name{
                case "r":
                    if record.block!=nil{t.Fatal("duplicate record sample")}
                    stores:=0
                    for k,other:=range block.Instrs[:sr]{
                        if other.Op==IRStore&&len(other.Places)==1&&f.Places[other.Places[0]].Symbol==place.Symbol{
                            row.other=k;stores++
                        }
                    }
                    if stores!=2{t.Fatal("different actual record reassignment roster")}
                    record=row
                case "s":
                    if slice.block!=nil{t.Fatal("duplicate slice sample")}
                    for k,other:=range block.Instrs[:j]{
                        if other.Op==IRStore&&other.Span==sliceStoreSpan&&len(other.Places)==1&&f.Places[other.Places[0]].Kind==IRPlaceIndex{
                            if row.other>=0{t.Fatal("duplicate actual indexed slice store")};row.other=k
                        }
                    }
                    slice=row
                default:t.Fatal("different named ordinary source sample",p.Symbols[place.Symbol].Name)
                }
            case IRComposite:
                if constructor.block!=nil||len(sample.Inputs)!=1{t.Fatal("different flat record constructor")}
                fieldRow:=def(sample.Inputs[0])
                if fieldRow<0{t.Fatal("missing actual constructor field sample")}
                load:=block.Instrs[fieldRow]
                if load.Op!=IRLoad||len(load.Places)!=1{t.Fatal("different actual constructor field load")}
                place:=f.Places[load.Places[0]]
                if place.Kind!=IRPlaceField||len(place.Field)!=1||place.Field[0]!=1{t.Fatal("different checked second constructor field")}
                row.field=load.Places[0];constructor=row
            case IRBinary:
                if division.block!=nil||sample.Token!=token.QUO{t.Fatal("different actual integer division sample")}
                for k,other:=range block.Instrs[:sr]{
                    if other.Op==IRCall&&other.Span==markerSpan&&other.Symbol!=0&&p.Symbols[other.Symbol].Name=="println"{
                        if row.other>=0{t.Fatal("duplicate prior print")};row.other=k
                    }
                }
                division=row
            default:t.Fatal("different actual new source producer",sample.Op)
            }
        }
    }
    if direct.block==nil||constructor.block==nil||division.block==nil||record.block==nil||slice.block==nil||
        division.other<0||division.other>=division.sample||record.other<0||record.other>=record.sample||
        slice.other<0||slice.other>=slice.callRow{t.Fatal("missing exact direct/constructor field, division, record and slice controls")}
    check:=func(call IRInstr)error{plan,e:=q.standardInterfaceCall(call.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,call,plan)}
    refuse:=func(label string,row observation,change,restore func()){
        t.Helper()
        if check(row.call)!=nil{t.Fatal("actual source receipt refused",label)}
        change();ordinary,e:=verifyTypedIR(p),check(row.call);restore()
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||check(row.call)!=nil{t.Fatal(label,ordinary,e)}
    }
    first:=&f.Places[direct.field];oldField:=append([]int(nil),first.Field...)
    refuse("ordinary-valid copied direct same-type field ordinal",direct,
        func(){first.Field=[]int{1}},func(){first.Field=oldField})
    nested:=f.Places[constructor.field]
    if nested.Parent==0||int(nested.Parent)>=len(f.Places){t.Fatal("missing exact constructor field parent")}
    parent:=&f.Places[nested.Parent];oldParent:=parent.Symbol
    if parent.Kind!=IRPlaceSymbol||oldParent==0||oldParent==alternateSlot||p.Symbols[alternateSlot].Type!=parent.Type{
        t.Fatal("different actual same-type alternate parent slot")
    }
    refuse("ordinary-valid copied constructor field alternate parent",constructor,
        func(){parent.Symbol=alternateSlot},func(){parent.Symbol=oldParent})
    move:=func(label string,row observation,from,to int){
        t.Helper()
        original:=append([]IRInstr(nil),row.block.Instrs...)
        if from<0||to<0||from>=len(original)||to>=len(original)||from==to{t.Fatal("invalid copied chronology location",label)}
        copied:=append([]IRInstr(nil),original...)
        if from<to{copy(copied[from:to],copied[from+1:to+1])}else{copy(copied[to+1:from+1],copied[to:from])}
        copied[to]=original[from]
        refuse(label,row,func(){row.block.Instrs=copied},func(){row.block.Instrs=original})
    }
    move("ordinary-valid copied prior print after potentially panicking division",division,division.other,division.sample)
    move("ordinary-valid copied record reassignment after identifier Load",record,record.other,record.sample)
    move("ordinary-valid copied indexed slice Store after formatter invocation",slice,slice.other,slice.callRow)
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual direct field and remaining bounded effects emission",err)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-field-and-remaining-effects",func(*testing.T)string{return source},"","field true\nrecord-field true\nother true\nbefore-div\ndiv true\nrecord true\nslice true\n")
}

func TestTypedIRDirectSprintlnDescendantAndLiveAggregateEffects(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Plain struct{N int}
type Record struct{Inner Plain}
type Nested struct{S []int}
func set(p *int){*p=9}
func main(){
    r:=Record{Inner:Plain{1}}
    r.Inner.N=2
    rt:=fmt.Sprintln(r)
    println("field",rt=="{{2}}\n")
    m:=map[int]int{1:10,2:20}
    delete(m,1)
    mt:=fmt.Sprintln(m)
    println("map",mt=="map[2:20]\n")
    p:=new(Plain)
    p.N=4
    pt:=fmt.Sprintln(p)
    println("pointer",pt=="&{4}\n")
    backing:=[]int{1}
    n:=Nested{S:backing}
    backing[0]=8
    nt:=fmt.Sprintln(n)
    println("nested",nt=="{[8]}\n")
    escaped:=Plain{1}
    addr:=&escaped.N
    set(addr)
    et:=fmt.Sprintln(escaped)
    println("escaped",et=="{9}\n")
    x:=1
    next:=20
    a:=[]int{0,0,0,0}
    x,a[len(fmt.Sprintln(x))]=next,7
    println("lhs",x==20&&a[2]==7&&a[3]==0)
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual descendant/live aggregate formatter source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    spans:=map[string]IRSpan{}
    var rootName func(ast.Expr)string
    rootName=func(e ast.Expr)string{
        switch x:=ast.Unparen(e).(type){
        case *ast.Ident:return x.Name
        case *ast.SelectorExpr:return rootName(x.X)
        case *ast.IndexExpr:return rootName(x.X)
        }
        return ""
    }
    save:=func(key string,n ast.Node){
        if spans[key].File!=0{t.Fatal("duplicate exact source effect",key)}
        spans[key]=p.SpanNode(n)
    }
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.AssignStmt:
            if x.Tok!=token.ASSIGN{break}
            if len(x.Lhs)==2&&rootName(x.Lhs[0])=="x"&&rootName(x.Lhs[1])=="a"{save("x",x);break}
            if len(x.Lhs)!=1{break}
            switch rootName(x.Lhs[0]){
            case "r":save("r",x)
            case "p":save("p",x)
            case "backing":save("n",x)
            }
        case *ast.CallExpr:
            if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok{
                switch id.Name{
                case "delete":save("m",x)
                case "set":save("escaped",x)
                }
            }
        }
        return true
    })
    if len(spans)!=6{t.Fatal("missing exact checked source effect roster",spans)}
    type observation struct{block *IRBlock;call IRInstr;sample,other,callRow int}
    sites:=map[string]observation{}
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        def:=func(id IRValueID)int{
            for j,op:=range block.Instrs{for _,v:=range op.Results{if v==id{return j}}}
            return -1
        }
        for j,op:=range block.Instrs{
            if op.Op!=IRCall{continue}
            plan,e:=q.standardInterfaceCall(op.Symbol);if e!=nil{t.Fatal(e)}
            if plan==nil||plan.kind!=typedIRStdSprintln{continue}
            if len(op.Inputs)!=1{t.Fatal("different actual descendant private pack")}
            pr:=def(op.Inputs[0]);if pr<0||len(block.Instrs[pr].Inputs)!=1{t.Fatal("different actual descendant single pack")}
            br:=def(block.Instrs[pr].Inputs[0]);if br<0||len(block.Instrs[br].Inputs)!=1{t.Fatal("different actual descendant box")}
            sr:=def(block.Instrs[br].Inputs[0]);if sr<0{t.Fatal("missing actual descendant sample")}
            sampled:=block.Instrs[sr]
            if sampled.Op!=IRLoad||len(sampled.Places)!=1{t.Fatal("different actual descendant identifier load")}
            place:=f.Places[sampled.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0{t.Fatal("different actual descendant canonical slot")}
            name:=p.Symbols[place.Symbol].Name
            span,ok:=spans[name]
            if !ok||sites[name].block!=nil{t.Fatal("different exact descendant sample roster",name)}
            row:=observation{block:block,call:op,sample:sr,other:-1,callRow:j}
            for k,other:=range block.Instrs{
                if other.Span!=span{continue}
                match:=false
                switch name{
                case "r","p","n":
                    match=other.Op==IRStore&&len(other.Places)==1
                    if match{
                        target:=f.Places[other.Places[0]]
                        if name=="n"{match=target.Kind==IRPlaceIndex&&target.Base!=0&&target.Parent==0
                        }else{match=target.Kind==IRPlaceField&&target.Parent!=0}
                    }
                case "m":match=other.Op==IRDelete
                case "escaped":match=other.Op==IRCall&&other.Symbol!=0&&p.Symbols[other.Symbol].Name=="set"
                case "x":
                    match=other.Op==IRStore&&len(other.Places)==1&&f.Places[other.Places[0]].Kind==IRPlaceSymbol&&
                        f.Places[other.Places[0]].Symbol==place.Symbol
                }
                if match{
                    if row.other>=0{t.Fatal("duplicate exact physical descendant effect",name)};row.other=k
                }
            }
            if row.other<0{t.Fatal("missing exact physical descendant effect",name)}
            sites[name]=row
        }
    }
    if len(sites)!=6{t.Fatal("different actual descendant formatter roster")}
    check:=func(call IRInstr)error{plan,e:=q.standardInterfaceCall(call.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,call,plan)}
    for _,row:=range sites{if e:=check(row.call);e!=nil{t.Fatal("actual descendant source receipt",e)}}
    refuse:=func(label string,row observation,copied []IRInstr){
        t.Helper()
        original:=row.block.Instrs
        row.block.Instrs=copied;ordinary,e:=verifyTypedIR(p),check(row.call)
        row.block.Instrs=original
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||check(row.call)!=nil{t.Fatal(label,ordinary,e)}
    }
    move:=func(label string,row observation,from,to int){
        t.Helper()
        original:=row.block.Instrs
        if from<0||to<0||from>=len(original)||to>=len(original)||from==to{t.Fatal("invalid copied descendant effect order",label)}
        copied:=append([]IRInstr(nil),original...)
        if from<to{copy(copied[from:to],copied[from+1:to+1])}else{copy(copied[to+1:from+1],copied[to:from])}
        copied[to]=original[from]
        refuse(label,row,copied)
    }
    r:=sites["r"];target:=f.Places[r.block.Instrs[r.other].Places[0]]
    if r.other>=r.sample||target.Parent==0||f.Places[target.Parent].Kind!=IRPlaceField{t.Fatal("different actual nested inline field parent")}
    move("ordinary-valid copied nested field store after whole-record sample",r,r.other,r.sample)
    for _,name:=range []string{"m","p","n"}{
        row:=sites[name];if row.other>=row.callRow{t.Fatal("different actual live backing/pointee chronology",name)}
        move("ordinary-valid copied live aggregate mutation after fmt.Sprintln: "+name,row,row.other,row.callRow)
    }
    escaped:=sites["escaped"]
    if escaped.other>=escaped.sample{t.Fatal("different actual addressed field setter chronology")}
    move("ordinary-valid copied escaped record load before field-address setter",escaped,escaped.sample,escaped.other)
    lhs:=sites["x"]
    if lhs.sample>=lhs.callRow||lhs.callRow>=lhs.other{t.Fatal("different actual evaluated LHS sample before assignment stores")}
    original:=lhs.block.Instrs;store:=original[lhs.other]
    if len(store.Inputs)!=1{t.Fatal("different actual enclosing assignment input")}
    rhs:=-1
    for j,op:=range original{
        if len(op.Results)==1&&op.Results[0]==store.Inputs[0]{
            if rhs>=0{t.Fatal("duplicate actual enclosing assignment RHS sample")};rhs=j
        }
    }
    if rhs<=lhs.callRow||rhs>=lhs.other||original[rhs].Op!=IRLoad||len(original[rhs].Places)!=1||
        p.Symbols[f.Places[original[rhs].Places[0]].Symbol].Name!="next"{t.Fatal("different actual independent typed RHS sample")}
    copied:=make([]IRInstr,0,len(original))
    for j,op:=range original{
        if j==lhs.sample{copied=append(copied,original[rhs],store)}
        if j==rhs||j==lhs.other{continue}
        copied=append(copied,op)
    }
    if len(copied)!=len(original){t.Fatal("different complete copied assignment physical roster")}
    refuse("ordinary-valid copied assignment RHS and independent Store before evaluated LHS sample",lhs,copied)
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual descendant/live aggregate source emission",err)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-descendant-live-effects",func(*testing.T)string{return source},"","field true\nmap true\npointer true\nnested true\nescaped true\nlhs true\n")
}

func TestTypedIRDirectSprintlnStorageResetAndAllDestinations(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source = `package main
import "fmt"
func main(){
    reset:=4
    a:=fmt.Sprintln(reset)
    x,y:=1,1
    x,y=2,3
    b:=fmt.Sprintln(y)
    println("reset",a=="4\n")
    println("multi",b=="3\n"&&x==2)
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual reset/all-destination formatter source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    type observation struct{block *IRBlock;call IRInstr;sample int;slot IRSymbolID}
    obs:=map[string]observation{}
    for bi:=range f.Blocks[1:]{
        b:=&f.Blocks[bi+1]
        def:=func(id IRValueID)int{for j,op:=range b.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
        for _,op:=range b.Instrs{
            if op.Op!=IRCall{continue}
            plan,e:=q.standardInterfaceCall(op.Symbol);if e!=nil{t.Fatal(e)}
            if plan==nil||plan.kind!=typedIRStdSprintln{continue}
            if len(op.Inputs)!=1{t.Fatal("different actual reset private pack")}
            pr:=def(op.Inputs[0]);if pr<0||len(b.Instrs[pr].Inputs)!=1{t.Fatal("different actual reset pack")}
            br:=def(b.Instrs[pr].Inputs[0]);if br<0||len(b.Instrs[br].Inputs)!=1{t.Fatal("different actual reset box")}
            sr:=def(b.Instrs[br].Inputs[0]);if sr<0||b.Instrs[sr].Op!=IRLoad||len(b.Instrs[sr].Places)!=1{t.Fatal("different actual reset sample")}
            place:=f.Places[b.Instrs[sr].Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0{t.Fatal("different canonical reset sample slot")}
            name:=p.Symbols[place.Symbol].Name
            if (name!="reset"&&name!="y")||obs[name].block!=nil{t.Fatal("different sampled reset/assignment roster",name)}
            obs[name]=observation{b,op,sr,place.Symbol}
        }
    }
    if len(obs)!=2{t.Fatal("missing exact reset and multi-destination samples")}
    check:=func(row observation)error{plan,e:=q.standardInterfaceCall(row.call.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,row.call,plan)}
    refuse:=func(label string,row observation,copied []IRInstr){
        t.Helper();original:=row.block.Instrs
        if check(row)!=nil{t.Fatal("actual reset/assignment receipt refused",label)}
        row.block.Instrs=copied;ordinary,e:=verifyTypedIR(p),check(row)
        row.block.Instrs=original
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||check(row)!=nil{t.Fatal(label,ordinary,e)}
    }
    reset:=obs["reset"];original:=reset.block.Instrs
    declaration,initial:=-1,-1
    for j,op:=range original[:reset.sample]{
        if op.Op==IRDeclare&&op.Symbol==reset.slot{
            if declaration>=0{t.Fatal("duplicate exact actual reset declaration")};declaration=j
        }
        if op.Op==IRStore&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==reset.slot{
            if initial>=0{t.Fatal("duplicate exact actual reset initializer")};initial=j
        }
    }
    if declaration<0||initial<=declaration||original[declaration].Span!=original[initial].Span{t.Fatal("different exact checked declaration/reset initializer chronology")}
    // Each moved reset remains an ordinary verifier-valid storage write.
    // The IRZero forms exercise emitter-supported symbol and place
    // storage resets, not the separate value-only SSA Zero.
    for _,mode:=range []string{"declare","symbol-zero","place-zero"}{
        copied:=append([]IRInstr(nil),original...)
        moved:=copied[declaration]
        if mode!="declare"{moved.Op=IRZero}
        if mode=="place-zero"{moved.Symbol=0;moved.Places=append([]IRPlaceID(nil),original[initial].Places...)}
        copy(copied[declaration:initial],copied[declaration+1:initial+1]);copied[initial]=moved
        refuse("ordinary-valid copied storage reset after same-span initializer "+mode,reset,copied)
    }
    multi:=obs["y"];original=multi.block.Instrs
    second:=-1
    for j,op:=range original[:multi.sample]{
        if op.Op==IRStore&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==multi.slot{second=j}
    }
    if second<=0{t.Fatal("missing exact latest ordinary multi-assignment second store")}
    first:=second-1;next:=original[second];prior:=original[first]
    if prior.Op!=IRStore||len(prior.Places)!=1||next.Span!=prior.Span||
        f.Places[prior.Places[0]].Symbol==0||p.Symbols[f.Places[prior.Places[0]].Symbol].Name!="x"{t.Fatal("different ordinary adjacent first destination store")}
    combined:=original[first]
    combined.Places=append(append([]IRPlaceID(nil),combined.Places...),next.Places...)
    combined.Inputs=append(append([]IRValueID(nil),combined.Inputs...),next.Inputs...)
    grouped:=append([]IRInstr(nil),original[:first]...)
    grouped=append(grouped,combined);grouped=append(grouped,original[second+1:]...)
    if len(grouped)!=len(original)-1{t.Fatal("different exact grouped store physical roster")}
    multi.block.Instrs=grouped;ordinary,e:=verifyTypedIR(p),check(multi);multi.block.Instrs=original
    if ordinary!=nil||e!=nil||verifyTypedIR(p)!=nil||check(multi)!=nil{t.Fatal("unchanged-order ordinary-valid grouped Store control",ordinary,e)}
    copied:=append([]IRInstr(nil),grouped...)
    sample:=multi.sample-1
    copy(copied[first:sample],copied[first+1:sample+1]);copied[sample]=combined
    refuse("ordinary-valid copied grouped Store after sampled second destination",multi,copied)
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual reset/all-destination formatter emission",err)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-storage-reset-and-all-destinations",func(*testing.T)string{return source},"","reset true\nmulti true\n")
}

func TestTypedIRDirectSprintlnRecognizedCommunicationAndRangeEffects(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{name,source,expected string;effect IROp}{
        {"channel",`package main
import "fmt"
var touched int
func next()int{touched++;return touched}
func main(){
    ch:=make(chan int,1)
    ch<-7
    <-ch
    text:=fmt.Sprintln(next())
    println("channel",text=="1\n"&&touched==1)
}
`,"channel true\n",IRChanRecv},
        {"range",`package main
import "fmt"
var state int
func seq(yield func(int)bool){state=9;yield(1)}
func main(){
    state=2
    for range seq{}
    text:=fmt.Sprintln(state)
    println("range",text=="9\n"&&state==9)
}
`,"range true\n",IRRangeFuncCall},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,row.source)
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual communication/range formatter source",err)}
            f:=readableStraightActualFunction(t,p,"main")
            var block *IRBlock;var call IRInstr;sample,effect:=-1,-1
            for bi:=range f.Blocks[1:]{
                b:=&f.Blocks[bi+1]
                def:=func(id IRValueID)int{for j,op:=range b.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
                for _,op:=range b.Instrs{
                    if op.Op!=IRCall{continue}
                    plan,e:=q.standardInterfaceCall(op.Symbol);if e!=nil{t.Fatal(e)}
                    if plan==nil||plan.kind!=typedIRStdSprintln{continue}
                    if block!=nil||len(op.Inputs)!=1{t.Fatal("different single communication/range formatter pack")}
                    pr:=def(op.Inputs[0]);if pr<0||len(b.Instrs[pr].Inputs)!=1{t.Fatal("different actual pack")}
                    br:=def(b.Instrs[pr].Inputs[0]);if br<0||len(b.Instrs[br].Inputs)!=1{t.Fatal("different actual box")}
                    sr:=def(b.Instrs[br].Inputs[0]);if sr<0{t.Fatal("missing actual communication/range argument sample")}
                    sampled:=b.Instrs[sr]
                    if row.effect==IRChanRecv{
                        if sampled.Op!=IRCall||sampled.Symbol==0||p.Symbols[sampled.Symbol].Name!="next"||len(sampled.Inputs)!=0{t.Fatal("different independent nested sampled call")}
                    }else{
                        if sampled.Op!=IRLoad||len(sampled.Places)!=1{t.Fatal("different global range sample")}
                        pl:=f.Places[sampled.Places[0]]
                        if pl.Symbol==0||!p.Symbols[pl.Symbol].Global||p.Symbols[pl.Symbol].Name!="state"{t.Fatal("different actual global sample slot")}
                    }
                    block,call,sample=b,op,sr
                    for k,other:=range b.Instrs{
                        if other.Op==row.effect{if effect>=0{t.Fatal("duplicate actual independent effect")};effect=k}
                    }
                }
            }
            if block==nil||effect<0||sample<=effect{t.Fatal("missing exact disjoint same-block effect and sample")}
            check:=func()error{plan,e:=q.standardInterfaceCall(call.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,call,plan)}
            if e:=check();e!=nil{t.Fatal("actual communication/range formatter receipt",e)}
            original:=block.Instrs;copied:=append([]IRInstr(nil),original...)
            copy(copied[effect+1:sample+1],copied[effect:sample]);copied[effect]=original[sample]
            block.Instrs=copied;ordinary,e:=verifyTypedIR(p),check();block.Instrs=original
            if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||check()!=nil{t.Fatal("ordinary-valid copied sample moved before independent effect",ordinary,e)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual communication/range formatter emission",err)}
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-"+row.name+"-effect",func(*testing.T)string{return row.source},"",row.expected)
        })
    }
}
