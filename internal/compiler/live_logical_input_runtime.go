package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/build"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const liveLogicalInputRustType = "crate::go_io::InputHolder"

// A single prepare result contains the actual file and borrowed input
// origins, both Go decoder factories, and the original diagnostic path.
// The application coordinator must still seal its import/data/interface
// graph before installing this backend.
type liveLogicalInputRuntime struct {
	pkg        *Package
	factory    *ast.FuncDecl
	files      *preparedNativeCommandFiles
	argv       *preparedBorrowedProcessArgv
	holder     *liveFileOrTeePlan
	field      *logicalDecoderFieldTicket
	inputs     *logicalDecoderReaderInputs
	cursor     *liveInputCursorPlan
	copy       *liveInputBoundedCopies
	line       *logicalDecoderLinePlan
	iterator   *logicalDecoderIteratorRole
	producer   *liveLogicalDecoderBridge
	ingress    *liveJSONNumberedIngress
	init       *closedPackageInitPlan
	contents   *ast.FuncDecl
	holderTypeDecl *ast.TypeSpec
	extraReader map[ast.Expr]bool
	contentsCalls map[*ast.CallExpr]bool
	localPulls map[*ast.AssignStmt]*logicalDecoderProducer
	boundPulls map[*ast.SelectorExpr]*logicalDecoderProducer
	offsetUpdate *ast.AssignStmt
	jsonBindings *liveLogicalJSONBindings
	rawBufio *liveLogicalRawBufioBinding
	stringJSON *nativeStringJSONPlan
	cliJSONParseError *preparedNativeCLIJSONParseError
}

func (c *Compiler) prepareLiveLogicalInput(
	p *Package, files *preparedNativeCommandFiles, init *closedPackageInitPlan,
	tokenDataReady func(*logicalDecoderTokenTicket, []*ast.CallExpr, []*ast.CallExpr) bool,
) *liveLogicalInputRuntime {
	return c.finishPreparedLiveLogicalInput(c.prepareLiveLogicalInputBeforeStartup(p, files, tokenDataReady), init)
}

// The import scan consumes this complete typed proof before installing any
// startup state. Only the application transaction can bind exact init next.
func (c *Compiler) prepareLiveLogicalInputBeforeStartup(
	p *Package, files *preparedNativeCommandFiles,
	tokenDataReady func(*logicalDecoderTokenTicket, []*ast.CallExpr, []*ast.CallExpr) bool,
) *liveLogicalInputRuntime {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || files == nil || files.origins == nil ||
		files.pkg != p || files.argv == nil || files.argv.compiler != c || files.argv.binding == nil ||
		c.liveLogicalInput != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !c.literalNumericProfile() ||
		c.pkgs["io"] != nil || c.pkgs["bytes"] != nil || c.pkgs["os"] != nil || c.pkgs["encoding/json"] != nil ||
		!c.pinnedLiveLogicalInputImplementations() || !c.pinnedLogicalJSONInitializer() {
		return nil
	}
	var factory *ast.FuncDecl
	var holder *liveFileOrTeePlan
	for _, file := range p.Files {
		for _, d := range file.Decls {
			decl, _ := d.(*ast.FuncDecl)
			if q := planLiveFileOrTee(p, decl); q != nil {
				if factory != nil {
					return nil
				}
				factory, holder = decl, q
			}
		}
	}
	if factory == nil || holder == nil {
		return nil
	}
	f, _ := p.Info.Defs[factory.Name].(*types.Func)
	field := prepareLogicalDecoderField(p, f, holder.owner)
	if field == nil {
		return nil
	}
	inputs := proveLogicalDecoderReaderInputs(p, field, holder, files.origins,
		proveNativeCommandStdinReads(p, files.argv.binding))
	if inputs == nil {
		return nil
	}
	cursor := proveLiveInputCursor(p, holder, field)
	copies := proveLiveInputBoundedCopies(p, cursor)
	line := planLogicalDecoderLine(p, field)
	iter := planLogicalDecoderIteratorRole(p, field)
	if cursor == nil || copies == nil || copies.unlimited == nil || line == nil || iter == nil {
		return nil
	}
	contents := logicalDecl(p, cursor.method)
	if contents == nil || contents.Body != cursor.body {
		return nil
	}
	jsonBindings := sealLiveLogicalJSONBindings(p, field, line)
	if jsonBindings == nil {
		return nil
	}
	decl := liveLogicalHolderDecl(p, holder)
	if decl == nil {
		return nil
	}
	moreReaders, readContents := logicalInputAdditionalReaders(p, inputs, cursor)
	if moreReaders == nil || readContents == nil {
		return nil
	}
	localPulls := make(map[*ast.AssignStmt]*logicalDecoderProducer)
	boundPulls := make(map[*ast.SelectorExpr]*logicalDecoderProducer)
	for _, q := range field.producers {
		switch q.kind {
		case liveDecoderOwnedClosure:
			f := logicalDecl(p, q.constructor)
			if f == nil || len(f.Body.List) != 5 {
				return nil
			}
			assign, _ := f.Body.List[3].(*ast.AssignStmt)
			if assign == nil || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 ||
				ast.Unparen(assign.Rhs[0]) != q.closure || logicalID(p.Info, assign.Lhs[0], true) == nil {
				return nil
			}
			localPulls[assign] = q
		case liveDecoderTokenMethod:
			sel, _ := ast.Unparen(q.target).(*ast.SelectorExpr)
			if sel == nil || q.relay == nil || q.relayMethod == nil {
				return nil
			}
			boundPulls[sel] = q
		}
	}
	var offsetUpdate *ast.AssignStmt
	parents := parentNodes(cursor.body)
	// The Offset mutation is in the caller, not the holder. Locate it
	// through the exact approved source assignment that borrows Offset.
	for _, file := range p.Files {
		pn := parentNodes(file)
		if n := pn[line.offsetAddr]; n != nil {
			parents = pn
			break
		}
	}
	host := fixtureOuter(line.offsetAddr, parents)
	pair, _ := parents[host].(*ast.AssignStmt)
	if pair != nil {
		in, _ := parents[pair].(*ast.BlockStmt)
		if in != nil && len(in.List) == 2 && in.List[1] == pair {
			offsetUpdate, _ = in.List[0].(*ast.AssignStmt)
		}
	}
	if len(localPulls) != 1 || len(boundPulls) != 1 || offsetUpdate == nil || offsetUpdate.Tok != token.SUB_ASSIGN {
		return nil
	}
	// The source census proves this one Reader for each factory; it cannot
	// authorize the nominal tagged data types. The typed data phase must
	// certify the exact Token/More sites before this ticket is returned.
	producer := prepareLiveLogicalDecoderBridge(field, inputs,
		func(owned *logicalDecoderReaderInputs, dec *logicalDecoderProducer) bool {
			return owned == inputs && owned.holder == holder && owned.pull == field &&
				field.producers[dec.constructor] == dec && logicalPtr(dec.reader.Type(), holder.owner) &&
				logicalID(p.Info, dec.newDecoder.Args[0], false) == dec.reader
		}, tokenDataReady)
	if producer == nil {
		return nil
	}
	ingress := planLiveJSONNumberedIngress(p, iter, inputs, producer)
	if ingress == nil {
		return nil
	}
	return &liveLogicalInputRuntime{
		pkg: p, factory: factory, files: files, argv: files.argv, holder: holder, field: field,
		inputs: inputs, cursor: cursor, copy: copies, line: line, iterator: iter,
		producer: producer, ingress: ingress, contents: contents, holderTypeDecl: decl,
		extraReader: moreReaders, contentsCalls: readContents,
		localPulls: localPulls, boundPulls: boundPulls, offsetUpdate: offsetUpdate, jsonBindings: jsonBindings,
		rawBufio: c.prepareLogicalRawBufio(p, inputs),
	}
}




func (c *Compiler) finishPreparedLiveLogicalInput(before *liveLogicalInputRuntime, init *closedPackageInitPlan) *liveLogicalInputRuntime {
	if c == nil || before == nil || before.init != nil || init == nil || init.stockTestOnly ||
		c.liveLogicalInput != nil || (c.closedPackageInit != nil && c.closedPackageInit != init) {
		return nil
	}
	ready := *before
	ready.init = init
	if !ready.matchesStartup(c, init, before.files) {
		return nil
	}
	return &ready
}

// Call before writing any startup flags. Commit only this exact ticket
// together with the matching File/borrowed I/O and ordinary data plans.
func (r *liveLogicalInputRuntime) matchesStartup(c *Compiler, init *closedPackageInitPlan,
	files *preparedNativeCommandFiles) bool {
	if r == nil || c == nil || init == nil || init.stockTestOnly || r.init != init ||
		(c.closedPackageInit != nil && c.closedPackageInit != init) ||
		r.pkg == nil || c.pkgs[r.pkg.Type.Path()] != r.pkg || files == nil || r.files != files ||
		r.argv == nil || r.argv.compiler != c || files.argv != r.argv ||
		r.argv.entry == nil || r.argv.entry.launcher != r.pkg || !r.argv.entry.exclusiveInvocation(c) ||
		r.jsonBindings == nil || len(r.jsonBindings.imports) == 0 ||
		r.inputs == nil || r.inputs.files != files.origins || !r.ingress.matches(r) {
		return false
	}
	if q := r.stringJSON; q != nil && (!q.bindingsStillExact() || !c.eligibleOrdinaryAnyDataPackage(q.pkg)) {
		return false
	}
	for spec, proof := range r.jsonBindings.imports {
		if !r.ownsJSONBinding(r.pkg, proof.file, spec) {
			return false
		}
	}
	return true
}

// These are the already selected Go provider files, never an application's
// input path. Pin the stock WriteTo -> ReaderFrom route before installing
// the view-valued diagnostic copies.
func (c *Compiler) pinnedLiveLogicalInputImplementations() bool {
	if c.heapGoRoot == "" {
		return false
	}
	for _, known := range [...]struct {
		path, sha string
		maximum   int64
	}{
		{"bytes/buffer.go", "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119", 16922},
		{"io/io.go", "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274", 23003},
		{"os/file.go", "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139", 30167},
		{"os/zero_copy_linux.go", "6cada0ec33a15bc5be2710cf5404977d774525dc5150071d08f1e05f104c5e61", 3845},
	} {
		f, err := os.Open(filepath.Join(c.heapGoRoot, "src", filepath.FromSlash(known.path)))
		if err != nil {
			return false
		}
		status, statErr := f.Stat()
		if statErr != nil || !status.Mode().IsRegular() || status.Size() != known.maximum {
			f.Close()
			return false
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, known.maximum+1))
		closeErr := f.Close()
		if readErr != nil || closeErr != nil || int64(len(raw)) != known.maximum ||
			fmt.Sprintf("%x", sha256.Sum256(raw)) != known.sha {
			return false
		}
	}
	return true
}


// The pinned JSON v1 sources have no init functions and no eager external
// effects. Their initial values are the private lookup tables/pools,
// reflection metadata and bound float encoder leaves. Check the canonical
// selected production file set, not only stream.go.
func (c *Compiler) pinnedLogicalJSONInitializer() bool {
	known := map[string]struct {
		size int64
		hash string
	}{
		"decode.go": {36010, "a91535f18f9a2c8380448b1c84c4c2017dbe3d530a10faf8babf03494042da48"},
		"encode.go": {40037, "4012d78aa8236f3067a6330ddf2f719c7e59b262fcf4fff5e51b4abd1ccba235"},
		"fold.go": {1122, "5b3c91bfbf6943e04d9aeb934031331a3f08a83b10079a0a7f0def3466b2f39e"},
		"indent.go": {5523, "9ef9eac29fc4cc9d94bf305976891eb5e78a2644acd4f07ed7a0c186991ac908"},
		"scanner.go": {16569, "2b16dd215274dfa8e0806b53cca144684d5b9c8a02319cf5ce10120c50e6eef2"},
		"stream.go": {13258, "bb26b2442db6a686fc7f823ea9cc89babe26ac988ec7d8caf4a157aeb60d92f2"},
		"tables.go": {4293, "74f7f392e1cc22890b72959647b9e5facda591a890c81f8167b532d31adc561e"},
		"tags.go": {1005, "e7300718fc8862f4dbc8bbdde33e4a0335124bb028e68062b52d3c042c374d6e"},
	}
	folder := filepath.Join(c.heapGoRoot, "src", "encoding", "json")
	children, err := os.ReadDir(folder)
	if err != nil {
		return false
	}
	profile := build.Default
	profile.GOOS, profile.GOARCH, profile.CgoEnabled = "linux", "amd64", false
	profile.BuildTags = nil
	for _, flag := range profile.ToolTags {
		if flag == "goexperiment.jsonv2" {
			return false
		}
	}
	for _, child := range children {
		name := child.Name()
		if child.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if !child.Type().IsRegular() {
			return false
		}
		used, err := profile.MatchFile(folder, name)
		if err != nil {
			return false
		}
		if !used {
			continue
		}
		pin, ok := known[name]
		if !ok {
			return false
		}
		f, err := os.Open(filepath.Join(folder, name))
		if err != nil {
			return false
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		if readErr != nil || closeErr != nil || int64(len(raw)) != pin.size ||
			fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.hash {
			return false
		}
		delete(known, name)
	}
	return len(known) == 0
}

func liveLogicalHolderDecl(p *Package, holder *liveFileOrTeePlan) *ast.TypeSpec {
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			gen, _ := decl.(*ast.GenDecl)
			if gen == nil || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				t, _ := spec.(*ast.TypeSpec)
				if t != nil && p.Info.Defs[t.Name] == holder.owner.Obj() {
					return t
				}
			}
		}
	}
	return nil
}

// The original non-JSON factory is not removed. Retain its same-holder
// input projection and its direct getContents(nil,nil) form. This does
// not grant import or runtime admission to the other decoder itself.
func logicalInputAdditionalReaders(p *Package, in *logicalDecoderReaderInputs,
	cursor *liveInputCursorPlan) (map[ast.Expr]bool, map[*ast.CallExpr]bool) {
	info := p.Info
	view := make(map[ast.Expr]bool)
	holders := make(map[*types.Var]bool)
	contents := map[*ast.CallExpr]bool{in.pull.contents: true}
	for f, create := range in.additionalHolders {
		decl := logicalDecl(p, f)
		if decl == nil || decl.Body == nil || len(decl.Body.List) != 3 {
			return nil, nil
		}
		local, holderCall := logicalInitCall(info, decl.Body.List[0])
		_, decoder := logicalInitCall(info, decl.Body.List[1])
		last, _ := decl.Body.List[2].(*ast.ReturnStmt)
		if local == nil || holderCall != create || !logicalPtr(local.Type(), in.holder.owner) ||
			decoder == nil || decoder.Ellipsis.IsValid() || len(decoder.Args) != 1 ||
			logicalID(info, decoder.Args[0], false) != local || last == nil || len(last.Results) != 1 {
			return nil, nil
		}
		// The real callee's parameter is canonical io.Reader, not an
		// erasure chosen by spelling or a handler for unknown callbacks.
		t := info.TypeOf(decoder.Fun)
		if t == nil {
			return nil, nil
		}
		sig, _ := types.Unalias(t).(*types.Signature)
		if sig == nil || sig.Variadic() || sig.Params().Len() != 1 ||
			logicalNominal(sig.Params().At(0).Type(), "io", "Reader") == nil {
			return nil, nil
		}
		_, rec := logicalAddrRecord(last.Results[0])
		if rec == nil {
			return nil, nil
		}
		var field *types.Var
		for _, part := range rec.Elts {
			kv, _ := part.(*ast.KeyValueExpr)
			if kv == nil || logicalID(info, kv.Value, false) != local {
				continue
			}
			which, _ := logicalID(info, kv.Key, false).(*types.Var)
			if field != nil || which == nil || which.Pkg() != p.Type || !which.IsField() ||
				which.Exported() || !logicalPtr(which.Type(), in.holder.owner) {
				return nil, nil
			}
			field = which
		}
		if field == nil || holders[field] {
			return nil, nil
		}
		holders[field], view[decoder.Args[0]] = true, true
	}
	first, _ := ast.Unparen(in.pull.contents.Fun).(*ast.SelectorExpr)
	if first == nil {
		return nil, nil
	}
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			s, _ := n.(*ast.SelectorExpr)
			if s == nil || info.Uses[s.Sel] != cursor.method || s == first {
				continue
			}
			m := info.Selections[s]
			carrier, f := logicalSelector(info, s.X, types.FieldVal, nil)
			if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 ||
				!logicalPtr(m.Recv(), in.holder.owner) || carrier == nil || !holders[liveLogicalFieldVar(f)] {
				return nil, nil
			}
			pos := fixtureOuter(s, parents)
			call, _ := parents[pos].(*ast.CallExpr)
			if call == nil || call.Fun != pos || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
				logicalID(info, call.Args[0], false) != types.Universe.Lookup("nil") ||
				logicalID(info, call.Args[1], false) != types.Universe.Lookup("nil") {
				return nil, nil
			}
			contents[call] = true
		}
	}
	return view, contents
}

func liveLogicalFieldVar(s *types.Selection) *types.Var {
	if s == nil {
		return nil
	}
	f, _ := s.Obj().(*types.Var)
	return f
}

func (r *liveLogicalInputRuntime) holderType(t types.Type) bool {
	return r != nil && logicalPtr(t, r.holder.owner)
}

// Only this actual constructor's typed signature and body can use the
// File-or-Tee runtime. Evaluating a different concrete Reader does not
// grant an OS file handle.
func (r *liveLogicalInputRuntime) renderHolderFactory(e Emitter, f *ast.FuncDecl) string {
	if r == nil || e.p != r.pkg || f != r.factory || !e.production() || e.genericName != "" {
		return ""
	}
	fn, _ := e.p.Info.Defs[f.Name].(*types.Func)
	if fn == nil || fn != r.field.readerCtor {
		return ""
	}
	argument := e.object(r.holder.receiver, r.holder.receiver.Name())
	name := e.c.readableName(fn, fn.Name())
	return "pub(crate) fn " + name + "(" + argument + ": crate::go_io::Reader) -> " +
		liveLogicalInputRustType + " { " + liveLogicalInputRustType +
		"::from_reader(" + argument + ") }\n"
}

func (r *liveLogicalInputRuntime) readerView(e Emitter, x ast.Expr, want types.Type) string {
	if r == nil || e.p != r.pkg || !e.production() || e.genericName != "" ||
		!r.holderType(e.p.Info.TypeOf(x)) || logicalNominal(want, "io", "Reader") == nil {
		return ""
	}
	parameter, _ := logicalID(e.p.Info, x, false).(*types.Var)
	if parameter == nil {
		return ""
	}
	for _, row := range r.field.producers {
		if row.reader == parameter && row.newDecoder.Args[0] == x {
			return "(" + e.object(parameter, parameter.Name()) + ").as_reader()"
		}
	}
	if r.extraReader[x] {
		return "(" + e.object(parameter, parameter.Name()) + ").as_reader()"
	}
	return ""
}


func (e Emitter) liveLogicalFrontend() *liveLogicalInputRuntime {
	if e.c == nil || e.c.liveLogicalInput == nil || e.c.liveLogicalInput.pkg != e.p ||
		!e.production() || e.genericName != "" {
		return nil
	}
	return e.c.liveLogicalInput
}

// Only the application's atomic startup coordinator calls this after
// completing checked imports, borrowed I/O and the ordinary tagged data
// ABI. Preparation has already closed every modified source site.
func (c *Compiler) commitLiveLogicalInput(ready *liveLogicalInputRuntime) {
	c.liveLogicalInput = ready
	c.usesReaderIO, c.usesWriterIO, c.usesSlice, c.usesPtr = true, true, true, true
	c.usesByteBuffer, c.usesByteBufferViews, c.usesInitialByteBufferGrow = true, true, true
	c.usesLiveBufferTee, c.usesByteBufferLen = true, true
	if ready.stringJSON != nil {
		c.usesStringReader, c.usesMap = true, true
	}
	c.bufferMutation |= bufferReset
	if c.nativeStatefulTypes == nil {
		c.nativeStatefulTypes = make(map[*ast.TypeSpec]bool)
	}
	c.nativeStatefulTypes[ready.holderTypeDecl] = true
	if c.jsonV1PullFields == nil {
		c.jsonV1PullFields = make(map[*types.Var]bool)
	}
	c.jsonV1PullFields[ready.field.field] = true
	if c.jsonV1PullVars == nil {
		c.jsonV1PullVars = make(map[*types.Var]bool)
	}
	for a := range ready.localPulls {
		v, _ := logicalID(ready.pkg.Info, a.Lhs[0], true).(*types.Var)
		c.jsonV1PullVars[v] = true
	}
}

func (e Emitter) liveLogicalValueType(t types.Type) string {
	if q := e.nativeStringJSONFrontend(); q != nil && t != nil && types.Identical(t, q.decoder.Type()) {
		return liveLogicalDecoderRustType
	}
	r := e.liveLogicalFrontend()
	if r == nil {
		return ""
	}
	if t == nil {
		return ""
	}
	if r.holderType(t) {
		return liveLogicalInputRustType
	}
	for _, dec := range r.field.producers {
		if types.Identical(t, dec.decoder.Type()) {
			return liveLogicalDecoderRustType
		}
	}
	if liveFileStockPtr(t, "encoding/json", "SyntaxError") {
		return "Option<crate::go_json_v1_stream::SyntaxError>"
	}
	return ""
}


func (e Emitter) liveLogicalLineField(f *ast.Field) bool {
	if r := e.liveLogicalFrontend(); r != nil && len(f.Names) == 1 {
		return e.p.Info.Defs[f.Names[0]] == r.line.field
	}
	return false
}

func (e Emitter) liveLogicalLineOnLiteral(n *ast.CompositeLit) *types.Var {
	if r := e.liveLogicalFrontend(); r != nil {
		for _, q := range r.field.producers {
			if q.record == n {
				return r.line.field
			}
		}
	}
	return nil
}

func (e Emitter) liveLogicalInputBind(n *ast.AssignStmt) string {
	if code := e.emitNativeStringJSONBind(n); code != "" {
		return code
	}
	r := e.liveLogicalFrontend()
	if r == nil {
		return ""
	}
	if q := r.localPulls[n]; q != nil {
		v, _ := logicalID(e.p.Info, n.Lhs[0], true).(*types.Var)
		dec := e.object(q.decoder, q.decoder.Name())
		closure := r.producer.closure(q.closure, "("+dec+").clone()", q.decoder)
		if v == nil || closure == "" {
			e.reject(n, "checked live JSON pull lost its exact local assignment")
		}
		return "let " + e.object(v, v.Name()) + " = " + closure + ";\n"
	}
	if n == r.line.add {
		s := ast.Unparen(n.Lhs[0]).(*ast.SelectorExpr)
		slot := renderLogicalDecoderLineSlot(e.eval(s.X, nil), name(r.line.field.Name()))
		return renderLogicalDecoderLineAdd(slot, e.eval(n.Rhs[0], nil)) + "\n"
	}
	if n == r.offsetUpdate {
		// Neither the Option carrier nor the source file owns a copied
		// offset: this projection acts on the original syntax object.
		s := ast.Unparen(n.Lhs[0]).(*ast.SelectorExpr)
		slot := "(" + e.eval(s.X, nil) + ").as_ref().expect(\"checked JSON SyntaxError\").offset_slot()"
		return "{ let _g_offset = " + slot + "; let _g_delta = " + e.eval(n.Rhs[0], nil) +
			"; _g_offset.with_mut(|v| *v = (*v).wrapping_sub(_g_delta)); }\n"
	}
	return ""
}

func (e Emitter) liveLogicalInputExpr(x ast.Expr, want types.Type) string {
	if code := e.emitNativeStringJSONValue(x); code != "" {
		return code
	}
	r := e.liveLogicalFrontend()
	if r == nil {
		return ""
	}
	if view := r.readerView(e, x, want); view != "" {
		return view
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.TypeAssertExpr:
		if r.jsonBindings.syntax[n] {
			return "crate::go_error::as_json_v1_syntax(&(" + e.eval(n.X, nil) + "))"
		}
	case *ast.UnaryExpr:
		if ready := r.cliJSONParseError; ready != nil {
			if code := ready.renderPayload(e, n); code != "" {
				return code
			}
		}
		switch n {
		case r.line.address:
			s := ast.Unparen(n.X).(*ast.SelectorExpr)
			return renderLogicalDecoderLineSlot(e.eval(s.X, nil), name(r.line.field.Name()))
		case r.line.offsetAddr:
			s := ast.Unparen(n.X).(*ast.SelectorExpr)
			return "(" + e.eval(s.X, nil) + ").as_ref().expect(\"checked JSON SyntaxError\").offset_slot()"
		}
	case *ast.SelectorExpr:
		if r.jsonBindings.offsets[n] {
			return "(" + e.eval(n.X, nil) + ").as_ref().expect(\"checked JSON SyntaxError\").offset()"
		}
		if q := r.boundPulls[n]; q != nil {
			host := e.eval(n.X, nil)
			rt := e.receiverType(r.field.stream.receiver, n)
			sym := rt + "::" + name(q.relayMethod.Name())
			recv := q.relayMethod.Type().(*types.Signature).Recv().Type()
			if flat := e.flatReceiver(recv); flat != nil {
				sym = "crate::" + packageName(flat.Obj().Pkg().Path()) + "::" + flatMethodName(flat, q.relayMethod.Name())
			}
			return "{ let _g_json_stream = " + host + "; " + jsonV1AnyErrorPullRust +
				"::from_live_logical_method(move || " + sym + "(_g_json_stream.clone())) }"
		}
		if n == r.line.currentRead {
			return renderLogicalDecoderLineRead(renderLogicalDecoderLineSlot(e.eval(n.X, nil), name(r.line.field.Name())))
		}
		if n == r.field.bufferView {
			return "(" + e.eval(n.X, nil) + ").captured_buffer()"
		}
	case *ast.CallExpr:
		if q := r.producer.fresh[n]; q != nil {
			source := e.eval(n.Args[0], types.NewPointer(r.holder.owner))
			return r.producer.constructor(n, "("+source+").as_reader()", q.reader)
		}
		if q := r.producer.mode[n]; q != nil {
			return r.producer.useNumber(n, e.object(q.decoder, q.decoder.Name()), q.decoder)
		}
		if r.producer.more[n] || r.producer.token[n] {
			s := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			return r.producer.streamCall(n, e.eval(s.X, nil), r.field.stream.decoder)
		}
		if r.contentsCalls[n] {
			s := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			rcv := e.eval(s.X, nil)
			offset := e.eval(n.Args[0], types.NewPointer(types.Typ[types.Int64]))
			line := e.eval(n.Args[1], types.NewPointer(types.Typ[types.Int]))
			return "(" + rcv + ").contents(" + offset + ", " + line + ")"
		}
	}
	return ""
}

// Build the real provider alongside the ordinary Go I/O runtime. Existing
// record, numbered literal, and stdin-only output remain independently
// selected and retain their previous bytes.
func (r *liveLogicalInputRuntime) ioRuntime() []byte {
	return []byte(liveLogicalInputHolderRuntime + liveInputCursorRestoreRuntime + liveInputBoundedCopyRuntime)
}

func (r *liveLogicalInputRuntime) jsonRuntime() []byte {
	base := append(append([]byte(nil), jsonV1RecordRuntime...), jsonV1NumberedRuntime...)
	// The holder itself is not a File. The existing incremental window
	// receives its exact Reader path and may not bypass a live Tee.
	window := makeJSONV1TokenWindow(jsonV1LiveInputWindow, false)
	base = append(base, extendLiveLogicalDecoderWindow(window)...)
	base = append(base, jsonV1NumberedOwnedPullRuntime...)
	base = append(base, liveLogicalCapturedMethodRuntime...)
	if r.stringJSON != nil {
		base = append(base, nativeStringJSONRuntime...)
	}
	return base
}

const liveLogicalCapturedMethodRuntime = `
impl AnyErrorPull {
    pub(crate) fn from_live_logical_method(
        method: impl Fn() -> (crate::go_closed_any::ScalarAny, GError) + 'static
    ) -> Self {
        Self(Some(std::rc::Rc::new(method)))
    }
}
`

const liveLogicalInputHolderRuntime = `
use crate::go_live_input_file::LiveInputFile;

struct InputHolderState {
    reader: Reader,
    file: Option<LiveInputFile>,
    captured: BytesBuffer,
}

#[derive(Clone, Default)]
pub(crate) struct InputHolder(Option<Rc<InputHolderState>>);

impl std::fmt::Debug for InputHolder {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("InputHolder").field("present", &self.0.is_some()).finish()
    }
}

impl InputHolder {
    pub(crate) fn from_reader(reader: Reader) -> Self {
        if let Some(file) = reader.checked_os_file() {
            if file.seek(0, 1).is_ok() {
                return Self(Some(Rc::new(InputHolderState {
                    reader, file: Some(file), captured: BytesBuffer::default(),
                })));
            }
        }
        let captured = BytesBuffer::new();
        Self(Some(Rc::new(InputHolderState {
            reader: tee_to_live_buffer(reader, captured.clone()), file: None, captured,
        })))
    }

    fn owner(&self) -> &InputHolderState {
        self.0.as_deref().expect("nil proved Go input holder")
    }

    pub(crate) fn as_reader(&self) -> Reader {
        let holder = self.clone();
        Reader::from_fn(move |window| holder.owner().reader.read(window))
    }

    fn file(&self) -> Option<LiveInputFile> {
        self.owner().file.clone()
    }

    pub(crate) fn captured_buffer(&self) -> BytesBuffer {
        self.owner().captured.clone()
    }

    pub(crate) fn contents(&self, offset: Ptr<i64>, line: Ptr<i64>) -> Str {
        let captured = self.captured_buffer();
        if !captured.is_nil() {
            return captured.string();
        }

        // Deliberately keep this guard alive across the original read
        // and final String observation; a cloned handle is not a new fd.
        let _restore = self.rewind_original_file_for_contents();
        let file = self.file().expect("checked File contents branch");
        let buffer = BytesBuffer::new();
        let numbered = !offset.is_nil();
        const CHUNK: i64 = 16 * 1024;
        if numbered && offset.with(|value| *value > CHUNK) {
            buffer.grow_initial(CHUNK);
            while offset.with(|value| *value > CHUNK) {
                let (n, status) = buffer.read_bounded_live_file(&file, CHUNK);
                offset.with_mut(|value| *value = (*value).wrapping_sub(n));
                let counted = buffer.bytes().with_values(|bytes| {
                    bytes.iter().filter(|&&b| b == b'\n').count() as i64
                });
                line.with_mut(|value| *value = (*value).wrapping_add(counted));
                buffer.reset();
                if status.is_some() || n == 0 {
                    break;
                }
            }
        }
        if numbered {
            let _ = buffer.read_bounded_live_file(&file, CHUNK * 2);
        } else {
            let _ = buffer.read_unbounded_live_file(&file);
        }
        buffer.string()
    }
}
`
