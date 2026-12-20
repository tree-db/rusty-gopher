package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Read-only integer slices, statically in-bounds before spawn, can borrow
// the same backing array from scoped threads. The sole worker effect is a
// balanced one-value send to a single main-owned queue. No fixed worker
// result ordering is proved or imposed.
func (a *boundedChannels) intSliceFanIn(main *ast.FuncDecl) (string, *ast.FuncDecl, string) {
	no := func() (string, *ast.FuncDecl, string) { return "", nil, "" }
	st := main.Body.List
	if len(a.funcs) != 2 || len(st) < 6 || len(st) > 42 {
		return no()
	}
	srcDecl, ok := closeWorkerShort(st[0])
	if !ok || len(srcDecl.Lhs) != 1 {
		return no()
	}
	src := a.v(srcDecl.Lhs[0], true)
	lit, ok := ast.Unparen(srcDecl.Rhs[0]).(*ast.CompositeLit)
	if src == nil || !fanInIntSlice(src.Type()) || !ok || len(lit.Elts) > 2048 {
		return no()
	}
	var elems []string
	for _, e := range lit.Elts {
		val, ok := workerConstInt(a.e.p, e)
		if !ok {
			return no()
		}
		elems = append(elems, fmt.Sprintf("%di64", val))
	}

	queue, capacity := a.workerQueue(st[1], types.Typ[types.Int])
	if queue == nil {
		return no()
	}
	c := a.e.c
	p := a.e.p
	var code, workerCode strings.Builder
	fmt.Fprintf(&code, "pub fn %s() {\nlet input: [i64; %d] = [%s];\nstd::thread::scope(|scope| {\nlet (tx, rx) = std::sync::mpsc::sync_channel::<i64>(%d);\n", c.readableName(p.Info.Defs[main.Name], main.Name.Name), len(elems), strings.Join(elems, ", "), capacity)
	var fn *types.Func
	var helper *ast.FuncDecl
	i := 2
	for i < len(st) {
		spawn, ok := st[i].(*ast.GoStmt)
		if !ok {
			break
		}
		call := spawn.Call
		f, ok := workerUse(p, call.Fun).(*types.Func)
		if !ok || a.funcs[f] == nil || a.funcs[f] == main || len(call.Args) != 2 ||
			call.Ellipsis.IsValid() || a.v(call.Args[1], false) != queue || i-2 >= 16 {
			return no()
		}
		if fn == nil {
			fn, helper = f, a.funcs[f]
			worker, ok := a.fanInWorker(f, helper)
			if !ok {
				return no()
			}
			workerCode.WriteString(worker)
		} else if f != fn {
			return no()
		}
		lo, hi, ok := a.fanInSlice(call.Args[0], src, int64(len(elems)))
		if !ok {
			return no()
		}
		fmt.Fprintf(&code, "{ let slice = &input[%d..%d]; let sender = tx.clone();\nscope.spawn(move || crate::%s(slice, sender)); }\n", lo, hi, c.layoutPackageMember(p.ImportPath, fn, fn.Name()))
		i++
	}
	workers := i - 2
	if workers < 2 {
		return no()
	}
	code.WriteString("drop(tx);\n")
	results := map[*types.Var]string{}
	for len(results) < workers {
		if i >= len(st) {
			return no()
		}
		recv, ok := st[i].(*ast.AssignStmt)
		if !ok || recv.Tok != token.DEFINE || len(recv.Lhs) != len(recv.Rhs) ||
			len(recv.Lhs) == 0 || len(results)+len(recv.Lhs) > workers {
			return no()
		}
		for j, arg := range recv.Rhs {
			v := a.v(recv.Lhs[j], true) // rejects := reusing an existing local
			x := closeWorkerRecv(arg)
			if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) ||
				x == nil || a.v(x.X, false) != queue {
				return no()
			}
			n := boundedChannelVar(v)
			results[v] = n
			fmt.Fprintf(&code, "let %s = rx.recv().expect(\"proved one send per worker\");\n", n)
		}
		i++
	}
	for _, tail := range st[i:] {
		call := closeWorkerCall(tail)
		if call == nil || call.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, call)) || len(call.Args) > 12 {
			return no()
		}
		args := make([]string, 0, len(call.Args))
		formats := make([]string, 0, len(call.Args))
		for _, arg := range call.Args {
			s, ok := a.fanInExpr(arg, results, 16)
			if !ok {
				return no()
			}
			args, formats = append(args, s), append(formats, "{}")
		}
		// Go fmt.Println reports an I/O error rather than panicking.
		code.WriteString("{ use std::io::Write as _;\n")
		fmt.Fprintf(&code, "let _ = writeln!(std::io::stdout().lock(), %q", strings.Join(formats, " "))
		for _, s := range args {
			fmt.Fprintf(&code, ", %s", s)
		}
		code.WriteString(");\n}\n")
	}
	code.WriteString("});\n}\n")
	return code.String(), helper, workerCode.String()
}

func fanInIntSlice(t types.Type) bool {
	if t == nil {
		return false
	}
	s, ok := types.Unalias(t).(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.Int])
}

func (a *boundedChannels) fanInSlice(x ast.Expr, src *types.Var, length int64) (int64, int64, bool) {
	if a.v(x, false) == src {
		return 0, length, true
	}
	sl, ok := ast.Unparen(x).(*ast.SliceExpr)
	if !ok || sl.Slice3 || a.v(sl.X, false) != src {
		return 0, 0, false
	}
	lo, hi := int64(0), length
	if sl.Low != nil {
		lo, ok = a.fanInIndex(sl.Low, src, length, 12)
		if !ok {
			return 0, 0, false
		}
	}
	if sl.High != nil {
		hi, ok = a.fanInIndex(sl.High, src, length, 12)
		if !ok {
			return 0, 0, false
		}
	}
	return lo, hi, 0 <= lo && lo <= hi && hi <= length
}

// This small static index grammar refuses inputs whose intermediate values
// cannot be proved representable (also making verifier arithmetic safe).
func (a *boundedChannels) fanInIndex(x ast.Expr, src *types.Var, length int64, depth int) (int64, bool) {
	if depth == 0 {
		return 0, false
	}
	x = ast.Unparen(x)
	if n, ok := workerConstInt(a.e.p, x); ok {
		return n, -4096 <= n && n <= 4096
	}
	if call, ok := x.(*ast.CallExpr); ok && a.isBuiltin(call.Fun, "len") &&
		len(call.Args) == 1 && a.v(call.Args[0], false) == src {
		return length, true
	}
	b, ok := x.(*ast.BinaryExpr)
	if !ok {
		return 0, false
	}
	l, lok := a.fanInIndex(b.X, src, length, depth-1)
	r, rok := a.fanInIndex(b.Y, src, length, depth-1)
	if !lok || !rok {
		return 0, false
	}
	var n int64
	switch b.Op {
	case token.ADD:
		n = l + r
	case token.SUB:
		n = l - r
	case token.QUO:
		if r == 0 {
			return 0, false
		}
		n = l / r
	default:
		return 0, false
	}
	return n, -4096 <= n && n <= 4096
}

func (a *boundedChannels) fanInWorker(f *types.Func, d *ast.FuncDecl) (string, bool) {
	sig := f.Type().(*types.Signature)
	params := sig.Params()
	if params.Len() != 2 || len(d.Body.List) != 3 {
		return "", false
	}
	in, out := params.At(0), params.At(1)
	ch := boundedChannelType(out.Type())
	if !fanInIntSlice(in.Type()) || ch == nil || ch.Dir() == types.RecvOnly ||
		!types.Identical(ch.Elem(), types.Typ[types.Int]) {
		return "", false
	}
	init, ok := closeWorkerShort(d.Body.List[0])
	if !ok || len(init.Lhs) != 1 {
		return "", false
	}
	acc := a.v(init.Lhs[0], true)
	seed, ok := workerConstInt(a.e.p, init.Rhs[0])
	if acc == nil || !types.Identical(acc.Type(), types.Typ[types.Int]) || !ok {
		return "", false
	}
	loop, ok := d.Body.List[1].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || a.v(loop.X, false) != in || len(loop.Body.List) != 1 {
		return "", false
	}
	key, ok := ast.Unparen(loop.Key).(*ast.Ident)
	item := a.v(loop.Value, true)
	if !ok || key.Name != "_" || item == nil {
		return "", false
	}
	update, ok := loop.Body.List[0].(*ast.AssignStmt)
	if !ok || len(update.Lhs) != 1 || len(update.Rhs) != 1 || a.v(update.Lhs[0], false) != acc {
		return "", false
	}
	expr, ok := a.fanInExpr(update.Rhs[0], map[*types.Var]string{acc: "acc", item: "item"}, 16)
	if !ok {
		return "", false
	}
	switch update.Tok {
	case token.ASSIGN:
	case token.ADD_ASSIGN:
		expr = "acc.wrapping_add(" + expr + ")"
	case token.SUB_ASSIGN:
		expr = "acc.wrapping_sub(" + expr + ")"
	case token.MUL_ASSIGN:
		expr = "acc.wrapping_mul(" + expr + ")"
	default:
		return "", false
	}
	send, ok := d.Body.List[2].(*ast.SendStmt)
	if !ok || a.v(send.Chan, false) != out || a.v(send.Value, false) != acc {
		return "", false
	}
	name := a.e.c.readableName(f, f.Name())
	return fmt.Sprintf("pub fn %s(input: &[i64], sender: std::sync::mpsc::SyncSender<i64>) {\nlet mut acc = %di64;\nfor &item in input { acc = %s; }\nsender.send(acc).expect(\"proved fan-in receiver\");\n}\n", name, seed, expr), true
}

func (a *boundedChannels) fanInExpr(x ast.Expr, values map[*types.Var]string, depth int) (string, bool) {
	if depth == 0 || boundedChannelScalar(a.tv(x)) != types.Typ[types.Int] {
		return "", false
	}
	if n, ok := workerConstInt(a.e.p, x); ok {
		return fmt.Sprintf("(%di64)", n), true
	}
	if v := values[a.v(x, false)]; v != "" {
		return v, true
	}
	b, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok {
		return "", false
	}
	var op string
	switch b.Op {
	case token.ADD:
		op = "wrapping_add"
	case token.SUB:
		op = "wrapping_sub"
	case token.MUL:
		op = "wrapping_mul"
	default:
		return "", false
	}
	l, lok := a.fanInExpr(b.X, values, depth-1)
	r, rok := a.fanInExpr(b.Y, values, depth-1)
	return "(" + l + ")." + op + "(" + r + ")", lok && rok
}
