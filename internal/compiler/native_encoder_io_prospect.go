package compiler

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// This describes only the type-only stock io binding of the same
// original Encoder Writer. It does not install a Writer, mark panic
// edges or confer any io execution capability.
type nativeEncoderIOProspect struct {
	compiler *Compiler
	root     string
	pkg      *Package
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	owners   *closedEncoderWriterPlan
}

func (q *nativeEncoderIOProspect) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c != nil && p != nil && p.Info != nil && im != nil &&
		q.compiler == c && q.root == c.heapGoRoot && c.heapProfileName == heapMode &&
		q.pkg == p && q.file == f && q.spec == im && q.binding == checkedInitImport(p, im) &&
		q.owners != nil && q.owners.owner != nil && q.owners.owner.Obj().Pkg() == p.Type
}

func (c *Compiler) prepareNativeEncoderIOProspect(p *Package, owners *closedEncoderWriterPlan) *nativeEncoderIOProspect {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || owners == nil || owners.owner == nil ||
		owners.owner.Obj().Pkg() != p.Type || len(owners.boxes) == 0 || len(owners.calls) == 0 ||
		c.pkgs["io"] != nil || !c.stockRegularReadIO || c.closedPackageInit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		c.rustLayout != nil || c.stdlibCallAudit != nil {
		return nil
	}
	var out *nativeEncoderIOProspect
	for i, f := range p.Files {
		if !c.explicitInitSelectedFile(p, i, f) {
			return nil
		}
		for _, im := range f.Imports {
			b := checkedNativeEncoderIOBinding(p, f, im, owners)
			if b == nil {
				continue
			}
			if out != nil {
				return nil
			}
			out = &nativeEncoderIOProspect{
				compiler: c, root: c.heapGoRoot, pkg: p, file: f, spec: im, binding: b, owners: owners,
			}
		}
	}
	if out == nil || !pinnedNativeEncoderIOSources(c.heapGoRoot) {
		return nil
	}
	return out
}

func checkedNativeEncoderIOBinding(p *Package, f *ast.File, im *ast.ImportSpec, owners *closedEncoderWriterPlan) *types.PkgName {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || im == nil || im.Path == nil ||
		owners == nil || owners.owner == nil || owners.writer == nil || owners.owner.Obj().Pkg() != p.Type ||
		encoderWriterInterface(owners.writer.Type()) == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	path, err := strconv.Unquote(im.Path.Value)
	bind := checkedInitImport(p, im)
	if err != nil || path != "io" || bind == nil || bind.Pkg() != p.Type || bind.Imported() == nil ||
		bind.Imported().Path() != path {
		return nil
	}
	member := false
	for _, spec := range f.Imports {
		member = member || spec == im
	}
	if !member {
		return nil
	}
	parents := parentNodes(f)
	needed := map[string]bool{"Writer": true, "ByteWriter": true, "StringWriter": true}
	uses := 0
	for raw := range ast.Preorder(f) {
		id, _ := raw.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != bind {
			continue
		}
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || p.Info.Selections[sel] != nil {
			return nil
		}
		obj, _ := p.Info.Uses[sel.Sel].(*types.TypeName)
		if obj == nil || !needed[obj.Name()] || obj.Pkg() != bind.Imported() ||
			bind.Imported().Scope().Lookup(obj.Name()) != obj || obj.IsAlias() ||
			!types.Identical(p.Info.TypeOf(sel), obj.Type()) {
			return nil
		}
		embedded, _ := parents[sel].(*ast.Field)
		list, _ := parents[embedded].(*ast.FieldList)
		iface, _ := parents[list].(*ast.InterfaceType)
		field, _ := parents[iface].(*ast.Field)
		if embedded == nil || embedded.Type != sel || len(embedded.Names) != 0 || embedded.Tag != nil ||
			list == nil || iface == nil || iface.Methods != list || field == nil || field.Type != iface ||
			len(field.Names) != 1 || p.Info.Defs[field.Names[0]] != owners.writer ||
			!types.Identical(p.Info.TypeOf(iface), owners.writer.Type()) {
			return nil
		}
		fields, _ := parents[field].(*ast.FieldList)
		record, _ := parents[fields].(*ast.StructType)
		decl, _ := parents[record].(*ast.TypeSpec)
		if fields == nil || record == nil || record.Fields != fields || decl == nil ||
			decl.Type != record || p.Info.Defs[decl.Name] != owners.owner.Obj() {
			return nil
		}
		delete(needed, obj.Name())
		uses++
	}
	if len(needed) != 0 {
		return nil
	}
	for _, obj := range p.Info.Uses {
		if obj == bind {
			uses--
		}
	}
	if uses != 0 {
		return nil
	}
	return bind
}

func pinnedNativeEncoderIOSources(root string) bool {
	dir := filepath.Join(root, "src", "io")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	count, children := 0, 0
	for _, entry := range entries {
		if entry.IsDir() && (entry.Name() == "fs" || entry.Name() == "ioutil") {
			children++
			continue // separate packages, not part of the physical io binding
		}
		if !entry.Type().IsRegular() {
			return false
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		switch entry.Name() {
		case "io.go", "multi.go", "pipe.go":
			count++
		default:
			return false
		}
	}
	return count == 3 && children == 2 && pinnedStartupIOTypeSources(root)
}

// Join the physical, type-only io binding to the same complete Encoder
// writer that will actually emit its three embedded methods. A selected
// initializer can census the binding early, but never treat that source
// prospect as a finished Writer or an independent io execution grant.
func (q *nativeEncoderIOProspect) withWriter(c *Compiler, init *closedPackageInitPlan,
	w *closedEncoderWriterEmission,
) *closedEncoderWriterEmission {
	if q == nil || c == nil || q.compiler != c || init == nil || init.stockTestOnly ||
		w == nil || w.p != q.pkg || w.owners != q.owners || w.init != init ||
		w.panics == nil || w.panics.owners != w.owners || w.panics.preview != w.preview ||
		!w.panics.complete() || w.encoderIOBinding != nil || !q.owns(c, q.pkg, q.file, q.spec) ||
		checkedNativeEncoderIOBinding(q.pkg, q.file, q.spec, q.owners) != q.binding ||
		c.pkgs["io"] != nil || !c.stockRegularReadIO || c.heapProfileName != heapMode || c.heapClasses == "" ||
		!pinnedNativeEncoderIOSources(q.root) {
		return nil
	}
	joined := *w
	joined.encoderIOBinding = q
	return &joined
}

func (q *nativeEncoderIOProspect) matchesFinalWriter(c *Compiler, init *closedPackageInitPlan,
	w *closedEncoderWriterEmission,
) bool {
	return q != nil && c != nil && q.compiler == c && init != nil && !init.stockTestOnly &&
		w != nil && w.encoderIOBinding == q && w.p == q.pkg && w.owners == q.owners && w.init == init &&
		w.panics != nil && w.panics.owners == w.owners && w.panics.preview == w.preview && w.panics.complete() &&
		q.owns(c, q.pkg, q.file, q.spec) && checkedNativeEncoderIOBinding(q.pkg, q.file, q.spec, q.owners) == q.binding &&
		c.pkgs["io"] == nil && c.stockRegularReadIO && c.heapProfileName == heapMode && c.heapClasses != ""
}
