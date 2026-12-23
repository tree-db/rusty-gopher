package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"sort"
)

type addressableReflectOp uint8

const (
	reflectRecordPointer addressableReflectOp = iota + 1
	reflectValueString
	reflectValueElem
	reflectValueType
	reflectValueCount
	reflectValueField
	reflectValueValid
	reflectValueKind
	reflectValueSet
	reflectValueBool
	reflectValueSetString
	reflectValueSetInt
	reflectValueLen
	reflectValueNil
	reflectValuePut
	reflectTypeElem
	reflectTypeKind
	reflectTypeField
	reflectTagLookup
	reflectTagGet
	reflectNewInt
	reflectZeroElem
	reflectMakeMap
	reflectAppendOne
)

type addressableReflectValuePlan struct {
	root     *addressableReflectRecord
	types    *readOnlyReflectTypes
	kind     *types.Named
	calls    map[*ast.CallExpr]addressableReflectOp
	tags     map[*ast.SelectorExpr]bool
	qual     map[*ast.Ident]bool
	metadata [][]readOnlyReflectTagPair
}

func (q *addressableReflectValuePlan) stockCall(c *ast.CallExpr, name string, params, results []types.Type) *ast.Ident {
	p := q.root.pkg
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil || c.Ellipsis.IsValid() || len(c.Args) != len(params) || p.Info.Selections[s] != nil {
		return nil
	}
	f, _ := p.Info.Uses[s.Sel].(*types.Func)
	x, _ := ast.Unparen(s.X).(*ast.Ident)
	if f == nil || f.Name() != name || f.Pkg() != q.types.stock ||
		q.types.stock.Scope().Lookup(name) != f || x == nil {
		return nil
	}
	binding, _ := p.Info.Uses[x].(*types.PkgName)
	if binding == nil || binding.Imported() != q.types.stock ||
		!readOnlyReflectSignature(f.Type().(*types.Signature), params, results) {
		return nil
	}
	return x
}

func (q *addressableReflectValuePlan) classifyCall(c *ast.CallExpr) addressableReflectOp {
	p, r := q.root.pkg, q.types
	str, b, i := types.Typ[types.String], types.Typ[types.Bool], types.Typ[types.Int]
	value, typ, field := []types.Type{r.value}, []types.Type{r.typ}, []types.Type{r.field}
	kind, boolean, integer := []types.Type{q.kind}, []types.Type{b}, []types.Type{i}
	text := []types.Type{str}
	for _, row := range []struct{
		op addressableReflectOp
		name string
		recv *types.Named
		params, results []types.Type
	}{
		{reflectValueElem, "Elem", r.value, nil, value},
		{reflectValueType, "Type", r.value, nil, typ},
		{reflectValueCount, "NumField", r.value, nil, integer},
		{reflectValueField, "Field", r.value, integer, value},
		{reflectValueValid, "IsValid", r.value, nil, boolean},
		{reflectValueKind, "Kind", r.value, nil, kind},
		{reflectValueSet, "Set", r.value, value, nil},
		{reflectValueBool, "SetBool", r.value, boolean, nil},
		{reflectValueSetString, "SetString", r.value, text, nil},
		{reflectValueSetInt, "SetInt", r.value, []types.Type{types.Typ[types.Int64]}, nil},
		{reflectValueLen, "Len", r.value, nil, integer},
		{reflectValueNil, "IsNil", r.value, nil, boolean},
		{reflectValuePut, "SetMapIndex", r.value, []types.Type{r.value,r.value}, nil},
		{reflectTypeElem, "Elem", r.typ, nil, typ},
		{reflectTypeKind, "Kind", r.typ, nil, kind},
		{reflectTypeField, "Field", r.typ, integer, field},
		{reflectTagLookup, "Lookup", r.tag, text, []types.Type{str,b}},
		{reflectTagGet, "Get", r.tag, text, text},
	}{
		if readOnlyReflectMethod(p,c,row.recv,row.name,row.params,row.results) != nil {
			return row.op
		}
	}
	if x := q.stockCall(c,"ValueOf",[]types.Type{types.Universe.Lookup("any").Type()},value); x != nil {
		if c == q.root.seed {
			q.qual[x] = true
			return reflectRecordPointer
		}
		if types.Identical(types.Default(p.Info.TypeOf(c.Args[0])), str) {
			q.qual[x] = true
			return reflectValueString
		}
		return 0
	}
	for _, row := range []struct { op addressableReflectOp; name string }{
		{reflectNewInt,"New"}, {reflectZeroElem,"Zero"}, {reflectMakeMap,"MakeMap"},
	}{
		if x := q.stockCall(c,row.name,typ,value); x != nil {
			q.qual[x] = true
			return row.op
		}
	}
	// reflect.Append has the stock variadic signature. The observable
	// storage adapter certifies exactly one supplied element, not spreads
	// or a multi-element grow whose old capacity extends past old length.
	if len(c.Args) == 2 && !c.Ellipsis.IsValid() {
		s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if s != nil && p.Info.Selections[s] == nil {
			x, _ := ast.Unparen(s.X).(*ast.Ident)
			f, _ := p.Info.Uses[s.Sel].(*types.Func)
			canonical, _ := r.stock.Scope().Lookup("Append").(*types.Func)
			if x != nil && f != nil && f == canonical {
				binding, _ := p.Info.Uses[x].(*types.PkgName)
				sig := f.Type().(*types.Signature)
				if binding != nil && binding.Imported() == r.stock && sig.Recv() == nil && sig.TypeParams().Len() == 0 &&
					sig.Variadic() && sig.Params().Len() == 2 && sig.Results().Len() == 1 &&
					types.Identical(sig.Params().At(0).Type(),r.value) &&
					types.Identical(sig.Params().At(1).Type(),types.NewSlice(r.value)) &&
					types.Identical(sig.Results().At(0).Type(),r.value) {
					q.qual[x] = true
					return reflectAppendOne
				}
			}
		}
	}
	return 0
}

func (q *addressableReflectValuePlan) role(t types.Type) string {
	if t == nil {
		return ""
	}
	switch {
	case types.Identical(t,q.types.value):
		return "value"
	case types.Identical(t,q.types.typ):
		return "type"
	case types.Identical(t,q.types.field):
		return "field"
	case types.Identical(t,q.types.tag):
		return "tag"
	case types.Identical(t,q.kind):
		return "kind"
	}
	if m, ok := types.Unalias(t).(*types.Map); ok && types.Identical(m.Key(),types.Typ[types.String]) &&
		types.Identical(m.Elem(),q.types.value) {
		return "slots"
	}
	if m, ok := t.(*types.Tuple); ok && m.Len() == 2 && types.Identical(m.At(0).Type(),q.types.value) &&
		types.Identical(m.At(1).Type(),types.Typ[types.Bool]) {
		return "value-ok"
	}
	return ""
}

func reflectRecordOuter(x ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	for {
		p, ok := parents[x].(*ast.ParenExpr)
		if !ok {
			return x
		}
		x = p
	}
}

func (q *addressableReflectValuePlan) localPlace(x ast.Expr) bool {
	p := q.root.pkg
	switch a := ast.Unparen(x).(type) {
	case *ast.IndexExpr:
		return q.role(p.Info.TypeOf(a.X)) == "slots" && q.localPlace(a.X)
	case *ast.Ident:
		v, _ := p.Info.ObjectOf(a).(*types.Var)
		body := q.root.decl.Body
		return v != nil && v.Pkg() == p.Type && body.Lbrace < v.Pos() && v.Pos() < body.Rbrace
	}
	return false
}

func (q *addressableReflectValuePlan) nestedOp(x ast.Expr) addressableReflectOp {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	return q.calls[n]
}

func (q *addressableReflectValuePlan) validUse(x ast.Expr, parents map[ast.Node]ast.Node) bool {
	p := q.root.pkg
	tv, ok := p.Info.Types[x]
	if !ok {
		return true
	}
	role := q.role(tv.Type)
	if role == "" {
		return true
	}
	var n = reflectRecordOuter(x, parents)
	if n != x {
		// Its outer parenthesis will be checked with the same typed role.
		return true
	}
	parent := parents[n]
	if tv.IsType() {
		// The checked locals and closed map have the only explicit Value
		// or map-of-Value type expressions in the source body.
		switch s := parent.(type) {
		case *ast.ValueSpec:
			return role == "value" && s.Type == x
		case *ast.MapType:
			return role == "value" && s.Value == x && q.role(p.Info.TypeOf(s)) == "slots"
		case *ast.CompositeLit:
			return role == "slots" && s.Type == x && len(s.Elts) == 0
		}
		return false
	}
	if id, ok := x.(*ast.Ident); ok {
		if _, variable := p.Info.ObjectOf(id).(*types.Var); variable && !q.localPlace(id) {
			return false
		}
	}
	switch s := parent.(type) {
	case *ast.SelectorExpr:
		if s.X != x {
			return false
		}
		if q.tags[s] {
			return role == "field"
		}
		call, _ := parents[reflectRecordOuter(s, parents)].(*ast.CallExpr)
		return call != nil && q.calls[call] != 0
	case *ast.CallExpr:
		// Non-reflection methods, builtins, boxing and arbitrary calls
		// may not receive an owned Value, Type, Kind, or StructTag.
		return q.calls[s] != 0
	case *ast.IndexExpr:
		return s.X == x && role == "slots"
	case *ast.AssignStmt:
		if s.Tok != token.DEFINE && s.Tok != token.ASSIGN {
			return false
		}
		for _, left := range s.Lhs {
			if left == x {
				return role == "value" || role == "type" || role == "tag" || role == "kind" || role == "slots"
			}
		}
		for i, right := range s.Rhs {
			if right != x {
				continue
			}
			if len(s.Lhs) == len(s.Rhs) {
				return q.localPlace(s.Lhs[i]) && q.role(p.Info.TypeOf(s.Lhs[i])) == role
			}
			return i == 0 && len(s.Rhs) == 1 && len(s.Lhs) == 2 &&
				(role == "value-ok" || role == "value") && q.localPlace(s.Lhs[0]) &&
				q.role(p.Info.TypeOf(s.Lhs[0])) == "value" &&
				types.Identical(p.Info.TypeOf(s.Lhs[1]),types.Typ[types.Bool])
		}
	case *ast.SwitchStmt:
		return s.Tag == x && role == "kind"
	case *ast.CaseClause:
		if role == "kind" && tv.Value != nil {
			for _, v := range s.List {
				if v == x {
					return true
				}
			}
		}
	case *ast.BinaryExpr:
		return role == "kind" && (s.Op == token.EQL || s.Op == token.NEQ) &&
			q.role(p.Info.TypeOf(s.X)) == q.role(p.Info.TypeOf(s.Y))
	}
	return false
}

// Does not approve initialization, native fault lowering, or the heap
// profile. The pure plan closes actual reflect-typed uses in this one
// physical function. A transaction must still close the provider binding,
// other peers, addressable view ABI and terminal fault policy.
func planAddressableReflectValues(q *addressableReflectRecord) *addressableReflectValuePlan {
	if q == nil {
		return nil
	}
	p, r := q.pkg, importedReadOnlyReflectTypes(q.pkg)
	if r == nil {
		return nil
	}
	obj, _ := r.stock.Scope().Lookup("Kind").(*types.TypeName)
	if obj == nil || obj.IsAlias() {
		return nil
	}
	kind, _ := obj.Type().(*types.Named)
	if kind == nil || kind.Obj() != obj || !types.Identical(kind.Underlying(),types.Typ[types.Uint]) {
		return nil
	}
	out := &addressableReflectValuePlan{root:q, types:r, kind:kind,
		calls:map[*ast.CallExpr]addressableReflectOp{}, tags:map[*ast.SelectorExpr]bool{}, qual:map[*ast.Ident]bool{}}
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	good := true
	keys := map[string]bool{}
	ast.Inspect(q.decl.Body,func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack)>0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack,n)
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SelectStmt:
			good=false
		case *ast.CallExpr:
			if op:=out.classifyCall(x); op!=0 {
				out.calls[x]=op
				if op==reflectTagLookup || op==reflectTagGet {
					v:=p.Info.Types[x.Args[0]].Value
					if v==nil || v.Kind()!=constant.String || len(constant.StringVal(v))>128 {
						good=false
					} else {
						keys[constant.StringVal(v)]=true
					}
				}
			}
		case *ast.SelectorExpr:
			obj, path, _ := types.LookupFieldOrMethod(r.field,false,r.stock,"Tag")
			if sel:=p.Info.Selections[x]; sel!=nil && sel.Kind()==types.FieldVal &&
				types.Identical(sel.Recv(),r.field) && len(path)==1 && sel.Obj()==obj && types.Identical(p.Info.TypeOf(x),r.tag) {
				out.tags[x]=true
				break
			}
			if id,ok:=ast.Unparen(x.X).(*ast.Ident); ok {
				if pn,ok:=p.Info.Uses[id].(*types.PkgName); ok && pn.Imported()==r.stock {
					o:=p.Info.Uses[x.Sel]
					if o!=nil && o.Pkg()==r.stock && r.stock.Scope().Lookup(o.Name())==o {
						switch a:=o.(type) {
						case *types.TypeName:
							if a.Type()==r.value { out.qual[id]=true }
						case *types.Const:
							if types.Identical(a.Type(),kind) && p.Info.Types[x].Value!=nil {
								val,_:=constant.Uint64Val(a.Val())
								switch val {
								case 0,1,2,20,21,22,23,24,25:
									out.qual[id]=true
								}
							}
						}
					}
				}
			}
		}
		return true
	})
	if !good || len(keys) > 64 || out.calls[q.elem]!=reflectValueElem || out.calls[q.seed]!=reflectRecordPointer {
		return nil
	}
	for call, op := range out.calls {
		switch op {
		case reflectValueSet:
			switch out.nestedOp(call.Args[0]) {
			case reflectNewInt, reflectAppendOne, reflectMakeMap:
			default:
				return nil
			}
		case reflectAppendOne:
			if v := out.nestedOp(call.Args[1]); v != reflectValueString && v != reflectZeroElem {
				return nil
			}
		case reflectMakeMap:
			if out.nestedOp(call.Args[0]) != reflectValueType {
				return nil
			}
		case reflectNewInt, reflectZeroElem:
			if out.nestedOp(call.Args[0]) != reflectTypeElem {
				return nil
			}
		}
	}
	for n:=range parents {
		if id,ok:=n.(*ast.Ident); ok {
			if pn,ok:=p.Info.Uses[id].(*types.PkgName); ok && pn.Imported()==r.stock && !out.qual[id] {
				return nil
			}
		}
		if x,ok:=n.(ast.Expr); ok && !out.validUse(x,parents) {
			return nil
		}
	}
	names:=make([]string,0,len(keys))
	for k:=range keys { names=append(names,k) }
	sort.Strings(names)
	st:=q.typ.Underlying().(*types.Struct)
	total := 0
	for i:=range q.fields {
		var row []readOnlyReflectTagPair
		tag := reflect.StructTag(st.Tag(i))
		if len(tag) > 16<<10 {
			return nil
		}
		for _, k:=range names {
			if value,present:=tag.Lookup(k); present {
				total += len(k) + len(value)
				if total > 64<<10 {
					return nil
				}
				row=append(row,readOnlyReflectTagPair{k,value})
			}
		}
		out.metadata=append(out.metadata,row)
	}
	return out
}
