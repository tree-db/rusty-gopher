package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"testing"
)

// Real ordinary source/IR stock preparation first; no fake owner or
// fixture-only emission route. No emission or target timing in this proof.
func TestTypedIRDirectUnsignedPrintfSourceAndCopiedReceipts(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p := readableStraightActualSource(t, `package main
import printer "fmt"
func report(left,right uint64){
 { x:=left; printer.Printf("inside:%d\n",x) }
 x:=right
 printer.Printf("outside:%d\n",x)
 printer.Printf("formal:%d\n",left)
 printer.Printf("\xff\x00:%d\n",right)
}
func main(){
 report(0,^uint64(0))
 v:=uint64(42)
 printer.Printf("entry:%d\n",v)
}
`)
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || stock == nil || !stock.matches(p, q) || verifyTypedIR(p) != nil {
		t.Fatal("actual ordinary checked formatter", err)
	}
	f := readableStraightActualFunction(t, p, "report")
	entry := readableStraightActualFunction(t, p, "main")
	find := func(frame *IRFunction, want string) *typedIRDirectUnsignedPrintfProof {
		t.Helper()
		var r *typedIRDirectUnsignedPrintfProof
		for _, block := range frame.Blocks[1:] {
			for _, i := range block.Instrs {
				x := typedIRDirectUnsignedPrintfSource(q, frame, i)
				if x == nil || constant.StringVal(x.format.op.Constant) != want {
					continue
				}
				if r != nil {
					t.Fatal("duplicate actual source site", want)
				}
				r = x
			}
		}
		if r == nil || !r.revalidate() {
			t.Fatal("missing exact final ordinary source site", want)
		}
		return r
	}
	beforeDynamic, beforeBoxes, beforePieces := len(q.dynamic), len(q.boxed), len(q.fmtPieces)
	inner := find(f, "inside:%d\n")
	outer := find(f, "outside:%d\n")
	formal := find(f, "formal:%d\n")
	raw := find(f, "\xff\x00:%d\n")
	root := find(entry, "entry:%d\n")
	if root.frame != entry || formal.frame != f || inner.frame != f || outer.frame != f ||
		inner.object == outer.object || inner.operand.Name != outer.operand.Name ||
		inner.place.Symbol == outer.place.Symbol || inner.sample.op.Type != outer.sample.op.Type ||
		root.dynamic != inner.dynamic || formal.dynamic != inner.dynamic || outer.dynamic != inner.dynamic || raw.dynamic != inner.dynamic ||
		len(q.dynamic) != beforeDynamic || len(q.boxed) != beforeBoxes || len(q.fmtPieces) != beforePieces {
		t.Fatal("different actual lexical/dynamic source roster")
	}
	// The inherited process-stream owner is deliberately outside this tier.
	// Even copied owner presence disqualifies fresh and previously sealed rows.
	if q.processStreams != nil {
		t.Fatal("ordinary fixture unexpectedly owns inherited process streams")
	}
	q.processStreams = &typedIRProcessStreams{}
	streamBad := typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	streamStale := outer.revalidate()
	q.processStreams = nil
	if streamBad != nil || streamStale || !outer.revalidate() {
		t.Fatal("copied inherited stream owner gained scalar formatter authority")
	}
	site := typedIRFmtSite{fn: f, format: outer.call.op.Inputs[0], pack: outer.call.op.Inputs[1], symbol: outer.call.op.Symbol}
	pieces := q.fmtPieces[site]
	stale := append([]typedIRFmtPiece(nil), pieces...)
	changed := false
	for j := range stale {
		if stale[j].index == 0 {
			stale[j].spec.verb = 'x'
			changed = true
		}
	}
	if !changed {
		t.Fatal("missing actual directive")
	}
	q.fmtPieces[site] = stale
	bad := typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	staleAccepted := outer.revalidate()
	q.fmtPieces[site] = pieces
	if bad != nil || staleAccepted || !outer.revalidate() {
		t.Fatal("copied formatter receipt gained authority")
	}

	// Source AST/checker pointer alone cannot substitute captured physical
	// source spelling, even if the original checker constant is retained.
	oldLiteral := outer.literal.Value
	outer.literal.Value = `"outsidE:%d\n"`
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	staleAccepted = outer.revalidate()
	outer.literal.Value = oldLiteral
	if bad != nil || staleAccepted || !outer.revalidate() {
		t.Fatal("copied same-span source literal")
	}
	selector := ast.Unparen(outer.sourceCall.Fun).(*ast.SelectorExpr)
	oldName := selector.Sel.Name
	selector.Sel.Name = "PrintX"
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	selector.Sel.Name = oldName
	if bad != nil || !outer.revalidate() {
		t.Fatal("copied canonical member spelling")
	}
	file := &p.Files[f.File]
	originalSource := file.Source
	if outer.sourceDigest != externalSHA(originalSource) || len(originalSource) == 0 {
		t.Fatal("missing original exact source digest")
	}
	copiedSource := append([]byte(nil), originalSource...)
	copiedSource[0] ^= 1
	file.Source = copiedSource
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	file.Source = originalSource
	if bad != nil || !outer.revalidate() {
		t.Fatal("copied captured-source bytes")
	}
	digest := outer.sourceDigest
	outer.sourceDigest = "different source"
	staleAccepted = outer.revalidate()
	outer.sourceDigest = digest
	if staleAccepted || !outer.revalidate() {
		t.Fatal("copied retained source digest")
	}

	// Actual physical same-type copied sampled symbol; not a mere altered
	// Rust string. Then retarget both checker Uses and physical slot to a
	// lexically non-enclosing same-name declaration which really existed.
	operand := outer.operand
	place := &f.Places[outer.sample.op.Places[0]]
	oldSymbol := place.Symbol
	place.Symbol = inner.place.Symbol
	copiedIR := verifyTypedIR(p)
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	place.Symbol = oldSymbol
	if bad != nil || copiedIR != nil || !outer.revalidate() {
		t.Fatal("copied actual sampled symbol", copiedIR)
	}

	oldUse := outer.source.Info.Uses[operand]
	if oldUse != outer.object || !typedIRPrivatePointerLocalLexical(outer.source, operand, outer.object) {
		t.Fatal("actual nearest source binding")
	}
	outer.source.Info.Uses[operand] = inner.object
	place.Symbol = inner.place.Symbol
	copiedIR = verifyTypedIR(p)
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	staleAccepted = outer.revalidate()
	place.Symbol = oldSymbol
	outer.source.Info.Uses[operand] = oldUse
	if copiedIR != nil || bad != nil || staleAccepted || !outer.revalidate() {
		t.Fatal("copied non-enclosing source declaration", copiedIR)
	}

	// Dynamic metadata or an equivalent bare spec cannot lend authority
	// without the real prepared ordinary source/stock transaction.
	oldBoxed := q.boxed[outer.dynamicID]
	q.boxed[outer.dynamicID] = false
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	q.boxed[outer.dynamicID] = oldBoxed
	if bad != nil || !outer.revalidate() {
		t.Fatal("copied missing prepared concrete box")
	}
	oldImport := q.standardUses[outer.source.Type][outer.canonical.Pkg()]
	q.standardUses[outer.source.Type][outer.canonical.Pkg()] = false
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	q.standardUses[outer.source.Type][outer.canonical.Pkg()] = oldImport
	if bad != nil || !outer.revalidate() {
		t.Fatal("missing actual direct stock import receipt")
	}

	// Independently valid same-type producer/pack shape, but its copied
	// literal and prepared pieces cannot replace the checked source.
	format := &f.Blocks[outer.format.block].Instrs[outer.format.row]
	orig := format.Constant
	newText := "different:%d\n"
	replacement, err := parseTypedIRFmtMode(newText, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	format.Constant = constant.MakeString(newText)
	q.fmtPieces[site] = replacement
	copiedIR = verifyTypedIR(p)
	bad = typedIRDirectUnsignedPrintfSource(q, f, outer.call.op)
	format.Constant = orig
	q.fmtPieces[site] = pieces
	if copiedIR != nil || bad != nil || !outer.revalidate() {
		t.Fatal("copied format literal/source", copiedIR)
	}
	if len(p.Compiler.files) != 0 || len(q.dynamic) != beforeDynamic || len(q.boxed) != beforeBoxes ||
		len(q.fmtPieces) != beforePieces || !reflect.DeepEqual(q.fmtPieces[site], pieces) || verifyTypedIR(p) != nil {
		t.Fatal("observational proof mutated ordinary plan/output")
	}
}

// Source-valid adjacent old stock formatting remains exactly outside
// this initial bare unsigned lexical source theorem. Require actual old
// stock preparation, so these are not merely preexisting refusals.
func TestTypedIRDirectUnsignedPrintfAdjacentOrdinarySource(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p := readableStraightActualSource(t, `package main
import "fmt"
type Count uint64
var ticks uint64
func next() uint64 { ticks++;return ticks }
func main(){
 x:=uint64(42)
 signed:=int(8)
 named:=Count(7)
 fmt.Printf("%02d",x)
 fmt.Printf("%[1]d",x)
 fmt.Printf("%v",x)
 fmt.Printf("%x",x)
 fmt.Printf("percent:%%:%d",x)
 fmt.Printf("%d:%d",x,x)
 fmt.Printf("%d",signed)
 fmt.Printf("%d",named)
 fmt.Printf("%d",uint64(9))
 fmt.Printf("%d",next())
 s:=fmt.Sprintf("%d",x)
 println(s)
}
`)
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || stock == nil || !stock.matches(p, q) || verifyTypedIR(p) != nil {
		t.Fatal("actual adjacent ordinary formatting stock", err)
	}
	f := readableStraightActualFunction(t, p, "main")
	calls := 0
	for _, block := range f.Blocks[1:] {
		for _, i := range block.Instrs {
			if i.Op != IRCall || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) {
				continue
			}
			fn, _ := p.Symbols[i.Symbol].Object.(*types.Func)
			if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" {
				continue
			}
			if _, ok := q.fmtPieces[typedIRFmtSite{fn: f, format: i.Inputs[0], pack: i.Inputs[1], symbol: i.Symbol}]; !ok {
				t.Fatal("missing actual old formatter site", fn.Name())
			}
			if fn.Name() != "Printf" && fn.Name() != "Sprintf" {
				t.Fatal("unexpected actual formatter", fn.Name())
			}
			calls++
			if r := typedIRDirectUnsignedPrintfSource(q, f, i); r != nil {
				t.Fatal("source adjacent formatter gained narrower receipt", fn.Name(), r.call.op.Span)
			}
		}
	}
	if calls != 11 || len(p.Compiler.files) != 0 {
		t.Fatal("different adjacent ordinary site roster", calls)
	}
	// Confirm the direct function AST really exists and its stateful call
	// was not replaced with a source constant in the selected test.
	next := readableStraightActualFunction(t, p, "next")
	if next.Body == nil || len(next.Body.List) != 2 {
		t.Fatal("original side-effect producer absent")
	}
	if _, ok := next.Body.List[0].(*ast.IncDecStmt); !ok {
		t.Fatal("original side-effect source absent")
	}
}
