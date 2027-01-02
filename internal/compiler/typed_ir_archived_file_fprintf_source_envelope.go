package compiler

// Prospective non-granting archived File/Fprintf source envelope. This
// never installs a provider or modifies planner/stock/startup state.
// Existing checked carrier/operation and actual local consumer proofs
// remain independent. Only scalar, effect-free selected donor functions
// are admitted by this first composition boundary.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/scanner"
	"go/token"
	"go/types"
	"reflect"
	"slices"
)

type typedIRArchivedFileFprintfEnvelope struct {
	self             *typedIRArchivedFileFprintfEnvelope
	o                *typedIRInheritedFileSourceReceipt
	archive          *typedIROrdinaryArchivedSource
	p                *IRProgram
	b                *typedIRInstanceBindings
	entry            IRPackageID
	entrySource      *Package
	fmtPackage       *types.Package
	sources          []typedIRArchivedFileFprintfSourceOwner
	donors           []typedIRArchivedFileFprintfDonor
	bodies           []typedIRInterfaceInventoryBody
	order            []string
	sourceOrder      []IRPackageID
	iterRank, osRank int
	iterDue          []IRPackageID
}
type typedIRArchivedFileFprintfSourceOwner struct {
	id                        IRPackageID
	source                    *Package
	files                     []IRFileID
	imports                   []*types.Package
	modulePath, moduleVersion string
}
type typedIRArchivedFileFprintfDonor struct {
	owner  *Package
	file   *ast.File
	decl   *ast.FuncDecl
	origin *types.Func
	params []*types.Var
}

func typedIRArchivedFileFprintfInt(t types.Type) bool {
	return t != nil && types.Identical(types.Default(t), types.Typ[types.Int])
}

// Rejoin exact token spelling to the actual immutable physical AST file.
// The source snapshot proves bytes, but not a mutable copied AST role.
func typedIRArchivedFileFprintfRawToken(p *IRProgram, file *ast.File, pos token.Pos, spelling string) bool {
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || file == nil || !pos.IsValid() || spelling == "" {
		return false
	}
	id := p.fileIDs[file]
	if id == 0 || int(id) >= len(p.Files) || p.Files[id].AST != file {
		return false
	}
	tf := p.Compiler.fs.File(file.Pos())
	if tf == nil || p.Compiler.fs.File(pos) != tf {
		return false
	}
	start := tf.Offset(pos)
	raw := p.Files[id].Source
	if start < 0 || start >= len(raw) || len(raw) > 64<<10 {
		return false
	}
	// Independently scan the original whole file from its start.
	// Prefix matching or scanning from the copied position cannot prove
	// the actual lexical token boundary (e.g. 0 versus original 02).
	var scan scanner.Scanner
	fs := token.NewFileSet()
	fresh := fs.AddFile("owned-source-token", 1, len(raw))
	bad := false
	scan.Init(fresh, raw, func(token.Position, string) { bad = true }, scanner.ScanComments)
	for {
		pos, tok, lit := scan.Scan()
		if bad || tok == token.EOF {
			return false
		}
		off := fresh.Offset(pos)
		if off > start {
			return false
		}
		if off != start {
			continue
		}
		if lit == "" {
			lit = tok.String()
		}
		return lit == spelling
	}
}

func typedIRArchivedFileFprintfCallee(p *IRProgram, src *Package, file *ast.File, fun ast.Expr) *types.Func {
	if src == nil || src.Type == nil || src.Info == nil || file == nil {
		return nil
	}
	switch x := ast.Unparen(fun).(type) {
	case *ast.Ident:
		f, _ := src.Info.Uses[x].(*types.Func)
		if f == nil || f.Pkg() != src.Type || !typedIRArchivedFileFprintfRawToken(p, file, x.Pos(), x.Name) || !typedIRPrivatePointerLocalLexical(src, x, f) {
			return nil
		}
		return f
	case *ast.SelectorExpr:
		id, _ := ast.Unparen(x.X).(*ast.Ident)
		if id == nil || src.Info.Selections[x] != nil || !typedIRArchivedFileFprintfRawToken(p, file, id.Pos(), id.Name) || !typedIRArchivedFileFprintfRawToken(p, file, x.Sel.Pos(), x.Sel.Name) {
			return nil
		}
		pn, _ := src.Info.Uses[id].(*types.PkgName)
		f, _ := src.Info.Uses[x.Sel].(*types.Func)
		if pn == nil || f == nil || pn.Pkg() != src.Type || pn.Imported() != f.Pkg() ||
			!typedIRPrivatePointerLocalLexical(src, id, pn) || !typedIRProcessExitDirectImport(src, f.Pkg()) ||
			x.Sel.Name != f.Name() || !f.Exported() {
			return nil
		}
		n := 0
		for _, im := range file.Imports {
			if src.Info.PkgNameOf(im) == pn {
				n++
			}
		}
		if n != 1 {
			return nil
		}
		return f
	}
	return nil
}

// A deliberately small scalar donor grammar: one return, checked builtin
// int parameters/result, no globals, closures, effects, interfaces or
// opaque calls. The generic compiler still owns all execution.
func typedIRArchivedFileFprintfDonorExpr(p *IRProgram, d typedIRArchivedFileFprintfDonor, e ast.Expr,
	known map[*types.Func]typedIRArchivedFileFprintfDonor, depth int, budget *int) bool {
	if depth > 64 || *budget <= 0 || e == nil {
		return false
	}
	*budget = *budget - 1
	e = ast.Unparen(e)
	tv, checked := d.owner.Info.Types[e]
	if !checked || !typedIRArchivedFileFprintfInt(tv.Type) {
		return false
	}
	if tv.Value != nil {
		if _, ok := e.(*ast.BasicLit); !ok {
			return false
		}
	}
	switch x := e.(type) {
	case *ast.Ident:
		v, _ := d.owner.Info.Uses[x].(*types.Var)
		return v != nil && slices.Contains(d.params, v) && typedIRArchivedFileFprintfRawToken(p, d.file, x.Pos(), x.Name) && typedIRPrivatePointerLocalLexical(d.owner, x, v)
	case *ast.BasicLit:
		parsed := constant.MakeFromLiteral(x.Value, token.INT, 0)
		return tv.Value != nil && tv.Value.Kind() == constant.Int && x.Kind == token.INT && parsed.Kind() == constant.Int && constant.Compare(parsed, token.EQL, tv.Value) && typedIRArchivedFileFprintfRawToken(p, d.file, x.Pos(), x.Value)
	case *ast.UnaryExpr:
		return typedIRArchivedFileFprintfRawToken(p, d.file, x.OpPos, x.Op.String()) && (x.Op == token.ADD || x.Op == token.SUB) &&
			typedIRArchivedFileFprintfDonorExpr(p, d, x.X, known, depth+1, budget)
	case *ast.BinaryExpr:
		return typedIRArchivedFileFprintfRawToken(p, d.file, x.OpPos, x.Op.String()) && (x.Op == token.ADD || x.Op == token.SUB || x.Op == token.MUL) &&
			typedIRArchivedFileFprintfDonorExpr(p, d, x.X, known, depth+1, budget) &&
			typedIRArchivedFileFprintfDonorExpr(p, d, x.Y, known, depth+1, budget)
	case *ast.CallExpr:
		f := typedIRArchivedFileFprintfCallee(p, d.owner, d.file, x.Fun)
		callee, ok := known[f]
		// Cross-package donor calls must follow actual selected import
		// edges; no same-package recursion or internal call family.
		if !ok || f.Origin() != f || callee.owner == d.owner || !typedIRArchivedFileFprintfRawToken(p, d.file, x.Lparen, "(") || !typedIRArchivedFileFprintfRawToken(p, d.file, x.Rparen, ")") || x.Ellipsis.IsValid() || len(x.Args) != len(callee.params) {
			return false
		}
		for _, a := range x.Args {
			if !typedIRArchivedFileFprintfDonorExpr(p, d, a, known, depth+1, budget) {
				return false
			}
		}
		return true
	}
	return false
}

// Exact one-block ordinary lowering of the bounded donor return expression.
// This independent physical inverse rejects copied scalar tokens, same-type
// Places, reordered operands, extra unreachable rows or a looping CFG.
func typedIRArchivedFileFprintfDonorPhysical(p *IRProgram, b *typedIRInstanceBindings, f *IRFunction, d typedIRArchivedFileFprintfDonor, known map[*types.Func]typedIRArchivedFileFprintfDonor) bool {
	if p == nil || b == nil || f == nil || d.decl == nil || d.owner == nil || f.Entry != 1 || len(f.Blocks) != 2 || f.Blocks[1].ID != 1 || len(f.Params) != len(d.params) {
		return false
	}
	block := f.Blocks[1]
	ret, ok := d.decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || block.Term.Kind != IRReturn || block.Term.UseResultSlots || len(block.Term.Targets) != 0 || len(block.Term.Inputs) != 1 || block.Term.Span != p.SpanNode(ret) {
		return false
	}
	cursor := 0
	places := map[IRPlaceID]bool{}
	values := map[IRValueID]bool{}
	intValue := func(id IRValueID, span IRSpan) bool {
		if id == 0 || int(id) >= len(f.Values) {
			return false
		}
		v := f.Values[id]
		return v.ID == id && v.Span == span && v.Type != 0 && int(v.Type) < len(p.Types) && types.Identical(p.Types[v.Type].Go, types.Typ[types.Int])
	}
	plain := func(op IRInstr) bool {
		return op.Callee == 0 && op.Closure == 0 && op.Receiver == IRReceiverNone && op.DeclaringReceiver == 0 && len(op.FieldPath) == 0 &&
			!op.Ellipsis && !op.Spread && op.BoundMask == 0 && len(op.CompositeKeys) == 0 && op.Index == 0 && len(op.SelectCases) == 0 && !op.SelectDefault
	}
	var expr func(ast.Expr, int) (IRValueID, bool)
	expr = func(raw ast.Expr, depth int) (IRValueID, bool) {
		if depth > 64 || raw == nil {
			return 0, false
		}
		e := ast.Unparen(raw)
		span := p.SpanNode(e)
		if span.File != f.File {
			return 0, false
		}
		args := []IRValueID{}
		kind := IRInvalid
		tok := token.ILLEGAL
		var lex *types.Var
		var c constant.Value
		var origin *types.Func
		tv, ok := d.owner.Info.Types[e]
		if !ok || !typedIRArchivedFileFprintfInt(tv.Type) {
			return 0, false
		}
		if tv.Value != nil {
			// Initial donor source grammar permits only actual basic literal
			// constants, not folded nonliteral expressions.
			if _, ok := e.(*ast.BasicLit); !ok {
				return 0, false
			}
			if tv.Value.Kind() != constant.Int {
				return 0, false
			}
			kind = IRConst
			c = tv.Value
		} else {
			switch x := e.(type) {
			case *ast.Ident:
				lex, _ = d.owner.Info.Uses[x].(*types.Var)
				if lex == nil || !typedIRPrivatePointerLocalLexical(d.owner, x, lex) {
					return 0, false
				}
				kind = IRLoad
			case *ast.UnaryExpr:
				v, ok := expr(x.X, depth+1)
				if !ok {
					return 0, false
				}
				kind = IRUnary
				tok = x.Op
				args = append(args, v)
			case *ast.BinaryExpr:
				a, ok := expr(x.X, depth+1)
				if !ok {
					return 0, false
				}
				z, ok := expr(x.Y, depth+1)
				if !ok {
					return 0, false
				}
				kind = IRBinary
				tok = x.Op
				args = append(args, a, z)
			case *ast.CallExpr:
				origin = typedIRArchivedFileFprintfCallee(p, d.owner, d.file, x.Fun)
				if _, ok := known[origin]; !ok || origin == nil {
					return 0, false
				}
				kind = IRCall
				for _, arg := range x.Args {
					v, ok := expr(arg, depth+1)
					if !ok {
						return 0, false
					}
					args = append(args, v)
				}
			default:
				return 0, false
			}
		}
		if cursor >= len(block.Instrs) {
			return 0, false
		}
		op := block.Instrs[cursor]
		cursor++
		if op.Op != kind || op.Token != tok || op.Span != span || !plain(op) || !slices.Equal(op.Inputs, args) ||
			len(op.Results) != 1 || values[op.Results[0]] || !intValue(op.Results[0], span) {
			return 0, false
		}
		id := op.Results[0]
		values[id] = true
		if kind != IRCall && (op.Type != f.Values[id].Type || op.Symbol != 0 || op.Instance != 0) {
			return 0, false
		}
		if kind == IRConst {
			if op.Constant == nil || op.Constant.Kind() != constant.Int || !constant.Compare(c, token.EQL, op.Constant) || len(op.Places) != 0 {
				return 0, false
			}
		} else if op.Constant != nil {
			return 0, false
		}
		if kind == IRLoad {
			j := slices.Index(d.params, lex)
			if j < 0 || len(op.Places) != 1 || op.Places[0] == 0 || int(op.Places[0]) >= len(f.Places) || places[op.Places[0]] {
				return 0, false
			}
			pl := f.Places[op.Places[0]]
			sid := f.Params[j]
			if pl.ID != op.Places[0] || pl.Kind != IRPlaceSymbol || pl.Symbol != sid || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 ||
				pl.Span != span || pl.Type != f.Values[id].Type || sid == 0 || int(sid) >= len(p.Symbols) || b.locals[f.Instance][lex] != sid {
				return 0, false
			}
			sym := p.Symbols[sid]
			if sym.ID != sid || sym.Object != lex || sym.Kind != IRSymbolVar || sym.External || sym.Global || sym.Type != pl.Type || sym.Package != f.Package {
				return 0, false
			}
			places[pl.ID] = true
		} else if len(op.Places) != 0 {
			return 0, false
		}
		if kind == IRCall {
			target := p.Function(op.Symbol)
			inst := b.Graph.Instance(op.Instance)
			other := known[origin]
			if op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) || p.Symbols[op.Symbol].Object != origin || target == nil || target.Decl != other.decl ||
				inst == nil || inst.External || inst.Origin != origin || inst.Decl != other.decl || b.functions[op.Instance] != op.Symbol ||
				op.Type == 0 || int(op.Type) >= len(p.Types) || !types.Identical(p.Types[op.Type].Go, origin.Type()) {
				return 0, false
			}
			call := e.(*ast.CallExpr)
			ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
			if !ok || ref.Kind != typedIRDirectFunction || ref.Origin != origin || ref.Instance != op.Instance {
				return 0, false
			}
		}
		return id, true
	}
	v, ok := expr(ret.Results[0], 0)
	return ok && v == block.Term.Inputs[0] && cursor == len(block.Instrs) && len(places) == len(f.Places)-1 && len(values) == len(f.Values)-1
}

// The first archive composition permits the ordinary command's scalar
// donor entry only through a sampled lexical int local. This is not an
// exported stream/receiver transfer and does not authorize donor effects.
func typedIRArchivedFileFprintfEntrySample(p *IRProgram, b *typedIRInstanceBindings, f *IRFunction, src *Package, call *ast.CallExpr, op IRInstr, at typedIRStaticCallablePosition) bool {
	if p == nil || b == nil || f == nil || f.File == 0 || int(f.File) >= len(p.Files) || src == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != len(op.Inputs) || f.Closure != 0 {
		return false
	}
	ix := typedIRInheritedCarrierIndexFor(f)
	if ix == nil {
		return false
	}
	for j, arg := range call.Args {
		id, _ := ast.Unparen(arg).(*ast.Ident)
		if id == nil || !typedIRArchivedFileFprintfRawToken(p, p.Files[f.File].AST, id.Pos(), id.Name) {
			return false
		}
		obj, _ := src.Info.Uses[id].(*types.Var)
		if obj == nil || !types.Identical(obj.Type(), types.Typ[types.Int]) || !typedIRPrivatePointerLocalLexical(src, id, obj) {
			return false
		}
		v := op.Inputs[j]
		pos, producer, ok := ix.def(v)
		if !ok || !typedIRStaticCallableDominates(f, pos, at) || producer.Op != IRLoad || producer.Span != p.SpanNode(id) || len(producer.Places) != 1 || len(producer.Results) != 1 || producer.Results[0] != v || !typedIRProcessStreamPlainTransfer(producer) ||
			v == 0 || int(v) >= len(f.Values) || f.Values[v].Span != producer.Span || f.Values[v].Type != producer.Type || producer.Type == 0 || int(producer.Type) >= len(p.Types) || !types.Identical(p.Types[producer.Type].Go, types.Typ[types.Int]) {
			return false
		}
		pid := producer.Places[0]
		if pid == 0 || int(pid) >= len(f.Places) {
			return false
		}
		pl := f.Places[pid]
		sid := b.locals[f.Instance][obj]
		if pl.ID != pid || pl.Kind != IRPlaceSymbol || pl.Symbol != sid || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 || pl.Type != producer.Type || pl.Span != producer.Span || sid == 0 || int(sid) >= len(p.Symbols) {
			return false
		}
		sym := p.Symbols[sid]
		if sym.Object != obj || sym.Kind != IRSymbolVar || sym.Global || sym.External || sym.Type != pl.Type {
			return false
		}
	}
	return true
}

func observeTypedIRArchivedFileFprintfEnvelope(o *typedIRInheritedFileSourceReceipt, canonicalFmt *types.Package) (*typedIRArchivedFileFprintfEnvelope, error) {
	bad := func(why string) (*typedIRArchivedFileFprintfEnvelope, error) {
		return nil, fmt.Errorf("unproved archived retained File Fprintf envelope: %s", why)
	}
	if o == nil || o.program == nil || o.bindings == nil || o.geometry == nil || o.archive == nil || canonicalFmt == nil {
		return bad("missing actual source receipt")
	}
	p, b, a, g := o.program, o.bindings, o.archive, o.geometry
	if a != p.archiveSource || b.Program != p || b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) ||
		g.program != p || g.bindings != b || g.archive != a || g.source == nil || g.caller == nil ||
		!typedIRProcessExitOrdinary(p) || p.ownedV7 != nil || p.pureSDKDiagnostic != nil || p.exampleSourceProofMode ||
		typedIRHasGoSource(p) || p.Compiler == nil || p.StockProfile == nil || p.Compiler.typedIRReadableLocals ||
		p.Compiler.typedIRReadableModules || p.Compiler.heapClasses != "" || p.StockProfile.GoAMD64 != "v1" ||
		p.StockProfile.GoExperiment != "" || a.graph == nil || a.graph.checker == nil ||
		a.graph.checker.c != p.Compiler || a.graph.runtimeRoots == nil || a.graph.defaultGODEBUG != "" ||
		a.moduleLimit != 0 || a.graph.resourceForeign != nil || a.graph.ownedSource != nil || a.ownedAuthor ||
		a.compatibility != nil || len(p.Packages) < 3 || len(p.Packages) > 17 {
		return bad("different actual ordinary authenticated archive profile")
	}
	if err := o.revalidate(); err != nil {
		return nil, err
	}
	if err := verifyTypedIR(p); err != nil {
		return nil, err
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry != g.caller || p.SourcePackage(entry.Package) != g.source ||
		p.packageIDs[g.source.Type] != entry.Package || g.source.Type.Path() != a.graph.main ||
		g.source.Type.Name() != "main" || g.source.Module == nil || !g.source.Module.Main ||
		g.source.Module.GoVersion != "1.26.3" || g.source.Module.Replace != nil {
		return bad("different actual selected entry package")
	}
	if canonicalFmt.Path() != "fmt" || canonicalFmt.Name() != "fmt" || !canonicalFmt.Complete() ||
		o.os == nil || o.io == nil || o.os == o.io || canonicalFmt == o.os || canonicalFmt == o.io {
		return bad("different canonical direct stock import owners")
	}
	// The existing exact selected 61-node source closure. No donor
	// standard effect may be inherited from a reachable dependency.
	if _, _, _, err := typedIRRetainedFileFprintfStockDelta(p); err != nil {
		return nil, err
	}
	rowMap := map[string]typedIRSelectedListPackage{}
	for _, row := range a.rows {
		if row.ImportPath == "" || rowMap[row.ImportPath].ImportPath != "" {
			return bad("different actual selected rows")
		}
		rowMap[row.ImportPath] = row
	}
	r := &typedIRArchivedFileFprintfEnvelope{o: o, archive: a, p: p, b: b, entry: entry.Package, entrySource: g.source, fmtPackage: canonicalFmt}
	r.self = r
	known := map[*types.Func]typedIRArchivedFileFprintfDonor{}
	owners := map[*types.Package]IRPackageID{}
	for ix, pkg := range p.Packages[1:] {
		src := pkg.Source
		if src == nil || src.Type == nil || src.Info == nil || pkg.ID != IRPackageID(ix+1) ||
			p.packageIDs[src.Type] != pkg.ID || src.Type.Path() != pkg.Path || p.Compiler.pkgs[pkg.Path] != src ||
			owners[src.Type] != 0 || b.Graph.packages[src.Type] != src || src.Module == nil || src.Module.Replace != nil ||
			len(pkg.InitOrder) != 0 || len(pkg.InitFuncs) != 0 || pkg.InitFunction != 0 ||
			len(src.Info.InitOrder) != 0 || len(pkg.Globals) != 0 {
			return bad("different selected no-init source package owner")
		}
		owners[src.Type] = pkg.ID
		row, ok := rowMap[pkg.Path]
		if !ok || row.Standard || row.Goroot || row.ForTest != "" || row.Name != src.Type.Name() ||
			row.Module == nil || !reflect.DeepEqual(row.Module, src.Module) || row.ImportPath != src.Type.Path() {
			return bad("different actual checked source/module selection")
		}
		isEntry := pkg.ID == r.entry
		if isEntry != row.Module.Main || isEntry == row.DepOnly {
			return bad("different main/donor selection role")
		}
		if !isEntry {
			if row.Module.Path == "" || row.Module.Version == "" || !typedIRExternalSum(row.Module.Sum) ||
				!typedIRExternalSum(row.Module.GoModSum) {
				return bad("different actual locked donor module")
			}
			found := 0
			for _, pin := range a.pin.Modules {
				if pin.Path == row.Module.Path && pin.Version == row.Module.Version &&
					pin.Sum == row.Module.Sum && pin.GoModSum == row.Module.GoModSum && slices.Contains(pin.Packages, pkg.Path) {
					found++
				}
			}
			if found != 1 {
				return bad("missing actual archived donor package pin")
			}
		}
		x := typedIRArchivedFileFprintfSourceOwner{id: pkg.ID, source: src, imports: append([]*types.Package(nil), src.Type.Imports()...),
			modulePath: row.Module.Path, moduleVersion: row.Module.Version}
		for _, file := range src.Files {
			id := p.fileIDs[file]
			if id == 0 || int(id) >= len(p.Files) || p.Files[id].AST != file || p.Files[id].Package != pkg.ID {
				return bad("different physical source file")
			}
			x.files = append(x.files, id)
			if !isEntry {
				orig, ok := a.origins[file]
				if !ok || orig.owner != pkg.Path || orig.logical != p.Files[id].Path || orig.physical != p.Files[id].Physical {
					return bad("different archived donor file origin")
				}
				for _, raw := range file.Decls {
					switch decl := raw.(type) {
					case *ast.GenDecl:
						if decl.Tok != token.IMPORT {
							return bad("donor non-import package declaration")
						}
					case *ast.FuncDecl:
						f, _ := src.Info.Defs[decl.Name].(*types.Func)
						if f == nil || f.Origin() != f || f.Pkg() != src.Type || f.Parent() != src.Type.Scope() ||
							src.Type.Scope().Lookup(f.Name()) != f || !typedIRArchivedFileFprintfRawToken(p, file, decl.Name.Pos(), decl.Name.Name) || decl.Recv != nil || decl.Type.TypeParams != nil ||
							decl.Body == nil || len(decl.Body.List) != 1 || decl.Name.Name == "init" || known[f].origin != nil {
							return bad("different bounded donor declaration")
						}
						sig, _ := f.Type().(*types.Signature)
						ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
						if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Results().Len() != 1 ||
							!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || sig.Results().At(0).Name() != "" ||
							sig.Params().Len() > 8 || !ok || len(ret.Results) != 1 || !typedIRArchivedFileFprintfRawToken(p, file, ret.Return, "return") || b.Graph.decls[f].p != src ||
							b.Graph.decls[f].decl != decl {
							return bad("different scalar donor signature/body")
						}
						d := typedIRArchivedFileFprintfDonor{owner: src, file: file, decl: decl, origin: f}
						for _, field := range decl.Type.Params.List {
							if len(field.Names) == 0 {
								return bad("unnamed scalar donor parameter")
							}
							for _, name := range field.Names {
								v, _ := src.Info.Defs[name].(*types.Var)
								if v == nil || !typedIRArchivedFileFprintfRawToken(p, file, name.Pos(), name.Name) || len(d.params) >= sig.Params().Len() || sig.Params().At(len(d.params)) != v ||
									!types.Identical(v.Type(), types.Typ[types.Int]) {
									return bad("different scalar donor parameter")
								}
								d.params = append(d.params, v)
							}
						}
						if len(d.params) != sig.Params().Len() || len(known) >= 128 {
							return bad("different bounded donor parameter/declaration census")
						}
						known[f] = d
						r.donors = append(r.donors, d)
					default:
						return bad("different selected donor source declaration")
					}
				}
			}
		}
		if len(x.files) == 0 || !slices.Equal(x.files, pkg.Files) {
			return bad("different complete selected source file roster")
		}
		r.sources = append(r.sources, x)
	}
	if len(known) == 0 {
		return bad("missing actual scalar donor declarations")
	}
	want := map[*types.Package]bool{o.os: true, o.io: true, canonicalFmt: true}
	seenOwners := map[IRPackageID]bool{}
	var visit func(*types.Package) error
	visit = func(src *types.Package) error {
		id := owners[src]
		if id == 0 {
			return fmt.Errorf("different actual local source edge")
		}
		if seenOwners[id] {
			return nil
		}
		seenOwners[id] = true
		seen := map[*types.Package]bool{}
		local := 0
		for _, dep := range src.Imports() {
			if dep == nil || seen[dep] {
				return fmt.Errorf("different checked direct source edge")
			}
			seen[dep] = true
			if owners[dep] != 0 {
				local++
				if e := visit(dep); e != nil {
					return e
				}
				continue
			}
			if id != r.entry || !want[dep] || !p.StockPaths[dep.Path()] || p.packageIDs[dep] != 0 {
				return fmt.Errorf("unowned direct donor or entry opaque import")
			}
		}
		if id == r.entry && (!seen[o.os] || !seen[o.io] || !seen[canonicalFmt] || local == 0) {
			return fmt.Errorf("missing entry opaque and actual donor imports")
		}
		return nil
	}
	if err := visit(g.source.Type); err != nil || len(seenOwners) != len(r.sources) {
		return bad("different exact source import closure")
	}
	budget := 4096
	for _, d := range r.donors {
		ret := d.decl.Body.List[0].(*ast.ReturnStmt)
		if !typedIRArchivedFileFprintfDonorExpr(p, d, ret.Results[0], known, 0, &budget) {
			return bad("outside actual bounded scalar donor expression")
		}
	}
	// All entered donor frames and actual physical donor calls must
	// agree with checked declarations and concrete graph instances.
	entered := map[IRPackageID]bool{}
	for _, f := range p.Functions {
		if f == nil || f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f {
			return bad("different actual physical function")
		}
		isDonor := f.Package != r.entry
		if isDonor {
			fn, _ := p.Symbols[f.Symbol].Object.(*types.Func)
			d, ok := known[fn]
			if !ok || d.owner != p.SourcePackage(f.Package) || f.Decl != d.decl || f.Body != d.decl.Body ||
				f.Receiver != 0 || f.Closure != 0 || f.InitOwner || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
				len(b.Graph.byOrigin[fn]) != 1 || b.Graph.byOrigin[fn][0] != f.Instance || b.functions[f.Instance] != f.Symbol {
				return bad("different actual entered donor frame")
			}
			if !typedIRArchivedFileFprintfDonorPhysical(p, b, f, d, known) {
				return bad("different exact physical donor scalar expression")
			}
			r.bodies = append(r.bodies, typedIRInterfaceInventoryBody{function: f, actual: typedIRInterfaceInventoryCloneBody(f)})
		}
		for _, block := range f.Blocks[1:] {
			if isDonor && block.Term.Kind != IRReturn {
				return bad("outside actual donor terminator")
			}
			for j, op := range block.Instrs {
				if isDonor {
					switch op.Op {
					case IRConst, IRLoad, IRUnary, IRBinary, IRCall:
					default:
						return bad("outside actual donor operation")
					}
				}
				if op.Op != IRCall {
					continue
				}
				if op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) {
					if isDonor {
						return bad("unowned donor call")
					}
					continue
				}
				origin, _ := p.Symbols[op.Symbol].Object.(*types.Func)
				d, knownDonor := known[origin]
				if !knownDonor {
					if isDonor {
						return bad("unowned actual donor target")
					}
					continue
				}
				target := p.Function(op.Symbol)
				inst := b.Graph.Instance(op.Instance)
				if target == nil || inst == nil || inst.External || inst.Origin != origin || inst.Decl != d.decl || target.Decl != d.decl ||
					target.Package != owners[d.owner.Type] || target.Instance != op.Instance || b.functions[op.Instance] != op.Symbol ||
					op.Callee != 0 || op.Closure != 0 || op.Receiver != IRReceiverNone || op.Ellipsis || op.Spread ||
					len(op.Inputs) != len(d.params) || len(op.Results) != 1 || op.Span.File == 0 || int(op.Span.File) >= len(p.Files) {
					return bad("different checked physical donor call")
				}
				file := p.Files[op.Span.File].AST
				src := p.SourcePackage(f.Package)
				if file == nil || src == nil || p.Files[op.Span.File].Package != f.Package {
					return bad("different donor caller source")
				}
				matches := 0
				ast.Inspect(f.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if ok && p.SpanNode(call) == op.Span && typedIRArchivedFileFprintfCallee(p, src, file, call.Fun) == origin {
						ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
						if ok && ref.Kind == typedIRDirectFunction && ref.Instance == op.Instance && ref.Origin == origin && (isDonor || f == entry && typedIRArchivedFileFprintfEntrySample(p, b, f, src, call, op, typedIRStaticCallablePosition{block.ID, j})) {
							matches++
						}
					}
					return true
				})
				if matches != 1 {
					return bad("different checked lexical donor call")
				}
				entered[target.Package] = true
			}
		}
	}
	if len(entered) != len(r.sources)-1 || len(r.bodies) == 0 {
		return bad("missing actual entered scalar donor package")
	}
	// Source-only native rank proof. Do NOT call preparedStockActionProjection
	// here or from revalidation/startupOwner; it reenters startupOwner.
	order, err := typedIRArchivedStartupSchedule(a.rows)
	if err != nil || !slices.Equal(order, a.graph.runtimeRoots.EffectiveOrder) {
		return bad("different actual native startup schedule")
	}
	projected, err := a.projectedStartupOrder(p)
	if err != nil || !slices.Equal(projected, p.InitPackages) {
		return bad("different exact compiled package startup projection")
	}
	r.order = append([]string(nil), order...)
	r.sourceOrder = append([]IRPackageID(nil), projected...)
	r.iterRank = slices.Index(order, "iter")
	r.osRank = slices.Index(order, "os")
	if r.iterRank < 0 || r.osRank <= r.iterRank || slices.Index(order, g.source.Type.Path()) <= r.osRank {
		return bad("different actual iter/os/entry native ranks")
	}
	due, err := typedIRIterDuePackages(p)
	if err != nil || len(due) != 1 || due[0] != r.entry {
		return bad("different actual entry-only iter due roster")
	}
	r.iterDue = append([]IRPackageID(nil), due...)
	if err := p.checkSourceSnapshot(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *typedIRArchivedFileFprintfEnvelope) revalidate() error {
	if r == nil || r.self != r || r.o == nil || r.archive != r.o.archive || r.p != r.o.program || r.b != r.o.bindings {
		return fmt.Errorf("different actual archived File/Fprintf envelope")
	}
	now, err := observeTypedIRArchivedFileFprintfEnvelope(r.o, r.fmtPackage)
	if err != nil {
		return err
	}
	if now.entry != r.entry || now.entrySource != r.entrySource || now.iterRank != r.iterRank || now.osRank != r.osRank ||
		!slices.Equal(now.order, r.order) || !slices.Equal(now.sourceOrder, r.sourceOrder) || !slices.Equal(now.iterDue, r.iterDue) ||
		len(now.sources) != len(r.sources) || len(now.donors) != len(r.donors) || len(now.bodies) != len(r.bodies) {
		return fmt.Errorf("different final archived File/Fprintf source envelope")
	}
	for j, x := range now.sources {
		old := r.sources[j]
		if x.id != old.id || x.source != old.source || x.modulePath != old.modulePath || x.moduleVersion != old.moduleVersion || !slices.Equal(x.files, old.files) || !slices.Equal(x.imports, old.imports) {
			return fmt.Errorf("different actual archived source owner receipt")
		}
	}
	for j, x := range now.donors {
		old := r.donors[j]
		if x.owner != old.owner || x.file != old.file || x.decl != old.decl || x.origin != old.origin || !slices.Equal(x.params, old.params) {
			return fmt.Errorf("different actual scalar donor declaration receipt")
		}
	}
	for j, x := range now.bodies {
		if x.function != r.bodies[j].function || !reflect.DeepEqual(x.actual, r.bodies[j].actual) {
			return fmt.Errorf("different actual scalar donor body receipt")
		}
	}
	return nil
}
