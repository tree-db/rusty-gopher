package compiler

// Neutral actual ordinary checked graph/IR regressions for the future
// grouped bounded private append theorem. Reuse B's separate checked
// source fixture and the existing ordinary checked/lowered helper.
// No Rust emission, source/provider activation or program execution.
import (
	"strings"
	"testing"
)

func typedIRPrivateAppendPhasesNeutralProgram(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner){
	t.Helper()
	// The existing helper cold-builds a genuine ordinary command
	// calling gather. Its source wrapper demands both original
	// independent private roots in gatherPair; no Go/Rust is run.
	source+="\nfunc gather() uint32 { return gatherPair(true,true)+gatherPair(false,false) }\n"
	return typedIRPrivateAppendNeutralActualProgram(t,source)
}

func typedIRPrivateAppendPhasesNeutralRoots(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(
	*typedIRPrivateBoundedValueAppendPhasesProof,*typedIRPrivateBoundedValueAppendPhasesRoot,*typedIRPrivateBoundedValueAppendPhasesRoot){
	t.Helper()
	proof,err:=prepareTypedIRPrivateBoundedValueAppendPhases(p,b,q)
	if err!=nil||proof==nil{t.Fatalf("actual grouped neutral proof refused: %v",err)}
	if proof.program!=p||proof.bindings!=b||proof.planner!=q||len(proof.roots)!=2||len(proof.sites)!=3{
		t.Fatal("different actual grouped root/site roster")
	}
	var left,right *typedIRPrivateBoundedValueAppendPhasesRoot
	for key,root:=range proof.roots{
		if root==nil||root.source==nil||root.source.base==nil||root.function==nil||
			root.function.Decl==nil||root.function.Decl.Name.Name!="gatherPair"||
			root.function.Symbol!=key.function||root.destinationSymbol!=key.destination||
			root.counterSymbol==0||root.loopBranch==0||root.loopDone==0||root.elementBytes!=8||
			len(root.postCalls)!=1||root.source.base.start!=0||root.source.base.bound!=2{
			t.Fatal("different actual grouped root, counted loop, value record or synchronous caller")
		}
		switch root.source.base.dst.Name(){
		case "left":left=root
		case "right":right=root
		default:t.Fatal("different actual neutral checked root variable")
		}
		for _,site:=range root.appends{
			if site.actual.Op!=IRAppend||site.actual.Spread||len(site.actual.Inputs)!=2||len(site.actual.Results)!=1||
				site.actual.Inputs[0]!=site.destination||site.actual.Inputs[1]!=site.element||site.actual.Results[0]!=site.result||
				site.actual!=&root.function.Blocks[site.location.block].Instrs[site.location.index]{
				t.Fatal("different actual grouped nonspread sampled append")
			}
			same,owner,ok:=proof.site(root.function,site.location.block,site.location.index)
			if !ok||same!=site||owner!=root{t.Fatal("missing same actual checked grouped append site")}
		}
	}
	if left==nil||right==nil||left==right||left.destinationSymbol==right.destinationSymbol||
		left.function!=right.function||left.counterSymbol!=right.counterSymbol||left.loopBranch!=right.loopBranch||
		left.loopDone!=right.loopDone||left.source.maximum!=3||right.source.maximum!=2||
		len(left.appends)!=2||left.appends[0].source.afterLoop||!left.appends[1].source.afterLoop||left.prefix!=nil||
		len(right.appends)!=1||right.appends[0].source.afterLoop||right.prefix==nil||
		left.postCalls[0].callee!=right.postCalls[0].callee||left.postCalls[0].closure!=right.postCalls[0].closure||
		left.postCalls[0].target==nil||left.postCalls[0].target!=right.postCalls[0].target||
		left.postCalls[0].call==right.postCalls[0].call{
		t.Fatal("different grouped growth bound/prefix or two independently sampled same known closure calls")
	}
	x:=right.prefix
	if x.source.ceiling!=1||x.actual.Op!=IRSliceView||x.actual.BoundMask!=2||
		len(x.actual.Inputs)!=2||len(x.actual.Results)!=1||
		x.actual.Inputs[0]!=x.destination||x.actual.Inputs[1]!=x.minimumResult||
		x.actual.Results[0]!=x.result||x.actualLength.Op!=IRLen||
		x.actualLength.Inputs[0]!=x.lengthBase||x.actualLength.Results[0]!=x.lengthResult||
		x.actualMinimum.Op!=IRCall||x.actualMinimum.Inputs[1]!=x.lengthResult||
		x.actualMinimum.Results[0]!=x.minimumResult||x.destination==x.lengthBase||
		x.actual!=&right.function.Blocks[x.location.block].Instrs[x.location.index]||
		x.actualLength!=&right.function.Blocks[x.length.block].Instrs[x.length.index]||
		x.actualMinimum!=&right.function.Blocks[x.minimum.block].Instrs[x.minimum.index]{
		t.Fatal("different actual checked same current private header min/len/prefix SSA")
	}
	if prefix,owner,ok:=proof.prefixSite(right.function,x.location.block,x.location.index);!ok||prefix!=x||owner!=right{
		t.Fatal("missing actual grouped private prefix binding")
	}
	if err:=proof.revalidate();err!=nil{t.Fatal(err)}
	return proof,left,right
}

func TestTypedIRNeutralGroupedPrivateAppendPhasesActualIR(t *testing.T){
	p,b,q:=typedIRPrivateAppendPhasesNeutralProgram(t,typedIRNeutralPrivateAppendPhases)
	proof,left,right:=typedIRPrivateAppendPhasesNeutralRoots(t,p,b,q)
	// Existing explicit v1 rejects this genuinely later append and
	// prefix source. The new proof cannot weaken that old boundary.
	if older,err:=prepareTypedIRPrivateBoundedValueAppend(p,b,q);err==nil||older!=nil{
		t.Fatal("grouped late growth/prefix unexpectedly admitted by old explicit v1")
	}
	receipt,err:=proof.receipt()
	if err!=nil||receipt==nil||receipt.Schema!="go2rust-private-bounded-value-append-phases/receipt-v1"||
		!receipt.CapacityAndGrowthBackingUnobservedOnly||len(receipt.Roots)!=2{
		t.Fatalf("different actual grouped source/SSA receipt: %v",err)
	}
	for _,row:=range receipt.Roots{
		root:=left
		if row.DestinationSymbol==right.destinationSymbol{root=right}
		if row.DestinationSymbol!=root.destinationSymbol||row.Function!=root.function.Symbol||
			row.Instance!=root.function.Instance||row.CounterSymbol!=root.counterSymbol||
			row.MaximumLength!=root.source.maximum||row.Start!=0||row.Bound!=2||row.ElementBytes!=8||
			row.LoopBranch!=root.loopBranch||row.LoopDone!=root.loopDone||
			len(row.Appends)!=len(root.appends)||len(row.PostGrowthCallables)!=1{
			t.Fatal("different actual grouped per-root source/SSA receipt")
		}
		file:=p.Files[root.function.File]
		region:=func(s typedIRPrivateAppendPhysicalSource,want string){
			if s.Span.File!=file.ID||s.Span.Start<0||s.Span.End<=s.Span.Start||s.Span.End>len(file.Source)||
				s.SHA256!=typedIRManualDigest(file.Source[s.Span.Start:s.Span.End])||
				string(file.Source[s.Span.Start:s.Span.End])!=want{
				t.Fatalf("different exact physical original region for %q",want)
			}
		}
		if row.GoFile!=file.Path||row.GoSHA256!=typedIRManualDigest(file.Source){
			t.Fatal("different actual original grouped append source owner")
		}
		for j,s:=range row.Appends{
			actual:=root.appends[j]
			if s.Block!=actual.location.block||s.Index!=actual.location.index||
				s.Call.Span!=actual.actual.Span||s.AfterLoop!=actual.source.afterLoop||
				s.Destination!=actual.destination||s.Element!=actual.element||s.Result!=actual.result{
				t.Fatal("different actual physical append site receipt")
			}
			if root==left&&j==0{
				region(s.Call,"append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})")
			}else if root==left{
				region(s.Call,"append(left, packet{priority: 9, label: [2]byte{9, 1}})")
			}else{
				region(s.Call,"append(right, packet{priority: uint32(slot+3), label: [2]byte{byte(slot), 2}})")
			}
		}
		if root==left{
			region(row.PostGrowthCallables[0].Source,"order(left)")
			if row.Prefix!=nil{t.Fatal("unexpected left prefix receipt")}
		}else{
			region(row.PostGrowthCallables[0].Source,"order(right)")
			x:=row.Prefix
			if x==nil||x.View.Span!=right.prefix.actual.Span||x.Minimum.Span!=right.prefix.actualMinimum.Span||
				x.Length.Span!=right.prefix.actualLength.Span||x.Ceiling!=1||x.CeilingValue!=right.prefix.actualMinimum.Inputs[0]||
				x.Destination!=right.prefix.destination||
				x.LengthBase!=right.prefix.lengthBase||x.LengthResult!=right.prefix.lengthResult||
				x.MinimumResult!=right.prefix.minimumResult||x.Result!=right.prefix.result{
				t.Fatal("different actual physical prefix/length/minimum receipt")
			}
			region(x.Assignment,"right = right[:min(1, len(right))]")
			region(x.View,"right[:min(1, len(right))]")
			region(x.Minimum,"min(1, len(right))")
			region(x.Length,"len(right)")
		}
	}
}

func TestTypedIRNeutralGroupedPrivateAppendPhasesSourceActualRefusals(t *testing.T){
	for _,tc:=range []struct{name,old,next string}{
		{"capacity","order(left)\n\torder(right)","order(left)\n\torder(right)\n\t_ = cap(left)"},
		{"prefix-cross-root","right = right[:min(1, len(right))]","right = right[:min(1, len(left))]"},
		{"append-after-prefix","right = right[:min(1, len(right))]","right = right[:min(1, len(right))]\n\t\tright = append(right, packet{})"},
	}{
		t.Run(tc.name,func(t *testing.T){
			if strings.Count(typedIRNeutralPrivateAppendPhases,tc.old)!=1{t.Fatal("different neutral edit")}
			source:=strings.Replace(typedIRNeutralPrivateAppendPhases,tc.old,tc.next,1)
			p,b,q:=typedIRPrivateAppendPhasesNeutralProgram(t,source)
			if proof,err:=prepareTypedIRPrivateBoundedValueAppendPhases(p,b,q);err==nil||proof!=nil{
				t.Fatal("unproved valid checked ordinary phase source received future grouped proof")
			}
		})
	}
}

func TestTypedIRNeutralGroupedPrivateAppendPhasesActualChangedIRRefuses(t *testing.T){
	// Fresh genuine ordinary graph for each independent disposable
	// mutation. No altered CFG or instruction is emitted or run.
	for _,kind:=range []string{"late-growth-backedge","prefix-minimum-input","prefix-fullslice","sampled-callable"}{
		t.Run(kind,func(t *testing.T){
			p,b,q:=typedIRPrivateAppendPhasesNeutralProgram(t,typedIRNeutralPrivateAppendPhases)
			proof,left,right:=typedIRPrivateAppendPhasesNeutralRoots(t,p,b,q)
			switch kind{
			case "late-growth-backedge":
				late:=left.appends[1].location.block
				term:=&left.function.Blocks[late].Term
				if len(term.Targets)==0{t.Fatal("missing actual late append outgoing CFG edge")}
				term.Targets=append([]IRBlockID(nil),term.Targets...)
				term.Targets[0]=late
			case "prefix-minimum-input":
				i:=right.prefix.actualMinimum
				i.Inputs=append([]IRValueID(nil),i.Inputs...)
				i.Inputs[1]=i.Inputs[0]
			case "prefix-fullslice":
				right.prefix.actual.BoundMask=6
			case "sampled-callable":
				loc:=left.postCalls[0].call
				i:=&left.function.Blocks[loc.block].Instrs[loc.index]
				if i.Op!=IRCall||i.Callee==0{t.Fatal("missing actual local callable sample")}
				i.Callee=0
			}
			if err:=proof.revalidate();err==nil{t.Fatal("different actual grouped proof accepted")}
			if fresh,err:=prepareTypedIRPrivateBoundedValueAppendPhases(p,b,q);err==nil||fresh!=nil{
				t.Fatal("changed actual independently checked/lowered phase IR received a new proof")
			}
		})
	}
}
