package compiler

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
)

// processOSRole is a stock object identity, not permission to lower a use.
type processOSRole string

const (
	processOSArgs     processOSRole = "Args"
	processOSExit     processOSRole = "Exit"
	processOSGetenv   processOSRole = "Getenv"
	processOSEnviron  processOSRole = "Environ"
	processOSReadFile processOSRole = "ReadFile"
	processOSStdin    processOSRole = "Stdin"
	processOSStdout   processOSRole = "Stdout"
	processOSStderr   processOSRole = "Stderr"
)

// A claim is supplied only after its owner proves expression, context, alias
// and runtime semantics. Sealing adds whole-binding coverage and does not
// replace those proofs, install a runtime or admit a package initializer.
type processOSClaim struct {
	selector *ast.SelectorExpr
	role     processOSRole
}

type sealedProcessOSBinding struct {
	spec    *ast.ImportSpec
	binding *types.PkgName
	sites   map[*ast.SelectorExpr]processOSRole
}

func processOSRoleMatches(stock *types.Package, obj types.Object, role processOSRole) bool {
	if stock == nil || obj == nil || obj.Pkg() != stock || stock.Scope().Lookup(string(role)) != obj {
		return false
	}
	switch role {
	case processOSExit, processOSGetenv:
		_, ok := obj.(*types.Func)
		return ok
	case processOSEnviron:
		f, ok := obj.(*types.Func)
		return ok && nativeEnvironSignature(f.Type())
	case processOSReadFile:
		f, ok := obj.(*types.Func)
		return ok && nativeReadFileSignature(f.Type())
	case processOSArgs:
		v, ok := obj.(*types.Var)
		return ok && processStringSliceType(v.Type())
	case processOSStdin, processOSStdout, processOSStderr:
		v, ok := obj.(*types.Var)
		if !ok {
			return false
		}
		ptr, ok := types.Unalias(v.Type()).(*types.Pointer)
		if !ok {
			return false
		}
		file, ok := types.Unalias(ptr.Elem()).(*types.Named)
		return ok && file.Obj() == stock.Scope().Lookup("File")
	default:
		return false
	}
}

// sealProcessOSBinding is independent of individual lowering and init
// planners. It certifies one physical Go import binding across its complete
// file: neither a partial owner nor proof for a separate alias can consume
// any unclaimed identifier under this import.
func (c *Compiler) sealProcessOSBinding(p *Package, f *ast.File, spec *ast.ImportSpec, claims []processOSClaim) *sealedProcessOSBinding {
	if c == nil || !c.stockProcessOS || c.pkgs["os"] != nil ||
		p == nil || p.Type == nil || p.Info == nil || c.pkgs[p.ImportPath] != p ||
		p.ForTest != "" || c.testOnly[p.ImportPath] ||
		f == nil || spec == nil || spec.Path == nil || len(claims) == 0 ||
		!slices.Contains(p.Files, f) || !slices.Contains(f.Imports, spec) {
		return nil
	}
	path, err := strconv.Unquote(spec.Path.Value)
	binding := testImportObject(p, spec)
	if err != nil || path != "os" || binding == nil || binding.Pkg() != p.Type ||
		binding.Name() == "." || binding.Name() == "_" ||
		binding.Imported() == nil || binding.Imported().Path() != path {
		return nil
	}

	byID := make(map[*ast.Ident]*ast.SelectorExpr, len(claims))
	sites := make(map[*ast.SelectorExpr]processOSRole, len(claims))
	for _, cl := range claims {
		sel := cl.selector
		if sel == nil || p.Info.Selections[sel] != nil {
			return nil
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || p.Info.Uses[id] != binding || byID[id] != nil ||
			!processOSRoleMatches(binding.Imported(), p.Info.Uses[sel.Sel], cl.role) {
			return nil
		}
		byID[id], sites[sel] = sel, cl.role
	}

	var matchedUses, matchedSites int
	valid := true
	ast.Inspect(f, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok && byID[id] == n {
				matchedSites++
			}
		case *ast.Ident:
			if p.Info.Uses[n] == binding {
				if byID[n] == nil {
					valid = false
					return false
				}
				matchedUses++
			}
		}
		return true
	})
	if !valid || matchedUses != len(claims) || matchedSites != len(claims) {
		return nil
	}
	return &sealedProcessOSBinding{spec: spec, binding: binding, sites: sites}
}
