package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A closed, read-only packet for variadic test helpers. This is not Go's
// general interface ABI: tags never leave the helper, and the only variadic
// forwarding is the unchanged, statically checked diagnostic to its active T.
type testPacket struct {
	format, values *types.Var
	lengths        map[*ast.CallExpr]bool
	compares       map[*ast.BinaryExpr]bool
	diagnostics    map[*ast.CallExpr]bool
}

func argumentIdent(p *Package, x ast.Expr, v *types.Var) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id != nil && p.Info.Uses[id] == v {
		return id
	}
	return nil
}

func (c *Compiler) planTestPacket(p *Package, fn *ast.FuncDecl, sig *types.Signature, handle *types.Var) *testPacket {
	params, results := sig.Params(), sig.Results()
	if sig.TypeParams().Len() != 0 || params.Len() != 3 || params.At(0) != handle ||
		!types.Identical(params.At(1).Type(), types.Typ[types.String]) ||
		results.Len() > 1 || results.Len() == 1 && !types.Identical(results.At(0).Type(), types.Typ[types.Bool]) {
		c.bad(fn.Pos(), "unsupported", "variadic test helper requires (*testing.T, string, ...any) and at most a bool result")
	}
	slice, ok := params.At(2).Type().(*types.Slice)
	if !ok || !types.Identical(slice.Elem(), types.Universe.Lookup("any").Type()) {
		c.bad(fn.Pos(), "unsupported", "variadic test helper requires an exact ...any packet")
	}
	s := &testPacket{
		format: params.At(1), values: params.At(2),
		lengths: map[*ast.CallExpr]bool{}, compares: map[*ast.BinaryExpr]bool{}, diagnostics: map[*ast.CallExpr]bool{},
	}
	allowed := map[*ast.Ident]bool{}
	indexHost := func(x ast.Expr) *ast.Ident {
		if idx, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
			return argumentIdent(p, idx.X, s.values)
		}
		return nil
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BinaryExpr:
			if x.Op == token.EQL || x.Op == token.NEQ {
				l, r := indexHost(x.X), indexHost(x.Y)
				if l != nil && r != nil {
					allowed[l], allowed[r], s.compares[x] = true, true, true
				}
			}
		case *ast.CallExpr:
			switch callee := ast.Unparen(x.Fun).(type) {
			case *ast.Ident:
				if p.Info.Uses[callee] == types.Universe.Lookup("len") && len(x.Args) == 1 {
					if id := argumentIdent(p, x.Args[0], s.values); id != nil {
						allowed[id], s.lengths[x] = true, true
					}
				}
			case *ast.SelectorExpr:
				m := p.Info.Selections[callee]
				if m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil ||
					m.Obj().Pkg().Path() != "testing" || m.Obj().Name() != "Errorf" || !standardTestT(m.Recv()) ||
					argumentIdent(p, callee.X, handle) == nil || !x.Ellipsis.IsValid() || len(x.Args) != 2 {
					break
				}
				msg, vals := argumentIdent(p, x.Args[0], s.format), argumentIdent(p, x.Args[1], s.values)
				if msg != nil && vals != nil {
					allowed[msg], allowed[vals], s.diagnostics[x] = true, true, true
				}
			}
		case *ast.Ident:
			if v, ok := p.Info.Uses[x].(*types.Var); ok && (v == s.format || v == s.values) && !allowed[x] {
				c.bad(x.Pos(), "unsupported", "test packet may only be used in len, indexed equality, or forwarded testing.Errorf")
			}
		}
		return true
	})
	return s
}

func (e Emitter) testPacketExpr(x ast.Expr) string {
	p := e.testPacket
	if p == nil {
		return ""
	}
	values := name(p.values.Name())
	switch n := ast.Unparen(x).(type) {
	case *ast.CallExpr:
		if p.lengths[n] {
			return "(" + values + ".len() as i64)"
		}
		if p.diagnostics[n] {
			return e.testFailure("crate::go_test_packet::format("+name(p.format.Name())+", &"+values+")", false, "")
		}
	case *ast.BinaryExpr:
		if p.compares[n] {
			// Each packet lookup can trap. In Go a sibling index's call
			// can execute before that trap; eagerly indexing in Rust
			// would change which action happens first.
			e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Y}, "test packet comparison mixes calls with potentially trapping operands")
			at := func(x ast.Expr) string {
				i := ast.Unparen(x).(*ast.IndexExpr)
				return "&" + values + "[" + e.index(i.Index) + "]"
			}
			code := "crate::go_test_packet::equal(" + at(n.X) + ", " + at(n.Y) + ")"
			if n.Op == token.NEQ {
				code = "!" + code
			}
			return code
		}
	}
	return ""
}

type packetKind byte

const (
	packetNil    packetKind = '0'
	packetError  packetKind = 'e'
	packetInt    packetKind = 'i'
	packetBool   packetKind = 'b'
	packetString packetKind = 's'
	packetBytes  packetKind = 'x'
)

func (e Emitter) boxTestArgument(x ast.Expr) (packetKind, string) {
	const prefix = "crate::go_test_packet::Value::"
	if e.nilLiteral(x) {
		return packetNil, prefix + "Nil"
	}
	t := types.Default(types.Unalias(e.p.Info.TypeOf(x)))
	if goError(t) {
		// An explicit error(nil) has no dynamic type when boxed in any.
		// This does not admit general conversions to interface error.
		if e.explicitNilError(x) {
			return packetNil, prefix + "Nil"
		}
		return packetError, prefix + "from_error(" + e.eval(x, t) + ")"
	}
	if goBytes(t) {
		return packetBytes, prefix + "Bytes(" + e.eval(x, t) + ")"
	}
	if b, ok := t.(*types.Basic); ok {
		switch {
		case b.Info()&types.IsInteger != 0:
			// Rust uses i64 for both Go int and int64. Go interface
			// equality still requires the original dynamic type.
			return packetInt, prefix + "Number(" + quote(types.Typ[b.Kind()].Name()) + ", (" + e.eval(x, t) + ") as i128)"
		case b.Info()&types.IsBoolean != 0:
			return packetBool, prefix + "Bool(" + e.eval(x, t) + ")"
		case b.Info()&types.IsString != 0:
			return packetString, prefix + "Text(" + e.eval(x, t) + ")"
		}
	}
	e.reject(x, "test packet arguments must be exact builtin integers, strings, bools, []byte, errors, or nil")
	return 0, ""
}

func (e Emitter) packetFormat(x ast.Expr, kinds []packetKind) string {
	f := e.p.Info.Types[x].Value
	if f == nil || f.Kind() != constant.String {
		e.reject(x, "test packet requires a constant diagnostic format")
	}
	s := []byte(constant.StringVal(f))
	const part = "crate::go_test_packet::Part::"
	var literal []byte
	var out []string
	flush := func() {
		if len(literal) == 0 {
			return
		}
		var b strings.Builder
		for _, c := range literal {
			fmt.Fprintf(&b, "%d,", c)
		}
		out = append(out, part+"Lit(&["+b.String()+"])")
		literal = nil
	}
	at := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			literal = append(literal, s[i])
			continue
		}
		i++
		if i == len(s) {
			e.reject(x, "incomplete test packet diagnostic format")
		}
		if s[i] == '%' {
			literal = append(literal, '%')
			continue
		}
		if s[i] == '+' && i+1 < len(s) && s[i+1] == 'v' {
			i++
		}
		if at >= len(kinds) {
			e.reject(x, "test packet diagnostic argument count mismatch")
		}
		k := kinds[at]
		verb := s[i]
		if !(verb == 'v' || verb == 'd' && k == packetInt ||
			verb == 's' && k == packetString || verb == 'q' && (k == packetString || k == packetBytes)) {
			e.reject(x, "unsupported test packet diagnostic format or argument type")
		}
		flush()
		out = append(out, fmt.Sprintf("%sArg(%du8)", part, verb))
		at++
	}
	if at != len(kinds) {
		e.reject(x, "test packet diagnostic argument count mismatch")
	}
	flush()
	return "&[" + strings.Join(out, ", ") + "]"
}

func (e Emitter) emitTestPacketArgs(n *ast.CallExpr) []string {
	if len(n.Args) < 2 || n.Ellipsis.IsValid() || !e.testHandle(n.Args[0]) {
		e.reject(n, "test packet requires the active testing.T, a constant format and direct arguments")
	}
	context := e.testContext
	if context == "" {
		context = "&_g_failed"
	}
	// A packet copies its values only after each source operand has
	// been evaluated in Go's order, not Rust's eager vector order.
	e.checkSiblingTrapOrder(n.Args[2:], "test packet arguments mix calls with potentially trapping operands")
	var values []string
	var kinds []packetKind
	for _, x := range n.Args[2:] {
		k, value := e.boxTestArgument(x)
		kinds, values = append(kinds, k), append(values, value)
	}
	return []string{context, e.packetFormat(n.Args[1], kinds), "vec![" + strings.Join(values, ", ") + "]"}
}

func testPacketRuntimeFor(tagged bool) string {
	if tagged {
		return fmt.Sprintf(testPacketRuntime, "use crate::go_error::{GoError, Value as GoErrorValue};",
			"GoErrorValue", "GoError", "l.same(r)", "e.text().bytes()")
	}
	return fmt.Sprintf(testPacketRuntime, "use std::rc::Rc;",
		"Rc<Str>", "Option<Rc<Str>>", "Rc::ptr_eq(l, r)", "e.bytes()")
}

const testPacketRuntime = `
use crate::go_slice::Slice;
use crate::go_string::{go_quote, Str};
use std::io::Write;
%s

pub(crate) enum Value {
    Nil,
    Number(&'static str, i128),
    Bool(bool),
    Text(Str),
    Bytes(Slice<u8>),
    Error(%s),
}
impl Value {
    pub(crate) fn from_error(error: %s) -> Self {
        error.map_or(Self::Nil, Self::Error)
    }
}
pub(crate) fn equal(left: &Value, right: &Value) -> bool {
    use Value::*;
    match (left, right) {
        (Nil, Nil) => true,
        (Number(lt, l), Number(rt, r)) => lt == rt && l == r,
        (Bool(l), Bool(r)) => l == r,
        (Text(l), Text(r)) => l == r,
        (Error(l), Error(r)) => %s,
        (Bytes(_), Bytes(_)) => panic!("runtime error: comparing uncomparable type []uint8"),
        _ => false,
    }
}

pub(crate) enum Part {
    Lit(&'static [u8]),
    Arg(u8),
}
pub(crate) fn format(parts: &[Part], args: &[Value]) -> Vec<u8> {
    use Value::*;
    let mut out = Vec::new();
    let mut args = args.iter();
    for part in parts {
        let verb = match part {
            Part::Lit(text) => { out.extend_from_slice(text); continue; }
            Part::Arg(v) => *v,
        };
        match (verb, args.next().expect("checked Go test packet")) {
            (b'v', Nil) => out.extend_from_slice(b"<nil>"),
            (b'v' | b'd', Number(_, n)) => write!(&mut out, "{}", n).unwrap(),
            (b'v', Bool(b)) => write!(&mut out, "{}", b).unwrap(),
            (b'v' | b's', Text(s)) => out.extend_from_slice(s.bytes()),
            (b'v', Error(e)) => out.extend_from_slice(%s),
            (b'q', Text(s)) => out.extend(go_quote(s)),
            (b'q', Bytes(s)) => out.extend(go_quote(&Str::new(&s.to_vec()))),
            (b'v', Bytes(s)) => {
                out.push(b'[');
                for (i, b) in s.to_vec().iter().enumerate() {
                    if i != 0 { out.push(b' '); }
                    write!(&mut out, "{}", b).unwrap();
                }
                out.push(b']');
            }
            _ => unreachable!("checked Go test packet format"),
        }
    }
    debug_assert!(args.next().is_none());
    out
}
`
