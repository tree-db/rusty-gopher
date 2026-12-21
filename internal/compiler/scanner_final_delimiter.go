package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const scannerFinalDelimiterFeature = "bufio.Scanner.Split (proved byte delimiter and final token)"

type scannerDelimiterSpec struct {
	delimiter   byte
	stop        string
	stopAtMatch bool
}

type scannerDelimiterPlan struct {
	declarations map[*ast.AssignStmt]bool
	splits       map[*ast.CallExpr]scannerDelimiterSpec
}

// A split literal may be replaced by its delimiter descriptor only when
// the entire callback is proved, the binding has exactly one use, and the
// receiving call is the exact stock Scanner.Split. Ordinary closures and
// function values keep their existing admission and evaluation rules.
func (e Emitter) planScannerDelimiters(body *ast.BlockStmt) *scannerDelimiterPlan {
	if !e.c.nativeBufioGraph || e.genericName != "" || body == nil {
		return nil
	}
	info := e.p.Info
	type declaration struct {
		stmt *ast.AssignStmt
		spec scannerDelimiterSpec
	}
	candidates := map[*types.Var]declaration{}
	for _, stmt := range body.List {
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
		v, _ := info.Defs[id].(*types.Var)
		f, ok := ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
		if !ok || v == nil {
			continue
		}
		if delimiter, known := e.scannerFinalDelimiter(f); known {
			candidates[v] = declaration{a, scannerDelimiterSpec{delimiter: delimiter}}
		} else if spec, known := e.scannerDelimiterStop(f); known {
			candidates[v] = declaration{a, spec}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	uses := map[*types.Var]int{}
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok && candidates[v].stmt != nil {
				uses[v]++
			}
		}
		return true
	})
	var plan *scannerDelimiterPlan
	for _, stmt := range body.List {
		expr, ok := stmt.(*ast.ExprStmt)
		if !ok {
			continue
		}
		n, ok := ast.Unparen(expr.X).(*ast.CallExpr)
		if !ok || n.Ellipsis.IsValid() || len(n.Args) != 1 {
			continue
		}
		sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		m := info.Selections[sel]
		if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 ||
			e.readerKind(m.Recv()) != bufferedScanner {
			continue
		}
		method := m.Obj().(*types.Func)
		if method.Pkg() == nil || method.Pkg().Path() != "bufio" || method.Name() != "Split" {
			continue
		}
		receiver, _ := ast.Unparen(sel.X).(*ast.Ident)
		if _, ok := info.Uses[receiver].(*types.Var); !ok {
			continue // Only passive receiver loads; preserve normal operand ordering.
		}
		id, _ := ast.Unparen(n.Args[0]).(*ast.Ident)
		v, _ := info.Uses[id].(*types.Var)
		d := candidates[v]
		if d.stmt == nil || uses[v] != 1 || d.stmt.Pos() >= n.Pos() {
			continue
		}
		if plan == nil {
			plan = &scannerDelimiterPlan{
				declarations: make(map[*ast.AssignStmt]bool),
				splits:       make(map[*ast.CallExpr]scannerDelimiterSpec),
			}
		}
		plan.declarations[d.stmt] = true
		plan.splits[n] = d.spec
	}
	return plan
}

func scannerSplitReturn(stmts []ast.Stmt) []ast.Expr {
	if len(stmts) == 1 {
		if r, ok := stmts[0].(*ast.ReturnStmt); ok && len(r.Results) == 3 {
			return r.Results
		}
	}
	return nil
}

func scannerSplitIf(stmt ast.Stmt) *ast.IfStmt {
	if b, ok := stmt.(*ast.IfStmt); ok && b.Init == nil && b.Else == nil {
		return b
	}
	return nil
}

func (e Emitter) scannerDelimiterInputs(f *ast.FuncLit) (*types.Var, *types.Var) {
	sig, _ := e.p.Info.TypeOf(f).(*types.Signature)
	bytes := types.NewSlice(types.Typ[types.Uint8])
	if sig == nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 3 ||
		!types.Identical(sig.Params().At(0).Type(), bytes) || !types.Identical(sig.Params().At(1).Type(), types.Typ[types.Bool]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(1).Type(), bytes) || !goError(sig.Results().At(2).Type()) {
		return nil, nil
	}
	return sig.Params().At(0), sig.Params().At(1)
}

func (e Emitter) scannerStockFinalToken(x ast.Expr) bool {
	info := e.p.Info
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || info.Selections[sel] != nil {
		return false
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	pkg, _ := info.Uses[id].(*types.PkgName)
	if pkg == nil || pkg.Imported().Path() != "bufio" || e.c.pkgs["bufio"] != nil {
		return false
	}
	final := pkg.Imported().Scope().Lookup("ErrFinalToken")
	return final != nil && info.Uses[sel.Sel] == final
}

// Recognize the finite read-only protocol, not a function name or a sample
// input: scan [0,len(data)); consume the first separator while returning the
// exact live prefix; otherwise wait, or publish the exact final slice once
// at EOF. Every expression and exit is checked, so there is no capture,
// unknown function call, write to the window, or observable capacity use.
func (e Emitter) scannerFinalDelimiter(f *ast.FuncLit) (byte, bool) {
	info := e.p.Info
	data, eof := e.scannerDelimiterInputs(f)
	if data == nil || len(f.Body.List) != 3 {
		return 0, false
	}
	use := func(x ast.Expr) types.Object {
		id, _ := ast.Unparen(x).(*ast.Ident)
		return info.Uses[id]
	}
	integer := func(x ast.Expr, value int64) bool {
		v := info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return false
		}
		k, ok := constant.Int64Val(v)
		return ok && k == value
	}
	nilValue := func(x ast.Expr) bool { return use(x) == types.Universe.Lookup("nil") }

	loop, ok := f.Body.List[0].(*ast.ForStmt)
	if !ok || len(loop.Body.List) != 1 {
		return 0, false
	}
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 || !integer(init.Rhs[0], 0) {
		return 0, false
	}
	idx, _ := ast.Unparen(init.Lhs[0]).(*ast.Ident)
	pos, _ := info.Defs[idx].(*types.Var)
	if pos == nil || !types.Identical(pos.Type(), types.Typ[types.Int]) {
		return 0, false
	}
	cond, ok := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || use(cond.X) != pos {
		return 0, false
	}
	length, ok := ast.Unparen(cond.Y).(*ast.CallExpr)
	if !ok || len(length.Args) != 1 || length.Ellipsis.IsValid() ||
		use(length.Fun) != types.Universe.Lookup("len") || use(length.Args[0]) != data {
		return 0, false
	}
	post, ok := loop.Post.(*ast.IncDecStmt)
	if !ok || post.Tok != token.INC || use(post.X) != pos {
		return 0, false
	}
	hit := scannerSplitIf(loop.Body.List[0])
	if hit == nil {
		return 0, false
	}
	equals, ok := ast.Unparen(hit.Cond).(*ast.BinaryExpr)
	if !ok || equals.Op != token.EQL {
		return 0, false
	}
	matchByte := func(access, value ast.Expr) (byte, bool) {
		index, ok := ast.Unparen(access).(*ast.IndexExpr)
		k := info.Types[value].Value
		if !ok || use(index.X) != data || use(index.Index) != pos || k == nil || k.Kind() != constant.Int {
			return 0, false
		}
		u, ok := constant.Uint64Val(k)
		return byte(u), ok && u <= 255
	}
	delimiter, hitByte := matchByte(equals.X, equals.Y)
	if !hitByte {
		delimiter, hitByte = matchByte(equals.Y, equals.X)
	}
	r := scannerSplitReturn(hit.Body.List)
	if !hitByte || r == nil || !nilValue(r[2]) {
		return 0, false
	}
	advance, _ := ast.Unparen(r[0]).(*ast.BinaryExpr)
	prefix, _ := ast.Unparen(r[1]).(*ast.SliceExpr)
	if advance == nil || advance.Op != token.ADD || use(advance.X) != pos || !integer(advance.Y, 1) ||
		prefix == nil || prefix.Slice3 || prefix.Low != nil || prefix.Max != nil || use(prefix.X) != data || use(prefix.High) != pos {
		return 0, false
	}

	wait := scannerSplitIf(f.Body.List[1])
	if wait == nil {
		return 0, false
	}
	not, _ := ast.Unparen(wait.Cond).(*ast.UnaryExpr)
	r = scannerSplitReturn(wait.Body.List)
	if not == nil || not.Op != token.NOT || use(not.X) != eof || r == nil ||
		!integer(r[0], 0) || !nilValue(r[1]) || !nilValue(r[2]) {
		return 0, false
	}
	r = scannerSplitReturn(f.Body.List[2:])
	if r == nil || !integer(r[0], 0) || use(r[1]) != data {
		return 0, false
	}
	return delimiter, e.scannerStockFinalToken(r[2])
}

// Only graphs that actually emit the proved mode change their scanner
// runtime. The stock Lines/Bytes/Words match, token aliases, buffer growth,
// size checks, and Reader callbacks are unchanged.
func scannerWithFinalDelimiter(runtime []byte) []byte {
	core := string(runtime)
	patch := func(from, to string) {
		if strings.Count(core, from) != 1 {
			fail("stdlib-profile", "could not install the proved Scanner delimiter mode")
		}
		core = strings.Replace(core, from, to, 1)
	}
	patch("enum SplitMode { Lines, Bytes, Words }", "enum SplitMode { Lines, Bytes, Words, FinalDelimiter(u8) }")
	patch("        scan_called: bool,", "        scan_called: bool,\n        done: bool,")
	patch("                scan_called: false,", "                scan_called: false,\n                done: false,")
	patch("        pub fn set_word_split(&self) { self.set_split(SplitMode::Words); }",
		"        pub fn set_word_split(&self) { self.set_split(SplitMode::Words); }\n"+
			"        pub(crate) fn set_final_delimiter(&self, delimiter: u8) { self.set_split(SplitMode::FinalDelimiter(delimiter)); }")
	patch("            state.borrow_mut().scan_called = true;",
		"            if state.borrow().done { return false; }\n            state.borrow_mut().scan_called = true;")
	patch("                            SplitMode::Words => data.with_values(|v| scan_words(v, final_input)),",
		"                            SplitMode::Words => data.with_values(|v| scan_words(v, final_input)),\n"+
			"                            SplitMode::FinalDelimiter(d) => data.with_values(|v| {\n"+
			"                                v.iter().position(|&b| b == d).map_or((0, None), |i| (i + 1, Some((0, i))))\n"+
			"                            }),")
	patch("                        q.token = Slice::default();",
		"                        if final_input && selected.is_none() && matches!(q.split, SplitMode::FinalDelimiter(_)) {\n"+
			"                            // ErrFinalToken retains the exact slice, even if non-nil and empty.\n"+
			"                            q.token = data;\n"+
			"                            q.done = true;\n"+
			"                            return !q.token.is_nil();\n"+
			"                        }\n"+
			"                        q.token = Slice::default();")
	return []byte(core)
}
