package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// Normalized exact stock Go 1.26.3 linux/amd64-v1 dependency source
// closure for the selected external strings archive. The same clean
// archive profile yields this digest independently of the SDK root.
const originalExternalStringsDependencyDigest = "39dd74a51e2c8849478b761adbb6c002881f90fd81c56ab57fd8ce1954c31d85"

var originalExternalStringsInputs = map[string]string{
	"builder_test.go": "b325ecb13a03f946eee2c2e46990758bc3697f7a2a1310e00971ffbefb0ebdd2",
	"clone_test.go": "974930c61c00da0896a3fe4b563e09150f5c22ddd70d76abb0d39e19a1e71298",
	"compare_test.go": "8a5cc3d3a670760bda2b47e821aab253c72da8462478c7371f56c85452c4c78d",
	"example_test.go": "75d45bef64d130ec3a784997b8cfbb641a6e59724a62ab5a1cde98ee578419d5",
	"export_test.go": "d3474203bb67151bdb8de2295ea4a62be740060230cff9461719911d7e904ecd",
	"iter_test.go": "6f9ea520a69cd1f0dba8f740a3f2261066911f2347b0cdc2e9cb903e24716f09",
	"reader_test.go": "3f98462cae0c77b47d3d1fe0a17a5437ad05246e41f904af935adc5f9ca0a070",
	"replace_test.go": "704176ae713bedeffd0ee6082baf75066a4170b32a6f96694b48a2ec8fdb6e35",
	"search_test.go": "7107333dfa89c3be8ab7ad2f76d6542aecff25b745e326a7a44c82f7cea0b9c8",
	"strings_test.go": "809f0f0981453e4c10a187a8147ced2182aab375e60cb39a03379f3d9657c6af",
}

type nativeStockStringsOriginal struct {
	pkg          *Package
	stock        *types.Package
	imports      types.Importer
	archivePlan  *mixedStockArchiveSet
	root         *ast.FuncDecl
	file         *ast.File
	roots        []testRootSelection
	frozen       map[string][]byte
	unselectedFuzz    bool
	archiveHash  string
}

// Authenticate and type-check the actual unchanged complete external
// source partition. This returns a ticket, not a committed compiler or
// permission to omit an eager initializer.
func (c *Compiler) prepareNativeStockStringsOriginal(primary *Package, tested map[string]GoPackage, selected, cache string) (*nativeStockStringsOriginal, error) {
	if c == nil || primary == nil || primary.ImportPath != "strings" || selected == "" ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !c.workspaceOff || !filepath.IsAbs(cache) ||
		!pinnedStockByteReplacerSources(c.heapGoRoot, true) {
		return nil, fmt.Errorf("requires a pinned physical original external strings unit")
	}
	if actual, err := filepath.EvalSymlinks(cache); err != nil || actual != cache {
		return nil, fmt.Errorf("expected a physical Go export cache")
	}
	sdk := tested["strings"]
	if !slices.Equal(sdk.TestGoFiles, []string{"export_test.go"}) ||
		!slices.Equal(sdk.XTestGoFiles, []string{"builder_test.go", "clone_test.go", "compare_test.go", "example_test.go", "iter_test.go", "reader_test.go", "replace_test.go", "search_test.go", "strings_test.go"}) {
		return nil, fmt.Errorf("stock strings active original test partition differs")
	}
	roots := append([]string{"strings"}, sdk.TestImports...)
	roots = append(roots, sdk.XTestImports...)
	slices.Sort(roots)
	args := []string{"list", "-buildvcs=false", "-pgo=off", "-deps", "-export", "-json", "-gcflags=all=-d=variablemakethreshold=0"}
	output, err := c.stockExternalUnitDriver(append(args, slices.Compact(roots)...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("cannot obtain ordinary stock strings export metadata")
	}
	all := map[string]GoPackage{}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var info GoPackage
		err := decoder.Decode(&info)
		if err == io.EOF {
			break
		}
		if err != nil || info.ImportPath == "" || all[info.ImportPath].ImportPath != "" {
			return nil, fmt.Errorf("malformed ordinary stock strings archive metadata")
		}
		all[info.ImportPath] = info
	}
	archives, err := planMixedStockArchives(c.root, "strings", all, tested)
	if err != nil {
		return nil, err
	}
	deps, ok := fmtStockInputsDigest(c.root, all)
	if !ok {
		return nil, fmt.Errorf("cannot bind original stock strings archive dependency sources")
	}
	if deps != originalExternalStringsDependencyDigest {
		return nil, fmt.Errorf("original stock strings archive dependency sources differ from the pinned Go 1.26.3 profile")
	}
	imports := archives.importer(c.fs, func(row GoPackage) (io.ReadCloser, error) {
		rel, err := filepath.Rel(cache, row.Export)
		actual, pathErr := filepath.EvalSymlinks(row.Export)
		st, stErr := os.Lstat(row.Export)
		if err != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(row.Export) ||
			pathErr != nil || actual != row.Export || stErr != nil || !st.Mode().IsRegular() ||
			st.Size() <= 0 || st.Size() > 64<<20 {
			return nil, fmt.Errorf("invalid private Go stock strings export artifact for %s", row.ImportPath)
		}
		return os.Open(row.Export)
	})
	stock, err := imports.Import("strings")
	if err != nil || stock == nil {
		return nil, fmt.Errorf("cannot open exact augmented strings export")
	}
	q := &Package{GoPackage: archives.external}
	result := &nativeStockStringsOriginal{pkg: q, stock: stock, imports: imports, archivePlan: archives,
		frozen: make(map[string][]byte), archiveHash: deps}
	if source, err := freezeNativeExternalStringInput(q.Dir, "export_test.go"); err != nil {
		return nil, err
	} else {
		result.frozen[filepath.Join(q.Dir, "export_test.go")] = source
	}
	for _, name := range archives.external.GoFiles {
		raw, err := freezeNativeExternalStringInput(q.Dir, name)
		if err != nil {
			return nil, err
		}
		path := filepath.Join(q.Dir, name)
		f, err := parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		result.frozen[path] = raw
		q.Files = append(q.Files, f)
	}
	q.Info = &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits: map[ast.Node]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
	}
	cfg := types.Config{Importer: imports, Sizes: types.SizesFor("gc", "amd64")}
	q.Type, err = cfg.Check(q.ImportPath, c.fs, q.Files, q.Info)
	if err != nil {
		return nil, err
	}
	q.State = 2
	for _, file := range q.Files {
		for _, r := range c.testFileRoots(q, file) {
			if r.Kind == "harness" {
				return nil, fmt.Errorf("an original TestMain is not silently omitted")
			}
			x := testRootSelection{testFileRoot: r, Go: "strings/" + filepath.Base(c.fs.PositionFor(file.Pos(), false).Filename),
				Package: q.ImportPath}
			if r.Kind == "unit" && r.Name == selected {
				if result.root != nil {
					return nil, fmt.Errorf("ambiguous selected original strings root")
				}
				result.root, result.file, x.Selected = r.decl, file, true
			} else {
				x.Reason = "outside the exact selected original Go test root"
				if r.Kind == "fuzz" {
					// The original Go oracle must run only its exact
					// named unit, not a regexp prefix or -test.fuzz.
					result.unselectedFuzz = true
				}
			}
			result.roots = append(result.roots, x)
		}
	}
	if result.root == nil {
		return nil, fmt.Errorf("unknown original external strings unit")
	}
	if result.unselectedFuzz && !pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src", "testing"),
		map[string]nativeStockMathSourcePin{"fuzz.go": {23724, "f26c1704f1c914b29197f7e4a5099c94cb53bd8fed9ec09dd70d2c5a6ee9879c"}}) {
		return nil, fmt.Errorf("cannot verify the original Go exact-root seed dispatch")
	}
	for path, before := range result.frozen {
		after, err := freezeNativeExternalStringInput(q.Dir, filepath.Base(path))
		if err != nil || !bytes.Equal(before, after) {
			return nil, fmt.Errorf("original external strings source changed after type checking")
		}
	}
	return result, nil
}

func freezeNativeExternalStringInput(dir, name string) ([]byte, error) {
	pin, ok := originalExternalStringsInputs[name]
	path := filepath.Join(dir, name)
	actual, err := filepath.EvalSymlinks(path)
	st, stErr := os.Lstat(path)
	if !ok || err != nil || stErr != nil || actual != path || !st.Mode().IsRegular() || st.Size() > 128<<10 {
		return nil, fmt.Errorf("invalid original physical strings source: %s", name)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	read, err := f.Stat()
	if err != nil || !os.SameFile(st, read) || !read.Mode().IsRegular() || read.Size() != st.Size() {
		return nil, fmt.Errorf("original strings source changed before read: %s", name)
	}
	b, err := io.ReadAll(io.LimitReader(f, st.Size()+1))
	if err != nil || int64(len(b)) != st.Size() || fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
		return nil, fmt.Errorf("pinned original strings source differs: %s", name)
	}
	return b, nil
}
