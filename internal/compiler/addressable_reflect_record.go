package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type addressableReflectKind uint8

const (
	reflectSlotBool addressableReflectKind = iota + 1
	reflectSlotString
	reflectSlotIntPointer
	reflectSlotStrings
	reflectSlotAnys
	reflectSlotStringMap
)

type addressableReflectField struct {
	field *types.Var
	kind  addressableReflectKind
}

type addressableReflectInput struct {
	address *ast.UnaryExpr
	local   *types.Var
}

type addressableReflectRecord struct {
	pkg     *Package
	decl    *ast.FuncDecl
	fn      *types.Func
	param   *types.Var
	root    *types.Var
	seed    *ast.CallExpr // direct stock reflect.ValueOf(formal)
	elem    *ast.CallExpr // direct Value.Elem of that seed
	typ     *types.Named
	fields  []addressableReflectField
	inputs  map[*ast.CallExpr]addressableReflectInput
}

func addressableReflectAny(t types.Type) bool {
	s, _ := types.Unalias(t).(*types.Interface)
	return s != nil && s.Empty()
}

func addressableReflectFieldKind(t types.Type) addressableReflectKind {
	switch n := types.Unalias(t).(type) {
	case *types.Basic:
		switch n.Kind() {
		case types.Bool:
			return reflectSlotBool
		case types.String:
			return reflectSlotString
		}
	case *types.Pointer:
		if types.Identical(n.Elem(), types.Typ[types.Int]) {
			return reflectSlotIntPointer
		}
	case *types.Slice:
		if types.Identical(n.Elem(), types.Typ[types.String]) {
			return reflectSlotStrings
		}
		if addressableReflectAny(n.Elem()) {
			return reflectSlotAnys
		}
	case *types.Map:
		if types.Identical(n.Key(), types.Typ[types.String]) && types.Identical(n.Elem(), types.Typ[types.String]) {
			return reflectSlotStringMap
		}
	}
	return 0
}

// This prepares a storage owner only. It does not authorize the reflect
// import, route calls, or install the ABI. Actual Value consumers still
// need their complete same-owner proof before this can be used by emission.
func planAddressableReflectRecord(p *Package, d *ast.FuncDecl) *addressableReflectRecord {
	if p == nil || p.ForTest != "" || p.Type == nil || p.Info == nil || d == nil ||
		d.Recv != nil || d.Body == nil || d.Type.TypeParams != nil {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Exported() || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() ||
		p.Type.Scope().Lookup(f.Name()) != f {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() == 0 || sig.Params().Len() > 4 {
		return nil
	}
	stock := importedReadOnlyReflectTypes(p)
	if stock == nil {
		return nil
	}
	actualValueOf, _ := stock.stock.Scope().Lookup("ValueOf").(*types.Func)
	anyType := types.Universe.Lookup("any").Type()
	if actualValueOf == nil || !readOnlyReflectSignature(actualValueOf.Type().(*types.Signature),
		[]types.Type{anyType}, []types.Type{stock.value}) {
		return nil
	}
	parents := map[ast.Node]ast.Node{}
	owners := map[*types.Var]*ast.ValueSpec{}
	foundDecl := false
	for _, file := range p.Files {
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if len(stack) != 0 {
				parents[n] = stack[len(stack)-1]
			}
			stack = append(stack, n)
			if n == d {
				foundDecl = true
			}
			if v, ok := n.(*ast.ValueSpec); ok {
				for _, id := range v.Names {
					if obj, ok := p.Info.Defs[id].(*types.Var); ok {
						owners[obj] = v
					}
				}
			}
			return true
		})
	}
	if !foundDecl {
		return nil
	}

	paramAt, q := -1, &addressableReflectRecord{pkg: p, decl: d, fn: f,
		inputs: map[*ast.CallExpr]addressableReflectInput{}}
	var seedUse *ast.Ident
	// The initial reflected pointer is taken once, from exactly one formal.
	// Accept the declaration only as a direct unconditional body statement;
	// subsequent data/control flow must be proved by the consumer.
	for _, s := range d.Body.List {
		v, x := readOnlyReflectOneDefine(p, s)
		if v == nil || !types.Identical(v.Type(), stock.value) {
			continue
		}
		elem, _ := x.(*ast.CallExpr)
		sel := readOnlyReflectMethod(p, elem, stock.value, "Elem", nil, []types.Type{stock.value})
		if sel == nil {
			continue
		}
		seed, _ := ast.Unparen(sel.X).(*ast.CallExpr)
		if seed == nil || seed.Ellipsis.IsValid() || len(seed.Args) != 1 {
			continue
		}
		fun, _ := ast.Unparen(seed.Fun).(*ast.SelectorExpr)
		if fun == nil || p.Info.Uses[fun.Sel] != actualValueOf || p.Info.Selections[fun] != nil {
			continue
		}
		id, _ := ast.Unparen(fun.X).(*ast.Ident)
		if id == nil {
			continue
		}
		binding, _ := p.Info.Uses[id].(*types.PkgName)
		if binding == nil || binding.Imported() != stock.stock {
			continue
		}
		seedID, formal := readOnlyReflectIdent(p, seed.Args[0], false)
		if formal == nil || !addressableReflectAny(formal.Type()) {
			continue
		}
		for i := 0; i < sig.Params().Len(); i++ {
			if sig.Params().At(i) != formal {
				continue
			}
			if paramAt != -1 {
				return nil
			}
			paramAt, seedUse = i, seedID
			q.param, q.root, q.seed, q.elem = formal, v, seed, elem
		}
	}
	if paramAt == -1 {
		return nil
	}
	for id, obj := range p.Info.Uses {
		if obj == q.param && id != seedUse {
			return nil
		}
		if obj != f {
			continue
		}
		var source ast.Node = id
		for {
			if par, ok := parents[source].(*ast.ParenExpr); ok {
				source = par
				continue
			}
			break
		}
		call, _ := parents[source].(*ast.CallExpr)
		if call == nil || call.Fun != source || call.Ellipsis.IsValid() || len(call.Args) != sig.Params().Len() {
			return nil
		}
		addr, _ := ast.Unparen(call.Args[paramAt]).(*ast.UnaryExpr)
		if addr == nil || addr.Op != token.AND {
			return nil
		}
		_, local := readOnlyReflectIdent(p, addr.X, false)
		if local == nil || local.Pkg() != p.Type || !p.Info.Types[addr.X].Addressable() ||
			owners[local] == nil || !compatibleReflectSlotLocal(parents, owners[local], call) {
			return nil
		}
		record, _ := types.Unalias(local.Type()).(*types.Named)
		if record == nil || record.Obj().Pkg() != p.Type || record.Obj().Parent() != p.Type.Scope() ||
			record.TypeArgs().Len() != 0 || record.TypeParams().Len() != 0 ||
			q.typ != nil && q.typ != record {
			return nil
		}
		if q.typ == nil {
			st, _ := record.Underlying().(*types.Struct)
			if st == nil || st.NumFields() == 0 || st.NumFields() > 64 {
				return nil
			}
			for i := 0; i < st.NumFields(); i++ {
				field := st.Field(i)
				kind := addressableReflectFieldKind(field.Type())
				if !field.Exported() || field.Embedded() || kind == 0 {
					return nil
				}
				q.fields = append(q.fields, addressableReflectField{field, kind})
			}
			q.typ = record
		}
		q.inputs[call] = addressableReflectInput{addr, local}
	}
	if len(q.inputs) == 0 {
		return nil
	}
	return q
}

func compatibleReflectSlotLocal(parents map[ast.Node]ast.Node, declaration *ast.ValueSpec, call *ast.CallExpr) bool {
	// Both nodes must belong to the same ordinary named frame. An address
	// of a Go package global or a value captured from another frame does
	// not have the same local ownership contract.
	frame := func(n ast.Node) *ast.FuncDecl {
		for ; n != nil; n = parents[n] {
			switch f := n.(type) {
			case *ast.FuncDecl:
				return f
			case *ast.FuncLit:
				return nil
			}
		}
		return nil
	}
	d, c := frame(declaration), frame(call)
	return d != nil && d == c
}

// Given the established ordinary Ptr<Record> slot, build a view whose reads
// and writes operate on that same object. No struct value is sampled here.
// Each later load clones only the Go value/header, and set updates the field
// in place. A native caller must also install exact Value/Type use and panic
// behavior before calling this renderer.
func (e Emitter) renderAddressableReflectOwner(q *addressableReflectRecord, call *ast.CallExpr) string {
	if q == nil || e.c == nil || e.c.rustLayout != nil || e.p != q.pkg || !e.production() {
		return ""
	}
	input, ok := q.inputs[call]
	if !ok || e.slotVar(input.address.X) != input.local || e.ptrElem(e.p.Info.TypeOf(input.address)) != q.typ ||
		e.recursivePointer(e.p.Info.TypeOf(input.address)) != nil {
		return ""
	}
	const rt = "crate::go_reflect_record"
	var fields strings.Builder
	for _, f := range q.fields {
		variant := reflectSlotVariant(f.kind)
		if variant == "" || f.kind == reflectSlotAnys && !e.c.hasOrdinaryAnyDataRole(e.p) {
			return ""
		}
		field := name(f.field.Name())
		fmt.Fprintf(&fields, "%s::Field::new(%s::Kind::%s, |r| %s::Data::%s(r.%s.clone()), "+
			"|r, v| if let %s::Data::%s(x) = v { r.%s = x; true } else { false }), ",
			rt, rt, variant, rt, variant, field, rt, variant, field)
	}
	return rt + "::Record::new(" + e.eval(input.address, nil) + ", vec![" + fields.String() + "])"
}

func reflectSlotVariant(k addressableReflectKind) string {
	switch k {
	case reflectSlotBool:
		return "Bool"
	case reflectSlotString:
		return "String"
	case reflectSlotIntPointer:
		return "IntPointer"
	case reflectSlotStrings:
		return "Strings"
	case reflectSlotAnys:
		return "Anys"
	case reflectSlotStringMap:
		return "StringMap"
	}
	return ""
}

// This subordinate ABI is not a general reflection engine. No arbitrary
// dynamic Go types, method calls, panic handling or hidden file data enter it.
const addressableReflectRecordRuntime = /* RUST */ `
use crate::go_closed_any::ScalarAny;
use crate::go_map::Map;
use crate::go_ptr::Ptr;
use crate::go_slice::Slice;
use crate::go_string::Str;
use std::rc::Rc;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub(crate) enum Kind { Bool, String, IntPointer, Strings, Anys, StringMap }

#[derive(Clone)]
pub(crate) enum Data {
    Bool(bool), String(Str), IntPointer(Ptr<i64>), Strings(Slice<Str>),
    Anys(Slice<ScalarAny>), StringMap(Map<Str, Str>),
}

pub(crate) struct Field<R> {
    kind: Kind,
    read: fn(&R) -> Data,
    write: fn(&mut R, Data) -> bool,
}
impl<R> Field<R> {
    pub(crate) fn new(kind: Kind, read: fn(&R) -> Data, write: fn(&mut R, Data) -> bool) -> Self {
        Self {kind, read, write}
    }
}

trait Storage {
    fn len(&self) -> usize;
    fn kind(&self, i: usize) -> Option<Kind>;
    fn read(&self, i: usize) -> Data;
    fn write(&self, i: usize, value: Data) -> bool;
}
struct Live<R> { owner: Ptr<R>, fields: Vec<Field<R>> }
impl<R> Storage for Live<R> {
    fn len(&self) -> usize { self.fields.len() }
    fn kind(&self, i: usize) -> Option<Kind> { self.fields.get(i).map(|f| f.kind) }
    fn read(&self, i: usize) -> Data { self.owner.with(self.fields[i].read) }
    fn write(&self, i: usize, value: Data) -> bool {
        self.owner.with_mut(|r| (self.fields[i].write)(r, value))
    }
}

// The owning Ptr, and not the record value, is kept alive by every
// copied field descriptor, including one stored in a Go map.
#[derive(Clone)]
pub(crate) struct Record(Rc<dyn Storage>);
impl Record {
    pub(crate) fn new<R: 'static>(owner: Ptr<R>, fields: Vec<Field<R>>) -> Self {
        Self(Rc::new(Live {owner, fields}))
    }
    pub(crate) fn field_count(&self) -> i64 { self.0.len() as i64 }
    pub(crate) fn field(&self, index: i64) -> Option<Slot> {
        let index = usize::try_from(index).ok()?;
        Some(Slot { storage: self.0.clone(), index, kind: self.0.kind(index)? })
    }
}

#[derive(Clone)]
pub(crate) struct Slot { storage: Rc<dyn Storage>, index: usize, kind: Kind }
impl Slot {
    pub(crate) fn kind(&self) -> Kind { self.kind }
    pub(crate) fn read(&self) -> Data { self.storage.read(self.index) }
    // The caller must check a false result under the exact Go mutation
    // contract. Here a wrong dynamic kind never changes the owner.
    pub(crate) fn write(&self, value: Data) -> bool { self.storage.write(self.index, value) }
}
`
