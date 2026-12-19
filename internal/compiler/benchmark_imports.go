package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type benchmarkImportFile struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

type omittedBenchmarkImport struct {
	Go                      string                `json:"go"`
	Package                 string                `json:"package"`
	ImportPath              string                `json:"import_path"`
	GoVersion               string                `json:"go_version"`
	DependencyGo            []benchmarkImportFile `json:"dependency_go,omitempty"`
	StockTestHarnessImports []string              `json:"stock_test_harness_imports,omitempty"`
	InitProof               string                `json:"init_proof,omitempty"`
}

// The import must have actual uses, and every use of this exact per-file
// package binding must be in a pruned benchmark body (or its pruned helper).
// Never infer purity from the import path or from an absence of Rust calls.
func (c *Compiler) planOmittedBenchmarkImports(packages []*Package, listed map[string]GoPackage, dropped map[*ast.FuncDecl]bool) []omittedBenchmarkImport {
	if len(dropped) == 0 {
		return nil
	}
	type witness struct {
		sources      []benchmarkImportFile
		stockImports []string
	}
	known := make(map[string]witness)
	harness := nativeGoTestHarnessPackages(listed)
	var receipts []omittedBenchmarkImport
	version := ""
	noLinknames := func() bool {
		for _, k := range c.keys() {
			for _, f := range c.pkgs[k].Files {
				for _, g := range f.Comments {
					for _, cm := range g.List {
						if strings.HasPrefix(cm.Text, "//go:linkname") {
							return false
						}
					}
				}
			}
		}
		return true
	}
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, f := range p.Files {
			at := c.fs.File(f.Pos())
			if at == nil || !strings.HasSuffix(at.Name(), "_test.go") {
				continue
			}
			type ref struct {
				im               *ast.ImportSpec
				path             string
				pruned, retained bool
			}
			refs := map[*types.PkgName]*ref{}
			for _, im := range f.Imports {
				path := selectedTestImport(im)
				meta, ok := listed[path]
				pkg := testImportObject(p, im)
				if !ok || pkg == nil || pkg.Pkg() != p.Type || pkg.Imported().Path() != path ||
					pkg.Name() == "_" || pkg.Name() == "." || c.pkgs[path] != nil ||
					meta.Standard || meta.Goroot || meta.Module == nil || meta.Module.Main {
					continue
				}
				refs[pkg] = &ref{im: im, path: path}
			}
			if len(refs) == 0 {
				continue
			}
			for _, d := range f.Decls {
				fn, _ := d.(*ast.FuncDecl)
				if fn != nil && dropped[fn] {
					// Only the body was an optionally executed workload:
					// treat even its signature conservatively.
					ast.Inspect(fn.Type, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok {
							if pkg, _ := p.Info.Uses[id].(*types.PkgName); refs[pkg] != nil {
								refs[pkg].retained = true
							}
						}
						return true
					})
					ast.Inspect(fn.Body, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok {
							if pkg, _ := p.Info.Uses[id].(*types.PkgName); refs[pkg] != nil {
								refs[pkg].pruned = true
							}
						}
						return true
					})
					continue
				}
				ast.Inspect(d, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						if pkg, _ := p.Info.Uses[id].(*types.PkgName); refs[pkg] != nil {
							refs[pkg].retained = true
						}
					}
					return true
				})
			}
			for _, im := range f.Imports {
				pkg := testImportObject(p, im)
				edge := refs[pkg]
				if edge == nil || !edge.pruned || edge.retained {
					continue
				}
				if version == "" {
					if !noLinknames() {
						c.bad(im.Pos(), "benchmark-import-init", "linkname prevents proving an omitted benchmark dependency is unobservable")
					}
					version = c.certifyBenchmarkImportToolchain(im)
				}
				proof, ok := known[edge.path]
				if !ok {
					proof.sources, proof.stockImports = c.certifyBenchmarkImportLeaf(im, edge.path, listed, harness)
					known[edge.path] = proof
				}
				rel, err := filepath.Rel(c.root, at.Name())
				if err != nil || !in(c.root, at.Name()) {
					c.bad(im.Pos(), "benchmark-import-init", "unexpected test source outside selected module")
				}
				if c.omittedBenchmarkImports == nil {
					c.omittedBenchmarkImports = map[*ast.ImportSpec]bool{}
				}
				c.omittedBenchmarkImports[im] = true
				receipts = append(receipts, omittedBenchmarkImport{Go: filepath.ToSlash(rel), Package: p.ImportPath, ImportPath: edge.path, GoVersion: version, DependencyGo: proof.sources, StockTestHarnessImports: proof.stockImports})
			}
		}
	}
	return receipts
}

func (c *Compiler) certifyBenchmarkImportToolchain(im *ast.ImportSpec) string {
	var env struct {
		GOVERSION, GOFLAGS, GOEXPERIMENT string
	}
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil || json.Unmarshal(out, &env) != nil || env.GOVERSION != "go1.26.3" || env.GOEXPERIMENT != "" {
		c.bad(im.Pos(), "benchmark-import-init", "requires the qualified Go 1.26.3 toolchain and default experiments")
	}
	// A Go overlay can make the build's contents differ from the source
	// paths we audit. A tool wrapper could also falsify archive correspondence.
	// Keep ordinary Go file selection (-tags) but do not trust other flags.
	if flags := strings.Fields(env.GOFLAGS); len(flags) != 0 {
		if len(flags) != 1 || !strings.HasPrefix(flags[0], "-tags=") || len(flags[0]) == len("-tags=") {
			c.bad(im.Pos(), "benchmark-import-init", "requires empty GOFLAGS or a simple Go -tags selector")
		}
		for _, ch := range flags[0][len("-tags="):] {
			if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '.' || ch == ',') {
				c.bad(im.Pos(), "benchmark-import-init", "unrecognized Go build tag selector")
			}
		}
	}
	return env.GOVERSION
}

// Certify an ordinary Go dependency's absence of initialization. It may
// import only ordinary stock, import-free Go leaves already in the exact
// testing closure; attest both the outer package and each leaf's gc archive.
// This does not follow arbitrary transitive edges or lower the imported APIs.
func (c *Compiler) certifyBenchmarkImportLeaf(im *ast.ImportSpec, path string, listed map[string]GoPackage,
	harness map[string]bool) ([]benchmarkImportFile, []string) {
	reject := func(why string) {
		c.bad(im.Pos(), "benchmark-import-init", "cannot omit "+path+": "+why)
	}
	ordinary := func(path string, p GoPackage) bool {
		return p.ImportPath == path && p.ForTest == "" && p.Dir != "" && p.Name != "" && p.Name != "main" &&
			p.Export != "" && p.DepOnly && len(p.ImportMap) == 0 && len(p.GoFiles) != 0 &&
			len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+len(p.CXXFiles)+len(p.MFiles)+len(p.HFiles)+len(p.FFiles)+
				len(p.SwigFiles)+len(p.SwigCXXFiles)+len(p.SysoFiles)+len(p.EmbedFiles)+len(p.EmbedPatterns) == 0
	}
	p := listed[path]
	if !ordinary(path, p) {
		reject("expected an ordinary import-free Go dependency with no foreign or embedded build inputs")
	}
	allowed := make(map[string]bool)
	seen := make(map[string]bool)
	stock := append([]string(nil), p.Imports...)
	sort.Strings(stock)
	for _, dep := range stock {
		d := listed[dep]
		if c.pkgs["testing"] != nil || c.pkgs[dep] != nil || !harness[dep] || !ordinary(dep, d) ||
			!d.Standard || !d.Goroot || d.Module != nil || len(d.Imports) != 0 || allowed[dep] {
			reject("expected an ordinary import-free Go dependency or an import of an init-free stock Go testing leaf; unexpected " + dep)
		}
		c.certifyBenchmarkNoInitArchive(dep, d.Export, reject)
		allowed[dep] = true
	}
	files := append([]string(nil), p.GoFiles...)
	sort.Strings(files)
	var receipt []benchmarkImportFile
	for i, n := range files {
		if filepath.Base(n) != n || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") ||
			(i > 0 && files[i-1] == n) {
			reject("unexpected active Go filename")
		}
		full := filepath.Join(p.Dir, n)
		st, err := os.Lstat(full)
		if err != nil || !st.Mode().IsRegular() {
			reject("active Go source is not a regular file")
		}
		b, err := os.ReadFile(full)
		if err != nil {
			reject("could not read active Go source")
		}
		f, err := parser.ParseFile(token.NewFileSet(), n, b, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil || f.Name.Name != p.Name {
			reject("active Go source disagrees with dependency metadata")
		}
		for _, dep := range f.Imports {
			name := selectedTestImport(dep)
			if !allowed[name] || dep.Name != nil && (dep.Name.Name == "_" || dep.Name.Name == ".") {
				reject("unexpected source import in " + n)
			}
			seen[name] = true
		}
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if x.Body == nil || (x.Recv == nil && x.Name.Name == "init") {
					reject("external function or explicit init in " + n)
				}
			case *ast.GenDecl:
				if x.Tok != token.CONST && x.Tok != token.TYPE && x.Tok != token.IMPORT {
					reject("package variables or imports in " + n)
				}
			default:
				reject("unmodeled declaration in " + n)
			}
		}
		for _, g := range f.Comments {
			for _, cm := range g.List {
				if strings.HasPrefix(cm.Text, "//go:") && !strings.HasPrefix(cm.Text, "//go:build ") {
					reject("toolchain directive in " + n)
				}
			}
		}
		h := sha256.Sum256(b)
		receipt = append(receipt, benchmarkImportFile{n, hex.EncodeToString(h[:])})
	}

	if len(seen) != len(allowed) {
		reject("active Go source imports disagree with dependency metadata")
	}
	c.certifyBenchmarkNoInitArchive(path, p.Export, reject)
	return receipt, stock
}

func (c *Compiler) certifyBenchmarkNoInitArchive(path, archive string, reject func(string)) {
	if !filepath.IsAbs(archive) {
		reject("missing absolute gc archive path")
	}
	cmd := exec.Command("go", "tool", "nm", archive)
	cmd.Dir = c.root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	nm, err := cmd.Output()
	if err != nil || len(nm) == 0 {
		reject("compiled package symbol table could not be read")
	}
	// CU metadata names use the raw import path, unlike Go code symbols.
	marker := "go:cuinfo.packagename." + path
	ownArchive := false
	for _, line := range strings.Split(string(nm), "\n") {
		x := strings.Fields(line)
		if len(x) == 0 {
			continue
		}
		name := x[len(x)-1]
		ownArchive = ownArchive || name == marker
		if strings.HasSuffix(name, "..inittask") {
			reject("the exact compiled package has an initialization task")
		}
	}
	if !ownArchive {
		reject("compiled archive does not identify the audited package")
	}
}
