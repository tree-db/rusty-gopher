package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// The historical executable here is the selected test launcher. Its default
// string and effective startup order were derived from the driver metadata,
// separately from the package under test. Keep the ordinary compatibility
// checks for every selected file, including uncalled production functions.
func (s *typedIROrdinaryArchivedSource) checkHistoricalUnit(p *IRProgram) error {
	u := s.unit
	owner := testingNamedOwner(p)
	if owner == nil || p.Entry != 0 || len(p.TestRoots) == 0 || u == nil || u.base != s.graph.main ||
		u.runtimeRoots == nil || u.runtimeRoots != s.graph.runtimeRoots || u.defaultGODEBUG == "" ||
		u.defaultGODEBUG != s.graph.defaultGODEBUG || s.compatibility.EffectiveDefaults != u.defaultGODEBUG ||
		!typedIRDependencyCapsuleProfile(s.env) {
		return fmt.Errorf("different historical archived unit launcher or profile")
	}
	for _, key := range p.Compiler.keys() {
		pkg := p.Compiler.pkgs[key]
		if pkg == nil || pkg.Type == nil || pkg.Info == nil {
			return fmt.Errorf("missing historical unit source owner")
		}
		for _, imp := range pkg.Type.Imports() {
			if imp.Path() == "testing" && (!p.testingOwnsStandardImport(pkg.Type, imp) || pkg.Type.Path() != u.base && pkg.Type.Path() != u.external) {
				return fmt.Errorf("unverified historical unit testing owner")
			}
		}
		// Only the canonical T type and direct serial reporting methods
		// are covered. In particular, timing, parallelism, subprocesses
		// and first-class method values never acquire this proof.
		allowed := map[*ast.Ident]bool{}
		// Bind the T name only in *testing.T parameter declarations.
		// Each use of a parameter must be a checked receiver or pass
		// directly to the same concrete parameter of a local function.
		// A local interface owns its methods even when dispatch targets T.
		handles := map[*ast.Ident]bool{}
		escaped := false
		for _, file := range pkg.Files {
			for node := range ast.Preorder(file) {
				switch decl := node.(type) {
				case *ast.FuncDecl:
					if decl.Body != nil {
						historicalTestingParameters(p, pkg.Info, decl.Type, handles)
					}
				case *ast.FuncLit:
					historicalTestingParameters(p, pkg.Info, decl.Type, handles)
					if capturesHistoricalTestingHandle(p, pkg.Info, decl) {
						escaped = true
					}
				}
				call, ok := node.(*ast.CallExpr)
				if !ok || call.Ellipsis.IsValid() {
					continue
				}
				if sig := historicalTestingCallee(pkg, call.Fun); sig != nil {
					for j, arg := range call.Args {
						if j < sig.Params().Len() && testingActualHandle(p, sig.Params().At(j).Type()) {
							if id, ok := ast.Unparen(arg).(*ast.Ident); ok {
								handles[id] = true
							}
						}
					}
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					continue
				}
				selection := pkg.Info.Selections[sel]
				fn, _ := pkg.Info.Uses[sel.Sel].(*types.Func)
				if selection == nil || selection.Kind() != types.MethodVal || selection.Obj() != fn || !testingActualHandle(p, selection.Recv()) || testingCanonicalMethod(p, fn) == nil {
					continue
				}
				switch fn.Name() {
				case "Fatal", "Error", "Log", "Fail", "FailNow":
					for _, arg := range call.Args {
						t := pkg.Info.TypeOf(arg)
						if t == nil {
							return fmt.Errorf("missing historical unit reporting operand")
						}
						// Ordinary call lowering expands a sole non-spread tuple once.
						// Apply the same scalar restriction to every expanded result.
						if tuple, ok := t.(*types.Tuple); ok && len(call.Args) == 1 {
							for i := 0; i < tuple.Len(); i++ {
								if !historicalTestingBasicOperand(tuple.At(i).Type()) {
									return fmt.Errorf("historical unit reporting requires basic operands")
								}
							}
							continue
						}
						if !historicalTestingBasicOperand(t) {
							return fmt.Errorf("historical unit reporting requires basic operands")
						}
					}
					allowed[sel.Sel] = true
					if recv, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
						handles[recv] = true
					}
				}
			}
		}
		for _, file := range pkg.Files {
			for node := range ast.Preorder(file) {
				id, ok := node.(*ast.Ident)
				if !ok || allowed[id] {
					continue
				}
				obj := pkg.Info.Uses[id]
				if obj == nil {
					continue
				}
				if obj.Pkg() == p.TestingPackage && obj != owner.Obj() {
					return fmt.Errorf("historical unit runtime compatibility not proved for testing.%s", obj.Name())
				}
				if !handles[id] && (obj == owner.Obj() || testingActualHandle(p, obj.Type()) || testingActualValue(p, obj.Type())) {
					escaped = true
				}
			}
		}
		if escaped {
			return fmt.Errorf("historical unit testing handle requires a direct checked receiver or concrete parameter")
		}
	}
	return nil
}

// Use the declared signature so instantiating a type parameter as *testing.T
// cannot authorize forwarding through that parameter.
func historicalTestingCallee(pkg *Package, expr ast.Expr) *types.Signature {
	name := genericCallee(expr)
	if name == nil {
		return nil
	}
	fn, _ := pkg.Info.Uses[name].(*types.Func)
	if fn == nil || fn.Pkg() != pkg.Type || fn.Parent() != pkg.Type.Scope() {
		return nil
	}
	if _, bare := ast.Unparen(expr).(*ast.Ident); !bare {
		if _, instantiated := pkg.Info.Instances[name]; !instantiated {
			return nil
		}
	}
	return fn.Type().(*types.Signature)
}

func historicalTestingBasicOperand(t types.Type) bool {
	basic, ok := types.Unalias(t).(*types.Basic)
	return ok && basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
}

// A direct call in a closure can run after the enclosing test returns.
// Admit only the literal's own concrete parameters. Inspect each nested
// literal separately, even when its handle shadows one in an outer scope.
func capturesHistoricalTestingHandle(p *IRProgram, info *types.Info, fn *ast.FuncLit) bool {
	captured := false
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.Ident:
			v, ok := info.Uses[n].(*types.Var)
			if ok && testingActualHandle(p, v.Type()) && (v.Parent() == nil || v.Parent() != info.Scopes[fn.Type]) {
				captured = true
			}
		}
		return !captured
	})
	return captured
}

func historicalTestingParameters(p *IRProgram, info *types.Info, fn *ast.FuncType, allowed map[*ast.Ident]bool) {
	for _, param := range fn.Params.List {
		ptr, ok := ast.Unparen(param.Type).(*ast.StarExpr)
		if !ok || !testingActualHandle(p, info.TypeOf(ptr)) {
			continue
		}
		switch typ := ast.Unparen(ptr.X).(type) {
		case *ast.SelectorExpr:
			allowed[typ.Sel] = true
		case *ast.Ident:
			allowed[typ] = true
		}
	}
}
