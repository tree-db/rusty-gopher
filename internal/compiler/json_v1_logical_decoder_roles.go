package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
)

type liveDecoderProducerKind uint8

const (
	liveDecoderOwnedClosure liveDecoderProducerKind = iota + 1
	liveDecoderTokenMethod
)

type logicalDecoderProducer struct {
	kind        liveDecoderProducerKind
	constructor *types.Func
	reader      *types.Var
	decoder     *types.Var
	newReader   *ast.CallExpr
	newDecoder  *ast.CallExpr
	useNumber   *ast.CallExpr
	closure     *ast.FuncLit
	decode      *ast.CallExpr
	relay       *ast.CallExpr
	relayMethod *types.Func
	record      *ast.CompositeLit
	nextField   *types.Var
	readerField *types.Var
	target      ast.Expr
	factoryUses []*ast.Ident
}

type logicalDecoderFieldTicket struct {
	producers    map[*types.Func]*logicalDecoderProducer
	reader       *types.Named
	readerCtor   *types.Func
	field        *types.Var
	readerField  *types.Var
	consumer     *ast.CallExpr
	tokenRead    []*ast.CallExpr
	more         []*ast.CallExpr
	errorOutputs []logicalDecoderErrorOutput
	stream       *logicalDecoderTokenTicket
	contents     *ast.CallExpr
	bufferView   *ast.SelectorExpr
	// Source-side data/lease readiness must account for every use, also
	// outside the two numbered constructors (for example YAML).
	readerUses []*ast.Ident
}

// This is a pure inventory/provenance pass. It assumes an independently
// proved constructor returning the same typed File-or-Tee holder, not a
// direct descriptor. A joint data ticket still owns token state,
// tagged nonnil error payloads and all real emitter/operand gates.
func prepareLogicalDecoderField(p *Package, readCtor *types.Func, reader *types.Named) *logicalDecoderFieldTicket {
	out, _ := auditLogicalDecoderField(p, readCtor, reader)
	return out
}

// Keep the individual pure source gates observable in the original
// one-load qualification without granting any runtime emission.
func auditLogicalDecoderField(p *Package, readCtor *types.Func, reader *types.Named) (*logicalDecoderFieldTicket, string) {
	if p == nil || p.Info == nil || p.Type == nil || readCtor == nil || reader == nil ||
		readCtor.Pkg() != p.Type || reader.Obj().Pkg() != p.Type {
		return nil, "unavailable typed reader origin"
	}
	out := &logicalDecoderFieldTicket{reader: reader, readerCtor: readCtor, producers: make(map[*types.Func]*logicalDecoderProducer)}
	var owner *types.Named
	for _, file := range p.Files {
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Recv != nil || f.Body == nil || len(f.Body.List) < 4 || len(f.Body.List) > 5 {
				continue
			}
			s := logicalDecoderProducerOf(p, f, readCtor, reader)
			if s == nil {
				continue
			}
			rec, _ := types.Unalias(p.Info.TypeOf(s.record)).(*types.Named)
			if owner == nil {
				owner, out.field, out.readerField = rec, s.nextField, s.readerField
			}
			if rec == nil || rec != owner || s.nextField != out.field || s.readerField != out.readerField {
				return nil, "same iterator record and next/reader fields"
			}
			out.producers[s.constructor] = s
		}
	}
	if len(out.producers) != 2 {
		return nil, "two exact closure/Token decoder factories"
	}
	var stream *logicalDecoderProducer
	constructorBases := make(map[*ast.CompositeLit]bool)
	for _, p := range out.producers {
		constructorBases[p.record] = true
		if p.kind == liveDecoderTokenMethod {
			if stream != nil {
				return nil, "unique bound Token producer"
			}
			stream = p
		}
	}
	if stream == nil || !recordLogicalTokenOrigins(p, stream, out) {
		return nil, "closed same-owner Token and More calls"
	}
	if !closeLogicalDecoderConsumers(p, out, owner, constructorBases) {
		return nil, "closed iterator consumer, contents, and typed parse-error outputs"
	}
	for id, used := range p.Info.Uses {
		if used == readCtor {
			out.readerUses = append(out.readerUses, id)
		}
		if f, ok := used.(*types.Func); ok && out.producers[f] != nil {
			s := out.producers[f]
			s.factoryUses = append(s.factoryUses, id)
		}
	}
	order := func(ids []*ast.Ident) {
		sort.Slice(ids, func(i, j int) bool { return ids[i].Pos() < ids[j].Pos() })
	}
	order(out.readerUses)
	for _, s := range out.producers {
		order(s.factoryUses)
	}
	return out, ""
}

func logicalInitCall(info *types.Info, stmt ast.Stmt) (*types.Var, *ast.CallExpr) {
	s, _ := stmt.(*ast.AssignStmt)
	if s == nil || s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil, nil
	}
	v, _ := logicalID(info, s.Lhs[0], true).(*types.Var)
	return v, logicalCall(s.Rhs[0])
}

func logicalReceiverCall(info *types.Info, call *ast.CallExpr, v *types.Var) bool {
	if call == nil || v == nil {
		return false
	}
	x, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if x == nil || logicalID(info, x.X, false) != v {
		return false
	}
	s := info.Selections[x]
	return s != nil && s.Kind() == types.MethodVal && len(s.Index()) == 1
}

func logicalDecoderProducerOf(p *Package, f *ast.FuncDecl, ctor *types.Func, reader *types.Named) *logicalDecoderProducer {
	info := p.Info
	fn, _ := info.Defs[f.Name].(*types.Func)
	if fn == nil || fn.Exported() || fn.Pkg() != p.Type {
		return nil
	}
	sign, _ := fn.Type().(*types.Signature)
	if sign == nil || sign.TypeParams().Len() != 0 || sign.Variadic() || sign.Params().Len() != 2 ||
		sign.Results().Len() != 1 || !types.Identical(sign.Params().At(1).Type(), types.Typ[types.String]) ||
		logicalNominal(sign.Params().At(0).Type(), "io", "Reader") == nil {
		return nil
	}
	b := f.Body.List
	r, newReader := logicalInitCall(info, b[0])
	dec, create := logicalInitCall(info, b[1])
	mode, _ := b[2].(*ast.ExprStmt)
	if r == nil || !logicalPtr(r.Type(), reader) || dec == nil || mode == nil || newReader == nil ||
		len(newReader.Args) != 1 || logicalID(info, newReader.Fun, false) != ctor ||
		logicalID(info, newReader.Args[0], false) != sign.Params().At(0) ||
		logicalStockFunc(info, create, "encoding/json", "NewDecoder") == nil ||
		len(create.Args) != 1 || logicalID(info, create.Args[0], false) != r {
		return nil
	}
	activate := logicalCall(mode.X)
	if activate == nil || len(activate.Args) != 0 || !logicalReceiverCall(info, activate, dec) {
		return nil
	}
	_, method := jsonV1NumberedMethod(info, activate, dec)
	if method == nil || method.Name() != "UseNumber" {
		return nil
	}
	ret, _ := b[len(b)-1].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	address, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND {
		return nil
	}
	rec, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if rec == nil || len(rec.Elts) != 3 || info.TypeOf(rec) == nil ||
		!types.AssignableTo(info.TypeOf(address), sign.Results().At(0).Type()) {
		return nil
	}
	owner, _ := types.Unalias(info.TypeOf(rec)).(*types.Named)
	if owner == nil || owner.Obj().Pkg() != p.Type || owner.Obj().Exported() {
		return nil
	}
	s := &logicalDecoderProducer{constructor: fn, reader: r, decoder: dec, newReader: newReader,
		newDecoder: create, useNumber: activate, record: rec}
	filename := false
	for _, e := range rec.Elts {
		kv, _ := e.(*ast.KeyValueExpr)
		if kv == nil {
			return nil
		}
		field, _ := logicalID(info, kv.Key, false).(*types.Var)
		if field == nil || !field.IsField() || field.Exported() || field.Pkg() != p.Type {
			return nil
		}
		switch {
		case exactJSONV1PullSignature(field.Type()) && s.nextField == nil:
			s.nextField, s.target = field, kv.Value
		case logicalPtr(field.Type(), reader) && s.readerField == nil && logicalID(info, kv.Value, false) == r:
			s.readerField = field
		case types.Identical(field.Type(), types.Typ[types.String]) && !filename &&
			logicalID(info, kv.Value, false) == sign.Params().At(1):
			filename = true
		default:
			return nil
		}
	}
	if s.target == nil || !filename || s.readerField == nil {
		return nil
	}
	if len(b) == 5 {
		lit, receiver, decode, _ := jsonV1NumberedPull(info, b[3], dec)
		if lit == nil || receiver == nil || info.Uses[receiver] != dec || decode == nil {
			return nil
		}
		// The pull proof returns the decoder use inside the closure.
		// The retained field must instead contain the definition from
		// the enclosing short assignment.
		bind, _ := b[3].(*ast.AssignStmt)
		if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 {
			return nil
		}
		next, _ := logicalID(info, bind.Lhs[0], true).(*types.Var)
		if next == nil || !exactJSONV1PullSignature(next.Type()) ||
			logicalID(info, s.target, false) != next {
			return nil
		}
		s.kind, s.closure, s.decode = liveDecoderOwnedClosure, lit, decode
	} else {
		sel, _ := ast.Unparen(s.target).(*ast.SelectorExpr)
		if sel == nil {
			return nil
		}
		relay := logicalCall(sel.X)
		if relay == nil || len(relay.Args) != 1 || logicalID(info, relay.Args[0], false) != dec {
			return nil
		}
		selection := info.Selections[sel]
		if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 ||
			!exactJSONV1PullSignature(info.TypeOf(sel)) {
			return nil
		}
		next, _ := selection.Obj().(*types.Func)
		if next == nil || next.Pkg() != p.Type || next.Exported() {
			return nil
		}
		s.kind, s.relay, s.relayMethod = liveDecoderTokenMethod, relay, next
	}
	return s
}

type logicalDecoderTokenTicket struct {
	factory  *types.Func
	receiver *types.Named
	decoder  *types.Var
	states   *types.Var
	path     *types.Var
}

type logicalDecoderErrorOutput struct {
	assign   *ast.AssignStmt
	ret      *ast.ReturnStmt
	payload  *ast.UnaryExpr
	concrete *types.Named
}

func logicalID(info *types.Info, x ast.Expr, def bool) types.Object {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	if def {
		return info.Defs[id]
	}
	return info.Uses[id]
}

func logicalCall(x ast.Expr) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	return call
}

func logicalNominal(t types.Type, path, name string) *types.Named {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != path ||
		n.Obj().Pkg().Scope().Lookup(name) != n.Obj() {
		return nil
	}
	return n
}

func logicalPtr(t types.Type, owner *types.Named) bool {
	if t == nil || owner == nil {
		return false
	}
	p, _ := types.Unalias(t).(*types.Pointer)
	return p != nil && types.Unalias(p.Elem()) == owner
}

func logicalStockFunc(info *types.Info, call *ast.CallExpr, pkg, name string) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil {
		return nil
	}
	binding, _ := logicalID(info, s.X, false).(*types.PkgName)
	f, _ := info.Uses[s.Sel].(*types.Func)
	if binding == nil || binding.Imported() == nil || binding.Imported().Path() != pkg || f == nil ||
		binding.Imported().Scope().Lookup(name) != f {
		return nil
	}
	return f
}

func logicalDecl(p *Package, fn *types.Func) *ast.FuncDecl {
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	for _, file := range p.Files {
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && p.Info.Defs[f.Name] == fn {
				return f
			}
		}
	}
	return nil
}

func logicalAddrRecord(e ast.Expr) (*ast.UnaryExpr, *ast.CompositeLit) {
	addr, _ := ast.Unparen(e).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil, nil
	}
	rec, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	return addr, rec
}

func logicalSliceElement(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	s, _ := types.Unalias(t).(*types.Slice)
	if s == nil {
		return nil
	}
	return s.Elem()
}

func logicalSelector(info *types.Info, expr ast.Expr, kind types.SelectionKind, receiver *types.Var) (*ast.SelectorExpr, *types.Selection) {
	s, _ := ast.Unparen(expr).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	sel := info.Selections[s]
	if sel == nil || sel.Kind() != kind || len(sel.Index()) != 1 {
		return nil, nil
	}
	if receiver != nil && (logicalID(info, s.X, false) != receiver || !types.Identical(sel.Recv(), receiver.Type())) {
		return nil, nil
	}
	return s, sel
}

func logicalCloseTypeUses(p *Package, owner *types.Named, accepted []ast.Expr) bool {
	if owner == nil {
		return false
	}
	set := make(map[*ast.Ident]bool)
	allow := func(expr ast.Expr) {
		ast.Inspect(expr, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == owner.Obj() {
				set[id] = true
			}
			return true
		})
	}
	for _, item := range accepted {
		if item != nil {
			allow(item)
		}
	}
	for _, file := range p.Files {
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Recv == nil || len(f.Recv.List) != 1 {
				continue
			}
			fn, _ := p.Info.Defs[f.Name].(*types.Func)
			if fn == nil {
				return false
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig != nil && sig.Recv() != nil && logicalPtr(sig.Recv().Type(), owner) {
				allow(f.Recv.List[0].Type)
			}
		}
	}
	for id, used := range p.Info.Uses {
		if used == owner.Obj() && !set[id] {
			return false
		}
	}
	return true
}

func recordLogicalTokenOrigins(p *Package, stream *logicalDecoderProducer, out *logicalDecoderFieldTicket) bool {
	info := p.Info
	ctorObj, _ := logicalID(info, stream.relay.Fun, false).(*types.Func)
	ctor := logicalDecl(p, ctorObj)
	if ctor == nil || ctor.Recv != nil || ctor.Body == nil || len(ctor.Body.List) != 1 ||
		ctorObj.Exported() || ctor.Type.Results == nil || len(ctor.Type.Results.List) != 1 {
		return false
	}
	sig, _ := ctorObj.Type().(*types.Signature)
	if sig == nil || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), stream.decoder.Type()) {
		return false
	}
	ret, _ := ctor.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return false
	}
	_, rec := logicalAddrRecord(ret.Results[0])
	if rec == nil || len(rec.Elts) != 3 || info.TypeOf(rec) == nil {
		return false
	}
	owner, _ := types.Unalias(info.TypeOf(rec)).(*types.Named)
	if owner == nil || owner.Obj().Pkg() != p.Type || owner.Obj().Exported() ||
		!logicalPtr(sig.Results().At(0).Type(), owner) ||
		!logicalCloseTypeUses(p, owner, []ast.Expr{rec.Type, ctor.Type.Results.List[0].Type}) {
		return false
	}
	ledger := &logicalDecoderTokenTicket{factory: ctorObj, receiver: owner}
	var approvedDecoderKey *ast.Ident
	for _, elt := range rec.Elts {
		kv, _ := elt.(*ast.KeyValueExpr)
		if kv == nil {
			return false
		}
		field, _ := logicalID(info, kv.Key, false).(*types.Var)
		if field == nil || !field.IsField() || field.Exported() || field.Pkg() != p.Type {
			return false
		}
		if logicalID(info, kv.Value, false) == sig.Params().At(0) && types.Identical(field.Type(), stream.decoder.Type()) && ledger.decoder == nil {
			ledger.decoder = field
			approvedDecoderKey, _ = ast.Unparen(kv.Key).(*ast.Ident)
			continue
		}
		lit, _ := ast.Unparen(kv.Value).(*ast.CompositeLit)
		if lit == nil || !types.Identical(info.TypeOf(lit), field.Type()) {
			return false
		}
		elem := logicalSliceElement(field.Type())
		switch {
		case elem != nil && types.Identical(elem, types.Typ[types.Int]) && ledger.states == nil && len(lit.Elts) == 1:
			cv := info.Types[lit.Elts[0]].Value
			if cv == nil || cv.Kind() != constant.Int || constant.Sign(cv) != 0 {
				return false
			}
			ledger.states = field
		case elem != nil && exactRecursiveEmptyInterface(elem) && ledger.path == nil && len(lit.Elts) == 0:
			ledger.path = field
		default:
			return false
		}
	}
	if ledger.decoder == nil || ledger.states == nil || ledger.path == nil || approvedDecoderKey == nil {
		return false
	}
	method := logicalDecl(p, stream.relayMethod)
	if method == nil || method.Body == nil {
		return false
	}
	methodSig, _ := stream.relayMethod.Type().(*types.Signature)
	if methodSig == nil || methodSig.Recv() == nil || !logicalPtr(methodSig.Recv().Type(), owner) {
		return false
	}

	approved := map[*ast.Ident]bool{approvedDecoderKey: true}
	receiverUses := make(map[*ast.Ident]bool)
	ast.Inspect(method.Body, func(n ast.Node) bool {
		// A nested function could retain the holder after the call. It is
		// intentionally not part of the accepted physical token call sites.
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, _ := ast.Unparen(sel.X).(*ast.Ident); id != nil && info.Uses[id] == methodSig.Recv() {
				member := info.Selections[sel]
				if member != nil && len(member.Index()) == 1 && logicalPtr(member.Recv(), owner) {
					receiverUses[id] = true
				}
			}
		}
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
			return true
		}
		sel, stock := logicalSelector(info, call.Fun, types.MethodVal, nil)
		if sel == nil {
			return true
		}
		source, dec := logicalSelector(info, sel.X, types.FieldVal, methodSig.Recv())
		if source == nil || dec.Obj() != ledger.decoder {
			return true
		}
		f, _ := stock.Obj().(*types.Func)
		if f == nil || jsonV1NumberedType(ledger.decoder.Type()) == nil ||
			jsonV1NumberedType(stock.Recv()) != jsonV1NumberedType(ledger.decoder.Type()) ||
			f.Pkg() != jsonV1NumberedType(ledger.decoder.Type()).Obj().Pkg() {
			return true
		}
		s, _ := f.Type().(*types.Signature)
		if s == nil || s.Recv() == nil || s.Variadic() || s.Params().Len() != 0 ||
			!types.Identical(s.Recv().Type(), ledger.decoder.Type()) {
			return true
		}
		switch {
		case f.Name() == "More" && s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Bool]):
			out.more = append(out.more, call)
		case f.Name() == "Token" && s.Results().Len() == 2 &&
			logicalNominal(s.Results().At(0).Type(), "encoding/json", "Token") != nil &&
			types.Identical(s.Results().At(1).Type(), types.Universe.Lookup("error").Type()):
			out.tokenRead = append(out.tokenRead, call)
		default:
			return true
		}
		approved[source.Sel] = true
		return true
	})
	bound, _ := ast.Unparen(stream.target).(*ast.SelectorExpr)
	bindingID, _ := ast.Unparen(stream.relay.Fun).(*ast.Ident)
	if bound == nil || bindingID == nil || len(out.more) != 1 || len(out.tokenRead) != 1 {
		return false
	}
	for id, used := range info.Uses {
		switch used {
		case ledger.decoder:
			if !approved[id] {
				return false
			}
		case ctorObj:
			if id != bindingID {
				return false
			}
		case stream.relayMethod:
			if id != bound.Sel {
				return false
			}
		case methodSig.Recv():
			if !receiverUses[id] {
				return false
			}
		}
	}
	out.stream = ledger
	return true
}

func logicalBool(info *types.Info, x ast.Expr) (bool, bool) {
	v := info.Types[ast.Unparen(x)].Value
	return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v), v != nil && v.Kind() == constant.Bool
}

func logicalErrorOutput(p *Package, recv *types.Var, expr *ast.ReturnStmt, previous ast.Stmt) (logicalDecoderErrorOutput, bool) {
	info := p.Info
	var out logicalDecoderErrorOutput
	as, _ := previous.(*ast.AssignStmt)
	if as == nil || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return out, false
	}
	a, member := logicalSelector(info, as.Lhs[0], types.FieldVal, recv)
	b, access := logicalSelector(info, expr.Results[0], types.FieldVal, recv)
	if a == nil || b == nil || member.Obj() != access.Obj() ||
		!types.Identical(info.TypeOf(b), types.Universe.Lookup("error").Type()) {
		return out, false
	}
	addr, rec := logicalAddrRecord(as.Rhs[0])
	if rec == nil || info.TypeOf(rec) == nil {
		return out, false
	}
	concrete, _ := types.Unalias(info.TypeOf(rec)).(*types.Named)
	if concrete == nil || concrete.Obj().Pkg() != p.Type || concrete.Obj().Exported() ||
		!types.AssignableTo(info.TypeOf(addr), types.Universe.Lookup("error").Type()) {
		return out, false
	}
	return logicalDecoderErrorOutput{assign: as, ret: expr, payload: addr, concrete: concrete}, true
}

func closeLogicalDecoderConsumers(p *Package, out *logicalDecoderFieldTicket, owner *types.Named, constructors map[*ast.CompositeLit]bool) bool {
	info := p.Info
	var accepted []ast.Expr
	memberIDs := make(map[*ast.Ident]bool)
	for rec := range constructors {
		accepted = append(accepted, rec.Type)
		for _, elt := range rec.Elts {
			// The producer pass already requires three keyed fields.
			key := ast.Unparen(elt.(*ast.KeyValueExpr).Key)
			if id, ok := key.(*ast.Ident); ok && (info.Uses[id] == out.field || info.Uses[id] == out.readerField) {
				memberIDs[id] = true
			}
		}
	}
	if !logicalCloseTypeUses(p, owner, accepted) {
		return false
	}
	var consumer *ast.FuncDecl
	var receiver, value *types.Var
	for _, file := range p.Files {
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Body == nil || f.Recv == nil {
				continue
			}
			fn, _ := info.Defs[f.Name].(*types.Func)
			if fn == nil {
				continue
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig == nil || sig.Recv() == nil || !logicalPtr(sig.Recv().Type(), owner) ||
				sig.Params().Len() != 0 || sig.Results().Len() != 2 ||
				!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) ||
				!types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
				continue
			}
			for _, stmt := range f.Body.List {
				a, _ := stmt.(*ast.AssignStmt)
				if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
					continue
				}
				call := logicalCall(a.Rhs[0])
				if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
					continue
				}
				s, sel := logicalSelector(info, call.Fun, types.FieldVal, sig.Recv())
				if s == nil || sel.Obj() != out.field {
					continue
				}
				if out.consumer != nil {
					return false
				}
				v, _ := logicalID(info, a.Lhs[0], true).(*types.Var)
				err, _ := logicalID(info, a.Lhs[1], true).(*types.Var)
				if v == nil || !exactRecursiveEmptyInterface(v.Type()) || err == nil ||
					!types.Identical(err.Type(), types.Universe.Lookup("error").Type()) {
					return false
				}
				memberIDs[s.Sel] = true
				out.consumer, consumer, receiver, value = call, f, sig.Recv(), v
			}
		}
	}
	if consumer == nil {
		return false
	}

	projected := make(map[*ast.SelectorExpr]bool)
	results := make(map[*ast.ReturnStmt]bool)
	var ordinaryResult *ast.Ident
	well := true
	ast.Inspect(consumer.Body, func(n ast.Node) bool {
		if !well {
			return false
		}
		switch node := n.(type) {
		case *ast.FuncLit:
			well = false
		case *ast.CallExpr:
			s, sel := logicalSelector(info, node.Fun, types.MethodVal, nil)
			if s == nil {
				return true
			}
			view, member := logicalSelector(info, s.X, types.FieldVal, receiver)
			if view != nil && member.Obj() == out.readerField {
				f, _ := sel.Obj().(*types.Func)
				if f == nil || f.Pkg() != p.Type || !logicalPtr(sel.Recv(), out.reader) ||
					len(node.Args) != 2 || node.Ellipsis.IsValid() || out.contents != nil {
					well = false
					return false
				}
				sig, _ := f.Type().(*types.Signature)
				if sig == nil || sig.Recv() == nil || !logicalPtr(sig.Recv().Type(), out.reader) || sig.Variadic() ||
					sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
					!types.Identical(sig.Params().At(0).Type(), types.NewPointer(types.Typ[types.Int64])) ||
					!types.Identical(sig.Params().At(1).Type(), types.NewPointer(types.Typ[types.Int])) ||
					!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
					well = false
					return false
				}
				// The method body and both mutable pointer operands remain
				// separate obligations for the true file/Tee renderer.
				out.contents, projected[s] = node, true
				memberIDs[view.Sel] = true
			}
		case *ast.IfStmt:
			init, _ := node.Init.(*ast.AssignStmt)
			if init != nil && init.Tok == token.DEFINE && len(init.Lhs) == 1 && len(init.Rhs) == 1 {
				base, field := logicalSelector(info, init.Rhs[0], types.FieldVal, nil)
				if base != nil {
					view, member := logicalSelector(info, base.X, types.FieldVal, receiver)
					if view != nil && member.Obj() == out.readerField {
						t := info.TypeOf(base)
						if out.bufferView != nil || t == nil || field.Obj().Pkg() != p.Type || !logicalPtr(field.Recv(), out.reader) {
							well = false
							return false
						}
						ptr, _ := types.Unalias(t).(*types.Pointer)
						if ptr == nil || logicalNominal(ptr.Elem(), "bytes", "Buffer") == nil {
							well = false
							return false
						}
						out.bufferView = base
						memberIDs[view.Sel] = true
					}
				}
			}
		case *ast.SelectorExpr:
			view, item := logicalSelector(info, node.X, types.FieldVal, receiver)
			if view != nil && item.Obj() == out.readerField && !projected[node] && out.bufferView != node {
				well = false
			}
		case *ast.BlockStmt:
			for at, stmt := range node.List {
				ret, _ := stmt.(*ast.ReturnStmt)
				if ret == nil {
					continue
				}
				if len(ret.Results) != 2 {
					well = false
					break
				}
				flag, known := logicalBool(info, ret.Results[1])
				if !known {
					well = false
					break
				}
				if !flag {
					if logicalID(info, ret.Results[0], false) != types.Universe.Lookup("nil") {
						well = false
						break
					}
				} else if logicalID(info, ret.Results[0], false) != value {
					if at == 0 {
						well = false
						break
					}
					need, ok := logicalErrorOutput(p, receiver, ret, node.List[at-1])
					if !ok {
						well = false
						break
					}
					out.errorOutputs = append(out.errorOutputs, need)
				} else {
					if ordinaryResult != nil {
						well = false
						break
					}
					ordinaryResult, _ = ast.Unparen(ret.Results[0]).(*ast.Ident)
				}
				results[ret] = true
			}
		case *ast.ReturnStmt:
			if !results[node] {
				well = false
			}
		}
		return well
	})
	if !well || out.contents == nil || out.bufferView == nil || ordinaryResult == nil || len(out.errorOutputs) != 1 {
		return false
	}
	_, detail := logicalAddrRecord(out.errorOutputs[0].payload)
	carriesContent := false
	for _, element := range detail.Elts {
		if kv, ok := element.(*ast.KeyValueExpr); ok {
			element = kv.Value
		}
		carriesContent = carriesContent || logicalCall(element) == out.contents
	}
	if !carriesContent {
		return false
	}
	for id, used := range info.Uses {
		if ((used == out.field || used == out.readerField) && !memberIDs[id]) || (used == value && id != ordinaryResult) {
			return false
		}
	}
	return true
}
