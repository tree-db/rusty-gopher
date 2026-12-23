package compiler

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// A diagnostic-only claim for the exact fmt binding in a genuinely
// planned Encoder/Preview. It proves no residual payloads, formatter
// execution, Go panic ABI, Writer completion, or permission to emit.
type nativeEncoderFallbackFmtProspect struct {
	compiler *Compiler
	root     string
	pkg      *Package
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	call     *ast.CallExpr
	domain   *closedEncoderGoPanicDomain
}

func (q *nativeEncoderFallbackFmtProspect) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c != nil && p != nil && p.Info != nil && im != nil &&
		q.compiler == c && c.heapGoRoot == q.root && c.heapProfileName == heapMode &&
		q.pkg == p && q.file == f && q.spec == im && q.binding == checkedInitImport(p, im) &&
		q.domain != nil && q.domain.required[q.call] == encoderEdgeNative
}

func (c *Compiler) prepareNativeEncoderFallbackFmtProspect(order []*Package,
	owners *closedEncoderWriterPlan) *nativeEncoderFallbackFmtProspect {
	if c == nil || owners == nil || owners.owner == nil || !c.standardFmtErrors || c.pkgs["fmt"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		c.rustLayout != nil || c.stdlibCallAudit != nil || c.closedPackageInit != nil {
		return nil
	}
	p := c.selectedInitPackage(owners.owner.Obj().Pkg())
	if p == nil || p.Info == nil {
		return nil
	}
	selected := false
	for _, candidate := range order {
		selected = selected || candidate == p
	}
	if !selected {
		return nil
	}
	var preview *encoderPreviewPlan
	for i, f := range p.Files {
		if !c.explicitInitSelectedFile(p, i, f) {
			return nil
		}
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if ready := planEncoderPreview(p, d, owners); ready != nil {
				if preview != nil {
					return nil
				}
				preview = ready
			}
		}
	}
	domain := planClosedEncoderGoPanicDomain(p, owners, preview)
	if domain == nil || domain.fallback == nil || len(domain.fallback.Args) != 1 {
		return nil
	}
	format, _ := ast.Unparen(domain.fallback.Args[0]).(*ast.CallExpr)
	if format == nil || domain.required[format] != encoderEdgeNative {
		return nil
	}
	fn := c.standardImportedFunc(p, format)
	if !nativeEncoderFallbackFmtSignature(fn) {
		return nil
	}
	var out *nativeEncoderFallbackFmtProspect
	for _, f := range p.Files {
		for _, im := range f.Imports {
			b := checkedEncoderFallbackFmtBinding(p, f, im, format, fn)
			if b == nil {
				continue
			}
			if out != nil {
				return nil
			}
			out = &nativeEncoderFallbackFmtProspect{
				compiler: c, root: c.heapGoRoot, pkg: p, file: f, spec: im, binding: b,
				call: format, domain: domain,
			}
		}
	}
	if out == nil || !pinnedNativeEncoderFallbackFmtSources(c.heapGoRoot) {
		return nil
	}
	return out
}

func nativeEncoderFallbackFmtSignature(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Origin() != fn ||
		fn.Pkg().Scope().Lookup("Sprintf") != fn {
		return false
	}
	sig := fn.Type().(*types.Signature)
	str := types.Typ[types.String]
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || !sig.Variadic() || sig.Params().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), str) || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), str) {
		return false
	}
	slice, _ := sig.Params().At(1).Type().(*types.Slice)
	return slice != nil && exactRecursiveEmptyInterface(slice.Elem())
}

func checkedEncoderFallbackFmtBinding(p *Package, f *ast.File, im *ast.ImportSpec,
	format *ast.CallExpr, fn *types.Func) *types.PkgName {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || im == nil || im.Path == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") ||
		format == nil || len(format.Args) != 2 || format.Ellipsis.IsValid() || !nativeEncoderFallbackFmtSignature(fn) {
		return nil
	}
	path, err := strconv.Unquote(im.Path.Value)
	bind := checkedInitImport(p, im)
	if err != nil || path != "fmt" || bind == nil || bind.Pkg() != p.Type || bind.Imported() != fn.Pkg() {
		return nil
	}
	member := false
	for _, spec := range f.Imports {
		member = member || spec == im
	}
	selector, _ := format.Fun.(*ast.SelectorExpr)
	if !member || selector == nil || p.Info.Selections[selector] != nil || p.Info.Uses[selector.Sel] != fn {
		return nil
	}
	base, _ := selector.X.(*ast.Ident)
	if base == nil || p.Info.Uses[base] != bind {
		return nil
	}
	inFile := false
	for n := range ast.Preorder(f) {
		inFile = inFile || n == format
	}
	if !inFile {
		return nil
	}
	for id, obj := range p.Info.Uses {
		if obj == bind && id != base {
			return nil // don't pass an unchecked formatter or other fmt use
		}
	}
	return bind
}

// The existing pinned formatter verifier authenticates contents. The
// diagnostic uses the exact complete production inventory as well.
func pinnedNativeEncoderFallbackFmtSources(root string) bool {
	dir := filepath.Join(root, "src", "fmt")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	count := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			return false
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		switch entry.Name() {
		case "doc.go", "errors.go", "format.go", "print.go", "scan.go":
			count++
		default:
			return false
		}
	}
	return count == 5 && pinnedBorrowedFormatSources(root)
}
