package compiler

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
)

// Unlike an import-free third-party leaf, the ordinary exact stdlib
// package need not be init-free. Its initialization edge is already in
// the Go testing closure regardless of root selection. This proves only
// that a redundant named import binding has no selected uses; neither
// arbitrary imports nor the dependency's functions are lowered by it.
func (c *Compiler) planOmittedBenchmarkHarnessImports(packages []*Package, listed map[string]GoPackage,
	bench map[*ast.FuncDecl]bool, dropped map[ast.Decl]bool) []omittedBenchmarkImport {
	if len(dropped) == 0 || c.pkgs["testing"] != nil {
		return nil
	}
	harness := nativeGoTestHarnessPackages(listed)
	var receipt []omittedBenchmarkImport
	version := ""
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, f := range p.Files {
			at := c.fs.File(f.Pos())
			if at == nil || !strings.HasSuffix(at.Name(), "_test.go") || !in(c.root, at.Name()) {
				continue
			}
			type use struct{ skipped, retained bool }
			bindings := map[*types.PkgName]*use{}
			for _, im := range f.Imports {
				path := selectedTestImport(im)
				if harness[path] && !allowedImport(path) && c.pkgs[path] == nil &&
					listed[path].DepOnly && len(listed[path].ImportMap) == 0 {
					obj := testImportObject(p, im)
					if obj != nil && obj.Pkg() == p.Type && obj.Imported().Path() == path &&
						obj.Name() != "." && obj.Name() != "_" {
						bindings[obj] = &use{}
					}
				}
			}
			if len(bindings) == 0 {
				continue
			}
			for _, d := range f.Decls {
				fn, _ := d.(*ast.FuncDecl)
				skipped := dropped[d] || bench[fn]
				ast.Inspect(d, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						if pkg, ok := p.Info.Uses[id].(*types.PkgName); ok {
							if u := bindings[pkg]; u != nil {
								u.skipped = u.skipped || skipped
								u.retained = u.retained || !skipped
							}
						}
					}
					return true
				})
			}
			for _, im := range f.Imports {
				u := bindings[testImportObject(p, im)]
				if u == nil || !u.skipped || u.retained {
					continue
				}
				rel, err := filepath.Rel(c.root, at.Name())
				if err != nil {
					c.bad(im.Pos(), "benchmark-import-init", "unexpected test source outside selected module")
				}
				if version == "" {
					version = c.certifyBenchmarkImportToolchain(im)
				}
				if c.omittedBenchmarkImports == nil {
					c.omittedBenchmarkImports = map[*ast.ImportSpec]bool{}
				}
				c.omittedBenchmarkImports[im] = true
				receipt = append(receipt, omittedBenchmarkImport{
					Go: filepath.ToSlash(rel), Package: p.ImportPath, ImportPath: selectedTestImport(im),
					GoVersion: version, InitProof: "already in the ordinary Go testing dependency closure",
				})
			}
		}
	}
	return receipt
}
