package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"os"
	"path/filepath"
)

// The exact typed snapshot and sort callback already supply their actual
// make/index/sort renderer. A separate selected-command synchronous
// provider proof must establish the live map window before either the
// allocation or any of its three bounded indices is confirmed.
type preparedClosedEncoderMapRender struct {
	source *nativeEncoderSortProspect
	serial *serialCommandMapWindows
	init *closedPackageInitPlan
	stableMap *types.Var
	providerReady func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName) bool
}

func (q *nativeEncoderSortProspect) snapshotSourcesReady(c *Compiler) bool {
	return q!=nil && q.owns(c,q.pkg,q.file,q.spec) && nativeEncoderSnapshotSourcesReady(c,q.pkg,q.snapshot)
}

func nativeEncoderSnapshotSourcesReady(c *Compiler,p *Package,s *closedEncoderMapSnapshot) bool {
	if c==nil || p==nil || s==nil || s.sortCall==nil || s.sortRole==nil ||
		!c.standardSortFind || c.pkgs["sort"] != nil ||
		!filepath.IsAbs(c.heapGoRoot) || !pinnedStartupLexicalSort(c.heapGoRoot) ||
		!c.exactIndexedSortSlice(p,s.sortCall) { return false }
	// Authenticated source paths are relative to the same exact pinned
	// Go root as the heap/object ABI, never a second ambient toolchain.
	for _, checks := range []map[string]string{indexedSortSliceSources,encoderMapSnapshotRuntimeSources} {
		for path, digest := range checks {
			b,err := os.ReadFile(filepath.Join(c.heapGoRoot,filepath.FromSlash(path)))
			if err != nil || fmt.Sprintf("%x",sha256.Sum256(b)) != digest { return false }
		}
	}
	return true
}

// This proves only that this exact physical operation is synchronous:
// its actual local record comparator is a bounded field read and the
// pinned stock sort completes the supplied Less/Swap synchronously.
// It does not prove the live source map stable or allow Writer emission.
func (q *nativeEncoderSortProspect) ownsSynchronous(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return q != nil && q.owns(c,p,f,im) && q.snapshotSourcesReady(c)
}

func (q *nativeEncoderSortProspect) prepareMapRender(c *Compiler,init *closedPackageInitPlan,
	serial *serialCommandMapWindows,
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName) bool,
) *preparedClosedEncoderMapRender {
	if q == nil || !q.snapshotSourcesReady(c) || init == nil || init.stockTestOnly ||
		serial == nil || providers == nil || !serial.matchesStartup(c,init,providers) {
		return nil
	}
	s := q.snapshot
	sig, _ := s.function.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Params().Len() != 1 ||
		encoderOrdinaryObject(sig.Params().At(0).Type()) == nil ||
		!serial.encoderSnapshotStable(q.pkg,s,sig.Params().At(0)) { return nil }
	return &preparedClosedEncoderMapRender{q,serial,init,sig.Params().At(0),providers}
}

func (r *preparedClosedEncoderMapRender) withDomain(c *Compiler,d *closedEncoderGoPanicDomain) *closedEncoderGoPanicDomain {
	if r == nil || r.source == nil || d == nil || r.init == nil ||
		!r.source.snapshotSourcesReady(c) || r.serial == nil ||
		!r.serial.matchesStartup(c,r.init,r.providerReady) ||
		d.owners != r.source.fmt.domain.owners || d.preview != r.source.fmt.domain.preview ||
		d.mapSnapshot != r.source.snapshot || !maps.Equal(d.required,r.source.fmt.domain.required) ||
		d.mapRender != nil || !r.serial.encoderSnapshotStable(r.source.pkg,d.mapSnapshot,r.stableMap) {
		return nil
	}
	s := d.mapSnapshot
	if s.makeCall == nil || s.sortCall == nil || s.store == nil || s.read[0] == nil || s.read[1] == nil { return nil }
	// The actual make is a native check, the exact pdqsort callback is
	// synchronous, and only the original store and two indexed Less
	// operands receive the bounded-index proof. No other edge is granted.
	edges := map[ast.Node]closedEncoderEdgeKind{
		s.makeCall: encoderEdgeNative, s.sortCall: encoderEdgeCallback,
		s.store: encoderEdgeBounds, s.read[0]: encoderEdgeBounds, s.read[1]: encoderEdgeBounds,
	}
	if len(edges) != 5 { return nil }
	for n,k := range edges {
		if n == nil || d.required[n] != k || d.confirmed[n] != 0 { return nil }
	}
	out := *d
	out.confirmed = maps.Clone(d.confirmed)
	for n,k := range edges { out.confirmed[n] = k }
	out.mapRender = r
	return &out
}

func (q *nativeEncoderSortProspect) matchesRenderedDomain(c *Compiler,init *closedPackageInitPlan,d *closedEncoderGoPanicDomain) bool {
	if q == nil || !q.snapshotSourcesReady(c) || d == nil || d.mapRender == nil ||
		d.mapSnapshot != q.snapshot || d.owners != q.fmt.domain.owners || d.preview != q.fmt.domain.preview ||
		!maps.Equal(d.required,q.fmt.domain.required) || init == nil || init.stockTestOnly {
		return false
	}
	r,s := d.mapRender,q.snapshot
	return r.source == q && r.init == init && r.serial != nil &&
		r.serial.matchesStartup(c,init,r.providerReady) && r.serial.encoderSnapshotStable(q.pkg,s,r.stableMap) &&
		d.confirmed[s.makeCall] == encoderEdgeNative && d.confirmed[s.sortCall] == encoderEdgeCallback &&
		d.confirmed[s.store] == encoderEdgeBounds && d.confirmed[s.read[0]] == encoderEdgeBounds &&
		d.confirmed[s.read[1]] == encoderEdgeBounds
}

func (q *nativeEncoderSortProspect) withWriter(c *Compiler,init *closedPackageInitPlan,
	w *closedEncoderWriterEmission) *closedEncoderWriterEmission {
	if q == nil || c == nil || w == nil || w.p != q.pkg || w.init != init || !w.panics.complete() ||
		w.encoderSortBinding != nil || !q.matchesRenderedDomain(c,init,w.panics) {
		return nil
	}
	out := *w
	out.encoderSortBinding = q
	return &out
}
func (q *nativeEncoderSortProspect) matchesFinalWriter(c *Compiler,init *closedPackageInitPlan,
	w *closedEncoderWriterEmission) bool {
	return q != nil && c != nil && w != nil && w.p == q.pkg && w.init == init &&
		w.encoderSortBinding == q && w.panics.complete() && q.matchesRenderedDomain(c,init,w.panics)
}
