package compiler

import (
	"archive/zip"
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

// Exercise custody metadata without invoking Go, Rust, a subprocess, or any
// other module. An unrelated ARCHIVE member can change the h1, but must never
// become part of the selected package source.
func TestMarkerModuleArchiveOwnsOnlyItsCompleteSelectedSubpackage(t *testing.T) {
	const m, v = "example.invalid/providers", "v0.1.0"
	const prefix = m + "@" + v + "/"
	mod := []byte("module " + m + "\n\ngo 1.18\n")
	files := map[string][]byte{
		"go.mod": mod, "LICENSE": []byte("test notice"),
		"maps/maps.go": []byte("package maps\n"),
		"maps/maps_test.go": []byte("package maps\n"),
		"other/other.go": []byte("package other\n"),
	}
	hashes := map[string]string{}
	for n, raw := range files {
		hashes[prefix+n] = markerModuleSHA(raw)
	}
	seal := markerModulePin{Module: m, Version: v, Package: m + "/maps",
		ModuleSum: markerModuleHash1(hashes), GoModSum: markerModuleHash1(map[string]string{"go.mod": markerModuleSHA(mod)}),
		PackageFiles: map[string]string{"maps.go": hashes[prefix+"maps/maps.go"],
			"maps_test.go": hashes[prefix+"maps/maps_test.go"]},
		NoticeFiles: map[string]string{"LICENSE": hashes[prefix+"LICENSE"]}}
	build := func(edited string) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for _, n := range []string{"go.mod", "LICENSE", "maps/maps.go", "maps/maps_test.go", "other/other.go"} {
			raw := files[n]
			if edited == n {
				raw = append(bytes.Clone(raw), ' ')
			}
			f, err := w.Create(prefix + n)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write(raw); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	got, notice, err := readMarkerModuleSnapshot(seal, build(""), mod)
	if err != nil || len(got) != 2 || len(notice) != 1 || !bytes.Equal(got["maps.go"], files["maps/maps.go"]) ||
		!bytes.Equal(got["maps_test.go"], files["maps/maps_test.go"]) || got["other.go"] != nil {
		t.Fatalf("complete package slice and notice were not authenticated: %v", err)
	}
	for _, leaf := range []string{"go.mod", "LICENSE", "maps/maps_test.go", "other/other.go"} {
		if _, _, err := readMarkerModuleSnapshot(seal, build(leaf), mod); err == nil {
			t.Fatalf("changed whole-archive bytes unexpectedly authorized: %s", leaf)
		}
	}
}

func TestMarkerModuleOfflineEnvOverridesInheritedPrivatePatterns(t *testing.T) {
	t.Setenv("GONOPROXY", "golang.org/x/exp")
	t.Setenv("GOPRIVATE", "golang.org/x")
	cmd := &exec.Cmd{Env: markerModuleOfflineEnv()}
	want := map[string]string{
		"GOPROXY": "off", "GONOPROXY": "none", "GOPRIVATE": "", "GOSUMDB": "off", "GOVCS": "*:off",
	}
	for _, entry := range cmd.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if expected, selected := want[key]; ok && selected {
			if value != expected {
				t.Fatalf("offline Go child would inherit %s=%q; want %q", key, value, expected)
			}
			delete(want, key)
		}
	}
	if len(want) != 0 {
		t.Fatalf("explicit offline overrides missing from the effective child environment: %v", want)
	}
}
