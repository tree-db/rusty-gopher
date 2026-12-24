package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func typedIRProjectTestInputs() (map[string][]byte, []Entry, []typedIRProjectArtifactOrigin) {
	files := map[string][]byte{
		"Cargo.toml": []byte("[package]\nname = \"ordinary\"\n"),
		"src/go/main.rs": []byte("fn main() {}\n"),
		"src/adapter.rs": []byte("mod source;\n"),
		"src/adapter_source.rs": []byte("pub fn invoke() {}\n"),
	}
	counterparts := []Entry{{Go: "main.go", Rust: "src/go/main.rs", Package: "example.com/ordinary",
		Role: "production", SHA256: typedIRManualDigest([]byte("package main\n"))}}
	extras := []typedIRProjectArtifactOrigin{
		{Path: "src/adapter.rs", Role: typedIRProjectManualWrapperRole, Owner: "stable-declaration", Input: "adapter.rs"},
		{Path: "src/adapter_source.rs", Role: typedIRProjectManualSnapshotRole, Owner: "stable-declaration", Input: "adapter.rs"},
	}
	return files, counterparts, extras
}

func TestTypedIRProjectOwnershipDeterministic(t *testing.T) {
	files, counterparts, extras := typedIRProjectTestInputs()
	raw, err := typedIRProjectBuildOwnership(files, counterparts, extras)
	if err != nil {
		t.Fatal(err)
	}
	reversed := []typedIRProjectArtifactOrigin{extras[1], extras[0]}
	again, err := typedIRProjectBuildOwnership(files, counterparts, reversed)
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatalf("different deterministic ownership: %v", err)
	}
	m, err := typedIRProjectDecodeOwnership(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Files) != 4 || m.Files[0].Path != "Cargo.toml" ||
		m.Files[1].Role != typedIRProjectManualWrapperRole || m.Files[2].Role != typedIRProjectManualSnapshotRole ||
		m.Files[1].InputSHA256 != m.Files[2].SHA256 || m.Files[2].InputSHA256 != m.Files[2].SHA256 ||
		m.Files[3].Input != "main.go" || m.Files[3].InputSHA256 != counterparts[0].SHA256 {
		t.Fatalf("different actual generated/manual input ownership: %+v", m.Files)
	}
	if _, exists := files[typedIRProjectOwnershipPath]; exists {
		t.Fatal("building ownership changed the emitted files")
	}
}

func TestTypedIRProjectOwnershipReconcile(t *testing.T) {
	files, counterparts, extras := typedIRProjectTestInputs()
	previous, err := typedIRProjectBuildOwnership(files, counterparts, extras)
	if err != nil {
		t.Fatal(err)
	}
	current := map[string][]byte{typedIRProjectOwnershipPath: previous}
	for name, raw := range files {
		current[name] = append([]byte(nil), raw...)
	}
	nextFiles := map[string][]byte{
		"Cargo.toml": files["Cargo.toml"],
		"src/go/main.rs": []byte("fn main() { println!(\"next\"); }\n"),
		"src/runtime.rs": []byte("pub fn runtime() {}\n"),
	}
	next, err := typedIRProjectBuildOwnership(nextFiles, counterparts, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := typedIRProjectCompareOwnership(previous, current, next)
	want := []typedIRProjectChange{
		{Path: "Cargo.toml", Status: "unchanged", BeforeRole: "generated", AfterRole: "generated"},
		{Path: "src/adapter.rs", Status: "removed", BeforeRole: "manual_wrapper"},
		{Path: "src/adapter_source.rs", Status: "removed", BeforeRole: "manual_snapshot"},
		{Path: "src/go/main.rs", Status: "changed", BeforeRole: "go_counterpart", AfterRole: "go_counterpart"},
		{Path: "src/runtime.rs", Status: "added", AfterRole: "generated"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("different proposed fresh generation changes: %+v, %v", got, err)
	}
	if !bytes.Equal(current["src/adapter_source.rs"], files["src/adapter_source.rs"]) {
		t.Fatal("reconciliation removed the previous manual snapshot")
	}
	current["src/adapter_source.rs"] = []byte("owner edit in copied source\n")
	if _, err := typedIRProjectCompareOwnership(previous, current, next); err == nil {
		t.Fatal("edited previous output was accepted")
	}
	current["src/adapter_source.rs"] = files["src/adapter_source.rs"]
	current["notes.txt"] = []byte("unowned user file")
	if _, err := typedIRProjectCompareOwnership(previous, current, next); err == nil {
		t.Fatal("unowned previous output was accepted")
	}
}

func TestTypedIRProjectReadPrevious(t *testing.T) {
	files, counterparts, extras := typedIRProjectTestInputs()
	previous, err := typedIRProjectBuildOwnership(files, counterparts, extras)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	files[typedIRProjectOwnershipPath] = previous
	for name, raw := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, raw, 0644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := typedIRProjectReadPrevious(dir)
	if err != nil || !reflect.DeepEqual(got, files) {
		t.Fatalf("different previous managed bytes: %v", err)
	}
	ownerFile := filepath.Join(dir, "notes.txt")
	owner := []byte("unowned user notes\n")
	if err := os.WriteFile(ownerFile, owner, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := typedIRProjectReadPrevious(dir); err == nil {
		t.Fatal("previous output with an unowned file was accepted")
	}
	if actual, err := os.ReadFile(ownerFile); err != nil || !bytes.Equal(actual, owner) {
		t.Fatal("previous user file was altered")
	}
	if err := os.Remove(ownerFile); err != nil {
		t.Fatal(err)
	}
	copyFile := filepath.Join(dir, "src", "adapter_source.rs")
	if err := os.WriteFile(copyFile, []byte("edited manual copy\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := typedIRProjectReadPrevious(dir); err == nil {
		t.Fatal("edited previous copied manual source was accepted")
	}
}

func TestTypedIRProjectOwnershipPaths(t *testing.T) {
	for _, files := range []map[string][]byte{
		{"src/a.rs": []byte("a"), "src/a.rs/b.rs": []byte("b")},
		{"src/A.rs": []byte("a"), "src/a.rs": []byte("b")},
		{typedIRProjectOwnershipPath: []byte("claimed marker")},
	} {
		if _, err := typedIRProjectBuildOwnership(files, nil, nil); err == nil {
			t.Fatal("conflicting managed output paths were accepted")
		}
	}
}
