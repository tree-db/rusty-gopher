package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const typedIRPrivateScannerLinesFixture = `package main

import (
	"bufio"
	"strings"
)

func main() {
	s := bufio.NewScanner(strings.NewReader("alpha\r\n\nλ世界\nlast"))
	n := 0
	first := ""
	for s.Scan() {
		line := s.Text()
		if n == 0 {
			first = line
		}
		println(line)
		n++
	}
	println(n, s.Err() == nil, first)
}
`

// Pure source/IR observer. This does not grant a bufio initializer,
// constructor, method, effect or runtime owner.
func TestTypedIRPrivateCanonicalScannerLinesGeometry(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	dir := t.TempDir()
	for name, body := range map[string]string{"main.go": typedIRPrivateScannerLinesFixture, "go.mod": "module example.test/ordinary_bufio_scanner_lines\n\ngo 1.26.3\n"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	before := typedIRFlagOrdinaryTree(t, dir)
	defer func() {
		if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
			t.Fatal("different untouched local source")
		}
	}()
	p, e := loadTypedIR(dir, ".", "omit")
	if e != nil {
		t.Fatal(e)
	}
	var source *Package
	for _, row := range p.Packages[1:] {
		if row.Source != nil && row.Source.Type != nil && row.Source.Type.Path() == "example.test/ordinary_bufio_scanner_lines" {
			source = row.Source
		}
	}
	if source == nil || source.Info == nil || len(source.Type.Imports()) != 2 {
		t.Fatal("different ordinary checked imports")
	}
	imports := map[string]*types.Package{}
	for _, dep := range source.Type.Imports() {
		actual, e := typedIRFlagBoundaryCanonicalStock(p, dep.Path())
		if e != nil || actual != dep {
			t.Fatal("different canonical actual imported package", dep, e)
		}
		imports[dep.Path()] = dep
	}
	bufio, strings := imports["bufio"], imports["strings"]
	if bufio == nil || strings == nil {
		t.Fatal("missing actual canonical direct imports")
	}
	actualIO, e := p.Compiler.ext.Import("io")
	if e != nil || actualIO == nil || !actualIO.Complete() {
		t.Fatal("missing canonical io export", e)
	}
	reader, _ := actualIO.Scope().Lookup("Reader").(*types.TypeName)
	scannerObj, _ := bufio.Scope().Lookup("Scanner").(*types.TypeName)
	stringReaderObj, _ := strings.Scope().Lookup("Reader").(*types.TypeName)
	if reader == nil || scannerObj == nil || stringReaderObj == nil || scannerObj.IsAlias() || stringReaderObj.IsAlias() {
		t.Fatal("missing canonical Reader/Scanner objects")
	}
	scanner, ok := scannerObj.Type().(*types.Named)
	if !ok || scanner.Obj() != scannerObj {
		t.Fatal("different actual scanner nominal type")
	}
	ptr := types.NewPointer(scanner)
	shape, ok := scanner.Underlying().(*types.Struct)
	if !ok {
		t.Fatal("different actual Scanner record")
	}
	fieldNames := []string{}
	for j := 0; j < shape.NumFields(); j++ {
		v := shape.Field(j)
		if v.Pkg() != bufio {
			t.Fatal("different actual Scanner field owner")
		}
		fieldNames = append(fieldNames, v.Name())
		t.Logf("ACTUAL_SCANNER_FIELD index=%d name=%s type=%s", j, v.Name(), v.Type())
	}
	if !reflect.DeepEqual(fieldNames, []string{"r", "split", "maxTokenSize", "token", "buf", "start", "end", "err", "empties", "scanCalled", "done"}) {
		t.Fatal("different actual Scanner fields", fieldNames)
	}
	targets := map[string]*types.Func{}
	for name, sig := range map[string]struct{ params, results []types.Type }{
		"NewScanner": {[]types.Type{reader.Type()}, []types.Type{ptr}},
		"NewReader":  {[]types.Type{types.Typ[types.String]}, []types.Type{types.NewPointer(stringReaderObj.Type())}},
		"Scan":       {nil, []types.Type{types.Typ[types.Bool]}}, "Text": {nil, []types.Type{types.Typ[types.String]}}, "Err": {nil, []types.Type{types.Universe.Lookup("error").Type()}},
	} {
		var f *types.Func
		if name == "NewScanner" {
			f, _ = bufio.Scope().Lookup(name).(*types.Func)
		} else if name == "NewReader" {
			f, _ = strings.Scope().Lookup(name).(*types.Func)
		} else {
			sel := types.NewMethodSet(ptr).Lookup(bufio, name)
			if sel != nil {
				f, _ = sel.Obj().(*types.Func)
			}
		}
		if f == nil || f.Origin() != f || !irStdSignature(typedIRStockCallableSignature(f.Type()), false, sig.params, sig.results) {
			t.Fatal("different exact callable", name, f)
		}
		fsig := f.Type().(*types.Signature)
		if name == "NewScanner" || name == "NewReader" {
			if fsig.Recv() != nil {
				t.Fatal("different direct constructor signature", name)
			}
		} else if fsig.Recv() == nil || !types.Identical(fsig.Recv().Type(), ptr) {
			t.Fatal("different actual pointer receiver", name)
		}
		targets[name] = f
	}
	// Separate selected Go source and typed initializer observations.
	fs := token.NewFileSet()
	files, receipt, e := typedIRMathPureSelected(p.StockProfile, "bufio", map[string]string{"bufio.go": "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b", "scan.go": "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"}, fs)
	if e != nil || len(files) != 2 {
		t.Fatal("different exact selected bufio source", e)
	}
	info := typedIRMathPureInfo()
	cfg := types.Config{Importer: p.Compiler.ext, GoVersion: p.StockProfile.GoVersion, Sizes: p.GoSizes}
	checked, e := cfg.Check("bufio", fs, files, info)
	if e != nil || checked == nil || checked == bufio || !checked.Complete() {
		t.Fatal("independent selected bufio checker", e)
	}
	meta := p.StockProfile.packages["bufio"]
	selectedImports := []string{}
	for _, dep := range checked.Imports() {
		selectedImports = append(selectedImports, dep.Path())
	}
	if !typedIRStockInventorySameSet(meta.Imports, selectedImports) {
		t.Fatal("different actual selected bufio dependencies", meta.Imports, selectedImports)
	}
	t.Logf("ACTUAL_SCANNER_SELECTED_FILES count=%d root=%s imports=%v", len(files), receipt.root, selectedImports)
	if len(info.InitOrder) == 0 {
		t.Fatal("missing actual selected bufio startup inventory")
	}
	for j, row := range info.InitOrder {
		if row == nil || row.Rhs == nil || len(row.Lhs) != 1 || row.Lhs[0] == nil || row.Lhs[0].Pkg() != checked {
			t.Fatal("different actual selected initializer", j)
		}
		calls := []string{}
		ast.Inspect(row.Rhs, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch f := ast.Unparen(call.Fun).(type) {
			case *ast.SelectorExpr:
				if obj := info.Uses[f.Sel]; obj != nil {
					calls = append(calls, obj.String())
				}
			case *ast.Ident:
				if obj := info.Uses[f]; obj != nil {
					calls = append(calls, obj.String())
				}
			}
			return true
		})
		t.Logf("ACTUAL_SCANNER_INITIALIZER index=%d name=%s rhs=%T calls=%v", j, row.Lhs[0].Name(), row.Rhs, calls)
	}
	selectedObj, _ := checked.Scope().Lookup("Scanner").(*types.TypeName)
	if selectedObj == nil {
		t.Fatal("different selected Scanner type")
	}
	selectedPtr := types.NewPointer(selectedObj.Type())
	selected := map[string]*types.Func{}
	for _, name := range []string{"NewScanner", "ScanLines"} {
		selected[name], _ = checked.Scope().Lookup(name).(*types.Func)
	}
	for _, name := range []string{"Scan", "Text", "Err"} {
		sel := types.NewMethodSet(selectedPtr).Lookup(checked, name)
		if sel != nil {
			selected[name], _ = sel.Obj().(*types.Func)
		}
	}
	for _, name := range []string{"NewScanner", "ScanLines", "Scan", "Text", "Err"} {
		owner := selected[name]
		if owner == nil {
			t.Fatal("missing selected function origin", name)
		}
		var decl *ast.FuncDecl
		for _, file := range files {
			for _, raw := range file.Decls {
				if x, ok := raw.(*ast.FuncDecl); ok && info.Defs[x.Name] == owner {
					if decl != nil {
						t.Fatal("duplicate selected declaration")
					}
					decl = x
				}
			}
		}
		if decl == nil || decl.Body == nil || filepath.Base(fs.Position(decl.Pos()).Filename) != "scan.go" {
			t.Fatal("different actual selected scanner body", name)
		}
		fields := map[string]int{}
		calls := map[string]int{}
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if ss := info.Selections[sel]; ss != nil {
					fields[ss.Obj().Name()]++
				}
			}
			if c, ok := n.(*ast.CallExpr); ok {
				switch f := ast.Unparen(c.Fun).(type) {
				case *ast.SelectorExpr:
					if sel := info.Selections[f]; sel != nil {
						calls[sel.Obj().String()]++
					} else if obj := info.Uses[f.Sel]; obj != nil {
						calls[obj.String()]++
					}
				case *ast.Ident:
					if obj := info.Uses[f]; obj != nil {
						calls[obj.Name()]++
					}
				}
			}
			return true
		})
		if name == "NewScanner" {
			var split, maximum bool
			ast.Inspect(decl.Body, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if ok {
					split = split || info.Uses[id] == selected["ScanLines"]
					maximum = maximum || info.Uses[id] == checked.Scope().Lookup("MaxScanTokenSize")
				}
				return true
			})
			if !split || !maximum {
				t.Fatal("missing selected default split and maximum")
			}
		}
		if name == "Scan" && (fields["split"] == 0 || fields["Read"] == 0 || fields["token"] == 0) {
			t.Fatal("missing selected actual read/split/token geometry", fields)
		}
		if name == "Text" && fields["token"] != 1 {
			t.Fatal("missing selected snapshot token geometry", fields)
		}
		if name == "Err" && fields["err"] == 0 {
			t.Fatal("missing selected EOF/error geometry", fields)
		}
		t.Logf("ACTUAL_SCANNER_SELECTED_BODY name=%s fields=%v calls=%v", name, fields, calls)
	}
	b, e := prepareTypedIRReachableFunctions(p)
	if e != nil || b == nil || b.Graph == nil {
		t.Fatal("actual checked reachable graph", e)
	}
	if e = lowerTypedIRInstances(p, b); e != nil {
		t.Fatal("actual ordinary scanner lower", e)
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Body == nil {
		t.Fatal("missing actual ordinary entry")
	}
	type loc struct {
		block IRBlockID
		index int
		op    IRInstr
	}
	defs := map[IRValueID]loc{}
	for _, block := range entry.Blocks[1:] {
		for j, i := range block.Instrs {
			for _, v := range i.Results {
				if _, ok := defs[v]; ok {
					t.Fatal("duplicate physical producer")
				}
				defs[v] = loc{block.ID, j, i}
			}
		}
	}
	var variable *types.Var
	ast.Inspect(entry.Body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 {
			return true
		}
		if id, ok := assign.Lhs[0].(*ast.Ident); ok {
			if v, ok := source.Info.Defs[id].(*types.Var); ok && types.Identical(v.Type(), ptr) {
				if variable != nil {
					t.Fatal("multiple scanner lexical slots")
				}
				variable = v
			}
		}
		return true
	})
	if variable == nil {
		t.Fatal("missing lexical scanner pointer slot")
	}
	sourceCalls := map[*ast.CallExpr]*types.Func{}
	ast.Inspect(entry.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		f, _ := source.Info.Uses[sel.Sel].(*types.Func)
		if f == nil || targets[f.Name()] != f {
			return true
		}
		if s := source.Info.Selections[sel]; s != nil {
			id, ok := ast.Unparen(sel.X).(*ast.Ident)
			if !ok || source.Info.Uses[id] != variable || s.Kind() != types.MethodVal || s.Obj() != f {
				t.Fatal("different source scanner receiver")
			}
		}
		sourceCalls[c] = f
		return true
	})
	if len(sourceCalls) != 5 {
		t.Fatal("different source constructor/method roster", len(sourceCalls))
	}
	physical := 0
	counts := map[string]int{}
	for c, target := range sourceCalls {
		ref, ok := b.Graph.Resolve(entry.Instance, c.Fun)
		if !ok || ref.Origin != target {
			t.Fatal("different actual checked graph origin", target, ok)
		}
		matches := 0
		for _, block := range entry.Blocks[1:] {
			for j, i := range block.Instrs {
				if i.Op != IRCall || i.Span != p.SpanNode(c) {
					continue
				}
				form := "direct"
				var sampled []IRValueID
				if i.Callee != 0 {
					m, ok := defs[i.Callee]
					if !ok || m.op.Op != IRMethodRef || m.op.Symbol == 0 || int(m.op.Symbol) >= len(p.Symbols) || p.Symbols[m.op.Symbol].Object != target {
						continue
					}
					form = "bound"
					sampled = append(sampled, m.op.Inputs...)
				} else if i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) || p.Symbols[i.Symbol].Object != target {
					continue
				}
				sampled = append(sampled, i.Inputs...)
				producers := []string{}
				for _, v := range sampled {
					producer, ok := defs[v]
					if !ok {
						t.Fatal("missing sampled physical producer", v)
					}
					ty, e := irInterfaceValueType(p, entry, v)
					if e != nil || ty == nil {
						t.Fatal("missing sampled physical type", e)
					}
					producers = append(producers, fmt.Sprintf("%s:%v", ty, producer.op.Op))
				}
				results := []string{}
				for _, v := range i.Results {
					ty, e := irInterfaceValueType(p, entry, v)
					if e != nil || ty == nil {
						t.Fatal("missing physical result", e)
					}
					results = append(results, ty.String())
				}
				matches++
				physical++
				counts[target.Name()]++
				t.Logf("ACTUAL_SCANNER_PHYSICAL target=%s form=%s block=%d index=%d inputs=%v producers=%v results=%v", target.Name(), form, block.ID, j, sampled, producers, results)
			}
		}
		if matches != 1 {
			t.Fatal("different actual physical scanner call roster", target, matches)
		}
	}
	if physical != 5 || len(counts) != 5 || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 {
		t.Fatal("different actual source-only scanner geometry", physical, counts)
	}
	t.Logf("ACTUAL_TYPED_SCANNER_LINES_GEOMETRY selected=5 initializers=%d lexical=1 source_calls=5 physical=5 no_provider_no_runtime", len(info.InitOrder))
}
