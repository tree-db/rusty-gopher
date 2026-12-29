package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibraryCargoIdentity(t *testing.T) {
	// Invoke the same dispatch as the public command, including package selection.
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	root := t.TempDir()
	generate := func(dir, module, body string, success bool, flags ...string) string {
		t.Helper()
		source := filepath.Join(root, dir)
		for path, data := range map[string]string{
			"go.mod": "module " + module + "\n\ngo 1.23\n",
			"lib.go": body,
		} {
			if err := os.MkdirAll(source, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, path), []byte(data), 0644); err != nil {
				t.Fatal(err)
			}
		}
		out := filepath.Join(source, "out")
		os.Args = append([]string{"go2rust", "translate", "--source", source, "--out", out, "--postprocess", "none"}, flags...)
		status := Run()
		if !success {
			if _, err := os.Lstat(out); status != 2 || !os.IsNotExist(err) {
				t.Fatalf("%s: expected refusal before publication, status=%d, stat=%v", dir, status, err)
			}
			return ""
		}
		if status != 0 {
			t.Fatalf("%s: translate status %d", dir, status)
		}
		read := func(name string) string {
			b, err := os.ReadFile(filepath.Join(out, name))
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		manifest, lock := read("Cargo.toml"), read("Cargo.lock")
		_, after, ok := strings.Cut(manifest, "name = \"")
		name, _, end := strings.Cut(after, "\"")
		if !ok || !end || name == "" || strings.Count(lock, "\nname = \""+name+"\"\n") != 1 {
			t.Fatalf("inconsistent package identity in %q and %q", manifest, lock)
		}
		return name
	}
	const path = "example.org/a/shared"
	const body = "package shared\nfunc Add(x int) int { return x+1 }\n"
	auto := []string{"--package", ".", "--crate-name", "auto"}
	first := generate("original", path, body, true, auto...)
	if first == "go2rust-output" || first == "auto" {
		t.Fatalf("auto identity %q", first)
	}
	if generate("moved", path, strings.Replace(body, "+1", "+2", 1), true, auto...) != first {
		t.Fatal("changing directory and editing a function changed identity")
	}
	if generate("other", "example.org/b/shared", body, true, auto...) == first {
		t.Fatal("same basename collision")
	}
	if generate("explicit", path, body, true, "--package", ".", "--tests", "omit", "--crate-name", "my-lib_2") != "my-lib_2" {
		t.Fatal("lost explicit package name")
	}
	if generate("default", path, body, true, "--package", ".") != "go2rust-output" {
		t.Fatal("changed default package name")
	}
	generate("no-selector", path, body, false, "--crate-name", "auto")
	generate("command", path, "package main\nfunc main() {}\n", false, auto...)
	generate("repeated", path, body, false, append(auto, "--crate-name", "auto")...)
	generate("typed", path, body, false, append(auto, "--backend", "typed-ir", "--tests", "omit")...)
	generate("empty", path, body, false, "--package", ".", "--crate-name=")
	generate("bad", path, body, false, "--package", ".", "--crate-name", "../oops")
}

func TestLibraryCargoIdentityNames(t *testing.T) {
	for _, name := range []string{"", "9", "_a", "-a", "a b", "a/b", "a.b", "a\"b", "a\n", "aé", "A", "self", "extern", "proc-macro", "aux", "com1", "lpt9", strings.Repeat("x", 65)} {
		if portableCrateName(name) {
			t.Errorf("accepted %q", name)
		}
	}
	for _, name := range []string{"a", "name_v3", "a-b", strings.Repeat("x", 64), automaticCrateName("example.org/Mixed.Case-v3"), automaticCrateName("a/" + strings.Repeat("x", 100))} {
		if !portableCrateName(name) {
			t.Errorf("refused %q", name)
		}
	}
}

func TestLibraryCargoIdentityProvider(t *testing.T) {
	for _, changed := range []string{"Cargo.toml", "Cargo.lock"} {
		t.Run(changed, func(t *testing.T) {
			c := &Compiler{selectedLibrary: &Package{GoPackage: GoPackage{ImportPath: "example.org/a"}}, files: map[string][]byte{"src/lib.rs": {}}}
			c.files["Cargo.toml"], c.files["Cargo.lock"] = ordinaryCargoPair("go2rust-output")
			c.files[changed] = []byte("provider")
			before, lock := string(c.files["Cargo.toml"]), string(c.files["Cargo.lock"])
			defer func() {
				if r, ok := recover().(Reject); !ok || r.Code != "crate-name" || before != string(c.files["Cargo.toml"]) || lock != string(c.files["Cargo.lock"]) {
					t.Fatal("expected refusal with unchanged provider pair")
				}
			}()
			c.nameLibraryCrate([]string{"auto"})
		})
	}
}
