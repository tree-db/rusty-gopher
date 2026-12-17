package main

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// FormatInt's entire accepted contract here is signed int64 to ASCII
// decimal. Nonconstant and other bases must not silently use this adapter.
func (e Emitter) formatInt10(n *ast.CallExpr, s *ast.SelectorExpr, pkg *types.Package) string {
	f, ok := e.p.Info.Uses[s.Sel].(*types.Func)
	if !ok || f.Pkg() != pkg || f.Name() != "FormatInt" || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "expected exact standard strconv.FormatInt call")
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int64]) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		e.reject(n, "unexpected standard strconv.FormatInt signature")
	}
	x := e.p.Info.Types[n.Args[1]].Value
	if x == nil || x.Kind() != constant.Int || x.ExactString() != "10" {
		e.reject(n.Args[1], "strconv.FormatInt requires constant decimal base 10")
	}
	e.checkSiblingTrapOrder(n.Args, "FormatInt arguments mix calls with potentially trapping operands")
	e.c.usesFormatInt10 = true
	return "crate::go_string::format_i64_decimal(" + e.eval(n.Args[0], types.Typ[types.Int64]) + ")"
}

func (c *Compiler) emitFormatInt10() {
	if !c.usesFormatInt10 {
		return
	}
	c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], []byte(formatInt10Runtime)...)
	c.files["go2rust-formatint.json"] = []byte("{\n  \"stdlib\": \"strconv.FormatInt\",\n  \"argument\": \"int64\",\n  \"constant_base\": 10,\n  \"encoding\": \"ASCII decimal\"\n}\n")
}

const formatInt10Runtime = `
pub(crate) fn format_i64_decimal(value: i64) -> Str {
    // A signed decimal i64 has at most nineteen digits plus its sign.
    // Use unsigned magnitude so i64::MIN is exact, with no scratch heap String.
    let mut digits = [0u8; 20];
    let mut at = digits.len();
    let mut n = value.unsigned_abs();
    loop {
        at -= 1;
        digits[at] = b'0' + (n % 10) as u8;
        n /= 10;
        if n == 0 {
            break;
        }
    }
    if value < 0 {
        at -= 1;
        digits[at] = b'-';
    }
    Str::new(&digits[at..])
}
`
