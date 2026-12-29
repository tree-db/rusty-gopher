package compiler

import (
	"bufio"
	"bytes"
	"go/ast"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestTypedIRStockStringTrimSpaceCommand(t *testing.T) {
	const source = `package main
import s "strings"
var order int
func bound(marker, index int) int { order = order*10+marker; return index }
func trim(data []byte, low, high int) string {
    return s.TrimSpace(string(data[bound(1,low):bound(2,high)]))
}
func row(key, value string) { println(key, s.TrimSpace(value)) }
func TrimSpace(x string) string { return x }
func main() {
    row("ascii", "\t\n\v\f\r x y \t\r")
    row("unicode", "\u0085\u00a0\u1680\u2001π\u2028\u2029\u202f\u205f\u3000")
    row("untouched", "\x00\ufeff\u200b")
    row("malformed", "\xe2\x82\u2003\xff\u2003\xc0\xaf\xed\xa0\x80\xf4\x90\x80\x80 \t")
    row("invalid-tail", "\t\u00a0\x80")
    row("truncated-tail", "\t\u2003\xf0\x9f\x92")
    row("empty", "")
    row("all", "\u2003 \t\v\u0085")
    data := []byte("0 \u00a0X\x00Y\n 9")
    copied := trim(data, 1, len(data)-1)
    data[4] = 'Z'
    println("snapshot", copied, order)
    lower := s.ToLower("π ABC")
    println("lower", lower)
    joined := s.Repeat("π abc", 32768)
    changed := s.Replace(joined, "π", "!", 1)
    value := " \u00a0"+changed+"\t"
    large := s.TrimSpace(value)
    println("large", len(large), s.Index(large, "abc"))
    println("local", TrimSpace(" raw "))
}
`
	const stderr = "ascii x y\nunicode π\nuntouched \x00\ufeff\u200b\n" +
		"malformed \xe2\x82\u2003\xff\u2003\xc0\xaf\xed\xa0\x80\xf4\x90\x80\x80\n" +
		"invalid-tail \x80\ntruncated-tail \xf0\x9f\x92\nempty \nall \nsnapshot X\x00Y 12\nlower π abc\nlarge 196607 2\nlocal  raw \n"
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/string-trimspace-command", func(*testing.T) string {
		return source
	}, "", stderr)
}

func TestTypedIRUnitStringTrimSpace(t *testing.T) {
	const body = `package offset
import s "strings"
func Strip(data []byte, start, width int) string {
    return s.TrimSpace(string(data[start:start+width]))
}
func dormant(text string) string { return s.TrimSpace(text) }
`
	const unit = `package offset
import (. "strings"; "testing")
func TestStrip(t *testing.T) {
    if Strip([]byte("0\t\u3000x\xff\n1"),1,7) != "x\xff" { t.Fatal("bytes") }
    if TrimSpace("\u00a0\t") != "" { t.Fatal("whitespace") }
}
`
	checkTypedIRStringUnits(t, false, []stringUnitCase{
		{"alias-and-dot", body, unit, ""},
		{"test-only", "package offset\n", `package offset
import (s "strings"; "testing")
func TestOnly(t *testing.T) { if s.TrimSpace(" x ") != "x" { t.Fatal("trim") } }
`, ""},
		{"standalone", `package offset
import s "strings"
func Strip(text string) string { return s.TrimSpace(text) }
`, `package offset
import "testing"
func TestOnly(t *testing.T) { if Strip(" x ") != "x" { t.Fatal("trim") } }
`, ""},
		{"first-class", body, `package offset
import ("strings"; "testing")
func TestOnly(t *testing.T) { f:=strings.TrimSpace; if f(" x ") != "x" { t.Fail() } }
`, "unproved actual selected strings function reference"},
		{"dormant-first-class", body + "func retain() { f:=s.TrimSpace; _ = f }\n", unit, "unproved checked source strings use"},
		{"unsupported-sibling", body, `package offset
import ("strings"; "testing")
func TestOnly(t *testing.T) {
    if Strip([]byte(" x "),0,3) != "x" { t.Fail() }
    if strings.TrimFunc("   ",func(rune)bool{return true}) != "" { t.Fail() }
}
`, "unproved mixed strings stock operation"},
		{"full-slice", `package offset
import "strings"
func Strip(data []byte, low, high, capacity int) string { return strings.TrimSpace(string(data[low:high:capacity])) }
`, `package offset
import "testing"
func TestOnly(t *testing.T) { if Strip([]byte(" x "),0,3,3) != "x" { t.Fail() } }
`, "different checked strings.TrimSpace operand provenance or evaluation order"},
	})
}

func TestTypedIRStockStringTrimSpaceRevalidation(t *testing.T) {
	p := typedIRStringIndexTestProgram(t, `package main
import s "strings"
func trim(data []byte, low, high int) string { return s.TrimSpace(string(data[low:high])) }
func main() { println(trim([]byte(" x "),0,3)) }
`)
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || stock == nil || stock.stringIndex == nil {
		t.Fatal("missing checked TrimSpace transaction", err)
	}
	s := stock.stringIndex
	if s.trimSpace == nil || len(s.sites) != 1 || !s.sealed || s.revalidate() != nil {
		t.Fatal("missing sealed TrimSpace site")
	}
	site := s.sites[0]
	block := &site.caller.Blocks[site.block]
	frame := typedIRStockScalarProducerFrame(p, site.caller, nil)
	convert, convertAt, ok := frame.producer(site.caller, site.instruction.Inputs[0], typedIRFormatFloatPoint{site.block, site.index})
	if !ok || convert.Op != IRConvert {
		t.Fatal("missing TrimSpace byte conversion")
	}
	view, viewAt, ok := frame.producer(site.caller, convert.Inputs[0], convertAt)
	if !ok || view.Op != IRSliceView || len(view.Inputs) != 3 {
		t.Fatal("missing TrimSpace slice samples")
	}
	for _, row := range []struct {
		name string
		at   int
		edit func(*IRInstr)
	}{
		{"bound-order", viewAt.row, func(op *IRInstr) { op.Inputs[1], op.Inputs[2] = op.Inputs[2], op.Inputs[1] }},
		{"bound-mask", viewAt.row, func(op *IRInstr) { op.BoundMask = 1 }},
		{"slice-effect", viewAt.row, func(op *IRInstr) { op.SelectDefault = true }},
		{"missing-byte-snapshot", convertAt.row, func(op *IRInstr) { op.Op = IRLoad }},
		{"changed-call", site.index, func(op *IRInstr) { op.Op = IRFuncRef }},
		{"changed-call-effect", site.index, func(op *IRInstr) { op.Spread = true }},
	} {
		t.Run(row.name, func(t *testing.T) {
			before := block.Instrs[row.at]
			after := typedIRMethodSiteCloneInstruction(before)
			row.edit(&after)
			block.Instrs[row.at] = after
			_, callErr := s.checkedSite(site.caller, site.block, site.index)
			sealErr := s.revalidate()
			block.Instrs[row.at] = before
			if callErr == nil || sealErr == nil || s.revalidate() != nil {
				t.Fatal("changed IR borrowed checked TrimSpace authority", callErr, sealErr)
			}
		})
	}
	use := ast.Unparen(site.expression.Fun).(*ast.SelectorExpr).Sel
	site.source.Info.Uses[use] = s.origin
	originErr := s.revalidate()
	site.source.Info.Uses[use] = s.trimSpace
	if originErr == nil {
		t.Fatal("changed lexical origin borrowed checked TrimSpace authority")
	}
	for _, path := range []string{"strings", "unicode", "unicode/utf8", "internal/race"} {
		before := p.StockProfile.packages[path]
		after := before
		if path == "internal/race" {
			after.Imports = append([]string(nil), "altered")
		} else {
			after.GoFiles = append(append([]string(nil), before.GoFiles...), "unexpected.go")
		}
		p.StockProfile.packages[path] = after
		drift := s.revalidate()
		p.StockProfile.packages[path] = before
		if drift == nil || s.revalidate() != nil {
			t.Fatal("changed selected inventory borrowed checked TrimSpace authority", path, drift)
		}
	}
	for _, asset := range []*string{&typedIRStringTrimSpaceRust, &genericStringRangeBody} {
		before := *asset
		*asset += "\n// changed asset bytes"
		_, assetErr := s.trimSpaceAsset()
		sealErr := s.revalidate()
		*asset = before
		if assetErr == nil || sealErr == nil || s.revalidate() != nil {
			t.Fatal("changed runtime bytes borrowed checked TrimSpace authority", assetErr, sealErr)
		}
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal(err)
	}
	want, err := s.trimSpaceAsset()
	if err != nil || !bytes.Equal(p.Compiler.files["src/go_native_string_trimspace.rs"], want) || len(want) == 0 {
		t.Fatal("missing exact runtime asset", err)
	}
}

// Feed the actual generated helper results from native Go over the entire
// rune domain, at each edge independently. Include all one- and two-byte
// sequences, and wider malformed encodings beyond that cross product.
func TestTypedIRStockStringTrimSpaceRuneDomain(t *testing.T) {
	p := typedIRStringIndexTestProgram(t, `package main
import "strings"
func main() { println(strings.TrimSpace(" x ")) }
`)
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal(err)
	}
	requireTypedIRUnitRust(t)
	dir := t.TempDir()
	for _, file := range []string{"go_native_string_trimspace.rs", "go_string_range.rs"} {
		body := p.Compiler.files["src/"+file]
		if len(body) == 0 {
			t.Fatalf("missing emitted %s", file)
		}
		if err := os.WriteFile(filepath.Join(dir, file), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	const harness = `
#[path="go_string_range.rs"] mod go_string_range;
#[path="go_native_string_trimspace.rs"] mod trim;
use std::io::{self, BufReader, Read};
fn main() -> io::Result<()> {
    let mut input = BufReader::new(io::stdin().lock());
    let mut raw = Vec::new();
    let mut want = Vec::new();
    let mut lens = [0; 2];
    let mut row = 0;
    while input.read(&mut lens[..1])? == 1 {
        input.read_exact(&mut lens[1..])?;
        raw.resize(lens[0] as usize, 0);
        want.resize(lens[1] as usize, 0);
        input.read_exact(&mut raw)?;
        input.read_exact(&mut want)?;
        assert_eq!(trim::trim_space(&raw), want, "case {row}, input {raw:?}");
        row += 1;
    }
    println!("{row}");
    Ok(())
}
`
	const count = 2 * (0x110000 + 256 + 65536 + 6)
	for _, pair := range []struct{ flag, name string }{{"0", "debug"}, {"3", "release"}} {
		build := exec.Command("rustc", "--edition=2021", "-C", "opt-level="+pair.flag, "main.rs", "-o", pair.name)
		build.Dir = dir
		if err := os.WriteFile(filepath.Join(dir, "main.rs"), []byte(harness), 0600); err != nil {
			t.Fatal(err)
		}
		if data, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", pair.name, err, data)
		}
	}
	testData := filepath.Join(dir, "cases")
	table, err := os.Create(testData)
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriterSize(table, 64*1024)
	var writeErr error
	row := func(raw string) {
		if writeErr != nil {
			return
		}
		want := strings.TrimSpace(raw)
		if _, writeErr = w.Write([]byte{byte(len(raw)), byte(len(want))}); writeErr == nil {
			_, writeErr = w.WriteString(raw + want)
		}
	}
	edges := func(probe string) { row(probe + "a \u3000"); row("\u3000 a" + probe) }
	for r := rune(0); r <= 0x10ffff; r++ {
		edges(string(r))
	}
	for a := range 256 {
		edges(string([]byte{byte(a)}))
		for b := range 256 {
			edges(string([]byte{byte(a), byte(b)}))
		}
	}
	for _, bad := range []string{"\xe2\x80\xc2", "\xf0\x9f\x92", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\xe2\x80\x83\x80", "\x80\xe2\x80\x83"} {
		edges(bad)
	}
	flushErr := w.Flush()
	closeErr := table.Close()
	if writeErr != nil || flushErr != nil || closeErr != nil {
		t.Fatal(writeErr, flushErr, closeErr)
	}
	for _, mode := range []string{"debug", "release"} {
		f, err := os.Open(testData)
		if err != nil {
			t.Fatal(err)
		}
		run := exec.Command(filepath.Join(dir, mode))
		run.Stdin = f
		run.Env = []string{"PATH=/nonexistent"}
		got, runErr := run.CombinedOutput()
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if runErr != nil || string(got) != strconv.Itoa(count)+"\n" {
			t.Fatalf("%s: %v\n%s", mode, runErr, got)
		}
		t.Logf("%s matched native Go for %d edge cases", mode, count)
	}
}
