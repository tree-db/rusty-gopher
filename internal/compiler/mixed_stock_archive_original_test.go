//go:build go2rust_stock_io_archive_preflight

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
	"testing"
	"time"
)

// This authentic Go typing preflight runs only in its explicit build-tag
// test binary. The selected I/O workflow runs it as a mandatory named test
// before the separate Go / Go-free Rust original program replay.
func TestPinnedStockIOExternalArchiveIdentity(t *testing.T) {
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
