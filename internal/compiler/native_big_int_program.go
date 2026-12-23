package compiler

import (
	"go/ast"
	"go/types"
)

// The production lowerer contributes these facts only for exact typed sites
// it can lower in the surrounding scope. The imported type or method's name
// alone is not a native operation proof.
type nativeBigIntCallProof struct {
	pkg      *Package
	provider *types.Package
	target   *types.Func // nil only for an exact universe new(Int)
}

type nativeBigIntImportProof struct {
	pkg     *Package
	file    *ast.File
	binding *types.PkgName
}

// A completed native role is private until consumed by the explicit startup
// transaction and the complete post-startup emitter. Checking it here does
// not activate the stock library, allocate Rust ABI state or change defaults.
type nativeBigIntProgram struct {
	imports    map[*ast.ImportSpec]nativeBigIntImportProof
	byPackage  map[*Package]map[*types.TypeName]bool
	calls      map[*ast.CallExpr]nativeBigIntCallProof
	sinks      map[*ast.CallExpr]*nativeBigIntScratchConsumer
	sinkCallees map[ast.Expr]*nativeBigIntScratchConsumer
}

func (q *nativeBigIntProgram) checkedImport(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if q == nil {
		return false
	}
	fact := q.imports[spec]
	return fact.pkg == p && fact.file == file && fact.binding != nil && fact.binding == testImportObject(p, spec)
}

func (q *nativeBigIntProgram) pointerOrigin(p *Package, t types.Type) *types.TypeName {
	if q == nil || t == nil {
		return nil
	}
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || !q.byPackage[p][n.Obj()] {
		return nil
	}
	return n.Obj()
}

// Verify every use of every selected, authenticated stock math/big binding.
// No declaration body of that package is emitted. Any noncanonical type use,
// stored function/method value or uncovered operation keeps the import outside
// this role. The caller still separately checks original startup tasks,
// runtime activation, the selected package graph and post-startup effects.
func checkNativeBigIntProgram(c *Compiler, order []*Package, planned map[*ast.CallExpr]nativeBigIntCallProof) *nativeBigIntProgram {
	if c == nil || !c.stockBigInt || c.pkgs[stockBigIntPath] != nil || len(planned) == 0 {
		return nil
	}
	q := &nativeBigIntProgram{
		imports:   map[*ast.ImportSpec]nativeBigIntImportProof{},
		byPackage: map[*Package]map[*types.TypeName]bool{},
		calls:     map[*ast.CallExpr]nativeBigIntCallProof{},
	}
	bindings := map[*types.PkgName]nativeBigIntImportProof{}
	for _, p := range order {
		if p == nil || p.Info == nil || p.Type == nil {
			return nil
		}
		for _, f := range p.Files {
			for _, im := range f.Imports {
				if selectedTestImport(im) != stockBigIntPath {
					continue
				}
				binding := testImportObject(p, im)
				if binding == nil || binding.Pkg() != p.Type || binding.Name() == "." || binding.Name() == "_" {
					return nil
				}
				n := stockBigIntPointer(binding.Imported())
				if n == nil || bindings[binding].binding != nil {
					return nil
				}
				origin := n.(*types.Pointer).Elem().(*types.Named).Obj()
				if q.byPackage[p] == nil {
					q.byPackage[p] = map[*types.TypeName]bool{}
				}
				q.byPackage[p][origin] = true
				fact := nativeBigIntImportProof{pkg: p, file: f, binding: binding}
				bindings[binding], q.imports[im] = fact, fact
			}
		}
	}
	if len(q.imports) == 0 {
		return nil
	}
	for _, p := range order {
		for _, f := range p.Files {
			parents := parentNodes(f)
			covered := func(call *ast.CallExpr, provider *types.Package, target *types.Func) bool {
				if call == nil || call.Ellipsis.IsValid() {
					return false
				}
				fact, ok := planned[call]
				if !ok || fact.pkg != p || fact.provider != provider || fact.target != target {
					return false
				}
				q.calls[call] = fact
				return true
			}
			ok := true
			ast.Inspect(f, func(node ast.Node) bool {
				if !ok {
					return false
				}
				switch x := node.(type) {
				case *ast.Ident:
					b, _ := p.Info.Uses[x].(*types.PkgName)
					fact := bindings[b]
					if fact.binding == nil {
						return true
					}
					s, _ := parents[x].(*ast.SelectorExpr)
					if fact.pkg != p || fact.file != f || s == nil || s.X != x {
						ok = false
						return false
					}
					provider := b.Imported()
					obj := p.Info.Uses[s.Sel]
					if obj == nil || obj.Pkg() != provider || obj.Parent() != provider.Scope() {
						ok = false
						return false
					}
					operand := fixtureOuter(s, parents)
					switch {
					case obj == provider.Scope().Lookup("Int"):
						if star, yes := parents[operand].(*ast.StarExpr); yes && star.X == operand &&
							p.Info.Types[s].IsType() && q.pointerOrigin(p, p.Info.TypeOf(star)) == obj {
							return true
						}
						call, _ := parents[operand].(*ast.CallExpr)
						ok = stockBigIntNewExpr(p, call, provider) && call.Args[0] == operand &&
							covered(call, provider, nil)
					case obj == provider.Scope().Lookup("NewInt"):
						call, _ := parents[operand].(*ast.CallExpr)
						fn, _ := obj.(*types.Func)
						ok = fn != nil && fn.Origin() == fn && call != nil && call.Fun == operand &&
							exactCallSignatureTypes(fn.Type().(*types.Signature), []types.Type{types.Typ[types.Int64]},
								[]types.Type{stockBigIntPointer(provider)}) && covered(call, provider, fn)
					default:
						ok = false
					}
				case *ast.SelectorExpr:
					sel := p.Info.Selections[x]
					if sel == nil || sel.Obj().Pkg() == nil || sel.Obj().Pkg().Path() != stockBigIntPath {
						return true
					}
					fn, _ := sel.Obj().(*types.Func)
					operand := fixtureOuter(x, parents)
					call, _ := parents[operand].(*ast.CallExpr)
					ok = fn != nil && call != nil && call.Fun == operand && q.pointerOrigin(p, sel.Recv()) != nil &&
						stockBigIntSelected(p, call, sel.Obj().Pkg(), sel.Obj().Name()) != nil &&
						covered(call, sel.Obj().Pkg(), fn)
				}
				return ok
			})
			if !ok {
				return nil
			}
		}
	}
	if len(q.calls) != len(planned) {
		return nil
	}
	return q
}
