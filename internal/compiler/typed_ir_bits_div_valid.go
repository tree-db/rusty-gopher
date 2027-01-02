package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
)

// Div64 is a partial operation. Only checked ordinary direct calls whose
// actual high dividend is strictly below the actual divisor are admitted.
// A source-level comparison by spelling or a nominal unsigned type is
// not sufficient. The two independently sampled loads must still denote
// the same immutable formal cells.
func (q *typedIRBitsProvider) provesWideDiv64Domain(f *IRFunction, call IRInstr) bool {
	if q == nil || q.program == nil || f == nil || q.stock == nil {
		return false
	}
	p := q.program
	if p.Compiler == nil || p.Entry == 0 || p.IntBits != 64 || len(p.TestRoots) != 0 ||
		!typedIRNativeReturnedOrdinaryProfile(p) || p.archiveSource != nil || p.ownedV7 != nil ||
		p.archiveDisposableTerminal != nil || p.archiveStartupPreview != nil ||
		f.InitOwner || f.Instance == 0 || f.Closure != 0 || f.Receiver != 0 ||
		f.Decl == nil || f.Body == nil || f.Decl.Body != f.Body ||
		f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f ||
		f.Entry == 0 || int(f.Entry) >= len(f.Blocks) || len(f.Blocks) > 256 ||
		len(f.Values) > 16384 || len(f.Places) > 16384 ||
		len(call.Inputs) != 3 {
		return false
	}
	src := p.SourcePackage(f.Package)
	if src == nil || src.Type == nil || src.Info == nil || p.packageIDs[src.Type] != f.Package {
		return false
	}
	owner, ok := p.Symbols[f.Symbol].Object.(*types.Func)
	if !ok || owner == nil || owner.Pkg() != src.Type || owner.Origin() != owner ||
		src.Info.Defs[f.Decl.Name] != owner {
		return false
	}
	sig, ok := owner.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.TypeParams() != nil && sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != len(f.Params) || f.Signature == 0 || int(f.Signature) >= len(p.Types) ||
        p.Types[f.Signature].Go == nil || !types.Identical(p.Types[f.Signature].Go,sig) ||
        p.Symbols[f.Symbol].ID != f.Symbol || p.Symbols[f.Symbol].Kind != IRSymbolFunc ||
        p.Symbols[f.Symbol].External || p.Symbols[f.Symbol].Package != f.Package {
		return false
	}
	obj, ok := q.symbol(call.Symbol).(*types.Func)
	if !ok || obj == nil || obj.Pkg() != q.stock || obj.Name() != "Div64" {
		return false
	}
	// Locate exactly one actual physical call in the original frame.
	at := typedIRStaticCallablePosition{}
	count, instructions := 0, 0
	for j := 1; j < len(f.Blocks); j++ {
		b := &f.Blocks[j]
		if b.ID != IRBlockID(j) {
			return false
		}
		switch b.Term.Kind {
		case IRJump:
			if len(b.Term.Targets) != 1 { return false }
		case IRBranch:
			if len(b.Term.Targets) != 2 { return false }
		case IRReturn, IRUnreachable:
			if len(b.Term.Targets) != 0 { return false }
		default:
			return false
		}
		for _, target := range b.Term.Targets {
			if target == 0 || int(target) >= len(f.Blocks) { return false }
		}
		for index, i := range b.Instrs {
			instructions++
			if instructions > 8192 { return false }
			if i.Op == IRCall && i.Span == call.Span && i.Symbol == call.Symbol {
				if !reflect.DeepEqual(i, call) { return false }
				count++
				at = typedIRStaticCallablePosition{block:b.ID,index:index}
			}
		}
	}
	if count != 1 { return false }
	reach, ok := typedIRStaticCallableReach(f, 0)
	if !ok || !reach[at.block] { return false }
	var actual *ast.CallExpr
	count = 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested { return false }
		c, ok := n.(*ast.CallExpr)
		if !ok || p.SpanNode(c) != call.Span { return true }
		var id *ast.Ident
		switch fun := ast.Unparen(c.Fun).(type) {
		case *ast.Ident:
			id = fun
		case *ast.SelectorExpr:
			if src.Info.Selections[fun] == nil { id = fun.Sel }
		}
		if id != nil && src.Info.Uses[id] == obj && len(c.Args) == 3 && !c.Ellipsis.IsValid() {
			actual = c
			count++
		}
		return true
	})
	if count != 1 { return false }

	// Direct checked constant expressions are exact only when their
	// physical producer and original checker constant agree.
	constantOperand := func(position int) (uint64, bool) {
		v := call.Inputs[position]
		i, pos, ok := typedIRSelectedValueProducer(f, v)
		arg := ast.Unparen(actual.Args[position])
		tv := src.Info.Types[arg]
		if !ok || i.Op != IRConst || i.Constant == nil || tv.Value == nil ||
            i.Constant.Kind() != constant.Int || tv.Value.Kind() != constant.Int ||
            !typedIRWideDiv64PlainOp(i) || i.Token != token.ILLEGAL ||
            i.Type != f.Values[v].Type ||
			len(i.Results) != 1 || i.Results[0] != v || len(i.Inputs) != 0 ||
			len(i.Places) != 0 || i.Span != p.SpanNode(arg) ||
			!typedIRStaticCallableDominates(f, pos, at) ||
			!q.matchesValue(f, v, types.Typ[types.Uint64]) {
			return 0,false
		}
		a, aok := constant.Uint64Val(i.Constant)
		b, bok := constant.Uint64Val(tv.Value)
		return a, aok && bok && a == b
	}
	if hi, hiOK := constantOperand(0); hiOK {
		if d, dOK := constantOperand(2); dOK && hi < d { return true }
	}

	// Only the immediate actual true successor of a unique checked
	// branch can refine a formal sample in this initial domain.
	var from *IRBlock
	for j := 1; j < len(f.Blocks); j++ {
		b := &f.Blocks[j]
		for _, target := range b.Term.Targets {
			if target == at.block {
				if from != nil { return false }
				from = b
			}
		}
	}
	if from == nil || from.ID == at.block || from.Term.Kind != IRBranch ||
		len(from.Term.Targets) != 2 || from.Term.Targets[0] != at.block ||
		from.Term.Targets[1] == at.block || len(from.Term.Inputs) != 1 ||
		!reach[from.ID] {
		return false
	}
	test, testAt, ok := typedIRSelectedValueProducer(f, from.Term.Inputs[0])
	if !ok || test.Op != IRBinary || test.Token != token.LSS || len(test.Inputs) != 2 ||
        !typedIRWideDiv64PlainOp(test) || test.Constant != nil || len(test.Places) != 0 ||
        from.Term.Inputs[0]==0 || int(from.Term.Inputs[0])>=len(f.Values) ||
        test.Type!=f.Values[from.Term.Inputs[0]].Type ||
		len(test.Results) != 1 || test.Results[0] != from.Term.Inputs[0] ||
		testAt.block != from.ID || !typedIRStaticCallableDominates(f,testAt,at) {
		return false
	}

	// Actual checked identifier, formal symbol, source span and unique
	// IR load all agree. No inferred value from names or immutable types.
	formalLoad := func(v IRValueID, expr ast.Expr, use typedIRStaticCallablePosition) (IRSymbolID, bool) {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok { return 0,false }
		o, ok := src.Info.Uses[id].(*types.Var)
		if !ok || o == nil || !types.Identical(o.Type(),types.Typ[types.Uint64]) { return 0,false }
		i,pos,ok := typedIRSelectedValueProducer(f,v)
		if !ok || i.Op != IRLoad || len(i.Places) != 1 || len(i.Inputs) != 0 ||
            !typedIRWideDiv64PlainOp(i) || i.Constant != nil || i.Token != token.ILLEGAL ||
			len(i.Results) != 1 || i.Results[0] != v || i.Span != p.SpanNode(id) ||
			pos.block != use.block || !typedIRStaticCallableDominates(f,pos,use) || !q.matchesValue(f,v,types.Typ[types.Uint64]) {
			return 0,false
		}
		placeID := i.Places[0]
		if placeID == 0 || int(placeID) >= len(f.Places) { return 0,false }
		place := f.Places[placeID]
		slot := place.Symbol
		if place.ID != placeID || place.Kind != IRPlaceSymbol || place.Span != i.Span ||
			place.Parent != 0 || place.Base != 0 || place.Index != 0 || len(place.Field) != 0 ||
			slot == 0 || int(slot) >= len(p.Symbols) { return 0,false }
		sym := p.Symbols[slot]
		if sym.ID != slot || sym.Object != o || sym.Kind != IRSymbolVar || sym.Package != f.Package ||
			sym.Global || sym.External || sym.Type != place.Type || i.Type != sym.Type ||
			sym.Type == 0 || int(sym.Type) >= len(p.Types) ||
			p.Types[sym.Type].Go == nil || !types.Identical(p.Types[sym.Type].Go,o.Type()) { return 0,false }
		found:=0
		for n,s := range f.Params {
			if s == slot {
				if sig.Params().At(n) != o { return 0,false }
				found++
			}
		}
		if found != 1 { return 0,false }
		return slot,true
	}
	hi, ok := formalLoad(call.Inputs[0],actual.Args[0],at)
	if !ok { return false }
	d, ok := formalLoad(call.Inputs[2],actual.Args[2],at)
	if !ok || d == hi { return false }

	// Whole-frame physical census: parameters cannot be assigned,
	// exposed, captured or referenced as a derived mutable place.
	if !typedIRWideDiv64ImmutableFormal(p,f,src,hi) || !typedIRWideDiv64ImmutableFormal(p,f,src,d) {
		return false
	}
	found := 0
	ast.Inspect(f.Body,func(n ast.Node)bool{
		if _,nested:=n.(*ast.FuncLit);nested{return false}
		stmt,ok:=n.(*ast.IfStmt)
		if !ok||stmt.Body==nil||p.SpanNode(stmt)!=from.Term.Span{return true}
		cond,ok:=ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
		if !ok||cond.Op!=token.LSS||p.SpanNode(cond)!=test.Span{return true}
        checkedCondition:=src.Info.TypeOf(cond)
        if checkedCondition==nil||
            (!types.Identical(checkedCondition,types.Typ[types.Bool])&&!types.Identical(checkedCondition,types.Typ[types.UntypedBool]))||
            !q.matchesValue(f,from.Term.Inputs[0],checkedCondition){return true}
		x,ok:=formalLoad(test.Inputs[0],cond.X,testAt)
		if !ok||x!=hi{return true}
		y,ok:=formalLoad(test.Inputs[1],cond.Y,testAt)
		if !ok||y!=d{return true}
		sampleCount:=0
		ast.Inspect(stmt.Body,func(node ast.Node)bool{
			if _,nested:=node.(*ast.FuncLit);nested{return false}
			if node==actual{sampleCount++}
			return true
		})
		if sampleCount==1{found++}
		return true
	})
	return found==1
}

func typedIRWideDiv64ImmutableFormal(p *IRProgram,f *IRFunction,src *Package,slot IRSymbolID)bool{
	sym:=p.Symbols[slot];obj,ok:=sym.Object.(*types.Var)
	if !ok||obj==nil{return false}
	for _,other:=range p.Functions{
		if other==nil{return false}
		groups:=[][]IRSymbolID{other.Locals,other.Results,other.Captures,other.CapturedCells}
		if other!=f{groups=append(groups,other.Params)}
		for _,group:=range groups{for _,id:=range group{if id==slot{return false}}}
		if other.Receiver==slot{return false}
	}
	ids:=map[IRSpan]int{}
    nestedUse:=false
	ast.Inspect(f.Body,func(n ast.Node)bool{
        if lit,ok:=n.(*ast.FuncLit);ok{
            ast.Inspect(lit.Body,func(node ast.Node)bool{
                if id,ok:=node.(*ast.Ident);ok&&src.Info.Uses[id]==obj{nestedUse=true}
                return true
            })
            return false
        }
		if id,ok:=n.(*ast.Ident);ok&&src.Info.Uses[id]==obj{ids[p.SpanNode(id)]++}
		return true
	})
    if nestedUse{return false}
	targets:=map[IRPlaceID]bool{}
    spanCount:=map[IRSpan]int{}
	for j:=1;j<len(f.Places);j++{
		place:=f.Places[j]
		if place.ID!=IRPlaceID(j){return false}
		if place.Symbol!=slot{continue}
		if place.Kind!=IRPlaceSymbol||place.Type!=sym.Type||place.Parent!=0||place.Base!=0||
			place.Index!=0||len(place.Field)!=0||ids[place.Span]!=1{return false}
		targets[place.ID]=true
        spanCount[place.Span]++
	}
	if len(targets)==0||len(spanCount)!=len(ids){return false}
    for span,count:=range ids{if count!=1||spanCount[span]!=1{return false}}
	for _,place:=range f.Places[1:]{
		if place.Parent!=0&&(int(place.Parent)>=len(f.Places)||targets[place.Parent]){return false}
	}
	loads:=map[IRPlaceID]int{}
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
		if i.Symbol==slot{return false}
		for _,placeID:=range i.Places{
			if placeID==0||int(placeID)>=len(f.Places){return false}
			if targets[placeID]{
                if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0||
                    !typedIRWideDiv64PlainOp(i)||i.Constant!=nil||i.Token!=token.ILLEGAL||
                    i.Type!=sym.Type||f.Places[placeID].Span!=i.Span{return false}
                loads[placeID]++
            }
		}
	}}
    for id:=range targets{if loads[id]!=1{return false}}
	return true
}

// Ordinary producer rows must have no auxiliary call, receiver or place
// adaptation data. Only their operation-specific operands are considered.
func typedIRWideDiv64PlainOp(i IRInstr)bool{
    return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&
        i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.FieldPath)==0&&
        !i.Spread&&!i.Ellipsis&&i.BoundMask==0&&len(i.CompositeKeys)==0&&
        len(i.SelectCases)==0&&!i.SelectDefault&&i.Index==0
}
