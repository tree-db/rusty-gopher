package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// Between the original color/palette work and the real argv bindings the
// CLI validates the already-copied output options, then takes a parallel
// snapshot of four parsed input flags. The input selection later reads
// these actual fields, including the two reads in a deferred wrapper.
type nativeCLIInputModes struct {
	flags *preparedNativeCLIFlagSelection
	color *nativeCLIColorBootstrap
	run, choice *ast.FuncDecl
	choiceCall *ast.CallExpr
	ctor *ast.CompositeLit
	outIndent, indent *ast.SelectorExpr
	copy *ast.AssignStmt
	from, dest [4]*ast.SelectorExpr
	read [6]*ast.SelectorExpr
	fault [3]*ast.CallExpr
	faultFn [3]*types.Func
}

func nativeCLIInputModeSelector(p *Package, x ast.Expr, recv *types.Var) (*ast.SelectorExpr, *types.Var) {
	n, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if n == nil {
		return nil, nil
	}
	v, _ := p.Info.Uses[n.Sel].(*types.Var)
	if v == nil || !v.IsField() || !nativeCLIProcessField(p, n, recv, v) {
		return nil, nil
	}
	return n, v
}

func nativeCLIIndentCheck(p *Package, cond ast.Expr, op token.Token, v *types.Var, want int64) bool {
	n := terminalBinary(cond, op)
	if n == nil {
		return false
	}
	stars, _ := ast.Unparen(n.X).(*ast.StarExpr)
	amount := p.Info.Types[n.Y].Value
	return stars != nil && nativeInputUse(p, stars.X) == v && amount != nil && amount.Kind() == constant.Int &&
		constant.Compare(amount, token.EQL, constant.MakeInt64(want))
}

func (q *nativeCLIInputModes) checkErrors(p *Package, indent, yaml *ast.IfStmt, v *types.Var, recv *types.Var) bool {
	if indent == nil || indent.Body == nil || len(indent.Body.List) != 1 ||
		yaml == nil || yaml.Body == nil || yaml.Init != nil || yaml.Else != nil || len(yaml.Body.List) != 1 {
		return false
	}
	init := nativeCLIProcessShort(indent.Init, 1)
	if init == nil {
		return false
	}
	ptr := nativeInputDef(p, init.Lhs[0])
	q.indent, _ = nativeCLIInputModeSelector(p, init.Rhs[0], recv)
	if ptr == nil || q.indent == nil || p.Info.Uses[q.indent.Sel] != p.Info.Uses[q.outIndent.Sel] ||
		!types.Identical(ptr.Type(), types.NewPointer(types.Typ[types.Int])) ||
		!nativeCLIProcessNotNil(p, indent.Cond, ptr) {
		return false
	}
	high, _ := indent.Body.List[0].(*ast.IfStmt)
	if high == nil || high.Init != nil || len(high.Body.List) != 1 || !nativeCLIIndentCheck(p, high.Cond, token.GTR, ptr, 9) {
		return false
	}
	low, _ := high.Else.(*ast.IfStmt)
	if low == nil || low.Init != nil || low.Else != nil || len(low.Body.List) != 1 ||
		!nativeCLIIndentCheck(p, low.Cond, token.LSS, ptr, 0) {
		return false
	}
	for i, r := range [2]ast.Stmt{high.Body.List[0], low.Body.List[0]} {
		n, f := nativeModulePathCall(p, nativeCLIProcessPlainReturn(r), "fmt", "Errorf", 2)
		if n == nil || !nativeEnvironStringConstant(p, n.Args[0], nativeCLIIndentMessage[i]+"%d") {
			return false
		}
		x, _ := ast.Unparen(n.Args[1]).(*ast.StarExpr)
		if x == nil || nativeInputUse(p, x.X) != ptr {
			return false
		}
		q.fault[i], q.faultFn[i] = n, f
	}
	ys := terminalBinary(yaml.Cond, token.LAND)
	if ys == nil || !nativeCLIColorFlag(p, ys.X, v, "yaml-output", "") || !nativeCLIColorFlag(p, ys.Y, v, "tab", "") {
		return false
	}
	n, f := nativeModulePathCall(p, nativeCLIProcessPlainReturn(yaml.Body.List[0]), "errors", "New", 1)
	if n == nil || !nativeEnvironStringConstant(p, n.Args[0], "cannot use tabs for YAML output") {
		return false
	}
	q.fault[2], q.faultFn[2] = n, f
	return true
}

var nativeCLIIndentMessage = [2]string{"too many indentation count: ", "negative indentation count: "}

// choiceRead is offered by the original factory owner, in execution roles
// raw, raw-slurp, stream, YAML, slurp, and deferred-raw. Neither it nor a
// same-spelled field can confer ownership of the actual copying writes.
func prepareNativeCLIInputModes(flags *preparedNativeCLIFlagSelection, color *nativeCLIColorBootstrap,
	output *ast.AssignStmt, ctor *ast.CompositeLit, choice *ast.FuncDecl, call *ast.CallExpr, choiceRead [6]*ast.SelectorExpr,
) *nativeCLIInputModes {
	if flags == nil || flags.position == nil || flags.position.source == nil || color == nil ||
		color.flags != flags.position.source || output == nil || len(output.Lhs) != 7 || ctor == nil ||
		choice == nil || choice.Body == nil || call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	src := flags.position.source
	p := src.pkg
	if p == nil || p.Info == nil || src.run == nil || src.options == nil {
		return nil
	}
	run := logicalDecl(p, src.run)
	rs, recv := nativeInputOwner(p, run)
	cs, choiceRecv := nativeInputOwner(p, choice)
	cf, _ := p.Info.Defs[choice.Name].(*types.Func)
	if run == nil || run.Body == nil || rs == nil || recv == nil || cs == nil || choiceRecv == nil ||
		!types.Identical(recv.Type(), choiceRecv.Type()) ||
		nativeCLIProcessMethod(p, call, recv, cf, 1) != call {
		return nil
	}
	ptr, _ := types.Unalias(recv.Type()).(*types.Pointer)
	if ptr == nil || !types.Identical(p.Info.TypeOf(ctor), ptr.Elem()) {
		return nil
	}
	runNodes := parentNodes(run.Body)
	choiceNodes := parentNodes(choice.Body)
	makeInput, _ := runNodes[call].(*ast.AssignStmt)
	if makeInput == nil || nativeCLIProcessShort(makeInput, 1) != makeInput || runNodes[makeInput] != run.Body {
		return nil
	}
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			x, _ := n.(*ast.CompositeLit)
			if x != nil && x != ctor && types.Identical(p.Info.TypeOf(x), ptr.Elem()) {
				return nil
			}
		}
	}
	q := &nativeCLIInputModes{flags: flags, color: color, run: run, choice: choice, choiceCall: call, ctor: ctor, read: choiceRead}
	body := run.Body.List
	slot := -1
	for i := range body {
		if body[i] == output {
			slot = i
			break
		}
	}
	if slot < 0 || len(body) <= slot+6 || body[slot+1] != color.restore || body[slot+2] != color.override ||
		body[slot+3] != color.palette {
		return nil
	}
	later := false
	for _, stmt := range body[slot+7:] {
		later = later || stmt == makeInput
	}
	if !later {
		return nil
	}
	var o *types.Var
	q.outIndent, o = nativeCLIInputModeSelector(p, output.Lhs[4], recv)
	indent, _ := body[slot+4].(*ast.IfStmt)
	yaml, _ := body[slot+5].(*ast.IfStmt)
	q.copy, _ = body[slot+6].(*ast.AssignStmt)
	if q.outIndent == nil || o == nil || q.copy == nil || q.copy.Tok != token.ASSIGN ||
		len(q.copy.Lhs) != 4 || len(q.copy.Rhs) != 4 || !q.checkErrors(p, indent, yaml, src.options, recv) {
		return nil
	}
	short := [...]string{"R", "", "", "s"}
	long := [...]string{"raw-input", "stream", "yaml-input", "slurp"}
	role := map[*types.Var]int{}
	seen := map[*ast.Ident]bool{}
	for i := range q.dest {
		n, field := nativeCLIInputModeSelector(p, q.copy.Lhs[i], recv)
		rhs, _ := ast.Unparen(q.copy.Rhs[i]).(*ast.SelectorExpr)
		if n == nil || rhs == nil || role[field] != 0 || !types.Identical(field.Type(), types.Typ[types.Bool]) ||
			!nativeCLIColorFlag(p, rhs, src.options, long[i], short[i]) {
			return nil
		}
		q.dest[i], q.from[i] = n, rhs
		role[field] = i+1
		seen[n.Sel] = true
	}
	for i, know := range [6]int{1, 4, 2, 3, 4, 1} {
		k, f := nativeCLIInputModeSelector(p, q.read[i], choiceRecv)
		if k == nil || choiceNodes[k] == nil || seen[k.Sel] || role[f] != know {
			return nil
		}
		seen[k.Sel] = true
	}
	for id, obj := range p.Info.Uses {
		field, _ := obj.(*types.Var)
		if role[field] != 0 && !seen[id] {
			return nil
		}
	}
	return q
}

type nativeCLIInputModeAuthorities struct {
	output func(Emitter, *Package, *ast.SelectorExpr, bool) bool
	choice func(*Package, *ast.FuncDecl, *ast.CallExpr, [6]*ast.SelectorExpr) bool
}

type nativeCLIInputModesReady struct {
	source *nativeCLIInputModes
	flags *nativeCLIFlagSelectionRender
}

func (q *nativeCLIInputModes) afterStartup(e Emitter, flags *nativeCLIFlagSelectionRender,
	color nativeCLIColorAuthorities, owned nativeCLIInputModeAuthorities,
) *nativeCLIInputModesReady {
	if q == nil || flags == nil || flags.source != q.flags || !flags.matches(e) ||
		!q.color.ready(e.c, flags.start, flags.io, color) || !e.c.usesErrorValues() ||
		owned.output == nil || !owned.output(e, e.p, q.outIndent, true) || !owned.output(e, e.p, q.indent, false) ||
		owned.choice == nil || !owned.choice(e.p, q.choice, q.choiceCall, q.read) {
		return nil
	}
	if flags.io.process == nil || flags.io.process.argv == nil || flags.io.process.argv.entry == nil ||
		flags.io.process.argv.entry.startFile == nil {
		return nil
	}
	for n := range ast.Preorder(flags.io.process.argv.entry.startFile) {
		if n != q.ctor {
			continue
		}
		for _, field := range q.ctor.Elts {
			kv, _ := field.(*ast.KeyValueExpr)
			if kv == nil {
				return nil
			}
			f, _ := e.p.Info.Uses[nativeInputIdent(kv.Key)].(*types.Var)
			if f == nil || !f.IsField() {
				return nil
			}
			for _, s := range q.dest {
				if f == e.p.Info.Uses[s.Sel] {
					return nil
				}
			}
		}
		return &nativeCLIInputModesReady{q, flags}
	}
	return nil
}

func (r *nativeCLIInputModesReady) ownsRead(e Emitter, sel *ast.SelectorExpr) bool {
	if r == nil || sel == nil || !r.flags.matches(e) {
		return false
	}
	for _, n := range r.source.read {
		if n == sel {
			return true
		}
	}
	return false
}

func (r *nativeCLIInputModesReady) ownsFault(e Emitter, d *ast.FuncDecl, n *ast.CallExpr, f *types.Func) bool {
	if r == nil || n == nil || f == nil || !r.flags.matches(e) || d != r.source.run {
		return false
	}
	for i, x := range r.source.fault {
		if n == x && f == r.source.faultFn[i] {
			return true
		}
	}
	return false
}

// Render only the actual Errorf/New expression. The ordinary Go Return
// still assigns the named error and drives the live LIFO noColor restore.
func (r *nativeCLIInputModesReady) fault(e Emitter, d *ast.FuncDecl, n *ast.CallExpr, f *types.Func) string {
	if !r.ownsFault(e, d, n, f) {
		return ""
	}
	for i, x := range r.source.fault {
		if x != n {
			continue
		}
		if i == 2 {
			return e.newTextError(e.eval(n.Args[0], types.Typ[types.String]))
		}
		digits := e.eval(n.Args[1], types.Typ[types.Int])
		return e.newTextError("crate::go_string::Str::new(format!(" + quote(nativeCLIIndentMessage[i]+"{}") + ", " + digits + ").as_bytes())")
	}
	return ""
}

func (r *nativeCLIInputModesReady) renderCopy(e Emitter, s *ast.AssignStmt,
	read func(Emitter, *ast.SelectorExpr, types.Type) string,
	store func(Emitter, *ast.SelectorExpr, string) string,
) string {
	if r == nil || s != r.source.copy || !r.flags.matches(e) || read == nil || store == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("{\n")
	for i, x := range r.source.from {
		s := read(e, x, types.Typ[types.Bool])
		if s == "" {
			return ""
		}
		b.WriteString("let _g_input_mode_"+strconv.Itoa(i)+" = "+s+";\n")
	}
	for i, x := range r.source.dest {
		s := store(e, x, "_g_input_mode_"+strconv.Itoa(i))
		if s == "" {
			return ""
		}
		b.WriteString(s+";\n")
	}
	b.WriteString("}\n")
	return b.String()
}
