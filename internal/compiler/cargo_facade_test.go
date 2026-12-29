package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
