package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

// Admit only an exact physical import whose mutable stock alphabet handles
// cannot be reached except by the existing direct, read-only emitters. This
// is not a package-name startup exception.
func (c *Compiler) checkedStartupBase64Import(p *Package, f *ast.File, index int, im *ast.ImportSpec) bool {
	return c != nil && p != nil && p.ForTest == "" && !c.testOnly[p.ImportPath] &&
		c.stockBase64 && c.pkgs[base64Path] == nil && c.heapProfileName == heapMode &&
		c.heapClasses != "" && filepath.IsAbs(c.heapGoRoot) &&
		c.explicitInitSelectedFile(p, index, f) && (Emitter{c: c, p: p}).checkedStartupBase64Uses(f, im) &&
		pinnedStartupBase64(c.heapGoRoot)
}

func (e Emitter) checkedStartupBase64Uses(f *ast.File, im *ast.ImportSpec) bool {
	p := e.p
	if p == nil || p.Type == nil || p.Info == nil || f == nil || im == nil {
		return false
	}
	bind := p.Info.PkgNameOf(im)
	if bind == nil || bind.Pkg() != p.Type || bind.Imported() == nil || bind.Imported().Path() != base64Path ||
		bind.Name() == "." || bind.Name() == "_" {
		return false
	}
	physical := false
	for _, spec := range f.Imports {
		physical = physical || spec == im
	}
	if !physical {
		return false
	}
	allowed := map[*ast.Ident]bool{}
	collectBase64StdPadding(p, f, allowed)
	for _, raw := range f.Decls {
		d, _ := raw.(*ast.FuncDecl)
		if d == nil || d.Body == nil || d.Name.Name == "init" {
			continue
		}
		fn, _ := p.Info.Defs[d.Name].(*types.Func)
		if fn == nil {
			return false
		}
		sig, _ := fn.Type().(*types.Signature)
		if sig == nil || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
			continue
		}
		ast.Inspect(d.Body, func(n ast.Node) bool {
			if _, nested := n.(*ast.FuncLit); nested {
				return false
			}
			if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			call, _ := n.(*ast.CallExpr)
			if call == nil {
				return true
			}
			receiver, site := fixedBase64Site(p, call)
			if receiver != nil && (site == (base64Site{}) || site == (base64Site{decode: true, rawStandard: true})) {
				if id, _ := ast.Unparen(receiver.X).(*ast.Ident); id != nil && p.Info.Uses[id] == bind {
					allowed[id] = true
				}
			}
			return true
		})
	}
	count := 0
	for id, object := range p.Info.Uses {
		if object != bind {
			continue
		}
		if !allowed[id] {
			return false
		}
		count++
	}
	return count != 0
}

func pinnedStartupBase64(root string) bool {
	dir := filepath.Join(root, "src", filepath.FromSlash(base64Path))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	const sourceBytes = 18294 // exact Go 1.26.3 base64.go
	found := false
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".s") {
			continue
		}
		info, err := entry.Info()
		if found || name != "base64.go" || err != nil || !info.Mode().IsRegular() || info.Size() != sourceBytes {
			return false
		}
		found = true
	}
	if !found {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "base64.go"))
	return err == nil && len(raw) == sourceBytes && fmt.Sprintf("%x", sha256.Sum256(raw)) == base64SourceSHA
}
