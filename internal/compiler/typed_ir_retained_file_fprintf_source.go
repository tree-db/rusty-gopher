package compiler

// Non-granting retained File Fprintf source and physical contact receipt.
// It does not authorize a format, a Writer method, a direct stock import,
// startup, an emission or an archived command. The already checked carrier
// and actual local File operation-source owner remain independent.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRRetainedFileFprintfSite struct {
	source          *Package
	file            *ast.File
	target          *ast.SelectorExpr
	qualifier       *types.PkgName
	call            *ast.CallExpr
	frame           *IRFunction
	position        typedIRStaticCallablePosition
	instruction     IRInstr
	role            borrowedProcessFileRole
	ordinal         int
	value           IRValueID
	fieldLoad       typedIRStaticCallablePosition
	fieldPlace      IRPlaceID
	checkedInstance *typedIRInstance
}

type typedIRRetainedFileFprintfSource struct {
	source    *typedIRInheritedFileSourceReceipt
	q         *typedIRInterfacePlanner
	canonical *types.Package
	origin    *types.Func
	writer    *types.TypeName
	method    *types.Func
	inventory *typedIRStockInventoryReceipt
	sites     []typedIRRetainedFileFprintfSite
}

func typedIRRetainedFileFprintfInventory(profile *typedIRStockProfile) (*typedIRStockInventoryReceipt, error) {
	spec := typedIRStockInventorySpec{
		path: "fmt", name: "fmt",
		selected: []string{"doc.go", "errors.go", "format.go", "print.go", "scan.go"},
		sources: map[string]string{
			"doc.go":    "400732eb804a960f2c1bdfbd88a5cb183e11e7a46bbb44f2b0784d0b1b171a05",
			"errors.go": "01fd304868493a3aa1198cc79a56274930f687353e9405211ca063c1b8195ea6",
			"format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
			"print.go":  "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
			"scan.go":   "ac416ad4fba7f9901c737a203950d5d57220d1401e4bc7f0a2420389b88a86cd",
		},
	}
	meta, err := typedIRPrivateInitActualStockMetadata(profile, "fmt", "fmt")
	if err != nil {
		return nil, err
	}
	if len(meta.ImportMap) != 0 || !typedIRStockInventorySameSet(meta.Imports, []string{"errors", "internal/fmtsort", "internal/stringslite", "io", "math", "os", "reflect", "slices", "strconv", "sync", "unicode/utf8"}) {
		return nil, fmt.Errorf("different actual selected retained File fmt dependency owner")
	}
	return authenticateTypedIRStockInventory(profile, spec)
}

func observeTypedIRRetainedFileFprintfSource(q *typedIRInterfacePlanner, o *typedIRInheritedFileSourceReceipt) (*typedIRRetainedFileFprintfSource, error) {
	bad := func(detail string) (*typedIRRetainedFileFprintfSource, error) {
		return nil, fmt.Errorf("unproved retained File Fprintf source: %s", detail)
	}
	if q == nil || o == nil || o.program == nil || o.bindings == nil || q.program != o.program || q.familyBindings != o.bindings ||
		o.archive != nil || o.program.archiveSource != nil || o.bindings.Graph == nil ||
		o.geometry == nil || o.geometry.source == nil || o.geometry.source.Type == nil || o.geometry.source.Info == nil ||
		len(o.program.Packages) != 2 || len(o.geometry.source.Type.Imports()) != 3 {
		return bad("different actual local carrier and source owner")
	}
	if err := o.revalidate(); err != nil {
		return nil, err
	}
	p, b, g := o.program, o.bindings, o.geometry
	src := g.source
	canonical, err := q.actualStockPackage("fmt")
	if err != nil || canonical == nil || !canonical.Complete() || canonical.Path() != "fmt" || canonical.Name() != "fmt" {
		return bad("different checked fmt owner")
	}
	origin, _ := canonical.Scope().Lookup("Fprintf").(*types.Func)
	if origin == nil || origin.Origin() != origin {
		return bad("different actual canonical Fprintf declaration")
	}
	ioPkg, writer, err := typedIRProcessActualWriter(q, canonical, origin)
	if err != nil || ioPkg != o.io || writer == nil || !types.Identical(writer.Type(), o.writer) {
		return bad("different canonical File Writer owner")
	}
	sig, _ := origin.Type().(*types.Signature)
	if !irStdSignature(sig, true, []types.Type{o.writer, types.Typ[types.String], types.NewSlice(types.Universe.Lookup("any").Type())}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return bad("different actual variadic Fprintf signature")
	}
	set := types.NewMethodSet(o.writer)
	selection := set.Lookup(o.io, "Write")
	if set.Len() != 1 || selection == nil || len(selection.Index()) != 1 {
		return bad("different actual Writer.Write method set")
	}
	method, _ := selection.Obj().(*types.Func)
	if method == nil || method.Pkg() != o.io || method.Name() != "Write" ||
		!irStdSignature(typedIRSignatureWithoutReceiver(selection.Type()), false, []types.Type{types.NewSlice(types.Typ[types.Byte])}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return bad("different actual Writer.Write signature")
	}
	imports := map[*types.Package]bool{}
	for _, dep := range src.Type.Imports() {
		if dep == nil || imports[dep] || dep != canonical && dep != o.io && dep != o.os {
			return bad("different exact ordinary direct import roster")
		}
		imports[dep] = true
	}
	if !imports[canonical] || !imports[o.io] || !imports[o.os] {
		return bad("incomplete actual direct import roster")
	}
	inventory, err := typedIRRetainedFileFprintfInventory(p.StockProfile)
	if err != nil {
		return nil, err
	}
	r := &typedIRRetainedFileFprintfSource{source: o, q: q, canonical: canonical, origin: origin, writer: writer, method: method, inventory: inventory}
	seen := map[*ast.Ident]bool{}
	type position struct {
		f  *IRFunction
		at typedIRStaticCallablePosition
	}
	physical := map[position]bool{}
	for _, u := range g.uses {
		if u.target.Origin != origin {
			continue
		}
		if u.arg != 0 || u.frame == nil || u.call == nil || u.source == nil || u.target.Kind != typedIRDirectFunction ||
			u.target.Closure != 0 || u.target.DynamicInterface || u.target.Indirect || u.target.Selection != nil ||
			u.target.ReceiverMode != typedIRNoReceiver || u.target.ReceiverBase != nil || u.target.ReceiverType != nil ||
			u.target.DeclaredReceiver != nil || len(u.target.ReceiverPath) != 0 || u.target.Signature == nil ||
			!types.Identical(u.target.Signature, sig) || u.call.Ellipsis.IsValid() || len(u.call.Args) < 2 ||
			ast.Unparen(u.call.Args[0]) != u.source || !types.Identical(src.Info.TypeOf(u.source), o.writer) {
			return bad("different checked exact retained Writer argument")
		}
		role := borrowedProcessFileRole(0)
		for _, x := range g.roles {
			if x.ordinal == u.ordinal {
				role = x.role
			}
		}
		if role != borrowedProcessStdout && role != borrowedProcessStderr {
			return bad("unowned Writer field role")
		}
		fn := u.frame
		if fn.File == 0 || int(fn.File) >= len(p.Files) || p.Files[fn.File].Package != fn.Package ||
			p.SourcePackage(fn.Package) != src || p.Function(fn.Symbol) != fn || b.functions[fn.Instance] != fn.Symbol && fn.Closure == 0 {
			return bad("different actual carrier call frame")
		}
		file := p.Files[fn.File].AST
		if file == nil || p.fileIDs[file] != fn.File {
			return bad("different actual source file")
		}
		actualSource, _ := typedIRMethodSiteSourceOwner(b, fn, u.call)
		if actualSource != src {
			return bad("different actual source call frame")
		}
		parents := parentNodes(file)
		stmt, ok := parents[fixtureOuter(u.call, parents)].(*ast.ExprStmt)
		if !ok || ast.Unparen(stmt.X) != u.call {
			return bad("Fprintf result is not directly discarded")
		}
		sel, ok := ast.Unparen(u.call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Fprintf" || src.Info.Uses[sel.Sel] != origin ||
			src.Info.Selections[sel] != nil || !types.Identical(src.Info.TypeOf(sel), sig) || seen[sel.Sel] {
			return bad("different checked Fprintf selector")
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok {
			return bad("different Fprintf qualifier syntax")
		}
		qualifier, _ := src.Info.Uses[id].(*types.PkgName)
		if qualifier == nil || qualifier.Imported() != canonical || qualifier.Pkg() != src.Type || qualifier.Name() != id.Name ||
			!typedIRPrivatePointerLocalLexical(src, id, qualifier) {
			return bad("different actual lexical Fprintf qualifier")
		}
		count := 0
		for _, im := range file.Imports {
			if src.Info.PkgNameOf(im) == qualifier {
				count++
			}
		}
		if count != 1 {
			return bad("different actual Fprintf import declaration")
		}
		for _, x := range []*ast.Ident{id, sel.Sel} {
			span := p.SpanNode(x)
			if span.File != fn.File || span.Start < 0 || span.End <= span.Start || span.End > len(p.Files[fn.File].Source) ||
				string(p.Files[fn.File].Source[span.Start:span.End]) != x.Name {
				return bad("different physical Fprintf source bytes")
			}
		}
		// Source-only admission subset. Format grammar and actual packed
		// operand domain remain independent later formatter authority.
		for j, arg := range u.call.Args[1:] {
			lit, ok := ast.Unparen(arg).(*ast.BasicLit)
			if !ok || j == 0 && lit.Kind != token.STRING ||
				j != 0 && lit.Kind != token.STRING && lit.Kind != token.INT {
				return bad("outside bounded literal Fprintf source syntax")
			}
			value, ok := src.Info.Types[lit]
			if !ok || value.Value == nil {
				return bad("missing actual checked scalar constant")
			}
		}
		ix := typedIRInheritedCarrierIndexFor(fn)
		op, ok := ix.at(u.consumer)
		if !ok || op.Op != IRCall || op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) || p.Symbols[op.Symbol].Object != origin ||
			!p.Symbols[op.Symbol].External || op.Instance != u.target.Instance || op.Callee != 0 || op.Closure != 0 ||
			op.Receiver != IRReceiverNone || op.DeclaringReceiver != 0 || len(op.FieldPath) != 0 || len(op.Places) != 0 ||
			op.Ellipsis || op.Spread || op.BoundMask != 0 || len(op.CompositeKeys) != 0 || op.Token != 0 || op.Constant != nil || op.Index != 0 ||
			len(op.SelectCases) != 0 || op.SelectDefault || len(op.Inputs) != 3 || len(op.Results) != 0 || op.Inputs[0] != u.value ||
			op.Span != p.SpanNode(u.call) || op.Type == 0 || int(op.Type) >= len(p.Types) || !types.Identical(p.Types[op.Type].Go, sig) ||
			checkTypedIRStockExternalInstance(p, b, op) != nil {
			return bad("different actual discarded packed Fprintf operation")
		}
		current, ok := b.Graph.Resolve(fn.Instance, u.call.Fun)
		if !ok || current.Kind != typedIRDirectFunction || current.Origin != origin || current.Instance != op.Instance ||
			current.Signature == nil || !types.Identical(current.Signature, sig) {
			return bad("different actual bound Fprintf graph reference")
		}
		inst := b.Graph.Instance(op.Instance)
		if inst == nil || !inst.External || inst.Origin != origin || inst.Signature == nil ||
			!types.Identical(inst.Signature, sig) {
			return bad("different actual external Fprintf instance")
		}
		for j, want := range []types.Type{o.writer, types.Typ[types.String], types.NewSlice(types.Universe.Lookup("any").Type())} {
			t, err := irInterfaceValueType(p, fn, op.Inputs[j])
			if err != nil || !types.Identical(t, want) {
				return bad("different actual typed Fprintf argument")
			}
			pos, _, ok := ix.def(op.Inputs[j])
			if !ok || !typedIRStaticCallableDominates(fn, pos, u.consumer) || j == 0 && pos != u.fieldLoad {
				return bad("different physical Fprintf argument producer")
			}
		}
		if ix.uses[u.value] != 1 {
			return bad("different sole actual retained Writer use")
		}
		key := position{fn, u.consumer}
		if physical[key] {
			return bad("duplicate actual Fprintf operation")
		}
		physical[key] = true
		seen[sel.Sel] = true
		r.sites = append(r.sites, typedIRRetainedFileFprintfSite{src, file, sel, qualifier, u.call, fn, u.consumer,
			typedIRInterfaceInventoryCloneInstruction(op), role, u.ordinal, u.value, u.fieldLoad, u.fieldPlace, inst})
	}
	if len(r.sites) == 0 {
		return bad("missing bounded entered Fprintf contact")
	}
	for _, pkg := range p.Packages[1:] {
		source := pkg.Source
		if source == nil || source.Info == nil {
			return bad("different actual selected source owner")
		}
		for id, obj := range source.Info.Uses {
			if obj == nil || obj.Pkg() != canonical {
				continue
			}
			if obj != origin || source != src || !seen[id] {
				return bad("unowned checked fmt source contact")
			}
		}
	}
	for _, f := range p.Functions {
		for _, block := range f.Blocks[1:] {
			for j, op := range block.Instrs {
				if op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) {
					continue
				}
				obj := p.Symbols[op.Symbol].Object
				if obj != nil && obj.Pkg() == canonical && (!physical[position{f, typedIRStaticCallablePosition{block.ID, j}}] || obj != origin) {
					return bad("unowned actual fmt physical contact")
				}
			}
		}
	}
	return r, nil
}

func (r *typedIRRetainedFileFprintfSource) revalidate() error {
	if r == nil || r.source == nil || r.q == nil || r.inventory == nil {
		return fmt.Errorf("missing actual retained File Fprintf receipt")
	}
	fresh, err := observeTypedIRRetainedFileFprintfSource(r.q, r.source)
	if err != nil {
		return err
	}
	if fresh == nil || fresh.inventory == nil || fresh.canonical != r.canonical || fresh.origin != r.origin || fresh.writer != r.writer || fresh.method != r.method ||
		!r.inventory.same(fresh.inventory) || !reflect.DeepEqual(fresh.sites, r.sites) {
		return fmt.Errorf("different final retained File Fprintf source/physical receipt")
	}
	return nil
}
