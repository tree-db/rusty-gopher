package compiler

import (
	"go/ast"
	"go/types"
)

// A non-generic alias to an already admitted flat nominal record names the
// same value and method set. Use the canonical record for its representation;
// emitting a second Rust struct would make otherwise equal Go types diverge.
func (e Emitter) plainRecordAlias(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	if _, isAlias := t.(*types.Alias); !isAlias {
		return nil
	}
	return e.plainAliasTarget(t)
}

// The compatibility debug mode that erases alias provenance would bypass
// typed gates even though the source's Go type identity is unchanged. For
// graphs with alias declarations, verify the actual go/types representation
// before any package is checked. Leave the caller's environment and graphs
// that contain no declaration aliases alone.
func (c *Compiler) requireMaterializedAliases() {
	if _, ok := types.Universe.Lookup("any").Type().(*types.Alias); ok {
		return
	}
	for _, key := range c.keys() {
		for _, f := range c.pkgs[key].Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if a, ok := n.(*ast.TypeSpec); ok && a.Assign.IsValid() && a.Name.Name != "_" {
					c.bad(a.Pos(), "go-alias-profile", "Go type aliases require materialization; unset GODEBUG=gotypesalias=0 or set gotypesalias=1")
				}
				return true
			})
		}
	}
}

func (e Emitter) plainAliasTarget(t types.Type) *types.Named {
	for a, ok := t.(*types.Alias); ok; a, ok = t.(*types.Alias) {
		if a.TypeParams().Len() != 0 || a.TypeArgs().Len() != 0 {
			return nil
		}
		t = a.Rhs()
	}
	n, ok := t.(*types.Named)
	if !ok || n.TypeParams().Len() != 0 || !e.c.checkPlainRecord(n, false) {
		return nil
	}
	return n
}

// Direct aliases of selected fixed-width builtin integer types have exactly
// their target's identity. Do not unwrap alias chains, named or generic types.
func (e Emitter) directFixedIntegerAlias(t types.Type) *types.Basic {
	a, ok := t.(*types.Alias)
	if !ok || a.TypeParams().Len() != 0 || a.TypeArgs().Len() != 0 {
		return nil
	}
	pkg := a.Obj().Pkg()
	if pkg == nil || a.Obj().Parent() != pkg.Scope() {
		return nil
	}
	selected := e.c.pkgs[pkg.Path()]
	if selected == nil || selected.Type != pkg {
		return nil
	}
	b, ok := a.Rhs().(*types.Basic)
	if !ok {
		return nil
	}
	switch b.Kind() {
	case types.Int8, types.Int16, types.Int32, types.Int64, types.Uint8, types.Uint16, types.Uint32, types.Uint64:
		return b
	}
	return nil
}

func (e Emitter) plainRecordAliasDecl(a *ast.TypeSpec) string {
	if decl := e.externalFixedAliasDecl(a); decl != "" {
		return decl
	}
	decl, ok := e.p.Info.Defs[a.Name].Type().(*types.Alias)
	if !ok {
		e.reject(a, "Go type checker did not materialize the declared alias")
	}
	if b := e.directFixedIntegerAlias(decl); b != nil {
		return "#[allow(non_camel_case_types)]\npub type " + name(a.Name.Name) + " = " + e.basic(b, a) + ";\n"
	}
	target := e.plainAliasTarget(decl)
	if target == nil {
		e.reject(a, "type alias requires an already selected plain, non-generic named record")
	}
	obj := target.Obj()
	return "#[allow(non_camel_case_types)]\npub type " + name(a.Name.Name) + " = " + e.object(obj, obj.Name()) + ";\n"
}

// Preflight all selected emitted files before lowering any helper. An alias
// can first be declared later than an existing function whose operand order
// needs proof in a graph that was previously never admitted.
func (c *Compiler) collectPlainAliasOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				gen, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, x := range gen.Specs {
					a, ok := x.(*ast.TypeSpec)
					if ok && a.Assign.IsValid() && a.TypeParams == nil && a.Name.Name != "_" &&
						(e.plainAliasTarget(p.Info.Defs[a.Name].Type()) != nil || e.directFixedIntegerAlias(p.Info.Defs[a.Name].Type()) != nil) {
						c.plainAliasOrder = true
						return
					}
				}
			}
		}
	}
}

func (e Emitter) plainAliasConversion(call *ast.CallExpr, dst, src types.Type) bool {
	var obj types.Object
	switch n := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		obj = e.p.Info.ObjectOf(n)
	case *ast.SelectorExpr:
		obj = e.p.Info.ObjectOf(n.Sel)
	}
	name, ok := obj.(*types.TypeName)
	// With a preexisting named conversion, leave the old gate unchanged.
	return ok && name.IsAlias() && types.Identical(dst, src) && e.plainAliasTarget(dst) != nil
}
