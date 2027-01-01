package compiler

import (
	"bytes"
	"fmt"
	"go/types"
	"reflect"
	"sort"
	"strings"
)

// Private stack pack and scalar atom are separately testable sequential
// representations of the same checked ordinary call. No public mode switch.
type typedIRDirectUnsignedPrintfStage uint8

const (
	typedIRDirectUnsignedPrintfPack typedIRDirectUnsignedPrintfStage = iota + 1
	typedIRDirectUnsignedPrintfDirect
)

const typedIRDirectUnsignedPrintfRuntimeKey = "src/go_fmt_scalar.rs"
const typedIRDirectUnsignedPrintfRuntimeBefore = "e18b8c128ad26abee0445f8388e76dc1acfb46d1a7fa671bb0b295c7e297dac5"
const typedIRDirectUnsignedPrintfRuntimeAfter = "6cbd8d274e0c967d7d4653147c2f363ca0efd5457a2f77ea109add56588074db"
const typedIRDirectUnsignedPrintfRuntimeAddition = `
// Private scalar formatter: checked single predeclared uint64, one bare %d
// piece. Retain the existing decimal renderer and exact writer boundary.
pub(crate) fn print_discard_unsigned_decimal(value:u64,pieces:&[Piece])->Result<(),ScalarFormatFault>{
    use std::io::Write;
    let mut bytes=Vec::new();let mut seen=0;
    for piece in pieces{
        match piece{
            Piece::Literal(raw)=>bytes.extend_from_slice(raw),
            Piece::Value{index,spec}=>{
                if *index!=0||spec.verb!=b'd'||spec.flags!=0||spec.width.is_some()||spec.precision.is_some()||seen!=0{
                    return Err(ScalarFormatFault::Unsupported);
                }
                seen+=1;
                bytes.extend(render_atom(ScalarAtom::Unsigned(value),*spec)?);
            }
        }
    }
    if seen!=1{return Err(ScalarFormatFault::MissingArgument);}
    let mut out=std::io::stdout().lock();
    let _=out.write_all(&bytes);let _=out.flush();Ok(())
}
`

func typedIRDirectUnsignedPrintfRuntime(before []byte) ([]byte, bool) {
	const anchor = "\n#[cfg(test)]\nmod tests{"
	if len(before) != 83176 || typedIRManualDigest(before) != typedIRDirectUnsignedPrintfRuntimeBefore ||
		len(typedIRDirectUnsignedPrintfRuntimeAddition) != 972 ||
		strings.Count(string(before), anchor) != 1 || strings.Contains(string(before), "pub(crate) fn print_discard_unsigned_decimal(") {
		return nil, false
	}
	at := bytes.Index(before, []byte(anchor))
	after := append(append(append([]byte(nil), before[:at]...), typedIRDirectUnsignedPrintfRuntimeAddition...), before[at:]...)
	if len(after) != 84148 || typedIRManualDigest(after) != typedIRDirectUnsignedPrintfRuntimeAfter ||
		!bytes.Equal(append(append([]byte(nil), after[:at]...), after[at+len(typedIRDirectUnsignedPrintfRuntimeAddition):]...), before) {
		return nil, false
	}
	return after, true
}

type typedIRDirectUnsignedPrintfEmission struct {
	p     *IRProgram
	q     *typedIRInterfacePlanner
	stage typedIRDirectUnsignedPrintfStage
	asset []byte
	used  map[*IRFunction]*typedIRDirectUnsignedPrintfFrame
}

func prepareTypedIRDirectUnsignedPrintfEmission(e irRustEmitter, stage typedIRDirectUnsignedPrintfStage, asset []byte) *typedIRDirectUnsignedPrintfEmission {
	if e.p == nil || e.interfaces == nil || e.interfaces.program != e.p || e.interfaces.stock == nil || e.interfaces.processStreams != nil ||
		e.p.Entry == 0 || e.p.Compiler == nil || e.p.pureSDKDiagnostic != nil || e.p.exampleCapture != nil ||
		stage != typedIRDirectUnsignedPrintfPack && stage != typedIRDirectUnsignedPrintfDirect {
		return nil
	}
	if _, ok := typedIRDirectUnsignedPrintfRuntime(asset); !ok {
		return nil
	}
	return &typedIRDirectUnsignedPrintfEmission{p: e.p, q: e.interfaces, stage: stage, asset: append([]byte(nil), asset...), used: map[*IRFunction]*typedIRDirectUnsignedPrintfFrame{}}
}

// A prepared standard method key is only looked up. The existing normal
// interface renderer owns registration; this transaction never calls it
// again to discover a provider or create an additional method identity.
func typedIRDirectUnsignedPrintfMethod(q *typedIRInterfacePlanner, t types.Type) (typedIRMethodID, bool) {
	if q == nil || q.program == nil || t == nil {
		return 0, false
	}
	set := types.NewMethodSet(t)
	if set.Len() != 1 {
		return 0, false
	}
	sel := set.At(0)
	fn, ok := sel.Obj().(*types.Func)
	sig := typedIRSignatureWithoutReceiver(sel.Type())
	if !ok || sig == nil {
		return 0, false
	}
	var found typedIRMethodID
	for j, m := range q.methods {
		if m.IDName != types.Id(fn.Pkg(), fn.Name()) || m.Signature == nil || !types.Identical(m.Signature, sig) {
			continue
		}
		if found != 0 || m.ID != typedIRMethodID(j+1) || m.SignatureID == 0 || int(m.SignatureID) >= len(q.program.Types) ||
			q.program.Types[m.SignatureID].ID != m.SignatureID || !types.Identical(q.program.Types[m.SignatureID].Go, sig) {
			return 0, false
		}
		found = m.ID
	}
	return found, found != 0
}

func typedIRDirectUnsignedPrintfKeys(r *typedIRDirectUnsignedPrintfProof) (string, bool) {
	if r == nil || r.q == nil || r.canonical == nil || r.canonical.Pkg() == nil {
		return "", false
	}
	pkg := r.canonical.Pkg()
	stringer, ok := pkg.Scope().Lookup("Stringer").(*types.TypeName)
	formatter, ok2 := pkg.Scope().Lookup("Formatter").(*types.TypeName)
	if !ok || !ok2 || stringer.Pkg() != pkg || formatter.Pkg() != pkg {
		return "", false
	}
	a, ok := typedIRDirectUnsignedPrintfMethod(r.q, types.Universe.Lookup("error").Type())
	b, ok2 := typedIRDirectUnsignedPrintfMethod(r.q, stringer.Type())
	c, ok3 := typedIRDirectUnsignedPrintfMethod(r.q, formatter.Type())
	if !ok || !ok2 || !ok3 {
		return "", false
	}
	return fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }", irStdMethod(a), irStdMethod(b), irStdMethod(c)), true
}

type typedIRDirectUnsignedPrintfRow struct {
	old, new string
	start    int
}
type typedIRDirectUnsignedPrintfSite struct {
	proof                    *typedIRDirectUnsignedPrintfProof
	prelude, box, pack, call typedIRDirectUnsignedPrintfRow
}
type typedIRDirectUnsignedPrintfFrame struct {
	owner          *typedIRDirectUnsignedPrintfEmission
	fn             *IRFunction
	sites          []*typedIRDirectUnsignedPrintfSite
	rendered, path string
	bodyStart      int
}

func (plan *typedIRDirectUnsignedPrintfEmission) frameProfile(e irRustEmitter) bool {
	return plan != nil && e.directUnsignedPrintf == plan && plan.p == e.p && plan.q == e.interfaces && plan.q != nil && plan.q.processStreams == nil && e.fn != nil &&
		e.identityPaths == nil && e.projectedArrayReads == nil && e.byteSkip == nil && e.byteCapture == nil && e.byteRegion == nil && e.readonlyPointerFormals == nil &&
		e.privatePointerLocals == nil && e.privateCallableLocals == nil && e.sharedPointers == nil && e.regionProof == nil &&
		!e.parentHeader && !e.ordinaryRegion && !e.compoundChannelBox && !e.complexScalars && len(e.complexFmtBoxes[e.fn]) == 0 &&
		e.recoverPlan == nil && e.fmtRecovery == nil && e.recoverInterfaceEmission == nil && e.negativeShift == nil &&
		e.recursiveSlices == nil && e.recursiveCallables == nil && e.frozenArrays == nil && e.sharedScalarArrays == nil &&
		e.archiveLibrary == nil && e.archiveRunnable == nil && e.ordinaryResource == nil && e.privateAppend == nil && e.privateAppendPhases == nil &&
		!e.readableLocals && e.readableSSA == nil && e.readableSlots == nil && e.localTemplate == nil &&
		e.focusedLocalFragment == nil && e.focusedMethodBinarySearch == nil && e.focusedEndianAppend == nil && e.focusedEndianRead == nil &&
		e.focusedScalarStock == nil && e.focusedFunctionClosure == nil && e.focusedClosureNilPredicate == nil && e.focusedRootCutFragment == nil
}

func typedIRDirectUnsignedPrintfSiteRows(e irRustEmitter, r *typedIRDirectUnsignedPrintfProof, stage typedIRDirectUnsignedPrintfStage) (*typedIRDirectUnsignedPrintfSite, bool) {
	if r == nil || r.p != e.p || r.q != e.interfaces || r.frame != e.fn || !r.revalidate() {
		return nil, false
	}
	sample, box, pack := e.value(r.sample.op.Results[0]), e.value(r.box.op.Results[0]), e.value(r.pack.op.Results[0])
	rt, err := e.rustType(r.pack.op.Type)
	if err != nil || rt != "crate::go_memory::Slice<crate::go_interface::InterfaceValue>" {
		return nil, false
	}
	z, err := e.zero(r.pack.op.Type)
	if err != nil || z != "<"+rt+">::default()" {
		return nil, false
	}
	// Exactly the checked legacy, method-free uint64 box renderer. The
	// existing interned concrete type is rejoined; no q.Box invocation.
	n := len(e.p.Types)
	boxExpr, err := e.interfaceBoxExpression(&typedIRInterfaceBox{Source: types.Typ[types.Uint64], Target: types.Universe.Lookup("any").Type(), Dynamic: r.dynamic}, sample, false)
	if err != nil || len(e.p.Types) != n || boxExpr == "" {
		return nil, false
	}
	keys, ok := typedIRDirectUnsignedPrintfKeys(r)
	if !ok {
		return nil, false
	}
	pieces := typedIRFmtRustPieces(r.pieces)
	oldPrefix := "crate::go_fmt_scalar::print_discard(&((" + pack + ").clone()).to_vec(),"
	suffix := ").expect(\"checked Go scalar fmt domain\");\n"
	row := func(a, b string) typedIRDirectUnsignedPrintfRow {
		return typedIRDirectUnsignedPrintfRow{old: a, new: b, start: -1}
	}
	out := &typedIRDirectUnsignedPrintfSite{proof: r,
		prelude: row("let mut "+pack+": "+rt+" = "+z+";\n", "let mut "+pack+": [crate::go_interface::InterfaceValue;1] = [crate::go_interface::InterfaceValue::nil()];\n"),
		box:     row(box+" = "+boxExpr+";\n", box+" = "+boxExpr+";\n"),
		pack:    row(pack+" = { let __rg_composite: "+rt+" = crate::go_memory::Slice::make(1, 1); __rg_composite.set(0, ("+box+").clone()); __rg_composite };\n\n", pack+" = [("+box+").clone()];\n\n"),
		call:    row(oldPrefix+pieces+","+keys+suffix, "crate::go_fmt_scalar::print_discard(&"+pack+".clone(),"+pieces+","+keys+suffix),
	}
	if stage == typedIRDirectUnsignedPrintfDirect {
		out.box.new = "// Checked private scalar formatter: no boxed observation.\n"
		out.pack.new = "// Checked private variadic pack: no escaped storage.\n\n"
		out.call.new = "crate::go_fmt_scalar::print_discard_unsigned_decimal(" + sample + "," + pieces + suffix
	}
	// Seal deep copies of all five original typed instruction rows. The
	// source receipt itself keeps actual checked objects, not a new graph.
	copyProof := *r
	for _, x := range []*typedIRNumErrorTupleSite{&copyProof.call, &copyProof.format, &copyProof.sample, &copyProof.box, &copyProof.pack} {
		x.op = typedIRInterfaceInventoryCloneInstruction(x.op)
	}
	// The only admitted symbol place has an empty field path; retain the exact nil/empty identity.
	out.proof = &copyProof
	return out, true
}

func (plan *typedIRDirectUnsignedPrintfEmission) prepareFrame(e irRustEmitter, ownedString *typedIRLastUseStringEmission) (*typedIRDirectUnsignedPrintfFrame, error) {
	if !plan.frameProfile(e) || ownedString != nil {
		return nil, nil
	}
	fr := &typedIRDirectUnsignedPrintfFrame{owner: plan, fn: e.fn, bodyStart: -1}
	claimed := map[IRValueID]bool{}
	for _, b := range e.fn.Blocks[1:] {
		for _, op := range b.Instrs {
			r := typedIRDirectUnsignedPrintfSource(plan.q, e.fn, op)
			if r == nil {
				continue
			}
			if len(fr.sites) >= 8 {
				return nil, nil
			}
			for _, v := range []IRValueID{r.format.op.Results[0], r.sample.op.Results[0], r.box.op.Results[0], r.pack.op.Results[0]} {
				if claimed[v] {
					return nil, fmt.Errorf("overlapping checked scalar formatter rows")
				}
				claimed[v] = true
			}
			site, ok := typedIRDirectUnsignedPrintfSiteRows(e, r, plan.stage)
			if !ok {
				return nil, fmt.Errorf("different checked scalar formatter legacy renderer")
			}
			fr.sites = append(fr.sites, site)
		}
	}
	if len(fr.sites) == 0 {
		return nil, nil
	}
	if verifyTypedIR(plan.p) != nil || plan.p.checkSourceSnapshot() != nil {
		return nil, fmt.Errorf("different scalar formatter source or IR")
	}
	return fr, nil
}
func (r *typedIRDirectUnsignedPrintfRow) record(start int, raw string) error {
	if start < 0 || r.start >= 0 || raw != r.old {
		return fmt.Errorf("different actual scalar formatter physical row")
	}
	r.start = start
	return nil
}
func (fr *typedIRDirectUnsignedPrintfFrame) recordPrelude(e irRustEmitter, id IRValueID, start int, raw string) error {
	if fr == nil {
		return nil
	}
	if !fr.owner.frameProfile(e) || fr.fn != e.fn {
		return fmt.Errorf("different actual scalar formatter prelude owner")
	}
	for _, s := range fr.sites {
		if s.proof.pack.op.Results[0] == id {
			return s.prelude.record(start, raw)
		}
	}
	return nil
}
func (fr *typedIRDirectUnsignedPrintfFrame) record(e irRustEmitter, i IRInstr, start int, raw string) error {
	if fr == nil {
		return nil
	}
	if !fr.owner.frameProfile(e) || fr.fn != e.fn {
		return fmt.Errorf("different actual scalar formatter instruction owner")
	}
	for _, s := range fr.sites {
		for _, x := range []struct {
			site typedIRNumErrorTupleSite
			row  *typedIRDirectUnsignedPrintfRow
		}{{s.proof.box, &s.box}, {s.proof.pack, &s.pack}, {s.proof.call, &s.call}} {
			if e.block != x.site.block || e.instructionIndex != x.site.row {
				continue
			}
			if !reflect.DeepEqual(i, x.site.op) {
				return fmt.Errorf("different actual scalar formatter instruction")
			}
			return x.row.record(start, raw)
		}
	}
	return nil
}

// Capture old full emitter bytes once before changing any representation.
// The original instruction/effect ordering and all unselected source rows
// stay intact. Offsets are from the same ordinary body, not a text search.
func (fr *typedIRDirectUnsignedPrintfFrame) finish(e irRustEmitter, raw string) (string, error) {
	if fr == nil {
		return raw, nil
	}
	fail := func() (string, error) { return "", fmt.Errorf("different actual scalar formatter body transaction") }
	p := fr.owner
	if !p.frameProfile(e) || e.fn != fr.fn || p.used[fr.fn] != nil || len(fr.sites) == 0 || verifyTypedIR(p.p) != nil || p.p.checkSourceSnapshot() != nil {
		return fail()
	}
	var rows []*typedIRDirectUnsignedPrintfRow
	for _, s := range fr.sites {
		now, ok := typedIRDirectUnsignedPrintfSiteRows(e, s.proof, p.stage)
		if !ok {
			return fail()
		}
		before := []*typedIRDirectUnsignedPrintfRow{&s.prelude, &s.box, &s.pack, &s.call}
		fresh := []*typedIRDirectUnsignedPrintfRow{&now.prelude, &now.box, &now.pack, &now.call}
		if s.prelude.start >= s.box.start || s.box.start >= s.pack.start || s.pack.start >= s.call.start {
			return fail()
		}
		for j, x := range before {
			if j >= 2 && before[j-1].start+len(before[j-1].old) != x.start {
				return fail()
			}
			if x.old != fresh[j].old || x.new != fresh[j].new || x.start < 0 || x.start > len(raw) || len(x.old) > len(raw)-x.start ||
				raw[x.start:x.start+len(x.old)] != x.old {
				return fail()
			}
			rows = append(rows, x)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].start < rows[j].start })
	var out strings.Builder
	var afterStarts []int
	last := 0
	for _, x := range rows {
		if x.start < last {
			return fail()
		}
		out.WriteString(raw[last:x.start])
		afterStarts = append(afterStarts, out.Len())
		out.WriteString(x.new)
		last = x.start + len(x.old)
	}
	out.WriteString(raw[last:])
	after := out.String()
	inverse := after
	for j := len(rows) - 1; j >= 0; j-- {
		x, at := rows[j], afterStarts[j]
		if at < 0 || at > len(inverse) || len(x.new) > len(inverse)-at || inverse[at:at+len(x.new)] != x.new {
			return fail()
		}
		inverse = inverse[:at] + x.old + inverse[at+len(x.new):]
	}
	if inverse != raw {
		return fail()
	}
	fr.rendered = after
	p.used[fr.fn] = fr
	return after, nil
}

func (plan *typedIRDirectUnsignedPrintfEmission) recordBody(f *IRFunction, path string, start int, raw string) error {
	if plan == nil || plan.used[f] == nil {
		return nil
	}
	fr := plan.used[f]
	if fr.fn != f || fr.owner != plan || fr.bodyStart != -1 || start < 0 || f.File == 0 || int(f.File) >= len(plan.p.Files) ||
		path != "src/go/"+strings.TrimSuffix(plan.p.Files[f.File].Path, ".go")+".rs" || raw != fr.rendered || raw == "" {
		return fmt.Errorf("different actual scalar formatter final function body")
	}
	fr.path, fr.bodyStart = path, start
	return nil
}

func (plan *typedIRDirectUnsignedPrintfEmission) finish(e irRustEmitter, out map[string][]byte) error {
	if plan == nil || len(plan.used) == 0 {
		return nil
	}
	if e.directUnsignedPrintf != plan || e.p != plan.p || e.interfaces != plan.q || verifyTypedIR(plan.p) != nil || plan.p.checkSourceSnapshot() != nil ||
		!bytes.Equal(out[typedIRDirectUnsignedPrintfRuntimeKey], plan.asset) {
		return fmt.Errorf("different actual scalar formatter asset transaction")
	}
	for f, fr := range plan.used {
		body := out[fr.path]
		if f != fr.fn || fr.owner != plan || len(fr.sites) == 0 || fr.bodyStart < 0 || fr.bodyStart > len(body) || len(fr.rendered) > len(body)-fr.bodyStart ||
			string(body[fr.bodyStart:fr.bodyStart+len(fr.rendered)]) != fr.rendered {
			return fmt.Errorf("different completed scalar formatter owner")
		}
		for _, s := range fr.sites {
			if !s.proof.revalidate() {
				return fmt.Errorf("different actual final scalar formatter source receipt")
			}
		}
	}
	if plan.stage == typedIRDirectUnsignedPrintfPack {
		return nil
	}
	if plan.stage != typedIRDirectUnsignedPrintfDirect {
		return fmt.Errorf("invalid scalar formatter stage")
	}
	after, ok := typedIRDirectUnsignedPrintfRuntime(plan.asset)
	if !ok {
		return fmt.Errorf("different actual scalar formatter runtime derivation")
	}
	out[typedIRDirectUnsignedPrintfRuntimeKey] = after
	return nil
}
