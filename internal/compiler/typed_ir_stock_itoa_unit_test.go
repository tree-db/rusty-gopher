package compiler

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stockItoaUnitModule = "example.invalid/stock-itoa-unit"

const stockItoaUnitProduction = `package decimal
import "strconv"
var sampled int
func next(n int) int { sampled=sampled*10+n; return -n }
func Render(n int) string { return strconv.Itoa(n) }
func Itoa(n int) int { return n+1 }
`

const stockItoaUnitTests = `package decimal
import ("strconv"; "testing")
func TestDecimal(t *testing.T) {
	if Render(-9223372036854775808) != "-9223372036854775808" ||
	   Render(-7) != "-7" || Render(0) != "0" || Render(9) != "9" ||
	   Render(9223372036854775807) != "9223372036854775807" { t.Fatal("decimal bytes") }
}
func TestEvaluation(t *testing.T) {
	sampled=0
	a:=strconv.Itoa(next(1))
	strconv.Itoa(next(2))
	b:=strconv.Itoa(next(3))
	if a!="-1" || b!="-3" || sampled!=123 || Itoa(7)!=8 { t.Fatal("argument order or local owner") }
}
`

func stockItoaUnitFixture(t *testing.T, production, tests string) string {
	t.Helper()
	source := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":     "module " + stockItoaUnitModule + "\n\ngo 1.23\n",
		"decimal.go": production, "decimal_test.go": tests,
	} {
		if body == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(source, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return source
}

func stockItoaUnitTranslate(t *testing.T, source, mode, out string) (int, string, string) {
	t.Helper()
	tool, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(tool, "-test.run=^TestTypedIRStockStringIndexStartupScopeCLIChild$", "--",
		"translate", "--source", source, "--package", ".", "--tests", mode,
		"--backend", "typed-ir", "--postprocess", "none", "--out", out)
	cmd.Env = append(os.Environ(), "RG_STRING_INDEX_STARTUP_SCOPE_CHILD=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(stdout), stderr.String()
}

func TestTypedIRStockItoaUnit(t *testing.T) {
	typedIRMathPureTestProfile(t)
	source := stockItoaUnitFixture(t, stockItoaUnitProduction, stockItoaUnitTests)
	native := exec.Command("go", "test", "-count=1", "-json", ".")
	native.Dir = source
	events, err := native.Output()
	if err != nil {
		t.Fatalf("native original tests: %v\n%s", err, events)
	}
	seen := make(map[string]int)
	for _, line := range bytes.Split(bytes.TrimSpace(events), []byte("\n")) {
		var event struct{ Action, Package, Test string }
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		if event.Action == "pass" && event.Package == stockItoaUnitModule && event.Test != "" {
			seen[event.Test]++
		}
	}
	if len(seen) != 2 || seen["TestDecimal"] != 1 || seen["TestEvaluation"] != 1 {
		t.Fatalf("native original test census: %v", seen)
	}

	out := filepath.Join(t.TempDir(), "crate")
	status, stdout, stderr := stockItoaUnitTranslate(t, source, "unit", out)
	if status != 0 {
		if _, err := os.Lstat(out); !os.IsNotExist(err) {
			t.Fatalf("refused unit translation left output: %v", err)
		}
		t.Fatalf("unit translation exit %d, stdout=%q, stderr=%q", status, stdout, stderr)
	}
	for _, mode := range []string{"debug", "release"} {
		t.Run(mode, func(t *testing.T) {
			requireTypedIRUnitRust(t)
			target := t.TempDir()
			args := []string{"test", "--offline", "--locked", "--test", "original_go", "--no-run", "--target-dir", target, "--message-format=json"}
			if mode == "release" {
				args = append(args, "--release")
			}
			cmd := exec.Command("cargo", args...)
			cmd.Dir = out
			data, err := cmd.Output()
			if err != nil {
				t.Fatalf("compile original unit harness: %v\n%s", err, data)
			}
			var binary string
			for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
				var artifact struct {
					Reason, Executable string
					Target             struct{ Name string }
				}
				if err := json.Unmarshal(line, &artifact); err != nil {
					t.Fatal(err)
				}
				if artifact.Reason == "compiler-artifact" && artifact.Target.Name == "original_go" && artifact.Executable != "" {
					if binary != "" {
						t.Fatal("multiple generated original unit harnesses")
					}
					binary = artifact.Executable
				}
			}
			if filepath.Dir(binary) != filepath.Join(target, mode, "deps") {
				t.Fatalf("unexpected %s original unit harness %q", mode, binary)
			}
			receipt := filepath.Join(t.TempDir(), "original-go.json")
			cmd = exec.Command(binary)
			cmd.Dir = out
			cmd.Env = append(os.Environ(), "PATH=/nonexistent", "GO2RUST_TEST_RECEIPT="+receipt)
			if data, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("run Go-free original unit harness: %v\n%s", err, data)
			}
			raw, err := os.ReadFile(receipt)
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				Schema string
				Roots  []struct {
					Package string `json:"package_hex"`
					Source  string `json:"source_hex"`
					Name    string `json:"declared_name_hex"`
					Report  struct {
						Name                      string `json:"name_hex"`
						Finished, Failed, Skipped bool
					}
				}
			}
			if err := json.Unmarshal(raw, &result); err != nil || result.Schema != "go2rust-generic-tests/v1" {
				t.Fatalf("invalid original test receipt: %v\n%s", err, raw)
			}
			encode := func(s string) string { return hex.EncodeToString([]byte(s)) }
			want := map[string]bool{encode("TestDecimal"): true, encode("TestEvaluation"): true}
			for _, root := range result.Roots {
				if root.Package != encode(stockItoaUnitModule) || root.Source != encode("decimal_test.go") ||
					!want[root.Name] || root.Report.Name != root.Name ||
					!root.Report.Finished || root.Report.Failed || root.Report.Skipped {
					t.Fatalf("unexpected original root or completion: %s", raw)
				}
				delete(want, root.Name)
			}
			if len(want) != 0 {
				t.Fatalf("missing original unit roots: %s", raw)
			}
		})
	}
}

func TestTypedIRStockItoaUnitRefusals(t *testing.T) {
	typedIRMathPureTestProfile(t)
	for _, row := range []struct {
		name, source, tests, mode, detail string
	}{
		{"non-unit library", stockItoaUnitProduction, "", "omit", "different actual canonical ordinary stock Itoa call"},
		{"retained value", "package decimal\n", `package decimal
import ("strconv"; "testing")
func TestRefused(t *testing.T) { var f func(int) string = strconv.Itoa; if f(3)!="3" { t.Fatal("retained") } }
`, "unit", "different actual canonical ordinary stock Itoa call"},
		{"other strconv operation", "package decimal\n", `package decimal
import ("strconv"; "testing")
func TestRefused(t *testing.T) { strconv.AppendInt(nil, 5, 10) }
`, "unit", "stock strconv"},
	} {
		t.Run(row.name, func(t *testing.T) {
			src := stockItoaUnitFixture(t, row.source, row.tests)
			out := filepath.Join(t.TempDir(), "crate")
			status, stdout, stderr := stockItoaUnitTranslate(t, src, row.mode, out)
			var refusal Reject
			if status != 2 || stdout != "" || json.Unmarshal([]byte(stderr), &refusal) != nil ||
				refusal.Code != "typed-ir-unsupported" || !strings.Contains(refusal.Detail, row.detail) {
				t.Fatalf("exit %d, stdout=%q, stderr=%q", status, stdout, stderr)
			}
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatalf("refused unit translation left output: %v", err)
			}
		})
	}
}
