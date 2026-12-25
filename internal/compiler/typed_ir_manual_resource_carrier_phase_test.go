package compiler

// Neutral physical carrier capture/asset phase regression. Use actual
// ordinary Go checker, graph, IRComposite and IRReturn and the real Rust
// instruction/terminator renderer. The test-only capture state exercises
// only the physical receipt seam, never a fabricated resource/provider
// admission or whole application/Rust code execution.
import (
	"runtime"
	"strings"
	"testing"
)

const typedIRNeutralCarrierPhysicalSource = `package main
type record struct { data []byte; scalar uint16 }
func wrap(buf []byte) record {
	n := record{data: buf}
	n.scalar = 7
	return n
}
func main() {
	n := wrap([]byte{3, 4})
	println(n.scalar)
}
`

func typedIRNeutralCarrierPhysicalProgram(t *testing.T)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,*IRFunction){
	t.Helper()
	p:=diagnosticCheckedCommand(t,typedIRNeutralCarrierPhysicalSource)
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
		GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b)
	if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected neutral interface roots: %v %v",roots,err)}
	q,err:=inventory.finish()
	if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected neutral dynamic roots: %v %v",roots,err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	var wrap *IRFunction
	for _,f:=range p.Functions{
		if f.Decl!=nil&&f.Decl.Name.Name=="wrap"{
			if wrap!=nil{t.Fatal("duplicate actual neutral original wrap")}
			wrap=f
		}
	}
	if wrap==nil||wrap.Closure!=0||wrap.InitOwner||wrap.File==0||
		int(wrap.File)>=len(p.Files)||p.Function(wrap.Symbol)!=wrap||
		p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.manualResourcePlan!=nil{
		t.Fatal("different actual ordinary neutral carrier source")
	}
	return p,b,q,wrap
}

func TestTypedIRManualResourceCarrierPhysicalAssetAfterBodies(t *testing.T){
	// The same predicate is on the real production early module and
	// late physical asset calls. Scalar output remains early-only.
	if !typedIRManualResourceAssetPhase(false,false)||typedIRManualResourceAssetPhase(false,true)||
		typedIRManualResourceAssetPhase(true,false)||!typedIRManualResourceAssetPhase(true,true){
		t.Fatal("different actual resource asset phase partition")
	}
	p,b,q,fn:=typedIRNeutralCarrierPhysicalProgram(t)
	file:=p.Files[fn.File]
	var construct,returned typedIRManualResourceCarrierSite
	var nc,nr int
	for _,block:=range fn.Blocks[1:]{
		for j,i:=range block.Instrs{
			if i.Op!=IRComposite{continue}
			nc++
			if len(i.Results)!=1||len(i.Inputs)!=1||len(i.CompositeKeys)!=1||
				len(i.CompositeKeys[0])!=1||i.CompositeKeys[0][0]!=0{
				t.Fatal("different actual neutral keyed record construction")
			}
			construct=typedIRManualResourceCarrierSite{Role:"construct_record_view",Function:fn.Symbol,
				Instance:fn.Instance,Block:block.ID,Index:j,GoSpan:i.Span,GoFile:file.Path,
				GoSHA256:typedIRManualDigest(file.Source),FieldOrdinal:0,Value:i.Results[0]}
		}
		if block.Term.Kind==IRReturn{
			nr++
			if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{
				t.Fatal("different actual neutral record return")
			}
			id:=block.Term.Inputs[0]
			var place IRPlaceID
			for _,bb:=range fn.Blocks[1:]{for _,ins:=range bb.Instrs{
				if ins.Op==IRLoad&&len(ins.Results)==1&&ins.Results[0]==id&&len(ins.Places)==1{
					if place!=0{t.Fatal("duplicate actual neutral return producer")}
					place=ins.Places[0]
				}
			}}
			if place==0{t.Fatal("missing actual neutral returned local record Place")}
			returned=typedIRManualResourceCarrierSite{Role:"return_local_record_view",Function:fn.Symbol,
				Instance:fn.Instance,Block:block.ID,Index:len(block.Instrs),GoSpan:block.Term.Span,
				GoFile:file.Path,GoSHA256:typedIRManualDigest(file.Source),FieldOrdinal:-1,Value:id,Place:place}
		}
	}
	if nc!=1||nr!=1{t.Fatal("different actual neutral carrier instruction/terminator census")}
	for _,x:=range []struct{row typedIRManualResourceCarrierSite;source string}{
		{construct,"record{data: buf}"},{returned,"return n"},
	}{
		span:=x.row.GoSpan
		if span.File!=file.ID||span.Start<0||span.End<=span.Start||span.End>len(file.Source)||
			string(file.Source[span.Start:span.End])!=x.source{
			t.Fatal("different actual neutral carrier original physical source span")
		}
	}

	// There is deliberately no resource plan/input, startup or provider
	// selection in this ordinary unit. Install ONLY the actual physical
	// capture bookkeeping state for the two already checked/lowered
	// original instruction/terminator rows. All code below still uses
	// the real production physical capture and ordinary Rust renderer.
	r:=&preparedTypedIRDependencyCapsules{program:p,bindings:b,planner:q,started:true}
	carrier:=&typedIRManualResourceCarriers{receipt:typedIRManualResourceCarrierReceipt{
		Sites:[]typedIRManualResourceCarrierSite{construct,returned}}}
	state:=&typedIRManualResourceCarrierPhysicalState{program:r,carrier:carrier,
		expected:map[typedIRDependencyCapsuleSiteKey]typedIRManualResourceCarrierSite{
			{construct.Function,construct.Block,construct.Index}:construct,
			{returned.Function,returned.Block,returned.Index}:returned,
		},emitted:map[typedIRDependencyCapsuleSiteKey]typedIRManualResourceCarrierPhysicalSite{}}
	r.carrierPhysical=state
	p.dependencyCapsuleProgram=r
	if p.dependencyCapsuleInput!=nil||p.manualResourcePlan!=nil||r.resource!=nil{
		t.Fatal("neutral capture unexpectedly received resource admission")
	}
	if rows,err:=state.receipt();err==nil||len(rows)!=0||
		!strings.Contains(err.Error(),"incomplete actual resource carrier physical receipt"){
		t.Fatal("early nonempty carrier receipt did not refuse zero physical sites")
	}
	e:=irRustEmitter{p:p,interfaces:q}
	prefix:="// neutral existing counterpart prefix\n"
	capture:=&typedIRDependencyCapsuleCallEmission{program:r,function:fn,file:fn.File,
		functionStart:len(prefix),rustSymbol:e.unqualified(fn.Symbol)}
	rendered,err:=e.functionWithCapsuleEmissions(fn,nil,nil,capture)
	if err!=nil{t.Fatal(err)}
	rows,err:=state.receipt()
	if err!=nil||len(rows)!=2||len(state.emitted)!=len(state.expected){
		t.Fatalf("complete actual rendered instruction/terminator receipt missing: %v",err)
	}
	raw:=[]byte(prefix+rendered)
	for j,row:=range rows{
		want:=[]typedIRManualResourceCarrierSite{construct,returned}[j]
		path,err:=typedIRDependencyCapsuleRustPath(p,fn.File)
		if err!=nil||row.typedIRManualResourceCarrierSite!=want||row.CallerRustSymbol!=capture.rustSymbol||
			row.RustFile!=path||row.RustStart<len(prefix)||row.RustEnd<=row.RustStart||
			row.RustEnd>len(raw)||row.RustSHA256!=typedIRManualDigest(raw[row.RustStart:row.RustEnd])||
			row.Terminator!=(j==1){
			t.Fatal("different actual captured original carrier Rust physical byte interval")
		}
		if j>0&&rows[j-1].RustEnd>row.RustStart{t.Fatal("overlapping actual neutral carrier bytes")}
	}
	// A late phase cannot pass a physically incomplete receipt either.
	// Drop only the actual returned terminator row from this disposable
	// capture; no altered emitted code or application is run.
	delete(state.emitted,typedIRDependencyCapsuleSiteKey{returned.Function,returned.Block,returned.Index})
	if rows,err=state.receipt();err==nil||len(rows)!=0{
		t.Fatal("missing actual returned terminator accepted at late asset phase")
	}
	if p.dependencyCapsuleInput!=nil||p.manualResourcePlan!=nil||r.resource!=nil{
		t.Fatal("source-only physical seam invented a resource grant")
	}
}
