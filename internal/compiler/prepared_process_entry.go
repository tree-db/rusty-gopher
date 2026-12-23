package compiler

import (
	"go/ast"
	"go/types"
	"slices"
)

// The native roles may be considered during closed startup planning only
// if they are used exclusively by the selected command's direct producer.
// Shape evidence here does not admit any import or emit any Rust.
type preparedProcessEntry struct {
	root, launcher      *Package
	rootFile, startFile *ast.File
	rootOS, startOS     *ast.ImportSpec
	rootPkg, startPkg   *types.PkgName
	producer            *types.Func
	call                *ast.Ident
}

func (e *preparedProcessEntry) exclusiveInvocation(c *Compiler) bool {
	if e == nil || c == nil || e.root == nil || e.launcher == nil ||
		c.pkgs[e.root.ImportPath] != e.root || c.pkgs[e.launcher.ImportPath] != e.launcher ||
		!slices.Contains(e.root.Files, e.rootFile) || !slices.Contains(e.launcher.Files, e.startFile) ||
		!slices.Contains(e.rootFile.Imports, e.rootOS) || !slices.Contains(e.startFile.Imports, e.startOS) ||
		testImportObject(e.root, e.rootOS) != e.rootPkg || testImportObject(e.launcher, e.startOS) != e.startPkg {
		return false
	}
	seen := false
	for _, p := range c.pkgs {
		if p == nil || p.Info == nil {
			return false
		}
		for use, object := range p.Info.Uses {
			if object != e.producer {
				continue
			}
			if use != e.call || p != e.root || seen {
				return false
			}
			seen = true
		}
	}
	return seen
}

func (c *Compiler) prepareProcessEntry(p *preparedBorrowedProcessArgv) *preparedProcessEntry {
	if c == nil || p == nil || p.compiler != c || p.terminal == nil || p.terminal.main == nil ||
		p.terminal.main.Body == nil || len(p.terminal.main.Body.List) != 1 || len(p.terminal.imports) != 1 ||
		p.owner == nil || p.owner.p == nil || p.proof == nil ||
		p.binding == nil || p.binding.binding == nil || p.binding.binding.binding == nil {
		return nil
	}
	e := &preparedProcessEntry{
		launcher: p.owner.p, startFile: p.file, startOS: p.binding.binding.spec, startPkg: p.binding.binding.binding,
	}
	for _, pkg := range c.pkgs {
		if pkg == nil || pkg.Name != "main" {
			continue
		}
		for _, file := range pkg.Files {
			for _, d := range file.Decls {
				if d == p.terminal.main {
					if e.root != nil {
						return nil
					}
					e.root, e.rootFile = pkg, file
				}
			}
		}
	}
	if e.root == nil || e.root.Info == nil {
		return nil
	}
	for _, spec := range e.rootFile.Imports {
		if p.terminal.imports[spec] {
			e.rootOS = spec
			e.rootPkg = testImportObject(e.root, spec)
			break
		}
	}
	if e.rootPkg == nil || e.rootPkg.Imported() == nil || e.rootPkg.Imported().Path() != "os" ||
		e.rootPkg.Imported() != e.startPkg.Imported() {
		return nil
	}
	stmt, _ := p.terminal.main.Body.List[0].(*ast.ExprStmt)
	if stmt == nil {
		return nil
	}
	exit, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	if exit == nil || len(exit.Args) != 1 || !terminalStockFunction(e.root, exit, "os", "Exit") {
		return nil
	}
	call, _ := ast.Unparen(exit.Args[0]).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	member, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if member == nil || e.root.Info.Selections[member] != nil {
		return nil
	}
	fn, _ := e.root.Info.Uses[member.Sel].(*types.Func)
	if fn == nil || !fn.Exported() || fn.Pkg() != e.launcher.Type || e.launcher.Type.Scope().Lookup(fn.Name()) != fn {
		return nil
	}
	f := p.proof.functions[fn]
	if f.owner != p.owner || f.decl == nil {
		return nil
	}
	for site := range p.binding.binding.sites {
		if p.owner.argvEnclosingFunction(site) != f.decl {
			return nil
		}
	}
	e.producer, e.call = fn, member.Sel
	if !e.exclusiveInvocation(c) {
		return nil
	}
	return e
}

// A pending proof only names two physical imports for the future explicit
// closed-startup coordinator. Other imports are still checked independently;
// the native runtime and F argument plan must subsequently install together.
func (c *Compiler) preparedProcessStartupImport(p *preparedBorrowedProcessArgv, pkg *Package,
	file *ast.File, spec *ast.ImportSpec) bool {
	if c == nil || p == nil || !p.pinned || p.compiler != c || p.entry == nil || p.profile != heapMode ||
		c.heapProfileName != p.profile || c.closedPackageInit != nil || c.processInput != nil || c.terminalExit != nil {
		return false
	}
	return p.entry.exactStartupSource(c, pkg, file, spec)
}

func (e *preparedProcessEntry) exactStartupSource(c *Compiler, pkg *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if e == nil || !(pkg == e.root && file == e.rootFile && spec == e.rootOS ||
		pkg == e.launcher && file == e.startFile && spec == e.startOS) {
		return false
	}
	return e.exclusiveInvocation(c)
}
