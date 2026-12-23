package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

//go:embed runtime/cli_raw_input.rs
var nativeCLIRawInputRuntime []byte

//go:embed runtime/cli_read_all_input.rs
var nativeCLIReadAllInputRuntime []byte

type nativeCLITextInput struct {
	source      *nativeCLIInputIterSource
	factory     *closedInputNameFactory
	port        nativeCLIInputPorts
	kind        nativeCLITextInputKind
	buffered    *liveLogicalRawBufioBinding
	reader      *types.Var
	stop        *types.Var
	eof         *types.Var
	eofSites    [2]*ast.SelectorExpr
	read        *ast.CallExpr
	readMethod  *types.Func
	trim        *ast.CallExpr
	trimMethod  *types.Func
	binding     *ast.AssignStmt
	status      *types.Var
	errorReturn *ast.ReturnStmt
	valueReturn *ast.ReturnStmt
}

type nativeCLITextInputKind uint8

const (
	nativeCLITextRaw nativeCLITextInputKind = iota + 1
	nativeCLITextReadAll
)

func nativeCLITextConstant(info *types.Info, expr ast.Expr, want string) bool {
	tv := info.Types[ast.Unparen(expr)]
	return tv.Value != nil && tv.Value.Kind() == constant.String && constant.StringVal(tv.Value) == want
}

func nativeCLITextTruePayload(info *types.Info, s ast.Stmt) (*ast.ReturnStmt, ast.Expr) {
	ret, _ := s.(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 {
		return nil, nil
	}
	ok, known := logicalBool(info, ret.Results[1])
	if !ok || !known {
		return nil, nil
	}
	return ret, ast.Unparen(ret.Results[0])
}

func nativeCLITextIf(s ast.Stmt, count int) *ast.IfStmt {
	q, _ := s.(*ast.IfStmt)
	if q == nil || q.Init != nil || q.Else != nil || q.Body == nil || len(q.Body.List) != count {
		return nil
	}
	return q
}

func nativeCLITextTuple(info *types.Info, s ast.Stmt) (*types.Var, *types.Var, *ast.CallExpr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil, nil, nil
	}
	value, _ := logicalID(info, a.Lhs[0], true).(*types.Var)
	err, _ := logicalID(info, a.Lhs[1], true).(*types.Var)
	call := logicalCall(a.Rhs[0])
	if value == nil || err == nil || value == err || !types.Identical(err.Type(), types.Universe.Lookup("error").Type()) ||
		call == nil || call.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	return value, err, call
}

func nativeCLITextSelector(info *types.Info, expr ast.Expr, recv, field *types.Var) *ast.SelectorExpr {
	s, m := logicalSelector(info, expr, types.FieldVal, recv)
	if s == nil || m.Obj() != field {
		return nil
	}
	return s
}

func nativeCLITextEOFSite(info *types.Info, e ast.Expr) (*ast.SelectorExpr, *types.Var) {
	s, _ := ast.Unparen(e).(*ast.SelectorExpr)
	if s == nil || !logicalEOF(info, s) {
		return nil, nil
	}
	v, _ := info.Uses[s.Sel].(*types.Var)
	return s, v
}

func nativeCLITextReaderParts(p *Package, factory *closedInputNameFactory, record *types.Struct,
	origin *types.Var, buffered *liveLogicalRawBufioBinding,
) (*types.Var, *types.Var, *ast.Ident, bool) {
	info := p.Info
	if record == nil || record.NumFields() != 3 || len(factory.record.Elts) != 2 ||
		factory.name == nil || factory.name.kind != closedInputNameStored {
		return nil, nil, nil, false
	}
	var reader, stop *types.Var
	for i := 0; i < record.NumFields(); i++ {
		field := record.Field(i)
		if field.Exported() || field.Embedded() {
			return nil, nil, nil, false
		}
		switch {
		case field == factory.name.field:
		case types.Identical(field.Type(), types.Universe.Lookup("error").Type()):
			if stop != nil {
				return nil, nil, nil, false
			}
			stop = field
		case buffered != nil && liveFileStockPtr(field.Type(), "bufio", "Reader"),
			buffered == nil && types.Identical(field.Type(), origin.Type()):
			if reader != nil {
				return nil, nil, nil, false
			}
			reader = field
		default:
			return nil, nil, nil, false
		}
	}
	if reader == nil || stop == nil {
		return nil, nil, nil, false
	}
	var key *ast.Ident
	var storedName bool
	for _, e := range factory.record.Elts {
		kv, _ := ast.Unparen(e).(*ast.KeyValueExpr)
		if kv == nil {
			return nil, nil, nil, false
		}
		switch logicalID(info, kv.Key, false) {
		case reader:
			id, _ := ast.Unparen(kv.Key).(*ast.Ident)
			if key != nil || id == nil {
				return nil, nil, nil, false
			}
			if buffered == nil {
				if logicalID(info, kv.Value, false) != origin {
					return nil, nil, nil, false
				}
			} else {
				ctor := logicalCall(kv.Value)
				if ctor == nil || ctor != buffered.ctor || logicalStockFunc(info, ctor, "bufio", "NewReader") == nil ||
					len(ctor.Args) != 1 || logicalID(info, ctor.Args[0], false) != origin {
					return nil, nil, nil, false
				}
			}
			key = id
		case factory.name.field:
			if storedName || logicalID(info, kv.Value, false) != factory.parameter {
				return nil, nil, nil, false
			}
			storedName = true
		default:
			return nil, nil, nil, false
		}
	}
	return reader, stop, key, storedName && key != nil
}

// Prepare one of the actual leaf factories against the same inputIter and
// Name ticket as the common E carrier. buffered is the pinned Raw option
// already discovered on the original bufio import, nil for stock io.ReadAll.
// This does not grant a package import, a Reader origin, or any Rust output.
func prepareNativeCLITextInput(src *nativeCLIInputIterSource, factory *types.Func,
	buffered *liveLogicalRawBufioBinding,
) *nativeCLITextInput {
	if src == nil || src.cli == nil || src.cli.Info == nil || src.roster == nil || src.roster.names == nil ||
		src.roster.names.p != src.cli || factory == nil {
		return nil
	}
	p := src.cli
	f := src.roster.factories[factory]
	fd := nativeCallAddressDecl(p, factory)
	if f == nil || f.fn != factory || f.owner == nil || f.record == nil || f.parameter == nil ||
		f.address == nil || src.box[f.address] != f || fd == nil || fd.Body == nil ||
		len(fd.Body.List) != 1 || fd.Body.List[0] != f.ret {
		return nil
	}
	sig, _ := factory.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		logicalNominal(sig.Params().At(0).Type(), "io", "Reader") == nil ||
		f.parameter != sig.Params().At(1) || !types.Identical(f.parameter.Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(), src.carrier) {
		return nil
	}
	port := src.ports[f.owner]
	if port.owner != f.owner || port.nameBody == nil || port.nameBody != f.name ||
		port.nextBody == nil || port.nextBody.Body == nil || port.closeBody == nil || port.closeBody.Body == nil {
		return nil
	}
	rec, _ := f.owner.Underlying().(*types.Struct)
	reader, stop, key, good := nativeCLITextReaderParts(p, f, rec, sig.Params().At(0), buffered)
	if !good {
		return nil
	}
	nr, cr := nativeCallAddressReceiver(p, port.nextBody), nativeCallAddressReceiver(p, port.closeBody)
	next, close := port.nextBody.Body.List, port.closeBody.Body.List
	if nr == nil || cr == nil || !logicalPtr(nr.Type(), f.owner) || !logicalPtr(cr.Type(), f.owner) ||
		len(next) < 4 || len(close) != 2 ||
		logicalID(p.Info, inputNameTerminal(close[1]), false) != types.Universe.Lookup("nil") {
		return nil
	}
	cond := nativeCLITextIf(next[0], 1)
	if cond == nil || !logicalNilStopReturn(p.Info, cond.Body.List[0]) {
		return nil
	}
	head, _ := ast.Unparen(cond.Cond).(*ast.BinaryExpr)
	if head == nil || head.Op != token.NEQ || logicalID(p.Info, head.Y, false) != types.Universe.Lookup("nil") {
		return nil
	}
	guard := nativeCLITextSelector(p.Info, head.X, nr, stop)
	closeWrite, value := logicalIteratorWrite(p.Info, close[0], cr, stop)
	end, canon := nativeCLITextEOFSite(p.Info, value)
	if guard == nil || closeWrite == nil || canon == nil {
		return nil
	}
	out := &nativeCLITextInput{source: src, factory: f, port: port, buffered: buffered,
		reader: reader, stop: stop, eof: canon}
	out.eofSites[1] = end
	fields := map[*ast.Ident]bool{key: true, guard.Sel: true, closeWrite.Sel: true}
	if buffered == nil {
		out.kind = nativeCLITextReadAll
		if !out.prepareReadAll(p, next, nr, fields) {
			return nil
		}
	} else {
		out.kind = nativeCLITextRaw
		if !out.prepareRaw(p, next, nr, fields) {
			return nil
		}
	}
	for id, obj := range p.Info.Uses {
		if (obj == reader || obj == stop) && !fields[id] {
			return nil
		}
	}
	return out
}

func (q *nativeCLITextInput) prepareReadAll(p *Package, next []ast.Stmt, recv *types.Var, fields map[*ast.Ident]bool) bool {
	if len(next) != 5 {
		return false
	}
	info := p.Info
	guard, line := logicalIteratorWrite(info, next[1], recv, q.stop)
	early, eof := nativeCLITextEOFSite(info, line)
	if guard == nil || eof != q.eof {
		return false
	}
	buf, err, read := nativeCLITextTuple(info, next[2])
	method := logicalStockFunc(info, read, "io", "ReadAll")
	if buf == nil || !goBytes(buf.Type()) || method == nil || len(read.Args) != 1 {
		return false
	}
	r := nativeCLITextSelector(info, read.Args[0], recv, q.reader)
	failed := nativeCLITextIf(next[3], 1)
	if r == nil || failed == nil || !inputCursorNilCompare(info, failed.Cond, err, false) {
		return false
	}
	asError, payload := nativeCLITextTruePayload(info, failed.Body.List[0])
	if asError == nil || logicalID(info, payload, false) != err {
		return false
	}
	asText, payload := nativeCLITextTruePayload(info, next[4])
	cast := logicalCall(payload)
	if asText == nil || cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 ||
		!info.Types[cast.Fun].IsType() || !types.Identical(info.TypeOf(cast), types.Typ[types.String]) ||
		logicalID(info, cast.Args[0], false) != buf {
		return false
	}
	q.eofSites[0], q.read, q.readMethod = early, read, method
	q.binding, q.status = next[2].(*ast.AssignStmt), err
	q.errorReturn, q.valueReturn = asError, asText
	fields[guard.Sel], fields[r.Sel] = true, true
	return true
}

func (q *nativeCLITextInput) prepareRaw(p *Package, next []ast.Stmt, recv *types.Var, fields map[*ast.Ident]bool) bool {
	if len(next) != 4 {
		return false
	}
	info := p.Info
	line, err, read := nativeCLITextTuple(info, next[1])
	if line == nil || !types.Identical(line.Type(), types.Typ[types.String]) || read != q.buffered.read ||
		read == nil || len(read.Args) != 1 {
		return false
	}
	b := integerConstant(p, read.Args[0])
	delim, exact := int64(0), false
	if b != nil && b.Kind() == constant.Int {
		delim, exact = constant.Int64Val(b)
	}
	methodExpr, selection := logicalSelector(info, read.Fun, types.MethodVal, nil)
	if methodExpr == nil || !exact || delim != '\n' {
		return false
	}
	method, _ := selection.Obj().(*types.Func)
	r := nativeCLITextSelector(info, methodExpr.X, recv, q.reader)
	failed := nativeCLITextIf(next[2], 3)
	if r == nil || !exactBufferedReadStringMethod(info, read, method) || failed == nil ||
		!inputCursorNilCompare(info, failed.Cond, err, false) {
		return false
	}
	saved, returned := logicalIteratorWrite(info, failed.Body.List[0], recv, q.stop)
	nonEOF, noLine := nativeCLITextIf(failed.Body.List[1], 1), nativeCLITextIf(failed.Body.List[2], 1)
	if saved == nil || logicalID(info, returned, false) != err || nonEOF == nil || noLine == nil {
		return false
	}
	notEnd, _ := ast.Unparen(nonEOF.Cond).(*ast.BinaryExpr)
	empty, _ := ast.Unparen(noLine.Cond).(*ast.BinaryExpr)
	if notEnd == nil || notEnd.Op != token.NEQ || logicalID(info, notEnd.X, false) != err || empty == nil ||
		empty.Op != token.EQL || logicalID(info, empty.X, false) != line ||
		!nativeCLITextConstant(info, empty.Y, "") || !logicalNilStopReturn(info, noLine.Body.List[0]) {
		return false
	}
	eof, canon := nativeCLITextEOFSite(info, notEnd.Y)
	asError, raw := nativeCLITextTruePayload(info, nonEOF.Body.List[0])
	asText, payload := nativeCLITextTruePayload(info, next[3])
	trim := logicalCall(payload)
	callee := logicalStockFunc(info, trim, "strings", "TrimSuffix")
	if canon != q.eof || asError == nil || logicalID(info, raw, false) != err || asText == nil || callee == nil ||
		len(trim.Args) != 2 || logicalID(info, trim.Args[0], false) != line || !nativeCLITextConstant(info, trim.Args[1], "\n") {
		return false
	}
	q.eofSites[0], q.read, q.readMethod, q.trim, q.trimMethod = eof, read, method, trim, callee
	q.binding, q.status = next[1].(*ast.AssignStmt), err
	q.errorReturn, q.valueReturn = asError, asText
	fields[saved.Sel], fields[r.Sel] = true, true
	return true
}

// The raw guarded return is deliberately not sent through the generic
// ordinaryIteratorErrorOrigin guard (which handles only an immediately
// adjacent err!=nil branch). The concrete backend owns its actual nested
// err!=EOF branch and carries through the very same Value.
func (q *nativeCLITextInput) ownsTextFailure(
	p *Package, method *types.Func, ret *ast.ReturnStmt, status *types.Var, read *ast.CallExpr,
) bool {
	return q != nil && q.source != nil && p != nil && p.Info != nil &&
		p == q.source.cli && method != nil && q.port.nextBody != nil &&
		p.Info.Defs[q.port.nextBody.Name] == method && ret == q.errorReturn &&
		status == q.status && read == q.read
}

func (q *nativeCLITextInput) ordinaryReadAllErrorOrigin() (ordinaryIteratorErrorOrigin, bool) {
	if q == nil || q.kind != nativeCLITextReadAll {
		return ordinaryIteratorErrorOrigin{}, false
	}
	return ordinaryIteratorErrorOrigin{binding: q.binding, failure: q.errorReturn, slot: q.status}, true
}

type nativeCLITextInputAuthorities struct {
	// One actual serial, non-reentrant Reader flowing to this exact
	// factory field and original call, not an interface/type assertion.
	ownsReader func(*Package, *types.Func, *types.Var, *ast.CallExpr) bool
	// Keeps the same actual stock EOF object at the two observed sites.
	ownsEOF func(*Package, *ast.SelectorExpr, *types.Var) bool
	// Each physical read/trim must come from the exact already-prepared
	// provider, with its pinned ABI and stock-source custody. In
	// particular a TrimSuffix grant cannot cover the separate Join.
	ownsProvider func(*Package, *ast.CallExpr, *types.Func) bool
	// The common E tagged carrier owns this real retained Next, its
	// exact error slot/return and its original successful string node.
	ownsPackets func(*nativeCLIInputIterSource, *nativeCLITextInput) bool
}

func (q *nativeCLITextInput) readyForRuntime(
	src *nativeCLIInputIterSource, live *liveLogicalInputRuntime, init *closedPackageInitPlan,
	a nativeCLITextInputAuthorities,
) bool {
	if q == nil || src == nil || q.source != src || src.cli == nil || src.cli.Info == nil || src.roster == nil ||
		q.factory == nil || src.roster.factories[q.factory.fn] != q.factory || src.box[q.factory.address] != q.factory ||
		q.read == nil || q.readMethod == nil || q.eof == nil || q.eofSites[0] == nil || q.eofSites[1] == nil ||
		live == nil || live.pkg != src.cli || init == nil || live.init != init || a.ownsReader == nil || a.ownsEOF == nil ||
		a.ownsProvider == nil || a.ownsPackets == nil {
		return false
	}
	port := src.ports[q.factory.owner]
	if port.nextBody != q.port.nextBody || port.closeBody != q.port.closeBody || port.nameBody != q.port.nameBody {
		return false
	}
	if q.kind == nativeCLITextRaw && (q.buffered == nil || q.buffered != live.rawBufio ||
		!a.ownsProvider(src.cli, q.buffered.ctor, logicalStockFunc(src.cli.Info, q.buffered.ctor, "bufio", "NewReader")) ||
		!a.ownsProvider(src.cli, q.trim, q.trimMethod)) {
		return false
	}
	p := src.cli
	return a.ownsReader(p, q.factory.fn, q.reader, q.read) &&
		a.ownsEOF(p, q.eofSites[0], q.eof) && a.ownsEOF(p, q.eofSites[1], q.eof) &&
		a.ownsProvider(p, q.read, q.readMethod) && a.ownsPackets(src, q)
}

func (q *nativeCLITextInput) rustLeaf() (filepath, factory string, runtime []byte) {
	if q == nil {
		return "", "", nil
	}
	switch q.kind {
	case nativeCLITextRaw:
		return "src/go_cli_raw_input.rs", "crate::go_cli_raw_input::new_input", nativeCLIRawInputRuntime
	case nativeCLITextReadAll:
		return "src/go_cli_read_all_input.rs", "crate::go_cli_read_all_input::new_input", nativeCLIReadAllInputRuntime
	default:
		return "", "", nil
	}
}
