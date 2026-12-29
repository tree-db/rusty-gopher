package compiler

import (
    "go/types"
    "strings"
    "testing"
)

// The existing native returned error path and the callback-free
// ordinary Sprintln private pack are separately checked. No native
// dynamic error can become a member of this Sprintln pack.
const typedIRSprintlnNativeReturnFreshSource=`package main
import ("fmt";"strconv")
type Label string
func(l Label) String()string{return string(l)}
func add(a,b int)int{return a+b}
func alternate(a,b int)int{return a-b}
func main(){
    _,err:=strconv.ParseUint("broken",10,64)
    fmt.Println(err)
    l:=Label("dynamic")
    _=l
    a,b:=7,2
    println(alternate(a,b))
    println(fmt.Sprintln(add(a,b),"text"))
}
`

func TestTypedIRDirectSprintlnNativeReturnedClosedEffectsFresh(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRSprintlnNativeReturnFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeReturned==nil||q.nativeNumError==nil||verifyTypedIR(p)!=nil{
        t.Fatal("actual canonical native return plus ordinary Sprintln source",err)
    }
    f:=readableStraightActualFunction(t,p,"main")
    pkg:=p.SourcePackage(f.Package)
    if pkg==nil||pkg.Type==nil{t.Fatal("missing checked source package")}
    var fmtPkg,strconvPkg *types.Package
    for _,dep:=range pkg.Type.Imports(){switch dep.Path(){case "fmt":fmtPkg=dep;case "strconv":strconvPkg=dep}}
    if fmtPkg==nil||strconvPkg==nil||q.nativeNumError.parse!=strconvPkg.Scope().Lookup("ParseUint")||
        len(q.nativeReturned.receipts)!=1||!q.ownsStandardImport(pkg.Type,fmtPkg){t.Fatal("different exact canonical format/native return owners")}
    receipt:=q.nativeReturned.receipts[0]
    if receipt==nil||receipt.ordinal!=1||receipt.source!=pkg.Type||q.nativeReturned.sites[receipt.site]!=receipt{
        t.Fatal("different exact original native return error producer receipt")
    }
    var label IRValueID
    var add,alternate,sprintln *IRInstr
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        for j:=range block.Instrs{
            op:=&block.Instrs[j]
            if op.Op==IRLoad&&len(op.Results)==1&&len(op.Places)==1{
                place:=f.Places[op.Places[0]]
                if place.Symbol!=0&&p.Symbols[place.Symbol].Name=="l"{
                    if label!=0{t.Fatal("duplicate actual named scalar sample")}
                    label=op.Results[0]
                }
            }
            if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[op.Symbol].Object
            if obj==fmtPkg.Scope().Lookup("Sprintln"){if sprintln!=nil{t.Fatal("duplicate actual Sprintln")};sprintln=op}
            if obj==pkg.Type.Scope().Lookup("add"){add=op}
            if obj==pkg.Type.Scope().Lookup("alternate"){alternate=op}
        }
    }
    if label==0||add==nil||alternate==nil||sprintln==nil{t.Fatal("missing exact independent canonical operand/call roster")}
    typ,e:=irInterfaceValueType(p,f,label)
    if e!=nil||typ==nil{t.Fatal("missing actual named scalar sample",e)}
    if _,ok:=types.Unalias(typ).(*types.Named);!ok{t.Fatal("different actual nominal scalar sample")}
    plan,e:=q.standardInterfaceCall(sprintln.Symbol)
    if e!=nil||plan==nil||plan.kind!=typedIRStdSprintln{t.Fatal("missing actual ordinary Sprintln plan",e)}
    proof,e:=q.nativeFmtDomainCensus(f)
    if e!=nil||proof==nil{t.Fatal("missing actual private fmt pack census",e)}
    proof.plan=plan
    values,boxes,e:=proof.directStringPrintBoxes(*sprintln,"fmt.Sprintln")
    if e!=nil||len(values)!=2||len(boxes)!=2||boxes[0].Inputs[0]!=add.Results[0]{t.Fatal("different actual scalar pack",e)}
    var box *IRInstr
    for bi:=range f.Blocks[1:]{for j:=range f.Blocks[bi+1].Instrs{
        op:=&f.Blocks[bi+1].Instrs[j]
        if op.Op==IRBox&&len(op.Results)==1&&op.Results[0]==values[0]{box=op}
    }}
    if box==nil||len(box.Inputs)!=1{t.Fatal("missing actual private scalar box")}
    check:=func()error{return typedIRNativeReturnedClosedEffects(q)}
    if e=check();e!=nil{t.Fatal("actual initial closed effects",e)}
    if e=q.nativeReturned.revalidate(stock);e!=nil{t.Fatal("actual final closed effects",e)}
    reject:=func(name string,edit,restore func()){
        t.Helper()
        edit()
        ordinary:=verifyTypedIR(p);before,final:=check(),q.nativeReturned.revalidate(stock)
        restore()
        if ordinary!=nil||before==nil||final==nil||verifyTypedIR(p)!=nil||check()!=nil||q.nativeReturned.revalidate(stock)!=nil{
            t.Fatal("copied ordinary-valid source/effect contradiction not rejected and restored",name,ordinary,before,final)
        }
    }
    original:=*add;copied:=typedIRRecoverCopiedInstruction(original)
    copied.Symbol,copied.Instance,copied.Type=alternate.Symbol,alternate.Instance,alternate.Type
    reject("same-signature alternate scalar sample",func(){*add=copied},func(){*add=original})
    oldBox:=*box;wrongBox:=typedIRRecoverCopiedInstruction(oldBox);wrongBox.Inputs[0]=label
    reject("copied private scalar box retargeted to nominal dynamic sample",func(){*box=wrongBox},func(){*box=oldBox})
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked native-return and distinct Sprintln emission",err)}
    for _,source:=range []string{
        "package main\nimport(\"fmt\";\"strconv\")\nfunc main(){_,err:=strconv.ParseUint(\"bad\",10,64);fmt.Println(err);println(fmt.Sprintln(err))}\n",
        "package main\nimport(\"fmt\";\"strconv\")\nfunc main(){_,err:=strconv.ParseUint(\"bad\",10,64);fmt.Println(err);println(fmt.Sprintln(nil))}\n",
        "package main\nimport(\"fmt\";\"strconv\")\nfunc main(){_,err:=strconv.ParseUint(\"bad\",10,64);fmt.Println(err);v:=[]any{1};println(fmt.Sprintln(v...))}\n",
    }{
        pp:=readableStraightActualSource(t,source)
        b,err:=prepareTypedIRReachableFunctions(pp)
        if err!=nil||b==nil{t.Fatal("actual adjacent checked graph",err)}
        if err=lowerTypedIRInstances(pp,b);err!=nil{t.Fatal("actual adjacent lowered graph",err)}
        qq:=newTypedIRInterfacePlanner(pp);qq.familyBindings=b
        if err=typedIRNativeReturnedClosedEffects(qq);err==nil||!strings.Contains(err.Error(),"unproved opaque interface operation"){
            t.Fatal("adjacent native interface/nil/spread acquired closed effects",err)
        }
    }
}

func TestTypedIRDirectSprintlnNativeReturnedFreshProductionParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-composed-sprintln-native-return",func(*testing.T)string{return typedIRSprintlnNativeReturnFreshSource},
        "strconv.ParseUint: parsing \"broken\": invalid syntax\n","5\n9 text\n\n")
}
