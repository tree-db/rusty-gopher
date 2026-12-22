package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type boundedQueue struct {
	capacity, count int
	closed          bool
}
type boundedChannels struct {
	e      Emitter
	funcs  map[*types.Func]*ast.FuncDecl
	code   map[*ast.FuncDecl]string
	stack  map[*ast.FuncDecl]bool
	visits int
}
type boundedChannelScope struct {
	q    map[*types.Var]*boundedQueue
	live map[*types.Var]bool
}

func (s boundedChannelScope) child() boundedChannelScope {
	r := boundedChannelScope{map[*types.Var]*boundedQueue{}, map[*types.Var]bool{}}
	for k, v := range s.q {
		r.q[k] = v
	}
	for k, v := range s.live {
		r.live[k] = v
	}
	return r
}
func boundedChannelScalar(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	switch types.Unalias(t) {
	case types.Typ[types.String], types.Typ[types.UntypedString]:
		return types.Typ[types.String]
	case types.Typ[types.Int], types.Typ[types.UntypedInt]:
		return types.Typ[types.Int]
	case types.Typ[types.Bool], types.Typ[types.UntypedBool]:
		return types.Typ[types.Bool]
	}
	return nil
}
func boundedChannelType(t types.Type) *types.Chan {
	if t == nil {
		return nil
	}
	q, _ := types.Unalias(t).(*types.Chan)
	if q == nil || boundedChannelScalar(q.Elem()) == nil {
		return nil
	}
	return q
}

// A type that occurs only in a statically deferred debug argument is not
// evidence that this command creates, sends on, or receives from a channel.
// Return the old syntax marker and separately report any channel surface
// outside those precise, pure conversions.
func (e Emitter) boundedChannelDiscovery(f *ast.File) (syntax, other bool) {
	consumed := map[ast.Expr]bool{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil || fn.Type.TypeParams != nil {
			continue
		}
		obj, ok := e.p.Info.Defs[fn.Name].(*types.Func)
		if !ok {
			continue
		}
		sig := obj.Type().(*types.Signature)
		named := false
		for i := 0; i < sig.Results().Len(); i++ {
			named = named || sig.Results().At(i).Name() != ""
		}
		if named {
			continue
		}
		for d := range directStaticDeferFrame(fn.Body).own {
			call := d.Call
			if call.Ellipsis.IsValid() ||
				!e.staticCleanupBuiltin(call.Fun, "print") && !e.staticCleanupBuiltin(call.Fun, "println") {
				continue
			}
			for _, arg := range call.Args {
				conv, ok := ast.Unparen(arg).(*ast.CallExpr)
				if ok && e.deferredDebugNil(arg) != "" {
					if _, isChan := ast.Unparen(conv.Fun).(*ast.ChanType); isChan {
						consumed[arg] = true
					}
				}
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok && consumed[x] {
			syntax = true
			return false
		}
		switch x := n.(type) {
		case *ast.ChanType:
			syntax, other = true, true
		case *ast.SendStmt, *ast.SelectStmt:
			other = true
		case *ast.UnaryExpr:
			other = other || x.Op == token.ARROW
		}
		if x, ok := n.(ast.Expr); ok && !other {
			if t := e.p.Info.TypeOf(x); t != nil {
				_, other = t.Underlying().(*types.Chan)
			}
		}
		return !syntax || !other
	})
	return
}

func (c *Compiler) collectBoundedChannels() {
	if len(c.pkgs) != 1 || c.pkgs["fmt"] != nil {
		return
	}
	for k, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			return
		}
		if c.collectBoundedReceiveDestinations(p) {
			return
		}
		var seen, other bool
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			syntax, live := e.boundedChannelDiscovery(f)
			seen, other = seen || syntax, other || live
		}
		if !seen || !other {
			return
		}
		a := &boundedChannels{e: Emitter{c: c, p: p}, funcs: map[*types.Func]*ast.FuncDecl{}, code: map[*ast.FuncDecl]string{}, stack: map[*ast.FuncDecl]bool{}}
	// Try the sealed record endpoint before the identifier-only command
	// collector rejects type declarations. A failed proof changes nothing.
	if len(p.Files) == 1 && c.rustLayout == nil {
		f := p.Files[0]
		physical := c.fs.File(f.Pos())
		ordinary := physical != nil && !strings.HasSuffix(physical.Name(), "_test.go")
		for _, g := range f.Comments {
			for _, comment := range g.List {
				ordinary = ordinary && !strings.HasPrefix(comment.Text, "//go:")
			}
		}
		if ordinary {
			if plan := a.proveBoundedSignalField(f); plan != nil {
				c.boundedSignalFieldPlan = plan
				c.boundedChannelCode = map[*ast.FuncDecl]string{plan.main: plan.mainRust(a.e)}
				return
			}
		}
	}
		var main *ast.FuncDecl
		for _, f := range p.Files {
			file := c.fs.File(f.Pos())
			if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
				a.bad(f, "tests are outside the closed command")
			}
			for _, g := range f.Comments {
				for _, x := range g.List {
					if strings.HasPrefix(x.Text, "//go:") {
						a.bad(f, "Go directives are outside the closed command")
					}
				}
			}
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.GenDecl:
					if d.Tok != token.IMPORT {
						a.bad(d, "package globals are outside the closed command")
					}
					for _, spec := range d.Specs {
						if spec.(*ast.ImportSpec).Path.Value != "\"fmt\"" {
							a.bad(spec, "only stock fmt is admitted")
						}
					}
				case *ast.FuncDecl:
					obj, ok := p.Info.Defs[d.Name].(*types.Func)
					if !ok || d.Recv != nil || d.Body == nil || d.Type.TypeParams != nil || d.Name.Name == "init" || d.Name.Name == "_" || obj.Exported() {
						a.bad(d, "only private direct helpers and main are admitted")
					}
					s := obj.Type().(*types.Signature)
					if s.Variadic() || s.Results().Len() != 0 {
						a.bad(d, "helpers may not return or accept variadic arguments")
					}
					a.funcs[obj] = d
					if d.Name.Name == "main" {
						main = d
					}
				}
			}
		}
		if main == nil {
			return
		}
		if code := a.oneShotWorker(main); code != "" {
			a.code[main] = code
		} else if code, helper, worker := a.namedScalarWorker(main); code != "" {
			a.code[main], a.code[helper] = code, worker
		} else if code, helper, worker := a.intProducerCloseDrain(main); code != "" {
			a.code[main], a.code[helper] = code, worker
		} else if code, helper, worker := a.intDisjointCancelSelect(main); code != "" {
			a.code[main], a.code[helper] = code, worker
		} else if code := a.closeAckWorker(main); code != "" {
			a.code[main] = code
		} else if code, helper, worker := a.intSliceFanIn(main); code != "" {
			a.code[main], a.code[helper] = code, worker
		} else if code := a.literalIntExchange(main); code != "" {
			a.code[main] = code
		} else if code := a.sealedChannelHandles(main); code != nil {
			a.code = code
		} else if code := a.sealedReceiveStatus(main); code != nil {
			a.code = code
		} else {
			a.fun(main, nil)
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && a.code[fn] == "" {
					a.bad(fn, "helper not reached by the closed command")
				}
			}
		}
		c.boundedChannelCode = a.code
	}
}

func (a *boundedChannels) bad(n ast.Node, why string) { a.e.reject(n, "bounded channel proof: "+why) }
func (a *boundedChannels) tv(x ast.Expr) types.Type   { return a.e.p.Info.TypeOf(x) }
func (a *boundedChannels) v(x ast.Expr, def bool) *types.Var {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok && id.Name != "_" {
		if def {
			o, _ := a.e.p.Info.Defs[id].(*types.Var)
			return o
		}
		o, _ := a.e.p.Info.Uses[id].(*types.Var)
		return o
	}
	return nil
}
func (a *boundedChannels) isBuiltin(f ast.Expr, n string) bool {
	id, ok := ast.Unparen(f).(*ast.Ident)
	return ok && a.e.p.Info.Uses[id] == types.Universe.Lookup(n)
}
func boundedChannelVar(v *types.Var) string { return fmt.Sprintf("_g_ch_var_%d", v.Pos()) }
func boundedChannelRustType(t types.Type) string {
	switch boundedChannelScalar(t) {
	case types.Typ[types.String]:
		return "crate::go_string::Str"
	case types.Typ[types.Int]:
		return "i64"
	case types.Typ[types.Bool]:
		return "bool"
	}
	if q := boundedChannelType(t); q != nil {
		return "crate::go_channel::Channel<" + boundedChannelRustType(q.Elem()) + ">"
	}
	return ""
}
func (a *boundedChannels) handle(s boundedChannelScope, x ast.Expr) (*boundedQueue, string) {
	v := a.v(x, false)
	if q := s.q[v]; q != nil {
		return q, boundedChannelVar(v)
	}
	a.bad(x, "channel must be a known, nonescaping allocation or alias")
	return nil, ""
}
func (a *boundedChannels) scalar(s boundedChannelScope, x ast.Expr, allowReceive bool) string {
	if boundedChannelScalar(a.tv(x)) == nil {
		a.bad(x, "only builtin string, bool and int values are admitted")
	}
	x = ast.Unparen(x)
	if tv := a.e.p.Info.Types[x]; tv.Value != nil {
		return a.e.constant(tv, x, boundedChannelScalar(tv.Type))
	}
	if v := a.v(x, false); s.live[v] {
		return boundedChannelVar(v) + ".clone()"
	}
	if r, ok := x.(*ast.UnaryExpr); ok && r.Op == token.ARROW && allowReceive {
		q, h := a.handle(s, r.X)
		a.recv(q, r)
		return h + ".recv()"
	}
	a.bad(x, "scalar operand must be a constant, an immutable local, or a proved receive")
	return ""
}
func (a *boundedChannels) recv(q *boundedQueue, n ast.Node) {
	if q.count > 0 {
		q.count--
		return
	}
	if !q.closed {
		a.bad(n, "receive would block")
	}
}
func (a *boundedChannels) send(q *boundedQueue, n ast.Node) {
	if q.closed || q.count >= q.capacity {
		a.bad(n, "send would panic or block")
	}
	q.count++
}
func (a *boundedChannels) print(s boundedChannelScope, call *ast.CallExpr, allowReceive bool) string {
	if call.Ellipsis.IsValid() || !plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, call)) {
		a.bad(call, "only direct stock fmt.Println is admitted")
	}
	var b strings.Builder
	b.WriteString("{\n")
	for i, x := range call.Args {
		fmt.Fprintf(&b, "let _g_ch_arg_%d = %s;\n", i, a.scalar(s, x, allowReceive))
	}
	b.WriteString("let mut _g_ch_line = Vec::new();\n")
	for i, x := range call.Args {
		if i != 0 {
			b.WriteString("_g_ch_line.push(b' ');\n")
		}
		op := ".to_string().as_bytes()"
		if boundedChannelScalar(a.tv(x)) == types.Typ[types.String] {
			op = ".bytes()"
		}
		fmt.Fprintf(&b, "_g_ch_line.extend_from_slice(_g_ch_arg_%d%s);\n", i, op)
	}
	b.WriteString("_g_ch_line.push(b'\\n');\ncrate::go_channel::write_line(&_g_ch_line);\n}\n")
	return b.String()
}
func (a *boundedChannels) purePrints(s boundedChannelScope, body []ast.Stmt) string {
	var b strings.Builder
	for _, st := range body {
		if n, ok := st.(*ast.ExprStmt); ok {
			if call, ok := ast.Unparen(n.X).(*ast.CallExpr); ok {
				b.WriteString(a.print(s, call, false))
				continue
			}
		}
		a.bad(st, "range and select bodies may only print side-effect-free scalar arguments")
	}
	return b.String()
}
func (a *boundedChannels) fun(d *ast.FuncDecl, values []*boundedQueue) {
	a.visits++
	if a.stack[d] || a.visits > 256 {
		a.bad(d, "recursive or unbounded helper calls are outside the closed command")
	}
	a.stack[d] = true
	defer delete(a.stack, d)
	s := boundedChannelScope{map[*types.Var]*boundedQueue{}, map[*types.Var]bool{}}
	sig := a.e.p.Info.Defs[d.Name].(*types.Func).Type().(*types.Signature)
	params := sig.Params()
	if params.Len() != len(values) {
		a.bad(d, "invalid helper arity")
	}
	var args []string
	for i := 0; i < params.Len(); i++ {
		v := params.At(i)
		typ := boundedChannelRustType(v.Type())
		if typ == "" || v.Name() == "" || v.Name() == "_" {
			a.bad(d, "unsupported helper parameter")
		}
		if boundedChannelType(v.Type()) != nil {
			if values[i] == nil {
				a.bad(d, "unproved channel parameter")
			}
			s.q[v] = values[i]
		} else {
			s.live[v] = true
		}
		args = append(args, boundedChannelVar(v)+": "+typ)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s(%s) {\n", name(d.Name.Name), strings.Join(args, ", "))
	for _, st := range d.Body.List {
		b.WriteString(a.stmt(s, st))
	}
	b.WriteString("}\n")
	code := b.String()
	if old := a.code[d]; old != "" && old != code {
		a.bad(d, "helper generated differently across call sites")
	}
	a.code[d] = code
}
func (a *boundedChannels) stmt(s boundedChannelScope, st ast.Stmt) string {
	switch n := st.(type) {
	case *ast.EmptyStmt:
		return ""
	case *ast.AssignStmt:
		if discarded := a.discardZeroChannel(n); discarded != "" {
			return discarded
		}
		if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
			a.bad(n, "only fresh single local bindings are admitted")
		}
		v := a.v(n.Lhs[0], true)
		if v == nil {
			a.bad(n, "binding must introduce a nonblank local")
		}
		x := ast.Unparen(n.Rhs[0])
		var result string
		if boundedChannelType(v.Type()) != nil {
			if call, ok := x.(*ast.CallExpr); ok && a.isBuiltin(call.Fun, "make") && len(call.Args) >= 1 && len(call.Args) <= 2 {
				var capacity int64
				if len(call.Args) == 2 {
					val := a.e.p.Info.Types[call.Args[1]].Value
					var ok bool
					if val != nil && val.Kind() == constant.Int {
						capacity, ok = constant.Int64Val(val)
					}
					if !ok || capacity < 0 || capacity > 64 {
						a.bad(call, "capacity must be a constant in 0..64")
					}
				}
				s.q[v] = &boundedQueue{capacity: int(capacity)}
				result = fmt.Sprintf("crate::go_channel::Channel::new(%d)", capacity)
			} else {
				q, h := a.handle(s, x)
				s.q[v] = q
				result = h + ".clone()"
			}
		} else {
			result = a.scalar(s, x, true)
			s.live[v] = true
		}
		return fmt.Sprintf("let %s: %s = %s;\n", boundedChannelVar(v), boundedChannelRustType(v.Type()), result)
	case *ast.SendStmt:
		q, h := a.handle(s, n.Chan)
		if elem := boundedChannelType(a.tv(n.Chan)).Elem(); boundedChannelScalar(a.tv(n.Value)) != boundedChannelScalar(elem) {
			a.bad(n, "send operand type is outside the scalar bridge")
		}
		v := a.scalar(s, n.Value, true)
		a.send(q, n)
		return "{ let _g_ch_value = " + v + "; " + h + ".send(_g_ch_value); }\n"
	case *ast.ExprStmt:
		call, ok := ast.Unparen(n.X).(*ast.CallExpr)
		if !ok {
			a.bad(n, "unsupported expression statement")
		}
		if a.isBuiltin(call.Fun, "close") {
			if len(call.Args) != 1 {
				a.bad(call, "close arity")
			}
			q, h := a.handle(s, call.Args[0])
			if q.closed {
				a.bad(call, "double close would panic")
			}
			q.closed = true
			return h + ".close();\n"
		}
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
			if f, ok := a.e.p.Info.Uses[id].(*types.Func); ok && a.funcs[f] != nil && f.Name() != "main" {
				sig := f.Type().(*types.Signature)
				if call.Ellipsis.IsValid() || sig.Params().Len() != len(call.Args) {
					a.bad(call, "helper must receive direct arguments")
				}
				var args []string
				vals := make([]*boundedQueue, len(call.Args))
				for i, x := range call.Args {
					if boundedChannelType(sig.Params().At(i).Type()) != nil {
						q, h := a.handle(s, x)
						vals[i] = q
						args = append(args, h+".clone()")
					} else {
						args = append(args, a.scalar(s, x, true))
					}
				}
				a.fun(a.funcs[f], vals)
				return "crate::" + packageName(a.e.p.ImportPath) + "::" + name(f.Name()) + "(" + strings.Join(args, ", ") + ");\n"
			}
		}
		return a.print(s, call, true)
	case *ast.RangeStmt:
		q, h := a.handle(s, n.X)
		if !q.closed || n.Value != nil || n.Tok != token.DEFINE {
			a.bad(n, "range must drain a closed channel into one fresh local")
		}
		v := a.v(n.Key, true)
		if v == nil {
			a.bad(n, "range binding must be a nonblank local")
		}
		inner := s.child()
		inner.live[v] = true
		body := a.purePrints(inner, n.Body.List)
		q.count = 0
		return "while let Some(" + boundedChannelVar(v) + ") = " + h + ".drain() {\n" + body + "}\n"
	case *ast.SelectStmt:
		return a.selectStmt(s, n)
	}
	a.bad(st, "unsupported control flow or potential channel escape")
	return ""
}

type boundedSelectArm struct {
	q            *boundedQueue
	ready        bool
	send         bool
	blankDiscard bool
	head, body   string
}

// An assertion in a proved inactive discard arm (or its untaken default)
// is retained without admitting a new diagnostic on any executable branch.
func (a *boundedChannels) selectBody(s boundedChannelScope, body []ast.Stmt, inactiveDiscard bool) string {
	if inactiveDiscard && len(body) == 1 {
		call := closeWorkerCall(body[0])
		if call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 1 && a.isBuiltin(call.Fun, "panic") {
			tv := a.e.p.Info.Types[ast.Unparen(call.Args[0])]
			if tv.Value != nil && tv.Value.Kind() == constant.String {
				msg := constant.StringVal(tv.Value)
				if len(msg) <= 100 && strings.IndexFunc(msg, func(r rune) bool { return r < ' ' || r > '~' }) == -1 {
					return fmt.Sprintf("::std::panic!(\"{}\", %q);\n", msg)
				}
			}
		}
	}
	return a.purePrints(s, body)
}

func (a *boundedChannels) selectStmt(s boundedChannelScope, n *ast.SelectStmt) string {
	var prep strings.Builder
	var def *ast.CommClause
	var arms []boundedSelectArm
	for _, raw := range n.Body.List {
		cl := raw.(*ast.CommClause)
		if cl.Comm == nil {
			def = cl
			continue
		}
		i := len(arms)
		f := boundedSelectArm{}
		h := fmt.Sprintf("_g_ch_sel_%d", i)
		inner := s.child()
		switch c := cl.Comm.(type) {
		case *ast.SendStmt:
			q, id := a.handle(s, c.Chan)
			if q.closed {
				a.bad(c, "select send on a closed channel would panic")
			}
			if elem := boundedChannelType(a.tv(c.Chan)).Elem(); boundedChannelScalar(a.tv(c.Value)) != boundedChannelScalar(elem) {
				a.bad(c, "select send operand is outside the scalar bridge")
			}
			value := fmt.Sprintf("_g_ch_sel_val_%d", i)
			fmt.Fprintf(&prep, "let %s = %s.clone();\nlet %s = %s;\n", h, id, value, a.scalar(s, c.Value, false))
			f.q, f.ready, f.send = q, q.count < q.capacity, true
			f.head = h + ".can_send()"
			f.body = h + ".send(" + value + ");\n"
		case *ast.AssignStmt:
			if len(c.Lhs) != 1 || len(c.Rhs) != 1 {
				a.bad(c, "select receive must make one fresh local")
			}
			lhs, _ := c.Lhs[0].(*ast.Ident)
			f.blankDiscard = c.Tok == token.ASSIGN && lhs != nil && lhs.Name == "_"
			if c.Tok != token.DEFINE && !f.blankDiscard {
				a.bad(c, "select receive must make one fresh local")
			}
			v := a.v(c.Lhs[0], true)
			r, ok := ast.Unparen(c.Rhs[0]).(*ast.UnaryExpr)
			if !ok || r.Op != token.ARROW || (v == nil && !f.blankDiscard) {
				a.bad(c, "unsupported receive arm")
			}
			q, id := a.handle(s, r.X)
			fmt.Fprintf(&prep, "let %s = %s.clone();\n", h, id)
			f.q, f.ready = q, q.count > 0 || q.closed
			f.head = h + ".can_recv()"
			if f.blankDiscard {
				f.body = "let _ = " + h + ".recv();\n"
			} else {
				f.body = "let " + boundedChannelVar(v) + " = " + h + ".recv();\n"
				inner.live[v] = true
			}
		case *ast.ExprStmt:
			r, ok := ast.Unparen(c.X).(*ast.UnaryExpr)
			if !ok || r.Op != token.ARROW {
				a.bad(c, "unsupported select expression")
			}
			q, id := a.handle(s, r.X)
			fmt.Fprintf(&prep, "let %s = %s.clone();\n", h, id)
			f.q, f.ready = q, q.count > 0 || q.closed
			f.head = h + ".can_recv()"
			f.body = "let _ = " + h + ".recv();\n"
		default:
			a.bad(cl, "unsupported select arm")
		}
		f.body += a.selectBody(inner, cl.Body, f.blankDiscard && !f.ready)
		arms = append(arms, f)
	}
	chosen := -1
	for i, f := range arms {
		if f.ready {
			if chosen != -1 {
				a.bad(n, "multiple select cases are ready")
			}
			chosen = i
		}
	}
	if chosen == -1 && def == nil {
		a.bad(n, "select would block")
	}
	if chosen >= 0 {
		f := arms[chosen]
		if f.send {
			a.send(f.q, n)
		} else {
			a.recv(f.q, n)
		}
	}
	var code strings.Builder
	code.WriteString("{\n" + prep.String())
	for i, f := range arms {
		if i != 0 {
			code.WriteString(" else ")
		}
		code.WriteString("if " + f.head + " {\n" + f.body + "}")
	}
	if def != nil {
		if len(arms) != 0 {
			code.WriteString(" else {\n")
		}
		code.WriteString(a.selectBody(s, def.Body, chosen >= 0 && arms[chosen].blankDiscard))
		if len(arms) != 0 {
			code.WriteString("}\n")
		}
	}
	code.WriteString("\n}\n")
	return code.String()
}

const boundedChannelRuntime = `
use std::cell::RefCell;
use std::collections::VecDeque;
use std::io::Write as _;
use std::rc::Rc;

struct Queue<T> {
    capacity: usize,
    values: VecDeque<T>,
    closed: bool,
}

#[derive(Clone)]
pub struct Channel<T>(Rc<RefCell<Queue<T>>>);

impl<T: Default> Channel<T> {
    pub fn new(capacity: usize) -> Self {
        Self(Rc::new(RefCell::new(Queue {capacity, values: VecDeque::with_capacity(capacity), closed: false})))
    }

    pub fn can_send(&self) -> bool {
        let q = self.0.borrow();
        !q.closed && q.values.len() < q.capacity
    }

    pub fn can_recv(&self) -> bool {
        let q = self.0.borrow();
        q.closed || !q.values.is_empty()
    }

    pub fn send(&self, value: T) {
        let mut q = self.0.borrow_mut();
        assert!(!q.closed && q.values.len() < q.capacity, "violated compiled channel send proof");
        q.values.push_back(value);
    }

    pub fn recv(&self) -> T {
        let mut q = self.0.borrow_mut();
        if let Some(value) = q.values.pop_front() { value }
        else {
            assert!(q.closed, "violated compiled channel receive proof");
            T::default()
        }
    }

    pub fn recv_status(&self) -> (T, bool) {
        let mut q = self.0.borrow_mut();
        if let Some(value) = q.values.pop_front() { (value, true) }
        else {
            assert!(q.closed, "violated compiled channel receive proof");
            (T::default(), false)
        }
    }

    pub fn close(&self) {
        let mut q = self.0.borrow_mut();
        assert!(!q.closed, "violated compiled channel close proof");
        q.closed = true;
    }

    pub fn drain(&self) -> Option<T> {
        let mut q = self.0.borrow_mut();
        assert!(q.closed, "violated compiled channel range proof");
        q.values.pop_front()
    }
}

pub fn write_line(line: &[u8]) {
    let _ = std::io::stdout().lock().write_all(line);
}
`
