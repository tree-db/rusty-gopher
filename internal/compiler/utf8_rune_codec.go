package compiler

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"strings"
)

type utf8RuneOperation uint8

const (
	utf8DecodeLastString utf8RuneOperation = 1 << iota
	utf8DecodeLastSlice
	utf8EncodeRune
	utf8DecodeFirstSlice
	utf8RuneLength
	utf8SuffixDecode = utf8DecodeLastString | utf8DecodeLastSlice
)

// Only the imported opaque GOROOT package may trigger these shims. An
// aliased import is fine: match the checked function and signature rather
// than selecting by the local spelling of an identifier or method.
func (c *Compiler) exactUTF8RuneOperation(p *Package, n *ast.CallExpr) utf8RuneOperation {
	if !c.hasStandardAuditUTF8 || n.Ellipsis.IsValid() {
		return 0
	}
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg().Path() != "unicode/utf8" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return 0
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != len(n.Args) {
		return 0
	}
	switch f.Name() {
	case "RuneLen":
		if s.Params().Len() == 1 && s.Results().Len() == 1 &&
			types.Identical(s.Params().At(0).Type(), types.Typ[types.Rune]) &&
			types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
			return utf8RuneLength
		}
	case "DecodeLastRuneInString", "DecodeLastRune", "DecodeRune":
		if s.Params().Len() != 1 || s.Results().Len() != 2 ||
			!types.Identical(s.Results().At(0).Type(), types.Typ[types.Rune]) ||
			!types.Identical(s.Results().At(1).Type(), types.Typ[types.Int]) {
			return 0
		}
		if f.Name() == "DecodeLastRuneInString" && types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) {
			return utf8DecodeLastString
		}
		if goBytes(s.Params().At(0).Type()) {
			switch f.Name() {
			case "DecodeLastRune":
				return utf8DecodeLastSlice
			case "DecodeRune":
				return utf8DecodeFirstSlice
			}
		}
	case "EncodeRune":
		if s.Params().Len() == 2 && goBytes(s.Params().At(0).Type()) &&
			types.Identical(s.Params().At(1).Type(), types.Typ[types.Rune]) && s.Results().Len() == 1 &&
			types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
			return utf8EncodeRune
		}
	}
	return 0
}

func (c *Compiler) collectUTF8RuneCodecOrder() {
	if !c.hasStandardAuditUTF8 {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.utf8RuneCodecOrder {
					return false
				}
				if expr, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(expr) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					// A scalar RuneLen call neither touches a slice nor
					// selects the older rune codec ordering/ABI rules.
					if op := c.exactUTF8RuneOperation(p, call); op != 0 && op != utf8RuneLength {
						c.utf8RuneCodecOrder = true
						return false
					}
				}
				return true
			})
			if c.utf8RuneCodecOrder {
				return
			}
		}
	}
}

func (e Emitter) utf8RuneCodecCall(call *ast.CallExpr) string {
	op := e.c.exactUTF8RuneOperation(e.p, call)
	if op == 0 {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, "UTF-8 rune codec arguments mix calls with potentially trapping operands")
	e.c.utf8RuneOps |= op
	data := call.Args[0]
	if op == utf8RuneLength {
		return "crate::go_utf8_rune::rune_len(" + e.eval(data, types.Typ[types.Rune]) + ")"
	}
	if op == utf8DecodeLastString {
		return "crate::go_utf8_rune::decode_last_string(" + e.eval(data, types.Typ[types.String]) + ")"
	}
	// A defined slice is assignable to []byte in Go, but the generated
	// Rust wrapper is not the underlying Slice ABI. Do not mistake the
	// builtin formal for evidence that the actual expression is unnamed.
	if !e.nilLiteral(data) && !goBytes(types.Unalias(e.p.Info.TypeOf(data))) {
		e.reject(data, "UTF-8 rune codec requires an unnamed []byte argument or nil")
	}
	byteSlice := types.NewSlice(types.Typ[types.Byte])
	e.c.usesSlice = true
	// The consumer only reads/writes within len and never returns or
	// stores the header; do not register a slice expression that might
	// have observed spare capacity already.
	e.c.noteByteContentsArgument(data)
	if op == utf8DecodeFirstSlice {
		return "crate::go_utf8_rune::decode_first_slice(" + e.evalReadOnlySlice(data, byteSlice) + ")"
	}
	if op == utf8DecodeLastSlice {
		return "crate::go_utf8_rune::decode_last_slice(" + e.evalReadOnlySlice(data, byteSlice) + ")"
	}
	// Keep the already checked live mutable storage, never the readonly
	// global-array copy synthesized by evalReadOnlySlice.
	return "crate::go_utf8_rune::encode_rune(" + e.eval(data, byteSlice) + ", " + e.eval(call.Args[1], types.Typ[types.Rune]) + ")"
}

func (c *Compiler) emitUTF8RuneCodecs(top *strings.Builder) {
	if c.utf8RuneOps == 0 {
		return
	}
	const manifest = "go2rust-stdlib-adapters.json"
	var stamp struct {
		Provided []string `json:"provided"`
	}
	if old := c.files[manifest]; len(old) != 0 {
		if err := json.Unmarshal(old, &stamp); err != nil {
			fail("stdlib-manifest", err.Error())
		}
	}
	var code strings.Builder
	if c.utf8RuneOps&utf8SuffixDecode != 0 {
		code.WriteString(utf8SuffixRuntime)
	}
	if c.utf8RuneOps&utf8DecodeLastString != 0 {
		code.WriteString(utf8SuffixStringRuntime)
		stamp.Provided = append(stamp.Provided, "unicode/utf8.DecodeLastRuneInString")
	}
	if c.utf8RuneOps&utf8DecodeLastSlice != 0 {
		code.WriteString(utf8SuffixSliceRuntime)
		stamp.Provided = append(stamp.Provided, "unicode/utf8.DecodeLastRune")
	}
	if c.utf8RuneOps&utf8DecodeFirstSlice != 0 {
		code.WriteString(utf8FirstSliceRuntime)
		stamp.Provided = append(stamp.Provided, "unicode/utf8.DecodeRune")
	}
	if c.utf8RuneOps&utf8RuneLength != 0 {
		code.WriteString(utf8RuneLengthRuntime)
		stamp.Provided = append(stamp.Provided, "unicode/utf8.RuneLen")
	}
	if c.utf8RuneOps&utf8EncodeRune != 0 {
		code.WriteString(utf8EncodeRuneRuntime)
		stamp.Provided = append(stamp.Provided, "unicode/utf8.EncodeRune")
	}
	top.WriteString("mod go_utf8_rune;\n")
	c.files["src/go_utf8_rune.rs"] = []byte(code.String())
	data, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[manifest] = append(data, '\n')
}

const utf8SuffixRuntime = `
fn decode_last(raw: &[u8]) -> (i32, i64) {
    let Some(&last) = raw.last() else { return (0xfffd, 0); };
    if last.is_ascii() { return (i32::from(last), 1); }
    let tail = &raw[raw.len().saturating_sub(4)..];
    // A valid suffix must start at the most recent non-continuation
    // byte, and its checked decoding must consume the whole suffix.
    if let Some(at) = tail.iter().rposition(|&b| b & 0xc0 != 0x80) {
        let (r, n) = crate::go_string::raw_rune(&tail[at..]);
        if n == tail.len() - at { return (r, n as i64); }
    }
    (0xfffd, 1)
}
`

const utf8FirstSliceRuntime = `
pub(crate) fn decode_first_slice(input: crate::go_slice::Slice<u8>) -> (i32, i64) {
    input.with_values(|raw| {
        if raw.is_empty() { return (0xfffd, 0); }
        let (r, n) = crate::go_string::raw_rune(raw);
        (r, n as i64)
    })
}
`

const utf8SuffixStringRuntime = `
pub(crate) fn decode_last_string(input: crate::go_string::Str) -> (i32, i64) {
    decode_last(input.bytes())
}
`

const utf8SuffixSliceRuntime = `
pub(crate) fn decode_last_slice(input: crate::go_slice::Slice<u8>) -> (i32, i64) {
    input.with_values(decode_last)
}
`

const utf8EncodeRuneRuntime = `
pub(crate) fn encode_rune(dst: crate::go_slice::Slice<u8>, value: i32) -> i64 {
    let mut scratch = [0u8; 4];
    let c = char::from_u32(value as u32).unwrap_or(char::REPLACEMENT_CHARACTER);
    let raw = c.encode_utf8(&mut scratch).as_bytes();
    // Go checks the final required index before writing the first byte.
    // In particular, spare capacity does not make insufficient len legal.
    assert!(raw.len() as i64 <= dst.len(), "slice index out of range");
    dst.write_prefix(raw)
}
`

const utf8RuneLengthRuntime = `
pub(crate) fn rune_len(rune: i32) -> i64 {
    char::from_u32(rune as u32).map_or(-1, |r| r.len_utf8() as i64)
}
`
