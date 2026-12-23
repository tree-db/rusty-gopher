package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/types"
	"go/version"
	"os"
	"path/filepath"
	"strings"
)

func newWholeExternalSourcePlan(root, manifest string) *externalSourcePlan {
	var doc wholeExternalSourcePin
	if err := readExternalSourcePinDocument(manifest, &doc); err != nil {
		externalReject(err.Error())
	}
	p := doc.Dependency
	// Module and version become confined cache paths below, so validate
	// their lexical identity before even opening the archive or .mod.
	if p.Schema != wholeExternalModuleSchema || !wholeExternalPath.MatchString(p.Module) ||
		!wholeExternalVersion.MatchString(p.Version) || !externalDigest(doc.AppGoModSHA256) ||
		!externalDigest(doc.AppGoSumSHA256) || len(p.Files) == 0 || len(p.Files) > 64 ||
		strings.TrimSpace(os.Getenv("GOFLAGS")) != "" {
		externalReject("invalid whole external source pin or noncanonical Go flags")
	}
	appMod, appSum, err := readWholeExternalApp(root)
	if err != nil {
		externalReject(err.Error())
	}
	if err := doc.verifyApp(appMod, appSum); err != nil {
		externalReject(err.Error())
	}
	// The common path enforces local Go 1.26.3, isolated readonly
	// metadata, a reserved source namespace and no module remapping.
	s := newExternalSourceContext(root, externalSourcePin{
		Package: p.Module, Module: p.Module, Version: p.Version, Sum: p.ModuleSum,
		GoMod: doc.AppGoModSHA256, GoSum: doc.AppGoSumSHA256,
	})
	if !wholeExternalLanguage.MatchString(s.appGoVersion) ||
		!version.IsValid("go"+s.appGoVersion) || version.Compare("go"+s.appGoVersion, "go1.26.3") > 0 {
		externalReject("unproved whole external consumer Go language")
	}
	prefix := p.Module + "@" + p.Version + "/"
	captured := make(map[string][]byte, len(p.Files))
	total := 0
	sum := scanExternalZip(s.readModuleZip(), prefix, func(name string, raw []byte) {
		total += len(raw)
		if len(captured) >= len(p.Files) || len(raw) > 2<<20 || total > 8<<20 {
			externalReject("unexpected whole external archive member")
		}
		captured[name] = raw
	})
	if sum != p.ModuleSum {
		externalReject("whole external module archive sum differs")
	}
	mod, err := s.readWholeDownloadMod()
	if err != nil {
		externalReject("read exact whole external cache go.mod: " + err.Error())
	}
	s.whole, err = verifyWholeExternalModule(p, captured, mod, appSum)
	if err != nil {
		externalReject(err.Error())
	}
	s.checkWholeExtracted()
	return s
}

func readWholeExternalApp(root string) ([]byte, []byte, error) {
	mod, err := externalSourceReadCache(root, "go.mod", 1<<20)
	if err != nil {
		return nil, nil, err
	}
	sum, err := externalSourceReadCache(root, "go.sum", 1<<20)
	return mod, sum, err
}

func (s *externalSourcePlan) readWholeDownloadMod() ([]byte, error) {
	p := s.pin
	return externalSourceReadCache(s.cache, "cache/download/"+p.Module+"/@v/"+p.Version+".mod", 16<<10)
}

func (s *externalSourcePlan) checkWholeExtracted() {
	mod, err := s.readWholeDownloadMod()
	if err != nil || !bytes.Equal(mod, s.whole.files["go.mod"]) {
		externalReject("whole external downloaded go.mod bytes changed")
	}
	dir := s.packageSubdir()
	names, err := externalSourceListWhole(s.cache, dir)
	if err != nil {
		externalReject("inspect whole external cache root: " + err.Error())
	}
	if err := s.whole.verifyExtracted(names, func(name string) ([]byte, error) {
		return externalSourceReadCache(s.cache, dir+"/"+name, 2<<20)
	}); err != nil {
		externalReject(err.Error())
	}
}

func (s *externalSourcePlan) materializeWhole(c *Compiler, primary *Package) {
	row, ok := s.rows[s.pin.Package]
	if !ok || primary == nil || primary.Name != "main" || c.pkgs[s.pin.Package] != nil || row.Module == nil {
		externalReject("whole external source requires a real selected production command and its dependency")
	}
	s.checkWholeExtracted()
	id := wholeExternalModuleIdentity{Path: row.Module.Path, Version: row.Module.Version,
		GoVersion: row.Module.GoVersion, Dir: row.Module.Dir,
		Sum: row.Module.Sum, GoModSum: row.Module.GoModSum, Replaced: row.Module.Replace != nil}
	var err error
	s.loaded, err = s.whole.materialize(c.fs, c.root, s.cache, row, id, func(importPath string) bool {
		switch importPath {
		case "errors", "fmt", "math", "strconv", "time":
		default:
			// Only existing typed providers of ordinary numeric, text,
			// error and explicit wall-calendar semantics in this mode.
			return false
		}
		meta, ok := s.rows[importPath]
		return ok && meta.Standard && meta.Goroot && meta.Module == nil &&
			meta.Dir == filepath.Join(s.goroot, "src", importPath)
	})
	if err != nil {
		externalReject(err.Error())
	}
	c.pkgs[s.pin.Package] = s.loaded.pkg
	s.raw = s.loaded.raw
	s.checkCut(c.pkgs)
	externalCheckApp(c.root, s.pin)
}

func (s *externalSourcePlan) wholeSourceLanguage(p *Package) string {
	if s.whole == nil {
		return "" // no change to the v1 pilot or ordinary loader
	}
	if s.loaded != nil && p == s.loaded.pkg {
		return s.loaded.lang
	}
	if p.Module == nil || !p.Module.Main || p.Module.GoVersion != s.appGoVersion {
		externalReject("source module lost its verified Go directive")
	}
	return "go" + s.appGoVersion
}

func (s *externalSourcePlan) retainWhole(c *Compiler) {
	owner := s.loaded.pkg
	if owner.Type == nil || owner.Info == nil || len(owner.Files) != len(owner.GoFiles) {
		externalReject("whole external source lost its typed production files")
	}
	callCounts := map[string]int{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p == owner {
			continue
		}
		for _, imp := range p.Type.Imports() {
			if imp.Path() == s.pin.Package && imp != owner.Type {
				externalReject("whole external source and caller do not share one canonical type package")
			}
		}
		for _, f := range p.Files {
			direct := map[*ast.Ident]bool{}
			ast.Inspect(f, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				fun, id := externalCallee(p, call)
				sel, ok := fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				x, ok := ast.Unparen(sel.X).(*ast.Ident)
				if !ok {
					return true
				}
				name, ok := p.Info.Uses[x].(*types.PkgName)
				if !ok || name.Imported().Path() != s.pin.Package {
					return true
				}
				fn, ok := p.Info.Uses[id].(*types.Func)
				if !ok || name.Imported() != owner.Type || fn.Pkg() != owner.Type ||
					fn.Origin() != owner.Type.Scope().Lookup(id.Name) {
					c.bad(call.Pos(), externalSourceFeature, "whole external reference lacks a canonical direct typed call")
				}
				direct[x] = true
				callCounts[k+"::"+fn.Name()]++
				return true
			})
			ast.Inspect(f, func(node ast.Node) bool {
				id, ok := node.(*ast.Ident)
				if ok {
					if name, ok := p.Info.Uses[id].(*types.PkgName); ok && name.Imported() == owner.Type && !direct[id] {
						c.bad(id.Pos(), externalSourceFeature, "whole external references require direct typed calls")
					}
				}
				return true
			})
		}
	}
	if len(callCounts) == 0 {
		externalReject("no genuine direct calls into the whole authenticated external package")
	}
	var err error
	s.wholeInit, err = s.loaded.readOnlyInitialization()
	if err != nil {
		externalReject(err.Error())
	}
	s.wholeInitDone = true
	mod := s.whole.pin
	info, err := json.MarshalIndent(struct {
		Schema       string                 `json:"schema"`
		Dependency   wholeExternalModulePin `json:"dependency"`
		ConsumerLang string                 `json:"consumer_language"`
		Selected     []string               `json:"selected_production_files"`
		Inactive     []string               `json:"inactive_original_dependency_tests"`
		Calls        map[string]int         `json:"direct_resolved_calls"`
		Scope        string                 `json:"scope"`
	}{
		"go2rust-external-source/v2", mod, "go" + s.appGoVersion, owner.GoFiles, s.whole.testGo, callCounts,
		"whole ordinary module-root production source; no runtime claim",
	}, "", "  ")
	if err != nil {
		externalReject("cannot encode whole external source receipt")
	}
	s.receipt = append(info, '\n')
	// Keep verbatim authenticated dependency notices with the mapped
	// production source, not just digests in the provenance manifest.
	for _, name := range wholeExternalLicenseNames {
		if raw := s.whole.files[name]; len(raw) != 0 {
			c.files["licenses/external/"+name] = bytes.Clone(raw)
		}
	}
}

func (c *Compiler) ownsWholeExternalLiteralStartup(p *Package) bool {
	s := c.externalSource
	return s != nil && s.whole != nil && s.loaded != nil && s.loaded.pkg == p && s.wholeInitDone
}

// Never proceed if a later graph guard has invalidated or narrowed the
// earlier literal plan. It must be emitted by the original table path.
func (c *Compiler) verifyWholeExternalLiteralStartup() {
	s := c.externalSource
	if s == nil || s.whole == nil {
		return
	}
	owner := s.loaded.pkg
	if !c.ownsWholeExternalLiteralStartup(owner) {
		externalReject("whole external startup proof was not finalized")
	}
	got, want := c.closedLiteralStringTables[owner], s.wholeInit
	if (got == nil) != (want == nil) {
		externalReject("whole external literal startup lost the final graph proof")
	}
	if want == nil {
		return
	}
	if len(got.decls) != len(want.decls) || len(got.reads) != len(want.reads) || len(got.arguments) != len(want.arguments) {
		externalReject("whole external literal startup lost a final checked use")
	}
	for v, lit := range want.decls {
		if got.decls[v] != lit {
			externalReject("whole external literal startup changed its typed owner")
		}
	}
	for x, v := range want.reads {
		if got.reads[x] != v {
			externalReject("whole external literal startup changed a checked read")
		}
	}
	for x, v := range want.arguments {
		if got.arguments[x] != v {
			externalReject("whole external literal startup changed a checked argument")
		}
	}
}
