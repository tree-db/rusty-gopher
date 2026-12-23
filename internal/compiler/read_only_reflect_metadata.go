package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

type readOnlyReflectOp uint8

const (
	readOnlyReflectElem readOnlyReflectOp = iota + 1
	readOnlyReflectType
	readOnlyReflectCount
	readOnlyReflectField
	readOnlyReflectLookup
	readOnlyReflectGet
)

type readOnlyReflectTypes struct {
	stock                  *types.Package
	value, typ, field, tag *types.Named
}

func importedReadOnlyReflectTypes(p *Package) *readOnlyReflectTypes {
	if p == nil || p.Type == nil || p.Info == nil {
		return nil
	}
	var stock *types.Package
	for _, imp := range p.Type.Imports() {
		if imp.Path() == "reflect" {
			if stock != nil || imp.Name() != "reflect" {
				return nil
			}
			stock = imp
		}
	}
	if stock == nil {
		return nil
	}
	named := func(name string) *types.Named {
		obj, _ := stock.Scope().Lookup(name).(*types.TypeName)
		if obj == nil || obj.IsAlias() || obj.Pkg() != stock {
			return nil
		}
		n, _ := obj.Type().(*types.Named)
		if n != nil && n.Obj() == obj && n.TypeParams().Len() == 0 {
			return n
		}
		return nil
	}
	q := &readOnlyReflectTypes{stock, named("Value"), named("Type"), named("StructField"), named("StructTag")}
	if q.value == nil || q.typ == nil || q.field == nil || q.tag == nil ||
		!types.Identical(q.tag.Underlying(), types.Typ[types.String]) {
		return nil
	}
	return q
}

type readOnlyReflectFunction struct {
	pkg     *Package
	decl    *ast.FuncDecl
	fn      *types.Func
	param   *types.Var
	stock   *readOnlyReflectTypes
	calls   map[*ast.CallExpr]readOnlyReflectOp
	tags    map[*ast.SelectorExpr]bool
	uses    map[*ast.Ident]bool // actual checked stock package qualifiers
	keys    []string
	indexes []int64 // constant Field indices; prove against every caller
}

type readOnlyReflectMetadataArg struct {
	function *readOnlyReflectFunction
	address  *ast.UnaryExpr
	record   *types.Named
	fields   [][]readOnlyReflectTagPair
}

type readOnlyReflectTagPair struct {
	key   string
	value string
}

type readOnlyReflectPackage struct {
	pkg     *Package
	bodies  map[*ast.FuncDecl]*readOnlyReflectFunction
	calls   map[*ast.CallExpr]*readOnlyReflectMetadataArg
	imports map[*ast.ImportSpec]*ast.File // only complete physical bindings
}

func readOnlyReflectMethod(p *Package, n *ast.CallExpr, receiver *types.Named, name string,
	params, results []types.Type) *ast.SelectorExpr {
	if n == nil || receiver == nil || n.Ellipsis.IsValid() {
		return nil
	}
	sel, _ := n.Fun.(*ast.SelectorExpr)
	if sel == nil || sel.Sel.Name != name {
		return nil
	}
	selected := p.Info.Selections[sel]
	if selected == nil || selected.Kind() != types.MethodVal || len(selected.Index()) != 1 ||
		!types.Identical(selected.Recv(), receiver) || !types.Identical(p.Info.TypeOf(sel.X), receiver) {
		return nil
	}
	fn, _ := selected.Obj().(*types.Func)
	wanted, _, _ := types.LookupFieldOrMethod(receiver, false, receiver.Obj().Pkg(), name)
	if fn == nil || wanted != fn || fn.Pkg() != receiver.Obj().Pkg() || fn.Origin() != fn || len(n.Args) != len(params) {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if !readOnlyReflectSignature(sig, params, results) {
		return nil
	}
	return sel
}

func readOnlyReflectSignature(sig *types.Signature, params, results []types.Type) bool {
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 ||
		sig.Params().Len() != len(params) || sig.Results().Len() != len(results) {
		return false
	}
	for i, t := range params {
		if !types.Identical(sig.Params().At(i).Type(), t) {
			return false
		}
	}
	for i, t := range results {
		if !types.Identical(sig.Results().At(i).Type(), t) {
			return false
		}
	}
	return true
}

func readOnlyReflectIdent(p *Package, x ast.Expr, def bool) (*ast.Ident, *types.Var) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil, nil
	}
	if def {
		v, _ := p.Info.Defs[id].(*types.Var)
		return id, v
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	return id, v
}

func readOnlyReflectOneDefine(p *Package, n ast.Node) (*types.Var, ast.Expr) {
	d, _ := n.(*ast.AssignStmt)
	if d == nil || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
		return nil, nil
	}
	id, v := readOnlyReflectIdent(p, d.Lhs[0], true)
	if v == nil || id.Name == "_" {
		return nil, nil
	}
	return v, ast.Unparen(d.Rhs[0])
}

func readOnlyReflectZero(p *Package, x ast.Expr) bool {
	v := p.Info.Types[x].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

// This is a genuine original loop bound, not an assumption based on
// source spelling or an artificial field dictionary. The counter and
// bound cannot be re-bound, addressed, or used as range destinations.
func readOnlyReflectIndex(p *Package, field *ast.CallExpr, index ast.Expr, typ *types.Var,
	stock *readOnlyReflectTypes, parents map[ast.Node]ast.Node) (int64, bool, bool) {
	return checkedReflectCountIndex(p, field, index, typ, stock.typ, parents)
}

func checkedReflectCountIndex(p *Package, field *ast.CallExpr, index ast.Expr, owner *types.Var,
	countType *types.Named, parents map[ast.Node]ast.Node) (int64, bool, bool) {
	if v := p.Info.Types[index].Value; v != nil && v.Kind() == constant.Int {
		i, ok := constant.Int64Val(v)
		return i, true, ok && i >= 0
	}
	_, v := readOnlyReflectIdent(p, index, false)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return 0, false, false
	}
	for node := parents[field]; node != nil; node = parents[node] {
		loop, _ := node.(*ast.ForStmt)
		if loop == nil || field.Pos() <= loop.Body.Lbrace || field.End() > loop.Body.Rbrace {
			continue
		}
		init, _ := loop.Init.(*ast.AssignStmt)
		cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
		post, _ := loop.Post.(*ast.IncDecStmt)
		if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 2 ||
			!readOnlyReflectZero(p, init.Rhs[0]) || cond == nil || cond.Op != token.LSS ||
			post == nil || post.Tok != token.INC {
			continue
		}
		_, i := readOnlyReflectIdent(p, init.Lhs[0], true)
		_, bound := readOnlyReflectIdent(p, init.Lhs[1], true)
		_, lhs := readOnlyReflectIdent(p, cond.X, false)
		_, rhs := readOnlyReflectIdent(p, cond.Y, false)
		_, step := readOnlyReflectIdent(p, post.X, false)
		num, _ := ast.Unparen(init.Rhs[1]).(*ast.CallExpr)
		sel := readOnlyReflectMethod(p, num, countType, "NumField", nil, []types.Type{types.Typ[types.Int]})
		if i != v || bound == nil || lhs != i || rhs != bound || step != i || sel == nil {
			continue
		}
		_, rec := readOnlyReflectIdent(p, sel.X, false)
		if rec != owner {
			continue
		}
		valid := true
		for id, obj := range p.Info.Uses {
			if obj != i && obj != bound {
				continue
			}
			host := fixtureOuter(id, parents)
			switch n := parents[host].(type) {
			case *ast.IncDecStmt:
				valid = valid && n == post && obj == i
			case *ast.UnaryExpr:
				valid = valid && n.Op != token.AND
			case *ast.AssignStmt:
				for _, x := range n.Lhs {
					valid = valid && x != host
				}
			case *ast.RangeStmt:
				valid = valid && n.Key != host && n.Value != host
			}
		}
		return 0, false, valid
	}
	return 0, false, false
}

// Analyze a private read-only reflector independently of its peer file
// bindings. A method mutating or escaping a reflect.Value is not this role.
func planReadOnlyReflectFunction(p *Package, f *ast.FuncDecl, stock *readOnlyReflectTypes) *readOnlyReflectFunction {
	if stock == nil || f == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" {
		return nil
	}
	fn, _ := p.Info.Defs[f.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Exported() || fn.Origin() != fn {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || !exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	param := sig.Params().At(0)
	if param.Name() == "" || param.Name() == "_" {
		return nil
	}
	q := &readOnlyReflectFunction{
		pkg: p, decl: f, fn: fn, param: param, stock: stock,
		calls: map[*ast.CallExpr]readOnlyReflectOp{}, tags: map[*ast.SelectorExpr]bool{}, uses: map[*ast.Ident]bool{},
	}
	parents := parentNodes(f.Body)
	covered := map[ast.Expr]bool{}
	allowedID := map[*ast.Ident]bool{}
	var reflected, typeVar *types.Var
	stockValueOf, _ := stock.stock.Scope().Lookup("ValueOf").(*types.Func)
	if stockValueOf == nil || stockValueOf.Type().(*types.Signature).Recv() != nil ||
		!readOnlyReflectSignature(stockValueOf.Type().(*types.Signature),
			[]types.Type{param.Type()}, []types.Type{stock.value}) {
		return nil
	}
	for _, stmt := range f.Body.List {
		dst, rhs := readOnlyReflectOneDefine(p, stmt)
		if dst == nil {
			continue
		}
		call, _ := rhs.(*ast.CallExpr)
		if sel := readOnlyReflectMethod(p, call, stock.value, "Elem", nil, []types.Type{stock.value}); sel != nil {
			origin, _ := ast.Unparen(sel.X).(*ast.CallExpr)
			if origin == nil || len(origin.Args) != 1 || origin.Ellipsis.IsValid() {
				return nil
			}
			qual, _ := origin.Fun.(*ast.SelectorExpr)
			arg, owner := readOnlyReflectIdent(p, origin.Args[0], false)
			if qual == nil || p.Info.Selections[qual] != nil || p.Info.Uses[qual.Sel] != stockValueOf ||
				owner != param || reflected != nil || !types.Identical(dst.Type(), stock.value) {
				return nil
			}
			base, _ := qual.X.(*ast.Ident)
			binding, _ := p.Info.Uses[base].(*types.PkgName)
			if base == nil || binding == nil || binding.Imported() != stock.stock {
				return nil
			}
			reflected = dst
			covered[call], covered[origin], allowedID[arg], q.uses[base] = true, true, true, true
			q.calls[call] = readOnlyReflectElem
			continue
		}
		if sel := readOnlyReflectMethod(p, call, stock.value, "Type", nil, []types.Type{stock.typ}); sel != nil {
			id, source := readOnlyReflectIdent(p, sel.X, false)
			if reflected == nil || source != reflected || typeVar != nil || !types.Identical(dst.Type(), stock.typ) {
				return nil
			}
			typeVar = dst
			covered[call], allowedID[id] = true, true
			q.calls[call] = readOnlyReflectType
		}
	}
	if reflected == nil || typeVar == nil {
		return nil
	}
	fields, _ := stock.field.Underlying().(*types.Struct)
	if fields == nil {
		return nil
	}
	tag, _, _ := types.LookupFieldOrMethod(stock.field, false, stock.stock, "Tag")
	tagField, _ := tag.(*types.Var)
	if tagField == nil || !types.Identical(tagField.Type(), stock.tag) {
		return nil
	}
	tagVars := map[*types.Var]bool{}
	directTags := map[*ast.SelectorExpr]bool{}
	for raw := range ast.Preorder(f.Body) {
		switch m := raw.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return nil
		case *ast.BranchStmt:
			if m.Tok == token.GOTO {
				return nil
			}
		case *ast.SelectorExpr:
			sel := p.Info.Selections[m]
			if sel == nil || sel.Kind() != types.FieldVal || sel.Obj() != tagField || len(sel.Index()) != 1 ||
				!types.Identical(sel.Recv(), stock.field) {
				continue
			}
			field, _ := ast.Unparen(m.X).(*ast.CallExpr)
			method := readOnlyReflectMethod(p, field, stock.typ, "Field", []types.Type{types.Typ[types.Int]}, []types.Type{stock.field})
			if method == nil {
				return nil
			}
			id, source := readOnlyReflectIdent(p, method.X, false)
			if source != typeVar {
				return nil
			}
			index, fixed, ok := readOnlyReflectIndex(p, field, field.Args[0], typeVar, stock, parents)
			if !ok {
				return nil
			}
			if fixed {
				q.indexes = append(q.indexes, index)
			}
			covered[m], covered[field], allowedID[id], q.tags[m] = true, true, true, true
			q.calls[field] = readOnlyReflectField
			host := fixtureOuter(m, parents)
			if local, rhs := readOnlyReflectOneDefine(p, parents[host]); local != nil && rhs == m &&
				types.Identical(local.Type(), stock.tag) {
				tagVars[local] = true
			} else if use, _ := parents[host].(*ast.SelectorExpr); use != nil && use.X == host {
				directTags[m] = false // require the immediate recorded method call below
			} else {
				return nil
			}
		}
	}
	keys := map[string]bool{}
	for raw := range ast.Preorder(f.Body) {
		call, _ := raw.(*ast.CallExpr)
		if call == nil || covered[call] {
			continue
		}
		if sel := readOnlyReflectMethod(p, call, stock.typ, "NumField", nil, []types.Type{types.Typ[types.Int]}); sel != nil {
			id, source := readOnlyReflectIdent(p, sel.X, false)
			if source != typeVar {
				return nil
			}
			allowedID[id], covered[call], q.calls[call] = true, true, readOnlyReflectCount
			continue
		}
		str, boolean := types.Typ[types.String], types.Typ[types.Bool]
		sel := readOnlyReflectMethod(p, call, stock.tag, "Lookup", []types.Type{str}, []types.Type{str, boolean})
		op := readOnlyReflectLookup
		if sel == nil {
			sel = readOnlyReflectMethod(p, call, stock.tag, "Get", []types.Type{str}, []types.Type{str})
			op = readOnlyReflectGet
		}
		if sel == nil {
			continue
		}
		id, v := readOnlyReflectIdent(p, sel.X, false)
		tag, _ := ast.Unparen(sel.X).(*ast.SelectorExpr)
		if !tagVars[v] && !q.tags[tag] {
			return nil
		}
		key := p.Info.Types[call.Args[0]].Value
		if key == nil || key.Kind() != constant.String {
			return nil
		}
		if id != nil {
			allowedID[id] = true
		} else if _, tracked := directTags[tag]; tracked {
			directTags[tag] = true
		}
		keys[constant.StringVal(key)] = true
		covered[call], q.calls[call] = true, op
	}
	if len(keys) == 0 || len(keys) > 64 {
		return nil
	}
	for _, complete := range directTags {
		if !complete {
			return nil
		}
	}
	isMeta := func(t types.Type) bool {
		return t != nil && (types.Identical(t, stock.value) || types.Identical(t, stock.typ) ||
			types.Identical(t, stock.field) || types.Identical(t, stock.tag))
	}
	for node := range ast.Preorder(f.Body) {
		expr, _ := node.(ast.Expr)
		if expr == nil {
			continue
		}
		if id, ok := expr.(*ast.Ident); ok {
			if v, _ := p.Info.Uses[id].(*types.Var); (v == param || v == reflected || v == typeVar || tagVars[v]) && !allowedID[id] {
				return nil
			}
			if allowedID[id] || p.Info.Defs[id] == reflected || p.Info.Defs[id] == typeVar {
				continue
			}
			if v, _ := p.Info.Defs[id].(*types.Var); tagVars[v] {
				continue
			}
			// The selected names of the recorded operations are syntax,
			// not another independent metadata value.
			if sel, _ := parents[id].(*ast.SelectorExpr); sel != nil && sel.Sel == id {
				continue
			}
		}
		if v, ok := expr.(*ast.ParenExpr); ok && covered[ast.Unparen(v)] {
			continue
		}
		if isMeta(p.Info.TypeOf(expr)) && !covered[expr] {
			return nil
		}
	}
	for k := range keys {
		q.keys = append(q.keys, k)
	}
	sort.Strings(q.keys)
	return q
}

func readOnlyReflectCallArg(q *readOnlyReflectFunction, use *ast.Ident,
	parents map[ast.Node]ast.Node) (*ast.CallExpr, *readOnlyReflectMetadataArg) {
	p := q.pkg
	head := fixtureOuter(use, parents)
	call, _ := parents[head].(*ast.CallExpr)
	if call == nil || call.Fun != head || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	// Taking the address of an actual local is a pure, non-nil operation.
	// Do not erase an argument call, selection, dereference or conversion.
	addr, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil, nil
	}
	_, local := readOnlyReflectIdent(p, addr.X, false)
	if local == nil || local.Pkg() != p.Type || local.Parent() == nil || local.Parent() == p.Type.Scope() {
		return nil, nil
	}
	record, _ := types.Unalias(local.Type()).(*types.Named)
	if record == nil || record.Obj().Pkg() != p.Type || record.Obj().Parent() != p.Type.Scope() ||
		record.TypeParams().Len() != 0 || record.TypeArgs().Len() != 0 ||
		!types.Identical(p.Info.TypeOf(addr), types.NewPointer(record)) {
		return nil, nil
	}
	st, _ := record.Underlying().(*types.Struct)
	if st == nil || st.NumFields() > 512 {
		return nil, nil
	}
	for _, i := range q.indexes {
		if i >= int64(st.NumFields()) {
			return nil, nil
		}
	}
	fields := make([][]readOnlyReflectTagPair, st.NumFields())
	total := 0
	for i := range fields {
		raw := reflect.StructTag(st.Tag(i))
		if len(raw) > 16<<10 {
			return nil, nil
		}
		for _, key := range q.keys {
			if text, present := raw.Lookup(key); present {
				total += len(key) + len(text)
				if total > 64<<10 {
					return nil, nil
				}
				fields[i] = append(fields[i], readOnlyReflectTagPair{key, text})
			}
		}
	}
	return call, &readOnlyReflectMetadataArg{q, addr, record, fields}
}

func planReadOnlyReflectPackage(p *Package) *readOnlyReflectPackage {
	stock := importedReadOnlyReflectTypes(p)
	if stock == nil || p.ForTest != "" {
		return nil
	}
	r := &readOnlyReflectPackage{
		pkg: p, bodies: map[*ast.FuncDecl]*readOnlyReflectFunction{},
		calls: map[*ast.CallExpr]*readOnlyReflectMetadataArg{}, imports: map[*ast.ImportSpec]*ast.File{},
	}
	type place struct {
		id *ast.Ident
		parents map[ast.Node]ast.Node
	}
	references := map[*types.Func][]place{}
	seen := map[*ast.Ident]bool{}
	for _, f := range p.Files {
		up := parentNodes(f)
		for node := range ast.Preorder(f) {
			if id, _ := node.(*ast.Ident); id != nil {
				if fn, _ := p.Info.Uses[id].(*types.Func); fn != nil && fn.Pkg() == p.Type {
					references[fn] = append(references[fn], place{id, up})
					seen[id] = true
				}
			}
		}
	}
	extra := map[*types.Func]bool{}
	for id, obj := range p.Info.Uses {
		if fn, _ := obj.(*types.Func); fn != nil && fn.Pkg() == p.Type && !seen[id] {
			extra[fn] = true
		}
	}
	covered := map[*ast.Ident]bool{}
	for _, f := range p.Files {
		for _, node := range f.Decls {
			d, _ := node.(*ast.FuncDecl)
			q := planReadOnlyReflectFunction(p, d, stock)
			if q == nil || extra[q.fn] || len(references[q.fn]) == 0 {
				continue
			}
			calls := map[*ast.CallExpr]*readOnlyReflectMetadataArg{}
			valid := true
			for _, use := range references[q.fn] {
				call, arg := readOnlyReflectCallArg(q, use.id, use.parents)
				if call == nil {
					valid = false
					break
				}
				calls[call] = arg
			}
			if valid {
				r.bodies[d] = q
				for call, arg := range calls {
					r.calls[call] = arg
				}
				for id := range q.uses {
					covered[id] = true
				}
			}
		}
	}
	if len(r.bodies) == 0 {
		return nil
	}
	for _, f := range p.Files {
		for _, im := range f.Imports {
			b := checkedInitImport(p, im)
			if b == nil || b.Pkg() != p.Type || b.Imported() != stock.stock ||
				b.Name() == "." || b.Name() == "_" {
				continue
			}
			count, complete := 0, true
			for id, obj := range p.Info.Uses {
				if obj == b {
					count++
					complete = complete && covered[id]
				}
			}
			if count != 0 && complete {
				r.imports[im] = f
			}
		}
	}
	return r
}


// Only an entire physically checked package's stock reflect bindings may
// activate this profile. The per-function proof survives independently as
// a useful owner fact when another binding or qualifier still needs live
// mutable reflection (as the real CLI flag parser does).
func (c *Compiler) prepareReadOnlyReflectPackage(p *Package) *readOnlyReflectPackage {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || len(p.GoFiles) != len(p.Files) ||
		c.pkgs["reflect"] != nil || c.closedPackageInit != nil || c.rustLayout != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) {
		return nil
	}
	q := planReadOnlyReflectPackage(p)
	if q == nil || len(q.imports) == 0 {
		return nil
	}
	for i, f := range p.Files {
		if !c.explicitInitSelectedFile(p, i, f) {
			return nil
		}
		for _, im := range f.Imports {
			b := checkedInitImport(p, im)
			if b != nil && b.Imported() != nil && b.Imported().Path() == "reflect" && q.imports[im] != f {
				return nil
			}
		}
	}
	if !pinnedReadOnlyReflectSources(c.heapGoRoot) {
		return nil
	}
	return q
}

func (e Emitter) readOnlyReflectPackage() *readOnlyReflectPackage {
	if e.c == nil || e.c.closedPackageInit == nil || e.c.closedPackageInit.stockTestOnly ||
		e.c.closedPackageInit.scalarInitTasks == nil || !e.production() || e.genericName != "" {
		return nil
	}
	return e.c.closedPackageInit.scalarInitTasks.reflectMetadata[e.p]
}

func (e Emitter) readOnlyReflectValueType(t types.Type) string {
	q := e.reflectMetadataBody
	if q == nil || t == nil {
		return ""
	}
	if types.Identical(t, q.stock.typ) || types.Identical(t, q.stock.value) {
		return "crate::go_reflect_metadata::Record"
	}
	if types.Identical(t, q.stock.tag) {
		return "crate::go_reflect_metadata::Tag"
	}
	return ""
}

func readOnlyReflectByteLiteral(s string) string {
	var out strings.Builder
	out.WriteString("b\"")
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '\\' || b == '"' {
			out.WriteByte('\\')
			out.WriteByte(b)
		} else if b >= 32 && b < 127 {
			out.WriteByte(b)
		} else {
			fmt.Fprintf(&out, "\\x%02x", b)
		}
	}
	out.WriteByte('"')
	return out.String()
}

func (e Emitter) renderReadOnlyReflectCall(n *ast.CallExpr, q *readOnlyReflectMetadataArg) string {
	if len(n.Args) != 1 || ast.Unparen(n.Args[0]) != q.address || q.function.pkg != e.p ||
		!types.Identical(e.p.Info.TypeOf(q.address), types.NewPointer(q.record)) {
		e.reject(n, "closed reflect metadata lost its exact addressable record")
	}
	// No original value field is read by this profile. The only replaced
	// argument is the side-effect-free nonnil &local; real mutations and
	// borrows of this same record in the caller stay ordinary Go code.
	var table strings.Builder
	table.WriteString(e.object(q.function.fn, q.function.fn.Name()))
	table.WriteString("(crate::go_reflect_metadata::Record::new(&[")
	for _, row := range q.fields {
		table.WriteString("&[")
		for _, pair := range row {
			fmt.Fprintf(&table, "(%s,%s),", readOnlyReflectByteLiteral(pair.key), readOnlyReflectByteLiteral(pair.value))
		}
		table.WriteString("],")
	}
	table.WriteString("]))")
	return table.String()
}

func (e Emitter) emitReadOnlyReflectMetadata(x ast.Expr) string {
	n := ast.Unparen(x)
	if q := e.readOnlyReflectPackage(); q != nil {
		if call, ok := n.(*ast.CallExpr); ok && q.calls[call] != nil {
			return e.renderReadOnlyReflectCall(call, q.calls[call])
		}
	}
	q := e.reflectMetadataBody
	if q == nil {
		return ""
	}
	if sel, ok := n.(*ast.SelectorExpr); ok && q.tags[sel] {
		// A checked Field result is used immediately as its Tag, so
		// no other part of reflect.StructField is represented or erased.
		return e.eval(sel.X, nil)
	}
	call, _ := n.(*ast.CallExpr)
	op := q.calls[call]
	if op == 0 {
		return ""
	}
	if op == readOnlyReflectElem {
		return e.object(q.param, q.param.Name())
	}
	sel := call.Fun.(*ast.SelectorExpr)
	receiver := e.eval(sel.X, nil)
	switch op {
	case readOnlyReflectType:
		return receiver
	case readOnlyReflectCount:
		return "(" + receiver + ").num_field()"
	case readOnlyReflectField:
		return "(" + receiver + ").field(" + e.eval(call.Args[0], types.Typ[types.Int]) + ")"
	case readOnlyReflectLookup, readOnlyReflectGet:
		method := "lookup"
		if op == readOnlyReflectGet {
			method = "get"
		}
		return "(" + receiver + ")." + method + "(" + e.eval(call.Args[0], types.Typ[types.String]) + ")"
	}
	return ""
}

func (c *Compiler) emitReadOnlyReflectMetadataRuntime(top *strings.Builder) {
	if c.closedPackageInit == nil || c.closedPackageInit.scalarInitTasks == nil ||
		len(c.closedPackageInit.scalarInitTasks.reflectMetadata) == 0 {
		return
	}
	top.WriteString("mod go_reflect_metadata;\n")
	c.files["src/go_reflect_metadata.rs"] = []byte(readOnlyReflectMetadataRuntime)
}

const readOnlyReflectMetadataRuntime = `
use crate::go_string::Str;

type Pair = (&'static [u8], &'static [u8]);
type Row = &'static [Pair];

#[derive(Clone, Copy)]
pub(crate) struct Record(&'static [Row]);

#[derive(Clone, Copy)]
pub(crate) struct Tag(Row);

impl Record {
    pub(crate) fn new(rows: &'static [Row]) -> Self { Self(rows) }

    pub(crate) fn num_field(&self) -> i64 { self.0.len() as i64 }

    pub(crate) fn field(&self, index: i64) -> Tag {
        // The typed source proof requires every constant index or every
        // original increasing loop index to be within the same Record.
        Tag(self.0[usize::try_from(index).expect("checked Go reflect field index")])
    }
}

impl Tag {
    pub(crate) fn lookup(&self, key: Str) -> (Str, bool) {
        for &(name, value) in self.0 {
            if key.bytes() == name {
                return (Str::new(value), true);
            }
        }
        (Str::default(), false)
    }

    pub(crate) fn get(&self, key: Str) -> Str { self.lookup(key).0 }
}
`

// The direct reflect files include all Go and assembly variants. The
// internal child contains separate packages, not direct reflect source.
var readOnlyReflectSourcePins = map[string]struct {
	size int64
	sha  string
}{
	"abi.go": {15385, "a62034c1299fd4ba11a40ca398345f317038c40bb6c774daa7594ccf12816d9f"},
	"arena.go": {574, "076dacdeb649ee6daeff0666b96e9935a51ada8a18a518b2ae9445d08cc23894"},
	"asm_386.s": {1099, "5810f0d8c143eb8ca79d07f191d0d0d9f75bf8b5132b935c69793e6013374b49"},
	"asm_amd64.s": {2830, "1a32c662e94b681985a500708c79cc33854e186f4095108b95540b0aaec538a6"},
	"asm_arm.s": {1156, "3511c0431f8acccb8b693139de94e877f344d9efa7db2636ee9266d8cfa60673"},
	"asm_arm64.s": {2833, "695304e15fbcd8f3681ae9a0a7f32955e52784677b33d6b64c6c09ee65a9a427"},
	"asm_loong64.s": {2773, "55da6a8cdf01f661bbcf06a959ee1e4a926deb539db0d1614ae266e5803efd79"},
	"asm_mips64x.s": {1191, "5c6efa750fc0dec23fe17042125f7bcab3466baa6e54110046fc2e54a0acc21e"},
	"asm_mipsx.s": {1183, "5a994998cd5a454f01bfe9f3e719c40f1916e27cd9f4cd9f72cfdcce7790e878"},
	"asm_ppc64x.s": {3394, "ef812e8ac16e98bce3347a266cb28144000827e187c6682800ec7800aaa09091"},
	"asm_riscv64.s": {2643, "d484acb2e8baddb965567d3e247f7be5dde488cc7cd80432c8910c6bb6532e08"},
	"asm_s390x.s": {2875, "06e6d91cfe9f16b63d807b84f12d8f99de760046f9dc7aa3d278b6f0953ac659"},
	"asm_wasm.s": {1175, "11f8364514b80695b0dc14d372202c14c8e81ad150d01bbaf1d68537d68e74b9"},
	"badlinkname.go": {4604, "51e6f422e442cd7c091d5c67e47b505ba7c59b0cd26017246d084221decad82c"},
	"deepequal.go": {7598, "e4615c50434192fa65a53c6ccaaa060da744f67baad2778153015d9f4cb26cbe"},
	"float32reg_generic.go": {691, "225b092a447b002cf4b818e5c01d28dbd1e4d1bb30b681a840aa7f3f7c7781d0"},
	"float32reg_ppc64x.s": {838, "4173e1eed269d8bfd1a62c47d27ae2c3ac0315fd40621537eab61a92205d60d4"},
	"float32reg_riscv64.s": {794, "938f2f00c78375993ece641b9ac1992838bb1b3e1b3ef1a9cdf24f5d993031a3"},
	"float32reg_s390x.s": {901, "ad0bcc4242df5acfe418c71094945bd064ad0d2424a41726760204538a9d3c91"},
	"iter.go": {4342, "78128c2b362102626bcdd579a553543f3e5a7be6ab6a02d04e0662a3fcbd71f0"},
	"makefunc.go": {6355, "7b56f50cc2ca5dc2bfdd65977cf7501d049d9e66925cef0baa9e8be42689def9"},
	"map.go": {12515, "48f44acf853d0b06fe3ae5af4955934d736fda4926026c68b8faa073c7d2b8d4"},
	"stubs_ppc64x.go": {292, "517e0b94732c7cadf8c7bd932ba24daeeee96682568104269db2d4d4fbf1a180"},
	"stubs_riscv64.go": {263, "527e39c48996dba01f08b02713e426b1704fa6c8373400cdcd68e850df5719d9"},
	"stubs_s390x.go": {281, "5d103c22f81768e1aadc7d1ed5be669914c8d6d9246dcce5518f533b32eafcfe"},
	"swapper.go": {2042, "5d8467c8475770fac34d48536e36e40d4251612af2d5a7d96f19fff1c7d4ba99"},
	"type.go": {83779, "d2c31904f1027eeca56fba323fcaca1e16d63f45e34c850e1f39c1790a4fb7a1"},
	"value.go": {118819, "7b93df76cdaa42211f5568780cea85b0f4a117ce177def008370da20e6d7b237"},
	"visiblefields.go": {3037, "287edc70dd44cb440aa267eb9ca3164c89c80b25af69abc1589728fbf82ad810"},
}

func pinnedReadOnlyReflectSources(root string) bool {
	dir := filepath.Join(root, "src", "reflect")
	meta, err := os.Lstat(dir)
	if err != nil || !meta.IsDir() {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	seen, internal := 0, false
	for _, entry := range entries {
		n := entry.Name()
		if n == "internal" && entry.IsDir() {
			internal = true
			continue
		}
		if !entry.Type().IsRegular() {
			return false
		}
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		pin, ok := readOnlyReflectSourcePins[n]
		before, err := entry.Info()
		if !ok || err != nil || !before.Mode().IsRegular() || before.Size() != pin.size {
			return false
		}
		f, err := os.Open(filepath.Join(dir, n))
		if err != nil {
			return false
		}
		opened, err := f.Stat()
		if err != nil || !os.SameFile(before, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
			f.Close()
			return false
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		hash := sha256.Sum256(raw)
		if readErr != nil || closeErr != nil || int64(len(raw)) != pin.size || hex.EncodeToString(hash[:]) != pin.sha {
			return false
		}
		seen++
	}
	return internal && seen == len(readOnlyReflectSourcePins)
}
