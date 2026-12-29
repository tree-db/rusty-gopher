package compiler

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRStockStringsSplitProductionParity(t *testing.T) {
	const source = `package main
import s "strings"
var sampled int
func mark(n int, value string) string { sampled = sampled*10+n; return value }
func split(text, delimiter string) []string { return s.Split(text, delimiter) }
func row(label, text, delimiter string, want []string) {
    got := split(text, delimiter)
    same := len(got)==len(want)
    if same {
        for i:=0; i<len(got); i++ { if got[i]!=want[i] { same=false } }
    }
    println(label, got==nil, len(got), cap(got), same)
}
func main() {
    row("empty-empty", "", "", []string{})
    row("empty-sep", "", ":", []string{""})
    row("missing", "abc", "::", []string{"abc"})
    row("edges", "::x::::", "::", []string{"","x","",""})
    row("overlap", "aaaaa", "aa", []string{"","","a"})
    row("nul", "\x00a\x00", "\x00", []string{"","a",""})
    row("rune-sep", "a界\x00界b", "界", []string{"a","\x00","b"})
    row("runes", "😀\xff\xe2\x82", "", []string{"😀","\xff","\xe2","\x82"})
    row("inside-rune", "界\xff\n", "\x95", []string{"\xe7","\x8c\xff\n"})
    large := s.Repeat("α:\x00", 24576)
    parts := split(large, ":")
    println("large", len(parts), cap(parts), parts[0]=="α", parts[1]=="\x00α", parts[len(parts)-1]=="\x00")
    a := s.Split(mark(1,"q:r"),mark(2,":"))
    b := a
    a[0] = "changed"
    separate := split("q:r",":")
    println("alias", b[0], b[1], separate[0], sampled)
    s.Split(mark(3,"unused"),mark(4,"!"))
    println("discarded", sampled)
    zero := s.SplitN("q:r",":",0)
    short := s.SplitN("q:r:s",":",2)
    all := s.SplitN("q:r:s",":",-7)
    println("count", zero==nil, short[1], len(all), cap(all))
}
`
	const expected = "empty-empty false 0 0 true\nempty-sep false 1 1 true\n" +
		"missing false 1 1 true\nedges false 4 4 true\noverlap false 3 3 true\n" +
		"nul false 3 3 true\nrune-sep false 3 3 true\nrunes false 4 4 true\n" +
		"inside-rune false 2 2 true\nlarge 24577 24577 true true true\n" +
		"alias changed r q 12\ndiscarded 1234\ncount true r:s 3 3\n"
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/checked-string-split", func(*testing.T) string {
		return source
	}, "", expected)
}

func TestTypedIRUnitStringSplit(t *testing.T) {
	const body = `package offset
import s "strings"
func SplitLines(text, sep string) []string { return s.Split(text, sep) }
func dormant(text string) []string { return s.Split(text, "\n") }
`
	const mixed = `package offset
import (. "strings"; "testing")
func TestSplit(t *testing.T) {
    text := Repeat("X:Y:", 2)
    text = Replace(text, "X", "Z", 1)
    text = ToLower(text)
    text = TrimSpace("\t"+text+"\u3000")
    if Index(text, "x") != 4 { t.Fatal("index") }
    got := SplitLines(text,":")
    alias := got
    got[0] = "new"
    if len(alias)!=5 || cap(alias)!=5 || alias[0]!="new" || alias[4]!="" { t.Fatal("slice") }
    all := Split("", "")
    if all==nil || len(all)!=0 || cap(all)!=0 { t.Fatal("empty") }
    if SplitN(text,":",0)!=nil { t.Fatal("nil") }
    short := SplitN(text,":",2)
    if short[0]!="z" || short[1]!="y:x:y:" || cap(short)!=2 { t.Fatal("positive limit") }
    unbounded := SplitN(text,":",-9)
    if len(unbounded)!=5 || cap(unbounded)!=5 || unbounded[4]!="" { t.Fatal("negative limit") }
}
`
	checkTypedIRStringUnits(t, false, []stringUnitCase{
		{"mixed", body, mixed, ""},
		{"split-only", body, `package offset
import "testing"
func TestOnly(t *testing.T) { if SplitLines("x:y",":")[1] != "y" { t.Fatal("split") } }
`, ""},
		{"splitn-only", "package offset\n", `package offset
import ("strings"; "testing")
func TestOnly(t *testing.T) { if strings.SplitN("x:y",":",2)[1] != "y" { t.Fatal("splitn") } }
`, "stock strings.SplitN source: different actual selected ordinary stock profile"},
		{"first-class", body, `package offset
import ("strings"; "testing")
func TestRetain(t *testing.T) { f:=strings.Split; if f("x:y",":")[1]!="y" { t.Fatal("split") } }
`, "unproved actual selected strings function reference"},
		{"dormant-first-class", body + "func retain() { f:=s.Split; _=f }\n", mixed, "unproved checked source strings use"},
		{"split-after", body, `package offset
import ("strings"; "testing")
func TestOther(t *testing.T) {
    if SplitLines("x:y",":")[0]!="x" || strings.SplitAfter("x:y",":")[0]!="x:" { t.Fatal("split") }
}
`, "unproved mixed strings stock operation"},
		{"external", body, `package offset_test
import ("example.org/unitindex"; _ "example.org/unitindex/a"; _ "example.org/unitindex/b"; "testing")
func TestOther(t *testing.T) { if offset.SplitLines("x:y",":")[0]!="x" { t.Fatal("split") } }
`, "multiple local source packages require stock initialization order proof"},
	})
}

func TestTypedIRUnitStringSplitAuthority(t *testing.T) {
	typedIRMathPureTestProfile(t)
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod": "module example.org/mixed-split-authority\n\ngo 1.23\n",
		"split.go": `package split
import "strings"
func Both(s, sep string, n int) ([]string, []string) {
    return strings.Split(s, sep), strings.SplitN(s, sep, n)
}
`,
		"split_test.go": `package split
import "testing"
func TestBoth(t *testing.T) {
    a,b := Both("x:y:z",":",2)
    if len(a)!=3 || len(b)!=2 { t.Fail() }
}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := loadTypedIR(dir, ".", "unit")
	if err != nil {
		t.Fatal(err)
	}
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || stock == nil || stock.stringIndex == nil {
		t.Fatal("missing exact mixed Split unit transaction", err)
	}
	s := stock.stringIndex
	if len(s.sites) != 2 || s.split == nil || s.splitN == nil || s.source.split.origin != s.split ||
		!s.source.splitN || s.revalidate() != nil {
		t.Fatal("different mixed unit call roster")
	}
	site := s.sites[0]
	if !q.ownsStandardImport(site.source.Type, s.split.Pkg()) ||
		q.ownsStandardImport(types.NewPackage(site.source.Type.Path(), site.source.Type.Name()), s.split.Pkg()) ||
		q.ownsStandardImport(site.source.Type, types.NewPackage("strings", "strings")) {
		t.Fatal("different exact mixed unit importer and dependency ownership")
	}
	for _, mutate := range []struct {
		name  string
		apply func() func()
	}{
		{"alternate-archive", func() func() {
			p.archiveSource = &typedIROrdinaryArchivedSource{}
			return func() { p.archiveSource = nil }
		}},
		{"manual-loader", func() func() {
			p.manualPlan = &typedIRManualPlan{}
			return func() { p.manualPlan = nil }
		}},
		{"changed-root", func() func() {
			before := p.TestRoots[0]
			p.TestRoots[0].Name = "Other"
			return func() { p.TestRoots[0] = before }
		}},
		{"changed-architecture-profile", func() func() {
			before := p.StockProfile.GoAMD64
			p.StockProfile.GoAMD64 = "v2"
			return func() { p.StockProfile.GoAMD64 = before }
		}},
		{"splitn-alone", func() func() {
			before := s.split
			s.split = nil
			return func() { s.split = before }
		}},
	} {
		t.Run(mutate.name, func(t *testing.T) {
			restore := mutate.apply()
			err := s.revalidate()
			restore()
			if err == nil || s.revalidate() != nil {
				t.Fatal("different or stale unit selection borrowed shared split authority", err)
			}
		})
	}
}

func TestTypedIRStockStringsSplitRevalidation(t *testing.T) {
	p := typedIRStringIndexTestProgram(t, `package main
import s "strings"
func observe(text, sep string) []string { return s.Split(text, sep) }
func main() {
    println(observe("a:b",":")[1])
    println(s.ToLower("ABC"))
}
`)
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || stock == nil || stock.stringIndex == nil {
		t.Fatal("missing checked Split transaction", err)
	}
	s := stock.stringIndex
	if !typedIRStringSplitSignature(s.split) || s.source.split.origin != s.split || s.splitN != nil ||
		s.source.splitUTF8 == (typedIRUTF8SDKSnapshot{}) || !s.sealed || s.revalidate() != nil {
		t.Fatal("missing sealed canonical Split source")
	}
	var site *typedIRCheckedExternalFunctionSite
	for _, candidate := range s.sites {
		if candidate.origin == s.split {
			site = candidate
			break
		}
	}
	if site == nil || !s.owns(site.source.Type, s.split.Pkg()) || !q.ownsStandardImport(site.source.Type, s.split.Pkg()) ||
		!types.Identical(site.signature.Results().At(0).Type(), types.NewSlice(types.Typ[types.String])) {
		t.Fatal("missing exact Split call and original source ownership")
	}
	if !typedIRPlainPanicCallbackFreeComposition(p, q) || typedIRPlainPanicCaseStringLeaf(p, q, site.source.Type, s.split.Pkg()) {
		t.Fatal("Split borrowed case-only panic composition")
	}

	sites := s.sites
	s.sites = nil
	for _, other := range sites {
		if other != site {
			s.sites = append(s.sites, other)
		}
	}
	censusErr := s.revalidate()
	s.sites = sites
	if censusErr == nil || !strings.Contains(censusErr.Error(), "unproved additional actual strings.Split site") ||
		s.revalidate() != nil {
		t.Fatal("omitted Split occurrence borrowed final emission authority", censusErr)
	}

	block := &site.caller.Blocks[site.block]
	instruction := block.Instrs[site.index]
	for _, row := range []struct {
		name string
		edit func(*IRInstr)
	}{
		{"swap-sampled-operands", func(op *IRInstr) { op.Inputs[0], op.Inputs[1] = op.Inputs[1], op.Inputs[0] }},
		{"changed-call-effect", func(op *IRInstr) { op.Spread = true }},
		{"function-reference", func(op *IRInstr) { op.Op = IRFuncRef }},
	} {
		t.Run(row.name, func(t *testing.T) {
			changed := typedIRMethodSiteCloneInstruction(instruction)
			row.edit(&changed)
			block.Instrs[site.index] = changed
			_, siteErr := s.checkedSite(site.caller, site.block, site.index)
			sealErr := s.revalidate()
			block.Instrs[site.index] = instruction
			if siteErr == nil || sealErr == nil || s.revalidate() != nil {
				t.Fatal("changed physical row borrowed checked Split authority", siteErr, sealErr)
			}
		})
	}
	use := ast.Unparen(site.expression.Fun).(*ast.SelectorExpr).Sel
	site.source.Info.Uses[use] = s.origin
	sourceErr := s.revalidate()
	site.source.Info.Uses[use] = s.split
	if sourceErr == nil {
		t.Fatal("different lexical origin acquired Split authority")
	}
	for _, path := range []string{"strings", "unicode/utf8", "internal/race"} {
		before := p.StockProfile.packages[path]
		changed := before
		if path == "internal/race" {
			changed.Imports = []string{"different"}
		} else {
			changed.GoFiles = append(append([]string(nil), before.GoFiles...), "unexpected.go")
		}
		p.StockProfile.packages[path] = changed
		drift := s.revalidate()
		p.StockProfile.packages[path] = before
		if drift == nil || s.revalidate() != nil {
			t.Fatal("different selected SDK borrowed checked Split authority", path, drift)
		}
	}
	before := s.source.split.origin
	s.source.split.origin = s.origin
	owned := s.owns(site.source.Type, site.origin.Pkg())
	s.source.split.origin = before
	if owned {
		t.Fatal("stale canonical owner retained import authority")
	}

	decoder := genericStringRangeBody
	genericStringRangeBody += "\n// altered"
	drift := s.revalidate()
	genericStringRangeBody = decoder
	if drift == nil || s.revalidate() != nil {
		t.Fatal("different rune decoder borrowed checked Split authority", drift)
	}

	if err := emitTypedIR(p, q); err != nil {
		t.Fatal(err)
	}
	raw := string(p.Compiler.files["src/go/main.rs"])
	if strings.Count(raw, "let __rg_n = -1i64;") != 1 || !strings.Contains(raw, "crate::go_memory::Slice::<Vec<u8>>::make") {
		t.Fatal("missing exact unlimited split emission")
	}
}
