package compiler

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibraryCargoFacadeSpecializations(t *testing.T) {
	source := filepath.Join("..", "..", "upstream", "zyedidia-stack-fa8e326")
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS", "GOROOT", "CGO_ENABLED")
	cmd.Dir = source
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]string
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, err := verifiedHeapProfileFromEnvironment(heapMode, env); err != nil {
		t.Skipf("stack replay requires the pinned heap profile: %v", err)
	}
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	out := filepath.Join(t.TempDir(), "lib")
	os.Args = []string{"go2rust", "translate", "--source", source, "--out", out, "--postprocess", "none",
		"--package", "./stack", "--append-profile", heapMode, "--crate-name", "stack"}
	if Run() != 0 {
		t.Fatal("stack translation failed")
	}
	data, err := os.ReadFile(filepath.Join(out, "src", "lib.rs"))
	if err != nil {
		t.Fatal(err)
	}
	_, facade, ok := strings.Cut(string(data), "pub mod go_package")
	for _, prefix := range []string{"__rg_ctor_g_New_", "__rg_record_g_Stack_"} {
		for _, typ := range []string{"int", "string"} {
			if !ok || strings.Count(facade, "::"+prefix+typ+";") != 1 {
				t.Fatalf("missing or duplicated %s%s in %q", prefix, typ, facade)
			}
		}
	}
}

func TestLibraryCargoFacadeFlatMethods(t *testing.T) {
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	source := filepath.Join("..", "..", "upstream", "leveldb-bloom")
	out := filepath.Join(t.TempDir(), "lib")
	os.Args = []string{"go2rust", "translate", "--source", source, "--out", out,
		"--postprocess", "none", "--package", "./bloom", "--tests", "omit", "--crate-name", "auto"}
	if Run() != 0 {
		t.Fatal("bloom translation failed")
	}
	data, err := os.ReadFile(filepath.Join(out, "src", "lib.rs"))
	if err != nil {
		t.Fatal(err)
	}
	_, facade, ok := strings.Cut(string(data), "pub mod go_package")
	for _, method := range []string{"_g_slice_46696c746572_4d6179436f6e7461696e", "_g_scalar_46696c746572506f6c696379_4d6179436f6e7461696e"} {
		if !ok || strings.Count(facade, "::"+method+";") != 1 {
			t.Fatalf("missing or duplicate MayContain method in %q", facade)
		}
	}
}

func TestLibraryCargoFacade(t *testing.T) {
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	source := t.TempDir()
	for file, data := range map[string]string{
		"go.mod":      "module example.org/selected\n\ngo 1.23\n",
		"api.go":      "package sample\nconst hidden = 3\nconst Greeting = \"hello\"\nfunc private() int { return hidden }\nfunc Public() int { return private() }\n",
		"api_test.go": "package sample\nfunc OnlyInTests() int { return Public() }\n",
	} {
		if err := os.WriteFile(filepath.Join(source, file), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"auto", "named", "default"} {
		out := filepath.Join(t.TempDir(), "lib")
		os.Args = []string{"go2rust", "translate", "--source", source, "--out", out, "--postprocess", "none", "--package", "."}
		if kind != "default" {
			os.Args = append(os.Args, "--crate-name", kind)
		}
		if Run() != 0 {
			t.Fatalf("translation failed for %s", kind)
		}
		data, err := os.ReadFile(filepath.Join(out, "src", "lib.rs"))
		if err != nil {
			t.Fatal(err)
		}
		before, facade, ok := strings.Cut(string(data), "pub mod go_package")
		if !strings.Contains(before, "pub mod "+packageName("example.org/selected")+";") {
			t.Fatalf("compatibility import disappeared: %s", before)
		}
		if ok != (kind != "default") {
			t.Fatalf("%s: unexpected facade availability: %s", kind, data)
		}
		if ok && (!strings.Contains(facade, "g_Public") || !strings.Contains(facade, "g_Greeting") ||
			strings.Contains(facade, "private") || strings.Contains(facade, "hidden") ||
			strings.Contains(facade, "OnlyInTests") || strings.Contains(facade, "*")) {
			t.Fatalf("%s: wrong exported declarations: %s", kind, facade)
		}
	}
}

func TestLibraryCargoFacadeInterfaceSlots(t *testing.T) {
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	source := t.TempDir()
	for file, data := range map[string]string{
		"go.mod": "module example.org/reader\n\ngo 1.23\n",
		"reader.go": `package reader
type Reader interface { Read() int; hidden() int }
func New() Reader { return nil }
func Forward(r Reader) int { return r.hidden() }
`,
	} {
		if err := os.WriteFile(filepath.Join(source, file), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const oldSlot = "    pub fn g_hidden("
	const crateSlot = "    pub(crate) fn g_hidden("
	var legacy string
	for _, crate := range []string{"", "reader_demo", "auto"} {
		out := filepath.Join(t.TempDir(), "lib")
		os.Args = []string{"go2rust", "translate", "--source", source, "--out", out,
			"--postprocess", "none", "--backend", "legacy", "--package", ".", "--tests", "omit"}
		if crate != "" {
			os.Args = append(os.Args, "--crate-name", crate)
		}
		if Run() != 0 {
			t.Fatalf("translation failed with crate name %q", crate)
		}
		root, err := os.ReadFile(filepath.Join(out, "src", "lib.rs"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(root), "pub mod go_package") != (crate != "") {
			t.Fatalf("unexpected facade availability with crate name %q", crate)
		}
		raw, err := os.ReadFile(filepath.Join(out, "src", "go_scalar_iface.rs"))
		if err != nil {
			t.Fatal(err)
		}
		dispatch := string(raw)
		if crate == "" {
			if strings.Count(dispatch, oldSlot) != 1 || strings.Count(dispatch, "    pub fn g_Read(") != 1 {
				t.Fatalf("legacy slot visibility changed:\n%s", dispatch)
			}
			legacy = dispatch
		} else if dispatch != strings.Replace(legacy, oldSlot, crateSlot, 1) {
			t.Errorf("crate %q should change only the unexported slot visibility:\n%s", crate, dispatch)
		}
	}
}
