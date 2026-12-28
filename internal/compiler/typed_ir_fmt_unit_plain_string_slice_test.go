package compiler

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const typedIRUnitPlainStringSliceSource = `package trial

import ("fmt"; "testing")

func TestName(t *testing.T) {
	backing := []string{"left", "", "in\x00\xff", "", "right"}
	got := fmt.Sprintf("%s", backing[1:4])
	if got != "[ in\x00\xff ]" { t.Errorf("name: %q", got) }
	t.Run(got, func(t *testing.T) {})
	if indexed := fmt.Sprintf("%[1]s|%[1]s", any([]string{"a"})); indexed != "[a]|[a]" {
		t.Errorf("indexed format: %q", indexed)
	}
	if old := fmt.Sprintf("%v", []string{"old"}); old != "[old]" {
		t.Errorf("default format: %q", old)
	}
}
`

func typedIRUnitPlainStringSliceFixture(t *testing.T, file, source string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "original")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"go.mod": "module example.invalid/plain-slice-unit\n\ngo 1.26.3\n", file: source} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func typedIRUnitPlainStringSliceTranslate(root, out, tests string) (status int, reject *Reject) {
	defer func() {
		if raw := recover(); raw != nil {
			r, ok := raw.(Reject)
			if !ok {
				panic(raw)
			}
			reject = &r
		}
	}()
	return runTypedIR(root, ".", out, "none", "", tests), nil
}

func TestTypedIRUnitPlainStringSliceText(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	unit := func(body string) string {
		return "package trial\nimport (\"fmt\"; \"testing\")\nfunc TestGuard(t *testing.T) { " + body + " }\n"
	}
	for _, row := range []struct{ name, file, mode, source, refusal string }{
		{"selected-unit", "name_test.go", "unit", typedIRUnitPlainStringSliceSource, ""},
		{"flag", "name_test.go", "unit", unit(`println(fmt.Sprintf("%+s", []string{"a"}))`), "dynamic []string is not yet implemented"},
		{"width", "name_test.go", "unit", unit(`println(fmt.Sprintf("%3s", []string{"a"}))`), "dynamic []string is not yet implemented"},
		{"precision", "name_test.go", "unit", unit(`println(fmt.Sprintf("%.1s", []string{"a"}))`), "dynamic []string is not yet implemented"},
		{"quoted-list", "name_test.go", "unit", unit(`println(fmt.Sprintf("%q", []string{"a"}))`), "dynamic []string is not yet implemented"},
		{"named-elements", "name_test.go", "unit", unit(`type Label string; println(fmt.Sprintf("%s", []Label{"a"}))`), "directive for dynamic []"},
		{"named-interface", "name_test.go", "unit", unit(`type Carrier interface{}; var x Carrier=[]string{"a"}; println(fmt.Sprintf("%s", x))`), "dynamic []string is not yet implemented"},
		{"testing-varargs", "name_test.go", "unit", "package trial\nimport \"testing\"\nfunc TestGuard(t *testing.T) { t.Errorf(\"%s\", []string{\"a\"}) }\n", "dynamic []string is not yet implemented"},
		{"ordinary-command", "main.go", "omit", "package main\nimport \"fmt\"\nfunc main() { println(fmt.Sprintf(\"%s\", []string{\"a\"})) }\n", "dynamic []string is not yet implemented"},
	} {
		t.Run(row.name, func(t *testing.T) {
			root := typedIRUnitPlainStringSliceFixture(t, row.file, row.source)
			out := filepath.Join(filepath.Dir(root), "fresh")
			status, err := typedIRUnitPlainStringSliceTranslate(root, out, row.mode)
			src, e := os.ReadFile(filepath.Join(root, row.file))
			if e != nil || !bytes.Equal(src, []byte(row.source)) {
				t.Fatalf("ordinary translation changed authored source: %v", e)
			}
			if row.refusal != "" {
				if err == nil || err.Code != "typed-ir-unsupported" || !strings.Contains(err.Detail, row.refusal) {
					t.Fatalf("different typed refusal: %+v (status %d)", err, status)
				}
				if _, e = os.Lstat(out); !os.IsNotExist(e) {
					t.Fatalf("refusal wrote an output or symlink: %v", e)
				}
				return
			}
			if err != nil || status != 0 {
				t.Fatalf("selected unit refused: %+v (status %d)", err, status)
			}
			branches := 0
			if e = filepath.WalkDir(filepath.Join(out, "src"), func(path string, d fs.DirEntry, e error) error {
				if e != nil || d.IsDir() || !strings.HasSuffix(path, ".rs") {
					return e
				}
				raw, e := os.ReadFile(path)
				if e != nil {
					return e
				}
				if n := bytes.Count(raw, []byte("let mut fmt_strings_out = vec![b'[']")); n != 0 {
					if !bytes.Contains(raw, []byte(".get(fmt_string_at)")) || !bytes.Contains(raw, []byte("crate::go_fmt_scalar::render(")) {
						t.Error("missing the actual ordinary Sprintf slice renderer")
					}
					branches += n
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			if branches != 2 {
				t.Fatalf("expected one branch per actual %%s box, not per directive or on the sibling %%v box: %d", branches)
			}
		})
	}
}

func TestTypedIRUnitPlainStringSliceTextUseCustody(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	const source = `package trial
import ("fmt"; "testing")
func TestName(t *testing.T) { println(fmt.Sprintf("%s", []string{"a"})) }
`
	root := typedIRUnitPlainStringSliceFixture(t, "name_test.go", source)
	p, err := loadTypedIR(root, ".", "unit")
	if err != nil || len(p.TestRoots) != 1 {
		t.Fatalf("actual selected Go test: %v", err)
	}
	b, err := prepareTypedIRReachableFunctions(p, typedIRRoot{Func: p.TestRoots[0].Object})
	if err != nil {
		t.Fatal(err)
	}
	if err = lowerTypedIRInstances(p, b); err != nil {
		t.Fatal(err)
	}
	inv, err := collectTypedIRInterfaceInventory(p, b)
	if err != nil {
		t.Fatal(err)
	}
	local, err := inv.localRoots()
	if err != nil || len(local) != 0 {
		t.Fatalf("unexpected local method growth in custody fixture: %v", err)
	}
	q, err := inv.finish()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = prepareTypedIRStock(q, b); err != nil {
		t.Fatal(err)
	}
	dynamic, err := q.dynamicMethodRoots()
	if err != nil || len(dynamic) != 0 {
		t.Fatalf("unexpected dynamic method growth in custody fixture: %v", err)
	}
	if err = q.bindDynamicMethods(b); err != nil {
		t.Fatal(err)
	}
	if err = bindTypedIRTestRoots(p, b); err != nil {
		t.Fatal(err)
	}
	if err = verifyTypedIR(p); err != nil {
		t.Fatal(err)
	}
	if len(q.fmtPieces) != 1 {
		t.Fatal("fixture must have exactly one checked format site")
	}
	for site, pieces := range q.fmtPieces {
		f := site.fn
		var block *IRBlock
		var call IRInstr
		for i := range f.Blocks {
			for _, op := range f.Blocks[i].Instrs {
				if op.Op == IRCall && op.Symbol == site.symbol && len(op.Inputs) == 2 && op.Inputs[0] == site.format && op.Inputs[1] == site.pack {
					if block != nil {
						t.Fatal("ambiguous checked call")
					}
					block = &f.Blocks[i]
					call = op
				}
			}
		}
		if block == nil || len(pieces) != 1 || !typedIRFmtPlainStringSliceTextSpec(pieces[0].spec) {
			t.Fatal("missing real selected plain unit site")
		}
		plan, err := q.standardInterfaceCall(site.symbol)
		if err != nil || plan == nil {
			t.Fatalf("canonical Sprintf: %v", err)
		}
		d, err := q.nativeFmtDomainCensus(f)
		if err != nil {
			t.Fatal(err)
		}
		args, err := d.packedValues(site.pack)
		if err != nil || len(args) != 1 {
			t.Fatalf("genuine synthesized argument: %v", err)
		}
		box := d.defs[args[0]]
		em := irRustEmitter{p: p, fn: f, interfaces: q}
		if ok, err := em.unitPlainStringSliceTextBox(box); !ok || err != nil {
			t.Fatalf("actual positive final binding: %v", err)
		}
		for _, row := range []struct {
			name     string
			mutated  IRInstr
			emission string
		}{
			{"pack-select-send", IRInstr{Op: IRSelectCommit, SelectCases: []IRSelectionCase{{Send: site.pack}}}, "different actual unit string-slice fmt pack"},
			{"pack-select-channel", IRInstr{Op: IRSelectReady, SelectCases: []IRSelectionCase{{Channel: site.pack}}}, "different actual unit string-slice fmt pack"},
			{"boxed-select-send", IRInstr{Op: IRSelectCommit, SelectCases: []IRSelectionCase{{Send: args[0]}}}, "different actual unit string-slice fmt box"},
			{"pack-extra-input", IRInstr{Op: IRLen, Inputs: []IRValueID{site.pack}}, "spread/shared variadic argument domain"},
		} {
			t.Run(row.name, func(t *testing.T) {
				// These are deliberately adversarial post-check use edges,
				// not Go source or valid select IR. Neither planner nor
				// final emission may reuse the old single-use transaction.
				original := block.Instrs
				block.Instrs = append(append([]IRInstr(nil), original...), row.mutated)
				defer func() { block.Instrs = original }()
				if len(row.mutated.SelectCases) != 0 {
					got, e := q.nativeFmtDomainCensus(f)
					if e != nil || got.uses[site.pack] != 1 || got.uses[args[0]] != 1 {
						t.Fatalf("select-only adverse changed the original ordinary use census: %v", e)
					}
				}
				wantPlan := "typed-ir native fmt directive for dynamic []string is not yet implemented"
				if len(row.mutated.Inputs) != 0 {
					wantPlan = "typed-ir native fmt spread/shared variadic argument domain is not yet implemented"
				}
				if e := q.proveNativeFmtDomain(f, call, plan); e == nil || e.Error() != wantPlan {
					t.Fatalf("different planning receipt for extra physical use: %v", e)
				}
				if ok, e := em.unitPlainStringSliceTextBox(box); ok || e == nil || !strings.Contains(e.Error(), row.emission) {
					t.Fatalf("render recheck accepted stale use: %v / %v", ok, e)
				}
				if len(p.Compiler.files) != 0 {
					t.Fatal("adverse custody test emitted files")
				}
			})
		}
		t.Run("unrelated-select-edge", func(t *testing.T) {
			// Synthetic metadata on the format value alone is not a
			// real extra use of either synthetic pack or immediate box.
			original := block.Instrs
			block.Instrs = append(append([]IRInstr(nil), original...),
				IRInstr{Op: IRSelectCommit, SelectCases: []IRSelectionCase{{Send: site.format}}})
			defer func() { block.Instrs = original }()
			if e := q.proveNativeFmtDomain(f, call, plan); e != nil {
				t.Fatalf("unrelated select edge denied planning: %v", e)
			}
			if ok, e := em.unitPlainStringSliceTextBox(box); !ok || e != nil {
				t.Fatalf("unrelated select edge denied render check: %v", e)
			}
		})
		if ok, e := em.unitPlainStringSliceTextBox(box); !ok || e != nil {
			t.Fatalf("restored positive binding: %v", e)
		}
	}
}
