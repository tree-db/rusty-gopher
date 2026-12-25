package compiler

import (
    "go/types"
    "testing"
)

// The canonical signature registry follows Go type identity, not
// receiver identity. Test both physical declaration orders, with a
// real nested worker invocation in the actual checked graph.
func TestTypedIRGoDirectSignatureReceiverInternOrder(t *testing.T){
    for _,methodFirst:=range []bool{true,false}{
        name:="direct-first";if methodFirst{name="method-first"}
        t.Run(name,func(t *testing.T){
            const method="func (S) method(v int) {}\n"
            const direct="func worker(v int) {}\n"
            source:="package main\ntype S struct{}\n"
            if methodFirst{source+=method+direct}else{source+=direct+method}
            source+="func outer(v int){go worker(v)}\nfunc main(){S{}.method(0);go outer(1)}\n"
            checked:=diagnosticCheckedCommand(t,source)
            scratch,err:=typedIRNewBodyDiagnosticScratch(checked,nil)
            if err!=nil{t.Fatal(err)}
            p:=scratch.p
            if err=lowerTypedIRInstances(p,scratch.b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            outerOrigin:=diagnosticOrigin(t,checked,"outer")
            var outer,methodFn *IRFunction
            for _,fn:=range p.Functions{
                if p.Symbols[fn.Symbol].Object==outerOrigin{outer=fn}
                if fn.Decl!=nil&&fn.Decl.Recv!=nil&&fn.Decl.Name.Name=="method"{methodFn=fn}
            }
            if outer==nil||methodFn==nil{t.Fatal("missing actual ordinary worker or method")}
            var op IRInstr
            count:=0
            for _,block:=range outer.Blocks[1:]{for _,instruction:=range block.Instrs{
                if instruction.Op==IRGo{op=instruction;count++}
            }}
            if count!=1{t.Fatal("missing unique actual nested direct go operation")}
            canonical,ok:=p.Types[op.Type].Go.(*types.Signature)
            if !ok||(methodFirst&&canonical.Recv()==nil){t.Fatalf("missing actual canonical receiver collision: %v",canonical)}
            if err=verifyTypedIRGoInstruction(p,outer,op);err!=nil{t.Fatal(err)}
            if err=typedIRGoWorkerGraph(p,outer,false,false,scratch.b);err!=nil{t.Fatal(err)}
            // Reversing physical declarations does not promise which
            // equivalent row the concrete graph interns first. Also
            // exercise the other actual Go signature representative
            // explicitly, without changing the checked target or shape.
            origin,ok:=p.Symbols[op.Symbol].Object.(*types.Func)
            if !ok||origin==nil{t.Fatal("missing actual direct checked symbol")}
            receiverless,ok:=origin.Type().(*types.Signature)
            if !ok||receiverless.Recv()!=nil||!types.Identical(canonical,receiverless){
                t.Fatal("different actual receiverless signature shape")
            }
            p.Types[op.Type].Go=receiverless
            directErr:=verifyTypedIRGoInstruction(p,outer,op)
            workerErr:=typedIRGoWorkerGraph(p,outer,false,false,scratch.b)
            p.Types[op.Type].Go=canonical
            if directErr!=nil||workerErr!=nil{t.Fatalf("receiverless canonical representative failed: %v %v",directErr,workerErr)}
            // Same visible signature, real receiverful target: no receiver
            // grant even though the canonical shape compares identical.
            malformed:=op
            malformed.Symbol,malformed.Instance,malformed.Type=methodFn.Symbol,methodFn.Instance,methodFn.Signature
            if err=verifyTypedIRGoInstruction(p,outer,malformed);err==nil{t.Fatal("receiverful worker incorrectly admitted as direct")}
            target:=p.Function(op.Symbol)
            if target==nil{t.Fatal("missing actual checked direct target")}
            decl:=target.Decl
            target.Decl=methodFn.Decl
            if err=verifyTypedIRGoInstruction(p,outer,op);err==nil{t.Fatal("receiverful declaration incorrectly admitted")}
            target.Decl=decl
            original:=p.Symbols[op.Symbol].Object
            p.Symbols[op.Symbol].Object=p.Symbols[methodFn.Symbol].Object
            if err=verifyTypedIRGoInstruction(p,outer,op);err==nil{t.Fatal("receiverful or mismatched checked symbol incorrectly admitted")}
            p.Symbols[op.Symbol].Object=original
            if err=verifyTypedIRGoInstruction(p,outer,op);err!=nil{t.Fatal(err)}
        })
    }
}
