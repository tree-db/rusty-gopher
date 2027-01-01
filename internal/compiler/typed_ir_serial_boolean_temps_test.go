package compiler

import (
	"go/types"
	"runtime"
	"strings"
	"testing"
)

// The loop's second operand must not execute for an empty descriptor;
// unrelated source bool storage, an alias store and two concrete generic
// frames remain on their own existing storage paths.
const typedIRSerialBooleanTempFixture = `package main
var trace int
func guard(n int) int {trace=trace*10+1;return n}
func sample(s []byte,i int,p *bool)byte{trace=trace*10+2;if *p{s[i]=11};return s[i]}
func scan(s []byte,p *bool)int{
 n:=0
 for n<len(s)&&s[n]!=0{n++}
 if guard(n)<len(s)&&sample(s,n,p)!=255{trace=trace*10+3}
 if n==0||guard(n)==99{trace=trace*10+4}
 return n
}
func generic[T any](s []byte,i int,unused T)int{
 if i<len(s)&&s[i]!=0{return 1}
 return 0
}
func main(){
 s:=[]byte{7,8,0,9};flag:=true;p:=&flag
 trace=0;n:=scan(s,p);println(n,trace,s[2],*p)
 *p=false;var none []byte
 trace=0;n=scan(none,p);println(n,trace,*p)
 a:=generic(s,0,1);b:=generic(s,4,true);println(a,b)
}
`
const typedIRSerialBooleanTempExpected = `2 1231 11 true
0 14 false
1 0
`

func TestTypedIRSerialBooleanTempsSource(t *testing.T) {
	p:=typedIRStringIndexTestProgram(t,typedIRSerialBooleanTempFixture)
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil{t.Fatal("actual ordinary short-circuit source",err)}
	e:=irRustEmitter{p:p,interfaces:q}
	e.plainScalarEnabled=typedIRPlainScalarCommand(e)
	e.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(e)
	if e.plainScalarBoolTemps==nil{t.Fatal("missing actual serial temporary storage proof")}
	planFor:=func(f *IRFunction)*typedIRPlainScalarSlots{x:=e;x.fn=f;return prepareTypedIRPlainScalarSlots(x)}
	var scan *IRFunction
	var slots []IRSymbolID
	generics:=map[*IRFunction][]IRSymbolID{}
	var flag IRSymbolID
	untyped:=types.Typ[types.UntypedBool]
	for _,f:=range p.Functions{
		if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
		for _,id:=range f.Locals{
			sym:=p.Symbols[id]
			switch f.Decl.Name.Name{
			case "scan":
				if sym.Object==nil&&types.Identical(p.Types[sym.Type].Go,untyped){
					scan=f;slots=append(slots,id)
					if !planFor(f).owns(p,f,id){t.Fatal("genuine compiler-only bool join missed",id)}
				}
			case "generic":
				if sym.Object==nil&&types.Identical(p.Types[sym.Type].Go,untyped){
					generics[f]=append(generics[f],id)
					if planFor(f).owns(p,f,id){t.Fatal("generic concrete frame acquired serial slot",id)}
				}
			case "main":
				if sym.Object!=nil&&sym.Object.Name()=="flag"{
					flag=id
					if planFor(f).owns(p,f,id){t.Fatal("ordinary addressable typed bool acquired private carrier")}
				}
			}
		}
	}
	if scan==nil||len(slots)!=3||len(generics)!=2||flag==0{t.Fatal("missing actual positive/typed/instantiated compiler cells",slots,len(generics),flag)}
	x:=e;x.fn=scan;id:=slots[0];sym:=p.Symbols[id]
	if len(scan.Params)==0||p.Symbols[scan.Params[0]].Object==nil{t.Fatal("missing actual checked source parameter")}
	p.Symbols[id].Object=p.Symbols[scan.Params[0]].Object
	forged:=planFor(scan)
	p.Symbols[id]=sym
	if forged.owns(p,scan,id){t.Fatal("source-backed object mistaken for compiler-only untyped temp")}
	var place IRPlaceID
	for k,pl:=range scan.Places[1:]{
		if pl.Symbol==id&&e.plainScalarBoolTemps.proof.places[scan][pl.ID]{
			if pl.ID!=IRPlaceID(k+1){t.Fatal("different physical place")}
			place=pl.ID;break
		}
	}
	if place==0||!e.plainScalarBoolTemps.place(x,scan.Places[place]){t.Fatal("missing actual certified physical symbol place")}
	old:=scan.Places[place]
	scan.Places[place].Span=p.Symbols[slots[1]].Span // same-type real sibling source span
	forged=planFor(scan)
	scan.Places[place]=old
	if forged.owns(p,scan,id){t.Fatal("same-type copied place retarget ignored actual source span")}
	found:=false
	for bi:=range scan.Blocks[1:]{b:=&scan.Blocks[bi+1];for ii:=range b.Instrs{
		op:=&b.Instrs[ii]
		if op.Op!=IRLoad||len(op.Places)!=1||scan.Places[op.Places[0]].Symbol!=id{continue}
		saved:=op.Op;op.Op=IRAddress
		forged=planFor(scan)
		op.Op=saved;found=true
		if forged.owns(p,scan,id){t.Fatal("copied temporary address acquisition not rejected")}
	}}
	if !found{t.Fatal("missing actual joined result load")}
	p.pureSDKDiagnostic=&typedIRPureSDKDiagnosticSource{}
	blocked:=prepareTypedIRPlainScalarBoolTemps(e) // deliberately retain prior plainScalarEnabled marker
	p.pureSDKDiagnostic=nil
	if blocked!=nil{t.Fatal("stale ordinary marker authorized explicit SDK source")}
	if restored:=planFor(scan);!restored.owns(p,scan,id){t.Fatal("actual restored temp plan")}
	if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary emission",err)}
	body:=string(p.Compiler.files["src/go/main.rs"])
	if body==""{t.Fatal("missing actual ordinary source counterpart")}
	for _,id:=range slots{
		name:=x.local(id)
		if !strings.Contains(body,"let mut "+name+": bool = false;")||
			!strings.Contains(body,name+" = false;")||strings.Contains(body,"("+name+").load()")||
			strings.Contains(body,"("+name+").store(")||strings.Contains(body,name+" = crate::go_memory::Place::new("){
			t.Fatal("actual private short-circuit slot still reallocated/addressable",name)
		}
	}
	for _,ids:=range generics{
		if len(ids)!=1{t.Fatal("different generic temp roster")}
		name:=x.local(ids[0])
		if !strings.Contains(body,"let mut "+name+": crate::go_memory::Place<bool>")||
			!strings.Contains(body,"("+name+").load()"){
			t.Fatal("generic frame physical old carrier changed",name)
		}
	}
	if !strings.Contains(body,"let mut "+x.local(flag)+": crate::go_memory::Place<bool>"){
		t.Fatal("real addressable bool stopped owning existing place")
	}
	derived,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
	if !ok||string(p.Compiler.files["src/go_memory.rs"])!=derived{
		t.Fatal("serial bool storage changed existing direct-read asset selection")
	}
}

// Real distinct frozen-array owner, not a fabricated shared-pointer flag.
// Its compiler-private sibling temporary remains in its original mode;
// this separate serial optimization may not open a second storage owner.
func TestTypedIRSerialBooleanTempsFrozenOwnerRefuses(t *testing.T){
	typedIRErrorsJoinRequireOrdinaryProfile(t,false)
	const source=`package main
type N int
var values [3]N
func worker(out chan<- N){out<-values[1]}
func scan(s []byte)int{n:=0;for n<len(s)&&s[n]!=0{n++};return n}
func main(){
 s:=[]byte{1};println(scan(s))
 for i:=0;i<len(values);i++{values[i]=N(13+i*9)}
 out:=make(chan N);go worker(out);println(<-out,values[2])
}
`
	p:=frozenArrayCheckedPhysicalCommand(t,source)
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil{t.Fatal("genuine ordinary frozen sibling source",err)}
	shared,err:=prepareTypedIRSharedPointers(p,q)
	if err!=nil||shared!=nil{t.Fatal("unexpected shared-pointer ownership",err)}
	frozen:=prepareTypedIRFrozenArrays(p,q,shared)
	if frozen==nil{t.Fatal("missing actual frozen array owner")}
	proof:=prepareTypedIRSharedBoolTemps(p,q)
	armed:=false
	for f,slots:=range proof.slots{
		if f.Decl!=nil&&f.Decl.Name!=nil&&f.Decl.Name.Name=="scan"&&len(slots)==1{armed=true}
	}
	if !armed{t.Fatal("missing actual independently provable local untyped bool sibling")}
	e:=irRustEmitter{p:p,interfaces:q,frozenArrays:frozen}
	e.plainScalarEnabled=typedIRPlainScalarCommand(e)
	if e.plainScalarEnabled||prepareTypedIRPlainScalarBoolTemps(e)!=nil{
		t.Fatal("actual frozen owner acquired serial temporary proof")
	}
}

// This proof shares the exact ordinary scalar command scope, but a
// proven private bool does not issue or select a read asset.
func TestTypedIRSerialBooleanTempsOldAsset(t *testing.T){
	const source = `package main
func check(p *int,n int)int{if *p<n&&n>0{return 1};return 0}
func main(){n:=1;println(check(&n,2))}
`
	p:=typedIRStringIndexTestProgram(t,source)
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil{t.Fatal("genuine ordinary pointer/boolean source",err)}
	e:=irRustEmitter{p:p,interfaces:q}
	e.plainScalarEnabled=typedIRPlainScalarCommand(e)
	e.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(e)
	if e.plainScalarBoolTemps==nil{t.Fatal("missing ordinary private bool proof without a slice read")}
	var names []string
	for f:=range e.plainScalarBoolTemps.symbols{
		x:=e;x.fn=f
		plan:=prepareTypedIRPlainScalarSlots(x)
		for id:=range e.plainScalarBoolTemps.symbols[f]{if plan.owns(p,f,id){names=append(names,x.local(id))}}
	}
	if len(names)!=1{t.Fatal("missing unique actual non-slice private temp")}
	if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
	body:=string(p.Compiler.files["src/go/main.rs"])
	if !strings.Contains(body,"let mut "+names[0]+": bool = false;")||
		strings.Contains(body,"("+names[0]+").load()")||
		len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1))!=0||
		string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime{
		t.Fatal("private bool incorrectly acquired a direct-read runtime or old heap carrier")
	}
}

func TestTypedIRSerialBooleanTempsNativeParity(t *testing.T){
	typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-private-short-circuit",
		func(*testing.T)string{return typedIRSerialBooleanTempFixture},"",typedIRSerialBooleanTempExpected)
}
