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
	// Two independent original slice value reads in this actual mixed
	// command select the already-qualified direct-read derived runtime.
	// Scalar locals must compose with that separate actual row census.
	if len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1))!=2{
		t.Fatal("mixed scalar proof lost the two actual immediate slice value reads")
	}
	wantRuntime,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
	if !ok||string(p.Compiler.files["src/go_memory.rs"])!=wantRuntime{
		t.Fatal("mixed scalar/direct slice read chose a different runtime asset")
	}
}

func TestTypedIRPlainScalarSlotsNativeParity(t *testing.T){
	typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/native-local-scalar-proof",
		func(*testing.T)string{return typedIRPlainScalarSlotsFixture},"","30 8\n")
}

func TestTypedIRPlainScalarSlotsGenericFramesKeepOldAsset(t *testing.T) {
	const source=`package main
func recycle[T any](s []T,limit int)[]T {
 if cap(s)>limit{return nil}
 full:=s[:cap(s)]
 clear(full)
 return full[:0]
}
func ordinary(s []int,limit int)int {
 sum:=limit
 for _,n:=range s{sum+=n}
 return sum
}
func main(){
 println(ordinary([]int{1,2},4))
 a:=[]int{1,2};b:=[]byte{3,4}
 println(len(recycle(a,2)),len(recycle(b,2)))
}
`
	const ordinaryRange="for _,n:=range s{sum+=n}"
	if strings.Count(source,ordinaryRange)!=1{t.Fatal("missing exact ordinary range fixture")}
	t.Run("ordinary-value-range",func(t *testing.T){
		checkTypedIRPlainScalarSlotsGenericFrames(t,source,1)
	})
	t.Run("scalar-only-old-asset",func(t *testing.T){
		// Preserve the same generic specializations and ordinary scalar
		// operations, but remove the independent value-range candidate.
		withoutRange:=strings.Replace(source,ordinaryRange,"for range s{sum++}",1)
		checkTypedIRPlainScalarSlotsGenericFrames(t,withoutRange,0)
	})
}

func checkTypedIRPlainScalarSlotsGenericFrames(t *testing.T,source string,wantRanges int) {
	t.Helper()
	p:=typedIRStringIndexTestProgram(t,source)
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil||q.familyBindings==nil||q.familyBindings.Graph==nil{
		t.Fatal("actual mixed generic and ordinary source",err)
	}
	e:=irRustEmitter{p:p,interfaces:q}
	e.plainScalarEnabled=typedIRPlainScalarCommand(e)
	if !e.plainScalarEnabled{t.Fatal("actual mixed ordinary command scope")}
	type sample struct{f *IRFunction; sym IRSymbolID; val IRValueID; generic bool}
	var samples []sample
	genericCount,ordinaryCount:=0,0
	b:=q.familyBindings
	for _,f:=range p.Functions{
		if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
		name:=f.Decl.Name.Name
		if name!="recycle"&&name!="ordinary"{continue}
		inst:=b.Graph.Instance(f.Instance)
		if inst==nil||inst.Decl!=f.Decl||b.functions[f.Instance]!=f.Symbol||len(f.Params)!=2{
			t.Fatal("actual checked concrete function binding",name)
		}
		generic:=name=="recycle"
		e.fn=f
		param:=f.Params[1]
		plan:=prepareTypedIRPlainScalarSlots(e)
		if generic{
			genericCount++
			if len(inst.Args)!=1||plan!=nil{
				t.Fatal("concrete generic instance acquired ordinary scalar storage",f.Instance)
			}
		}else{
			ordinaryCount++
			if len(inst.Args)!=0||plan==nil||!plan.owns(p,f,param){
				t.Fatal("genuine ordinary peer lost native scalar storage")
			}
		}
		var matched int
		for _,block:=range f.Blocks{
			for _,op:=range block.Instrs{
				if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1&&
					f.Places[op.Places[0]].Kind==IRPlaceSymbol&&f.Places[op.Places[0]].Symbol==param{
					matched++
					samples=append(samples,sample{f,param,op.Results[0],generic})
				}
			}
		}
		if matched==0{t.Fatal("missing real sampled scalar formal",name)}
	}
	if genericCount!=2||ordinaryCount!=1{t.Fatal("different actual concrete frame census",genericCount,ordinaryCount)}
	if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary mixed emission",err)}
	rust:=string(p.Compiler.files["src/go/main.rs"])
	for _,row:=range samples{
		e.fn=row.f
		marker:="pub fn "+e.unqualified(row.f.Symbol)+"("
		if strings.Count(rust,marker)!=1{t.Fatal("missing unique actual emitted frame",marker)}
		body:=rust[strings.Index(rust,marker):]
		if next:=strings.Index(body[len(marker):],"\npub fn ");next>=0{body=body[:len(marker)+next]}
		old:=e.value(row.val)+" = ("+e.local(row.sym)+").load();"
		native:=e.value(row.val)+" = "+e.local(row.sym)+".clone();"
		if row.generic{
			if len(typedIRImmediateSliceRangeReadRow.FindAllStringIndex(body,-1))!=0{
				t.Fatal("concrete generic frame acquired a value-range fast path")
			}
			if strings.Count(body,old)!=1||strings.Contains(body,native){
				t.Fatal("existing generic sampled scalar slot spelling changed",old)
			}
		}else{
			if strings.Count(body,native)!=1||strings.Contains(body,old){
				t.Fatal("actual ordinary peer did not retain the scalar fast path",native)
			}
			if len(typedIRImmediateSliceRangeReadRow.FindAllStringIndex(body,-1))!=wantRanges{
				t.Fatal("wrong actual range row count in ordinary peer",wantRanges)
			}
		}
	}
	// The value-range asset is selected only by the genuine ordinary
	// frame; scalar-only and generic frames cannot select it themselves.
	if len(typedIRImmediateSliceReadRow.FindAllStringIndex(rust,-1))!=0||
		len(typedIRImmediateSliceRangeReadRow.FindAllStringIndex(rust,-1))!=wantRanges{
		t.Fatal("unexpected actual immediate read/range census",wantRanges)
	}
	want:=genericMemoryRuntime
	if wantRanges!=0{
		var ok bool
		want,ok=typedIRImmediateSliceReadRuntime(want)
		if !ok{t.Fatal("missing exact direct read runtime predecessor")}
		want,ok=typedIRImmediateSliceRangeReadRuntime(want)
		if !ok{t.Fatal("missing exact range runtime")}
	}
	if string(p.Compiler.files["src/go_memory.rs"])!=want{
		t.Fatal("wrong exact memory runtime for actual scalar/range census",wantRanges)
	}
}
