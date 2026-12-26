package compiler

import (
    "go/ast"
    "go/token"
    "os"
    "path/filepath"
    "testing"
)

// Independent ordinary (non-stock-owner) source/IR regression for the
// reusable checked integer region. All mutations preserve the ordinary
// structural IR verifier's acceptance but no longer describe the
// actual checked source expression; the region proof must refuse.
func TestTypedIRCheckedPureIntegerExpressionRegionRejectsStructuralSourceMismatches(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    source:="package main\nfunc main(){values:=make([]int,3);i:=2;j:=1;println(values[i-j])}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/pureintegerregion\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary non-stock checked source/IR",e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if candidate!=nil&&candidate.Decl!=nil&&candidate.Decl.Name!=nil&&candidate.Decl.Name.Name=="main"{
            if f!=nil{t.Fatal("different actual main frame census")}
            f=candidate
        }
    }
    if f==nil{t.Fatal("missing actual checked ordinary caller")}
    var index *ast.IndexExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.IndexExpr);ok{
            if index!=nil{t.Fatal("different actual source index census")}
            index=x
        }
        return true
    })
    if index==nil{t.Fatal("missing actual original source index")}
    span:=p.SpanNode(index.Index)
    if span.File==0||span.Start<0||span.End<=span.Start||span.End>len(source)||source[span.Start:span.End]!="i-j"{
        t.Fatal("different actual original integer expression")
    }
    var selected IRPlace
    for _,pl:=range f.Places[1:]{
        if pl.Kind==IRPlaceIndex&&pl.Span==p.SpanNode(index){
            if selected.ID!=0{t.Fatal("different actual indexed place census")}
            selected=pl
        }
    }
    if selected.ID==0||selected.Index==0||selected.Base==0{t.Fatal("missing actual loaded-header/index place")}
    type site struct{block IRBlockID;at int;instr IRInstr}
    producer:=func(v IRValueID)site{
        var s site
        count:=0
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            for _,result:=range i.Results{if result==v{s=site{block.ID,j,i};count++}}
        }}
        if count!=1{t.Fatal("different actual unique evaluated producer",v)}
        return s
    }
    header,ending:=producer(selected.Base),producer(selected.Index)
    if header.block==0||header.block!=ending.block||header.at>=ending.at||ending.instr.Op!=IRBinary||
        ending.instr.Token!=token.SUB||ending.instr.Span!=span||len(ending.instr.Inputs)!=2{
        t.Fatal("different actual source-tied evaluated subtraction region")
    }
    left,right:=producer(ending.instr.Inputs[0]),producer(ending.instr.Inputs[1])
    if left.block!=header.block||right.block!=header.block||left.at>=right.at||
        left.instr.Op!=IRLoad||right.instr.Op!=IRLoad||left.instr.Type!=right.instr.Type||
        len(left.instr.Places)!=1||len(right.instr.Places)!=1{t.Fatal("different actual checked integer local producers")}
    leftID,rightID:=left.instr.Places[0],right.instr.Places[0]
    if leftID==0||rightID==0||int(leftID)>=len(f.Places)||int(rightID)>=len(f.Places){t.Fatal("different actual local operand places")}
    leftPlace,rightPlace:=f.Places[leftID],f.Places[rightID]
    if leftPlace.Kind!=IRPlaceSymbol||rightPlace.Kind!=IRPlaceSymbol||leftPlace.Type!=rightPlace.Type||
        leftPlace.Symbol==0||rightPlace.Symbol==0||leftPlace.Symbol==rightPlace.Symbol{t.Fatal("different actual same-type local symbols")}
    proof:=typedIRCheckedPureIntegerExpressionFor(p,b,f,index.Index)
    matches:=func()bool{return proof!=nil&&proof.matchesActualRegion(header.block,header.at+1,ending.at,selected.Index,selected.ID)}
    if !matches(){t.Fatal("actual ordinary pure integer region proof")}
    original:=ending.instr
    for _,row:=range []struct{name string;apply,restore func()}{
        {"swap_same_typed_operands",func(){
            changed:=original;changed.Inputs=[]IRValueID{original.Inputs[1],original.Inputs[0]}
            f.Blocks[ending.block].Instrs[ending.at]=changed
        },func(){f.Blocks[ending.block].Instrs[ending.at]=original}},
        {"change_checked_operator",func(){
            changed:=original;changed.Token=token.ADD
            f.Blocks[ending.block].Instrs[ending.at]=changed
        },func(){f.Blocks[ending.block].Instrs[ending.at]=original}},
        {"substitute_same_typed_local_place",func(){
            changed:=leftPlace;changed.Symbol=rightPlace.Symbol
            f.Places[leftID]=changed
        },func(){f.Places[leftID]=leftPlace}},
    }{
        t.Run(row.name,func(t *testing.T){
            row.apply();defer row.restore()
            if e:=verifyTypedIR(p);e!=nil{t.Fatal("control must remain structurally valid ordinary IR",e)}
            if matches(){t.Fatal("changed actual IR falsely rejoined the original checked integer source")}
        })
        if !matches(){t.Fatal("restored exact checked region proof")}
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("restored actual ordinary IR",e)}
    if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("restored ordinary generic Rust emission",e)}
}
