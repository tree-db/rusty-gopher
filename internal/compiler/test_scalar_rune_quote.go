package compiler

import (
	"go/types"
	"strings"
)

// The diagnostic accepts only bare %q on the exact builtin rune ABI
// (int32 and aliases). A defined type could have its own Formatter.
func testBareScalarRuneQuote(d formatDirective, t types.Type) bool {
	return d.verb == 'q' && !d.sharp && types.Identical(types.Unalias(t), types.Typ[types.Rune])
}

func scalarRuneQuoteRuntime() string {
	body := strings.ReplaceAll("\n"+runeQuoteWordRuntime, "\n            ", "\n    ")
	return "\n#[cfg(test)]\npub(crate) fn append_test_scalar_rune_quote(out: &mut Vec<u8>, word: i32) {\n    use std::io::Write;" + body + "}\n"
}
