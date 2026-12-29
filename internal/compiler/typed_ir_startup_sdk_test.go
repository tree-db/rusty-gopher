package compiler

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestTypedIRStartupSDKSource(t *testing.T) {
	const pin = "src/cmd/link/internal/ld/inittask.go"
	const unpinned = "src/cmd/link/internal/ld/unpinned.go"
	root := resolvedStartupSDKTestRoot(t)
	path := filepath.Join(root, filepath.FromSlash(pin))
	writeSource := func(name string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}

	data := bytes.Repeat([]byte("a"), typedIRStartupSDKSourceLimit)
	writeSource(path, data)
	got, err := readTypedIRStartupSDKSource(root, pin)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("read pinned path: %d bytes, %v", len(got), err)
	}

	writeSource(filepath.Join(root, filepath.FromSlash(unpinned)), []byte("package ld"))
	if _, err := readTypedIRStartupSDKSource(root, unpinned); err == nil {
		t.Fatal("read unpinned source")
	}
	writeSource(path, append(data, 'b'))
	if _, err := readTypedIRStartupSDKSource(root, pin); err == nil {
		t.Fatal("read oversized source")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := readTypedIRStartupSDKSource(root, pin); err == nil {
		t.Fatal("read missing source")
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := readTypedIRStartupSDKSource(root, pin); err == nil {
		t.Fatal("read directory as source")
	}
}

func TestTypedIRStartupSDKSourceRefusesLinks(t *testing.T) {
	const pin = "src/cmd/link/internal/ld/inittask.go"
	root := resolvedStartupSDKTestRoot(t)
	outside := t.TempDir()
	original := filepath.Join(outside, "inittask.go")
	if err := os.WriteFile(original, []byte("package ld"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(pin))
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(original, path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := readTypedIRStartupSDKSource(root, pin); err == nil {
		t.Fatal("read symlinked source")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := readTypedIRStartupSDKSource(root, pin); err == nil {
		t.Fatal("read source through symlinked SDK directory")
	}
}

func resolvedStartupSDKTestRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// The loader's selected Go and the Go that built the test binary are
// deliberately independent. The stock pseudo-package requires archive
// startup without making the test depend on a newer export-data decoder.
func TestTypedIRStartupSDKSelection(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("requires the pinned Linux/amd64 startup profile")
	}
	for key, value := range map[string]string{
		"GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "",
		"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
		"GOEXPERIMENT": "", "GOCACHEPROG": "",
	} {
		t.Setenv(key, value)
	}
	raw, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil || strings.TrimSpace(string(raw)) != "go1.26.3" {
		t.Skipf("requires the Go 1.26.3 driver: %q (%v)", raw, err)
	}
	t.Logf("loader built by %s, selected %s", runtime.Version(), strings.TrimSpace(string(raw)))

	selected, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	root := strings.TrimSpace(string(selected))
	link := filepath.Join(t.TempDir(), "selected")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	t.Run("publication", func(t *testing.T) { testTypedIRStartupSDKPublication(t, root) })
	t.Run("archive publication", func(t *testing.T) { testArchivedSDKPublication(t, root) })
	const module = "example.org/startup"
	for _, tc := range []struct {
		name       string
		importLine string
		localOnly  bool
		linked     bool
	}{
		{name: "source", localOnly: true},
		{name: "linked source", localOnly: true, linked: true},
		{name: "linked archives", linked: true, importLine: "import _ \"unsafe\"\n"},
		{name: "selected archives", importLine: "import _ \"unsafe\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.linked {
				t.Setenv("GOROOT", link)
			}
			dir := t.TempDir()
			for name, contents := range map[string]string{
				"go.mod":         "module " + module + "\n\ngo 1.23\n",
				"state/state.go": "package state\nvar N int\n",
				"a/a.go":         "package a\nimport \"" + module + "/state\"\nfunc init() { state.N = state.N*10 + 1 }\n",
				"b/b.go":         "package b\nimport \"" + module + "/state\"\nfunc init() { state.N = state.N*10 + 2 }\n",
				"main.go": "package main\n" + tc.importLine + "import (_ \"" + module + "/a\"; _ \"" + module +
					"/b\"; \"" + module + "/state\")\nfunc main() { println(state.N) }\n",
			} {
				path := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			p, err := loadTypedIR(dir, ".", "omit")
			if err != nil {
				t.Fatal(err)
			}
			if p.ordinaryStartup == nil || p.ordinaryStartup.localOnly != tc.localOnly {
				t.Fatalf("missing expected startup proof (localOnly=%t)", tc.localOnly)
			}
			if tc.linked && p.ordinaryStartup.sdk.reported != link {
				t.Fatalf("lost selected GOROOT: %s", p.ordinaryStartup.sdk.reported)
			}
			if err := p.checkStartupSDK(); err != nil {
				t.Fatal(err)
			}
			var order []string
			for _, id := range p.InitPackages {
				order = append(order, p.Packages[id].Path)
			}
			if want := []string{module + "/state", module + "/a", module + "/b", module}; !slices.Equal(order, want) {
				t.Fatalf("startup order %v, want %v", order, want)
			}
		})
	}
}

// The selection is the driver-reported path plus its resolved directory.
// Retargeting the link to an exact copy is still a different selection.
func testTypedIRStartupSDKPublication(t *testing.T, real string) {
	t.Helper()
	const pin = "src/cmd/link/internal/ld/inittask.go"
	for _, tc := range []string{"stable", "retarget", "replaced", "broken", "changed pin", "interior link"} {
		t.Run(tc, func(t *testing.T) {
			root := resolvedStartupSDKTestRoot(t)
			a, b, link := filepath.Join(root, "a"), filepath.Join(root, "b"), filepath.Join(root, "selected")
			copyPin := func(name string) {
				t.Helper()
				raw, err := os.ReadFile(filepath.Join(real, filepath.FromSlash(name)))
				if err != nil {
					t.Fatal(err)
				}
				for _, dir := range []string{a, b} {
					path := filepath.Join(dir, filepath.FromSlash(name))
					if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, raw, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			for name := range typedIRExecutableInitPins {
				copyPin(name)
			}
			for name := range typedIRArchivedRuntimeRootPins {
				copyPin(name)
			}
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			check(os.Symlink(a, link))
			program := &IRProgram{
				StockProfile:    &typedIRStockProfile{GoRoot: link},
				ordinaryStartup: &typedIROrdinaryStartup{sdk: captureTypedIRStartupSDK(link)},
			}
			check(program.checkStartupSDK())
			c := Compiler{files: map[string][]byte{"lib.rs": []byte("pub fn f() {}")}}
			parent := t.TempDir()
			out := filepath.Join(parent, "out")
			seen := false
			err := c.publishFilesChecked(out, "none", func() error {
				seen = true
				switch tc {
				case "retarget":
					check(os.Remove(link))
					check(os.Symlink(b, link))
					check(captureTypedIRStartupSDK(link).checkRuntimePins())
				case "replaced":
					check(os.Rename(a, a+".old"))
					check(os.Rename(b, a))
					check(captureTypedIRStartupSDK(link).checkRuntimePins())
				case "broken":
					check(os.Rename(a, a+".old"))
				case "changed pin":
					check(os.WriteFile(filepath.Join(a, pin), []byte("package ld"), 0600))
				case "interior link":
					check(os.Rename(filepath.Join(a, "src"), filepath.Join(a, "old")))
					check(os.Symlink(filepath.Join(b, "src"), filepath.Join(a, "src")))
				}
				return program.checkStartupSDK()
			})
			if !seen {
				t.Fatalf("did not reach publication check: %v", err)
			}
			if tc == "stable" {
				check(err)
				_, err := os.Stat(filepath.Join(out, "lib.rs"))
				check(err)
				return
			}
			if err == nil {
				t.Fatal("published after SDK drift")
			}
			left, err := os.ReadDir(parent)
			check(err)
			if len(left) != 0 {
				t.Fatalf("left staged or published files: %v", left)
			}
		})
	}
}

func testArchivedSDKPublication(t *testing.T, real string) {
	const task = "src/cmd/link/internal/ld/inittask.go"
	var runtimePin string
	for name := range typedIRArchivedRuntimeRootPins {
		if runtimePin == "" || name < runtimePin {
			runtimePin = name
		}
	}
	for _, tc := range []struct{ profile, change string }{
		{"plain", ""}, {"plain", runtimePin},
		{"command", ""}, {"command", runtimePin}, {"command", task},
		{"unit", ""}, {"unit", runtimePin}, {"unit", task}, {"unit", typedIRArchivedUnitDriver},
	} {
		t.Run(tc.profile+"-"+filepath.Base(tc.change), func(t *testing.T) {
			root := resolvedStartupSDKTestRoot(t)
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			copyPin := func(name string) {
				t.Helper()
				raw, err := os.ReadFile(filepath.Join(real, name))
				check(err)
				path := filepath.Join(root, name)
				check(os.MkdirAll(filepath.Dir(path), 0700))
				check(os.WriteFile(path, raw, 0600))
			}
			s := &typedIROrdinaryArchivedSource{sdk: captureTypedIRStartupSDK(root), graph: &typedIRArchivedGraph{}}
			s.env.GOROOT = root
			for name := range typedIRArchivedRuntimeRootPins {
				copyPin(name)
			}
			if tc.profile != "plain" {
				for name := range typedIRExecutableInitPins {
					copyPin(name)
				}
				if tc.profile == "unit" {
					s.unit = &typedIRArchivedUnitSource{}
					copyPin(typedIRArchivedUnitDriver)
				} else {
					s.graph.commandTasks = map[string]string{}
				}
			}
			p := &IRProgram{archiveSource: s}
			check(p.checkStartupSDK())
			c := Compiler{files: map[string][]byte{"lib.rs": []byte("pub fn f() {}")}}
			parent := t.TempDir()
			out := filepath.Join(parent, "out")
			seen := false
			err := c.publishFilesChecked(out, "none", func() error {
				seen = true
				if tc.change != "" {
					check(os.WriteFile(filepath.Join(root, tc.change), []byte("changed"), 0600))
				}
				return p.checkStartupSDK()
			})
			if !seen {
				t.Fatalf("missed pre-rename check: %v", err)
			}
			if tc.change == "" {
				check(err)
				_, err = os.Stat(filepath.Join(out, "lib.rs"))
				check(err)
				return
			}
			left, readErr := os.ReadDir(parent)
			check(readErr)
			if err == nil || len(left) != 0 {
				t.Fatalf("archive survived change to %s: %v, entries %v", tc.change, err, left)
			}
		})
	}
}

func TestTypedIRStartupSDKArchivePublication(t *testing.T) {
	root := resolvedStartupSDKTestRoot(t)
	s := &typedIROrdinaryArchivedSource{sdk: captureTypedIRStartupSDK(root)}
	s.env.GOROOT = root
	p := &IRProgram{archiveSource: s}
	if err := p.checkStartupSDK(); err != nil {
		t.Fatalf("startup-free archive: %v", err)
	}
	s.graph = &typedIRArchivedGraph{commandTasks: map[string]string{}}
	if err := p.checkStartupSDK(); err == nil || !strings.Contains(err.Error(), "pinned Go executable") {
		t.Fatalf("missing command pins: %v", err)
	}
	s.graph.commandTasks = nil
	s.unit = &typedIRArchivedUnitSource{}
	s.env.GOROOT = resolvedStartupSDKTestRoot(t)
	if err := p.checkStartupSDK(); err == nil || !strings.Contains(err.Error(), "SDK directory") {
		t.Fatalf("changed unit SDK: %v", err)
	}
}
