package compiler

import (
    "bytes"
    "strings"
    "testing"
)

// Two independent ordinary record methods, one direct and one using
// a receiverless total helper, exercise the same scalar formatter
// without gaining a language-panic catcher or a new stock provider.
const typedIRFmtTotalValueRecordFreshSource=`package main
import "fmt"
type Record struct{First,Second string; Number int}
func(r Record) String()string{return fmt.Sprintf("%v/%s:%d",r.First,r.Second,r.Number)}
type Badge struct{Left,Right string; Code int}
func(b Badge) String()string{return label(b.Left,b.Right,b.Code)}
func label(a,b string,n int)string{return fmt.Sprintf("%s/%v:%d",a,b,n+1)}
func main(){
 fmt.Printf("%v|%v|tail:%d\n",Record{"left","right",4},Badge{"a","b",8},9)
 fmt.Println(Record{"","x",-2},Badge{"\xff","z",-5})
}
`
func TestTypedIRFmtTotalValueRecordFreshNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-total-record-fresh",
        func(*testing.T)string{return typedIRFmtTotalValueRecordFreshSource},
        "left/right:4|a/b:9|tail:9\n/x:-2 \xff/z:-4\n","")
}
func TestTypedIRFmtTotalValueRecordExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRFmtTotalValueRecordFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked value record",err)}
    if len(q.fmtRecoveryCandidates)!=2{t.Fatal("different exact record total method roster")}
    marker,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||marker!=nil||!q.fmtRecoverySealed{t.Fatal("total value record unexpectedly got catcher",err)}
    var root *IRFunction
    var source *typedIRFmtTotalSourcePlan
    for key,candidate:=range q.fmtRecoveryCandidates{
        if !candidate.total||candidate.method==nil||typedIRFmtTotalRecord(candidate.dynamic.Go)==nil{t.Fatal("different actual total record")}
        decl,pkg,ok:=typedIRFmtRecoveryDecl(p,candidate.dynamic,candidate.method,true)
        actual:=p.Function(q.methodSymbols[candidate.method.Selection])
        proof:=typedIRFmtTotalSource(decl,pkg)
        if !ok||candidate.decl!=decl||proof==nil||!typedIRFmtTotalPhysical(p,q,actual,proof)||
            key.dynamic!=candidate.dynamic.ID||key.method!=candidate.method.ID{t.Fatal("different exact checked record method closure")}
        if strings.HasSuffix(candidate.dynamic.Go.String(),".Record"){
            if len(proof.bodies)!=1{t.Fatal("different direct total record body")}
            root,source=actual,proof
        }else if len(proof.bodies)!=2{t.Fatal("different helper record closure")}
    }
    if root==nil||source==nil{t.Fatal("missing direct record root")}
    refuse:=func(reason string,restore func()){
        t.Helper()
        ordinary:=verifyTypedIR(p)
        accepted:=typedIRFmtTotalPhysical(p,q,root,source)
        restore()
        if ordinary!=nil||accepted||verifyTypedIR(p)!=nil||!typedIRFmtTotalPhysical(p,q,root,source){t.Fatal(reason,ordinary)}
    }
    var first,second IRPlaceID
    for _,pl:=range root.Places[1:]{
        if pl.Kind!=IRPlaceField||len(pl.Field)!=1{continue}
        if pl.Field[0]==0{first=pl.ID};if pl.Field[0]==1{second=pl.ID}
    }
    if first==0||second==0||root.Places[first].Type!=root.Places[second].Type{t.Fatal("missing same-typed checked record field samples")}
    oldField:=root.Places[first].Field;root.Places[first].Field=[]int{1}
    refuse("copied same-type alternate record field",func(){root.Places[first].Field=oldField})
    block:=&root.Blocks[root.Entry]
    firstRow,secondRow,pack:=-1,-1,-1
    for j,i:=range block.Instrs{
        if i.Op==IRLoad&&len(i.Places)==1{
            if i.Places[0]==first{firstRow=j};if i.Places[0]==second{secondRow=j}
        }
        if i.Op==IRComposite&&len(i.Inputs)==3{if pack!=-1{t.Fatal("ambiguous actual formatter pack")};pack=j}
    }
    if firstRow<0||secondRow<=firstRow||pack<=secondRow{t.Fatal("different actual source sampling order")}
    before:=block.Instrs[pack];copied:=typedIRRecoverCopiedInstruction(before)
    copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0]
    block.Instrs[pack]=copied
    refuse("copied same-type boxed argument reorder",func(){block.Instrs[pack]=before})
    block.Instrs[firstRow],block.Instrs[secondRow]=block.Instrs[secondRow],block.Instrs[firstRow]
    refuse("copied reordered independent field sampling",func(){block.Instrs[firstRow],block.Instrs[secondRow]=block.Instrs[secondRow],block.Instrs[firstRow]})
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual total record ordinary source emission",err)}
    for path,raw:=range p.Compiler.files{
        if strings.HasSuffix(path,"/go_recover.rs")||strings.HasSuffix(path,".rs")&&
            (bytes.Contains(raw,[]byte(".fmt_catcher("))||bytes.Contains(raw,[]byte(".fmt_pointer_catcher("))){
            t.Fatal("total record obtained marker recovery module",path)
        }
    }
    // Non-flat pointer selection and an unproved formatter directive
    // cannot borrow the direct total value-record dispatch.
    for _,adjacent:=range []string{strings.Replace(typedIRFmtTotalValueRecordFreshSource,"%v/%s:%d","%q/%s:%d",1)}{
        actual:=readableStraightActualSource(t,adjacent)
        dq,_,e:=typedIRErrorsJoinPrepareOrdinary(actual)
        if e==nil&&dq!=nil{e=emitTypedIR(actual,dq)}
        if e==nil{t.Fatal("unproved record formatter directive acquired total authority")}
    }
    const pointerField=`package main
import "fmt"
type Record struct{Text *string}
func(r Record) String()string{return fmt.Sprintf("%s",*r.Text)}
func main(){var r Record;fmt.Println(r)}
`
    actual:=readableStraightActualSource(t,pointerField)
    dq,_,e:=typedIRErrorsJoinPrepareOrdinary(actual)
    if e==nil&&dq!=nil{e=emitTypedIR(actual,dq)}
    if e==nil{t.Fatal("unproved pointer field acquired total record authority")}
}
