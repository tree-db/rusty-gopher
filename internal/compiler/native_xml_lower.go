package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type closedXMLStringer struct {
	parts  []string
	fields []uint8
}
type closedXMLObject struct {
	flat    *closedXMLFlat
	wrapper *closedXMLWrapper
	rust    string
	fresh   bool
	records []*closedXMLObject
}
type closedXMLSnapshot struct {
	flat                  *closedXMLFlat
	bytes, prefix, indent string
}
type closedXMLCompiler struct {
	c         *Compiler
	p         *Package
	flat      map[*types.Named]*closedXMLFlat
	wrappers  map[*types.Named]*closedXMLWrapper
	stringers map[*types.Named]closedXMLStringer
	objects   map[*types.Var]*closedXMLObject
	snapshots map[*types.Var]closedXMLSnapshot
	b         strings.Builder
	next      int
}

func (l *closedXMLCompiler) local() string {
	l.next++
	return fmt.Sprintf("_g_xml_%d", l.next)
}
func xmlFlatField(f *closedXMLFlat, v types.Object) (uint8, bool) {
	switch v {
	case f.id:
		return 0, true
	case f.text:
		return 1, true
	case f.texts:
		return 2, true
	}
	return 0, false
}

func xmlOnlyStringer(c *Compiler, p *Package, f *closedXMLFlat, fn *ast.FuncDecl) (s closedXMLStringer, ok bool) {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || len(fn.Recv.List[0].Names) != 1 ||
		fn.Name.Name != "String" || fn.Body == nil || len(fn.Body.List) != 1 {
		return
	}
	recv := workerDef(p, fn.Recv.List[0].Names[0])
	if recv == nil || !types.Identical(recv.Type(), f.name) {
		return
	}
	meth, _ := p.Info.Defs[fn.Name].(*types.Func)
	if meth == nil {
		return
	}
	sig, yes := meth.Type().(*types.Signature)
	if !yes || sig.Params().Len() != 0 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return
	}
	ret, yes := fn.Body.List[0].(*ast.ReturnStmt)
	if !yes || len(ret.Results) != 1 {
		return
	}
	call := urlLexCall(ret.Results[0])
	if !workerStockCall(c, p, call, "fmt", "Sprintf") || len(call.Args) < 1 {
		return
	}
	format, yes := workerConstString(p, call.Args[0])
	if !yes || len(format) > 1024 {
		return
	}
	var piece strings.Builder
	pos := 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			piece.WriteByte(format[i])
			continue
		}
		i++
		if i == len(format) {
			return s, false
		}
		if format[i] == '%' {
			piece.WriteByte('%')
			continue
		}
		if format[i] != 'v' || pos >= len(call.Args) {
			return s, false
		}
		sel, yes := ast.Unparen(call.Args[pos]).(*ast.SelectorExpr)
		if !yes || workerUse(p, sel.X) != recv {
			return s, false
		}
		meta := p.Info.Selections[sel]
		if meta == nil || meta.Kind() != types.FieldVal || len(meta.Index()) != 1 {
			return s, false
		}
		k, yes := xmlFlatField(f, meta.Obj())
		if !yes {
			return s, false
		}
		s.parts = append(s.parts, piece.String())
		s.fields = append(s.fields, k)
		piece.Reset()
		pos++
	}
	if pos != len(call.Args) {
		return s, false
	}
	s.parts = append(s.parts, piece.String())
	return s, true
}

func xmlNamedExpr(t types.Type) *types.Named {
	r, _ := types.Unalias(t).(*types.Named)
	return r
}

func (l *closedXMLCompiler) schemaLiteral(f *closedXMLFlat) string {
	return fmt.Sprintf("&xr::Schema { root: %q, attribute: %q, child: %q, repeated: %q }",
		f.root, f.attribute, f.child, f.repeated)
}
func xmlLayout(prefix, indent string) string {
	return fmt.Sprintf("&xr::Layout { prefix: %s, indent: %s }", rustByteLiteral(prefix), rustByteLiteral(indent))
}
func xmlWhitespace(s string) bool {
	if len(s) > 16 {
		return false
	}
	for _, b := range []byte(s) {
		if b != ' ' && b != '\t' && b != '\n' && b != '\r' {
			return false
		}
	}
	return true
}
func (l *closedXMLCompiler) object(expr ast.Expr) *closedXMLObject {
	if v, ok := workerUse(l.p, expr).(*types.Var); ok {
		return l.objects[v]
	}
	return nil
}
func (l *closedXMLCompiler) updatePointer(obj *closedXMLObject, fld uint8, x ast.Expr) bool {
	obj.fresh = false
	switch fld {
	case 0:
		v, ok := workerConstInt(l.p, x)
		if !ok {
			return false
		}
		fmt.Fprintf(&l.b, "%s.id = %di64;\n", obj.rust, v)
	case 1:
		v, ok := workerConstString(l.p, x)
		if !ok || len(v) > 2048 {
			return false
		}
		fmt.Fprintf(&l.b, "%s.text = (%s).to_vec();\n", obj.rust, rustByteLiteral(v))
	case 2:
		list, ok := ast.Unparen(x).(*ast.CompositeLit)
		if !ok || !types.Identical(l.p.Info.TypeOf(list), types.NewSlice(types.Typ[types.String])) || len(list.Elts) > 32 {
			return false
		}
		vals := make([]string, 0, len(list.Elts))
		for _, el := range list.Elts {
			v, ok := workerConstString(l.p, el)
			if !ok || len(v) > 2048 {
				return false
			}
			vals = append(vals, "("+rustByteLiteral(v)+").to_vec()")
		}
		fmt.Fprintf(&l.b, "%s.repeated = vec![%s];\n", obj.rust, strings.Join(vals, ","))
	default:
		return false
	}
	return true
}

func (l *closedXMLCompiler) createObject(a *ast.AssignStmt) bool {
	ptr, ok := ast.Unparen(a.Rhs[0]).(*ast.UnaryExpr)
	if !ok || ptr.Op != token.AND {
		return false
	}
	lit, ok := ast.Unparen(ptr.X).(*ast.CompositeLit)
	if !ok {
		return false
	}
	t := xmlNamedExpr(l.p.Info.TypeOf(lit))
	f, w := l.flat[t], l.wrappers[t]
	if f == nil && w == nil {
		return false
	}
	name := workerDef(l.p, a.Lhs[0])
	if name == nil || !types.Identical(name.Type(), types.NewPointer(t)) {
		return false
	}
	o := &closedXMLObject{flat: f, wrapper: w, rust: l.local()}
	if w != nil {
		if len(lit.Elts) != 0 {
			return false
		}
	} else {
		fmt.Fprintf(&l.b, "let mut %s = xr::Record::default();\n", o.rust)
		for _, el := range lit.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				return false
			}
			slot, ok := xmlFlatField(f, workerUse(l.p, kv.Key))
			if !ok || !l.updatePointer(o, slot, kv.Value) {
				return false
			}
		}
	}
	l.objects[name] = o
	return true
}

func (l *closedXMLCompiler) mutate(a *ast.AssignStmt) bool {
	if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	sel, ok := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	o := l.object(sel.X)
	if o == nil {
		return false
	}
	meta := l.p.Info.Selections[sel]
	if meta == nil || meta.Kind() != types.FieldVal || len(meta.Index()) != 1 {
		return false
	}
	if o.flat != nil {
		slot, ok := xmlFlatField(o.flat, meta.Obj())
		return ok && l.updatePointer(o, slot, a.Rhs[0])
	}
	if o.wrapper == nil || meta.Obj() != o.wrapper.wrapped {
		return false
	}
	array, ok := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(l.p.Info.TypeOf(array), o.wrapper.wrapped.Type()) || len(array.Elts) == 0 || len(array.Elts) > 32 {
		return false
	}
	next := make([]*closedXMLObject, 0, len(array.Elts))
	for _, el := range array.Elts {
		record := l.object(el)
		if record == nil || record.flat != o.wrapper.schema || !types.Identical(l.p.Info.TypeOf(el), types.NewPointer(record.flat.name)) {
			return false
		}
		next = append(next, record)
	}
	o.records = next
	return true
}

func (l *closedXMLCompiler) marshal(a *ast.AssignStmt) bool {
	if len(a.Lhs) != 2 || len(a.Rhs) != 1 || !urlLexBlank(a.Lhs[1]) {
		return false
	}
	call := urlLexCall(a.Rhs[0])
	if !workerStockCall(l.c, l.p, call, "encoding/xml", "MarshalIndent") || len(call.Args) != 3 {
		return false
	}
	obj := l.object(call.Args[0])
	if obj == nil {
		return false
	}
	prefix, p := workerConstString(l.p, call.Args[1])
	indent, i := workerConstString(l.p, call.Args[2])
	if !p || !i || !xmlWhitespace(prefix) || !xmlWhitespace(indent) {
		return false
	}
	var variable *types.Var
	switch a.Tok {
	case token.DEFINE:
		variable = workerDef(l.p, a.Lhs[0])
	case token.ASSIGN:
		variable, _ = workerUse(l.p, a.Lhs[0]).(*types.Var)
		if _, ok := l.snapshots[variable]; !ok {
			return false
		}
	default:
		return false
	}
	if variable == nil || !types.Identical(variable.Type(), types.NewSlice(types.Typ[types.Uint8])) {
		return false
	}
	local := l.local()
	if obj.flat != nil {
		if !types.Identical(l.p.Info.TypeOf(call.Args[0]), types.NewPointer(obj.flat.name)) {
			return false
		}
		fmt.Fprintf(&l.b, "let %s=xr::marshal(%s,&%s,%s);\n", local, l.schemaLiteral(obj.flat), obj.rust, xmlLayout(prefix, indent))
	} else {
		if obj.wrapper == nil || len(obj.records) == 0 {
			return false
		}
		path, values := make([]string, 0, len(obj.wrapper.path)), make([]string, 0, len(obj.records))
		for _, tag := range obj.wrapper.path {
			path = append(path, fmt.Sprintf("%q", tag))
		}
		for _, rec := range obj.records {
			values = append(values, "&"+rec.rust)
		}
		fmt.Fprintf(&l.b, "let %s=xr::marshal_path(%q,&[%s],%s,&[%s],%s);\n", local,
			obj.wrapper.root, strings.Join(path, ","), l.schemaLiteral(obj.wrapper.schema), strings.Join(values, ","), xmlLayout(prefix, indent))
	}
	l.snapshots[variable] = closedXMLSnapshot{flat: obj.flat, bytes: local, prefix: prefix, indent: indent}
	return true
}

func (l *closedXMLCompiler) unmarshal(n *ast.IfStmt) bool {
	init := urlLexDefine(n.Init, 1)
	if init == nil {
		return false
	}
	call := urlLexCall(init.Rhs[0])
	if !workerStockCall(l.c, l.p, call, "encoding/xml", "Unmarshal") || len(call.Args) != 2 {
		return false
	}
	b, ok := workerUse(l.p, call.Args[0]).(*types.Var)
	if !ok {
		return false
	}
	snapshot, ok := l.snapshots[b]
	if !ok || snapshot.flat == nil {
		return false
	}
	addr, ok := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return false
	}
	obj := l.object(addr.X)
	if obj == nil || obj.flat != snapshot.flat || !obj.fresh || !types.Identical(l.p.Info.TypeOf(addr.X), obj.flat.name) {
		return false
	}
	err := workerDef(l.p, init.Lhs[0])
	if err == nil || !goError(err.Type()) {
		return false
	}
	guard := *n
	guard.Init = nil
	if !urlLexErrorGuard(l.p, &guard, err) {
		return false
	}
	fmt.Fprintf(&l.b, "%s=xr::unmarshal_own(%s,&%s,%s).expect(\"proved own XML snapshot\");\n",
		obj.rust, l.schemaLiteral(obj.flat), snapshot.bytes, xmlLayout(snapshot.prefix, snapshot.indent))
	obj.fresh = false
	return true
}

func (l *closedXMLCompiler) convertedBytes(expr ast.Expr) (closedXMLSnapshot, bool) {
	call := urlLexCall(expr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		workerUse(l.p, call.Fun) != types.Universe.Lookup("string") {
		return closedXMLSnapshot{}, false
	}
	id, ok := workerUse(l.p, call.Args[0]).(*types.Var)
	if !ok {
		return closedXMLSnapshot{}, false
	}
	snap, ok := l.snapshots[id]
	return snap, ok
}

func (l *closedXMLCompiler) print(expr ast.Expr) bool {
	if s, ok := l.convertedBytes(expr); ok {
		fmt.Fprintf(&l.b, "xr::print(&%s);\n", s.bytes)
		return true
	}
	if plus, ok := ast.Unparen(expr).(*ast.BinaryExpr); ok && plus.Op == token.ADD {
		header, yes := ast.Unparen(plus.X).(*ast.SelectorExpr)
		if !yes {
			return false
		}
		alias, yes := workerUse(l.p, header.X).(*types.PkgName)
		if !yes || alias.Imported().Path() != "encoding/xml" || alias.Imported().Scope().Lookup("Header") != l.p.Info.Uses[header.Sel] {
			return false
		}
		prefix, yes := workerConstString(l.p, plus.X)
		snap, valid := l.convertedBytes(plus.Y)
		if !yes || !valid {
			return false
		}
		fmt.Fprintf(&l.b, "xr::print_with_header(&%s,%s);\n", snap.bytes, rustByteLiteral(prefix))
		return true
	}
	if obj := l.object(expr); obj != nil && obj.flat != nil {
		stringer, ok := l.stringers[obj.flat.name]
		if !ok {
			return false
		}
		parts := make([]string, 0, len(stringer.parts))
		kinds := make([]string, 0, len(stringer.fields))
		for _, text := range stringer.parts {
			parts = append(parts, rustByteLiteral(text))
		}
		for _, kind := range stringer.fields {
			kinds = append(kinds, fmt.Sprintf("%du8", kind))
		}
		fmt.Fprintf(&l.b, "xr::print(&xr::describe(&%s,&[%s],&[%s]));\n", obj.rust, strings.Join(parts, ","), strings.Join(kinds, ","))
		return true
	}
	return false
}

func (l *closedXMLCompiler) decl(n *ast.DeclStmt) bool {
	d, ok := n.Decl.(*ast.GenDecl)
	if !ok || len(d.Specs) != 1 {
		return false
	}
	switch decl := d.Specs[0].(type) {
	case *ast.TypeSpec:
		if d.Tok != token.TYPE {
			return false
		}
		t := closedXMLTypeSpec(l.p, decl)
		w := proveClosedXMLWrapper(t, l.flat)
		if w == nil {
			return false
		}
		l.wrappers[t] = w
		return true
	case *ast.ValueSpec:
		if d.Tok != token.VAR || len(decl.Names) != 1 || len(decl.Values) != 0 || decl.Type == nil {
			return false
		}
		variable := workerDef(l.p, decl.Names[0])
		if variable == nil {
			return false
		}
		flat := l.flat[xmlNamedExpr(variable.Type())]
		if flat == nil {
			return false
		}
		o := &closedXMLObject{flat: flat, fresh: true, rust: l.local()}
		fmt.Fprintf(&l.b, "let mut %s=xr::Record::default();\n", o.rust)
		l.objects[variable] = o
		return true
	}
	return false
}

func (l *closedXMLCompiler) step(s ast.Stmt) bool {
	switch n := s.(type) {
	case *ast.DeclStmt:
		return l.decl(n)
	case *ast.AssignStmt:
		if len(n.Lhs) == 2 {
			return l.marshal(n)
		}
		if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
			return l.createObject(n)
		}
		return l.mutate(n)
	case *ast.IfStmt:
		return l.unmarshal(n)
	case *ast.ExprStmt:
		call := workerStmtCall(s)
		return workerStockCall(l.c, l.p, call, "fmt", "Println") && len(call.Args) == 1 && l.print(call.Args[0])
	default:
		return false
	}
}

type closedXMLPlan struct {
	main    *ast.FuncDecl
	methods map[*ast.FuncDecl]bool
	imports map[*ast.ImportSpec]bool
	body    string
}

func (c *Compiler) collectNativeXML() {
	if !c.stockNativeXML || !c.standardFmtErrors || len(c.pkgs) != 1 {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		file := c.fs.File(f.Pos())
		if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, comment := range g.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		plan := &closedXMLPlan{methods: map[*ast.FuncDecl]bool{}, imports: map[*ast.ImportSpec]bool{}}
		l := &closedXMLCompiler{c: c, p: p, flat: map[*types.Named]*closedXMLFlat{}, wrappers: map[*types.Named]*closedXMLWrapper{},
			stringers: map[*types.Named]closedXMLStringer{}, objects: map[*types.Var]*closedXMLObject{}, snapshots: map[*types.Var]closedXMLSnapshot{}}
		for _, decl := range f.Decls {
			switch v := decl.(type) {
			case *ast.GenDecl:
				for _, item := range v.Specs {
					switch s := item.(type) {
					case *ast.ImportSpec:
						alias := testImportObject(p, s)
						if alias == nil || alias.Name() == "_" || alias.Name() == "." {
							return
						}
						path := alias.Imported().Path()
						if path != "fmt" && path != "encoding/xml" {
							return
						}
						plan.imports[s] = true
					case *ast.TypeSpec:
						typ := closedXMLTypeSpec(p, s)
						flat := proveClosedXMLFlat(typ)
						if flat == nil {
							return
						}
						l.flat[typ] = flat
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if v.Recv != nil {
					plan.methods[v] = true
					continue
				}
				if v.Name.Name != "main" || v.Body == nil || plan.main != nil {
					return
				}
				plan.main = v
			default:
				return
			}
		}
		if plan.main == nil || len(l.flat) == 0 || len(plan.main.Body.List) > 64 {
			return
		}
		for method := range plan.methods {
			if len(method.Recv.List) != 1 || len(method.Recv.List[0].Names) != 1 {
				return
			}
			recv := workerDef(p, method.Recv.List[0].Names[0])
			if recv == nil {
				return
			}
			typ := xmlNamedExpr(recv.Type())
			flat := l.flat[typ]
			if flat == nil {
				return
			}
			s, ok := xmlOnlyStringer(c, p, flat, method)
			if !ok {
				return
			}
			l.stringers[typ] = s
		}
		l.b.WriteString("pub fn g_main() {\nuse crate::go_closed_xml as xr;\n")
		for _, s := range plan.main.Body.List {
			if !l.step(s) {
				return
			}
		}
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", "closed XML record round-trip requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
		}
		l.b.WriteString("}\n")
		plan.body = l.b.String()
		c.nativeXML = plan
	}
}
func (c *Compiler) emitNativeXML(top *strings.Builder) {
	if c.nativeXML != nil {
		top.WriteString("mod go_closed_xml;\n")
		c.files["src/go_closed_xml.rs"] = []byte(nativeXMLRuntime)
	}
}

func (c *Compiler) isNativeXMLFile(f *ast.File) bool {
	if c.nativeXML == nil {
		return false
	}
	for _, d := range f.Decls {
		if d == c.nativeXML.main {
			return true
		}
	}
	return false
}
