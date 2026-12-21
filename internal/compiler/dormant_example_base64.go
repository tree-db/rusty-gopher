package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type dormantExampleImport struct {
	Go          string   `json:"go"`
	Package     string   `json:"package"`
	ImportPath  string   `json:"import_path"`
	GoVersion   string   `json:"go_version"`
	Bodies      []string `json:"omitted_bodies"`
	NativeChain []string `json:"native_test_chain"`
	SourceSHA   string   `json:"stock_source_sha256"`
	InitProof   string   `json:"init_proof"`
}

func omittedExampleImportBodies(p *Package, f *ast.File, obj *types.PkgName, omitted map[*ast.FuncDecl]bool) []string {
	if obj == nil || obj.Pkg() != p.Type || obj.Name() == "_" || obj.Name() == "." {
		return nil
	}
	var bodies []string
	uses := 0
	for _, d := range f.Decls {
		fn, _ := d.(*ast.FuncDecl)
		onlyBody := fn != nil && omitted[fn] && fn.Recv == nil && fn.Body != nil
		found, retained := false, false
		ast.Inspect(d, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if ok && p.Info.Uses[id] == obj {
				uses++
				if !onlyBody || id.Pos() < fn.Body.Pos() || id.End() > fn.Body.End() {
					retained = true
				} else {
					found = true
				}
			}
			return !retained
		})
		if retained {
			return nil
		}
		if found {
			bodies = append(bodies, fn.Name.Name)
		}
	}
	// Count the full Go type check, not just the changing AST slice.
	for _, o := range p.Info.Uses {
		if o == obj {
			uses--
		}
	}
	if uses != 0 || len(bodies) == 0 {
		return nil
	}
	slices.Sort(bodies)
	return bodies
}

// This is only the named binding proven dormant in explicitly selected
// stdout Examples. It never provides a base64 call, value or initializer.
func (c *Compiler) planDormantExampleBase64(primary, external *Package, listed map[string]GoPackage,
	omitted map[*ast.FuncDecl]bool) []dormantExampleImport {
	if !c.workspaceOff || primary == nil || c.pkgs[base64Path] != nil ||
		c.pkgs["testing"] != nil || c.pkgs["testing/internal/testdeps"] != nil {
		return nil
	}
	type candidate struct {
		spec *ast.ImportSpec
		row  dormantExampleImport
	}
	var candidates []candidate
	for _, key := range c.keys() {
		p := c.pkgs[key]
		// No different user initializer can observe any change of native
		// package order here. Keep even unused nonzero user initialization.
		if p != primary && p != external || p.Info == nil || len(p.Info.InitOrder) != 0 || exampleNativeInputs(p.GoPackage) {
			return nil
		}
		for _, f := range p.Files {
			at := c.fs.File(f.Pos())
			if at == nil || !in(c.root, at.Name()) || !closedExampleDirectives(f) {
				return nil
			}
			for _, decl := range f.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil &&
					(fn.Name.Name == "init" || fn.Name.Name == "TestMain" || fn.Body == nil) {
					return nil
				}
			}
			for _, im := range f.Imports {
				path := selectedTestImport(im)
				if c.pkgs[path] == nil && (!listed[path].Standard || !listed[path].Goroot) {
					return nil
				}
				if path != base64Path {
					continue
				}
				obj := testImportObject(p, im)
				if !strings.HasSuffix(at.Name(), "_test.go") || obj == nil || obj.Imported().Path() != path {
					return nil
				}
				bodies := omittedExampleImportBodies(p, f, obj, omitted)
				rel, err := filepath.Rel(c.root, at.Name())
				if len(bodies) == 0 || err != nil {
					return nil
				}
				candidates = append(candidates, candidate{im, dormantExampleImport{
					Go: filepath.ToSlash(rel), Package: p.ImportPath, ImportPath: path, GoVersion: "go1.26.3",
					Bodies: bodies, SourceSHA: base64SourceSHA,
					InitProof: "exact stock base64 initializes only its own four lookup tables; stock byteorder has no initialization; other imports already initialize through testing",
				}})
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	chain := c.certifyDormantExampleBase64(primary, listed)
	if len(chain) == 0 {
		return nil
	}
	c.dormantExampleBase64Imports = make(map[*ast.ImportSpec]bool, len(candidates))
	var rows []dormantExampleImport
	for _, candidate := range candidates {
		c.dormantExampleBase64Imports[candidate.spec] = true
		candidate.row.NativeChain = chain
		rows = append(rows, candidate.row)
	}
	return rows
}

func (c *Compiler) certifyDormantExampleBase64(primary *Package, listed map[string]GoPackage) []string {
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64",
		"GOEXPERIMENT", "GOFLAGS", "CGO_ENABLED", "GOCACHE", "GOCACHEPROG")
	cmd.Dir = c.root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	raw, err := cmd.Output()
	var env map[string]string
	if err != nil || json.Unmarshal(raw, &env) != nil ||
		env["GOVERSION"] != "go1.26.3" || env["GOOS"] != "linux" || env["GOARCH"] != "amd64" ||
		env["GOAMD64"] != "v1" || env["CGO_ENABLED"] != "0" ||
		env["GOEXPERIMENT"] != "" || env["GOFLAGS"] != "" || env["GOCACHEPROG"] != "" ||
		!filepath.IsAbs(env["GOROOT"]) || !filepath.IsAbs(env["GOCACHE"]) {
		return nil
	}

	const testdeps = "testing/internal/testdeps"
	main := listed[primary.ImportPath+".test"]
	if main.ImportPath != primary.ImportPath+".test" || main.Name != "main" || main.Dir != primary.Dir ||
		main.Standard || main.Goroot || main.ForTest != "" || main.Module == nil || !main.Module.Main ||
		primary.Module == nil || main.Module.Dir != primary.Module.Dir || len(main.GoFiles) != 1 ||
		!slices.Contains(main.Imports, "testing") || !slices.Contains(main.Imports, testdeps) {
		return nil
	}
	// go list -test saves cmd/go's generated testmain.go in the Go
	// cache. Check the actual generated imports as well as its graph.
	src := main.GoFiles[0]
	if !filepath.IsAbs(src) || !in(env["GOCACHE"], src) {
		return nil
	}
	info, err := os.Lstat(src)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), src, nil, parser.ImportsOnly|parser.SkipObjectResolution)
	if err != nil || f.Name.Name != "main" {
		return nil
	}
	ordinary := func(path string) bool {
		p := listed[path]
		return p.ImportPath == path && p.Standard && p.Goroot && p.ForTest == "" && p.Module == nil &&
			p.DepOnly && filepath.IsAbs(p.Export) && len(p.ImportMap) == 0 &&
			p.Dir == filepath.Join(env["GOROOT"], "src", filepath.FromSlash(path))
	}
	check := func(rel, sha string) bool {
		file := filepath.Join(env["GOROOT"], "src", filepath.FromSlash(rel))
		info, err := os.Lstat(file)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return false
		}
		b, err := os.ReadFile(file)
		return err == nil && fmt.Sprintf("%x", sha256.Sum256(b)) == sha
	}
	native := []string{"testing", testdeps}
	for _, path := range native {
		if !slices.ContainsFunc(f.Imports, func(im *ast.ImportSpec) bool {
			return im.Name == nil && selectedTestImport(im) == path
		}) || !ordinary(path) {
			return nil
		}
	}
	chain := []string{testdeps, "internal/fuzz", "encoding/json", base64Path}
	for i := 1; i < len(chain); i++ {
		if !ordinary(chain[i]) || !slices.Contains(listed[chain[i-1]].Imports, chain[i]) {
			return nil
		}
	}

	// Source pins authenticate the active test-harness edges and the
	// base64 initializer, not any decoder or encoder behavior.
	for _, witness := range []struct{ path, file, sha string }{
		{testdeps, "deps.go", "2c1f01f11691b2742e0d926ae60bafc71c96b2cacd7ccdf93f54244d770dc4d4"},
		{"internal/fuzz", "worker.go", "3939179ef33823e2a3d311690094f1954dbb3da65bc6f33470da674f17106cf8"},
		{"encoding/json", "encode.go", "4012d78aa8236f3067a6330ddf2f719c7e59b262fcf4fff5e51b4abd1ccba235"},
	} {
		if !slices.Contains(listed[witness.path].GoFiles, witness.file) || !check(witness.path+"/"+witness.file, witness.sha) {
			return nil
		}
	}

	const wordOrder = "internal/byteorder"
	b64, order := listed[base64Path], listed[wordOrder]
	if !slices.Equal(b64.GoFiles, []string{"base64.go"}) || exampleNativeInputs(b64) ||
		!slices.Equal(b64.Imports, []string{wordOrder, "io", "slices", "strconv"}) ||
		!ordinary(wordOrder) || !slices.Equal(order.GoFiles, []string{"byteorder.go"}) ||
		len(order.Imports) != 0 || exampleNativeInputs(order) ||
		!check("cmd/go/internal/load/test.go", "eda795c8e745df03c8265b9f030dc057900104dfa2df89cfc5112fc77b0dc42e") ||
		!check(base64Path+"/base64.go", base64SourceSHA) ||
		!check(wordOrder+"/byteorder.go", "c31dade373ba9a6970fdec0943cdf95b2a8ae1f0e057fdd581e50165aca26fbb") {
		return nil
	}
	for _, path := range []string{"io", "slices", "strconv"} {
		if !ordinary(path) || !slices.Contains(listed["testing"].Imports, path) {
			return nil
		}
	}
	return append([]string{main.ImportPath}, chain...)
}
