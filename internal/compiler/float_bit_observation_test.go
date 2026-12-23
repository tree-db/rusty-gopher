package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestFloat64BitObservationProvesTypedProducersAndConsumers(t *testing.T) {
	const src = `package values
import (
	json "encoding/json"
	m "math"
)
func fromNumber(n json.Number) (uint64, bool) {
	f, err := n.Float64()
	return m.Float64bits(f), err == nil
}
func zeroWithSign() float64 {
	n := json.Number("-0")
	x, _ := n.Float64()
	return x
}
func clip(f float64) float64 { return min(max(f, -m.MaxFloat64), m.MaxFloat64) }
func operand(label string, value float64) float64 { println(label); return value }
func fromNextafter() uint64 { return m.Float64bits(m.Nextafter(m.NaN(), 1)) }
func fromZero() uint64 { return m.Float64bits(min(0.0, zeroWithSign())) }
func fromBinary32() uint64 { return m.Float64bits(float64(min(float32(zeroWithSign()), float32(0)))) }
func fromClip() uint64 { return m.Float64bits(clip(m.Inf(-1))) }
func fromStaged() uint64 {
	f := min(operand("first", 4), operand("second", 7), operand("third", 2))
	return m.Float64bits(f)
}
func exponentOnly(f float64) uint64 { return (m.Float64bits(f)) & 0x7ff0000000000000 >> 52 }
func guarded(f float64) uint64 {
	if m.IsNaN(f) || m.IsInf(f, 0) { return 0 }
	return m.Float64bits(f)
}
func unproved(f float64) uint64 { return m.Float64bits(f) }
func arithmetic(x float64) uint64 { return m.Float64bits(x / x) }
func observesNaNSign(f float64) uint64 { return m.Float64bits(f) & 0x8000000000000000 }
func savesWholeBits(f float64) uint64 {
	raw := m.Float64bits(f)
	return raw & 0x7ff0000000000000
}
func mutable(x float64) uint64 { f := 1.0; f = x; return m.Float64bits(f) }
func address(x float64) uint64 { f := 1.0; p := &f; *p = x; return m.Float64bits(f) }
func unknownMin(f float64) uint64 { return m.Float64bits(min(f, 2)) }
func bypass(f float64, skip bool) uint64 {
	if skip { goto L }
	if m.IsNaN(f) { return 0 }
L:
	return m.Float64bits(f)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "value.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	const path = "example.invalid/observable-binary64"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, standardMathPredicates: true,
		exactFloatMath: map[string]bool{},
		ordinaryAnyPackages: map[*types.Package]bool{pkg: true},
		ordinaryAnyCollectionPackages: map[*types.Package]bool{pkg: true}}
	c.collectOrdinaryJSONFloat64Calls()
	if len(c.ordinaryJSONFloat64Calls) != 2 {
		t.Fatal("the proof must use both original checked Number producer sites")
	}
	e := Emitter{c: c, p: p}
	positive := map[string]bool{"fromNumber": true, "fromNextafter": true, "fromZero": true, "fromBinary32": true,
		"fromClip": true, "fromStaged": true, "exponentOnly": true, "guarded": true}
	negative := map[string]bool{"unproved": true, "arithmetic": true, "observesNaNSign": true, "savesWholeBits": true,
		"mutable": true, "address": true, "unknownMin": true, "bypass": true}
	seen := 0
	for _, decl := range file.Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := d.Name.Name
		if !positive[name] && !negative[name] {
			continue
		}
		var cast *ast.CallExpr
		ast.Inspect(d.Body, func(n ast.Node) bool {
			a, ok := n.(*ast.CallExpr)
			if ok {
				if f := c.standardImportedFunc(p, a); f != nil && f.Pkg().Path() == "math" && f.Name() == "Float64bits" {
					cast = a
				}
			}
			return true
		})
		if cast == nil || (e.stockFloat64BitCast(cast) == "Float64bits") != positive[name] {
			t.Fatalf("%s: incorrect bit-observation admission", name)
		}
		seen++
		if name == "fromNextafter" {
			out := e.eval(cast, nil)
			if !strings.Contains(out, "{ f64::from_bits(0x7ff8000000000001u64) }") ||
				!strings.Contains(out, ".to_bits()") || strings.Contains(out, "f64::NAN") {
				t.Fatalf("Nextafter NaN branch is not canonical Go binary64: %s", out)
			}
		}
		if name == "arithmetic" {
			func() {
				defer func() {
					if _, rejected := recover().(Reject); !rejected {
						t.Error("unproved arithmetic must be refused by the actual emitter, not only its matcher")
					}
				}()
				_ = e.eval(cast, nil)
			}()
		}
	}
	if seen != len(positive)+len(negative) {
		t.Fatalf("checked %d bit observations, expected %d", seen, len(positive)+len(negative))
	}
}
