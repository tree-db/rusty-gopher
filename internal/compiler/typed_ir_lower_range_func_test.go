package compiler

import (
    "go/constant"
    "testing"
)

func TestTypedIRRangeFunctionUsesRealSynchronousContinuation(t *testing.T){
    p:=lowerConcreteIRSourceVersion(t,`package main
func pairs(yield func(int,int)bool){
    for i:=0;i<5;i++{if !yield(i,i*i){return}}
}
func main(){
    total:=0
    for i,v:=range pairs{
        if i==1{continue}
        total+=v
        if i==3{break}
    }
    println(total)
}
`,"go1.23")
    main:=ordinaryIRFunction(t,p,"main")
    var callback *IRFunction
    var invoked int
    for _,block:=range main.Blocks{
        defs:=map[IRValueID]IRInstr{}
        for _,op:=range block.Instrs{
            for _,v:=range op.Results{defs[v]=op}
            if op.Op==IRRangeInit{t.Fatal("function range was converted to eager collection")}
            if op.Op!=IRRangeFuncCall{continue}
            invoked++
            if len(op.Inputs)!=2||len(op.Results)!=0{t.Fatal("range callable lost iterator/body")}
            body:=defs[op.Inputs[1]]
            if body.Op!=IRMakeClosure||body.Closure==0||len(body.Places)!=1{
                t.Fatal("range callback does not own actual capture")
            }
            callback=p.Function(body.Symbol)
            if callback==nil||callback.Closure!=body.Closure||len(callback.Params)!=2||len(callback.Captures)!=1||
                main.Places[body.Places[0]].Symbol!=callback.Captures[0]{
                t.Fatal("synthetic yield callable differs from actual source range")
            }
        }
    }
    if invoked!=1||callback==nil{t.Fatal("missing range function invocation")}
    var yes,no,declared int
    for _,block:=range callback.Blocks{
        defs:=map[IRValueID]IRInstr{}
        for _,op:=range block.Instrs{
            for _,v:=range op.Results{defs[v]=op}
            if op.Op==IRDeclare{declared++}
        }
        if block.Term.Kind!=IRReturn{continue}
        if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("yield must return its own bool continuation")}
        c:=defs[block.Term.Inputs[0]]
        if c.Op!=IRConst||c.Constant==nil||c.Constant.Kind()!=constant.Bool{t.Fatal("yield control lost actual continuation value")}
        if constant.BoolVal(c.Constant){yes++}else{no++}
    }
    if declared<2||yes!=1||no!=1{t.Fatalf("fresh range variables or local continuation missing %d %d %d",declared,yes,no)}
}
