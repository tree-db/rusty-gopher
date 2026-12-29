package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
)

// The checked declaration index retains the type syntax and its object
// identities before root selection deletes facts. A proof can use only the
// parser's captured bytes for the external package and its stock owner.
type externalUnitTypeInputs struct {
	decls map[types.Object]externalUnitTypeDecl
	uses  map[*types.Package]map[*ast.Ident]types.Object
}

type externalUnitTypeDecl struct {
	path   string
	raw    []byte
	syntax []ast.Node
}

func newExternalUnitTypeInputs(c *Compiler, p *Package, captured map[string][]byte) *externalUnitTypeInputs {
	c.indexExternalUnitDecls(p)
	in := &externalUnitTypeInputs{
		decls: map[types.Object]externalUnitTypeDecl{},
		uses:  map[*types.Package]map[*ast.Ident]types.Object{},
	}
	in.index(c.fs, p, captured)
	in.index(c.fs, p.externalOwner, c.stockArithmetic.packageSource)
	return in
}

func (in *externalUnitTypeInputs) index(fs *token.FileSet, p *Package, captured map[string][]byte) {
	if p == nil || p.Info == nil {
		return
	}
	info := p.Info
	in.uses[p.Type] = maps.Clone(info.Uses)
	for _, file := range p.Files {
		path := fs.File(file.Pos()).Name()
		record := func(obj types.Object, syntax ...ast.Node) {
			if obj != nil {
				in.decls[obj] = externalUnitTypeDecl{path, captured[path], syntax}
			}
		}
		bind := func(expr ast.Expr, syntax ...ast.Node) {
			if id, ok := expr.(*ast.Ident); ok {
				record(info.Defs[id], syntax...)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv == nil {
					bind(n.Name, n.Type)
				} else {
					bind(n.Name, n.Recv, n.Type)
				}
			case *ast.TypeSpec:
				if n.TypeParams == nil {
					bind(n.Name, n.Type)
				} else {
					bind(n.Name, n.TypeParams, n.Type)
				}
			case *ast.Field:
				for _, id := range n.Names {
					bind(id, n.Type)
				}
				// Embedded fields have two identities on the type name.
				// Keep the field's definition as well as the type use.
				record(info.Implicits[n], n.Type)
				if len(n.Names) == 0 {
					ast.Inspect(n.Type, func(child ast.Node) bool {
						if id, ok := child.(*ast.Ident); ok {
							if field, ok := info.Defs[id].(*types.Var); ok && field.IsField() {
								record(field, n.Type)
							}
						}
						return true
					})
				}
			case *ast.GenDecl:
				if n.Tok != token.VAR && n.Tok != token.CONST {
					break
				}
				var init *ast.ValueSpec
				for _, spec := range n.Specs {
					value := spec.(*ast.ValueSpec)
					if init == nil || len(value.Values) != 0 || value.Type != nil {
						init = value
					}
					for i, name := range value.Names {
						if init.Type != nil {
							bind(name, init.Type)
						} else if rhs := externalUnitTypeValue(init.Values, i); rhs != nil {
							bind(name, rhs)
						}
					}
				}
			case *ast.AssignStmt:
				if n.Tok == token.DEFINE {
					for i, lhs := range n.Lhs {
						if rhs := externalUnitTypeValue(n.Rhs, i); rhs != nil {
							bind(lhs, rhs)
						}
					}
				}
			case *ast.RangeStmt:
				if n.Tok == token.DEFINE {
					bind(n.Key, n.X)
					bind(n.Value, n.X)
				}
			case *ast.TypeSwitchStmt:
				if assign, ok := n.Assign.(*ast.AssignStmt); ok {
					for _, statement := range n.Body.List {
						clause := statement.(*ast.CaseClause)
						if len(clause.List) == 1 {
							record(info.Implicits[clause], clause.List[0])
						} else {
							record(info.Implicits[clause], assign.Rhs[0])
						}
					}
				}
			}
			return true
		})
	}
}

func externalUnitTypeValue(rhs []ast.Expr, result int) ast.Expr {
	if len(rhs) == 1 {
		return rhs[0] // May supply multiple checked results.
	}
	if result < len(rhs) {
		return rhs[result]
	}
	return nil
}

type externalUnitTypeProof struct {
	index *externalUnitTypeInputs
	files map[string][]byte
	seen  map[types.Object]bool
	ok    bool
}

func (in *externalUnitTypeInputs) proof() *externalUnitTypeProof {
	return &externalUnitTypeProof{in, map[string][]byte{}, map[types.Object]bool{}, true}
}

func (proof *externalUnitTypeProof) requireSyntax(owner *types.Package, syntax ast.Node) {
	ast.Inspect(syntax, func(n ast.Node) bool {
		if !proof.ok {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			proof.requireSyntax(owner, n.Type)
			return false
		case *ast.Ident:
			proof.requireObject(proof.index.uses[owner][n])
		}
		return true
	})
}

func (proof *externalUnitTypeProof) requireObject(obj types.Object) {
	if obj == nil || obj == types.Universe.Lookup(obj.Name()) {
		return
	}
	switch o := obj.(type) {
	case *types.PkgName, *types.Builtin:
		return
	case *types.Func:
		obj = o.Origin()
	case *types.Var:
		obj = o.Origin()
	}
	if proof.seen[obj] {
		return
	}
	proof.seen[obj] = true
	decl := proof.index.decls[obj]
	if decl.raw == nil {
		proof.ok = false
		return
	}
	proof.files[decl.path] = decl.raw
	for _, syntax := range decl.syntax {
		proof.requireSyntax(obj.Pkg(), syntax)
	}
}
