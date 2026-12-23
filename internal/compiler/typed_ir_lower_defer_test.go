package compiler

import "testing"

func TestTypedIRNormalDeferUsesLiveNamedResultSlots(t *testing.T){
    p:=lowerConcreteIRSource(t,`package main

var trace int
func note(v int){trace=trace*10+v}
func named(start int)(result int){
    result=start
    defer func(v int){note(v);result+=v}(2)
    defer func(){note(3);result*=2}()
    return result+1
}
func unnamed(x int)int{
    defer func(v int){note(v);x=99}(4)
    return x+1
}
func blank()(_ int){defer note(5);return 9}
func sampled(){x:=1;defer note(x);x=9}
func bare()(r int){r=2;defer func(){r++}();return}
func main(){
    a:=named(3);println(a,trace)
    b:=unnamed(7);println(b,trace)
    c:=blank();println(c,trace)
    sampled();println(trace)
    d:=bare();println(d)
}
`)
    for _,name:=range []string{"named","blank","bare"}{
        f:=ordinaryIRFunction(t,p,name)
        returns:=0
        for _,block:=range f.Blocks{
            if block.Term.Kind!=IRReturn{continue}
            returns++
            if !block.Term.UseResultSlots||len(block.Term.Inputs)!=0||len(f.Results)!=1{
                t.Fatalf("%s froze named result before defer cleanup",name)
            }
        }
        if returns==0{t.Fatalf("%s has no return",name)}
    }
    f:=ordinaryIRFunction(t,p,"unnamed")
    found:=false
    for _,block:=range f.Blocks{
        if block.Term.Kind==IRReturn{
            found=true
            if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("unnamed return did not stage its actual value before cleanup")}
        }
    }
    if !found{t.Fatal("unnamed return missing")}
    sampled:=ordinaryIRFunction(t,p,"sampled")
    deferSeen:=false
    for _,block:=range sampled.Blocks{
        defs:=map[IRValueID]IROp{}
        for _,op:=range block.Instrs{
            for _,v:=range op.Results{defs[v]=op.Op}
            if op.Op==IRDefer{
                if len(op.Inputs)!=1||defs[op.Inputs[0]]!=IRLoad{t.Fatal("deferred argument was not sampled from the original live value")}
                deferSeen=true
            }
        }
    }
    if !deferSeen{t.Fatal("sampled defer missing")}
}
