package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// Finite production ABI. The two records and constructors are always emitted
// independent of use or test selection. Discriminators belong to Go builtin
// types, not their potentially shared Rust representations.
var mutableRecordABI = [...]types.BasicKind{types.Int, types.String}

func (c *Compiler) collectMutableRecords() {
	c.mutableRecordNodes = map[*ast.TypeSpec]*mutableRecordPlan{}
	c.mutableRecordNames = map[*types.Named]*mutableRecordPlan{}
	c.mutableRecordMethods = map[*ast.FuncDecl]*mutableRecordPlan{}
	c.mutableRecordCtors = map[*types.Func]*mutableRecordPlan{}
	c.collectFiniteValueRecords()
	allowScalar := c.officialRundir && c.rustLayout == nil
	if c.heapClasses == "" && !allowScalar {
		return // Preserve existing default slice capacity behavior.
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if c.testOnly[k] {
			continue
		}
		for _, f := range p.Files {
			if strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, s := range g.Specs {
					spec, ok := s.(*ast.TypeSpec)
					if !ok {
						continue
					}
					m := discoverMutableRecord(p, spec, allowScalar)
					if m == nil || !m.scalarField && c.heapClasses == "" || !closeMutableRecord(p, m) {
						continue
					}
					// This first ABI is production-only: neither a
					// method nor constructor can be supplied by a test.
					selected := true
					for _, d := range m.methods {
						selected = selected && !strings.HasSuffix(c.fs.File(d.Pos()).Name(), "_test.go")
					}
					for _, d := range m.ctors {
						selected = selected && !strings.HasSuffix(c.fs.File(d.Pos()).Name(), "_test.go")
					}
					if !selected {
						continue
					}
					c.mutableRecordNodes[spec] = m
					c.mutableRecordNames[m.origin] = m
					for _, d := range m.methods {
						c.mutableRecordMethods[d] = m
					}
					for fn := range m.ctors {
						c.mutableRecordCtors[fn] = m
					}
					c.mutableRecordOrder = true
				}
			}
		}
	}
}

func mutableABIType(t types.Type) *types.Basic {
	b, _ := types.Unalias(t).(*types.Basic)
	for _, k := range mutableRecordABI {
		if b != nil && b.Kind() == k {
			return types.Typ[k]
		}
	}
	return nil
}

func mutableRecordSymbol(name string, t *types.Basic) string {
	return "__rg_record_" + name + "_" + t.Name()
}

func mutableCtorSymbol(name string, t *types.Basic) string {
	return "__rg_ctor_" + name + "_" + t.Name()
}

func (e Emitter) concreteMutableRecord(t types.Type, at ast.Node) *recordInstance {
	if e.c == nil || len(e.c.mutableRecordNames) == 0 {
		return nil
	}
	v, _ := types.Unalias(t).(*types.Named)
	if v == nil || e.c.mutableRecordNames[v.Origin()] == nil {
		return nil
	}
	if v.TypeArgs().Len() != 1 {
		e.reject(at, "generic mutable record needs one exact builtin int or string")
	}
	b := mutableABIType(v.TypeArgs().At(0))
	if b == nil {
		e.reject(at, "generic mutable record currently supports only builtin int or string")
	}
	return &recordInstance{
		Package: v.Obj().Pkg().Path(), Type: v.Obj().Name(),
		TypeArgs: []string{b.Name()}, Symbol: mutableRecordSymbol(name(v.Obj().Name()), b),
		record: v.Underlying().(*types.Struct),
	}
}

func (e Emitter) mutableRecordRust(m *mutableRecordPlan, arg *types.Basic) (string, *recordInstance) {
	t, err := types.Instantiate(e.c.genericContext, m.origin, []types.Type{arg}, true)
	if err != nil {
		e.reject(m.node, "generic mutable record instance: "+err.Error())
	}
	s := e.concreteMutableRecord(t, m.node)
	var b strings.Builder
	traits := "Clone, Debug, Default"
	if m.value != nil {
		traits += ", PartialEq, Eq"
	}
	fmt.Fprintf(&b, "#[allow(non_camel_case_types)]\n#[derive(%s)]\npub struct %s {\n", traits, s.Symbol)
	for i := range s.record.NumFields() {
		f := s.record.Field(i)
		fmt.Fprintf(&b, "pub(crate) %s: %s,\n", name(f.Name()), e.valueType(f.Type(), m.node))
	}
	b.WriteString("}\n")
	return b.String(), s
}

func (e Emitter) mutableFunctionRust(f *ast.FuncDecl, m *mutableRecordPlan, arg *types.Basic) (string, string) {
	if m.value != nil {
		return e.finiteValueFunctionRust(f, m, arg)
	}
	// Keep Defs/Uses intact for local variables, fields, and receiver slots.
	// Specialize only expression types in a per-instance overlay. No mutation
	// of go/types state and no generated Go files or second type checker.
	q := *e.p
	info := *q.Info
	info.Types = make(map[ast.Expr]types.TypeAndValue)
	e.mutableRecordEmission = true
	e.mutableScalarFieldEmission = m.scalarField
	fn := q.Info.Defs[f.Name].(*types.Func)
	formal, method := m.binding(fn)
	e.genericActual = map[*types.TypeParam]types.Type{formal: arg}
	public := ""
	if !method {
		e.genericName = mutableCtorSymbol(name(f.Name.Name), arg)
		public = e.genericName
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			if tv, exists := q.Info.Types[x]; exists {
				tv.Type = e.actualType(tv.Type)
				info.Types[x] = tv
			}
		}
		return true
	})
	q.Info = &info
	e.p = &q
	code, _ := e.fun(f)
	return code, public
}

func (c *Compiler) bindMutableCtor(call *ast.CallExpr, id *ast.Ident, d *genericDecl, instance types.Instance) {
	s, ok := instance.Type.(*types.Signature)
	if !ok || instance.TypeArgs.Len() != 1 || len(call.Args) != s.Params().Len() || call.Ellipsis.IsValid() {
		c.bad(id.Pos(), "unsupported", "generic mutable constructor needs a direct call with one concrete scalar type")
	}
	arg := mutableABIType(instance.TypeArgs.At(0))
	if arg == nil {
		c.bad(id.Pos(), "unsupported", "generic mutable constructor currently supports only builtin int or string")
	}
	copyOnly := false
	if m := d.mutable; m != nil && m.value != nil && s.Params().Len() == 1 {
		fn, _ := d.pkg.Info.Defs[d.node.Name].(*types.Func)
		// fvrSet checked the entire body: just a returned record literal
		// with the scalar parameter and a constant flag. The original
		// argument evaluation is still part of this lexical Go call.
		copyOnly = fn != nil && m.value.bodies[fn.Origin()].op == fvrSet
	}
	c.genericCalls[call] = &genericSpec{
		Package: d.pkg.ImportPath, Function: d.node.Name.Name, TypeArgs: []string{arg.Name()},
		Symbol: mutableCtorSymbol(name(d.node.Name.Name), arg), signature: s, finiteRecordCopy: copyOnly,
	}
}
