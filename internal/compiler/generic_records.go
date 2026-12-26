package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

type recordTemplate struct {
	pkg       *Package
	node      *ast.TypeSpec
	origin    *types.Named
	instances map[string]*recordInstance
}
type recordInstance struct {
	Package  string   `json:"package"`
	Type     string   `json:"type"`
	TypeArgs []string `json:"go_type_args"`
	Symbol   string   `json:"rust_symbol"`
	TestOnly bool     `json:"test_only,omitempty"`
	record   *types.Struct
}

func (c *Compiler) checkPlainRecord(t types.Type, formals bool) bool {
	if genericScalar(t) {
		return true
	}
	if _, ok := t.(*types.TypeParam); ok {
		return formals
	}
	n, ok := t.(*types.Named)
	if !ok || n.TypeParams().Len() != 0 || n.Obj().Pkg() == nil || n.Obj().Parent() != n.Obj().Pkg().Scope() || c.pkgs[n.Obj().Pkg().Path()] == nil {
		return false
	}
	r, ok := n.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" || !c.plainRecordField(f.Type()) {
			return false
		}
	}
	return true
}

// uintptr is numeric storage at the checked amd64 width, not a
// translated pointer. Reuse the preflight that covers operand ordering.
func (c *Compiler) plainRecordField(t types.Type) bool {
	return genericScalar(t) || c.numericUintptrOrder && types.Identical(t, types.Typ[types.Uintptr])
}

func (c *Compiler) numericWordRecord(t types.Type) bool {
	if !c.numericUintptrOrder || t == nil || !c.checkPlainRecord(t, false) {
		return false
	}
	r, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < r.NumFields(); i++ {
		if types.Identical(r.Field(i).Type(), types.Typ[types.Uintptr]) {
			return true
		}
	}
	return false
}

func recordConcreteKey(n *types.Named) string {
	a := make([]string, n.TypeArgs().Len())
	for i := range a {
		t := n.TypeArgs().At(i)
		if b, ok := t.(*types.Basic); ok {
			a[i] = types.Typ[b.Kind()].Name()
		} else {
			a[i] = types.TypeString(t, func(p *types.Package) string { return p.Path() })
		}
	}
	b, _ := json.Marshal(a)
	return string(b)
}

func (c *Compiler) collectRecords() {
	c.recordByOrigin = map[*types.Named]*recordTemplate{}
	c.recordByNode = map[*ast.TypeSpec]*recordTemplate{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range g.Specs {
					t, ok := spec.(*ast.TypeSpec)
					if !ok || t.TypeParams == nil || t.Name.Name == "_" {
						continue
					}
					if q := c.closedSharedValueUnit; q != nil && q.decl == t {
						continue
					}
					if c.closedBinaryNamed != nil && c.closedBinaryNamed.decls[t] != nil {
						continue
					}
					if c.recursiveIntExample.ownsRecord(p, t) || c.preparedScalarSliceOwner.ownsRecord(p, t) {
						continue // these exact declarations have a prepared native representation
					}
					if q := c.markerExample; q != nil && q.owner == p && q.record == t {
						continue
					}
					if c.mutableRecordNodes[t] != nil || c.linkedIntList != nil && c.linkedIntList.decls[t] {
						continue
					}
					n, ok := p.Info.Defs[t.Name].Type().(*types.Named)
					if !ok || t.Assign.IsValid() {
						c.bad(t.Pos(), "unsupported", "generic record must be a private named type, not an alias")
					}
					wordMethod := c.zeroFieldWordOwner(n)
					if ast.IsExported(t.Name.Name) && wordMethod == nil && !c.closedScalarBox(n) && (c.sealedNominal == nil || !c.sealedNominal.origins[n]) {
						c.bad(t.Pos(), "unsupported", "generic record must be a private named type, not an alias")
					}
					r, ok := n.Underlying().(*types.Struct)
					if !ok || n.NumMethods() != 0 && wordMethod == nil {
						c.bad(t.Pos(), "unsupported", "generic type must be a method-free struct")
					}
					for i := 0; i < r.NumFields(); i++ {
						f := r.Field(i)
						if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" || !c.checkPlainRecord(f.Type(), true) {
							c.bad(t.Pos(), "unsupported", "generic record fields must be plain scalars, type parameters, or flat named records")
						}
					}
					reg := &recordTemplate{p, t, n, map[string]*recordInstance{}}
					c.recordByNode[t] = reg
					c.recordByOrigin[n] = reg
				}
			}
		}
	}
	if len(c.recordByOrigin) == 0 {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			test := strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") || c.testOnly[k]
			seen := map[types.Type]bool{}
			var visit func(types.Type, ast.Node)
			visit = func(t types.Type, pos ast.Node) {
				if t == nil || seen[t] {
					return
				}
				seen[t] = true
				switch t := t.(type) {
				case *types.Named:
					if template := c.recordByOrigin[t.Origin()]; template != nil && t.TypeArgs().Len() > 0 {
						cl := c.sealedNominal.class(t)
						if p := c.sealedNominal; p != nil && p.origins[t.Origin()] && cl == nil {
							c.bad(pos.Pos(), "unsupported", "unregistered specialization of a sealed nominal record")
						}
						for i := 0; i < t.TypeArgs().Len(); i++ {
							if plan := c.zeroFieldWordOwner(t.Origin()); plan != nil && !c.zeroFieldWordOwnerType(t.Origin(), t.TypeArgs().At(i)) {
								c.bad(pos.Pos(), "unsupported", "zero-field generic method requires an exact representable builtin integer")
							}
							if c.closedScalarBox(t.Origin()) && !genericScalar(t.TypeArgs().At(i)) {
								c.bad(pos.Pos(), "unsupported", "closed exported generic record requires an exact scalar type argument")
							}
							arg := t.TypeArgs().At(i)
							if cl != nil {
								arg = types.Unalias(arg)
							}
							if !c.checkPlainRecord(arg, false) {
								c.bad(pos.Pos(), "unsupported", "generic record type arguments require concrete exact scalars or flat named records")
							}
						}
						key := c.sealedRecordKey(t)
						instance := template.instances[key]
						if instance == nil {
							var args []string
							if err := json.Unmarshal([]byte(key), &args); err != nil {
								fail("generic-record", err.Error())
							}
							tag, _ := json.Marshal([]any{template.pkg.ImportPath, template.node.Name.Name, args})
							instance = &recordInstance{template.pkg.ImportPath, template.node.Name.Name, args, fmt.Sprintf("_g_rec_%x", sha256.Sum256(tag)), test, t.Underlying().(*types.Struct)}
							template.instances[key] = instance
						}
						if !test {
							instance.TestOnly = false
						}
						return
					}
				case *types.Slice:
					visit(t.Elem(), pos)
				case *types.Array:
					visit(t.Elem(), pos)
				case *types.Pointer:
					visit(t.Elem(), pos)
				case *types.Map:
					visit(t.Key(), pos)
					visit(t.Elem(), pos)
				case *types.Tuple:
					for i := 0; i < t.Len(); i++ {
						visit(t.At(i).Type(), pos)
					}
				case *types.Signature:
					visit(t.Params(), pos)
					visit(t.Results(), pos)
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.TypeSpec:
					if n.TypeParams != nil {
						return false
					}
				case *ast.FuncDecl:
					if fn, ok := p.Info.Defs[n.Name].(*types.Func); ok && c.zeroFieldWordMethods[fn.Origin()] != nil {
						return false
					}
					if n.Type.TypeParams != nil {
						if gd := c.genericDecls[n]; gd != nil && gd.layout == nil {
							for _, spec := range sortedSpecs(gd) {
								visit(spec.signature, n)
								em := Emitter{c: c, p: p, genericActual: spec.actual}
								ast.Inspect(n.Body, func(node ast.Node) bool {
									if x, ok := node.(ast.Expr); ok {
										visit(em.actualType(p.Info.TypeOf(x)), x)
									}
									return true
								})
							}
						}
						return false
					}
				case ast.Expr:
					visit(p.Info.TypeOf(n), n)
				}
				return true
			})
		}
	}
}
func (e Emitter) concreteRecord(t types.Type, n ast.Node) *recordInstance {
	if a, ok := t.(*types.Alias); ok && a.TypeParams().Len() == 0 && a.TypeArgs().Len() == 0 {
		if target := e.c.closedBoxTarget(a); target != nil {
			t = target
		}
	}
	v, ok := t.(*types.Named)
	if !ok || v.TypeArgs().Len() == 0 {
		return nil
	}
	reg := e.c.recordByOrigin[v.Origin()]
	if reg == nil {
		return nil
	}
	spec := reg.instances[e.c.sealedRecordKey(v)]
	if spec == nil {
		e.reject(n, "generic record instance is not in the retained typed graph")
	}
	return spec
}
func sortedRecordSpecs(d *recordTemplate) []*recordInstance {
	keys := make([]string, 0, len(d.instances))
	for k := range d.instances {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*recordInstance, 0, len(keys))
	for _, k := range keys {
		out = append(out, d.instances[k])
	}
	return out
}
func (e Emitter) genericRecordDecl(spec *recordInstance, n ast.Node) string {
	e.emissionTestOnly = e.emissionTestOnly || spec.TestOnly
	var b strings.Builder
	traits := "Clone, Debug, Default, PartialEq"
	if !hasFloatField(spec.record) {
		traits += ", Eq"
	}
	fmt.Fprintf(&b, "#[allow(non_camel_case_types)]\n#[derive(%s)]\npub(crate) struct %s {\n", traits, spec.Symbol)
	for i := 0; i < spec.record.NumFields(); i++ {
		f := spec.record.Field(i)
		fmt.Fprintf(&b, "pub %s: %s,\n", name(f.Name()), e.valueType(f.Type(), n))
	}
	b.WriteString("}\n")
	return b.String()
}
func recordContainsString(t types.Type) bool {
	switch r := t.Underlying().(type) {
	case *types.Slice:
		// Slice headers contain pointers just like strings, including nil slices.
		return true
	case *types.Struct:
		for i := 0; i < r.NumFields(); i++ {
			if recordContainsString(r.Field(i).Type()) {
				return true
			}
		}
		return false
	default:
		return goStr(t)
	}
}

func (e Emitter) recordTable(t types.Type, n ast.Node) bool {
	if x, ok := n.(ast.Expr); ok && e.c.testRuneTables[e.globalVar(x)] {
		return true
	}
	s, ok := t.(*types.Slice)
	if !ok {
		return false
	}
	return e.recordRow(s.Elem(), n)
}
func (e Emitter) recordRow(t types.Type, n ast.Node) bool {
	if e.anonymousTestScalarRow(t) || e.wallFixtureRow(t) {
		return true
	}
	if e.concreteRecord(t, n) != nil {
		return true
	}
	if _, ok := t.Underlying().(*types.Struct); !ok {
		return false
	}
	return e.c.checkPlainRecord(t, false)
}
func (e Emitter) literalRecordRow(x ast.Expr) bool {
	l, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || e.p.Info.TypeOf(l) == nil || !e.recordRow(e.p.Info.TypeOf(l), l) {
		return false
	}
	for _, elt := range l.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			elt = kv.Value
		}
		if e.p.Info.Types[elt].Value == nil && !e.literalRecordRow(elt) {
			return false
		}
	}
	return true
}

// A concrete private Go record may appear in signatures used by translated
// code, but it does not become part of a public Rust ABI.
func (c *Compiler) privateRecordType(t types.Type) bool {
	seen := map[types.Type]bool{}
	var has func(types.Type) bool
	has = func(t types.Type) bool {
		if t == nil || seen[t] {
			return false
		}
		seen[t] = true
		switch v := t.(type) {
		case *types.Alias:
			return c.closedBoxTarget(v) != nil
		case *types.Named:
			return c.recordByOrigin[v.Origin()] != nil || has(v.Underlying())
		case *types.Slice:
			return has(v.Elem())
		case *types.Array:
			return has(v.Elem())
		case *types.Pointer:
			return has(v.Elem())
		case *types.Map:
			return has(v.Key()) || has(v.Elem())
		case *types.Struct:
			for i := 0; i < v.NumFields(); i++ {
				if has(v.Field(i).Type()) {
					return true
				}
			}
		case *types.Tuple:
			for i := 0; i < v.Len(); i++ {
				if has(v.At(i).Type()) {
					return true
				}
			}
		}
		return false
	}
	return has(t)
}

func (c *Compiler) privateRecordSignature(sig *types.Signature) bool {
	return (sig.Recv() != nil && c.privateRecordType(sig.Recv().Type())) || c.privateRecordType(sig.Params()) || c.privateRecordType(sig.Results())
}
