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
		for _, file := range pkg.Files {
			for node := range ast.Preorder(file) {
				call, ok := node.(*ast.CallExpr)
				if !ok || call.Ellipsis.IsValid() {
					continue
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
						basic, ok := types.Unalias(t).(*types.Basic)
						if !ok || basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) == 0 {
							return fmt.Errorf("historical unit reporting requires basic operands")
						}
					}
					allowed[sel.Sel] = true
				}
			}
		}
		for _, file := range pkg.Files {
			for node := range ast.Preorder(file) {
				id, ok := node.(*ast.Ident)
				if !ok || allowed[id] {
					continue
				}
				if obj := pkg.Info.Uses[id]; obj != nil && obj.Pkg() == p.TestingPackage && obj != owner.Obj() {
					return fmt.Errorf("historical unit runtime compatibility not proved for testing.%s", obj.Name())
				}
			}
		}
	}
	return nil
}
