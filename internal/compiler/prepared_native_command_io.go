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
	coreWriterImports *preparedNativeCommandCoreWriterImports
	binaryStrings *preparedBinaryOperatorStrings
	cliBuffer *preparedNativeCommandCLIPrivateBuffer
	math *preparedNativeCommandMathImports
	strconvProspect *nativeStartupStrconvProspect
	bytesProspect   *nativeStartupBufferMarshal
	encoderFmtProspect *nativeEncoderFallbackFmtProspect
	encoderIOProspect  *nativeEncoderIOProspect
	encoderSortProspect *nativeEncoderSortProspect
	builderProspect     *nativeStartupBuilderProspect
	reflectProspect     *nativePathReflectProspect
	vmSortProspect      *nativeVMSortProspect
	vmImports *preparedNativeCommandVMImports
	retainedRegistry *nativeEagerRetainedRegistry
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

// Attach a complete peer math plan to the unchanged command ownership
// transaction. The early CPU origin and process must be the same proposal.
func (q *preparedNativeCommandIO) withPreparedMath(math *preparedNativeCommandMathImports) *preparedNativeCommandIO {
	if q == nil || q.compiler == nil || q.argv == nil || q.math != nil ||
		math == nil || math.compiler != q.compiler || math.eager == nil ||
		!math.eager.exp.compatible(q.compiler) || math.eager.exp.origin.argv != q.argv {
		return nil
	}
	next := *q
	next.math = math
	return &next
}

func (q *preparedNativeCommandIO) ownsImport(p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	if q == nil || p == nil || f == nil || spec == nil {
		return false
	}
	if q.math.ownsImport(q.compiler, p, f, spec) || q.aux.ownsImport(p, f, spec) || q.context.ownsImport(q.compiler, p, f, spec) || q.strconv.owns(q.compiler, p, f, spec) ||
		q.coreWriterImports.owns(q.compiler, p, f, spec) || q.binaryStrings.owns(q.compiler, p, f, spec) ||
		q.cliBuffer.owns(q.compiler, p, f, spec) || q.vmImports.owns(q.compiler, p, f, spec) ||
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
	coreWriter *nativeCommandCoreWriterImportReady
	binaryStrings *nativeBinaryOperatorStringsReady
	cliBuffer *nativeCommandCLIPrivateBufferReady
	mathExp *preparedNativeCommandExp
	mathCopysign *preparedNativeRetainedCopysignCommit
	mathSupplemental *emittedNativeCommandMathSupplemental
	vmHooks *nativeOriginalAppCoreHooks
}

// A caller that still lacks the exact retained values cannot close the IO
// plan just by providing a zero-arg function with the right signature.
func (c *Compiler) finishPreparedNativeCommandIO(q *preparedNativeCommandIO, init *closedPackageInitPlan,
	retained *ordinaryRetainedOptionGraph, math ...*preparedNativeCommandExp,
) *preparedNativeCommandIOCommit {
	return c.finishPreparedNativeCommandIOWithCoreWriter(q, init, retained, nil, math...)
}

func (c *Compiler) finishPreparedNativeCommandIOWithCoreWriter(q *preparedNativeCommandIO, init *closedPackageInitPlan,
	retained *ordinaryRetainedOptionGraph, writer *nativeCommandCoreWriterImportReady, math ...*preparedNativeCommandExp,
) *preparedNativeCommandIOCommit {
	if c == nil || q == nil || q.compiler != c || q.strconvProspect != nil || q.bytesProspect != nil ||
		q.encoderFmtProspect != nil || q.encoderIOProspect != nil || q.encoderSortProspect != nil || q.builderProspect != nil ||
		q.reflectProspect != nil || q.vmSortProspect != nil || q.coreJSONProspect != nil ||
		q.coreRegexpFmtProspect != nil || q.cliBuffer != nil && !q.cliBuffer.hasEncoderSources(c) ||
		q.coreWriterImports != nil && (c.closedPackageInit != nil || c.nativeCommandCoreWriterImports != nil ||
			!writer.matches(c, q.coreWriterImports, init)) ||
		q.coreWriterImports == nil && writer != nil ||
		q.vmImports != nil && !q.vmImports.matches(c,init,retained,writer) ||
		init == nil || init.stockTestOnly ||
		q.aux == nil || q.aux.observer == nil || retained == nil ||
		retained.env == nil || retained.env != q.aux.observer.option || retained.pkg != retained.env.pkg ||
		c.processInput != nil || c.borrowedProcessIO != nil || c.liveLogicalInput != nil ||
		c.nativeCommandContext != nil || q.context != nil && c.localContext != nil {
		return nil
	}
	var binaryStrings *nativeBinaryOperatorStringsReady
	if q.binaryStrings != nil {
		if q.coreWriterImports == nil || q.coreWriterImports.numbers == nil || writer == nil {
			return nil
		}
		binaryStrings = q.binaryStrings.withBinary(c, init, q.coreWriterImports.numbers.pendingCoreBinary())
		if binaryStrings == nil {
			return nil
		}
	}
	if !q.strconv.matchesRetainedFloat(c, init, retained) {
		return nil
	}
	if q.strconv != nil && q.strconv.retainedFloat != nil {
		conv := q.strconv.retainedFloat
		if q.coreWriterImports == nil || q.coreWriterImports.numbers == nil ||
			conv.native != q.coreWriterImports.numbers.native ||
			conv.payload != q.coreWriterImports.numbers.pendingPayload(conv.pkg) {
			return nil
		}
	}
	var process *preparedBorrowedProcessCommit
	var mathExp *preparedNativeCommandExp
	if q.math != nil {
		if len(math) != 1 || !q.matchesRetainedRegistry(c,init,retained) || !q.math.matchesStartup(c, init, math[0], retained) ||
			math[0].early.process == nil || math[0].early.process.argv != q.argv {
			return nil
		}
		mathExp, process = math[0], math[0].early.process
	} else {
		if len(math) != 0 {
			return nil
		}
		process = c.prepareBorrowedProcessCommit(q.argv, init)
	}
	decoder := c.finishPreparedLiveLogicalInput(q.decoder, init)
	if process == nil || !decoder.matchesStartup(c, init, q.files) {
		return nil
	}
	return &preparedNativeCommandIOCommit{prepare: q, init: init, process: process, decoder: decoder, retained: retained, coreWriter: writer, binaryStrings: binaryStrings, mathExp: mathExp}
}

// No source reads, rediscovery, or remaining fallible acceptance. Only the
// joint compiler transaction calls this after checking all providers against
// the same retained graph and initialization plan. That caller also installs
// the exact startup and checked E option graph in the final transaction.
func (c *Compiler) commitNativeCommandIO(r *preparedNativeCommandIOCommit) {
	q := r.prepare
	if q.vmImports != nil && !r.preparedVMImportsMatch(c,r.vmHooks) {
		fail(closedPackageInitFeature, "native VM imports lost the completed same-owner emission before commit")
	}
	// A composed private CLI Buffer may only enter this otherwise
	// no-fail section after its actual complete D Writer receipt.
	if q.cliBuffer != nil && (r.cliBuffer == nil || r.cliBuffer.source != q.cliBuffer || r.cliBuffer.io != r || !r.cliBuffer.samePreparedEncoders()) {
		fail(closedPackageInitFeature, "native CLI buffer lost its completed Writer before commit")
	}
	if q.math != nil && (!q.matchesRetainedRegistry(c,r.init,r.retained) || r.mathExp == nil || q.math.scalars == nil || !q.math.scalars.canInstall(c) ||
		r.mathCopysign == nil || r.mathCopysign.prepared != q.math.copysign ||
		r.mathCopysign.init != r.init || r.mathCopysign.options != r.retained) {
		fail(closedPackageInitFeature, "native command math lost its prepared scalar owners before commit")
	}
	input := r.process.argv.input
	input.commitNativeCLIProcessAux(q.aux)
	input.nativeFiles, input.discardCloses = q.files, q.close
	input.imports[q.files.binding.spec] = true
	c.commitBorrowedProcessCommand(r.process)
	c.commitLiveLogicalInput(r.decoder)
	c.nativeCommandContext = q.context
	c.nativeCommandCoreWriterImports = r.coreWriter
	c.nativeBinaryOperatorStrings = r.binaryStrings
	if r.cliBuffer != nil {
		c.commitPrivateByteBufferCollection(r.cliBuffer.source.collection)
	}
	c.nativeCLIPrivateBufferImports = r.cliBuffer
	if r.mathExp != nil {
		q.math.scalars.install(c)
		c.nativeCommandMathIO = r
	}
	if q.strconv != nil {
		c.nativeObservedAtoi = q.strconv.atoi
		if q.strconv.retainedFloat != nil {
			c.commitOrdinaryBigIntDecimalParse(q.strconv.retainedFloat.decimal)
		}
	}
}

// Exact first-slot CPU-mode emission, only after the real checked init
// and the same actual borrowed-process owner have been committed.
func (r *preparedNativeCommandIOCommit) mathStartupRust(c *Compiler) (*emittedNativeCommandExp, bool) {
	if r == nil || c == nil || r.prepare == nil || r.prepare.math == nil ||
		r.prepare.compiler != c || r.init != c.closedPackageInit ||
		r.mathExp == nil || r.mathExp.early == nil || r.mathExp.early.process != r.process ||
		!r.prepare.math.matchesStartup(c, r.init, r.mathExp, r.retained) {
		return nil, false
	}
	return r.mathExp.startupRust(c)
}

