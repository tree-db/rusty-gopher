package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const typedIRUnrootedStringCaseCommand = `package main

import "strings"

func dormant(tag []byte, i int) byte { return strings.ToLower(string(tag[i]))[0] }
func wrapper(tag []byte) byte { return dormant(tag, 0) }

func main() { println(strings.Join([]string{"a", "b"}, "|")) }
`

func TestTypedIRUnrootedStringCaseCommand(t *testing.T) {
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/p12/control", func(*testing.T) string {
		return typedIRUnrootedStringCaseCommand
	}, "", "a|b\n")
}

func TestTypedIRUnrootedStringCaseUnit(t *testing.T) {
	const body = `package offset
import stock "strings"
func privateCase(tag []byte, i int) byte { return stock.ToLower(string(tag[i]))[0] }
`
	const input = `package offset
import (
    . "strings"
    "testing"
)
func wrapper(tag []byte) byte { return privateCase(tag, 0) }
func TestJoin(t *testing.T) {
    if Join([]string{"a", "b"}, "|") != "a|b" { t.Fatal("join") }
}
`
	const liveBody = `package offset
import "strings"
func dormant(s string) string { return strings.ToLower(s) }
func wrapper(s string) string { return dormant(s) }
`
	const liveTest = `package offset
import ("strings"; "testing")
func TestCallWrapper(t *testing.T) {
    if wrapper("KK") != "kk" || strings.Join([]string{"a", "b"}, "|")!="a|b" { t.Fatal("case") }
}
`
	checkTypedIRStringUnits(t, false, []stringUnitCase{
		{"two-files", body, input, ""},
		{"selected-root-reaches-case", liveBody, liveTest, ""},
	})
}

func TestTypedIRUnrootedStringCaseUnicodeImport(t *testing.T) {
	const source = `package main
import ("strings"; "unicode")
func dormant(s string) string { return strings.ToLower(s) }
func wrapper(s string) string { return dormant(s) }
func main() {
    println(strings.Join([]string{"a", "b"}, "|"))
    println(unicode.IsSpace(' '))
}
`
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/p12/unicode-import", func(*testing.T) string {
		return source
	}, "", "a|b\ntrue\n")
	withLiveCase := strings.Replace(source, "    println(unicode", "    println(wrapper(\"KK\"))\n    println(unicode", 1)
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/p12/live-unicode-import", func(*testing.T) string {
		return withLiveCase
	}, "", "a|b\nkk\ntrue\n")
	const table = "\nfunc table() { _ = unicode.Letter }\n"
	t.Run("dormant-table", func(t *testing.T) {
		checkTypedIRUnrootedCaseRefusal(t, source+table, "expected isolated direct rune calls")
	})
	t.Run("live-table", func(t *testing.T) {
		checkTypedIRUnrootedCaseRefusal(t, withLiveCase+table, "expected isolated direct rune calls")
	})
}

func TestTypedIRUnrootedStringCaseLiveCommandAndShadow(t *testing.T) {
	const source = `package main
import stock "strings"
func dormant(s string) string { return stock.ToLower(s) }
func wrapper(s string) string { return dormant(s) }
func parked(s string) string { return stock.ToLower(s) }
type local struct{}
func (local) ToLower(s string) string { return "local:" + s }
func main() {
    stock := local{}
    println(stock.ToLower("KK"))
    println(wrapper("KK"))
}
`
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/p12/live-shadow", func(*testing.T) string {
		return source
	}, "", "local:KK\nkk\n")
}

func TestTypedIRUnrootedStringCaseRefusals(t *testing.T) {
	const source = `package main
import "strings"
func dormant(s string) string { return strings.ToLower(s) }
func wrapper(s string) string { return dormant(s) }
func main() { println(strings.Join([]string{"a", "b"}, "|")) }
`
	for _, tc := range []struct {
		name, extra string
	}{
		{"exported-caller", "func Exported(s string) string { return wrapper(s) }"},
		{"escape", "func park() func(string) string { return wrapper }"},
		{"alias", "func park(s string) string { h := wrapper; return h(s) }"},
		{"nested-call", "func park(s string) func() string { return func() string { return wrapper(s) } }"},
		{"generic-caller", "func park[T any](s string) string { return wrapper(s) }"},
		{"deferred-caller", "func park(s string) { defer wrapper(s) }"},
		{"goroutine-caller", "func park(s string) { go wrapper(s) }"},
		{"method-caller", "type local struct{}; func (local) run(s string) string { return wrapper(s) }"},
		{"unsupported-neighbor", "func park(s string) string { return strings.ToUpper(s) }"},
		{"equal-fold", "func park(s string) bool { return strings.EqualFold(s, \"a\") }"},
		{"case-as-value", "func park() { f := strings.ToLower; _ = f }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTypedIRUnrootedCaseRefusal(t, source+tc.extra+"\n", "unproved checked source strings use")
		})
	}
	t.Run("missing-live-provider", func(t *testing.T) {
		withoutLive := strings.Replace(source, `strings.Join([]string{"a", "b"}, "|")`, `"a|b"`, 1)
		checkTypedIRUnrootedCaseRefusal(t, withoutLive, "typed-ir external package initialization not yet lowered: strings")
	})
	t.Run("cycle", func(t *testing.T) {
		cycle := strings.Replace(source, "return strings.ToLower(s)", "if len(s)>1 { return wrapper(s[1:]) }; return strings.ToLower(s)", 1)
		checkTypedIRUnrootedCaseRefusal(t, cycle, "unproved checked source strings use")
	})
}

func checkTypedIRUnrootedCaseRefusal(t *testing.T, source, detail string) {
	t.Helper()
	typedIRMathPureTestProfile(t)
	dir := t.TempDir()
	for name, data := range map[string]string{
		"go.mod":  "module example.org/p12/refusal\n\ngo 1.23\n",
		"main.go": source,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	tool, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "refused")
	cmd := exec.Command(tool, "-test.run=^TestTypedIRStockStringIndexStartupScopeCLIChild$", "--",
		"translate", "--source", dir, "--tests", "omit", "--backend", "typed-ir", "--postprocess", "none", "--out", out)
	cmd.Env = append(os.Environ(), "RG_STRING_INDEX_STARTUP_SCOPE_CHILD=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	var refused Reject
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 2 ||
		stdout.Len() != 0 || json.Unmarshal(stderr.Bytes(), &refused) != nil ||
		refused.Code != "typed-ir-unsupported" || !strings.Contains(refused.Detail, detail) {
		t.Fatalf("expected %q, got %v, stdout=%s stderr=%s", detail, err, stdout.Bytes(), stderr.Bytes())
	}
	if strings.Contains(detail, "unproved checked source") && (refused.Path != "main.go" || refused.Line == 0 || refused.Column == 0) {
		t.Fatal("missing checked refusal location", refused)
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		t.Fatal("published refused dormant case", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil || string(got) != source {
		t.Fatal("changed checked source", err)
	}
}

func TestTypedIRUnrootedStringCaseSeal(t *testing.T) {
	const source = `package main
import "strings"
func dormant() string { return strings.ToLower("HELLO") }
func wrapper() string { return dormant() }
func other() string { return "OTHER" }
func main() { println(strings.Join([]string{"a", "b"}, "|")) }
`
	p := typedIRStringIndexTestProgram(t, source)
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || stock == nil || stock.stringIndex == nil {
		t.Fatal("missing ordinary checked stock plan", err)
	}
	s := stock.stringIndex
	receipt := s.dormantCase
	if receipt == nil || !receipt.source.toLower || len(receipt.sites) != 1 || len(receipt.edges) != 1 ||
		len(receipt.decls) != 2 || len(s.sites) != 1 || len(s.references) != 0 || len(s.checkedUses) != 1 ||
		s.allowedOrigin(receipt.origin) || s.caseOrigin(receipt.origin) || s.source.caseSource.toLower || s.toLower != nil {
		t.Fatal("dormant source receipt entered a physical provider", receipt)
	}
	pkg := p.Packages[1].Source
	info := pkg.Info
	var caseID, edgeID *ast.Ident
	var edge typedIRUnrootedCaseCall
	for id := range receipt.sites {
		caseID = id
	}
	for id, row := range receipt.edges {
		edgeID, edge = id, row
	}
	for _, id := range []*ast.Ident{caseID, edgeID} {
		prior := info.Uses[id]
		delete(info.Uses, id)
		withoutFact := emitTypedIR(p, q)
		info.Uses[id] = prior
		if withoutFact == nil || !strings.Contains(withoutFact.Error(), "unproved checked source strings use") {
			t.Fatal("missing checked identifier acquired publication", withoutFact)
		}
	}
	old := info.Uses[caseID]
	different := types.NewFunc(old.Pos(), types.NewPackage("alternate/strings", "strings"), old.Name(), old.Type().(*types.Signature))
	info.Uses[caseID] = different
	rebound := emitTypedIR(p, q)
	info.Uses[caseID] = old
	if rebound == nil || !strings.Contains(rebound.Error(), "changed actual dormant strings.ToLower source census") {
		t.Fatal("a rebound case object acquired publication", rebound)
	}

	// Add a second ordinary incoming call after planning. Its checked
	// caller is already dormant, so classification alone still passes.
	other, _ := pkg.Type.Scope().Lookup("other").(*types.Func)
	decl := s.bindings.Graph.decls[other].decl
	ret := decl.Body.List[0].(*ast.ReturnStmt)
	oldResult := ret.Results[0]
	newID := *edgeID
	newCall := *edge.expr
	newCall.Fun = &newID
	ret.Results[0] = &newCall
	info.Uses[&newID] = edge.callee
	info.Types[&newID] = info.Types[edgeID]
	info.Types[&newCall] = info.Types[edge.expr]
	current, missing := s.unrootedStringCase(s.checkedUses)
	if missing != nil || current == nil || len(current.sites) != 1 || len(current.edges) != 2 {
		t.Fatal("added ordinary edge failed the independent structural proof", current, missing)
	}
	publishErr := emitTypedIR(p, q)
	ret.Results[0] = oldResult
	delete(info.Uses, &newID)
	delete(info.Types, &newID)
	delete(info.Types, &newCall)
	if publishErr == nil || !strings.Contains(publishErr.Error(), "changed actual dormant strings.ToLower source census") {
		t.Fatal("added edge retained prepared receipt", publishErr)
	}
	if len(p.Compiler.files) != 0 {
		t.Fatal("staged Rust escaped refused publication")
	}

	// Physical SDK revalidation must survive until final publication.
	tables := receipt.source.tables
	receipt.source.tables = [32]byte{}
	stale := emitTypedIR(p, q)
	receipt.source.tables = tables
	if stale == nil || !strings.Contains(stale.Error(), "changed actual dormant strings.ToLower source authentication") {
		t.Fatal("stale physical case digest acquired publication", stale)
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("restored exact dormant census", err)
	}
	if len(p.Compiler.files["go2rust-manifest.json"]) == 0 ||
		len(p.Compiler.files["src/go_native_string_case.rs"]) != 0 ||
		strings.Contains(string(p.Compiler.files["src/go/main.rs"]), "go_native_string_case") {
		t.Fatal("dormant proof changed the generated case runtime")
	}
}

func TestTypedIRUnrootedStringCaseStartupRoots(t *testing.T) {
	const source = `package main
import "strings"
func dormant(s string) string { return strings.ToLower(s) }
func wrapper(s string) string { return dormant(s) }
var initialized = wrapper("VAR")
func init() { println(wrapper("INIT")) }
func main() { println(initialized, strings.Join([]string{"a", "b"}, "|")) }
`
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/p12/startup", func(*testing.T) string {
		return source
	}, "", "init\nvar a|b\n")
}
