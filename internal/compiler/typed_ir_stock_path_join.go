package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

// The independent direct lexical path.Join owner. Only the actual canonical
// receiverless variadic Join is admitted; Clean is its selected internal
// implementation. The user cannot access the omitted sentinel or other
// path functions, including Match. No filesystem or external I/O.
type typedIRPathJoinProvider struct {
	self     *typedIRPathJoinProvider
	program  *IRProgram
	bindings *typedIRInstanceBindings
	source   *Package
	stock    *types.Package
	origin   *types.Func
	original *typedIRStockOriginalCalls
	startup  *typedIRPathJoinStartup
	sites    []typedIRPathJoinSite
}
type typedIRPathJoinSite struct {
	frame       *IRFunction
	block       IRBlockID
	index       int
	call        *ast.CallExpr
	use         *ast.Ident
	instruction IRInstr
	producers   []IRInstr
}

func typedIRPathJoinSignature(f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Origin() != f || f.Pkg().Scope().Lookup("Join") != f || f.Name() != "Join" {
		return false
	}
	sig, _ := f.Type().(*types.Signature)
	return sig != nil && typedIRParamLen(sig.TypeParams()) == 0 && typedIRParamLen(sig.RecvTypeParams()) == 0 && irStdSignature(sig, true, []types.Type{types.NewSlice(types.Typ[types.String])}, []types.Type{types.Typ[types.String]})
}
func (r *typedIRPathJoinProvider) symbol(id IRSymbolID) types.Object {
	if r == nil || r.program == nil || id == 0 || int(id) >= len(r.program.Symbols) {
		return nil
	}
	return r.program.Symbols[id].Object
}
func (r *typedIRPathJoinProvider) matchesSymbol(id IRSymbolID) bool {
	return r != nil && r.symbol(id) == r.origin
}
func (r *typedIRPathJoinProvider) owns(source, dep *types.Package) bool {
	return r != nil && r.self == r && r.program != nil && r.source != nil && r.source.Type == source && r.stock == dep && r.origin != nil && r.origin.Pkg() == dep && r.startup != nil && r.startup.program == r.program && r.startup.stock == dep && r.startup.profile == r.program.StockProfile && r.original == r.source.typedIRStockOriginalCalls && len(r.sites) > 0
}
func prepareTypedIRPathJoinProvider(q *typedIRInterfacePlanner, b *typedIRInstanceBindings) (*typedIRPathJoinProvider, error) {
	if q == nil || q.program == nil || b == nil || b.Program != q.program || b.Graph == nil {
		return nil, fmt.Errorf("missing actual lexical path graph")
	}
	p := q.program
	active := false
	for _, f := range p.Functions {
		for _, block := range f.Blocks[1:] {
			for _, i := range block.Instrs {
				if i.Symbol != 0 && int(i.Symbol) < len(p.Symbols) {
					obj := p.Symbols[i.Symbol].Object
					if obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "path" {
						active = true
					}
				}
			}
		}
	}
	if !active {
		return nil, nil
	}
	fail := func(s string) (*typedIRPathJoinProvider, error) {
		return nil, fmt.Errorf("unproved ordinary lexical path.Join: %s", s)
	}
	if !typedIRMathPureOrdinaryCommand(p, p.StockProfile) || len(p.Packages) != 2 || len(p.InitPackages) != 1 {
		return fail("single ordinary entry package")
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Package != p.InitPackages[0] {
		return fail("actual entry owner")
	}
	source := p.SourcePackage(entry.Package)
	if source == nil || source.Type == nil || source.Info == nil || len(source.Type.Imports()) != 1 {
		return fail("sole actual direct lexical import")
	}
	stock, e := q.actualStockPackage("path")
	if e != nil {
		return nil, e
	}
	if stock == nil || source.Type.Imports()[0] != stock || !p.StockPaths["path"] || p.packageIDs[stock] != 0 {
		return fail("actual canonical path import")
	}
	origin, _ := stock.Scope().Lookup("Join").(*types.Func)
	if !typedIRPathJoinSignature(origin) {
		return fail("actual canonical Join signature")
	}
	original := source.typedIRStockOriginalCalls
	if original == nil || !original.matches(source, source.Type, typedIRStockOriginalSelectors()) {
		return fail("original checked Join occurrence receipt")
	}
	startup, e := authenticateTypedIRPathJoinStartup(p, stock)
	if e != nil {
		return nil, e
	}
	r := &typedIRPathJoinProvider{program: p, bindings: b, source: source, stock: stock, origin: origin, original: original, startup: startup}
	r.self = r
	if e = r.capture(); e != nil {
		return nil, e
	}
	return r, nil
}
func (r *typedIRPathJoinProvider) capture() error {
	fail := func() error { return fmt.Errorf("unproved ordinary lexical path.Join source/physical/sentinel census") }
	p := r.program
	if r.self != r || r.original == nil || !r.original.matches(r.source, r.source.Type, typedIRStockOriginalSelectors()) {
		return fail()
	}
	for _, t := range p.Types[1:] {
		switch x := t.Go.(type) {
		case *types.Named:
			if x.Obj() != nil && x.Obj().Pkg() == r.stock {
				return fail()
			}
		case *types.Alias:
			if x.Obj() != nil && x.Obj().Pkg() == r.stock {
				return fail()
			}
		}
	}
	for _, f := range p.Functions {
		for _, place := range f.Places[1:] {
			if obj := r.symbol(place.Symbol); obj != nil && obj.Pkg() == r.stock {
				return fail()
			}
		}
		for _, block := range f.Blocks[1:] {
			for index, i := range block.Instrs {
				obj := r.symbol(i.Symbol)
				if obj == nil || obj.Pkg() != r.stock {
					continue
				}
				if obj != r.origin {
					return fail()
				}
				site, e := r.checkedSite(f, block.ID, index)
				if e != nil {
					return e
				}
				r.sites = append(r.sites, site)
			}
		}
	}
	seen := map[*ast.Ident]bool{}
	calls := map[*ast.CallExpr]bool{}
	for _, site := range r.sites {
		if seen[site.use] || calls[site.call] {
			return fail()
		}
		seen[site.use] = true
		calls[site.call] = true
	}
	if len(calls) == 0 {
		return fail()
	}
	for id, obj := range r.source.Info.Uses {
		if obj != nil && obj.Pkg() == r.stock && (obj != r.origin || !seen[id]) {
			return fail()
		}
	}
	for call, old := range r.original.calls {
		if old.origin.Pkg() == r.stock && (old.origin != r.origin || !calls[call]) {
			return fail()
		}
	}
	return nil
}
func (r *typedIRPathJoinProvider) checkedSite(f *IRFunction, block IRBlockID, index int) (typedIRPathJoinSite, error) {
	bad := func() (typedIRPathJoinSite, error) {
		return typedIRPathJoinSite{}, fmt.Errorf("unproved ordinary lexical path.Join actual variadic operand")
	}
	p, b := r.program, r.bindings
	if f == nil || f.Instance == 0 || f.ManualAdapter != 0 || p.Function(f.Symbol) != f || f.Package == 0 || p.SourcePackage(f.Package) != r.source || block == 0 || int(block) >= len(f.Blocks) || f.Blocks[block].ID != block || index < 0 || index >= len(f.Blocks[block].Instrs) {
		return bad()
	}
	i := f.Blocks[block].Instrs[index]
	if i.Op != IRCall || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) || i.Instance == 0 || i.Callee != 0 || i.Closure != 0 || i.Receiver != IRReceiverNone || i.DeclaringReceiver != 0 || len(i.FieldPath) != 0 || len(i.Places) != 0 || i.Spread || i.BoundMask != 0 || len(i.CompositeKeys) != 0 || i.Token != token.ILLEGAL || i.Constant != nil || i.Index != 0 || len(i.Inputs) != 1 || len(i.Results) != 1 {
		return bad()
	}
	sym := p.Symbols[i.Symbol]
	sig := r.origin.Type().(*types.Signature)
	if sym.ID != i.Symbol || sym.Object != r.origin || sym.Kind != IRSymbolFunc || !sym.External || !sym.Global || sym.Package != 0 || p.symbolIDs[r.origin] != i.Symbol || p.Function(i.Symbol) != nil || sym.Type != i.Type || !typedIRPathJoinSignature(r.origin) {
		return bad()
	}
	inst := b.Graph.Instance(i.Instance)
	actual, ok := b.Graph.concreteOrigin(r.origin, nil)
	if !ok || actual != i.Instance || inst == nil || inst.ID != i.Instance || inst.Origin != r.origin || !inst.External || inst.Package != nil || inst.Decl != nil || inst.Manual != nil || inst.InitOwner || len(inst.Args) != 0 || inst.Signature == nil || !types.Identical(inst.Signature, sig) || b.functions[inst.ID] != i.Symbol {
		return bad()
	}
	var call *ast.CallExpr
	var use *ast.Ident
	for c, old := range r.original.calls {
		if old.origin != r.origin || p.SpanNode(c) != i.Span {
			continue
		}
		source, parent := typedIRMethodSiteSourceOwner(b, f, c)
		if source != r.source || parent == nil {
			continue
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok || r.source.Info.Uses[sel.Sel] != r.origin || call != nil {
			return bad()
		}
		call = c
		use = sel.Sel
	}
	if call == nil || use == nil || call.Ellipsis.IsValid() != i.Ellipsis {
		return bad()
	}
	ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
	if !ok || ref.Kind != typedIRDirectFunction || ref.Origin != r.origin || ref.Instance != inst.ID || ref.Indirect || ref.DynamicInterface || ref.Selection != nil || ref.Signature == nil || !types.Identical(ref.Signature, sig) {
		return bad()
	}
	// The same actual SSA instruction and the actual earlier unique
	// definitions, in the same block and source order. The normalized
	// ABI is []string, never a host argument list or an invented pack.
	def := func(v IRValueID) (IRInstr, int, bool) {
		if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v {
			return IRInstr{}, 0, false
		}
		var found IRInstr
		at := -1
		n := 0
		for _, bb := range f.Blocks[1:] {
			for j, op := range bb.Instrs {
				for _, x := range op.Results {
					if x == v {
						n++
						if bb.ID == block && j < index {
							at = j
							found = op
						}
					}
				}
			}
		}
		return found, at, n == 1 && at >= 0
	}
	slice := types.NewSlice(types.Typ[types.String])
	input := i.Inputs[0]
	if !types.Identical(typedIRNoGrowthValueType(p, f, input), slice) || !types.Identical(typedIRNoGrowthValueType(p, f, i.Results[0]), types.Typ[types.String]) || f.Values[i.Results[0]].Span != i.Span {
		return bad()
	}
	pack, at, ok := def(input)
	if !ok || at != index-1 {
		return bad()
	}
	producers := []IRInstr{typedIRMethodSiteCloneInstruction(pack)}
	if i.Ellipsis {
		if len(call.Args) != 1 || !types.Identical(r.source.Info.TypeOf(call.Args[0]), slice) {
			return bad()
		}
		id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
		if !ok {
			return bad()
		}
		v, ok := r.source.Info.Uses[id].(*types.Var)
		if !ok || v.Pkg() != r.source.Type || v.Parent() == r.source.Type.Scope() {
			return bad()
		}
		slot := b.locals[f.Instance][v]
		if slot == 0 || int(slot) >= len(p.Symbols) || p.Symbols[slot].Object != v {
			return bad()
		}
		sample, ok := typedIRNoGrowthDirectLoad(p, f, input, call.Args[0], v, slot)
		if !ok || sample.block != block || sample.index != at || pack.Op != IRLoad {
			return bad()
		}
	} else if len(call.Args) == 0 {
		if pack.Op != IRZero || len(pack.Inputs) != 0 || pack.Span != i.Span {
			return bad()
		}
	} else {
		if pack.Op != IRComposite || pack.Span != i.Span || pack.Index != len(call.Args) || len(pack.Inputs) != len(call.Args) || len(pack.CompositeKeys) != len(call.Args) {
			return bad()
		}
		prior := -1
		for j, arg := range call.Args {
			if !reflect.DeepEqual(pack.CompositeKeys[j], []int{j}) {
				return bad()
			}
			typ := r.source.Info.TypeOf(arg)
			if !types.Identical(typ, types.Typ[types.String]) && !types.Identical(typ, types.Typ[types.UntypedString]) {
				return bad()
			}
			v := pack.Inputs[j]
			op, pos, ok := def(v)
			if !ok || pos <= prior || pos >= at || !types.Identical(typedIRNoGrowthValueType(p, f, v), types.Typ[types.String]) || f.Values[v].Span != p.SpanNode(arg) && f.Values[v].Span != p.SpanNode(ast.Unparen(arg)) {
				return bad()
			}
			prior = pos
			producers = append(producers, typedIRMethodSiteCloneInstruction(op))
		}
	}
	return typedIRPathJoinSite{frame: f, block: block, index: index, call: call, use: use, instruction: typedIRMethodSiteCloneInstruction(i), producers: producers}, nil
}
func (r *typedIRPathJoinProvider) revalidate() error {
	if r == nil || r.self != r || !r.owns(r.source.Type, r.stock) {
		return fmt.Errorf("different actual lexical owner")
	}
	fresh, e := authenticateTypedIRPathJoinStartup(r.program, r.stock)
	if e != nil {
		return e
	}
	if !r.startup.same(fresh) {
		return fmt.Errorf("different actual lexical startup")
	}
	x := *r
	x.self = &x
	x.sites = nil
	if e = x.capture(); e != nil {
		return e
	}
	if !reflect.DeepEqual(r.sites, x.sites) {
		return fmt.Errorf("different actual lexical site census")
	}
	return nil
}

const typedIRPathJoinBody = `let mut __rg_raw:Vec<u8> = Vec::new(); let mut __rg_i:i64 = 0; while __rg_i < __rg_elems.len() { let __rg_part = __rg_elems.get(__rg_i); if !__rg_raw.is_empty() || !__rg_part.is_empty() { if !__rg_raw.is_empty() { __rg_raw.push(b'/'); } __rg_raw.extend_from_slice(&__rg_part); } __rg_i += 1; } if __rg_raw.is_empty() { Vec::<u8>::new() } else { let __rg_rooted = __rg_raw[0] == b'/'; let mut __rg_segments:Vec<&[u8]> = Vec::new(); for __rg_part in __rg_raw.split(|c| *c == b'/') { if __rg_part.is_empty() || __rg_part == b"." { continue; } if __rg_part == b".." { if __rg_segments.last().is_some_and(|p| *p != b"..") { __rg_segments.pop(); } else if !__rg_rooted { __rg_segments.push(__rg_part); } } else { __rg_segments.push(__rg_part); } } let mut __rg_out:Vec<u8> = Vec::new(); if __rg_rooted { __rg_out.push(b'/'); } for (__rg_j,__rg_part) in __rg_segments.iter().enumerate() { if __rg_j != 0 { __rg_out.push(b'/'); } __rg_out.extend_from_slice(__rg_part); } if __rg_out.is_empty() { __rg_out.push(b'.'); } __rg_out }`

func (r *typedIRPathJoinProvider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if !r.matchesSymbol(i.Symbol) {
		return "", false, nil
	}
	if r.program != e.p || e.fn == nil {
		return "", true, fmt.Errorf("different actual lexical path graph")
	}
	var found *typedIRPathJoinSite
	for j := range r.sites {
		site := &r.sites[j]
		if site.frame == e.fn && reflect.DeepEqual(site.instruction, i) {
			if found != nil {
				return "", true, fmt.Errorf("duplicate actual lexical path site")
			}
			found = site
		}
	}
	if found == nil || !r.owns(r.source.Type, r.stock) {
		return "", true, irUnsupported(i.Span, "missing actual lexical path owner")
	}
	now, err := r.checkedSite(found.frame, found.block, found.index)
	if err != nil {
		return "", true, err
	}
	if !reflect.DeepEqual(*found, now) {
		return "", true, irUnsupported(i.Span, "changed actual lexical path operands")
	}
	for j, v := range []IRValueID{i.Inputs[0], i.Results[0]} {
		id, err := e.valueType(v)
		if err != nil {
			return "", true, err
		}
		carrier, err := e.rustType(id)
		if err != nil {
			return "", true, err
		}
		want := "Vec<u8>"
		if j == 0 {
			want = "crate::go_memory::Slice<Vec<u8>>"
		}
		if carrier != want {
			return "", true, irUnsupported(i.Span, "different lexical path byte/slice carrier")
		}
	}
	expr := fmt.Sprintf("{ let __rg_elems = &(%s); %s }", e.value(i.Inputs[0]), typedIRPathJoinBody)
	return e.value(i.Results[0]) + " = " + expr + ";\n", true, nil
}
