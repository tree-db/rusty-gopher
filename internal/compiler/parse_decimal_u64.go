package compiler

import (
	"go/ast"
	"go/constant"
)

func (e Emitter) isDecimalUint64Call(call *ast.CallExpr) bool {
	if len(call.Args) != 3 || call.Ellipsis.IsValid() {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "strconv" || f.Name() != "ParseUint" ||
		f.Pkg().Scope().Lookup("ParseUint") != f || e.c.pkgs["strconv"] != nil {
		return false
	}
	constantArg := func(x ast.Expr, want int64) bool {
		v := e.p.Info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return false
		}
		n, ok := constant.Int64Val(v)
		return ok && n == want
	}
	return constantArg(call.Args[1], 10) && constantArg(call.Args[2], 64)
}

func (c *Compiler) collectDecimalUint64Order() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok {
					// A folded expression never emits its children. Still
					// preflight syntactically emitted short-circuit RHS code.
					if tv := p.Info.Types[x]; tv.IsType() || tv.Value != nil {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok && e.isDecimalUint64Call(call) {
					c.decimalUint64Order = true
				}
				return !c.decimalUint64Order
			})
			if c.decimalUint64Order {
				return
			}
		}
	}
}

// Go explicit base 10 rejects signs, prefixes and underscores. Check the
// current byte before checking overflow for that digit, and return the range
// error immediately if a valid digit overflows; a later invalid byte cannot
// change that result. Using Rust's whole-string parser would change this
// ordering for malformed byte input, and permit an initial plus sign.
const parseUintDecimal64Runtime = `
pub fn parse_uint64_decimal(src: Str) -> (u64, Option<Rc<Str>>) {
    fn err(src: &Str, why: &[u8]) -> Option<Rc<Str>> {
        let mut out = b"strconv.ParseUint: parsing ".to_vec();
        out.extend(crate::go_string::go_quote(src));
        out.extend_from_slice(b": ");
        out.extend_from_slice(why);
        Some(Rc::new(Str::new(&out)))
    }
    let mut n = 0u64;
    if src.bytes().is_empty() { return (0, err(&src,b"invalid syntax")); }
    for &b in src.bytes() {
        if !b.is_ascii_digit() { return (0, err(&src,b"invalid syntax")); }
        let d = (b-b'0') as u64;
        match n.checked_mul(10).and_then(|v| v.checked_add(d)) {
            Some(next) => n = next,
            None => return (u64::MAX, err(&src,b"value out of range")),
        }
    }
    (n,None)
}
`
