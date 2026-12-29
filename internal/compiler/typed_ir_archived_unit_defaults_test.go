package compiler

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTypedIRArchiveUnitHistoricalDefaults(t *testing.T) {
	archiveTestProfile(t)
	v := archiveUnitVariation()
	v.language = "1.12"
	v.localMembers[0].body = strings.Replace(v.localMembers[0].body, "if State", "forward(t)\n\tif pairCalls != 1 { t.Fatal(\"pair evaluations\", pairCalls) }\n\tif State", 1)
	v.localMembers[0].body += `
var pairCalls int
func pair() (int, string) { pairCalls++; return 7, "ok" }
func note(t *testing.T) { (t).Log((pair())) }
func forward(t *testing.T) { note((t)) }
func shadow(t *testing.T) { _ = func(t *testing.T) { note(t) } }
type Local struct{}
func (Local) Parallel() {}
func ordinary() { var x interface{ Parallel() } = Local{}; x.Parallel() }
`
	app := archiveTestMakeFixture(t, v)
	native := exec.Command("go", "test", "-p", "1", "-mod=readonly", "-count=1", "-v", ".")
	native.Dir = app
	raw, err := native.CombinedOutput()
	internalLogs := 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "    same_test.go:") && strings.HasSuffix(line, ": 7 ok") {
			internalLogs++
		}
	}
	if err != nil || strings.Count(string(raw), "--- PASS: TestState") != 2 ||
		strings.Count(string(raw), ": 7 ok\n") != 1 || internalLogs != 1 {
		t.Fatalf("native variants: %v\n%s", err, raw)
	}
	t.Logf("native unit report:\n%s", raw)
	defaults, err := typedIRGoOutput(app, "list", "-mod=readonly", "-test", "-f", "{{if eq .ImportPath \"example.test/command.test\"}}{{.DefaultGODEBUG}}{{end}}", ".")
	if err != nil || !strings.Contains(string(defaults), "panicnil=1") {
		t.Fatalf("missing historic launcher profile: %v %s", err, defaults)
	}
	t.Logf("launcher defaults: %s", defaults)
	p, err := loadArchiveUnit(app)
	if err != nil {
		t.Fatal(err)
	}
	if p.archiveSource == nil || p.archiveSource.compatibility == nil || p.archiveSource.unit == nil || p.Entry != 0 || len(p.TestRoots) != 2 {
		t.Fatal("archive unit launcher or selected variants missing")
	}
	if _, err := p.archiveSource.compatibilityReceipt(p); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "rust")
	if status := runTypedIR(app, ".", out, "none", "", "unit"); status != 0 {
		t.Fatalf("unit CLI exit %d", status)
	}
	data, err := os.ReadFile(filepath.Join(out, "go2rust-ordinary-archive-compatibility.json"))
	if err != nil {
		t.Fatal(err)
	}
	var receipt typedIRArchivedCompatibilityReceipt
	if err = json.Unmarshal(data, &receipt); err != nil || receipt.Language != "1.12" || receipt.EffectiveDefaults != strings.TrimSpace(string(defaults)) || receipt.TableSHA != typedIRArchivedGodebugTableSHA {
		t.Fatalf("wrong launcher receipt: %v %s", err, data)
	}
	if debug, release := runArchiveUnitOwners(t, out, true, false, "7 ok\n"), runArchiveUnitOwners(t, out, true, true, "7 ok\n"); debug != release {
		t.Fatal("different startup between archived unit profiles")
	}

	s := p.archiveSource
	requireRefusal := func(name string) {
		t.Helper()
		if proof, err := s.compatibilityReceipt(p); err == nil || proof != nil {
			t.Fatal("accepted " + name)
		}
	}
	s.unit.defaultGODEBUG += "x"
	requireRefusal("changed launcher")
	s.unit.defaultGODEBUG = s.graph.defaultGODEBUG
	s.unit.runtimeRoots = nil
	requireRefusal("missing launcher roots")
	s.unit.runtimeRoots = s.graph.runtimeRoots
	s.env.GOAMD64 = "v2"
	requireRefusal("changed profile")
	s.env.GOAMD64 = "v1"
	roots := p.TestRoots
	p.TestRoots = nil
	requireRefusal("missing test roots")
	p.TestRoots = roots
	if _, err := s.compatibilityReceipt(p); err != nil {
		t.Fatal(err)
	}
}

func TestTypedIRArchiveUnitHistoricalGenericCalls(t *testing.T) {
	for _, tc := range []struct{ name, call, body, log string }{
		{"inferred", "note((t), 1)", `func note[A any](t *testing.T, _ A) { t.Log("inferred") }`, "inferred"},
		{"explicit", "note[int]((t), 1)", `func note[A any](t *testing.T, _ A) { t.Log("explicit") }`, "explicit"},
		{"multiple", `(note[int, string])(1, (t), "argument")`, `func note[A, B any](_ A, t *testing.T, _ B) { t.Log("multiple") }`, "multiple"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			archiveTestProfile(t)
			v := archiveUnitVariation()
			v.language = "1.20"
			v.localMembers[0].body = strings.Replace(v.localMembers[0].body, "if State", "t.Log(\"before\")\n\t"+tc.call+"\n\tt.Log(\"after\")\n\tif State", 1)
			v.localMembers[0].body += "\n" + tc.body + "\n"
			app := archiveTestMakeFixture(t, v)
			native := exec.Command("go", "test", "-p", "1", "-mod=readonly", "-count=1", "-v", ".")
			native.Dir = app
			raw, err := native.CombinedOutput()
			var events []string
			for _, line := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(line, "    same_test.go:") {
					_, message, _ := strings.Cut(strings.TrimPrefix(line, "    same_test.go:"), ": ")
					events = append(events, message)
				}
				if strings.HasPrefix(line, "=== RUN") || strings.HasPrefix(line, "--- PASS") {
					events = append(events, strings.TrimSpace(strings.SplitN(line, " (", 2)[0]))
				}
			}
			want := []string{"=== RUN   TestState", "before", tc.log, "after", "--- PASS: TestState", "=== RUN   TestState", "--- PASS: TestState"}
			if err != nil || !slices.Equal(events, want) {
				t.Fatalf("native historical roots: %v, events %q, want %q\n%s", err, events, want, raw)
			}
			t.Logf("native historical root events: %q", events)
			defaults, err := typedIRGoOutput(app, "list", "-mod=readonly", "-test", "-f", "{{if eq .ImportPath \"example.test/command.test\"}}{{.DefaultGODEBUG}}{{end}}", ".")
			if err != nil || !strings.Contains(string(defaults), "panicnil=1") {
				t.Fatalf("missing historical launcher profile: %v %s", err, defaults)
			}

			out := filepath.Join(t.TempDir(), "rust")
			func() {
				defer func() {
					if r := recover(); r != nil {
						if reject, ok := r.(Reject); ok {
							t.Fatalf("unit CLI rejected %s: %s", reject.Code, reject.Detail)
						}
						panic(r)
					}
				}()
				if status := runTypedIR(app, ".", out, "none", "", "unit"); status != 0 {
					t.Fatalf("unit CLI exit %d", status)
				}
			}()
			data, err := os.ReadFile(filepath.Join(out, "go2rust-ordinary-archive-compatibility.json"))
			if err != nil {
				t.Fatal(err)
			}
			var receipt typedIRArchivedCompatibilityReceipt
			if err = json.Unmarshal(data, &receipt); err != nil || receipt.Language != "1.20" ||
				receipt.EffectiveDefaults != strings.TrimSpace(string(defaults)) || receipt.TableSHA != typedIRArchivedGodebugTableSHA {
				t.Fatalf("wrong historical launcher receipt: %v %s", err, data)
			}
			t.Logf("historical launcher receipt: %s", data)
			logs := []string{"before\n", tc.log + "\n", "after\n"}
			if debug, release := runArchiveUnitOwners(t, out, true, false, logs...), runArchiveUnitOwners(t, out, true, true, logs...); debug != release {
				t.Fatal("different startup between archived unit profiles")
			}
		})
	}
}

func TestTypedIRArchiveUnitHistoricalGenericRefusals(t *testing.T) {
	for _, tc := range []struct{ name, use, body string }{
		{"instantiated_parameter", "unchecked(nil, t)", `func unchecked[A any](_ *testing.T, _ A) {}`},
		{"explicit_instantiated_parameter", "unchecked[int](nil, 1, t)", `func unchecked[A, B any](_ *testing.T, _ A, _ B) {}`},
		{"indexed_value", "values := singleton(note[int]); values[0](t, 1)", `func singleton[A any](x A) [1]A { return [1]A{x} }`},
		{"explicit_nil_value", "f := note[int]; f(nil, 1)", ""},
		{"captured_handle", "saved = func() { note[int](t, 1) }", `var saved func()`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			archiveTestProfile(t)
			v := archiveUnitVariation()
			v.language = "1.20"
			v.localMembers[0].body += "\nfunc note[A any](t *testing.T, _ A) { t.Log(\"note\") }\n" + tc.body + "\n"
			v.localMembers[0].body += "func dormant(t *testing.T) { " + tc.use + " }\n"
			app := archiveTestMakeFixture(t, v)
			native := exec.Command("go", "test", "-p", "1", "-mod=readonly", "-count=1", ".")
			native.Dir = app
			if raw, err := native.CombinedOutput(); err != nil {
				t.Fatalf("invalid native refusal case: %v\n%s", err, raw)
			}
			out := filepath.Join(t.TempDir(), "rust")
			func() {
				defer func() {
					r := recover()
					const detail = "historical unit testing handle requires a direct checked receiver or concrete parameter"
					if reject, ok := r.(Reject); !ok || reject.Code != "typed-ir-source" || !strings.Contains(reject.Detail, detail) {
						t.Fatalf("expected historical handle refusal, got %v", r)
					}
					t.Logf("historical handle refusal: %v", r)
				}()
				runTypedIR(app, ".", out, "none", "", "unit")
			}()
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatalf("published refused historical unit: %v", err)
			}
		})
	}
}

func TestTypedIRArchiveUnitHistoricalRefusals(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"parallel", "t.Parallel()", "testing.Parallel"},
		{"interface", "var x interface{ Parallel() } = t; x.Parallel()", "testing handle"},
		{"explicit interface", "x:=interface{ Parallel() }(t); x.Parallel()", "testing handle"},
		{"argument", "func(x interface{Parallel()}){ x.Parallel() }((t))", "testing handle"},
		{"embedded", "var x interface{Parallel()} = struct{*testing.T}{t}; x.Parallel()", "testing handle"},
		{"copied", "var v testing.T; var x interface{Parallel()} = &v; x.Parallel()", "testing handle"},
		{"alias", "type h = *testing.T; var v h = t; var x interface{Parallel()} = v; x.Parallel()", "testing handle"},
		{"escaped method", "report := t.Error; report(1)", "testing.Error"},
		{"captured receiver", `saved = func() { t.Log("late") }`, "testing handle"},
		{"captured argument", "saved = func() { note(t) }", "testing handle"},
		{"nil handle", "note(nil)", "testing handle"},
		{"nil indirect", "f := note; f(nil)", "testing handle"},
		{"nil literal", "func(h *testing.T) { h.Fail() }(nil)", "testing handle"},
		{"reassigned", "t = nil; note(t)", "testing handle"},
		{"nested capture", "saved = func() { saved = func() { note(t) } }", "testing handle"},
		{"nonbasic", "t.Error([]int{1})", "basic operands"},
		{"mixed tuple", "t.Log((mixed()))", "basic operands"},
		{"spread", `t.Log([]interface{}{7, "ok"}...)`, "testing.Log"},
		{"captured tuple receiver", "saved = func() { t.Log((pair())) }", "testing handle"},
		{"recover", "_ = recover()", "panicnil"},
		{"channel", "_ = make(chan int)", "scheduler"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			archiveTestProfile(t)
			v := archiveUnitVariation()
			v.language = "1.12"
			v.localMembers[0].body += "\nvar saved func()\nfunc note(t *testing.T) { t.Log(\"note\") }\n"
			v.localMembers[0].body += "\nfunc dormant(t *testing.T) { " + tc.body + " }\n"
			switch tc.name {
			case "nil handle", "nil indirect", "nil literal", "reassigned":
				v.localMembers[0].body = strings.Replace(v.localMembers[0].body, "if State", "dormant(t)\n\tif State", 1)
			case "mixed tuple", "spread", "captured tuple receiver":
				v.localMembers[0].body = strings.Replace(v.localMembers[0].body, "if State", "dormant(t)\n\tif State", 1)
				v.localMembers[0].body += `
func mixed() (int, []int) { return 7, []int{1} }
func pair() (int, string) { return 7, "ok" }
`
			}
			app := archiveTestMakeFixture(t, v)
			p, err := loadArchiveUnit(app)
			if err == nil {
				_, err = p.archiveSource.compatibilityReceipt(p)
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s refusal, got %v", tc.want, err)
			}
			out := filepath.Join(t.TempDir(), "rust")
			func() {
				defer func() {
					r := recover()
					if reject, ok := r.(Reject); !ok || reject.Code != "typed-ir-source" || !strings.Contains(reject.Detail, tc.want) {
						t.Fatalf("expected historical source refusal for %s, got %v", tc.want, r)
					}
				}()
				runTypedIR(app, ".", out, "none", "", "unit")
			}()
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatalf("published refused historical unit: %v", err)
			}
		})
	}
}
