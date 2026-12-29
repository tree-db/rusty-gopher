package compiler

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/build"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func originalTestTarget(prefix string) string {
	return "autotests = false\n\n[[test]]\nname = \"original_go\"\npath = \"" + prefix + "src/go_test_main.rs\"\nharness = false\n"
}

// Test variants have different declarations, initialization and reachable
// bodies. Keep their source tree and receipts together, with their own
// module root. A normal Rust dependency only compiles the production lib.
func (plan *typedIRInitializedLibraryPlan) attachOriginalTests(unit *IRProgram) error {
	p := plan.program
	if unit == nil || unit == p || unit.Compiler == nil || unit.Compiler.root != p.Compiler.root ||
		unit.Entry != 0 || len(unit.TestRoots) == 0 || len(p.TestRoots) != 0 || plan.resource != nil {
		return fmt.Errorf("different initialized library and original unit graph")
	}
	if !sameLibraryToolchain(p, unit) {
		return fmt.Errorf("different initialized library and original unit toolchains")
	}
	files, tests := p.Compiler.files, unit.Compiler.files
	manifest, lock := ordinaryCargoPair("go2rust-output")
	if !bytes.Equal(tests["Cargo.toml"], append(manifest, originalTestTarget("")...)) ||
		!bytes.Equal(tests["Cargo.lock"], lock) || len(tests["src/go_test_main.rs"]) == 0 ||
		len(tests["go2rust-original-test-roots.json"]) == 0 || len(files["src/lib.rs"]) == 0 {
		return fmt.Errorf("missing ordinary Cargo library or original unit target")
	}

	// The same checked module, selected import and production source bytes
	// must be represented in both graphs. Test-only dependencies may add
	// other production packages to the augmented graph.
	selected := false
	for _, pkg := range unit.Packages[1:] {
		if pkg.Path == plan.owner.ImportPath && pkg.Source != nil && pkg.Source.Dir == plan.owner.Dir {
			selected = true
		}
	}
	if !selected {
		return fmt.Errorf("different selected library test package")
	}
	byPath := make(map[string]Entry)
	for _, row := range unit.Compiler.manifest {
		if _, found := byPath[row.Go]; found {
			return fmt.Errorf("duplicate unit source: %s", row.Go)
		}
		byPath[row.Go] = row
	}
	production := make(map[string]bool)
	for _, row := range p.Compiler.manifest {
		production[row.Package] = true
		if other, ok := byPath[row.Go]; !ok || other.Role != "production" ||
			other.Package != row.Package || other.SHA256 != row.SHA256 {
			return fmt.Errorf("different library source in original unit graph: %s", row.Go)
		}
		delete(byPath, row.Go)
	}
	for _, row := range unit.Compiler.manifest {
		if _, extra := byPath[row.Go]; extra && row.Role == "production" && production[row.Package] {
			return fmt.Errorf("additional library source in original unit graph: %s", row.Go)
		}
	}
	for name := range files {
		if strings.HasPrefix(name, "unit/") {
			return fmt.Errorf("original unit target already installed")
		}
	}
	for name, data := range tests {
		if name != "Cargo.toml" && name != "Cargo.lock" {
			files["unit/"+name] = data
		}
	}
	files["Cargo.toml"] = append(files["Cargo.toml"], originalTestTarget("unit/")...)
	return nil
}

// Module custody is independent of the maintenance launch policy. Use the
// ordinary loader and its effective build flags for both library graphs.
func loadOrdinaryLibrarySources(src, selector string, modules *typedIRMaintenanceModuleSnapshot) (*IRProgram, error) {
	source, err := filepath.Abs(src)
	if err != nil {
		return nil, err
	}
	root, err := filepath.EvalSymlinks(source)
	if err != nil {
		return nil, err
	}
	*modules, err = typedIRCaptureMaintenanceModules(root)
	if err != nil {
		return nil, err
	}
	p, err := loadTypedIRForNamedLibrary(root, selector, "omit")
	if err != nil {
		return nil, err
	}
	p.namedLibraryReceipt.source = source
	return p, typedIRRecheckMaintenanceModules(root, modules)
}

// Test variants can add packages and files. Their effective Go driver
// profile and target must still match the production graph.
func sameLibraryToolchain(first, second *IRProgram) bool {
	a, b := first.StockProfile, second.StockProfile
	return a != nil && b != nil && first.IntBits == second.IntBits &&
		a.GoRoot == b.GoRoot && a.GoVersion == b.GoVersion &&
		a.GoOS == b.GoOS && a.GoArch == b.GoArch && a.GoAMD64 == b.GoAMD64 &&
		a.GoFlags == b.GoFlags && a.GoExperiment == b.GoExperiment
}

// A byte recheck alone misses newly selected files. Use the same Go tool
// selection (including build constraints and external test variants) and
// compare the complete ordered package and file identities before rename.
func recheckLibrarySelection(p *IRProgram, selector, mode string) error {
	load := loadTypedIR
	if p.namedLibraryReceipt != nil {
		load = loadTypedIRForNamedLibrary
	}
	fresh, err := load(p.Compiler.root, selector, mode)
	if err != nil {
		return err
	}
	if !sameLibraryToolchain(p, fresh) {
		return fmt.Errorf("changed initialized library %s toolchain", mode)
	}
	if !slices.Equal(p.InitPackages, fresh.InitPackages) {
		return fmt.Errorf("changed initialized library %s startup order", mode)
	}
	if initial := p.namedLibraryReceipt; initial != nil {
		if err := initial.compareSelection(fresh.namedLibraryReceipt, mode); err != nil {
			return err
		}
	}
	if len(fresh.Packages) != len(p.Packages) || len(fresh.Files) != len(p.Files) {
		return fmt.Errorf("changed initialized library %s source selection", mode)
	}
	for i, pkg := range p.Packages[1:] {
		other := fresh.Packages[i+1]
		if pkg.Path != other.Path || pkg.Name != other.Name || len(pkg.Files) != len(other.Files) {
			return fmt.Errorf("changed initialized library package: %s", pkg.Path)
		}
		for j, id := range pkg.Files {
			file, now := p.Files[id], fresh.Files[other.Files[j]]
			if file.Path != now.Path || file.Physical != now.Physical || !bytes.Equal(file.Source, now.Source) {
				return fmt.Errorf("changed initialized library source: %s", file.Path)
			}
		}
	}
	return nil
}

// Go decides which files belong in each graph. Bracket those decisions
// with the directory inputs, including files whose build constraints
// could change after enumeration. Ignore test files for production alone.
func libraryCandidates(p, unit *IRProgram) (map[string]libraryCandidate, error) {
	target, err := libraryFilenameContext(p.StockProfile)
	if err != nil {
		return nil, err
	}
	dirs := make(map[string]bool)
	for _, graph := range []*IRProgram{p, unit} {
		if graph != nil {
			for _, file := range graph.Files[1:] {
				dirs[filepath.Dir(file.Physical)] = true
			}
		}
	}
	files := make(map[string]libraryCandidate)
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || unit == nil && strings.HasSuffix(name, "_test.go") {
				continue
			}
			match, err := target.MatchFile(dir, name)
			if err != nil && !errors.Is(err, errLibraryHeader) {
				return nil, err
			}
			if !match && err == nil {
				continue
			}
			path := filepath.Join(dir, name)
			info, err := entry.Info()
			if err != nil {
				return nil, err
			}
			candidate, err := snapshotLibraryCandidate(path, info)
			if err != nil {
				return nil, err
			}
			files[path] = candidate
		}
	}
	return files, nil
}

var errLibraryHeader = errors.New("library source header required")

// Let Go filter filenames, stopping before it reads build constraints.
// A currently excluded header can change while Go enumerates packages.
// A matching .syso can be accepted without consulting OpenFile.
func libraryFilenameContext(profile *typedIRStockProfile) (build.Context, error) {
	target := build.Context{GOOS: profile.GoOS, GOARCH: profile.GoArch}
	target.OpenFile = func(string) (io.ReadCloser, error) { return nil, errLibraryHeader }
	_, err := typedIRVisitGoFlags(profile.GoFlags, func(word string) (bool, error) {
		key, value, _ := strings.Cut(word, "=")
		if key != "-tags" && key != "--tags" {
			return false, nil
		}
		// As in cmd/go's tagsFlag, the last occurrence replaces prior
		// tags. Older Go invocations can use a quoted list of words.
		if strings.ContainsAny(value, " '") {
			target.BuildTags = nil
			return typedIRVisitGoFlags(value, func(tag string) (bool, error) {
				target.BuildTags = append(target.BuildTags, tag)
				return false, nil
			})
		}
		target.BuildTags = strings.Split(value, ",")
		return false, nil
	})
	return target, err
}

type libraryCandidate struct {
	link, target string
	mode         os.FileMode
	digest       [sha256.Size]byte
}

func snapshotLibraryCandidate(path string, info os.FileInfo) (libraryCandidate, error) {
	candidate := libraryCandidate{mode: info.Mode()}
	physical := path
	if info.Mode()&os.ModeSymlink != 0 {
		// A link may be absent from Go's selected set. Keep its link
		// identity and any regular target bytes that can affect selection.
		var err error
		candidate.link, err = os.Readlink(path)
		if err != nil {
			return libraryCandidate{}, err
		}
		physical, err = filepath.EvalSymlinks(path)
		if os.IsNotExist(err) {
			return candidate, nil
		}
		if err != nil {
			return libraryCandidate{}, err
		}
		info, err = os.Lstat(physical)
		if err != nil {
			return libraryCandidate{}, err
		}
		candidate.target, candidate.mode = physical, info.Mode()
		if info.IsDir() {
			return candidate, nil
		}
	}
	if !info.Mode().IsRegular() {
		return libraryCandidate{}, fmt.Errorf("irregular initialized library source: %s", path)
	}
	f, err := openLibraryCandidate(physical)
	if err != nil {
		return libraryCandidate{}, err
	}
	defer f.Close()
	matches := func(other os.FileInfo, err error) bool {
		return err == nil && os.SameFile(info, other) && info.Mode() == other.Mode() &&
			info.Size() == other.Size() && info.ModTime().Equal(other.ModTime())
	}
	if !matches(f.Stat()) {
		return libraryCandidate{}, fmt.Errorf("changed initialized library source candidate: %s", path)
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, info.Size()+1))
	if err != nil {
		return libraryCandidate{}, err
	}
	if n != info.Size() || !matches(os.Lstat(physical)) {
		return libraryCandidate{}, fmt.Errorf("changed initialized library source candidate: %s", path)
	}
	candidate.digest = [sha256.Size]byte(h.Sum(nil))
	return candidate, nil
}

func (p *IRProgram) publishInitializedLibrary(out string, check func() error) error {
	return p.Compiler.publishFilesChecked(out, "none", func() error {
		if check != nil {
			if err := check(); err != nil {
				return err
			}
		}
		// Unnamed and resource libraries can also depend on Go's startup
		// ordering. Validate that receipt after staging on every route.
		return p.checkStartupSDK()
	})
}

func (plan *typedIRInitializedLibraryPlan) checkLibrarySources(modules *typedIRMaintenanceModuleSnapshot, unit *IRProgram, selector string) error {
	p := plan.program
	if err := typedIRRecheckMaintenanceModules(p.Compiler.root, modules); err != nil {
		return err
	}
	before, err := libraryCandidates(p, unit)
	if err != nil {
		return err
	}
	graphs := []*IRProgram{p}
	if unit != nil {
		graphs = append(graphs, unit)
	}
	for _, graph := range graphs {
		if err := graph.checkStartupSDK(); err != nil {
			return err
		}
		if err := graph.namedLibraryReceipt.checkLive(p.Compiler.root, selector); err != nil {
			return err
		}
	}
	if err := recheckLibrarySelection(p, selector, "omit"); err != nil {
		return err
	}
	if unit != nil {
		if err := recheckLibrarySelection(unit, selector, "unit"); err != nil {
			return err
		}
		if err := unit.checkSourceSnapshot(); err != nil {
			return err
		}
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return err
	}
	if err := typedIRRecheckMaintenanceModules(p.Compiler.root, modules); err != nil {
		return err
	}
	after, err := libraryCandidates(p, unit)
	if err != nil {
		return err
	}
	if !maps.Equal(before, after) {
		return fmt.Errorf("changed initialized library source candidates during package selection")
	}
	for _, graph := range graphs {
		if err := graph.checkStartupSDK(); err != nil {
			return err
		}
		if err := graph.namedLibraryReceipt.checkLive(p.Compiler.root, selector); err != nil {
			return err
		}
	}
	return nil
}
