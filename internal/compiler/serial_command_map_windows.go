package compiler

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

// A prepared native provider may attest its exact physical import only
// after proving that invocation, callbacks, and startup do not introduce
// asynchronous Go map access. A checked import or a Rust type alone does
// not prove that property.
type serialCommandImport struct {
	pkg *Package
	file *ast.File
	spec *ast.ImportSpec
	binding *types.PkgName
}

// Whole selected command only. Its native boundary receipts and source
// files are sealed against the exact same startup owner before producing
// a stability predicate used by any specific map snapshot.
type serialCommandMapWindows struct {
	c *Compiler
	command *Package
	init *closedPackageInitPlan
	packages map[*Package]map[*ast.File]bool
	providers map[*ast.ImportSpec]serialCommandImport
}

// The application coordinator supplies this predicate from completed
// synchronous provider tickets, not its prospective import acceptances.
// There is deliberately no default allowlist based on a package name.
func (c *Compiler) prepareSerialCommandMapWindows(command *Package, init *closedPackageInitPlan,
	order []*Package,
	providerReady func(*Package, *ast.File, *ast.ImportSpec, *types.PkgName) bool,
) *serialCommandMapWindows {
	if c == nil || c.fs == nil || command == nil || command.Name != "main" ||
		command.Type == nil || c.selectedInitPackage(command.Type) != command ||
		init == nil || init.stockTestOnly || init.scalarInitTasks == nil ||
		c.closedPackageInit != nil && c.closedPackageInit != init ||
		len(order) == 0 || order[len(order)-1] != command || len(order) != len(c.pkgs) {
		return nil
	}
	root, _ := command.Type.Scope().Lookup("main").(*types.Func)
	if root == nil || logicalDecl(command, root) == nil {
		return nil
	}
	out := &serialCommandMapWindows{
		c: c, command: command, init: init,
		packages: make(map[*Package]map[*ast.File]bool),
		providers: make(map[*ast.ImportSpec]serialCommandImport),
	}
	var scheduled []*Package
	for _, unit := range init.units {
		scheduled = append(scheduled, unit.pkg)
	}
	var actual []*Package
	for _, p := range order {
		if p == nil || p.Type == nil || p.Info == nil ||
			c.selectedInitPackage(p.Type) != p || out.packages[p] != nil ||
			p.ForTest != "" || c.testOnly[p.ImportPath] || len(p.GoFiles) == 0 || !filepath.IsAbs(p.Dir) ||
			len(p.GoFiles) != len(p.Files) || len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+
				len(p.CXXFiles)+len(p.MFiles)+len(p.HFiles)+len(p.FFiles)+len(p.SwigFiles)+
				len(p.SwigCXXFiles)+len(p.SysoFiles)+len(p.EmbedFiles) != 0 {
			return nil
		}
		if !c.ownsWholeExternalLiteralStartup(p) {
			actual = append(actual, p)
		}
		out.packages[p] = make(map[*ast.File]bool)
		for i, f := range p.Files {
			if f == nil || out.packages[p][f] || p.GoFiles[i] != filepath.Base(p.GoFiles[i]) ||
				serialMapPhysicalFile(c, p, f) != filepath.Join(p.Dir, p.GoFiles[i]) ||
				strings.HasSuffix(p.GoFiles[i], "_test.go") ||
				!serialMapGoBody(f) {
				return nil
			}
			out.packages[p][f] = true
			for _, spec := range f.Imports {
				binding := checkedInitImport(p, spec)
				if binding == nil || binding.Imported() == nil ||
					binding.Imported().Path() == "unsafe" || binding.Imported().Path() == "C" {
					return nil
				}
				if dep := c.selectedInitPackage(binding.Imported()); dep != nil {
					if out.packages[dep] == nil {
						return nil // same sealed dependency-first order
					}
					continue
				}
				if providerReady == nil || !providerReady(p, f, spec, binding) {
					return nil
				}
				if _, duplicate := out.providers[spec]; duplicate {
					return nil
				}
				out.providers[spec] = serialCommandImport{p, f, spec, binding}
			}
		}
	}
	if !slices.Equal(scheduled, actual) {
		return nil
	}
	return out
}

func serialMapPhysicalFile(c *Compiler, p *Package, f *ast.File) string {
	t := c.fs.File(f.Package)
	if t == nil || !filepath.IsAbs(t.Name()) || !in(p.Dir, t.Name()) {
		return ""
	}
	return t.Name()
}

func serialMapGoBody(f *ast.File) bool {
	// No assembly, linkname, external function bodies or Go statements.
	// A normal synchronous defer or a Context read-only select doesn't
	// itself spawn a worker; their runtime behavior remains independently
	// checked by the actual startup/frontend owner.
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body == nil {
			return false
		}
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "//go:") &&
				!strings.HasPrefix(c.Text, "//go:build ") &&
				!strings.HasPrefix(c.Text, "//go:build\t") &&
				!strings.HasPrefix(c.Text, "//go:generate ") &&
				!strings.HasPrefix(c.Text, "//go:generate\t") {
				return false
			}
		}
	}
	for n := range ast.Preorder(f) {
		if _, birthsWorker := n.(*ast.GoStmt); birthsWorker {
			return false
		}
	}
	return true
}

func (r *serialCommandMapWindows) matchesStartup(c *Compiler, init *closedPackageInitPlan,
	providerReady func(*Package, *ast.File, *ast.ImportSpec, *types.PkgName) bool,
) bool {
	if r == nil || c == nil || r.c != c || r.init != init || r.command == nil ||
		c.selectedInitPackage(r.command.Type) != r.command ||
		c.closedPackageInit != nil && c.closedPackageInit != init || len(c.pkgs) != len(r.packages) {
		return false
	}
	for p, files := range r.packages {
		if c.selectedInitPackage(p.Type) != p || len(files) != len(p.Files) {
			return false
		}
		for _, f := range p.Files {
			if !files[f] {
				return false
			}
		}
	}
	for spec, claim := range r.providers {
		if providerReady == nil || !r.packages[claim.pkg][claim.file] || spec != claim.spec ||
			!slices.Contains(claim.file.Imports, spec) || checkedInitImport(claim.pkg, spec) != claim.binding ||
			!providerReady(claim.pkg, claim.file, spec, claim.binding) {
			return false
		}
	}
	return true
}

// This is the absence of a concurrent actor for this actual typed map
// during an already checked non-reentrant copy. The caller still proves
// that its own Len→fill region never writes or escapes the live map and
// binds exact ranges/coordinates. Earlier synchronous VM writes are not
// forbidden, and nested values are not made immutable.
func (r *serialCommandMapWindows) ownsWindow(p *Package, fn *types.Func, value *types.Var,
	first, last ast.Node,
) bool {
	if r == nil || p == nil || p.Info == nil || r.packages[p] == nil ||
		fn == nil || fn.Pkg() != p.Type || value == nil || value.Pkg() != p.Type ||
		value.Parent() == nil || value.Parent() == p.Type.Scope() ||
		first == nil || last == nil || first.End() > last.Pos() {
		return false
	}
	if _, ok := types.Unalias(value.Type()).Underlying().(*types.Map); !ok {
		return false
	}
	f := logicalDecl(p, fn)
	if f == nil || f.Body == nil {
		return false
	}
	hit := [2]bool{}
	for n := range ast.Preorder(f.Body) {
		switch n {
		case first:
			hit[0] = true
		case last:
			hit[1] = true
		}
	}
	if !hit[0] || !hit[1] {
		return false
	}
	readsSameMap := func(n ast.Node) bool {
		for child := range ast.Preorder(n) {
			if id, ok := child.(*ast.Ident); ok && p.Info.Uses[id] == value {
				return true
			}
		}
		return false
	}
	return readsSameMap(first) && readsSameMap(last)
}

func (r *serialCommandMapWindows) encoderSnapshotStable(p *Package, snapshot *closedEncoderMapSnapshot, value *types.Var) bool {
	if snapshot == nil || snapshot.makeCall == nil || len(snapshot.makeCall.Args) != 2 || snapshot.fill == nil {
		return false
	}
	return r.ownsWindow(p, snapshot.function, value, snapshot.makeCall.Args[1], snapshot.fill)
}
