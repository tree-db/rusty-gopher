//go:build linux && amd64

package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestStaticEmbedPinnedAssets(t *testing.T) {
	root := t.TempDir()
	put := func(name string, raw []byte) {
		t.Helper()
		to := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put("real/member.dat", []byte{0, 0x80, '\n'})
	put("oversized.dat", make([]byte, embedFileMax+1))
	if err := os.Symlink("real", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real/member.dat", filepath.Join(root, "link.dat")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "pipe.dat"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, matches, err := nativeEmbedAssets(root, []string{"real/member.dat"}, map[string]bool{"real/*.dat": true})
	if err != nil || string(got["real/member.dat"]) != "\x00\x80\n" ||
		len(matches["real/*.dat"]) != 1 || matches["real/*.dat"][0] != "real/member.dat" {
		t.Fatalf("regular raw asset: %q %v %v", got, matches, err)
	}
	for _, tc := range []struct{ asset, pattern, detail string }{
		{"alias/member.dat", "alias/member.dat", "asset parent must be a real directory"},
		{"alias/member.dat", "alias/*.dat", "glob parent must be a real directory"},
		{"link.dat", "link.dat", "not a plain regular file"},
		{"pipe.dat", "pipe.dat", "not a plain regular file"},
		{"oversized.dat", "oversized.dat", "exceeds byte budget"},
	} {
		got, matches, err := nativeEmbedAssets(root, []string{tc.asset}, map[string]bool{tc.pattern: true})
		if got != nil || matches != nil || err == nil || !strings.Contains(err.Error(), tc.detail) {
			t.Fatalf("%s: expected atomic refusal (%s), got %q %v %v", tc.asset, tc.detail, got, matches, err)
		}
	}
	fd, err := embedRealRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	pin, err := embedFileAt(fd, "real/member.dat")
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(pin.fd)
	proc, err := embedProcDescriptors()
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(proc)
	put("real/member.dat", []byte("changed benign fixture"))
	if raw, err := embedReadPinned(proc, pin); raw != nil || err == nil ||
		!strings.Contains(err.Error(), "changed before read") {
		t.Fatalf("changed pinned asset must refuse: %q %v", raw, err)
	}
}
