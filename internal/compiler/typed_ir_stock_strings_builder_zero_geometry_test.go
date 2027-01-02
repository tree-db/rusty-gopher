package compiler

// Private source-only observation; no Builder provider, emitter, or execution.
import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const typedIRPrivateZeroBuilderFixture = `package main

import "strings"

func main() {
	var b strings.Builder
	println(b.Len(), b.String() == "")
	n, e := b.WriteString("λ")
	first := b.String()
	f := b.WriteByte(':')
	m, g := b.WriteString("世界")
	println(n, m, e == nil, f == nil, g == nil, len(first), b.Len())
	println(first)
	print(b.String())
}
`

func TestTypedIRPrivateCanonicalZeroBuilderGeometry(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	dir := t.TempDir()
	for n, raw := range map[string]string{"go.mod": "module example.test/ordinary_strings_builder_zero\n\ngo 1.26.3\n", "main.go": typedIRPrivateZeroBuilderFixture} {
		if e := os.WriteFile(filepath.Join(dir, n), []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
	}
	before := typedIRFlagOrdinaryTree(t, dir)
	defer func() {
		if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
			t.Fatal("different untouched source")
		}
	}()
	p, e := loadTypedIR(dir, ".", "omit")
	if e != nil {
		t.Fatal(e)
	}
	var source *Package
	for _, r := range p.Packages[1:] {
		if r.Source != nil && r.Source.Type != nil && r.Source.Type.Path() == "example.test/ordinary_strings_builder_zero" {
			source = r.Source
		}
	}
	if source == nil || len(source.Type.Imports()) != 1 {
		t.Fatal("missing actual checked bytes user")
	}
	stock := source.Type.Imports()[0]
	actual, e := typedIRFlagBoundaryCanonicalStock(p, "strings")
	if e != nil || stock != actual || stock.Path() != "strings" {
		t.Fatal("different canonical strings stock owner", e)
	}

	typeName, _ := stock.Scope().Lookup("Builder").(*types.TypeName)
	if typeName == nil || typeName.IsAlias() {
		t.Fatal("missing canonical named Builder")
	}
	named, ok := typeName.Type().(*types.Named)
	if !ok || named.Obj() != typeName {
		t.Fatal("different actual stock Builder type")
	}
	sigs := map[string]struct{ params, results []types.Type }{
		"Len":         {nil, []types.Type{types.Typ[types.Int]}},
		"String":      {nil, []types.Type{types.Typ[types.String]}},
		"WriteString": {[]types.Type{types.Typ[types.String]}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}},
		"WriteByte":   {[]types.Type{types.Typ[types.Byte]}, []types.Type{types.Universe.Lookup("error").Type()}},
	}
	methodSet := func(pkg *types.Package, n *types.Named) map[string]*types.Func {
		t.Helper()
		out := map[string]*types.Func{}
		for name, s := range sigs {
			obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(n), true, pkg, name)
			f, ok := obj.(*types.Func)
			if !ok || f.Pkg() != pkg || f.Origin() != f {
				t.Fatal("different actual method", name)
			}
			sig, ok := f.Type().(*types.Signature)
			if !ok || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), types.NewPointer(n)) || !irStdSignature(typedIRStockCallableSignature(f.Type()), false, s.params, s.results) {
				t.Fatal("different actual method signature", name, f.Type())
			}
			out[name] = f
		}
		return out
	}
	targets := methodSet(stock, named)
	fields := func(n *types.Named) map[string]*types.Var {
		t.Helper()
		s, ok := n.Underlying().(*types.Struct)
		if !ok || s.NumFields() != 2 {
			t.Fatal("different Builder storage")
		}
		out := map[string]*types.Var{}
		for j := 0; j < s.NumFields(); j++ {
			f := s.Field(j)
			out[f.Name()] = f
		}
		if out["addr"] == nil || out["buf"] == nil || !types.Identical(out["addr"].Type(), types.NewPointer(n)) || !types.Identical(out["buf"].Type(), types.NewSlice(types.Typ[types.Byte])) {
			t.Fatal("different actual Builder field types")
		}
		return out
	}
	_ = fields(named)
	fs := token.NewFileSet()
	files, _, e := typedIRMathPureSelected(p.StockProfile, "strings", typedIRStringIndexPins(), fs)
	if e != nil || len(files) != 8 {
		t.Fatal("different authenticated selected strings roster", e)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{Importer: p.Compiler.ext, GoVersion: p.StockProfile.GoVersion, Sizes: p.GoSizes}
	checked, e := cfg.Check("strings", fs, files, info)
	if e != nil || checked == nil || checked == stock || !checked.Complete() {
		t.Fatal("independent selected strings checker", e)
	}
	tn, _ := checked.Scope().Lookup("Builder").(*types.TypeName)
	if tn == nil {
		t.Fatal("missing independently checked Builder")
	}
	selected, ok := tn.Type().(*types.Named)
	if !ok {
		t.Fatal("different selected named Builder")
	}
	selectedFields := fields(selected)
	selectedMethods := methodSet(checked, selected)
	for _, name := range []string{"Len", "String", "WriteString", "WriteByte"} {
		method := selectedMethods[name]
		var decl *ast.FuncDecl
		for _, f := range files {
			for _, n := range f.Decls {
				if x, ok := n.(*ast.FuncDecl); ok && info.Defs[x.Name] == method {
					if decl != nil {
						t.Fatal("duplicate actual selected method")
					}
					decl = x
				}
			}
		}
		if decl == nil || decl.Body == nil || filepath.Base(fs.Position(decl.Pos()).Filename) != "builder.go" {
			t.Fatal("missing actual selected method source", name)
		}
		sig := method.Type().(*types.Signature)
		counts := map[string]int{}
		calls := map[string]int{}
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && info.Selections[sel] != nil {
				s := info.Selections[sel]
				id, ok := ast.Unparen(sel.X).(*ast.Ident)
				if ok && info.Uses[id] == sig.Recv() {
					if s.Obj() == selectedFields[s.Obj().Name()] {
						counts[s.Obj().Name()]++
					} else if f, ok := s.Obj().(*types.Func); ok && f.Pkg() == checked {
						calls[f.Name()]++
					}
				}
			}
			if call, ok := n.(*ast.CallExpr); ok {
				switch fun := ast.Unparen(call.Fun).(type) {
				case *ast.Ident:
					if b, ok := info.Uses[fun].(*types.Builtin); ok && b == types.Universe.Lookup(b.Name()) {
						calls[b.Name()]++
					}
				case *ast.SelectorExpr:
					if obj, ok := info.Uses[fun.Sel].(*types.Builtin); ok && obj == types.Unsafe.Scope().Lookup(obj.Name()) {
						calls["unsafe."+obj.Name()]++
					}
				}
			}
			return true
		})
		if counts["buf"] == 0 ||
			(name == "Len" && calls["len"] != 1) ||
			(name == "String" && (calls["unsafe.String"] != 1 || calls["unsafe.SliceData"] != 1)) ||
			((name == "WriteString" || name == "WriteByte") && (calls["copyCheck"] != 1 || calls["append"] != 1)) {
			t.Fatal("different selected Builder body geometry", name, counts, calls)
		}
		t.Logf("ACTUAL_SELECTED_BUILDER_METHOD %s fields=%v calls=%v body=%d", name, counts, calls, len(decl.Body.List))
	}
	b, e := prepareTypedIRReachableFunctions(p)
	if e != nil || b == nil || b.Graph == nil {
		t.Fatal("actual checked reachable graph", e)
	}
	if e = lowerTypedIRInstances(p, b); e != nil {
		t.Fatal("actual ordinary Builder lower", e)
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Body == nil {
		t.Fatal("missing actual ordinary entry")
	}
	var variable *types.Var
	ast.Inspect(entry.Body, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if ok && len(spec.Names) == 1 && len(spec.Values) == 0 {
			if v, ok := source.Info.Defs[spec.Names[0]].(*types.Var); ok && types.Identical(v.Type(), named) {
				if variable != nil {
					t.Fatal("multiple actual Builder storage declarations")
				}
				variable = v
			}
		}
		return true
	})
	if variable == nil {
		t.Fatal("missing actual zero-value Builder lexical declaration")
	}
	var calls []*ast.CallExpr
	sourceCounts := map[string]int{}
	ast.Inspect(entry.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		search := source.Info.Selections[sel]
		if search == nil {
			return true
		}
		target := targets[search.Obj().Name()]
		if target == nil || search.Obj() != target {
			return true
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || source.Info.Uses[id] != variable || search.Kind() != types.MethodVal {
			t.Fatal("different actual Builder lexical receiver", sel)
		}
		calls = append(calls, c)
		sourceCounts[target.Name()]++
		return true
	})
	if len(calls) != 8 || sourceCounts["Len"] != 2 || sourceCounts["String"] != 3 || sourceCounts["WriteString"] != 2 || sourceCounts["WriteByte"] != 1 {
		t.Fatal("different actual Builder method roster", sourceCounts)
	}
	type loc struct {
		block IRBlockID
		idx   int
		op    IRInstr
	}
	defs := map[IRValueID]loc{}
	for _, blk := range entry.Blocks[1:] {
		for j, i := range blk.Instrs {
			for _, v := range i.Results {
				if _, ok := defs[v]; ok {
					t.Fatal("duplicate SSA producer")
				}
				defs[v] = loc{blk.ID, j, i}
			}
		}
	}
	physical := 0
	for _, c := range calls {
		sel := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		target := targets[sel.Sel.Name]
		ref, ok := b.Graph.Resolve(entry.Instance, c.Fun)
		if !ok || ref.Origin != target {
			t.Fatal("different actual graph method origin", target.Name(), ok)
		}
		matches := 0
		for _, blk := range entry.Blocks[1:] {
			for j, i := range blk.Instrs {
				if i.Span != p.SpanNode(c) || i.Op != IRCall {
					continue
				}
				// The checked lowering ordinarily samples the bound method, then
				// calls the callable. Observe either that actual joined geometry
				// or the canonical direct form, without granting a native owner.
				var receiver IRValueID
				form := "direct"
				var refIndex int = -1
				if i.Callee != 0 {
					method, ok := defs[i.Callee]
					if !ok || method.block != blk.ID || method.idx >= j || method.op.Op != IRMethodRef || method.op.Span != p.SpanNode(sel) || len(method.op.Inputs) != 1 || method.op.Symbol == 0 || int(method.op.Symbol) >= len(p.Symbols) || p.Symbols[method.op.Symbol].Object != target {
						continue
					}
					receiver = method.op.Inputs[0]
					form = "bound"
					refIndex = method.idx
				} else if i.Symbol != 0 && int(i.Symbol) < len(p.Symbols) && p.Symbols[i.Symbol].Object == target && len(i.Inputs) > 0 {
					receiver = i.Inputs[0]
				} else {
					continue
				}
				matches++
				physical++
				ty, e := irInterfaceValueType(p, entry, receiver)
				if e != nil || ty == nil {
					t.Fatal("missing actual receiver value type", e)
				}
				producer, ok := defs[receiver]
				if !ok {
					t.Fatal("missing actual receiver producer")
				}
				t.Logf("ACTUAL_BUILDER_CALL_FORM method=%s form=%s ref_index=%d callee=%d", target.Name(), form, refIndex, i.Callee)
				resultTypes := []string{}
				for _, v := range i.Results {
					ty, e := irInterfaceValueType(p, entry, v)
					if e != nil || ty == nil {
						t.Fatal("missing actual method result", e)
					}
					resultTypes = append(resultTypes, ty.String())
				}
				t.Logf("ACTUAL_BUILDER_PHYSICAL method=%s block=%d index=%d op=%v graph=%v receiver=%v producer=%v producer_block=%d producer_index=%d producer_places=%v inputs=%v results=%v result_types=%v", target.Name(), blk.ID, j, i.Op, ref.Kind, ty, producer.op.Op, producer.block, producer.idx, producer.op.Places, i.Inputs, i.Results, resultTypes)
			}
		}
		if matches != 1 {
			t.Fatal("different actual physical Builder call roster", target.Name(), matches)
		}
	}
	if physical != 8 || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 {
		t.Fatal("different actual physical source-only geometry", physical)
	}
	t.Log("ACTUAL_TYPED_ZERO_BUILDER_GEOMETRY selected=4 lexical=1 methods=8 physical=8 no provider/emission/runtime")
}
