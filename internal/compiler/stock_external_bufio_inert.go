package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Keep the original external package's initialization visible to the
// planner even though only one original root is selected. This is not a
// rule to prune arbitrary dead Go package initialization. These exact
// inert shapes are justified only for the pinned Bufio construction
// roots, which cannot call an omitted test helper, read its state, or
// observe the extra allocations through a resource/timing API.
type stockBufioInactiveState struct {
	zeroAndInertInitializers []string
	usedConstantGroups       map[*ast.GenDecl]bool
}

func planStockBufioInactiveState(q *stockBufioConstructionUnit) *stockBufioInactiveState {
	if q == nil || q.p == nil || q.p.Info == nil || q.root == nil || q.root.Body == nil ||
		q.p.Type == nil || q.owner == nil || q.owner.Path() != "bufio" ||
		(len(q.ctors) < 2 && (len(q.ctors) != 1 || (q.readSlicePair == nil && q.readLine == nil))) {
		return nil
	}
	p := q.p
	out := &stockBufioInactiveState{usedConstantGroups: map[*ast.GenDecl]bool{}}
	observed := make(map[types.Object]bool)
	active := []ast.Node{q.root}
	if q.lineFixture != nil {
		active = append(active, q.lineFixture.helper, q.lineFixture.decl)
	}
	for _, decl := range active {
		for n := range ast.Preorder(decl) {
			if id, ok := n.(*ast.Ident); ok {
				if o := p.Info.ObjectOf(id); o != nil {
					observed[o] = true
				}
			}
		}
	}
	for _, file := range p.Files {
		for _, group := range file.Comments {
			for _, line := range group.List {
				if strings.HasPrefix(line.Text, "//go:") && !strings.HasPrefix(line.Text, "//go:build ") {
					return nil
				}
			}
		}
		for _, original := range file.Decls {
			switch d := original.(type) {
			case *ast.FuncDecl:
				if d == q.root || q.lineFixture != nil && d == q.lineFixture.helper {
					continue
				}
				f, _ := p.Info.Defs[d.Name].(*types.Func)
				if f == nil || (d.Recv == nil && (f.Name() == "init" || f.Name() == "TestMain")) || observed[f] {
					return nil
				}
			case *ast.GenDecl:
				if q.lineFixture != nil && d == q.lineFixture.decl {
					continue // one real observed initializer was already checked
				}
				for _, spec := range d.Specs {
					switch item := spec.(type) {
					case *ast.ImportSpec:
						// The separately authenticated standard-import
						// archive roster is not waived by this pass.
						if d.Tok != token.IMPORT {
							return nil
						}
					case *ast.TypeSpec:
						o, _ := p.Info.Defs[item.Name].(*types.TypeName)
						projected := q.peek != nil && q.peek.projected == item || q.lineFixture != nil && q.lineFixture.projected == item
						if o == nil || observed[o] && !projected {
							return nil
						}
					case *ast.ValueSpec:
						if d.Tok != token.VAR && d.Tok != token.CONST {
							return nil
						}
						for _, name := range item.Names {
							o := p.Info.Defs[name]
							if o == nil || (d.Tok == token.VAR && observed[o]) {
								return nil
							}
							if d.Tok == token.CONST {
								c, ok := o.(*types.Const)
								if !ok || c.Val() == nil || c.Val().Kind() == constant.Unknown {
									return nil
								}
								if observed[o] {
									out.usedConstantGroups[d] = true // retain the entire actual const group, including iota
								}
							}
							if d.Tok == token.VAR {
								if name.Name == "_" {
									return nil // no unchecked effect-only init
								}
								out.zeroAndInertInitializers = append(out.zeroAndInertInitializers, name.Name)
							}
						}
						if d.Tok == token.VAR {
							for _, expr := range item.Values {
								if !stockBufioInertInitializer(p, expr, 0) {
									return nil
								}
							}
						}
					default:
						return nil
					}
				}
			default:
				return nil
			}
		}
	}
	slices.Sort(out.zeroAndInertInitializers)
	return out
}

func stockBufioBoundedString(info *types.Info, expr ast.Expr, limit int) bool {
	if expr == nil {
		return false
	}
	v := info.Types[ast.Unparen(expr)].Value
	return v != nil && v.Kind() == constant.String && len(constant.StringVal(v)) <= limit
}

func stockBufioInertInitializer(p *Package, expr ast.Expr, depth int) bool {
	if expr == nil || depth > 24 {
		return false
	}
	info := p.Info
	e := ast.Unparen(expr)
	if v := info.Types[e].Value; v != nil {
		return v.Kind() != constant.String || len(constant.StringVal(v)) <= 65536
	}
	switch x := e.(type) {
	case *ast.Ident:
		o := info.Uses[x]
		if o == types.Universe.Lookup("nil") {
			return true
		}
		fn, _ := o.(*types.Func)
		return fn != nil && fn.Pkg() == p.Type && fn.Parent() == p.Type.Scope() &&
			p.Type.Scope().Lookup(fn.Name()) == fn && fn.Type().(*types.Signature).TypeParams().Len() == 0
	case *ast.SelectorExpr:
		if info.Selections[x] != nil {
			return false // method-value receiver evaluation is not inert here
		}
		pkg, _ := stockCopyIdent(info, x.X, false).(*types.PkgName)
		if pkg == nil || pkg.Pkg() != p.Type || pkg.Imported() == nil {
			return false
		}
		o := info.Uses[x.Sel]
		if o == nil || o != pkg.Imported().Scope().Lookup(x.Sel.Name) {
			return false
		}
		if pkg.Imported().Path() == "io" {
			v, _ := o.(*types.Var)
			return v != nil && goError(v.Type()) &&
				slices.Contains([]string{"EOF", "ErrClosedPipe", "ErrShortWrite", "ErrUnexpectedEOF"}, v.Name())
		}
		if pkg.Imported().Path() == "testing/iotest" {
			f, _ := o.(*types.Func)
			return f != nil && f.Type().(*types.Signature).TypeParams().Len() == 0 &&
				slices.Contains([]string{"OneByteReader", "HalfReader", "DataErrReader", "TimeoutReader"}, f.Name())
		}
		return false
	case *ast.FuncLit:
		// Creating a literal closure in an initializer does not execute
		// its body. The selected whole root has no access to this value.
		return x.Type != nil && x.Body != nil && info.TypeOf(x) != nil
	case *ast.CompositeLit:
		t := info.TypeOf(x)
		if t == nil || len(x.Elts) > 4096 {
			return false
		}
		switch t.Underlying().(type) {
		case *types.Slice, *types.Struct, *types.Array:
		default:
			return false
		}
		for _, child := range x.Elts {
			if !stockBufioInertInitializer(p, child, depth+1) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		if x.Ellipsis.IsValid() || len(x.Args) != 1 {
			return false
		}
		if info.Types[x.Fun].IsType() {
			return goBytes(info.TypeOf(x)) && stockBufioBoundedString(info, x.Args[0], 65536)
		}
		// Pinned genuine errors.New, only a fresh unreachable error
		// from constant text. The archive/source gate must authenticate
		// the active errors provider in the same stock import graph.
		return stockSectionQualified(info, x, "errors", "New") && stockBufioBoundedString(info, x.Args[0], 128)
	default:
		return false
	}
}
