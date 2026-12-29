package compiler

import (
	"bytes"
	"go/ast"
	"strings"
	"testing"
)

func TestTypedIRStockStringReplaceCommand(t *testing.T) {
	const source = `package main
import stock "strings"

var sampled int
func sample(n int, text string) string { sampled = sampled*10+n; return text }
func limit(n int) int { sampled = sampled*10+n; return -1 }
func selectText(a, b string) string { return b }
func Replace(s, old, new string, n int) string { return "local" }
func row(name, s, old, new string, n int) {
    got := stock.Replace(s, old, new, n)
    println(name, got)
}
func joined(s, prefix string) string { return stock.Replace(s, "id:", "id:"+prefix, -1) }
func main() {
    row("overlap", "aaaaa", "aa", "X", -1)
    row("limit", "aaa", "a", "z", 2)
    row("min", "xxy", "x", "a", -9223372036854775808)
    row("zero", "ab", "", "!", 0)
    row("equal", "a\xff", "\xff", "\xff", -1)
    row("absent", "xyz", "a", "b", -1)
    row("nul", "a\x00b\x00c", "\x00", "\xff", -1)
    row("mid-rune", "界", "\x95", "\x00", -1)
    row("empty", "", "", "!", -1)
    row("empty-old", "π𐐀\xff\xe2\x82", "", ".", -1)
    row("empty-bounded", "π𐐀\xff", "", ".", 2)
    row("malformed", "\xc0\xaf\xed\xa0\x80\xf4\x90\x80\x80", "", ":", -1)
    println("prefix", joined("id:π id:x", "v."))
    actual := stock.Replace(selectText(sample(1,"skip"),sample(2,"a\x00a")), sample(3,"a"), sample(4,"x"), limit(5))
    println("ordered", actual, sampled)
    sampled = 0
    stock.ReplaceAll(sample(1,"ab"), sample(2,"b"), sample(3,"B"))
    println("discarded", sampled)
    source := stock.Repeat("ab", 16384)
    lower := stock.ToLower("X")
    shrink := stock.ReplaceAll(source, "ab", "")
    grow := stock.ReplaceAll(source, "ab", "πXYZ")
    println("large", len(shrink), len(grow), stock.Index(grow, "XYZ"), lower)
    println("local", Replace("x", "y", "z", 0))
}
`
	const want = "overlap XXa\nlimit zza\nmin aay\nzero ab\nequal a\xff\nabsent xyz\n" +
		"nul a\xffb\xffc\nmid-rune \xe7\x00\x8c\nempty !\nempty-old .π.𐐀.\xff.\xe2.\x82.\n" +
		"empty-bounded .π.𐐀\xff\nmalformed :\xc0:\xaf:\xed:\xa0:\x80:\xf4:\x90:\x80:\x80:\n" +
		"prefix id:v.π id:v.x\nordered x\x00x 12345\ndiscarded 123\nlarge 0 81920 2 x\nlocal local\n"
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/string-replacement-command", func(*testing.T) string {
		return source
	}, "", want)
}

func TestTypedIRUnitStringReplace(t *testing.T) {
	const production = `package offset
import s "strings"

func Rewrite(text, prefix string) string { return s.Replace(text, "id:", "id:"+prefix, -1) }
func dormant(text string) string { return s.Replace(text, "d", "D", 1) }
`
	const original = `package offset
import (
    . "strings"
    "testing"
)
func TestReplace(t *testing.T) {
    if Rewrite("id:π id:x", "v.") != "id:v.π id:v.x" { t.Fatal("prefix") }
    text := "a\x00π\xff\xe2\x82"
    if ReplaceAll(text, "", ":") != ":a:\x00:π:\xff:\xe2:\x82:" { t.Fatal("bytes") }
    if ReplaceAll("", "", "X") != "X" { t.Fatal("empty") }
}
`
	const onlyAll = `package offset
import "testing"
func TestReplaceOnly(t *testing.T) {
    if All("aaba","a","π") != "ππbπ" { t.Fatal("replace all") }
}
`
	const testOnlyReplace = `package offset
import (
    "strings"
    "testing"
)
func TestReplaceOnly(t *testing.T) {
    if strings.Replace("aaaaa","aa","x",1) != "xaaa" { t.Fatal("limit") }
}
`
	checkTypedIRStringUnits(t, false, []stringUnitCase{
		{"raw", production, original, ""},
		{"replace-all", "package offset\nimport \"strings\"\nfunc All(a,b,c string)string { return strings.ReplaceAll(a,b,c) }\n", onlyAll, ""},
		{"test-only", "package offset\n", testOnlyReplace, ""},
		{"test-only-alias", production, `package offset
import ("testing"; "strings")
func TestAlias(t *testing.T) { f := strings.Replace; if f("a","a","A",2)!="A" { t.Fail() } }
`, "unproved actual selected strings function reference"},
		{"dormant-reference", production + "func bad() { f := s.Replace; _ = f }\n", original, "unproved checked source strings use"},
		{"unsupported-sibling", production, `package offset
import ("testing"; "strings")
func TestSibling(t *testing.T) { if Rewrite(strings.Trim(" id:x ", " "), "p.") != "id:p.x" { t.Fail() } }
`, "unproved mixed strings stock operation"},
	})
}

func TestTypedIRStockStringReplaceSourceAndAsset(t *testing.T) {
	p := typedIRStringIndexTestProgram(t, `package main
import s "strings"
func Rewrite(a,b,c string,n int)string { return s.Replace(a,b,c,n) }
func main() { println(Rewrite("abc","c","d",3)); println(s.ReplaceAll("a","a","A")) }
`)
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || stock == nil || stock.stringIndex == nil {
		t.Fatal("actual checked replacement provider", err)
	}
	s := stock.stringIndex
	if s.indexActive || !s.sealed || s.replacement.replace == nil || s.replacement.replaceAll == nil ||
		s.source.replacement.origins != s.replacement || len(s.sites) != 2 || len(s.checkedUses) != 2 || s.revalidate() != nil {
		t.Fatal("different checked replacement call or source roster")
	}
	var site *typedIRCheckedExternalFunctionSite
	for _, candidate := range s.sites {
		if candidate.origin == s.replacement.replace {
			site = candidate
		}
	}
	if site == nil {
		t.Fatal("missing exact checked strings.Replace site")
	}
	f := site.caller
	use := ast.Unparen(site.expression.Fun).(*ast.SelectorExpr).Sel
	block := &f.Blocks[site.block]
	op := block.Instrs[site.index]
	for _, row := range []struct {
		name string
		edit func(*IRInstr)
	}{
		{"argument-swap", func(op *IRInstr) { op.Inputs[1], op.Inputs[2] = op.Inputs[2], op.Inputs[1] }},
		{"wrong-signature", func(op *IRInstr) { op.Type = p.Symbols[p.symbolIDs[s.replacement.replaceAll]].Type }},
		{"bound-mask", func(op *IRInstr) { op.BoundMask = 1 }},
		{"spread", func(op *IRInstr) { op.Spread = true }},
		{"select-effect", func(op *IRInstr) { op.SelectDefault = true }},
		{"bound-opcode", func(op *IRInstr) { op.Op = IRFuncRef }},
		{"source-span", func(op *IRInstr) { op.Span = p.SpanNode(site.expression.Args[0]) }},
	} {
		t.Run(row.name, func(t *testing.T) {
			wrong := typedIRMethodSiteCloneInstruction(op)
			row.edit(&wrong)
			e := irRustEmitter{p: p, fn: f, interfaces: q}
			if _, handled, err := s.instruction(e, wrong); !handled || err == nil {
				t.Fatal("altered instruction borrowed replacement emission")
			}
			block.Instrs[site.index] = wrong
			_, freshErr := s.checkedSite(f, site.block, site.index)
			sealedErr := s.revalidate()
			block.Instrs[site.index] = op
			if freshErr == nil || sealedErr == nil || s.revalidate() != nil {
				t.Fatal("altered instruction borrowed replacement source", freshErr, sealedErr)
			}
		})
	}
	site.source.Info.Uses[use] = s.replacement.replaceAll
	_, lexErr := s.checkedSite(f, site.block, site.index)
	site.source.Info.Uses[use] = site.origin
	if lexErr == nil {
		t.Fatal("different lexical origin borrowed replacement ownership")
	}

	profile := p.StockProfile
	for _, path := range []string{"strings", "unicode/utf8"} {
		previous := profile.packages[path]
		altered := previous
		altered.GoFiles = append(append([]string(nil), previous.GoFiles...), "extra.go")
		profile.packages[path] = altered
		err := s.revalidate()
		profile.packages[path] = previous
		if err == nil || s.revalidate() != nil {
			t.Fatal("different SDK inventory borrowed replacement ownership", path)
		}
	}
	const transitive = "internal/race"
	prior := profile.packages[transitive]
	altered := prior
	altered.Imports = nil
	profile.packages[transitive] = altered
	closureErr := s.revalidate()
	profile.packages[transitive] = prior
	if closureErr == nil || !strings.Contains(closureErr.Error(), "different complete selected strings dependency closure") || s.revalidate() != nil {
		t.Fatal("changed transitive import selection borrowed replacement authority", closureErr)
	}
	prevAsset := typedIRStringReplaceRust
	typedIRStringReplaceRust += "\n// different replacement bytes"
	_, assetErr := s.replaceAsset()
	changedErr := s.revalidate()
	typedIRStringReplaceRust = prevAsset
	if assetErr == nil || changedErr == nil || s.revalidate() != nil {
		t.Fatal("changed replacement asset borrowed stored authority", assetErr, changedErr)
	}
	runeAsset := genericStringRangeBody
	genericStringRangeBody += "\n// different raw-rune runtime bytes"
	_, assetErr = s.replaceAsset()
	changedErr = s.revalidate()
	genericStringRangeBody = runeAsset
	if assetErr == nil || changedErr == nil || s.revalidate() != nil {
		t.Fatal("changed raw-rune asset borrowed replacement authority", assetErr, changedErr)
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("checked strings replacement emission", err)
	}
	if !bytes.Equal(p.Compiler.files["src/go_native_string_replace.rs"], []byte(typedIRStringReplaceAsset())) {
		t.Fatal("missing exact generated replacement runtime asset")
	}

	for _, row := range []struct{ source, diagnostic string }{
		{"func main(){ f:=strings.ReplaceAll; println(f(\"x\",\"x\",\"y\")) }", "unproved actual selected strings function reference"},
		{"func main(){ println(strings.Replace(\"x\",\"x\",\"y\",1)); println(strings.Contains(\"x\",\"x\")) }", "unproved mixed strings stock operation"},
	} {
		fresh := typedIRStringIndexTestProgram(t, "package main\nimport \"strings\"\n"+row.source+"\n")
		_, _, err := typedIRErrorsJoinPrepareOrdinary(fresh)
		if err == nil || !strings.Contains(err.Error(), row.diagnostic) {
			t.Fatalf("expected located refusal %q, got %v", row.diagnostic, err)
		}
	}
}
