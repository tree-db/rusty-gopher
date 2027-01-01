package compiler

import (
	"strings"
	"testing"
)

const typedIRPlainScalarSlotsFixture = `package main
func compute(data []byte, delta int) (out int) {
    plain:=delta
    alias:=delta+4
    p:=&alias
    for i:=0;i<len(data);i++ {plain+=int(data[i]);*p+=i}
    out=plain+alias
    return
}
func captured(data []byte,n int) int {
    f:=func(){n++}
    f()
    return int(data[0])+n
}
func main(){println(compute([]byte{2,3,4},7),captured([]byte{3},4))}
`

func TestTypedIRPlainScalarSlotsActualSource(t *testing.T) {
	p:=typedIRStringIndexTestProgram(t,typedIRPlainScalarSlotsFixture)
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil{t.Fatal("actual checked mixed scalar and slice source",err)}
	e:=irRustEmitter{p:p,interfaces:q}
	e.plainScalarEnabled=typedIRPlainScalarCommand(e)
	if !e.plainScalarEnabled{t.Fatal("ordinary serial source not selected for scalar proof")}
	if p.pureSDKDiagnostic!=nil{t.Fatal("unexpected selected SDK owner")}
	p.pureSDKDiagnostic=&typedIRPureSDKDiagnosticSource{}
	if typedIRPlainScalarCommand(e){p.pureSDKDiagnostic=nil;t.Fatal("selected SDK owner acquired scalar fast path")}
	p.pureSDKDiagnostic=nil
	if !typedIRPlainScalarCommand(e){t.Fatal("restored ordinary scalar plan")}
	var compute,captured *IRFunction
	for _,f:=range p.Functions {
		switch p.Symbols[f.Symbol].Name{
		case "compute":compute=f
		case "captured":captured=f
		}
	}
	if compute==nil||captured==nil{t.Fatal("missing actual checked frames")}
	e.fn=compute
	plan:=prepareTypedIRPlainScalarSlots(e)
	if plan==nil{t.Fatal("missing checked mixed-frame scalar slots")}
	var plain,alias,delta,iteration,result IRSymbolID
	for _,id:=range append(append(append([]IRSymbolID(nil),compute.Locals...),compute.Params...),compute.Results...){
		switch p.Symbols[id].Name{
		case "plain":plain=id
		case "alias":alias=id
		case "delta":delta=id
		case "i":iteration=id
		case "out":result=id
		}
	}
	for _,id:=range []IRSymbolID{plain,delta,iteration}{
		if id==0||!plan.owns(p,compute,id){t.Fatalf("unaddressed actual scalar not selected: %d",id)}
	}
	for _,id:=range []IRSymbolID{alias,result}{
		if id==0||plan.owns(p,compute,id){t.Fatalf("addressable or named-result slot optimized: %d",id)}
	}
	var address *IRInstr
	var alternate IRPlaceID
	for _,place:=range compute.Places[1:]{
		if place.Kind==IRPlaceSymbol&&place.Symbol==plain{alternate=place.ID;break}
	}
	for b:=range compute.Blocks{
		for j:=range compute.Blocks[b].Instrs{
			i:=&compute.Blocks[b].Instrs[j]
			if i.Op==IRAddress&&len(i.Places)==1&&compute.Places[i.Places[0]].Symbol==alias{address=i}
		}
	}
	if address==nil||alternate==0{t.Fatal("missing actual same-type address mutation discriminator")}
	old:=address.Places
	address.Places=[]IRPlaceID{alternate}
	if err=verifyTypedIR(p);err!=nil{address.Places=old;t.Fatal("copied same-type address should remain verifier-valid",err)}
	changed:=prepareTypedIRPlainScalarSlots(e)
	if changed.owns(p,compute,plain){address.Places=old;t.Fatal("newly addressed scalar acquired native storage")}
	address.Places=old
	if verifyTypedIR(p)!=nil||!prepareTypedIRPlainScalarSlots(e).owns(p,compute,plain){t.Fatal("restored native scalar receipt")}
	e.fn=captured
	if prepareTypedIRPlainScalarSlots(e)!=nil{t.Fatal("captured actual frame acquired native scalar storage")}
	if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary emission",err)}
	body:=string(p.Compiler.files["src/go/main.rs"])
	if body==""{t.Fatal("missing actual ordinary source counterpart")}
	e.fn=compute
	for _,id:=range []IRSymbolID{plain,iteration}{
		if !strings.Contains(body,"let mut "+e.local(id)+": i64 =")||
			strings.Contains(body,"let mut "+e.local(id)+": crate::go_memory::Place<i64>"){
			t.Fatalf("actual scalar slot did not use native Rust local %s",e.local(id))
		}
	}
	if strings.Contains(body,"let mut "+e.local(delta)+" = crate::go_memory::Place::new("){
		t.Fatal("actual eligible scalar parameter was heap-wrapped")
	}
	for _,id:=range []IRSymbolID{alias,result}{
		if !strings.Contains(body,"let mut "+e.local(id)+": crate::go_memory::Place<i64>"){
			t.Fatalf("actual stable scalar location disappeared %s",e.local(id))
		}
	}
	if string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime{t.Fatal("scalar-only optimization changed the memory asset")}
}

func TestTypedIRPlainScalarSlotsNativeParity(t *testing.T){
	typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/native-local-scalar-proof",
		func(*testing.T)string{return typedIRPlainScalarSlotsFixture},"","30 8\n")
}
