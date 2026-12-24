package compiler

import (
    "fmt"
    "go/token"
    "go/types"
    "reflect"
)

// A capacity-blind receipt proves only that this actual call result's
// backing capacity cannot affect the admitted program's ordinary value
// behavior. It neither chooses nor predicts the Go compiler's physical
// stack/heap allocation or allocator size classes. The provider still
// authenticates the particular call and nil/length/element semantics.
type typedIRCapacityBlindSliceUse struct {
    Block IRBlockID
    Instruction int
    Operand IRValueID
    Op IROp
    Place IRPlaceID
}

type typedIRCapacityBlindSliceReceipt struct {
    program *IRProgram
    function *IRFunction
    block IRBlockID
    instruction int
    result IRValueID
    values []IRValueID
    ranges []IRValueID
    slots []IRSymbolID
    places []IRPlaceID
    uses []typedIRCapacityBlindSliceUse
}

func (r *typedIRCapacityBlindSliceReceipt) same(s *typedIRCapacityBlindSliceReceipt) bool {
    return r != nil && s != nil && r.program == s.program && r.function == s.function &&
        r.block == s.block && r.instruction == s.instruction && r.result == s.result &&
        reflect.DeepEqual(r.values, s.values) && reflect.DeepEqual(r.ranges, s.ranges) &&
        reflect.DeepEqual(r.slots, s.slots) && reflect.DeepEqual(r.places, s.places) &&
        reflect.DeepEqual(r.uses, s.uses)
}

// A provider may supply an independently authenticated terminal observer.
// It must prove EVERY occurrence of operand in this physical instruction
// and EVERY use of any derived carrier (including a boxed/packed value),
// without capacity observation, retention or escape. A false answer is not
// a grant. In particular no IRBox or arbitrary call is intrinsically safe.
// The provider must repeat its own proof when revalidating this receipt.
type typedIRCapacityBlindObserver func(*IRFunction, IRBlockID, int, IRValueID) (bool, error)

func typedIRProveSliceCapacityBlind(p *IRProgram, f *IRFunction, block IRBlockID, index int, result IRValueID, observer typedIRCapacityBlindObserver) (*typedIRCapacityBlindSliceReceipt, error) {
    fail := func(reason string) (*typedIRCapacityBlindSliceReceipt, error) {
        return nil, fmt.Errorf("slice capacity observation not proved absent: %s", reason)
    }
    if p == nil || f == nil || f.Symbol == 0 || p.Function(f.Symbol) != f ||
        block == 0 || int(block) >= len(f.Blocks) || f.Blocks[block].ID != block ||
        index < 0 || index >= len(f.Blocks[block].Instrs) {
        return fail("missing actual call result")
    }
    call := f.Blocks[block].Instrs[index]
    if call.Op != IRCall {
        return fail("producer is not the selected actual call")
    }
    receipt := &typedIRCapacityBlindSliceReceipt{program:p,function:f,block:block,instruction:index,result:result}
    if result == 0 {
        if len(call.Results) != 0 { return fail("discarded result differs from actual call") }
        return receipt, nil
    }
    if len(call.Results) != 1 || call.Results[0] != result {
        return fail("expected one actual slice result")
    }
    valueType := func(v IRValueID) types.Type {
        if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v { return nil }
        id := f.Values[v].Type
        if id == 0 || int(id) >= len(p.Types) || p.Types[id].ID != id { return nil }
        return p.Types[id].Go
    }
    typeAt := func(id IRTypeID) types.Type {
        if id == 0 || int(id) >= len(p.Types) || p.Types[id].ID != id { return nil }
        return p.Types[id].Go
    }
    slice := func(t types.Type) *types.Slice {
        if t == nil { return nil }
        s, _ := t.Underlying().(*types.Slice)
        return s
    }
    basic := func(t types.Type, k types.BasicKind) bool {
        if t == nil { return false }
        x, ok := t.Underlying().(*types.Basic)
        return ok && x.Kind() == k
    }
    actualSlice := slice(valueType(result))
    if actualSlice == nil { return fail("actual result is not a slice") }
    sameElement := func(t types.Type) bool {
        x := slice(t)
        return x != nil && types.Identical(x.Elem(),actualSlice.Elem())
    }
    defs := map[IRValueID]int{}
    for bi := 1; bi < len(f.Blocks); bi++ {
        b := f.Blocks[bi]
        if b.ID != IRBlockID(bi) { return fail("invalid actual block identity") }
        for _, i := range b.Instrs {
            for _, v := range i.Results {
                if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v {
                    return fail("invalid actual SSA result")
                }
                defs[v]++
            }
        }
    }
    if defs[result] != 1 { return fail("nonunique producer result") }
    has := func(xs []IRSymbolID, id IRSymbolID) bool {
        for _, x := range xs { if x == id { return true } }
        return false
    }
    getPlace := func(id IRPlaceID) (IRPlace,bool) {
        if id == 0 || int(id) >= len(f.Places) || f.Places[id].ID != id { return IRPlace{},false }
        return f.Places[id],true
    }
    directSlot := func(id IRPlaceID) (IRSymbolID,bool) {
        x, ok := getPlace(id)
        if !ok || x.Kind != IRPlaceSymbol || x.Symbol == 0 || int(x.Symbol) >= len(p.Symbols) ||
            x.Base != 0 || x.Index != 0 || x.Parent != 0 || len(x.Field) != 0 { return 0,false }
        s := p.Symbols[x.Symbol]
        return x.Symbol, s.ID == x.Symbol && x.Type == s.Type && sameElement(typeAt(x.Type))
    }
    privateSlot := func(id IRSymbolID) bool {
        s := p.Symbols[id]
        if s.Kind != IRSymbolVar || s.Global || s.External || s.Package != f.Package ||
            !has(f.Locals,id) || has(f.Params,id) || has(f.Results,id) || f.Receiver == id ||
            has(f.Captures,id) || has(f.CapturedCells,id) { return false }
        for _, other := range p.Functions {
            if other == nil { return false }
            if other == f { continue }
            if has(other.Locals,id) || has(other.Params,id) || has(other.Results,id) ||
                has(other.Captures,id) || has(other.CapturedCells,id) || other.Receiver == id ||
                other.Symbol == id { return false }
            for _, place := range other.Places {
                if place.Symbol == id { return false }
            }
            for _, b := range other.Blocks {
                for _, i := range b.Instrs { if i.Symbol == id { return false } }
            }
        }
        return true
    }
    values := map[IRValueID]bool{result:true}
    slots := map[IRSymbolID]bool{}
    ranges := map[IRValueID]bool{}
    // Conservative may-flow through private header cells over the full
    // CFG, including loops, branches and dead physical instructions.
    // A later overwriting store never kills the taint.
    for changed := true; changed; {
        changed = false
        addValue := func(v IRValueID) bool {
            if !sameElement(valueType(v)) || defs[v] != 1 { return false }
            if !values[v] { values[v] = true; changed = true }
            return true
        }
        for bi := 1; bi < len(f.Blocks); bi++ {
            for _, i := range f.Blocks[bi].Instrs {
                switch i.Op {
                case IRStore:
                    if len(i.Inputs) != 1 || !values[i.Inputs[0]] || len(i.Places) != 1 { continue }
                    id, ok := directSlot(i.Places[0])
                    if !ok { continue } // the exhaustive use check below refuses non-slot stores
                    if !privateSlot(id) { return fail("header store is not private to the actual function") }
                    if !types.Identical(valueType(i.Inputs[0]),typeAt(p.Symbols[id].Type)) {
                        return fail("different private header store type")
                    }
                    if !slots[id] { slots[id] = true; changed = true }
                case IRLoad:
                    if len(i.Places) != 1 { continue }
                    id, ok := directSlot(i.Places[0])
                    if !ok || !slots[id] { continue }
                    if len(i.Inputs) != 0 || len(i.Results) != 1 || !addValue(i.Results[0]) ||
                        !types.Identical(valueType(i.Results[0]),typeAt(p.Symbols[id].Type)) {
                        return fail("different private header load")
                    }
                case IRConvert:
                    if len(i.Inputs) != 1 || !values[i.Inputs[0]] { continue }
                    if len(i.Results) != 1 || len(i.Places) != 0 ||
                        !addValue(i.Results[0]) ||
                        !types.ConvertibleTo(valueType(i.Inputs[0]),valueType(i.Results[0])) {
                        return fail("conversion is not a same-element slice header")
                    }
                }
            }
        }
    }
    rangeInit := func(i IRInstr) bool {
        if i.Op != IRRangeInit || len(i.Inputs) != 1 || !values[i.Inputs[0]] ||
            len(i.Results) != 1 || len(i.Places) != 0 || i.Index != 2 ||
            i.Type == 0 || int(i.Type) >= len(p.Types) { return false }
        v := i.Results[0]
        if v == 0 || int(v) >= len(f.Values) || defs[v] != 1 || f.Values[v].Type != i.Type {
            return false
        }
        t := p.Types[i.Type]
        return t.ID == i.Type && t.Kind == IRTypeRangeState &&
            t.RangeSource == f.Values[i.Inputs[0]].Type &&
            basic(typeAt(t.RangeKey),types.Int) &&
            types.Identical(typeAt(t.RangeValue),actualSlice.Elem())
    }
    for bi := 1; bi < len(f.Blocks); bi++ {
        for _, i := range f.Blocks[bi].Instrs {
            if rangeInit(i) { ranges[i.Results[0]] = true }
        }
    }
    headerPlaces := map[IRPlaceID]bool{}
    elementPlaces := map[IRPlaceID]bool{}
    for pi := 1; pi < len(f.Places); pi++ {
        x := f.Places[pi]
        if x.ID != IRPlaceID(pi) { return fail("invalid actual Place identity") }
        if values[x.Index] || ranges[x.Index] || ranges[x.Base] { return fail("header/range state used as another place operand") }
        if slots[x.Symbol] {
            id, ok := directSlot(x.ID)
            if !ok || id != x.Symbol { return fail("private header has a projected place") }
            headerPlaces[x.ID] = true
        }
        if values[x.Base] {
            if x.Kind != IRPlaceIndex || x.Parent != 0 || x.Symbol != 0 || len(x.Field) != 0 ||
                !types.Identical(typeAt(x.Type),actualSlice.Elem()) ||
                valueType(x.Index) == nil {
                return fail("header has a non-index place use")
            }
            // Slice indexing has a checked current-length bound. The
            // ordinary slice index backend (not a cap-based reslice)
            // uses this exact sampled slice header.
            key,ok:=valueType(x.Index).Underlying().(*types.Basic)
            if !ok || key.Info() & types.IsInteger == 0 { return fail("invalid slice index type") }
            elementPlaces[x.ID] = true
        }
    }
    for _, x := range f.Places {
        if headerPlaces[x.Parent] || elementPlaces[x.Parent] {
            return fail("nested/addressable projection from tracked place")
        }
    }
    rangeNext := func(i IRInstr) bool {
        if i.Op != IRRangeNext || len(i.Inputs) != 1 || !ranges[i.Inputs[0]] ||
            len(i.Results) != 3 || len(i.Places) != 0 || i.Index != 2 ||
            i.Type != f.Values[i.Inputs[0]].Type { return false }
        return basic(valueType(i.Results[0]),types.Bool) && basic(valueType(i.Results[1]),types.Int) &&
            types.Identical(valueType(i.Results[2]),actualSlice.Elem())
    }
    for bi := 1; bi < len(f.Blocks); bi++ {
        b := f.Blocks[bi]
        for ii, i := range b.Instrs {
            loc := IRBlockID(bi)
            if values[i.Callee] || ranges[i.Callee] { return fail("header or range state escapes through callee") }
            if slots[i.Symbol] && i.Op != IRDeclare { return fail("unproved symbolic private header use") }
            for _, id := range i.Places {
                if !headerPlaces[id] && !elementPlaces[id] { continue }
                if len(i.Places) != 1 ||
                    !(i.Op == IRLoad && len(i.Inputs) == 0 && len(i.Results) == 1 ||
                      i.Op == IRStore && len(i.Inputs) == 1 && len(i.Results) == 0) {
                    return fail("address, capture or other unproved tracked place use")
                }
                x, _ := getPlace(id)
                if i.Op == IRLoad && !types.Identical(valueType(i.Results[0]),typeAt(x.Type)) ||
                    i.Op == IRStore && !types.Identical(valueType(i.Inputs[0]),typeAt(x.Type)) {
                    return fail("different tracked place access type")
                }
                if headerPlaces[id] && i.Op == IRLoad && !values[i.Results[0]] {
                    return fail("missing propagated header load")
                }
                receipt.uses = append(receipt.uses,typedIRCapacityBlindSliceUse{Block:loc,Instruction:ii,Op:i.Op,Place:id})
            }
            observed := map[IRValueID]bool{}
            for _, v := range i.Inputs {
                if ranges[v] {
                    if !rangeNext(i) { return fail("range state escapes its actual continuation") }
                } else if values[v] {
                    allowed := false
                    switch i.Op {
                    case IRStore:
                        allowed = len(i.Inputs)==1 && len(i.Places)==1 && headerPlaces[i.Places[0]]
                    case IRConvert:
                        allowed = len(i.Inputs)==1 && len(i.Results)==1 && values[i.Results[0]]
                    case IRLen:
                        allowed = len(i.Inputs)==1 && len(i.Results)==1 && len(i.Places)==0 && basic(valueType(i.Results[0]),types.Int)
                    case IRIsNil:
                        allowed = len(i.Inputs)==1 && len(i.Results)==1 && len(i.Places)==0 &&
                            (i.Token==token.EQL || i.Token==token.NEQ) && basic(valueType(i.Results[0]),types.Bool)
                    case IRRangeInit:
                        allowed = rangeInit(i)
                    // Only an independently authenticated provider may
                    // prove that a call or a boxed carrier is consumed
                    // without observing capacity or retaining the header.
                    case IRCall, IRBox:
                        if observer != nil {
                            if observed[v] { allowed = true } else {
                                var err error
                                allowed,err=observer(f,loc,ii,v)
                                if err!=nil{return nil,err}
                                if allowed{observed[v]=true}
                            }
                        }
                    }
                    if !allowed { return fail(fmt.Sprintf("unproved slice use op %d at block %d instruction %d",i.Op,bi,ii)) }
                } else { continue }
                receipt.uses = append(receipt.uses,typedIRCapacityBlindSliceUse{Block:loc,Instruction:ii,Operand:v,Op:i.Op})
            }
        }
        for _, v := range b.Term.Inputs {
            if values[v] || ranges[v] { return fail("slice header or range state escapes through terminator") }
        }
    }
    for vi := 1; vi < len(f.Values); vi++ {
        v := IRValueID(vi)
        if values[v] { receipt.values = append(receipt.values,v) }
        if ranges[v] { receipt.ranges = append(receipt.ranges,v) }
    }
    for si := 1; si < len(p.Symbols); si++ {
        id := IRSymbolID(si)
        if slots[id] { receipt.slots = append(receipt.slots,id) }
    }
    for pi := 1; pi < len(f.Places); pi++ {
        id := IRPlaceID(pi)
        if headerPlaces[id] || elementPlaces[id] { receipt.places = append(receipt.places,id) }
    }
    return receipt,nil
}
