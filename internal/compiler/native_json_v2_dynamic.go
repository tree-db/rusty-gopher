package compiler

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const jsonV2DynamicFeature = jsonV2BufferPath + ".Unmarshal checked finite dynamic object"

//go:embed runtime/json_v2_dynamic_decode.rs
var jsonV2DynamicDecodeRuntime string

type jsonV2DynKind uint8

const (
	jsonV2DynNil jsonV2DynKind = iota
	jsonV2DynBool
	jsonV2DynNumber
	jsonV2DynText
	jsonV2DynArray
)

// The compiler retains only tags and list bounds, never string/number/boolean
// values. The emitted program must parse and use the original bytes.
type jsonV2DynShape struct {
	kind  jsonV2DynKind
	items []jsonV2DynKind
}

func jsonV2DynAtom(t json.Token) (jsonV2DynKind, bool) {
	switch v := t.(type) {
	case nil:
		return jsonV2DynNil, true
	case bool:
		return jsonV2DynBool, true
	case string:
		return jsonV2DynText, true
	case json.Number:
		raw := string(v)
		if len(raw) > 20 || strings.ContainsAny(raw, "eE") {
			return 0, false
		}
		value, err := strconv.ParseFloat(raw, 64)
		return jsonV2DynNumber, err == nil && !math.IsInf(value, 0) && !math.IsNaN(value)
	default:
		return 0, false
	}
}

// Same bounded UTF-8/short-escape domain as the record verifier. A nil map
// and a nonnil empty map have no keys but remain distinct at runtime.
func certifyJSONV2Dynamic(raw string) (map[string]jsonV2DynShape, bool) {
	if len(raw) > 4096 || !utf8.ValidString(raw) || strings.Contains(raw, "\\u") {
		return nil, false
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.UseNumber()
	t, err := d.Token()
	if err != nil {
		return nil, false
	}
	eof := func() bool {
		_, err := d.Token()
		return err == io.EOF
	}
	if t == nil {
		return nil, eof()
	}
	if t != json.Delim('{') {
		return nil, false
	}
	values := make(map[string]jsonV2DynShape)
	for d.More() {
		t, err := d.Token()
		key, keyOK := t.(string)
		if err != nil || !keyOK || len(values) == 16 {
			return nil, false
		}
		if _, repeated := values[key]; repeated {
			return nil, false
		}
		t, err = d.Token()
		if err != nil {
			return nil, false
		}
		if t == json.Delim('[') {
			shape := jsonV2DynShape{kind: jsonV2DynArray}
			for d.More() {
				item, err := d.Token()
				kind, ok := jsonV2DynAtom(item)
				if err != nil || !ok || len(shape.items) == 32 {
					return nil, false
				}
				shape.items = append(shape.items, kind)
			}
			if end, err := d.Token(); err != nil || end != json.Delim(']') {
				return nil, false
			}
			values[key] = shape
		} else {
			kind, ok := jsonV2DynAtom(t)
			if !ok {
				return nil, false
			}
			values[key] = jsonV2DynShape{kind: kind}
		}
	}
	end, err := d.Token()
	return values, err == nil && end == json.Delim('}') && eof()
}

func jsonV2DynamicType(t types.Type) jsonV2DynKind {
	switch {
	case types.Identical(t, types.Typ[types.Bool]):
		return jsonV2DynBool
	case types.Identical(t, types.Typ[types.Float64]):
		return jsonV2DynNumber
	case types.Identical(t, types.Typ[types.String]):
		return jsonV2DynText
	case types.Identical(t, types.NewSlice(types.Universe.Lookup("any").Type())):
		return jsonV2DynArray
	default:
		return jsonV2DynNil
	}
}

func jsonV2DynamicAssertable(shape jsonV2DynShape, present bool, want jsonV2DynKind) bool {
	return present && want != jsonV2DynNil && shape.kind == want
}

type jsonV2DynamicRead struct {
	from    *types.Var
	operand ast.Expr
	array   bool
	kind    jsonV2DynKind
}

type jsonV2DynamicBinding struct {
	local *types.Var
	read  *ast.TypeAssertExpr
}

type jsonV2DynamicPrint struct {
	object *types.Var
	number *types.Var
	read   *ast.TypeAssertExpr
}

type jsonV2DynamicPlan struct {
	owner *types.Var
	body  *ast.BlockStmt
	decl  *ast.DeclStmt
	check *ast.IfStmt
	input ast.Expr

	reads  map[*ast.TypeAssertExpr]jsonV2DynamicRead
	binds  map[*ast.AssignStmt]jsonV2DynamicBinding
	prints map[*ast.ExprStmt]jsonV2DynamicPrint
}

type jsonV2DynamicSites struct {
	decls   map[*ast.DeclStmt]*types.Var
	ifs     map[*ast.IfStmt]*jsonV2DynamicPlan
	reads   map[*ast.TypeAssertExpr]jsonV2DynamicRead
	binds   map[*ast.AssignStmt]jsonV2DynamicBinding
	prints  map[*ast.ExprStmt]jsonV2DynamicPrint
	emitted bool
}

func (plan *jsonV2BufferPlan) registerJSONV2Dynamic(q *jsonV2DynamicPlan) {
	if plan.dynamic == nil {
		plan.dynamic = &jsonV2DynamicSites{
			decls: map[*ast.DeclStmt]*types.Var{}, ifs: map[*ast.IfStmt]*jsonV2DynamicPlan{},
			reads: map[*ast.TypeAssertExpr]jsonV2DynamicRead{}, binds: map[*ast.AssignStmt]jsonV2DynamicBinding{},
			prints: map[*ast.ExprStmt]jsonV2DynamicPrint{},
		}
	}
	d := plan.dynamic
	d.decls[q.decl], d.ifs[q.check] = q.owner, q
	for k, v := range q.reads {
		d.reads[k] = v
	}
	for k, v := range q.binds {
		d.binds[k] = v
	}
	for k, v := range q.prints {
		d.prints[k] = v
	}
}

func jsonV2DynLocal(p *Package, v *types.Var, body *ast.BlockStmt, stop ast.Stmt) *ast.DeclStmt {
	for _, s := range body.List {
		if s == stop {
			break
		}
		d, _ := s.(*ast.DeclStmt)
		if d == nil {
			continue
		}
		g, _ := d.Decl.(*ast.GenDecl)
		if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
			continue
		}
		spec, _ := g.Specs[0].(*ast.ValueSpec)
		if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil ||
			p.Info.Defs[spec.Names[0]] != v {
			continue
		}
		return d
	}
	return nil
}

func jsonV2DynGuard(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) (*ast.AssignStmt, *ast.IfStmt, *ast.BlockStmt) {
	stmt, _ := parent[fixtureOuter(call, parent)].(*ast.AssignStmt)
	if stmt == nil || stmt.Tok != token.DEFINE || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 ||
		ast.Unparen(stmt.Rhs[0]) != call {
		return nil, nil, nil
	}
	binding, _ := stmt.Lhs[0].(*ast.Ident)
	if binding == nil || binding.Name == "_" {
		return nil, nil, nil
	}
	v, _ := p.Info.Defs[binding].(*types.Var)
	check, _ := parent[stmt].(*ast.IfStmt)
	if v == nil || !goError(v.Type()) || check == nil || check.Init != stmt || check.Else != nil || len(check.Body.List) != 1 {
		return nil, nil, nil
	}
	body, _ := parent[check].(*ast.BlockStmt)
	fn, _ := parent[body].(*ast.FuncDecl)
	if fn == nil || fn.Body != body || fn.Recv != nil || fn.Type.TypeParams != nil {
		return nil, nil, nil
	}
	obj := func(x ast.Expr) types.Object {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			return p.Info.Uses[id]
		}
		return nil
	}
	cond, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	panicStmt, _ := check.Body.List[0].(*ast.ExprStmt)
	if cond == nil || cond.Op != token.NEQ || obj(cond.X) != v || obj(cond.Y) != types.Universe.Lookup("nil") || panicStmt == nil {
		return nil, nil, nil
	}
	panicCall, _ := ast.Unparen(panicStmt.X).(*ast.CallExpr)
	if panicCall == nil || panicCall.Ellipsis.IsValid() || obj(panicCall.Fun) != types.Universe.Lookup("panic") ||
		len(panicCall.Args) != 1 || obj(panicCall.Args[0]) != v {
		return nil, nil, nil
	}
	ok := true
	ast.Inspect(body, func(n ast.Node) bool {
		if j, found := n.(*ast.BranchStmt); found && j.Tok == token.GOTO {
			ok = false
		}
		return ok
	})
	if !ok {
		return nil, nil, nil
	}
	return stmt, check, body
}

func jsonV2DynInput(p *Package, x ast.Expr, body *ast.BlockStmt, at *ast.IfStmt) (map[string]jsonV2DynShape, bool) {
	origin := x
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		owner, _ := p.Info.Uses[id].(*types.Var)
		if owner == nil {
			return nil, false
		}
		for use, obj := range p.Info.Uses {
			if obj == owner && use != id {
				return nil, false
			}
		}
		origin = nil
		for _, s := range body.List {
			if s == at {
				break
			}
			a, _ := s.(*ast.AssignStmt)
			if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			if key, ok := a.Lhs[0].(*ast.Ident); ok && p.Info.Defs[key] == owner {
				origin = a.Rhs[0]
				break
			}
		}
	}
	if origin == nil {
		return nil, false
	}
	cast, _ := ast.Unparen(origin).(*ast.CallExpr)
	if cast == nil || len(cast.Args) != 1 || cast.Ellipsis.IsValid() || !p.Info.Types[cast.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(cast), types.NewSlice(types.Typ[types.Byte])) ||
		!types.Identical(types.Default(p.Info.TypeOf(cast.Args[0])), types.Typ[types.String]) {
		return nil, false
	}
	// Require a constant before the conversion, but still emit and process
	// that actual byte-slice expression at its original evaluation site.
	raw, ok := jsonV2InputConstant(p, cast.Args[0])
	if !ok {
		return nil, false
	}
	return certifyJSONV2Dynamic(raw)
}

func (c *Compiler) jsonV2DynPrintln(p *Package, x ast.Node, body *ast.BlockStmt, parent map[ast.Node]ast.Node) *ast.ExprStmt {
	call, _ := parent[x].(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || call.Args[0] != x ||
		!plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
		return nil
	}
	s, _ := parent[fixtureOuter(call, parent)].(*ast.ExprStmt)
	if s == nil || parent[s] != body || ast.Unparen(s.X) != call {
		return nil
	}
	return s
}

func jsonV2DynBinding(p *Package, read *ast.TypeAssertExpr, body *ast.BlockStmt, parent map[ast.Node]ast.Node) (*ast.AssignStmt, *types.Var) {
	stmt, _ := parent[fixtureOuter(read, parent)].(*ast.AssignStmt)
	if stmt == nil || parent[stmt] != body || stmt.Tok != token.DEFINE || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 ||
		ast.Unparen(stmt.Rhs[0]) != read {
		return nil, nil
	}
	id, _ := stmt.Lhs[0].(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil, nil
	}
	v, _ := p.Info.Defs[id].(*types.Var)
	return stmt, v
}

func (c *Compiler) jsonV2DynScalarUse(p *Package, read *ast.TypeAssertExpr, kind jsonV2DynKind, q *jsonV2DynamicPlan, parent map[ast.Node]ast.Node) bool {
	if s := c.jsonV2DynPrintln(p, fixtureOuter(read, parent), q.body, parent); s != nil {
		if kind == jsonV2DynNumber {
			q.prints[s] = jsonV2DynamicPrint{read: read}
		}
		return true
	}
	stmt, local := jsonV2DynBinding(p, read, q.body, parent)
	if local == nil || !types.Identical(local.Type(), p.Info.TypeOf(read)) {
		return false
	}
	if kind != jsonV2DynNumber {
		return true // bool and string have ordinary, already supported ABIs.
	}
	// The global float profile rejects GOEXPERIMENT=jsonv2. A decoded
	// number may use an exact f64 local only if all uses have the pinned
	// JSON-scoped direct builtin-float formatter. No generic float widening.
	used := false
	for id, obj := range p.Info.Uses {
		if obj != local {
			continue
		}
		if s := c.jsonV2DynPrintln(p, fixtureOuter(id, parent), q.body, parent); s != nil && id.Pos() > stmt.End() {
			q.prints[s] = jsonV2DynamicPrint{number: local}
			used = true
		} else {
			return false
		}
	}
	if used {
		q.binds[stmt] = jsonV2DynamicBinding{local, read}
	}
	return used
}

func (c *Compiler) jsonV2DynArrayUse(p *Package, read *ast.TypeAssertExpr, shape jsonV2DynShape, q *jsonV2DynamicPlan, parent map[ast.Node]ast.Node) bool {
	stmt, local := jsonV2DynBinding(p, read, q.body, parent)
	if local == nil || jsonV2DynamicType(local.Type()) != jsonV2DynArray {
		return false
	}
	seen := false
	for id, obj := range p.Info.Uses {
		if obj != local {
			continue
		}
		if id.Pos() <= stmt.End() {
			return false
		}
		host := fixtureOuter(id, parent)
		index, _ := parent[host].(*ast.IndexExpr)
		if index == nil || index.X != host {
			return false
		}
		v := p.Info.Types[index.Index].Value
		if v == nil || v.Kind() != constant.Int {
			return false
		}
		i, ok := constant.Int64Val(v)
		if !ok || i < 0 || i >= int64(len(shape.items)) {
			return false
		}
		a, _ := parent[fixtureOuter(index, parent)].(*ast.TypeAssertExpr)
		if a == nil || a.Type == nil || ast.Unparen(a.X) != index {
			return false
		}
		kind := jsonV2DynamicType(p.Info.TypeOf(a.Type))
		if !jsonV2DynamicAssertable(jsonV2DynShape{kind: shape.items[i]}, true, kind) ||
			kind == jsonV2DynArray || !c.jsonV2DynScalarUse(p, a, kind, q, parent) {
			return false
		}
		q.reads[a] = jsonV2DynamicRead{local, index.Index, true, kind}
		seen = true
	}
	if seen {
		q.binds[stmt] = jsonV2DynamicBinding{local, read}
	}
	return seen
}

func (c *Compiler) jsonV2DynMapUses(p *Package, addr *ast.Ident, values map[string]jsonV2DynShape, q *jsonV2DynamicPlan, parent map[ast.Node]ast.Node) bool {
	seen := false
	for id, obj := range p.Info.Uses {
		if obj != q.owner || id == addr {
			continue
		}
		if id.Pos() <= q.check.End() {
			return false
		}
		host := fixtureOuter(id, parent)
		if s := c.jsonV2DynPrintln(p, host, q.body, parent); s != nil {
			q.prints[s] = jsonV2DynamicPrint{object: q.owner}
			seen = true
			continue
		}
		index, _ := parent[host].(*ast.IndexExpr)
		if index == nil || index.X != host {
			return false
		}
		key, ok := jsonV2InputConstant(p, index.Index)
		shape, found := values[key]
		a, _ := parent[fixtureOuter(index, parent)].(*ast.TypeAssertExpr)
		if !ok || a == nil || a.Type == nil || ast.Unparen(a.X) != index {
			return false
		}
		kind := jsonV2DynamicType(p.Info.TypeOf(a.Type))
		if !jsonV2DynamicAssertable(shape, found, kind) {
			return false
		}
		if kind == jsonV2DynArray {
			if !c.jsonV2DynArrayUse(p, a, shape, q, parent) {
				return false
			}
		} else if !c.jsonV2DynScalarUse(p, a, kind, q, parent) {
			return false
		}
		q.reads[a] = jsonV2DynamicRead{q.owner, index.Index, false, kind}
		seen = true
	}
	return seen
}

func (c *Compiler) jsonV2DynamicMapSite(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) (*ast.AssignStmt, jsonV2BufferSite, bool) {
	var none jsonV2BufferSite
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil, none, false
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != jsonV2BufferPath || f.Pkg().Scope().Lookup("Unmarshal") != f {
		return nil, none, false
	}
	sig := f.Type().(*types.Signature)
	bytes, any := types.NewSlice(types.Typ[types.Byte]), types.Universe.Lookup("any").Type()
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), bytes) || !types.Identical(sig.Params().At(1).Type(), any) ||
		!goError(sig.Results().At(0).Type()) || !types.Identical(p.Info.TypeOf(call.Args[0]), bytes) {
		return nil, none, false
	}
	stmt, check, body := jsonV2DynGuard(p, call, parent)
	if stmt == nil {
		return nil, none, false
	}
	addr, _ := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil, none, false
	}
	id, _ := ast.Unparen(addr.X).(*ast.Ident)
	if id == nil {
		return nil, none, false
	}
	owner, _ := p.Info.Uses[id].(*types.Var)
	if owner == nil || !types.Identical(owner.Type(), types.NewMap(types.Typ[types.String], any)) {
		return nil, none, false
	}
	decl := jsonV2DynLocal(p, owner, body, check)
	if decl == nil {
		return nil, none, false
	}
	shape, ok := jsonV2DynInput(p, call.Args[0], body, check)
	if !ok {
		return nil, none, false
	}
	q := &jsonV2DynamicPlan{owner: owner, body: body, decl: decl, check: check, input: call.Args[0],
		reads: map[*ast.TypeAssertExpr]jsonV2DynamicRead{}, binds: map[*ast.AssignStmt]jsonV2DynamicBinding{},
		prints: map[*ast.ExprStmt]jsonV2DynamicPrint{}}
	if !c.jsonV2DynMapUses(p, id, shape, q, parent) {
		return nil, none, false
	}
	return stmt, jsonV2BufferSite{dynamic: q}, true
}

func (e Emitter) jsonV2DynamicRegistry() *jsonV2DynamicSites {
	if !e.production() || e.genericName != "" || e.c.jsonV2Buffer == nil {
		return nil
	}
	return e.c.jsonV2Buffer.dynamic
}

func (e Emitter) emitJSONV2DynamicDecl(s *ast.DeclStmt) string {
	if d := e.jsonV2DynamicRegistry(); d != nil {
		if v := d.decls[s]; v != nil {
			return "let mut " + e.object(v, v.Name()) + " = crate::go_json_v2_decode::DynamicObject::default();\n"
		}
	}
	return ""
}

func (e Emitter) emitJSONV2DynamicIf(s *ast.IfStmt) string {
	d := e.jsonV2DynamicRegistry()
	if d == nil || d.ifs[s] == nil {
		return ""
	}
	q := d.ifs[s]
	d.emitted = true
	e.c.usesMap, e.c.usesSortedMapKeys, e.c.usesSlice = true, true, true
	e.c.usesGoShortestFloat = true // deliberately not the stock no-experiment float ABI.
	return "{ let _g_json_input = " + e.eval(q.input, nil) + "; " +
		e.object(q.owner, q.owner.Name()) + " = _g_json_input.with_values(crate::go_json_v2_decode::decode_dynamic_object)" +
		".expect(\"certified JSON v2 dynamic object must parse\"); }\n"
}

func (e Emitter) emitJSONV2DynamicBinding(s *ast.AssignStmt) string {
	if d := e.jsonV2DynamicRegistry(); d != nil {
		if v, ok := d.binds[s]; ok {
			return "let " + e.object(v.local, v.local.Name()) + " = " + e.emitJSONV2DynamicAssert(v.read) + ";\n"
		}
	}
	return ""
}

func (e Emitter) emitJSONV2DynamicAssert(s *ast.TypeAssertExpr) string {
	d := e.jsonV2DynamicRegistry()
	if d == nil {
		return ""
	}
	v, ok := d.reads[s]
	if !ok {
		return ""
	}
	base := e.object(v.from, v.from.Name())
	var read string
	if v.array {
		read = base + ".get(" + e.index(v.operand) + ")"
	} else {
		read = base + ".get(&(" + e.eval(v.operand, types.Typ[types.String]) + "))"
	}
	var method string
	switch v.kind {
	case jsonV2DynBool:
		method = "into_bool"
	case jsonV2DynNumber:
		method = "into_f64"
	case jsonV2DynText:
		method = "into_text"
	case jsonV2DynArray:
		method = "into_array"
	default:
		e.reject(s, "missing certified JSON v2 dynamic type")
	}
	return read + "." + method + "()"
}

func (e Emitter) emitJSONV2DynamicPrint(s *ast.ExprStmt) string {
	d := e.jsonV2DynamicRegistry()
	if d == nil {
		return ""
	}
	v, ok := d.prints[s]
	if !ok {
		return ""
	}
	if v.object != nil {
		return fmt.Sprintf("crate::go_json_v2_decode::print_dynamic_object(&%s);\n", e.object(v.object, v.object.Name()))
	}
	number := ""
	if v.number != nil {
		number = e.object(v.number, v.number.Name())
	} else {
		number = e.emitJSONV2DynamicAssert(v.read)
	}
	return "crate::go_json_v2_decode::print_dynamic_f64(" + number + ");\n"
}
