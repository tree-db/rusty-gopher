package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
)

// The pending wrapper is a fresh original *jsonParseError, distinct
// from both its tagged decoder cause and the core package's error.
type nativeCLIJSONParseError struct {
	live      *liveLogicalInputRuntime
	birth     logicalDecoderErrorOutput
	record    *ast.CompositeLit
	method    *types.Func
	decl      *ast.FuncDecl
	lineInfo  *ast.CallExpr
	offset    *ast.TypeAssertExpr
	offsetUse *ast.SelectorExpr
	eof       *ast.SelectorExpr
	format    [2]*ast.CallExpr
}

func nativeCLIJSONErrorField(info *types.Info, x ast.Expr, recv, field *types.Var) bool {
	m, pick := logicalSelector(info, x, types.FieldVal, recv)
	return m != nil && pick != nil && pick.Obj() == field && len(pick.Index()) == 1
}

func nativeCLIJSONErrorText(info *types.Info, x ast.Expr, want string) bool {
	v := info.Types[ast.Unparen(x)].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == want
}

func nativeCLIJSONErrorReturn(stmt ast.Stmt) ast.Expr {
	r, _ := stmt.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	return r.Results[0]
}

func prepareNativeCLIJSONParseError(live *liveLogicalInputRuntime) *nativeCLIJSONParseError {
	if live == nil || live.pkg == nil || live.pkg.Info == nil || live.pkg.Type == nil ||
		live.field == nil || live.field.consumer == nil || len(live.field.errorOutputs) != 1 ||
		live.line == nil || live.line.ticket != live.field || live.line.offsetAddr == nil || live.offsetUpdate == nil {
		return nil
	}
	p, birth := live.pkg, live.field.errorOutputs[0]
	info := p.Info
	if birth.concrete == nil || birth.concrete.Obj().Pkg() != p.Type ||
		birth.assign == nil || birth.ret == nil || birth.payload == nil || live.line.composite == nil {
		return nil
	}
	got, record := logicalAddrRecord(birth.payload)
	if got != birth.payload || record == nil || record != live.line.composite || record.Type == nil || len(record.Elts) != 4 ||
		logicalCall(record.Elts[1]) != live.field.contents || record.Elts[2] != live.line.currentRead {
		return nil
	}
	st, _ := birth.concrete.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 4 || !types.Identical(st.Field(0).Type(), types.Typ[types.String]) ||
		!types.Identical(st.Field(1).Type(), types.Typ[types.String]) ||
		!types.Identical(st.Field(2).Type(), types.Typ[types.Int]) || !goError(st.Field(3).Type()) {
		return nil
	}
	for i := 0; i < st.NumFields(); i++ {
		if st.Field(i).Exported() || st.Field(i).Embedded() {
			return nil
		}
	}
	pullBody := live.iterator
	if pullBody == nil || pullBody.next == nil || pullBody.failed == nil || pullBody.next.Pkg() != p.Type {
		return nil
	}
	pull := logicalDecl(p, pullBody.next)
	if pull == nil || pull.Body == nil {
		return nil
	}
	parents := parentNodes(pull.Body)
	if parents[birth.assign] != pullBody.failed.Body || parents[birth.ret] != pullBody.failed.Body {
		return nil
	}
	result, _ := parents[fixtureOuter(live.field.consumer, parents)].(*ast.AssignStmt)
	if result == nil || result.Tok != token.DEFINE || len(result.Lhs) != 2 || len(result.Rhs) != 1 {
		return nil
	}
	cause, _ := logicalID(info, result.Lhs[1], true).(*types.Var)
	if cause == nil || !goError(cause.Type()) || logicalID(info, record.Elts[3], false) != cause {
		return nil
	}
	name, picked := logicalSelector(info, record.Elts[0], types.FieldVal, live.line.receiver)
	if name == nil || picked == nil || len(picked.Index()) != 1 ||
		!types.Identical(picked.Type(), types.Typ[types.String]) {
		return nil
	}
	methods := types.NewMethodSet(types.NewPointer(birth.concrete))
	errorMethod := methods.Lookup(nil, "Error")
	if methods.Len() != 1 || errorMethod == nil || len(errorMethod.Index()) != 1 {
		return nil
	}
	method, _ := errorMethod.Obj().(*types.Func)
	if method == nil || method.Pkg() != p.Type {
		return nil
	}
	decl := logicalDecl(p, method)
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 5 {
		return nil
	}
	sig, _ := method.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !logicalPtr(sig.Recv().Type(), birth.concrete) || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	// Only the original receiver declaration and this exact allocation
	// mention the private nominal type in the selected CLI package.
	concreteUses := 0
	for id, object := range info.Uses {
		if object == birth.concrete.Obj() {
			if id.Pos() != record.Type.Pos() && !(decl.Recv != nil && id.Pos() > decl.Recv.Pos() && id.End() < decl.Recv.End()) {
				return nil
			}
			concreteUses++
		}
	}
	if concreteUses != 2 {
		return nil
	}
	q := &nativeCLIJSONParseError{live: live, birth: birth, record: record, method: method, decl: decl}
	return q.observe(st, sig.Recv())
}

func (q *nativeCLIJSONParseError) observe(st *types.Struct, recv *types.Var) *nativeCLIJSONParseError {
	p, body := q.live.pkg, q.decl.Body.List
	info := p.Info
	def, _ := body[0].(*ast.DeclStmt)
	if def == nil {
		return nil
	}
	gen, _ := def.Decl.(*ast.GenDecl)
	if gen == nil || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	v, _ := gen.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	off, _ := info.Defs[v.Names[0]].(*types.Var)
	if off == nil || !types.Identical(off.Type(), types.Typ[types.Int]) {
		return nil
	}
	g, _ := body[1].(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Body == nil || len(g.Body.List) != 1 {
		return nil
	}
	m, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if m == nil || m.Op != token.EQL || !nativeCLIJSONErrorField(info, m.X, recv, st.Field(3)) {
		return nil
	}
	eof, _ := ast.Unparen(m.Y).(*ast.SelectorExpr)
	if eof == nil || info.Selections[eof] != nil || !goError(info.TypeOf(eof)) {
		return nil
	}
	io, _ := logicalID(info, eof.X, false).(*types.PkgName)
	if io == nil || io.Imported() == nil || io.Imported().Path() != "io" ||
		info.Uses[eof.Sel] == nil || info.Uses[eof.Sel] != io.Imported().Scope().Lookup("ErrUnexpectedEOF") {
		return nil
	}
	eofStore, _ := g.Body.List[0].(*ast.AssignStmt)
	if eofStore == nil || eofStore.Tok != token.ASSIGN || len(eofStore.Lhs) != 1 || len(eofStore.Rhs) != 1 ||
		logicalID(info, eofStore.Lhs[0], false) != off {
		return nil
	}
	n, _ := ast.Unparen(eofStore.Rhs[0]).(*ast.BinaryExpr)
	if n == nil || n.Op != token.ADD {
		return nil
	}
	length := logicalCall(n.X)
	one, known := stockSectionConstInt(info, n.Y)
	if !known || one != 1 || length == nil || length.Ellipsis.IsValid() || len(length.Args) != 1 ||
		logicalID(info, length.Fun, false) != types.Universe.Lookup("len") ||
		!nativeCLIJSONErrorField(info, length.Args[0], recv, st.Field(1)) {
		return nil
	}
	syn, _ := g.Else.(*ast.IfStmt)
	if syn == nil || syn.Else != nil || syn.Body == nil || len(syn.Body.List) != 1 {
		return nil
	}
	cast, _ := syn.Init.(*ast.AssignStmt)
	if cast == nil || cast.Tok != token.DEFINE || len(cast.Lhs) != 2 || len(cast.Rhs) != 1 {
		return nil
	}
	payload, passed := logicalLineVar(info, cast.Lhs[0], true), logicalLineVar(info, cast.Lhs[1], true)
	assertion, _ := ast.Unparen(cast.Rhs[0]).(*ast.TypeAssertExpr)
	if payload == nil || passed == nil || assertion == nil || assertion.Type == nil ||
		!liveFileStockPtr(info.TypeOf(assertion.Type), "encoding/json", "SyntaxError") ||
		logicalID(info, syn.Cond, false) != passed || !nativeCLIJSONErrorField(info, assertion.X, recv, st.Field(3)) {
		return nil
	}
	read, _ := syn.Body.List[0].(*ast.AssignStmt)
	if read == nil || read.Tok != token.ASSIGN || len(read.Lhs) != 1 || len(read.Rhs) != 1 ||
		logicalID(info, read.Lhs[0], false) != off {
		return nil
	}
	toInt := logicalCall(read.Rhs[0])
	if toInt == nil || toInt.Ellipsis.IsValid() || len(toInt.Args) != 1 || !info.Types[toInt.Fun].IsType() ||
		!types.Identical(info.TypeOf(toInt.Fun), types.Typ[types.Int]) {
		return nil
	}
	observe, chosen := logicalSelector(info, toInt.Args[0], types.FieldVal, payload)
	_, originalOffset := logicalSelector(info, q.live.line.offsetAddr.X, types.FieldVal, nil)
	if observe == nil || chosen == nil || originalOffset == nil || chosen.Obj() != originalOffset.Obj() {
		return nil
	}
	view, _ := body[2].(*ast.AssignStmt)
	if view == nil || view.Tok != token.DEFINE || len(view.Lhs) != 3 || len(view.Rhs) != 1 {
		return nil
	}
	lineInfo := logicalCall(view.Rhs[0])
	if lineInfo == nil || lineInfo.Ellipsis.IsValid() || len(lineInfo.Args) != 2 ||
		!nativeCLIJSONErrorField(info, lineInfo.Args[0], recv, st.Field(1)) ||
		logicalID(info, lineInfo.Args[1], false) != off {
		return nil
	}
	location, _ := logicalID(info, lineInfo.Fun, false).(*types.Func)
	if location == nil || location.Pkg() != p.Type || location.Name() != "getLineByOffset" {
		return nil
	}
	line, _ := logicalID(info, view.Lhs[1], true).(*types.Var)
	excerpt, _ := logicalID(info, view.Lhs[0], true).(*types.Var)
	column, _ := logicalID(info, view.Lhs[2], true).(*types.Var)
	if line == nil || excerpt == nil || column == nil || !types.Identical(line.Type(), types.Typ[types.Int]) ||
		!types.Identical(column.Type(), types.Typ[types.Int]) || !types.Identical(excerpt.Type(), types.Typ[types.String]) {
		return nil
	}
	big, _ := body[3].(*ast.IfStmt)
	if big == nil || big.Else != nil || big.Body == nil || len(big.Body.List) != 1 {
		return nil
	}
	add, _ := big.Init.(*ast.AssignStmt)
	choose, _ := ast.Unparen(big.Cond).(*ast.BinaryExpr)
	if add == nil || add.Tok != token.ADD_ASSIGN || len(add.Lhs) != 1 || len(add.Rhs) != 1 ||
		logicalID(info, add.Lhs[0], false) != line || !nativeCLIJSONErrorField(info, add.Rhs[0], recv, st.Field(2)) ||
		choose == nil || choose.Op != token.GTR || logicalID(info, choose.X, false) != line {
		return nil
	}
	limit, exact := stockSectionConstInt(info, choose.Y)
	multi, single := logicalCall(nativeCLIJSONErrorReturn(big.Body.List[0])), logicalCall(nativeCLIJSONErrorReturn(body[4]))
	if !exact || limit != 1 || !q.formatSite(info, multi, recv, st, 5) || !q.formatSite(info, single, recv, st, 6) ||
		logicalID(info, multi.Args[2], false) != line || logicalID(info, single.Args[2], false) != excerpt {
		return nil
	}
	detail := logicalCall(multi.Args[3])
	width, _ := ast.Unparen(single.Args[3]).(*ast.BinaryExpr)
	if detail == nil || detail.Ellipsis.IsValid() || len(detail.Args) != 3 ||
		logicalID(info, detail.Args[0], false) != excerpt || logicalID(info, detail.Args[1], false) != line ||
		logicalID(info, detail.Args[2], false) != column || width == nil || width.Op != token.ADD ||
		logicalID(info, width.X, false) != column {
		return nil
	}
	show, _ := logicalID(info, detail.Fun, false).(*types.Func)
	padding, exact := stockSectionConstInt(info, width.Y)
	caret, runeExact := stockSectionConstInt(info, single.Args[4])
	if show == nil || show.Pkg() != p.Type || show.Name() != "formatLineInfo" ||
		!exact || padding != 1 || !runeExact || caret != '^' {
		return nil
	}
	q.lineInfo, q.offset, q.offsetUse, q.eof = lineInfo, assertion, observe, eof
	q.format = [2]*ast.CallExpr{multi, single}
	return q
}

func (q *nativeCLIJSONParseError) formatSite(info *types.Info, call *ast.CallExpr,
	recv *types.Var, st *types.Struct, argc int,
) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != argc ||
		logicalStockFunc(info, call, "fmt", "Sprintf") == nil {
		return false
	}
	text := "invalid json: %s:%d\n%s  %s"
	if argc == 6 {
		text = "invalid json: %s\n    %s\n    %*c  %s"
	}
	return nativeCLIJSONErrorText(info, call.Args[0], text) &&
		nativeCLIJSONErrorField(info, call.Args[1], recv, st.Field(0)) &&
		nativeCLIJSONErrorField(info, call.Args[argc-1], recv, st.Field(3))
}

// The selected Go compiler orders the non-inlined getContents call into
// a temporary before loading the literal's field values. The exact
// original method contains a defer, excluding the inlined-call route.
// Confirm this narrow source profile instead of imposing the order on
// any Go compiler or on arbitrary composite operands.
func pinnedCLIJSONErrorCompositeOrder(c *Compiler, contents *ast.FuncDecl) bool {
	if c == nil || c.heapGoRoot == "" || !c.literalNumericProfile() || contents == nil || contents.Body == nil {
		return false
	}
	hasDefer := false
	ast.Inspect(contents.Body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		if _, found := n.(*ast.DeferStmt); found {
			hasDefer = true
		}
		return !hasDefer
	})
	if !hasDefer {
		return false
	}
	for _, pin := range [...]struct {
		path string
		size int64
		sha  string
	}{
		{"cmd/compile/internal/walk/order.go", 45322, "abf222c7c12329e5ac311fb38f1379ee6c7702bf6a424532d85e3a402f6f77cd"},
		{"cmd/compile/internal/walk/complit.go", 19992, "32e70177b48ff51c93ea65bf69d7874c708164a23f022bed10aff0dab346142d"},
		{"cmd/compile/internal/ir/node_gen.go", 43965, "afa527121148a5b45a890c2968a2d4794ab8472f7e07aedffdd7cd98d460d8fd"},
		{"cmd/compile/internal/inline/inl.go", 43720, "bd0dd9143a3132bf7cfbd0bb12777fddec614310306af9f7cddb8d9cf69fe5dc"},
	} {
		f, err := os.Open(filepath.Join(c.heapGoRoot, "src", filepath.FromSlash(pin.path)))
		if err != nil {
			return false
		}
		before, err := f.Stat()
		if err != nil || !before.Mode().IsRegular() || before.Size() != pin.size {
			f.Close()
			return false
		}
		raw, read := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		if read != nil || closeErr != nil || int64(len(raw)) != pin.size ||
			fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.sha {
			return false
		}
	}
	return true
}

type nativeCLIJSONParseErrorAuthorities struct {
	// The existing GoError owner supplies exactly this fresh pointer
	// constructor, its typed store into i.err and the same stored read
	// returned from Next. Never supply an eager text adapter.
	record func(*Package, *ast.UnaryExpr, *types.Named, *ast.AssignStmt, *ast.ReturnStmt, *types.Func) string
	// Exact same retained SyntaxError.Offset slot from the decoder,
	// not just a new error with the same offset and message.
	syntax func(*Package, *ast.TypeAssertExpr, *ast.SelectorExpr, *ast.UnaryExpr) bool
	eof func(*Package, *ast.SelectorExpr) bool
	// The real Error() body, same source line computation, and both
	// true Sprintf branches (including its checked dynamic-width caret).
	text func(*Package, *ast.FuncDecl, *ast.CallExpr, [2]*ast.CallExpr) bool
	// Every actual cause here must have its own complete supported and
	// nonpanicking original Go text observer. Generic Error methods may
	// panic; fmt has different fallback behavior for those methods.
	cause func(*Package, *ast.CallExpr, ast.Expr) bool
}

type preparedNativeCLIJSONParseError struct {
	q       *nativeCLIJSONParseError
	c       *Compiler
	init    *closedPackageInitPlan
	newRust string
}

func (q *nativeCLIJSONParseError) prepare(c *Compiler, init *closedPackageInitPlan,
	owners nativeCLIJSONParseErrorAuthorities,
) *preparedNativeCLIJSONParseError {
	if q == nil || q.live == nil || !q.live.matchesStartup(c, init, q.live.files) ||
		owners.record == nil || owners.syntax == nil || owners.eof == nil || owners.text == nil || owners.cause == nil ||
		q.live.cliJSONParseError != nil ||
		!pinnedCLIJSONErrorCompositeOrder(c, q.live.contents) {
		return nil
	}
	p := q.live.pkg
	if !owners.syntax(p, q.offset, q.offsetUse, q.live.line.offsetAddr) || !owners.eof(p, q.eof) ||
		!owners.text(p, q.decl, q.lineInfo, q.format) {
		return nil
	}
	for _, call := range q.format {
		if !owners.cause(p, call, call.Args[len(call.Args)-1]) {
			return nil
		}
	}
	make := owners.record(p, q.birth.payload, q.birth.concrete, q.birth.assign, q.birth.ret, q.method)
	if make == "" {
		return nil
	}
	return &preparedNativeCLIJSONParseError{q: q, c: c, init: init, newRust: make}
}

// No failing checks in commit: the application assembler calls this
// only for its exact preflight ticket while committing matching init/IO.
func (c *Compiler) commitPreparedNativeCLIJSONParseError(r *preparedNativeCLIJSONParseError) {
	r.q.live.cliJSONParseError = r
}

func (r *preparedNativeCLIJSONParseError) active(e Emitter) bool {
	return r != nil && r.q != nil && e.c != nil && e.c == r.c &&
		e.c.closedPackageInit == r.init && e.c.liveLogicalInput == r.q.live &&
		r.q.live.cliJSONParseError == r && e.c.usesErrorValues() &&
		e.p == r.q.live.pkg && e.production() && e.genericName == ""
}

func (e Emitter) liveCLIJSONParseCauseText(call *ast.CallExpr, operand ast.Expr) bool {
	live := e.liveLogicalFrontend()
	if live == nil || !live.cliJSONParseError.active(e) || call == nil || len(call.Args) == 0 ||
		operand != call.Args[len(call.Args)-1] {
		return false
	}
	r := live.cliJSONParseError
	return call == r.q.format[0] || call == r.q.format[1]
}

func (r *preparedNativeCLIJSONParseError) renderPayload(e Emitter, x *ast.UnaryExpr) string {
	if !r.active(e) || x != r.q.birth.payload {
		return ""
	}
	elts := r.q.record.Elts
	contents := e.eval(elts[1], types.Typ[types.String])
	fname := e.eval(elts[0], types.Typ[types.String])
	line := e.eval(elts[2], types.Typ[types.Int])
	err := e.eval(elts[3], types.Universe.Lookup("error").Type())
	// This is a fresh record, not Error(). Do not retain a reference to
	// the reader/iterator record across the real holder call. Reads of
	// the line slot must see the same call's count update.
	return "{ let _g_json_contents = " + contents + "; let _g_json_fname = " + fname +
		"; let _g_json_line = " + line + "; let _g_json_cause = " + err +
		"; " + r.newRust + "(_g_json_fname, _g_json_contents, _g_json_line, _g_json_cause) }"
}
