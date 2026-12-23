//go:build gojq_original_argv_qualification

package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type originalStockBigIntUse struct {
	File   string   `json:"file"`
	Line   int      `json:"line"`
	Kind   string   `json:"kind"`
	Object string   `json:"object"`
}

// reportOriginalGoJQStockBigIntBindings shares the existing control probe's
// authenticated native load. It neither changes the startup plan nor
// claims that any reported operation has been lowered.
func reportOriginalGoJQStockBigIntBindings(t *testing.T, c *Compiler, root string) {
	t.Helper()
	if c.pkgs["github.com/itchyny/gojq"] == nil || c.pkgs["github.com/itchyny/gojq/cli"] == nil ||
		c.pkgs["github.com/itchyny/gojq/cmd/gojq"] == nil || c.pkgs["math/big"] != nil {
		t.Fatal("actual GoJQ command and both dependencies were not typed as the expected graph")
	}
	filePins := map[string]string{
		"cli/encoder.go": "71786372c27e6eaef395bf3ab9938e9e1a6e48c6ca1f112c399bb31407426eed",
		"compare.go": "c95c92e3c825273672f2bb815abecb94673803f5a0d0191b2e7244bd43484324",
		"encoder.go": "e9d850e61267fc4009093b1b3a0b0bdba903d6c44dd9d75543cdf05e9e3e80cc",
		"func.go": "1f0f1c8470c7550636322cca3bdc3694c9e04156c7abfde4d95aae3f00a1fcee",
		"normalize.go": "5618f4feeb8e7edc0ef004ea7db35d4fbe8c05f3fc7267ed4eb1582baebe6a7b",
		"operator.go": "0912cc349ec7944eb8ddd829ebfde95ace226adc89bc1dfa1afc62b51c9ce2ad",
		"type.go": "dfa021af296dc39972b14991beda8de49097ce3d805d9e37112059a27b1cad6a",
	}
	imports := map[string]int{}
	records := []originalStockBigIntUse{}
	methods := map[string]int{}
	appendSites := []originalBigIntAppendSite{}
	refs := map[string]int{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			at := c.fs.File(file.Pos())
			if at == nil {
				t.Fatal("typed file has no path")
			}
			logical, err := filepath.Rel(root, at.Name())
			if err != nil || !filepath.IsLocal(logical) {
				continue
			}
			name := filepath.ToSlash(logical)
			current := func(pos ast.Node, kind, object string) {
				records = append(records, originalStockBigIntUse{name, c.fs.PositionFor(pos.Pos(), false).Line, kind, object})
			}
			var binding *types.PkgName
			for _, im := range file.Imports {
				if selectedTestImport(im) != "math/big" {
					continue
				}
				binding = testImportObject(p, im)
				if binding == nil || binding.Pkg() != p.Type || binding.Imported().Path() != "math/big" ||
					binding.Name() == "." || binding.Name() == "_" || imports[name] != 0 {
					t.Fatalf("non-exact stock binding in %s", name)
				}
				raw, err := os.ReadFile(at.Name())
				if want := filePins[name]; err != nil || want == "" || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
					t.Fatalf("unrecognized original math/big input %s: %v", name, err)
				}
				imports[name] = c.fs.PositionFor(im.Pos(), false).Line
				current(im, "typed-import", "math/big")
			}
			parents := parentNodes(file)
			ast.Inspect(file, func(node ast.Node) bool {
				switch s := node.(type) {
				case *ast.Ident:
					if binding != nil && p.Info.Uses[s] == binding {
						selector, ok := parents[s].(*ast.SelectorExpr)
						if !ok || selector.X != s {
							t.Fatalf("math/big name used outside exact qualifier: %s", c.fs.PositionFor(s.Pos(), false))
						}
						obj := p.Info.Uses[selector.Sel]
						if obj == nil || obj.Pkg() != binding.Imported() || obj.Parent() != binding.Imported().Scope() {
							t.Fatalf("unproved stock math/big declaration: %s", c.fs.PositionFor(selector.Pos(), false))
						}
						current(selector, "typed-qualified-use", obj.Name())
						refs[name+":"+obj.Name()]++
					}
				case *ast.SelectorExpr:
					sel := p.Info.Selections[s]
					if sel == nil || sel.Obj().Pkg() == nil || sel.Obj().Pkg().Path() != "math/big" {
						return true
					}
					fn, _ := sel.Obj().(*types.Func)
					if fn == nil {
						t.Fatalf("unexpected stock math/big field: %s", c.fs.PositionFor(s.Pos(), false))
					}
					host := fixtureOuter(s, parents)
					site := "typed-method-value-or-expr"
					if call, ok := parents[host].(*ast.CallExpr); ok && ast.Unparen(call.Fun) == s {
						site = "typed-direct-method-call"
						if fn.Name() == "Append" {
							row := originalGoJQBigIntAppendScratch(t, c, p, name, parents, s, call, fn)
							appendSites = append(appendSites, row)
						}
					}
					signature := fn.Type().(*types.Signature)
					receiver := signature.Recv()
					if receiver == nil {
						t.Fatalf("untyped stock math/big receiver: %s", c.fs.PositionFor(s.Pos(), false))
					}
					ptr, _ := types.Unalias(receiver.Type()).(*types.Pointer)
					if ptr == nil {
						t.Fatalf("not a stock math/big pointer method: %s", c.fs.PositionFor(s.Pos(), false))
					}
					named, ok := ptr.Elem().(*types.Named)
					if !ok || named.Obj() != fn.Pkg().Scope().Lookup("Int") {
						t.Fatalf("unexpected stock math/big receiver: %s", c.fs.PositionFor(s.Pos(), false))
					}
					current(s, site, fn.Name())
					methods[name+":"+fn.Name()]++
				}
				return true
			})
		}
	}
	if len(imports) != len(filePins) || imports["compare.go"] != 5 || refs["compare.go:Int"] != 2 ||
		methods["compare.go:Cmp"] != 1 || methods["normalize.go:SetUint64"] != 3 ||
		methods["normalize.go:SetString"] != 1 || methods["normalize.go:Int64"] != 1 ||
		methods["operator.go:DivMod"] != 1 || refs["operator.go:NewInt"] < 2 ||
		methods["cli/encoder.go:Append"] != 1 || methods["encoder.go:Append"] != 1 || len(appendSites) != 2 {
		t.Fatalf("pinned GoJQ typed math/big frontiers changed: imports %v qualifiers %v calls %v", imports, refs, methods)
	}
	sort.Slice(records, func(i, j int) bool {
		x, y := records[i], records[j]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		if x.Kind != y.Kind {
			return x.Kind < y.Kind
		}
		return x.Object < y.Object
	})
	raw, err := json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ORIGINAL_GOJQ_MATH_BIG_TYPED_CENSUS=%s", raw)
	sort.Slice(appendSites, func(i, j int) bool { return appendSites[i].File < appendSites[j].File })
	for i, want := range []struct {
		file, sink string
		line       int
	}{
		{"cli/encoder.go", "github.com/itchyny/gojq/cli.write", 58},
		{"encoder.go", "io.Write", 64},
	} {
		row := appendSites[i]
		if row.File != want.file || row.Line != want.line || row.OuterSink != want.sink || row.StorageBytes != 64 {
			t.Fatalf("unexpected unchanged encoder BigInt site: %+v", row)
		}
	}
	raw, err = json.Marshal(appendSites)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ORIGINAL_GOJQ_MATH_BIG_APPEND_SCRATCH=%s", raw)
}

type originalBigIntAppendSite struct {
	File         string `json:"file"`
	Line         int    `json:"line"`
	StorageBytes int64  `json:"array_storage_bytes"`
	OuterSink    string `json:"outer_sink"`
}

// This certifies type and source shape, not effect safety. In particular a live
// array view and a synchronous outer writer must still be lowered in Go order.
// Do not infer the receiver's non-nilness or substitute a fresh private vector.
func originalGoJQBigIntAppendScratch(t *testing.T, c *Compiler, p *Package, file string, parents map[ast.Node]ast.Node, sel *ast.SelectorExpr, call *ast.CallExpr, method *types.Func) originalBigIntAppendSite {
	t.Helper()
	row := originalBigIntAppendSite{File: file, Line: c.fs.PositionFor(call.Pos(), false).Line}
	signature := method.Type().(*types.Signature)
	rawBytes := types.NewSlice(types.Typ[types.Uint8])
	orig := p.Info.Selections[sel]
	if orig == nil || orig.Kind() != types.MethodVal || len(orig.Index()) != 1 || orig.Obj() != method ||
		p.Info.Uses[sel.Sel] != method || method.Origin() != method || call.Ellipsis.IsValid() ||
		signature.Recv() == nil || !types.Identical(orig.Recv(), signature.Recv().Type()) ||
		len(call.Args) != 2 || !exactCallSignatureTypes(signature, []types.Type{rawBytes, types.Typ[types.Int]}, []types.Type{rawBytes}) {
		t.Fatalf("not a direct, exact GoJQ BigInt append at %s:%d", row.File, row.Line)
	}
	base := p.Info.Types[call.Args[1]].Value
	window, _ := ast.Unparen(call.Args[0]).(*ast.SliceExpr)
	if window == nil || window.Slice3 || window.Low != nil || window.High == nil || window.Max != nil ||
		base == nil || base.Kind() != constant.Int || base.ExactString() != "10" ||
		!types.Identical(p.Info.TypeOf(window), rawBytes) {
		t.Fatalf("not the ordinary base-10 empty scratch view at %s:%d", row.File, row.Line)
	}
	high := p.Info.Types[window.High].Value
	storage, _ := ast.Unparen(window.X).(*ast.SelectorExpr)
	if storage == nil || high == nil || high.Kind() != constant.Int || high.ExactString() != "0" {
		t.Fatalf("not the real addressable first-byte window at %s:%d", row.File, row.Line)
	}
	field := p.Info.Selections[storage]
	if field == nil || field.Kind() != types.FieldVal || len(field.Index()) != 1 || !p.Info.Types[storage].Addressable() {
		t.Fatalf("not a direct addressable GoJQ encoder field: %s:%d", row.File, row.Line)
	}
	array, _ := field.Type().(*types.Array)
	owner, _ := ast.Unparen(storage.X).(*ast.Ident)
	if array == nil || owner == nil || !types.Identical(array.Elem(), types.Typ[types.Uint8]) {
		t.Fatalf("not an ordinary byte-array field: %s:%d", row.File, row.Line)
	}
	var d *ast.FuncDecl
	for node := ast.Node(call); node != nil; node = parents[node] {
		if f, ok := node.(*ast.FuncDecl); ok {
			d = f
			break
		}
	}
	if d == nil || d.Recv == nil || len(d.Recv.List) != 1 || len(d.Recv.List[0].Names) != 1 ||
		p.Info.Defs[d.Recv.List[0].Names[0]] == nil || p.Info.Uses[owner] != p.Info.Defs[d.Recv.List[0].Names[0]] {
		t.Fatalf("the scratch base is not the enclosing receiver binding: %s:%d", row.File, row.Line)
	}
	outerExpr := fixtureOuter(call, parents)
	sink, _ := parents[outerExpr].(*ast.CallExpr)
	if sink == nil || len(sink.Args) == 0 || sink.Args[0] != outerExpr {
		t.Fatalf("the scratch append is not first argument of its live outer consumer: %s:%d", row.File, row.Line)
	}
	receiver, _ := ast.Unparen(sink.Fun).(*ast.SelectorExpr)
	if receiver == nil {
		t.Fatalf("can't certify the outer GoJQ writer at %s:%d", row.File, row.Line)
	}
	outer := p.Info.Selections[receiver]
	if outer == nil || outer.Kind() != types.MethodVal || outer.Obj() == nil || outer.Obj().Pkg() == nil ||
		outer.Obj() != p.Info.Uses[receiver.Sel] {
		t.Fatalf("not a typed outer GoJQ writer at %s:%d", row.File, row.Line)
	}
	row.StorageBytes = array.Len()
	row.OuterSink = outer.Obj().Pkg().Path() + "." + outer.Obj().Name()
	return row
}
