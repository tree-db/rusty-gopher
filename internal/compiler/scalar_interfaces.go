package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

// A named runtime interface with ordinary scalar methods uses a closed sum
// of the exact pointer implementations boxed by the translated graph. The
// variant holds the existing Ptr, so conversion does not allocate or copy its
// state. Interface nil is distinct from a variant containing a nil Go Ptr.
type scalarInterfacePlan struct {
	goType       *types.Named
	set          *types.Interface
	symbol       string
	used         bool
	variants     map[*types.Named]string
	recordValues *valueInterfacePlan
	sliceValues  map[*types.Named]string
}

func scalarInterfacePrimitive(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && (b.Info()&types.IsInteger != 0 || b.Kind() == types.Bool || b.Kind() == types.Float64)
}

func admitScalarInterface(i *types.Interface) bool {
	i.Complete()
	if !i.IsMethodSet() || i.NumEmbeddeds() != 0 || i.NumMethods() == 0 {
		return false
	}
	for j := 0; j < i.NumMethods(); j++ {
		sig := i.Method(j).Type().(*types.Signature)
		if sig.Variadic() || sig.Results().Len() > 1 {
			return false
		}
		for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
			for k := 0; k < tuple.Len(); k++ {
				if !scalarInterfacePrimitive(tuple.At(k).Type()) {
					return false
				}
			}
		}
	}
	return true
}

func (c *Compiler) collectScalarInterfaces() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if c.testOnly[k] {
			continue
		}
		scope := p.Type.Scope()
		for _, symbol := range scope.Names() {
			o, ok := scope.Lookup(symbol).(*types.TypeName)
			if !ok || o.IsAlias() || strings.HasSuffix(c.fs.PositionFor(o.Pos(), false).Filename, "_test.go") {
				continue
			}
			n, ok := o.Type().(*types.Named)
			if !ok || n.TypeParams().Len() != 0 {
				continue
			}
			i, ok := n.Underlying().(*types.Interface)
			if !ok || !admitScalarInterface(i) {
				continue
			}
			if c.scalarIfaces == nil {
				c.scalarIfaces = map[*types.Named]*scalarInterfacePlan{}
			}
			c.scalarIfaces[n] = &scalarInterfacePlan{goType: n, set: i, symbol: "Closed_" + rnd(k+"."+symbol), variants: map[*types.Named]string{}}
		}
	}
}

func (e Emitter) scalarIface(t types.Type) *scalarInterfacePlan {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	return e.c.scalarIfaces[n]
}

func (p *scalarInterfacePlan) rustType() string {
	p.used = true
	return "crate::go_scalar_iface::" + p.symbol
}

func (e Emitter) scalarInterfaceCoercion(x ast.Expr, want types.Type) (string, bool) {
	p := e.scalarIface(want)
	if p == nil {
		return "", false
	}
	got := e.p.Info.TypeOf(x)
	if got != nil && types.Identical(types.Unalias(got), types.Unalias(want)) {
		return "", false
	}
	ty := p.rustType()
	if e.nilLiteral(x) {
		return ty + "::Nil", true
	}
	if code, ok := e.boxClosedRecord(x, got, p); ok {
		return code, true
	}
	if code, ok := e.boxNamedSliceHeader(x, got, p); ok {
		return code, true
	}
	n := e.ptrElem(got)
	if n == nil {
		e.reject(x, "scalar interface boxing requires an exact supported struct pointer")
	}
	o := n.Obj()
	record, ok := n.Underlying().(*types.Struct)
	if !ok || strings.HasSuffix(e.c.fs.PositionFor(o.Pos(), false).Filename, "_test.go") ||
		e.c.testOnly[o.Pkg().Path()] {
		e.reject(x, "scalar interface boxing requires a production-defined flat scalar record")
	}
	for j := 0; j < record.NumFields(); j++ {
		if !scalarInterfacePrimitive(record.Field(j).Type()) {
			e.reject(x, "scalar interface box cannot retain a pointer, interface, or aggregate field")
		}
	}
	if !types.Implements(got, p.set) {
		e.reject(x, "scalar interface box does not implement the selected method set")
	}
	for j := 0; j < p.set.NumMethods(); j++ {
		method := p.set.Method(j)
		obj, path, _ := types.LookupFieldOrMethod(got, false, method.Pkg(), method.Name())
		impl, ok := obj.(*types.Func)
		if !ok || len(path) != 1 || !types.Identical(impl.Type().(*types.Signature).Recv().Type(), got) {
			e.reject(x, "scalar interface box needs an exact direct pointer method for each slot")
		}
		// The shared dispatch is compiled even without cfg(test), no
		// matter where this particular pointer is boxed.
		if file := e.c.fs.File(impl.Pos()); file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			e.reject(x, "scalar interface box requires a production-defined pointer method for "+method.Name())
		}
	}
	variant := p.variants[n]
	if variant == "" {
		variant = "V_" + rnd(o.Pkg().Path()+"."+o.Name())
		p.variants[n] = variant
	}
	return ty + "::" + variant + "(" + e.eval(x, nil) + ")", true
}

func (e Emitter) scalarInterfaceCall(n *ast.CallExpr, selector *ast.SelectorExpr, m *types.Selection, p *scalarInterfacePlan) string {
	if m.Kind() != types.MethodVal || len(m.Index()) != 1 || n.Ellipsis.IsValid() {
		e.reject(n, "only direct scalar interface method calls are lowered")
	}
	sig := m.Obj().Type().(*types.Signature)
	if len(n.Args) != sig.Params().Len() {
		e.reject(n, "scalar interface method requires direct arguments")
	}
	// The nil-interface check itself runs only after actual arguments, as
	// observed under the qualified Go compiler. The evaluated receiver is
	// captured before any later call can rebind the input interface value.
	e.checkSiblingTrapOrder(append([]ast.Expr{selector.X}, n.Args...), "scalar interface call mixes calls with potentially trapping operands")
	args := make([]string, len(n.Args))
	for i, x := range n.Args {
		args[i] = e.eval(x, sig.Params().At(i).Type())
	}
	var receiver string
	if fresh := e.immediateFreshInterfaceCalls[n]; fresh != nil {
		if fresh.selector != selector || fresh.selection != m || fresh.iface != p ||
			fresh.cast != ast.Unparen(selector.X) {
			e.reject(n, "fresh interface receiver lost its exact consumed conversion")
		}
		// Use the same pointer-preserving box as an implicit assignment.
		// The exceptional explicit cast belongs to this method call only.
		receiver = e.eval(fresh.address, p.goType)
	} else {
		receiver = e.eval(selector.X, nil)
	}
	return "{ let _g_iface = " + receiver + "; _g_iface." + name(m.Obj().Name()) + "(" + strings.Join(args, ", ") + ") }"
}

func (e Emitter) exactScalarInterfaceCall(n *ast.CallExpr) bool {
	if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
		if m := e.p.Info.Selections[sel]; m != nil && m.Kind() == types.MethodVal {
			return e.scalarIface(m.Recv()) != nil
		}
	}
	return false
}

func (c *Compiler) emitScalarInterfaces(top *strings.Builder) {
	var plans []*scalarInterfacePlan
	for _, p := range c.scalarIfaces {
		if p.used {
			plans = append(plans, p)
		}
	}
	if len(plans) == 0 {
		return
	}
	c.usesScalarIfaces = true
	sort.Slice(plans, func(i, j int) bool { return plans[i].symbol < plans[j].symbol })
	type receipt struct {
		Interface       string   `json:"go_interface"`
		Methods         []string `json:"methods"`
		Implementations []string `json:"pointer_variants"`
		RecordValues    []string `json:"record_value_variants,omitempty"`
		SliceValues     []string `json:"slice_value_variants,omitempty"`
	}
	var list []receipt
	var out strings.Builder
	for _, p := range plans {
		obj := p.goType.Obj()
		e := Emitter{c: c, p: c.pkgs[obj.Pkg().Path()]}
		f := e.p.Files[0]
		var vendors []*types.Named
		for v := range p.variants {
			vendors = append(vendors, v)
		}
		sort.Slice(vendors, func(i, j int) bool { return p.variants[vendors[i]] < p.variants[vendors[j]] })
		r := receipt{Interface: obj.Pkg().Path() + "." + obj.Name(), Methods: []string{}, Implementations: []string{}}
		fmt.Fprintf(&out, "#[derive(Clone, Debug, Default)]\npub enum %s {\n    #[default] Nil,\n", p.symbol)
		for _, v := range vendors {
			which := v.Obj().Pkg().Path() + "." + v.Obj().Name()
			r.Implementations = append(r.Implementations, "*"+which)
			fmt.Fprintf(&out, "    %s(crate::go_ptr::Ptr<%s>),\n", p.variants[v], e.object(v.Obj(), v.Obj().Name()))
		}
		var records []*types.Named
		if p.recordValues != nil {
			records = closedValueNames(p.recordValues.variants)
			for _, v := range records {
				r.RecordValues = append(r.RecordValues, v.Obj().Pkg().Path()+"."+v.Obj().Name())
				fmt.Fprintf(&out, "    %s(%s),\n", p.recordValues.variants[v], e.object(v.Obj(), v.Obj().Name()))
			}
		}
		sliceValues := closedValueNames(p.sliceValues)
		for _, v := range sliceValues {
			r.SliceValues = append(r.SliceValues, v.Obj().Pkg().Path()+"."+v.Obj().Name())
			fmt.Fprintf(&out, "    %s(%s),\n", p.sliceValues[v], e.object(v.Obj(), v.Obj().Name()))
		}
		fmt.Fprintf(&out, "}\nimpl %s {\n    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }\n", p.symbol)
		for j := 0; j < p.set.NumMethods(); j++ {
			method := p.set.Method(j)
			typed := method.Type().(*types.Signature)
			var params, args []string
			for i := 0; i < typed.Params().Len(); i++ {
				id := fmt.Sprintf("a%d", i)
				args = append(args, id)
				params = append(params, id+": "+e.basic(typed.Params().At(i).Type(), f))
			}
			ret := ""
			if typed.Results().Len() != 0 {
				ret = " -> " + e.basic(typed.Results().At(0).Type(), f)
			}
			r.Methods = append(r.Methods, method.Name()+strings.TrimPrefix(types.TypeString(typed, nil), "func"))
			fmt.Fprintf(&out, "    %s fn %s(&self%s)%s {\n        match self {\n            Self::Nil => panic!(\"nil Go scalar interface\"),\n", c.libraryMemberVisibility(method.Name()), name(method.Name()), joinArgs(params), ret)
			for _, v := range vendors {
				fmt.Fprintf(&out, "            Self::%s(p) => %s::%s(p.clone()%s),\n", p.variants[v], e.object(v.Obj(), v.Obj().Name()), name(method.Name()), joinArgs(args))
			}
			for _, v := range records {
				methods, ok := e.closedValueDispatch(v, p)
				if !ok {
					fail("scalar-interface", "record dispatch proof changed")
				}
				selected := methods[j]
				call := e.object(selected.host.Obj(), selected.host.Obj().Name()) + "::" + name(selected.f.Name())
				if host := e.flatReceiver(selected.host); host != nil {
					call = "crate::" + packageName(host.Obj().Pkg().Path()) + "::" + flatMethodName(host, selected.f.Name())
				}
				fmt.Fprintf(&out, "            Self::%s(v) => %s(v%s.clone()%s),\n", p.recordValues.variants[v], call, selected.path, joinArgs(args))
			}
			for _, v := range sliceValues {
				_, f := e.admitNamedSliceLengthMethod(v, p)
				if f == nil || j != 0 {
					fail("scalar-interface", "slice value dispatch proof changed")
				}
				call := "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, f.Name())
				fmt.Fprintf(&out, "            Self::%s(v) => %s(v.clone()),\n", p.sliceValues[v], call)
			}
			out.WriteString("        }\n    }\n")
		}
		e.emitClosedRecordAssertions(&out, p)
		out.WriteString("}\n")
		list = append(list, r)
	}
	c.files["src/go_scalar_iface.rs"] = []byte(out.String())
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		fail("scalar-interface", err.Error())
	}
	c.files["go2rust-scalar-interfaces.json"] = append(raw, '\n')
	top.WriteString("pub mod go_scalar_iface;\n")
}
