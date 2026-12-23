package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// The original core string-returning marshaler is not Preview. Its
// actual fresh Builder is encoded through the same closed encoder
// method and read only at the original terminal String call. This
// ticket lends that body to the actual nominal error renderers.
type nativeCoreJSONMarshalSource struct {
	pkg *Package
	file *ast.File
	decl *ast.FuncDecl
	fn *types.Func
	owner *closedEncoderWriterPlan
	preview *encoderPreviewPlan
	builder *types.Var
	literal *ast.CompositeLit
	encode, result *ast.CallExpr
	builderBinding *types.PkgName
}

func prepareNativeCoreJSONMarshal(p *Package, d *ast.FuncDecl,
	owners *closedEncoderWriterPlan, preview *encoderPreviewPlan,
) *nativeCoreJSONMarshalSource {
	if p == nil || p.Type == nil || p.Info == nil || d == nil || d.Recv != nil ||
		d.Body == nil || len(d.Body.List) != 3 || owners == nil || owners.owner == nil ||
		owners.owner.Obj().Pkg() != p.Type || preview == nil || preview.encode == nil {
		return nil
	}
	info, b := p.Info, d.Body.List
	fn, _ := info.Defs[d.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Exported() || fn.Parent() != p.Type.Scope() ||
		fn.Origin() != fn {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	anyType := types.Universe.Lookup("any").Type()
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), anyType) ||
		sig.Results().Len() != 1 || sig.Results().At(0).Type() != types.Typ[types.String] {
		return nil
	}
	decl, _ := b[0].(*ast.DeclStmt)
	if decl == nil {
		return nil
	}
	gen, _ := decl.Decl.(*ast.GenDecl)
	if gen == nil || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	slot, _ := gen.Specs[0].(*ast.ValueSpec)
	if slot == nil || len(slot.Names) != 1 || len(slot.Values) != 0 || slot.Type == nil {
		return nil
	}
	cell, _ := info.Defs[slot.Names[0]].(*types.Var)
	if cell == nil {
		return nil
	}
	stock := canonicalEncoderForeignType(cell.Type(), "strings", "Builder")
	qualified, _ := ast.Unparen(slot.Type).(*ast.SelectorExpr)
	if stock == nil || qualified == nil || info.Selections[qualified] != nil ||
		!info.Types[qualified].IsType() || info.Uses[qualified.Sel] != stock.Obj() {
		return nil
	}
	var binding *types.PkgName
	if id, _ := ast.Unparen(qualified.X).(*ast.Ident); id != nil {
		binding, _ = info.Uses[id].(*types.PkgName)
	}
	if binding == nil || binding.Pkg() != p.Type || binding.Imported() != stock.Obj().Pkg() {
		return nil
	}
	run, _ := b[1].(*ast.ExprStmt)
	end, _ := b[2].(*ast.ReturnStmt)
	if run == nil || end == nil || len(end.Results) != 1 {
		return nil
	}
	encode, result := previewCall(run.X), previewCall(end.Results[0])
	if encode == nil || len(encode.Args) != 1 ||
		previewID(info, encode.Args[0], false) != sig.Params().At(0) ||
		result == nil || len(result.Args) != 0 || info.TypeOf(result) != types.Typ[types.String] {
		return nil
	}
	encoder, _ := ast.Unparen(encode.Fun).(*ast.SelectorExpr)
	previewMethod, _ := ast.Unparen(preview.encode.Fun).(*ast.SelectorExpr)
	terminal, _ := ast.Unparen(result.Fun).(*ast.SelectorExpr)
	if encoder == nil || previewMethod == nil || terminal == nil ||
		previewID(info, terminal.X, false) != cell {
		return nil
	}
	chosen, expected := info.Selections[encoder], info.Selections[previewMethod]
	read := info.Selections[terminal]
	canonicalString := types.NewMethodSet(types.NewPointer(stock)).Lookup(nil, "String")
	if chosen == nil || expected == nil || chosen.Kind() != types.MethodVal ||
		chosen.Obj() != expected.Obj() || len(chosen.Index()) != 1 ||
		!types.Identical(chosen.Recv(), types.NewPointer(owners.owner)) ||
		read == nil || canonicalString == nil || read.Kind() != types.MethodVal ||
		read.Obj() != canonicalString.Obj() || len(read.Index()) != 1 ||
		!types.Identical(read.Recv(), stock) {
		return nil
	}
	addr, _ := ast.Unparen(encoder.X).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 1 || !types.Identical(info.TypeOf(lit), owners.owner) {
		return nil
	}
	box := owners.boxes[lit]
	builderAddr, _ := ast.Unparen(box.expression).(*ast.UnaryExpr)
	if box.family != encoderWriterBuilder || box.concrete != stock || builderAddr == nil ||
		builderAddr.Op != token.AND || previewID(info, builderAddr.X, false) != cell {
		return nil
	}
	// Same Builder allocation, one exclusive address into the actual
	// closed Writer and one terminal method. No other aliases or effects.
	for id, obj := range info.Uses {
		if obj == cell && id != ast.Unparen(builderAddr.X) && id != ast.Unparen(terminal.X) ||
			obj == sig.Params().At(0) && id != ast.Unparen(encode.Args[0]) {
			return nil
		}
	}
	var file *ast.File
	for _, f := range p.Files {
		for _, node := range f.Decls {
			if node == d {
				if file != nil {
					return nil
				}
				file = f
			}
		}
	}
	if file == nil {
		return nil
	}
	return &nativeCoreJSONMarshalSource{p, file, d, fn, owners, preview, cell, lit, encode, result, binding}
}

type preparedNativeCoreJSONMarshal struct {
	source *nativeCoreJSONMarshalSource
	compiler *Compiler
	init *closedPackageInitPlan
	writer *closedEncoderWriterEmission
	builder *preparedNativeStartupBuilder
}

func (q *nativeCoreJSONMarshalSource) afterStartup(c *Compiler, init *closedPackageInitPlan,
	writer *closedEncoderWriterEmission, builder *preparedNativeStartupBuilder,
) *preparedNativeCoreJSONMarshal {
	if q == nil || c == nil || init == nil || init.stockTestOnly || c.closedPackageInit != init ||
		writer == nil || c.closedEncoderWriterEmission != writer || writer.init != init ||
		writer.p != q.pkg || writer.owners != q.owner || writer.preview != q.preview ||
		!writer.panics.complete() || !c.ordinaryAnyPackages[q.pkg.Type] ||
		!c.ordinaryAnyCollectionPackages[q.pkg.Type] || builder == nil ||
		builder.writer != q.owner || builder.file != q.file || builder.binding != q.builderBinding ||
		!builder.owns(c, q.pkg, q.file, builder.spec) || !builder.matchesWriter(writer) ||
		!c.usesStringBuilder || !c.usesStringBuilderText {
		return nil
	}
	return &preparedNativeCoreJSONMarshal{q, c, init, writer, builder}
}

func (q *preparedNativeCoreJSONMarshal) matches(c *Compiler, init *closedPackageInitPlan, p *Package) bool {
	return q != nil && q.source != nil && c != nil && q.compiler == c && q.init == init &&
		p != nil && p == q.source.pkg && q.writer != nil && q.builder != nil &&
		init != nil && c.closedPackageInit == init && c.closedEncoderWriterEmission == q.writer &&
		q.writer.panics.complete() && q.builder.matchesWriter(q.writer) &&
		c.ordinaryAnyPackages[p.Type] && c.ordinaryAnyCollectionPackages[p.Type]
}

func (q *preparedNativeCoreJSONMarshal) ownsCall(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	return q != nil && q.matches(q.compiler, q.init, p) && fn == q.source.fn && call != nil &&
		!call.Ellipsis.IsValid() && len(call.Args) == 1 && previewID(p.Info, call.Fun, false) == fn &&
		p.Info.TypeOf(call) == types.Typ[types.String] && p.Info.TypeOf(call.Args[0]) != nil &&
		types.AssignableTo(p.Info.TypeOf(call.Args[0]), fn.Type().(*types.Signature).Params().At(0).Type())
}

// Retain ordinary emission of all three actual original statements.
// This is a checked body selection, never an alternative JSON or
// diagnostic codec. The same closed Writer handles nested encoding.
func (q *preparedNativeCoreJSONMarshal) renderBody(e Emitter, d *ast.FuncDecl) string {
	if q == nil || e.c == nil || !q.matches(e.c, e.c.closedPackageInit, e.p) || !e.production() ||
		e.genericName != "" || d != q.source.decl || e.closedEncoderWriterPlan() != q.writer {
		return ""
	}
	var out strings.Builder
	for _, s := range d.Body.List {
		out.WriteString(e.stmt(s, types.Typ[types.String]))
	}
	return out.String()
}
