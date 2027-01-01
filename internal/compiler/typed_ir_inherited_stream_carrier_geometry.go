package compiler

// Non-granting checked inherited stream carrier geometry. This receipt observes
// a bounded ordinary selected source/physical graph. It does not own an os
// import, register a method, change a Box, authorize stock I/O, or emit.
// The same actual checked source and fully converged graph must rejoin before
// any independent provider considers these observations.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRInheritedCarrierRole struct {
	variable    *types.Var
	field       *types.Var
	source      *ast.SelectorExpr
	key         *ast.KeyValueExpr
	ordinal     int
	role        borrowedProcessFileRole
	load, box   typedIRStaticCallablePosition
	root, boxed IRValueID
	place       IRPlaceID
}
type typedIRInheritedCarrierUse struct {
	source                                *ast.SelectorExpr
	call                                  *ast.CallExpr
	frame                                 *IRFunction
	ordinal, arg                          int
	target                                typedIRCallableRef
	receiverLoad, fieldLoad, consumer     typedIRStaticCallablePosition
	receiverPlace, derefPlace, fieldPlace IRPlaceID
	receiverValue, value                  IRValueID
}
type typedIRInheritedCarrierCapture struct {
	closure  *typedIRClosure
	frame    *IRFunction
	creation typedIRStaticCallablePosition
	ordinal  int
	place    IRPlaceID
}
type typedIRInheritedCarrierRow struct {
	frame       *IRFunction
	at          typedIRStaticCallablePosition
	instruction IRInstr
}
type typedIRInheritedCarrierPlace struct {
	frame *IRFunction
	place IRPlace
}
type typedIRInheritedCarrierProof struct {
	program                    *IRProgram
	bindings                   *typedIRInstanceBindings
	archive                    *typedIROrdinaryArchivedSource
	source                     *Package
	file                       *ast.File
	constructor                *ast.CompositeLit
	address                    *ast.UnaryExpr
	selector                   *ast.SelectorExpr
	invocation                 *ast.CallExpr
	holder                     *types.Named
	holderPointer              types.Type
	method                     *types.Func
	receiver                   *types.Var
	caller, target             *IRFunction
	receiverSymbol             IRSymbolID
	roles                      []typedIRInheritedCarrierRole
	composite, formation, call typedIRStaticCallablePosition
	carrier, callable          IRValueID
	uses                       []typedIRInheritedCarrierUse
	captures                   []typedIRInheritedCarrierCapture
	rows                       []typedIRInheritedCarrierRow
	places                     []typedIRInheritedCarrierPlace
}
type typedIRInheritedCarrierIndex struct {
	f           *IRFunction
	definitions map[IRValueID]typedIRStaticCallablePosition
	uses        map[IRValueID]int
	placeUses   map[IRPlaceID]int
}

func typedIRInheritedCarrierIndexFor(f *IRFunction) *typedIRInheritedCarrierIndex {
	if f == nil || len(f.Blocks) < 2 || len(f.Values) == 0 || len(f.Places) == 0 || len(f.Blocks) > 8192 || len(f.Values) > 65536 || len(f.Places) > 65536 {
		return nil
	}
	r := &typedIRInheritedCarrierIndex{f: f, definitions: map[IRValueID]typedIRStaticCallablePosition{}, uses: map[IRValueID]int{}, placeUses: map[IRPlaceID]int{}}
	value := func(v IRValueID) bool { return v != 0 && int(v) < len(f.Values) && f.Values[v].ID == v }
	place := func(v IRPlaceID) bool { return v != 0 && int(v) < len(f.Places) && f.Places[v].ID == v }
	for j, b := range f.Blocks[1:] {
		if b.ID != IRBlockID(j+1) {
			return nil
		}
		for k, i := range b.Instrs {
			for _, v := range i.Results {
				if !value(v) || r.definitions[v].block != 0 {
					return nil
				}
				r.definitions[v] = typedIRStaticCallablePosition{b.ID, k}
			}
			for _, v := range i.Inputs {
				if !value(v) {
					return nil
				}
				r.uses[v]++
			}
			if i.Callee != 0 {
				if !value(i.Callee) {
					return nil
				}
				r.uses[i.Callee]++
			}
			for _, v := range i.Places {
				if !place(v) {
					return nil
				}
				r.placeUses[v]++
			}
			for _, c := range i.SelectCases {
				for _, v := range []IRValueID{c.Channel, c.Send} {
					if v != 0 {
						if !value(v) {
							return nil
						}
						r.uses[v]++
					}
				}
			}
		}
		for _, v := range b.Term.Inputs {
			if !value(v) {
				return nil
			}
			r.uses[v]++
		}
	}
	for n, x := range f.Places[1:] {
		if x.ID != IRPlaceID(n+1) {
			return nil
		}
		if x.Parent != 0 {
			if !place(x.Parent) {
				return nil
			}
			r.placeUses[x.Parent]++
		}
		for _, v := range []IRValueID{x.Base, x.Index} {
			if v != 0 {
				if !value(v) {
					return nil
				}
				r.uses[v]++
			}
		}
	}
	return r
}
func (x *typedIRInheritedCarrierIndex) at(a typedIRStaticCallablePosition) (IRInstr, bool) {
	if x == nil || a.block == 0 || int(a.block) >= len(x.f.Blocks) || a.index < 0 || a.index >= len(x.f.Blocks[a.block].Instrs) {
		return IRInstr{}, false
	}
	return x.f.Blocks[a.block].Instrs[a.index], true
}
func (x *typedIRInheritedCarrierIndex) def(v IRValueID) (typedIRStaticCallablePosition, IRInstr, bool) {
	if x == nil {
		return typedIRStaticCallablePosition{}, IRInstr{}, false
	}
	a := x.definitions[v]
	i, ok := x.at(a)
	return a, i, ok
}
func (x *typedIRInheritedCarrierIndex) find(op IROp, span IRSpan) (typedIRStaticCallablePosition, IRInstr, bool) {
	var at typedIRStaticCallablePosition
	var found IRInstr
	if x == nil || span.File == 0 {
		return at, found, false
	}
	for _, b := range x.f.Blocks[1:] {
		for k, i := range b.Instrs {
			if i.Op == op && i.Span == span {
				if at.block != 0 {
					return at, found, false
				}
				at = typedIRStaticCallablePosition{b.ID, k}
				found = i
			}
		}
	}
	return at, found, at.block != 0
}
func typedIRInheritedCarrierPlaceSymbol(p *IRProgram, f *IRFunction, id IRPlaceID, s IRSymbolID, t types.Type) bool {
	if p == nil || f == nil || id == 0 || int(id) >= len(f.Places) || s == 0 || int(s) >= len(p.Symbols) {
		return false
	}
	pl := f.Places[id]
	row := p.Symbols[s]
	return pl.ID == id && pl.Kind == IRPlaceSymbol && pl.Symbol == s && pl.Parent == 0 && pl.Base == 0 && pl.Index == 0 && len(pl.Field) == 0 &&
		row.ID == s && row.Kind == IRSymbolVar && row.Type == pl.Type && typedIRMethodSiteIdentical(typedIRMethodSiteType(p, pl.Type), t)
}
func typedIRInheritedCarrierLoad(p *IRProgram, f *IRFunction, i IRInstr, t types.Type) bool {
	return i.Op == IRLoad && typedIRProcessStreamPlainTransfer(i) && len(i.Inputs) == 0 && len(i.Results) == 1 && len(i.Places) == 1 &&
		typedIRMethodSiteIdentical(typedIRMethodSiteType(p, i.Type), t) && typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, i.Results[0]), t)
}
func typedIRInheritedCarrierRememberRow(r *typedIRInheritedCarrierProof, f *IRFunction, at typedIRStaticCallablePosition, i IRInstr) {
	r.rows = append(r.rows, typedIRInheritedCarrierRow{f, at, typedIRInterfaceInventoryCloneInstruction(i)})
}
func typedIRInheritedCarrierRememberPlace(r *typedIRInheritedCarrierProof, f *IRFunction, id IRPlaceID) {
	p := f.Places[id]
	p.Field = append([]int(nil), p.Field...)
	r.places = append(r.places, typedIRInheritedCarrierPlace{f, p})
}
func typedIRInheritedCarrierCanonicalIO(p *IRProgram, src *Package, t types.Type, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj() == nil || n.Obj().Pkg() == nil {
		return false
	}
	dep := n.Obj().Pkg()
	if dep.Path() != "io" || !dep.Complete() || !p.StockPaths["io"] || p.packageIDs[dep] != 0 || dep.Scope().Lookup(name) != n.Obj() {
		return false
	}
	count := 0
	for _, x := range src.Type.Imports() {
		if x == dep {
			count++
		}
		if x.Path() == "io" && x != dep {
			return false
		}
	}
	i, ok := n.Underlying().(*types.Interface)
	if !ok || i.NumMethods() != 1 || i.NumExplicitMethods() != 1 || i.NumEmbeddeds() != 0 || count != 1 {
		return false
	}
	meth := i.ExplicitMethod(0)
	method := "Write"
	if name == "Reader" {
		method = "Read"
	}
	return meth != nil && meth.Pkg() == dep && meth.Name() == method && irStdSignature(typedIRSignatureWithoutReceiver(meth.Type()), false, []types.Type{types.NewSlice(types.Typ[types.Byte])}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()})
}
func typedIRInheritedCarrierSelectedSource(p *IRProgram, b *typedIRInstanceBindings) (*typedIRInheritedCarrierProof, error) {
	bad := func(why string) (*typedIRInheritedCarrierProof, error) {
		return nil, fmt.Errorf("unproved inherited stream carrier source: %s", why)
	}
	if p == nil || b == nil || b.Program != p || b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) || !typedIRProcessExitOrdinary(p) || p.ownedV7 != nil || p.pureSDKDiagnostic != nil || p.exampleSourceProofMode || len(p.Functions) > 4096 {
		return bad("different ordinary selected graph")
	}
	if e := p.checkSourceSnapshot(); e != nil {
		return nil, e
	}
	if p.archiveSource != nil {
		if e := p.archiveSource.verify(p); e != nil {
			return nil, e
		}
	}
	r := &typedIRInheritedCarrierProof{program: p, bindings: b, archive: p.archiveSource}
	seen := map[*ast.Ident]bool{}
	roles := map[borrowedProcessFileRole]bool{}
	for _, pkg := range p.Packages[1:] {
		src := pkg.Source
		if src == nil || src.Info == nil || src.Type == nil || p.packageIDs[src.Type] != pkg.ID {
			return bad("different selected source owner")
		}
		for _, file := range src.Files {
			fid := p.fileIDs[file]
			if fid == 0 || int(fid) >= len(p.Files) || p.Files[fid].AST != file || p.Files[fid].Package != pkg.ID {
				return bad("different selected file owner")
			}
			up := parentNodes(file)
			var failure string
			ast.Inspect(file, func(n ast.Node) bool {
				if failure != "" {
					return false
				}
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				v := typedIRDiagnosticInheritedStreamVariable(p, src.Info.Uses[id])
				if v == nil {
					return true
				}
				sel, ok := up[id].(*ast.SelectorExpr)
				if !ok || sel.Sel != id || seen[id] || !typedIRDiagnosticStreamSourceBinding(src, file, sel, id, v) {
					failure = "different canonical stream lexical selector"
					return false
				}
				prev := borrowedProcessFieldSite(src, up, sel)
				if prev.value != v || prev.owner == nil || prev.field == nil || prev.role == 0 || roles[prev.role] || !typedIRPrivatePointerLocalLexical(src, ast.Unparen(sel.X).(*ast.Ident), prev.qualifier) {
					failure = "unproved keyed stream field"
					return false
				}
				os := v.Pkg()
				named, ok := os.Scope().Lookup("File").(*types.TypeName)
				if !os.Complete() || os.Scope().Lookup(v.Name()) != v || !ok || !types.Identical(v.Type(), types.NewPointer(named.Type())) {
					failure = "different canonical os.File"
					return false
				}
				span := p.SpanNode(sel)
				idspan := p.SpanNode(id)
				if span.File != fid || idspan.File != fid || idspan.Start < 0 || idspan.End > len(p.Files[fid].Source) || idspan.End <= idspan.Start || string(p.Files[fid].Source[idspan.Start:idspan.End]) != id.Name {
					failure = "different physical stream syntax"
					return false
				}
				x := fixtureOuter(sel, up)
				kv, ok := up[x].(*ast.KeyValueExpr)
				if !ok || kv.Value != x {
					failure = "different keyed value"
					return false
				}
				lit, ok := up[kv].(*ast.CompositeLit)
				if !ok {
					failure = "different actual record constructor"
					return false
				}
				addr, ok := up[fixtureOuter(lit, up)].(*ast.UnaryExpr)
				if !ok || addr.Op != token.AND || ast.Unparen(addr.X) != lit {
					failure = "different actual pointer record construction"
					return false
				}
				rec, ok := prev.owner.Underlying().(*types.Struct)
				if !ok || rec.NumFields() != 3 || len(lit.Elts) != 3 {
					failure = "unproved exact three-field holder"
					return false
				}
				ordinal := -1
				for j := 0; j < rec.NumFields(); j++ {
					if rec.Field(j) == prev.field {
						ordinal = j
					}
				}
				key, ok := ast.Unparen(kv.Key).(*ast.Ident)
				if !ok || key.Name != prev.field.Name() || src.Info.Uses[key] != prev.field {
					failure = "different actual keyed field object"
					return false
				}
				want := "Writer"
				if prev.role == borrowedProcessStdin {
					want = "Reader"
				}
				if ordinal < 0 || !typedIRInheritedCarrierCanonicalIO(p, src, prev.field.Type(), want) || !types.AssignableTo(v.Type(), prev.field.Type()) {
					failure = "different canonical field type/ordinal"
					return false
				}
				if r.source == nil {
					r.source = src
					r.file = file
					r.constructor = lit
					r.address = addr
					r.holder = prev.owner
					r.holderPointer = types.NewPointer(prev.owner)
				}
				if r.source != src || r.file != file || r.constructor != lit || r.address != addr || r.holder != prev.owner {
					failure = "multiple inherited stream constructors"
					return false
				}
				seen[id] = true
				roles[prev.role] = true
				r.roles = append(r.roles, typedIRInheritedCarrierRole{variable: v, field: prev.field, source: sel, key: kv, ordinal: ordinal, role: prev.role})
				return true
			})
			if failure != "" {
				return bad(failure)
			}
		}
		for id, obj := range src.Info.Uses {
			if typedIRDiagnosticInheritedStreamVariable(p, obj) != nil && !seen[id] {
				return bad("copied or unowned source stream contact")
			}
		}
	}
	if len(r.roles) != 3 || len(roles) != 3 || r.source == nil || r.holder == nil || r.holder.NumMethods() != 1 {
		return bad("missing exact private holder and roles")
	}
	for j, x := range r.roles {
		if r.constructor.Elts[j] != x.key {
			return bad("different actual keyed constructor evaluation order")
		}
	}
	src := r.source
	up := parentNodes(r.file)
	outer := fixtureOuter(r.address, up)
	selector, ok := up[outer].(*ast.SelectorExpr)
	if !ok || selector.X != outer {
		return bad("constructor not directly bound to selected method")
	}
	call, ok := up[fixtureOuter(selector, up)].(*ast.CallExpr)
	if !ok || ast.Unparen(call.Fun) != selector || call.Ellipsis.IsValid() {
		return bad("unproved immediate bound receiver invocation")
	}
	sel := src.Info.Selections[selector]
	method, ok := src.Info.Uses[selector.Sel].(*types.Func)
	if !ok || method == nil || method.Exported() || selector.Sel.Name != method.Name() || method != r.holder.Method(0) || sel == nil || sel.Kind() != types.MethodVal || sel.Obj() != method || len(sel.Index()) != 1 || !types.Identical(sel.Recv(), r.holderPointer) {
		return bad("different private pointer method selection")
	}
	sig, ok := method.Type().(*types.Signature)
	if !ok || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), r.holderPointer) || sig.Variadic() {
		return bad("different private method ABI")
	}
	r.selector = selector
	r.invocation = call
	r.method = method
	r.receiver = sig.Recv()
	// One actual type declaration, one keyed construction, one method receiver.
	// All source uses of the private holder or receiver must be exhausted below;
	// same-type locals, returns, writes, alternate construction/aliases refuse.
	typeUses := map[*ast.Ident]bool{}
	if id, ok := ast.Unparen(r.constructor.Type).(*ast.Ident); ok {
		typeUses[id] = true
	} else {
		return bad("different named constructor syntax")
	}
	decl := b.Graph.decls[method]
	if decl.p != src || decl.decl == nil || decl.decl.Recv == nil || len(decl.decl.Recv.List) != 1 {
		return bad("different actual receiver declaration")
	}
	star, ok := ast.Unparen(decl.decl.Recv.List[0].Type).(*ast.StarExpr)
	if !ok {
		return bad("different pointer receiver syntax")
	}
	rid, ok := ast.Unparen(star.X).(*ast.Ident)
	if !ok {
		return bad("different named receiver syntax")
	}
	typeUses[rid] = true
	for id, obj := range src.Info.Uses {
		if obj == r.holder.Obj() {
			if !typeUses[id] || !typedIRPrivatePointerLocalLexical(src, id, obj) {
				return bad("unowned holder type occurrence")
			}
			delete(typeUses, id)
		}
	}
	if len(typeUses) != 0 {
		return bad("missing actual named holder uses")
	}
	for _, obj := range src.Info.Defs {
		if v, ok := obj.(*types.Var); ok && v != r.receiver && (types.Identical(v.Type(), r.holderPointer) || types.Identical(v.Type(), r.holder)) {
			return bad("other holder variable")
		}
	}
	physical := map[*ast.Ident]bool{}
	for _, file := range src.Files {
		parents := parentNodes(file)
		var failure string
		ast.Inspect(file, func(n ast.Node) bool {
			if failure != "" {
				return false
			}
			id, ok := n.(*ast.Ident)
			if !ok || src.Info.Uses[id] != r.receiver {
				return true
			}
			field, ok := parents[fixtureOuter(id, parents)].(*ast.SelectorExpr)
			if !ok || ast.Unparen(field.X) != id || !typedIRPrivatePointerLocalLexical(src, id, r.receiver) {
				failure = "unowned private receiver use"
				return false
			}
			chosen := src.Info.Selections[field]
			var role *typedIRInheritedCarrierRole
			for j := range r.roles {
				if src.Info.Uses[field.Sel] == r.roles[j].field {
					role = &r.roles[j]
				}
			}
			if role == nil || field.Sel.Name != role.field.Name() || chosen == nil || chosen.Kind() != types.FieldVal || chosen.Obj() != role.field || len(chosen.Index()) != 1 || chosen.Index()[0] != role.ordinal || !types.Identical(chosen.Recv(), r.holderPointer) || !types.Identical(src.Info.TypeOf(field), role.field.Type()) {
				failure = "different actual receiver field selection"
				return false
			}
			fid := p.fileIDs[file]
			sp := p.SpanNode(field.Sel)
			rp := p.SpanNode(id)
			if fid == 0 || int(fid) >= len(p.Files) || sp.File != fid || rp.File != fid || sp.Start < 0 || sp.End > len(p.Files[fid].Source) || rp.Start < 0 || rp.End > len(p.Files[fid].Source) || sp.End <= sp.Start || rp.End <= rp.Start || string(p.Files[fid].Source[sp.Start:sp.End]) != field.Sel.Name || string(p.Files[fid].Source[rp.Start:rp.End]) != id.Name {
				failure = "different physical receiver field syntax"
				return false
			}
			value := fixtureOuter(field, parents)
			consumer, ok := parents[value].(*ast.CallExpr)
			if !ok || consumer.Ellipsis.IsValid() {
				failure = "field not direct checked call argument"
				return false
			}
			arg := -1
			for j, x := range consumer.Args {
				if x == value {
					if arg != -1 {
						failure = "duplicate field argument"
						return false
					}
					arg = j
				}
			}
			if arg < 0 {
				failure = "field used as nonargument"
				return false
			}
			physical[id] = true
			r.uses = append(r.uses, typedIRInheritedCarrierUse{source: field, call: consumer, ordinal: role.ordinal, arg: arg})
			return true
		})
		if failure != "" {
			return bad(failure)
		}
	}
	for id, obj := range src.Info.Uses {
		if obj == r.receiver && !physical[id] {
			return bad("copied receiver source use")
		}
	}
	if len(r.uses) == 0 || len(r.uses) > 128 {
		return bad("missing or oversized checked holder reads")
	}
	for _, pkg := range p.Packages[1:] {
		if pkg.Source != src {
			for _, obj := range pkg.Source.Info.Uses {
				if obj == r.receiver || obj == r.holder.Obj() {
					return bad("foreign checked holder object")
				}
			}
		}
	}
	return r, nil
}

func typedIRInheritedCarrierGeometry(p *IRProgram, b *typedIRInstanceBindings) (*typedIRInheritedCarrierProof, error) {
	r, e := typedIRInheritedCarrierSelectedSource(p, b)
	if e != nil {
		return nil, e
	}
	bad := func(why string) (*typedIRInheritedCarrierProof, error) {
		return nil, fmt.Errorf("unproved inherited stream carrier geometry: %s", why)
	}
	caller := p.Function(p.Entry)
	if !typedIRStaticCallableFamilyBody(b, caller) || caller.Receiver != 0 || caller.Closure != 0 {
		return bad("different actual ordinary entry")
	}
	src, owner := typedIRMethodSiteSourceOwner(b, caller, r.invocation)
	if src != r.source || owner == nil {
		return bad("different actual entry constructor owner")
	}
	ref, yes := b.Graph.Resolve(caller.Instance, r.invocation.Fun)
	if !yes || ref.Kind != typedIRBoundMethod || ref.Origin != r.method || ref.Selection != r.source.Info.Selections[r.selector] || ref.ReceiverBase != r.selector.X || ref.DynamicInterface || ref.ReceiverMode != typedIRPointerReceiver || len(ref.ReceiverPath) != 0 || !types.Identical(ref.DeclaredReceiver, r.holderPointer) || !types.Identical(ref.ReceiverType, r.holderPointer) {
		return bad("different actual checked bound method reference")
	}
	sym, e := b.FunctionSymbol(ref.Instance)
	if e != nil {
		return nil, e
	}
	target := p.Function(sym)
	if !typedIRStaticCallableFamilyBody(b, target) || target.Instance != ref.Instance || target.Receiver == 0 || target.Closure != 0 || int(target.Receiver) >= len(p.Symbols) || p.Symbols[target.Receiver].Object != r.receiver {
		return bad("different actual bound pointer receiver target")
	}
	r.caller = caller
	r.target = target
	r.receiverSymbol = target.Receiver
	// This is structural IR verification only, not stock/interface preparation.
	if err := verifyTypedIR(p); err != nil {
		return bad("different physically verified initial IR: " + err.Error())
	}
	// Index every physical frame, not just the methods currently believed to
	// contact the carrier; the final census detects surplus roots and places.
	indices := map[*IRFunction]*typedIRInheritedCarrierIndex{}
	physicalRows := 0
	for _, f := range p.Functions {
		if f == nil {
			return bad("different physical frame")
		}
		for _, block := range f.Blocks {
			physicalRows += len(block.Instrs)
			if physicalRows > 1000000 {
				return bad("bounded physical instruction census exceeded")
			}
		}
		x := typedIRInheritedCarrierIndexFor(f)
		if x == nil {
			return bad("different physical definition/use index")
		}
		indices[f] = x
	}
	ix := indices[caller]
	ca, ci, yes := ix.find(IRComposite, p.SpanNode(r.address))
	if !yes || len(ci.Results) != 1 || len(ci.Inputs) != 3 || len(ci.CompositeKeys) != 3 || len(ci.Places) != 0 || ci.Callee != 0 || ci.Symbol != 0 || ci.Instance != 0 || ci.Closure != 0 || !typedIRMethodSiteIdentical(typedIRMethodSiteType(p, ci.Type), r.holderPointer) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, caller, ci.Results[0]), r.holderPointer) {
		return bad("different actual keyed pointer composite")
	}
	r.composite = ca
	r.carrier = ci.Results[0]
	if ca.index < 6 || ix.uses[r.carrier] != 1 {
		return bad("different actual unique composite producer/use")
	}
	for j := range r.roles {
		x := &r.roles[j]
		rootType := x.variable.Type()
		fieldType := x.field.Type()
		if len(ci.CompositeKeys[j]) != 1 || ci.CompositeKeys[j][0] != x.ordinal {
			return bad("different keyed composite physical ordinal")
		}
		ba, box, ok := ix.def(ci.Inputs[j])
		if !ok || ba.block != ca.block || ba.index != ca.index-5+j*2 ||
			box.Op != IRBox || !typedIRProcessStreamPlainTransfer(box) || len(box.Inputs) != 1 || len(box.Results) != 1 || box.Results[0] != ci.Inputs[j] || len(box.Places) != 0 ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, box.Type), fieldType) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, caller, box.Results[0]), fieldType) || ix.uses[box.Results[0]] != 1 {
			return bad("different ordered actual inherited box")
		}
		la, load, ok := ix.def(box.Inputs[0])
		if !ok || la.block != ca.block || la.index+1 != ba.index || !typedIRInheritedCarrierLoad(p, caller, load, rootType) || ix.uses[load.Results[0]] != 1 || ix.placeUses[load.Places[0]] != 1 ||
			load.Span != p.SpanNode(x.source) || box.Span != load.Span {
			return bad("different sole actual original stream load/box")
		}
		rootPlace := load.Places[0]
		if int(rootPlace) >= len(caller.Places) {
			return bad("different actual stream place")
		}
		pl := caller.Places[rootPlace]
		sid := pl.Symbol
		if !typedIRInheritedCarrierPlaceSymbol(p, caller, rootPlace, sid, rootType) || p.Symbols[sid].Object != x.variable || !p.Symbols[sid].External || !p.Symbols[sid].Global ||
			pl.Span != load.Span || p.symbolIDs[x.variable] != sid {
			return bad("different actual canonical os stream place")
		}
		x.load = la
		x.box = ba
		x.root = load.Results[0]
		x.boxed = box.Results[0]
		x.place = rootPlace
		typedIRInheritedCarrierRememberRow(r, caller, la, load)
		typedIRInheritedCarrierRememberRow(r, caller, ba, box)
		typedIRInheritedCarrierRememberPlace(r, caller, rootPlace)
	}
	ma, method, yes := ix.find(IRMethodRef, p.SpanNode(r.selector))
	if !yes || ma.block != ca.block || ma.index != ca.index+1 || method.Receiver != IRReceiverPointer || method.Symbol != target.Symbol || method.Instance != target.Instance || method.Closure != 0 ||
		len(method.Inputs) != 1 || method.Inputs[0] != r.carrier || len(method.Results) != 1 || len(method.Places) != 0 || len(method.FieldPath) != 0 || ix.uses[method.Results[0]] != 1 {
		return bad("different actual sampled pointer MethodRef")
	}
	r.formation = ma
	r.callable = method.Results[0]
	ia, invoke, yes := ix.find(IRCall, p.SpanNode(r.invocation))
	if !yes || invoke.Callee != r.callable || invoke.Symbol != 0 || invoke.Instance != 0 || invoke.Closure != 0 || invoke.Receiver != IRReceiverNone || len(invoke.Places) != 0 || len(invoke.FieldPath) != 0 || !typedIRStaticCallableDominates(caller, ma, ia) {
		return bad("different actual sole indirect invocation")
	}
	// The existing general bound-callable result proof deliberately declines
	// interface boxing inside a receiver composite. Do not loosen it. This
	// receipt independently proves only the actual private three-role sample,
	// its exact selected pointer method target and its original chronology.
	// The common immutable lowerer receipt guards the entire original frame.
	index := newTypedIRBoundReceiverStaticCallableIndex(b, caller, src, owner, r.selector)
	original, ok := typedIRCheckedOriginalLoweredReceiverOperand(index, r.selector, ref, method, ma)
	if !ok || original.addressable || original.expression != r.selector.X ||
		original.sampled != r.carrier || original.value != r.carrier ||
		original.begin.block != ca.block || original.begin.index != ca.index-6 {
		return bad("different original checked sampled receiver footprint")
	}
	chosen, selected, actual, err := typedIRConcreteMethodSelection(owner, ref.Selection)
	if err != nil || chosen == nil || selected == nil || selected.Origin() != ref.Origin ||
		!typedIRMethodSiteIdentical(actual, ref.ReceiverType) || chosen.Indirect() != ref.Indirect {
		return bad("different concrete selected pointer method")
	}
	methodRoot, declaring, fields, dynamic, err := typedIRRootForConcreteSelection(chosen, actual)
	inst := b.Graph.Instance(target.Instance)
	if err != nil || dynamic || inst == nil || inst.Origin != ref.Origin ||
		methodRoot.Func != inst.Origin || !typedIRSameArgs(methodRoot.TypeArgs, inst.Args) ||
		len(fields) != 0 || !typedIRMethodSiteIdentical(declaring, r.holderPointer) ||
		inst.Signature == nil || inst.Signature.Recv() == nil ||
		!typedIRMethodSiteIdentical(inst.Signature.Recv().Type(), declaring) {
		return bad("different actual concrete target receiver")
	}
	sig := directFamilySignature(p, target.Signature)
	methodSig := directFamilySignature(p, method.Type)
	callSig := directFamilySignature(p, invoke.Type)
	valueSig := typedIRSignatureWithoutReceiver(typedIRMethodSiteValueType(p, caller, r.callable))
	if sig == nil || methodSig == nil || callSig == nil || valueSig == nil || ref.Signature == nil ||
		!types.Identical(sig, ref.Signature) || !types.Identical(sig, methodSig) ||
		!types.Identical(sig, callSig) || !types.Identical(sig, valueSig) ||
		sig.Variadic() || r.invocation.Ellipsis.IsValid() || invoke.Spread || invoke.Ellipsis ||
		len(r.invocation.Args) != sig.Params().Len() || len(invoke.Inputs) != sig.Params().Len() ||
		len(invoke.Results) != sig.Results().Len() {
		return bad("different actual source/call argument and result ABI")
	}
	if method.DeclaringReceiver != 0 || invoke.DeclaringReceiver != 0 ||
		method.Spread || method.Ellipsis || method.BoundMask != 0 || invoke.BoundMask != 0 ||
		len(method.CompositeKeys)+len(invoke.CompositeKeys)+len(method.SelectCases)+len(invoke.SelectCases) != 0 ||
		method.SelectDefault || invoke.SelectDefault || method.Constant != nil || invoke.Constant != nil ||
		method.Token != token.ILLEGAL || invoke.Token != token.ILLEGAL || method.Index != 0 || invoke.Index != 0 {
		return bad("different actual pointer callable transfer")
	}
	for j, v := range invoke.Inputs {
		pos, _, ok := ix.def(v)
		if !ok || !typedIRStaticCallableDominates(caller, ma, pos) ||
			!typedIRStaticCallableDominates(caller, pos, ia) ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, caller, v), sig.Params().At(j).Type()) {
			return bad("different actual sampled invocation argument")
		}
	}
	for j, v := range invoke.Results {
		if ix.definitions[v] != ia ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, caller, v), sig.Results().At(j).Type()) {
			return bad("different actual invocation result")
		}
	}
	r.call = ia
	typedIRInheritedCarrierRememberRow(r, caller, ca, ci)
	typedIRInheritedCarrierRememberRow(r, caller, ma, method)
	typedIRInheritedCarrierRememberRow(r, caller, ia, invoke)
	// Complete actual shared receiver capture creation, not arbitrary closure
	// execution or retention authority. Only direct lexical children are in
	// this measured scope; every captured cell and place must rejoin.
	owners := map[*IRFunction]bool{target: true}
	for _, c := range b.Graph.Closures() {
		if c == nil {
			return bad("different concrete closure graph")
		}
		for j, cap := range c.Captures {
			if cap.Var != r.receiver {
				continue
			}
			if c.Instance != target.Instance || c.Parent != 0 || c.Range != nil || c.Literal == nil || c.Package != src || cap.Owner != target.Decl || !cap.SharedCell || cap.Iteration != typedIRCaptureOrdinary ||
				!types.Identical(cap.Type, r.holderPointer) || !b.Graph.CapturedCell(target.Instance, r.receiver) {
				return bad("unproved lexical shared receiver capture")
			}
			fs := b.closures[c.ID]
			f := p.Function(fs)
			if !typedIRStaticCallableFamilyBody(b, f) || f.Closure != c.ID || f.Instance != target.Instance || len(f.Captures) != len(c.Captures) || j >= len(f.Captures) || f.Captures[j] != r.receiverSymbol {
				return bad("different actual captured receiver frame")
			}
			a, i, ok := indices[target].find(IRMakeClosure, p.SpanNode(c.Literal))
			if !ok || i.Closure != c.ID || i.Symbol != f.Symbol || i.Instance != target.Instance || len(i.Places) != len(c.Captures) || !typedIRInheritedCarrierPlaceSymbol(p, target, i.Places[j], r.receiverSymbol, r.holderPointer) || indices[target].placeUses[i.Places[j]] != 1 {
				return bad("different actual shared receiver capture creation")
			}
			owners[f] = true
			r.captures = append(r.captures, typedIRInheritedCarrierCapture{c, f, a, j, i.Places[j]})
			typedIRInheritedCarrierRememberRow(r, target, a, i)
			typedIRInheritedCarrierRememberPlace(r, target, i.Places[j])
		}
	}
	captured := 0
	for _, s := range target.CapturedCells {
		if s == r.receiverSymbol {
			captured++
		}
	}
	if len(r.captures) > 0 && captured != 1 || len(r.captures) == 0 && captured != 0 {
		return bad("different actual receiver capture cell roster")
	}
	for j := range r.uses {
		u := &r.uses[j]
		var f *IRFunction
		for _, candidate := range p.Functions {
			if !owners[candidate] {
				continue
			}
			s, _ := typedIRMethodSiteSourceOwner(b, candidate, u.source)
			if s == src {
				if f != nil {
					return bad("ambiguous actual source field frame")
				}
				f = candidate
			}
		}
		if f == nil {
			return bad("unentered checked source field contact")
		}
		u.frame = f
		x := indices[f]
		var field *types.Var
		for _, role := range r.roles {
			if role.ordinal == u.ordinal {
				field = role.field
			}
		}
		if field == nil {
			return bad("different checked field ordinal")
		}
		a, load, ok := x.find(IRLoad, p.SpanNode(u.source))
		if !ok || !typedIRInheritedCarrierLoad(p, f, load, field.Type()) || x.uses[load.Results[0]] != 1 || x.placeUses[load.Places[0]] != 1 {
			return bad("different actual sole field value load")
		}
		fp := load.Places[0]
		if int(fp) >= len(f.Places) {
			return bad("different field place")
		}
		pl := f.Places[fp]
		if pl.ID != fp || pl.Kind != IRPlaceField || pl.Symbol != 0 || pl.Parent == 0 || int(pl.Parent) >= len(f.Places) || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 1 || pl.Field[0] != u.ordinal || pl.Span != load.Span ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, pl.Type), field.Type()) {
			return bad("different physical field identity/ordinal")
		}
		dp := pl.Parent
		deref := f.Places[dp]
		if deref.ID != dp || deref.Kind != IRPlaceDeref || deref.Symbol != 0 || deref.Parent != 0 || deref.Base == 0 || deref.Index != 0 || len(deref.Field) != 0 || deref.Span != load.Span || x.placeUses[dp] != 1 ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, deref.Type), r.holder) {
			return bad("different pointer field parent")
		}
		ra, recv, ok := x.def(deref.Base)
		if !ok || ra.block != a.block || ra.index+1 != a.index || !typedIRInheritedCarrierLoad(p, f, recv, r.holderPointer) || recv.Span != p.SpanNode(ast.Unparen(u.source.X)) || x.uses[deref.Base] != 1 ||
			!typedIRInheritedCarrierPlaceSymbol(p, f, recv.Places[0], r.receiverSymbol, r.holderPointer) || x.placeUses[recv.Places[0]] != 1 {
			return bad("different checked sampled receiver cell")
		}
		u.receiverLoad = ra
		u.fieldLoad = a
		u.receiverPlace = recv.Places[0]
		u.derefPlace = dp
		u.fieldPlace = fp
		u.receiverValue = deref.Base
		u.value = load.Results[0]
		callAt, call, ok := x.find(IRCall, p.SpanNode(u.call))
		ref, found := b.Graph.Resolve(f.Instance, u.call.Fun)
		if !ok || !found || ref.Origin == nil || ref.DynamicInterface || ref.Signature == nil || u.arg < 0 || u.arg >= len(call.Inputs) || u.arg >= ref.Signature.Params().Len() ||
			ref.Signature.Variadic() && u.arg >= ref.Signature.Params().Len()-1 || call.Inputs[u.arg] != u.value || !types.Identical(ref.Signature.Params().At(u.arg).Type(), field.Type()) ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, call.Type), ref.Signature) || !typedIRStaticCallableDominates(f, a, callAt) {
			return bad("different actual checked receiver field consumer")
		}
		switch ref.Kind {
		case typedIRDirectFunction:
			id, e := b.FunctionSymbol(ref.Instance)
			if e != nil || id == 0 || int(id) >= len(p.Symbols) || call.Symbol != id || call.Instance != ref.Instance || call.Callee != 0 || p.Symbols[id].Object != ref.Origin {
				return bad("different actual direct consumer identity")
			}
		case typedIRBoundMethod:
			if call.Symbol != 0 || call.Instance != 0 || call.Callee == 0 || x.uses[call.Callee] != 1 || ref.Selection == nil || ref.ReceiverBase == nil {
				return bad("different actual selected method consumer")
			}
			pos, ctor, yes := x.def(call.Callee)
			sel, ok := ast.Unparen(u.call.Fun).(*ast.SelectorExpr)
			if !yes || !ok || ctor.Op != IRMethodRef || ctor.Span != p.SpanNode(sel) || ctor.Instance != ref.Instance || ctor.Receiver != irCallableReceiverMode(ref.ReceiverMode) || ref.Selection != src.Info.Selections[sel] || ref.ReceiverBase != sel.X ||
				ctor.Symbol == 0 || int(ctor.Symbol) >= len(p.Symbols) || p.Symbols[ctor.Symbol].Object != ref.Origin || !typedIRStaticCallableDominates(f, pos, a) {
				return bad("different actual sampled consumer MethodRef")
			}
			typedIRInheritedCarrierRememberRow(r, f, pos, ctor)
		default:
			return bad("unproved actual dynamic consumer")
		}
		u.consumer = callAt
		u.target = typedIRMethodSiteCloneRef(ref)
		typedIRInheritedCarrierRememberRow(r, f, ra, recv)
		typedIRInheritedCarrierRememberRow(r, f, a, load)
		typedIRInheritedCarrierRememberRow(r, f, callAt, call)
		for _, id := range []IRPlaceID{u.receiverPlace, dp, fp} {
			typedIRInheritedCarrierRememberPlace(r, f, id)
		}
	}
	// Every actual carrier or inherited-root physical place/value (including
	// otherwise unused rows) must belong to the checked receipt. This is not
	// a claim of final dynamic method reachability; repeat on the final graph.
	allowedPlaces := map[*IRFunction]map[IRPlaceID]bool{}
	allowedValues := map[*IRFunction]map[IRValueID]bool{}
	for _, x := range r.places {
		if allowedPlaces[x.frame] == nil {
			allowedPlaces[x.frame] = map[IRPlaceID]bool{}
		}
		allowedPlaces[x.frame][x.place.ID] = true
	}
	mark := func(f *IRFunction, v IRValueID) {
		if allowedValues[f] == nil {
			allowedValues[f] = map[IRValueID]bool{}
		}
		allowedValues[f][v] = true
	}
	mark(caller, r.carrier)
	for _, x := range r.roles {
		mark(caller, x.root)
	}
	for _, x := range r.uses {
		mark(x.frame, x.receiverValue)
	}
	isHolder := func(t types.Type) bool {
		return typedIRMethodSiteIdentical(t, r.holderPointer) || typedIRMethodSiteIdentical(t, r.holder) || typedIRMethodSiteIdentical(t, r.holder.Underlying())
	}
	isFile := func(t types.Type) bool { return typedIRMethodSiteIdentical(t, r.roles[0].variable.Type()) }
	stream := func(id IRSymbolID) bool {
		if id == 0 || int(id) >= len(p.Symbols) {
			return false
		}
		for _, x := range r.roles {
			if p.Symbols[id].Object == x.variable {
				return true
			}
		}
		return false
	}
	for id, row := range p.Symbols {
		if isHolder(typedIRMethodSiteType(p, row.Type)) && row.Kind == IRSymbolVar && IRSymbolID(id) != r.receiverSymbol {
			return bad("unowned actual holder symbol")
		}
		if isFile(typedIRMethodSiteType(p, row.Type)) && row.Kind == IRSymbolVar && !stream(IRSymbolID(id)) {
			return bad("unowned actual File symbol")
		}
	}
	for _, f := range p.Functions {
		for _, pl := range f.Places[1:] {
			if (isHolder(typedIRMethodSiteType(p, pl.Type)) || isFile(typedIRMethodSiteType(p, pl.Type)) || stream(pl.Symbol) || pl.Symbol == r.receiverSymbol) && !allowedPlaces[f][pl.ID] {
				return bad("unowned actual holder or inherited stream place")
			}
		}
		for _, v := range f.Values[1:] {
			if (isHolder(typedIRMethodSiteType(p, v.Type)) || isFile(typedIRMethodSiteType(p, v.Type))) && !allowedValues[f][v.ID] {
				return bad("unowned actual holder value")
			}
		}
		for _, block := range f.Blocks[1:] {
			for _, i := range block.Instrs {
				if stream(i.Symbol) || i.Symbol == r.receiverSymbol {
					return bad("unowned actual global/receiver symbol effect")
				}
			}
		}
	}
	if e := verifyTypedIR(p); e != nil {
		return bad("different physically verified rejoined IR: " + e.Error())
	}
	if e := p.checkSourceSnapshot(); e != nil {
		return nil, e
	}
	return r, nil
}

// A receipt is local to the same immutable actual checked program and graph;
// no source-map strings or stale numeric IDs are cross-graph authority.
func (r *typedIRInheritedCarrierProof) revalidate() error {
	if r == nil || r.program == nil || r.bindings == nil {
		return fmt.Errorf("missing checked inherited carrier receipt")
	}
	now, e := typedIRInheritedCarrierGeometry(r.program, r.bindings)
	if e != nil || !reflect.DeepEqual(r, now) {
		return fmt.Errorf("different checked inherited carrier receipt: %v", e)
	}
	return nil
}

// The existing explicitly opted-in diagnostic may observe this geometry at
// the exact initial inventory refusal. All report fields are detached scalar
// IDs/spans from the same checked graph; neither a complete report nor a
// consumer contact proves execution, stock initialization, transport or emit.
type typedIRDiagnosticInheritedCarrierPosition struct {
	Frame       IRSymbolID
	Block       IRBlockID
	Instruction int
}
type typedIRDiagnosticInheritedCarrierRole struct {
	Role                    string
	Source                  IRSpan
	FieldOrdinal            int
	RootType, InterfaceType IRTypeID
	RootSymbol              IRSymbolID
	RootPlace               IRPlaceID
	RootValue, BoxedValue   IRValueID
	Load, Box               typedIRDiagnosticInheritedCarrierPosition
}
type typedIRDiagnosticInheritedCarrierUse struct {
	Source, CallSource                          IRSpan
	FieldOrdinal, Argument                      int
	ReceiverPlace, DereferencePlace, FieldPlace IRPlaceID
	ReceiverValue, Value                        IRValueID
	ReceiverLoad, FieldLoad, Consumer           typedIRDiagnosticInheritedCarrierPosition
	ConsumerPackage, ConsumerName               string
	ConsumerInstance                            IRInstanceID
	ConsumerKind                                typedIRCallableKind
}
type typedIRDiagnosticInheritedCarrierCapture struct {
	Frame    IRSymbolID
	Closure  IRClosureID
	Ordinal  int
	Place    IRPlaceID
	Creation typedIRDiagnosticInheritedCarrierPosition
}
type typedIRDiagnosticInheritedCarrierReport struct {
	Schema                                               string `json:"schema"`
	Stage                                                string `json:"stage"`
	Complete                                             bool   `json:"complete"`
	Failure                                              string `json:"failure,omitempty"`
	ProviderAuthority                                    bool   `json:"provider_authority"`
	DynamicFixedPoint                                    bool   `json:"dynamic_fixed_point"`
	StockPrepared                                        bool   `json:"stock_prepared"`
	StartupActionsPrepared                               bool   `json:"startup_actions_prepared"`
	EmissionAuthority                                    bool   `json:"emission_authority"`
	Entry, Target, Receiver                              IRSymbolID
	HolderType                                           IRTypeID
	Carrier, Callable                                    IRValueID
	ConstructorSource, SelectionSource, InvocationSource IRSpan
	Composite, Formation, Invocation                     typedIRDiagnosticInheritedCarrierPosition
	Roles                                                []typedIRDiagnosticInheritedCarrierRole    `json:"roles,omitempty"`
	Uses                                                 []typedIRDiagnosticInheritedCarrierUse     `json:"uses,omitempty"`
	Captures                                             []typedIRDiagnosticInheritedCarrierCapture `json:"captures,omitempty"`
}

func captureTypedIRDiagnosticInheritedCarrierGeometry(p *IRProgram, b *typedIRInstanceBindings) (out *typedIRDiagnosticInheritedCarrierReport) {
	empty := func() *typedIRDiagnosticInheritedCarrierReport {
		return &typedIRDiagnosticInheritedCarrierReport{Schema: "go2rust-typed-ir-inherited-carrier-geometry/v1", Stage: "lowered_pre_inventory"}
	}
	fail := func(why string) *typedIRDiagnosticInheritedCarrierReport {
		r := empty()
		if len(why) > 1024 {
			why = "bounded carrier diagnostic refusal"
		}
		r.Failure = why
		return r
	}
	defer func() {
		if recover() != nil {
			out = fail("inherited carrier geometry observation interrupted")
		}
	}()
	r, err := typedIRInheritedCarrierGeometry(p, b)
	if err != nil {
		return fail(err.Error())
	}
	if r == nil {
		return fail("missing actual inherited carrier geometry")
	}
	at := func(f *IRFunction, x typedIRStaticCallablePosition) typedIRDiagnosticInheritedCarrierPosition {
		return typedIRDiagnosticInheritedCarrierPosition{f.Symbol, x.block, x.index}
	}
	d := empty()
	d.Entry = r.caller.Symbol
	d.Target = r.target.Symbol
	d.Receiver = r.receiverSymbol
	d.HolderType = r.caller.Values[r.carrier].Type
	d.Carrier = r.carrier
	d.Callable = r.callable
	d.ConstructorSource = p.SpanNode(r.address)
	d.SelectionSource = p.SpanNode(r.selector)
	d.InvocationSource = p.SpanNode(r.invocation)
	d.Composite = at(r.caller, r.composite)
	d.Formation = at(r.caller, r.formation)
	d.Invocation = at(r.caller, r.call)
	for _, x := range r.roles {
		role := ""
		switch x.role {
		case borrowedProcessStdin:
			role = "stdin"
		case borrowedProcessStdout:
			role = "stdout"
		case borrowedProcessStderr:
			role = "stderr"
		default:
			return fail("different checked role in detached carrier geometry")
		}
		d.Roles = append(d.Roles, typedIRDiagnosticInheritedCarrierRole{
			Role: role, Source: p.SpanNode(x.source), FieldOrdinal: x.ordinal,
			RootType: r.caller.Values[x.root].Type, InterfaceType: r.caller.Values[x.boxed].Type,
			RootSymbol: r.caller.Places[x.place].Symbol, RootPlace: x.place, RootValue: x.root, BoxedValue: x.boxed,
			Load: at(r.caller, x.load), Box: at(r.caller, x.box),
		})
	}
	for _, x := range r.uses {
		if x.target.Origin == nil || x.target.Origin.Pkg() == nil {
			return fail("different checked consumer in detached carrier geometry")
		}
		d.Uses = append(d.Uses, typedIRDiagnosticInheritedCarrierUse{
			Source: p.SpanNode(x.source), CallSource: p.SpanNode(x.call), FieldOrdinal: x.ordinal, Argument: x.arg,
			ReceiverPlace: x.receiverPlace, DereferencePlace: x.derefPlace, FieldPlace: x.fieldPlace,
			ReceiverValue: x.receiverValue, Value: x.value,
			ReceiverLoad: at(x.frame, x.receiverLoad), FieldLoad: at(x.frame, x.fieldLoad), Consumer: at(x.frame, x.consumer),
			ConsumerPackage: x.target.Origin.Pkg().Path(), ConsumerName: x.target.Origin.Name(), ConsumerInstance: x.target.Instance, ConsumerKind: x.target.Kind,
		})
	}
	for _, x := range r.captures {
		d.Captures = append(d.Captures, typedIRDiagnosticInheritedCarrierCapture{
			Frame: x.frame.Symbol, Closure: x.closure.ID, Ordinal: x.ordinal, Place: x.place, Creation: at(r.target, x.creation),
		})
	}
	d.Complete = true
	return d
}
