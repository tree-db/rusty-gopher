package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type markerMapExampleStep struct {
	call *types.Func
	key  ast.Expr
	show ast.Expr
}

type markerMapExample struct {
	owner, external, dep *Package
	root                *ast.FuncDecl
	unitRoot            *ast.FuncDecl
	unit                *preparedMarkerMapOfUnit
	ctor, of            *ast.FuncDecl
	record              *ast.TypeSpec
	layout              *closedMarkerMapRecord
	origin              *types.Var
	bodies              map[*ast.FuncDecl]string
	depFns              map[*ast.FuncDecl]bool
	dormant             map[*ast.ImportSpec]bool
	deleteRange         *closedMarkerMapDeleteRange
	steps               []markerMapExampleStep
}

func (q *markerMapExample) ownsFunction(p *Package, f *ast.FuncDecl) bool {
	return q != nil && (p == q.owner && q.bodies[f] != "" || p == q.external && (q.root == f || q.unit!=nil && q.unit.root==f) || p == q.dep && q.depFns[f])
}

func (c *Compiler) collectMarkerMapExample() {
	if c.markerSource == nil {
		return
	}
	p := c.prepareMarkerMapExample()
	if p == nil {
		fail("closed-marker-map-source", "authenticated external source lacks a complete bounded marker-map Example graph")
	}
	c.markerExample = p
	c.usesMap, c.usesMapRange, c.usesSlice = true, true, true
}

// The only planned consumer is a real selected external stdout test. It
// constructs its own nonnil map through its actual generic supplier and
// then uses ordinary constant-key operations. Retaining other methods
// does not authorize a callback escape or an arbitrary caller.
func (c *Compiler) prepareMarkerMapExample() *markerMapExample {
	if !(c.stdoutExampleSelection || c.unitExamplesSelection) || !c.standardFmtErrors || c.rustLayout != nil || c.pkgs["fmt"] != nil ||
		len(c.pkgs) != 3 || len(c.testExamples) != 1 || c.markerSource.owned == nil {
		return nil
	}
	p := &markerMapExample{dep: c.markerSource.owned,
		bodies: map[*ast.FuncDecl]string{}, depFns: map[*ast.FuncDecl]bool{}, dormant: map[*ast.ImportSpec]bool{}}
	for _, k := range c.keys() {
		xt := c.pkgs[k]
		if xt.externalOwner != nil && len(xt.Files) == 1 && xt.rebuiltFmt == nil {
			if p.external != nil || xt.ForTest != xt.externalOwner.ImportPath {
				return nil
			}
			p.owner, p.external = xt.externalOwner, xt
		}
	}
	if p.owner == nil || p.owner == p.dep || len(p.owner.Files) != 1 || len(p.owner.TestGoFiles) != 0 {
		return nil
	}
	ext, owner := p.external, p.owner
	for _, file := range []*ast.File{ext.Files[0], owner.Files[0]} {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "//line ") ||
					strings.HasPrefix(comment.Text, "/*line ") || strings.HasPrefix(comment.Text, "// +build") {
					return nil
				}
			}
		}
	}
	imports := map[string]bool{}
	for _, im := range ext.Files[0].Imports {
		bind := testImportObject(ext, im)
		if bind == nil || bind.Name() == "." || bind.Name() == "_" || imports[bind.Imported().Path()] {
			return nil
		}
		path := bind.Imported().Path()
		switch {
		case bind.Imported() == owner.Type:
		case (path == "fmt" || path == "testing") && c.pkgs[path] == nil:
		case path == goLegacyRandPath && c.standardLegacyRand && c.pkgs[path] == nil:
			// The exact stock alias was in the fully Go-checked test
			// graph. Selection may remove all its uses. This admitted
			// stdout root and both producers observe no random state.
			for _, use := range ext.Info.Uses {
				if use == bind {
					return nil
				}
			}
			p.dormant[im] = true
		default:
			return nil
		}
		imports[path] = true
	}
	if !imports[owner.ImportPath] || !imports["fmt"] {
		return nil
	}
	for _, raw := range ext.Files[0].Decls {
		switch d := raw.(type) {
		case *ast.GenDecl:
			if d.Tok != token.IMPORT {
				return nil
			}
		case *ast.FuncDecl:
			f, _ := ext.Info.Defs[d.Name].(*types.Func)
			if f == nil || d.Recv != nil {
				return nil
			}
			if _, chosen := c.testExamples[f]; chosen {
				if p.root!=nil {return nil}
				p.root=d
			} else if c.unitExamplesSelection&&looksLikeGoTest(d.Name.Name,"Test")&&testingParam(ext,d,"T")&&goTestSyntax(d,"T") {
				if p.unitRoot!=nil {return nil}
				p.unitRoot=d
			} else {return nil}
		default:
			return nil
		}
	}
	if p.root == nil || p.root.Body == nil || len(p.root.Body.List) < 2 || c.unitExamplesSelection && p.unitRoot==nil {
		return nil
	}
	left, init := listAssign(p.root.Body.List[0], token.DEFINE)
	id, _ := ast.Unparen(left).(*ast.Ident)
	ctor, _ := ast.Unparen(init).(*ast.CallExpr)
	slot, _ := ext.Info.Defs[id].(*types.Var)
	if slot == nil || id.Name == "_" || ctor == nil || ctor.Ellipsis.IsValid() || len(ctor.Args) != 0 {
		return nil
	}
	ind, _ := ast.Unparen(ctor.Fun).(*ast.IndexExpr)
	if ind == nil {
		return nil
	}
	sel, _ := ast.Unparen(ind.X).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	use, _ := ast.Unparen(sel.X).(*ast.Ident)
	pkg, _ := ext.Info.Uses[use].(*types.PkgName)
	fn, _ := ext.Info.Uses[sel.Sel].(*types.Func)
	inst, ok := ext.Info.Instances[sel.Sel]
	named, _ := slot.Type().(*types.Named)
	if pkg == nil || pkg.Imported() != owner.Type || fn == nil || fn.Pkg() != owner.Type ||
		!ok || inst.TypeArgs.Len() != 1 || named == nil || named.Obj().Pkg() != owner.Type ||
		!types.Identical(ext.Info.TypeOf(ctor), named) {
		return nil
	}
	r := checkedClosedMarkerMapRecord(named, name(named.Obj().Name())+"_closed")
	if r == nil || !types.Identical(r.key, inst.TypeArgs.At(0)) {
		return nil
	}
	p.layout, p.origin = r, slot
	for _, file := range p.dep.Files {
		for _, raw := range file.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d == nil || d.Recv != nil || d.Type.TypeParams == nil || d.Body == nil {
				return nil
			}
			p.depFns[d] = true
			if b := prepareClosedMarkerMapDeleteRange(p.dep, d, r.slot.Type().(*types.Map), name(d.Name.Name)+"_closed"); b != nil {
				if p.deleteRange != nil {
					return nil
				}
				p.deleteRange = b
			}
		}
	}
	if p.deleteRange == nil {
		return nil
	}
	var candidates []*ast.FuncDecl
	countImport := 0
	for _, raw := range owner.Files[0].Decls {
		switch d := raw.(type) {
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				for _, raw := range d.Specs {
					a := testImportObject(owner, raw.(*ast.ImportSpec))
					if a == nil || a.Name() == "." || a.Name() == "_" || a.Imported() != p.dep.Type {
						return nil
					}
					countImport++
				}
				continue
			}
			if d.Tok != token.TYPE || len(d.Specs) != 1 || p.record != nil {
				return nil
			}
			spec, _ := d.Specs[0].(*ast.TypeSpec)
			if spec == nil || spec.Assign.IsValid() || owner.Info.Defs[spec.Name] != named.Origin().Obj() {
				return nil
			}
			p.record = spec
		case *ast.FuncDecl:
			if d.Recv != nil {
				candidates = append(candidates, d)
			} else if owner.Info.Defs[d.Name] == fn {
				p.ctor = d
			} else if p.of == nil {
				p.of = d
			} else {
				return nil
			}
		default:
			return nil
		}
	}
	if p.ctor == nil || p.of == nil || p.record == nil || countImport != 1 || len(candidates) != named.NumMethods() {
		return nil
	}
	ctorSym := name(p.ctor.Name.Name) + "_closed"
	ofSym := name(p.of.Name.Name) + "_closed"
	if ctorSym == ofSym || ctorSym == r.symbol || ofSym == r.symbol {
		return nil
	}
	p.bodies[p.ctor] = r.rustNew(owner, p.ctor, ctorSym)
	if p.bodies[p.ctor] == "" {
		return nil
	}
	find := func(lower func(*Package, *ast.FuncDecl) string) *ast.FuncDecl {
		var found *ast.FuncDecl
		var body string
		for _, d := range candidates {
			if code := lower(owner, d); code != "" {
				if found != nil || p.bodies[d] != "" {
					return nil
				}
				found, body = d, code
			}
		}
		if found != nil {
			p.bodies[found] = body
		}
		return found
	}
	put := find(r.rustPut)
	has := find(r.rustPresence)
	remove := find(r.rustRemove)
	clear := find(func(a *Package, b *ast.FuncDecl) string {
		return r.lowerDeleteRangeWrapper(a, b, p.deleteRange,
			"crate::"+packageName(p.dep.ImportPath)+"::"+p.deleteRange.rustName)
	})
	size:=find(r.rustSize)
	if put == nil || has == nil || remove == nil || clear == nil || size == nil || find(r.rustEach) == nil ||
		len(p.bodies) != 1+len(candidates) {
		return nil
	}
	p.bodies[p.of] = r.rustVariadicOf(owner, p.of, p.ctor, put, ctorSym, ofSym)
	if p.bodies[p.of] == "" {
		return nil
	}
	ofFn := func(d *ast.FuncDecl) *types.Func { return owner.Info.Defs[d.Name].(*types.Func) }
	if p.unitRoot!=nil {
		p.unit=prepareMarkerMapOfUnit(p,p.unitRoot,ofFn(size),ofFn(has))
		if p.unit==nil {return nil}
	}
	match := func(a *ast.CallExpr, f *types.Func, n int) bool {
		if a == nil || a.Ellipsis.IsValid() || len(a.Args) != n {
			return false
		}
		m, _ := ast.Unparen(a.Fun).(*ast.SelectorExpr)
		if m == nil || listIdent(ext.Info, m.X) != slot {
			return false
		}
		s := ext.Info.Selections[m]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || !types.Identical(s.Recv(), slot.Type()) {
			return false
		}
		actual, _ := s.Obj().(*types.Func)
		return actual != nil && actual.Origin() == f
	}
	key := func(x ast.Expr) bool {
		tv := ext.Info.Types[ast.Unparen(x)]
		return tv.Value != nil && types.Default(tv.Type) == r.key
	}
	for _, stmt := range p.root.Body.List[1:] {
		call := closedMarkerMapExprCall(stmt)
		switch {
		case match(call, ofFn(put), 1) && key(call.Args[0]):
			p.steps = append(p.steps, markerMapExampleStep{call: ofFn(put), key: call.Args[0]})
		case match(call, ofFn(remove), 1) && key(call.Args[0]):
			p.steps = append(p.steps, markerMapExampleStep{call: ofFn(remove), key: call.Args[0]})
		case match(call, ofFn(clear), 0):
			p.steps = append(p.steps, markerMapExampleStep{call: ofFn(clear)})
		default:
			if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
				!plainPrintlnIdentity(c.standardImportedFunc(ext, call)) ||
				!goStr(ext.Info.TypeOf(call.Args[0])) || ext.Info.Types[call.Args[0]].Value == nil {
				return nil
			}
			observation, _ := ast.Unparen(call.Args[1]).(*ast.CallExpr)
			if !match(observation, ofFn(has), 1) || !key(observation.Args[0]) {
				return nil
			}
			p.steps = append(p.steps, markerMapExampleStep{call: ofFn(has), key: observation.Args[0], show: call.Args[0]})
		}
	}
	return p
}

func (q *markerMapExample) render(e Emitter, ex testExample) string {
	nameOf := e.object(q.origin, q.origin.Name())
	ns := "crate::" + packageName(q.owner.ImportPath) + "::"
	var body strings.Builder
	fmt.Fprintf(&body, "let %s = %s%s_closed();\n", nameOf, ns, name(q.ctor.Name.Name))
	for _, step := range q.steps {
		args := nameOf + ".clone()"
		if step.key != nil {
			args += ", " + e.eval(step.key, q.layout.key)
		}
		call := ns + q.layout.symbol + "::" + name(step.call.Name()) + "(" + args + ")"
		if step.show != nil {
			fmt.Fprintf(&body, "crate::go_string::line(&[%s, crate::go_string::display(%s)]);\n",
				e.eval(step.show, types.Typ[types.String]), call)
		} else {
			body.WriteString(call + ";\n")
		}
	}
	return wrapGoExampleBody(body.String(), ex)
}
