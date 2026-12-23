package compiler

import (
	"go/ast"
	"slices"
)

// This layer joins only the selected command/CLI's native process and I/O
// owners. The unchanged startup scheduler, numeric Writer, retained values,
// and all other library effects must still prepare their own exact roles.
type preparedNativeCommandIO struct {
	compiler        *Compiler
	argv            *preparedBorrowedProcessArgv
	aux             *preparedNativeCLIProcessAux
	files           *preparedNativeCommandFiles
	close           *preparedNativeCommandCloses
	decoder         *liveLogicalInputRuntime
	context         *nativeCommandContextPlan
	strconv         *preparedNativeStartupStrconv
	strconvProspect *nativeStartupStrconvProspect
	bytesProspect   *nativeStartupBufferMarshal
	encoderFmtProspect *nativeEncoderFallbackFmtProspect
	encoderIOProspect  *nativeEncoderIOProspect
	encoderSortProspect *nativeEncoderSortProspect
	builderProspect     *nativeStartupBuilderProspect
	reflectProspect     *nativePathReflectProspect
	vmSortProspect      *nativeVMSortProspect
	coreJSONProspect    *nativeCoreJSONProspect
	coreRegexpFmtProspect *nativeCoreRegexpFmtProspect
}

func (c *Compiler) prepareNativeCommandIO(argv *preparedBorrowedProcessArgv,
	env *ordinaryRetainedEnvOption, context *nativeCommandContextPlan, numbers *preparedNativeStartupStrconv,
	tokenDataReady func(*logicalDecoderTokenTicket, []*ast.CallExpr, []*ast.CallExpr) bool,
) *preparedNativeCommandIO {
	if c == nil || argv == nil || argv.entry == nil || argv.compiler != c || tokenDataReady == nil {
		return nil
	}
	if context != nil && (context.compiler != c || context.goRoot != c.heapGoRoot || c.localContext != nil) {
		return nil
	}
	if numbers != nil && (numbers.compiler != c || numbers.goRoot != c.heapGoRoot) {
		return nil
	}
	aux := c.prepareNativeCLIProcessAux(argv, env)
	if aux == nil {
		return nil
	}
	files := prepareNativeCommandFiles(argv.entry.launcher, argv)
	close := prepareNativeCommandDiscardCloses(files)
	if close == nil || files.binding.spec == aux.binding.spec {
		return nil
	}
	decoder := c.prepareLiveLogicalInputBeforeStartup(files.pkg, files, tokenDataReady)
	if decoder == nil {
		return nil
	}
	return &preparedNativeCommandIO{compiler: c, argv: argv, aux: aux, files: files, close: close, decoder: decoder, context: context, strconv: numbers}
}

func (q *preparedNativeCommandIO) ownsImport(p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	if q == nil || p == nil || f == nil || spec == nil {
		return false
	}
	if q.aux.ownsImport(p, f, spec) || q.context.ownsImport(q.compiler, p, f, spec) || q.strconv.owns(q.compiler, p, f, spec) ||
		q.strconvProspect.owns(q.compiler, p, f, spec) || q.bytesProspect.owns(q.compiler, p, f, spec) ||
		q.encoderFmtProspect.owns(q.compiler, p, f, spec) || q.encoderIOProspect.owns(q.compiler, p, f, spec) ||
		q.encoderSortProspect.owns(q.compiler, p, f, spec) || q.builderProspect.owns(q.compiler, p, f, spec) ||
		q.reflectProspect.owns(q.compiler, p, f, spec) || q.vmSortProspect.owns(q.compiler, p, f, spec) ||
		q.coreJSONProspect.owns(q.compiler, p, f, spec) || q.coreRegexpFmtProspect.owns(q.compiler, p, f, spec) ||
		q.decoder.ownsJSONBinding(p, f, spec) || q.decoder.ownsRawBufioBinding(p, f, spec) {
		return true
	}
	return q.files != nil && q.files.pkg == p && q.files.binding != nil && q.files.binding.spec == spec &&
		slices.Contains(p.Files, f) && slices.Contains(f.Imports, spec) &&
		testImportObject(p, spec) == q.files.binding.binding
}

type preparedNativeCommandIOCommit struct {
	prepare  *preparedNativeCommandIO
	init     *closedPackageInitPlan
	process  *preparedBorrowedProcessCommit
	decoder  *liveLogicalInputRuntime
	retained *ordinaryRetainedOptionGraph
}

// A caller that still lacks the exact retained values cannot close the IO
// plan just by providing a zero-arg function with the right signature.
func (c *Compiler) finishPreparedNativeCommandIO(q *preparedNativeCommandIO, init *closedPackageInitPlan,
	retained *ordinaryRetainedOptionGraph,
) *preparedNativeCommandIOCommit {
	if c == nil || q == nil || q.compiler != c || q.strconvProspect != nil || q.bytesProspect != nil ||
		q.encoderFmtProspect != nil || q.encoderIOProspect != nil || q.encoderSortProspect != nil || q.builderProspect != nil ||
		q.reflectProspect != nil || q.vmSortProspect != nil || q.coreJSONProspect != nil ||
		q.coreRegexpFmtProspect != nil ||
		init == nil || init.stockTestOnly ||
		q.aux == nil || q.aux.observer == nil || retained == nil ||
		retained.env == nil || retained.env != q.aux.observer.option || retained.pkg != retained.env.pkg ||
		c.processInput != nil || c.borrowedProcessIO != nil || c.liveLogicalInput != nil ||
		c.nativeCommandContext != nil || q.context != nil && c.localContext != nil {
		return nil
	}
	process := c.prepareBorrowedProcessCommit(q.argv, init)
	decoder := c.finishPreparedLiveLogicalInput(q.decoder, init)
	if process == nil || !decoder.matchesStartup(c, init, q.files) {
		return nil
	}
	return &preparedNativeCommandIOCommit{prepare: q, init: init, process: process, decoder: decoder, retained: retained}
}

// No source reads, rediscovery, or remaining fallible acceptance. Only the
// joint compiler transaction calls this after checking all providers against
// the same retained graph and initialization plan. That caller also installs
// the exact startup and checked E option graph in the final transaction.
func (c *Compiler) commitNativeCommandIO(r *preparedNativeCommandIOCommit) {
	q := r.prepare
	input := r.process.argv.input
	input.commitNativeCLIProcessAux(q.aux)
	input.nativeFiles, input.discardCloses = q.files, q.close
	input.imports[q.files.binding.spec] = true
	c.commitBorrowedProcessCommand(r.process)
	c.commitLiveLogicalInput(r.decoder)
	c.nativeCommandContext = q.context
	if q.strconv != nil {
		c.nativeObservedAtoi = q.strconv.atoi
	}
}
