package compiler

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/types"
)

// The exact canonical stock ordered-slices provider. Existing SortFunc
// and direct numeric BinarySearch have distinct checked operations.
// No user source body, fixture or comparator shape selects them. Its Go
// function and concrete instance are independently checked before
// the already authorized stock source implementation is bound.
//
//go:embed runtime/typed_ir_slices_sort.rs
var typedIRSlicesSortRuntime []byte

type typedIRSlicesSortCall struct {
	symbol    IRSymbolID
	instance  IRInstanceID
	origin    *types.Func
	signature IRTypeID
	params    [2]IRTypeID
	elem      IRTypeID
	binarySearch bool
	scalarSort bool
	scalarCompact bool
	scalarConcat bool
	scalarIsSorted bool
	linearSearch typedIRSlicesLinearSearch
	basic types.BasicKind // only for the direct scalar BinarySearch operation
}

type preparedTypedIRSlicesSort struct {
	stock     *preparedTypedIRStock
	owner     *types.Package
	inventory *typedIRStockInventoryReceipt
	cmpInventory *typedIRStockInventoryReceipt // direct scalar search's exact cmp dependency
	sourceSpec typedIRStockInventorySpec
	calls     map[IRSymbolID]typedIRSlicesSortCall
	usedBy    map[*IRFunction]map[IRSymbolID]bool
}

func (p *preparedTypedIRSlicesSort) used() bool {
	return p != nil && len(p.calls) != 0
}

func typedIRSlicesSortCandidate(s *preparedTypedIRStock, id IRSymbolID) (*types.Func, error) {
	p := s.program
	if id == 0 || int(id) >= len(p.Symbols) {
		return nil, nil
	}
	row := p.Symbols[id]
	fn, _ := row.Object.(*types.Func)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "slices" ||
		(fn.Name() != "SortFunc" && fn.Name() != "BinarySearch" && fn.Name() != "Index" && fn.Name() != "Contains" && fn.Name() != "Sort" && fn.Name() != "Compact" && fn.Name() != "IsSorted" && fn.Name() != "Concat") || !p.StockPaths[fn.Pkg().Path()] || p.packageIDs[fn.Pkg()] != 0 {
		return nil, nil
	}
	stock, err := s.owner.actualStockPackage("slices")
	if err != nil {
		return nil, err
	}
	if stock == nil || stock != fn.Pkg() || !stock.Complete() ||
		stock.Scope().Lookup(fn.Name()) != fn || fn.Origin() != fn ||
		row.ID != id || row.Kind != IRSymbolFunc || !row.External {
		return nil, fmt.Errorf("stock SortFunc lacks its actual canonical checked declaration")
	}
	return fn, nil
}

// Prove the actual normalized, concrete callable signature and original
// stock type argument constraints. In particular a defined slice S
// preserves its checked nominal type, not just its Rust Slice carrier.
func typedIRSlicesSortActual(s *preparedTypedIRStock,
	i IRInstr, fn *types.Func) (typedIRSlicesSortCall, error) {
	var out typedIRSlicesSortCall
	if fn.Name()=="BinarySearch" { return typedIRSlicesBinarySearchActual(s,i,fn) }
	if fn.Name()=="Index"||fn.Name()=="Contains"{return typedIRSlicesLinearSearchActual(s,i,fn)}
	if fn.Name()=="Sort"{return typedIRSlicesScalarSortActual(s,i,fn)}
	if fn.Name()=="Compact"{return typedIRSlicesScalarCompactActual(s,i,fn)}
	if fn.Name()=="Concat"{return typedIRSlicesConcatActual(s,i,fn)}
	if fn.Name()=="IsSorted"{return typedIRSlicesScalarIsSortedActual(s,i,fn)}
	p := s.program
	row := p.Symbols[i.Symbol]
	if err := s.checkExternalInstance(i); err != nil {
		return out, err
	}
	if p.IntBits != 64 || row.Type == 0 || int(row.Type) >= len(p.Types) {
		return out, fmt.Errorf("stock SortFunc needs the selected 64-bit Go callable ABI")
	}
	declared, sig := typedIRStockFunctionSignatures(fn, p.Types[row.Type].Go)
	if declared == nil || sig == nil || declared.Variadic() || sig.Variadic() ||
		typedIRParamLen(declared.TypeParams()) != 2 || typedIRParamLen(sig.TypeParams()) != 0 ||
		declared.Params().Len() != 2 || sig.Params().Len() != 2 ||
		declared.Results().Len() != 0 || sig.Results().Len() != 0 {
		return out, fmt.Errorf("different stock SortFunc callable signature")
	}
	sliceType := sig.Params().At(0).Type()
	slice, ok := sliceType.Underlying().(*types.Slice)
	if !ok {
		return out, fmt.Errorf("stock SortFunc requires its actual checked slice")
	}
	elem := slice.Elem()
	comparator := typedIRStockCallableSignature(sig.Params().At(1).Type())
	if comparator == nil || comparator.Variadic() ||
		typedIRParamLen(comparator.TypeParams()) != 0 ||
		comparator.Params().Len() != 2 || comparator.Results().Len() != 1 ||
		!types.Identical(comparator.Params().At(0).Type(), elem) ||
		!types.Identical(comparator.Params().At(1).Type(), elem) ||
		!types.Identical(comparator.Results().At(0).Type(), types.Typ[types.Int]) {
		return out, fmt.Errorf("stock SortFunc comparator differs from actual func(E,E) int")
	}
	args := []types.Type{sliceType, elem}
	instance := s.bindings.Graph.Instance(i.Instance)
	if instance == nil || len(instance.Args) != len(args) {
		return out, fmt.Errorf("stock SortFunc lacks both actual type arguments")
	}
	dict := newTypedIRSubstitution(types.NewContext(), nil)
	for j, arg := range args {
		if !types.Identical(instance.Args[j], arg) {
			return out, fmt.Errorf("stock SortFunc type argument differs from checked instantiation")
		}
		if _, err := dict.Type(arg); err != nil {
			return out, err
		}
	}
	actual, err := types.Instantiate(types.NewContext(), declared, args, true)
	if err != nil {
		return out, err
	}
	if !types.Identical(actual, sig) {
		return out, fmt.Errorf("stock SortFunc checked instantiation differs from callable")
	}
	out = typedIRSlicesSortCall{
		symbol: i.Symbol, instance: i.Instance, origin: fn, signature: row.Type,
	}
	for j := range out.params {
		out.params[j], err = typedIRSlicesExistingType(p, sig.Params().At(j).Type())
		if err != nil {
			return typedIRSlicesSortCall{}, err
		}
	}
	out.elem, err = typedIRSlicesExistingType(p, elem)
	if err != nil {
		return typedIRSlicesSortCall{}, err
	}
	return out, nil
}

// The new operation is bounded to direct ordinary numeric calls. The
// existing SortFunc callable/retained scope is left unchanged.
func typedIRSlicesBinarySearchActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    p:=s.program
    row:=p.Symbols[i.Symbol]
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||row.Type==0||int(row.Type)>=len(p.Types){
        return out,fmt.Errorf("stock BinarySearch needs its actual ordinary checked 64-bit command profile")
    }
    return typedIRSlicesBinarySearchCheckedInstance(p,s.bindings,i,fn)
}

// The exact canonical instance shape is shared by the ordinary stock
// transaction and a separately authenticated report-only private root.
// It grants neither import nor startup authority; callers establish
// their own actual owner/profile and physical call-site custody.
func typedIRSlicesBinarySearchCheckedInstance(p *IRProgram,bindings *typedIRInstanceBindings,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    if p==nil||bindings==nil||bindings.Program!=p||bindings.Graph==nil||
        fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||fn.Name()!="BinarySearch"||
        fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn||
        i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn||
        p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{
        return out,fmt.Errorf("missing exact canonical checked BinarySearch instance")
    }
    row:=p.Symbols[i.Symbol]
    if row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("missing exact BinarySearch callable type")}
    if err:=checkTypedIRStockExternalInstance(p,bindings,i);err!=nil{return out,err}
    declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
    if declared==nil||sig==nil||declared.Variadic()||sig.Variadic()||typedIRParamLen(declared.TypeParams())!=2||typedIRParamLen(sig.TypeParams())!=0||
        declared.Params().Len()!=2||sig.Params().Len()!=2||declared.Results().Len()!=2||sig.Results().Len()!=2||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(declared.Params().At(1).Type(),declared.TypeParams().At(1))||
        !types.Identical(declared.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(declared.Results().At(1).Type(),types.Typ[types.Bool])||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(1).Type(),types.Typ[types.Bool]){
        return out,fmt.Errorf("different exact stock BinarySearch callable signature")
    }
    // The checked constraint, not export-data's potentially incomplete
    // Imports enumeration, identifies the canonical cmp dependency.
    ordered,ok:=types.Unalias(declared.TypeParams().At(1).Constraint()).(*types.Named)
    if !ok||ordered.Obj()==nil||ordered.Obj().Pkg()==nil||ordered.Obj().Pkg().Path()!="cmp"||ordered.Obj().Name()!="Ordered"||
        ordered.Obj().Pkg().Scope().Lookup("Ordered")!=ordered.Obj(){
        return out,fmt.Errorf("different stock BinarySearch checked cmp.Ordered constraint")
    }
    sliceType:=sig.Params().At(0).Type()
    slice,ok:=sliceType.Underlying().(*types.Slice)
    if !ok||!types.Identical(sig.Params().At(1).Type(),slice.Elem()){
        return out,fmt.Errorf("stock BinarySearch requires its actual same-element slice and target")
    }
    elem:=slice.Elem()
    basic,ok:=elem.Underlying().(*types.Basic)
    if !ok{return out,fmt.Errorf("stock BinarySearch requires a checked numeric scalar")}
    switch basic.Kind(){
    case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64:
    case types.Uintptr:
        // Numeric uintptr only, with the actual Go word-size evidence.
        // No pointer conversion, address use or unsafe authority.
        if p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(elem)!=8{return out,fmt.Errorf("stock BinarySearch requires checked 64-bit uintptr")}
    default:return out,fmt.Errorf("stock BinarySearch requires a checked numeric scalar")
    }
    args:=[]types.Type{sliceType,elem}
    instance:=bindings.Graph.Instance(i.Instance)
    if instance==nil||len(instance.Args)!=2{return out,fmt.Errorf("stock BinarySearch lacks both checked type arguments")}
    dict:=newTypedIRSubstitution(types.NewContext(),nil)
    for j,arg:=range args{
        if !types.Identical(instance.Args[j],arg){return out,fmt.Errorf("stock BinarySearch checked type argument differs")}
        if _,err:=dict.Type(arg);err!=nil{return out,err}
    }
    actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
    if err!=nil||!types.Identical(actual,sig){return out,fmt.Errorf("stock BinarySearch concrete instantiation differs: %v",err)}
    out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,binarySearch:true,basic:basic.Kind()}
    for j:=range out.params{out.params[j],err=typedIRSlicesExistingType(p,sig.Params().At(j).Type());if err!=nil{return typedIRSlicesSortCall{},err}}
    out.elem,err=typedIRSlicesExistingType(p,elem)
    if err!=nil{return typedIRSlicesSortCall{},err}
    return out,nil
}

func (p *preparedTypedIRSlicesSort) checkSite(f *IRFunction, i IRInstr,
	c typedIRSlicesSortCall) error {
	s := p.stock
	program := s.program
	if f == nil || program.Function(f.Symbol) != f || i.Symbol != c.symbol ||
		i.Instance != c.instance || i.Callee != 0 || i.Closure != 0 ||
		i.Receiver != IRReceiverNone || i.DeclaringReceiver != 0 ||
		len(i.FieldPath) != 0 || len(i.Places) != 0 || i.Spread || i.Ellipsis ||
		!typedIRSlicesSameType(program, i.Type, c.signature) {
		return fmt.Errorf("stock SortFunc lacks its actual direct callable site")
	}
	if err := s.checkExternalInstance(i); err != nil {
		return err
	}
	src := program.SourcePackage(f.Package)
	if src == nil || src.Type == nil || program.packageIDs[src.Type] != f.Package {
		return fmt.Errorf("stock SortFunc lacks actual source caller")
	}
	found := false
	for _, dep := range src.Type.Imports() {
		if dep == c.origin.Pkg() {
			found = true
			break
		}
	}
	if !found || p.owner != c.origin.Pkg() {
		return fmt.Errorf("stock SortFunc lacks actual direct source import")
	}
	if c.scalarSort{return typedIRSlicesScalarSortSite(program,f,i,c)}
	if c.scalarCompact{return typedIRSlicesScalarCompactSite(program,f,i,c)}
	if c.scalarConcat{return typedIRSlicesConcatSite(s,f,i,c)}
	if c.scalarIsSorted{return typedIRSlicesScalarIsSortedSite(program,f,i,c)}
	if c.linearSearch!=0{return typedIRSlicesLinearSearchSite(program,f,i,c)}
	if c.binarySearch{
        if i.Op!=IRCall||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
            len(i.Inputs)!=2||(len(i.Results)!=0&&len(i.Results)!=2){
            return fmt.Errorf("stock BinarySearch requires an actual direct numeric call with two or discarded results")
        }
        for j,id:=range i.Inputs{t,err:=typedIRSlicesValueType(f,id);if err!=nil{return err};if !typedIRSlicesSameType(program,t,c.params[j]){return fmt.Errorf("stock BinarySearch operand differs from checked formal")}}
        for j,id:=range i.Results{
            t,err:=typedIRSlicesValueType(f,id);if err!=nil{return err}
            if t==0||int(t)>=len(program.Types)||program.Types[t].Go==nil||!types.Identical(program.Types[t].Go,[]types.Type{types.Typ[types.Int],types.Typ[types.Bool]}[j]){
                return fmt.Errorf("stock BinarySearch result differs from checked int,bool")
            }
        }
        return nil
    }
	switch i.Op {
	case IRCall:
		if len(i.Inputs) != len(c.params) || len(i.Results) != 0 {
			return fmt.Errorf("different stock SortFunc direct argument/result arity")
		}
		for j, id := range i.Inputs {
			t, err := typedIRSlicesValueType(f, id)
			if err != nil {
				return err
			}
			if !typedIRSlicesSameType(program, t, c.params[j]) {
				return fmt.Errorf("stock SortFunc operand differs from checked formal")
			}
		}
	case IRFuncRef:
		if len(i.Inputs) != 0 || len(i.Results) != 1 {
			return fmt.Errorf("different stock SortFunc actual function reference")
		}
		t, err := typedIRSlicesValueType(f, i.Results[0])
		if err != nil {
			return err
		}
		if !typedIRSlicesSameType(program, t, c.signature) {
			return fmt.Errorf("stock SortFunc reference differs from checked callable type")
		}
	default:
		return fmt.Errorf("stock SortFunc requires a direct call or actual function reference")
	}
	return nil
}

// Preparation scans the complete actual IR after typed lowering and
// dynamic-root saturation for this round. Inactive stock declarations
// don't admit source or emit a module. A selected unsupported site is
// a diagnostic rather than an implicit alternate sorting algorithm.
func scanTypedIRSlicesSort(s *preparedTypedIRStock,
	sourceSpec typedIRStockInventorySpec) (*preparedTypedIRSlicesSort, error) {
	if s == nil || s.program == nil || s.owner == nil || s.owner.program != s.program ||
		s.bindings == nil || s.bindings.Program != s.program || s.bindings.Graph == nil ||
		s.profile == nil || s.program.StockProfile != s.profile {
		return nil, fmt.Errorf("missing actual stock SortFunc transaction")
	}
	p := &preparedTypedIRSlicesSort{stock: s, calls: map[IRSymbolID]typedIRSlicesSortCall{},
		usedBy: map[*IRFunction]map[IRSymbolID]bool{}}
	for _, f := range s.program.Functions {
		if f == nil || len(f.Blocks) == 0 {
			return nil, fmt.Errorf("missing concrete function during stock SortFunc preparation")
		}
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				fn, err := typedIRSlicesSortCandidate(s, i.Symbol)
				if err != nil {
					return nil, irUnsupported(i.Span, "%s", err)
				}
				if fn == nil {
					continue
				}
				if p.owner == nil {
					p.owner = fn.Pkg()
				}
				c, err := typedIRSlicesSortActual(s, i, fn)
				if err != nil {
					return nil, irUnsupported(i.Span, "%s", err)
				}
				if previous, exists := p.calls[i.Symbol]; exists && previous != c {
					return nil, irUnsupported(i.Span, "different stock SortFunc instance for same symbol")
				}
				if err := p.checkSite(f, i, c); err != nil {
					return nil, irUnsupported(i.Span, "%s", err)
				}
				p.calls[i.Symbol] = c
				if p.usedBy[f] == nil {
					p.usedBy[f] = map[IRSymbolID]bool{}
				}
				p.usedBy[f][i.Symbol] = true
			}
		}
	}
	if err:=typedIRSlicesConcatCensus(p);err!=nil{return nil,err}
	if p.used() {
		// Same actual selected slices inventory as the push-iterator
		// companion. Reuse its pinned files, not another version.
		if sourceSpec.path != "slices" || sourceSpec.name != "slices" ||
			len(sourceSpec.selected) != 5 || len(sourceSpec.sources) != 5 {
			return nil, fmt.Errorf("missing complete selected stock slices inventory")
		}
		// Retain an immutable copy, then independently authenticate
		// actual selected Go/compiled/ignored and physical source files.
		// All five regular production files are selected. The older
		// independently pinned complete source map below prevents a
		// caller-supplied sourceSpec from weakening those exact pins.
		p.sourceSpec = typedIRStockInventorySpec{
			path: sourceSpec.path, name: sourceSpec.name,
			selected: append([]string(nil), sourceSpec.selected...),
			sources: make(map[string]string, len(sourceSpec.sources)),
		}
		for path, sum := range sourceSpec.sources {
			p.sourceSpec.sources[path] = sum
		}
		inventory, err := authenticateTypedIRStockInventory(s.profile, p.sourceSpec)
		if err != nil {
			return nil, err
		}
		// Existing stock slices notice and pinned source readback. This
		// also checks the toolchain's actual canonical LICENSE bytes.
		if err := typedIRPinSlicesEqualSource(s.profile.GoRoot, s.profile.GoVersion); err != nil {
			return nil, err
		}
		p.inventory = inventory
		for _,call:=range p.calls{if call.binarySearch||call.scalarSort||call.scalarIsSorted{
			p.cmpInventory,err=authenticateTypedIRStockInventory(s.profile,typedIRStockCmpSourceSpec())
			if err!=nil{return nil,err};break
		}}
	}
	return p, nil
}

// Pure provider preparation: F records actual direct uses only after
// the shared iter startup owner has proved and scheduled the real
// initializer. Merely finding stock SortFunc is not startup authority.
func prepareTypedIRSlicesSortProvider(s *preparedTypedIRStock,
	sourceSpec typedIRStockInventorySpec) (*preparedTypedIRSlicesSort, error) {
	return scanTypedIRSlicesSort(s, sourceSpec)
}

// SortFunc consumes the same actual selected slices dependency receipt
// as the push iterator owner. F combines identical dependency owners
// before asking the shared iter startup planner. Return a distinct copy
// so no caller can mutate this provider's retained source inventory.
func (p *preparedTypedIRSlicesSort) iterDependencies() []typedIRStockIterDependency {
	if !p.used() {
		return nil
	}
	return typedIRCloneIterDependencies([]typedIRStockIterDependency{{
		owner: p.owner, spec: p.sourceSpec, inventory: p.inventory,
	}})
}

// In original function/block/instruction order, report the actual
// verified direct use sites. Import authorization and the real startup
// event are the shared F/E owner, not effects of preparing this provider.
func (p *preparedTypedIRSlicesSort) directUses() []typedIRPushDirectUse {
	if !p.used() {
		return nil
	}
	var out []typedIRPushDirectUse
	for _, f := range p.stock.program.Functions {
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if p.usedBy[f][i.Symbol] {
					out = append(out, typedIRPushDirectUse{pkg: f.Package, symbol: i.Symbol})
				}
			}
		}
	}
	return out
}

func (p *preparedTypedIRSlicesSort) owns(source, dep *types.Package) bool {
	if p == nil || p.stock == nil || !p.used() || p.inventory == nil || p.owner != dep ||
		source == nil || p.stock.program.packageIDs[source] == 0 ||
		p.inventory.profile != p.stock.profile || p.inventory.path != "slices" {
		return false
	}
	for f, uses := range p.usedBy {
		if len(uses) == 0 {
			continue
		}
		src := p.stock.program.SourcePackage(f.Package)
		if src != nil && src.Type == source {
			for _, actual := range source.Imports() {
				if actual == dep {
					return true
				}
			}
		}
	}
	return false
}

func (p *preparedTypedIRSlicesSort) recheck(s *preparedTypedIRStock) error {
	if p == nil || p.stock != s || s == nil || !s.matches(s.program, s.owner) {
		return fmt.Errorf("different final stock SortFunc transaction")
	}
	next, err := scanTypedIRSlicesSort(s, p.sourceSpec)
	if err != nil {
		return err
	}
	if next.owner != p.owner || next.used() != p.used() ||
		len(next.calls) != len(p.calls) || len(next.usedBy) != len(p.usedBy) ||
		(p.used() && !p.inventory.same(next.inventory)) ||
        (p.cmpInventory==nil)!=(next.cmpInventory==nil) || (p.cmpInventory!=nil&&!p.cmpInventory.same(next.cmpInventory)) {
		return fmt.Errorf("different final stock SortFunc source or call ledger")
	}
	for symbol, call := range p.calls {
		if next.calls[symbol] != call {
			return fmt.Errorf("different final stock SortFunc concrete plan")
		}
	}
	for f, uses := range p.usedBy {
		if len(next.usedBy[f]) != len(uses) {
			return fmt.Errorf("different final stock SortFunc actual source uses")
		}
		for symbol := range uses {
			if !next.usedBy[f][symbol] {
				return fmt.Errorf("missing final stock SortFunc actual use")
			}
		}
	}
	return nil
}

func typedIRSlicesBinarySearchExpr(c typedIRSlicesSortCall,args []string)(string,error){
    if !c.binarySearch||len(args)!=2{return "",fmt.Errorf("different exact BinarySearch rendering plan")}
        // Sample the checked descriptor and target exactly once. The
        // lower-bound midpoint cannot overflow (0 <= lo <= hi <= len).
        // The same Go ordered scalar comparator places all NaNs first,
        // unlike Rust total_cmp. Final Go equality treats signed zeros
        // as equal and both NaNs as found. No arbitrary callback enters.
        less,err:=typedIRNativeOrderedCompareExpr(c.basic,"_g_search_slice.get(_g_search_h)","_g_search_target.clone()",true)
        if err!=nil{return "",err}
        final:="_g_search_slice.get(_g_search_lo) == _g_search_target"
        if c.basic==types.Float32||c.basic==types.Float64{
            final+=" || (_g_search_slice.get(_g_search_lo).is_nan() && _g_search_target.is_nan())"
        }
        return "{ let _g_search_slice = "+args[0]+"; let _g_search_target = "+args[1]+"; let _g_search_n = _g_search_slice.len(); let mut _g_search_lo: i64 = 0; let mut _g_search_hi = _g_search_n; while _g_search_lo < _g_search_hi { let _g_search_h = _g_search_lo + (_g_search_hi - _g_search_lo) / 2; if "+less+" { _g_search_lo = _g_search_h + 1; } else { _g_search_hi = _g_search_h; } } (_g_search_lo, _g_search_lo < _g_search_n && ("+final+")) }",nil

}

func (p *preparedTypedIRSlicesSort) callExpr(e irRustEmitter,
	c typedIRSlicesSortCall, args []string) (string, error) {
	if c.scalarSort{return typedIRSlicesScalarSortExpr(args)}
	if c.scalarCompact{return typedIRSlicesScalarCompactExpr(c,args)}
	if c.scalarConcat{return typedIRSlicesConcatExpr(args)}
	if c.scalarIsSorted{return typedIRSlicesScalarIsSortedExpr(c,args)}
	if len(args) != 2 {
		return "", fmt.Errorf("different stock SortFunc actual argument arity")
	}
	if c.linearSearch!=0{return typedIRSlicesLinearSearchExpr(c,args)}
    if c.binarySearch{return typedIRSlicesBinarySearchExpr(c,args)}
	rt, err := e.rustType(c.elem)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("crate::go_slices_sort::sort_func::<%s>(%s, %s)", rt, args[0], args[1]), nil
}

func (p *preparedTypedIRSlicesSort) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if p == nil {
		return "", false, nil
	}
	c, used := p.calls[i.Symbol]
	if !used {
		return "", false, nil
	}
	if e.interfaces == nil || p.stock == nil || !p.stock.matches(e.p, e.interfaces) ||
		!p.usedBy[e.fn][i.Symbol] {
		return "", true, irUnsupported(i.Span, "stock SortFunc lacks same prepared typed owner")
	}
	if err := p.checkSite(e.fn, i, c); err != nil {
		return "", true, irUnsupported(i.Span, "%s", err)
	}
	switch i.Op {
	case IRCall:
		args := []string{"(" + e.value(i.Inputs[0]) + ").clone()"}
		if !c.scalarSort&&!c.scalarCompact&&!c.scalarConcat&&!c.scalarIsSorted{args=append(args,"("+e.value(i.Inputs[1])+").clone()")}
		expr, err := p.callExpr(e, c, args)
		if err != nil {
			return "", true, err
		}
		code, err := e.callableAssign(i, expr)
		return code, true, err
	case IRFuncRef:
		t, ok, err := e.callableSignature(c.signature)
		if err != nil {
			return "", true, err
		}
		if !ok {
			return "", true, irUnsupported(i.Span, "stock SortFunc reference lacks actual concrete callable")
		}
		args, pattern, err := e.callableClosureArgs(t)
		if err != nil {
			return "", true, err
		}
		expr, err := p.callExpr(e, c, args)
		if err != nil {
			return "", true, err
		}
		code, err := e.callableAssign(i, "crate::go_callable::Func::new(move |"+pattern+"| "+expr+")")
		return code, true, err
	}
	return "", true, fmt.Errorf("unsupported prepared stock SortFunc operation")
}

// F owns the common module writer; this only releases the actual
// native stock asset after the same final transaction/source recheck
// and the actual generated project has the canonical Go BSD notice.
func (p *preparedTypedIRSlicesSort) assets(s *preparedTypedIRStock,
	sharedLicense []byte) ([]byte, error) {
	if p == nil || !p.used() {
		return nil, nil
	}
	if err := p.recheck(s); err != nil {
		return nil, err
	}
	if !bytes.Equal(sharedLicense, typedIRSlicesEqualLicense) {
		return nil, fmt.Errorf("different shared Go license for native stock SortFunc")
	}
	// A direct scalar search is inline Rust; only actual SortFunc
    // usage needs the existing native SortFunc module. The final source
    // and call-ledger revalidation above is required in either case.
    for _,call:=range p.calls{if !call.binarySearch&&!call.scalarSort&&!call.scalarCompact&&!call.scalarConcat&&!call.scalarIsSorted&&call.linearSearch==0{return typedIRSlicesSortRuntime,nil}}
    return nil,nil
}
