package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
)

// Bind the live Writer formal at all original marshaler edges. The
// dynamic receiver proof and synchronous borrowed-process lender come
// from different owners. Do not infer one solely from the other.
type nativeCLIMarshalWriterLender struct {
	pkg          *Package
	marshal      *privateMarshalPlan
	drain        *preparedNativeCLIBufferDrain
	process      *preparedNativeProcessOutputFields
	out, debug, raw *ast.CallExpr
	rawMethod, yamlMethod *types.Func
	rawFormal, yamlFormal *types.Var
	forward, rawWrite, rawBytes, yamlCtor *ast.CallExpr
}

func cliMarshalWriterUseCensus(info *types.Info, formal *types.Var, ids ...*ast.Ident) bool {
	if formal == nil || len(ids) == 0 {
		return false
	}
	want := map[*ast.Ident]bool{}
	for _, id := range ids {
		if id == nil || info.Uses[id] != formal || want[id] {
			return false
		}
		want[id] = true
	}
	for id, obj := range info.Uses {
		if obj == formal && !want[id] {
			return false
		}
	}
	return true
}

func cliMarshalWriterIdent(x ast.Expr) *ast.Ident {
	a, _ := ast.Unparen(x).(*ast.Ident)
	return a
}

func cliMarshalWriterHost(p *Package, call ast.Node, parents map[ast.Node]ast.Node) *types.Var {
	for x := parents[call]; x != nil; x = parents[x] {
		switch v := x.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return nil
		case *ast.FuncDecl:
			f, _ := p.Info.Defs[v.Name].(*types.Func)
			if f != nil {
				return f.Type().(*types.Signature).Recv()
			}
			return nil
		}
	}
	return nil
}

func cliMarshalRawChild(m *privateMarshalPlan, lit *ast.CompositeLit, owner *types.Named,
	field *types.Var, encoder *preparedNativeCLIBufferDrain,
) bool {
	layout := owner.Underlying().(*types.Struct)
	info := m.pkg.Info
	found := 0
	for i, item := range lit.Elts {
		value := item
		var slot *types.Var
		if kv, ok := item.(*ast.KeyValueExpr); ok {
			slot, _ = cliDrainIdent(info, kv.Key, false).(*types.Var)
			value = kv.Value
		} else if i < layout.NumFields() {
			slot = layout.Field(i)
		}
		if slot == field {
			b := m.boxes[ast.Unparen(value)]
			if b.owner != encoder.owner || b.fn != encoder.marshal {
				return false
			}
			found++
		}
	}
	return found == 1
}

func (q *nativeCLIMarshalWriterLender) matchRaw(d *ast.FuncDecl, owner *types.Named,
	field *types.Var, up map[ast.Node]ast.Node,
) bool {
	if d == nil || d.Body == nil || len(d.Body.List) != 2 {
		return false
	}
	info := q.pkg.Info
	sig := q.rawMethod.Type().(*types.Signature)
	v, w := sig.Params().At(0), sig.Params().At(1)
	wIFace, _ := types.Unalias(w.Type()).Underlying().(*types.Interface)
	if wIFace == nil || wIFace.NumMethods() != 1 || wIFace.Method(0).Name() != "Write" {
		return false
	}
	s, _ := d.Body.List[0].(*ast.IfStmt)
	ret, _ := d.Body.List[1].(*ast.ReturnStmt)
	if s == nil || s.Else != nil || len(s.Body.List) != 3 || ret == nil || len(ret.Results) != 1 {
		return false
	}
	setup, _ := s.Init.(*ast.AssignStmt)
	if setup == nil || setup.Tok != token.DEFINE || len(setup.Lhs) != 2 || len(setup.Rhs) != 1 {
		return false
	}
	text, _ := cliDrainIdent(info, setup.Lhs[0], true).(*types.Var)
	ok, _ := cliDrainIdent(info, setup.Lhs[1], true).(*types.Var)
	cast, _ := ast.Unparen(setup.Rhs[0]).(*ast.TypeAssertExpr)
	if text == nil || ok == nil || cast == nil || cast.Type == nil ||
		!types.Identical(info.TypeOf(cast.Type), types.Typ[types.String]) ||
		!types.Identical(text.Type(), types.Typ[types.String]) || cliDrainIdent(info, cast.X, false) != v ||
		cliDrainIdent(info, s.Cond, false) != ok {
		return false
	}
	write, _ := s.Body.List[1].(*ast.AssignStmt)
	if write == nil || write.Tok != token.DEFINE || len(write.Lhs) != 2 || len(write.Rhs) != 1 {
		return false
	}
	blank, failure := cliMarshalWriterIdent(write.Lhs[0]), cliDrainIdent(info, write.Lhs[1], true)
	failVar, _ := failure.(*types.Var)
	wcall := cliDrainCall(write.Rhs[0])
	wsel := cliDrainSelection(q.pkg, wcall, w, wIFace.Method(0))
	if blank == nil || blank.Name != "_" || failVar == nil || !goError(failVar.Type()) ||
		wsel == nil || len(wcall.Args) != 1 || !cliDrainOnlyReturn(info, s.Body.List[2], failVar) {
		return false
	}
	bytes := cliDrainCall(wcall.Args[0])
	if bytes == nil || bytes.Ellipsis.IsValid() || len(bytes.Args) != 1 ||
		!info.Types[bytes.Fun].IsType() || !goBytes(info.TypeOf(bytes)) ||
		cliDrainIdent(info, bytes.Args[0], false) != text {
		return false
	}
	fwd := cliDrainCall(ret.Results[0])
	member := q.marshal.calls[fwd]
	if member == nil || len(fwd.Args) != 2 || cliDrainIdent(info, fwd.Args[0], false) != v ||
		cliDrainIdent(info, fwd.Args[1], false) != w {
		return false
	}
	stored, _ := ast.Unparen(member.X).(*ast.SelectorExpr)
	if stored == nil || q.marshal.fieldReceiver(stored, up) != field ||
		cliDrainField(q.pkg, stored, owner, sig.Recv(), field) == nil ||
		!cliMarshalWriterUseCensus(info, w, cliMarshalWriterIdent(wsel.X), cliMarshalWriterIdent(fwd.Args[1])) {
		return false
	}
	q.rawFormal, q.forward, q.rawWrite, q.rawBytes = w, fwd, wcall, bytes
	return true
}

func cliMarshalYAMLEncoderFormal(p *Package, fn *types.Func, d *ast.FuncDecl) (*types.Var, *ast.CallExpr) {
	if d == nil || d.Body == nil || len(d.Body.List) != 4 {
		return nil, nil
	}
	info := p.Info
	w := fn.Type().(*types.Signature).Params().At(1)
	handle, ctor := cliDrainInit(info, d.Body.List[0])
	if handle == nil || ctor == nil || ctor.Ellipsis.IsValid() || len(ctor.Args) != 1 ||
		!cliMarshalWriterUseCensus(info, w, cliMarshalWriterIdent(ctor.Args[0])) {
		return nil, nil
	}
	s, _ := ast.Unparen(ctor.Fun).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil {
		return nil, nil
	}
	qual, _ := cliDrainIdent(info, s.X, false).(*types.PkgName)
	if qual == nil || qual.Pkg() != p.Type || qual.Imported() == nil || qual.Imported().Path() != "gopkg.in/yaml.v3" {
		return nil, nil
	}
	constructor, _ := qual.Imported().Scope().Lookup("NewEncoder").(*types.Func)
	typ, _ := qual.Imported().Scope().Lookup("Encoder").(*types.TypeName)
	if constructor == nil || typ == nil || info.Uses[s.Sel] != constructor ||
		!types.Identical(handle.Type(), types.NewPointer(typ.Type())) {
		return nil, nil
	}
	// The real YAML provider and the complete original Encode/Close
	// sequence remain a separate mandatory body proof.
	return w, ctor
}

func prepareNativeCLIMarshalWriters(p *Package, m *privateMarshalPlan, drain *preparedNativeCLIBufferDrain,
	process *preparedNativeProcessOutputFields,
) *nativeCLIMarshalWriterLender {
	if p == nil || p.Type == nil || p.Info == nil || m == nil || m.pkg != p || drain == nil || drain.p != p ||
		process == nil || process.pkg != p || len(m.receivers) != 3 || len(m.fields) != 1 ||
		len(m.factories) != 1 || len(m.calls) != 2 || drain.bind == nil || len(drain.bind.Rhs) != 1 ||
		m.receivers[drain.owner] != drain.marshal {
		return nil
	}
	q := &nativeCLIMarshalWriterLender{pkg: p, marshal: m, drain: drain, process: process}
	var field *types.Var
	var rawOwner, yamlOwner *types.Named
	for f, owner := range m.fields {
		field, rawOwner = f, owner
	}
	if rawOwner == nil || rawOwner == drain.owner || m.receivers[rawOwner] == nil {
		return nil
	}
	q.rawMethod = m.receivers[rawOwner]
	for owner, fn := range m.receivers {
		if owner != rawOwner && owner != drain.owner {
			yamlOwner, q.yamlMethod = owner, fn
		}
	}
	if yamlOwner == nil || q.yamlMethod == nil {
		return nil
	}
	up := map[ast.Node]ast.Node{}
	methods := map[*types.Func]*ast.FuncDecl{}
	for _, f := range p.Files {
		for n, parent := range parentNodes(f) {
			up[n] = parent
		}
		for _, d := range f.Decls {
			if decl, ok := d.(*ast.FuncDecl); ok {
				if method, _ := p.Info.Defs[decl.Name].(*types.Func); method != nil {
					methods[method] = decl
				}
			}
		}
	}
	if !q.matchRaw(methods[q.rawMethod], rawOwner, field, up) {
		return nil
	}
	q.yamlFormal, q.yamlCtor = cliMarshalYAMLEncoderFormal(p, q.yamlMethod, methods[q.yamlMethod])
	b, _ := ast.Unparen(drain.bind.Rhs[0]).(*ast.Ident)
	if q.yamlCtor == nil || !cliMarshalWriterUseCensus(p.Info, drain.formal, b) {
		return nil
	}
	for call, sel := range m.calls {
		if call == q.forward {
			continue
		}
		recv := cliMarshalWriterHost(p, call, up)
		if _, ok := ast.Unparen(sel.X).(*ast.Ident); !ok || q.out != nil ||
			!process.ownsOutputRead(p, call.Args[1], recv, borrowedProcessStdout) {
			return nil
		}
		q.out = call
	}
	if q.out == nil {
		return nil
	}
	made := 0
	for _, f := range p.Files {
		for n := range ast.Preorder(f) {
			lit, _ := n.(*ast.CompositeLit)
			if lit == nil || !types.Identical(p.Info.TypeOf(lit), rawOwner) {
				continue
			}
			if !cliMarshalRawChild(m, lit, rawOwner, field, drain) {
				return nil
			}
			made++
		}
	}
	if made != 2 {
		return nil
	}
	for id, object := range p.Info.Uses {
		if object != drain.marshal && object != q.rawMethod && object != q.yamlMethod {
			continue
		}
		sel, _ := up[id].(*ast.SelectorExpr)
		if sel == nil || sel.Sel != id {
			return nil
		}
		n := fixtureOuter(sel, up)
		call, _ := up[n].(*ast.CallExpr)
		dispatch := p.Info.Selections[sel]
		if call == nil || call.Fun != n || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
			dispatch == nil || dispatch.Kind() != types.MethodVal || len(dispatch.Index()) != 1 ||
			dispatch.Obj() != object || !process.ownsOutputRead(p, call.Args[1],
				cliMarshalWriterHost(p, call, up), borrowedProcessStderr) {
			return nil
		}
		switch object {
		case drain.marshal:
			if q.debug != nil || !types.Identical(dispatch.Recv(), types.NewPointer(drain.owner)) {
				return nil
			}
			q.debug = call
		case q.rawMethod:
			if q.raw != nil || !types.Identical(dispatch.Recv(), types.NewPointer(rawOwner)) {
				return nil
			}
			q.raw = call
		default:
			return nil
		}
	}
	if q.debug == nil || q.raw == nil {
		return nil
	}
	return q
}

// Give the current real raw Writer site the existing contents-only
// conversion mark, not any new representation/provider. The caller must
// carry the exact prepared/installed process, whole private marshaler
// graph, and checked normal+raw+YAML bodies. No alias capacity guarantee
// is inferred for an arbitrary io.Writer.
func (q *nativeCLIMarshalWriterLender) rawContentsAfterInstalled(
	c *Compiler, init *closedPackageInitPlan, buffer *privateByteBufferFieldPlan,
	roles func(*Package, *types.Named, *types.Func) bool,
	bodies func(*Package, *types.Named, *types.Func) bool,
	yaml func(*Package, *types.Func, *types.Var, *ast.CallExpr) bool,
) *ast.CallExpr {
	if q == nil || q.process == nil || !q.process.sameInstalled(c, init) { return nil }
	return q.rawContentsAfterReady(c, buffer, roles, bodies, yaml)
}

func (q *nativeCLIMarshalWriterLender) rawContentsAfterReady(
	c *Compiler, buffer *privateByteBufferFieldPlan,
	roles func(*Package, *types.Named, *types.Func) bool,
	bodies func(*Package, *types.Named, *types.Func) bool,
	yaml func(*Package, *types.Func, *types.Var, *ast.CallExpr) bool,
) *ast.CallExpr {
	if q == nil || q.marshal == nil || !q.marshal.readyForEmission(c, roles, bodies) ||
		yaml == nil || !yaml(q.pkg, q.yamlMethod, q.yamlFormal, q.yamlCtor) {
		return nil
	}
	if !q.drain.ready(q.pkg, buffer, func(p *Package, bind *ast.AssignStmt, formal *types.Var, write *ast.CallExpr) bool {
		return p == q.pkg && bind == q.drain.bind && formal == q.drain.formal && write == q.drain.write
	}) {
		return nil
	}
	return q.rawBytes
}

// The physical lender can be closed before the concrete marshal bodies
// ask who owns their Writer operands. It does not yet authorize the
// complete marshaler, YAML, or any new []byte capacity shortcut. This
// avoids depending on a finished Raw body to prove Raw's own live formal.
type installedNativeCLIMarshalWriterOrigins struct {
	source *nativeCLIMarshalWriterLender
	compiler *Compiler
	init *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
	buffer *preparedPrivateBufferBinding
	collected *privateByteBufferFieldPlan
	print *nativeCLIPrintSource
	raw *nativeCLIRawMarshalSource
	create *nativeCLICreateMarshalSource
	pending *preparedPrivateByteBufferCollection
}

// The actual native inherited OutputFile::write_go copies the supplied
// slice's contents to its own Vec before doing any OS output. The Writer
// closure owns only that same OutputFile; it does not retain Go slices
// or call back into an encoder. Keep this proof tied to the reviewed
// physical provider and bridge, not the generic Go io.Writer method set.
func nativeCLIMarshalBorrowedViewProvider() bool {
	return fmt.Sprintf("%x", sha256.Sum256(borrowedProcessOutputRuntime)) ==
		"867409555ab1662abdcf83a75b8707ca3ec1cedc1d1abca0fb45be30afe616d7" &&
		fmt.Sprintf("%x", sha256.Sum256([]byte(borrowedOutputWriterBridge))) ==
		"687e3f276230b856cf66e63c5844b63d0146accd819f7cb03092a06070c172e3"
}

func (q *nativeCLIMarshalWriterLender) bindInstalledOrigins(
	c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	buffer *preparedPrivateBufferBinding, print *nativeCLIPrintSource,
	raw *nativeCLIRawMarshalSource, create *nativeCLICreateMarshalSource,
) *installedNativeCLIMarshalWriterOrigins {
	return q.bindOrigins(c, init, io, buffer, nil, print, raw, create)
}

// The real precommit origin is the concrete F process/IO ticket plus
// exactly the collection rederived by the ordinary compiler. Do not
// set installed flags or accept a Boolean promise for either lender.
func (q *nativeCLIMarshalWriterLender) bindPreparedOrigins(
	c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	buffer *preparedPrivateBufferBinding, pending *preparedPrivateByteBufferCollection,
	print *nativeCLIPrintSource, raw *nativeCLIRawMarshalSource, create *nativeCLICreateMarshalSource,
) *installedNativeCLIMarshalWriterOrigins {
	if pending == nil { return nil }
	return q.bindOrigins(c, init, io, buffer, pending, print, raw, create)
}

func (q *nativeCLIMarshalWriterLender) bindOrigins(
	c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	buffer *preparedPrivateBufferBinding, pending *preparedPrivateByteBufferCollection,
	print *nativeCLIPrintSource, raw *nativeCLIRawMarshalSource, create *nativeCLICreateMarshalSource,
) *installedNativeCLIMarshalWriterOrigins {
	if q == nil || q.pkg == nil || q.drain == nil || q.drain.bufferPlan == nil ||
		q.marshal == nil || q.out == nil || len(q.out.Args) != 2 || q.forward == nil ||
		q.marshal.calls[q.forward] == nil || c == nil || init == nil || init.stockTestOnly ||
		c.pkgs[q.pkg.ImportPath] != q.pkg || io == nil || io.init != init || io.prepare == nil ||
		io.prepare.compiler != c || io.prepare.aux == nil || io.prepare.aux.pkg != q.pkg || io.process == nil ||
		io.decoder == nil || q.process == nil || io.process != q.process.process ||
		buffer == nil || buffer.c != c || buffer.p != q.pkg || buffer.field != q.drain.buffer ||
		buffer.plan != q.drain.bufferPlan || !nativeCLIMarshalBorrowedViewProvider() {
		return nil
	}
	var collected *privateByteBufferFieldPlan
	if pending != nil {
		if !q.process.samePrepared(c,init,io) || !buffer.matchesPreparedCollection(c,q.pkg,pending) {
			return nil
		}
		collected = pending.fields[buffer.field]
		if collected == nil || !collected.orderReads[q.drain.bytes] || !pending.orderReads[q.drain.bytes] {
			return nil
		}
	} else {
		if c.closedPackageInit != init || io.decoder != c.liveLogicalInput || !q.process.sameInstalled(c,init) ||
			!c.usesByteBufferViews || !c.usesBorrowedProcessOutput() { return nil }
		collected = c.privateByteBufferFields[buffer.field]
		// The ordinary collector reconstructs the physical plan. Require its
		// exact same field, call nodes/method objects and every read-order fact;
		// neither substituting another prepared pointer nor map-name matching
		// alone permits a real output lend.
		if collected == nil || !maps.Equal(buffer.plan.writes, collected.writes) ||
			!maps.Equal(buffer.plan.orderReads, collected.orderReads) ||
			!collected.orderReads[q.drain.bytes] || !c.privateByteBufferOrderReads[q.drain.bytes] {
			return nil
		}
		for call, method := range collected.writes {
			if c.privateByteBufferWrites[call] != method {
				return nil
			}
		}
		for call := range collected.orderReads {
			if !c.privateByteBufferOrderReads[call] {
				return nil
			}
		}
		for call := range buffer.helperWrites {
			if !buffer.ownsCollectedWrite(c, q.pkg, call) {
				return nil
			}
		}
	}
	if print == nil || print.pkg != q.pkg || print.plan != q.marshal || print.dispatch != q.out ||
		print.outputs[1] != q.out.Args[1] || raw == nil || raw.pkg != q.pkg || raw.plan != q.marshal ||
		raw.method != q.rawMethod || raw.writer != q.rawFormal || raw.write != q.rawWrite ||
		raw.forward != q.forward || raw.fallback != ast.Unparen(q.marshal.calls[q.forward].X) ||
		create == nil || create.plan != q.marshal || create.modes == nil || create.modes.print != print ||
		create.body != print.ops.create || create.decl != q.marshal.factories[print.ops.create] {
		return nil
	}
	r := &installedNativeCLIMarshalWriterOrigins{source:q, compiler:c, init:init, io:io,
		buffer:buffer, collected:collected, print:print, raw:raw, create:create, pending:pending}
	if !r.ownsDispatch(q.pkg, q.marshal, print.create, print.dispatch) ||
		!r.ownsWrite(q.pkg, raw.writer, raw.write) ||
		!r.ownsFallback(q.pkg, q.marshal, raw.fallback, raw.forward, raw.writer) ||
		!q.drain.ready(q.pkg, buffer.plan, r.ownsDrain) {
		return nil
	}
	for _, call := range print.writes {
		if !r.ownsPrintDiscard(q.pkg, call, print.ops.write) {
			return nil
		}
	}
	return r
}

func (r *installedNativeCLIMarshalWriterOrigins) matches(p *Package) bool {
	return r.matchesPrepared(p) || r.matchesInstalled(p)
}

func (r *installedNativeCLIMarshalWriterOrigins) matchesPrepared(p *Package) bool {
	return r != nil && r.source != nil && r.source.process != nil && r.source.drain != nil && p != nil && p == r.source.pkg &&
		r.compiler != nil && r.init != nil && r.io != nil && r.pending != nil && r.buffer != nil &&
		r.collected != nil && r.pending.fields[r.buffer.field] == r.collected &&
		r.io.init == r.init && r.io.process == r.source.process.process &&
		r.source.process.samePrepared(r.compiler,r.init,r.io) &&
		r.buffer.matchesPreparedCollection(r.compiler,p,r.pending) &&
		r.pending.orderReads[r.source.drain.bytes] && r.collected.orderReads[r.source.drain.bytes]
}

func (r *installedNativeCLIMarshalWriterOrigins) matchesInstalled(p *Package) bool {
	if r == nil || r.source == nil || r.source.process == nil || p == nil ||
		p != r.source.pkg || r.buffer == nil || r.buffer.plan == nil || r.collected == nil ||
		r.io == nil || r.compiler == nil || r.init == nil ||
		r.io.init != r.init || r.compiler.closedPackageInit != r.init ||
		r.io.decoder == nil || r.io.decoder != r.compiler.liveLogicalInput ||
		r.io.process != r.source.process.process || !r.source.process.sameInstalled(r.compiler, r.init) ||
		r.compiler.privateByteBufferFields[r.buffer.field] != r.collected ||
		!r.compiler.usesByteBufferViews || !r.compiler.usesBorrowedProcessOutput() ||
		!maps.Equal(r.buffer.plan.writes, r.collected.writes) ||
		!maps.Equal(r.buffer.plan.orderReads, r.collected.orderReads) {
		return false
	}
	for call, fn := range r.collected.writes {
		if r.compiler.privateByteBufferWrites[call] != fn {
			return false
		}
	}
	for call := range r.collected.orderReads {
		if !r.compiler.privateByteBufferOrderReads[call] {
			return false
		}
	}
	return true
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsDrain(p *Package,
	bind *ast.AssignStmt, formal *types.Var, write *ast.CallExpr,
) bool {
	return r.matches(p) && bind == r.source.drain.bind && formal == r.source.drain.formal &&
		write == r.source.drain.write && r.collected.orderReads[r.source.drain.bytes]
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsWrite(p *Package, formal *types.Var, write *ast.CallExpr) bool {
	return r.matches(p) && (formal == r.source.rawFormal && write == r.source.rawWrite ||
		formal == r.source.drain.formal && write == r.source.drain.write)
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsFallback(p *Package, plan *privateMarshalPlan,
	field *ast.SelectorExpr, call *ast.CallExpr, formal *types.Var,
) bool {
	return r.matches(p) && plan == r.source.marshal && field == r.raw.fallback &&
		call == r.source.forward && formal == r.source.rawFormal
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsDispatch(p *Package, plan *privateMarshalPlan,
	create, dispatch *ast.CallExpr,
) bool {
	return r.matches(p) && plan == r.source.marshal && create == r.print.create &&
		dispatch == r.source.out && plan.calls[dispatch] != nil &&
		r.source.process.ownsOutputRead(p, dispatch.Args[1], r.print.recv, borrowedProcessStdout)
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsPrintDiscard(p *Package,
	call *ast.CallExpr, method *types.Func,
) bool {
	if !r.matches(p) || method != r.print.ops.write {
		return false
	}
	fields := [...]int{0,2,3}
	for i, actual := range r.print.writes {
		if call == actual {
			return r.source.process.ownsOutputRead(p, r.print.outputs[fields[i]], r.print.recv, borrowedProcessStdout)
		}
	}
	return false
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsDirectStderr(p *Package,
	call *ast.CallExpr, method *types.Func,
) bool {
	return r.matches(p) && (call == r.source.debug && method == r.source.drain.marshal ||
		call == r.source.raw && method == r.source.rawMethod)
}

func (r *installedNativeCLIMarshalWriterOrigins) ownsYAMLWriter(p *Package,
	method *types.Func, formal *types.Var, ctor *ast.CallExpr,
) bool {
	return r.matches(p) && method == r.source.yamlMethod && formal == r.source.yamlFormal &&
		ctor == r.source.yamlCtor
}

// Only the real concrete body authorities can promote the physical
// origins ticket to a complete source-level Writer handoff. In particular
// ownsYAMLWriter merely establishes the borrowed Writer argument; a real
// YAML implementation with the original Encode and Close semantics is
// still mandatory here. No callback should attempt to prepare this final
// ticket recursively when proving the Raw body.
type preparedNativeCLIMarshalWriterBodies struct {
	origin *installedNativeCLIMarshalWriterOrigins
	rawContents *ast.CallExpr
	mapSnapshot *preparedNativeCLIEncoderMapRender
	fallback *preparedNativeCLIEncoderFallbackRender
}

func (r *installedNativeCLIMarshalWriterOrigins) finishBodies(
	roles func(*Package, *types.Named, *types.Func) bool,
	bodies func(*Package, *types.Named, *types.Func) bool,
	yaml func(*Package, *types.Func, *types.Var, *ast.CallExpr) bool,
	rawAuth nativeCLIRawMarshalAuthorities,
) *preparedNativeCLIMarshalWriterBodies {
	if r == nil || r.source == nil || r.raw == nil || !r.matches(r.source.pkg) ||
		yaml == nil || !r.raw.bodyReady(r.compiler, r.init, r.io, r.source.pkg,
			r.raw.owner, r.raw.method, r, rawAuth) ||
		!r.source.drain.ready(r.source.pkg, r.buffer.plan, r.ownsDrain) {
		return nil
	}
	if bodies == nil {
		return nil
	}
	raw := r.source.rawContentsAfterReady(r.compiler, r.buffer.plan, roles,
		func(p *Package, owner *types.Named, method *types.Func) bool {
			if p == r.source.pkg && owner == r.raw.owner && method == r.raw.method {
				// The exact original Raw body has just been validated
				// against this same installed origin, above. Rendering
				// waits for the complete roster below, without a cycle.
				return true
			}
			return bodies(p, owner, method)
		},
		func(p *Package, method *types.Func, formal *types.Var, ctor *ast.CallExpr) bool {
			return r.ownsYAMLWriter(p,method,formal,ctor) && yaml(p,method,formal,ctor)
		})
	if raw == nil || raw != r.source.rawBytes || r.raw.write != r.source.rawWrite {
		return nil
	}
	return &preparedNativeCLIMarshalWriterBodies{origin:r, rawContents:raw}
}

func (b *preparedNativeCLIMarshalWriterBodies) matches(
	c *Compiler, init *closedPackageInitPlan, p *Package,
) bool {
	return b != nil && b.origin != nil && c == b.origin.compiler && init == b.origin.init &&
		b.origin.matchesInstalled(p) && b.rawContents != nil && b.rawContents == b.origin.source.rawBytes
}

func (b *preparedNativeCLIMarshalWriterBodies) matchesPrepared(c *Compiler, init *closedPackageInitPlan, p *Package) bool {
	return b != nil && b.origin != nil && c == b.origin.compiler && init == b.origin.init &&
		b.origin.matchesPrepared(p) && b.rawContents != nil && b.rawContents == b.origin.source.rawBytes
}

func (b *preparedNativeCLIMarshalWriterBodies) checkedRawContents(e Emitter, p *Package, call *ast.CallExpr) bool {
	return e.production() && e.genericName == "" && e.p == p &&
		b.matches(e.c, e.c.closedPackageInit, p) && call == b.rawContents
}
