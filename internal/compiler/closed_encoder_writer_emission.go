package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// A writer emitter cannot be installed by the Writer shape alone. The
// same explicit compiler transaction must also cover all original Preview
// Go panic edges, and the terminal behaviour of the original encoder's
// ordinary diagnostic panic if it is not caught by that frame.
type closedEncoderWriterEmission struct {
	p             *Package
	owners        *closedEncoderWriterPlan
	preview       *encoderPreviewPlan
	panics        *closedEncoderGoPanicDomain
	init          *closedPackageInitPlan
	marshalBuffer *nativeStartupBufferMarshal
	encoderIOBinding *nativeEncoderIOProspect
	encoderFmtBinding *nativeEncoderFallbackFmtProspect
	encoderSortBinding *nativeEncoderSortProspect
	pendingData *ordinaryAnyPayloadInstall
	pendingAuthority nativeEncoderOrdinaryDataAuthority
}

// The separate panic audit constructs this with every required syntax
// boundary proved by actual typed emitter/operand facts. A candidate with
// a missing implicit edge or unrendered original formatter is not ready.
type closedEncoderGoPanicDomain struct {
	owners      *closedEncoderWriterPlan
	preview     *encoderPreviewPlan
	fallback    *ast.CallExpr
	statusSlot  *types.Var
	mapSnapshot *closedEncoderMapSnapshot
	required    map[ast.Node]closedEncoderEdgeKind
	confirmed   map[ast.Node]closedEncoderEdgeKind
	terminalABI bool
	fallbackRender *preparedClosedEncoderFallbackRender
	mapRender *preparedClosedEncoderMapRender
}

type closedEncoderEdgeKind uint8

const (
	encoderEdgeExplicitDiagnostic closedEncoderEdgeKind = iota + 1
	encoderEdgeBounds
	encoderEdgeNil
	encoderEdgeNative
	encoderEdgeCallback
)

func (p *closedEncoderGoPanicDomain) complete() bool {
	if p == nil || p.owners == nil || p.preview == nil || p.fallback == nil || p.statusSlot == nil ||
		!p.terminalABI || p.required[p.fallback] != encoderEdgeExplicitDiagnostic {
		return false
	}
	for node, kind := range p.required {
		if kind == 0 || p.confirmed[node] != kind {
			return false
		}
	}
	return true
}

func (c *Compiler) prepareClosedEncoderWriter(p *Package, owners *closedEncoderWriterPlan, preview *encoderPreviewPlan,
	panicDomain *closedEncoderGoPanicDomain) *closedEncoderWriterEmission {
	if c == nil {
		return nil
	}
	return c.prepareClosedEncoderWriterForInit(p, owners, preview, panicDomain, c.closedPackageInit)
}

// Stage final native Writer readiness against the prospective initializer.
// The complete panic domain and actual ordinary Any ABI are still
// indispensable; a typed Writer shape is not an activation by itself.
// The selected E whole ordinary-data graph implements this private
// contract only after closing every producer/consumer, recursive
// Array/Object child and nominal error/value role in the same actual
// startup. No implementation or default is supplied by the Writer.
// Carrier metadata, switch shape, or a numeric prospect is not this
// contract. The exact fallback plan also binds the certified dynamic set.
type nativeEncoderOrdinaryDataAuthority interface {
	ownsEncoderOrdinaryData(*Compiler,*Package,*closedPackageInitPlan,*ordinaryAnyPayloadInstall,*closedEncoderFallback) bool
}

func (c *Compiler) prepareClosedEncoderWriterCommon(p *Package, owners *closedEncoderWriterPlan,
	preview *encoderPreviewPlan, panicDomain *closedEncoderGoPanicDomain, init *closedPackageInitPlan) *closedEncoderWriterEmission {
	if c == nil || c.closedEncoderWriterEmission != nil || p == nil || p.Type == nil ||
		owners == nil || owners.owner == nil || preview == nil ||
		owners.owner.Obj().Pkg() != p.Type || !panicDomain.complete() ||
		panicDomain.owners != owners || panicDomain.preview != preview ||
		init == nil || init.stockTestOnly ||
		c.heapProfileName != heapMode || c.heapClasses == "" ||
		c.pkgs["bytes"] != nil || c.pkgs["strings"] != nil {
		return nil
	}
	return &closedEncoderWriterEmission{p: p, owners: owners, preview: preview, panics: panicDomain, init: init}
}

// Preserve the previously installed standalone ordinary-data path.
func (c *Compiler) prepareClosedEncoderWriterForInit(p *Package, owners *closedEncoderWriterPlan,
	preview *encoderPreviewPlan, panicDomain *closedEncoderGoPanicDomain, init *closedPackageInitPlan) *closedEncoderWriterEmission {
	ready := c.prepareClosedEncoderWriterCommon(p,owners,preview,panicDomain,init)
	if ready == nil || !c.ordinaryAnyPackages[p.Type] || !c.ordinaryAnyCollectionPackages[p.Type] {
		return nil
	}
	return ready
}

// The composed command can prepare D before mutating any ordinary ABI
// flag only by borrowing the actual E whole-graph authority and its
// exact prepared payload. Both the actual formatter and this writer
// must use that same pending source receipt.
func (c *Compiler) prepareClosedEncoderWriterForData(p *Package, owners *closedEncoderWriterPlan,
	preview *encoderPreviewPlan, domain *closedEncoderGoPanicDomain, init *closedPackageInitPlan,
	data *ordinaryAnyPayloadInstall, authority nativeEncoderOrdinaryDataAuthority,
) *closedEncoderWriterEmission {
	out := c.prepareClosedEncoderWriterCommon(p,owners,preview,domain,init)
	if out == nil || data == nil || data.pkg != p || authority == nil ||
		!c.eligibleOrdinaryAnyDataPackage(p) || c.closedPackageInit != nil ||
		domain.fallbackRender == nil || domain.fallbackRender.data != data || domain.fallbackRender.plan == nil ||
		!authority.ownsEncoderOrdinaryData(c,p,init,data,domain.fallbackRender.plan) {
		return nil
	}
	out.pendingData,out.pendingAuthority = data,authority
	return out
}

// Recheck the same pending graph before the final coordinator's commit.
// The ordinary flags are still unmodified; no package-wide grant here.
func (w *closedEncoderWriterEmission) matchesPendingOrdinaryData(c *Compiler,init *closedPackageInitPlan,
	data *ordinaryAnyPayloadInstall) bool {
	return w != nil && c != nil && w.p != nil && w.init == init && init != nil && !init.stockTestOnly &&
		w.pendingData == data && data != nil && data.pkg == w.p && w.pendingAuthority != nil &&
		w.panics.complete() && w.panics.fallbackRender != nil && w.panics.fallbackRender.data == data &&
		w.panics.fallbackRender.plan != nil &&
		w.pendingAuthority.ownsEncoderOrdinaryData(c,w.p,init,data,w.panics.fallbackRender.plan)
}

// After the last fallible check, the composed coordinator commits E's
// ordinary package, collection, and exact payload first. Do not install
// the writer on a different or incomplete ABI. This check performs no
// admission, allocation, or external work at commit time.
func (w *closedEncoderWriterEmission) ordinaryDataCommitted(c *Compiler) bool {
	if w == nil || c == nil || w.p == nil || !c.ordinaryAnyPackages[w.p.Type] ||
		!c.ordinaryAnyCollectionPackages[w.p.Type] { return false }
	if w.pendingData == nil { return w.pendingAuthority == nil }
	roles := c.ordinaryAnyPayloadRoles(w.p.Type)
	want := w.pendingData.roles
	return w.pendingAuthority != nil && w.pendingData.pkg == w.p &&
		w.panics.fallbackRender != nil && w.panics.fallbackRender.data == w.pendingData &&
		roles.binary32 == want.binary32 &&
		(roles.bigInt == nil && want.bigInt == nil ||
		roles.bigInt != nil && want.bigInt != nil && types.Identical(roles.bigInt,want.bigInt))
}

func (c *Compiler) commitClosedEncoderWriter(ready *closedEncoderWriterEmission) {
	if ready != nil && ready.pendingData != nil && !ready.ordinaryDataCommitted(c) {
		panic("closed encoder Writer commit lost the proved ordinary Any ABI")
	}
	c.closedEncoderWriterEmission = ready
	// The checked domain's terminal ABI and its Preview recover now
	// recognize the same private Go text payload.
	c.usesTerminalTextPanic = true
	c.usesPtr, c.usesSlice, c.usesReaderIO, c.usesWriterIO = true, true, true, true
	c.usesByteBuffer, c.usesByteBufferViews = true, true
	c.usesStringBuilder, c.usesStringBuilderByte, c.usesStringBuilderText = true, true, true
}

// A composed transaction prepares the same ticket and commits only after
// its last fallible step. The standalone route keeps its existing guard.
func (c *Compiler) installClosedEncoderWriter(p *Package, owners *closedEncoderWriterPlan, preview *encoderPreviewPlan,
	panicDomain *closedEncoderGoPanicDomain) bool {
	ready := c.prepareClosedEncoderWriter(p, owners, preview, panicDomain)
	if ready == nil {
		return false
	}
	c.commitClosedEncoderWriter(ready)
	return true
}

func (e Emitter) closedEncoderWriterPlan() *closedEncoderWriterEmission {
	p := e.c.closedEncoderWriterEmission
	if p == nil || p.p != e.p || e.genericName != "" || !e.production() {
		return nil
	}
	return p
}

func (e Emitter) closedEncoderWriterRustType(t types.Type) string {
	if p := e.closedEncoderWriterPlan(); p != nil && t == p.owners.writer.Type() {
		return "crate::go_encoder_writer::EncoderWriter"
	}
	return ""
}

func (e Emitter) closedEncoderWriterLiteral(n *ast.CompositeLit, f *types.Var, value ast.Expr) string {
	p := e.closedEncoderWriterPlan()
	if p == nil || f != p.owners.writer {
		return ""
	}
	choice, ok := p.owners.boxes[n]
	if !ok || choice.expression != value {
		e.reject(n, "closed encoder writer needs the exact proved typed initialization")
	}
	const slot = "crate::go_encoder_writer::EncoderWriter::"
	switch choice.family {
	case encoderWriterBuffer:
		return slot + "Buffer(" + e.eval(value, nil) + ")"
	case encoderWriterBuilder:
		return slot + "Builder(" + e.eval(value, nil) + ")"
	case encoderWriterLocal:
		if e.closedEncoderPreviewWriter != p.preview.writer ||
			previewID(e.p.Info, value, false) != p.preview.writer {
			e.reject(n, "local encoder writer is outside its exact proved Preview frame")
		}
		return slot + "Preview(_g_closed_encoder_preview_writer)"
	}
	e.reject(n, "closed encoder writer lost its original dynamic family")
	return ""
}

func (e Emitter) closedEncoderWriterMethod(n *ast.CallExpr) (encoderWriterCall, string) {
	p := e.closedEncoderWriterPlan()
	if p == nil || n == nil {
		return encoderWriterCall{}, ""
	}
	site := p.owners.calls[n]
	if site.method == nil {
		return encoderWriterCall{}, ""
	}
	selector, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if selector == nil || ast.Unparen(selector.X) != site.field || len(n.Args) != 1 ||
		n.Ellipsis.IsValid() || e.p.Info.TypeOf(site.field) != p.owners.writer.Type() {
		e.reject(n, "closed encoder writer needs the exact checked call identity")
	}
	switch site.method.Name() {
	case "Write":
		return site, "write"
	case "WriteByte":
		return site, "write_byte"
	case "WriteString":
		return site, "write_string"
	}
	e.reject(n, "unknown closed encoder Writer method")
	return encoderWriterCall{}, ""
}

// Consumes only the C envelope's already-evaluated expressions. Do not
// reevaluate the live pointer field, scratch Append or argument here.
func (e Emitter) renderClosedEncoderWriterInvocation(n *ast.CallExpr, recv, bytes, trailing string) string {
	_, method := e.closedEncoderWriterMethod(n)
	if method == "" || recv == "" || bytes == "" || trailing != "" {
		return ""
	}
	return "(" + recv + ")." + method + "(" + bytes + ")"
}

func (e Emitter) emitClosedEncoderWriterCall(n *ast.CallExpr) string {
	site, method := e.closedEncoderWriterMethod(n)
	if method == "" {
		return ""
	}
	// A C exact scratch envelope, when present, owns its whole call and
	// precedes this ordinary dispatch. This shared fallback still loads
	// only the immutable checked Writer field and ends the record borrow
	// before its one original argument. No generic sibling waiver.
	recv, field, ok := e.pointerPlace(site.field)
	if !ok || field == "" {
		e.reject(n, "closed encoder lost its typed writer pointer field")
	}
	e.checkSiblingTrapOrder(n.Args, "closed encoder Writer argument has unproved operand order")
	sig := site.method.Type().(*types.Signature)
	return "{ let _g_closed_encoder_target = (" + recv + ").with(|_g_encoder| _g_encoder" + field +
		".clone()); let _g_closed_encoder_operand = " + e.eval(n.Args[0], sig.Params().At(0).Type()) +
		"; _g_closed_encoder_target." + method + "(_g_closed_encoder_operand) }"
}

func (e Emitter) emitClosedEncoderFallbackPanic(n *ast.CallExpr) string {
	p := e.closedEncoderWriterPlan()
	if p == nil {
		if r:=e.nativeCLIEncoderFallbackInstalled(); r!=nil && r.text.plan.panicCall==n {
			// This is the original CLI panic outside Preview, not
			// its private recoverable tag. The same real command
			// terminal authority independently owns this edge.
			plan:=r.text.plan
			text:=e.renderNativeEncoderFallbackText(plan.format,r.text.rows,e.eval(plan.formatCall.Args[1],nil))
			e.c.usesTerminalTextPanic=true
			return "crate::go_terminal_text_panic::raise(("+text+").bytes())"
		}
		return ""
	}
	if p.panics.fallback != n {
		return ""
	}
	if r := p.panics.fallbackRender; r != nil {
		if p.encoderFmtBinding != r.source || !r.source.matchesRenderedDomain(e.c,p.panics) {
			e.reject(n, "closed encoder fallback lost the same checked native formatter")
		}
		// Exactly one evaluation of the original default-arm alias. The
		// separate Go panic payload is identical to the Preview observer.
		text := e.renderNativeEncoderFallbackText(r.plan.format,r.rows,e.eval(r.plan.formatCall.Args[1],nil))
		return "crate::go_encoder_writer::panic_with_encoder_message(" + text + ")"
	}
	// Evaluate the original proved formatter with its actual format and
	// payload. The type check alone never substitutes an error message.
	return "crate::go_encoder_writer::panic_with_encoder_message(" + e.eval(n.Args[0], nil) + ")"
}

func (e Emitter) hasClosedEncoderPreviewType(t types.Type) bool {
	p := e.closedEncoderWriterPlan()
	return p != nil && t == p.owners.local
}

func (e Emitter) closedEncoderPreviewBody(f *ast.FuncDecl) (string, bool) {
	p := e.closedEncoderWriterPlan()
	if p == nil {
		return "", false
	}
	fn, _ := e.p.Info.Defs[f.Name].(*types.Func)
	if fn == nil {
		return "", false
	}
	if p.preview.methods[fn] != "" {
		// Each original method's exact bounded semantics is represented by
		// the installed PreviewWriter's three operations and Bytes.
		return "// Original checked bounded writer method uses the shared PreviewWriter native adapter.\n", true
	}
	if f != p.preview.declaration {
		return "", false
	}
	sig := fn.Type().(*types.Signature)
	payload := sig.Params().At(0)
	limit := sig.Params().At(1)
	e.closedEncoderPreviewWriter = p.preview.writer
	if limit != p.preview.limit || sig.Results().At(0) != p.preview.result {
		e.reject(f, "closed Preview frame lost the actual named result or bound")
	}
	args := []string{
		e.object(payload, payload.Name()) + ": " + e.valueType(payload.Type(), f),
		e.object(limit, limit.Name()) + ": " + e.valueType(limit.Type(), f),
	}
	head := "pub fn "
	if e.c.rustLayout != nil {
		head = "pub(super) fn "
	}
	invoke := e.eval(p.preview.encode, nil)
	return head + e.c.readableName(fn, fn.Name()) + "(" + strings.Join(args, ", ") + ") -> " +
		e.valueType(p.preview.result.Type(), f) + " {\n" +
		"    crate::go_encoder_preview::bounded_encoder_preview(" + e.object(limit, limit.Name()) +
		", move |_g_closed_encoder_preview_writer| { " + invoke +
		"; }, crate::go_encoder_writer::is_encoder_go_panic)\n}\n", true
}

func (c *Compiler) emitClosedEncoderRuntime(top *strings.Builder) {
	if c.closedEncoderWriterEmission == nil {
		return
	}
	top.WriteString("mod go_encoder_writer;\nmod go_encoder_preview;\n")
	c.files["src/go_encoder_writer.rs"] = []byte(closedEncoderWriterDispatchRuntime + closedEncoderGoPanicRuntime)
	c.files["src/go_encoder_preview.rs"] = []byte(encoderPreviewWriterRuntime)
}

const closedEncoderGoPanicRuntime = `
// Preserve one payload identity in Preview and at the pinned terminal
// boundary. Rust panic payloads unrelated to it are not caught here.
pub(crate) fn panic_with_encoder_message(text: Str) -> ! {
    crate::go_terminal_text_panic::raise(text.bytes())
}

pub(crate) fn is_encoder_go_panic(value: &(dyn std::any::Any + Send)) -> bool {
    crate::go_terminal_text_panic::is_terminal_text(value)
}
`
const closedEncoderWriterDispatchRuntime = `
use crate::go_encoder_preview::PreviewWriter;
use crate::go_io::{BytesBuffer, GError, StringBuilder, WriteResult};
use crate::go_slice::Slice;
use crate::go_string::Str;

#[derive(Clone, Default)]
pub(crate) enum EncoderWriter {
    // The default specializes the zero field only. The proved encoder
    // owner is always addressed with an explicit concrete writer.
    #[default]
    Unset,
    Buffer(BytesBuffer),
    Builder(StringBuilder),
    Preview(PreviewWriter),
}

impl EncoderWriter {
    pub(crate) fn write(&self, data: Slice<u8>) -> WriteResult {
        match self {
            Self::Buffer(w) => w.write(data),
            Self::Builder(w) => w.write(data),
            Self::Preview(w) => w.write(data),
            Self::Unset => unreachable!("checked encoder writer owner is not initialized"),
        }
    }

    pub(crate) fn write_byte(&self, byte: u8) -> GError {
        match self {
            Self::Buffer(w) => w.write_closed_encoder_byte(byte),
            Self::Builder(w) => w.write_byte(byte),
            Self::Preview(w) => w.write_byte(byte),
            Self::Unset => unreachable!("checked encoder writer owner is not initialized"),
        }
    }

    pub(crate) fn write_string(&self, bytes: Str) -> WriteResult {
        match self {
            Self::Buffer(w) => w.write_closed_encoder_string(bytes),
            Self::Builder(w) => w.write_string(bytes),
            Self::Preview(w) => w.write_string(bytes),
            Self::Unset => unreachable!("checked encoder writer owner is not initialized"),
        }
    }
}
`
