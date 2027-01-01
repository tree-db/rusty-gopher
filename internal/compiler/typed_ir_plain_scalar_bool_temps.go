package compiler

import "go/types"

// The shared-carrier planner already proves exact compiler-private
// untyped short-circuit cells. Reuse that source/storage certificate in
// the distinct checked serial scalar representation. This does not
// admit any ordinary untyped variable or change a shared carrier.
type typedIRPlainScalarBoolTemps struct {
	program *IRProgram
	planner *typedIRInterfacePlanner
	proof *typedIRSharedBoolTemps
	symbols map[*IRFunction]map[IRSymbolID]IRSymbol
}

func prepareTypedIRPlainScalarBoolTemps(e irRustEmitter) *typedIRPlainScalarBoolTemps {
	p,q:=e.p,e.interfaces
	if p==nil||p.IntBits!=64||!e.plainScalarEnabled||!typedIRPlainScalarCommand(e)||
		q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
		q.familyBindings.Program!=p||q.familyBindings.Graph==nil{
		return nil
	}
	proof:=prepareTypedIRSharedBoolTemps(p,q)
	sealed:=map[*IRFunction]map[IRSymbolID]IRSymbol{}
	for f,slots:=range proof.slots{
		// First scope is actual non-method bodies, with the existing
		// exact nongeneric/scalar/defer/capture frame check still required
		// separately by prepareTypedIRPlainScalarSlots.
		if f==nil||p.Function(f.Symbol)!=f||f.Receiver!=0||f.Decl==nil||f.Body==nil{continue}
		for id:=range slots{
			if id==0||int(id)>=len(p.Symbols){return nil}
			sym:=p.Symbols[id]
			if sym.ID!=id||sym.Object!=nil||sym.Kind!=IRSymbolVar||sym.Global||sym.External||
				sym.Package!=f.Package||sym.Type==0||int(sym.Type)>=len(p.Types)||
				p.Types[sym.Type].ID!=sym.Type||!types.Identical(p.Types[sym.Type].Go,types.Typ[types.UntypedBool]){return nil}
			if sealed[f]==nil{sealed[f]=map[IRSymbolID]IRSymbol{}}
			sealed[f][id]=sym
		}
	}
	if len(sealed)==0{return nil}
	return &typedIRPlainScalarBoolTemps{program:p,planner:q,proof:proof,symbols:sealed}
}

func (t *typedIRPlainScalarBoolTemps) slot(e irRustEmitter,id IRSymbolID) bool {
	if t==nil||t.program!=e.p||t.planner!=e.interfaces||t.proof==nil||e.fn==nil||
		id==0||int(id)>=len(e.p.Symbols)||e.fn.Receiver!=0{return false}
	saved,ok:=t.symbols[e.fn][id]
	s:=e.p.Symbols[id]
	return ok&&t.proof.slots[e.fn][id]&&s==saved&&s.Object==nil&&
		s.Type!=0&&int(s.Type)<len(e.p.Types)&&e.p.Types[s.Type].ID==s.Type&&
		types.Identical(e.p.Types[s.Type].Go,types.Typ[types.UntypedBool])
}

func (t *typedIRPlainScalarBoolTemps) place(e irRustEmitter,p IRPlace) bool {
	return t.slot(e,p.Symbol)&&t.proof.places[e.fn][p.ID]&&p.ID!=0&&
		p.Kind==IRPlaceSymbol&&p.Parent==0&&p.Base==0&&p.Index==0&&len(p.Field)==0&&
		p.Type==e.p.Symbols[p.Symbol].Type&&p.Span==e.p.Symbols[p.Symbol].Span
}
