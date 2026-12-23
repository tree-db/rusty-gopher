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

func TestNativeSeededLegacyInt31MaintainsClosedReceiverAndOneDraw(t *testing.T) {
	const input = `package noise
import "math/rand"
func one(seed int64) int32 {
	r := rand.New(rand.NewSource(seed))
	return r.Int31()
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "prng.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/noise"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, standardLegacyRand: true}
	c.collectNativeLegacyRand()
	if len(c.legacyRandLocals) != 1 || !c.legacyRandInt31Order || c.legacyRandUint64Order {
		t.Fatal("a canonical local Int31 needs its own typed effect guard without claiming Uint64")
	}
	e := Emitter{c: c, p: p}
	var converted *ast.CallExpr
	for raw := range ast.Preorder(f) {
		if call, ok := raw.(*ast.CallExpr); ok {
			method, id := e.legacyRandMethod(call)
			if id != nil && method == "int31" {
				converted = call
				break
			}
		}
	}
	if converted == nil {
		t.Fatal("the actual typed Int31 call was not retained")
	}
	emitted := e.emitLegacyRandMethod(converted)
	if !c.usedLegacyRandInt31 || c.usedLegacyRandUint64 ||
		strings.Count(emitted, ".uint32()") != 1 || !strings.Contains(emitted, " >> 1u32) as i32") {
		t.Fatalf("want exactly one live sample projected to i32, got %q", emitted)
	}

	// Identical AST and stock method object but no certified seeded receiver
	// is still not a recognized portable operation.
	unowned := Emitter{p: p, c: &Compiler{standardLegacyRand: true}}
	if method, id := unowned.legacyRandMethod(converted); method != "" || id != nil {
		t.Fatal("stock Int31 on an unowned Rand must stay unadmitted")
	}
}
