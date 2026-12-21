package compiler

import (
	"fmt"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"testing"
)

func TestBareScalarRuneQuoteAdmission(t *testing.T) {
	plain, issue := readFormatDirective("%q", 1, true)
	if issue != "" {
		t.Fatal(issue)
	}
	sharp, issue := readFormatDirective("%#q", 1, true)
	if issue != "" {
		t.Fatal(issue)
	}
	alias := types.NewAlias(types.NewTypeName(token.NoPos, nil, "ScalarQuoteAlias", nil), types.Typ[types.Rune])
	named := types.NewNamed(types.NewTypeName(token.NoPos, nil, "NamedQuoteScalar", nil), types.Typ[types.Int32], nil)
	for _, typ := range []types.Type{types.Typ[types.Rune], types.Typ[types.Int32], alias} {
		if !testBareScalarRuneQuote(plain, typ) || testBareScalarRuneQuote(sharp, typ) {
			t.Fatalf("unexpected bare/flagged scalar quote admission for %s", typ)
		}
	}
	for _, typ := range []types.Type{types.Typ[types.Int], types.Typ[types.Int64], types.Typ[types.String], named, types.NewSlice(types.Typ[types.Rune])} {
		if testBareScalarRuneQuote(plain, typ) {
			t.Fatalf("unexpected scalar quote admission for %s", typ)
		}
	}
}

func TestScalarRuneQuoteOracleAndRuntimeWiring(t *testing.T) {
	// These are ordinary integer formatting observations, not failing
	// tests or byte-stream fault cases.
	for _, row := range []struct {
		value rune
		want  string
	}{
		{'A', "'A'"}, {'é', "'é'"}, {'猫', "'猫'"}, {'😀', "'😀'"},
		{'"', "'\"'"}, {'\'', "'\\''"}, {'\\', "'\\\\'"},
		{'\n', "'\\n'"}, {'\t', "'\\t'"}, {0, "'\\x00'"}, {0x7f, "'\\x7f'"},
		{0x2028, "'\\u2028'"}, {0x10ffff, "'\\U0010ffff'"},
		{-1, "'�'"}, {0xd800, "'�'"}, {0x110000, "'�'"},
	} {
		if got := fmt.Sprintf("%q", row.value); got != row.want || strconv.QuoteRune(row.value) != row.want {
			t.Fatalf("Go rune quote oracle for U+%X: got %s want %s", uint32(row.value), got, row.want)
		}
	}
	runtime := scalarRuneQuoteRuntime()
	word := strings.ReplaceAll("\n"+runeQuoteWordRuntime, "\n            ", "\n    ")
	if !strings.Contains(runtime, word) || !strings.Contains(runeCtorQuoteRuntime, runeQuoteWordRuntime) ||
		strings.Count(runtime, "pub(crate) fn append_test_scalar_rune_quote") != 1 ||
		!strings.Contains(runtime, "#[cfg(test)]") {
		t.Fatal("the scalar and existing slice paths must share the exact quoted-rune body")
	}
}
