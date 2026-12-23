package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// One opaque-stdlib external unit may specialize a private ReadWriter
// helper to the single live zero *bytes.Buffer that its retained caller
// passes in. Go types remain unchanged; the emitter consumes only the
// recorded expression and statement identities.
type stockExternalReadWriterPlan struct {
	pkg       *Package
	owner     *types.Package
	unit      *ast.FuncDecl
	helper    *ast.FuncDecl
	call      *ast.CallExpr
	formal    *types.Var
	concrete  types.Type
	dead      *ast.IfStmt
	readSites map[*ast.CallExpr]*types.Func
	writes    map[*ast.CallExpr]bool
	sentinels map[*ast.Ident]*types.Var
	inputs    map[string][]byte
	copyUnit  *stockCopyUnit
	sectionOuter *stockSectionOuterUnit
	sectionSeek *stockExternalSectionSeekUnit
	sectionSize *stockExternalSectionSizeUnit
	bufioConstruction *stockBufioConstructionUnit
	readDataError *stockReadDataErrorOwner
}

func exactStockDotOwner(p *Package, file *ast.File, want *types.Package) *ast.ImportSpec {
	var found *ast.ImportSpec
	for _, im := range file.Imports {
		if im.Name == nil || im.Name.Name != "." {
			continue
		}
		binding, ok := p.Info.Defs[im.Name].(*types.PkgName)
		if !ok || binding.Pkg() != p.Type || binding.Imported() != want ||
			binding.Name() != "." || im.Path.Value != "\"io\"" || found != nil {
			return nil
		}
		found = im
	}
	return found
}

func planStockExternalReadWriter(p *Package, ioPkg, bytesPkg *types.Package, unit *ast.FuncDecl, file *ast.File) (*stockExternalReadWriterPlan, error) {
	failed := func(detail string) (*stockExternalReadWriterPlan, error) {
		return nil, fmt.Errorf("closed stock ReadWriter unit: %s", detail)
	}
	if ioPkg == nil || bytesPkg == nil || ioPkg.Path() != "io" || bytesPkg.Path() != "bytes" ||
		exactStockDotOwner(p, file, ioPkg) == nil || unit.Recv != nil || unit.Body == nil || (len(unit.Body.List) != 2 && len(unit.Body.List) != 3) {
		return failed("requires the checked stock dot binding and the bounded original unit shape")
	}
	buffer, bOK := bytesPkg.Scope().Lookup("Buffer").(*types.TypeName)
	_, rOK := ioPkg.Scope().Lookup("Reader").(*types.TypeName)
	writer, wOK := ioPkg.Scope().Lookup("Writer").(*types.TypeName)
	readWriter, rwOK := ioPkg.Scope().Lookup("ReadWriter").(*types.TypeName)
	readAtLeast, readOK := ioPkg.Scope().Lookup("ReadAtLeast").(*types.Func)
	root, rootOK := p.Info.Defs[unit.Name].(*types.Func)
	if !bOK || !rOK || !wOK || !rwOK || !readOK || !rootOK {
		return failed("missing exact typed stock source objects")
	}
	want := types.NewPointer(buffer.Type())
	rw, ok := readWriter.Type().Underlying().(*types.Interface)
	if !ok || !types.Implements(want, rw) {
		return failed("the live concrete buffer does not implement the original interface")
	}
	rootSig := root.Type().(*types.Signature)
	if rootSig.Params().Len() != 1 || !standardTestT(rootSig.Params().At(0).Type()) || rootSig.Results().Len() != 0 {
		return failed("the requested original is not an ordinary testing.T unit")
	}
	binding, ok := unit.Body.List[0].(*ast.DeclStmt)
	if !ok {
		return failed("expected a private zero buffer declaration")
	}
	decl, ok := binding.Decl.(*ast.GenDecl)
	if !ok || decl.Tok != token.VAR || len(decl.Specs) != 1 {
		return failed("expected a single bounded buffer declaration")
	}
	init, ok := decl.Specs[0].(*ast.ValueSpec)
	if !ok || len(init.Names) != 1 || len(init.Values) != 0 {
		return failed("the buffer zero value must be addressable and unshared")
	}
	buf, ok := p.Info.Defs[init.Names[0]].(*types.Var)
	augmented := len(unit.Body.List) == 3
	if !ok || !augmented && buf.Type() != buffer.Type() {
		return failed("expected the exact zero-valued stock bytes.Buffer")
	}
	stmt, ok := unit.Body.List[len(unit.Body.List)-1].(*ast.ExprStmt)
	if !ok {
		return failed("expected the original direct support call")
	}
	call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		stockReadWriterIdent(p, call.Args[0]) != rootSig.Params().At(0) {
		return failed("expected a direct call with the current test handle")
	}
	addr, ok := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND || stockReadWriterIdent(p, addr.X) != buf ||
		!augmented && !types.Identical(p.Info.TypeOf(addr), want) {
		return failed("expected the address of the one original local buffer")
	}
	var readDataError *stockReadDataErrorOwner
	if augmented {
		readDataError = stockReadDataOwner(p, file, buffer, ioPkg, unit, binding, buf, addr)
		if readDataError == nil {
			return failed("unproved concrete data/error Buffer methods or error initializer")
		}
		want = readDataError.pointer
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return failed("expected a direct private helper")
	}
	target, ok := p.Info.Uses[id].(*types.Func)
	if !ok || target.Pkg() != p.Type || target.Exported() {
		return failed("expected a private same-package helper")
	}
	sig := target.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 2 || sig.Results().Len() != 0 ||
		!types.Identical(sig.Params().At(0).Type(), rootSig.Params().At(0).Type()) ||
		sig.Params().At(1).Type() != readWriter.Type() {
		return failed("expected an exact testing.T and stock ReadWriter helper")
	}
	var helper *ast.FuncDecl
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && p.Info.Defs[f.Name] == target {
			helper = f
		}
	}
	if helper == nil || helper.Body == nil {
		return failed("could not find the original helper in its own source file")
	}

	plan := &stockExternalReadWriterPlan{
		pkg: p, owner: ioPkg, unit: unit, helper: helper, call: call, formal: sig.Params().At(1),
	concrete: want, readDataError: readDataError,
		readSites: map[*ast.CallExpr]*types.Func{},
		writes: map[*ast.CallExpr]bool{}, sentinels: map[*ast.Ident]*types.Var{},
	}
	if readDataError != nil && readDataError.initEOF != nil {
		plan.sentinels[readDataError.initEOF] = ioPkg.Scope().Lookup("EOF").(*types.Var)
	}
	uses := map[*ast.Ident]bool{}
	valid := true
	method := types.NewMethodSet(writer.Type()).Lookup(nil, "Write")
	if method == nil {
		return failed("missing the canonical stock Writer method")
	}
	ast.Inspect(helper.Body, func(n ast.Node) bool {
		if !valid || n == nil {
			return valid
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.RangeStmt, *ast.ForStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt,
			*ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt:
			valid = false
		case *ast.IfStmt:
			if x.Init == nil {
				return true
			}
			if readDataError != nil {
				if readDataError.branch == nil {
					readDataError.branch = readDataError.typeArm(ioPkg, x, plan.formal)
					if arm := readDataError.branch; arm != nil {
						plan.sentinels[arm.eof] = ioPkg.Scope().Lookup("EOF").(*types.Var)
						return false // proof covers every source operand; the true arm stays retained
					}
				}
				valid = false
				return false
			}
			if plan.dead == nil && stockReadWriterNonmatch(p, x, plan.formal, want) {
				// The comma-ok is false and the left operand of && is
				// exactly that bool. Neither the right operand nor the
				// arm runs; there is no else or operand effect.
				plan.dead = x
				return false
			}
			valid = false
		case *ast.TypeAssertExpr:
			valid = false
		case *ast.CallExpr:
			switch fn := ast.Unparen(x.Fun).(type) {
			case *ast.Ident:
				object := p.Info.Uses[fn]
				if object == readAtLeast {
					if len(x.Args) != 3 || x.Ellipsis.IsValid() || stockReadWriterIdent(p, x.Args[0]) != plan.formal ||
						!stockReadWriterLocalBytes(p, x.Args[1]) || p.Info.Types[x.Args[2]].Value == nil {
						valid = false
						break
					}
					arg := ast.Unparen(x.Args[0]).(*ast.Ident)
					uses[arg], plan.readSites[x] = true, readAtLeast
				} else if object != types.Universe.Lookup("make") && !p.Info.Types[x.Fun].IsType() {
					valid = false
				}
			case *ast.SelectorExpr:
				member := p.Info.Selections[fn]
				receiver := stockReadWriterIdent(p, fn.X)
				if member == nil || member.Kind() != types.MethodVal || x.Ellipsis.IsValid() {
					valid = false
					break
				}
				if receiver == plan.formal && member.Obj() == method.Obj() && len(x.Args) == 1 {
					uses[ast.Unparen(fn.X).(*ast.Ident)], plan.writes[x] = true, true
				} else if receiver != sig.Params().At(0) ||
					(fn.Sel.Name != "Error" && fn.Sel.Name != "Errorf") || !standardTestT(member.Recv()) {
					valid = false
				}
			default:
				if !p.Info.Types[x.Fun].IsType() {
					valid = false
				}
			}
		case *ast.Ident:
			if p.Info.Uses[x] == plan.formal && !uses[x] {
				valid = false
			}
			if v, ok := p.Info.Uses[x].(*types.Var); ok && v.Pkg() == ioPkg {
				switch v.Name() {
				case "EOF", "ErrShortBuffer", "ErrUnexpectedEOF":
					if v == ioPkg.Scope().Lookup(v.Name()) && goError(v.Type()) {
						plan.sentinels[x] = v
					} else {
						valid = false
					}
				default:
					valid = false
				}
			}
		}
		return valid
	})
	closedAssertion := plan.dead != nil || readDataError != nil && readDataError.branch != nil
	if !valid || !closedAssertion || len(plan.readSites) == 0 || len(plan.writes) == 0 {
		return failed("helper has an unowned interface use, effect, or unproved dynamic branch")
	}
	return plan, nil
}

func stockReadWriterIdent(p *Package, x ast.Expr) types.Object {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		return p.Info.ObjectOf(id)
	}
	return nil
}

func stockReadWriterNonmatch(p *Package, s *ast.IfStmt, formal *types.Var, concrete types.Type) bool {
	start, ok := s.Init.(*ast.AssignStmt)
	if !ok || start.Tok != token.DEFINE || len(start.Lhs) != 2 || len(start.Rhs) != 1 || s.Else != nil {
		return false
	}
	assertion, ok := ast.Unparen(start.Rhs[0]).(*ast.TypeAssertExpr)
	if !ok || assertion.Type == nil || stockReadWriterIdent(p, assertion.X) != formal {
		return false
	}
	target := p.Info.TypeOf(assertion.Type)
	if _, ok := target.(*types.Pointer); !ok || types.Identical(target, concrete) {
		return false
	}
	cond, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
	indicator := stockReadWriterIdent(p, start.Lhs[1])
	// Directly read the boolean from the just evaluated comma-ok; the
	// assertion operand is a plain local identity, not a call or load.
	return ok && cond.Op == token.LAND && indicator != nil &&
		indicator.Type() == types.Typ[types.Bool] && stockReadWriterIdent(p, cond.X) == indicator
}

func stockReadWriterLocalBytes(p *Package, x ast.Expr) bool {
	v, ok := stockReadWriterIdent(p, x).(*types.Var)
	return ok && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() && goBytes(v.Type())
}

func (e Emitter) stockExternalUnitReadObject(n *ast.CallExpr) *types.Func {
	if scope := e.c.stockExternalUnit; scope != nil && scope.pkg == e.p {
		return scope.readSites[n]
	}
	return nil
}

func (e Emitter) stockExternalUnitIOCall(n *ast.CallExpr) (string, bool) {
	scope := e.c.stockExternalUnit
	if scope == nil || scope.pkg != e.p {
		return "", false
	}
	if q := scope.sectionSize; q != nil {
		if code := e.emitStockExternalSectionSize(q, n); code != "" {
			return code, true
		}
	}
	if scope.copyUnit != nil {
		return e.stockExternalCopyCall(n, scope.copyUnit)
	}
	if out := e.emitStockSectionSeek(scope.sectionSeek, n); out != "" {
		return out, true
	}
	if out := e.emitStockSectionRead(n); out != "" {
		return out, true
	}
	if fn := scope.readSites[n]; fn != nil {
		if !e.exactReadAtLeast(n, fn) {
			e.reject(n, "the certified native ReadAtLeast call lost its stock identity")
		}
		e.markStreamIO(byteBuffer)
		e.c.usesReaderIO, e.c.usesReadAtLeast = true, true
		sig := fn.Type().(*types.Signature)
		reader := e.object(scope.formal, scope.formal.Name()) + ".as_reader()"
		if q := scope.readDataError; q != nil {
			reader = q.nativeReader(e, scope.formal)
		}
		return "crate::go_io::read_at_least(" + reader +
			", " + e.eval(n.Args[1], sig.Params().At(1).Type()) + ", " +
			e.eval(n.Args[2], sig.Params().At(2).Type()) + ")", true
	}
	if scope.writes[n] {
		e.markStreamIO(byteBuffer)
		e.c.usesReaderIO, e.c.usesWriterIO = true, true
		writer := e.object(scope.formal, scope.formal.Name())
		if q := scope.readDataError; q != nil {
			writer = q.bufferValue(e, scope.formal)
		}
		return writer + ".as_writer().write(" +
			e.eval(n.Args[0], types.NewSlice(types.Typ[types.Uint8])) + ")", true
	}
	return "", false
}

func (e Emitter) stockExternalUnitSentinel(x ast.Expr) string {
	if code := e.stockExternalBufioPeekSentinel(x); code != "" {
		return code
	}
	if code := e.stockExternalBufioSentinel(x); code != "" {
		return code
	}
	if s := e.c.stockExternalUnit; s != nil && s.pkg == e.p {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v := s.sentinels[id]; v != nil {
				if s.copyUnit != nil && s.copyUnit.invalidCount != nil && v == s.owner.Scope().Lookup("ErrInvalidWrite") {
					if e.p.Info.Uses[id] != v || !e.test || e.genericName != "" {
						e.reject(x, "stock invalid-write error lost its exact test binding")
					}
					return "crate::go_io::stock_external_copy_invalid_write()"
				}
				return e.ioSentinelValue(x, v)
			}
		}
	}
	return ""
}
