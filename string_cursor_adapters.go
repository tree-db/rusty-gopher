package main

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"
)

type stringCursorKind uint8

const (
	stringIndexByte stringCursorKind = 1 << iota
	stringLastIndexByte
	decodeRuneFromString
	stringCountSingleton
	stringLastIndexSingleton
	stringUTF8Valid
	stringToValidUTF8
	utf8RuneStartByte
)

func stringBytealgImport(p *Package, path string) bool {
	// Go itself enforces this internal import's boundary. The native
	// adapter additionally requires a real selected stock production
	// package, not a local package with the same spelling.
	return path == "internal/bytealg" && p.Goroot && p.Standard
}

func (e Emitter) stringCursorFor(f *types.Func) stringCursorKind {
	if f == nil || f.Pkg() == nil || f.Pkg().Scope().Lookup(f.Name()) != f {
		return 0
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() == 0 {
		return 0
	}
	if f.Pkg().Path() == "unicode/utf8" && f.Name() == "RuneStart" &&
		e.c.hasStandardAuditUTF8 && sig.TypeParams().Len() == 0 && sig.Params().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.Byte]) &&
		sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return utf8RuneStartByte
	}
	if !types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) {
		return 0
	}
	validByteSearch := sig.Params().Len() == 2 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(1).Type(), types.Typ[types.Byte]) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int])
	switch f.Pkg().Path() + "." + f.Name() {
	case "internal/bytealg.IndexByteString":
		if validByteSearch && stringBytealgImport(e.p, f.Pkg().Path()) {
			return stringIndexByte
		}
	case "internal/bytealg.LastIndexByteString":
		if validByteSearch && stringBytealgImport(e.p, f.Pkg().Path()) {
			return stringLastIndexByte
		}
	case "strings.ToValidUTF8":
		if e.c.stockStringByte && sig.TypeParams().Len() == 0 && sig.Params().Len() == 2 &&
			types.Identical(sig.Params().At(1).Type(), types.Typ[types.String]) &&
			sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
			return stringToValidUTF8
		}
	case "unicode/utf8.ValidString":
		if e.c.hasStandardAuditUTF8 && sig.TypeParams().Len() == 0 && sig.Params().Len() == 1 &&
			sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
			return stringUTF8Valid
		}
	case "unicode/utf8.DecodeRuneInString":
		if sig.Params().Len() == 1 && sig.Results().Len() == 2 &&
			types.Identical(sig.Results().At(0).Type(), types.Typ[types.Rune]) &&
			types.Identical(sig.Results().At(1).Type(), types.Typ[types.Int]) {
			return decodeRuneFromString
		}
	}
	return 0
}

// Exactly a one-byte compile-time needle, not a UTF-8 rune or a
// dynamic/empty/multi-byte pattern. Go's Count and LastIndex use raw bytes
// in this case, including NUL and isolated invalid UTF-8 bytes.
func (e Emitter) stringSingletonCursorFor(f *types.Func, call *ast.CallExpr) (stringCursorKind, byte) {
	if !e.c.stockStringByte || f == nil || f.Pkg() == nil || f.Pkg().Path() != "strings" ||
		f.Pkg().Scope().Lookup(f.Name()) != f || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return 0, 0
	}
	var kind stringCursorKind
	switch f.Name() {
	case "Count":
		kind = stringCountSingleton
	case "LastIndex":
		kind = stringLastIndexSingleton
	default:
		return 0, 0
	}
	sig := f.Type().(*types.Signature)
	str := types.Typ[types.String]
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), str) || !types.Identical(sig.Params().At(1).Type(), str) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return 0, 0
	}
	v := e.p.Info.Types[call.Args[1]].Value
	if v == nil || v.Kind() != constant.String {
		return 0, 0
	}
	if s := constant.StringVal(v); len(s) == 1 {
		return kind, s[0]
	}
	return 0, 0
}

func (e Emitter) qualifiedStringCursor(n *ast.CallExpr) (stringCursorKind, byte) {
	f := e.c.standardImportedFunc(e.p, n)
	if k := e.stringCursorFor(f); k != 0 {
		return k, 0
	}
	return e.stringSingletonCursorFor(f, n)
}

// Activate the narrow new graph fence before emission, including when a
// sibling file or an earlier declaration contains the unsupported form.
// An exact qualified singleton call is required; merely importing strings
// or calling an existing cursor adapter does not change old coverage.
func (c *Compiler) collectStringSingletonOrder() bool {
	if !c.stockStringByte || c.pkgs["strings"] != nil {
		return false
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		found := false
		for _, imp := range p.Type.Imports() {
			if imp.Path() == "strings" {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.stringSingletonOrder {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if kind, _ := e.stringSingletonCursorFor(c.standardImportedFunc(p, call), call); kind != 0 {
						c.stringSingletonOrder = true
						return false
					}
				}
				return true
			})
			if c.stringSingletonOrder {
				return true
			}
		}
	}
	return false
}

// The first cursor encountered may be an older DecodeRuneInString call.
// Look independently for the guarded UTF-8 operations so that grouped
// builtin refusal is active in preceding declarations and sibling files.
func (c *Compiler) collectRawTextPrimitiveOrder() bool {
	if !c.hasStandardAuditUTF8 && !c.stockStringByte {
		return false
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			found := false
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					k := e.stringCursorFor(c.standardImportedFunc(p, call))
					found = k == stringUTF8Valid || k == stringToValidUTF8 || k == utf8RuneStartByte
				}
				return !found
			})
			if found {
				return true
			}
		}
	}
	return false
}

func (c *Compiler) collectStringCursorOrder() {
	c.rawTextPrimitiveOrder = c.collectRawTextPrimitiveOrder()
	if singleton := c.collectStringSingletonOrder(); singleton || c.rawTextPrimitiveOrder || c.boundedRunePrefixOrder {
		c.stringCursorOrder = true
		return
	}
	// Collect before emission: a caller can precede its helper or be in
	// a different selected file. Demand sequencing across the same graph
	// even if an adapted call is hidden behind a normally lowered function.
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.stringCursorOrder {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if ok && e.stringCursorFor(c.standardImportedFunc(p, call)) != 0 {
					c.stringCursorOrder = true
					return false
				}
				return true
			})
			if c.stringCursorOrder {
				return
			}
		}
	}
}

func (e Emitter) stringCursorCall(n *ast.CallExpr) string {
	k, byteNeedle := e.qualifiedStringCursor(n)
	if k == 0 {
		return ""
	}
	args := n.Args
	arity := 2
	if k == decodeRuneFromString || k == stringUTF8Valid || k == utf8RuneStartByte {
		arity = 1
	}
	if n.Ellipsis.IsValid() || len(args) != arity {
		e.reject(n, "invalid typed string cursor adapter call")
	}
	e.checkSiblingTrapOrder(args, "string cursor arguments mix calls with potentially trapping operands")
	e.c.stringCursors |= k
	if k == utf8RuneStartByte {
		return "crate::go_string_cursor::rune_start_byte(" + e.eval(args[0], types.Typ[types.Byte]) + ")"
	}
	input := e.eval(args[0], types.Typ[types.String])
	if k == stringToValidUTF8 {
		return "crate::go_string_cursor::to_valid_utf8(" + input + ", " + e.eval(args[1], types.Typ[types.String]) + ")"
	}
	if k == stringUTF8Valid {
		return "crate::go_string_cursor::valid_utf8_string(" + input + ")"
	}
	if k == decodeRuneFromString {
		return "crate::go_string_cursor::decode_first(" + input + ")"
	}
	if k == stringCountSingleton || k == stringLastIndexSingleton {
		fn := "last_index_byte"
		if k == stringCountSingleton {
			fn = "count_byte"
		}
		// The other argument is a checked Go constant; evaluate the
		// source exactly once before the read-only native scan.
		return "crate::go_string_cursor::" + fn + "(" + input + ", " + strconv.Itoa(int(byteNeedle)) + "u8)"
	}
	needle := e.eval(args[1], types.Typ[types.Byte])
	fn := "index_byte"
	if k == stringLastIndexByte {
		fn = "last_index_byte"
	}
	return "crate::go_string_cursor::" + fn + "(" + input + ", " + needle + ")"
}

func (c *Compiler) emitStringCursors(top *strings.Builder) {
	if c.stringCursors == 0 {
		return
	}
	const manifest = "go2rust-stdlib-adapters.json"
	var stamp struct {
		Provided []string `json:"provided"`
	}
	if old := c.files[manifest]; len(old) > 0 {
		if err := json.Unmarshal(old, &stamp); err != nil {
			fail("stdlib-manifest", err.Error())
		}
	}
	code := ""
	if c.stringCursors&^utf8RuneStartByte != 0 {
		code = "use crate::go_string::Str;\n"
	}
	for _, x := range []struct {
		kind    stringCursorKind
		goName  string
		runtime string
	}{
		{stringIndexByte, "internal/bytealg.IndexByteString", indexByteStringRuntime},
		{stringLastIndexByte, "internal/bytealg.LastIndexByteString", lastIndexByteStringRuntime},
		{decodeRuneFromString, "unicode/utf8.DecodeRuneInString", decodeRuneFromStringRuntime},
		{stringUTF8Valid, "unicode/utf8.ValidString (Rust std::str::from_utf8)", stringUTF8ValidRuntime},
		{stringToValidUTF8, "strings.ToValidUTF8 (Rust UTF-8 chunks with invalid runs coalesced)", stringToValidUTF8Runtime},
		{utf8RuneStartByte, "unicode/utf8.RuneStart (continuation-byte predicate)", utf8RuneStartByteRuntime},
		{stringCountSingleton, "strings.Count (single-byte constant)", stringCountByteRuntime},
		// Use precisely the existing last_index_byte implementation.
		// It is appended separately only if a stock bytealg caller has
		// not already requested it.
		{stringLastIndexSingleton, "strings.LastIndex (single-byte constant)", ""},
	} {
		if c.stringCursors&x.kind != 0 {
			code += x.runtime
			stamp.Provided = append(stamp.Provided, x.goName)
		}
	}
	if c.stringCursors&stringLastIndexSingleton != 0 && c.stringCursors&stringLastIndexByte == 0 {
		code += lastIndexByteStringRuntime
	}
	c.files["src/go_string_cursor.rs"] = []byte(code)
	top.WriteString("mod go_string_cursor;\n")
	data, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[manifest] = append(data, '\n')
}

const indexByteStringRuntime = `
pub(crate) fn index_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().position(|&b| b == needle).map_or(-1, |i| i as i64)
}
`
const lastIndexByteStringRuntime = `
pub(crate) fn last_index_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().rposition(|&b| b == needle).map_or(-1, |i| i as i64)
}
`
const stringCountByteRuntime = `
pub(crate) fn count_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().filter(|&&b| b == needle).count() as i64
}
`
const decodeRuneFromStringRuntime = `
pub(crate) fn decode_first(input: Str) -> (i32, i64) {
    let b = input.bytes();
    if b.is_empty() { return (0xfffd, 0); }
    let (r, width) = crate::go_string::raw_rune(b);
    (r, width as i64)
}
`

const stringUTF8ValidRuntime = `
pub(crate) fn valid_utf8_string(input: Str) -> bool {
    std::str::from_utf8(input.bytes()).is_ok()
}
`

// ownedStringBytesRuntime is used only by repair on the base string layout.
// The separately selected shared layout already provides this constructor.
const ownedStringBytesRuntime = `
impl Str {
    pub(crate) fn from_vec(bytes: Vec<u8>) -> Self {
        Self(Rc::new(bytes))
    }
}
`

const stringToValidUTF8Runtime = `
pub(crate) fn to_valid_utf8(input: Str, replacement: Str) -> Str {
    // Do not allocate or decode/re-encode the valid-input path.
    let first_bad = match std::str::from_utf8(input.bytes()) {
        Ok(_) => return input,
        Err(error) => error.valid_up_to(),
    };
    let bytes = input.bytes();
    let mut out = Vec::with_capacity(bytes.len());
    out.extend_from_slice(&bytes[..first_bad]);
    // Different invalid chunks can touch. Go uses exactly one replacement
    // for an entire adjacent invalid run, not one per Rust chunk. Any valid
    // bytes (including an encoded RuneError) break the run.
    let mut invalid_run = false;
    for chunk in bytes[first_bad..].utf8_chunks() {
        let valid = chunk.valid().as_bytes();
        if !valid.is_empty() {
            out.extend_from_slice(valid);
            invalid_run = false;
        }
        if !chunk.invalid().is_empty() && !invalid_run {
            out.extend_from_slice(replacement.bytes());
            invalid_run = true;
        }
    }
    crate::go_string::Str::from_vec(out)
}
`

const utf8RuneStartByteRuntime = `
#[inline]
pub(crate) fn rune_start_byte(b: u8) -> bool {
    // RuneStart only excludes 10xxxxxx. For example, 0xff also returns true.
    (b & 0xc0) != 0x80
}
`
