package compiler

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const pinnedZyedidiaModule = "github.com/zyedidia/generic"
const pinnedZyedidiaNoticePath = "licenses/external/" + pinnedZyedidiaModule + "@fa8e3265198be8ef21f42badd2a087cb042f82f9/LICENSE"

type pinnedZyedidiaFile struct {
	path, owner, role, sha string
}

// A notice belongs to the exact selected original input, not merely a
// package name or a similar generic body. This path installs no compiler
// capability and does not replace an external dependency's own notices.
func (c *Compiler) carryPinnedZyedidiaNotice(owner *Package) error {
	if owner == nil || owner.Module == nil || !owner.Module.Main || owner.Module.Dir != c.root {
		return nil
	}
	var required []pinnedZyedidiaFile
	switch owner.ImportPath {
	case pinnedZyedidiaModule + "/mapset":
		if owner.Dir != filepath.Join(c.root, "mapset") {
			return nil
		}
		required = []pinnedZyedidiaFile{
			{"mapset/set.go", owner.ImportPath, "production", "1d58857eec98e61dd1c1a62302c01d4827c278d0691268a29319d5d0adec7c3a"},
			{"mapset/set_test.go", owner.ImportPath + "_test [" + owner.ImportPath + ".test]", "test", "d795d9dd82d43a5875d8fbcecc97fcfd56d944fa0fab86d0d778d764b6729359"},
		}
	case pinnedZyedidiaModule + "/queue":
		if owner.Dir != filepath.Join(c.root, "queue") {
			return nil
		}
		required = []pinnedZyedidiaFile{
			{"list/list.go", pinnedZyedidiaModule + "/list", "production", "8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4"},
			{"queue/queue.go", owner.ImportPath, "production", "efd96c302e131f27e4261635ccb08551816ba93de6f6d56b46e452bab187dfd4"},
			{"queue/queue_test.go", owner.ImportPath, "test", "a4000d207fe9688c7e4ed72b8ad716542e18f9ddccd9e7bf29b9b77be4582d98"},
		}
	default:
		return nil
	}
	for _, want := range required {
		count := 0
		for _, row := range c.manifest {
			if row.Go == want.path && row.Package == want.owner && row.Role == want.role && row.SHA256 == want.sha {
				count++
			}
		}
		if count != 1 {
			return nil // not the pinned donor; do not attach an unrelated notice
		}
	}
	if physical, err := filepath.EvalSymlinks(c.root); err != nil || physical != c.root {
		return fmt.Errorf("pinned Zyedidia source needs its own physical module root")
	}
	for _, p := range []struct {
		name, sha string
		size      int64
	}{
		{"go.mod", "08a5a6cbb1299c07ddce8ce9cb1ae50891f72417b8f92de8c1a5ed1c65cdb84b", 148},
		{"go.sum", "dc74f2a574491d878697be8589178fa73ca62132797c0bff632b607259966560", 384},
	} {
		if _, err := readPinnedZyedidiaFile(filepath.Join(c.root, p.name), p.sha, p.size); err != nil {
			return err
		}
	}
	raw, err := readPinnedZyedidiaFile(filepath.Join(c.root, "LICENSE"),
		"86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70", 1074)
	if err != nil {
		return err
	}
	if _, exists := c.files[pinnedZyedidiaNoticePath]; exists {
		return fmt.Errorf("pinned Zyedidia notice output path already occupied")
	}
	c.files[pinnedZyedidiaNoticePath] = raw
	return nil
}

func readPinnedZyedidiaFile(path, sha string, size int64) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != size {
		return nil, fmt.Errorf("missing or noncanonical pinned Zyedidia %s", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() || before.Size() != size || !os.SameFile(st, before) {
		return nil, fmt.Errorf("pinned Zyedidia source changed while opening %s", filepath.Base(path))
	}
	raw, err := io.ReadAll(io.LimitReader(f, size+1))
	after, statErr := f.Stat()
	if err != nil || statErr != nil || !os.SameFile(before, after) || after.Size() != size ||
		!after.ModTime().Equal(before.ModTime()) || int64(len(raw)) != size || fmt.Sprintf("%x", sha256.Sum256(raw)) != sha {
		return nil, fmt.Errorf("pinned Zyedidia checksum mismatch for %s", filepath.Base(path))
	}
	return raw, nil
}
