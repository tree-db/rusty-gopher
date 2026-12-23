package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

const nativeAppendFloatFeature = "strconv.AppendFloat (shortest decimal and live heap byte slice)"

type nativeAppendFloatSite struct {
	p      *Package
	window *ast.SliceExpr
	bits   int64
}

func appendFloatConst(p *Package, x ast.Expr, n int64) bool {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	got, ok := constant.Int64Val(v)
	return ok && got == n
}

func appendFloatVar(p *Package, x ast.Expr, def bool) *types.Var {
	i, _ := ast.Unparen(x).(*ast.Ident)
	if i == nil || i.Name == "_" {
		return nil
	}
	obj := p.Info.Uses[i]
	if def {
		obj = p.Info.Defs[i]
	}
	v, _ := obj.(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return nil
	}
	return v
}

func exactAppendFloatCall(p *Package, call *ast.CallExpr) *types.Func {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 5 {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || p.Info.Selections[sel] != nil {
		return nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	bind, _ := p.Info.Uses[id].(*types.PkgName)
	fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
	if bind == nil || bind.Pkg() != p.Type || fn == nil || fn.Pkg() == nil || bind.Imported() != fn.Pkg() ||
		fn.Pkg().Path() != "strconv" || fn.Pkg().Scope().Lookup("AppendFloat") != fn || fn.Origin() != fn {
		return nil
	}
	buf := types.NewSlice(types.Typ[types.Uint8])
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || !exactCallSignatureTypes(sig, []types.Type{
		buf, types.Typ[types.Float64], types.Typ[types.Uint8], types.Typ[types.Int], types.Typ[types.Int],
	}, []types.Type{buf}) {
		return nil
	}
	return fn
}

func appendFloatWindow(p *Package, arg ast.Expr) *ast.SliceExpr {
	win, _ := ast.Unparen(arg).(*ast.SliceExpr)
	if win == nil || win.Slice3 || win.Low != nil || win.High == nil || win.Max != nil || !appendFloatConst(p, win.High, 0) {
		return nil
	}
	s, _ := ast.Unparen(win.X).(*ast.SelectorExpr)
	if s == nil || !p.Info.Types[s].Addressable() {
		return nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 {
		return nil
	}
	a, _ := m.Type().(*types.Array)
	host := appendFloatVar(p, s.X, false)
	pt, _ := types.Unalias(m.Recv()).(*types.Pointer)
	if a == nil || !types.Identical(a.Elem(), types.Typ[types.Uint8]) ||
		host == nil || !types.Identical(host.Type(), m.Recv()) || pt == nil {
		return nil
	}
	n, _ := types.Unalias(pt.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.TypeArgs().Len() != 0 {
		return nil
	}
	return win
}

// Exact live mode set used by an ordinary encoder: a new local byte
// initialized to 'f', then one conditional store of 'e', then the append.
// No occurrence of this new binding in that decision can capture or mutate
// it by alias. The original condition and its other effects remain emitted.
func appendFloatLiveMode(p *Package, first, second ast.Stmt, mode ast.Expr) bool {
	want := appendFloatVar(p, mode, false)
	init, _ := first.(*ast.AssignStmt)
	branch, _ := second.(*ast.IfStmt)
	if want == nil || !types.Identical(want.Type(), types.Typ[types.Uint8]) ||
		init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 ||
		appendFloatVar(p, init.Lhs[0], true) != want || !appendFloatConst(p, init.Rhs[0], 'f') ||
		branch == nil || branch.Else != nil || branch.Body == nil || len(branch.Body.List) != 1 {
		return false
	}
	assign, _ := branch.Body.List[0].(*ast.AssignStmt)
	if assign == nil || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 ||
		appendFloatVar(p, assign.Lhs[0], false) != want || !appendFloatConst(p, assign.Rhs[0], 'e') {
		return false
	}
	closed := true
	check := func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == want {
			closed = false
		}
		return closed
	}
	if branch.Init != nil {
		ast.Inspect(branch.Init, check)
	}
	ast.Inspect(branch.Cond, check)
	return closed
}

func planNativeAppendFloatSite(p *Package, block *ast.BlockStmt, at int) (*ast.CallExpr, *nativeAppendFloatSite) {
	assign, _ := block.List[at].(*ast.AssignStmt)
	if assign == nil || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 ||
		(assign.Tok != token.ASSIGN && assign.Tok != token.DEFINE) ||
		appendFloatVar(p, assign.Lhs[0], assign.Tok == token.DEFINE) == nil {
		return nil, nil
	}
	call, _ := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if exactAppendFloatCall(p, call) == nil || !appendFloatConst(p, call.Args[3], -1) {
		return nil, nil
	}
	actual := call.Args[1]
	if v := p.Info.Types[actual].Value; v == nil {
		if v := appendFloatVar(p, actual, false); v == nil || !types.Identical(v.Type(), types.Typ[types.Float64]) {
			return nil, nil
		}
	}
	bits := int64(64)
	if appendFloatConst(p, call.Args[4], 32) {
		bits = 32
	} else if !appendFloatConst(p, call.Args[4], 64) {
		return nil, nil
	}
	plan := &nativeAppendFloatSite{p: p, bits: bits}
	mode := call.Args[2]
	fixed := appendFloatConst(p, mode, 'f')
	exp := appendFloatConst(p, mode, 'e') || appendFloatConst(p, mode, 'E')
	switch {
	case assign.Tok == token.ASSIGN:
		dst := appendFloatVar(p, call.Args[0], false)
		if dst == nil || dst != appendFloatVar(p, assign.Lhs[0], false) || !(exp || fixed && bits == 64) {
			return nil, nil
		}
	case assign.Tok == token.DEFINE:
		plan.window = appendFloatWindow(p, call.Args[0])
		if plan.window == nil || bits != 64 ||
			!(fixed || exp || at >= 2 && appendFloatLiveMode(p, block.List[at-2], block.List[at-1], mode)) {
			return nil, nil
		}
	}
	return call, plan
}

func nativeAppendFloatSites(p *Package, body *ast.BlockStmt) map[*ast.CallExpr]*nativeAppendFloatSite {
	sites := map[*ast.CallExpr]*nativeAppendFloatSite{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch block := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			for i := range block.List {
				if call, plan := planNativeAppendFloatSite(p, block, i); plan != nil {
					sites[call] = plan
				}
			}
		}
		return true
	})
	return sites
}

func (c *Compiler) collectNativeAppendFloat() {
	if c.heapProfileName != heapMode || c.heapGoRoot == "" || c.heapClasses == "" ||
		!c.standardLiteralStrconv || c.pkgs["strconv"] != nil {
		return
	}
	sites := map[*ast.CallExpr]*nativeAppendFloatSite{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Info == nil || p.Type == nil {
			continue
		}
		for _, file := range p.Files {
			for _, d := range file.Decls {
				f, _ := d.(*ast.FuncDecl)
				if f == nil || f.Body == nil {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				_, example := c.testExamples[fn]
				physical := c.fs.File(file.Pos())
				if physical == nil || !example && (c.closedPackageInit == nil || strings.HasSuffix(physical.Name(), "_test.go")) {
					continue
				}
				for call, plan := range nativeAppendFloatSites(p, f.Body) {
					sites[call] = plan
				}
			}
		}
	}
	c.nativeAppendFloatCalls = sites
	c.nativeAppendFloatDormantLog = c.planAppendFloatDormantLog()
}

func (e Emitter) emitNativeAppendFloat(n *ast.CallExpr) string {
	p := e.c.nativeAppendFloatCalls[n]
	if p == nil || p.p != e.p || e.c.standardImportedFunc(e.p, n) != exactAppendFloatCall(e.p, n) {
		e.reject(n, nativeAppendFloatFeature+" requires a checked direct append and the pinned append heap profile")
	}
	e.checkSiblingTrapOrder(n.Args, nativeAppendFloatFeature+" arguments mix calls with potentially trapping operands")
	var dst string
	if p.window != nil {
		f := e.arrayFieldSelector(p.window.X)
		if f == nil {
			e.reject(n, nativeAppendFloatFeature+" requires the actual retained array slot")
		}
		dst = e.arrayFieldView(f, p.window)
	} else {
		dst = e.eval(n.Args[0], types.NewSlice(types.Typ[types.Uint8]))
	}
	e.markFloat()
	if p.bits == 32 {
		e.c.usesFloat32, e.c.usesNativeAppendFloat32 = true, true
	}
	e.c.usesSlice, e.c.usesGoShortestFloat, e.c.usesNativeAppendFloat = true, true, true
	width := "64"
	if p.bits == 32 {
		width = "32"
	}
	return "crate::go_string::append_native_shortest_float(" + dst +
		", " + e.eval(n.Args[1], types.Typ[types.Float64]) + ", " + e.eval(n.Args[2], types.Typ[types.Uint8]) + ", " + width + ")"
}

// Host-test selection can remove the only use of an ordinary log binding.
// Only this checked one-root external graph may ignore the pinned stock
// initializer; all live logger qualifiers and all other imports stay unchanged.
func (c *Compiler) planAppendFloatDormantLog() *ast.ImportSpec {
	return c.planSingleExampleDormantStrconvLog(func(p *Package, root *ast.FuncDecl) bool {
		sites := nativeAppendFloatSites(p, root.Body)
		if len(sites) == 0 {
			return false
		}
		complete := true
		ast.Inspect(root.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && exactAppendFloatCall(p, call) != nil && sites[call] == nil {
				complete = false
			}
			return complete
		})
		if !complete {
			return false
		}
		for call := range sites {
			if plan := c.nativeAppendFloatCalls[call]; plan == nil || plan.p != p {
				return false
			}
		}
		return true
	})
}

func (c *Compiler) planSingleExampleDormantStrconvLog(accepts func(*Package, *ast.FuncDecl) bool) *ast.ImportSpec {
	if !c.stdoutExampleSelection || !c.workspaceOff || !c.stockClassicLog || !c.standardFmtErrors ||
		c.rustLayout != nil || c.closedPackageInit != nil || c.stdlibCallAudit != nil ||
		len(c.pkgs) != 2 || len(c.testExamples) != 1 || c.pkgs["log"] != nil || c.pkgs["fmt"] != nil {
		return nil
	}
	var p *Package
	for _, candidate := range c.pkgs {
		if candidate == nil || candidate.Info == nil || len(candidate.Info.InitOrder) != 0 ||
			exampleNativeInputs(candidate.GoPackage) {
			return nil
		}
		if candidate.ForTest != "" {
			if p != nil {
				return nil
			}
			p = candidate
			continue
		}
		for _, file := range candidate.Files {
			if len(file.Decls) != 0 || !closedExampleDirectives(file) {
				return nil
			}
		}
	}
	if p == nil || p.rebuiltFmt != nil || c.pkgs[p.ForTest] == nil || len(p.Files) != 1 {
		return nil
	}
	file := p.Files[0]
	if !closedExampleDirectives(file) {
		return nil
	}
	var root *ast.FuncDecl
	for _, item := range file.Decls {
		if g, ok := item.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			continue
		}
		fn, ok := item.(*ast.FuncDecl)
		if !ok || root != nil || fn.Recv != nil {
			return nil
		}
		root = fn
	}
	if root == nil || root.Body == nil {
		return nil
	}
	fn, _ := p.Info.Defs[root.Name].(*types.Func)
	if _, ok := c.testExamples[fn]; !ok {
		return nil
	}
	if accepts == nil || !accepts(p, root) {
		return nil
	}
	bindings := map[string]bool{}
	var log *ast.ImportSpec
	for _, im := range file.Imports {
		pkg := testImportObject(p, im)
		if pkg == nil || pkg.Pkg() != p.Type || pkg.Name() == "_" || pkg.Name() == "." || pkg.Imported() == nil {
			return nil
		}
		n := pkg.Imported().Path()
		if bindings[n] || c.pkgs[n] != nil {
			return nil
		}
		bindings[n] = true
		switch n {
		case "fmt", "strconv":
		case "log":
			if !exactUnusedExampleLog(p, im) {
				return nil
			}
			log = im
		default:
			return nil
		}
	}
	physical := c.fs.File(file.Pos())
	if log == nil || !bindings["fmt"] || !bindings["strconv"] || physical == nil ||
		!filepath.IsAbs(physical.Name()) || !strings.HasSuffix(physical.Name(), "_test.go") ||
		!pinnedDormantStdLog(c.heapGoRoot) {
		return nil
	}
	return log
}

const nativeAppendFloatRuntime = `
// Each Go append boundary remains visible through the incoming aliases.
// Later growth must not undo a preceding in-place write. These are the
// pinned genericFtoa, fmtE and fmtF chunk boundaries, not just their text.
fn native_float_append_piece(dst: crate::go_slice::Slice<u8>, bytes: &[u8]) -> crate::go_slice::Slice<u8> {
    dst.append_values(bytes.to_vec(), 1, false)
}

pub(crate) fn append_native_shortest_float(mut dst: crate::go_slice::Slice<u8>, x: f64, mode: u8, bits: u8) -> crate::go_slice::Slice<u8> {
    let decoded = match (mode, bits) {
        (b'f' | b'e' | b'E', 64) => go_shortest_decimal_f64(x),
        (b'e' | b'E', 32) => go_shortest_decimal_f32(x as f32),
        _ => unreachable!("unchecked Go shortest AppendFloat format"),
    };
    let (neg, digits, power) = match decoded {
        GoShortestDecimal::Special(token) => return native_float_append_piece(dst, token),
        GoShortestDecimal::Finite { neg, digits, power } => (neg, digits, power),
    };
    if neg {
        dst = native_float_append_piece(dst, b"-");
    }
    let text = digits.to_string();
    let digits = text.as_bytes();
    let point = digits.len() as i32 + power;
    if mode == b'f' {
        if point > 0 {
            let count = (point as usize).min(digits.len());
            dst = native_float_append_piece(dst, &digits[..count]);
            for _ in count..point as usize {
                dst = native_float_append_piece(dst, b"0");
            }
        } else {
            dst = native_float_append_piece(dst, b"0");
        }
        if point < digits.len() as i32 {
            dst = native_float_append_piece(dst, b".");
            for at in point..digits.len() as i32 {
                let digit = if at < 0 { b'0' } else { digits[at as usize] };
                dst = native_float_append_piece(dst, &[digit]);
            }
        }
        return dst;
    }
    dst = native_float_append_piece(dst, &digits[..1]);
    if digits.len() > 1 {
        dst = native_float_append_piece(dst, b".");
        dst = native_float_append_piece(dst, &digits[1..]);
    }
    dst = native_float_append_piece(dst, &[mode]);
    let exp = point - 1;
    dst = native_float_append_piece(dst, if exp < 0 { b"-" } else { b"+" });
    native_float_append_piece(dst, format!("{:02}", exp.unsigned_abs()).as_bytes())
}
`
