package compiler

import (
	"fmt"
	"strings"
	"testing"
)

const typedIRImmediateFieldStoreAliasSource = `package main
type N struct{Next,Other *N}
type Wrap struct{*N}
func (a *N) link(b,c *N){
 a.Next=b
 b.Other=c
 a.Next.Next=b.Other
 a.Next.Other=nil
}
func identity(b *N)*N{return b}
func callStore(a,b *N){a.Next=identity(b)}
func exchange(a,b *N){a.Next,b.Next=b.Next,a.Next}
func throughAddress(a,b *N){p:=&a.Next;*p=b}
func promoted(a *Wrap,b *N){a.Next=b}
func deepRHS(a,b *N){a.Next=b.Next.Next}
func main(){
 a,b,c,d:=&N{},&N{},&N{},&N{}
 a.link(b,c)
 println(a.Next==b,b.Next==c,b.Other==nil)
 callStore(a,d)
 println(a.Next==d)
 a.Next=b;b.Next=c
 exchange(a,b)
 println(a.Next==c,b.Next==b)
 throughAddress(a,d)
 println(a.Next==d)
 w:=&Wrap{a}
 promoted(w,b)
 println(a.Next==b)
 b.Next=c;c.Next=d
 deepRHS(a,b)
 println(a.Next==d)
 s:=[]byte{2,3};n:=int(s[0]);for _,v:=range s{n+=int(v)}
 println(n)
}
`

func TestTypedIRImmediateFieldStoreAliasParity(t *testing.T) {
	typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-immediate-field-store",
		func(*testing.T) string { return typedIRImmediateFieldStoreAliasSource }, "", "true true true\ntrue\ntrue true\ntrue\ntrue\ntrue\n7\n")
}
func TestTypedIRImmediateFieldStoreScopeAndAssets(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		stores       int
	}{
		{"store-only", `package main
type N struct{Next *N}
func put(a,b *N){a.Next=b}
func main(){put(&N{},&N{});println(1)}
`, 1},
		{"store-with-old-field/direct/range-selectors", typedIRImmediateFieldStoreAliasSource, 8},
		{"actual-reduced-sibling-old", `package main
type N struct{Next *N}
func dormant(){if true{return};println(77)}
func put(a,b *N){a.Next=b}
func main(){dormant();put(&N{},&N{});println(1)}
`, 0},
		{"call-rhs-and-escaping-place-old", `package main
type N struct{Next *N}
func identity(p *N)*N{return p}
func late(p,q *N){p.Next=identity(q)}
func main(){p,q:=&N{},&N{};late(p,q);r:=&p.Next;*r=nil;println(1)}
`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := typedIRStringIndexTestProgram(t, tc.source)
			q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
			if err != nil || q == nil {
				t.Fatal("actual checked ordinary pointer Store source", err)
			}
			g := q.familyBindings.Graph
			if g.constantEarlyReturnProgram != p || !g.constantEarlyReturnOrdinaryGraph() || g.expanded != len(g.instances) {
				t.Fatal("missing actual ordinary graph identity")
			}
			reductions := 0
			for _, x := range g.instances {
				if x.constantEarlyReturn != nil {
					reductions++
					if x.Origin == nil || x.Origin.Name() != "dormant" {
						t.Fatal("different actual reduced sibling source")
					}
				}
			}
			wantReduced := 0
			if tc.name == "actual-reduced-sibling-old" {
				wantReduced = 1
			}
			if reductions != wantReduced {
				t.Fatal("different actual reduced-instance count", reductions, wantReduced)
			}
			e := irRustEmitter{p: p, interfaces: q}
			e.immediateSliceReads = newTypedIRImmediateSliceReadPlan(e)
			e.immediateFieldReads = newTypedIRImmediateFieldReadPlan(e)
			if (newTypedIRImmediateFieldStorePlan(e) != nil) != (wantReduced == 0) {
				t.Fatal("actual ordinary program metadata and actual reduction confused")
			}
			if wantReduced == 0 {
				foreign := *p
				g.constantEarlyReturnProgram = nil
				if newTypedIRImmediateFieldStorePlan(e) != nil {
					t.Fatal("missing actual ordinary graph owner admitted")
				}
				g.constantEarlyReturnProgram = &foreign
				if newTypedIRImmediateFieldStorePlan(e) != nil {
					t.Fatal("foreign copied ordinary graph owner admitted")
				}
				g.constantEarlyReturnProgram = p
				g.expanded--
				if newTypedIRImmediateFieldStorePlan(e) != nil {
					t.Fatal("incomplete ordinary graph admitted")
				}
				g.expanded++
				if newTypedIRImmediateFieldStorePlan(e) == nil {
					t.Fatal("restored actual ordinary graph no longer admitted")
				}
			}
			if err = emitTypedIR(p, q); err != nil {
				t.Fatal("actual ordinary Store emission", err)
			}
			body := string(p.Compiler.files["src/go/main.rs"])
			stores := len(typedIRImmediateFieldStoreRow.FindAllStringIndex(body, -1))
			if stores != tc.stores {
				t.Fatal("different actual immediate pointer Store census", stores, tc.stores)
			}
			reads := len(typedIRImmediateFieldReadRow.FindAllStringIndex(body, -1))
			direct := len(typedIRImmediateSliceReadRow.FindAllStringIndex(body, -1))
			steps := len(typedIRImmediateSliceRangeReadRow.FindAllStringIndex(body, -1))
			want := genericMemoryRuntime
			ok := true
			if direct != 0 || steps != 0 {
				want, ok = typedIRImmediateSliceReadRuntime(want)
				if !ok {
					t.Fatal("missing exact prior direct asset")
				}
			}
			if steps != 0 {
				want, ok = typedIRImmediateSliceRangeReadRuntime(want)
				if !ok {
					t.Fatal("missing exact prior range asset")
				}
			}
			if reads != 0 {
				want, ok = typedIRImmediateFieldReadRuntime(want)
				if !ok {
					t.Fatal("missing exact prior field-read asset")
				}
			}
			if stores != 0 {
				want, ok = typedIRImmediateFieldStoreRuntime(want)
				if !ok {
					t.Fatal("missing exact selected Store asset")
				}
			}
			if string(p.Compiler.files["src/go_memory.rs"]) != want {
				t.Fatal("different exact Store/no-demand predecessor asset")
			}
			if tc.name == "store-with-old-field/direct/range-selectors" {
				if reads == 0 || direct != 1 || steps != 1 {
					t.Fatal("missing actual prior independent read/range composition")
				}
				for _, f := range p.Functions {
					if f.Decl == nil || f.Decl.Name == nil {
						continue
					}
					n := f.Decl.Name.Name
					count := 0
					switch n {
					case "link":
						count = 4
					case "callStore", "exchange", "throughAddress", "promoted", "deepRHS":
					default:
						continue
					}
					e := irRustEmitter{p: p, fn: f, interfaces: q}
					marker := "pub fn " + e.unqualified(f.Symbol) + "("
					start := strings.Index(body, marker)
					if start < 0 || strings.Count(body, marker) != 1 {
						t.Fatal("missing actual Store control frame", n)
					}
					x := body[start:]
					if end := strings.Index(x[len(marker):], "\npub fn "); end >= 0 {
						x = x[:len(marker)+end]
					}
					if len(typedIRImmediateFieldStoreRow.FindAllStringIndex(x, -1)) != count {
						t.Fatal("different exact method/control Store census", n, count)
					}
					if n != "throughAddress" && n != "link" && !strings.Contains(x, ").store(") {
						t.Fatal("old effectful/unproved Store spelling lost", n)
					}
				}
			}
		})
	}
	direct, ok := typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
	if !ok {
		t.Fatal("missing direct predecessor")
	}
	ranged, ok := typedIRImmediateSliceRangeReadRuntime(direct)
	if !ok {
		t.Fatal("missing range predecessor")
	}
	for _, prior := range []string{genericMemoryRuntime, direct, ranged} {
		if _, ok := typedIRImmediateFieldStoreRuntime(prior); !ok {
			t.Fatal("missing exact ordinary Store predecessor")
		}
		read, ok := typedIRImmediateFieldReadRuntime(prior)
		if !ok {
			t.Fatal("missing field-read predecessor")
		}
		if _, ok := typedIRImmediateFieldStoreRuntime(read); !ok {
			t.Fatal("missing exact combined Store predecessor")
		}
		if _, ok := typedIRImmediateFieldStoreRuntime(read + "\n"); ok {
			t.Fatal("changed prior asset admitted")
		}
	}
}

func TestTypedIRImmediateFieldStoreCopiedSourceRetargetRefuses(t *testing.T) {
	const source = `package main
type N struct{Next,Other *N}
func put(p,q *N){p.Next.Other=q.Next;_= &q.Other}
func main(){p,q:=&N{Next:&N{}},&N{Next:&N{}};put(p,q)}
`
	p := typedIRStringIndexTestProgram(t, source)
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil {
		t.Fatal("actual checked copied Store source", err)
	}
	var f *IRFunction
	for _, r := range p.Functions {
		if r.Decl != nil && r.Decl.Name.Name == "put" {
			f = r
		}
	}
	if f == nil || len(f.Params) != 2 {
		t.Fatal("missing actual same-typed source formals")
	}
	var block IRBlockID
	at := -1
	var address *IRInstr
	for _, b := range f.Blocks[1:] {
		for j := range b.Instrs {
			op := &f.Blocks[b.ID].Instrs[j]
			if op.Op == IRStore && len(op.Places) == 1 && f.Places[op.Places[0]].Kind == IRPlaceField {
				if at >= 0 {
					t.Fatal("ambiguous actual chosen Store")
				}
				block = b.ID
				at = j
			}
			if op.Op == IRAddress && len(op.Places) == 1 && f.Places[op.Places[0]].Kind == IRPlaceField {
				address = op
			}
		}
	}
	if block == 0 || at < 4 || address == nil {
		t.Fatal("missing actual sampled nested Store and later address")
	}
	op := &f.Blocks[block].Instrs[at]
	field := &f.Places[op.Places[0]]
	parent := &f.Places[field.Parent]
	lhsRoot := &f.Blocks[block].Instrs[at-4]
	if lhsRoot.Op != IRLoad || len(lhsRoot.Places) != 1 || f.Places[lhsRoot.Places[0]].Symbol != f.Params[0] ||
		p.Symbols[f.Params[0]].Type != p.Symbols[f.Params[1]].Type || f.Values[parent.Base].Type != f.Values[op.Inputs[0]].Type {
		t.Fatal("different actual same-typed operands")
	}
	rootSlot := &f.Places[lhsRoot.Places[0]]
	allowed := func() bool {
		e := irRustEmitter{p: p, fn: f, interfaces: q, block: block, instructionIndex: at}
		e.immediateSliceReads = newTypedIRImmediateSliceReadPlan(e)
		e.immediateFieldReads = newTypedIRImmediateFieldReadPlan(e)
		e.immediateFieldStores = newTypedIRImmediateFieldStorePlan(e)
		if e.immediateFieldStores == nil {
			t.Fatal("missing actual ordinary Store scope")
		}
		old, handled, err := e.memoryPlaceStore(op.Places[0], "("+e.value(op.Inputs[0])+").clone()")
		if err != nil || !handled {
			t.Fatal("actual old field Store row", err)
		}
		code, ok := e.memoryImmediateFieldStore(*op, old)
		if ok && !strings.Contains(code, fmt.Sprintf("((%s).deref_place()).write_field_value", e.value(parent.Base))) {
			t.Fatal("different actual sampled Store producer")
		}
		return ok
	}
	if !allowed() {
		t.Fatal("original exact nested LHS and direct RHS Store refused")
	}
	check := func(name string, change, restore func()) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			change()
			defer restore()
			if err := verifyTypedIR(p); err != nil {
				t.Fatal("copied same-type operand/place must stay generically valid", err)
			}
			if allowed() {
				t.Fatal("copied Store acquired authority")
			}
		})
		if err := verifyTypedIR(p); err != nil || !allowed() {
			t.Fatal("restored actual Store source proof", err)
		}
	}
	idx := field.Field
	check("same-type-field-ordinal", func() { field.Field = []int{0} }, func() { field.Field = idx })
	savedSymbol := rootSlot.Symbol
	check("same-type-source-root", func() { rootSlot.Symbol = f.Params[1] }, func() { rootSlot.Symbol = savedSymbol })
	savedBase := parent.Base
	check("rhs-not-sampled-lhs-parent", func() { parent.Base = op.Inputs[0] }, func() { parent.Base = savedBase })
	savedInput := op.Inputs
	check("lhs-parent-not-rhs", func() { op.Inputs = []IRValueID{savedBase} }, func() { op.Inputs = savedInput })
	savedAddr := address.Places
	check("discarded-field-place-addressed", func() { address.Places = []IRPlaceID{field.ID} }, func() { address.Places = savedAddr })
}
