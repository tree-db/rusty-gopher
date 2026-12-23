package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

const pinnedZyedidiaModule = "github.com/zyedidia/generic"
const pinnedZyedidiaNoticePath = "licenses/external/" + pinnedZyedidiaModule + "@fa8e3265198be8ef21f42badd2a087cb042f82f9/LICENSE"

type pinnedZyedidiaFile struct {
	path, owner, role, sha string
}

// A notice belongs to the exact selected production input, not merely a
// package name or a similar generic body. Test bytes are recorded by their
// own source manifest and original-test verifier, not by notice eligibility.
// This path installs no compiler capability and replaces no other notice.
func (c *Compiler) carryPinnedZyedidiaNotice(owner *Package) error {
	if owner == nil || owner.Type == nil || owner.Type.Path() != owner.ImportPath || owner.Module == nil || !owner.Module.Main || owner.Module.Dir != c.root {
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
		}
	case pinnedZyedidiaModule + "/queue":
		if owner.Dir != filepath.Join(c.root, "queue") {
			return nil
		}
		required = []pinnedZyedidiaFile{
			{"list/list.go", pinnedZyedidiaModule + "/list", "production", "8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4"},
			{"queue/queue.go", owner.ImportPath, "production", "efd96c302e131f27e4261635ccb08551816ba93de6f6d56b46e452bab187dfd4"},
		}
	case pinnedZyedidiaModule + "/array2d":
		if owner.Dir != filepath.Join(c.root, "array2d") {
			return nil
		}
		const source = "array2d/array2d.go"
		const digest = "4687cac7b04f213d34543027e0f0f7594aece1618569611bab9979f75236a1af"
		raw := c.parsedOriginalInputs[filepath.Join(c.root, source)]
		if len(raw) != 5078 || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
			return nil
		}
		required = []pinnedZyedidiaFile{{source, owner.ImportPath, "production", digest}}
	default:
		return nil
	}
	if !pinnedZyedidiaProductionMatches(required, c.manifest) {
		return nil
	}
	if physical, err := filepath.EvalSymlinks(c.root); err != nil || physical != c.root {
		return fmt.Errorf("pinned Zyedidia source needs its own physical module root")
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

func pinnedZyedidiaProductionMatches(required []pinnedZyedidiaFile, manifest []Entry) bool {
	if len(required) == 0 {
		return false
	}
	for _, want := range required {
		count := 0
		for _, row := range manifest {
			if row.Go == want.path && row.Package == want.owner && row.Role == want.role && row.SHA256 == want.sha {
				count++
			}
		}
		if count != 1 {
			return false // not the pinned donor; do not attach an unrelated notice
		}
	}
	return true
}

// Only the closed original-source profiles need this additional capture.
// Inspect the already acquired Go listing before parsing any local file,
// including dependencies listed before the selected package. The actual
// main-module package identity determines the capture scope, not the
// byte spelling of go.mod or unrelated go.sum entries.
func (c *Compiler) pinnedZyedidiaSelection(dir string, listing []byte) bool {
	var target string
	switch dir {
	case filepath.Join(c.root, "queue"):
		target = pinnedZyedidiaModule + "/queue"
	case filepath.Join(c.root, "mapset"):
		target = pinnedZyedidiaModule + "/mapset"
	default:
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(listing))
	count := 0
	for {
		var p GoPackage
		if err := dec.Decode(&p); err != nil {
			return err == io.EOF && count == 1
		}
		if p.ImportPath == target && p.Dir == dir && p.ForTest == "" &&
			!p.DepOnly && !p.Standard && !p.Goroot && p.Module != nil &&
			p.Module.Main && p.Module.Dir == c.root {
			count++
		}
	}
}

func readParsedOriginalSource(root, path string) ([]byte, error) {
	physical, err := filepath.EvalSymlinks(path)
	if err != nil || physical != path || !in(root, path) {
		return nil, fmt.Errorf("noncanonical original Go input: %s", path)
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() < 0 || st.Size() > 1<<20 {
		return nil, fmt.Errorf("unproved original Go input: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() || !os.SameFile(st, before) || before.Size() != st.Size() {
		return nil, fmt.Errorf("original Go input could not be pinned: %s", path)
	}
	raw, err := io.ReadAll(io.LimitReader(f, st.Size()+1))
	after, statErr := f.Stat()
	if err != nil || statErr != nil || !os.SameFile(before, after) || after.Size() != st.Size() ||
		!after.ModTime().Equal(before.ModTime()) || int64(len(raw)) != st.Size() {
		return nil, fmt.Errorf("original Go input differs from its captured bytes: %s", path)
	}
	return raw, nil
}

func (c *Compiler) captureParsedOriginalSource(path string) ([]byte, error) {
	raw, err := readParsedOriginalSource(c.root, path)
	if err != nil {
		return nil, err
	}
	if old, exists := c.parsedOriginalInputs[path]; exists && !bytes.Equal(old, raw) {
		return nil, fmt.Errorf("original Go parses have different inputs: %s", path)
	}
	c.parsedOriginalInputs[path] = raw
	return raw, nil
}

func (c *Compiler) checkParsedOriginalSources() error {
	paths := make([]string, 0, len(c.parsedOriginalInputs))
	for path := range c.parsedOriginalInputs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		raw, err := readParsedOriginalSource(c.root, path)
		if err != nil || !bytes.Equal(raw, c.parsedOriginalInputs[path]) {
			return fmt.Errorf("original parsed Go input no longer matches its source: %s", path)
		}
	}
	return nil
}
