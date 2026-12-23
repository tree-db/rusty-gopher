package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type liveLogicalJSONImport struct {
	file *ast.File
	spec *ast.ImportSpec
	binding *types.PkgName
}

// A caller's startup plan may consume only the three ordinary roles the
// actual source proved: construct/retag Decoder, consume exact Delim from
// that Token result, or inspect the same native SyntaxError payload.
type liveLogicalJSONBindings struct {
	imports map[*ast.ImportSpec]liveLogicalJSONImport
	syntax map[*ast.TypeAssertExpr]bool
	offsets map[*ast.SelectorExpr]bool
}

func (r *liveLogicalInputRuntime) ownsJSONBinding(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if r != nil && r.stringJSON.ownsImport(p, file, spec) {
		return true
	}
	if r == nil || r.pkg != p || r.jsonBindings == nil {
		return false
	}
	claim, ok := r.jsonBindings.imports[spec]
	return ok && claim.file == file && claim.spec == spec && claim.binding == checkedInitImport(p, spec)
}

func liveLogicalJSONPointerSelector(x ast.Expr) *ast.SelectorExpr {
	s, _ := ast.Unparen(x).(*ast.StarExpr)
	if s == nil {
		return nil
	}
	selectType, _ := ast.Unparen(s.X).(*ast.SelectorExpr)
	return selectType
}

func sealLiveLogicalJSONBindings(p *Package, field *logicalDecoderFieldTicket,
	line *logicalDecoderLinePlan) *liveLogicalJSONBindings {
	if p == nil || p.Info == nil || field == nil || field.stream == nil || len(field.tokenRead) != 1 ||
		line == nil || line.ticket != field || line.syntax == nil || len(field.errorOutputs) != 1 {
		return nil
	}
	info := p.Info
	out := &liveLogicalJSONBindings{
		imports: make(map[*ast.ImportSpec]liveLogicalJSONImport),
		syntax: make(map[*ast.TypeAssertExpr]bool), offsets: make(map[*ast.SelectorExpr]bool),
	}
	claims := make(map[*ast.SelectorExpr]bool)
	add := func(sel *ast.SelectorExpr, member string) bool {
		if sel == nil || claims[sel] || info.Selections[sel] != nil {
			return false
		}
		q, _ := logicalID(info, sel.X, false).(*types.PkgName)
		if q == nil || q.Imported() == nil || q.Imported().Path() != "encoding/json" ||
			q.Imported().Scope().Lookup(member) == nil || info.Uses[sel.Sel] != q.Imported().Scope().Lookup(member) {
			return false
		}
		claims[sel] = true
		return true
	}
	for _, origin := range field.producers {
		sel, _ := ast.Unparen(origin.newDecoder.Fun).(*ast.SelectorExpr)
		if !add(sel, "NewDecoder") {
			return nil
		}
	}
	if !add(liveLogicalJSONPointerSelector(line.syntax.Type), "SyntaxError") {
		return nil
	}
	out.syntax[line.syntax] = true

	parents := make(map[ast.Node]ast.Node)
	var entryUses, decoderTypes int
	streamSig, _ := field.stream.factory.Type().(*types.Signature)
	if streamSig == nil || streamSig.Params().Len() != 1 {
		return nil
	}
	parameter := streamSig.Params().At(0)
	for _, file := range p.Files {
		for node, up := range parentNodes(file) {
			parents[node] = up
		}
		for _, spec := range file.Imports {
			b := checkedInitImport(p, spec)
			if b != nil && b.Imported() != nil && b.Imported().Path() == "encoding/json" {
				if spec.Name != nil && (spec.Name.Name == "." || spec.Name.Name == "_") {
					return nil
				}
				out.imports[spec] = liveLogicalJSONImport{file: file, spec: spec, binding: b}
			}
		}
		for n := range ast.Preorder(file) {
			f, _ := n.(*ast.Field)
			if f == nil || len(f.Names) != 1 {
				continue
			}
			if v := info.Defs[f.Names[0]]; v == parameter || v == field.stream.decoder {
				if !add(liveLogicalJSONPointerSelector(f.Type), "Decoder") {
					return nil
				}
				decoderTypes++
			}
		}
	}
	produced := fixtureOuter(field.tokenRead[0], parents)
	tuple, _ := parents[produced].(*ast.AssignStmt)
	if tuple == nil || tuple.Tok != token.DEFINE || len(tuple.Lhs) != 2 ||
		len(tuple.Rhs) != 1 || tuple.Rhs[0] != produced {
		return nil
	}
	tokenObj, _ := logicalID(info, tuple.Lhs[0], true).(*types.Var)
	if tokenObj == nil || logicalNominal(tokenObj.Type(), "encoding/json", "Token") == nil {
		return nil
	}

	parseError := field.errorOutputs[0].concrete
	m := types.NewMethodSet(types.NewPointer(parseError)).Lookup(nil, "Error")
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return nil
	}
	reporter, _ := m.Obj().(*types.Func)
	if reporter == nil {
		return nil
	}
	reportDecl := logicalDecl(p, reporter)
	reportSig, _ := reporter.Type().(*types.Signature)
	if reportDecl == nil || reportDecl.Body == nil || reportSig == nil || reportSig.Recv() == nil {
		return nil
	}
	var formatReads int
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			a, _ := n.(*ast.TypeAssertExpr)
			if a == nil || a.Type == nil {
				continue
			}
			if logicalID(info, a.X, false) == tokenObj {
				s, _ := ast.Unparen(a.Type).(*ast.SelectorExpr)
				if logicalNominal(info.TypeOf(a.Type), "encoding/json", "Delim") == nil ||
					!info.Types[a].HasOk() || !add(s, "Delim") {
					return nil
				}
				entryUses++
			}
			if a == line.syntax || !liveFileStockPtr(info.TypeOf(a.Type), "encoding/json", "SyntaxError") {
				continue
			}
			onReporter := false
			for parent := ast.Node(a); parent != nil; parent = parents[parent] {
				if parent == reportDecl {
					onReporter = true
					break
				}
			}
			if !onReporter || !add(liveLogicalJSONPointerSelector(a.Type), "SyntaxError") {
				return nil
			}
			projection := liveReportedJSONSyntaxOffset(info, parents, a, reportSig.Recv())
			if projection == nil || out.offsets[projection] {
				return nil
			}
			out.syntax[a], out.offsets[projection] = true, true
			formatReads++
		}
	}
	if decoderTypes != 2 || entryUses != 1 || formatReads != 1 {
		return nil
	}

	physical := make(map[*types.PkgName]*ast.File)
	for _, cert := range out.imports {
		if physical[cert.binding] != nil {
			return nil
		}
		physical[cert.binding] = cert.file
	}
	claimedUses := make(map[*ast.Ident]bool)
	active := make(map[*types.PkgName]bool)
	for sel := range claims {
		bare, _ := ast.Unparen(sel.X).(*ast.Ident)
		pkg, _ := info.Uses[bare].(*types.PkgName)
		f := physical[pkg]
		if bare == nil || f == nil || claimedUses[bare] || sel.Pos() < f.Pos() || sel.End() > f.End() {
			return nil
		}
		claimedUses[bare], active[pkg] = true, true
	}
	if len(active) != len(physical) {
		return nil
	}
	for id, obj := range info.Uses {
		b, _ := obj.(*types.PkgName)
		if b != nil && b.Imported() != nil && b.Imported().Path() == "encoding/json" && !claimedUses[id] {
			return nil
		}
	}
	return out
}

func liveReportedJSONSyntaxOffset(info *types.Info, parents map[ast.Node]ast.Node,
	assert *ast.TypeAssertExpr, report *types.Var) *ast.SelectorExpr {
	if !info.Types[assert].HasOk() {
		return nil
	}
	x, _ := logicalSelector(info, assert.X, types.FieldVal, report)
	if x == nil || !types.Identical(info.TypeOf(x), types.Universe.Lookup("error").Type()) {
		return nil
	}
	host := fixtureOuter(assert, parents)
	a, _ := parents[host].(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 ||
		len(a.Rhs) != 1 || a.Rhs[0] != host {
		return nil
	}
	payload, _ := logicalID(info, a.Lhs[0], true).(*types.Var)
	ok, _ := logicalID(info, a.Lhs[1], true).(*types.Var)
	guard, _ := parents[a].(*ast.IfStmt)
	if payload == nil || ok == nil || guard == nil || guard.Init != a ||
		logicalID(info, guard.Cond, false) != ok || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	use, _ := guard.Body.List[0].(*ast.AssignStmt)
	if use == nil || use.Tok != token.ASSIGN || len(use.Lhs) != 1 || len(use.Rhs) != 1 ||
		!types.Identical(info.TypeOf(use.Lhs[0]), types.Typ[types.Int]) {
		return nil
	}
	toInt := logicalCall(use.Rhs[0])
	if toInt == nil || len(toInt.Args) != 1 || !info.Types[toInt.Fun].IsType() ||
		!types.Identical(info.TypeOf(toInt), types.Typ[types.Int]) {
		return nil
	}
	offset, pick := logicalSelector(info, toInt.Args[0], types.FieldVal, payload)
	if offset == nil || pick.Obj().Name() != "Offset" ||
		!liveFileStockPtr(pick.Recv(), "encoding/json", "SyntaxError") ||
		!types.Identical(info.TypeOf(offset), types.Typ[types.Int64]) {
		return nil
	}
	id, _ := ast.Unparen(offset.X).(*ast.Ident)
	for use, varObj := range info.Uses {
		if varObj == payload && use != id {
			return nil
		}
	}
	return offset
}
