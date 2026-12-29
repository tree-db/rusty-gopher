package compiler

import (
	"fmt"
	"go/types"
)

// Canonical stock native owner metadata. The actual selected checker
// package is authority; a spelling, test name or nested constructor AST
// is not. The Source interfaces still use the common D InterfaceValue.
type typedSeededRandOwner struct {
	pkg *types.Package
	source, source64 *types.Named
	rand *types.Named
	ptr *types.Pointer
	newSource, newRand *types.Func
}

// Demand filters are classification only, never a native/provider or
// startup grant. Use actual checked Go objects/types and retain the full
// original stock authenticator for any potential Rand use. The path is
// only a cheap candidate discriminator; identity is rejoined below.
func seededRandDemandPackage(p *IRProgram,pkg *types.Package)*types.Package{
 if p==nil||pkg==nil||!p.StockPaths["math/rand"]||pkg.Path()!="math/rand"||p.packageIDs[pkg]!=0{return nil}
 return pkg
}
func seededRandDemandType(p *IRProgram,t types.Type)*types.Package{
 if t==nil{return nil}
 t=types.Unalias(t)
 if ptr,ok:=t.(*types.Pointer);ok{t=types.Unalias(ptr.Elem())}
 n,ok:=t.(*types.Named)
 if !ok||n.Obj()==nil||n.Obj().Name()!="Rand"{return nil}
 return seededRandDemandPackage(p,n.Obj().Pkg())
}
func seededRandCallDemand(p *IRProgram,i IRInstr)*types.Package{
 if i.Op!=IRCall{return nil}
 fn:=seededRandFunction(p,i.Symbol)
 if fn==nil{return nil}
 return seededRandDemandPackage(p,fn.Pkg())
}
func seededRandJoinDemand(a,b *types.Package)(*types.Package,error){
 if a!=nil&&b!=nil&&a!=b{return nil,fmt.Errorf("typed seeded rand: conflicting actual demanded stock identities")}
 if a!=nil{return a,nil}
 return b,nil
}
func checkedSeededRandDemand(p *IRProgram,demand *types.Package)(*typedSeededRandOwner,error){
 if demand==nil{return nil,nil}
 o,err:=checkedSeededRandOwner(p)
 if err!=nil{return nil,err}
 if o==nil||o.pkg!=demand{return nil,fmt.Errorf("typed seeded rand: different actual demanded stock package identity")}
 return o,nil
}

func checkedSeededRandOwner(p *IRProgram) (*typedSeededRandOwner, error) {
	if p == nil || !p.StockPaths["math/rand"] { return nil, nil }
	seen := map[*types.Package]bool{}
	var queue []*types.Package
	for _, pkg := range p.Packages {
		if pkg.Source != nil && pkg.Source.Type != nil {
			queue = append(queue, pkg.Source.Type)
		}
	}
	var owner *types.Package
	for len(queue) != 0 {
		pkg := queue[0]
		queue = queue[1:]
		if pkg == nil || seen[pkg] { continue }
		seen[pkg] = true
		if pkg.Path() == "math/rand" && p.packageIDs[pkg] == 0 {
			if owner != nil && owner != pkg {
				return nil, fmt.Errorf("typed seeded rand: conflicting checked stock package identities")
			}
			owner = pkg
		}
		queue = append(queue, pkg.Imports()...)
	}
	if owner == nil { return nil, nil }
	named := func(name string) *types.Named {
		obj, _ := owner.Scope().Lookup(name).(*types.TypeName)
		if obj == nil || obj.IsAlias() || obj.Pkg() != owner { return nil }
		t, _ := obj.Type().(*types.Named)
		if t == nil || t.Obj() != obj || t.TypeParams().Len() != 0 { return nil }
		return t
	}
	o := &typedSeededRandOwner{pkg:owner, source:named("Source"), source64:named("Source64"), rand:named("Rand")}
	if o.source == nil || o.source64 == nil || o.rand == nil {
		return nil, fmt.Errorf("typed seeded rand: missing actual stock owner declarations")
	}
	if i, ok := typedIRRuntimeInterface(o.source); !ok || i.NumMethods() != 2 {
		return nil, fmt.Errorf("typed seeded rand: source interface differs")
	} else if j, ok := typedIRRuntimeInterface(o.source64); !ok || j.NumMethods() != 3 || !types.Implements(o.source64, i) {
		return nil, fmt.Errorf("typed seeded rand: Source64 interface differs")
	}
	if _, ok := o.rand.Underlying().(*types.Struct); !ok {
		return nil, fmt.Errorf("typed seeded rand: Rand private storage differs")
	}
	o.ptr = types.NewPointer(o.rand)
	o.newSource, _ = owner.Scope().Lookup("NewSource").(*types.Func)
	o.newRand, _ = owner.Scope().Lookup("New").(*types.Func)
	if !seededRandSignature(o.newSource, nil, []types.Type{types.Typ[types.Int64]}, []types.Type{o.source}) ||
		!seededRandSignature(o.newRand, nil, []types.Type{o.source}, []types.Type{o.ptr}) ||
		o.newSource.Pkg() != owner || o.newRand.Pkg() != owner {
		return nil, fmt.Errorf("typed seeded rand: stock constructor signatures differ")
	}
	return o, nil
}

func seededRandSignature(fn *types.Func, receiver types.Type, params, results []types.Type) bool {
	if fn == nil { return false }
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 ||
		sig.Params().Len() != len(params) || sig.Results().Len() != len(results) {
		return false
	}
	if receiver == nil {
		if sig.Recv() != nil { return false }
	} else if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), receiver) { return false }
	for j, t := range params {
		if !types.Identical(sig.Params().At(j).Type(), t) { return false }
	}
	for j, t := range results {
		if !types.Identical(sig.Results().At(j).Type(), t) { return false }
	}
	return true
}

func (o *typedSeededRandOwner) actualPointer(t types.Type) bool {
	return o != nil && t != nil && types.Identical(types.Unalias(t), o.ptr)
}
func (o *typedSeededRandOwner) actualValue(t types.Type) bool {
	return o != nil && t != nil && types.Identical(types.Unalias(t), o.rand)
}
func (o *typedSeededRandOwner) method(fn *types.Func) *types.Selection {
	if o == nil || fn == nil || fn.Pkg() != o.pkg { return nil }
	sel := types.NewMethodSet(o.ptr).Lookup(fn.Pkg(), fn.Name())
	if sel == nil || len(sel.Index()) != 1 { return nil }
	actual, _ := sel.Obj().(*types.Func)
	if actual == nil || actual.Origin() != fn.Origin() { return nil }
	return sel
}

// F adds this native-provider owner to the common dispatcher after v5.
// Direct calls sample the actual original *Rand, not private Go fields.
func seededRandNativeReceiver(p *IRProgram, ref typedIRCallableRef) (types.Type, bool, error) {
    demand,err:=seededRandJoinDemand(seededRandDemandType(p,ref.ReceiverType),seededRandDemandType(p,ref.DeclaredReceiver))
    if err!=nil{return nil,true,err}
    if ref.Origin!=nil{
        if sig,ok:=ref.Origin.Type().(*types.Signature);ok&&sig.Recv()!=nil{
            demand,err=seededRandJoinDemand(demand,seededRandDemandType(p,sig.Recv().Type()))
            if err!=nil{return nil,true,err}
        }
    }
    if demand==nil{return nil,false,nil}
    o, err := checkedSeededRandDemand(p,demand)
	if err != nil { return nil, true, err }
	if o==nil{return nil,true,fmt.Errorf("typed seeded rand: missing actual demanded receiver owner")}
    if seededRandDemandType(p,ref.ReceiverType)!=nil&&!o.actualPointer(ref.ReceiverType)&&!o.actualValue(ref.ReceiverType)||
        seededRandDemandType(p,ref.DeclaredReceiver)!=nil&&!o.actualPointer(ref.DeclaredReceiver)&&!o.actualValue(ref.DeclaredReceiver){
        return nil,true,fmt.Errorf("typed seeded rand: different actual demanded receiver type")
    }
    if ref.Origin==nil||ref.Origin.Pkg()!=o.pkg||o.method(ref.Origin)==nil{
        return nil,true,fmt.Errorf("typed seeded rand: different actual demanded method identity")
    }
    if !o.actualPointer(ref.ReceiverType)||ref.DynamicInterface||ref.Selection==nil{return nil,false,nil}
	actual, _ := ref.Selection.Obj().(*types.Func)
	if actual == nil || actual.Origin() != ref.Origin.Origin() || len(ref.ReceiverPath) != 0 {
		return nil, true, fmt.Errorf("typed seeded rand: actual native receiver selection differs")
	}
	return o.ptr, true, nil
}

func (e irRustEmitter) seededRandOpaqueType(id IRTypeID) bool {
	if e.p == nil || id == 0 || int(id) >= len(e.p.Types) { return false }
	t := e.p.Types[id].Go
    demand:=seededRandDemandType(e.p,t)
    if demand==nil{return false}
    o, err := checkedSeededRandDemand(e.p,demand)
	if err != nil || o == nil { return false }
	return o.actualPointer(t) || o.actualValue(t)
}
func (e irRustEmitter) seededRandType(id IRTypeID) (string, bool, error) {
	if e.p == nil || id == 0 || int(id) >= len(e.p.Types) { return "", false, nil }
	t := e.p.Types[id].Go
    demand:=seededRandDemandType(e.p,t)
    if demand==nil{return "",false,nil}
    o,err:=checkedSeededRandDemand(e.p,demand)
    if err!=nil{return "",true,err}
    if o!=nil&&o.actualPointer(t){return "crate::go_seeded_rand::RandHandle",true,nil}
    if o!=nil&&o.actualValue(t){return "",true,fmt.Errorf("typed seeded rand: Rand value storage is opaque")}
    return "",true,fmt.Errorf("typed seeded rand: different actual demanded storage type")
}
func (e irRustEmitter) seededRandZero(id IRTypeID) (string, bool, error) {
	t, handled, err := e.seededRandType(id)
	if !handled || err != nil { return "", handled, err }
	return "<"+t+">::default()", true, nil
}
func seededRandValueType(p *IRProgram, fn *IRFunction, id IRValueID) types.Type {
	if p == nil || fn == nil || id == 0 || int(id) >= len(fn.Values) { return nil }
	t := fn.Values[id].Type
	if t == 0 || int(t) >= len(p.Types) { return nil }
	return p.Types[t].Go
}
func seededRandFunction(p *IRProgram, id IRSymbolID) *types.Func {
	if p == nil || id == 0 || int(id) >= len(p.Symbols) { return nil }
	fn, _ := p.Symbols[id].Object.(*types.Func)
	return fn
}

// Full actual Source64 method-set keys. A private native rngSource
// has exactly these three methods in the pinned stock source. Determine
// keys from exported Go interface method identities, not fallback order.
type seededRandKeys struct{ int63, seed, uint64 typedIRMethodID }
func seededRandSourceKeys(q *typedIRInterfacePlanner, o *typedSeededRandOwner, prepare bool) (seededRandKeys, error) {
	var keys seededRandKeys
	if q == nil || o == nil { return keys, fmt.Errorf("typed seeded rand: missing actual interface planner") }
	keyFor := func(fn *types.Func, sig *types.Signature) (typedIRMethodID, error) {
		if prepare { return q.methodID(fn, sig) }
		name := types.Id(fn.Pkg(), fn.Name())
		for _, m := range q.methods {
			if m.IDName == name && types.Identical(m.Signature, sig) { return m.ID, nil }
		}
		return 0, fmt.Errorf("typed seeded rand: unprepared actual stock method identity")
	}
	bind := func(t types.Type, full bool) (seededRandKeys, error) {
		var out seededRandKeys
		set := types.NewMethodSet(t)
		want := 2
		if full { want = 3 }
		if set.Len() != want { return out, fmt.Errorf("typed seeded rand: unexpected method set cardinality") }
		for j:=0; j<set.Len(); j++ {
			sel := set.At(j)
			fn, _ := sel.Obj().(*types.Func)
			sig := typedIRSignatureWithoutReceiver(sel.Type())
			if fn == nil || fn.Pkg() != o.pkg || sig == nil {
				return out, fmt.Errorf("typed seeded rand: missing actual Source method")
			}
			switch fn.Name() {
			case "Int63":
				if !irStdSignature(sig,false,nil,[]types.Type{types.Typ[types.Int64]}) { return out, fmt.Errorf("typed seeded rand: Int63 signature") }
				id, err := keyFor(fn,sig); if err != nil { return out, err }; out.int63=id
			case "Seed":
				if !irStdSignature(sig,false,[]types.Type{types.Typ[types.Int64]},nil) { return out, fmt.Errorf("typed seeded rand: Seed signature") }
				id, err := keyFor(fn,sig); if err != nil { return out, err }; out.seed=id
			case "Uint64":
				if !full || !irStdSignature(sig,false,nil,[]types.Type{types.Typ[types.Uint64]}) { return out, fmt.Errorf("typed seeded rand: Uint64 signature") }
				id, err := keyFor(fn,sig); if err != nil { return out, err }; out.uint64=id
			default: return out, fmt.Errorf("typed seeded rand: unsupported stock Source method")
			}
		}
		if out.int63==0 || out.seed==0 || full && out.uint64==0 {
			return out, fmt.Errorf("typed seeded rand: incomplete actual Source method set")
		}
		return out,nil
	}
	base,err:=bind(o.source,false)
	if err!=nil{return keys,err}
	keys,err=bind(o.source64,true)
	if err!=nil{return keys,err}
	if keys.int63!=base.int63 || keys.seed!=base.seed || keys.int63==keys.seed ||
		keys.int63==keys.uint64 || keys.seed==keys.uint64 {
		return keys,fmt.Errorf("typed seeded rand: inconsistent shared Source64 keys")
	}
	return keys,nil
}

// Source proof operates only on evaluated typed IR, independent of source
// identity or a constructor nesting shape. It conservatively refuses
// custom/unknown Source inputs and unsupported aliasing/provenance paths.
type seededRandDefinition struct { block IRBlockID; index int; ins IRInstr }
type seededRandSourceProof struct {
	p *IRProgram
	fn *IRFunction
	owner *typedSeededRandOwner
	defs map[IRValueID]seededRandDefinition
	state map[IRValueID]uint8 // 1 visiting, 2 proved, 3 not proved
	reachable map[IRBlockID]bool
	preds map[IRBlockID][]IRBlockID
}

func newSeededRandSourceProof(p *IRProgram, fn *IRFunction, o *typedSeededRandOwner) *seededRandSourceProof {
	if p==nil || fn==nil || o==nil || fn.Entry==0 || int(fn.Entry)>=len(fn.Blocks) { return nil }
	proof:=&seededRandSourceProof{p:p,fn:fn,owner:o,defs:map[IRValueID]seededRandDefinition{},
		state:map[IRValueID]uint8{},reachable:map[IRBlockID]bool{},preds:map[IRBlockID][]IRBlockID{}}
	queue:=[]IRBlockID{fn.Entry}
	for len(queue)!=0 {
		id:=queue[0];queue=queue[1:]
		if id==0 || int(id)>=len(fn.Blocks) || fn.Blocks[id].ID!=id {return nil}
		if proof.reachable[id] {continue}
		proof.reachable[id]=true
		b:=fn.Blocks[id]
		for j,ins:=range b.Instrs {for _,v:=range ins.Results {
			if v==0 || int(v)>=len(fn.Values) {return nil}
			if _,exists:=proof.defs[v];exists{return nil}
			proof.defs[v]=seededRandDefinition{id,j,ins}
		}}
		for _,target:=range b.Term.Targets {
			if target==0||int(target)>=len(fn.Blocks){return nil}
			proof.preds[target]=append(proof.preds[target],id)
			queue=append(queue,target)
		}
	}
	return proof
}

func seededRandPlaceRoot(fn *IRFunction,id IRPlaceID) IRSymbolID {
	for id!=0 && int(id)<len(fn.Places) {
		p:=fn.Places[id]
		if p.Kind==IRPlaceSymbol {return p.Symbol}
		if p.Parent>=id{return 0}
		id=p.Parent
	}
	return 0
}
func seededRandLocalSlot(p *IRProgram,fn *IRFunction,id IRPlaceID) IRSymbolID {
	if id==0||int(id)>=len(fn.Places){return 0}
	place:=fn.Places[id]
	s:=place.Symbol
	if place.Kind!=IRPlaceSymbol||s==0||int(s)>=len(p.Symbols)||p.Symbols[s].Global{return 0}
	has:=false
	for _,local:=range fn.Locals{if local==s{has=true;break}}
	if !has{return 0}
	if fn.Receiver==s{return 0}
	for _,list:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Captures,fn.CapturedCells}{
		for _,other:=range list {if s==other{return 0}}
	}
	return s
}

func (q *seededRandSourceProof) localValue(d seededRandDefinition) bool {
	ins:=d.ins
	if len(ins.Places)!=1||len(ins.Inputs)!=0{return false}
	s:=seededRandLocalSlot(q.p,q.fn,ins.Places[0])
	if s==0{return false}
	stores:=0
	for _,b:=range q.fn.Blocks[1:] {
		if !q.reachable[b.ID]{continue}
		for _,i:=range b.Instrs {
			switch i.Op {
			case IRAddress,IRMakeClosure:
				for _,p:=range i.Places{if seededRandPlaceRoot(q.fn,p)==s{return false}}
			case IRStore:
				for _,p:=range i.Places{
					if seededRandPlaceRoot(q.fn,p)!=s{continue}
					if seededRandLocalSlot(q.p,q.fn,p)!=s||len(i.Places)!=1||len(i.Inputs)!=1||
						!q.prove(i.Inputs[0]){return false}
					stores++
				}
			}
		}
	}
	if stores==0{return false}
	// Definite assignment is a forward must fact over the actual reachable
	// CFG. All reachable stores were already proved to be stock Sources.
	// Declaration/rebind zeroes the local; a source parameter or escaped
	// slot is not treated as a known producer.
	in,out:=map[IRBlockID]bool{},map[IRBlockID]bool{}
	for id:=range q.reachable{in[id]=true;out[id]=true}
	transfer:=func(b IRBlockID, initialized bool, limit int)bool{
		for j,i:=range q.fn.Blocks[b].Instrs{
			if j==limit{break}
			if i.Op==IRDeclare&&i.Symbol==s{initialized=false}
			if i.Op==IRStore&&len(i.Places)==1&&seededRandLocalSlot(q.p,q.fn,i.Places[0])==s{initialized=true}
		}
		return initialized
	}
	changed:=true
	for changed {
		changed=false
		for id:=range q.reachable {
			start:=id!=q.fn.Entry && len(q.preds[id])!=0
			if start{for _,pred:=range q.preds[id]{if !out[pred]{start=false;break}}}
			end:=transfer(id,start,-1)
			if in[id]!=start||out[id]!=end {in[id],out[id]=start,end;changed=true}
		}
	}
	return transfer(d.block,in[d.block],d.index)
}

func (q *seededRandSourceProof) prove(v IRValueID) bool {
	if q==nil||v==0{return false}
	if state:=q.state[v];state!=0{return state==2}
	q.state[v]=1
	d,ok:=q.defs[v]
	if !ok{q.state[v]=3;return false}
	i:=d.ins
	t:=seededRandValueType(q.p,q.fn,v)
	_,isIface:=typedIRRuntimeInterface(t)
	proved:=false
	if isIface {
		switch i.Op {
		case IRCall:
			proved=len(i.Results)==1&&i.Results[0]==v&&i.Callee==0&&
				seededRandFunction(q.p,i.Symbol)==q.owner.newSource&&types.Identical(t,q.owner.source)
		case IRBox:
			if len(i.Inputs)==1&&len(i.Results)==1&&i.Results[0]==v {
				src:=seededRandValueType(q.p,q.fn,i.Inputs[0])
				_,sourceInterface:=typedIRRuntimeInterface(src)
				proved=sourceInterface&&q.prove(i.Inputs[0])
			}
		case IRTypeAssert:
			if len(i.Inputs)==1&&len(i.Results)>0&&i.Results[0]==v {
				target,_:=typedIRRuntimeInterface(t)
				proved=target!=nil&&types.Implements(q.owner.source64,target)&&q.prove(i.Inputs[0])
			}
		case IRLoad:
			proved=q.localValue(d)
		}
	}
	if proved{q.state[v]=2}else{q.state[v]=3}
	return proved
}

// Minimal admitted stock operations. Other actual math/rand methods,
// global convenience functions, custom Source inputs, and Rand private
// value materialization are deliberately not accepted by this provider.
type seededRandCallKind uint8
const (
	seededRandNewSource seededRandCallKind = iota+1
	seededRandNew
	seededRandIntn
	seededRandInt63n
	seededRandUint64
	seededRandSeed
)

func seededRandCall(p *IRProgram, fn *IRFunction, i IRInstr, o *typedSeededRandOwner) (seededRandCallKind,bool,error) {
	if o==nil||i.Op!=IRCall||i.Symbol==0{return 0,false,nil}
	actual:=seededRandFunction(p,i.Symbol)
	if actual==nil||actual.Pkg()!=o.pkg{return 0,false,nil}
	if p.IntBits!=64{return 0,true,fmt.Errorf("typed seeded rand: requires 64-bit stock profile")}
	var kind seededRandCallKind
	var receiver types.Type
	var params,results []types.Type
	switch {
	case actual==o.newSource:
		kind=seededRandNewSource;params=[]types.Type{types.Typ[types.Int64]};results=[]types.Type{o.source}
	case actual==o.newRand:
		kind=seededRandNew;params=[]types.Type{o.source};results=[]types.Type{o.ptr}
	case o.method(actual)!=nil:
		receiver=o.ptr
		switch actual.Name(){
		case "Intn":kind=seededRandIntn;params=[]types.Type{types.Typ[types.Int]};results=[]types.Type{types.Typ[types.Int]}
		case "Int63n":kind=seededRandInt63n;params=[]types.Type{types.Typ[types.Int64]};results=[]types.Type{types.Typ[types.Int64]}
		case "Uint64":kind=seededRandUint64;results=[]types.Type{types.Typ[types.Uint64]}
		case "Seed":kind=seededRandSeed;params=[]types.Type{types.Typ[types.Int64]}
		default:return 0,true,fmt.Errorf("typed seeded rand: stock Rand.%s not yet lowered",actual.Name())
		}
	default:
		return 0,true,fmt.Errorf("typed seeded rand: stock math/rand.%s is outside explicit seeded owner scope",actual.Name())
	}
	if !seededRandSignature(actual,receiver,params,results)||i.Callee!=0||len(i.Places)!=0||
		len(i.FieldPath)!=0||i.Spread||i.Ellipsis||
		(len(i.Results)!=0&&len(i.Results)!=len(results)){
		return 0,true,fmt.Errorf("typed seeded rand: malformed actual stock call")
	}
	inputs:=append([]types.Type(nil),params...)
	if receiver!=nil{inputs=append([]types.Type{receiver},inputs...)}
	if len(i.Inputs)!=len(inputs){return 0,true,fmt.Errorf("typed seeded rand: actual argument arity")}
	for j,want:=range inputs{
		have:=seededRandValueType(p,fn,i.Inputs[j])
		if have==nil||!types.Identical(have,want){return 0,true,fmt.Errorf("typed seeded rand: actual argument type")}
	}
	for j,output:=range i.Results{
		want:=results[j]
		have:=seededRandValueType(p,fn,output)
		if have==nil||!types.Identical(have,want){return 0,true,fmt.Errorf("typed seeded rand: actual result type")}
	}
	if kind==seededRandNew {
		proof:=newSeededRandSourceProof(p,fn,o)
		if proof==nil||!proof.prove(i.Inputs[0]){
			return 0,true,fmt.Errorf("typed seeded rand: New requires an actual proved stock NewSource owner, not custom or unknown Source")
		}
	}
	return kind,true,nil
}

// F's fixed point calls this before final interface method binding.
// The Source factory publishes all three actual method keys; generic
// D interface operations consume the same InterfaceValue normally.
func seededRandNativePlan(q *typedIRInterfacePlanner, fn *IRFunction, i IRInstr) (bool,error) {
	if q==nil||fn==nil{return false,nil}
	demand:=seededRandCallDemand(q.program,i)
    if demand==nil{return false,nil}
    o,err:=checkedSeededRandDemand(q.program,demand)
	if err!=nil{return true,err}
	kind,handled,err:=seededRandCall(q.program,fn,i,o)
	if !handled||err!=nil{return handled,err}
	if kind==seededRandNewSource {
		if _,err=seededRandSourceKeys(q,o,true);err!=nil{return true,err}
	}
	src:=q.program.SourcePackage(fn.Package)
	if src==nil||src.Type==nil{return true,fmt.Errorf("typed seeded rand: missing actual source package")}
	found:=false
	for _,dep:=range src.Type.Imports(){if dep==o.pkg{found=true;break}}
	if found{return true,q.recordStandardUse(fn.Package,i.Symbol)}
	// A method on a checked returned *Rand may be called in another
	// package without its own math/rand import. Only actual imports
	// need startup authority; a package-level factory requires one.
	if kind==seededRandNewSource||kind==seededRandNew{return true,fmt.Errorf("typed seeded rand: missing actual direct stock constructor import")}
	return true,nil
}

func seededRandRuntimeNeeded(q *typedIRInterfacePlanner) bool {
	if q==nil{return false}
	var demand *types.Package
    for _,deps:=range q.standardUses{for pkg,used:=range deps{
        if !used{continue}
        var err error
        demand,err=seededRandJoinDemand(demand,seededRandDemandPackage(q.program,pkg))
        if err!=nil{return false}
    }}
    if demand==nil{return false}
    o,err:=checkedSeededRandDemand(q.program,demand)
	if err!=nil||o==nil{return false}
	for _,deps:=range q.standardUses{if deps[o.pkg]{return true}}
	return false
}

// Normal Go pointers to an opaque Rand may be loaded/stored and compared.
// The private Rand value/fields are not a translated storage layout.
func (e irRustEmitter) seededRandPrivatePlace(o *typedSeededRandOwner,id IRPlaceID) bool {
	for id!=0&&e.fn!=nil&&int(id)<len(e.fn.Places){
		p:=e.fn.Places[id]
		if p.Type!=0&&int(p.Type)<len(e.p.Types)&&o.actualValue(e.p.Types[p.Type].Go){return true}
		if p.Kind==IRPlaceDeref&&o.actualPointer(seededRandValueType(e.p,e.fn,p.Base)){return true}
		if p.Parent>=id{return true}
		id=p.Parent
	}
	return false
}

// Actual storage candidates are derived only from the physical Place
// chain and its evaluated dereference base. The full private-place
// prohibition remains the original authenticated owner check below.
func (e irRustEmitter) seededRandPlaceDemand(id IRPlaceID,owner *typedSeededRandOwner)(*types.Package,error){
 var demand *types.Package
 for id!=0&&e.fn!=nil&&int(id)<len(e.fn.Places){
  pl:=e.fn.Places[id]
  var err error
  if pl.Type!=0&&int(pl.Type)<len(e.p.Types){
   t:=e.p.Types[pl.Type].Go;pkg:=seededRandDemandType(e.p,t)
   if owner!=nil&&pkg!=nil&&(owner.pkg!=pkg||!owner.actualValue(t)&&!owner.actualPointer(t)){return nil,fmt.Errorf("typed seeded rand: different actual demanded place type")}
   demand,err=seededRandJoinDemand(demand,pkg)
   if err!=nil{return nil,err}
  }
  if pl.Kind==IRPlaceDeref{
   t:=seededRandValueType(e.p,e.fn,pl.Base);pkg:=seededRandDemandType(e.p,t)
   if owner!=nil&&pkg!=nil&&(owner.pkg!=pkg||!owner.actualValue(t)&&!owner.actualPointer(t)){return nil,fmt.Errorf("typed seeded rand: different actual demanded base type")}
   demand,err=seededRandJoinDemand(demand,pkg)
   if err!=nil{return nil,err}
  }
  if pl.Parent>=id{
   if demand!=nil{return nil,fmt.Errorf("typed seeded rand: malformed demanded private place")}
   return nil,nil
  }
  id=pl.Parent
 }
 if id!=0&&demand!=nil{return nil,fmt.Errorf("typed seeded rand: malformed demanded private place")}
 return demand,nil
}

func (e irRustEmitter) seededRandInstruction(i IRInstr)(string,bool,error) {
    if e.p==nil{return "",false,nil}
    demand:=seededRandCallDemand(e.p,i)
    switch i.Op{
    case IRAddress,IRLoad,IRStore:
        for _,place:=range i.Places{
            pkg,err:=e.seededRandPlaceDemand(place,nil)
            if err!=nil{return "",true,err}
            demand,err=seededRandJoinDemand(demand,pkg)
            if err!=nil{return "",true,err}
        }
    case IRNew,IRComposite:
        if i.Type!=0&&int(i.Type)<len(e.p.Types){demand=seededRandDemandType(e.p,e.p.Types[i.Type].Go)}
    }
    if demand==nil{return "",false,nil}
    o,err:=checkedSeededRandDemand(e.p,demand)
    if err!=nil{return "",true,err}
    if o==nil{return "",true,fmt.Errorf("typed seeded rand: missing demanded instruction owner")}
	switch i.Op {
	case IRAddress,IRLoad,IRStore:
		for _,place:=range i.Places{
            if _,err:=e.seededRandPlaceDemand(place,o);err!=nil{return "",true,err}
            if e.seededRandPrivatePlace(o,place){
			return "",true,fmt.Errorf("typed seeded rand: opaque Rand private storage cannot be directly addressed or accessed")
		}}
		return "",false,nil
	case IRNew,IRComposite:
		if i.Type!=0&&int(i.Type)<len(e.p.Types){
			t:=e.p.Types[i.Type].Go
			if !o.actualPointer(t)&&!o.actualValue(t){return "",true,fmt.Errorf("typed seeded rand: different actual demanded construction type")}
            return "",true,fmt.Errorf("typed seeded rand: Rand state is created by actual stock New")
		}
		return "",false,nil
	}
	kind,handled,err:=seededRandCall(e.p,e.fn,i,o)
	if !handled||err!=nil{return "",handled,err}
	if e.interfaces==nil||!seededRandRuntimeNeeded(e.interfaces){return "",true,fmt.Errorf("typed seeded rand: missing prepared provider")}
	arg:=func(j int)string{return "("+e.value(i.Inputs[j])+")"}
	bind:=func(expr string)(string,bool,error){
		if len(i.Results)==0{return expr+";\n",true,nil}
		return e.value(i.Results[0])+" = "+expr+";\n",true,nil
	}
	switch kind{
	case seededRandNewSource:
		keys,err:=seededRandSourceKeys(e.interfaces,o,false)
		if err!=nil{return "",true,err}
		expr:=fmt.Sprintf("crate::go_seeded_rand::new_source(%s, crate::go_seeded_rand::SourceKeys { int63: %s, seed: %s, uint64: %s })",
			arg(0),irStdMethod(keys.int63),irStdMethod(keys.seed),irStdMethod(keys.uint64))
		return bind(expr)
	case seededRandNew:return bind("crate::go_seeded_rand::RandHandle::new(&"+arg(0)+")")
	case seededRandIntn:return bind(arg(0)+".intn("+arg(1)+")")
	case seededRandInt63n:return bind(arg(0)+".int63n("+arg(1)+")")
	case seededRandUint64:return bind(arg(0)+".uint64()")
	case seededRandSeed:return arg(0)+".seed("+arg(1)+");\n",true,nil
	}
	return "",true,fmt.Errorf("typed seeded rand: unexpected prepared stock operation")
}
