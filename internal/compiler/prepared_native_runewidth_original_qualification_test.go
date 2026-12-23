//go:build gojq_runewidth_binding_probe

package compiler

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestOriginalGoJQRunewidthBinding verifies the original command's exact
// binding and startup insertion. The separate provider workflow owns native
// original tests and its Rust caller; this probe does not emit the command.
func TestOriginalGoJQRunewidthBinding(t *testing.T) {
	const rootPath = "github.com/itchyny/gojq/cmd/gojq"
	const cliPath = "github.com/itchyny/gojq/cli"
	const timefmtPath = "github.com/itchyny/timefmt-go"
	const yamlPath = "gopkg.in/yaml.v3"
	donor := os.Getenv("GO2RUST_PINNED_GOJQ_SOURCE")
	metadata := os.Getenv("GO2RUST_PINNED_GOJQ_RUNES")
	orderPath := os.Getenv("GO2RUST_PINNED_GOJQ_RUNES_ORDER")
	cache := os.Getenv("GOMODCACHE")
	for _, p := range []string{donor, metadata, orderPath, cache} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			t.Fatal("requires the original GoJQ source, offline cache and production metadata")
		}
	}
	for key, want := range map[string]string{
		"GOWORK": "off", "GOENV": "off", "GOTOOLCHAIN": "local",
		"GOPROXY": "off", "GOSUMDB": "off", "GOFLAGS": "-mod=readonly", "GOEXPERIMENT": "",
		"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
	} {
		if os.Getenv(key) != want {
			t.Fatalf("requires the original offline Go profile: %s", key)
		}
	}
	pins, err := nativeRunewidthPins()
	if err != nil {
		t.Fatal(err)
	}
	meta, err := os.Open(metadata)
	if err != nil {
		t.Fatal(err)
	}
	defer meta.Close()
	dec := json.NewDecoder(io.LimitReader(meta, 384*1024+1))
	graph := make(map[string][]string, pins.Graph.Packages)
	roles := make(map[string]runewidthNativeRoleEvidence, len(pins.Roles))
	for {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		var row GoPackage
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatal(err)
		}
		if row.ImportPath == "" || row.ForTest != "" || len(row.ImportMap) != 0 {
			t.Fatalf("expected a canonical production import row: %q", row.ImportPath)
		}
		if _, seen := graph[row.ImportPath]; seen || len(graph) == pins.Graph.Packages {
			t.Fatalf("unexpected or duplicate Go package: %q", row.ImportPath)
		}
		graph[row.ImportPath] = row.Imports
		for _, role := range pins.Roles {
			if row.ImportPath != role.Path {
				continue
			}
			var identity struct {
				Module *struct {
					Path, Version, Sum, GoModSum, Dir string
					Main                             bool
					Replace                          json.RawMessage
				}
			}
			if err := json.Unmarshal(raw, &identity); err != nil {
				t.Fatal(err)
			}
			id := identity.Module
			root := filepath.Join(cache, filepath.FromSlash(role.Path+"@"+role.Version))
			if id == nil || id.Main || len(id.Replace) != 0 || id.Dir != root || row.Dir != root || !row.DepOnly {
				t.Fatalf("not the actual selected module directory for %s", role.Path)
			}
			in := runewidthNativeRoleEvidence{row: row, path: id.Path, version: id.Version,
				moduleSum: id.Sum, goModSum: id.GoModSum, snapshot: make(map[string][]byte, len(role.Files))}
			for _, pin := range role.Files {
				file := filepath.Join(root, pin.Path)
				resolved, err := filepath.EvalSymlinks(file)
				if err != nil || resolved != file {
					t.Fatalf("non-physical original role file %s/%s: %v", role.Path, pin.Path, err)
				}
				st, err := os.Lstat(file)
				if err != nil || !st.Mode().IsRegular() || st.Size() != int64(pin.Bytes) {
					t.Fatalf("wrong original role file %s/%s: %v", role.Path, pin.Path, err)
				}
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				in.snapshot[pin.Path] = data
			}
			roles[role.Path] = in
		}
	}
	orderBytes, err := os.ReadFile(orderPath)
	if err != nil || len(orderBytes) > 8192 {
		t.Fatalf("invalid original selected startup order receipt: %v", err)
	}
	var retained []string
	if err := json.Unmarshal(orderBytes, &retained); err != nil {
		t.Fatal(err)
	}
	if len(graph) != pins.Graph.Packages || len(roles) != len(pins.Roles) || len(retained) != len(graph)-len(roles) {
		t.Fatal("the original graph or selected external roles changed")
	}

	c := load(donor, "", "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	pkg := c.pkgs[cliPath]
	if pkg == nil || pkg.Type == nil || c.pkgs[rootPath] == nil || len(c.pkgs) != 3 {
		t.Fatal("did not load the actual complete original command's three authored packages")
	}
	var origin *types.Package
	for _, p := range pkg.Type.Imports() {
		if p.Path() == nativeRunewidthPath {
			origin = p
		}
	}
	bound, err := c.Import(nativeRunewidthPath)
	if err != nil || bound != origin || origin == nil {
		t.Fatalf("did not retain the authentic export-package pointer: %v", err)
	}
	source, err := verifyNativeRunewidthSources(runtime.Version(), runtime.GOOS, runtime.GOARCH, os.Getenv("GOAMD64"), os.Getenv("CGO_ENABLED") != "0",
		roles[nativeRunewidthPath], roles[nativeUnisegPath], origin)
	if err != nil {
		t.Fatal(err)
	}
	plan := c.prepareNativeRunewidth(source)
	if plan == nil || len(plan.imports) != 1 || len(plan.calls) != 1 {
		t.Fatal("did not retain exactly one original Runewidth import and direct call")
	}
	for im, site := range plan.imports {
		path := c.fs.Position(im.Pos()).Filename
		if site.pkg != pkg || path != filepath.Join(donor, "cli", "error.go") || !plan.owns(c, pkg, site.file, im) {
			t.Fatal("did not own the original typed ImportSpec in cli/error.go")
		}
	}
	phase, err := plan.planEagerPhase(rootPath, graph, retained)
	if err != nil || phase.ordinal != 79 || phase.after != timefmtPath || phase.before != yamlPath {
		t.Fatalf("did not preserve the measured Go dependency ordering: %v", err)
	}
	if !slices.Contains(retained, cliPath) || retained[len(retained)-1] != rootPath {
		t.Fatal("startup comparison dropped the original CLI or command")
	}
	fileCount := len(c.files)
	emission, err := plan.prepareEmission(phase)
	if err != nil || emission.initStatement != "crate::go_native_runewidth::initialize_default();" ||
		len(c.files) != fileCount {
		t.Fatalf("the real dependency could not prepare its distinct eager operation: %v", err)
	}
	for arg, owner := range plan.calls {
		position := c.fs.Position(arg.Pos())
		view, _ := ast.Unparen(arg.Args[0]).(*ast.SliceExpr)
		if owner != pkg || position.Filename != filepath.Join(donor, "cli", "error.go") ||
			position.Line != 165 || view == nil || view.Low != nil || view.Max != nil ||
			!types.Identical(pkg.Info.TypeOf(view), types.Typ[types.String]) ||
			!types.Identical(pkg.Info.TypeOf(view.High), types.Typ[types.Int]) {
			t.Fatalf("did not bind the exact checked original string view at %s", position)
		}
		text := emission.render(Emitter{c: c, p: pkg}, arg)
		if !strings.HasPrefix(text, "crate::go_native_runewidth::string_width(") ||
			!strings.Contains(text, "_g_view_host.view(None, Some(") ||
			strings.Count(text, "g_linestr") != 1 || strings.Count(text, "g_offset") != 1 {
			t.Fatalf("did not render one correctly bounded string argument: %s", text)
		}
		if out := os.Getenv("GO2RUST_PINNED_GOJQ_RUNES_BRIDGE"); out != "" {
			escrowOriginalRunewidthBridge(t, out, emission, text)
		}
		t.Logf("verified original cli/error.go:%d, Go graph=%d, Runewidth=%d, %s -> %s",
			position.Line, len(graph), phase.ordinal, phase.after, phase.before)
	}
	t.Logf("prepared only, no GoJQ Rust runtime or original-test claim: %s", emission.rustFiles["go2rust-native-runewidth.json"])
}

func escrowOriginalRunewidthBridge(t *testing.T, out string, emission *nativeRunewidthEmission, expr string) {
	t.Helper()
	if !filepath.IsAbs(out) || filepath.Clean(out) != out {
		t.Fatal("bridge proof requires its own fresh absolute directory")
	}
	if err := os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte)
	// These are the actual prepared startup dependency artifacts, not a
	// parallel handwritten copy of the native adapter or its lifetime.
	for path, data := range emission.rustFiles {
		files[path] = data
	}
	files["src/go_string.rs"] = []byte(goStringRuntime)
	files["src/bridge_main.rs"] = []byte("mod go_string;\n" + emission.module +
		"fn measure(g_linestr: go_string::Str, g_offset: i64) -> i64 {\n" + expr + "\n}\n" +
		"fn main() {\n" + emission.initStatement + "\n" +
		// One authored, single-threaded launcher. The GoJQ expression
		// above is original, but this launcher is not the CLI or its test.
		"let next = std::env::args_os().nth(1).expect(\"comparison locale\");\n" +
		"std::env::set_var(\"LC_ALL\", next);\n" +
		"let input = go_string::Str::new(\"■㈱の世界①界\".as_bytes());\n" +
		"for offset in [0_i64, 18, 19, 20, 21] {\n" +
		"    println!(\"{} {}\", offset, measure(input.clone(), offset));\n" +
		"}\n}\n")
	for name, data := range files {
		if name == "" || filepath.IsAbs(name) || filepath.Clean(name) != name ||
			strings.HasPrefix(name, "../") || name == ".." || len(data) > 32*1024 {
			t.Fatalf("bridge proof refuses unbounded output %q", name)
		}
		destination := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			t.Fatal(err)
		}
		fd, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, err = fd.Write(data)
		cerr := fd.Close()
		if err != nil || cerr != nil {
			t.Fatalf("escrow %q: %v %v", name, err, cerr)
		}
	}
}
