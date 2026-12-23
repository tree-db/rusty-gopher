package compiler

import (
	"go/ast"
	"go/types"
)

// This prospect is available only to the explicit initializer diagnostic.
// A measured import frontier can advance without granting code generation:
// real Normalize, wrapped errors, readers and retained Any still finish in
// the single ordinary application transaction.
type nativeCoreJSONProspect struct {
	compiler *Compiler
	goRoot string
	plan *nativeStringJSONPlan
	stockEOF bool
}

func (c *Compiler) prepareNativeCoreJSONProspect(p *Package) *nativeCoreJSONProspect {
	if c == nil || p == nil || p.Info == nil ||
		!c.eligibleOrdinaryAnyDataPackage(p) || c.heapProfileName != heapMode ||
		c.heapGoRoot == "" || c.pkgs["encoding/json"] != nil ||
		!c.pinnedLogicalJSONInitializer() {
		return nil
	}
	var out *nativeStringJSONPlan
	for _, file := range p.Files {
		number := coreJSONNumberNormalizer(p, file)
		if number == nil {
			continue
		}
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Recv != nil || f.Body == nil || len(f.Body.List) != 8 {
				continue
			}
			ret, _ := f.Body.List[len(f.Body.List)-1].(*ast.ReturnStmt)
			if ret == nil || len(ret.Results) != 1 {
				continue
			}
			value := logicalCall(ret.Results[0])
			if value == nil {
				continue
			}
			normalize, _ := logicalID(p.Info, value.Fun, false).(*types.Func)
			if normalize == nil || normalize == number || normalize.Pkg() != p.Type {
				continue
			}
			sig, _ := normalize.Type().(*types.Signature)
			decl := logicalDecl(p, normalize)
			if sig == nil || sig.Variadic() || sig.Recv() != nil || sig.TypeParams().Len() != 0 ||
				sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
				!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
				!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) ||
				decl == nil || decl.Body == nil {
				continue
			}
			q := planNativeStringJSON(p, file, f, normalize, number)
			if q != nil {
				if out != nil {
					return nil
				}
				out = q
			}
		}
	}
	if out == nil {
		return nil
	}
	// EOF is a real stock package variable with its own initializer. Only
	// the pinned io source inventory can back this second physical binding;
	// losing that pin must not waive the still-independent JSON contract.
	return &nativeCoreJSONProspect{
		compiler: c, goRoot: c.heapGoRoot, plan: out,
		stockEOF: c.pkgs["io"] == nil && c.stockRegularReadIO && pinnedNativeEncoderIOSources(c.heapGoRoot),
	}
}

// Find the actual direct consumer of the other physical Number expression.
// Its signature is an identity witness for the census, not evidence that
// the function's later numeric conversion or data effects are ready.
func coreJSONNumberNormalizer(p *Package, file *ast.File) *types.Func {
	info, parents := p.Info, parentNodes(file)
	var target *types.Func
	for n := range ast.Preorder(file) {
		s, _ := n.(*ast.SelectorExpr)
		if s == nil || info.Selections[s] != nil || !info.Types[s].IsType() ||
			!exactOrdinaryJSONNumber(info.TypeOf(s)) {
			continue
		}
		binding, _ := logicalID(info, s.X, false).(*types.PkgName)
		if binding == nil || binding.Imported() == nil || binding.Imported().Path() != "encoding/json" ||
			info.Uses[s.Sel] != binding.Imported().Scope().Lookup("Number") {
			continue
		}
		cast, _ := parents[fixtureOuter(s, parents)].(*ast.CallExpr)
		if cast == nil || ast.Unparen(cast.Fun) != s || len(cast.Args) != 1 || cast.Ellipsis.IsValid() ||
			!types.Identical(types.Default(info.TypeOf(cast.Args[0])), types.Typ[types.String]) {
			return nil
		}
		outer, _ := parents[fixtureOuter(cast, parents)].(*ast.CallExpr)
		if outer == nil || len(outer.Args) != 1 || ast.Unparen(outer.Args[0]) != cast || outer.Ellipsis.IsValid() {
			return nil
		}
		fn, _ := logicalID(info, outer.Fun, false).(*types.Func)
		if fn == nil || fn.Pkg() != p.Type || target != nil {
			return nil
		}
		sig, _ := fn.Type().(*types.Signature)
		decl := logicalDecl(p, fn)
		if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
			sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Params().At(0).Type(), info.TypeOf(s)) ||
			!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) ||
			decl == nil || decl.Body == nil {
			return nil
		}
		target = fn
	}
	return target
}

func (q *nativeCoreJSONProspect) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	if q == nil || c == nil || q.compiler != c || q.goRoot != c.heapGoRoot ||
		q.plan == nil || !q.plan.ownsImport(p, f, im) {
		return false
	}
	o := q.plan.bindings[im]
	if o.Imported() == nil {
		return false
	}
	switch o.Imported().Path() {
	case "encoding/json":
		return true
	case "io":
		// The full physical-use census already proves this is the sole
		// qualifier, at the error comparison following the same Token.
		return q.stockEOF && c.stockRegularReadIO && c.pkgs["io"] == nil &&
			nativeStringJSONEOF(p.Info, q.plan.eof) && logicalID(p.Info, q.plan.eof.X, false) == o
	default:
		return false
	}
}
