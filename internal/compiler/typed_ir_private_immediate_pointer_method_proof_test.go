package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Test-only private planning prerequisite. No emitter hook, no runtime
// change, no permission to admit an otherwise unsupported method.
const rgImmediatePointerMethodSource = `package main

type Counter struct {
	value int
	next *Counter
}

func (c *Counter) bump() int {
	c.value++
	return c.value
}

func (c *Counter) read() int {
	if c == nil {
		return -1
	}
	return c.value
}

func (c Counter) copyRead() int {
	return c.value
}

func step(c *Counter) int {
	return c.next.bump()
}

func relay(f func() int) int {
	return f()
}

func main() {
	p := &Counter{value: 4}
	q := &Counter{value: 7}
	p.next = q
	a := p.bump()
	b := step(p)
	c := p.read()
	var none *Counter
	d := none.read()
	old := p
	saved := p.bump
	p = q
	e := relay(saved)
	z := q.copyRead()
	original, current := old.value, p.value
	println(a, b, c, d, e, z, original, current)
}
`
const rgImmediatePointerMethodAdverseSource = `package main

type Counter struct { value int }
func (c *Counter) add(v int) int { c.value += v; return c.value }
func (c *Counter) bump() { c.value++ }
func change(p **Counter, next *Counter) int { *p = next; return 2 }
func main() {
	p := &Counter{value: 4}
	q := &Counter{value: 7}
	old := p
	sampled := p
	result := sampled.add(change(&p,q))
	defer old.bump()
	println(result,old.value,q.value,p==q)
}
`

type rgImmediatePointerMethodSite struct {
	owner, target *IRFunction
	form, call typedIRStaticCallablePosition
	receiver, callable IRValueID
	formOp, callOp IRInstr
	legacyForm, legacyCall string
}

func rgImmediatePointerMethodOrdinary(p *IRProgram, q *typedIRInterfacePlanner) bool {
	if p == nil || p.Compiler == nil || p.Entry == 0 || p.IntBits != 64 ||
		q == nil || q.program != p || q.inventoryPending ||
		q.familyBindings == nil || q.familyBindings.Program != p || q.familyBindings.Graph == nil ||
		q.stock == nil || !q.stock.matches(p,q) || q.stock.bindings != q.familyBindings ||
		len(q.stock.initializationActions()) != 0 ||
		!typedIRPlainScalarCommand(irRustEmitter{p:p, interfaces:q}) ||
		p.StockProfile == nil || p.StockProfile.GoVersion != "go1.26.3" ||
		p.StockProfile.GoOS != "linux" || p.StockProfile.GoArch != "amd64" ||
		p.StockProfile.GoAMD64 != "v1" || p.StockProfile.GoFlags != "" || p.StockProfile.GoExperiment != "" ||
		p.Compiler.heapProfileName != "" || p.Compiler.heapClasses != "" ||
		p.Compiler.typedIRReadableLocals || p.Compiler.typedIRReadableModules ||
		p.exampleSourceProofMode || p.exampleSourceRoot != nil || p.exampleCapture != nil ||
		p.TestingGoVersion != "" || p.TestingGoRoot != "" || len(p.TestingProfile) != 0 ||
		p.manualManifestPath != "" || len(p.manualInitializerOwners) != 0 ||
		p.constantEarlyReturnExplicitAppend {
		return false
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Symbol != p.Entry || entry.Decl == nil || entry.Decl.Name == nil ||
		entry.Receiver != 0 || entry.Closure != 0 || entry.InitOwner || int(p.Entry) >= len(p.Symbols) {
		return false
	}
	source := p.SourcePackage(entry.Package)
	obj, ok := p.Symbols[p.Entry].Object.(*types.Func)
	if !ok || obj == nil || source == nil || source.Type == nil || source.Info == nil ||
		source.Type.Name() != "main" || obj.Name() != "main" ||
		obj.Pkg() != source.Type || source.Info.Defs[entry.Decl.Name] != obj {
		return false
	}
	g := q.familyBindings.Graph
	if g.archiveCutObservation != nil || g.selectedSourceProgram != nil || g.manualPlan != nil ||
		g.constantEarlyReturnProgram != p || !g.constantEarlyReturnOrdinaryGraph() ||
		g.expanded != len(g.instances) || len(g.instances) == 0 {
		return false
	}
	for n, x := range g.instances {
		if x == nil || x.ID != IRInstanceID(n+1) || x.constantEarlyReturn != nil { return false }
	}
	// No local variable-initialization or package-init effect in this
	// first unhooked storage experiment. Actual ordinary startup remains
	// untouched even if it does not meet this additional constraint.
	for _, pkg := range p.Packages[1:] {
		if pkg.Source == nil || pkg.Source.Info == nil || len(pkg.InitOrder) != 0 ||
			len(pkg.InitFuncs) != 0 || pkg.InitFunction != 0 || len(pkg.Globals) != 0 ||
			len(pkg.Source.Info.InitOrder) != 0 { return false }
	}
	return true
}

func rgImmediatePointerMethodFrame(b *typedIRInstanceBindings, f *IRFunction) bool {
	if b == nil || b.Program == nil || b.Graph == nil || f == nil ||
		f.Symbol == 0 || int(f.Symbol) >= len(b.Program.Symbols) ||
		f.Instance == 0 || f.InitOwner || f.Closure != 0 || f.Decl == nil ||
		f.Decl.Name == nil || f.Body == nil || f.Body != f.Decl.Body ||
		f.ManualAdapter != 0 || f.localResource != nil || f.RangeDeferOwner != 0 ||
		len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		!typedIRStaticCallableFamilyBody(b, f) {
		return false
	}
	p := b.Program
	if p.Function(f.Symbol) != f || b.functions[f.Instance] != f.Symbol { return false }
	inst := b.Graph.Instance(f.Instance)
	src := p.SourcePackage(f.Package)
	obj, ok := p.Symbols[f.Symbol].Object.(*types.Func)
	if !ok || obj == nil || obj.Origin() != obj || inst == nil || inst.ID != f.Instance ||
		inst.External || inst.InitOwner || inst.Origin != obj || inst.Decl != f.Decl ||
		len(inst.Args) != 0 || inst.Signature == nil ||
		src == nil || src.Type == nil || src.Info == nil || inst.Package != src ||
		obj.Pkg() != src.Type || src.Info.Defs[f.Decl.Name] != obj {
		return false
	}
	sig, ok := obj.Type().(*types.Signature)
	if !ok || sig == nil || typedIRParamLen(sig.TypeParams()) != 0 ||
		typedIRParamLen(sig.RecvTypeParams()) != 0 { return false }
	return !((irRustEmitter{p:p,fn:f}).functionHasDefer())
}

// Require both the saved local method form and the existing independent
// indexed static edge (which includes checked source receiver storage
// and chronology). Extra adjacency/shape restrictions are specific to
// this proof; the existing family solver admits different paths.
func rgImmediatePointerMethodProof(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction) map[IRValueID]rgImmediatePointerMethodSite {
	if !rgImmediatePointerMethodOrdinary(p,q) || !rgImmediatePointerMethodFrame(q.familyBindings,f) { return nil }
	b := q.familyBindings
	e := irRustEmitter{p:p, fn:f, interfaces:q}
	if !e.memoryUsesPlaces() { return nil }
	index := newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
	if index == nil { return nil }
	sites := map[IRValueID]rgImmediatePointerMethodSite{}
	for _, block := range f.Blocks[1:] {
		for j, form := range block.Instrs {
			if !typedIRCheckedMethodInstructionShape(form) || form.Receiver != IRReceiverPointer ||
				len(form.FieldPath) != 0 || len(form.SelectCases) != 0 || form.SelectDefault ||
				j+1 >= len(block.Instrs) { continue }
			call := block.Instrs[j+1]
			id := form.Results[0]
			if call.Op != IRCall || call.Callee != id || len(call.Inputs) != 0 ||
				len(call.Results) > 1 || call.Ellipsis || len(call.SelectCases) != 0 || call.SelectDefault ||
				id == 0 || int(id) >= len(f.Values) || f.Values[id].ID != id { continue }
			// The reusable census includes all Inputs, Callee,
			// Places.Base/Index, SelectCases and terminator inputs.
			u := index.base.uses[id]
			if u.forbidden || u.calls != 1 || u.block != block.ID || u.index != j+1 ||
				!reflect.DeepEqual(u.consumer, call) || index.definitions[id] != 1 { continue }
			fp := typedIRStaticCallablePosition{block.ID,j}
			cp := typedIRStaticCallablePosition{block.ID,j+1}
			if index.positions[id] != fp || !index.instructionAt(fp,form) ||
				!index.instructionAt(cp,call) || !index.dominates(fp,cp) { continue }
			edge, err := typedIRCheckedStaticCallableEdgeWithIndex(b,f,call,index)
			if err != nil || edge == nil || edge.bindings != b || edge.caller != f ||
				edge.constructorBlock != block.ID || edge.callBlock != block.ID ||
				edge.constructorIndex != j || edge.callIndex != j+1 ||
				edge.sourceCall == nil || len(edge.sourceCall.Args) != 0 ||
				edge.sourceCall.Ellipsis.IsValid() || edge.discardedResults ||
				edge.ref.Kind != typedIRBoundMethod || edge.ref.DynamicInterface ||
				edge.ref.ReceiverMode != typedIRPointerReceiver ||
				edge.ref.Signature == nil || edge.ref.Signature.Params().Len() != 0 ||
				edge.ref.Signature.Results().Len() != len(call.Results) ||
				edge.ref.Signature.Variadic() { continue }
			// Independently revalidate the real remembered source form.
			target, sig, err := typedIRWorkerLocalMethodWithLookups(b,f,form,index.base.sourceLookup,index.base.resultLookup)
			if err != nil || target == nil || target != edge.target || sig == nil ||
				!types.Identical(sig,edge.ref.Signature) ||
				!rgImmediatePointerMethodFrame(b,target) ||
				!typedIRRecursiveCheckedReceiver(b,target) ||
				target.Receiver == 0 || int(target.Receiver) >= len(p.Symbols) { continue }
			saved := b.workerLocalMethodSites[f][id]
			selector, ok := ast.Unparen(edge.sourceCall.Fun).(*ast.SelectorExpr)
			if !ok || saved == nil || saved.selector != selector ||
				saved.block != block.ID || saved.instructionIndex != j ||
				!typedIRSameCheckedMethodInstruction(saved.instruction,form) ||
				!typedIRSameBoundMethodRef(saved.ref,edge.ref) { continue }
			receiver := form.Inputs[0]
			recvType := typedIRMethodSiteValueType(p,f,receiver)
			if recvType == nil { continue }
			_, ptr := types.Unalias(recvType).(*types.Pointer)
			if !ptr || !typedIRMethodSiteIdentical(recvType,edge.ref.DeclaredReceiver) ||
				!typedIRMethodSiteIdentical(recvType,typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)) { continue }
			// The existing source-storage certificate rejoined the
			// full actual receiver operand; additionally pin its
			// final producer immediately before formation here.
			producer, ok := index.producer(receiver)
			at := index.positions[receiver]
			if !ok || len(producer.Results) != 1 || producer.Results[0] != receiver ||
				at.block != fp.block || at.index+1 != fp.index ||
				!index.dominates(at,fp) { continue }
			if len(call.Results) == 1 {
				result := typedIRMethodSiteValueType(p,f,call.Results[0])
				basic, ok := result.(*types.Basic)
				if !ok || (basic.Kind() != types.Int && basic.Kind() != types.Bool) { continue }
			}
			// Test-only exact legacy renderer witness. The proposed
			// future storage proof may replace only these exact rows,
			// retaining a separate receiver sample across PC arms.
			oldForm, err := e.callableConstructor(form)
			if err != nil { continue }
			oldCall, err := e.callableIndirect(call)
			if err != nil { continue }
			wantForm := fmt.Sprintf("%s = { let _g_receiver = %s.clone(); crate::go_callable::Func::new(move |(): ()| %s(_g_receiver.clone())) };\n",
				e.value(id),e.value(receiver),e.symbol(target.Symbol))
			wantCall, err := e.callableAssign(call,e.value(id)+".call_or((), crate::go_callable::nil_call)")
			if err != nil || oldForm != wantForm || oldCall != wantCall { continue }
			sites[id] = rgImmediatePointerMethodSite{owner:f,target:target,form:fp,call:cp,
				receiver:receiver,callable:id,formOp:typedIRMethodSiteCloneInstruction(form),
				callOp:typedIRMethodSiteCloneInstruction(call),legacyForm:oldForm,legacyCall:oldCall}
		}
	}
	return sites
}

func rgImmediatePointerMethodProgram(t *testing.T, source string) (*IRProgram,*typedIRInterfacePlanner) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"go.mod":"module example.test/pointer-method-proof\n\ngo 1.26.0\n","main.go":source} {
		if err := os.WriteFile(filepath.Join(dir,name),[]byte(body),0600); err != nil { t.Fatal(err) }
	}
	p, err := loadTypedIR(dir,".","omit")
	if err != nil || p == nil { t.Fatal("actual ordinary source load",err) }
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || verifyTypedIR(p) != nil { t.Fatal("actual ordinary checked graph",err) }
	return p,q
}

func TestTypedIRPrivateImmediatePointerMethodSourceProof(t *testing.T) {
	t.Setenv("CGO_ENABLED","0")
	typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
	p,q := rgImmediatePointerMethodProgram(t,rgImmediatePointerMethodSource)
	if !rgImmediatePointerMethodOrdinary(p,q) { t.Fatal("actual ordinary pointer method profile") }
	main := p.Function(p.Entry)
	var step *IRFunction
	for _, f := range p.Functions {
		if f != nil && p.Symbols[f.Symbol].Name == "step" { step=f }
	}
	if main == nil || step == nil { t.Fatal("missing real caller frames") }
	mainSites, stepSites := rgImmediatePointerMethodProof(p,q,main),rgImmediatePointerMethodProof(p,q,step)
	if len(mainSites)!=3 || len(stepSites)!=1 { t.Fatal("actual adjacent method pairs",len(mainSites),len(stepSites)) }
	total, retained, copied := 0,0,0
	mainIndex:=newTypedIRStaticCallableIndex(q.familyBindings,main,newTypedIRRecursiveMethodFileIndex(p))
	if mainIndex==nil{t.Fatal("missing actual main use census")}
	var first, later *rgImmediatePointerMethodSite
	for _, block := range main.Blocks[1:] {
		for _, r := range block.Instrs {
			if r.Op != IRMethodRef { continue }
			total++
			site, selected := mainSites[r.Results[0]]
			if selected {
				target := p.Symbols[site.target.Symbol].Object.(*types.Func)
				if target.Name()=="bump" { saved:=site;first=&saved }
				if target.Name()=="read" {
					form:=q.familyBindings.workerLocalMethodSites[main][site.callable]
					if form==nil{t.Fatal("missing real read formation")}
					if base,ok:=ast.Unparen(form.selector.X).(*ast.Ident);ok&&base.Name=="none"{saved:=site;later=&saved}
				}
				continue
			}
			if r.Receiver==IRReceiverCopy {
				u:=mainIndex.base.uses[r.Results[0]];if u.forbidden||u.calls!=1{t.Fatal("different actual copy receiver call")}
				copied++;continue
			}
			if r.Receiver==IRReceiverPointer {
				u:=mainIndex.base.uses[r.Results[0]];if !u.forbidden{t.Fatal("retained bound method lacks actual non-call use")}
				retained++;continue
			}
			t.Fatal("unexpected real method form",r.Receiver)
		}
	}
	if total!=5 || retained!=1 || copied!=1 || first==nil || later==nil ||
		first.form.block!=later.form.block || first.form.index>=later.form.index ||
		main.Values[first.receiver].Type!=main.Values[later.receiver].Type ||
		main.Values[first.callable].Type!=main.Values[later.callable].Type {
		t.Fatal("different actual method/pointer/callable census",total,retained,copied)
	}
	// Copied same-type earlier receiver sample. It remains a valid
	// operand but no longer equals the original checked lowerer receipt.
	form := &main.Blocks[later.form.block].Instrs[later.form.index]
	old := form.Inputs
	form.Inputs=[]IRValueID{first.receiver}
	if err:=verifyTypedIR(p);err!=nil{form.Inputs=old;t.Fatal("same-type copied receiver should be generically valid",err)}
	changed:=rgImmediatePointerMethodProof(p,q,main)
	form.Inputs=old
	if _,ok:=changed[later.callable];ok{t.Fatal("copied receiver acquired source proof")}
	// Copied later actual call consumes the first callable again. The
	// first constructor now has an extra Callee use and the later one
	// has no immediate source call. Neither may be optimized.
	call := &main.Blocks[later.call.block].Instrs[later.call.index]
	oldCallee := call.Callee
	call.Callee=first.callable
	if err:=verifyTypedIR(p);err!=nil{call.Callee=oldCallee;t.Fatal("same-type copied callable should be generically valid",err)}
	changed=rgImmediatePointerMethodProof(p,q,main)
	call.Callee=oldCallee
	if _,ok:=changed[first.callable];ok{t.Fatal("multiply used callable acquired source proof")}
	if _,ok:=changed[later.callable];ok{t.Fatal("unconsumed original callable acquired source proof")}
	if err:=verifyTypedIR(p);err!=nil||len(rgImmediatePointerMethodProof(p,q,main))!=3 { t.Fatal("restored actual checked pairs",err) }
	if err:=emitTypedIR(p,q);err!=nil{t.Fatal("existing ordinary renderer",err)}
	// No optimization is installed. Actual old method forms/calls
	// are still present in the normal emitted body.
	body := string(p.Compiler.files["src/go/main.rs"])
	if body==""{t.Fatal("missing existing source output")}
	for _, m := range []map[IRValueID]rgImmediatePointerMethodSite{mainSites,stepSites} {
		for _, site := range m {
			if !strings.Contains(body,site.legacyForm) || !strings.Contains(body,site.legacyCall) {
				t.Fatal("old exact callable renderer disappeared")
			}
		}
	}
}

func TestTypedIRPrivateImmediatePointerMethodAdverseSource(t *testing.T) {
	t.Setenv("CGO_ENABLED","0")
	typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
	p,q := rgImmediatePointerMethodProgram(t,rgImmediatePointerMethodAdverseSource)
	main := p.Function(p.Entry)
	if main==nil || !rgImmediatePointerMethodOrdinary(p,q) { t.Fatal("missing actual ordinary adverse caller") }
	forms, nonzero, deferred := 0,0,0
	for _, block:=range main.Blocks[1:]{
		for _, i:=range block.Instrs{
			if i.Op==IRMethodRef && i.Receiver==IRReceiverPointer { forms++ }
			if i.Op==IRCall && i.Callee!=0 && len(i.Inputs)==1 { nonzero++ }
			if i.Op==IRDefer && i.Callee!=0 { deferred++ }
		}
	}
	if forms!=2 || nonzero!=1 || deferred!=1 { t.Fatal("different actual nonzero-arg/deferred typed IR", forms,nonzero,deferred) }
	if got:=rgImmediatePointerMethodProof(p,q,main);len(got)!=0{t.Fatal("effectful argument/deferred callable acquired immediate proof")}
	// Independent nonzero-arg control with only the checked defer
	// source statement removed. Do not let the frame's defer veto
	// stand in for the actual argument-bearing call discriminator.
	const deferRow="\tdefer old.bump()\n"
	if strings.Count(rgImmediatePointerMethodAdverseSource,deferRow)!=1{t.Fatal("different adverse source location")}
	argSource:=strings.Replace(rgImmediatePointerMethodAdverseSource,deferRow,"",1)
	p,q=rgImmediatePointerMethodProgram(t,argSource)
	main=p.Function(p.Entry)
	if !rgImmediatePointerMethodOrdinary(p,q)||!rgImmediatePointerMethodFrame(q.familyBindings,main) {t.Fatal("actual independent argument frame not eligible")}
	forms,nonzero=0,0
	for _,block:=range main.Blocks[1:]{for _,i:=range block.Instrs{
		if i.Op==IRMethodRef&&i.Receiver==IRReceiverPointer{forms++}
		if i.Op==IRCall&&i.Callee!=0&&len(i.Inputs)==1{nonzero++}
	}}
	if forms!=1||nonzero!=1||len(rgImmediatePointerMethodProof(p,q,main))!=0 {t.Fatal("actual argument-bearing callable distinction",forms,nonzero)}
}

func TestTypedIRPrivateImmediatePointerMethodVoidBoolProof(t *testing.T){
	t.Setenv("CGO_ENABLED","0")
	typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
	const source=`package main
type Cell struct{ n int }
func(c *Cell) step(){c.n++}
func(c *Cell) ok()bool{return c.n>0}
func main(){x:=&Cell{};x.step();b:=x.ok();n:=x.n;println(b,n)}
`
	p,q:=rgImmediatePointerMethodProgram(t,source)
	main:=p.Function(p.Entry)
	sites:=rgImmediatePointerMethodProof(p,q,main)
	void,boolean:=0,0
	for _,site:=range sites{
		if len(site.callOp.Results)==0{void++}else if len(site.callOp.Results)==1{
			if typ:=typedIRMethodSiteValueType(p,main,site.callOp.Results[0]);types.Identical(typ,types.Typ[types.Bool]){boolean++}
		}
	}
	if len(sites)!=2||void!=1||boolean!=1{t.Fatal("actual void/bool pointer method pairs",len(sites),void,boolean)}
	if err:=emitTypedIR(p,q);err!=nil{t.Fatal("existing ordinary emission",err)}
	body:=string(p.Compiler.files["src/go/main.rs"])
	for _,site:=range sites{if !strings.Contains(body,site.legacyForm)||!strings.Contains(body,site.legacyCall){t.Fatal("missing actual unchanged callable source")}}
}

