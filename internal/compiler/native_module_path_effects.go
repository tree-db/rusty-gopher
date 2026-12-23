package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeModuleEffectPair struct {
	next *ast.IfStmt
	call *ast.CallExpr
	value *types.Var
	declare bool
	op string
}

type preparedNativeModuleEffects struct {
	compiler *Compiler
	path *nativeModulePathSource
	io *preparedNativeCommandIO
	pairs map[*ast.AssignStmt]nativeModuleEffectPair
	used bool
}

var nativeModuleEffectPins = []struct {
	path string
	bytes int64
	sha string
}{
	{"src/os/file.go", 30167, "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"},
	{"src/os/executable_procfs.go", 658, "61240d3520f1294d95bf0de8e8a324367cd66b06727b319ecb55e2b3046e5e46"},
	{"src/os/executable.go", 776, "28709f736a30c43977d06a799ce86baa3dee133d11ab7583d53b07de38d41bcd"},
	{"src/path/filepath/symlink.go", 3356, "d4e5ae166c208c8d0fbbed9aa907208f7cc541100b8e04029a38f16f1b5da1b5"},
	{"src/path/filepath/symlink_unix.go", 287, "9c8178a2b185bc24de24ebab3de927f3ab7a29b971f91c269817026f5aab091a"},
	{"src/path/filepath/path_unix.go", 970, "d92b04d88e202d2916f803ceb3c8806475b510907a142571f4e9ba70b52c1c1d"},
	{"src/internal/filepathlite/path_unix.go", 935, "91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af"},
	{"LICENSE", 1453, "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"},
	{"src/os/stat_unix.go", 1244, "fa12fa05805074520f72342648764d156193805d6ddfa663af938145769a204a"},
	{"src/os/file_unix.go", 14265, "877dd004355c475e8805b5700061604558422da057037556e0cf6edeb36ab7ec"},
	{"src/internal/stringslite/strings.go", 3001, "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
	{"src/syscall/env_unix.go", 2618, "7a75aaf2e881a7d48cdb449c5854925dd81dabe45cee6c54e508727b85c7dab2"},
}

//go:embed runtime/go_native_module_path_effects.rs
var nativeModulePathEffectRust []byte

//go:embed runtime/go_native_module_path_effects_go_license.txt
var nativeModulePathEffectGoLicense []byte

func (c *Compiler) prepareNativeModuleEffects(path *nativeModulePathSource, io *preparedNativeCommandIO) *preparedNativeModuleEffects {
	if c == nil || path == nil || path.pkg == nil || path.resolver == nil || path.resolver.Body == nil ||
		io == nil || io.compiler != c || io.argv == nil || io.argv.compiler != c || !io.argv.pinned ||
		io.argv.entry == nil || !io.argv.entry.exclusiveInvocation(c) ||
		c.pkgs[path.pkg.ImportPath] != path.pkg || c.closedPackageInit != nil ||
		c.heapProfileName != heapMode || c.stdlibCallAudit != nil || c.rustLayout != nil {
		return nil
	}
	for _, pin := range nativeModuleEffectPins {
		if !pinnedProcessStockSource(c.heapGoRoot, pin.path, pin.bytes, pin.sha) {
			return nil
		}
	}
	q := &preparedNativeModuleEffects{compiler: c, path: path, io: io,
		pairs: map[*ast.AssignStmt]nativeModuleEffectPair{}}
	parents := parentNodes(path.resolver.Body)
	for _, row := range []struct {
		call *ast.CallExpr
		op string
	}{
		{path.home, "home"}, {path.executable, "executable"}, {path.symlinks, "eval_symlinks"},
	} {
		assign, _ := parents[row.call].(*ast.AssignStmt)
		body, _ := parents[assign].(*ast.CaseClause)
		if assign == nil || body == nil || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 ||
			ast.Unparen(assign.Rhs[0]) != row.call || path.fn[row.call] == nil {
			return nil
		}
		idx := -1
		for i, x := range body.Body {
			if x == assign {
				idx = i
				break
			}
		}
		if idx < 0 || idx+1 >= len(body.Body) {
			return nil
		}
		next, _ := body.Body[idx+1].(*ast.IfStmt)
		var v, errVar *types.Var
		decl := assign.Tok == token.DEFINE
		if decl {
			v, errVar = nativeInputDef(path.pkg, assign.Lhs[0]), nativeInputDef(path.pkg, assign.Lhs[1])
		} else if assign.Tok == token.ASSIGN {
			v, errVar = nativeInputUse(path.pkg, assign.Lhs[0]), nativeInputUse(path.pkg, assign.Lhs[1])
		}
		if v == nil || errVar == nil || !nativeModulePathAnyString(v.Type()) || !nativeCLIProcessError(errVar.Type()) ||
			next == nil || !nativeModulePathGuard(path.pkg, next, errVar) {
			return nil
		}
		q.pairs[assign] = nativeModuleEffectPair{next, row.call, v, decl, row.op}
	}
	if len(q.pairs) != 3 {
		return nil
	}
	return q
}

func (q *preparedNativeModuleEffects) installed(c *Compiler, start *closedPackageInitPlan, io *preparedNativeCommandIOCommit) bool {
	if q == nil || c == nil || c != q.compiler || q.path == nil || start == nil ||
		start.stockTestOnly || c.closedPackageInit != start || io == nil || io.init != start ||
		io.prepare != q.io || io.process == nil || io.process.argv == nil || io.process.io == nil ||
		c.borrowedProcessIO != io.process.io || c.processInput == nil || c.processInput != io.process.argv.input ||
		c.lexicalPaths == nil || c.lexicalPaths.calls[q.path.joinOrigin] != lexJoin {
		return false
	}
	return true
}

func (q *preparedNativeModuleEffects) owns(c *Compiler, p *Package, n *ast.CallExpr, f *types.Func,
	start *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
) bool {
	if !q.installed(c, start, io) || q.path.pkg != p || q.path.fn[n] != f || f == nil {
		return false
	}
	return n == q.path.home || n == q.path.executable || n == q.path.symlinks
}

// The two statements belong together: omit the original error slot only
// when its sole observations in the exact resolver are the collocated
// nil check and early return of the empty string.
func (q *preparedNativeModuleEffects) render(e Emitter, d *ast.FuncDecl, stmt *ast.AssignStmt, following ast.Stmt,
	start *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
) string {
	if !q.installed(e.c, start, io) || e.p != q.path.pkg || d != q.path.resolver ||
		!e.production() || e.genericName != "" {
		return ""
	}
	row, ok := q.pairs[stmt]
	if !ok || row.next != following {
		return ""
	}
	target := e.object(row.value, row.value.Name())
	prefix := ""
	if row.declare {
		prefix = "let "
		if row.op == "executable" {
			prefix = "let mut "
		}
	}
	args := ""
	if row.op == "eval_symlinks" {
		args = e.eval(row.call.Args[0], types.Typ[types.String])
	}
	q.used = true
	e.c.lexicalPaths.used[lexJoin] = true
	return prefix + target + " = match crate::go_native_module_path_effects::" + row.op + "(" + args +
		") { Some(v) => v, None => return crate::go_string::Str::default() };\n"
}

// Same artifact/notice location for every reached resolver; no unconditional
// package import or fallback on the default compiler path.
func (q *preparedNativeModuleEffects) emitRuntime(c *Compiler, start *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, top *strings.Builder,
) {
	if !q.installed(c, start, io) || !q.used || top == nil {
		return
	}
	c.files["src/go_native_module_path_effects.rs"] = nativeModulePathEffectRust
	c.files["GO-MODULE-PATH-LICENSE.txt"] = nativeModulePathEffectGoLicense
	top.WriteString("mod go_native_module_path_effects;\n")
}
