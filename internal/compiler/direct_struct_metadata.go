package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
)

type directStructMetadataRead struct {
	value   string
	ok      bool
	withOK  bool
	qual    *ast.Ident
	typeUse *ast.Ident
}

type directStructMetadata struct {
	reads   map[ast.Expr]directStructMetadataRead
	decls   map[*ast.GenDecl]bool
	imports map[*ast.ImportSpec]bool
}

// These projections are metadata, not values, places or dynamic dispatch.
// The owner is an ordinary zero struct literal. The original call chain has
// no observable operand evaluation once the Field index is proved in range.
func directMetadataSelection(p *Package, x *ast.SelectorExpr, recv types.Type, kind types.SelectionKind) *types.Selection {
	s := p.Info.Selections[x]
	if s == nil || s.Kind() != kind || len(s.Index()) != 1 || !types.Identical(s.Recv(), recv) {
		return nil
	}
	return s
}

func directMetadataNamed(pkg *types.Package, key string) *types.Named {
	if obj, _ := pkg.Scope().Lookup(key).(*types.TypeName); obj != nil {
		n, _ := obj.Type().(*types.Named)
		return n
	}
	return nil
}

func directMetadataMethod(p *Package, x *ast.SelectorExpr, recv types.Type, key string) bool {
	s := directMetadataSelection(p, x, recv, types.MethodVal)
	m := types.NewMethodSet(recv).Lookup(nil, key)
	return s != nil && m != nil && s.Obj() == m.Obj()
}

func (c *Compiler) directStructMetadataRead(p *Package, expr ast.Expr) (directStructMetadataRead, bool) {
	no := directStructMetadataRead{}
	var leaf *ast.SelectorExpr
	var tagMethod *ast.SelectorExpr
	var key string
	switch x := expr.(type) {
	case *ast.SelectorExpr:
		leaf = x
		if leaf.Sel.Name != "Name" {
			return no, false
		}
	case *ast.CallExpr:
		tagMethod, _ = ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if tagMethod == nil || len(x.Args) != 1 || x.Ellipsis.IsValid() ||
			(tagMethod.Sel.Name != "Get" && tagMethod.Sel.Name != "Lookup") {
			return no, false
		}
		leaf, _ = ast.Unparen(tagMethod.X).(*ast.SelectorExpr)
		if leaf == nil || leaf.Sel.Name != "Tag" {
			return no, false
		}
		k := p.Info.Types[x.Args[0]].Value
		if k == nil || k.Kind() != constant.String {
			return no, false
		}
		key = constant.StringVal(k)
	default:
		return no, false
	}
	field, _ := ast.Unparen(leaf.X).(*ast.CallExpr)
	if field == nil || len(field.Args) != 1 || field.Ellipsis.IsValid() {
		return no, false
	}
	fieldMethod, _ := ast.Unparen(field.Fun).(*ast.SelectorExpr)
	if fieldMethod == nil || fieldMethod.Sel.Name != "Field" {
		return no, false
	}
	typeOf, _ := ast.Unparen(fieldMethod.X).(*ast.CallExpr)
	if typeOf == nil || len(typeOf.Args) != 1 || typeOf.Ellipsis.IsValid() {
		return no, false
	}
	fn := c.standardImportedFunc(p, typeOf)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "reflect" || fn != fn.Pkg().Scope().Lookup("TypeOf") {
		return no, false
	}
	pkg := fn.Pkg()
	rType, rField, rTag := directMetadataNamed(pkg, "Type"), directMetadataNamed(pkg, "StructField"), directMetadataNamed(pkg, "StructTag")
	if rType == nil || rField == nil || rTag == nil || !directMetadataMethod(p, fieldMethod, rType, "Field") {
		return no, false
	}
	selection := directMetadataSelection(p, leaf, rField, types.FieldVal)
	wantField, _, _ := types.LookupFieldOrMethod(rField, false, nil, leaf.Sel.Name)
	if selection == nil || wantField == nil || selection.Obj() != wantField {
		return no, false
	}
	if tagMethod != nil && !directMetadataMethod(p, tagMethod, rTag, tagMethod.Sel.Name) {
		return no, false
	}
	lit, _ := ast.Unparen(typeOf.Args[0]).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 0 {
		return no, false // even a known type must not erase initializer effects
	}
	id, _ := ast.Unparen(lit.Type).(*ast.Ident)
	if id == nil {
		return no, false
	}
	def, _ := p.Info.Uses[id].(*types.TypeName)
	if def == nil || def.IsAlias() || def.Pkg() != p.Type {
		return no, false
	}
	named, _ := def.Type().(*types.Named)
	if named == nil || named.TypeParams().Len() != 0 || !types.Identical(p.Info.TypeOf(lit), named) {
		return no, false
	}
	st, _ := named.Underlying().(*types.Struct)
	if st == nil || st.NumFields() > 128 {
		return no, false
	}
	v := p.Info.Types[field.Args[0]].Value
	if v == nil || v.Kind() != constant.Int {
		return no, false
	}
	index, ok := constant.Int64Val(v)
	if !ok || index < 0 || index >= int64(st.NumFields()) {
		return no, false
	}
	ts, _ := ast.Unparen(typeOf.Fun).(*ast.SelectorExpr)
	if ts == nil {
		return no, false
	}
	qual, _ := ast.Unparen(ts.X).(*ast.Ident)
	if qual == nil {
		return no, false
	}
	out := directStructMetadataRead{qual: qual, typeUse: id}
	if tagMethod == nil {
		out.value = st.Field(int(index)).Name()
	} else {
		tag := st.Tag(int(index))
		if len(tag) > 8192 || len(key) > 1024 {
			return no, false
		}
		// Use Go's tag grammar and quoting for the static descriptor.
		// No generated reflect package, tag parser or Go ABI at runtime.
		out.value, out.ok = reflect.StructTag(tag).Lookup(key)
		out.withOK = tagMethod.Sel.Name == "Lookup"
	}
	return out, true
}

func (c *Compiler) collectDirectStructMetadata() {
	if !c.stockReflectMetadata || c.pkgs["reflect"] != nil {
		return
	}
	r := &directStructMetadata{
		reads: map[ast.Expr]directStructMetadataRead{}, decls: map[*ast.GenDecl]bool{}, imports: map[*ast.ImportSpec]bool{},
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		candidates := map[*types.TypeName]*ast.GenDecl{}
		qualifiers := map[*ast.Ident]bool{}
		typeUses := map[*ast.Ident]bool{}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Type.TypeParams != nil {
					continue
				}
				obj, _ := p.Info.Defs[fn.Name].(*types.Func)
				if obj == nil || obj.Type().(*types.Signature).RecvTypeParams().Len() != 0 {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, closure := n.(*ast.FuncLit); closure {
						return false
					}
					switch x := n.(type) {
					case *ast.DeclStmt:
						g, _ := x.Decl.(*ast.GenDecl)
						if g != nil && g.Tok == token.TYPE && len(g.Specs) == 1 {
							s, _ := g.Specs[0].(*ast.TypeSpec)
							if s != nil {
								if def, ok := p.Info.Defs[s.Name].(*types.TypeName); ok {
									candidates[def] = g
								}
							}
						}
					case ast.Expr:
						if read, ok := c.directStructMetadataRead(p, x); ok {
							r.reads[x], qualifiers[read.qual], typeUses[read.typeUse] = read, true, true
						}
					}
					return true
				})
			}
		}
		reflected := map[*types.TypeName]bool{}
		ineligible := map[*types.TypeName]bool{}
		active := map[*types.PkgName]bool{}
		incomplete := map[*types.PkgName]bool{}
		for id, obj := range p.Info.Uses {
			if def, ok := obj.(*types.TypeName); ok && candidates[def] != nil {
				reflected[def] = reflected[def] || typeUses[id]
				ineligible[def] = ineligible[def] || !typeUses[id]
			}
			if imp, ok := obj.(*types.PkgName); ok && imp.Imported().Path() == "reflect" {
				active[imp] = active[imp] || qualifiers[id]
				incomplete[imp] = incomplete[imp] || !qualifiers[id]
			}
		}
		for def, g := range candidates {
			if reflected[def] && !ineligible[def] {
				r.decls[g] = true
			}
		}
		for _, f := range p.Files {
			for _, im := range f.Imports {
				var imp *types.PkgName
				if im.Name == nil {
					imp, _ = p.Info.Implicits[im].(*types.PkgName)
				} else {
					imp, _ = p.Info.Defs[im.Name].(*types.PkgName)
				}
				if imp != nil && active[imp] && !incomplete[imp] {
					r.imports[im] = true
				}
			}
		}
	}
	if len(r.reads) != 0 {
		c.directStructMetadata = r
	}
}

func (e Emitter) emitDirectStructMetadata(x ast.Expr) string {
	if e.c.directStructMetadata == nil || e.genericName != "" {
		return ""
	}
	q, ok := e.c.directStructMetadata.reads[ast.Unparen(x)]
	if !ok {
		return ""
	}
	s := "crate::go_string::Str::new(" + e.c.sourceByteLiteral(q.value) + ")"
	if q.withOK {
		return "(" + s + ", " + strconv.FormatBool(q.ok) + ")"
	}
	return s
}
