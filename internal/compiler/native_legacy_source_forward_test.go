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

const typedRandSourceOwner = "example.invalid/noise"

type typedRandSourceImporter struct {
	owner    *types.Package
	standard types.Importer
}

func (i typedRandSourceImporter) Import(path string) (*types.Package, error) {
	if i.owner != nil && path == i.owner.Path() {
		return i.owner, nil
	}
	return i.standard.Import(path)
}

func typedRandSourcePackage(t *testing.T, fs *token.FileSet, imp types.Importer, path, input string) *Package {
	t.Helper()
	f, err := parser.ParseFile(fs, path+"/noise.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: imp}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
}

func TestNativeLegacySourceForwardingNeedsEveryCallerAndSingleOwnerMove(t *testing.T) {
	const direct = "package noise\nimport \"math/rand\"\n" +
		"func Draw(k int32, source rand.Source) int32 {\n" +
		" r := rand.New(source)\n return k + r.Int31()\n}\n" +
		"func bridged(seed int64) int32 { return Draw(3, rand.NewSource(seed)) }\n"
	const caller = "package consumer\nimport (\"math/rand\"; \"example.invalid/noise\")\n" +
		"func use(seed int64) int32 { return noise.Draw(7, rand.NewSource(seed)) }\n"
	for _, tc := range []struct {
		name, owner, client string
		allowed             bool
		cache               bool
	}{
		{"both direct sites", direct, caller, true, false},
		{"owned independent cache", strings.Replace(direct, "return k +", "data := []byte{0,0}; _,_ = r.Read(data); return k +", 1), caller, true, true},
		{"stored callable", direct, caller + "var callable = noise.Draw\n", false, false},
		{"aliased source", direct, strings.Replace(caller, "return noise.Draw(7, rand.NewSource(seed))", "s := rand.NewSource(seed); return noise.Draw(7, s)", 1), false, false},
		{"custom source", direct, caller + "type custom struct{}\nfunc (custom) Seed(int64) {}\nfunc (custom) Int63() int64 { return 1 }\nfunc other() int32 { return noise.Draw(7, custom{}) }\n", false, false},
		{"repeated construction", strings.Replace(direct, "r := rand.New(source)\n return k + r.Int31()", "for { r := rand.New(source); return k + r.Int31() }", 1), caller, false, false},
		{"source read after adoption", strings.Replace(direct, "return k +", "source.Seed(2); return k +", 1), caller, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			canonical := importer.Default()
			primary := typedRandSourcePackage(t, fs, canonical, typedRandSourceOwner, tc.owner)
			client := typedRandSourcePackage(t, fs, typedRandSourceImporter{owner: primary.Type, standard: canonical}, typedRandSourceOwner+"/consumer", tc.client)
			c := &Compiler{fs: fs, pkgs: map[string]*Package{primary.ImportPath: primary, client.ImportPath: client}, standardLegacyRand: true}
			c.collectNativeLegacyRand()
			target := primary.Type.Scope().Lookup("Draw").(*types.Func)
			q := c.legacyRandSourceFunctions[target]
			if !tc.allowed {
				if q != nil || len(c.legacyRandSourceCalls) != 0 {
					t.Fatal("unclosed interface/callable use must not change the Rust ABI")
				}
				return
			}
			if q == nil || q.index != 1 || len(c.legacyRandSourceCalls) != 2 || len(c.legacyRandLocals) != 1 ||
				c.legacyRandReadOrder != tc.cache || !c.legacyRandInt31Order {
				t.Fatal("expected two direct canonical constructor sites and one checked local Rand")
			}
			e := Emitter{c: c, p: client}
			if !e.importLegacyRand(client.Files[0], goLegacyRandPath) {
				t.Fatal("the physically different caller's exact Source construction must own its import")
			}
			var lowered string
			for raw := range ast.Preorder(client.Files[0]) {
				if call, ok := raw.(*ast.CallExpr); ok && c.legacyRandSourceCalls[call].seed != nil {
					lowered = e.emitLegacyRandSourceArgument(call, 1)
					if e.emitLegacyRandSourceArgument(call, 0) != "" {
						t.Fatal("ordinary adjacent argument was changed")
					}
				}
			}
			if lowered != "crate::go_legacy_rand::Seeded::new(g_seed)" {
				t.Fatalf("fresh caller seed was not evaluated once at the argument: %q", lowered)
			}
			e.p = primary
			want := "let g_r = g_source;\n"
			if tc.cache {
				want = "let g_r = crate::go_legacy_rand::SeededWithRead::from_source(g_source);\n"
			}
			if got := e.emitLegacyRandDecl(q.decl); got != want || !c.usedLegacyRandSource {
				t.Fatalf("expected to consume the live source without reseeding, got %q", got)
			}
		})
	}
}
