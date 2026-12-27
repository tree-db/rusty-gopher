package compiler

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTypedIRStockStringIndexStartupScopeCLIChild(t *testing.T) {
	if os.Getenv("RG_STRING_INDEX_STARTUP_SCOPE_CHILD") != "1" {
		return
	}
	for j, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"go2rust"}, os.Args[j+1:]...)
			os.Exit(Run())
		}
	}
	t.Fatal("missing ordinary production CLI arguments")
}

func TestTypedIRStockStringIndexStartupScopeCLI(t *testing.T) {
	typedIRMathPureTestProfile(t)
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const module = "example.invalid/index-init-order"
	const singleton = "package main\nimport \"strings\"\nfunc init(){println(\"A\")}\nfunc main(){println(strings.Index(\"ababa\",\"ba\"))}\n"
	const multi = "package main\nimport (\"" + module + "/a\"; \"" + module + "/b\")\nfunc main(){println(a.Find()); println(b.Ready())}\n"
	const index = "package a\nimport \"strings\"\nfunc init(){println(\"A\")}\nfunc Find() int{return strings.Index(\"ababa\",\"ba\")}\n"
	const plain = "package a\nfunc init(){println(\"A\")}\nfunc Find() int{return 1}\n"
	const sibling = "package b\nfunc init(){println(\"B\")}\nfunc Ready() int{return 7}\n"
	const detail = "stock strings.Index source: multiple local source packages require stock initialization order proof"

	for _, row := range []struct {
		name    string
		files   map[string]string
		refused bool
	}{
		{"one-local-index", map[string]string{"main.go": singleton}, false},
		{"ordinary-siblings-without-index", map[string]string{"main.go": multi, "a/a.go": plain, "b/b.go": sibling}, false},
		{"siblings-with-index", map[string]string{"main.go": multi, "a/a.go": index, "b/b.go": sibling}, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			root := t.TempDir()
			src, out := filepath.Join(root, "source"), filepath.Join(root, "out")
			for name, data := range row.files {
				file := filepath.Join(src, name)
				if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(src, "go.mod"), []byte("module "+module+"\n\ngo 1.23\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "-test.run=^TestTypedIRStockStringIndexStartupScopeCLIChild$", "--", "translate",
				"--source", src, "--package", ".", "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none", "--out", out)
			cmd.Env = append(os.Environ(), "RG_STRING_INDEX_STARTUP_SCOPE_CHILD=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if row.refused {
				status, ok := err.(*exec.ExitError)
				var refusal Reject
				if !ok || status.ExitCode() != 2 || stdout.Len() != 0 || json.Unmarshal(stderr.Bytes(), &refusal) != nil ||
					refusal.Code != "typed-ir-unsupported" || refusal.Detail != detail {
					t.Fatalf("different ordinary Index order refusal: %v stdout=%q stderr=%q", err, stdout.Bytes(), stderr.Bytes())
				}
				if _, err := os.Lstat(out); !os.IsNotExist(err) {
					t.Fatal("refused command published output", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ordinary control failed: %v stdout=%q stderr=%q", err, stdout.Bytes(), stderr.Bytes())
			}
			if _, err := os.Stat(filepath.Join(out, "Cargo.toml")); err != nil {
				t.Fatal("ordinary control did not emit a crate", err)
			}
			if row.name == "one-local-index" {
				raw, err := os.ReadFile(filepath.Join(out, "src/go/main.rs"))
				if err != nil || !bytes.Contains(raw, []byte("__rg_needle.is_empty()")) {
					t.Fatal("single-package command did not emit the canonical Index call", err)
				}
			}
		})
	}
}
