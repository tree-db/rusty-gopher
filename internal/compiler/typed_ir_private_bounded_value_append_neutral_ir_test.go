package compiler

// Actual ordinary checked-source/IR neutral bounded private value
// append tests. No mock compiler/control flow, application execution,
// Rust emission or future capacity renderer/heap/provider activation.
import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func typedIRPrivateAppendNeutralActualProgram(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner){
	t.Helper()
	if !strings.HasPrefix(source,"package neutral\n"){t.Fatal("different neutral original source package")}
	// A real ordinary local caller demands gather and its actual
	// capture-free lexical sorting frame; no program is run.
	source=strings.Replace(source,"package neutral\n","package main\n",1)+"\nfunc main(){ println(gather()) }\n"
	p:=diagnosticCheckedCommand(t,source)
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
		GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b)
	if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected neutral local interface roots: %v %v",roots,err)}
	q,err:=inventory.finish()
	if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected neutral dynamic roots: %v %v",roots,err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	if p.dependencyCapsuleInput!=nil||p.manualResourcePlan!=nil||p.Compiler.heapClasses!=""||
		q.familyBindings!=b||q.inventoryPending||b.Program!=p||b.Graph.expanded!=len(b.Graph.instances){
		t.Fatal("different actual ordinary neutral graph or unrequested source grant")
	}
	return p,b,q
}
func typedIRPrivateAppendNeutralActualSite(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRPrivateBoundedValueAppendProof,*typedIRPrivateBoundedValueAppendSite){
	t.Helper()
	proof,err:=prepareTypedIRPrivateBoundedValueAppend(p,b,q)
	if err!=nil||proof==nil{t.Fatalf("actual neutral private bounded value append proof refused: %v",err)}
	if proof.program!=p||proof.bindings!=b||proof.planner!=q||len(proof.sites)!=1{
		t.Fatal("different actual neutral private append proof roster")
	}
	var site *typedIRPrivateBoundedValueAppendSite
	for key,x:=range proof.sites{
		site=x
		if site==nil||site.source==nil||site.function==nil||site.function.Decl==nil||
			site.function.Decl.Name.Name!="gather"||site.function.Symbol!=key.symbol||
			site.block!=key.block||site.index!=key.index||site.actual!=&site.function.Blocks[key.block].Instrs[key.index]||
			site.actual.Op!=IRAppend||site.actual.Spread||len(site.actual.Inputs)!=2||len(site.actual.Results)!=1||
			site.destination!=site.actual.Inputs[0]||site.element!=site.actual.Inputs[1]||site.result!=site.actual.Results[0]||
			site.destinationSymbol==0||site.counterSymbol==0||site.loopBranch==0||len(site.postCalls)!=2{
			t.Fatal("different actual bounded private nonspread sampled append")
		}
		if again,ok:=proof.site(site.function,site.block,site.index);!ok||again!=site{
			t.Fatal("missing actual same checked append site")
		}
	}
	if err=proof.revalidate();err!=nil{t.Fatal(err)}
	return proof,site
}

func TestTypedIRNeutralPrivateBoundedValueAppendActualIR(t *testing.T){
	grouped:=strings.Replace(typedIRPrivateAppendNeutral,"var candidates []ticket","var (\n\t\tcandidates []ticket\n\t)",1)
	grouped=strings.Replace(grouped,"for i := 0; i < 3; i++ {","for i := 1; i < 4; i++ {",1)
	for _,tc:=range []struct{name,source string;start,bound int64}{
		{"ordinary-private-record-slice",typedIRPrivateAppendNeutral,0,3},
		{"grouped-private-record-slice-nonzero-start",grouped,1,4},
	}{
		t.Run(tc.name,func(t *testing.T){
			p,b,q:=typedIRPrivateAppendNeutralActualProgram(t,tc.source)
			proof,site:=typedIRPrivateAppendNeutralActualSite(t,p,b,q)
			if site.source.start!=tc.start||site.source.bound!=tc.bound||site.elementBytes<=0||
				site.postCalls[0].target==nil||site.postCalls[0].target!=site.postCalls[1].target||
				site.postCalls[0].callee!=site.postCalls[1].callee||site.postCalls[0].closure!=site.postCalls[1].closure||
				site.postCalls[0].call==site.postCalls[1].call{
				t.Fatal("different actual bounded loop or repeated same local callable")
			}
			value,err:=proof.receipt()
			if err!=nil{t.Fatal(err)}
			raw,err:=json.Marshal(value)
			if err!=nil{t.Fatal(err)}
			var receipt struct{
				Schema string `json:"schema"`
				CapacityAndGrowthBackingUnobservedOnly bool `json:"capacity_and_growth_backing_unobserved_only"`
				Sites []typedIRPrivateBoundedValueAppendReceiptRow `json:"sites"`
			}
			if err=json.Unmarshal(raw,&receipt);err!=nil{t.Fatal(err)}
			if receipt.Schema!="go2rust-private-bounded-value-append/receipt-v1"||
				!receipt.CapacityAndGrowthBackingUnobservedOnly||len(receipt.Sites)!=1{
				t.Fatal("different actual private append proof receipt schema")
			}
			row:=receipt.Sites[0]
			if row.Function!=site.function.Symbol||row.Instance!=site.function.Instance||
				row.Block!=site.block||row.Instruction!=site.index||row.Start!=tc.start||row.Bound!=tc.bound||
				row.MaximumAppends!=3||row.DestinationSymbol!=site.destinationSymbol||row.CounterSymbol!=site.counterSymbol||
				row.Destination!=site.destination||row.Element!=site.element||row.Result!=site.result||
				row.LoopBranch!=site.loopBranch||row.ElementBytes!=site.elementBytes||
				!row.CapacityAndGrowthBackingUnobserved||len(row.PostGrowthCallables)!=2{
				t.Fatal("different exact actual private append source/IR receipt")
			}
			span:=row.Append.Span
			if span!=site.actual.Span||span.File==0||int(span.File)>=len(p.Files)||span.Start<0||
				span.End<=span.Start||span.End>len(p.Files[span.File].Source){
				t.Fatal("different actual original nonspread call source span")
			}
			file:=p.Files[span.File]
			if row.GoFile!=file.Path||row.GoSHA256!=typedIRManualDigest(file.Source)||
				row.Append.SHA256!=typedIRManualDigest(file.Source[span.Start:span.End])||
				string(file.Source[span.Start:span.End])!="append(candidates, ticket{priority: uint32(3-i), label: [2]byte{byte(i), 1}})"{
				t.Fatal("different actual original nonspread source bytes")
			}
			for j,post:=range row.PostGrowthCallables{
				x:=site.postCalls[j]
				source:=post.Source.Span
				if post.Block!=x.call.block||post.Index!=x.call.index||post.CallableSymbol!=x.callee||
					post.ClosureSymbol!=x.target.Symbol||post.Closure!=x.closure||source.File!=file.ID||
					source.Start<0||source.End<=source.Start||source.End>len(file.Source)||
					post.Source.SHA256!=typedIRManualDigest(file.Source[source.Start:source.End])||
					string(file.Source[source.Start:source.End])!="order(candidates)"{
					t.Fatal("different actual original known synchronous callable source/IR receipt")
				}
			}
		})
	}
}

func TestTypedIRNeutralPrivateBoundedValueAppendActualObserversRefuse(t *testing.T){
	for _,tc:=range []struct{name,old,next string}{
		{"observed-capacity","if i != 1 {","if i != 1 {\n\t\t\t_ = cap(candidates)"},
		{"late-growth","order(candidates)\n\tvar total","order(candidates)\n\tcandidates = append(candidates, ticket{})\n\tvar total"},
		{"unproved-post-callable","order(candidates)\n\tvar total","order(candidates)\n\tunknown(candidates)\n\tvar total"},
	}{
		t.Run(tc.name,func(t *testing.T){
			if strings.Count(typedIRPrivateAppendNeutral,tc.old)!=1{t.Fatal("different exact neutral edit")}
			source:=strings.Replace(typedIRPrivateAppendNeutral,tc.old,tc.next,1)
			if tc.name=="unproved-post-callable"{
				source=strings.Replace(source,"func unknown(_ []ticket) {}","func unknown(items []ticket) { if len(items) == 0 { return } }",1)
			}
			p,b,q:=typedIRPrivateAppendNeutralActualProgram(t,source)
			// All negatives above are valid ordinary checked/lowered
			// Go. The explicit private-capacity theorem must refuse.
			if proof,err:=prepareTypedIRPrivateBoundedValueAppend(p,b,q);err==nil||proof!=nil{
				t.Fatal("unproved actual ordinary source received private capacity-observation waiver")
			}
		})
	}
}

func TestTypedIRNeutralPrivateBoundedValueAppendRefusesChangedActualEdges(t *testing.T){
	// Fresh genuine lowered ordinary source for each test; mutate
	// only a disposable actual post-proof instruction/CFG. No
	// modified IR is emitted or run.
	for _,kind:=range []string{"counter-guard","post-growth-callee","capacity-operation"}{
		t.Run(kind,func(t *testing.T){
			p,b,q:=typedIRPrivateAppendNeutralActualProgram(t,typedIRPrivateAppendNeutral)
			proof,site:=typedIRPrivateAppendNeutralActualSite(t,p,b,q)
			switch kind{
			case "counter-guard":
				term:=&site.function.Blocks[site.loopBranch].Term
				if term.Kind!=IRBranch||len(term.Targets)!=2{t.Fatal("missing actual counted branch")}
				term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
			case "post-growth-callee":
				loc:=site.postCalls[0].call
				call:=&site.function.Blocks[loc.block].Instrs[loc.index]
				if call.Op!=IRCall||call.Callee==0{t.Fatal("missing actual known callable sample")}
				call.Callee=0
			case "capacity-operation":
				changed:=0
				for j:=range site.function.Blocks[1:]{
					block:=&site.function.Blocks[j+1]
					for k:=range block.Instrs{
						i:=&block.Instrs[k]
						if i.Op==IRLen&&i.Span.File==site.function.File&&
							i.Span.Start>=0&&i.Span.End>i.Span.Start&&
							i.Span.End<=len(p.Files[i.Span.File].Source)&&
							string(p.Files[i.Span.File].Source[i.Span.Start:i.Span.End])=="len(candidates)"{
							i.Op=IRCap;changed++
						}
					}
				}
				if changed!=1{t.Fatal("missing actual original post-growth length operation")}
			}
			if err:=proof.revalidate();err==nil{t.Fatal("different actual post-proof source/IR edge revalidated")}
			if next,err:=prepareTypedIRPrivateBoundedValueAppend(p,b,q);err==nil||next!=nil{
				t.Fatal("different actual unchecked source/IR edge earned bounded private append proof")
			}
		})
	}
}
