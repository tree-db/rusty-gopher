package compiler

import "go/ast"

// The exact physical VM reflect and sort imports are separate from the
// core and CLI Encoder operations, but share the selected program's one
// actual serial map-window receipt and one retained live Cell owner.
// No diagnostic prospect can become a final import by itself.
type preparedNativeCommandVMImports struct {
	compiler *Compiler
	init *closedPackageInitPlan
	path *nativeVMPathIdentityReady
	sort *nativeVMFrameSortReady
}

func (q *preparedNativeCommandIO) withPreparedVMImports(c *Compiler,
	path *nativeVMPathIdentityReady, sort *nativeVMFrameSortReady,
) *preparedNativeCommandIO {
	if q == nil || c == nil || q.compiler != c || c.closedPackageInit != nil ||
		q.vmImports != nil || path == nil || path.source == nil || path.source.reflect == nil ||
		sort == nil || sort.source == nil || sort.source.frames == nil ||
		sort.source.frames.sort == nil || q.math == nil || q.math.copysign == nil ||
		q.coreWriterImports == nil || q.coreWriterImports.numbers == nil {
		return nil
	}
	a, b := path.source, sort.source
	if a.c != c || b.c != c || a.init == nil || a.init.stockTestOnly || a.init != b.init ||
		a.values == nil || a.values != b.values || a.values != q.math.copysign.values ||
		a.path == nil || a.path != b.path || a.reflect.pkg != b.frames.sort.pkg ||
		a.reflect.pkg != q.coreWriterImports.numbers.corePkg ||
		sort.serial == nil || sort.serial.c != c || sort.serial.init != a.init ||
		q.reflectProspect != nil && q.reflectProspect != a.reflect ||
		q.vmSortProspect != nil && q.vmSortProspect != b.frames.sort ||
		!path.owns(c, a.reflect.pkg, a.reflect.file, a.reflect.spec) ||
		!sort.owns(c, b.frames.sort.pkg, b.frames.sort.file, b.frames.sort.spec) {
		return nil
	}
	out := *q
	out.reflectProspect, out.vmSortProspect = nil, nil
	out.vmImports = &preparedNativeCommandVMImports{compiler:c, init:a.init, path:path, sort:sort}
	return &out
}

func (q *preparedNativeCommandVMImports) owns(c *Compiler, p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && c != nil && q.compiler == c && q.init != nil &&
		q.path != nil && q.path.source != nil && q.path.source.init == q.init &&
		q.sort != nil && q.sort.source != nil && q.sort.source.init == q.init &&
		(q.path.owns(c,p,f,spec) || q.sort.owns(c,p,f,spec))
}

// Complete the pending IO reservation against the actual Writer/retained
// graph. The same serial proof must cover the live VM map and both
// encoders; an independently prepared equal-looking receipt cannot join.
func (q *preparedNativeCommandVMImports) matches(c *Compiler, init *closedPackageInitPlan,
	retained *ordinaryRetainedOptionGraph, writer *nativeCommandCoreWriterImportReady,
) bool {
	if q == nil || c == nil || q.compiler != c || q.init == nil || q.init != init ||
		q.path == nil || q.path.source == nil || q.path.source.reflect == nil ||
		q.sort == nil || q.sort.source == nil || q.sort.source.frames == nil ||
		q.sort.source.frames.sort == nil || q.sort.serial == nil ||
		q.sort.serial.c != c || q.sort.serial.init != init ||
		retained == nil || retained.pkg == nil || q.path.source.reflect.pkg != retained.pkg ||
		writer == nil || writer.writer == nil || writer.writer.panics == nil ||
		writer.writer.panics.mapRender == nil || writer.writer.panics.mapRender.serial != q.sort.serial {
		return false
	}
	a,b := q.path.source,q.sort.source
	return a.values != nil && a.values == b.values && a.path != nil && a.path == b.path &&
		a.reflect.pkg == b.frames.sort.pkg &&
		q.path.owns(c,a.reflect.pkg,a.reflect.file,a.reflect.spec) &&
		q.sort.owns(c,b.frames.sort.pkg,b.frames.sort.file,b.frames.sort.spec)
}

// The E aggregate owns this exact pending IO pointer. It may be built
// after the IO reservation, but cannot be replaced after the final
// private VM/CLI writer preparation. There is no compiler mutation here.
func (r *preparedNativeCommandIOCommit) finishVMImports(c *Compiler, hooks *nativeOriginalAppCoreHooks) bool {
	if r == nil || c == nil || c.closedPackageInit != nil || c.nativeOriginalAppCore != nil ||
		r.prepare == nil || r.prepare.compiler != c || r.prepare.vmImports == nil ||
		r.vmHooks != nil || hooks == nil || hooks.io != r ||
		!r.preparedVMImportsMatch(c,hooks) {
		return false
	}
	r.vmHooks = hooks
	return true
}

func (r *preparedNativeCommandIOCommit) preparedVMImportsMatch(c *Compiler, hooks *nativeOriginalAppCoreHooks) bool {
	if r == nil || c == nil || r.prepare == nil || r.prepare.compiler != c ||
		r.prepare.vmImports == nil || hooks == nil || hooks.io != r {
		return false
	}
	q := r.prepare.vmImports
	if !q.matches(c,r.init,r.retained,r.coreWriter) ||
		r.prepare.math == nil || r.prepare.math.copysign == nil ||
		r.prepare.math.copysign.values != q.path.source.values ||
		!hooks.ownsPreparedVMImports(c,r.init,q.path,q.sort) {
		return false
	}
	return r.cliBuffer != nil && r.cliBuffer.source == r.prepare.cliBuffer && r.cliBuffer.io == r &&
		r.cliBuffer.writers != nil && r.cliBuffer.writers.mapSnapshot != nil &&
		r.cliBuffer.writers.mapSnapshot.serial == q.sort.serial
}

// The actual renderer is installed only by the complete command
// transaction. Do not use a prepared import in production emission.
func (r *preparedNativeCommandIOCommit) ownsInstalledVMImport(c *Compiler,p *Package,f *ast.File,spec *ast.ImportSpec) bool {
	if r == nil || c == nil || c.nativeCommandMathIO != r || r.init != c.closedPackageInit ||
		r.vmHooks == nil || !r.preparedVMImportsMatch(c,r.vmHooks) {
		return false
	}
	q := r.prepare.vmImports
	return c.nativeOriginalAppCore.ownsInstalledVMImports(c,r.init,q.path,q.sort,r.vmHooks) &&
		q.owns(c,p,f,spec)
}
