package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

// Only immediate consumption of a fresh local map by Sorted(Keys/Values),
// with the resulting ordinary slice observed by a selected stdout Example,
// is admitted here. No reusable iterator, arbitrary Sorted call, or map
// traversal ordering is added. Go can choose any iteration order; sorting
// a fresh, unaliased population of builtin ints/strings removes that choice.
type nativeExampleSortedMapSequence struct {
	p *Package
	fn *ast.FuncDecl
	sorted, seq, print *ast.CallExpr
	sortedID, seqID *ast.Ident
	arg ast.Expr
	m *types.Map
	values bool
	elem types.BasicKind
}

func pinnedExampleSortedMapSources(root string) bool {
	if !filepath.IsAbs(root) { return false }
	for path, want := range map[string]string{
		"src/maps/iter.go": "a803b5b1b09aa2dcedf90db32270f9cec310bc7cf8f141f87c2e6567db0c4208",
		"src/slices/iter.go": "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
		"src/slices/sort.go": "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
		"src/slices/zsortordered.go": "f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
		"src/cmp/cmp.go": "9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b",
	} {
		b, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != want { return false }
	}
	return true
}

func (c *Compiler) collectExampleSortedMapSequences() {
	if !c.stdoutExampleSelection || !c.standardFmtErrors || c.pkgs["fmt"] != nil ||
		c.pkgs["maps"] != nil || c.pkgs["slices"] != nil || c.pkgs["iter"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || c.rustLayout != nil ||
		!pinnedExampleSortedMapSources(c.heapGoRoot) { return }
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || len(fn.Body.List) != 3 { continue }
				f, _ := p.Info.Defs[fn.Name].(*types.Func)
				if _, selected := c.testExamples[f]; !selected { continue }
				q := c.planExampleSortedMapSequence(p, fn)
				if q == nil { continue }
				if c.exampleSortedMapSequences == nil {
					c.exampleSortedMapSequences = make(map[*ast.CallExpr]*nativeExampleSortedMapSequence)
					c.exampleSortedMapSequencePrints = make(map[*ast.CallExpr]*nativeExampleSortedMapSequence)
				}
				c.exampleSortedMapSequences[q.sorted] = q
				c.exampleSortedMapSequencePrints[q.print] = q
			}
		}
	}
}

func (c *Compiler) planExampleSortedMapSequence(p *Package, fn *ast.FuncDecl) *nativeExampleSortedMapSequence {
	bind, ok := fn.Body.List[1].(*ast.AssignStmt)
	if !ok || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 { return nil }
	resID, ok := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
	if !ok { return nil }
	res, _ := p.Info.Defs[resID].(*types.Var)
	if res == nil || res.Name() == "_" { return nil }
	sorted, ok := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	if !ok { return nil }
	sortedID := c.exactImportedGeneric(p, sorted, "slices", "Sorted")
	if sortedID == nil { return nil }
	seq, ok := ast.Unparen(sorted.Args[0]).(*ast.CallExpr)
	if !ok { return nil }
	seqID := c.exactImportedGeneric(p, seq, "maps", "Keys")
	values := seqID == nil
	if values { seqID = c.exactImportedGeneric(p, seq, "maps", "Values") }
	if seqID == nil { return nil }
	arg, ok := ast.Unparen(seq.Args[0]).(*ast.Ident)
	if !ok { return nil }
	v, _ := p.Info.Uses[arg].(*types.Var)
	if v == nil || v.Pkg() != p.Type { return nil }
	m, ok := types.Unalias(v.Type()).(*types.Map)
	if !ok || !nativeExampleSortedMapScalar(m.Key()) || !nativeExampleSortedMapScalar(m.Elem()) ||
		!nativeExampleFreshMap(p, fn.Body.List[0], v, m) { return nil }
	elem := m.Key()
	if values { elem = m.Elem() }
	ms, so := p.Info.Instances[seqID], p.Info.Instances[sortedID]
	if ms.TypeArgs.Len() != 3 || so.TypeArgs.Len() != 1 ||
		!types.Identical(ms.TypeArgs.At(0), m) || !types.Identical(ms.TypeArgs.At(1), m.Key()) ||
		!types.Identical(ms.TypeArgs.At(2), m.Elem()) || !types.Identical(so.TypeArgs.At(0), elem) ||
		!types.Identical(p.Info.TypeOf(sorted), types.NewSlice(elem)) ||
		!types.Identical(res.Type(), types.NewSlice(elem)) { return nil }
	stmt, ok := fn.Body.List[2].(*ast.ExprStmt)
	if !ok { return nil }
	print, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
		!plainPrintlnIdentity(c.standardImportedFunc(p, print)) { return nil }
	id, ok := ast.Unparen(print.Args[0]).(*ast.Ident)
	if !ok || p.Info.Uses[id] != res { return nil }
	return &nativeExampleSortedMapSequence{p:p, fn:fn, sorted:sorted, seq:seq, print:print,
		sortedID:sortedID, seqID:seqID, arg:arg, m:m, values:values,
		elem:plainSlicePrintElem(res.Type())}
}

func nativeExampleSortedMapScalar(t types.Type) bool {
	return types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.String])
}

func nativeExampleFreshMap(p *Package, s ast.Stmt, v *types.Var, m *types.Map) bool {
	var id *ast.Ident
	var literal *ast.CompositeLit
	switch n := s.(type) {
	case *ast.AssignStmt:
		if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 { return false }
		id, _ = ast.Unparen(n.Lhs[0]).(*ast.Ident)
		literal, _ = ast.Unparen(n.Rhs[0]).(*ast.CompositeLit)
		if literal == nil { return false }
	case *ast.DeclStmt:
		d, ok := n.Decl.(*ast.GenDecl)
		if !ok || d.Tok != token.VAR || len(d.Specs) != 1 { return false }
		spec, ok := d.Specs[0].(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil { return false }
		id = spec.Names[0]
	default:
		return false
	}
	if id == nil || p.Info.Defs[id] != v { return false }
	if literal == nil { return true }
	if !types.Identical(p.Info.TypeOf(literal), m) { return false }
	for _, elt := range literal.Elts {
		pair, ok := elt.(*ast.KeyValueExpr)
		if !ok || p.Info.Types[pair.Key].Value == nil || p.Info.Types[pair.Value].Value == nil { return false }
	}
	return true
}

// Construct the actual ordinary slice. Sorting before the append population
// is equivalent in this closed fresh-map/no-element-alias/no-callback contour.
// Width and scan bit are Go's exact heap profile; nil is retained for empty.
func (e Emitter) emitExampleSortedMapSequence(n *ast.CallExpr) string {
	q := e.c.exampleSortedMapSequences[n]
	if q == nil || q.p != e.p || !e.example || e.genericName != "" { return "" }
	e.mapType(q.m, q.arg)
	e.c.usesSlice, e.c.usesMapRange, e.c.usesSortedMapKeys = true, true, true
	mapExpr := e.eval(q.arg, q.m)
	items := "_g_sorted_map.keys_at_range_start()"
	if q.values {
		items = "_g_sorted_map.keys_at_range_start().into_iter().map(|k| { let (v, present) = _g_sorted_map.get_ok(&k); assert!(present); v }).collect::<Vec<_>>()"
	}
	rust, sort, growth := "i64", "_g_sorted_items.sort_unstable();", ", 8, false"
	if q.elem == types.String {
		rust, sort, growth = "crate::go_string::Str", "_g_sorted_items.sort_unstable_by(|a,b| a.bytes().cmp(b.bytes()));", ", 16, true"
	}
	return "{ let _g_sorted_map = "+mapExpr+"; let mut _g_sorted_items = "+items+"; "+sort+
		" let mut _g_sorted_slice = crate::go_slice::Slice::<"+rust+">::default(); for v in _g_sorted_items { _g_sorted_slice = _g_sorted_slice.append_values(vec![v]"+growth+"); } _g_sorted_slice }"
}

func (e Emitter) exampleSortedMapStringPrint(n *ast.CallExpr, arg ast.Expr) string {
	q := e.c.exampleSortedMapSequencePrints[n]
	if q == nil || q.p != e.p || !e.example || e.genericName != "" || q.elem != types.String ||
		len(n.Args) != 1 || n.Args[0] != arg { return "" }
	e.c.usesSlice, e.c.usesPlainSlicePrint = true, true
	return "{ let mut bytes = Vec::new(); crate::go_slice::append_print_strings(&mut bytes, &("+
		e.eval(arg, nil)+")); crate::go_string::Str::new(&bytes) }"
}
