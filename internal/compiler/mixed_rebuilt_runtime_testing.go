package compiler

import (
	"bytes"
	"encoding/json"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const rebuiltRuntimeTestingFeature = "external-rebuilt-runtime-testing"

// Active inputs of Go 1.26.3 runtime and testing's ordinary dependency
// closure on Linux amd64 v1, including transitive assembly and headers.
const rebuiltRuntimeTestingInputDigest = "2aa54973a9c0e32f1b730f8072328028eceb3e3dd917fd32e8afb7df195a4680"

type rebuiltTestExport struct {
	id      string
	archive []byte
}

// Keep the selection command so publication sees newly active files as
// well as mutations to previously selected inputs. No archives are built.
type rebuiltTestSources struct {
	list                                      *exec.Cmd
	digest, closure, exportFile, exportDigest string
}

// Extend only the already certified stock augmentation. Production and
// internal test imports, other external importers and the generated launcher
// continue to use their existing graph rules.
func (c *Compiler) certifyRebuiltRuntimeTesting(p *Package, x GoPackage, listed map[string]GoPackage, fmtEdge *rebuiltFmtEdge) map[string]rebuiltTestExport {
	if fmtEdge == nil {
		return nil
	}
	var imports []string
	for _, path := range []string{"runtime", "testing"} {
		if slices.Contains(p.XTestImports, path) {
			imports = append(imports, path)
		}
	}
	if len(imports) == 0 {
		return nil
	}
	reject := func(detail string) { fail(rebuiltRuntimeTestingFeature, detail) }
	// An effective -overlay could otherwise supply different bytes than
	// those present under the active Go list filenames.
	env := exec.Command("go", "env", "-json", "GOFLAGS", "GOROOT")
	env.Dir = c.root
	env.Env = append(os.Environ(), "GOWORK=off")
	var selected struct{ GOFLAGS, GOROOT string }
	if raw, err := env.Output(); err != nil || json.Unmarshal(raw, &selected) != nil || selected.GOFLAGS != "" {
		reject("the pinned runtime/testing source graph requires empty GOFLAGS")
	}
	if !filepath.IsAbs(selected.GOROOT) || filepath.Join(selected.GOROOT, "src") != c.root ||
		(c.heapGoRoot != "" && c.heapGoRoot != selected.GOROOT) {
		reject("the rebuilt export graph requires the selected stock SDK")
	}
	list := externalUnitList(selected.GOROOT, "runtime", "testing")
	ordinary := listOrdinaryRebuiltInputs(list, rebuiltRuntimeTestingFeature, "runtime/testing")
	if digest, ok := fmtStockInputsDigest(c.root, ordinary); !ok || digest != rebuiltRuntimeTestingInputDigest {
		reject("active runtime/testing dependency sources differ from the pinned stock closure")
	}

	// A row must use the augmented identity exactly when its ordinary graph
	// reaches the selected library. Canonical names alone cannot distinguish
	// an ordinary dependency from the active recompiled one.
	suffix := " [" + p.ImportPath + ".test]"
	resolved := map[string]string{p.ImportPath: p.ImportPath + suffix}
	visiting := map[string]bool{}
	var visit func(string) string
	visit = func(path string) string {
		if id, ok := resolved[path]; ok {
			return id
		}
		plain, ok := ordinary[path]
		if !ok || visiting[path] {
			reject("invalid ordinary runtime/testing dependency: " + path)
		}
		visiting[path] = true
		var want []string
		remaps := map[string]string{}
		for _, dep := range plain.Imports {
			id := visit(dep)
			want = append(want, id)
			if id != dep {
				remaps[dep] = id
			}
		}
		id, owner := path, ""
		if len(remaps) != 0 {
			id, owner = path+suffix, p.ImportPath
		}
		row, exists := listed[id]
		if !exists || row.ImportPath != id || row.ForTest != owner || !row.DepOnly ||
			!row.Standard || !row.Goroot || row.Module != nil || row.Dir != plain.Dir ||
			row.Name != plain.Name || c.pkgs[path] != nil || !sameRebuiltFmtInputFiles(row, plain) {
			reject("unsupported source identity for rebuilt runtime/testing dependency: " + id)
		}
		if !sameTestImportMultiset(row.Imports, want) || !maps.Equal(row.ImportMap, remaps) {
			reject("runtime/testing variant changes active dependency edges: " + id)
		}
		delete(visiting, path)
		resolved[path] = id
		return id
	}
	for _, path := range imports {
		id := visit(path)
		if id != path+suffix || x.ImportMap[path] != id {
			reject("expected exact external import of rebuilt " + path)
		}
	}
	confirmed := c.confirmRebuiltTestExports(selected.GOROOT, p.ImportPath)
	edges := make(map[string]rebuiltTestExport, len(imports))
	for _, path := range imports {
		id := resolved[path]
		row := listed[id]
		want, ok := confirmed[id]
		if !ok || want.buildID != row.BuildID {
			reject("missing or mismatched Go build ID for rebuilt export: " + id)
		}
		archive, ok := readRebuiltPackageDefinition(row)
		if !ok || !bytes.Equal(archive, want.archive) {
			reject("missing or mismatched Go build ID for rebuilt export: " + id)
		}
		edges[path] = rebuiltTestExport{id: id, archive: want.archive}
	}
	c.externalUnitSDK = &rebuiltTestSources{
		list: list, digest: rebuiltRuntimeTestingInputDigest, closure: "runtime/testing",
		exportFile: filepath.Join(p.Dir, "export_test.go"), exportDigest: rebuiltTestExportDigest,
	}
	return edges
}

type confirmedRebuiltExport struct {
	buildID string
	archive []byte
}

// One cold SDK build covers both imports. Keep only the package definitions
// read from that build before deleting its private cache.
func (c *Compiler) confirmRebuiltTestExports(sdk, owner string) map[string]confirmedRebuiltExport {
	cache, err := os.MkdirTemp("", "go2rust-rebuilt-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(cache)
	args := []string{"list", "-buildvcs=false", "-deps", "-test", "-export", "-json=ImportPath,ForTest,Export,BuildID"}
	if c.heapProfileName != "" {
		flag := heapBuildFlag
		if c.heapNoInline {
			flag += " -l"
		}
		args = append(args, flag)
	}
	cmd := exec.Command(filepath.Join(sdk, "bin", "go"), append(args, owner)...)
	cmd.Dir = c.root
	// The stock arithmetic and fmt gates require this exact target. It
	// may have come entirely from the caller's GOENV file. Preserve the
	// target explicitly while isolating tool and cache configuration.
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOROOT="+sdk,
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0", "GOEXPERIMENT=",
		"GOENV=off", "GOFLAGS=", "GOCACHE="+cache, "GOCACHEPROG=")
	raw, err := cmd.Output()
	if err != nil {
		return nil
	}
	confirmed := map[string]confirmedRebuiltExport{}
	suffix := " [" + owner + ".test]"
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var row GoPackage
		err := dec.Decode(&row)
		if err == io.EOF {
			return confirmed
		}
		if err != nil {
			return nil
		}
		if row.ForTest == owner && (row.ImportPath == "runtime"+suffix || row.ImportPath == "testing"+suffix) {
			name, err := filepath.Rel(cache, row.Export)
			if _, dup := confirmed[row.ImportPath]; dup || err != nil || !filepath.IsLocal(name) {
				return nil
			}
			archive, ok := readRebuiltPackageDefinition(row)
			if !ok {
				return nil
			}
			confirmed[row.ImportPath] = confirmedRebuiltExport{buildID: row.BuildID, archive: archive}
		}
	}
}

// Go's type importer reads the archive's first __.PKGDEF member. Freeze
// just that member and check its embedded build ID against the active Go
// listing in the same read. Ordinary archives have the same package name
// but a different ID, since they compile against different dependencies.
func readRebuiltPackageDefinition(row GoPackage) ([]byte, bool) {
	if row.Export == "" || row.BuildID == "" || !filepath.IsAbs(row.Export) {
		return nil, false
	}
	f, err := os.Open(row.Export)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	const magic = "!<arch>\n"
	var prefix [len(magic) + 60]byte
	if _, err := io.ReadFull(f, prefix[:]); err != nil {
		return nil, false
	}
	header := prefix[len(magic):]
	if string(prefix[:len(magic)]) != magic || strings.TrimSpace(string(header[:16])) != "__.PKGDEF" || string(header[58:]) != "`\n" {
		return nil, false
	}
	size, err := strconv.Atoi(strings.TrimSpace(string(header[48:58])))
	if err != nil || size <= 0 || size > 1<<20 {
		return nil, false
	}
	archive := make([]byte, len(prefix)+size)
	copy(archive, prefix[:])
	member := archive[len(prefix):]
	if _, err := io.ReadFull(f, member); err != nil {
		return nil, false
	}
	object, rest, ok := bytes.Cut(member, []byte{'\n'})
	if !ok || !bytes.HasPrefix(object, []byte("go object linux amd64 go1.26.3 GOAMD64=v1 ")) {
		return nil, false
	}
	buildID, _, ok := bytes.Cut(rest, []byte{'\n'})
	if !ok || string(buildID) != "build id "+strconv.Quote(row.BuildID) {
		return nil, false
	}
	return archive, true
}

func checkRebuiltTestExportType(path string, pkg *types.Package) {
	if pkg == nil || pkg.Path() != path {
		fail(rebuiltRuntimeTestingFeature, "rebuilt export does not identify as canonical "+path)
	}
	if path != "runtime" {
		return
	}
	obj, ok := pkg.Scope().Lookup("Error").(*types.TypeName)
	if !ok || obj.IsAlias() {
		fail(rebuiltRuntimeTestingFeature, "rebuilt runtime.Error has no named interface identity")
	}
	iface, ok := obj.Type().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() != 2 || !types.Implements(obj.Type(), types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		fail(rebuiltRuntimeTestingFeature, "rebuilt runtime.Error differs from its stock interface")
	}
	for i := 0; i < iface.NumMethods(); i++ {
		method := iface.Method(i)
		if method.Name() == "RuntimeError" {
			sig := method.Type().(*types.Signature)
			if sig.Params().Len() == 0 && sig.Results().Len() == 0 {
				return
			}
		}
	}
	fail(rebuiltRuntimeTestingFeature, "rebuilt runtime.Error lacks its RuntimeError marker method")
}
