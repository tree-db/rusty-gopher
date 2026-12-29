package compiler

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRUnitStringIndex(t *testing.T) {
	typedIRMathPureTestProfile(t)
	tool, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const mod = "example.org/unitindex"
	const unit = "package offset\n"
	const production = unit + "import s \"strings\"\nfunc Offset(x,y string) int {return s.Index(x,y)}\n"
	const cases = unit + `import "testing"
func TestOffset(t *testing.T) {
    if Offset("", "") != 0 || Offset("x", "missing") != -1 || Offset("aaabaaab", "aab") != 1 ||
       Offset("éx", "x") != 2 || Offset("x\x00\xff", "\x00\xff") != 1 || Offset("xx","") != 0 ||
       Offset("xx","xxx") != -1 || Offset("xx","y") != -1 { t.Fatal("offset") }
}
`
	const mixed = unit + `import ("testing"; "strings")
func Index(x,y string) int { return 17 }
func TestMixed(t *testing.T) {
    if Index("a","x")!=17 || Offset(strings.Repeat("à",64)+"!",strings.Repeat("à",32)+"!") != 64 {t.Fatal("mixed")}
}
`
	const sibling = `package offset_test
import ("testing"; o "example.org/unitindex"; _ "example.org/unitindex/a"; _ "example.org/unitindex/b")
func TestExternal(t *testing.T){ if o.Offset("ab","b")!=1 { t.Fatal("index") }}
`
	for _, row := range []struct{ name, body, test, refusal string }{
		{"search", production, cases, ""},
		{"mixed", production, mixed, ""},
		{"lower", unit, `package offset
import ("testing"; "strings")
func TestCase(t *testing.T){ if strings.ToLower("BÄ") != "bä" { t.Fatal("case") } }
`, "stock strings.ToLower source: different actual selected ordinary stock profile"},
		{"other", unit, `package offset
import ("testing";"strings")
func TestCut(t *testing.T){ strings.Index("a","b"); strings.Cut("ab","a") }
`, "different actual selected ordinary stock profile"},
		{"external", production, sibling, "multiple local source packages require stock initialization order proof"},
	} {
		t.Run(row.name, func(t *testing.T) {
			src := t.TempDir()
			out := filepath.Join(t.TempDir(), "crate")
			files := map[string]string{"go.mod": "module " + mod + "\n\ngo 1.23\n", "offset.go": row.body, "offset_test.go": row.test}
			if row.name == "external" {
				for _, name := range []string{"a", "b"} {
					files[name+"/init.go"] = "package " + name + "\nfunc init(){println(\"" + name + "\")}\n"
				}
			}
			for name, body := range files {
				path := filepath.Join(src, name)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			run := func(dir, bin string, args ...string) {
				t.Helper()
				c := exec.Command(bin, args...)
				c.Dir = dir
				if data, err := c.CombinedOutput(); err != nil {
					t.Fatalf("%s %v: %v\n%s", bin, args, err, data)
				}
			}
			run(src, "go", "test", "-count=1", ".")
			cmd := exec.Command(tool, "-test.run=^TestTypedIRStockStringIndexStartupScopeCLIChild$", "--", "translate",
				"--source", src, "--package", ".", "--tests", "unit", "--backend", "typed-ir", "--postprocess", "none", "--out", out)
			cmd.Env = append(os.Environ(), "RG_STRING_INDEX_STARTUP_SCOPE_CHILD=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if row.refusal != "" {
				var refusal Reject
				if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 2 || stdout.Len() != 0 ||
					json.Unmarshal(stderr.Bytes(), &refusal) != nil || refusal.Code != "typed-ir-unsupported" || !strings.Contains(refusal.Detail, row.refusal) {
					t.Fatalf("expected %q, got %v, stdout=%s stderr=%s", row.refusal, err, stdout.Bytes(), stderr.Bytes())
				}
				if _, err := os.Lstat(out); !os.IsNotExist(err) {
					t.Fatal("published refused original unit", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v %s", err, stderr.Bytes())
			}
			t.Run("runtime", func(t *testing.T) {
				requireTypedIRUnitRust(t)
				run(out, "cargo", "test", "--offline", "--locked", "--test", "original_go")
				run(out, "cargo", "test", "--release", "--offline", "--locked", "--test", "original_go")
			})
			if row.name != "search" {
				return
			}
			p, err := loadTypedIR(src, ".", "unit")
			if err != nil || len(p.TestRoots) != 1 || !typedIRStringUnitProfile(p) {
				t.Fatal("original unit", err)
			}
			actual := p.SourcePackage(p.TestRoots[0].Package).Type.Imports()
			for _, pkg := range actual {
				if pkg.Path() != "strings" {
					continue
				}
				check := func(good bool) {
					t.Helper()
					_, err := authenticateTypedIRStringSource(p, pkg, false, false, false, false, nil, true)
					if (err == nil) != good {
						t.Fatalf("admitted=%t: %v", good, err)
					}
				}
				check(true)
				profile := p.StockProfile.GoAMD64
				p.StockProfile.GoAMD64 = "v2"
				check(false)
				p.StockProfile.GoAMD64 = profile
				root := p.TestRoots[0]
				p.TestRoots[0].File = IRFileID(len(p.Files))
				check(false)
				p.TestRoots[0] = root
				p.TestRoots[0].Name = "Other"
				check(false)
				p.TestRoots[0] = root
				p.InitPackages = nil
				var buf strings.Builder
				if err := (irRustEmitter{p: p}).writePackageInitializers(&buf); err == nil || buf.Len() != 0 {
					t.Fatal("missing unit startup", err)
				}
				return
			}
			t.Fatal("missing actual strings import")
		})
	}
}
