package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"
)

// An admitted UTF-8 Go string is a Rust str literal. Escape source control
// characters (including bidi format characters) without hiding ordinary
// text, and never treat the data as the format string of a Rust macro.
func readableDiagnosticString(text string) string {
	q := quote(text)
	if !strings.ContainsFunc(q, func(r rune) bool {
		return r > 127 && (unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp))
	}) {
		return q
	}
	var out strings.Builder
	for _, r := range q {
		if r > 127 && (unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp)) {
			fmt.Fprintf(&out, "\\u{%x}", r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func readableDiagnosticBytes(text string) string {
	if utf8.ValidString(text) {
		return readableDiagnosticString(text) + ".as_bytes()"
	}
	return rustLiteralByteString(text)
}

func (c *Compiler) sourceByteLiteral(text string) string {
	if c.rustLayout == nil {
		return rustByteLiteral(text)
	}
	return rustLiteralByteString(text)
}

func rustLiteralByteString(text string) string {
	// A Rust byte literal admits only ASCII source characters. Preserve
	// every byte, even an incomplete or overlong Go UTF-8 code sequence.
	var out strings.Builder
	out.WriteString("b\"")
	for i := 0; i < len(text); i++ {
		ch := text[i]
		switch ch {
		case '\n':
			out.WriteString("\\n")
		case '\r':
			out.WriteString("\\r")
		case '\t':
			out.WriteString("\\t")
		case '\\', '"':
			out.WriteByte('\\')
			out.WriteByte(ch)
		default:
			if ch < 32 || ch >= 127 {
				fmt.Fprintf(&out, "\\x%02x", ch)
			} else {
				out.WriteByte(ch)
			}
		}
	}
	out.WriteByte('"')
	return out.String()
}

func (e Emitter) readableLiteralTestFailure(n *ast.CallExpr, fatal bool) string {
	if e.c.rustLayout == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return ""
	}
	tv := e.p.Info.Types[n.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String || !types.Identical(types.Default(tv.Type), types.Typ[types.String]) {
		return ""
	}
	text := constant.StringVal(tv.Value)
	if fatal && !utf8.ValidString(text) {
		// Change the constant's spelling through the ordinary byte-literal
		// path, not the existing Fatal panic/Display mechanism.
		return ""
	}
	if fatal && !e.c.usesSubtests {
		// Same one-message panic as the ordinary Fatal fallback, without
		// an intermediate Go Str or a generated numeric byte array.
		return "panic!(\"{}\", " + readableDiagnosticString(text) + ")"
	}
	// Keep the existing raw-byte Error protocol and test state transition.
	return e.testFailure(readableDiagnosticBytes(text)+".to_vec()", fatal, "Go test Fatal")
}
