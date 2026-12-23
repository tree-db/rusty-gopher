package compiler

import (
	"go/ast"
	"go/types"
)

// Keep the private CLI Buffer and its ordinary collection independent
// from the core Encoder's local Buffer. The pre-init physical import
// receipt is consumed only by a fully prepared same-process CLI Writer.
type preparedNativeCommandCLIPrivateBuffer struct {
	compiler *Compiler
	pkg *Package
	collection *preparedPrivateByteBufferCollection
	buffer *preparedPrivateBufferBinding
	drain *preparedNativeCLIBufferDrain
	mapSource *nativeCLIEncoderMapSource
	fallback *nativeCLIEncoderFallbackSource
	indent *nativeCLIIndentWindow
}

func (q *preparedNativeCommandIO) withCLIPrivateBuffer(c *Compiler) *preparedNativeCommandIO {
	if q == nil || c == nil || q.compiler != c || c.closedPackageInit != nil ||
		q.aux == nil || q.aux.pkg == nil || q.argv == nil || q.argv.entry == nil ||
		q.argv.entry.launcher != q.aux.pkg || q.cliBuffer != nil {
		return nil
	}
	p := q.aux.pkg
	collection := c.preparePrivateByteBufferCollection()
	if collection == nil || collection.c != c || p.Type == nil || c.pkgs[p.ImportPath] != p {
		return nil
	}
	var buffer *preparedPrivateBufferBinding
	for _, name := range p.Type.Scope().Names() {
		obj, _ := p.Type.Scope().Lookup(name).(*types.TypeName)
		if obj == nil || obj.IsAlias() {
			continue
		}
		owner, _ := obj.Type().(*types.Named)
		if owner == nil || owner.Obj() != obj || owner.TypeParams().Len() != 0 {
			continue
		}
		st, _ := owner.Underlying().(*types.Struct)
		if st == nil {
			continue
		}
		for i := range st.NumFields() {
			field := st.Field(i)
			if collection.fields[field] == nil {
				continue
			}
			candidate := c.preparePrivateBufferBinding(p, owner, field)
			if candidate == nil || buffer != nil || !candidate.matchesPreparedCollection(c, p, collection) {
				return nil
			}
			buffer = candidate
		}
	}
	if buffer == nil {
		return nil
	}
	out := *q
	out.cliBuffer = &preparedNativeCommandCLIPrivateBuffer{compiler:c, pkg:p, collection:collection, buffer:buffer}
	return &out
}

// Keep both physical CLI encoder imports tied to the exact Buffer plan
// that will later supply the full same-origin Writer renderer.
func (q *preparedNativeCommandIO) withCLIEncoderImports(c *Compiler, drain *preparedNativeCLIBufferDrain) *preparedNativeCommandIO {
	if q == nil || c == nil || q.compiler != c || c.closedPackageInit != nil ||
		q.cliBuffer == nil || drain == nil || q.cliBuffer.buffer == nil ||
		q.cliBuffer.drain != nil || drain.p != q.cliBuffer.pkg ||
		drain.buffer != q.cliBuffer.buffer.field || drain.bufferPlan != q.cliBuffer.buffer.plan {
		return nil
	}
	m := c.prepareNativeCLIEncoderMapSource(drain)
	f := c.prepareNativeCLIEncoderFallbackSource(drain)
	i := prepareNativeCLIIndentWindow(drain)
	if m == nil || f == nil || i == nil {
		return nil
	}
	b := *q.cliBuffer
	b.drain, b.mapSource, b.fallback, b.indent = drain, m, f, i
	if !b.hasEncoderSources(c) {
		return nil
	}
	out := *q
	out.cliBuffer = &b
	return &out
}

func (q *preparedNativeCommandCLIPrivateBuffer) hasEncoderSources(c *Compiler) bool {
	return q != nil && c != nil && q.compiler == c && q.pkg != nil && q.buffer != nil &&
		q.drain != nil && q.drain.p == q.pkg && q.drain.buffer == q.buffer.field &&
		q.drain.bufferPlan == q.buffer.plan && q.mapSource != nil && q.fallback != nil &&
		q.indent != nil && q.indent.drain == q.drain && q.indent.pkg == q.pkg &&
		q.mapSource.drain == q.drain && q.fallback.drain == q.drain &&
		q.mapSource.owns(c, q.pkg, q.mapSource.file, q.mapSource.spec) &&
		q.fallback.owns(c, q.pkg, q.fallback.file, q.fallback.spec)
}

func (q *preparedNativeCommandCLIPrivateBuffer) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q.hasEncoderSources(c) && q.pkg == p &&
		(q.buffer.ownsImport(c, p, f, im) || q.mapSource.owns(c, p, f, im) || q.fallback.owns(c, p, f, im))
}

// The serial source proof may consume only the exact stock map sort or
// the already completed CLI formatter text rows. It cannot recursively
// assume the final Writer or substitute a different pending payload.
func (q *preparedNativeCommandCLIPrivateBuffer) ownsSynchronous(c *Compiler, p *Package, f *ast.File,
	im *ast.ImportSpec, data *ordinaryAnyPayloadInstall, text *preparedNativeCLIEncoderFallbackText,
) bool {
	if !q.hasEncoderSources(c) || q.pkg != p {
		return false
	}
	return q.mapSource.ownsSynchronous(c, p, f, im) ||
		text != nil && text.source == q.fallback && data != nil && text.data == data &&
			text.ownsSynchronous(c, p, f, im)
}

type nativeCommandCLIPrivateBufferReady struct {
	source *preparedNativeCommandCLIPrivateBuffer
	io *preparedNativeCommandIOCommit
	writers *preparedNativeCLIMarshalWriterBodies
}

// Consume the actual final D body/Writer roster against the same pending
// IO pointer. D prepares its origin from that IO pointer, so do not copy
// or rederive the commit token before binding all its receiving bodies.
// This mutation is only a private pending receipt, not compiler state.
func (r *preparedNativeCommandIOCommit) finishCLIPrivateBuffer(c *Compiler, writers *preparedNativeCLIMarshalWriterBodies) bool {
	if r == nil || c == nil || r.prepare == nil || r.prepare.compiler != c ||
		r.prepare.cliBuffer == nil || r.cliBuffer != nil || r.init == nil ||
		c.closedPackageInit != nil || writers == nil || writers.origin == nil {
		return false
	}
	ready := &nativeCommandCLIPrivateBufferReady{source:r.prepare.cliBuffer, io:r, writers:writers}
	if !ready.matchesPrepared(c) {
		return false
	}
	r.cliBuffer = ready
	return true
}

// No final Writer source is guessed from map/header/formatter metadata.
// Only the actual same pending E payload and D terminal/render tickets
// may close these exact physical imports.
func (q *nativeCommandCLIPrivateBufferReady) matchesPrepared(c *Compiler) bool {
	if q == nil || q.io == nil || q.source == nil || q.writers == nil ||
		q.writers.origin == nil || q.io.prepare == nil || q.io.prepare.cliBuffer != q.source ||
		q.io.prepare.coreWriterImports == nil || q.io.prepare.coreWriterImports.numbers == nil ||
		!q.source.hasEncoderSources(c) {
		return false
	}
	r, src, w := q.io, q.source, q.writers
	origin := w.origin
	data := r.prepare.coreWriterImports.numbers.pendingPayload(src.pkg)
	return data != nil && origin.io == r && origin.pending == src.collection && origin.buffer == src.buffer &&
		origin.source != nil && origin.source.drain == src.drain &&
		w.mapSnapshot != nil && w.mapSnapshot.source == src.mapSource && w.mapSnapshot.data == data &&
		w.fallback != nil && w.fallback.text != nil && w.fallback.text.source == src.fallback &&
		w.fallback.text.data == data &&
		w.mapSnapshot.matches(c, r.init, origin) && w.fallback.matches(c, r.init, origin) &&
		src.indent.ready(c, r.init, origin) &&
		w.matchesPrepared(c, r.init, src.pkg) &&
		src.buffer.matchesPreparedCollection(c, src.pkg, src.collection) &&
		(len(c.privateByteBufferFields) == 0 || src.collection.sameFactsInstalled(c))
}

// This only checks immutable prepared receipt identities at the start of
// the joint commit. The fallible readiness work was completed before it.
func (q *nativeCommandCLIPrivateBufferReady) samePreparedEncoders() bool {
	return q != nil && q.source != nil && q.writers != nil &&
		q.source.indent != nil && q.source.indent.drain == q.source.drain &&
		q.writers.origin != nil && q.writers.origin.io == q.io &&
		q.writers.mapSnapshot != nil && q.writers.mapSnapshot.source == q.source.mapSource &&
		q.writers.mapSnapshot.origin == q.writers.origin &&
		q.writers.fallback != nil && q.writers.fallback.text != nil &&
		q.writers.fallback.text.source == q.source.fallback && q.writers.fallback.origin == q.writers.origin
}

// No prepared bytes import can enter the emission scan just because its
// private fields were classified. Keep the actual installed Writer, IO,
// Buffer collection and exact physical binding together.
func (q *nativeCommandCLIPrivateBufferReady) ownsInstalled(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c != nil && q.source != nil && q.source.compiler == c &&
		c.nativeCLIPrivateBufferImports == q && q.io != nil && c.closedPackageInit == q.io.init &&
		c.liveLogicalInput == q.io.decoder && q.writers != nil &&
		q.writers.matches(c, q.io.init, p) && q.samePreparedEncoders() &&
		q.writers.mapSnapshot.matches(c, q.io.init, q.writers.origin) &&
		q.writers.fallback.matches(c, q.io.init, q.writers.origin) && q.source.owns(c, p, f, im)
}
