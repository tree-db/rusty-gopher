package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRebuiltPackageDefinition(t *testing.T) {
	row := GoPackage{BuildID: "selected/rebuilt", Export: filepath.Join(t.TempDir(), "runtime.a")}
	for _, id := range []string{row.BuildID, "ordinary/rebuilt"} {
		member := "go object linux amd64 go1.26.3 GOAMD64=v1 X:regabiwrappers\nbuild id " + fmt.Sprintf("%q", id) + "\n\n$$B\n"
		prefix := fmt.Sprintf("!<arch>\n%-16s%-12d%-6d%-6d%-8o%-10d\x60\n", "__.PKGDEF", 0, 0, 0, 0644, len(member))
		if err := os.WriteFile(row.Export, []byte(prefix+member), 0600); err != nil {
			t.Fatal(err)
		}
		got, ok := readRebuiltPackageDefinition(row)
		if ok != (id == row.BuildID) || ok && string(got) != prefix+member {
			t.Fatalf("embedded %s vs expected %s: ok=%v", id, row.BuildID, ok)
		}
	}
}

func TestRebuiltRuntimeTestingConfirmationCache(t *testing.T) {
	sdk := t.TempDir()
	if err := os.Mkdir(filepath.Join(sdk, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	t.Setenv("GOCACHE", cache)
	t.Setenv("GOCACHEPROG", "external-cache")
	t.Setenv("RG_SHARED_CACHE", cache)
	driver := "#!/bin/sh\nset -eu\nprintf '%s\\n%s\\n' \"$GOCACHE\" \"${GOCACHEPROG:-}\" > cache.txt\ntest -d \"$GOCACHE\"\ntest \"$GOCACHE\" != \"$RG_SHARED_CACHE\"\ntest -z \"${GOCACHEPROG:-}\"\n"
	if err := os.WriteFile(filepath.Join(sdk, "bin", "go"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	c := &Compiler{root: sdk}
	c.confirmRebuiltTestExports(sdk, "example")
	raw, err := os.ReadFile(filepath.Join(sdk, "cache.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got, helper, _ := strings.Cut(string(raw), "\n")
	if got == cache || !filepath.IsAbs(got) || helper != "\n" {
		t.Fatalf("confirmation reused caller cache settings %q", raw)
	}
	if _, err := os.Stat(got); !os.IsNotExist(err) {
		t.Fatalf("private cache not released: %v", err)
	}
}

func TestRebuiltRuntimeTestingTargetFromGoEnv(t *testing.T) {
	sdk := t.TempDir()
	if err := os.Mkdir(filepath.Join(sdk, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(sdk, "target.env")
	const target = "GOOS=linux\nGOARCH=amd64\nGOAMD64=v1\nCGO_ENABLED=0\n"
	if err := os.WriteFile(config, []byte(target), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", config)
	for _, key := range []string{"GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED"} {
		t.Setenv(key, "")
	}
	// Report what the private driver receives. Falling back to the Linux
	// host defaults would otherwise hide a cross-target regression.
	driver := `#!/bin/sh
printf '%s\n' "GOOS=$GOOS" "GOARCH=$GOARCH" "GOAMD64=$GOAMD64" "CGO_ENABLED=$CGO_ENABLED" "GOENV=$GOENV" > target.txt
`
	if err := os.WriteFile(filepath.Join(sdk, "bin", "go"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	c := &Compiler{root: sdk}
	c.confirmRebuiltTestExports(sdk, "example")
	if got, err := os.ReadFile(filepath.Join(sdk, "target.txt")); err != nil || string(got) != target+"GOENV=off\n" {
		t.Fatalf("private SDK target: %q %v", got, err)
	}
}
