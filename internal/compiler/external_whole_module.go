package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/version"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// This envelope describes one complete ordinary package at a module root. It
// is separate from the v1 direct-call dependency policy. The common archive
// reader supplies the complete bounded snapshot; no file is opened here.
const wholeExternalModuleSchema = "go2rust-whole-external-module/v1"

type wholeExternalFilePin struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Role   string `json:"role"`
}

type wholeExternalModulePin struct {
	Schema     string                 `json:"schema"`
	Module     string                 `json:"module"`
	Version    string                 `json:"version"`
	ModuleSum  string                 `json:"module_sum"`
	GoModSum   string                 `json:"go_mod_sum"`
	GoVersion  string                 `json:"go_version"`
	Files      []wholeExternalFilePin `json:"files"`
}

type wholeExternalSourcePin struct {
	AppGoModSHA256 string                 `json:"app_go_mod_sha256"`
	AppGoSumSHA256 string                 `json:"app_go_sum_sha256"`
	Dependency     wholeExternalModulePin `json:"dependency"`
}

func (p wholeExternalSourcePin) verifyApp(goMod, goSum []byte) error {
	if len(goMod) == 0 || len(goMod) > 1<<20 || len(goSum) == 0 || len(goSum) > 1<<20 ||
		wholeExternalDigest(goMod) != p.AppGoModSHA256 || wholeExternalDigest(goSum) != p.AppGoSumSHA256 {
		return fmt.Errorf("whole external source consumer module files differ from their exact pins")
	}
	return nil
}

type wholeExternalModule struct {
	pin     wholeExternalModulePin
	files   map[string][]byte
	goFiles []string
	testGo  []string
}

var wholeExternalPath = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*(/[a-z0-9][a-z0-9._-]*)+$`)
var wholeExternalVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[a-z0-9][a-z0-9.-]*)?$`)
var wholeExternalLanguage = regexp.MustCompile(`^1\.[0-9]+(\.[0-9]+)?$`)
var wholeExternalGoFile = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*(_test)?\.go$`)
var wholeExternalInertFile = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*\.md|LICENSE(\.txt)?|COPYING(\.txt)?|go\.mod|go\.sum|Makefile|\.github/workflows/[A-Za-z0-9][A-Za-z0-9_-]*\.ya?ml)$`)

var wholeExternalLicenseNames = [...]string{"LICENSE", "COPYING", "LICENSE.txt", "COPYING.txt"}

func wholeExternalDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Go module Hash1 covers the lexical file names as well as their contents.
// The caller supplies the original archive file names, not an extracted tree.
func wholeExternalHash1(digests map[string]string) string {
	keys := make([]string, 0, len(digests))
	for k := range digests {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, key := range keys {
		fmt.Fprintf(h, "%s  %s\n", digests[key], key)
	}
	return "h1:" + base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func wholeExternalRole(name string) string {
	if !fs.ValidPath(name) || strings.ContainsAny(name, "\\\r\n") {
		return ""
	}
	if wholeExternalGoFile.MatchString(name) {
		if strings.HasSuffix(name, "_test.go") {
			return "inactive-test"
		}
		return "production"
	}
	if wholeExternalInertFile.MatchString(name) {
		return "inert"
	}
	return ""
}

func wholeExternalModDirectives(raw []byte, module, goVersion string) bool {
	var haveModule, haveVersion bool
	for _, line := range strings.Split(string(raw), "\n") {
		words := strings.Fields(line)
		if len(words) == 0 || strings.HasPrefix(words[0], "//") {
			continue
		}
		if len(words) != 2 {
			return false
		}
		switch words[0] {
		case "module":
			if haveModule || words[1] != module {
				return false
			}
			haveModule = true
		case "go":
			if haveVersion || words[1] != goVersion {
				return false
			}
			haveVersion = true
		default:
			// This first whole-root policy does not authorize any
			// dependency or toolchain directive in the provider itself.
			return false
		}
	}
	return haveModule && haveVersion
}

// archive is the whole, module-prefixed archive after the common ZIP reader
// has checked file type, duplication, expansion and bounds. downloadMod is
// the independently captured Go cache .mod. appSum is the already pinned
// consumer go.sum. The caller must also compare the materialized Go cache to
// this snapshot before and after Go metadata, as in the v1 source cut.
func verifyWholeExternalModule(pin wholeExternalModulePin, archive map[string][]byte, downloadMod, appSum []byte) (*wholeExternalModule, error) {
	lang := "go" + pin.GoVersion
	if pin.Schema != wholeExternalModuleSchema || !wholeExternalPath.MatchString(pin.Module) ||
		!wholeExternalVersion.MatchString(pin.Version) || !wholeExternalLanguage.MatchString(pin.GoVersion) ||
		!version.IsValid(lang) ||
		version.Compare(lang, "go1.26.3") > 0 || len(pin.Files) == 0 || len(pin.Files) > 64 ||
		len(archive) != len(pin.Files) || len(downloadMod) > 16<<10 || len(appSum) > 1<<20 {
		return nil, fmt.Errorf("invalid whole external module envelope")
	}
	prefix := pin.Module + "@" + pin.Version + "/"
	digests := make(map[string]string, len(pin.Files))
	seen := make(map[string]bool, len(pin.Files))
	m := &wholeExternalModule{pin: pin, files: make(map[string][]byte, len(pin.Files))}
	m.pin.Files = slices.Clone(pin.Files)
	total := 0
	for _, row := range pin.Files {
		key := prefix + row.Path
		raw, present := archive[key]
		lower := strings.ToLower(row.Path)
		if !present || row.Role == "" || wholeExternalRole(row.Path) != row.Role ||
			seen[lower] || len(raw) > 2<<20 {
			return nil, fmt.Errorf("unproved whole external file %q", row.Path)
		}
		total += len(raw)
		digest := wholeExternalDigest(raw)
		if total > 8<<20 || digest != row.SHA256 {
			return nil, fmt.Errorf("whole external source digest mismatch for %q", row.Path)
		}
		seen[lower], digests[key] = true, digest
		m.files[row.Path] = bytes.Clone(raw)
		switch row.Role {
		case "production":
			m.goFiles = append(m.goFiles, row.Path)
		case "inactive-test":
			m.testGo = append(m.testGo, row.Path)
		}
	}
	rawMod, haveMod := m.files["go.mod"]
	haveLicense := false
	for _, name := range wholeExternalLicenseNames {
		haveLicense = haveLicense || len(m.files[name]) != 0
	}
	if len(m.goFiles) == 0 || !haveMod || !haveLicense ||
		!bytes.Equal(rawMod, downloadMod) || !wholeExternalModDirectives(rawMod, pin.Module, pin.GoVersion) ||
		wholeExternalHash1(digests) != pin.ModuleSum ||
		wholeExternalHash1(map[string]string{"go.mod": wholeExternalDigest(downloadMod)}) != pin.GoModSum {
		return nil, fmt.Errorf("whole external module metadata or sum mismatch")
	}
	var zipSums, modSums int
	for _, line := range strings.Split(string(appSum), "\n") {
		words := strings.Fields(line)
		if len(words) < 2 || words[0] != pin.Module {
			continue
		}
		switch words[1] {
		case pin.Version:
			zipSums++
			if line != pin.Module+" "+pin.Version+" "+pin.ModuleSum {
				return nil, fmt.Errorf("whole external archive sum differs in consumer go.sum")
			}
		case pin.Version + "/go.mod":
			modSums++
			if line != pin.Module+" "+pin.Version+"/go.mod "+pin.GoModSum {
				return nil, fmt.Errorf("whole external go.mod sum differs in consumer go.sum")
			}
		}
	}
	if zipSums != 1 || modSums != 1 {
		return nil, fmt.Errorf("whole external module sums missing from consumer go.sum")
	}
	return m, nil
}

// The enclosing archive loader determines regular-file inventory without
// following links. Check the entire extracted view rather than only its Go
// files, both before Go package metadata and before Rust emission.
func (m *wholeExternalModule) verifyExtracted(names []string, read func(string) ([]byte, error)) error {
	want := make([]string, 0, len(m.files))
	for name := range m.files {
		want = append(want, name)
	}
	if read == nil || !wholeExternalSet(names, want) {
		return fmt.Errorf("extracted whole external module inventory differs")
	}
	for _, row := range m.pin.Files {
		got, err := read(row.Path)
		if err != nil || !bytes.Equal(got, m.files[row.Path]) {
			return fmt.Errorf("extracted whole external file differs: %q", row.Path)
		}
	}
	return nil
}

type wholeExternalModuleIdentity struct {
	Path, Version, GoVersion, Dir string
	Sum, GoModSum                string
	Replaced                     bool
}

func wholeExternalSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	sort.Strings(a)
	sort.Strings(b)
	return slices.Equal(a, b)
}

func wholeExternalParseFile(fset *token.FileSet, name string, raw []byte, imports map[string]bool) (*ast.File, error) {
	file, err := parser.ParseFile(fset, name, raw, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	for _, g := range file.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "//line ") ||
				strings.HasPrefix(c.Text, "/*line ") || strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), "+build") {
				return nil, fmt.Errorf("build or source directive in whole external package")
			}
		}
	}
	for _, d := range file.Decls {
		switch x := d.(type) {
		case *ast.GenDecl:
			// Keep every const, type and var. Explicit init coverage
			// of the retained vars is required before emission.
		case *ast.FuncDecl:
			if x.Name.Name == "init" || x.Body == nil {
				return nil, fmt.Errorf("unsupported source initializer or bodyless declaration")
			}
		default:
			return nil, fmt.Errorf("unknown whole external declaration")
		}
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !imports[importPath] || spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
			return nil, fmt.Errorf("unproved whole external import %q", importPath)
		}
	}
	return file, nil
}

type wholeExternalPackage struct {
	pkg     *Package
	raw     map[string][]byte
	lang    string
}

// Materialize the complete GOFILES in their real Go metadata order. Test
// files are authenticated and accounted for but not chosen when a package
// is imported; the independent original-package qualification owns them.
func (m *wholeExternalModule) materialize(fset *token.FileSet, root, cache string, row GoPackage,
	id wholeExternalModuleIdentity, stock func(string) bool) (*wholeExternalPackage, error) {
	expectedDir := filepath.Join(cache, filepath.FromSlash(m.pin.Module+"@"+m.pin.Version))
	if !filepath.IsAbs(root) || !filepath.IsAbs(cache) || id.Replaced || id.Path != m.pin.Module ||
		id.Version != m.pin.Version || id.GoVersion != m.pin.GoVersion || id.Dir != expectedDir ||
		id.Sum != m.pin.ModuleSum || id.GoModSum != m.pin.GoModSum || stock == nil ||
		row.Dir != expectedDir || row.ImportPath != id.Path || row.Name == "main" || row.Name == "" ||
		!row.DepOnly || row.Standard || row.Goroot || row.ForTest != "" || row.Module == nil ||
		row.Module.Main || row.Module.Dir != expectedDir || row.Module.GoVersion != id.GoVersion ||
		len(row.ImportMap) != 0 || len(row.IgnoredGoFiles)+len(row.IgnoredOtherFiles)+len(row.CgoFiles)+
			len(row.SFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+
			len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns) != 0 ||
		!wholeExternalSet(row.GoFiles, m.goFiles) {
		return nil, fmt.Errorf("not the exact ordinary whole external dependency metadata")
	}
	tests := append(slices.Clone(row.TestGoFiles), row.XTestGoFiles...)
	if !wholeExternalSet(tests, m.testGo) {
		return nil, fmt.Errorf("whole external package test inventory differs")
	}
	imports := map[string]bool{}
	for _, name := range row.Imports {
		if name == "unsafe" || name == "C" || imports[name] || !stock(name) {
			return nil, fmt.Errorf("unproved stock dependency %q", name)
		}
		imports[name] = true
	}
	row.TestGoFiles, row.XTestGoFiles = nil, nil
	row.TestImports, row.XTestImports = nil, nil
	p := &wholeExternalPackage{
		pkg: &Package{GoPackage: row},
		raw: make(map[string][]byte, len(row.GoFiles)),
		lang: "go" + m.pin.GoVersion,
	}
	seen := map[string]bool{}
	for _, basename := range row.GoFiles {
		source := bytes.Clone(m.files[basename])
		logical := filepath.Join(root, filepath.FromSlash("@modules/"+m.pin.Module+"@"+m.pin.Version+"/"+basename))
		file, err := wholeExternalParseFile(fset, logical, source, imports)
		if err != nil {
			return nil, err
		}
		if file.Name.Name != row.Name {
			return nil, fmt.Errorf("whole external package identity differs")
		}
		for _, spec := range file.Imports {
			importPath, _ := strconv.Unquote(spec.Path.Value)
			seen[importPath] = true
		}
		p.raw[logical] = source
		p.pkg.Files = append(p.pkg.Files, file)
	}
	if len(seen) != len(imports) {
		return nil, fmt.Errorf("whole external package import inventory differs")
	}
	return p, nil
}

// This early plan is also the exact handoff to the explicit package-init
// planner. It grants no exemption for an unproved var. Its operations are
// immutable composite literal declarations with closed typed reads; emitted
// storage must still be owned by the normal literal-table planner.
func (p *wholeExternalPackage) readOnlyInitialization() (*closedLiteralStringTables, error) {
	owner := p.pkg
	order, err := checkedPackageInitialization(owner.Type, owner.Info)
	if err != nil {
		return nil, err
	}
	plan := planClosedLiteralStringTables(owner, nil)
	var count int
	for _, file := range owner.Files {
		for _, decl := range file.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, raw := range g.Specs {
				spec := raw.(*ast.ValueSpec)
				v, lit := literalTableInitializer(owner, spec)
				if v == nil || plan == nil || plan.decls[v] != lit {
					return nil, fmt.Errorf("whole external package initializer lacks exact closed table proof")
				}
				count++
			}
		}
	}
	if len(order) != count {
		return nil, fmt.Errorf("whole external package initialization order differs")
	}
	for _, init := range order {
		if len(init.destinations) != 1 || plan == nil || plan.decls[init.destinations[0]] != ast.Unparen(init.expression) {
			return nil, fmt.Errorf("whole external package initializer lost its exact typed owner")
		}
	}
	return plan, nil
}
