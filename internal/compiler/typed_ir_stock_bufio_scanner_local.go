package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
)

// A single local nonescaping scanner constructed from the real canonical
// strings.NewReader with an actually checked finite constant string shorter
// than the default initial buffer. No user Reader callback, capacity, Split,
// Bytes alias, sentinel identity, other constructors or external I/O.
type typedIRLocalScannerMethod struct {
	receipt     *typedIRCheckedMethodSite
	method      *types.Func
	call        *ast.CallExpr
	load        IRValueID
	position    typedIRStaticCallablePosition
	instruction IRInstr
}
type typedIRLocalScanner struct {
	owner                          *preparedTypedIRStock
	startup                        *typedIRLocalScannerStartup
	frame                          *IRFunction
	source                         *Package
	stock                          *types.Package
	nominal                        *types.Named
	ptr                            *types.Pointer
	fields                         [11]*types.Var
	reader                         *typedIRStringReaderOwner
	ctor, readerCtor               *typedIRCheckedExternalFunctionSite
	readerValue, box, scannerValue IRValueID
	store                          typedIRStaticCallablePosition
	variable                       *types.Var
	slot                           IRSymbolID
	text                           string
	methods                        map[*types.Func]bool
	sites                          map[IRValueID]typedIRLocalScannerMethod
}

func prepareTypedIRLocalScanner(s *preparedTypedIRStock) (*typedIRLocalScanner, error) {
	r, e := proveTypedIRLocalScanner(s)
	if e != nil || r == nil {
		return r, e
	}
	r.startup, e = authenticateTypedIRLocalScannerStartup(s.program, r.stock, r.reader.pkg)
	if e != nil {
		return nil, e
	}
	return r, nil
}
func proveTypedIRLocalScanner(s *preparedTypedIRStock) (*typedIRLocalScanner, error) {
	if s == nil || s.program == nil || s.bindings == nil || s.owner == nil {
		return nil, nil
	}
	p, b, q := s.program, s.bindings, s.owner
	fail := func(reason string) (*typedIRLocalScanner, error) {
		return nil, fmt.Errorf("unproved canonical local finite bufio.Scanner: %s", reason)
	}
	var stock *types.Package
	for _, t := range p.Types[1:] {
		if n, ok := t.Go.(*types.Named); ok && n.Obj().Name() == "Scanner" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "bufio" && p.packageIDs[n.Obj().Pkg()] == 0 {
			if stock != nil && stock != n.Obj().Pkg() {
				return fail("different actual stock package")
			}
			stock = n.Obj().Pkg()
		}
	}
	if stock == nil {
		return nil, nil
	}
	if b.Program != p || b.Graph == nil || q.program != p || s.profile != p.StockProfile || !typedIRMathPureOrdinaryCommand(p, p.StockProfile) || len(p.Packages) != 2 || p.IntBits != 64 || q.nativeStringReader == nil || s.stringIndex != nil {
		return fail("actual ordinary local Reader/Scanner profile")
	}
	actual, e := q.actualStockPackage("bufio")
	if e != nil || actual != stock || !stock.Complete() {
		return fail("different canonical bufio import")
	}
	reader := q.nativeStringReader
	f := p.Function(p.Entry)
	if f == nil || f.Body == nil || f.Closure != 0 || f.Receiver != 0 || f.InitOwner || len(f.Captures) != 0 || len(f.CapturedCells) != 0 || !typedIRStaticCallableFamilyBody(b, f) {
		return fail("ordinary local entry")
	}
	source := p.SourcePackage(f.Package)
	if source == nil || source.Type == nil || source.Info == nil || len(source.Type.Imports()) != 2 {
		return fail("exact finite source imports")
	}
	direct := map[*types.Package]bool{}
	for _, dep := range source.Type.Imports() {
		direct[dep] = true
	}
	if !direct[stock] || !direct[reader.pkg] {
		return fail("actual strings/bufio direct imports")
	}
	scannerObj, _ := stock.Scope().Lookup("Scanner").(*types.TypeName)
	if scannerObj == nil || scannerObj.Pkg() != stock || scannerObj.IsAlias() {
		return fail("actual canonical Scanner type")
	}
	nominal, ok := scannerObj.Type().(*types.Named)
	if !ok || nominal.Obj() != scannerObj {
		return fail("actual Scanner nominal storage")
	}
	ptr := types.NewPointer(nominal)
	layout, ok := nominal.Underlying().(*types.Struct)
	if !ok || layout.NumFields() != 11 {
		return fail("actual Scanner record")
	}
	actualIO, e := q.actualStockPackage("io")
	if e != nil || actualIO == nil {
		return fail("actual indirect io owner")
	}
	ioReader, _ := actualIO.Scope().Lookup("Reader").(*types.TypeName)
	split, _ := stock.Scope().Lookup("SplitFunc").(*types.TypeName)
	if ioReader == nil || split == nil {
		return fail("actual private Scanner fields")
	}
	r := &typedIRLocalScanner{owner: s, frame: f, source: source, stock: stock, nominal: nominal, ptr: ptr, reader: reader, methods: map[*types.Func]bool{}, sites: map[IRValueID]typedIRLocalScannerMethod{}}
	names := []string{"r", "split", "maxTokenSize", "token", "buf", "start", "end", "err", "empties", "scanCalled", "done"}
	byteSlice := types.NewSlice(types.Typ[types.Byte])
	errorType := types.Universe.Lookup("error").Type()
	fieldTypes := []types.Type{ioReader.Type(), split.Type(), types.Typ[types.Int], byteSlice, byteSlice, types.Typ[types.Int], types.Typ[types.Int], errorType, types.Typ[types.Int], types.Typ[types.Bool], types.Typ[types.Bool]}
	for j, name := range names {
		field := layout.Field(j)
		if field.Name() != name || field.Pkg() != stock || field.Embedded() || layout.Tag(j) != "" || !types.Identical(field.Type(), fieldTypes[j]) {
			return fail("actual canonical Scanner field types")
		}
		r.fields[j] = field
	}
	ctor, _ := stock.Scope().Lookup("NewScanner").(*types.Func)
	if ctor == nil || ctor.Origin() != ctor || !irStdSignature(typedIRStockCallableSignature(ctor.Type()), false, []types.Type{ioReader.Type()}, []types.Type{ptr}) {
		return fail("actual canonical constructor signature")
	}
	for name, result := range map[string]types.Type{"Scan": types.Typ[types.Bool], "Text": types.Typ[types.String], "Err": errorType} {
		sel := types.NewMethodSet(ptr).Lookup(stock, name)
		if sel == nil || len(sel.Index()) != 1 {
			return fail("actual canonical Scanner method set")
		}
		m, ok := sel.Obj().(*types.Func)
		if !ok || m.Origin() != m || m.Pkg() != stock || !irStdSignature(typedIRStockCallableSignature(m.Type()), false, nil, []types.Type{result}) {
			return fail("actual canonical Scanner method signature")
		}
		sig := m.Type().(*types.Signature)
		if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), ptr) {
			return fail("actual canonical Scanner receiver")
		}
		r.methods[m] = true
	}
	ix := newTypedIRStaticCallableIndex(b, f, newTypedIRRecursiveMethodFileIndex(p))
	if ix == nil || ix.base == nil || ix.base.source != source {
		return fail("actual source/physical index")
	}
	x := typedIRClosedIndexedSourceStorage(b, f, ix)
	census := typedIRClosedIndexedEdges(f)
	// Observe only the actual canonical direct two nested constructors.
	for _, block := range f.Blocks[1:] {
		for j, i := range block.Instrs {
			if i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) {
				continue
			}
			actual := p.Symbols[i.Symbol].Object
			if actual != ctor && actual != reader.newReader {
				continue
			}
			site, e := typedIRCheckedDirectDependencyFunctionCall(b, f, block.ID, j, actual.(*types.Func))
			if e != nil || site == nil || len(i.Inputs) != 1 || len(i.Results) != 1 {
				return fail("actual direct constructor receipt")
			}
			if actual == ctor {
				if r.ctor != nil {
					return fail("multiple actual Scanner constructors")
				}
				r.ctor = site
				r.scannerValue = i.Results[0]
				r.box = i.Inputs[0]
			} else {
				if r.readerCtor != nil {
					return fail("multiple actual Reader constructors")
				}
				r.readerCtor = site
				r.readerValue = i.Results[0]
			}
		}
	}
	if r.ctor == nil || r.readerCtor == nil || len(r.ctor.expression.Args) != 1 || len(r.readerCtor.expression.Args) != 1 || ast.Unparen(r.ctor.expression.Args[0]) != r.readerCtor.expression {
		return fail("actual directly nested Reader/Scanner source")
	}
	text := source.Info.Types[r.readerCtor.expression.Args[0]].Value
	if text == nil || text.Kind() != constant.String {
		return fail("finite constant in-memory Reader input")
	}
	r.text = constant.StringVal(text)
	// Strict first scope fits inside the real initial 4096-byte Scanner
	// buffer, so no growth, error or empty-progress path can be observed.
	if len(r.text) >= 4096 {
		return fail("finite in-memory Reader exceeds initial Scanner buffer")
	}
	readerAt := typedIRStaticCallablePosition{r.readerCtor.block, r.readerCtor.index}
	ctorAt := typedIRStaticCallablePosition{r.ctor.block, r.ctor.index}
	if !x.value(r.readerCtor.expression.Args[0], r.readerCtor.instruction.Inputs[0], types.Typ[types.String], readerAt, 0, false) {
		return fail("actual sampled finite input")
	}
	box, ok := ix.producer(r.box)
	if !ok || box.Op != IRBox || len(box.Inputs) != 1 || box.Inputs[0] != r.readerValue || len(box.Results) != 1 || box.Results[0] != r.box || census.uses[r.box] != 1 || census.uses[r.readerValue] != 1 || !ix.dominates(readerAt, ix.positions[r.box]) || !ix.dominates(ix.positions[r.box], ctorAt) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, r.readerValue), reader.ptr) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, r.box), ioReader.Type()) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, r.scannerValue), ptr) {
		return fail("actual sole Reader-to-interface-to-Scanner geometry")
	}
	// One actual short declaration binding; all pointer uses are sampled
	// direct method receivers and all physical storage uses are accounted.
	var assignment *ast.AssignStmt
	ast.Inspect(f.Body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || ast.Unparen(a.Rhs[0]) != r.ctor.expression {
			return true
		}
		if assignment != nil {
			return false
		}
		assignment = a
		return true
	})
	if assignment == nil {
		return fail("actual direct local Scanner declaration")
	}
	id, ok := ast.Unparen(assignment.Lhs[0]).(*ast.Ident)
	if !ok {
		return fail("actual lexical Scanner identifier")
	}
	r.variable, _ = source.Info.Defs[id].(*types.Var)
	if r.variable == nil || !types.Identical(r.variable.Type(), ptr) {
		return fail("actual Scanner lexical variable type")
	}
	r.slot = b.locals[f.Instance][r.variable]
	if r.slot == 0 || int(r.slot) >= len(p.Symbols) || p.Symbols[r.slot].Object != r.variable || p.Symbols[r.slot].Global || p.Symbols[r.slot].External || p.Symbols[r.slot].Package != f.Package {
		return fail("actual Scanner lexical slot")
	}
	places := map[IRPlaceID]bool{}
	loads := map[IRValueID]bool{}
	var declare typedIRStaticCallablePosition
	for _, block := range f.Blocks[1:] {
		for j, op := range block.Instrs {
			if op.Op == IRDeclare && op.Symbol == r.slot {
				if declare.block != 0 {
					return fail("multiple actual Scanner slot declarations")
				}
				declare = typedIRStaticCallablePosition{block.ID, j}
			}
			if op.Op != IRStore || len(op.Places) != 1 || len(op.Inputs) != 1 {
				continue
			}
			pid := op.Places[0]
			if pid == 0 || int(pid) >= len(f.Places) || f.Places[pid].Symbol != r.slot {
				continue
			}
			if r.store.block != 0 || f.Places[pid].Kind != IRPlaceSymbol || op.Inputs[0] != r.scannerValue || census.placeUses[pid] == nil || len(census.placeUses[pid]) != 1 || census.parents[pid] != 0 {
				return fail("sole actual Scanner constructor store")
			}
			r.store = typedIRStaticCallablePosition{block.ID, j}
			places[pid] = true
		}
	}
	if declare.block == 0 || r.store.block == 0 || census.uses[r.scannerValue] != 1 || census.symbols[r.slot] != 1 || !ix.dominates(ctorAt, r.store) || !ix.dominates(declare, r.store) {
		return fail("actual complete Scanner local initialization")
	}
	calls := map[*ast.SelectorExpr]*ast.CallExpr{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		selection := source.Info.Selections[sel]
		if selection != nil {
			m, _ := selection.Obj().(*types.Func)
			if r.methods[m] {
				calls[sel] = c
			}
		}
		return true
	})
	used := map[*ast.Ident]bool{}
	seenCalls := map[*ast.CallExpr]bool{}
	allowedStock := map[*ast.Ident]types.Object{}
	for _, site := range []*typedIRCheckedExternalFunctionSite{r.ctor, r.readerCtor} {
		sel, ok := ast.Unparen(site.expression.Fun).(*ast.SelectorExpr)
		if !ok {
			return fail("actual qualified constructor")
		}
		allowedStock[sel.Sel] = site.origin
	}
	for _, block := range f.Blocks[1:] {
		for j, i := range block.Instrs {
			if i.Op != IRMethodRef || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) {
				continue
			}
			m, _ := p.Symbols[i.Symbol].Object.(*types.Func)
			if !r.methods[m] {
				continue
			}
			receipt, e := b.checkedBoundMethodSite(f, i)
			if e != nil || receipt == nil || receipt.source != source || receipt.ref.Origin != m || receipt.ref.ReceiverMode != typedIRPointerReceiver || receipt.block != block.ID || receipt.instructionIndex != j {
				return fail("actual bound Scanner method receipt")
			}
			id, ok := ast.Unparen(receipt.selector.X).(*ast.Ident)
			if !ok || source.Info.Uses[id] != r.variable || used[id] {
				return fail("actual lexical Scanner receiver")
			}
			call := calls[receipt.selector]
			if call == nil || seenCalls[call] || len(i.Inputs) != 1 || len(i.Results) != 1 || i.Receiver != IRReceiverPointer {
				return fail("actual direct nonescaping Scanner call")
			}
			recv := i.Inputs[0]
			load, ok := ix.producer(recv)
			refAt := typedIRStaticCallablePosition{block.ID, j}
			if !ok || load.Op != IRLoad || len(load.Places) != 1 || len(load.Inputs) != 0 || len(load.Results) != 1 || load.Results[0] != recv || census.uses[recv] != 1 || !ix.dominates(r.store, ix.positions[recv]) || !ix.dominates(ix.positions[recv], refAt) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, recv), ptr) {
				return fail("actual Scanner slot load")
			}
			pid := load.Places[0]
			if pid == 0 || int(pid) >= len(f.Places) || f.Places[pid].Kind != IRPlaceSymbol || f.Places[pid].Symbol != r.slot || !x.symbol(id, pid, ptr) || places[pid] || len(census.placeUses[pid]) != 1 || census.parents[pid] != 0 {
				return fail("actual Scanner lexical receiver place")
			}
			value := i.Results[0]
			if census.uses[value] != 1 || r.sites[value].receipt != nil {
				return fail("actual sole bound Scanner callable use")
			}
			var invocation typedIRStaticCallablePosition
			var actual IRInstr
			for _, bb := range f.Blocks[1:] {
				for k, op := range bb.Instrs {
					if op.Callee != value {
						continue
					}
					if invocation.block != 0 || op.Op != IRCall || op.Symbol != 0 || op.Span != p.SpanNode(call) || op.Spread || op.Ellipsis || len(op.Inputs) != 0 || len(call.Args) != 0 {
						return fail("actual immediate Scanner method consumption")
					}
					invocation = typedIRStaticCallablePosition{bb.ID, k}
					actual = op
				}
			}
			sig := typedIRStockCallableSignature(m.Type())
			if invocation.block == 0 || !ix.dominates(refAt, invocation) || (len(actual.Results) != 0 && len(actual.Results) != 1) {
				return fail("actual Scanner result geometry")
			}
			for k, v := range actual.Results {
				if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, v), sig.Results().At(k).Type()) {
					return fail("actual Scanner result type")
				}
			}
			r.sites[value] = typedIRLocalScannerMethod{receipt: receipt, method: m, call: call, load: recv, position: invocation, instruction: typedIRMethodSiteCloneInstruction(actual)}
			used[id] = true
			seenCalls[call] = true
			places[pid] = true
			loads[recv] = true
			allowedStock[receipt.selector.Sel] = m
		}
	}
	if len(r.sites) == 0 || len(seenCalls) != len(calls) {
		return fail("complete original Scanner method roster")
	}
	// No source-level observer of any other stock object, including the
	// exported sentinel errors, private fields, alternate split or buffer.
	for _, row := range p.Packages[1:] {
		if row.Source == nil || row.Source.Info == nil {
			return fail("actual complete source package")
		}
		for id, obj := range row.Source.Info.Uses {
			if obj == nil {
				continue
			}
			if obj.Pkg() == stock || obj.Pkg() == reader.pkg {
				if row.Source != source || allowedStock[id] != obj {
					return fail("unowned stock source occurrence")
				}
			}
			if obj == r.variable && (row.Source != source || !used[id]) {
				return fail("unowned Scanner use or escape")
			}
		}
	}
	for _, ff := range p.Functions {
		if ff == nil {
			return fail("actual complete frames")
		}
		for _, slot := range append(append([]IRSymbolID{}, ff.Captures...), ff.CapturedCells...) {
			if slot == r.slot {
				return fail("escaping Scanner capture")
			}
		}
		for _, block := range ff.Blocks[1:] {
			for _, op := range block.Instrs {
				if op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) {
					continue
				}
				obj := p.Symbols[op.Symbol].Object
				if obj == nil || obj.Pkg() != stock && obj.Pkg() != reader.pkg {
					continue
				}
				if ff != f {
					return fail("unowned stock frame")
				}
				if obj == ctor || obj == reader.newReader {
					if op.Op != IRCall || len(op.Results) != 1 || (obj == ctor && op.Results[0] != r.scannerValue) || (obj == reader.newReader && op.Results[0] != r.readerValue) {
						return fail("unowned constructor")
					}
				} else if op.Op != IRMethodRef || len(op.Results) != 1 || r.sites[op.Results[0]].receipt == nil {
					return fail("unowned stock physical method")
				}
			}
		}
		for j, place := range ff.Places[1:] {
			typ := typedIRMethodSiteType(p, place.Type)
			if typ == nil {
				continue
			}
			if !types.Identical(typ, ptr) && !types.Identical(typ, nominal) && !types.Identical(typ, reader.ptr) && !types.Identical(typ, reader.value) && place.Symbol != r.slot {
				continue
			}
			pid := IRPlaceID(j + 1)
			if ff != f || place.Symbol != r.slot || place.Kind != IRPlaceSymbol || !types.Identical(typ, ptr) {
				return fail("unowned Scanner/Reader storage")
			}
			if !places[pid] && (len(census.placeUses[pid]) != 0 || census.parents[pid] != 0) {
				return fail("unowned actual scanner place use")
			}
		}
		for _, v := range ff.Values[1:] {
			ty := typedIRMethodSiteType(p, v.Type)
			if ty == nil {
				continue
			}
			if types.Identical(ty, nominal) || types.Identical(ty, reader.value) {
				return fail("unowned stock value copy")
			}
			if types.Identical(ty, ptr) && (ff != f || v.ID != r.scannerValue && !loads[v.ID]) {
				return fail("unowned scanner pointer")
			}
			if types.Identical(ty, reader.ptr) && (ff != f || v.ID != r.readerValue) {
				return fail("unowned reader pointer")
			}
			if types.Identical(ty, ioReader.Type()) && (ff != f || v.ID != r.box) {
				return fail("unowned Reader interface")
			}
		}
	}
	return r, nil
}

func (r *typedIRLocalScanner) matches(obj types.Object) bool {
	if r == nil || r.ctor == nil || obj == nil {
		return false
	}
	m, _ := obj.(*types.Func)
	return r.ctor.origin == m || r.methods[m]
}
func (r *typedIRLocalScanner) owns(source, dep *types.Package) bool {
	return r != nil && r.source != nil && r.source.Type == source && r.stock == dep && r.revalidate()
}
func (r *typedIRLocalScanner) revalidate() bool {
	if r == nil || r.owner == nil || r.owner.scanner != r || r.reader == nil || r.startup == nil || r.owner.ioStartup == nil || r.owner.ioStartup.program != r.owner.program || r.owner.ioStartup.owner == nil || r.owner.ioStartup.owner.Path() != "io" || !reflect.DeepEqual(r.owner.ioStartup.inventory, r.startup.ioSource) || r.startup.program != r.owner.program || r.startup.profile != r.owner.profile || r.startup.stock != r.stock || r.startup.strings != r.reader.pkg {
		return false
	}
	fresh, e := proveTypedIRLocalScanner(r.owner)
	if e != nil || fresh == nil || fresh.frame != r.frame || fresh.source != r.source || fresh.stock != r.stock || fresh.nominal != r.nominal || fresh.fields != r.fields || fresh.reader != r.reader || !fresh.ctor.same(r.ctor) || !fresh.readerCtor.same(r.readerCtor) || fresh.readerValue != r.readerValue || fresh.box != r.box || fresh.scannerValue != r.scannerValue || fresh.store != r.store || fresh.variable != r.variable || fresh.slot != r.slot || fresh.text != r.text || !reflect.DeepEqual(fresh.methods, r.methods) || len(fresh.sites) != len(r.sites) {
		return false
	}
	for key, site := range r.sites {
		v, ok := fresh.sites[key]
		if !ok || !site.receipt.same(v.receipt) || site.method != v.method || site.call != v.call || site.load != v.load || site.position != v.position || !reflect.DeepEqual(site.instruction, v.instruction) {
			return false
		}
	}
	return true
}
func (r *typedIRLocalScanner) recheckStartup() error {
	if !r.revalidate() {
		return fmt.Errorf("different actual local Scanner proof")
	}
	fresh, e := authenticateTypedIRLocalScannerStartup(r.owner.program, r.stock, r.reader.pkg)
	if e != nil {
		return e
	}
	if !r.startup.same(fresh) {
		return fmt.Errorf("different actual selected Scanner startup")
	}
	return nil
}

func (r *typedIRLocalScanner) instruction(e irRustEmitter, i IRInstr) (string, error) {
	fail := func() (string, error) {
		return "", irUnsupported(i.Span, "different actual proved local finite Scanner site")
	}
	if !r.revalidate() || e.fn != r.frame {
		return fail()
	}
	typ, err := e.rustType(e.p.TypeID(r.nominal))
	if err != nil {
		return "", err
	}
	names := [11]string{}
	for j, v := range r.fields {
		names[j] = e.memoryFieldName(j, v.Name())
	}
	if i.Op == IRCall && reflect.DeepEqual(i, r.ctor.instruction) {
		readerField := e.memoryFieldName(0, r.reader.fields[0].Name())
		expr := fmt.Sprintf("{ let input = (%s).deref_place().load().%s.clone(); let mut state = <%s>::default(); state.%s = (%s).clone(); state.%s = 65536i64; state.%s = i64::try_from(input.len()).expect(\"Go int overflow\"); state.%s = crate::go_memory::Slice::literal(input); crate::go_memory::Ptr::new(state) }", e.value(r.readerValue), readerField, typ, names[0], e.value(r.box), names[2], names[6], names[4])
		return e.value(r.scannerValue) + " = " + expr + ";\n", nil
	}
	if i.Op != IRMethodRef || len(i.Results) != 1 {
		return fail()
	}
	site, ok := r.sites[i.Results[0]]
	if !ok || !typedIRSameCheckedMethodInstruction(site.receipt.instruction, i) {
		return fail()
	}
	receiver, capture, project, err := e.nativePointerMethodReceiver(i)
	if err != nil {
		return "", err
	}
	ptr, ok := e.memoryShape(receiver)
	if !ok || ptr.Kind != IRTypePointer || ptr.Elem == 0 || int(ptr.Elem) >= len(e.p.Types) || !types.Identical(e.p.Types[ptr.Elem].Go, r.nominal) {
		return fail()
	}
	shape, ok := e.memoryShape(ptr.Elem)
	if !ok || shape.Kind != IRTypeStruct || len(shape.Fields) != len(r.fields) {
		return fail()
	}
	for j, v := range r.fields {
		if shape.Fields[j].Name != v.Name() || !typedIRMethodSiteIdentical(typedIRMethodSiteType(e.p, shape.Fields[j].Type), v.Type()) {
			return fail()
		}
	}
	sig := typedIRStockCallableSignature(site.method.Type())
	args, result, err := e.interfaceMethodTypes(sig)
	if err != nil {
		return "", err
	}
	body := project + "let slot = receiver.deref_place(); "
	switch site.method.Name() {
	case "Text":
		body += fmt.Sprintf("slot.load().%s.to_vec()", names[3])
	case "Err":
		body += "crate::go_interface::InterfaceValue::nil()"
	case "Scan":
		// Actual finite Reader bytes are already sampled at construction.
		// No dynamic callback or grow/error path is reachable in this
		// checked scope. Default ScanLines strips one trailing CR and
		// returns empty terminated tokens, but not a new empty EOF token.
		body += fmt.Sprintf("let mut state = slot.load(); state.%s = true; let input = state.%s.to_vec(); let start = usize::try_from(state.%s).expect(\"invalid scanner offset\"); let end = usize::try_from(state.%s).expect(\"invalid scanner end\"); if state.%s || start >= end { state.%s = true; state.%s = crate::go_memory::Slice::default(); slot.store(state); false } else { let remaining = &input[start..end]; let newline = remaining.iter().position(|b| *b == b'\\n'); let line_end = newline.unwrap_or(remaining.len()); let token_end = if line_end != 0 && remaining[line_end - 1] == b'\\r' { line_end - 1 } else { line_end }; state.%s = crate::go_memory::Slice::literal(remaining[..token_end].to_vec()); state.%s = i64::try_from(start + line_end + usize::from(newline.is_some())).expect(\"Go int overflow\"); slot.store(state); true }", names[9], names[4], names[5], names[6], names[10], names[10], names[3], names[3], names[5])
	default:
		return fail()
	}
	expr := fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |_arguments: %s| -> %s { %s }) }", capture, args, result, args, result, body)
	return e.value(i.Results[0]) + " = " + expr + ";\n", nil
}
