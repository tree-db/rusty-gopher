package compiler

import (
	"go/ast"
	"go/types"
	"maps"
	"strings"
)

// Rows retain the actual dynamic Go type and its canonical Rust carrier.
// A known carrier layout alone says nothing about which values reach a
// source switch, including values found in recursively visited objects.
type nativeEncoderFallbackRow struct {
	row encoderFallbackRow
	tag string
}

type preparedClosedEncoderFallbackRender struct {
	source *nativeEncoderFallbackFmtProspect
	plan *closedEncoderFallback
	data *ordinaryAnyPayloadInstall
	rows []nativeEncoderFallbackRow
}

func nativeEncoderFallbackRows(c *Compiler, p *Package, data *ordinaryAnyPayloadInstall,
	rows []encoderFallbackRow) ([]nativeEncoderFallbackRow, bool) {
	if c == nil || p == nil || data == nil || data.pkg != p ||
		!c.eligibleOrdinaryAnyDataPackage(p) || !pinnedNativeEncoderFallbackFmtSources(c.heapGoRoot) {
		return nil, false
	}
	out := make([]nativeEncoderFallbackRow, 0, len(rows))
	seen := make(map[string]bool)
	for _, row := range rows {
		if row.input == nil { return nil, false }
		want := encoderFallbackValueRow(row.input)
		if want.value != row.value || want.goName != row.goName || want.stringer != row.stringer {
			return nil, false
		}
		tag := recursiveAnyScalarTag(row.input)
		switch row.value {
		case encoderFallbackBuiltinSigned, encoderFallbackBuiltinUnsigned:
			// The ordinary Any carrier has no uintptr or arbitrary named
			// integer row; preserve precisely the original builtin width.
		case encoderFallbackOrdinaryBool:
			if tag != "Bool" { return nil, false }
		case encoderFallbackOrdinaryString:
			if tag != "Str" { return nil, false }
		case encoderFallbackBinary32:
			tag = data.roles.tag(row.input)
			if tag != "Float32" || !c.closedEncoderNumericProviderReady(p) { return nil, false }
		case encoderFallbackBinary64:
			if tag != "Float64" || !c.closedEncoderNumericProviderReady(p) { return nil, false }
		case encoderFallbackStockJSONNumber:
			if row.stringer != encoderFallbackStockStringer(row.input, "encoding/json", "Number") ||
				row.stringer == nil || !exactOrdinaryJSONNumber(row.input) ||
				!c.pinnedLogicalJSONInitializer() { return nil, false }
			tag = ordinaryAnyDataTag(row.input)
			if tag != "JsonNumber" { return nil, false }
		default:
			// No generic Error/Stringer, token Delim, pointer or arbitrary
			// aggregate is admitted by a formatting representation.
			return nil, false
		}
		if tag == "" || seen[tag] || row.goName == "" { return nil, false }
		seen[tag] = true
		out = append(out, nativeEncoderFallbackRow{row,tag})
	}
	return out, true
}

func (q *nativeEncoderFallbackFmtProspect) prepareRender(c *Compiler, data *ordinaryAnyPayloadInstall,
	possible []types.Type, possibleNil bool,
	covers func(*ast.TypeSwitchStmt, *types.Var, []types.Type, bool) bool,
) *preparedClosedEncoderFallbackRender {
	if q == nil || !q.owns(c, q.pkg, q.file, q.spec) { return nil }
	plan := planClosedEncoderFallback(q.pkg,q.domain,possible,possibleNil)
	if plan == nil || plan.formatCall != q.call || plan.panicCall != q.domain.fallback {
		return nil
	}
	rows, ok := nativeEncoderFallbackRows(c,q.pkg,data,plan.requiredRows)
	if !ok || !plan.readyToRender(covers,func(row encoderFallbackRow) bool {
		for _, ready := range rows {
			if types.Identical(ready.row.input,row.input) && ready.row.value == row.value &&
				ready.row.goName == row.goName && ready.row.stringer == row.stringer { return true }
		}
		return false
	}) { return nil }
	return &preparedClosedEncoderFallbackRender{q,plan,data,rows}
}

// No mutation of the source edge ledger. The nested original Sprintf
// and outer original panic are distinct required syntax boundaries;
// both are confirmed only by this same checked formatter. Neither
// establishes the separately required terminal Go panic ABI.
func (r *preparedClosedEncoderFallbackRender) withDomain(c *Compiler,d *closedEncoderGoPanicDomain) *closedEncoderGoPanicDomain {
	if r == nil || r.source == nil || r.plan == nil || r.data == nil || d == nil ||
		!r.source.owns(c,r.source.pkg,r.source.file,r.source.spec) ||
		d.owners != r.source.domain.owners || d.preview != r.source.domain.preview ||
		d.fallback != r.plan.panicCall || d.statusSlot != r.plan.status ||
		d.mapSnapshot != r.source.domain.mapSnapshot || !maps.Equal(d.required,r.source.domain.required) ||
		d.required[r.plan.formatCall] != encoderEdgeNative ||
		d.required[r.plan.panicCall] != encoderEdgeExplicitDiagnostic ||
		d.fallbackRender != nil || d.confirmed[r.plan.formatCall] != 0 ||
		d.confirmed[r.plan.panicCall] != 0 { return nil }
	out := *d
	out.confirmed = maps.Clone(d.confirmed)
	out.confirmed[r.plan.formatCall] = encoderEdgeNative
	out.confirmed[r.plan.panicCall] = encoderEdgeExplicitDiagnostic
	out.fallbackRender = r
	return &out
}

// Reuse only this pure indexed format rendering operation from another
// independently proved physical call. Its panic/recover authority, source
// type set, and actual operand ownership are not transferable.
func (e Emitter) renderNativeEncoderFallbackText(format *encoderFallbackFormat, rows []nativeEncoderFallbackRow, operand string) string {
	var out strings.Builder
	out.WriteString("{ let _g_fallback_arg = "+operand+"; let (_g_fallback_t,_g_fallback_v): (crate::go_string::Str,crate::go_string::Str) = match _g_fallback_arg { ")
	for _, rr := range rows {
		row := rr.row
		var value string
		switch row.value {
		case encoderFallbackBuiltinSigned, encoderFallbackBuiltinUnsigned, encoderFallbackOrdinaryBool:
			value = "crate::go_string::Str::new(value.to_string().as_bytes())"
		case encoderFallbackOrdinaryString:
			value = "value"
		case encoderFallbackStockJSONNumber:
			value = "value.into_text()"
		case encoderFallbackBinary32:
			e.c.usesFloat32, e.c.usesGoShortestFloat, e.c.usesDefaultFloatPrint32 = true,true,true
			value = "{ let mut bytes=Vec::new(); crate::go_string::append_go_shortest_f32(&mut bytes,value); crate::go_string::Str::new(&bytes) }"
		case encoderFallbackBinary64:
			e.markFloat()
			e.c.usesGoShortestFloat,e.c.usesDefaultFloatPrint64 = true,true
			value = "{ let mut bytes=Vec::new(); crate::go_string::append_go_shortest_f64(&mut bytes,value); crate::go_string::Str::new(&bytes) }"
		default:
			panic("unprepared native encoder fallback row")
		}
		out.WriteString(ordinaryAnyRustType+"::"+rr.tag+"(value) => (crate::go_string::Str::new("+rustByteLiteral(row.goName)+"),"+value+"),")
	}
	// This is explicitly not the Go terminal panic tag. If the proved
	// data closure is violated, a foreign failure must not be swallowed
	// by the original Preview recover.
	out.WriteString("_ => unreachable!(\"outside checked native encoder fallback data domain\"), }; let mut _g_fallback_bytes = Vec::new(); ")
	for i, verb := range format.verb {
		out.WriteString("_g_fallback_bytes.extend_from_slice("+rustByteLiteral(format.text[i])+"); ")
		if verb == encoderFallbackType {
			out.WriteString("_g_fallback_bytes.extend_from_slice(_g_fallback_t.bytes()); ")
		} else {
			out.WriteString("_g_fallback_bytes.extend_from_slice(_g_fallback_v.bytes()); ")
		}
	}
	out.WriteString("_g_fallback_bytes.extend_from_slice("+rustByteLiteral(format.text[2])+"); crate::go_string::Str::new(&_g_fallback_bytes) }")
	return out.String()
}

func (q *nativeEncoderFallbackFmtProspect) matchesRenderedDomain(c *Compiler,d *closedEncoderGoPanicDomain) bool {
	if q == nil || !q.owns(c,q.pkg,q.file,q.spec) || d == nil || d.fallbackRender == nil {
		return false
	}
	r := d.fallbackRender
	return r.source == q && r.data != nil && r.data.pkg == q.pkg && r.plan != nil &&
		r.plan.formatCall == q.call && r.plan.panicCall == d.fallback && r.plan.status == d.statusSlot &&
		d.owners == q.domain.owners && d.preview == q.domain.preview &&
		d.mapSnapshot == q.domain.mapSnapshot && maps.Equal(d.required,q.domain.required) &&
		d.confirmed[q.call] == encoderEdgeNative && d.confirmed[d.fallback] == encoderEdgeExplicitDiagnostic
}

func (q *nativeEncoderFallbackFmtProspect) withWriter(c *Compiler,init *closedPackageInitPlan,
	w *closedEncoderWriterEmission) *closedEncoderWriterEmission {
	if q == nil || c == nil || !q.owns(c,q.pkg,q.file,q.spec) || init == nil || init.stockTestOnly ||
		w == nil || w.init != init || w.p != q.pkg || !w.panics.complete() ||
		w.encoderFmtBinding != nil || !q.matchesRenderedDomain(c,w.panics) {
		return nil
	}
	out := *w
	out.encoderFmtBinding = q
	return &out
}
func (q *nativeEncoderFallbackFmtProspect) matchesFinalWriter(c *Compiler,init *closedPackageInitPlan,
	w *closedEncoderWriterEmission) bool {
	return q != nil && c != nil && w != nil && w.init == init && init != nil && !init.stockTestOnly &&
		w.p == q.pkg && w.encoderFmtBinding == q && w.panics.complete() && q.matchesRenderedDomain(c,w.panics)
}

// This already-checked indexed formatter reads the one captured data
// value; every retained row is a native scalar/String representation.
// It introduces no worker or callback, before actual Writer install.
func (r *preparedClosedEncoderFallbackRender) ownsSynchronous(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return r != nil && r.plan != nil && r.data != nil && r.data.pkg == p &&
		r.source != nil && r.source.owns(c,p,f,im) && r.plan.formatCall == r.source.call &&
		r.plan.panicCall == r.source.domain.fallback
}
