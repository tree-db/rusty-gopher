package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func runeSnapshotInput(p *Package, call *ast.CallExpr) ast.Expr {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() || !p.Info.Types[call.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(call), types.Typ[types.String]) {
		return nil
	}
	t, ok := p.Info.TypeOf(call.Args[0]).(*types.Slice)
	if ok && types.Identical(t.Elem(), types.Typ[types.Rune]) {
		return call.Args[0]
	}
	return nil
}

// This same checked conversion shape drives emission and enclosing order
// analysis. Conversions do not order their inputs before later Go calls.
func runeScalarTextInput(p *Package, call *ast.CallExpr) ast.Expr {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() || !p.Info.Types[call.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(call), types.Typ[types.String]) {
		return nil
	}
	if t := p.Info.TypeOf(call.Args[0]); types.Identical(t, types.Typ[types.Rune]) || types.Identical(t, types.Typ[types.Byte]) {
		return call.Args[0]
	}
	return nil
}

func (e Emitter) runeTextConversion(n *ast.CallExpr) (string, bool) {
	if input := runeSnapshotInput(e.p, n); input != nil {
		e.checkSiblingTrapOrder(n.Args, "rune slice snapshot mixes calls with potentially trapping operands")
		e.c.usesRuneSliceText, e.c.usesSlice = true, true
		return "crate::go_string::rune_slice_text(" + e.eval(input, nil) + ")", true
	}
	if input := runeScalarTextInput(e.p, n); input != nil {
		e.checkSiblingTrapOrder(n.Args, "integer rune conversion mixes calls with potentially trapping operands")
		e.c.usesRuneScalarText = true
		return "crate::go_string::scalar_rune_text((" + e.eval(input, nil) + ") as i32)", true
	}
	return "", false
}

func (c *Compiler) emitRuneText() {
	if !c.usesRuneScalarText && !c.usesRuneSliceText && !c.usesReturnedRuneBytes {
		return
	}
	rt := runeScalarCommon
	if c.usesRuneSliceText || c.usesReturnedRuneBytes {
		rt += runeBytesCommon
	}
	if c.usesRuneScalarText {
		rt += runeScalarText
	}
	if c.usesRuneSliceText {
		rt += runeSliceText
	}
	file := "src/go_string.rs"
	c.files[file] = append(c.files[file], rt...)
}

const runeScalarCommon = `
fn char_for_go_rune(value: i32) -> char {
    char::from_u32(value as u32).unwrap_or('\u{fffd}')
}
`
const runeScalarText = `
pub(crate) fn scalar_rune_text(value: i32) -> Str {
    let mut bytes = [0u8; 4];
    Str::new(char_for_go_rune(value).encode_utf8(&mut bytes).as_bytes())
}
`
const runeSliceText = `
pub(crate) fn rune_slice_text(input: crate::go_slice::Slice<i32>) -> Str {
    let body = input.with_values(|runes| {
        let mut bytes=Vec::with_capacity(rune_byte_len(runes));
        append_rune_bytes(runes, &mut bytes);
        bytes
    });
    Str::from_vec(body)
}
`

const runeBytesCommon = `
pub(crate) fn rune_byte_len(runes: &[i32]) -> usize {
    runes.iter().try_fold(0usize, |size,&r| size.checked_add(char_for_go_rune(r).len_utf8()))
        .expect("Go rune string length overflow")
}
pub(crate) fn append_rune_bytes(runes: &[i32], bytes: &mut Vec<u8>) {
    let mut unit=[0u8; 4];
    for &r in runes {
        bytes.extend_from_slice(char_for_go_rune(r).encode_utf8(&mut unit).as_bytes());
    }
}
`

// The slice header type and the element's defined name are separate Go
// concepts. A []LocalByte or []LocalRune has the emitted u8 or i32
// representation, but is not Identical to []byte or []rune.
func (e Emitter) namedTextElementSnapshot(n *ast.CallExpr) (ast.Expr, types.BasicKind) {
	info := e.p.Info
	if len(n.Args) != 1 || n.Ellipsis.IsValid() || !info.Types[n.Fun].IsType() ||
		!types.Identical(info.TypeOf(n), types.Typ[types.String]) {
		return nil, types.Invalid
	}
	arg := n.Args[0]
	id, _ := ast.Unparen(arg).(*ast.Ident)
	if id == nil {
		return nil, types.Invalid
	}
	if _, ok := info.Uses[id].(*types.Var); !ok {
		return nil, types.Invalid
	}
	t := info.TypeOf(arg)
	if t == nil {
		return nil, types.Invalid
	}
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil, types.Invalid
	}
	named := e.nominalScalar(types.Unalias(s.Elem()))
	if named == nil || named.Obj().Pkg() != e.p.Type || named.Obj().Parent() != e.p.Type.Scope() {
		return nil, types.Invalid
	}
	if b, ok := named.Underlying().(*types.Basic); ok &&
		(b.Kind() == types.Uint8 || b.Kind() == types.Int32) {
		return arg, b.Kind()
	}
	return nil, types.Invalid
}

func (e Emitter) emitNamedTextElementSnapshot(n *ast.CallExpr) string {
	if !e.production() || e.genericName != "" {
		return ""
	}
	arg, elem := e.namedTextElementSnapshot(n)
	if arg == nil {
		return ""
	}
	if !e.c.namedTextElementSnapshots[n] {
		e.reject(n, "named slice element snapshot requires a separate simple assignment")
	}
	e.c.usesSlice = true
	if elem == types.Uint8 {
		return "(" + e.eval(arg, nil) + ").with_values(crate::go_string::Str::new)"
	}
	e.c.usesRuneSliceText = true
	return "crate::go_string::rune_slice_text(" + e.eval(arg, nil) + ")"
}

func (c *Compiler) collectNamedTextElementSnapshots() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				s, ok := n.(*ast.AssignStmt)
				if !ok || len(s.Rhs) != 1 || len(s.Lhs) != 1 || (s.Tok != token.ASSIGN && s.Tok != token.DEFINE) {
					return true
				}
				if _, ok := ast.Unparen(s.Lhs[0]).(*ast.Ident); !ok {
					return true
				}
				call, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
				if !ok {
					return true
				}
				arg, _ := e.namedTextElementSnapshot(call)
				if arg != nil {
					if c.namedTextElementSnapshots == nil {
						c.namedTextElementSnapshots = make(map[*ast.CallExpr]bool)
					}
					c.namedTextElementSnapshots[call] = true
					c.namedSliceCastOrder = true
				}
				return true
			})
		}
	}
}
