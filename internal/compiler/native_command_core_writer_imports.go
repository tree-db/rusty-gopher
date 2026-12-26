package compiler

import (
	"go/ast"
	"go/types"
)

// Actual Writer-capable import owners are prepared from the same native
// numeric command and its original Writer shape. This is a reservation
// for particular physical source bindings, not a Writer install. Its
// final receipt requires the real complete Writer against the same init.
type preparedNativeCommandCoreWriterImports struct {
	compiler *Compiler
	numbers  *preparedNativeCommandNumbers
	buffer   *nativeStartupBufferMarshal
	ioType   *nativeEncoderIOProspect
	builder *nativeStartupBuilderProspect
	format *nativeEncoderFallbackFmtProspect
	sort *nativeEncoderSortProspect
	fallbackRender *preparedClosedEncoderFallbackRender
}

func (c *Compiler) prepareNativeCommandCoreWriterImports(order []*Package, numbers *preparedNativeCommandNumbers) *preparedNativeCommandCoreWriterImports {
	if c == nil || numbers == nil || numbers.compiler != c || numbers.native == nil ||
		numbers.native.writerShape == nil || numbers.corePkg == nil || c.closedPackageInit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || c.heapGoRoot == "" ||
		c.pkgs["io"] != nil || !c.stockRegularReadIO {
		return nil
	}
	core, owners := numbers.corePkg, numbers.native.writerShape
	q := &preparedNativeCommandCoreWriterImports{compiler:c, numbers:numbers,
		buffer:c.prepareNativeStartupBufferMarshal(core, owners),
		ioType:c.prepareNativeEncoderIOProspect(core, owners),
		builder:c.prepareNativeStartupBuilderProspect(order, owners)}
	q.format = c.prepareNativeEncoderFallbackFmtProspect(order, owners)
	q.sort = c.prepareNativeEncoderSortProspect(q.format)
	if q.buffer == nil || q.ioType == nil || q.format == nil || q.sort == nil {
		return nil
	}
	seenCore := 0
	for _, p := range order {
		if p == core {
			seenCore++
		}
	}
	if seenCore != 1 || q.builder == nil {
		return nil
	}
	return q
}

func (q *preparedNativeCommandCoreWriterImports) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	if q == nil || q.compiler != c || c == nil || q.numbers == nil ||
		q.numbers.compiler != c || q.numbers.native == nil || p == nil || p.Info == nil || f == nil || im == nil {
		return false
	}
	if q.buffer.owns(c, p, f, im) || q.builder.owns(c, p, f, im) {
		return true
	}
	return q.ioType.owns(c, p, f, im) || q.ownsEncoderSynchronous(c, p, f, im)
}

type nativeCommandCoreWriterImportReady struct {
	source *preparedNativeCommandCoreWriterImports
	init *closedPackageInitPlan
	writer *closedEncoderWriterEmission
	builder *nativeStartupBuilderReady
}

// Link the buffer's actual read/decl lowering and the original Builder
// and embedded io.Writer binding to the complete final Writer. The
// caller must supply the real pending init after the checked scheduler;
// no prospective callback or imported type puts a panic edge in scope.
func (q *preparedNativeCommandCoreWriterImports) finish(c *Compiler, init *closedPackageInitPlan, w *closedEncoderWriterEmission) *nativeCommandCoreWriterImportReady {
	if q == nil || q.compiler != c || c == nil || init == nil || init.stockTestOnly ||
		q.numbers == nil || q.buffer == nil || q.ioType == nil || q.builder == nil ||
		q.format == nil || q.sort == nil || q.fallbackRender == nil || w == nil ||
		w.init != init || w.p != q.ioType.pkg || w.owners != q.ioType.owners ||
		w.panics == nil || !w.panics.complete() ||
		!q.owns(c, q.ioType.pkg, q.ioType.file, q.ioType.spec) ||
		!q.owns(c, q.buffer.p, q.buffer.file, q.buffer.spec) {
		return nil
	}
	if w.marshalBuffer == nil {
		w = q.buffer.withWriter(c, init, w)
	}
	if w == nil || w.marshalBuffer != q.buffer {
		return nil
	}
	if w.encoderIOBinding == nil {
		w = q.ioType.withWriter(c, init, w)
	}
	if w == nil || !q.ioType.matchesFinalWriter(c, init, w) || w.panics.fallbackRender != q.fallbackRender ||
		w.panics.mapRender == nil || w.panics.mapRender.source != q.sort {
		return nil
	}
	if w.encoderFmtBinding == nil {
		w = q.format.withWriter(c, init, w)
	}
	if w == nil || !q.format.matchesFinalWriter(c, init, w) {
		return nil
	}
	if w.encoderSortBinding == nil {
		w = q.sort.withWriter(c, init, w)
	}
	if w == nil || !q.sort.matchesFinalWriter(c, init, w) || !q.numbers.matchesFinalWriter(c, w) {
		return nil
	}
	builder := q.builder.withWriter(c, init, w)
	if builder == nil {
		return nil
	}
	return &nativeCommandCoreWriterImportReady{source:q, init:init, writer:w, builder:builder}
}

func (r *nativeCommandCoreWriterImportReady) ownsInstalled(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return r != nil && c != nil && r.source != nil && r.source.compiler == c &&
		c.nativeCommandCoreWriterImports == r && c.closedPackageInit == r.init &&
		c.closedEncoderWriterEmission == r.writer && r.writer != nil &&
		r.writer.marshalBuffer == r.source.buffer && r.writer.encoderIOBinding == r.source.ioType &&
		r.writer.encoderFmtBinding == r.source.format && r.writer.encoderSortBinding == r.source.sort &&
		r.builder.matchesInstalled(c) && (r.source.buffer.owns(c, p, f, im) ||
			r.source.ioType.owns(c, p, f, im) || r.builder.owns(c, p, f, im) ||
			r.source.format.owns(c, p, f, im) || r.source.sort.owns(c, p, f, im))
}

func (r *nativeCommandCoreWriterImportReady) matches(c *Compiler, q *preparedNativeCommandCoreWriterImports, init *closedPackageInitPlan) bool {
	return r != nil && q != nil && q.compiler == c && q.numbers != nil && r.source == q && init != nil &&
		r.init == init && r.writer != nil && r.writer.init == init && r.writer.marshalBuffer == q.buffer &&
		r.builder != nil && r.builder.c == c && r.builder.init == init && r.builder.writer == r.writer && r.builder.source == q.builder &&
		q.ioType.matchesFinalWriter(c, init, r.writer) && q.format.matchesFinalWriter(c, init, r.writer) &&
		q.sort.matchesFinalWriter(c, init, r.writer) && r.writer.panics.fallbackRender == q.fallbackRender &&
		q.numbers.matchesFinalWriter(c, r.writer)
}

// Attach only a new actual Writer import reservation to a real IO plan.
// Unlike the diagnostic caller this path cannot carry any of the
// corresponding prospect flags into final preparation.
func (q *preparedNativeCommandIO) withCoreWriterImports(c *Compiler, owners *preparedNativeCommandCoreWriterImports) *preparedNativeCommandIO {
	if q == nil || q.compiler != c || c == nil || owners == nil || owners.compiler != c ||
		owners.numbers == nil || owners.numbers.native == nil || q.aux == nil || q.files == nil ||
		q.decoder == nil || q.coreWriterImports != nil || q.bytesProspect != nil ||
		q.encoderIOProspect != nil || q.builderProspect != nil ||
		q.strconv != nil && q.strconv.pending != owners.numbers.native {
		return nil
	}
	out := *q
	out.coreWriterImports = owners
	return &out
}

// Core string JSON uses the actual same live logical decoder plan, not
// the distinct CLI source probe. Keep the existing D all-return,
// normalize and physical binding checks; the combined IO commit owns
// exactly the resulting copy from the same CLI holder.
func (q *preparedNativeCommandIO) withCoreStringJSON(c *Compiler, plan *nativeStringJSONPlan, data *ordinaryAnyPayloadInstall,
	normalizeReady func(*nativeStringJSONPlan) bool,
	errorReady func(*Package, *ast.ReturnStmt, types.Type) bool,
) *preparedNativeCommandIO {
	if q == nil || c == nil || q.compiler != c || q.decoder == nil || q.argv == nil ||
		q.decoder.argv != q.argv || q.decoder.files != q.files || q.coreJSONProspect != nil ||
		q.decoder.stringJSON != nil || c.closedPackageInit != nil {
		return nil
	}
	decoder := q.decoder.withNativeStringJSON(c, plan, data, normalizeReady, errorReady)
	if decoder == nil || decoder.files != q.files || decoder.argv != q.argv || decoder.stringJSON != plan {
		return nil
	}
	out := *q
	out.decoder = decoder
	return &out
}

// Retain the original binary dispatcher from the same checked numeric
// ownership graph. The physical strings binding is selected only by the
// existing exact Repeat/Split source checker, never by package spelling.
func (q *preparedNativeCommandIO) withBinaryOperatorStrings(c *Compiler, numbers *preparedNativeCommandNumbers) *preparedNativeCommandIO {
	if q == nil || c == nil || q.compiler != c || numbers == nil ||
		numbers.compiler != c || q.coreWriterImports == nil || q.coreWriterImports.numbers != numbers ||
		q.binaryStrings != nil || c.closedPackageInit != nil {
		return nil
	}
	binary := numbers.pendingCoreBinary()
	if binary == nil || binary.pkg != numbers.corePkg {
		return nil
	}
	p := binary.pkg
	var source *preparedBinaryOperatorStrings
	for i, file := range p.Files {
		for _, im := range file.Imports {
			b := checkedInitImport(p, im)
			if b == nil || b.Imported() == nil || b.Imported().Path() != "strings" {
				continue
			}
			if own := c.prepareBinaryOperatorStrings(p, file, i, im, binary); own != nil {
				if source != nil {
					return nil
				}
				source = own
			}
		}
	}
	if source == nil {
		return nil
	}
	out := *q
	out.binaryStrings = source
	return &out
}

// Prepare actual scalar fallback rows against the same original payload
// owner already checked by the numeric source. Complete dynamic closure,
// including recursive Array/Object producers, still belongs to E.
func (q *preparedNativeCommandCoreWriterImports) withFallbackRender(c *Compiler,
	render *preparedClosedEncoderFallbackRender,
) *preparedNativeCommandCoreWriterImports {
	if q == nil || c == nil || q.compiler != c || q.numbers == nil || q.format == nil ||
		render == nil || render.source != q.format || render.data == nil ||
		render.data != q.numbers.pendingPayload(q.numbers.corePkg) ||
		q.fallbackRender != nil || c.closedPackageInit != nil ||
		!render.ownsSynchronous(c, q.format.pkg, q.format.file, q.format.spec) {
		return nil
	}
	out := *q
	out.fallbackRender = render
	return &out
}

// Expose only the proven synchronous literal formatting and exact local
// sort callback; the live map stability and complete Writer are separate.
// The selected-command map window must not query the final Writer for
// these two source-level operations, or it would create a cycle.
func (q *preparedNativeCommandCoreWriterImports) ownsEncoderSynchronous(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && q.compiler == c && (q.fallbackRender.ownsSynchronous(c, p, f, im) ||
		q.sort.ownsSynchronous(c, p, f, im))
}

// All copies derive from the one original Preview edge ledger. Complete
// numeric and real formatter/map proofs can be joined here after the
// checked init, without treating the terminal Go panic ABI as implied.
func (q *preparedNativeCommandCoreWriterImports) pendingPanicDomain(c *Compiler, init *closedPackageInitPlan,
	serial *serialCommandMapWindows, synchronousProviders func(*Package, *ast.File, *ast.ImportSpec, *types.PkgName) bool,
) *closedEncoderGoPanicDomain {
	if q == nil || c == nil || q.compiler != c || q.numbers == nil || q.format == nil ||
		q.fallbackRender == nil || q.sort == nil || init == nil || init.stockTestOnly ||
		serial == nil || synchronousProviders == nil || c.closedPackageInit != nil {
		return nil
	}
	d := q.numbers.encoderDomainWithNumbers(q.format.domain)
	d = q.fallbackRender.withDomain(c, d)
	if d == nil {
		return nil
	}
	m := q.sort.prepareMapRender(c, init, serial, synchronousProviders)
	return m.withDomain(c, d)
}
