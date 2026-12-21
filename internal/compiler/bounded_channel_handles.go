package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type sealedHandleKind uint8

const (
	sealedHandleInt sealedHandleKind = iota + 1
	sealedHandleBool
	sealedHandleQueue
)

type sealedHandleValue struct {
	kind   sealedHandleKind
	number int64 // bool is encoded as 0 or 1
	rust   string
	handle *sealedHandleChannel
}

type sealedHandleChannel struct {
	kind     sealedHandleKind
	capacity int
	items    []sealedHandleValue
}

type sealedHandleProof struct {
	owner         *boundedChannels
	code          map[*ast.FuncDecl]string
	active        map[*ast.FuncDecl]bool
	handleSelects int
}

func sealedHandleChannelKind(t types.Type) sealedHandleKind {
	if t == nil {
		return 0
	}
	ch, ok := types.Unalias(t).(*types.Chan)
	if !ok || ch.Dir() != types.SendRecv {
		return 0
	}
	switch types.Unalias(ch.Elem()) {
	case types.Typ[types.Int]:
		return sealedHandleInt
	case types.Typ[types.Bool]:
		return sealedHandleBool
	}
	if inner, ok := types.Unalias(ch.Elem()).(*types.Chan); ok &&
		inner.Dir() == types.SendRecv && types.Identical(inner.Elem(), types.Typ[types.Int]) {
		return sealedHandleQueue
	}
	return 0
}

func sealedHandleRustPayload(kind sealedHandleKind) string {
	switch kind {
	case sealedHandleInt:
		return "i64"
	case sealedHandleBool:
		return "bool"
	case sealedHandleQueue:
		// Go's zero value for this payload is a nil handle, not a new queue.
		return "Option<crate::go_channel::Channel<i64>>"
	}
	return ""
}

func (q *sealedHandleChannel) push(value sealedHandleValue) bool {
	if value.kind != q.kind || len(q.items) >= q.capacity {
		return false
	}
	q.items = append(q.items, value)
	return true
}

func (q *sealedHandleChannel) pop() (sealedHandleValue, bool) {
	if len(q.items) == 0 {
		return sealedHandleValue{}, false
	}
	value := q.items[0]
	q.items = q.items[1:]
	return value, true
}

// The general channel classifier remains scalar-only. This closed matcher
// tracks a finite queue of channel identities in a single executing goroutine.
// It emits code only if every real queue operation is proved in source order.
func (a *boundedChannels) sealedChannelHandles(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	if len(a.funcs) > 6 {
		return nil
	}
	hasCarrier := false
	for _, fn := range a.funcs {
		for _, st := range fn.Body.List {
			if decl, ok := closeWorkerShort(st); ok && len(decl.Lhs) == 1 {
				if v := a.v(decl.Lhs[0], true); v != nil && sealedHandleChannelKind(v.Type()) == sealedHandleQueue {
					hasCarrier = true
					break
				}
			}
		}
	}
	if !hasCarrier {
		return nil
	}
	p := &sealedHandleProof{owner: a, code: map[*ast.FuncDecl]string{}, active: map[*ast.FuncDecl]bool{}}
	if !p.function(main) || p.handleSelects == 0 || len(p.code) != len(a.funcs) {
		return nil
	}
	return p.code
}

type sealedHandleScope map[*types.Var]*sealedHandleChannel

func (p *sealedHandleProof) function(fn *ast.FuncDecl) bool {
	if p.active[fn] || len(fn.Body.List) > 22 {
		return false
	}
	if p.code[fn] != "" {
		// Admitted calls have no parameters and only their own fresh queues.
		return true
	}
	p.active[fn] = true
	defer delete(p.active, fn)
	var body strings.Builder
	scope := sealedHandleScope{}
	for _, st := range fn.Body.List {
		part, ok := p.statement(scope, st)
		if !ok {
			return false
		}
		body.WriteString(part)
	}
	for _, q := range scope {
		if len(q.items) != 0 {
			return false
		}
	}
	a := p.owner
	item := a.e.p.Info.Defs[fn.Name]
	p.code[fn] = fmt.Sprintf("pub fn %s() {\n%s}\n", a.e.c.readableName(item, fn.Name.Name), body.String())
	return true
}

func (p *sealedHandleProof) endpoint(scope sealedHandleScope, x ast.Expr) (*sealedHandleChannel, string, bool) {
	if v := p.owner.v(x, false); v != nil {
		if q := scope[v]; q != nil && q.kind == sealedHandleChannelKind(v.Type()) {
			return q, boundedChannelVar(v), true
		}
	}
	return nil, "", false
}

func (p *sealedHandleProof) bind(scope sealedHandleScope, st ast.Stmt) (string, bool) {
	a := p.owner
	bind, ok := closeWorkerShort(st)
	if !ok || len(bind.Lhs) != 1 || len(scope) == 8 {
		return "", false
	}
	v := a.v(bind.Lhs[0], true)
	if v == nil {
		return "", false
	}
	kind := sealedHandleChannelKind(v.Type())
	if kind == 0 {
		return "", false
	}
	x := ast.Unparen(bind.Rhs[0])
	if q, rust, ok := p.endpoint(scope, x); ok {
		if !types.Identical(v.Type(), a.tv(x)) {
			return "", false
		}
		scope[v] = q
		return fmt.Sprintf("let %s = %s.clone();\n", boundedChannelVar(v), rust), true
	}
	call, ok := x.(*ast.CallExpr)
	if !ok || !a.isBuiltin(call.Fun, "make") || len(call.Args) != 2 ||
		!types.Identical(v.Type(), a.tv(call)) {
		return "", false
	}
	n := a.workerConstantInt(call.Args[1])
	if n < 1 || n > 4 {
		return "", false
	}
	scope[v] = &sealedHandleChannel{kind: kind, capacity: int(n)}
	return fmt.Sprintf("let %s: crate::go_channel::Channel<%s> = crate::go_channel::Channel::new(%d);\n",
		boundedChannelVar(v), sealedHandleRustPayload(kind), n), true
}

func (p *sealedHandleProof) scalar(scope sealedHandleScope, x ast.Expr, depth int) (sealedHandleValue, bool) {
	var value sealedHandleValue
	if depth == 0 {
		return value, false
	}
	a := p.owner
	x = ast.Unparen(x)
	tv := a.e.p.Info.Types[x]
	if tv.Value != nil {
		switch boundedChannelScalar(tv.Type) {
		case types.Typ[types.Int]:
			n, ok := constant.Int64Val(tv.Value)
			return sealedHandleValue{kind: sealedHandleInt, number: n, rust: fmt.Sprintf("(%di64)", n)}, ok
		case types.Typ[types.Bool]:
			value.kind = sealedHandleBool
			if constant.BoolVal(tv.Value) {
				value.number = 1
			}
			value.rust = strconv.FormatBool(value.number != 0)
			return value, true
		}
		return value, false
	}
	switch n := x.(type) {
	case *ast.UnaryExpr:
		switch n.Op {
		case token.ARROW:
			q, rust, ok := p.endpoint(scope, n.X)
			if !ok || q.kind == sealedHandleQueue {
				return value, false
			}
			item, ok := q.pop()
			item.rust = rust + ".recv()"
			return item, ok
		case token.NOT:
			part, ok := p.scalar(scope, n.X, depth-1)
			if !ok || part.kind != sealedHandleBool {
				return value, false
			}
			return sealedHandleValue{kind: sealedHandleBool, number: 1 - part.number, rust: "!(" + part.rust + ")"}, true
		}
	case *ast.BinaryExpr:
		if n.Op != token.EQL && n.Op != token.NEQ {
			return value, false
		}
		left, lok := p.scalar(scope, n.X, depth-1)
		right, rok := p.scalar(scope, n.Y, depth-1)
		if !lok || !rok || left.kind != right.kind {
			return value, false
		}
		value.kind = sealedHandleBool
		if (left.number == right.number) == (n.Op == token.EQL) {
			value.number = 1
		}
		value.rust = fmt.Sprintf("{ let left = %s; let right = %s; left %s right }", left.rust, right.rust, n.Op)
		return value, true
	}
	return value, false
}

func (p *sealedHandleProof) send(scope sealedHandleScope, st *ast.SendStmt) (string, bool) {
	q, rust, ok := p.endpoint(scope, st.Chan)
	if !ok {
		return "", false
	}
	if q.kind == sealedHandleQueue {
		handle, rhs, ok := p.endpoint(scope, st.Value)
		if !ok || handle.kind != sealedHandleInt ||
			!q.push(sealedHandleValue{kind: sealedHandleQueue, handle: handle}) {
			return "", false
		}
		return fmt.Sprintf("%s.send(Some(%s.clone()));\n", rust, rhs), true
	}
	value, ok := p.scalar(scope, st.Value, 8)
	if !ok || !q.push(value) {
		return "", false
	}
	return fmt.Sprintf("%s.send(%s);\n", rust, value.rust), true
}

func (p *sealedHandleProof) assertion(body []ast.Stmt) (string, bool) {
	if len(body) != 1 {
		return "", false
	}
	a := p.owner
	call := closeWorkerCall(body[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !a.isBuiltin(call.Fun, "panic") {
		return "", false
	}
	tv := a.e.p.Info.Types[ast.Unparen(call.Args[0])]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	msg := constant.StringVal(tv.Value)
	if len(msg) > 100 {
		return "", false
	}
	for _, byteVal := range []byte(msg) {
		if byteVal < 0x20 || byteVal > 0x7e {
			return "", false
		}
	}
	return fmt.Sprintf("panic!(\"{}\", %q);\n", msg), true
}

func (p *sealedHandleProof) selectSend(scope sealedHandleScope, st *ast.SelectStmt) (string, bool) {
	if len(st.Body.List) != 2 {
		return "", false
	}
	var send *ast.SendStmt
	var defaultBody string
	foundDefault := false
	for _, row := range st.Body.List {
		cl, ok := row.(*ast.CommClause)
		if !ok {
			return "", false
		}
		if cl.Comm == nil && !foundDefault {
			foundDefault = true
			if len(cl.Body) != 0 {
				defaultBody, ok = p.assertion(cl.Body)
				if !ok {
					return "", false
				}
			}
			continue
		}
		if send != nil || len(cl.Body) != 0 {
			return "", false
		}
		send, ok = cl.Comm.(*ast.SendStmt)
		if !ok {
			return "", false
		}
	}
	if send == nil || !foundDefault {
		return "", false
	}
	rx := closeWorkerRecv(send.Chan)
	if rx == nil {
		return "", false
	}
	carrier, rust, ok := p.endpoint(scope, rx.X)
	if !ok || carrier.kind != sealedHandleQueue {
		return "", false
	}
	held, ok := carrier.pop() // Go evaluates this receive before choosing the arm.
	if !ok || held.handle == nil || held.handle.kind != sealedHandleInt {
		return "", false
	}
	value, ok := p.scalar(scope, send.Value, 8)
	if !ok || !held.handle.push(value) {
		return "", false
	}
	p.handleSelects++
	return fmt.Sprintf("{\nlet target = %s.recv().expect(\"proved queued channel\");\nlet value = %s;\nif target.can_send() {\ntarget.send(value);\n} else {\n%s}\n}\n",
		rust, value.rust, defaultBody), true
}

func (p *sealedHandleProof) statement(scope sealedHandleScope, st ast.Stmt) (string, bool) {
	switch n := st.(type) {
	case *ast.AssignStmt:
		return p.bind(scope, n)
	case *ast.SendStmt:
		return p.send(scope, n)
	case *ast.SelectStmt:
		return p.selectSend(scope, n)
	case *ast.IfStmt:
		if n.Init != nil || n.Else != nil {
			return "", false
		}
		fail, ok := p.assertion(n.Body.List)
		if !ok {
			return "", false
		}
		value, ok := p.scalar(scope, n.Cond, 8)
		if !ok || value.kind != sealedHandleBool || value.number != 0 {
			return "", false
		}
		return fmt.Sprintf("if %s {\n%s}\n", value.rust, fail), true
	case *ast.ExprStmt:
		call := closeWorkerCall(st)
		if call == nil || call.Ellipsis.IsValid() {
			return "", false
		}
		a := p.owner
		if f, ok := workerUse(a.e.p, call.Fun).(*types.Func); ok && len(call.Args) == 0 {
			if fn := a.funcs[f]; fn != nil && f.Name() != "main" && p.function(fn) {
				return fmt.Sprintf("crate::%s();\n", a.e.c.layoutPackageMember(a.e.p.ImportPath, f, f.Name())), true
			}
		}
		if len(call.Args) > 4 || !plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, call)) {
			return "", false
		}
		var body strings.Builder
		body.WriteString("{\n")
		args, fields := []string{}, []string{}
		for i, arg := range call.Args {
			value, ok := p.scalar(scope, arg, 8)
			if !ok {
				return "", false
			}
			name := fmt.Sprintf("part_%d", i)
			fmt.Fprintf(&body, "let %s = %s;\n", name, value.rust)
			args, fields = append(args, name), append(fields, "{}")
		}
		fmt.Fprintf(&body, "crate::go_channel::write_line(format!(%q", strings.Join(fields, " ")+"\n")
		for _, arg := range args {
			fmt.Fprintf(&body, ", %s", arg)
		}
		body.WriteString(").as_bytes());\n}\n")
		return body.String(), true
	}
	return "", false
}
