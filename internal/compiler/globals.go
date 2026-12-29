package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func (e Emitter) globalVar(x ast.Expr) *types.Var {
	var o types.Object
	switch a := ast.Unparen(x).(type) {
	case *ast.Ident:
		o = e.p.Info.ObjectOf(a)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[a] == nil {
			o = e.p.Info.ObjectOf(a.Sel)
		}
	}
	v, ok := o.(*types.Var)
	if !ok || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() || e.c.pkgs[v.Pkg().Path()] == nil {
		return nil
	}
	return v
}
func globalTableType(t types.Type) bool {
	switch t.(type) {
	case *types.Slice, *types.Map:
		return true
	}
	return false
}
func (e Emitter) globalRead(v *types.Var) string {
	if e.c.allocationSink(v) != nil {
		return e.object(v, v.Name()) + ".with(|slot| slot.borrow().clone())"
	}
	if p := e.c.wallCalendarFixtures[e.p]; e.test && p != nil && p.tables[v] != nil {
		return e.wallFixtureTableName(v) + ".with(|rows| rows.clone())"
	}
	if e.c.closedCommandBool(v) {
		return e.object(v, v.Name()) + ".with(|_rg_slot| _rg_slot.get())"
	}
	if e.c.closedInitGlobal(v) {
		return e.object(v, v.Name()) + ".with(|_rg_pkg_slot| _rg_pkg_slot.borrow().clone())"
	}
	return e.object(v, v.Name()) + ".with(|_g_global| _g_global.clone())"
}
func (e Emitter) evalTableRead(x ast.Expr) string {
	if v := e.globalVar(x); v != nil && globalTableType(v.Type()) {
		if key, _ := staticIntMap(v); key != nil || staticIntRows(v) != nil {
			e.reject(x, "static integer table supports only direct read operations, not aggregate passing or range")
		}
		if m, _ := v.Type().(*types.Map); e.privateStaticRecordMap(v, m) {
			e.reject(x, "static record map supports only direct key lookup, not aggregate passing or range")
		}
		return e.globalRead(v)
	}
	return e.eval(x, nil)
}

// The original global slice lowering already allowed an uninitialized
// non-generic record slice or an empty flat literal. Keep that API, including
// a public Rust static, without relaxing the new populated/generic table rules.
func (e Emitter) privateRecordTable(t types.Type, s *ast.ValueSpec) bool {
	if !e.recordTable(t, s) {
		return false
	}
	if e.c.privateRecordType(t) {
		return true
	}
	if len(s.Values) == 0 {
		return false
	}
	l, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	return !ok || len(l.Elts) != 0
}

// A package record can be read as a value (including as one table row)
// only if it has no mutable referents and its initializer has no effects.
func (e Emitter) flatGlobalRecord(v *types.Var) bool {
	t, ok := v.Type().(*types.Named)
	if !ok || v.Pkg() != e.p.Type || ast.IsExported(v.Name()) || v.Parent() != e.p.Type.Scope() {
		return false
	}
	_, ok = t.Underlying().(*types.Struct)
	return ok && e.c.checkPlainRecord(t, false)
}

func (e Emitter) flatGlobalRecordLiteral(v *types.Var, s *ast.ValueSpec) (*ast.CompositeLit, bool) {
	if !e.flatGlobalRecord(v) || len(s.Names) != 1 || len(s.Values) != 1 {
		return nil, false
	}
	l, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok {
		l = e.staticRecordConstructor(s.Values[0], v.Type())
	}
	if l == nil || !types.Identical(e.p.Info.TypeOf(l), v.Type()) || !e.literalRecordRow(l) {
		return nil, false
	}
	return l, true
}

func (e Emitter) staticRecordRowReference(x ast.Expr, row types.Type) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v := e.globalVar(id)
	if v == nil || !types.Identical(v.Type(), row) || !e.flatGlobalRecord(v) {
		return false
	}
	// Resolve by typed identity, never by spelling or file order. A pure
	// record literal cannot depend on this table (or another initializer).
	for _, f := range e.p.Files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, raw := range g.Specs {
				s := raw.(*ast.ValueSpec)
				if len(s.Names) == 1 && e.p.Info.Defs[s.Names[0]] == v {
					_, ok := e.flatGlobalRecordLiteral(v, s)
					return ok
				}
			}
		}
	}
	return false
}

// A same-type declaration without initializers starts with independent
// zero values and has no order or side-effect dependency between names.
func (c *Compiler) groupedZeroScalarGlobals(s *ast.ValueSpec, info *types.Info) bool {
	if len(s.Names) <= 1 || len(s.Values) != 0 || s.Type == nil ||
		!c.plainRecordField(info.TypeOf(s.Type)) {
		return false
	}
	for _, id := range s.Names {
		if id.Name == "_" {
			return false
		}
	}
	return true
}

func (e Emitter) globalVarSpecs(s *ast.ValueSpec) []*ast.ValueSpec {
	if e.c.closedPackageInit != nil || len(e.c.privatePackageStrings) != 0 {
		if e.c.closedPackageInit != nil && len(s.Names) == 1 {
			if v, _ := e.p.Info.Defs[s.Names[0]].(*types.Var); e.c.closedPackageInit.testFixtures[v] {
				return []*ast.ValueSpec{s}
			}
		}
		var out []*ast.ValueSpec
		for _, id := range s.Names {
			if id.Name == "_" {
				continue // RHS remains in typed startup order.
			}
			item := *s
			item.Names, item.Values = []*ast.Ident{id}, nil
			out = append(out, &item)
		}
		return out
	}
	if !e.c.groupedZeroScalarGlobals(s, e.p.Info) {
		return []*ast.ValueSpec{s}
	}
	out := make([]*ast.ValueSpec, 0, len(s.Names))
	for _, id := range s.Names {
		item := *s
		item.Names = []*ast.Ident{id}
		out = append(out, &item)
	}
	return out
}

// The Rust leaf module sees only bindings from this Go file. Use
// the same typed local-binding check as for shadowed Go constants,
// and preserve the package-facing symbol used by every typed read.
// Map declarations produce Rust statics even when every lookup is
// unevaluated. Unlike evaluation order, leaf naming depends on their
// lexical collision, not on whether a lookup can execute.
func (c *Compiler) leafShadowedWordGlobals(p *Package, f *ast.File) map[*types.Var]bool {
	e := Emitter{c: c, p: p}
	globals := map[string]*types.Var{}
	for _, raw := range f.Decls {
		d, ok := raw.(*ast.GenDecl)
		if !ok || d.Tok != token.VAR {
			continue
		}
		for _, item := range d.Specs {
			for _, id := range item.(*ast.ValueSpec).Names {
				v, ok := p.Info.Defs[id].(*types.Var)
				if !ok || id.Name == "_" {
					continue
				}
				t := v.Type()
				slice, hasSlice := t.(*types.Slice)
				if hasSlice {
					t = slice.Elem()
				}
				m, _ := v.Type().(*types.Map)
				// Ordinary slices also emit a same-leaf static, even if dead.
				if hasSlice || (c.numericWordRecordOrder && c.numericWordRecord(t)) || ((c.testFixtureReadOrder || c.mixedLocalByteOrder) && goError(v.Type())) ||
					e.privateStaticStringMap(v, m) || c.staticNominalStringTables[v] || c.staticStringInt64Maps[v] || c.nativeByteTrimCutsets[v] {
					globals[id.Name] = v
				}
			}
		}
	}
	if len(globals) == 0 {
		return nil
	}
	shadowed := map[*types.Var]bool{}
	walkLeafLocalBindings(p, f, func(v *types.Var) {
		if global := globals[v.Name()]; global != nil {
			shadowed[global] = true
		}
	})
	return shadowed
}

func (e Emitter) wordGlobalLeafSymbol(v *types.Var) (leaf, reexport string) {
	public := name(v.Name())
	if e.shadowedWordGlobals[v] {
		leaf = "_g_word_global_" + public
		if goError(v.Type()) {
			leaf = "_g_test_error_global_" + public
		} else if e.c.staticNominalStringTables[v] {
			leaf = "_g_static_nominal_string_map_" + public
		} else if m, ok := v.Type().(*types.Map); ok && (e.privateStaticStringMap(v, m) || e.c.staticStringInt64Maps[v]) {
			leaf = "_g_static_string_map_" + public
		}
		return leaf, leaf + " as " + public
	}
	return public, public
}

func (e Emitter) globalDecl(s *ast.ValueSpec, grouped bool) (decl, symbol string, private bool) {
	if len(s.Names) != 1 || len(s.Values) > 1 || s.Names[0].Name == "_" {
		e.reject(s, "only one read-only global binding per declaration")
	}
	id := s.Names[0]
	v := e.p.Info.Defs[id].(*types.Var)
	t := v.Type()
	if plan := e.c.allocationSink(v); plan != nil {
		if plan.refusal != "" {
			e.reject(s, plan.refusal)
		}
		leaf := "_rg_alloc_sink_" + name(v.Name())
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: std::cell::RefCell<%s> = std::cell::RefCell::new(%s); }\n",
			leaf, e.valueType(t, s), e.zero(t, s)), leaf + " as " + name(v.Name()), true
	}
	if code, symbol := e.stockBufioLineFixtureGlobal(v, s); code != "" {
		return code, symbol, true
	}
	if code, symbol := e.externalMathTableDeclaration(v, s); code != "" {
		return code, symbol, true
	}
	if code, symbol := e.c.stockExternalStrings.emitGlobal(e, v, s); code != "" {
		return code, symbol, true
	}
	if p := e.c.liveUnitStringFixtures; p != nil && p.holders[v] {
		public := name(v.Name())
		leaf := "_rg_unit_string_fixture_" + public
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n",
			leaf, e.valueType(t, s), e.eval(s.Values[0], t)), leaf + " as " + public, true
	}
	if p := e.c.sealedNominal; p != nil && p.globals[v] != nil {
		leaf := "_g_sealed_nominal_" + name(v.Name())
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, ordinaryAnyRustType, e.eval(p.globals[v], t)), leaf + " as " + name(v.Name()), true
	}
	if lit := e.c.zeroFieldWordGlobals[v]; lit != nil {
		leaf := "_g_zero_word_global_" + name(v.Name())
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n",
			leaf, e.valueType(t, s), e.eval(lit, t)), leaf + " as " + name(v.Name()), true
	}
	if e.c.closedCommandBool(v) {
		decl, symbol := e.closedCommandBoolDecl(v)
		return decl, symbol, true
	}
	if q := e.c.checkedEagerRegistryStartup(); q != nil && q.registries[v] != nil {
		decl, symbol := e.emitEagerLiteralSlot(q.registries[v])
		return decl, symbol, true
	}
	if e.c.closedInitGlobal(v) {
		leaf := "_rg_init_global_" + name(v.Name())
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: std::cell::RefCell<%s> = std::cell::RefCell::new(%s); }\n",
			leaf, e.valueType(t, s), e.zero(t, s)), leaf + " as " + name(v.Name()), true
	}
	if out, leaf, ok := e.wallFixtureDeclaration(v, s); ok {
		return out, leaf, true
	}
	if q := e.c.projectedPointerTables[v]; q != nil {
		return e.projectedPointerTableDecl(v, q)
	}
	if e.c.staticUnsignedTestTables[v] {
		e.c.usesAnonScalarTestTable = true
		leaf := "_g_uword_test_table_" + name(v.Name())
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.eval(s.Values[0], t)), leaf + " as " + name(v.Name()), true
	}
	if out, leaf, ok := e.unusedZeroTestBytes(v, s); ok {
		return out, leaf, true
	}
	if data, ok := e.c.dormantSamePackageRepeats[v]; ok {
		return e.emitExternalStringInit(v, data)
	}
	if data, ok := e.constantExternalRepeat(v, s); ok {
		return e.emitExternalStringInit(v, data)
	}
	if data, ok := e.p.externalStringInits[v]; ok {
		return e.emitExternalStringInit(v, data)
	}
	if plan := e.p.externalTables[v]; plan != nil {
		return e.externalTableDecl(v, plan)
	}
	if e.c.testRuneTables[v] {
		n := name(id.Name)
		leaf, reexport := n, n
		if e.c.runeCtorTables[v] {
			leaf = "_g_rune_ctor_table_" + n
			reexport = leaf + " as " + n
		}
		if e.c.testErrorRows[testErrorTableType(t)] {
			leaf = "_g_test_error_table_" + n
			reexport = leaf + " as " + n
		}
		if byteTestTableType(t) != nil {
			leaf = "_g_test_byte_table_" + n
			reexport = leaf + " as " + n
		}
		if floatScalarTestTable(t) != nil {
			// Go locals may shadow a package variable. Rust cannot shadow a
			// static in the same leaf; typed table reads use the re-export.
			leaf = "_g_test_float_table_" + n
			reexport = leaf + " as " + n
		}
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.eval(s.Values[0], t)), reexport, true
	}
	if code, ok := e.staticIntTableDecl(s, v); ok {
		return code, name(v.Name()), true
	}
	if projected := e.c.projectedTestBytes[v]; projected != nil {
		return e.projectedTestBytesDecl(v, projected), name(v.Name()), true
	}
	if e.constantPrivateBytes(v, s) {
		e.c.usesPrivateConstBytes = true
		n := name(id.Name)
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", n, e.valueType(t, s), e.eval(s.Values[0], t)), n, true
	}
	if e.c.fixedRecordTables[v] {
		n := name(id.Name)
		// Rust does not allow a local to shadow a same-leaf static.
		// Preserve the Go name at the package re-export, which all
		// typed global reads already use; keep the leaf name reserved.
		symbol := "_g_fixed_record_" + n
		return fmt.Sprintf("std::thread_local! { pub static %s: %s = %s; }\n", symbol, e.valueType(t, s), e.eval(s.Values[0], t)), symbol + " as " + n, false
	}
	if e.flatGlobalRecord(v) {
		if lit, ok := e.flatGlobalRecordLiteral(v, s); ok {
			leaf, reexport := e.wordGlobalLeafSymbol(v)
			return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.eval(lit, t)), reexport, true
		}
	}
	if e.test && !ast.IsExported(v.Name()) && e.plainNamedValueRecord(t) {
		if e.unusedZeroExampleRecord(v, s) {
			e.c.usesValueRecordPaths = true
			leaf, reexport := e.wordGlobalLeafSymbol(v)
			return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.zero(t, s)), reexport, true
		}
		if !e.testRecordInitializer(v, s) {
			e.reject(s, "test value record initializer requires a total, side-effect-free construction")
		}
		e.c.usesValueRecordPaths = true
		leaf, reexport := e.wordGlobalLeafSymbol(v)
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.eval(s.Values[0], t)), reexport, true
	}
	if e.flatGlobalRecord(v) {
		e.reject(s, "global record requires a flat literal with constant fields")
	}
	if e.nominalMap(t) != nil {
		e.reject(s, "named package-global maps are not lowered")
	}
	if decl, symbol, ok := e.closedLiteralStringDecl(v, s); ok {
		return decl, symbol, true
	}
	if m, ok := t.(*types.Map); ok {
		if e.privateStaticRecordMap(v, m) {
			decl, name := e.staticRecordMapDecl(s, v, m)
			return decl, name, true
		}
		if _, nested := m.Elem().(*types.Map); nested {
			e.reject(s, "global map values must be scalars")
		}
		if goFloat32(m.Key()) || goFloat32(m.Elem()) {
			e.reject(s, "binary32 global maps are not lowered")
		}
		if goFloat64(m.Key()) {
			e.reject(s, "binary64 map keys are not lowered")
		}
		if len(s.Values) != 1 {
			e.reject(s, "global maps require constant flat literals")
		}
		l, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
		if !ok {
			e.reject(s, "global maps require constant flat literals")
		}
		typ := fmt.Sprintf("Vec<(%s, %s)>", e.basic(m.Key(), s), e.basic(m.Elem(), s))
		var pairs []string
		for _, a := range l.Elts {
			pair, ok := a.(*ast.KeyValueExpr)
			if !ok || e.p.Info.Types[pair.Key].Value == nil || e.p.Info.Types[pair.Value].Value == nil {
				e.reject(a, "nonconstant global map element")
			}
			pairs = append(pairs, "("+e.eval(pair.Key, m.Key())+", "+e.eval(pair.Value, m.Elem())+"),")
		}
		value := "vec!["
		for _, pair := range pairs {
			value += pair
		}
		value += "]"
		// Go permits a local to shadow this package map. Keep the
		// typed package-facing name at the re-export, not in the leaf.
		leaf, reexport := e.wordGlobalLeafSymbol(v)
		return fmt.Sprintf("std::thread_local! { pub static %s: %s = %s; }\n", leaf, typ, value), reexport, false
	}
	if e.privateRecordTable(t, s) {
		row := t.(*types.Slice).Elem()
		// Populated public data uses the existing read-only table ABI
		// only for an ordinary exported, flat value record.
		public := ast.IsExported(id.Name)
		if public && !e.publicFlatRecordTable(t.(*types.Slice)) {
			e.reject(s, "public record table requires an exported flat non-generic row type")
		}
		if len(s.Values) != 1 {
			e.reject(s, "record table requires a constant record-slice literal")
		}
		lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
		if !ok {
			e.reject(s, "record table requires a constant record-slice literal")
		}
		for _, a := range lit.Elts {
			if !e.literalRecordRow(a) && !e.staticRecordRowReference(a, row) {
				e.reject(a, "record table rows must be unindexed records with constant fields or an exact private constant-record binding")
			}
		}
		leaf, reexport := e.wordGlobalLeafSymbol(v)
		if e.anonymousTestScalarTable(t) {
			e.c.usesAnonScalarTestTable = true
			leaf = "_g_anon_test_table_" + name(v.Name())
			reexport = leaf + " as " + name(v.Name())
		}
		if public {
			e.c.usesStaticRecordCollection = true
			if !fixedRecordTableFitsStack(types.NewArray(row, int64(len(lit.Elts)))) {
				e.reject(lit, "public record table exceeds the 64 KiB native value storage bound")
			}
			leaf = "_g_exported_record_table_" + name(id.Name)
			if e.c.closedRecordFieldTables[v] {
				// The certified last-row offset must not depend on a publicly
				// exposed handle's future writes outside the checked Go graph.
				return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n",
					leaf, e.valueType(t, s), e.eval(lit, t)), leaf + " as " + name(id.Name), true
			}
			return fmt.Sprintf("std::thread_local! { pub static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.eval(lit, t)), leaf + " as " + name(id.Name), false
		}
		return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", leaf, e.valueType(t, s), e.eval(lit, t)), reexport, true
	}
	typ := e.valueType(t, s)
	table := globalTableType(t)
	if _, ok := t.(*types.Array); ok {
		table = true
	}
	if !table && !goError(t) {
		e.basic(t, s)
	}
	value := e.zero(t, s)
	if len(s.Values) > 0 {
		x := s.Values[0]
		if table {
			l, ok := ast.Unparen(x).(*ast.CompositeLit)
			if !ok {
				e.reject(x, "global tables require constant flat literals")
			}
			for _, a := range l.Elts {
				if pair, ok := a.(*ast.KeyValueExpr); ok {
					if e.p.Info.Types[pair.Key].Value == nil || e.p.Info.Types[pair.Value].Value == nil {
						e.reject(a, "nonconstant global table element")
					}
				} else if e.p.Info.Types[a].Value == nil {
					e.reject(a, "nonconstant global table element")
				}
			}
		} else if goError(t) {
			if !e.nilLiteral(x) {
				call, ok := ast.Unparen(x).(*ast.CallExpr)
				if !ok || len(call.Args) != 1 || e.p.Info.Types[call.Args[0]].Value == nil {
					e.reject(x, "global error requires errors.New with a constant string")
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					e.reject(x, "global error requires errors.New with a constant string")
				}
				f, ok := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
				if !ok || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] != nil {
					e.reject(x, "global error requires standard errors.New or literal fmt.Errorf")
				}
				switch f.Pkg().Path() + "." + f.Name() {
				case "errors.New":
				case "fmt.Errorf":
					format := constant.StringVal(e.p.Info.Types[call.Args[0]].Value)
					// A literal with no formatting arguments has no
					// hidden field reads, method calls or wraps. Keep
					// dynamic placeholder errors out of this static subset.
					for i := 0; i < len(format); i++ {
						if format[i] == '%' {
							if i+1 == len(format) || format[i+1] != '%' {
								e.reject(x, "global fmt.Errorf requires literal text or escaped percent signs")
							}
							i++
						}
					}
				default:
					e.reject(x, "global error requires standard errors.New or literal fmt.Errorf")
				}
			}
		} else if e.p.Info.Types[x].Value == nil {
			e.reject(x, "nonconstant global scalar")
		}
		value = e.eval(x, t)
	}
	leaf, reexport := e.wordGlobalLeafSymbol(v)
	if grouped {
		public := name(id.Name)
		e.c.usesGroupedZeroGlobals = true
		// Go locals may shadow a package variable. Rust rejects shadowing
		// a leaf's static, so put only its re-export at the ordinary name.
		leaf = "_g_grouped_global_" + public
		reexport = leaf + " as " + public
	}
	return fmt.Sprintf("std::thread_local! { pub static %s: %s = %s; }\n", leaf, typ, value), reexport, false
}

func containsErrorField(t types.Type) bool {
	if t == nil {
		return false
	}
	switch v := t.Underlying().(type) {
	case *types.Struct:
		for i := 0; i < v.NumFields(); i++ {
			p := v.Field(i).Type()
			if goError(p) || containsErrorField(p) {
				return true
			}
		}
	case *types.Array:
		return containsErrorField(v.Elem())
	}
	return false
}

// A blank interface witness constrains a method set at compile time. Do not
// elide arbitrary initializers just because their destination is blank:
// calls, even ones returning nil, can have observable effects.
func (e Emitter) flagValueWitness(s *ast.ValueSpec) bool {
	if len(s.Names) != 1 || s.Names[0].Name != "_" || s.Type == nil || len(s.Values) != 1 {
		return false
	}
	named, ok := e.p.Info.TypeOf(s.Type).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "flag" ||
		named.Obj().Name() != "Value" || e.c.pkgs["flag"] != nil {
		return false
	}
	iface, ok := named.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	call, ok := ast.Unparen(s.Values[0]).(*ast.CallExpr)
	if !ok || !e.p.Info.Types[call.Fun].IsType() || len(call.Args) != 1 || !e.nilLiteral(call.Args[0]) {
		return false
	}
	t := e.p.Info.TypeOf(call)
	return e.ptrElem(t) != nil && types.Implements(t, iface)
}
