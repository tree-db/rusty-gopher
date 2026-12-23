package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func mixedStockArchiveFixture() (root string, ordinary, tested map[string]GoPackage) {
	root = "/goroot/src"
	makeRow := func(name string, deps ...string) GoPackage {
		return GoPackage{
			ImportPath: name, Name: name, Dir: filepath.Join(root, name),
			GoFiles: []string{"lib.go"}, Imports: deps, Export: "/cache/ordinary-" + name,
			Standard: true, Goroot: true, DepOnly: name != "io",
		}
	}
	ordinary = map[string]GoPackage{
		"io": makeRow("io", "plain"), "plain": makeRow("plain"),
		"left": makeRow("left", "io"), "right": makeRow("right", "left", "io"),
		"joined": makeRow("joined", "left", "right"), "runner": makeRow("runner", "io"),
	}
	p := ordinary["io"]
	p.TestGoFiles, p.XTestGoFiles = []string{"export_test.go"}, []string{"lib_test.go"}
	p.TestImports, p.XTestImports = []string{"plain"}, []string{"io", "joined", "plain"}
	ordinary["io"] = p
	a := p
	a.GoFiles = append(slices.Clone(p.GoFiles), p.TestGoFiles...)
	a.Imports = append(slices.Clone(p.TestImports), p.Imports...)
	a.ImportPath, a.Export, a.ForTest = "io [io.test]", "/cache/augmented-io", "io"
	tested = map[string]GoPackage{"io": p, a.ImportPath: a, "plain": ordinary["plain"]}
	for _, name := range []string{"left", "right", "joined", "runner"} {
		row := ordinary[name]
		row.ImportPath, row.Export, row.ForTest = name+" [io.test]", "/cache/tested-"+name, "io"
		row.Imports = slices.Clone(row.Imports)
		row.ImportMap = map[string]string{}
		for i, dep := range row.Imports {
			row.Imports[i] = dep + " [io.test]"
			row.ImportMap[dep] = row.Imports[i]
		}
		tested[row.ImportPath] = row
	}
	tested["io_test [io.test]"] = GoPackage{
		ImportPath: "io_test [io.test]", Name: "io_test", Dir: p.Dir, ForTest: "io",
		GoFiles: slices.Clone(p.XTestGoFiles), Export: "/cache/real-external", Goroot: true,
		Imports:   []string{"io [io.test]", "joined [io.test]", "plain"},
		ImportMap: map[string]string{"io": "io [io.test]", "joined": "joined [io.test]"},
	}
	tested["io.test"] = GoPackage{
		ImportPath: "io.test", Name: "main", Dir: p.Dir, GoFiles: []string{"/cache/generated-test-main"},
		Imports: []string{"io [io.test]", "io_test [io.test]", "runner [io.test]"},
	}
	return root, ordinary, tested
}

func TestPlanMixedStockArchives(t *testing.T) {
	root, ordinary, tested := mixedStockArchiveFixture()
	s, err := planMixedStockArchives(root, "io", ordinary, tested)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for name, row := range s.archives {
		got[name] = row.ImportPath
	}
	want := map[string]string{
		"io": "io [io.test]", "plain": "plain", "left": "left [io.test]",
		"right": "right [io.test]", "joined": "joined [io.test]",
	}
	if !maps.Equal(got, want) || s.external.ImportPath != "io_test [io.test]" ||
		s.owner.Export != "/cache/augmented-io" {
		t.Fatalf("wrong private importer scope: %#v", got)
	}
	opened := false
	imports := s.importer(token.NewFileSet(), func(GoPackage) (io.ReadCloser, error) {
		opened = true
		return nil, fmt.Errorf("lookup must not fall outside the approved scope")
	})
	if _, err := imports.Import("runner"); err == nil || opened {
		t.Fatalf("the generated launcher's dependency escaped the private import map")
	}
}

func TestMixedStockArchiveMetadataBoundaries(t *testing.T) {
	cases := []struct {
		name        string
		change      func(ordinary, tested map[string]GoPackage)
		diagnostic string
	}{
		{"lost-ordinary-copy", func(_, tested map[string]GoPackage) { delete(tested, "io") }, "ordinary test owner"},
		{"wrong-for-test", func(_, tested map[string]GoPackage) {
			row := tested["left [io.test]"]
			row.ForTest = "elsewhere"
			tested[row.ImportPath] = row
		}, "missing exact stock export row"},
		{"ordinary-shadow", func(ordinary, tested map[string]GoPackage) {
			delete(tested, "left [io.test]")
			tested["left"] = ordinary["left"]
		}, "missing exact stock export row"},
		{"substituted-owner-archive", func(_, tested map[string]GoPackage) {
			row := tested["io [io.test]"]
			row.Export = tested["io"].Export
			tested[row.ImportPath] = row
		}, "unexpected augmented owner inputs"},
		{"changed-variant-files", func(_, tested map[string]GoPackage) {
			row := tested["right [io.test]"]
			row.GoFiles = []string{"other.go"}
			tested[row.ImportPath] = row
		}, "active stock export inputs differ"},
		{"lost-multiset-member", func(_, tested map[string]GoPackage) {
			row := tested["io [io.test]"]
			row.Imports = []string{"plain"}
			tested[row.ImportPath] = row
		}, "stock test import edges differ"},
		{"aliased-canonical-binding", func(_, tested map[string]GoPackage) {
			row := tested["io_test [io.test]"]
			row.ImportMap["joined"] = "joined"
			tested[row.ImportPath] = row
		}, "stock test import edges differ"},
		{"unmodeled-normal-remap", func(ordinary, _ map[string]GoPackage) {
			row := ordinary["right"]
			row.ImportMap = map[string]string{"other": "left"}
			ordinary[row.ImportPath] = row
		}, "unsupported ordinary stock metadata"},
		{"launcher-role", func(_, tested map[string]GoPackage) {
			row := tested["io.test"]
			row.ForTest = "io"
			tested[row.ImportPath] = row
		}, "generated stock test launcher"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, ordinary, tested := mixedStockArchiveFixture()
			c.change(ordinary, tested)
			if _, err := planMixedStockArchives(root, "io", ordinary, tested); err == nil ||
				!strings.Contains(err.Error(), c.diagnostic) {
				t.Fatalf("expected exact metadata refusal containing %q, got %v", c.diagnostic, err)
			}
		})
	}
}

// This is an opt-in Go typing preflight, not a Go or Rust runtime coverage
// result. In a private Go cache, it compiles exports and checks all four
// original external test files together, with no edits to the Go source.
func TestPinnedStockIOExternalArchiveIdentity(t *testing.T) {
	if os.Getenv("RUSTY_GOPHER_STOCK_IO_ARCHIVE_PREFLIGHT") != "1" {
		t.Skip("opt in to the pinned original stock I/O graph preflight")
	}
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Fatal("original I/O archive preflight requires native Go 1.26.3 linux/amd64")
	}
	cache := t.TempDir()
	env := append(os.Environ(), "GOENV=off", "GOWORK=off", "GOFLAGS=", "GOEXPERIMENT=",
		"GOTOOLCHAIN=local", "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0",
		"GOPROXY=off", "GOSUMDB=off", "GOVCS=*:off", "GOCACHE="+cache)
	goRun := func(where string, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir, cmd.Env = where, env
		var errOutput bytes.Buffer
		cmd.Stderr = &errOutput
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("pinned Go metadata %v: %v: %s", args, err, errOutput.String())
		}
		return out
	}
	wantEnv := map[string]string{
		"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
		"CGO_ENABLED": "0", "GOFLAGS": "", "GOEXPERIMENT": "", "GOCACHE": cache, "GOWORK": "off",
	}
	keys := slices.Sorted(maps.Keys(wantEnv))
	keys = append(keys, "GOROOT")
	var actualEnv map[string]string
	if err := json.Unmarshal(goRun(t.TempDir(), append([]string{"env", "-json"}, keys...)...), &actualEnv); err != nil {
		t.Fatal(err)
	}
	goroot := actualEnv["GOROOT"]
	delete(actualEnv, "GOROOT")
	physical, err := filepath.EvalSymlinks(goroot)
	if err != nil || !filepath.IsAbs(goroot) || physical != goroot || !maps.Equal(wantEnv, actualEnv) {
		t.Fatal("unexpected exact Go toolchain root/version")
	}
	root := filepath.Join(goroot, "src")
	pins := map[string]string{
		"io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
		"io/io_test.go": "6ad3c7f21690d825b365e195fa003712ccc9db2413880befa6099edece3125b9",
		"io/multi_test.go": "8914f63fe65ab2e7218886150db00b54cd2c588ec183f7ac3cb3f7d3ba7f120f",
		"io/pipe_test.go": "2cc890b507434365e6b79e75933e39f440c67d91f85abae1dbf297ec909c0f29",
		"io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
		"io/multi.go": "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
		"io/pipe.go": "75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233",
		"io/export_test.go": "a45ee1ffc9c7b1e45376fcd00a3fc8098fd7a4e1b945faf34708dcfe87643428",
		"bytes/buffer.go": "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
	}
	readOriginal := func(rel, want string) []byte {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		physical, err := filepath.EvalSymlinks(full)
		st, statErr := os.Lstat(full)
		if err != nil || statErr != nil || physical != full || !st.Mode().IsRegular() {
			t.Fatalf("not a pinned physical original: %s", rel)
		}
		data, err := os.ReadFile(full)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != want {
			t.Fatalf("wrong original source bytes: %s", rel)
		}
		return data
	}
	originals := map[string][]byte{}
	for rel, want := range pins {
		originals[rel] = readOriginal(rel, want)
	}
	list := func(args ...string) map[string]GoPackage {
		t.Helper()
		rows := map[string]GoPackage{}
		out := goRun(root, append([]string{"list", "-p", "1", "-pgo=off", "-buildvcs=false", "-deps", "-export", "-json"}, args...)...)
		dec := json.NewDecoder(bytes.NewReader(out))
		for {
			var p GoPackage
			err := dec.Decode(&p)
			if err == io.EOF {
				break
			}
			if err != nil || p.ImportPath == "" || rows[p.ImportPath].ImportPath != "" {
				t.Fatalf("malformed original stock Go graph at %q: %v", p.ImportPath, err)
			}
			rows[p.ImportPath] = p
		}
		return rows
	}
	tested := list("-test", "io")
	p := tested["io"]
	if !slices.Equal(p.GoFiles, []string{"io.go", "multi.go", "pipe.go"}) ||
		!slices.Equal(p.TestGoFiles, []string{"export_test.go"}) ||
		!slices.Equal(p.XTestGoFiles, []string{"example_test.go", "io_test.go", "multi_test.go", "pipe_test.go"}) {
		t.Fatal("wrong authentic io file partition")
	}
	roots := append([]string{"io"}, p.TestImports...)
	roots = append(roots, p.XTestImports...)
	slices.Sort(roots)
	ordinary := list(slices.Compact(roots)...)
	plan, err := planMixedStockArchives(root, "io", ordinary, tested)
	if err != nil {
		t.Fatal(err)
	}

	fset := token.NewFileSet()
	imports := plan.importer(fset, func(row GoPackage) (io.ReadCloser, error) {
		rel, err := filepath.Rel(cache, row.Export)
		if err != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(row.Export) {
			return nil, fmt.Errorf("unexpected private export path for %s", row.ImportPath)
		}
		physical, err := filepath.EvalSymlinks(row.Export)
		info, statErr := os.Lstat(row.Export)
		if err != nil || statErr != nil || physical != row.Export || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("unexpected private export file for %s", row.ImportPath)
		}
		return os.Open(row.Export)
	})
	checkedIO, err := imports.Import("io")
	if err != nil || checkedIO == nil || checkedIO.Path() != "io" {
		t.Fatalf("cannot import real augmented io: %v", err)
	}
	for _, name := range []string{"ErrInvalidWrite", "ErrWhence", "ErrOffset"} {
		if v, ok := checkedIO.Scope().Lookup(name).(*types.Var); !ok ||
			v.Pkg() != checkedIO || v.Type() != types.Universe.Lookup("error").Type() {
			t.Fatalf("augmented test export not present and exact: io.%s", name)
		}
	}
	checkedBytes, err := imports.Import("bytes")
	if err != nil || checkedBytes == nil || checkedBytes.Path() != "bytes" {
		t.Fatalf("cannot import rebuilt bytes: %v", err)
	}
	buffer, bufferOK := checkedBytes.Scope().Lookup("Buffer").(*types.TypeName)
	reader, readerOK := checkedIO.Scope().Lookup("Reader").(*types.TypeName)
	writer, writerOK := checkedIO.Scope().Lookup("Writer").(*types.TypeName)
	readWriter, readWriterOK := checkedIO.Scope().Lookup("ReadWriter").(*types.TypeName)
	if !bufferOK || !readerOK || !writerOK || !readWriterOK {
		t.Fatal("missing original exported I/O type")
	}
	methods := types.NewMethodSet(types.NewPointer(buffer.Type()))
	for _, entry := range []struct {
		method string
		want   types.Type
	}{
		{"ReadFrom", reader.Type()}, {"WriteTo", writer.Type()},
	} {
		method := methods.Lookup(nil, entry.method)
		if method == nil {
			t.Fatalf("missing original bytes.Buffer method %s", entry.method)
		}
		sig, ok := method.Obj().Type().(*types.Signature)
		if !ok || sig.Params().Len() != 1 || sig.Params().At(0).Type() != entry.want {
			t.Fatalf("split nominal stdlib type for bytes.Buffer.%s", entry.method)
		}
	}
	rw, ok := readWriter.Type().Underlying().(*types.Interface)
	if !ok || rw.NumEmbeddeds() != 2 ||
		rw.EmbeddedType(0) == rw.EmbeddedType(1) ||
		(rw.EmbeddedType(0) != reader.Type() && rw.EmbeddedType(1) != reader.Type()) ||
		(rw.EmbeddedType(0) != writer.Type() && rw.EmbeddedType(1) != writer.Type()) {
		t.Fatal("io.ReadWriter embeds different nominal Reader/Writer types")
	}

	asts := make([]*ast.File, 0, len(plan.external.GoFiles))
	for _, name := range plan.external.GoFiles {
		body := originals["io/"+name]
		if body == nil {
			t.Fatalf("unrecognized original external source: %s", name)
		}
		file, err := parser.ParseFile(fset, filepath.Join(plan.external.Dir, name), body, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		asts = append(asts, file)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: imports, Sizes: types.SizesFor("gc", "amd64")}
	x, err := cfg.Check("io_test", fset, asts, info)
	if err != nil {
		t.Fatalf("full original io_test source did not type-check: %v", err)
	}
	original, ok := x.Scope().Lookup("TestReadAtLeast").(*types.Func)
	helper, helperOK := x.Scope().Lookup("testReadAtLeast").(*types.Func)
	if !ok || !helperOK {
		t.Fatal("missing original unit or its shared helper")
	}
	helperSig := helper.Type().(*types.Signature)
	if helperSig.Params().Len() != 2 || helperSig.Params().At(1).Type() != readWriter.Type() {
		t.Fatal("the original helper did not receive the same nominal io.ReadWriter")
	}
	readFn, ok := checkedIO.Scope().Lookup("ReadAtLeast").(*types.Func)
	if !ok {
		t.Fatal("missing original io.ReadAtLeast export")
	}
	readSig := readFn.Type().(*types.Signature)
	if readSig.Params().Len() != 3 || readSig.Params().At(0).Type() != reader.Type() {
		t.Fatal("original io.ReadAtLeast does not use the shared Reader type")
	}
	helperUses := 0
	originalUses := 0
	var unitDecl *ast.FuncDecl
	var unitFile *ast.File
	for _, f := range asts {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			obj := info.Defs[fn.Name]
			if obj == original {
				unitDecl, unitFile = fn, f
			}
			if obj != original && obj != helper {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := ast.Unparen(call.Fun).(*ast.Ident)
				if ok && obj == helper && info.Uses[id] == readFn {
					helperUses++
				}
				if ok && obj == original && info.Uses[id] == helper {
					originalUses++
				}
				return true
			})
		}
	}
	if originalUses != 1 || helperUses != 5 || unitDecl == nil || unitFile == nil {
		t.Fatalf("unexpected source-bound io.TestReadAtLeast call ledger: root=%d helper=%d", originalUses, helperUses)
	}
	typedUnit, err := planStockExternalReadWriter(&Package{GoPackage: plan.external, Type: x, Info: info, Files: asts},
		checkedIO, checkedBytes, unitDecl, unitFile)
	if err != nil || len(typedUnit.readSites) != 5 || len(typedUnit.writes) != 2 ||
		fset.Position(typedUnit.dead.Pos()).Line != 318 {
		t.Fatalf("the exact original typed native unit graph did not qualify: %v", err)
	}
	for rel, want := range pins {
		if !bytes.Equal(originals[rel], readOriginal(rel, want)) {
			t.Fatalf("original source changed during graph preflight: %s", rel)
		}
	}
	t.Log("verified exact stock io mixed-test identities and original TestReadAtLeast call sites; no unit workload ran")
}
