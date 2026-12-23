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

var closedEncoderNumericNativeSources = map[string]string{
	"strconv/number.go":           "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
	"internal/strconv/itoa.go":     "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5",
	"internal/strconv/ftoa.go":     "2c12d1c3a17b9a978266a7c761862a4be8dd1f2fae14ad5bbdf6ff2dd8f3493d",
	"internal/strconv/ftoadbox.go": "131ede3bec4e39c5737c83fc074401bf22fa4e03b2038c972a039310f1f7dfb3",
	"internal/strconv/math.go":     "88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145",
	"internal/strconv/pow10tab.go": "1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4",
}

func (c *Compiler) closedEncoderNumericProviderReady(p *Package) bool {
	if p == nil || p.Info == nil || p.Type == nil || p.ForTest != "" ||
		c.pkgs[p.ImportPath] != p || !c.standardLiteralStrconv || c.pkgs["strconv"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) {
		return false
	}
	for path, want := range closedEncoderNumericNativeSources {
		raw, err := os.ReadFile(filepath.Join(c.heapGoRoot, "src", filepath.FromSlash(path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
			return false
		}
	}
	return true
}

// Prepare the actual stocked native numeric routes before any Writer or
// explicit startup flags change. The eventual emitter independently
// rechecks the profile, supported mode and original operand order.
func (c *Compiler) prepareClosedEncoderNumericNative(p *Package, owners *closedEncoderWriterPlan) *closedEncoderNumericScratch {
	if !c.closedEncoderNumericProviderReady(p) {
		return nil
	}
	memo := map[*ast.BlockStmt]map[*ast.CallExpr]*nativeAppendFloatSite{}
	proof := planClosedEncoderNumericScratch(p, owners, func(body *ast.BlockStmt, call *ast.CallExpr, win *ast.SliceExpr) bool {
		sites, ok := memo[body]
		if !ok {
			sites = nativeAppendFloatSites(p, body)
			memo[body] = sites
		}
		fn, site := exactAppendFloatCall(p, call), sites[call]
		return fn != nil && c.standardImportedFunc(p, call) == fn &&
			site != nil && site.p == p && site.window == win && site.bits == 64
	})
	if proof == nil {
		return nil
	}
	e := Emitter{c: c, p: p}
	for call := range proof.integer {
		if !e.exactDecimalAppendInt(call, c.standardImportedFunc(p, call)) ||
			e.decimalAppendIntEffectfulOperand(call) != nil {
			return nil
		}
	}
	return proof
}

// The concrete writer branch needs no interface Writer permission. It
// still needs the same fresh receiver snapshot and exact normal Go order:
// pointer receiver, live scratch + signed decimal, then the copied color
// header, and only then the original local method.
func planNativeLocalDecimalScratch(e Emitter, call *ast.CallExpr, owner *types.Var,
	parents map[ast.Node]ast.Node) *nativeBigIntScratchConsumer {
	if owner == nil || call == nil ||
		!e.exactDecimalAppendInt(call, e.c.standardImportedFunc(e.p, call)) ||
		!nativeBigIntWordOperand(e.p, call.Args[1], types.Typ[types.Int64]) ||
		e.decimalAppendIntEffectfulOperand(call) != nil {
		return nil
	}
	window := appendFloatWindow(e.p, call.Args[0])
	sink := planNativeDecimalScratchConsumer(e.p, call, window, parents)
	if sink == nil || sink.owner != owner || sink.writerField != nil || !nativeBigIntOwnedScratch(sink, nil) {
		return nil
	}
	return sink
}

func (c *Compiler) prepareNativeLocalDecimalScratch(p *Package) map[*ast.CallExpr]*nativeBigIntScratchConsumer {
	if !c.closedEncoderNumericProviderReady(p) {
		return nil
	}
	e := Emitter{c: c, p: p}
	out := make(map[*ast.CallExpr]*nativeBigIntScratchConsumer)
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv == nil || len(d.Recv.List) != 1 || len(d.Recv.List[0].Names) != 1 {
				continue
			}
			owner, _ := p.Info.Defs[d.Recv.List[0].Names[0]].(*types.Var)
			parents := parentNodes(d.Body)
			ast.Inspect(d.Body, func(n ast.Node) bool {
				if _, nested := n.(*ast.FuncLit); nested {
					return false
				}
				if call, _ := n.(*ast.CallExpr); call != nil {
					if sink := planNativeLocalDecimalScratch(e, call, owner, parents); sink != nil {
						out[call] = sink
					}
				}
				return true
			})
		}
	}
	return out
}

// Add these concrete sites to the private order ticket. This does not
// attest the standard import or activate the native module, and never
// substitutes for the matching D Writer proof on other interface calls.
func (p *preparedNativeBigIntProgram) includeNativeLocalDecimalScratch(sites map[*ast.CallExpr]*nativeBigIntScratchConsumer) bool {
	if p == nil || p.program == nil || sites == nil {
		return false
	}
	for call, site := range sites {
		if site == nil || site.value != call || site.writerField != nil || !nativeBigIntOwnedScratch(site, nil) ||
			p.program.sinks[site.call] != nil || p.program.sinkCallees[site.call.Fun] != nil {
			return false
		}
	}
	if p.program.sinks == nil {
		p.program.sinks = make(map[*ast.CallExpr]*nativeBigIntScratchConsumer)
	}
	if p.program.sinkCallees == nil {
		p.program.sinkCallees = make(map[ast.Expr]*nativeBigIntScratchConsumer)
	}
	for _, site := range sites {
		p.program.sinks[site.call], p.program.sinkCallees[site.call.Fun] = site, site
	}
	return true
}

// C prepares the actual stock Int provider and both numeric scratch routes
// from one checked program. The D Writer ticket and complete Preview panic
// domain are still required before committing any part of the phase.
type preparedNativeCommandNumbers struct {
	compiler *Compiler
	corePkg  *Package
	native   *preparedNativeBigIntProgram
	numbers  *closedEncoderNumericScratch
	// Preserve the exact pending carriers and binary dispatcher used by
	// the numeric ownership proof. These are not producer authorization.
	payloads map[*Package]*ordinaryAnyPayloadInstall
	binary map[*types.Func]*ordinaryBinaryAnyPlan
}

func (c *Compiler) prepareNativeCommandNumbers(order []*Package, deps nativeBigIntOwners,
	goRoot string) (*preparedNativeCommandNumbers, *nativeBigIntOwnershipRejection) {
	if c == nil || c.closedPackageInit != nil || c.nativeBigInt != nil || deps.writer == nil || deps.writer.owner == nil ||
		goRoot != c.heapGoRoot || c.heapProfileName != heapMode {
		return nil, &nativeBigIntOwnershipRejection{detail: "native numeric command needs the prospective pinned core Writer"}
	}
	core := c.selectedInitPackage(deps.writer.owner.Obj().Pkg())
	if core == nil {
		return nil, &nativeBigIntOwnershipRejection{detail: "native numeric Writer must be owned by the actual core package"}
	}
	native, hold := c.prepareOwnedNativeBigIntProgram(order, deps, goRoot)
	if hold != nil {
		return nil, hold
	}
	if native.writerShape != deps.writer {
		return nil, &nativeBigIntOwnershipRejection{detail: "native Int scratch does not retain the same core Writer owner"}
	}
	numbers := c.prepareClosedEncoderNumericNative(core, deps.writer)
	if numbers == nil || len(numbers.integer) == 0 || len(numbers.floating) == 0 ||
		!native.includeEncoderDecimalScratch(numbers) {
		return nil, &nativeBigIntOwnershipRejection{detail: "original core signed and floating scratch must share the prepared Writer"}
	}

	// The same source-selected packages with concrete scratch methods can
	// stage their signed integer sinks, without inheriting the D interface.
	concrete := make(map[*types.Package]bool)
	for _, sink := range native.program.sinks {
		if sink.writerField == nil {
			concrete[sink.owner.Pkg()] = true
		}
	}
	for _, p := range order {
		if !concrete[p.Type] {
			continue
		}
		ready := c.prepareNativeLocalDecimalScratch(p)
		if len(ready) == 0 || !native.includeNativeLocalDecimalScratch(ready) {
			return nil, &nativeBigIntOwnershipRejection{detail: "native concrete scratch lacks its ordered signed integer call"}
		}
		delete(concrete, p.Type)
	}
	if len(concrete) != 0 {
		return nil, &nativeBigIntOwnershipRejection{detail: "a native concrete scratch caller was omitted from the selected graph"}
	}
	return &preparedNativeCommandNumbers{compiler:c, corePkg:core, native:native, numbers:numbers,
		payloads:maps.Clone(deps.payloads), binary:maps.Clone(deps.binary)}, nil
}

// Give D only the exact small signed-decimal and binary64 operation and
// scratch-bounds proofs, plus the exact bounded native Int Append domain.
// Nil/other receiver checks, general Writer effects and the fallback
// formatter are not proved here. Work on a copy so a failed phase does not
// publish any partial fact.
func (p *preparedNativeCommandNumbers) encoderDomainWithNumbers(d *closedEncoderGoPanicDomain) *closedEncoderGoPanicDomain {
	if p == nil || p.native == nil || p.native.program == nil || p.numbers == nil || d == nil ||
		d.owners != p.numbers.owners || d.owners != p.native.writerShape || d.preview == nil {
		return nil
	}
	out := *d
	out.confirmed = make(map[ast.Node]closedEncoderEdgeKind, len(d.confirmed))
	for n, kind := range d.confirmed {
		out.confirmed[n] = kind
	}
	put := func(n ast.Node, k closedEncoderEdgeKind) bool {
		// This ledger belongs to Preview's exact cone. A numerical
		// operation in a different method gets no Preview permit.
		if d.required[n] == 0 {
			return true
		}
		if d.required[n] != k || out.confirmed[n] != 0 && out.confirmed[n] != k {
			return false
		}
		out.confirmed[n] = k
		return true
	}
	for call, site := range p.numbers.integer {
		if site == nil || site.value != call || p.native.program.sinks[site.call] != site ||
			!put(call, encoderEdgeNative) {
			return nil
		}
	}
	for call, view := range p.numbers.floating {
		if call == nil || view == nil || !p.numbers.bounds[view] || !put(call, encoderEdgeNative) {
			return nil
		}
	}
	// The production native renderer checks its explicit 512-bit decimal
	// range before formatting. It writes one authentic byte slice append,
	// and an out-of-profile refusal is not a Go panic caught by Preview.
	for outer, site := range p.native.program.sinks {
		if site == nil || site.owner == nil {
			return nil
		}
		if site.writerField == nil || site.appendSite == nil {
			continue
		}
		if site.call != outer || site.appendSite.op != nativeBigIntDecimalAppend ||
			p.native.shapes == nil || p.native.shapes.scratch[site.value] != site.appendSite ||
			!nativeBigIntOwnedScratch(site, p.numbers.owners) || !put(site.value, encoderEdgeNative) {
			return nil
		}
	}
	for node := range p.numbers.bounds {
		if !put(node, encoderEdgeBounds) {
			return nil
		}
	}
	return &out
}

// The joint caller runs this against the actual final D ticket before
// installing any flags. It cannot substitute a similar Writer layout, a
// partial Preview proof, or a different native provider.
func (p *preparedNativeCommandNumbers) matchesFinalWriter(c *Compiler, w *closedEncoderWriterEmission) bool {
	if p == nil || p.compiler != c || c == nil || p.corePkg == nil ||
		p.native == nil || p.native.goRoot != c.heapGoRoot || c.heapProfileName != heapMode ||
		w == nil || w.p != p.corePkg || !p.native.matchesOwnedWriter(w) {
		return false
	}
	d := p.encoderDomainWithNumbers(w.panics)
	return d != nil && d.complete()
}

// Provide only the same original prepared carrier/dispatcher identities
// to the later E/D/C checks. Their full dynamic producer and emission
// ownership validation still belongs to the final command transaction.
func (p *preparedNativeCommandNumbers) pendingPayload(pkg *Package) *ordinaryAnyPayloadInstall {
	if p == nil || p.compiler == nil || pkg == nil || pkg.Type == nil ||
		p.compiler.pkgs[pkg.ImportPath] != pkg || !p.compiler.eligibleOrdinaryAnyDataPackage(pkg) {
		return nil
	}
	x := p.payloads[pkg]
	if x == nil || x.pkg != pkg {
		return nil
	}
	return x
}

func (p *preparedNativeCommandNumbers) pendingCoreBinary() *ordinaryBinaryAnyPlan {
	if p == nil || p.pendingPayload(p.corePkg) == nil {
		return nil
	}
	var out *ordinaryBinaryAnyPlan
	for fn, plan := range p.binary {
		if fn == nil || plan == nil || plan.fn != fn || plan.pkg == nil ||
			fn.Pkg() != plan.pkg.Type {
			return nil
		}
		if plan.pkg == p.corePkg {
			if out != nil {
				return nil
			}
			out = plan
		}
	}
	return out
}
