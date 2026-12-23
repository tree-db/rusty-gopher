package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

var nativeModuleStatSourcePins = []struct {
	path string
	size int64
	sha string
}{
	{"src/os/stat_unix.go", 1244, "fa12fa05805074520f72342648764d156193805d6ddfa663af938145769a204a"},
	{"src/os/error.go", 4911, "f073f7fb0bad2cd69df450956b4a267b5ecfb519a9089d44fe6b6e2d6f766e18"},
	{"src/syscall/syscall_unix.go", 12673, "31fd5823803feb47f4ea0f13d3e0db5bd3cc6e37467bbebd8abbba8467cb20a7"},
}

//go:embed runtime/go_native_module_init_probe.rs
var nativeModuleInitProbeRust []byte

type nativeModuleInitEffects struct {
	c *Compiler
	source *nativeModuleInitSource
	path *preparedNativeModuleEffects
	used bool
}

func (c *Compiler) prepareNativeModuleInitEffects(source *nativeModuleInitSource, path *preparedNativeModuleEffects) *nativeModuleInitEffects {
	if c == nil || source == nil || source.path == nil || path == nil || path.path != source.path ||
		path.compiler != c || c.closedPackageInit != nil || !pinnedProcessReadFileSources(c.heapGoRoot) {
		return nil
	}
	for _, pin := range nativeModuleStatSourcePins {
		if !pinnedProcessStockSource(c.heapGoRoot, pin.path, pin.size, pin.sha) {
			return nil
		}
	}
	return &nativeModuleInitEffects{c: c, source: source, path: path}
}

type nativeModuleInitEffectsReady struct {
	source *nativeModuleInitEffects
	init *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
}

func (q *nativeModuleInitEffects) afterStartup(c *Compiler, start *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	a nativeModuleInitAuthorities,
) *nativeModuleInitEffectsReady {
	if !q.filesInstalled(c, start, io) || !q.source.ready(c, start, io, a) ||
		c.lexicalPaths.calls[q.source.base] != lexBase || c.lexicalPaths.calls[q.source.dir] != lexDir {
		return nil
	}
	return &nativeModuleInitEffectsReady{q, start, io}
}

// The actual CLI's ReadFile and Linux Stat/PathError capabilities are
// shared by initialization and explicit code-module loading. This lower
// gate is intentionally independent of the nominal query-error factory.
func (q *nativeModuleInitEffects) filesInstalled(c *Compiler, start *closedPackageInitPlan, io *preparedNativeCommandIOCommit) bool {
	if q == nil || c == nil || q.c != c || q.source == nil || !q.path.installed(c, start, io) ||
		io.prepare == nil || io.prepare.aux == nil || len(io.prepare.aux.read) == 0 || !c.usesErrorValues() {
		return false
	}
	for site, owner := range io.prepare.aux.read {
		if owner == nil || c.processInput.readFileText[site] != owner {
			return false
		}
	}
	return true
}

func (r *nativeModuleInitEffectsReady) matches(e Emitter, d *ast.FuncDecl) bool {
	return r != nil && r.source != nil && r.source.c == e.c && r.source.source.decl == d &&
		r.source.source.path.pkg == e.p && e.production() && e.genericName == "" &&
		r.source.path.installed(e.c, r.init, r.io)
}

// Replace only the entire certified Stat/IsNotExist/IsDir sequence, born
// from one real pathname and followed by one true module-content read.
// The checked source says no other observer can inspect the FileInfo.
func (r *nativeModuleInitEffectsReady) stat(e Emitter, d *ast.FuncDecl, s []ast.Stmt) string {
	if !r.matches(e, d) || len(s) != 3 {
		return ""
	}
	q := r.source.source
	if s[0] != q.statSet || s[1] != q.statGuard || s[2] != q.dirGuard {
		return ""
	}
	ret := nativeModuleInitReturn(e.p, q.statGuard.Body.List[1], true, q.status)
	fn, _ := e.p.Info.Defs[d.Name].(*types.Func)
	if ret == nil || fn == nil {
		return ""
	}
	want := fn.Type().(*types.Signature).Results().At(0).Type()
	path := e.eval(q.stat.Args[0], types.Typ[types.String])
	nilResult := e.eval(ret.Results[0], want)
	status := e.object(q.status, q.status.Name())
	r.source.used = true
	return "let mut " + status + ": crate::go_error::GoError = match crate::go_native_module_init_probe::directory(" +
		path + ") { Ok(true) => continue, Ok(false) => None, " +
		"Err(e) if crate::go_native_module_init_probe::missing_stat(&e) => continue, " +
		"Err(e) => return (" + nilResult + ", crate::go_error::new_os_path(e)), };\n"
}

// Only the checked two string-cast consumers may see this private value.
// ReadFile still performs its actual open, read/EOF and growth semantics,
// and a real read failure is returned before any Parse or append.
func (r *nativeModuleInitEffectsReady) read(e Emitter, d *ast.FuncDecl, s []ast.Stmt) string {
	if !r.matches(e, d) || len(s) != 2 {
		return ""
	}
	q := r.source.source
	if s[0] != q.readSet || s[1] != q.readGuard {
		return ""
	}
	data := nativeInputDef(e.p, q.readSet.Lhs[0])
	ret := nativeModuleInitReturn(e.p, q.readGuard.Body.List[0], true, q.status)
	fn, _ := e.p.Info.Defs[d.Name].(*types.Func)
	if data == nil || ret == nil || fn == nil {
		return ""
	}
	want := fn.Type().(*types.Signature).Results().At(0).Type()
	path := e.eval(q.read.Args[0], types.Typ[types.String])
	nilResult := e.eval(ret.Results[0], want)
	e.c.usesSlice, e.c.usesSlicesGrow = true, true
	return "let " + e.object(data, data.Name()) + " = match crate::go_live_input_file::read_text_after_proved_contents_use(" +
		path + ") { Ok(v) => v, Err(e) => return (" + nilResult + ", crate::go_error::new_os_path(e)), };\n" +
		e.object(q.status, q.status.Name()) + " = None;\n"
}

func (r *nativeModuleInitEffectsReady) text(e Emitter, d *ast.FuncDecl, n *ast.CallExpr) string {
	if !r.matches(e, d) || n == nil {
		return ""
	}
	q := r.source.source
	if n != q.readText[0] && n != q.readText[1] {
		return ""
	}
	data := nativeInputDef(e.p, q.readSet.Lhs[0])
	if data == nil {
		return ""
	}
	return e.object(data, data.Name()) + ".clone()"
}

func (r *nativeModuleInitEffectsReady) emitRuntime(c *Compiler, top *strings.Builder) {
	if r == nil || r.source == nil || !r.source.used || !r.source.path.installed(c, r.init, r.io) || top == nil {
		return
	}
	c.files["src/go_native_module_init_probe.rs"] = nativeModuleInitProbeRust
	top.WriteString("mod go_native_module_init_probe;\n")
}
