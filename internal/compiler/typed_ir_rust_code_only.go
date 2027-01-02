package compiler

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// typedIRRustCodeOnly preserves code byte offsets and line boundaries while
// replacing Rust comments and literals with spaces. It is a bounded lexical
// view of emitted Rust, not a parser or a compile/syntax qualification.
// A malformed or unterminated comment/literal fails closed.
func typedIRRustCodeOnly(source string) (string, error) {
	const limit = 512 << 10
	if len(source) > limit {
		return "", fmt.Errorf("focused Rust lexical source extent/encoding")
	}
	return typedIRRustCodeOnlyEmitted(source)
}

// Use the same exact masking and byte positions on already rendered ordinary
// Rust files. The focused diagnostic caller retains its own extent bound;
// ordinary generated files can legitimately exceed that focused bound.
func typedIRRustCodeOnlyEmitted(source string) (string, error) {
	if !utf8.ValidString(source) {
		return "", fmt.Errorf("focused Rust lexical source extent/encoding")
	}
	out := []byte(source)
	mask := func(start, end int) {
		for i := start; i < end; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	fail := func(at int, reason string) (string, error) {
		return "", fmt.Errorf("focused Rust lexical %s at byte %d", reason, at)
	}
	for i := 0; i < len(source); {
		start := i
		if strings.HasPrefix(source[i:], "//") {
			i += 2
			// Rust line comments end only at LF or EOF. Preserve a bare
			// carriage return in the mask, but do not expose its suffix.
			for i < len(source) && source[i] != '\n' {
				i++
			}
			mask(start, i)
			continue
		}
		if strings.HasPrefix(source[i:], "/*") {
			i += 2
			depth := 1
			for i < len(source) && depth != 0 {
				switch {
				case strings.HasPrefix(source[i:], "/*"):
					depth++
					i += 2
				case strings.HasPrefix(source[i:], "*/"):
					depth--
					i += 2
				default:
					i++
				}
			}
			if depth != 0 {
				return fail(start, "unterminated block comment")
			}
			mask(start, i)
			continue
		}
		if strings.HasPrefix(source[i:], "*/") {
			return fail(start, "unexpected block comment terminator")
		}

		// Raw strings have r, br or cr followed by up to 255 '#'
		// delimiters and a quote. Raw identifiers such as r#type
		// have no quote and remain actual code.
		if typedIRRustTokenStart(source, i) {
			raw := i
			if strings.HasPrefix(source[i:], "br") || strings.HasPrefix(source[i:], "cr") {
				raw++
			}
			if source[raw] == 'r' {
				end := raw + 1
				for end < len(source) && source[end] == '#' {
					end++
				}
				if end < len(source) && source[end] == '"' {
					hashes := end - raw - 1
					if hashes > 255 {
						return fail(start, "raw string delimiter extent")
					}
					close := "\"" + strings.Repeat("#", hashes)
					offset := strings.Index(source[end+1:], close)
					if offset < 0 {
						return fail(start, "unterminated raw string")
					}
					i = end + 1 + offset + len(close)
					mask(start, i)
					continue
				}
			}
		}

		// Normal strings, byte strings, and C strings. Handle escaped
		// quote/backslash and continuation bytes before looking for the
		// next closing quote. Full escape semantics are the Rust parser's.
		quote := i
		if typedIRRustTokenStart(source, i) && i+1 < len(source) &&
			(source[i] == 'b' || source[i] == 'c') && source[i+1] == '"' {
			quote++
		}
		if source[quote] == '"' {
			i = quote + 1
			closed := false
			for i < len(source) {
				switch source[i] {
				case '\\':
					if i+1 >= len(source) {
						return fail(start, "unterminated string escape")
					}
					i += 2
				case '"':
					i++
					closed = true
				default:
					i++
				}
				if closed {
					break
				}
			}
			if !closed {
				return fail(start, "unterminated string")
			}
			mask(start, i)
			continue
		}

		// Character and byte-character literals differ from lifetimes.
		// A complete character consumes exactly one rune or escape;
		// otherwise an identifier after a bare apostrophe is a lifetime
		// or label. A byte-character prefix never denotes a lifetime.
		q := i
		byteChar := typedIRRustTokenStart(source, i) && i+1 < len(source) &&
			source[i] == 'b' && source[i+1] == '\''
		if byteChar {
			q++
		}
		if source[q] == '\'' {
			if end, ok := typedIRRustCharacterEnd(source, q); ok {
				i = end
				mask(start, i)
				continue
			}
			if byteChar || q+1 == len(source) {
				return fail(start, "malformed character literal")
			}
			r, width := utf8.DecodeRuneInString(source[q+1:])
			if !typedIRRustIdentifierStart(r) {
				return fail(start, "malformed character literal")
			}
			i = q + 1 + width
			for i < len(source) {
				r, width = utf8.DecodeRuneInString(source[i:])
				if !typedIRRustIdentifierContinue(r) {
					break
				}
				i += width
			}
			if i < len(source) && source[i] == '\'' {
				return fail(start, "malformed character literal")
			}
			continue
		}
		_, width := utf8.DecodeRuneInString(source[i:])
		i += width
	}
	return string(out), nil
}

func typedIRRustIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func typedIRRustIdentifierContinue(r rune) bool {
	return typedIRRustIdentifierStart(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func typedIRRustTokenStart(source string, at int) bool {
	if at == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(source[:at])
	return !typedIRRustIdentifierContinue(r)
}

func typedIRRustCharacterEnd(source string, quote int) (int, bool) {
	i := quote + 1
	if i >= len(source) {
		return 0, false
	}
	switch source[i] {
	case '\n', '\r', '\'', 0:
		return 0, false
	case '\\':
		i++
		if i >= len(source) {
			return 0, false
		}
		switch source[i] {
		case 'x':
			i++
			for j := 0; j < 2; j++ {
				if i >= len(source) || !typedIRRustHexDigit(source[i]) {
					return 0, false
				}
				i++
			}
		case 'u':
			i++
			if i >= len(source) || source[i] != '{' {
				return 0, false
			}
			i++
			digits := 0
			for i < len(source) && (typedIRRustHexDigit(source[i]) || source[i] == '_') {
				if source[i] != '_' {
					digits++
				}
				i++
			}
			if i >= len(source) || source[i] != '}' || digits == 0 || digits > 6 {
				return 0, false
			}
			i++
		case 'n', 'r', 't', '0', '\\', '\'', '"':
			i++
		default:
			return 0, false
		}
	default:
		_, width := utf8.DecodeRuneInString(source[i:])
		i += width
	}
	if i < len(source) && source[i] == '\'' {
		return i + 1, true
	}
	return 0, false
}

func typedIRRustHexDigit(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}
