package main

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"strings"
)

type stringCursorKind uint8

const (
	stringIndexByte stringCursorKind = 1 << iota
	stringLastIndexByte
	decodeRuneFromString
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
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() == 0 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) {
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
	case "unicode/utf8.DecodeRuneInString":
		if sig.Params().Len() == 1 && sig.Results().Len() == 2 &&
			types.Identical(sig.Results().At(0).Type(), types.Typ[types.Rune]) &&
			types.Identical(sig.Results().At(1).Type(), types.Typ[types.Int]) {
			return decodeRuneFromString
		}
	}
	return 0
}

func (c *Compiler) collectStringCursorOrder() {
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
	k := e.stringCursorFor(e.c.standardImportedFunc(e.p, n))
	if k == 0 {
		return ""
	}
	args := n.Args
	if n.Ellipsis.IsValid() || (k == decodeRuneFromString && len(args) != 1) || (k != decodeRuneFromString && len(args) != 2) {
		e.reject(n, "invalid typed string cursor adapter call")
	}
	e.checkSiblingTrapOrder(args, "string cursor arguments mix calls with potentially trapping operands")
	e.c.stringCursors |= k
	input := e.eval(args[0], types.Typ[types.String])
	if k == decodeRuneFromString {
		return "crate::go_string_cursor::decode_first(" + input + ")"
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
	code := "use crate::go_string::Str;\n"
	for _, x := range []struct {
		kind    stringCursorKind
		goName  string
		runtime string
	}{
		{stringIndexByte, "internal/bytealg.IndexByteString", indexByteStringRuntime},
		{stringLastIndexByte, "internal/bytealg.LastIndexByteString", lastIndexByteStringRuntime},
		{decodeRuneFromString, "unicode/utf8.DecodeRuneInString", decodeRuneFromStringRuntime},
	} {
		if c.stringCursors&x.kind != 0 {
			code += x.runtime
			stamp.Provided = append(stamp.Provided, x.goName)
		}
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
const decodeRuneFromStringRuntime = `
pub(crate) fn decode_first(input: Str) -> (i32, i64) {
    let b = input.bytes();
    if b.is_empty() { return (0xfffd, 0); }
    let (r, width) = crate::go_string::raw_rune(b);
    (r, width as i64)
}
`
