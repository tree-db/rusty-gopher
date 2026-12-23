package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Only exact builtin integer implementations reach fmtUnicode. A named
// integer may instead dispatch a user Formatter even for the same verb.
func exactCodePointInteger(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() != types.Uintptr && b.Info()&types.IsInteger != 0
}

// Recognize a total, callback-free named byte Error method by typed source,
// not package name. The receiver conversion cannot trap, and the one bare
// %#U consumes only that converted integer. Literal text and %% are fine.
func totalByteErrorText(c *Compiler, p *Package, x ast.Expr, recv *types.Var) bool {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 2 {
		return false
	}
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Sprintf" {
		return false
	}
	format := p.Info.Types[n.Args[0]].Value
	arg, ok := ast.Unparen(n.Args[1]).(*ast.CallExpr)
	if format == nil || format.Kind() != constant.String || !ok ||
		arg.Ellipsis.IsValid() || len(arg.Args) != 1 || !p.Info.Types[arg.Fun].IsType() ||
		!exactCodePointInteger(p.Info.TypeOf(arg)) {
		return false
	}
	id, ok := ast.Unparen(arg.Args[0]).(*ast.Ident)
	if !ok || p.Info.ObjectOf(id) != recv {
		return false
	}
	text, count := constant.StringVal(format), 0
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		start := i + 1
		d, issue := readFormatDirective(text, start, false)
		if issue != "" {
			return false
		}
		i = d.end
		if d.verb == '%' {
			continue
		}
		if d.verb != 'U' {
			if !c.wallCalendarUTCProfile || !plainStockByteRuneDirective(d, start, p.Info.TypeOf(arg)) {
				return false
			}
		}
		count++
	}
	return count == 1
}

const sharpUnicodeRuntime = `
pub(crate) fn append_sharp_unicode(out: &mut Vec<u8>, value: u64) {
    use std::io::Write as _;
    write!(out, "U+{:04X}", value).unwrap();
    if let Ok(cp) = u32::try_from(value) {
        if is_go_print(cp) {
            if let Some(ch) = char::from_u32(cp) {
                out.extend_from_slice(b" '");
                out.extend_from_slice(ch.encode_utf8(&mut [0u8; 4]).as_bytes());
                out.push(b'\'');
            }
        }
    }
}
`

// Values kept inline through the existing integer tag. Casting only behind
// the matching tag is exact and cannot truncate a different Go type.
const taggedByteErrorRuntime = `
pub(crate) fn new_byte(id: u32, value: u8) -> GoError {
    new_int(id, i64::from(value))
}

pub(crate) fn as_byte(err: &GoError, tag: u32) -> Option<u8> {
    as_int(err, tag).map(|v| v as u8)
}
`


func plainStockByteRuneDirective(d formatDirective, start int, typ types.Type) bool {
	return d.end == start && !d.sharp && (d.verb == 'c' || d.verb == 'q') &&
		types.Identical(typ, types.Typ[types.Byte])
}

func plainByteRuneQuoteRuntime() string {
	body := strings.ReplaceAll("\n"+runeQuoteWordRuntime, "\n            ", "\n    ")
	return "\npub(crate) fn append_plain_byte_rune_quote(out: &mut Vec<u8>, byte: u8) {\n    let word = i32::from(byte);" + body + "}\n"
}
