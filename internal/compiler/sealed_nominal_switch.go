package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

// A complete testdir graph, not a general interface ABI. Every value of any
// is either a read-only zero-literal global or a parameter of a reachable
// direct call constructed from a zero literal. The only consumer is an
// unbound type switch. A rejected plan leaves existing lowerings untouched.
type sealedNominalPlan struct {
	classes  []sealedNominalClass
	origins  map[*types.Named]bool
	sites    map[*ast.CompositeLit]string
	globals  map[*types.Var]*ast.CompositeLit
	switches map[*ast.TypeSwitchStmt]*ordinaryAnySwitch
	panics   map[*ast.CallExpr]string
	packages map[*types.Package]bool
}

type sealedNominalClass struct {
	instance *types.Named
	key, tag string
}

func (p *sealedNominalPlan) class(t types.Type) *sealedNominalClass {
	if p == nil {
		return nil
	}
	for i := range p.classes {
		if types.Identical(p.classes[i].instance, t) {
			return &p.classes[i]
		}
	}
	return nil
}

// The argument is a selected package-level named, non-generic flat integer
// record. For this proved subset, its package path and name identify it
// injectively; remove Go aliases before forming the Rust specialization key.
func (p *sealedNominalPlan) intern(c *Compiler, t types.Type) *sealedNominalClass {
	if cl := p.class(t); cl != nil {
		return cl
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.TypeArgs().Len() != 1 || n.NumMethods() != 0 || n.Origin().TypeParams().Len() != 1 {
		return nil
	}
	local := func(n *types.Named) bool {
		obj := n.Obj()
		if obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
			return false
		}
		pkg := c.pkgs[obj.Pkg().Path()]
		return pkg != nil && pkg.Type == obj.Pkg()
	}
	origin := n.Origin()
	if !local(origin) {
		return nil
	}
	field, ok := origin.Underlying().(*types.Struct)
	tp := origin.TypeParams().At(0)
	if !ok || field.NumFields() != 1 || field.Tag(0) != "" || field.Field(0).Embedded() || field.Field(0).Name() == "_" ||
		!types.Identical(field.Field(0).Type(), tp) || !types.Identical(tp.Constraint(), types.Universe.Lookup("any").Type()) {
		return nil
	}
	arg, ok := types.Unalias(n.TypeArgs().At(0)).(*types.Named)
	if !ok || !local(arg) || arg.TypeParams().Len() != 0 || arg.NumMethods() != 0 {
		return nil
	}
	shape, ok := arg.Underlying().(*types.Struct)
	if !ok || shape.NumFields() != 1 || shape.Tag(0) != "" || shape.Field(0).Embedded() || shape.Field(0).Name() == "_" ||
		!types.Identical(shape.Field(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	qname := arg.Obj().Pkg().Path() + "." + arg.Obj().Name()
	key, _ := json.Marshal([]string{qname})
	id, _ := json.Marshal([]string{origin.Obj().Pkg().Path(), origin.Obj().Name(), qname})
	cl := sealedNominalClass{n, string(key), fmt.Sprintf("Record%x", sha256.Sum256(id))}
	p.classes = append(p.classes, cl)
	p.origins[origin] = true
	return &p.classes[len(p.classes)-1]
}

func (p *sealedNominalPlan) literal(c *Compiler, pkg *Package, x ast.Expr) *ast.CompositeLit {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 {
		return nil
	}
	cl := p.intern(c, pkg.Info.TypeOf(lit))
	if cl == nil {
		return nil
	}
	p.sites[lit] = cl.tag
	return lit
}

func sealedObject(info *types.Info, x ast.Expr) types.Object {
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		return info.ObjectOf(x)
	case *ast.SelectorExpr:
		if info.Selections[x] == nil {
			return info.ObjectOf(x.Sel)
		}
	}
	return nil
}

func (p *sealedNominalPlan) typeSwitch(c *Compiler, pkg *Package, fn *types.Func, s *ast.TypeSwitchStmt) bool {
	es, ok := s.Assign.(*ast.ExprStmt)
	if !ok || s.Init != nil {
		return false
	}
	a, ok := ast.Unparen(es.X).(*ast.TypeAssertExpr)
	if !ok || a.Type != nil {
		return false
	}
	v, ok := sealedObject(pkg.Info, a.X).(*types.Var)
	if !ok || !exactRecursiveEmptyInterface(v.Type()) {
		return false
	}
	params := fn.Type().(*types.Signature).Params()
	if p.globals[v] == nil && (params.Len() != 1 || params.At(0) != v) {
		return false
	}
	plan := &ordinaryAnySwitch{source: a.X}
	for _, raw := range s.Body.List {
		cc := raw.(*ast.CaseClause)
		arm := ordinaryAnyArm{clause: cc}
		for _, x := range cc.List {
			tv := pkg.Info.Types[x]
			if !tv.IsType() {
				return false
			}
			tag := recursiveAnyScalarTag(tv.Type)
			if tag == "" {
				cl := p.intern(c, tv.Type)
				if cl == nil {
					return false
				}
				tag = cl.tag
			}
			arm.patterns = append(arm.patterns, ordinaryAnyRustType+"::"+tag+"(_)")
		}
		// A direct builtin panic of a string constant is terminal in this
		// closed graph. No swallowed writes, condition folding or Go unwind.
		if len(cc.Body) > 1 {
			return false
		}
		if len(cc.Body) == 1 {
			st, ok := cc.Body[0].(*ast.ExprStmt)
			if !ok {
				return false
			}
			call, ok := ast.Unparen(st.X).(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 || sealedObject(pkg.Info, call.Fun) != types.Universe.Lookup("panic") {
				return false
			}
			tv := pkg.Info.Types[call.Args[0]]
			if tv.Value == nil || tv.Value.Kind() != constant.String || !types.Identical(types.Default(tv.Type), types.Typ[types.String]) {
				return false
			}
			p.panics[call] = constant.StringVal(tv.Value)
		}
		plan.arms = append(plan.arms, arm)
	}
	p.switches[s] = plan
	return true
}

func (c *Compiler) planSealedNominalSwitches() *sealedNominalPlan {
	if !c.officialRundir || len(c.pkgs) < 2 {
		return nil
	}
	p := &sealedNominalPlan{origins: map[*types.Named]bool{}, sites: map[*ast.CompositeLit]string{}, globals: map[*types.Var]*ast.CompositeLit{},
		switches: map[*ast.TypeSwitchStmt]*ordinaryAnySwitch{}, panics: map[*ast.CallExpr]string{}, packages: map[*types.Package]bool{}}
	type owner struct {
		pkg *Package
		d   *ast.FuncDecl
	}
	funcs := map[*types.Func]owner{}
	var entry *types.Func
	for _, k := range c.keys() {
		pkg := c.pkgs[k]
		for _, imp := range pkg.Type.Imports() {
			if q := c.pkgs[imp.Path()]; q == nil || q.Type != imp {
				return nil
			}
		}
		for _, f := range pkg.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.GenDecl:
					if d.Tok == token.IMPORT || d.Tok == token.TYPE {
						continue
					}
					if d.Tok != token.VAR {
						return nil
					}
					for _, raw := range d.Specs {
						s := raw.(*ast.ValueSpec)
						if len(s.Names) != 1 || len(s.Values) != 1 || s.Names[0].Name == "_" {
							return nil
						}
						v, ok := pkg.Info.Defs[s.Names[0]].(*types.Var)
						if !ok || !exactRecursiveEmptyInterface(v.Type()) {
							return nil
						}
						lit := p.literal(c, pkg, s.Values[0])
						if lit == nil {
							return nil
						}
						p.globals[v] = lit
						p.packages[pkg.Type] = true
					}
				case *ast.FuncDecl:
					fn, ok := pkg.Info.Defs[d.Name].(*types.Func)
					if !ok {
						return nil
					}
					sig := fn.Type().(*types.Signature)
					if d.Recv != nil || sig.TypeParams().Len() != 0 || d.Body == nil || sig.Results().Len() != 0 {
						return nil
					}
					if pkg.ImportPath == "main" && d.Name.Name == "main" && sig.Params().Len() == 0 {
						entry = fn
					} else if sig.Params().Len() != 1 || !exactRecursiveEmptyInterface(sig.Params().At(0).Type()) {
						return nil
					}
					funcs[fn] = owner{pkg, d}
				default:
					return nil
				}
			}
		}
	}
	if entry == nil || len(p.globals) == 0 {
		return nil
	}
	state := map[*types.Func]int{}
	var visit func(*types.Func) bool
	visit = func(fn *types.Func) bool {
		if state[fn] != 0 {
			return state[fn] == 2
		}
		o, found := funcs[fn]
		if !found {
			return false
		}
		state[fn] = 1
		p.packages[o.pkg.Type] = true
		for _, st := range o.d.Body.List {
			switch s := st.(type) {
			case *ast.TypeSwitchStmt:
				if !p.typeSwitch(c, o.pkg, fn, s) {
					return false
				}
			case *ast.ExprStmt:
				call, ok := ast.Unparen(s.X).(*ast.CallExpr)
				if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					return false
				}
				target, ok := sealedObject(o.pkg.Info, call.Fun).(*types.Func)
				if !ok || p.literal(c, o.pkg, call.Args[0]) == nil || !visit(target) {
					return false
				}
			default:
				return false
			}
		}
		state[fn] = 2
		return true
	}
	if !visit(entry) || len(state) != len(funcs) || len(p.switches) == 0 || len(p.classes) == 0 {
		return nil
	}
	sort.Slice(p.classes, func(i, j int) bool { return p.classes[i].tag < p.classes[j].tag })
	return p
}

func (c *Compiler) sealedRecordKey(n *types.Named) string {
	if cl := c.sealedNominal.class(n); cl != nil {
		return cl.key
	}
	return recordConcreteKey(n)
}

func (c *Compiler) ordinaryAnyRuntime() []byte {
	if c.sealedNominal == nil {
		if len(c.ordinaryAnyCollectionPackages) != 0 {
			c.usesSlice, c.usesMap = true, true
			dataVariants := "Array(crate::go_slice::Slice<ScalarAny>),\nObject(crate::go_map::Map<crate::go_string::Str, ScalarAny>),\nJsonNumber(JsonNumber),\n"
			if len(c.ordinaryAnyBinary32Payloads) != 0 {
				dataVariants += "Float32(f32),\n"
				c.usesFloat, c.usesFloat32, c.floatProduction = true, true, true
			}
			if len(c.ordinaryAnyBigIntPayloads) != 0 {
				dataVariants += "BigInt(crate::go_big_int::Handle),\n"
			}
			if c.usesOrdinaryIteratorErrors {
				dataVariants += "Error(crate::go_error::Value),\n"
			}
			if c.ordinaryOwnedPull != nil {
				dataVariants += "OwnedPull(crate::go_owned_pull::Pull),\n"
			}
			if c.ordinaryWordRecordWidths&(1<<2) != 0 {
				dataVariants += "WordPacket2([i64; 2]),\n"
			}
			if c.ordinaryWordRecordWidths&(1<<3) != 0 {
				dataVariants += "WordPacket3([i64; 3]),\n"
			}
			if c.usesOrdinaryVMCalls {
				dataVariants += "VMCall(VMCallPacket),\n"
			}
			out := append(scalarAnyRuntime(dataVariants), []byte(ordinaryJSONNumberRuntime)...)
			if c.usesOrdinaryVMCalls {
				out = append(out, []byte(ordinaryVMCallRuntime)...)
			}
			if len(c.ordinaryJSONInt64Calls) != 0 {
				out = append(out, []byte(ordinaryJSONInt64Runtime)...)
			}
			if len(c.ordinaryJSONFloat64Calls) != 0 {
				out = append(out, []byte(ordinaryJSONFloat64Runtime)...)
			}
			return out
		}
		return recursiveScalarAnyRuntime()
	}
	var extra strings.Builder
	for _, cl := range c.sealedNominal.classes {
		reg := c.recordByOrigin[cl.instance.Origin()]
		if reg == nil || reg.instances[cl.key] == nil {
			fail("sealed-record", "registered class has no concrete Rust representation")
		}
		rec := reg.instances[cl.key]
		fmt.Fprintf(&extra, "%s(crate::%s::%s),\n", cl.tag, packageName(rec.Package), rec.Symbol)
	}
	return scalarAnyRuntime(extra.String())
}
