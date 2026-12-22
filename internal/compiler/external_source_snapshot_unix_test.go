//go:build go1.24 && unix

package compiler

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExternalSourceExtractedInventory(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string][]byte
		want  string
	}{
		{"complete", map[string][]byte{"main.go": []byte("package dep\n"), "main_test.go": []byte("package dep\n")}, ""},
		{"missing", map[string][]byte{"main_test.go": []byte("package dep\n")}, "inventory differs"},
		{"extra production", map[string][]byte{"main.go": []byte("package dep\n"), "extra.go": []byte("package dep\n")}, "inventory differs"},
		{"native sidecar name", map[string][]byte{"main.go": []byte("package dep\n"), "extra.syso": []byte("inert inventory fixture\n")}, "inventory differs"},
		{"changed bytes", map[string][]byte{"main.go": []byte("package different\n")}, "Go bytes differ"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			plan := &externalSourcePlan{pin: externalSourcePin{Package: "test.invalid/dep", Module: "test.invalid/dep", Version: "v1.0.0"},
				cache: root, snapshot: map[string][]byte{"main.go": []byte("package dep\n")}}
			dir := filepath.Join(root, filepath.FromSlash(plan.packageSubdir()))
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			for name, raw := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.want != "" {
				externalMustRefuse(t, tc.want, plan.checkExtracted)
			} else {
				plan.checkExtracted()
			}
		})
	}
}
