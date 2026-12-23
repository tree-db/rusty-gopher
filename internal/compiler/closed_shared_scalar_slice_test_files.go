package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Only the explicit closed shared-value test profile uses this internal
// loading mode. It requests the full Go test graph before any Rust root or
// file is excluded; it does not alter ordinary --tests unit.
const closedSharedValueUnitLoadMode = "closed-shared-value-unit-files"

func checkSharedValueUnitOfflineGo() {
	env := [][2]string{
		{"GOENV", "off"}, {"GOWORK", "off"}, {"GOTOOLCHAIN", "local"}, {"GOOS", "linux"}, {"GOARCH", "amd64"},
		{"GOAMD64", "v1"}, {"CGO_ENABLED", "0"}, {"GOFLAGS", ""}, {"GOEXPERIMENT", ""},
		{"GOPROXY", "off"}, {"GOSUMDB", "off"}, {"GOVCS", "*:off"}, {"GOTELEMETRY", "off"},
	}
	for _, pair := range env {
		if os.Getenv(pair[0]) != pair[1] {
			fail(closedSharedValueUnitLoadMode, "requires the pinned offline Go environment: "+pair[0])
		}
	}
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil || strings.TrimSpace(string(out)) != "go1.26.3" {
		fail(closedSharedValueUnitLoadMode, "requires stock Go 1.26.3 linux/amd64 v1")
	}
}

type sharedValueUnitFiles struct {
	primary, external *Package
	approvedOmissions map[*ast.ImportSpec]bool
	receipt           []testFileRecord
	includeExternal bool
	externalReceipt []testFileRecord
}

func sharedValueImportObject(p *Package, n *ast.ImportSpec) *types.PkgName {
	if n.Name == nil {
		v, _ := p.Info.Implicits[n].(*types.PkgName)
		return v
	}
	if n.Name.Name == "_" || n.Name.Name == "." {
		return nil
	}
	v, _ := p.Info.Defs[n.Name].(*types.PkgName)
	return v
}


// This checks declarations and imports in the already typed, omitted
// physical test file. A positive result never authorizes executing them.
func (c *Compiler) checkSharedValueOmittedDeclarations(owner, primary, external *Package, f *ast.File, std map[string]bool, approved map[*ast.ImportSpec]bool) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body == nil || d.Recv == nil && d.Name.Name == "init" {
				c.bad(d.Pos(), closedSharedValueUnitLoadMode, "omitted test declaration could have an unproved effect")
			}
		case *ast.GenDecl:
			if d.Tok != token.IMPORT && d.Tok != token.TYPE && d.Tok != token.CONST {
				c.bad(d.Pos(), closedSharedValueUnitLoadMode, "omitted test declaration may initialize a variable")
			}
		default:
			c.bad(decl.Pos(), closedSharedValueUnitLoadMode, "unproved omitted test declaration")
		}
	}
	for _, im := range f.Imports {
		obj := sharedValueImportObject(owner, im)
		path := selectedTestImport(im)
		if obj == nil || obj.Imported().Path() != path ||
			!std[path] && !(owner == external && obj.Imported() == primary.Type) {
			c.bad(im.Pos(), closedSharedValueUnitLoadMode, "omitted-only import may initialize an unselected package")
		}
		approved[im] = true
	}
}

func (c *Compiler) sharedValueUnitFileScope(selector string, names []string, includeExternal ...bool) *sharedValueUnitFiles {
	if len(includeExternal)>1 {fail(closedSharedValueUnitLoadMode,"one optional external Example selection")}
	externalWanted:=len(includeExternal)==1&&includeExternal[0]
	dir, err := filepath.EvalSymlinks(filepath.Join(c.root, selector))
	if err != nil {
		fail(closedSharedValueUnitLoadMode, err.Error())
	}
	var p, external *Package
	for _, key := range c.keys() {
		q := c.pkgs[key]
		if q.Dir != dir || q.Type == nil || q.Info == nil || q.Module == nil || !q.Module.Main ||
			q.Module.Dir != c.root || q.Goroot || q.Standard || q.Name == "main" {
			fail(closedSharedValueUnitLoadMode, "expected exactly one original local library and its optional external test package")
		}
		if q.externalOwner == nil && p == nil {
			p = q
		} else if q.externalOwner != nil && external == nil {
			external = q
		} else {
			fail(closedSharedValueUnitLoadMode, "ambiguous ordinary/external owner")
		}
	}
	if p == nil || len(p.GoFiles) == 0 || p.ForTest != "" ||
		external != nil && (external.externalOwner != p || external.ForTest != p.ImportPath || external.rebuiltFmt != nil) {
		fail(closedSharedValueUnitLoadMode, "expected exact ordinary source and canonical external test ownership")
	}
	want := map[string]bool{}
	for _, name := range names {
		want[name] = true
	}
	retained := func(f *ast.File) bool {
		name := filepath.Base(c.fs.File(f.Pos()).Name())
		return !strings.HasSuffix(name, "_test.go") || want[name]
	}

	// Use the actual selected go list graph. Exported go/types imports are
	// not by themselves a complete proof of prior initialization.
	std := map[string]bool{}
	var addStock func(string)
	addStock = func(path string) {
		if std[path] {
			return
		}
		meta, ok := c.sharedValueUnitGoList[path]
		if !ok || !meta.Standard || !meta.Goroot || meta.ForTest != "" || len(meta.ImportMap) != 0 {
			fail(closedSharedValueUnitLoadMode, "noncanonical selected standard dependency: "+path)
		}
		std[path] = true
		for _, dep := range meta.Imports {
			addStock(dep)
		}
	}
	g := &sharedValueUnitFiles{primary: p, external: external, approvedOmissions: map[*ast.ImportSpec]bool{}, includeExternal:externalWanted}
	safeDirective := func(f *ast.File) {
		for _, block := range f.Comments {
			for _, comment := range block.List {
				if strings.HasPrefix(comment.Text, "//go:") && !strings.HasPrefix(comment.Text, "//go:build ") {
					c.bad(comment.Pos(), closedSharedValueUnitLoadMode, "unproved Go source directive")
				}
			}
		}
	}
	for _, f := range p.Files {
		safeDirective(f)
		if !retained(f) {
			continue
		}
		for _, im := range f.Imports {
			obj := sharedValueImportObject(p, im)
			path := selectedTestImport(im)
			if obj == nil || obj.Imported().Path() != path {
				c.bad(im.Pos(), closedSharedValueUnitLoadMode, "unproved selected stock import")
			}
			addStock(path)
		}
	}

	omit := func(owner *Package, f *ast.File) {
		safeDirective(f)
		c.checkSharedValueOmittedDeclarations(owner, p, external, f, std, g.approvedOmissions)
		name := c.fs.File(f.Pos()).Name()
		rel, err := filepath.Rel(c.root, name)
		raw, readErr := c.selectedOriginalTestBytes(name)
		if err != nil || readErr != nil || !in(c.root, name) {
			c.bad(f.Pos(), closedSharedValueUnitLoadMode, "could not pin the checked omitted source")
		}
		sum := sha256.Sum256(raw)
		roots := c.testFileRoots(owner, f)
		for _, root := range roots {
			if root.Kind == "harness" {
				c.bad(root.decl.Pos(), closedSharedValueUnitLoadMode, "cannot omit a TestMain harness")
			}
		}
		g.receipt = append(g.receipt, testFileRecord{
			Go: filepath.ToSlash(rel), SHA256: hex.EncodeToString(sum[:]), Selected: false,
			Reason: "omitted after complete Go typecheck; no initialization beyond the retained graph",
			Roots: roots,
		})
	}
	for _, f := range p.Files {
		if !retained(f) {
			omit(p, f)
		}
	}
	if externalWanted {
		if external==nil||len(external.Files)!=1||len(p.XTestGoFiles)!=1 {
			fail(closedSharedValueUnitLoadMode,"the closed external Example must have one complete active Go test file")
		}
		f:=external.Files[0]
		safeDirective(f)
		for _,im:=range f.Imports {
			obj:=sharedValueImportObject(external,im)
			path:=selectedTestImport(im)
			if obj==nil||obj.Imported()==nil||
				!(obj.Imported()==p.Type&&path==p.ImportPath) && !(obj.Imported().Path()==path&&std[path]) {
				c.bad(im.Pos(),closedSharedValueUnitLoadMode,"the selected external Example has an unproved owner or initialization dependency")
			}
		}
		roots:=c.testFileRoots(external,f)
		if len(roots)!=1||roots[0].Kind!="example" {
			c.bad(f.Pos(),closedSharedValueUnitLoadMode,"the selected complete external file must contain exactly one runnable Example")
		}
		filename:=c.fs.File(f.Pos()).Name()
		rel,err:=filepath.Rel(c.root,filename)
		raw,readErr:=c.selectedOriginalTestBytes(filename)
		if err!=nil||readErr!=nil||!in(c.root,filename) {
			c.bad(f.Pos(),closedSharedValueUnitLoadMode,"could not pin the selected external file")
		}
		sum:=sha256.Sum256(raw)
		g.externalReceipt=append(g.externalReceipt,testFileRecord{Go:filepath.ToSlash(rel),SHA256:hex.EncodeToString(sum[:]),
			Selected:true,Reason:"explicit closed external Example",Roots:roots})
	} else if external != nil {
		for _, f := range external.Files {
			omit(external, f)
		}
	}
	sort.Slice(g.receipt, func(i, j int) bool { return g.receipt[i].Go < g.receipt[j].Go })
	return g
}

func (c *Compiler) selectClosedSharedValueUnitFiles(selector string, names []string, includeExternal ...bool) {
	graph := c.sharedValueUnitFileScope(selector, names, includeExternal...)
	c.selectUnitFiles(selector, names, graph.approvedOmissions)
	if p := graph.external; p != nil && !graph.includeExternal {
		// Keep the Go input and physical Rust test leaf in the manifest.
		// Only the already-proved inactive external declarations are removed.
		for _, f := range p.Files {
			for _, d := range f.Decls {
				dropTestRootFacts(p.Info, d)
			}
			f.Decls, f.Imports = nil, nil
		}
	}
	raw, err := json.MarshalIndent(struct {
		Schema  string           `json:"schema"`
		Package string           `json:"package"`
		Omitted []testFileRecord `json:"omitted"`
		External []testFileRecord `json:"external_examples,omitempty"`
	}{"go2rust-closed-shared-value-unit-files/v1", graph.primary.ImportPath, graph.receipt,graph.externalReceipt}, "", "  ")
	if err != nil {
		fail(closedSharedValueUnitLoadMode, err.Error())
	}
	c.files["go2rust-closed-shared-value-unit-files.json"] = append(raw, '\n')
	c.sharedValueUnitGoList = nil
	q := c.prepareClosedSharedValueUnitKernel(graph.primary)
	if graph.includeExternal&&!q.prepareExternalSharedByteUnit(c,graph.external) {
		fail(closedSharedValueUnitLoadMode,"the selected external Example or its complete second scalar specialization lacks a checked body")
	}
	c.closedSharedValueUnit = q
	c.usesSlice = true
	if q.rectangularRoots != 0 {
		c.usesSubtests = true
		c.usesPlainSlicePrint = true
		c.usesPlainRaggedIntPrint = true
	}
	e := Emitter{c: c, p: graph.primary}
	if q.panicsText {
		e.markTypedPanic()
	}
	if q.builderText || q.builderByte {
		e.markStreamIO(stringBuilder)
		c.usesStringBuilderText = c.usesStringBuilderText || q.builderText
		c.usesStringBuilderByte = c.usesStringBuilderByte || q.builderByte
	}
}
