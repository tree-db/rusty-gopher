package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"sort"
	"strings"
)

// Seed eligible parser bytes before selection. A strict-reader failure
// only disqualifies that file from this proof. The ordinary parser still
// owns its diagnostics and the loader may apply other input policies.
func (c *Compiler) captureExternalUnitSizeofInputs(owner *Package) {
	stock := c.stockArithmetic
	if stock == nil || c.heapProfileName != heapMode || owner == nil || !owner.Goroot || !owner.Standard ||
		len(owner.XTestGoFiles) == 0 || stock.packageSource[filepath.Join(owner.Dir, "bits.go")] == nil {
		return
	}
	c.externalUnitSizeofInputs = make(map[string][]byte, len(owner.XTestGoFiles))
	for _, name := range owner.XTestGoFiles {
		// The external loader owns the diagnostic for invalid file lists.
		if filepath.Base(name) != name || strings.ContainsAny(name, "/\\") || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(owner.Dir, name)
		raw, err := readParsedOriginalSource(c.root, path)
		if err != nil {
			continue
		}
		c.externalUnitSizeofInputs[path] = raw
	}
}

type externalUnitProofSources struct {
	layoutUses map[*ast.Ident]types.Object
	types      *externalUnitTypeInputs
}

// Preserve original declaration and use facts before root selection prunes
// the checked package. Planning later visits only the retained test roots.
func (c *Compiler) externalUnitSizeofUses(p *Package) *externalUnitProofSources {
	if len(c.externalUnitSizeofInputs) == 0 || p == nil || c.stockArithmetic == nil || c.stockArithmetic.pkg != p.externalOwner {
		return nil
	}
	var uses map[*ast.Ident]types.Object
	for id, obj := range p.Info.Uses {
		var relevant bool
		switch obj := obj.(type) {
		case *types.PkgName:
			relevant = obj.Imported() == types.Unsafe
		case *types.TypeName:
			relevant = obj.IsAlias() && obj.Pkg() == p.Type
		}
		if relevant {
			if uses == nil {
				uses = map[*ast.Ident]types.Object{}
			}
			uses[id] = obj
		}
	}
	return &externalUnitProofSources{uses, newExternalUnitTypeInputs(c, p, c.externalUnitSizeofInputs)}
}

func (c *Compiler) planExternalUnitSizeof(p *Package, sources *externalUnitProofSources) {
	if sources == nil || len(sources.layoutUses) == 0 {
		c.externalUnitSizeofInputs = nil
		return
	}
	// Only an actual import or alias elision requires revalidation.
	// Use the very same bytes that supplied the checked syntax.
	admitted := map[string][]byte{}
	aliasUses := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		path := c.fs.File(file.Pos()).Name()
		if c.externalUnitSizeofInputs[path] == nil {
			continue
		}
		for _, spec := range file.Imports {
			binding := p.Info.PkgNameOf(spec)
			if selectedTestImport(spec) != "unsafe" || binding == nil || binding.Pkg() != p.Type ||
				binding.Imported() != types.Unsafe || binding.Name() == "_" || binding.Name() == "." {
				continue
			}
			if uses, files, ok := c.proveExternalUnitSizeofImport(p, file, binding, sources); ok {
				if p.externalUnitSizeofImports == nil {
					p.externalUnitSizeofImports = map[*ast.ImportSpec]bool{}
				}
				p.externalUnitSizeofImports[spec] = true
				admitted[path] = c.externalUnitSizeofInputs[path]
				maps.Copy(admitted, files)
				for id := range uses {
					aliasUses[id] = true
				}
			}
		}
	}
	c.planExternalUnitSizeofAliases(p, aliasUses, sources.layoutUses, admitted)
	c.externalUnitSizeofInputs = admitted
}

func (c *Compiler) proveExternalUnitSizeofImport(p *Package, file *ast.File, binding *types.PkgName,
	sources *externalUnitProofSources) (map[*ast.Ident]bool, map[string][]byte, bool) {
	proof := sources.types.proof()
	proven := map[*ast.Ident]bool{}
	aliasUses := map[*ast.Ident]bool{}
	for _, root := range c.testFileRoots(p, file) {
		if root.Kind != "unit" || root.decl.Body == nil || !goTestSyntax(root.decl, "T") {
			continue
		}
		ast.Inspect(root.decl.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if id := externalUnitUintSizeof(p.Info, n, binding); id != nil {
					proven[id] = true
					proof.requireSyntax(p.Type, n.Args[0])
					ast.Inspect(n.Args[0], func(arg ast.Node) bool {
						if name, ok := arg.(*ast.Ident); ok {
							if tn, ok := p.Info.Uses[name].(*types.TypeName); ok && tn.IsAlias() && tn.Pkg() == p.Type {
								aliasUses[name] = true
							}
						}
						return true
					})
				}
			}
			return true
		})
	}
	if !proof.ok || len(proven) == 0 {
		return nil, nil, false
	}
	for id, obj := range sources.layoutUses {
		if obj == binding && !proven[id] {
			return nil, nil, false
		}
	}
	return aliasUses, proof.files, true
}

// A private direct uint alias has no Rust declaration when all its original
// uses disappear inside operands of certified, unevaluated Sizeof calls.
func (c *Compiler) planExternalUnitSizeofAliases(p *Package, proven map[*ast.Ident]bool, originalUses map[*ast.Ident]types.Object, admitted map[string][]byte) {
	if len(proven) == 0 {
		return
	}
	elided := map[types.Object]bool{}
	for id := range proven {
		elided[p.Info.Uses[id]] = true
	}
	for id, obj := range originalUses {
		if !proven[id] {
			delete(elided, obj)
		}
	}
	for _, file := range p.Files {
		path := c.fs.File(file.Pos()).Name()
		if c.externalUnitSizeofInputs[path] == nil {
			continue
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				a := spec.(*ast.TypeSpec)
				target, ok := ast.Unparen(a.Type).(*ast.Ident)
				obj, _ := p.Info.Defs[a.Name].(*types.TypeName)
				if !ok || !a.Assign.IsValid() || a.TypeParams != nil || p.Info.Uses[target] != types.Universe.Lookup("uint") ||
					obj == nil || !obj.IsAlias() || obj.Exported() || obj.Name() == "_" || obj.Parent() != p.Type.Scope() || !elided[obj] {
					continue
				}
				if p.externalUnitSizeofAliases == nil {
					p.externalUnitSizeofAliases = map[*ast.TypeSpec]bool{}
				}
				p.externalUnitSizeofAliases[a] = true
				admitted[path] = c.externalUnitSizeofInputs[path]
			}
		}
	}
}

// The ordinary emitter already lowers checked uintptr constants, including
// enclosing constant expressions, without evaluating the arguments.
func externalUnitUintSizeof(info *types.Info, call *ast.CallExpr, binding *types.PkgName) *ast.Ident {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || info.Uses[sel.Sel] != types.Unsafe.Scope().Lookup("Sizeof") {
		return nil
	}
	qualifier, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok || info.Uses[qualifier] != binding {
		return nil
	}
	arg := call.Args[0]
	operandType := info.TypeOf(arg)
	result := info.Types[call]
	if !types.Identical(operandType, types.Typ[types.Uint]) ||
		!types.Identical(result.Type, types.Typ[types.Uintptr]) || result.Value == nil || result.Value.Kind() != constant.Int {
		return nil
	}
	layout := abiSizePlan{}
	width, exact := constant.Int64Val(result.Value)
	if !exact || width != layout.value(operandType) || width != layout.value(result.Type) {
		return nil
	}
	safe := true
	ast.Inspect(arg, func(n ast.Node) bool {
		if !safe {
			return false
		}
		switch n := n.(type) {
		case *ast.StarExpr, *ast.FuncLit:
			safe = false
		case *ast.UnaryExpr:
			safe = n.Op != token.AND
		case *ast.SelectorExpr:
			// A promoted field or method can cross a pointer without
			// any explicit dereference in the syntax. An addressable
			// value can also supply &x for a pointer-receiver call.
			if selection := info.Selections[n]; selection != nil {
				safe = !selection.Indirect()
				if method, ok := selection.Obj().(*types.Func); ok {
					sig := method.Signature()
					_, pointer := types.Unalias(sig.Recv().Type()).(*types.Pointer)
					safe = safe && !pointer
				}
			} else {
				// Only a qualified identifier legitimately lacks a selection.
				id, _ := n.X.(*ast.Ident)
				_, safe = info.Uses[id].(*types.PkgName)
			}
		}
		if expr, ok := n.(ast.Expr); ok {
			if t := info.TypeOf(expr); t != nil {
				switch t := t.Underlying().(type) {
				case *types.Pointer:
					safe = false
				case *types.Basic:
					safe = safe && t.Kind() != types.UnsafePointer
				}
			}
		}
		return safe
	})
	if !safe {
		return nil
	}
	return qualifier
}

func (c *Compiler) checkExternalUnitSizeofInputs() error {
	paths := make([]string, 0, len(c.externalUnitSizeofInputs))
	for path := range c.externalUnitSizeofInputs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		raw, err := readParsedOriginalSource(c.root, path)
		if err != nil || !bytes.Equal(raw, c.externalUnitSizeofInputs[path]) {
			rel, _ := filepath.Rel(c.root, path)
			return fmt.Errorf("external unit layout input changed after capture: %s", filepath.ToSlash(rel))
		}
	}
	return nil
}
