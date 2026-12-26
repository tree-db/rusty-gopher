package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
)

type nativeSplitUnitCall struct {
	target string
	arity  int
	seq    *ast.CallExpr
	after  bool
}

type nativeStockSplitUnit struct {
	original *nativeStockStringsOriginal
	provider *nativeStockStringSplitLimit
	table    *types.Var
	tableLit *ast.CompositeLit
	source   *ast.ValueSpec
	text     map[*types.Var]*ast.ValueSpec
	row      *types.Named
	rangeUse *ast.RangeStmt
	sites    map[*ast.CallExpr]nativeSplitUnitCall
	reports  map[*ast.CallExpr]*types.Func
	usesAfter bool
	usesSplit bool
}

func nativeSplitSignature(sig *types.Signature, args, results []types.Type) bool {
	if sig == nil || sig.Recv() != nil || sig.Variadic() ||
		sig.Params().Len() != len(args) || sig.Results().Len() != len(results) {
		return false
	}
	for i, t := range args {
		if !types.Identical(sig.Params().At(i).Type(), t) {
			return false
		}
	}
	for i, t := range results {
		if !types.Identical(sig.Results().At(i).Type(), t) {
			return false
		}
	}
	return true
}

// Dot-bound stock calls are read from the actual selected Go/types Uses map,
// and qualified calls additionally require the same physical named import.
func nativeSplitUnitCalled(p *Package, n *ast.CallExpr) *types.Func {
	if p == nil || n == nil || n.Ellipsis.IsValid() {
		return nil
	}
	switch f := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		v, _ := p.Info.Uses[f].(*types.Func)
		if v != nil && v.Pkg() != nil && v.Parent() == v.Pkg().Scope() &&
			v.Pkg().Scope().Lookup(v.Name()) == v {
			return v
		}
	case *ast.SelectorExpr:
		id, _ := ast.Unparen(f.X).(*ast.Ident)
		name, _ := p.Info.Uses[id].(*types.PkgName)
		v, _ := p.Info.Uses[f.Sel].(*types.Func)
		if name != nil && v != nil && p.Info.Selections[f] == nil &&
			name.Imported() == v.Pkg() && name.Imported().Scope().Lookup(v.Name()) == v {
			return v
		}
	}
	return nil
}

func nativeSplitUnitSequence(p *Package, stock *types.Package, call *ast.CallExpr) (bool, bool) {
	f := nativeSplitUnitCalled(p, call)
	if f == nil || f.Pkg() != stock || f.Name() != "SplitSeq" && f.Name() != "SplitAfterSeq" || len(call.Args) != 2 {
		return false, false
	}
	sig, _ := p.Info.TypeOf(call.Fun).(*types.Signature)
	seq, _ := types.Unalias(p.Info.TypeOf(call)).(*types.Named)
	str := types.Typ[types.String]
	if seq == nil || seq.Obj().Pkg() == nil || seq.Obj().Pkg().Path() != "iter" ||
		seq.Obj().Pkg().Scope().Lookup("Seq") != seq.Obj() || seq.TypeArgs().Len() != 1 ||
		!types.Identical(seq.TypeArgs().At(0), str) ||
		!nativeSplitSignature(sig, []types.Type{str, str}, []types.Type{seq}) {
		return false, false
	}
	return f.Name() == "SplitAfterSeq", true
}

func (c *Compiler) prepareNativeStockSplitUnit(src *nativeStockStringsOriginal) (*nativeStockSplitUnit, error) {
	if c == nil || src == nil || src.pkg == nil || src.pkg.Info == nil || src.pkg.Type == nil ||
		src.pkg.ForTest != "strings" || src.root == nil || src.root.Body == nil || src.file == nil ||
		len(src.root.Body.List) != 1 || !goTestSyntax(src.root, "T") || !testingParam(src.pkg, src.root, "T") ||
		src.archiveHash == "" {
		return nil, fmt.Errorf("requires one authentic selected stock strings split test")
	}
	provider := c.prepareNativeStockStringSplitLimit(src.stock)
	if provider == nil || !pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeSplitUnitObservationPins) {
		return nil, externalMathError(src.root, "requires the exact stock byte/rune and shared slice provider")
	}
	p := src.pkg
	harness, _ := p.Info.Defs[src.root.Name].(*types.Func)
	if harness == nil || harness.Pkg() != p.Type {
		return nil, externalMathError(src.root, "unbound stock split test root")
	}
	handle := harness.Type().(*types.Signature).Params().At(0)
	rng, _ := src.root.Body.List[0].(*ast.RangeStmt)
	if rng == nil || rng.Tok != token.DEFINE || rng.Body == nil {
		return nil, externalMathError(src.root, "requires the original fixed split table range")
	}
	key, rowID, tableID := nativeOriginalStringsIdent(rng.Key), nativeOriginalStringsIdent(rng.Value), nativeOriginalStringsIdent(rng.X)
	if key == nil || key.Name != "_" || rowID == nil || tableID == nil {
		return nil, externalMathError(rng, "unbound original split table or row")
	}
	row, _ := p.Info.Defs[rowID].(*types.Var)
	table, _ := p.Info.Uses[tableID].(*types.Var)
	if row == nil || table == nil || table.Pkg() != p.Type || table.Parent() != p.Type.Scope() || table.Exported() {
		return nil, externalMathError(rng, "requires a private same-package split table")
	}
	rowType, _ := row.Type().(*types.Named)
	tableType, _ := table.Type().(*types.Slice)
	if rowType == nil || rowType.Obj().Pkg() != p.Type || tableType == nil ||
		!types.Identical(tableType.Elem(), rowType) || types.NewMethodSet(types.NewPointer(rowType)).Len() != 0 {
		return nil, externalMathError(rng, "requires a passive named split row")
	}
	record, _ := rowType.Underlying().(*types.Struct)
	str, integer, boolean := types.Typ[types.String], types.Typ[types.Int], types.Typ[types.Bool]
	strings := types.NewSlice(str)
	if record == nil || record.NumFields() != 4 {
		return nil, externalMathError(rng, "unproved split table row fields")
	}
	for i, want := range []types.Type{str, str, integer, strings} {
		if field := record.Field(i); field.Name() == "_" || field.Embedded() || record.Tag(i) != "" ||
			!types.Identical(field.Type(), want) {
			return nil, externalMathError(rng, "unproved split table row storage")
		}
	}
	q := &nativeStockSplitUnit{original: src, provider: provider, table: table, row: rowType, rangeUse: rng,
		text: make(map[*types.Var]*ast.ValueSpec), sites: make(map[*ast.CallExpr]nativeSplitUnitCall),
		reports: make(map[*ast.CallExpr]*types.Func)}
	sources := make(map[*types.Var]*ast.ValueSpec)
	for _, d := range src.file.Decls {
		g, _ := d.(*ast.GenDecl)
		if g == nil || g.Tok != token.VAR {
			continue
		}
		for _, spec := range g.Specs {
			s, _ := spec.(*ast.ValueSpec)
			if s == nil || len(s.Names) != 1 {
				continue
			}
			v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
			if v == nil || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() {
				continue
			}
			sources[v] = s
			if v != table {
				continue
			}
			if q.source != nil || len(s.Values) != 1 {
				return nil, externalMathError(s, "ambiguous split table initialization")
			}
			q.source = s
			q.tableLit, _ = ast.Unparen(s.Values[0]).(*ast.CompositeLit)
		}
	}
	if q.tableLit == nil || !types.Identical(p.Info.TypeOf(q.tableLit), tableType) || len(q.tableLit.Elts) < 1 ||
		len(q.tableLit.Elts) > 128 {
		return nil, externalMathError(rng, "requires a bounded live literal split table")
	}
	textValue := func(x ast.Expr) bool {
		expr := ast.Unparen(x)
		if v := p.Info.Types[expr].Value; v != nil && v.Kind() == constant.String {
			return len(constant.StringVal(v)) <= 4096
		}
		id, _ := expr.(*ast.Ident)
		holder, _ := p.Info.Uses[id].(*types.Var)
		spec := sources[holder]
		if spec == nil || spec.Pos() >= q.source.Pos() || len(spec.Values) != 1 ||
			!types.Identical(holder.Type(), str) {
			return false
		}
		v := p.Info.Types[ast.Unparen(spec.Values[0])].Value
		if v == nil || v.Kind() != constant.String || len(constant.StringVal(v)) > 4096 {
			return false
		}
		q.text[holder] = spec
		return true
	}
	for _, elt := range q.tableLit.Elts {
		r, _ := elt.(*ast.CompositeLit)
		if r == nil || len(r.Elts) != 4 || !types.Identical(p.Info.TypeOf(r), rowType) {
			return nil, externalMathError(elt, "unproved split table record literal")
		}
		if !textValue(r.Elts[0]) || !textValue(r.Elts[1]) {
			return nil, externalMathError(r, "split input text must be a literal or its same-source snapshot")
		}
		t := p.Info.Types[ast.Unparen(r.Elts[2])].Value
		if t == nil || t.Kind() != constant.Int {
			return nil, externalMathError(r.Elts[2], "split limit must be a constant Go int")
		}
		if _, ok := constant.Int64Val(t); !ok {
			return nil, externalMathError(r.Elts[2], "split limit is out of Go int range")
		}
		expect := ast.Unparen(r.Elts[3])
		if id, _ := expect.(*ast.Ident); id != nil && p.Info.Uses[id] == types.Universe.Lookup("nil") {
			continue
		}
		result, _ := expect.(*ast.CompositeLit)
		if result == nil || !types.Identical(p.Info.TypeOf(result), strings) || len(result.Elts) > 32 {
			return nil, externalMathError(expect, "split expects an actual small string slice or typed nil")
		}
		for _, value := range result.Elts {
			if !textValue(value) {
				return nil, externalMathError(value, "unproved original expected split string")
			}
		}
	}

	field := func(x ast.Expr, i int) bool {
		s, _ := ast.Unparen(x).(*ast.SelectorExpr)
		if s == nil || !nativeReplacerFixtureReads(p, s.X, row) {
			return false
		}
		f := p.Info.Selections[s]
		return f != nil && f.Kind() == types.FieldVal && !f.Indirect() && len(f.Index()) == 1 &&
			f.Index()[0] == i && f.Obj() == record.Field(i)
	}
	sequence := make(map[*ast.CallExpr]bool)
	unlimited, limited := 0, 0
	var limitedTarget string
	var seqAfter bool
	var first ast.Node
	ast.Inspect(rng.Body, func(node ast.Node) bool {
		if first != nil {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt, *ast.SendStmt, *ast.RangeStmt, *ast.ForStmt,
			*ast.ReturnStmt, *ast.IncDecStmt, *ast.SelectStmt, *ast.LabeledStmt:
			first = node
		case *ast.BranchStmt:
			if n.Tok != token.CONTINUE || n.Label != nil {
				first = node
			}
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
				first = node
				break
			}
			id := nativeOriginalStringsIdent(n.Lhs[0])
			if id == nil || p.Info.Defs[id] == nil {
				first = node
			}
		case *ast.CallExpr:
			if sequence[n] {
				break // reached only as the actual input of the selected Collect
			}
			f := nativeSplitUnitCalled(p, n)
			if name, arity := provider.operation(c, f); name != "" {
				if len(n.Args) != arity || !field(n.Args[0], 0) || !field(n.Args[1], 1) ||
					arity == 3 && !field(n.Args[2], 2) {
					first = n
					break
				}
				if arity == 3 {
					limited++
					limitedTarget = name
				} else {
					unlimited++
				}
				q.sites[n] = nativeSplitUnitCall{target: name, arity: arity}
			} else if f != nil {
				sig, _ := p.Info.TypeOf(n.Fun).(*types.Signature)
				switch {
				case f.Pkg() == src.stock && f.Name() == "Join" &&
					nativeSplitSignature(sig, []types.Type{strings, str}, []types.Type{str}):
					q.sites[n] = nativeSplitUnitCall{target: "join", arity: 2}
				case f.Pkg().Path() == "slices" && f.Name() == "Equal" &&
					nativeSplitSignature(sig, []types.Type{strings, strings}, []types.Type{boolean}):
					q.sites[n] = nativeSplitUnitCall{target: "equal", arity: 2}
				case f.Pkg().Path() == "slices" && f.Name() == "Collect" && len(n.Args) == 1:
					inner, _ := ast.Unparen(n.Args[0]).(*ast.CallExpr)
					after, ok := nativeSplitUnitSequence(p, src.stock, inner)
					if !ok || !field(inner.Args[0], 0) || !field(inner.Args[1], 1) ||
						!nativeSplitSignature(sig, []types.Type{p.Info.TypeOf(inner)}, []types.Type{strings}) {
						first = n
						break
					}
					sequence[inner], seqAfter = true, after
					q.sites[n] = nativeSplitUnitCall{target: "collect", arity: 1, seq: inner, after: after}
				default:
					first = n
				}
			} else {
				method, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
				if method == nil || method.Sel.Name != "Errorf" ||
					!externalMathLocalCall(p, n, nil, handle) || !nativeSplitUnitReport(p, n) {
					first = n
					break
				}
				q.reports[n] = p.Info.Selections[method].Obj().(*types.Func)
			}
		}
		return first == nil
	})
	if first != nil {
		return nil, externalMathError(first, "unproved call, row modification or control in original split unit")
	}
	if limited != 1 || unlimited != 1 || len(sequence) != 1 || len(q.reports) != 4 ||
		(seqAfter != (limitedTarget == "strings_split_after_n")) {
		return nil, externalMathError(rng, "incomplete native split/iterator and original diagnostic call graph")
	}
	for n, site := range q.sites {
		if site.arity == 2 && (site.target == "strings_split_n" || site.target == "strings_split_after_n") &&
			site.target != limitedTarget {
			return nil, externalMathError(n, "unlimited split disagrees with the original limited family")
		}
	}
	return q, nil
}

func nativeSplitUnitReport(p *Package, n *ast.CallExpr) bool {
	if len(n.Args) < 2 {
		return false
	}
	v := p.Info.Types[ast.Unparen(n.Args[0])].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	raw, slot := constant.StringVal(v), 1
	for i := 0; i < len(raw); i++ {
		if raw[i] != '%' {
			continue
		}
		i++
		if i == len(raw) {
			return false
		}
		if raw[i] == '%' {
			continue
		}
		if slot == len(n.Args) {
			return false
		}
		var want types.Type
		switch raw[i] {
		case 'd':
			want = types.Typ[types.Int]
		case 'q':
			want = types.Typ[types.String]
		case 'v':
			want = types.NewSlice(types.Typ[types.String])
		default:
			return false
		}
		if !types.Identical(p.Info.TypeOf(n.Args[slot]), want) {
			return false
		}
		slot++
	}
	return slot == len(n.Args)
}

var nativeSplitUnitObservationPins = map[string]nativeStockMathSourcePin{
	"strings/iter.go": {3456, "067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a"},
	"slices/iter.go": {3109, "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc"},
	"slices/slices.go": {14867, "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"},
	"math/const.go": {2828, "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
}
