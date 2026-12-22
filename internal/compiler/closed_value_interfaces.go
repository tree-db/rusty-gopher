package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const closedValueInterfaceFeature = "closed record-value interfaces"

type valueInterfacePlan struct {
	variants   map[*types.Named]string
	assertions map[*types.Named]string
	printed    *ast.CallExpr
}

// Only ordinary selected command records whose value recursively copies
// scalars. All traversed fields are direct values; no pointer adjustment,
// capture, promoted interface slots, or external layouts are modeled.
func (e Emitter) closedValueRecord(t types.Type) *types.Named {
	if t == nil || e.p.Name != "main" {
		return nil
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.TypeParams().Len() != 0 || n.TypeArgs().Len() != 0 {
		return nil
	}
	o := n.Obj()
	if o.Pkg() != e.p.Type || o.Parent() != e.p.Type.Scope() ||
		!e.productionObject(o) {
		return nil
	}
	if admitted, seen := e.c.closedValueRecordProof[n]; seen {
		if admitted {
			return n
		}
		return nil
	}
	if e.c.closedValueRecordProof == nil {
		e.c.closedValueRecordProof = make(map[*types.Named]bool)
	}
	e.c.closedValueRecordProof[n] = false
	s, ok := n.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for i := 0; i < s.NumFields(); i++ {
		v := s.Field(i)
		if v.Name() == "_" || s.Tag(i) != "" ||
			!closedValueScalar(v.Type()) && e.closedValueRecord(v.Type()) == nil {
			return nil
		}
	}
	e.c.closedValueRecordProof[n] = true
	return n
}

func closedValueScalar(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && (b.Kind() == types.String || b.Kind() != types.Uintptr && scalarInterfacePrimitive(b))
}

func (e Emitter) productionObject(o types.Object) bool {
	f := e.c.fs.File(o.Pos())
	return f != nil && !strings.HasSuffix(f.Name(), "_test.go")
}

func closedRecordInterface(i *types.Interface) bool {
	i.Complete()
	if !i.IsMethodSet() || i.NumEmbeddeds() != 0 || i.NumMethods() == 0 {
		return false
	}
	for j := 0; j < i.NumMethods(); j++ {
		s := i.Method(j).Type().(*types.Signature)
		if s.Variadic() || s.Results().Len() > 1 {
			return false
		}
		for _, ts := range []*types.Tuple{s.Params(), s.Results()} {
			for k := 0; k < ts.Len(); k++ {
				if !closedValueScalar(ts.At(k).Type()) {
					return false
				}
			}
		}
	}
	return true
}

func (c *Compiler) collectClosedValueInterfaces() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[path] {
			continue
		}
		e := Emitter{c: c, p: p}
		plans := map[*types.Named]*scalarInterfacePlan{}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			ast.Inspect(f, func(node ast.Node) bool {
				if _, closure := node.(*ast.FuncLit); closure {
					return false
				}
				s, ok := node.(*ast.TypeSpec)
				if !ok || s.Assign.IsValid() || s.TypeParams != nil {
					return true
				}
				o, ok := p.Info.Defs[s.Name].(*types.TypeName)
				if !ok {
					return false
				}
				n, ok := o.Type().(*types.Named)
				if !ok {
					return false
				}
				set, ok := n.Underlying().(*types.Interface)
				if !ok || !closedRecordInterface(set) {
					return false
				}
				plan := c.scalarIfaces[n]
				if plan == nil {
					pos := c.fs.PositionFor(o.Pos(), false)
					file, err := filepath.Rel(c.root, pos.Filename)
					if err != nil {
						return false
					}
					id := fmt.Sprintf("%s/%s:%d:%s", path, filepath.ToSlash(file), pos.Offset, o.Name())
					plan = &scalarInterfacePlan{goType: n, set: set, symbol: "Closed_" + rnd(id), variants: map[*types.Named]string{}}
				}
				plans[n] = plan
				return false
			})
		}
		// Only open new ABI paths in a selected command with an actual
		// typed concrete-to-interface conversion. Mere declarations,
		// names, and method set coincidence are not permission.
		if len(plans) == 0 {
			continue
		}
		approve := func(from, target types.Type) {
			if from == nil || target == nil {
				return
			}
			dst, _ := types.Unalias(target).(*types.Named)
			plan := plans[dst]
			n := e.closedValueRecord(from)
			if plan == nil || n == nil || !types.Implements(n, plan.set) {
				return
			}
			if _, ok := e.closedValueDispatch(n, plan); !ok {
				return
			}
			if c.scalarIfaces == nil {
				c.scalarIfaces = make(map[*types.Named]*scalarInterfacePlan)
			}
			if plan.recordValues == nil {
				plan.recordValues = &valueInterfacePlan{variants: map[*types.Named]string{}, assertions: map[*types.Named]string{}}
			}
			c.closedValueIfaceOrder = true
			c.scalarIfaces[dst] = plan
		}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			ast.Inspect(f, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FuncLit:
					return false
				case *ast.ValueSpec:
					if n.Type != nil && len(n.Values) == len(n.Names) {
						for _, x := range n.Values {
							approve(p.Info.TypeOf(x), p.Info.TypeOf(n.Type))
						}
					}
				case *ast.AssignStmt:
					if len(n.Lhs) == len(n.Rhs) {
						for i, x := range n.Rhs {
							approve(p.Info.TypeOf(x), p.Info.TypeOf(n.Lhs[i]))
						}
					}
				case *ast.CallExpr:
					if n.Ellipsis.IsValid() {
						break
					}
					if p.Info.Types[n.Fun].IsType() && len(n.Args) == 1 {
						approve(p.Info.TypeOf(n.Args[0]), p.Info.TypeOf(n.Fun))
					} else if t := p.Info.TypeOf(n.Fun); t != nil {
						if sig, ok := t.Underlying().(*types.Signature); ok &&
							sig.Params().Len() == len(n.Args) && !sig.Variadic() {
							for i, x := range n.Args {
								approve(p.Info.TypeOf(x), sig.Params().At(i).Type())
							}
						}
					}
				}
				return true
			})
		}
	}
}

// A typed selection's field chain uses only value-qualified embedding.
func (e Emitter) closedValuePath(t types.Type, path []int, finalField bool) (string, types.Type, bool) {
	if e.closedValueRecord(t) == nil {
		return "", nil, false
	}
	var code strings.Builder
	for i, j := range path {
		s, ok := t.Underlying().(*types.Struct)
		if !ok || j < 0 || j >= s.NumFields() {
			return "", nil, false
		}
		f := s.Field(j)
		if !f.Embedded() && (!finalField || i+1 != len(path)) {
			return "", nil, false
		}
		code.WriteByte('.')
		code.WriteString(name(f.Name()))
		t = f.Type()
	}
	return code.String(), t, true
}

func (e Emitter) closedPromotedField(s *ast.SelectorExpr) (string, bool) {
	if q := e.ownedLexicalRecords; q != nil {
		if path := q.promote[s]; path != "" {
			return path, true
		}
	}
	m := e.p.Info.Selections[s]
	if !e.c.closedValueIfaceOrder || !e.production() || e.genericName != "" ||
		m == nil || m.Kind() != types.FieldVal || m.Indirect() || len(m.Index()) < 2 {
		return "", false
	}
	code, t, ok := e.closedValuePath(e.p.Info.TypeOf(s.X), m.Index(), true)
	return code, ok && types.Identical(t, m.Obj().Type())
}

func (e Emitter) closedPromotedMethod(m *types.Selection) (string, bool) {
	if !e.c.closedValueIfaceOrder || !e.production() || e.genericName != "" ||
		m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) < 2 ||
		!e.productionObject(m.Obj()) {
		return "", false
	}
	idx := m.Index()
	code, t, ok := e.closedValuePath(m.Recv(), idx[:len(idx)-1], false)
	return code, ok && types.Identical(t, m.Obj().Type().(*types.Signature).Recv().Type())
}

type closedValueMethod struct {
	f    *types.Func
	host *types.Named
	path string
}

func (e Emitter) closedValueDispatch(n *types.Named, p *scalarInterfacePlan) ([]closedValueMethod, bool) {
	out := make([]closedValueMethod, 0, p.set.NumMethods())
	for j := 0; j < p.set.NumMethods(); j++ {
		ifaceMethod := p.set.Method(j)
		f, path, indirect := types.LookupFieldOrMethod(n, false, ifaceMethod.Pkg(), ifaceMethod.Name())
		fn, ok := f.(*types.Func)
		if !ok || indirect || len(path) == 0 || !e.productionObject(fn) {
			return nil, false
		}
		prefix, host, ok := e.closedValuePath(n, path[:len(path)-1], false)
		receiver, named := host.(*types.Named)
		if !ok || !named || !types.Identical(receiver, fn.Type().(*types.Signature).Recv().Type()) {
			return nil, false
		}
		out = append(out, closedValueMethod{fn, receiver, prefix})
	}
	return out, true
}

func (e Emitter) boxClosedRecord(x ast.Expr, got types.Type, p *scalarInterfacePlan) (string, bool) {
	plan := p.recordValues
	if plan == nil || !e.production() || e.genericName != "" {
		return "", false
	}
	n := e.closedValueRecord(got)
	if n == nil || !types.Implements(n, p.set) {
		return "", false
	}
	if _, ok := e.closedValueDispatch(n, p); !ok {
		return "", false
	}
	variant := plan.variants[n]
	if variant == "" {
		variant = "Record_" + rnd(n.Obj().Pkg().Path()+"."+n.Obj().Name())
		plan.variants[n] = variant
	}
	return p.rustType() + "::" + variant + "(" + e.eval(x, nil) + ")", true
}

func (e Emitter) closedRecordAssertion(a *ast.TypeAssertExpr) string {
	p := e.scalarIface(e.p.Info.TypeOf(a.X))
	if a.Type == nil || p == nil || p.recordValues == nil {
		return ""
	}
	tuple, tup := e.p.Info.TypeOf(a).(*types.Tuple)
	if !e.production() || e.genericName != "" || !tup || tuple.Len() != 2 ||
		!e.p.Info.Types[a].HasOk() {
		e.reject(a, "record-value interface assertion requires comma-ok form")
	}
	t := e.closedValueRecord(e.p.Info.TypeOf(a.Type))
	if t == nil || !types.Implements(t, p.set) {
		e.reject(a, "record-value interface assertion requires an exact value record type")
	}
	helper := "as_record_" + rnd(t.Obj().Pkg().Path()+"."+t.Obj().Name())
	p.recordValues.assertions[t] = helper
	p.rustType()
	return "(" + e.eval(a.X, nil) + ")." + helper + "()"
}

func stableClosedValueField(e Emitter, scope *plainSlicePrintScope, x ast.Expr) bool {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || !scope.stable(e, s.X) || !closedValueScalar(e.p.Info.TypeOf(s)) {
		return false
	}
	m := e.p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || m.Indirect() {
		return false
	}
	_, _, ok = e.closedValuePath(m.Recv(), m.Index(), true)
	return ok
}

func (e Emitter) closedBareScalarFormat(n *ast.CallExpr, t types.Type) bool {
	if !e.c.closedValueIfaceOrder || e.p.Name != "main" || !e.production() || e.genericName != "" ||
		!closedValueScalar(t) || goFloat64(t) {
		return false
	}
	if e.c.nativePrintfs[n] != nil {
		return true
	}
	f := e.c.standardImportedFunc(e.p, n)
	return f != nil && f.Pkg().Path() == "fmt" && f.Pkg().Scope().Lookup("Sprintf") == f
}

func (e Emitter) emitClosedIfacePrintln(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.genericName != "" || n.Ellipsis.IsValid() || len(n.Args) != 1 ||
		!plainPrintlnIdentity(e.c.standardImportedFunc(e.p, n)) {
		return ""
	}
	p := e.scalarIface(e.p.Info.TypeOf(n.Args[0]))
	if p == nil || p.recordValues == nil {
		return ""
	}
	p.recordValues.printed = n
	return "{ let _g_object = " + e.eval(n.Args[0], nil) + "; let mut _g_bytes = Vec::<u8>::new(); " +
		"_g_object.append_record_fmt(&mut _g_bytes); _g_bytes.push(b'\\n'); use std::io::Write as _; " +
		"let _ = std::io::stdout().lock().write_all(&_g_bytes); }\n"
}

func closedValueNames(m map[*types.Named]string) []*types.Named {
	out := make([]*types.Named, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return m[out[i]] < m[out[j]] })
	return out
}

func (e Emitter) appendClosedRecord(b *strings.Builder, n *types.Named, expr string) {
	s := n.Underlying().(*types.Struct)
	b.WriteString("out.push(b'{'); ")
	for i := 0; i < s.NumFields(); i++ {
		if i != 0 {
			b.WriteString("out.push(b' '); ")
		}
		f := s.Field(i)
		v := expr + "." + name(f.Name())
		if child := e.closedValueRecord(f.Type()); child != nil {
			e.appendClosedRecord(b, child, v)
		} else if goStr(f.Type()) {
			fmt.Fprintf(b, "out.extend_from_slice(%s.bytes()); ", v)
		} else if goFloat64(f.Type()) {
			e.markFloat()
			e.c.usesGoShortestFloat, e.c.usesDefaultFloatPrint64 = true, true
			fmt.Fprintf(b, "crate::go_string::append_go_shortest_f64(out, %s); ", v)
		} else {
			fmt.Fprintf(b, "out.extend_from_slice(%s.to_string().as_bytes()); ", v)
		}
	}
	b.WriteString("out.push(b'}'); ")
}

func (e Emitter) closedRecordNoFmtHooks(n *types.Named) bool {
	for _, name := range []string{"Format", "String", "Error", "GoString"} {
		for _, t := range []types.Type{n, types.NewPointer(n)} {
			if f, _, _ := types.LookupFieldOrMethod(t, false, nil, name); f != nil {
				return false
			}
		}
	}
	s := n.Underlying().(*types.Struct)
	for i := 0; i < s.NumFields(); i++ {
		if m := e.closedValueRecord(s.Field(i).Type()); m != nil && !e.closedRecordNoFmtHooks(m) {
			return false
		}
	}
	return true
}

func (e Emitter) emitClosedRecordAssertions(b *strings.Builder, p *scalarInterfacePlan) {
	plan := p.recordValues
	if plan == nil {
		return
	}
	for _, t := range closedValueNames(plan.assertions) {
		ty := e.object(t.Obj(), t.Obj().Name())
		fmt.Fprintf(b, "    pub fn %s(&self) -> (%s, bool) { ", plan.assertions[t], ty)
		if v := plan.variants[t]; v != "" {
			fmt.Fprintf(b, "if let Self::%s(v) = self { return (v.clone(), true); } ", v)
		}
		b.WriteString("(Default::default(), false) }\n")
	}
	if plan.printed == nil {
		return
	}
	if len(p.variants) != 0 {
		e.reject(plan.printed, "record-value interface stdout does not dispatch pointer variants")
	}
	if len(p.sliceValues) != 0 {
		e.reject(plan.printed, "record-value interface stdout does not dispatch named slice value variants")
	}
	b.WriteString("    pub fn append_record_fmt(&self, out: &mut Vec<u8>) { match self {\n")
	b.WriteString("        Self::Nil => out.extend_from_slice(b\"<nil>\"),\n")
	for _, t := range closedValueNames(plan.variants) {
		if !e.closedRecordNoFmtHooks(t) {
			e.reject(plan.printed, "record-value interface stdout does not dispatch Format, String, Error or GoString")
		}
		fmt.Fprintf(b, "        Self::%s(v) => { ", plan.variants[t])
		e.appendClosedRecord(b, t, "v")
		b.WriteString("},\n")
	}
	b.WriteString("    } }\n")
}

func (e Emitter) closedLocalTypeDefs(g *ast.GenDecl) bool {
	if !e.production() || g.Tok != token.TYPE || e.genericName != "" {
		return false
	}
	return !slices.ContainsFunc(g.Specs, func(spec ast.Spec) bool {
		x := spec.(*ast.TypeSpec)
		obj := e.p.Info.Defs[x.Name]
		if obj == nil {
			return true
		}
		p := e.scalarIface(obj.Type())
		return p == nil || p.recordValues == nil
	})
}
