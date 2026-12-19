//go:build go1.24

package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"unicode/utf8"
)

func (c *Compiler) loadTestFixtures(selected, name string) {
	if !fixtureDirectoryName(name) {
		fail("test-fixtures", "expected one literal directory name beneath the selected package")
	}
	module, err := os.OpenRoot(c.root)
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	defer module.Close()
	pkg, err := module.OpenRoot(filepath.Clean(selected))
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	defer pkg.Close()
	d, err := pkg.Lstat(name)
	if err != nil || !d.IsDir() {
		fail("test-fixtures", "fixture directory must exist and not be a symlink")
	}
	root, err := pkg.OpenRoot(name)
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	defer root.Close()

	dir, err := root.Open(".")
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	defer dir.Close()
	entries, err := dir.ReadDir(fixtureMaxFiles + 1)
	if err != nil && err != io.EOF {
		fail("test-fixtures", err.Error())
	}
	if len(entries) > fixtureMaxFiles {
		fail("test-fixtures", "too many fixture files")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	stamp := struct {
		Schema string        `json:"schema"`
		Root   string        `json:"root"`
		Files  []testFixture `json:"files"`
	}{
		Schema: "go2rust-test-fixtures/v1",
		Root:   filepath.ToSlash(filepath.Join(selected, name)),
		Files:  []testFixture{},
	}
	total := 0
	for _, e := range entries {
		leaf := e.Name()
		if !e.Type().IsRegular() || !utf8.ValidString(leaf) {
			fail("test-fixtures", "fixture entries must be regular files with UTF-8 names; no links or directories")
		}
		b := captureFixture(root, leaf)
		total += len(b)
		if total > fixtureMaxTotalBytes {
			fail("test-fixtures", "combined fixture snapshot exceeds size limit")
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(b))
		output := "go2rust-fixture-data/" + digest + ".bin"
		c.files[output] = b
		stamp.Files = append(stamp.Files, testFixture{
			Path: name + "/" + leaf, Output: output, SHA256: digest, Bytes: len(b),
		})
	}
	encoded, err := json.MarshalIndent(stamp, "", "  ")
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	c.testFixtureDir, c.testFixtures = name, stamp.Files
	c.files[fixtureManifest] = append(encoded, '\n')
}

func captureFixture(root *os.Root, leaf string) []byte {
	file, err := root.Open(leaf)
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		fail("test-fixtures", "fixture snapshot changed or is not a regular file")
	}
	if info.Size() > fixtureMaxFileBytes {
		fail("test-fixtures", "fixture file exceeds size limit")
	}
	data, err := io.ReadAll(io.LimitReader(file, fixtureMaxFileBytes+1))
	if err != nil {
		fail("test-fixtures", err.Error())
	}
	if len(data) > fixtureMaxFileBytes {
		fail("test-fixtures", "fixture file exceeds size limit")
	}
	return data
}
