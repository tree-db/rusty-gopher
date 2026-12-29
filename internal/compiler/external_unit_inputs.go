package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"path/filepath"
	"sort"
	"strings"
)

// Seed eligible parser bytes before selection. A strict-reader failure
// only disqualifies that file from this proof. The ordinary parser still
// owns its diagnostics and the loader may apply other input policies.
func (c *Compiler) captureExternalUnitInputs(owner *Package) {
	c.captureExternalUnitSelection(owner, true)
}

func (c *Compiler) captureExternalUnitSelection(owner *Package, strict bool) {
	stock := c.stockArithmetic
	if stock == nil || owner == nil || !owner.Goroot || !owner.Standard ||
		len(owner.XTestGoFiles) == 0 || stock.packageSource[filepath.Join(owner.Dir, "bits.go")] == nil {
		return
	}
	if strict {
		c.externalUnitCandidates = make(map[string][]byte, len(owner.XTestGoFiles))
	}
	c.externalUnitSelection = newExternalUnitSelection(c.root, owner.GoPackage)
	for _, name := range owner.XTestGoFiles {
		// The external loader owns the diagnostic for invalid file lists.
		if filepath.Base(name) != name || strings.ContainsAny(name, "/\\") || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(owner.Dir, name)
		if !strict {
			c.externalUnitSelection.fallback[path] = true
			continue
		}
		raw, err := readParsedOriginalSource(c.root, path)
		if err != nil {
			c.externalUnitSelection.fallback[path] = true
			continue
		}
		c.externalUnitCandidates[path] = raw
	}
}

// Parsing and the manifest share this snapshot. Recovery separately retains
// just the subset whose identity it must recheck before publication.
func (c *Compiler) arithmeticParserSource(path string) ([]byte, bool) {
	if c.stockArithmetic != nil {
		if raw, ok := c.stockArithmetic.packageSource[path]; ok {
			return raw, true
		}
	}
	raw, ok := c.externalUnitCandidates[path]
	return raw, ok
}

func (c *Compiler) checkExternalUnitInputs() error {
	paths := make([]string, 0, len(c.externalUnitInputs))
	for path := range c.externalUnitInputs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		raw, err := readParsedOriginalSource(c.root, path)
		if err != nil || !bytes.Equal(raw, c.externalUnitInputs[path]) {
			rel, _ := filepath.Rel(c.root, path)
			return fmt.Errorf("external unit input changed after capture: %s", filepath.ToSlash(rel))
		}
	}
	if err := c.recheckExternalUnitSelection(); err != nil {
		return err
	}
	if c.externalStringsFolded {
		return c.recheckExternalStrings()
	}
	return nil
}

// Recovery replaces a checked defer, including constant comparisons and
// formatted diagnostics. Follow the declarations actually used by that
// observer. In particular the value of a typed constant still depends on its
// initializer, even though the type alone can be proved from its annotation.
func (c *Compiler) externalObserverSources(p *Package, root *ast.FuncDecl, inputs map[string][]byte) bool {
	if p == nil || p.Type == nil || p.Info == nil || root == nil {
		return false
	}
	return c.externalUnitBodySources(p, p.Info.Uses, inputs, root)
}

// Index the original declarations once, before test selection can prune
// syntax or use facts. The layout proof continues to use type syntax only.
func (c *Compiler) indexExternalUnitDecls(p *Package) {
	if c.externalUnitDecls == nil {
		c.externalUnitDecls = map[types.Object]ast.Node{}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					c.externalUnitDecls[p.Info.Defs[d.Name]] = d
				case *ast.GenDecl:
					var init *ast.ValueSpec
					for _, s := range d.Specs {
						switch spec := s.(type) {
						case *ast.TypeSpec:
							c.externalUnitDecls[p.Info.Defs[spec.Name]] = spec
						case *ast.ValueSpec:
							// An empty const spec repeats the preceding expression list.
							if init == nil || spec.Type != nil || len(spec.Values) > 0 {
								init = spec
							}
							for _, name := range spec.Names {
								c.externalUnitDecls[p.Info.Defs[name]] = init
							}
						}
					}
				}
			}
		}
	}
}

// Both recovery and callable proofs consume values, including helper
// bodies and initializers. Visit each checked declaration once per proof.
func (c *Compiler) externalUnitBodySources(p *Package, uses map[*ast.Ident]types.Object, inputs map[string][]byte, work ...ast.Node) bool {
	c.indexExternalUnitDecls(p)
	seen := map[ast.Node]bool{}
	for len(work) > 0 {
		node := work[len(work)-1]
		work = work[:len(work)-1]
		path := c.fs.File(node.Pos()).Name()
		raw := c.externalUnitCandidates[path]
		if raw == nil {
			return false
		}
		inputs[path] = raw
		valid := true
		ast.Inspect(node, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !valid || !ok {
				return valid
			}
			obj := uses[id]
			if obj == nil || obj.Pkg() != p.Type {
				return true
			}
			if fn, ok := obj.(*types.Func); ok {
				obj = fn.Origin()
			} else if obj.Parent() != p.Type.Scope() {
				return true
			}
			decl := c.externalUnitDecls[obj]
			if decl == nil {
				valid = false
				return false
			}
			if !seen[decl] {
				seen[decl] = true
				work = append(work, decl)
			}
			// The variable declaration supplies only the zero value.
			// Include the initializer proved for this exact variable,
			// and follow its own checked uses, including seed constants.
			if v, ok := obj.(*types.Var); ok {
				if fn, folded := p.externalUnitInitializer(v); folded {
					if fn == nil || !p.externalInitDecls[fn] {
						valid = false
						return false
					}
					if !seen[fn] {
						seen[fn] = true
						work = append(work, fn)
					}
				}
			}
			return true
		})
		if !valid {
			return false
		}
	}
	return true
}

func (p *Package) externalUnitInitializer(v *types.Var) (*ast.FuncDecl, bool) {
	if table := p.externalTables[v]; table != nil {
		return table.decl, true
	}
	plan, ok := p.externalStringInits[v]
	return plan.decl, ok
}

func (c *Compiler) retainExternalUnitInputs(inputs map[string][]byte) {
	if c.externalUnitInputs == nil {
		c.externalUnitInputs = map[string][]byte{}
	}
	maps.Copy(c.externalUnitInputs, inputs)
	maps.Copy(c.externalUnitInputs, c.stockArithmetic.packageSource)
	// External-only suites can use the same arithmetic panic semantics
	// without a rebuilt runtime/testing SDK receipt.
	maps.Copy(c.externalUnitInputs, c.stockArithmetic.runtimeSource)
}
