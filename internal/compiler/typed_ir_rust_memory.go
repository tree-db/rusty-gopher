package compiler

import (
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"strings"
)

// The generic Rust memory backend consumes only typed IR IDs, operation kinds,
// and evaluated values. It never reads source AST shapes, package names, or
// selected tests to decide an operation. The common emitter owns CFG order.
func (e irRustEmitter) memoryShape(id IRTypeID) (IRType, bool) {
	if e.p == nil {
		return IRType{}, false
	}
	for n := 0; n < len(e.p.Types); n++ {
		if id == 0 || int(id) >= len(e.p.Types) {
			return IRType{}, false
		}
		t := e.p.Types[id]
		if t.ID != id { return IRType{}, false }
		if t.Kind != IRTypeNamed {
			return t, true
		}
		id = t.Underlying
	}
	return IRType{}, false
}

func (e irRustEmitter) memoryRecordName(id IRTypeID) string {
	return fmt.Sprintf("Record_%d", id)
}

func (e irRustEmitter) memoryFieldName(index int, goName string) string {
	return fmt.Sprintf("f_%d_%s", index, name(goName))
}

func (e irRustEmitter) memoryType(id IRTypeID) (string, bool, error) {
    if group:=e.waitGroupOwner();group!=nil{
        if group.localRecordType(e.p,id){return "std::sync::Arc<(std::sync::Mutex<i64>,std::sync::Condvar)>",true,nil}
        if group.pointerType(e.p,id){
            if group.local{return "Option<std::sync::Arc<(std::sync::Mutex<i64>,std::sync::Condvar)>>",true,nil}
            return "Option<&'static (std::sync::Mutex<i64>,std::sync::Condvar)>",true,nil
        }
    }
	if _,ok:=e.recursiveSliceMember(id);ok{return e.recursiveSliceCarrier(id),true,nil}
	t, valid := e.memoryShape(id)
	if !valid {
		return "", true, fmt.Errorf("typed memory: invalid type ID %d", id)
	}
	nested := func(elem IRTypeID, template string) (string, bool, error) {
		ty, err := e.rustType(elem)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf(template, ty), true, nil
	}
	switch t.Kind {
	case IRTypePointer:
		return nested(t.Elem, e.pointerCarrier()+"<%s>")
	case IRTypeSlice:
		return nested(t.Elem, "crate::go_memory::Slice<%s>")
	case IRTypeChan:
		if _,err:=e.checkedChannelType(id);err!=nil{return "",true,err}
		return nested(t.Elem, "crate::go_channel::Chan<%s>")
	case IRTypeArray:
		if t.Len < 0 {
			return "", true, fmt.Errorf("typed memory: negative array length")
		}
		return nested(t.Elem, fmt.Sprintf("crate::go_memory::Array<%%s, %d>", t.Len))
	case IRTypeStruct:
		return "crate::go_memory_types::" + e.memoryRecordName(id), true, nil
	case IRTypeMap:
		return e.memoryMapType(t)
	case IRTypeRangeState:
		return e.memoryRangeType(t)
	case IRTypeBasic:
		if e.p.Types[id].Kind == IRTypeNamed {
			// Go nominal identity remains distinct in IR. A defined scalar
			// shares its concrete value representation, not its method set.
			ty, err := e.rustType(t.ID)
			return ty, true, err
		}
	}
	return "", false, nil
}

// A record's fields come from the instantiated typed struct. Generated
// record values use fieldwise Clone/Default. Comparison is deliberately not
// derived: the typed equality lowering owns the comparable-field proof,
// including dynamic interface and pointer semantics.
func (e irRustEmitter) memoryRecordDecl(id IRTypeID) (string, bool, error) {
	if e.interfaces!=nil&&e.interfaces.stock!=nil&&e.interfaces.stock.atomics!=nil{
		if code,handled,err:=e.interfaces.stock.atomics.pointerRecordDecl(e,id);handled||err!=nil{return code,handled,err}
	}
    if e.sharedPointers!=nil&&e.sharedPointers.region.record(id){return e.parentOrdinaryRegion().memoryRecordDecl(id)}
	t, valid := e.memoryShape(id)
	if !valid || t.Kind != IRTypeStruct {
		return "", false, nil
	}
	if _, concrete := concreteGoMemoryLayout(e.p.Types[id].Go, types.SizesFor("gc", "amd64")); !concrete {
		return "", true, fmt.Errorf("typed memory: unresolved concrete record %d", id)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n", e.memoryRecordName(id))
	for k, f := range t.Fields {
		ty, err := e.rustType(f.Type)
		if err != nil {
			return "", true, err
		}
		fmt.Fprintf(&b, "    pub %s: %s,\n", e.memoryFieldName(k, f.Name), ty)
	}
	b.WriteString("}\n")
	if e.sharedPointers!=nil {
		if !e.sharedPointers.permits(e.p.Types[id].Go,true){return "",true,fmt.Errorf("unproved shared pointer record carrier")}
		name:=e.memoryRecordName(id)
		fmt.Fprintf(&b,"impl crate::go_shared_memory::structural::Sealed for %s {}\nimpl crate::go_shared_memory::SharedValue for %s { fn go_copy(&self) -> Self { Self {\n",name,name)
		for k,f:=range t.Fields{field:=e.memoryFieldName(k,f.Name);fmt.Fprintf(&b,"    %s: crate::go_shared_memory::SharedValue::go_copy(&self.%s),\n",field,field)}
		b.WriteString("} } }\n")
	}
	return b.String(), true, nil
}

func (e irRustEmitter) memoryValueType(id IRValueID) (IRTypeID, bool) {
	if e.fn == nil || id == 0 || int(id) >= len(e.fn.Values) {
		return 0, false
	}
	v := e.fn.Values[id]
	return v.Type, v.ID == id && v.Type != 0
}

// The first direct backend uses one representation for all local slots in a
// function that observes a place or aggregate. No scalar-slot addressability
// is guessed from source syntax; the explicit typed operations select it.
func (e irRustEmitter) memoryUsesPlaces() bool {
	if e.fn == nil {
		return false
	}
	if e.sharedPointers!=nil||e.ordinaryRegion{return true}
	if len(e.fn.Captures) != 0 || len(e.fn.CapturedCells) != 0 {
		return true
	}
	needs := func(t IRTypeID) bool {
		x, ok := e.memoryShape(t)
		return ok && (x.Kind == IRTypePointer || x.Kind == IRTypeSlice ||
			x.Kind == IRTypeArray || x.Kind == IRTypeStruct || x.Kind == IRTypeMap)
	}
	for _, value := range e.fn.Values {
		if value.ID != 0 && needs(value.Type) {
			return true
		}
	}
	for _, place := range e.fn.Places {
		if place.Kind == IRPlaceIndex || place.Kind == IRPlaceField || place.Kind == IRPlaceDeref ||
			place.ID != 0 && needs(place.Type) {
			return true
		}
	}
	for _, group := range [][]IRSymbolID{e.fn.Params, e.fn.Results, e.fn.Locals, []IRSymbolID{e.fn.Receiver}} {
		for _, id := range group {
			if id != 0 && int(id) < len(e.p.Symbols) && needs(e.p.Symbols[id].Type) {
				return true
			}
		}
	}
	for _, block := range e.fn.Blocks {
		for _, instr := range block.Instrs {
			switch instr.Op {
			case IRAddress, IRSliceView, IRAppend, IRCopy, IRMake, IRNew, IRComposite, IRMapLookup, IRDelete, IRClear:
				return true
			case IRMakeClosure:
				if len(instr.Places) != 0 {
					return true
				}
			}
		}
	}
	return false
}

// Go index values can be signed or unsigned. Conversion of an oversized
// unsigned operand into an invalid index is nontrapping here: actual bounds
// faults belong to the eventual Load, Store or Address of the captured place.
func (e irRustEmitter) memoryIndex(id IRValueID) (string, error) {
	t, ok := e.memoryValueType(id)
	if !ok {
		return "", fmt.Errorf("typed memory: missing evaluated index")
	}
	x, ok := e.memoryShape(t)
	if !ok || x.Kind != IRTypeBasic || types.Typ[x.Basic].Info()&types.IsInteger == 0 {
		return "", fmt.Errorf("typed memory: index is not an integer")
	}
	return "i64::try_from(" + e.value(id) + ".clone()).unwrap_or(-1)", nil
}

func (e irRustEmitter) memoryPlace(id IRPlaceID) (string, bool, error) {
	if e.fn == nil || id == 0 || int(id) >= len(e.fn.Places) {
		return "", true, fmt.Errorf("typed memory: invalid place ID %d", id)
	}
	if e.privatePointerLocals.ownsPlace(e,id){return "",true,fmt.Errorf("sealed private pointer local has no addressable Place")}
	if e.privateCallableLocals.ownsPlace(e,id){return "",true,fmt.Errorf("sealed private callable local has no addressable Place")}
	place := e.fn.Places[id]
	if place.ID != id {
		return "", true, fmt.Errorf("typed memory: invalid place identity")
	}
	same := func(left, right IRTypeID) bool {
		return left != 0 && right != 0 && int(left) < len(e.p.Types) && int(right) < len(e.p.Types) &&
			types.Identical(e.p.Types[left].Go, e.p.Types[right].Go)
	}
	parent := func() (string, IRType, error) {
		if place.Parent == 0 || place.Parent >= id || int(place.Parent) >= len(e.fn.Places) {
			return "", IRType{}, fmt.Errorf("typed memory: absent or cyclic parent place")
		}
		base, handled, err := e.memoryPlace(place.Parent)
		if err != nil {
			return "", IRType{}, err
		}
		t, ok := e.memoryShape(e.fn.Places[place.Parent].Type)
		if !handled || !ok {
			return "", IRType{}, fmt.Errorf("typed memory: parent place is not representable")
		}
		return base, t, nil
	}
	switch place.Kind {
	case IRPlaceBlank:
		return "", false, nil
	case IRPlaceSymbol:
		if place.Symbol == 0 || int(place.Symbol) >= len(e.p.Symbols) {
			return "", true, fmt.Errorf("typed memory: missing slot symbol")
		}
		sym := e.p.Symbols[place.Symbol]
		if sym.Kind != IRSymbolVar || !same(sym.Type, place.Type) || place.Parent != 0 || place.Base != 0 || place.Index != 0 {
			return "", true, fmt.Errorf("typed memory: invalid slot type")
		}
		if sym.Global {
			if e.atomicInt32Owner().root(place.Symbol){return "",true,fmt.Errorf("checked atomic int32 global has no ordinary addressable Place")}
            if e.waitGroupOwner().rootID(place.Symbol){return "",true,fmt.Errorf("checked global WaitGroup has no ordinary addressable Place")}
			if e.sharedScalarArrays.root(place.Symbol){return "",true,fmt.Errorf("shared scalar array has no addressable Place")}
			if _,shared:=typedIRProveSharedChannelGlobal(e.p,place.Symbol);shared{
				return "",true,fmt.Errorf("shared channel binding has no addressable Place")
			}
			return e.symbol(place.Symbol) + ".with(|slot| slot.clone())", true, nil
		}
		if e.readonlyPointerFormals.raw(e,place.Symbol)!=nil{return "",true,fmt.Errorf("sealed readonly pointer formal has no addressable Place")}
		if e.plainScalarSlots.owns(e.p,e.fn,place.Symbol)||e.plainByteHeaderSlots.owns(e.p,e.fn,place.Symbol) {
			return "", false, nil
		}
		if !e.memoryUsesPlaces() {
			return "", false, nil
		}
		return e.local(place.Symbol), true, nil
	case IRPlaceDeref:
		t, ok := e.memoryValueType(place.Base)
		if !ok || place.Parent != 0 || place.Index != 0 {
			return "", true, fmt.Errorf("typed memory: missing evaluated pointer")
		}
		x, ok := e.memoryShape(t)
		if !ok || x.Kind != IRTypePointer || !same(x.Elem, place.Type) {
			return "", true, fmt.Errorf("typed memory: dereference type mismatch")
		}
		return "(" + e.value(place.Base) + ").deref_place()", true, nil
	case IRPlaceIndex:
		if place.Parent == 0 {
			t, ok := e.memoryValueType(place.Base)
			if !ok {
				return "", true, fmt.Errorf("typed memory: missing evaluated indexed value")
			}
			x, ok := e.memoryShape(t)
			if !ok {
				return "", true, fmt.Errorf("typed memory: invalid indexed type")
			}
			if x.Kind == IRTypeMap {
				return "", false, nil // Map owner implements map element access, not an addressable Go slot.
			}
			if (x.Kind != IRTypeSlice && x.Kind != IRTypeArray) || !same(x.Elem, place.Type) {
				return "", true, fmt.Errorf("typed memory: indexed descriptor is not a slice or array value")
			}
			index, err := e.memoryIndex(place.Index)
			if err != nil {
				return "", true, err
			}
			if x.Kind == IRTypeArray {
				if e.sharedPointers!=nil{return "("+e.placeCarrier()+"::new(("+e.value(place.Base)+").clone())).array_index_place("+index+")",true,nil}
				return "crate::go_memory::Array::index_place(&crate::go_memory::Place::new((" + e.value(place.Base) + ").clone()), " + index + ")", true, nil
			}
			return "(" + e.value(place.Base) + ").index_place(" + index + ")", true, nil
		}
		if place.Base != 0 {
			return "", true, fmt.Errorf("typed memory: indexed parent must not be a loaded copy")
		}
		base, x, err := parent()
		if err != nil {
			return "", true, err
		}
		if x.Kind != IRTypeArray || !same(x.Elem, place.Type) {
			return "", true, fmt.Errorf("typed memory: indexed addressable parent is not an array")
		}
		index, err := e.memoryIndex(place.Index)
		if err != nil {
			return "", true, err
		}
		if e.sharedPointers!=nil{return "("+base+").array_index_place("+index+")",true,nil}
		return "crate::go_memory::Array::index_place(&(" + base + "), " + index + ")", true, nil
	case IRPlaceField:
		// Implicit pointer steps/promotions are separately lowered into
		// explicit captured loads/dereference/field places by the frontend.
		if place.Index != 0 || len(place.Field) != 1 || place.Base != 0 && place.Parent != 0 {
			return "", true, fmt.Errorf("typed memory: a field place requires one explicit projection")
		}
		var base string
		var x IRType
		if place.Parent != 0 {
			var err error
			base, x, err = parent()
			if err != nil { return "", true, err }
		} else {
			ty, ok := e.memoryValueType(place.Base)
			var ok2 bool
			x, ok2 = e.memoryShape(ty)
			if !ok || !ok2 || x.Kind != IRTypeStruct {
				return "", true, fmt.Errorf("typed memory: missing evaluated struct value")
			}
			base = e.placeCarrier()+"::new((" + e.value(place.Base) + ").clone())"
		}
		i := place.Field[0]
		if x.Kind != IRTypeStruct || i < 0 || i >= len(x.Fields) || !same(x.Fields[i].Type, place.Type) {
			return "", true, fmt.Errorf("typed memory: field projection type mismatch")
		}
		field := e.memoryFieldName(i, x.Fields[i].Name)
		return fmt.Sprintf("(%s).field(%d, |v| &v.%s, |v| &mut v.%s)", base, i, field, field), true, nil
	default:
		return "", true, fmt.Errorf("typed memory: unsupported place kind %d", place.Kind)
	}
}

// Non-addressable aggregate values may be read through a captured snapshot,
// never stored to or addressed. A later explicit dereference of a pointer
// read from that value is a new real place, not part of the snapshot.
func (e irRustEmitter) memoryReadOnlyPlace(id IRPlaceID) bool {
	if e.fn == nil { return false }
	for id != 0 && int(id) < len(e.fn.Places) {
		p := e.fn.Places[id]
		if p.Kind == IRPlaceField && p.Parent == 0 {
			return true
		}
		if p.Kind == IRPlaceIndex && p.Parent == 0 {
			t, ok := e.memoryValueType(p.Base)
			x, ok2 := e.memoryShape(t)
			return ok && ok2 && (x.Kind == IRTypeArray || x.Kind == IRTypeBasic)
		}
		if p.Kind != IRPlaceField && p.Kind != IRPlaceIndex {
			return false
		}
		if p.Parent >= id {
			return true
		}
		id = p.Parent
	}
	return false
}

func (e irRustEmitter) memoryPlaceLoad(id IRPlaceID) (string, bool, error) {
	if code,handled,err:=e.readonlyPointerFormals.sample(e,id);handled||err!=nil{return code,handled,err}
	if code,handled,err:=e.privatePointerLocals.place(e,id,false,"");handled||err!=nil{return code,handled,err}
	if code,handled,err:=e.privateCallableLocals.place(e,id,false,"");handled||err!=nil{return code,handled,err}
	if code,handled,err:=e.sharedScalarArrays.rustAccess(e,id,false,"");handled||err!=nil{return code,handled,err}
	if shared,ok:=typedIRSharedChannelGlobalPlace(e.p,e.fn,id);ok{
		return e.symbol(shared.symbol)+".get().cloned().unwrap_or_default()",true,nil
	}
	if id != 0 && e.fn != nil && int(id) < len(e.fn.Places) {
		p := e.fn.Places[id]
		if p.Kind == IRPlaceIndex && p.Parent == 0 {
			t, valid := e.memoryValueType(p.Base)
			x, valid2 := e.memoryShape(t)
			result, valid3 := e.memoryShape(p.Type)
			if valid && valid2 && valid3 && x.Kind == IRTypeBasic && (x.Basic == types.String || x.Basic == types.UntypedString) &&
				result.Kind == IRTypeBasic && result.Basic == types.Uint8 {
				index, err := e.memoryIndex(p.Index)
				if err != nil { return "", true, err }
				return "*(" + e.value(p.Base) + ").get(usize::try_from(" + index + ").expect(\"string index out of range\")).expect(\"string index out of range\")", true, nil
			}
		}
	}
	if code, handled, err := e.memoryMapPlaceLoad(id, false); handled || err != nil {
		return code, handled, err
	}
	p, handled, err := e.memoryPlace(id)
	if err != nil || !handled {
		return "", handled, err
	}
	return "(" + p + ").load()", true, nil
}

func (e irRustEmitter) memoryPlaceStore(id IRPlaceID, value string) (string, bool, error) {
	if code,handled,err:=e.privatePointerLocals.place(e,id,true,value);handled||err!=nil{return code,handled,err}
	if code,handled,err:=e.privateCallableLocals.place(e,id,true,value);handled||err!=nil{return code,handled,err}
	if code,handled,err:=e.sharedScalarArrays.rustAccess(e,id,true,value);handled||err!=nil{return code,handled,err}
	if shared,ok:=typedIRSharedChannelGlobalPlace(e.p,e.fn,id);ok{
		if e.fn!=shared.initializer||id!=shared.storePlace{return "",true,fmt.Errorf("shared channel binding may be stored only by its certified one-time formation owner")}
		return "if "+e.symbol(shared.symbol)+".set("+value+").is_err() { panic!(\"shared channel binding already initialized\"); }\n",true,nil
	}
	if e.memoryReadOnlyPlace(id) {
		return "", true, fmt.Errorf("typed memory: cannot write through a non-addressable Go value")
	}
	if code, handled, err := e.memoryMapPlaceStore(id, value); handled || err != nil {
		return code, handled, err
	}
	p, handled, err := e.memoryPlace(id)
	if err != nil || !handled {
		return "", handled, err
	}
	return "(" + p + ").store(" + value + ");\n", true, nil
}

// The common CFG emitter wraps this RHS as a newly bound IR value. Memory
// expressions consume existing evaluated operand IDs, never source AST.
func (e irRustEmitter) memoryOpExpr(i IRInstr) (string, bool, error) {
	switch i.Op {
	case IRAddress:
		if len(i.Places) != 1 || len(i.Inputs) != 0 || i.Places[0] == 0 || int(i.Places[0]) >= len(e.fn.Places) {
			return "", true, fmt.Errorf("typed memory: address needs one captured place")
		}
		if e.memoryReadOnlyPlace(i.Places[0]) {
			return "", true, fmt.Errorf("typed memory: cannot address a non-addressable Go value")
		}
		result, ok := e.memoryShape(i.Type)
		if !ok || result.Kind != IRTypePointer || result.Elem != e.fn.Places[i.Places[0]].Type {
			return "", true, fmt.Errorf("typed memory: address result must point to the captured place type")
		}
		p, handled, err := e.memoryPlace(i.Places[0])
		if err != nil || !handled {
			return "", handled, err
		}
		return "(" + p + ").address()", true, nil
	case IRLen, IRCap:
		if len(i.Inputs) != 1 {
			return "", true, fmt.Errorf("typed memory: len/cap needs one evaluated input")
		}
		t, ok := e.memoryValueType(i.Inputs[0])
		if !ok {
			return "", true, fmt.Errorf("typed memory: missing len/cap input")
		}
		x, ok := e.memoryShape(t)
		if !ok {
			return "", true, fmt.Errorf("typed memory: invalid len/cap input type")
		}
		if x.Kind == IRTypePointer {
			arr, ok := e.memoryShape(x.Elem)
			if ok && arr.Kind == IRTypeArray {
				return fmt.Sprintf("%di64", arr.Len), true, nil
			}
		}
		if x.Kind==IRTypeChan {
			if _,err:=e.checkedChannelRepresentation(t);err!=nil{return "",true,err}
		}
		if x.Kind != IRTypeArray && x.Kind != IRTypeSlice && x.Kind != IRTypeChan && !(x.Kind == IRTypeMap && i.Op == IRLen) {
			return "", false, nil
		}
		method := "len"
		if i.Op == IRCap {
			method = "cap"
		}
		return "(" + e.value(i.Inputs[0]) + ")." + method + "()", true, nil
	case IRNew:
		x, ok := e.memoryShape(i.Type)
		if !ok || x.Kind != IRTypePointer || len(i.Inputs) > 1 || len(i.Places) != 0 {
			return "", true, fmt.Errorf("typed memory: invalid typed new result")
		}
		ty, err := e.rustType(x.Elem)
		if err != nil {
			return "", true, err
		}
		if len(i.Inputs) == 1 {
			input, ok := e.memoryValueType(i.Inputs[0])
			if !ok || input != x.Elem {
				return "", true, fmt.Errorf("typed memory: new initializer differs from checked pointee type")
			}
			// Clone is the existing Go value-copy operation: arrays and
			// records copy their values, slices/maps/functions/pointers
			// copy their descriptor. Allocate a distinct Place each time
			// the original Go new expression executes.
			return e.pointerCarrier()+"::new((" + e.value(i.Inputs[0]) + ").clone())", true, nil
		}
		return e.pointerCarrier()+"::new(<" + ty + ">::default())", true, nil
	case IRMake:
		x, ok := e.memoryShape(i.Type)
		if !ok {
			return "", true, fmt.Errorf("typed memory: invalid typed make result")
		}
		if x.Kind == IRTypeChan {
			return e.memoryChannelMake(i)
		}
		if x.Kind == IRTypeMap {
			if len(i.Inputs) > 1 {
				return "", true, fmt.Errorf("typed memory: map make accepts one optional hint")
			}
			hint := "0"
			if len(i.Inputs) == 1 {
				var err error
				hint, err = e.memoryIndex(i.Inputs[0])
				if err != nil {
					return "", true, err
				}
			}
			return "crate::go_map::Map::make(" + hint + ")", true, nil
		}
		if x.Kind != IRTypeSlice {
			return "", false, nil
		}
		if len(i.Inputs) != 1 && len(i.Inputs) != 2 {
			return "", true, fmt.Errorf("typed memory: slice make needs length and optional capacity")
		}
		length, err := e.memoryIndex(i.Inputs[0])
		if err != nil {
			return "", true, err
		}
		capacity := length
		if len(i.Inputs) == 2 {
			capacity, err = e.memoryIndex(i.Inputs[1])
			if err != nil {
				return "", true, err
			}
		}
		return e.recursiveSliceWrap(i.Type,"crate::go_memory::Slice::make(" + length + ", " + capacity + ")"), true, nil
	case IRCopy:
		if len(i.Inputs) != 2 {
			return "", true, fmt.Errorf("typed memory: copy needs two evaluated operands")
		}
		lhs, a := e.memoryValueType(i.Inputs[0])
		rhs, b := e.memoryValueType(i.Inputs[1])
		left, a2 := e.memoryShape(lhs)
		right, b2 := e.memoryShape(rhs)
		if !a || !b || !a2 || !b2 || left.Kind != IRTypeSlice {
			return "", true, fmt.Errorf("typed memory: copy requires a slice destination")
		}
		dst := "(" + e.value(i.Inputs[0]) + ")"
		// The checked copy string special case may retain an untyped
		// string constant. Both string representations carry raw bytes;
		// the original destination must be assignable to []byte.
		if right.Kind == IRTypeBasic && (right.Basic == types.String || right.Basic == types.UntypedString) {
			if !e.memoryByteType(left.Elem) || e.p.Types[lhs].Go == nil || !types.AssignableTo(e.p.Types[lhs].Go, types.NewSlice(types.Typ[types.Byte])) {
				return "", true, fmt.Errorf("typed memory: string copy requires checked destination assignable to []byte")
			}
			return dst + ".copy_from(&crate::go_memory::Slice::literal((" + e.value(i.Inputs[1]) + ").clone()))", true, nil
		}
		if right.Kind != IRTypeSlice || !types.Identical(e.p.Types[left.Elem].Go, e.p.Types[right.Elem].Go) {
			return "", true, fmt.Errorf("typed memory: copy requires matching Go slice element types")
		}
		return dst + ".copy_from(&(" + e.value(i.Inputs[1]) + "))", true, nil
	case IRSliceView:
		return e.memorySliceView(i)
	case IRAppend:
		return e.memoryAppend(i)
	case IRComposite:
		return e.memoryComposite(i)
	}
	return "", false, nil
}

func (e irRustEmitter) memorySliceView(i IRInstr) (string, bool, error) {
	if i.BoundMask &^ 7 != 0 || i.BoundMask & 4 != 0 && i.BoundMask & 2 == 0 {
		return "", true, fmt.Errorf("typed memory: invalid slice bound mask")
	}
	result, ok := e.memoryShape(i.Type)
	if ok && result.Kind == IRTypeBasic && result.Basic == types.String {
		return e.memoryStringView(i)
	}
	if !ok || result.Kind != IRTypeSlice {
		return "", false, nil
	}
	var base string
	offset := 0
	array := len(i.Places) == 1
	if array {
		id := i.Places[0]
		if id == 0 || int(id) >= len(e.fn.Places) {
			return "", true, fmt.Errorf("typed memory: missing addressable array for slice view")
		}
		x, valid := e.memoryShape(e.fn.Places[id].Type)
		if !valid || x.Kind != IRTypeArray || x.Elem != result.Elem {
			return "", true, fmt.Errorf("typed memory: array view element mismatch")
		}
		var handled bool
		var err error
		base, handled, err = e.memoryPlace(id)
		if err != nil || !handled {
			return "", true, fmt.Errorf("typed memory: array place is not ready: %v", err)
		}
	} else {
		if len(i.Places) != 0 || len(i.Inputs) == 0 {
			return "", true, fmt.Errorf("typed memory: missing slice descriptor")
		}
		t, valid := e.memoryValueType(i.Inputs[0])
		x, valid2 := e.memoryShape(t)
		if !valid || !valid2 {
			return "", true, fmt.Errorf("typed memory: slice view descriptor mismatch")
		}
		base, offset = e.value(i.Inputs[0]), 1
		if x.Kind == IRTypePointer {
			arr, ok := e.memoryShape(x.Elem)
			if !ok || arr.Kind != IRTypeArray || arr.Elem != result.Elem {
				return "", true, fmt.Errorf("typed memory: pointer-to-array slice view mismatch")
			}
			array = true
			base = "(" + base + ").deref_place()"
		} else if x.Kind != IRTypeSlice || x.Elem != result.Elem {
			return "", true, fmt.Errorf("typed memory: slice view descriptor mismatch")
		}
	}
	bounds := []string{"None", "None", "None"}
	for j := range bounds {
		if i.BoundMask & (1 << j) == 0 {
			continue
		}
		if offset >= len(i.Inputs) {
			return "", true, fmt.Errorf("typed memory: missing evaluated slice bound")
		}
		index, err := e.memoryIndex(i.Inputs[offset])
		if err != nil {
			return "", true, err
		}
		bounds[j] = "Some(" + index + ")"
		offset++
	}
	if offset != len(i.Inputs) {
		return "", true, fmt.Errorf("typed memory: unused evaluated slice bound")
	}
	args := strings.Join(bounds, ", ")
	if array {
		return e.recursiveSliceWrap(i.Type,"crate::go_memory::Slice::from_array(&(" + base + "), " + args + ")"), true, nil
	}
	if code,handled,err:=e.defaultLocalSpreadTailViewBounds(i,base,bounds);handled||err!=nil{return code,true,err}
	return e.recursiveSliceWrap(i.Type,"(" + base + ").view(" + args + ")"), true, nil
}


func (e irRustEmitter) memoryByteType(id IRTypeID) bool {
	t, ok := e.memoryShape(id)
	return ok && t.Kind == IRTypeBasic && t.Basic == types.Uint8
}

// An evaluated untyped string constant uses the existing immutable Vec<u8>
// carrier. Admit only its exact verified constant production and exact typed
// string slice instruction in the same block, not arbitrary untyped storage.
// Bounds and the byte-view operation remain owned by memoryStringView.
func (e irRustEmitter) memoryUntypedStringConstantView(i IRInstr, base IRTypeID) bool {
 if e.p==nil||e.fn==nil||len(e.fn.Blocks)<2||i.Op!=IRSliceView||len(i.Inputs)==0||len(i.Results)!=1||len(i.Places)!=0||
  base==0||int(base)>=len(e.p.Types)||i.Type==0||int(i.Type)>=len(e.p.Types){return false}
 if e.p.Types[base].Go==nil||e.p.Types[i.Type].Go==nil||e.p.Types[base].Kind!=IRTypeBasic||e.p.Types[base].Basic!=types.UntypedString||
  !types.Identical(e.p.Types[base].Go,types.Typ[types.UntypedString])||
  e.p.Types[i.Type].Kind!=IRTypeBasic||e.p.Types[i.Type].Basic!=types.String||
  !types.Identical(e.p.Types[i.Type].Go,types.Typ[types.String]){return false}
 actual,ok:=e.memoryValueType(i.Inputs[0]);result,ok2:=e.memoryValueType(i.Results[0])
 if !ok||!ok2||actual!=base||result!=i.Type||i.Inputs[0]==i.Results[0]{return false}
 var producerBlock, viewBlock IRBlockID
 producerRow,viewRow:=-1,-1
 for _,block:=range e.fn.Blocks[1:]{
  for row,op:=range block.Instrs{for _,id:=range op.Results{
   switch id{
   case i.Inputs[0]:
    if producerRow>=0||op.Op!=IRConst||op.Type!=base||len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=0||
     op.Constant==nil||op.Constant.Kind()!=constant.String{return false}
    producerBlock,producerRow=block.ID,row
   case i.Results[0]:
    if viewRow>=0||!reflect.DeepEqual(op,i){return false}
    viewBlock,viewRow=block.ID,row
   }
  }}
 }
 return producerBlock!=0&&producerBlock==viewBlock&&producerRow>=0&&producerRow<viewRow
}

func (e irRustEmitter) memoryStringView(i IRInstr) (string, bool, error) {
	if len(i.Places) != 0 || len(i.Inputs) == 0 || i.BoundMask &^ 3 != 0 {
		return "", true, fmt.Errorf("typed memory: invalid string slice instruction")
	}
	ty, ok := e.memoryValueType(i.Inputs[0])
	t, ok2 := e.memoryShape(ty)
	if !ok || !ok2 || t.Kind != IRTypeBasic ||
		(t.Basic != types.String && (t.Basic != types.UntypedString || !e.memoryUntypedStringConstantView(i,ty))) {
		return "", true, fmt.Errorf("typed memory: string slice base type mismatch")
	}
	low, high, at := "0i64", "i64::try_from(__rg_bytes.len()).expect(\"Go string length overflow\")", 1
	if i.BoundMask&1 != 0 {
		if at >= len(i.Inputs) { return "", true, fmt.Errorf("typed memory: missing string low bound") }
		var err error
		low, err = e.memoryIndex(i.Inputs[at])
		if err != nil { return "", true, err }
		at++
	}
	if i.BoundMask&2 != 0 {
		if at >= len(i.Inputs) { return "", true, fmt.Errorf("typed memory: missing string high bound") }
		var err error
		high, err = e.memoryIndex(i.Inputs[at])
		if err != nil { return "", true, err }
		at++
	}
	if at != len(i.Inputs) {
		return "", true, fmt.Errorf("typed memory: unused string bound")
	}
	return "{ let __rg_bytes = &(" + e.value(i.Inputs[0]) + "); let lo = usize::try_from(" + low + ").expect(\"string bounds out of range\"); let hi = usize::try_from(" + high + ").expect(\"string bounds out of range\"); __rg_bytes.get(lo..hi).expect(\"string bounds out of range\").to_vec() }", true, nil
}

func (e irRustEmitter) memoryConvert(i IRInstr) (string, bool, error) {
	if len(i.Inputs) != 1 || len(i.Results) != 1 {
		return "", false, nil
	}
	from, ok := e.memoryValueType(i.Inputs[0])
	to, ok2 := e.memoryValueType(i.Results[0])
	a, aok := e.memoryShape(from)
	b, bok := e.memoryShape(to)
	if !ok || !ok2 || !aok || !bok {
		return "", false, nil
	}
	// A recursive nominal shell Derefs to its actual ordinary Slice
	// header. Preserve the already checked array copy/alias conversion
	// before matching the distinct nominal slice-to-slice conversion.
	if a.Kind == IRTypeSlice && types.ConvertibleTo(e.p.Types[from].Go, e.p.Types[to].Go) {
		if b.Kind == IRTypeArray && b.Elem == a.Elem {
			return fmt.Sprintf("(%s).to_array::<%d>()", e.value(i.Inputs[0]), b.Len), true, nil
		}
		if b.Kind == IRTypePointer {
			arr, ok := e.memoryShape(b.Elem)
			if ok && arr.Kind == IRTypeArray && arr.Elem == a.Elem {
				return fmt.Sprintf("(%s).array_ptr::<%d>()", e.value(i.Inputs[0]), arr.Len), true, nil
			}
		}
	}
	if code,handled,err:=e.recursiveSliceConvert(i,from,to,a,b);handled||err!=nil{return code,handled,err}
	if a.Kind == IRTypeChan && b.Kind == IRTypeChan {
		return e.memoryChannelConvert(i, from, to)
	}
	if a.Kind == IRTypeStruct && b.Kind == IRTypeStruct {
		return e.memoryRecordValueConvert(i, from, to, a, b)
	}
	if a.Kind == IRTypeBasic && a.Basic == types.String && b.Kind == IRTypeSlice && e.memoryByteType(b.Elem) {
		return "crate::go_memory::Slice::literal((" + e.value(i.Inputs[0]) + ").clone())", true, nil
	}
	if a.Kind == IRTypeBasic && a.Basic == types.String && b.Kind == IRTypeSlice {
		return e.memoryRuneSliceConvert(i, from, to, b)
	}
	if a.Kind == IRTypeSlice && e.memoryByteType(a.Elem) && b.Kind == IRTypeBasic && b.Basic == types.String {
		return "(" + e.value(i.Inputs[0]) + ").to_vec()", true, nil
	}
	if a.Kind == IRTypeSlice && b.Kind == IRTypeBasic && b.Basic == types.String {
		return e.memoryRuneSliceToString(i, from, to, a)
	}
	return "", false, nil
}

func (e irRustEmitter) memoryAppend(i IRInstr) (string, bool, error) {
	x, ok := e.memoryShape(i.Type)
	if !ok || x.Kind != IRTypeSlice || len(i.Inputs) == 0 {
		return "", true, fmt.Errorf("typed memory: append requires a typed slice descriptor")
	}
	baseID, valid := e.memoryValueType(i.Inputs[0])
	baseType, valid2 := e.memoryShape(baseID)
	if !valid || !valid2 || baseType.Kind != IRTypeSlice || baseType.Elem != x.Elem {
		return "", true, fmt.Errorf("typed memory: append base type mismatch")
	}
	base := "(" + e.value(i.Inputs[0]) + ").clone()"
	if !i.Spread && len(i.Inputs) == 1 {
		return base, true, nil
	}
	if e.p.privateBoundedValueAppend!=nil&&!i.Spread{
		code,err:=e.renderPrivateBoundedValueAppend(i,x,base)
		return code,true,err
	}
	if e.p.privateBoundedValueAppendPhases!=nil&&!i.Spread{
		code,err:=e.renderPrivateBoundedValueAppendPhases(i,x,base)
		return code,true,err
	}
	if e.p.boundedSpreadAppend!=nil{
		return e.renderCheckedBoundedSpreadAppend(i,x,base)
	}
 if in:=e.p.ownedV7;in!=nil&&in.manifest.Schema==typedIROwnedV10Schema&&in.derived!=nil&&in.derived.generated!=nil&&in.derived.generated.contract!=nil&&e.fn!=nil&&
    e.fn.Decl==in.derived.generated.contract.Declaration.decl{
  return e.renderOwnedDerivedCopyAppend(i,x,base)
 }
 if e.archiveLibrary!=nil{return e.renderArchivedLibraryNilCopy(i,x,base)}
 if e.archiveRunnable!=nil{return e.renderArchivedRunnableNilCopy(i,x,base)}
	if e.p.Compiler == nil || e.p.IntBits != 64 {
		return "", true, fmt.Errorf("typed memory: append needs the authenticated Go target heap-growth profile")
	}
	classes:=e.p.Compiler.heapClasses
	defaultGlobal:=classes==""
	freshInterfaceSpread:=false
	makeLocalScannedSpread:=false
	var noGrowth *typedIRCheckedNoGrowthAppendProof
	pointerFieldGrowth:=false
    privateLocalByteGrowth:=false
	if defaultGlobal{
		noGrowth=e.checkedOrdinaryNoGrowthAppend(i)
		if noGrowth==nil{classes=e.defaultGlobalSelfAppendClasses(i)}
		if noGrowth==nil&&classes==""&&i.Spread{classes=e.defaultLocalSpreadAppendClasses(i)}
		if noGrowth==nil&&classes==""&&i.Spread{classes=e.defaultFreshInterfaceSpreadClasses(i);freshInterfaceSpread=classes!=""}
		if noGrowth==nil&&classes==""&&i.Spread{classes=e.defaultMakeLocalScannedSpreadClasses(i);makeLocalScannedSpread=classes!=""}
		if noGrowth==nil&&classes==""&&!i.Spread{
			classes=e.defaultPointerFieldAppendClasses(i)
			pointerFieldGrowth=classes!=""
		}
        if noGrowth==nil&&classes==""{classes=e.privateLocalByteAppendClasses(i);privateLocalByteGrowth=classes!=""}
	}
	if classes==""&&noGrowth==nil{
		return "", true, fmt.Errorf("typed memory: append needs the authenticated Go target heap-growth profile")
	}
	layout, ok := concreteGoMemoryLayout(e.p.Types[x.Elem].Go, types.SizesFor("gc", "amd64"))
	if !ok {
		return "", true, fmt.Errorf("typed memory: append element target layout is unresolved")
	}
	if defaultGlobal&&noGrowth==nil&&(layout.Width<=0||(layout.Scan&&!freshInterfaceSpread&&!pointerFieldGrowth&&!makeLocalScannedSpread)||e.p.GoSizes==nil||e.p.GoSizes.Sizeof(e.p.Types[x.Elem].Go)!=layout.Width){
		return "", true, fmt.Errorf("typed memory: append needs the authenticated Go target heap-growth profile")
	}
	grow := "|_, _| panic!(\"checked ordinary no-growth append proof reached growth\")"
	if noGrowth==nil{
		grow=fmt.Sprintf("|old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, %d, %t, &[%s])",layout.Width,layout.Scan,classes)
        if privateLocalByteGrowth{grow="/* checked private unobservable byte capacity */ "+grow}
	}
	if i.Spread {
		if len(i.Inputs) != 2 {
			return "", true, fmt.Errorf("typed memory: append spread needs one evaluated sequence")
		}
		t, valid := e.memoryValueType(i.Inputs[1])
		src, valid2 := e.memoryShape(t)
		if !valid || !valid2 {
			return "", true, fmt.Errorf("typed memory: invalid append spread operand type")
		}
		if src.Kind == IRTypeBasic && (src.Basic == types.String || src.Basic == types.UntypedString) && e.memoryByteType(x.Elem) {
			return base + ".append_values((" + e.value(i.Inputs[1]) + ").clone(), " + grow + ")", true, nil
		}
		if src.Kind != IRTypeSlice || src.Elem != x.Elem {
			return "", true, fmt.Errorf("typed memory: append spread slice element mismatch")
		}
		return base + ".append_slice(&(" + e.value(i.Inputs[1]) + "), " + grow + ")", true, nil
	}
	var values []string
	for _, id := range i.Inputs[1:] {
		t, ok := e.memoryValueType(id)
		if !ok || t != x.Elem {
			return "", true, fmt.Errorf("typed memory: appended element requires its converted Go type")
		}
		values = append(values, "(" + e.value(id) + ").clone()")
	}
	return base + ".append_values(vec![" + strings.Join(values, ", ") + "], " + grow + ")", true, nil
}

func (e irRustEmitter) memoryComposite(i IRInstr) (string, bool, error) {
	id := i.Type
	x, ok := e.memoryShape(id)
	if !ok {
		return "", true, fmt.Errorf("typed memory: invalid composite type")
	}
	address := x.Kind == IRTypePointer
	if address {
		id = x.Elem
		x, ok = e.memoryShape(id)
		if !ok {
			return "", true, fmt.Errorf("typed memory: missing composite pointee type")
		}
	}
	ty, err := e.rustType(id)
	if err != nil {
		return "", true, err
	}
	var body strings.Builder
	body.WriteString("{ ")
	v := "__rg_composite"
	clone := func(id IRValueID, expected IRTypeID) (string, error) {
		t, ok := e.memoryValueType(id)
		if !ok || t != expected {
			return "", fmt.Errorf("typed memory: composite input requires its converted Go type")
		}
		return "(" + e.value(id) + ").clone()", nil
	}
	if x.Kind == IRTypeMap {
		if len(i.CompositeKeys) != 0 || len(i.Inputs)%2 != 0 {
			return "", true, fmt.Errorf("typed memory: map composite needs ordered evaluated key/value pairs")
		}
		keys, err := e.memoryKeyOps(x.Key)
		if err != nil {
			return "", true, err
		}
		fmt.Fprintf(&body, "let %s: %s = crate::go_map::Map::make(%d); ", v, ty, len(i.Inputs)/2)
		for k := 0; k < len(i.Inputs); k += 2 {
			key, err := clone(i.Inputs[k], x.Key)
			if err != nil {
				return "", true, err
			}
			value, err := clone(i.Inputs[k+1], x.Elem)
			if err != nil {
				return "", true, err
			}
			fmt.Fprintf(&body, "%s.put(%s, %s, &(%s)); ", v, key, value, keys)
		}
	} else {
		if len(i.CompositeKeys) != len(i.Inputs) {
			return "", true, fmt.Errorf("typed memory: missing composite field/index positions")
		}
		maxIndex := -1
		seen := map[int]bool{}
		for _, path := range i.CompositeKeys {
			if len(path) != 1 || path[0] < 0 || seen[path[0]] {
				return "", true, fmt.Errorf("typed memory: invalid or duplicate composite index")
			}
			k := path[0]
			seen[k] = true
			if k > maxIndex {
				maxIndex = k
			}
		}
		switch x.Kind {
		case IRTypeStruct:
			mutable := ""
			if len(i.Inputs) != 0 { mutable = "mut " }
			fmt.Fprintf(&body, "let %s%s: %s = Default::default(); ", mutable, v, ty)
			for k, path := range i.CompositeKeys {
				j := path[0]
				if j >= len(x.Fields) || x.Fields[j].Name == "_" {
					return "", true, fmt.Errorf("typed memory: invalid concrete composite field")
				}
				value, err := clone(i.Inputs[k], x.Fields[j].Type)
				if err != nil {
					return "", true, err
				}
				fmt.Fprintf(&body, "%s.%s = %s; ", v, e.memoryFieldName(j, x.Fields[j].Name), value)
			}
		case IRTypeArray:
			if int64(maxIndex) >= x.Len {
				return "", true, fmt.Errorf("typed memory: array composite index exceeds its declared length")
			}
			mutable := ""
			if len(i.Inputs) != 0 { mutable = "mut " }
			fmt.Fprintf(&body, "let %s%s: %s = Default::default(); ", mutable, v, ty)
			for k, path := range i.CompositeKeys {
				value, err := clone(i.Inputs[k], x.Elem)
				if err != nil {
					return "", true, err
				}
				fmt.Fprintf(&body, "%s.0[%d] = %s; ", v, path[0], value)
			}
		case IRTypeSlice:
			length := int64(maxIndex) + 1
			if length < 0 || int64(i.Index) != length {
				return "", true, fmt.Errorf("typed memory: slice literal length differs from checked index extent")
			}
			fmt.Fprintf(&body, "let %s: %s = %s; ", v, ty, e.recursiveSliceWrap(id,fmt.Sprintf("crate::go_memory::Slice::make(%d, %d)",length,length)))
			for k, path := range i.CompositeKeys {
				value, err := clone(i.Inputs[k], x.Elem)
				if err != nil {
					return "", true, err
				}
				fmt.Fprintf(&body, "%s.set(%d, %s); ", v, path[0], value)
			}
		default:
			return "", false, nil
		}
	}
	if address {
		fmt.Fprintf(&body, "%s::new(%s) }",e.pointerCarrier(), v)
	} else {
		body.WriteString(v + " }")
	}
	return body.String(), true, nil
}

// The common emitter allocates/wraps actual local slots before CFG dispatch;
// IRDeclare rebinds a fresh root each time the dynamic declaration executes.
// Shared primitive array zeros are value initialization, not pointer or
// place construction. Use the Rust repeat expression only for an exact
// checked scalar Copy representation with the same zero value as Default.
// Nonprimitive elements, opaque substitutions and ordinary local memory
// keep the existing generic Default path.
func (e irRustEmitter) sharedPrimitiveArrayZero(id IRTypeID, rustArray string) (string, bool) {
	if e.sharedPointers == nil || id == 0 || int(id) >= len(e.p.Types) || e.p.Types[id].Go == nil {
		return "", false
	}
	t, ok := e.memoryShape(id)
	if !ok || t.Kind != IRTypeArray || t.Len < 0 || t.Elem == 0 || int(t.Elem) >= len(e.p.Types) {
		return "", false
	}
	a, ok := types.Unalias(e.p.Types[id].Go).Underlying().(*types.Array)
	elem := e.p.Types[t.Elem].Go
	if !ok || elem == nil || a.Len() != t.Len || !types.Identical(a.Elem(), elem) {
		return "", false
	}
	scalar, ok := types.Unalias(elem).Underlying().(*types.Basic)
	x, valid := e.memoryShape(t.Elem)
	if !ok || !valid || x.Kind != IRTypeBasic || x.Basic != scalar.Kind() {
		return "", false
	}
	physical, zero := "", "0"
	switch scalar.Kind() {
	case types.Bool:
		physical, zero = "bool", "false"
	case types.Int:
		physical = fmt.Sprintf("i%d", e.p.IntBits)
	case types.Uint:
		physical = fmt.Sprintf("u%d", e.p.IntBits)
	case types.Int8:
		physical = "i8"
	case types.Int16:
		physical = "i16"
	case types.Int32:
		physical = "i32"
	case types.Int64:
		physical = "i64"
	case types.Uint8:
		physical = "u8"
	case types.Uint16:
		physical = "u16"
	case types.Uint32:
		physical = "u32"
	case types.Uint64:
		physical = "u64"
	case types.Float32:
		physical, zero = "f32", "0.0"
	case types.Float64:
		physical, zero = "f64", "0.0"
	default:
		return "", false
	}
	elemRust, err := e.rustType(t.Elem)
	if err != nil || elemRust != physical || rustArray != fmt.Sprintf("crate::go_memory::Array<%s, %d>", physical, t.Len) {
		return "", false
	}
	return fmt.Sprintf("crate::go_memory::Array::<%s, %d>([%s; %d])", physical, t.Len, zero, t.Len), true
}

func (e irRustEmitter) memoryZero(id IRTypeID) (string, bool, error) {
    if e.waitGroupOwner().localRecordType(e.p,id){return "std::sync::Arc::new((std::sync::Mutex::new(0),std::sync::Condvar::new()))",true,nil}
	ty, handled, err := e.memoryType(id)
	if !handled || err != nil {
		return "", handled, err
	}
	if zero, ok := e.sharedPrimitiveArrayZero(id, ty); ok {
		return zero, true, nil
	}
	return "<" + ty + ">::default()", true, nil
}

func (e irRustEmitter) memorySlotInit(id IRSymbolID, value string) (string, bool, error) {
	if e.privatePointerLocals.raw(e,id)!=nil{
		if e.privatePointerLocals.slot(e,id)==nil||value==""{return "",true,fmt.Errorf("different sealed private pointer local prelude")}
		return "",false,nil
	}
	if e.privateCallableLocals.raw(e,id)!=nil{
		if e.privateCallableLocals.slot(e,id)==nil||value==""{return "",true,fmt.Errorf("different sealed private callable local prelude")}
		return "",false,nil
	}
	if e.plainScalarSlots.owns(e.p,e.fn,id)||e.plainByteHeaderSlots.owns(e.p,e.fn,id) {
		return "", false, nil
	}
	if !e.memoryUsesPlaces() {
		return "", false, nil
	}
	if id == 0 || int(id) >= len(e.p.Symbols) || e.p.Symbols[id].Kind != IRSymbolVar || e.p.Symbols[id].Global {
		return "", true, fmt.Errorf("typed memory: invalid local slot")
	}
	for _, captured := range e.fn.Captures {
		if captured == id {
			if value == "" { return "", true, fmt.Errorf("typed memory: captured root cannot be redeclared") }
			return value, true, nil
		}
	}
	ty, err := e.rustType(e.p.Symbols[id].Type)
	if err != nil {
		return "", true, err
	}
	if value == "" {
        if e.waitGroupOwner().localRecordType(e.p,e.p.Symbols[id].Type){
            value="std::sync::Arc::new((std::sync::Mutex::new(0),std::sync::Condvar::new()))"
        }else if zero, ok := e.sharedPrimitiveArrayZero(e.p.Symbols[id].Type, ty); ok {
			value = zero
		} else {
			value = "<" + ty + ">::default()"
		}
	}
	return e.slotCarrier(id)+"::new(" + value + ")", true, nil
}

func (e irRustEmitter) memoryInstruction(i IRInstr) (string, bool, error) {
	bind := func(expr string) (string, bool, error) {
		if len(i.Results) != 1 || i.Results[0] == 0 {
			return "", true, fmt.Errorf("typed memory: expected one instruction result")
		}
		return e.value(i.Results[0]) + " = " + expr + ";\n", true, nil
	}
	switch i.Op {
	case IRChanSend, IRChanRecv:
		return e.memoryChannelTransfer(i)
	case IRSelectCommit:
		return e.memorySelectCommit(i)
	case IRSelectReady, IRSelectChoose, IRSelectDeadlock:
		return e.memorySelect(i)
	case IRGoIndirect:
		return e.memoryGoIndirect(i)
	case IRGo, IRGoMethod, IRGoClosure:
		return e.memoryGoThread(i)
	case IRDeclare:
		if code,handled,err:=e.privatePointerLocals.declare(e,i);handled||err!=nil{return code,handled,err}
		if code,handled,err:=e.privateCallableLocals.declare(e,i);handled||err!=nil{return code,handled,err}
		if i.Symbol != 0 && int(i.Symbol) < len(e.p.Symbols) && e.p.Symbols[i.Symbol].Global {
			return "", false, nil
		}
		init, handled, err := e.memorySlotInit(i.Symbol, "")
		if !handled || err != nil {
			return "", handled, err
		}
		return e.local(i.Symbol) + " = " + init + ";\n", true, nil
	case IRMapLookup, IRLoad:
		if len(i.Places) != 1 {
			return "", false, nil
		}
		if len(i.Results) == 2 {
			expr, handled, err := e.memoryMapPlaceLoad(i.Places[0], true)
			if !handled || err != nil {
				return "", handled, err
			}
			return fmt.Sprintf("{ let (__rg_value, __rg_ok) = %s; %s = __rg_value; %s = __rg_ok; }\n",
				expr, e.value(i.Results[0]), e.value(i.Results[1])), true, nil
		}
		expr, handled, err := e.memoryPlaceLoad(i.Places[0])
		if i.Op == IRMapLookup {
			expr, handled, err = e.memoryMapPlaceLoad(i.Places[0], false)
		}
		if !handled || err != nil {
			return "", handled, err
		}
		if fast, ok := e.memoryImmediateSliceRead(i, expr); ok {
			expr = fast
		} else if fast, ok := e.memoryImmediateFieldRead(i, expr); ok {
			expr = fast
		} else if fast, ok, err := e.memoryImmediateProjectedArrayRead(i, expr); err != nil {
			return "", true, err
		} else if ok {
			expr = fast
		}
		return bind(expr)
	case IRStore:
		if len(i.Places) != 1 || len(i.Inputs) != 1 {
			return "", false, nil
		}
		old,handled,err:=e.memoryPlaceStore(i.Places[0], "(" + e.value(i.Inputs[0]) + ").clone()")
		if err!=nil||!handled{return old,handled,err}
		if fast,ok:=e.memoryImmediateFieldStore(i,old);ok{return fast,true,nil}
		return old,true,nil
	case IRIsNil:
		if len(i.Inputs) != 1 || len(i.Results) != 1 || (i.Token != token.EQL && i.Token != token.NEQ) {
			return "", true, fmt.Errorf("typed memory: invalid typed nil comparison")
		}
		id, ok := e.memoryValueType(i.Inputs[0])
		t, ok2 := e.memoryShape(id)
		if !ok || !ok2 { return "", true, fmt.Errorf("typed memory: invalid nil comparison type") }
		if t.Kind != IRTypePointer && t.Kind != IRTypeSlice && t.Kind != IRTypeMap && t.Kind != IRTypeChan {
			return "", false, nil // Other nil-capable representations are owned by their typed providers.
		} 
		if t.Kind==IRTypeChan {
			if _,err:=e.checkedChannelRepresentation(id);err!=nil{return "",true,err}
		}
		expr := "(" + e.value(i.Inputs[0]) + ").is_nil()"
		if i.Token == token.NEQ { expr = "!(" + expr + ")" }
		return bind(expr)
	case IRConvert:
		expr, handled, err := e.memoryConvert(i)
		if !handled || err != nil { return "", handled, err }
		return bind(expr)
	case IRBinary:
		if (i.Token != token.EQL && i.Token != token.NEQ) || len(i.Inputs) != 2 {
			return "", false, nil
		}
		t, ok := e.memoryValueType(i.Inputs[0])
		other, ok2 := e.memoryValueType(i.Inputs[1])
		x, ok3 := e.memoryShape(t)
		if ok && ok2 && ok3 && x.Kind == IRTypeChan {
			expr, err := e.memoryChannelComparablePair(t, other, "&("+e.value(i.Inputs[0])+")", "&("+e.value(i.Inputs[1])+")")
			if err != nil { return "", true, err }
			if i.Token == token.NEQ { expr = "!(" + expr + ")" }
			return bind(expr)
		}
		if !ok || !ok2 || !ok3 ||
			(x.Kind != IRTypePointer && x.Kind != IRTypeArray && x.Kind != IRTypeStruct) {
			return "", false, nil
		}
		if t != other {
			// Only the checked distinct assignable array/struct pair
			// extends this operation. Do not admit unrelated pointer,
			// scalar, interface or ordered comparisons here.
			y, ok := e.memoryShape(other)
			if !ok || (x.Kind != IRTypeArray && x.Kind != IRTypeStruct) || x.Kind != y.Kind {
				return "", false, nil
			}
		}
		expr, err := e.memoryComparablePairExpr(t, other, "&("+e.value(i.Inputs[0])+")", "&("+e.value(i.Inputs[1])+")")
		if err != nil {
			return "", true, err
		}
		if i.Token == token.NEQ {
			expr = "!(" + expr + ")"
		}
		return bind(expr)
	case IRRangeInit:
		expr, handled, err := e.memoryRangeInit(i)
		if !handled || err != nil { return "", handled, err }
		return bind(expr)
	case IRRangeNext:
		return e.memoryRangeNext(i)
	case IRDelete:
		if len(i.Inputs) != 2 || len(i.Results) != 0 {
			return "", true, fmt.Errorf("typed memory: delete needs evaluated map and key")
		}
		code, err := e.memoryMapDelete(i.Inputs[0], i.Inputs[1])
		return code, true, err
	case IRClear:
		if len(i.Inputs) != 1 || len(i.Results) != 0 {
			return "", true, fmt.Errorf("typed memory: clear needs evaluated map or slice")
		}
		code, err := e.memoryClear(i.Inputs[0])
		return code, true, err
	case IRCall:
		// Canonical Go builtin object selected by the typed IR. User
		// functions with the same source spelling never route here.
		if i.Symbol == 0 || int(i.Symbol) >= len(e.p.Symbols) || len(i.Results) != 0 {
			return "", false, nil
		}
		obj := e.p.Symbols[i.Symbol].Object
		if obj == types.Universe.Lookup("delete") && len(i.Inputs) == 2 {
			code, err := e.memoryMapDelete(i.Inputs[0], i.Inputs[1])
			return code, true, err
		}
		if obj == types.Universe.Lookup("clear") && len(i.Inputs) == 1 {
			code, err := e.memoryClear(i.Inputs[0])
			return code, true, err
		}
		if obj == types.Universe.Lookup("close") {
			return e.memoryChannelClose(i)
		}
		return "", false, nil
	}
	expr, handled, err := e.memoryOpExpr(i)
	if !handled || err != nil {
		return "", handled, err
	}
	// A Go copy used as an expression statement still mutates the
	// already sampled destination. Discard only its returned count,
	// not the operation or evaluation of either actual operand.
	if i.Op == IRCopy && len(i.Results) == 0 {
		return "let _ = " + expr + ";\n", true, nil
	}
	return bind(expr)
}

func (e irRustEmitter) memoryRangeType(state IRType) (string, bool, error) {
	source, ok := e.memoryShape(state.RangeSource)
	if !ok {
		return "", true, fmt.Errorf("typed memory: invalid range source")
	}
	elem := source.Elem
	template := ""
	switch source.Kind {
	case IRTypeSlice:
		template = "crate::go_memory::SliceRange<%s>"
	case IRTypeArray:
		template = fmt.Sprintf("crate::go_memory::ArrayRange<%%s, %d>", source.Len)
	case IRTypePointer:
		arr, ok := e.memoryShape(source.Elem)
		if !ok || arr.Kind != IRTypeArray {
			return "", false, nil
		}
		elem = arr.Elem
		template = fmt.Sprintf("crate::go_memory::ArrayPtrRange<%%s, %d>", arr.Len)
	case IRTypeBasic:
		if source.Basic == types.String {
			return "crate::go_string_range::StringRange", true, nil
		}
		return "", false, nil
	case IRTypeMap:
		key, err := e.rustType(source.Key)
		if err != nil {
			return "", true, err
		}
		value, err := e.rustType(source.Elem)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("crate::go_map::MapRange<%s, %s>", key, value), true, nil
	default:
		return "", false, nil
	}
	ty, err := e.rustType(elem)
	if err != nil {
		return "", true, err
	}
	return fmt.Sprintf(template, ty), true, nil
}

func (e irRustEmitter) memoryRangeInit(i IRInstr) (string, bool, error) {
	state, ok := e.memoryShape(i.Type)
	if !ok || state.Kind != IRTypeRangeState || len(i.Inputs) != 1 || i.Index < 0 || i.Index > 2 {
		return "", true, fmt.Errorf("typed memory: malformed range-init instruction")
	}
	t, ok := e.memoryValueType(i.Inputs[0])
	src, ok2 := e.memoryShape(t)
	if !ok || !ok2 || t != state.RangeSource {
		return "", true, fmt.Errorf("typed memory: range source type mismatch")
	}
	base := "(" + e.value(i.Inputs[0]) + ")"
	switch src.Kind {
	case IRTypeBasic:
		if src.Basic == types.String {
			return "crate::go_string_range::StringRange::new(" + base + ".clone())", true, nil
		}
		return "", false, nil
	case IRTypeMap:
		return base + ".range()", true, nil
	case IRTypeSlice:
		if i.Index != 2 {
			return "", true, fmt.Errorf("typed memory: index-only slice range should be a count loop")
		}
		return base + ".range()", true, nil
	case IRTypeArray:
		if i.Index != 2 {
			return "", true, fmt.Errorf("typed memory: index-only array range should be a count loop")
		}
		return base + ".clone().range()", true, nil
	case IRTypePointer:
		arr, ok := e.memoryShape(src.Elem)
		if !ok || arr.Kind != IRTypeArray || i.Index != 2 {
			return "", true, fmt.Errorf("typed memory: pointer range requires two-value array iteration")
		}
		return base + ".range_array()", true, nil
	default:
		return "", false, nil
	}
}

func (e irRustEmitter) memoryRangeNext(i IRInstr) (string, bool, error) {
	if len(i.Inputs) != 1 || i.Index < 0 || i.Index > 2 || len(i.Results) != i.Index + 1 {
		return "", true, fmt.Errorf("typed memory: malformed range-next row")
	}
	state, ok := e.memoryShape(i.Type)
	t, ok2 := e.memoryValueType(i.Inputs[0])
	if !ok || !ok2 || t != i.Type || state.Kind != IRTypeRangeState {
		return "", true, fmt.Errorf("typed memory: range state type mismatch")
	}
	src, ok := e.memoryShape(state.RangeSource)
	if !ok {
		return "", true, fmt.Errorf("typed memory: invalid range state source")
	}
	stringRange := src.Kind == IRTypeBasic && src.Basic == types.String
	if src.Kind != IRTypeMap && src.Kind != IRTypeSlice && src.Kind != IRTypeArray && src.Kind != IRTypePointer && !stringRange {
		return "", false, nil
	}
	boolID, ok := e.memoryValueType(i.Results[0])
	bt, ok2 := e.memoryShape(boolID)
	if !ok || !ok2 || bt.Kind != IRTypeBasic || bt.Basic != types.Bool {
		return "", true, fmt.Errorf("typed memory: range result begins with bool")
	}
	if i.Index >= 1 {
		key, ok := e.memoryValueType(i.Results[1])
		if !ok || key != state.RangeKey {
			return "", true, fmt.Errorf("typed memory: range key type mismatch")
		}
	}
	if i.Index == 2 {
		value, ok := e.memoryValueType(i.Results[2])
		if !ok || value != state.RangeValue {
			return "", true, fmt.Errorf("typed memory: range value type mismatch")
		}
	}
	iter := "(" + e.value(i.Inputs[0]) + ")"
	present := e.value(i.Results[0])
	if src.Kind == IRTypeMap || stringRange {
		switch i.Index {
		case 0:
			return present + " = " + iter + ".advance();\n", true, nil
		case 1:
			return fmt.Sprintf("match %s.next_key() { Some(key) => { %s = true; %s = key; }, None => { %s = false; } }\n",
				iter, present, e.value(i.Results[1]), present), true, nil
		}
	} else if i.Index != 2 {
		return "", true, fmt.Errorf("typed memory: index-only array/slice range should be a count loop")
	}
	legacy:=fmt.Sprintf("match %s.next() { Some((key, value)) => { %s = true; %s = key; %s = value; }, None => { %s = false; } }\n",
		iter, present, e.value(i.Results[1]), e.value(i.Results[2]), present)
	if fast,ok:=e.memoryImmediateSliceRangeRead(i,legacy);ok{return fast,true,nil}
	return legacy,true,nil
}

// Closure environments own the same addressable Go roots as their callers.
// Capturing a place clones the handle, not its current value.
func (e irRustEmitter) callableCapturePlace(fn *IRFunction, id IRPlaceID) (string, string, error) {
	if fn == nil || id == 0 || int(id) >= len(fn.Places) {
		return "", "", fmt.Errorf("typed memory: invalid closure capture place")
	}
	q := e
	q.fn = fn
	if q.memoryReadOnlyPlace(id) {
		return "", "", fmt.Errorf("typed memory: closure capture is not an addressable Go place")
	}
	p, handled, err := q.memoryPlace(id)
	if err != nil || !handled {
		return "", "", fmt.Errorf("typed memory: closure capture is not an addressable place: %v", err)
	}
	ty, err := q.rustType(fn.Places[id].Type)
	if err != nil {
		return "", "", err
	}
	return "(" + p + ").clone()", "crate::go_memory::Place<" + ty + ">", nil
}

// A method expression samples its supplied receiver at invocation. Project
// the checked embedded-field path through actual pointer places where needed;
// a copied by-value outer record is a read snapshot, never a substitute for
// the address of an embedded field in the caller's original storage.
func (e irRustEmitter) callableMethodReceiver(root string, rootTy, wantTy IRTypeID, fieldPath []int) (string, error) {
	if root == "" || rootTy == 0 || wantTy == 0 {
		return "", fmt.Errorf("typed memory: incomplete method-expression receiver")
	}
	current, ty := "(" + root + ").clone()", rootTy
	place, real := false, false
	read := func() string {
		if place { return "(" + current + ").load()" }
		return current
	}
	for _, index := range fieldPath {
		x, ok := e.memoryShape(ty)
		if !ok {
			return "", fmt.Errorf("typed memory: invalid method-expression receiver type")
		}
		if x.Kind == IRTypePointer {
			current = "(" + read() + ").deref_place()"
			ty, place, real = x.Elem, true, true
			x, ok = e.memoryShape(ty)
		}
		if !ok || x.Kind != IRTypeStruct || index < 0 || index >= len(x.Fields) {
			return "", fmt.Errorf("typed memory: invalid promoted method-expression field")
		}
		if !place {
			current = "crate::go_memory::Place::new(" + current + ")"
			place, real = true, false
		}
		field := e.memoryFieldName(index, x.Fields[index].Name)
		current = fmt.Sprintf("(%s).field(%d, |v| &v.%s, |v| &mut v.%s)", current, index, field, field)
		ty = x.Fields[index].Type
	}
	if ty == wantTy {
		return read(), nil
	}
	x, valid := e.memoryShape(ty)
	want, valid2 := e.memoryShape(wantTy)
	if !valid || !valid2 {
		return "", fmt.Errorf("typed memory: invalid declaring receiver type")
	}
	if x.Kind == IRTypePointer && x.Elem == wantTy {
		return "(" + read() + ").deref_place().load()", nil
	}
	if want.Kind == IRTypePointer && want.Elem == ty && place && real {
		return "(" + current + ").address()", nil
	}
	return "", fmt.Errorf("typed memory: method-expression receiver projection is not the checked declaring receiver")
}

// Emit record layouts for the actual selected concrete IR roots, not every
// generic template declared in the input. The owning emitter supplies the
// already chosen function/global type roots and associates original named
// declarations with their physical file counterparts.
func (e irRustEmitter) memoryRecordModule(roots []IRTypeID) (string, error) {
	seen := map[IRTypeID]bool{}
	var records []IRTypeID
	var recursive []IRTypeID
	var visit func(IRTypeID) error
	visit = func(id IRTypeID) error {
		if id == 0 || seen[id] {
			return nil
		}
		seen[id] = true
		if _,handled,err:=e.manualResourceType(id);handled||err!=nil{return err}
		if _,handled,err:=e.manualLocalResourceType(id);handled||err!=nil{return err}
		if _,handled,err:=e.ownedV7Type(id);handled||err!=nil{return err}
  if _,handled,err:=typedIROwnedArchiveLibraryNominalType(e.archivedOwnedCarrierBinding(),e.p,id);handled||err!=nil{return err}
		if e.interfaces!=nil&&e.interfaces.inheritedFile.ownsFileRecord(e.p,id){return nil}
		if e.testingOpaqueType(id) || e.seededRandOpaqueType(id) {
			return nil
		}
		// Only the exact prepared canonical instantiated stock Pointer
		// owner has a private typed representation. Reach its actual
		// pointee, not the owner's inaccessible unsafe.Pointer field.
		if e.interfaces!=nil&&e.interfaces.stock!=nil&&e.interfaces.stock.atomics!=nil{
			stock:=e.interfaces.stock.atomics
			if owner:=stock.pointerOwnerID(id);owner!=nil{
				if stock.source==nil||e.sharedPointers!=nil{return fmt.Errorf("unprepared or shared stock Pointer record layout")}
				records=append(records,id)
				return visit(owner.elemID)
			}
		}
		if _,ok:=e.recursiveSliceMember(id);ok{recursive=append(recursive,id)}
		t, ok := e.memoryShape(id)
		if !ok {
			return fmt.Errorf("typed memory: invalid concrete layout type")
		}
		var children []IRTypeID
		switch t.Kind {
		case IRTypeStruct:
			records = append(records, id)
			for _, f := range t.Fields { children = append(children, f.Type) }
		case IRTypeTuple:
			for _, f := range t.Fields { children = append(children, f.Type) }
		case IRTypePointer, IRTypeSlice, IRTypeArray, IRTypeChan:
			children = append(children, t.Elem)
		case IRTypeMap:
			children = append(children, t.Key, t.Elem)
		case IRTypeSignature:
			children = append(children, t.Params...)
			children = append(children, t.Results...)
		case IRTypeRangeState:
			children = append(children, t.RangeSource, t.RangeKey, t.RangeValue)
		case IRTypeParam, IRTypeUnion:
			return fmt.Errorf("typed memory: unresolved parameter in concrete layout graph")
		}
		for _, child := range children {
			if err := visit(child); err != nil { return err }
		}
		return nil
	}
	for _, id := range roots {
		if err := visit(id); err != nil { return "", err }
	}
	sort.Slice(records, func(i,j int)bool{return records[i]<records[j]})
	sort.Slice(recursive,func(i,j int)bool{return recursive[i]<recursive[j]})
	var out strings.Builder
	for _,id:=range recursive{
		code,err:=e.recursiveSliceDecl(id);if err!=nil{return "",err}
		out.WriteString(code)
	}
	for _, id := range records {
		code, handled, err := e.memoryRecordDecl(id)
		if err != nil || !handled { return "", fmt.Errorf("typed memory: concrete record %d: %v", id, err) }
		out.WriteString(code)
	}
	return out.String(), nil
}
