package compiler

import (
	"go/ast"
	"go/types"
	"strconv"
)

// This record is only a physical startup import prospect. The retained
// map snapshot and comparator are the same original ones owned by the
// native Encoder; nothing here confirms a Writer or a recoverable edge.
type nativeEncoderSortProspect struct {
	compiler *Compiler
	fmt      *nativeEncoderFallbackFmtProspect
	pkg      *Package
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	snapshot *closedEncoderMapSnapshot
}

func (q *nativeEncoderSortProspect) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c != nil && q.compiler == c && p != nil && p == q.pkg && q.file == f &&
		im != nil && im == q.spec && checkedInitImport(p, im) == q.binding && q.snapshot != nil &&
		q.fmt != nil && q.fmt.owns(c, p, f, q.fmt.spec) && q.fmt.domain.mapSnapshot == q.snapshot &&
		q.fmt.domain.required[q.snapshot.sortCall] == encoderEdgeCallback
}

func (c *Compiler) prepareNativeEncoderSortProspect(format *nativeEncoderFallbackFmtProspect) *nativeEncoderSortProspect {
	if c == nil || format == nil || !format.owns(c, format.pkg, format.file, format.spec) ||
		!c.standardSortFind || c.pkgs["sort"] != nil || c.closedPackageInit != nil ||
		c.rustLayout != nil || c.stdlibCallAudit != nil {
		return nil
	}
	p, file, domain := format.pkg, format.file, format.domain
	site := domain.mapSnapshot
	if site == nil || site.function == nil || site.function.Pkg() != p.Type || site.sortCall == nil ||
		site.sortRole == nil || site.sortRole.data == nil || site.sortRole.less == nil ||
		domain.required[site.sortCall] != encoderEdgeCallback || !c.exactIndexedSortSlice(p, site.sortCall) {
		return nil
	}
	fn := c.standardImportedFunc(p, site.sortCall)
	if !nativeEncoderValueSortSignature(fn) {
		return nil
	}
	var proof *nativeEncoderSortProspect
	for _, im := range file.Imports {
		bind := checkedEncoderValueSortBinding(p, file, im, site, fn)
		if bind == nil {
			continue
		}
		if proof != nil {
			return nil
		}
		proof = &nativeEncoderSortProspect{compiler: c, fmt: format, pkg: p, file: file, spec: im, binding: bind, snapshot: site}
	}
	if proof == nil || !pinnedStartupLexicalSort(c.heapGoRoot) {
		return nil
	}
	return proof
}

func nativeEncoderValueSortSignature(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "sort" || fn.Name() != "Slice" ||
		fn.Origin() != fn || fn.Pkg().Scope().Lookup("Slice") != fn {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 0 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) {
		return false
	}
	less, _ := sig.Params().At(1).Type().(*types.Signature)
	if less == nil || less.Recv() != nil || less.Variadic() || less.Params().Len() != 2 || less.Results().Len() != 1 {
		return false
	}
	return types.Identical(less.Params().At(0).Type(), types.Typ[types.Int]) &&
		types.Identical(less.Params().At(1).Type(), types.Typ[types.Int]) &&
		types.Identical(less.Results().At(0).Type(), types.Typ[types.Bool])
}

func checkedEncoderValueSortBinding(p *Package, f *ast.File, im *ast.ImportSpec,
	site *closedEncoderMapSnapshot, fn *types.Func,
) *types.PkgName {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || im == nil || im.Path == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") ||
		site == nil || site.sortRole == nil || !nativeEncoderValueSortSignature(fn) {
		return nil
	}
	path, err := strconv.Unquote(im.Path.Value)
	bind := checkedInitImport(p, im)
	if err != nil || path != "sort" || bind == nil || bind.Pkg() != p.Type || bind.Imported() != fn.Pkg() {
		return nil
	}
	member := false
	for _, spec := range f.Imports {
		member = member || spec == im
	}
	call := site.sortCall
	if !member || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		logicalID(p.Info, call.Args[0], false) != site.sortRole.data || ast.Unparen(call.Args[1]) != site.sortRole.less {
		return nil
	}
	selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if selector == nil || p.Info.Selections[selector] != nil || p.Info.Uses[selector.Sel] != fn {
		return nil
	}
	base, _ := ast.Unparen(selector.X).(*ast.Ident)
	if base == nil || p.Info.Uses[base] != bind {
		return nil
	}
	inFile := false
	for n := range ast.Preorder(f) {
		inFile = inFile || n == call
	}
	if !inFile {
		return nil
	}
	for id, obj := range p.Info.Uses {
		if obj == bind && id != base {
			return nil
		}
	}
	return bind
}
