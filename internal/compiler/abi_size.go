package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
)

type abiSizePlan struct {
	direct bool
	align  bool
	skip    map[ast.Stmt]bool
	casts   map[*ast.CallExpr]*types.TypeParam
	imports map[*ast.Ident]bool
}

// A type-only witness may be used only as the unevaluated operand of a
// checked uint64(unsafe.Sizeof(witness)). The witness has no Rust value.
func (c *Compiler) planABISize(p *Package, f *ast.FuncDecl, sig *types.Signature) *abiSizePlan {
	if c.officialRundir {
		if p := officialDirectABILayout(p, f, sig); p != nil {
			return p
		}
	}
	type witness struct {
		stmt  ast.Stmt
		param *types.TypeParam
	}
	w := map[*types.Var]witness{}
	for _, stmt := range f.Body.List {
		ds, ok := stmt.(*ast.DeclStmt)
		if !ok {
			continue
		}
		d, ok := ds.Decl.(*ast.GenDecl)
		if !ok || d.Tok != token.VAR || len(d.Specs) != 1 {
			continue
		}
		v, ok := d.Specs[0].(*ast.ValueSpec)
		if !ok || len(v.Names) != 1 || len(v.Values) != 0 {
			continue
		}
		o, ok := p.Info.Defs[v.Names[0]].(*types.Var)
		if !ok || o.Name() == "_" {
			continue
		}
		t, ok := o.Type().(*types.TypeParam)
		if !ok || t.Index() >= sig.TypeParams().Len() || t != sig.TypeParams().At(t.Index()) {
			continue
		}
		w[o] = witness{stmt, t}
	}
	if len(w) == 0 {
		return nil
	}
	a := &abiSizePlan{skip: map[ast.Stmt]bool{}, casts: map[*ast.CallExpr]*types.TypeParam{}, imports: map[*ast.Ident]bool{}}
	used := map[*ast.Ident]bool{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		cast, ok := n.(*ast.CallExpr)
		if !ok || len(cast.Args) != 1 || !p.Info.Types[cast.Fun].IsType() || !types.Identical(p.Info.TypeOf(cast), types.Typ[types.Uint64]) {
			return true
		}
		inner, ok := ast.Unparen(cast.Args[0]).(*ast.CallExpr)
		if !ok || len(inner.Args) != 1 {
			return true
		}
		sel, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr)
		if !ok || p.Info.Uses[sel.Sel] != types.Unsafe.Scope().Lookup("Sizeof") {
			return true
		}
		imp, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok {
			return true
		}
		id, ok := ast.Unparen(inner.Args[0]).(*ast.Ident)
		if !ok {
			return true
		}
		o, _ := p.Info.Uses[id].(*types.Var)
		v, ok := w[o]
		if !ok {
			return true
		}
		a.skip[v.stmt] = true
		a.casts[cast] = v.param
		a.imports[imp] = true
		used[id] = true
		return false
	})
	if len(a.casts) == 0 {
		return nil
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if o, ok := p.Info.Uses[id].(*types.Var); ok && a.skip[w[o].stmt] && !used[id] {
				c.bad(id.Pos(), "unsupported", "Go ABI layout witness is only usable by the unevaluated Sizeof operand")
			}
		}
		return true
	})
	return a
}

// Official testdir admits a direct builtin uintptr result with exactly one
// unevaluated operand. It creates neither a Rust value nor a pointer.
func officialDirectABILayout(p *Package, f *ast.FuncDecl, sig *types.Signature) *abiSizePlan {
	if sig.TypeParams().Len() != 1 || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Uintptr]) ||
		f.Body == nil || len(f.Body.List) != 2 {
		return nil
	}
	ds, ok := f.Body.List[0].(*ast.DeclStmt)
	if !ok {
		return nil
	}
	decl, ok := ds.Decl.(*ast.GenDecl)
	if !ok || decl.Tok != token.VAR || len(decl.Specs) != 1 {
		return nil
	}
	v, ok := decl.Specs[0].(*ast.ValueSpec)
	if !ok || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	obj, ok := p.Info.Defs[v.Names[0]].(*types.Var)
	t := sig.TypeParams().At(0)
	if !ok || obj.Name() == "_" || !types.Identical(obj.Type(), t) {
		return nil
	}
	ret, ok := f.Body.List[1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	builtin := p.Info.Uses[sel.Sel]
	align := builtin == types.Unsafe.Scope().Lookup("Alignof")
	if !align && builtin != types.Unsafe.Scope().Lookup("Sizeof") {
		return nil
	}
	pkg, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	name, ok := p.Info.Uses[pkg].(*types.PkgName)
	id, argOK := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok || name.Imported() != types.Unsafe || !argOK || p.Info.Uses[id] != obj {
		return nil
	}
	return &abiSizePlan{direct: true, align: align,
		skip: map[ast.Stmt]bool{ds: true}, casts: map[*ast.CallExpr]*types.TypeParam{call: t},
		imports: map[*ast.Ident]bool{pkg: true}}
}

func (a *abiSizePlan) value(t types.Type) int64 {
	sizes := types.SizesFor("gc", "amd64")
	if a.align {
		return sizes.Alignof(t)
	}
	return sizes.Sizeof(t)
}

func (c *Compiler) allowCertifiedUnsafe(p *Package, f *ast.File) bool {
	allow := map[*ast.Ident]bool{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			if g := c.genericDecls[fn]; g != nil && g.layout != nil {
				for id := range g.layout.imports {
					allow[id] = true
				}
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if _, pkg := borrowedByteString(p, call); pkg != nil {
				allow[pkg] = true
			}
		}
		return true
	})
	if len(allow) == 0 {
		return false
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if o, ok := p.Info.Uses[id].(*types.PkgName); ok && o.Imported() == types.Unsafe && !allow[id] {
				c.bad(id.Pos(), "unsupported", "unsafe is only admitted for certified Go ABI Sizeof operands or checked immutable byte-string copies")
			}
		}
		return true
	})
	return true
}

// Named nongeneric package types retain nominal identity. References here
// are static Go type shapes, not admitted Rust runtime layouts.
func abiSizeKey(t types.Type) (string, bool) {
	switch x := types.Unalias(t).(type) {
	case *types.Basic:
		if x.Info()&types.IsUntyped == 0 && x.Kind() != types.Invalid {
			return types.Typ[x.Kind()].Name(), true
		}
	case *types.Named:
		o := x.Obj()
		if x.TypeParams().Len() == 0 && o.Pkg() != nil && o.Parent() == o.Pkg().Scope() {
			return o.Pkg().Path() + "." + o.Name(), true
		}
	case *types.Array:
		e, ok := abiSizeKey(x.Elem())
		return fmt.Sprintf("[%d]%s", x.Len(), e), ok
	case *types.Slice:
		e, ok := abiSizeKey(x.Elem())
		return "[]" + e, ok
	case *types.Pointer:
		e, ok := abiSizeKey(x.Elem())
		return "*" + e, ok
	case *types.Struct:
		if x.NumFields() == 0 {
			return "struct{}", true
		}
	}
	return "", false
}

func abiScalarCall(p *Package, call *ast.CallExpr) *ast.Ident {
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return nil
	}
	fn, ok := p.Info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() != p.Type {
		return nil
	}
	s := fn.Type().(*types.Signature)
	if s.TypeParams().Len() != 0 || s.Recv() != nil || s.Variadic() || s.Results().Len() > 1 || len(call.Args) != s.Params().Len() {
		return nil
	}
	for i := 0; i < s.Params().Len(); i++ {
		if !genericScalar(s.Params().At(i).Type()) {
			return nil
		}
	}
	if s.Results().Len() == 0 || genericScalar(s.Results().At(0).Type()) {
		return id
	}
	return nil
}

func (c *Compiler) emitABISizeReceipt() {
	type decl struct {
		Go         string         `json:"go"`
		Package    string         `json:"package"`
		Function   string         `json:"function"`
		GoExported bool           `json:"go_exported"`
		Instances  []*genericSpec `json:"instances"`
	}
	rows := []decl{}
	for _, k := range c.keys() {
		for _, f := range c.pkgs[k].Files {
			for _, raw := range f.Decls {
				fn, ok := raw.(*ast.FuncDecl)
				if !ok {
					continue
				}
				g := c.genericDecls[fn]
				if g == nil || g.layout == nil {
					continue
				}
				rel, _ := filepath.Rel(c.root, c.fs.File(f.Pos()).Name())
				rows = append(rows, decl{filepath.ToSlash(rel), k, fn.Name.Name, ast.IsExported(fn.Name.Name), sortedSpecs(g)})
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	data, err := json.MarshalIndent(struct {
		Schema                 string `json:"schema"`
		Layout                 string `json:"layout"`
		Scope                  string `json:"scope"`
		RustExternalGenericABI bool   `json:"rust_external_generic_abi"`
		Declarations           []decl `json:"declarations"`
	}{"go2rust-abi-size/v1", "Go gc/amd64", "closed retained Go call sites in the declaration's selected package", false, rows}, "", "  ")
	if err != nil {
		fail("abi-size-manifest", err.Error())
	}
	c.files["go2rust-abi-size.json"] = append(data, '\n')
}
