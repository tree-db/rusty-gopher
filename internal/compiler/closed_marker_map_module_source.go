package compiler

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/version"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Explicit package-subtree source authority for the first closed
// marker-map Example profile. Verify the whole module zip against the
// consumer checksum, but offer the complete selected, import-free Go
// package (not other packages of that module) to the original loader.
type markerModulePin struct {
	Schema        string            `json:"schema"`
	Module        string            `json:"module"`
	Version       string            `json:"version"`
	Package       string            `json:"package"`
	GoVersion     string            `json:"go_version"`
	ModuleSum     string            `json:"module_sum"`
	GoModSum      string            `json:"go_mod_sum"`
	ConsumerMod   string            `json:"consumer_go_mod_sha256"`
	ConsumerSum   string            `json:"consumer_go_sum_sha256"`
	PackageFiles  map[string]string `json:"package_files_sha256"`
	NoticeFiles   map[string]string `json:"notice_files_sha256"`
}

type markerModuleSource struct {
	pin       markerModulePin
	root      string
	dir       string
	modCache  string
	zip       string
	mod       string
	zipSHA    string
	modSHA    string
	sumBytes  []byte
	modBytes  []byte
	src       map[string][]byte
	notices   map[string][]byte
	logical   map[string][]byte
	owned     *Package
}

var markerModulePath = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*(/[a-z0-9][a-z0-9._-]*)+$`)
var markerModuleVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9a-z.-]+)?$`)
var markerModuleLeaf = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*\.go$`)
var markerModuleDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

func markerModuleSHA(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func markerModuleRegular(p string, budget int64) ([]byte, error) {
	st, err := os.Lstat(p)
	if err != nil || !st.Mode().IsRegular() || st.Size() < 0 || st.Size() > budget {
		return nil, fmt.Errorf("unproved bounded regular source %s", p)
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(st, actual) || !actual.Mode().IsRegular() {
		return nil, fmt.Errorf("source identity changed %s", p)
	}
	raw, err := io.ReadAll(io.LimitReader(f, budget+1))
	if err != nil || int64(len(raw)) != st.Size() {
		return nil, fmt.Errorf("source size changed %s", p)
	}
	return raw, nil
}

func markerModuleHash1(shas map[string]string) string {
	names := make([]string, 0, len(shas))
	for n := range shas {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		fmt.Fprintf(h, "%s  %s\n", shas[name], name)
	}
	return "h1:" + base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func markerModuleOfflineEnv() []string {
	// Direct module lookup patterns must not bypass GOPROXY=off.
	// A nonempty unmatched policy also prevents GOPRIVATE fallback.
	return append(os.Environ(), "GOENV=off", "GOWORK=off", "GOTOOLCHAIN=local",
		"GOPROXY=off", "GONOPROXY=none", "GOPRIVATE=", "GOSUMDB=off", "GOVCS=*:off", "GOTELEMETRY=off")
}

func markerModuleGo(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Env = root, markerModuleOfflineEnv()
	data, err := cmd.Output()
	if err != nil || len(data) > 64<<10 {
		return nil, fmt.Errorf("scoped offline Go metadata failed: %v", err)
	}
	return data, nil
}

func markerModuleSums(pin markerModulePin, raw []byte) bool {
	z, mod := 0, 0
	for _, line := range strings.Split(string(raw), "\n") {
		words := strings.Fields(line)
		if len(words) < 2 || words[0] != pin.Module {
			continue
		}
		switch words[1] {
		case pin.Version:
			if len(words) != 3 || words[2] != pin.ModuleSum {
				return false
			}
			z++
		case pin.Version + "/go.mod":
			if len(words) != 3 || words[2] != pin.GoModSum {
				return false
			}
			mod++
		}
	}
	return z == 1 && mod == 1
}

func readMarkerModuleSnapshot(pin markerModulePin, raw, moduleMod []byte) (map[string][]byte, map[string][]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(z.File) == 0 || len(z.File) > 4096 {
		return nil, nil, fmt.Errorf("invalid bounded Go module archive")
	}
	prefix := pin.Module + "@" + pin.Version + "/"
	relative := strings.TrimPrefix(pin.Package, pin.Module+"/") + "/"
	digests, caseNames := map[string]string{}, map[string]bool{}
	files, notices := map[string][]byte{}, map[string][]byte{}
	total := uint64(0)
	haveMod := false
	for _, member := range z.File {
		name, ok := strings.CutPrefix(member.Name, prefix)
		lower := strings.ToLower(name)
		if !ok || !fs.ValidPath(name) || strings.ContainsAny(name, "\\\r\n") ||
			caseNames[lower] || !member.Mode().IsRegular() || member.UncompressedSize64 > 8<<20 {
			return nil, nil, fmt.Errorf("unproved Go module member %q", member.Name)
		}
		total += member.UncompressedSize64
		if total > 96<<20 {
			return nil, nil, fmt.Errorf("Go module archive exceeds size budget")
		}
		f, err := member.Open()
		if err != nil {
			return nil, nil, err
		}
		data, err := io.ReadAll(io.LimitReader(f, int64(member.UncompressedSize64)+1))
		closeErr := f.Close()
		if err != nil || closeErr != nil || uint64(len(data)) != member.UncompressedSize64 {
			return nil, nil, fmt.Errorf("invalid Go module member bytes")
		}
		digest := markerModuleSHA(data)
		digests[member.Name], caseNames[lower] = digest, true
		if name == "go.mod" {
			haveMod = bytes.Equal(data, moduleMod)
		}
		if want, expected := pin.NoticeFiles[name]; expected {
			if want != digest || len(data) == 0 {
				return nil, nil, fmt.Errorf("unproved module notice %q", name)
			}
			notices[name] = data
		}
		if basename, here := strings.CutPrefix(name, relative); here {
			want := pin.PackageFiles[basename]
			if !markerModuleLeaf.MatchString(basename) || want != digest {
				return nil, nil, fmt.Errorf("unproved or non-Go source in actual selected package %q", name)
			}
			files[basename] = data
		}
	}
	if !haveMod || len(files) != len(pin.PackageFiles) || len(notices) != len(pin.NoticeFiles) ||
		markerModuleHash1(digests) != pin.ModuleSum ||
		markerModuleHash1(map[string]string{"go.mod": markerModuleSHA(moduleMod)}) != pin.GoModSum {
		return nil, nil, fmt.Errorf("Go archive source or checksum differs")
	}
	return files, notices, nil
}

func prepareMarkerModuleSource(root, pinPath string) (*markerModuleSource, error) {
	raw, err := markerModuleRegular(pinPath, 64<<10)
	if err != nil {
		return nil, err
	}
	pin := markerModulePin{}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var tail any
	if err := d.Decode(&pin); err != nil || d.Decode(&tail) != io.EOF {
		return nil, fmt.Errorf("invalid external marker-map source receipt")
	}
	if pin.Schema != "go2rust-closed-marker-map-external/v1" || !markerModulePath.MatchString(pin.Module) ||
		!markerModulePath.MatchString(pin.Package) || !strings.HasPrefix(pin.Package, pin.Module+"/") ||
		!markerModuleVersion.MatchString(pin.Version) || !version.IsValid("go"+pin.GoVersion) ||
		version.Compare("go"+pin.GoVersion, "go1.26.3") > 0 || len(pin.PackageFiles) == 0 ||
		len(pin.PackageFiles) > 16 || len(pin.NoticeFiles) < 1 || len(pin.NoticeFiles) > 2 ||
		pin.NoticeFiles["LICENSE"] == "" {
		return nil, fmt.Errorf("unproved external marker-map package envelope")
	}
	for file, digest := range pin.NoticeFiles {
		if file != "LICENSE" && file != "PATENTS" || !markerModuleDigest.MatchString(digest) {
			return nil, fmt.Errorf("unsupported external source notice")
		}
	}
	for leaf, digest := range pin.PackageFiles {
		if !markerModuleLeaf.MatchString(leaf) || !markerModuleDigest.MatchString(digest) {
			return nil, fmt.Errorf("unsupported external source leaf")
		}
	}
	goMod, modErr := markerModuleRegular(filepath.Join(root, "go.mod"), 1<<20)
	goSum, sumErr := markerModuleRegular(filepath.Join(root, "go.sum"), 1<<20)
	if modErr != nil || sumErr != nil || markerModuleSHA(goMod) != pin.ConsumerMod ||
		markerModuleSHA(goSum) != pin.ConsumerSum || !markerModuleSums(pin, goSum) {
		return nil, fmt.Errorf("consumer version and Go module sums do not match receipt")
	}

	var env struct { GOVERSION, GOOS, GOARCH, GOAMD64, CGO_ENABLED, GOFLAGS, GOEXPERIMENT, GOMODCACHE, GOMOD string }
	rawEnv, err := markerModuleGo(root, "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64",
		"CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT", "GOMODCACHE", "GOMOD")
	if err != nil || json.Unmarshal(rawEnv, &env) != nil ||
		env.GOVERSION != "go1.26.3" || env.GOOS != "linux" || env.GOARCH != "amd64" || env.GOAMD64 != "v1" ||
		env.CGO_ENABLED != "0" || env.GOFLAGS != "" || env.GOEXPERIMENT != "" ||
		env.GOMOD != filepath.Join(root, "go.mod") || !filepath.IsAbs(env.GOMODCACHE) {
		return nil, fmt.Errorf("external source requires pinned offline Go1.26.3 linux/amd64 v1")
	}
	cache, err := filepath.EvalSymlinks(env.GOMODCACHE)
	if err != nil || cache != env.GOMODCACHE {
		return nil, fmt.Errorf("nonphysical module cache")
	}
	path := filepath.Join(cache, filepath.FromSlash(pin.Module+"@"+pin.Version))
	base := filepath.Join(cache, "cache", "download", filepath.FromSlash(pin.Module), "@v", pin.Version)
	for _, p := range []string{base + ".mod", base + ".zip"} {
		if actual, err := filepath.EvalSymlinks(p); err != nil || actual != p {
			return nil, fmt.Errorf("nonphysical module archive authority")
		}
	}
	dmod, modErr := markerModuleRegular(base+".mod", 16<<10)
	zipBytes, zipErr := markerModuleRegular(base+".zip", 64<<20)
	if modErr != nil || zipErr != nil {
		return nil, fmt.Errorf("immutable offline module cache is missing required archive metadata")
	}
	src, notices, err := readMarkerModuleSnapshot(pin, zipBytes, dmod)
	if err != nil {
		return nil, err
	}
	id := struct {
		Path, Version, GoVersion, Dir, Sum, GoModSum string
		Replace                                     *json.RawMessage
	}{}
	meta, err := markerModuleGo(root, "list", "-mod=readonly", "-m", "-json", pin.Module)
	if err != nil || json.Unmarshal(meta, &id) != nil || id.Replace != nil || id.Path != pin.Module ||
		id.Version != pin.Version || id.GoVersion != pin.GoVersion || id.Dir != path ||
		id.Sum != pin.ModuleSum || id.GoModSum != pin.GoModSum {
		return nil, fmt.Errorf("active Go module selection does not name the authenticated package")
	}
	result := &markerModuleSource{pin: pin, root: root,
		dir: filepath.Join(path, filepath.FromSlash(strings.TrimPrefix(pin.Package, pin.Module+"/"))),
		modCache: path, zip: base + ".zip", mod: base + ".mod",
		zipSHA: markerModuleSHA(zipBytes), modSHA: markerModuleSHA(dmod),
		sumBytes: goSum, modBytes: goMod, src: src, notices: notices, logical: map[string][]byte{}}
	if err := result.recheck(); err != nil {
		return nil, err
	}
	return result, nil
}

func (m *markerModuleSource) recheck() error {
	rawMod, me := markerModuleRegular(filepath.Join(m.root, "go.mod"), 1<<20)
	rawSum, se := markerModuleRegular(filepath.Join(m.root, "go.sum"), 1<<20)
	dir, de := filepath.EvalSymlinks(m.dir)
	if me != nil || se != nil || de != nil || !bytes.Equal(rawMod, m.modBytes) ||
		!bytes.Equal(rawSum, m.sumBytes) || dir != m.dir {
		return fmt.Errorf("selected package or consumer module changed")
	}
	archive, ae := markerModuleRegular(m.zip, 64<<20)
	cachedMod, ce := markerModuleRegular(m.mod, 16<<10)
	if ae != nil || ce != nil || markerModuleSHA(archive) != m.zipSHA || markerModuleSHA(cachedMod) != m.modSHA {
		return fmt.Errorf("module archive bytes changed")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(m.src) {
		return fmt.Errorf("selected extracted package inventory changed")
	}
	for _, entry := range entries {
		expect, known := m.src[entry.Name()]
		got, err := markerModuleRegular(filepath.Join(dir, entry.Name()), 8<<20)
		if !known || err != nil || !bytes.Equal(got, expect) {
			return fmt.Errorf("selected extracted package leaf changed: %q", entry.Name())
		}
	}
	return nil
}

func (m *markerModuleSource) materialize(files *token.FileSet, row GoPackage) (*Package, error) {
	if m.owned != nil || row.ImportPath != m.pin.Package || row.Dir != m.dir || row.Name == "" || row.Name == "main" ||
		!row.DepOnly || row.Standard || row.Goroot || row.ForTest != "" || row.Module == nil || row.Module.Main ||
		row.Module.Dir != m.modCache || row.Module.GoVersion != m.pin.GoVersion ||
		len(row.Imports)+len(row.ImportMap)+len(row.IgnoredGoFiles)+len(row.IgnoredOtherFiles)+len(row.CgoFiles)+
			len(row.SFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+
			len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns) != 0 {
		return nil, fmt.Errorf("unexpected external selected package shape")
	}
	var want, test []string
	for name := range m.src {
		if strings.HasSuffix(name, "_test.go") {
			test = append(test, name)
		} else {
			want = append(want, name)
		}
	}
	compare := func(x, y []string) bool {
		a, b := slices.Clone(x), slices.Clone(y)
		sort.Strings(a)
		sort.Strings(b)
		return slices.Equal(a, b)
	}
	if len(want) == 0 || !compare(want, row.GoFiles) ||
		!compare(test, append(slices.Clone(row.TestGoFiles), row.XTestGoFiles...)) {
		return nil, fmt.Errorf("external source inventory differs from Go metadata")
	}
	if err := m.recheck(); err != nil {
		return nil, err
	}
	row.TestGoFiles, row.XTestGoFiles, row.TestImports, row.XTestImports = nil, nil, nil, nil
	q := &Package{GoPackage: row}
	rel := strings.TrimPrefix(m.pin.Package, m.pin.Module+"/")
	for _, name := range row.GoFiles {
		leaf := filepath.Join(m.root, filepath.FromSlash("@modules/"+m.pin.Module+"@"+m.pin.Version+"/"+rel+"/"+name))
		if _, err := os.Lstat(leaf); !os.IsNotExist(err) {
			return nil, fmt.Errorf("reserved module-origin path conflicts with a local file")
		}
		raw := m.src[name]
		f, err := parser.ParseFile(files, leaf, raw, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil || f == nil || f.Name.Name != row.Name || len(f.Imports) != 0 {
			return nil, fmt.Errorf("external source not a whole import-free package")
		}
		for _, g := range f.Comments {
			for _, c := range g.List {
				if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "//line ") ||
					strings.HasPrefix(c.Text, "/*line ") || strings.HasPrefix(c.Text, "// +build") {
					return nil, fmt.Errorf("external compiler directive is outside this policy")
				}
			}
		}
		for _, d := range f.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Body == nil || f.Name.Name == "init" {
				return nil, fmt.Errorf("external package may not delegate startup or assembly")
			}
		}
		m.logical[leaf] = raw
		q.Files = append(q.Files, f)
	}
	m.owned = q
	return q, nil
}
