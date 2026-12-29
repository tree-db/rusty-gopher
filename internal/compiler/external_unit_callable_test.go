package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const unitCallableTestSource = `package pilot_test
import "testing"
func static(x, y, c uint) (uint, uint) { return x + y + c, 0 }
func TestPilot(t *testing.T) {
	verify := func(f func(uint, uint, uint) (z, cout uint), x, y, c uint) {
		got, high := f(x, y, c)
		if got != 3 || high != 0 {
			t.Errorf("got %d %d", got, high)
		}
	}
	verify(static, 1, 2, 0)
}
`

func checkedUnitCallableTest(t *testing.T, fs *token.FileSet, path, src string) (*ast.File, *types.Info, *types.Package) {
	t.Helper()
	file, err := parser.ParseFile(fs, path, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}
	p, err := cfg.Check(file.Name.Name, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	return file, info, p
}

func TestExternalUnitCallableProof(t *testing.T) {
	const invoke = "verify(static, 1, 2, 0)"
	const result = "got, high := f(x, y, c)"
	const wrapper = "func(x, y, c uint) (z, cout uint) { return static(y, x, c) }"
	for _, tc := range []struct {
		name string
		edit func(string) string
		want int
	}{
		{"typed target", func(s string) string { return s }, 1},
		{"alias chain", func(s string) string {
			return strings.Replace(strings.ReplaceAll(s, "uint", "Word"), "func static", "type Word = Width\ntype Width = uint\nfunc static", 1)
		}, 1},
		{"defined word", func(s string) string {
			return strings.Replace(strings.ReplaceAll(s, "uint", "Word"), "func static", "type Word uint\nfunc static", 1)
		}, 0},
		{"no captures", func(s string) string {
			return strings.Replace(s, `t.Errorf("got %d %d", got, high)`, "_, _ = got, high", 1)
		}, 1},
		{"other capture", func(s string) string {
			s = strings.Replace(s, "verify :=", "want := uint(3); verify :=", 1)
			return strings.Replace(s, "got != 3", "got != want", 1)
		}, 0},
		{"nested use", func(s string) string {
			return strings.Replace(s, invoke, invoke+"; _ = func() { "+invoke+" }", 1)
		}, 0},
		{"deferred use", func(s string) string {
			return strings.Replace(s, invoke, invoke+"; defer "+invoke, 1)
		}, 0},
		{"direct wrapper", func(s string) string { return strings.Replace(s, invoke, "verify("+wrapper+", 1, 2, 0)", 1) }, 1},
		{"async helper", func(s string) string { return strings.Replace(s, invoke, "go "+invoke, 1) }, 0},
		{"deferred helper", func(s string) string { return strings.Replace(s, invoke, "defer "+invoke, 1) }, 0},
		{"nil callback", func(s string) string { return strings.Replace(s, invoke, "verify(nil, 1, 2, 0)", 1) }, 0},
		{"mixed targets", func(s string) string { return strings.Replace(s, invoke, invoke+"; verify(nil, 3, 0, 0)", 1) }, 0},
		{"unproved binding", func(s string) string { return strings.Replace(s, invoke, "pick := static; verify(pick, 1, 2, 0)", 1) }, 0},
		{"capturing wrapper", func(s string) string {
			return strings.Replace(s, invoke, "outside := uint(2); verify("+strings.Replace(wrapper, "y, x, c)", "outside, x, c)", 1)+", 1, 2, 0)", 1)
		}, 0},
		{"helper escapes", func(s string) string {
			return strings.Replace(s, invoke, "escape := verify; escape(static, 1, 2, 0)", 1)
		}, 0},
		{"formal reassigned", func(s string) string { return strings.Replace(s, result, result+"; f = static", 1) }, 0},
		{"second indirect call", func(s string) string { return strings.Replace(s, result, result+"; _, _ = f(x, y, c)", 1) }, 0},
		{"signed shape", func(s string) string { return strings.ReplaceAll(s, "uint", "int") }, 0},
		{"tuple shape", func(s string) string {
			return strings.Replace(s, result, "var got, high uint; got, high = f(x, y, c)", 1)
		}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, info, pkg := checkedUnitCallableTest(t, fs, "pilot_test.go", tc.edit(unitCallableTestSource))
			target := pkg.Scope().Lookup("static").(*types.Func)
			root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			for _, found := range []bool{true, false} {
				plan := &externalUnitCallablePlan{
					formals: map[*types.Var]*ast.FuncLit{}, calls: map[*ast.CallExpr]*types.Var{},
					arguments: map[*ast.CallExpr]externalUnitCallableArgument{},
				}
				plan.addRoot(info, root, map[*types.Func]bool{target: found}, indexExternalUnitCallableUses(info),
					func(*ast.FuncDecl, *ast.FuncLit, map[*ast.CallExpr]externalUnitCallableArgument) bool { return true })
				want := 0
				if found {
					want = tc.want
				}
				if len(plan.formals) != want || len(plan.calls) != want || len(plan.arguments) != want {
					t.Fatalf("authenticated target = %v, plan sizes = %d/%d/%d, want %d", found,
						len(plan.formals), len(plan.calls), len(plan.arguments), want)
				}
			}
		})
	}
}

const unitCallablePairTestSource = `package pilot_test
import "testing"
` + unitCallablePairTestBody

const unitCallablePairTestBody = `func pair(x, y uint) (uint, uint) { return x - y, y }
func TestPair(t *testing.T) {
	check := func(f func(uint, uint) (hi, lo uint), x, y uint) {
		hi, lo := f(x, y)
		if hi != 13 || lo != 4 { t.Errorf("got %d %d", hi, lo) }
	}
	check(pair, 17, 4)
	check(func(x, y uint) (uint, uint) { return pair(y, x) }, 4, 17)
}
`

func TestExternalUnitCallablePairProof(t *testing.T) {
	const call = "hi, lo := f(x, y)"
	const invoke = "check(pair, 17, 4)"
	const forward = "return pair(y, x)"
	for _, tc := range []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{name: "direct and reversed", want: true},
		{name: "unauthorized target", old: invoke, new: "check(unowned, 17, 4)", want: false},
		{name: "shadowed target", old: invoke, new: "{ pair := unowned; " + invoke + " }", want: false},
		{name: "receiver method", old: invoke, new: "check(word(0).pair, 17, 4)", want: false},
		{name: "mutated callback", old: call, new: call + "; f = pair", want: false},
		{name: "captured operand", old: forward, new: "return pair(outside, x)", want: false},
		{name: "escaping helper", old: invoke, new: "escape := check; escape(pair, 17, 4)", want: false},
		{name: "deferred helper", old: invoke, new: "defer " + invoke, want: false},
		{name: "named callback", old: "func(uint, uint) (hi, lo uint)", new: "pairFunction", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := strings.Replace(unitCallablePairTestSource, tc.old, tc.new, 1)
			if tc.name == "captured operand" {
				source = strings.Replace(source, invoke, "outside := uint(5); "+invoke, 1)
			}
			source += `
type pairFunction func(uint, uint) (uint, uint)
func unowned(x, y uint) (uint, uint) { return y, x }
type word uint
func (word) pair(x, y uint) (uint, uint) { return y, x }
`
			fs := token.NewFileSet()
			file, info, pkg := checkedUnitCallableTest(t, fs, "pilot_test.go", source)
			root := file.Decls[2].(*ast.FuncDecl)
			plan := &externalUnitCallablePlan{
				formals: map[*types.Var]*ast.FuncLit{}, calls: map[*ast.CallExpr]*types.Var{},
				arguments: map[*ast.CallExpr]externalUnitCallableArgument{},
			}
			target := pkg.Scope().Lookup("pair").(*types.Func)
			plan.addRoot(info, root, map[*types.Func]bool{target: true}, indexExternalUnitCallableUses(info),
				func(*ast.FuncDecl, *ast.FuncLit, map[*ast.CallExpr]externalUnitCallableArgument) bool { return true })
			if !tc.want {
				if len(plan.formals)+len(plan.calls)+len(plan.arguments) != 0 {
					t.Fatal("unsupported helper gained callable authority")
				}
				return
			}
			if len(plan.formals) != 1 || len(plan.calls) != 1 || len(plan.arguments) != 2 {
				t.Fatalf("plan sizes = %d/%d/%d, want 1/1/2", len(plan.formals), len(plan.calls), len(plan.arguments))
			}
			for call, arg := range plan.arguments {
				if arg.target != target || arg.ordinal != 0 {
					t.Fatalf("incorrect arguments in plan: %+v", arg)
				}
				if _, wrapper := call.Args[0].(*ast.FuncLit); wrapper {
					if len(arg.inputs) != 2 || arg.inputs[0] != 1 || arg.inputs[1] != 0 {
						t.Fatalf("forwarded arguments = %v, want [1 0]", arg.inputs)
					}
				} else if len(arg.inputs) != 0 {
					t.Fatalf("direct target unexpectedly permutes inputs: %v", arg.inputs)
				}
			}
		})
	}
}

func TestExternalUnitCallablePairSignatureBoundaries(t *testing.T) {
	const source = `package pilot
type Word uint
func One(x uint) (uint, uint) { return x, x }
func Four(w, x, y, z uint) (uint, uint) { return w, z }
func Variadic(x uint, y ...uint) (uint, uint) { return x, x }
func Named(x, y Word) (Word, Word) { return x, y }
func MixedInput(x uint, y uint64) (uint, uint) { return x, x }
func MixedResult(x, y uint) (uint, uint64) { return x, uint64(y) }
func SingleResult(x, y uint) uint { return x }
`
	_, _, pkg := checkedUnitCallableTest(t, token.NewFileSet(), "pilot.go", source)
	for _, name := range pkg.Scope().Names() {
		if sig := externalUnitCallableSignature(pkg.Scope().Lookup(name).Type()); sig != nil {
			t.Errorf("unsupported signature %s admitted: %s", name, sig)
		}
	}
}

func TestExternalUnitCallableLocalAliases(t *testing.T) {
	const declarations = `type (
		Word = uint
		Callback = func(Word, Word, Word) (Word, Word)
		Record struct { N uint }
	)
	_ = Record{N: 1}
	`
	source := strings.Replace(unitCallableTestSource, "verify :=", declarations+"verify :=", 1)
	source = strings.Replace(source, "f func(uint, uint, uint) (z, cout uint)", "f Callback", 1)
	source = strings.Replace(source, "verify(static, 1, 2, 0)", `verify(static, 1, 2, 0)
	{
		type Callback = func(uint, uint, uint) (uint, uint)
	}`, 1)
	dir := t.TempDir()
	path := filepath.Join(dir, "pilot_test.go")
	fs := token.NewFileSet()
	p := checkedExternalUnitProofPackage(t, fs, map[string]string{path: source})
	owner := &Package{Type: types.NewPackage("pilot", "pilot")}
	p.externalOwner = owner
	c := &Compiler{
		root: dir, fs: fs, heapProfileName: heapMode, stockArithmetic: &stockArithmeticPlan{pkg: owner},
		externalUnitCandidates: map[string][]byte{path: []byte(source)},
	}
	c.planExternalUnitProofs(p, c.externalUnitSizeofUses(p))
	if p.externalUnitCallables == nil || len(p.externalUnitCallables.formals) != 1 {
		t.Fatal("expected the checked callable to admit its local aliases")
	}
	file := p.Files[0]
	root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
	group := root.Body.List[0].(*ast.DeclStmt).Decl.(*ast.GenDecl)
	e := Emitter{c: c, p: p, test: true}
	for _, spec := range group.Specs[:2] {
		decl := spec.(*ast.TypeSpec)
		if e.unitCallableAlias(p.Info.Defs[decl.Name].Type()) == nil {
			t.Fatalf("missing proof for %s", decl.Name)
		}
	}
	if code := e.localTestRecords(group); !strings.Contains(code, "struct _g_test_record_") ||
		!strings.Contains(code, name("N")+": ") || strings.Contains(code, "type ") {
		t.Fatalf("expected record emission alone, got %q", code)
	}
	block := root.Body.List[len(root.Body.List)-1].(*ast.BlockStmt)
	shadow := block.List[0].(*ast.DeclStmt).Decl.(*ast.GenDecl)
	decl := shadow.Specs[0].(*ast.TypeSpec)
	at := fs.Position(decl.Pos())
	want := Reject{"unsupported", "pilot_test.go", at.Line, at.Column, "local test types require a method-free flat scalar struct"}
	defer func() {
		if got := recover(); got != want {
			t.Fatalf("same-spelling alias without proof: got %#v, want %#v", got, want)
		}
	}()
	e.localTestRecords(shadow)
}

func TestExternalUnitCallablePublicationSource(t *testing.T) {
	root := t.TempDir()
	testPath := filepath.Join(root, "pilot_test.go")
	prodPath := filepath.Join(root, "pilot.go")
	const prodSource = "package pilot\nfunc Other(x, y, c uint) (uint, uint) { return x + y + c, 0 }\n"
	const testSource = unitCallableTestSource + unitCallablePairTestBody
	for path, src := range map[string]string{testPath: testSource, prodPath: prodSource} {
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fs := token.NewFileSet()
	prodFile, prodInfo, prodType := checkedUnitCallableTest(t, fs, prodPath, prodSource)
	testFile, testInfo, testType := checkedUnitCallableTest(t, fs, testPath, testSource)
	prod := &Package{Type: prodType, Info: prodInfo, Files: []*ast.File{prodFile}}
	tests := &Package{Type: testType, Info: testInfo, Files: []*ast.File{testFile}, externalOwner: prod}
	c := &Compiler{
		root: root, fs: fs,
		stockArithmetic: &stockArithmeticPlan{pkg: prod, packageSource: map[string][]byte{prodPath: []byte(prodSource)}},
		heapProfileName: heapMode, externalUnitCandidates: map[string][]byte{testPath: []byte(testSource)},
	}
	unused := filepath.Join(root, "unused_test.go")
	c.externalUnitCandidates[unused] = []byte("package pilot_test")
	c.planExternalUnitProofs(tests, c.externalUnitSizeofUses(tests))
	if tests.externalUnitCallables == nil || len(tests.externalUnitCallables.formals) != 2 {
		t.Fatal("both checked arities must attach to the publication plan")
	}
	if _, retained := c.externalUnitInputs[unused]; retained {
		t.Fatal("unrelated external test retained for callable publication")
	}
	for _, path := range []string{prodPath, testPath} {
		original, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		stale := strings.Replace(string(original), " + c, 0", " - c, 0", 1)
		if stale == string(original) {
			t.Fatalf("no mutation in %s", path)
		}
		if err := os.WriteFile(path, []byte(stale), 0o600); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(root, "generated")
		if err := c.publish(out, "none"); err == nil || !strings.Contains(err.Error(), filepath.Base(path)) {
			t.Fatalf("stale checked callable source %s was not diagnosed: %v", path, err)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("output from stale source %s: %v", path, err)
		}
		if err := os.WriteFile(path, original, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestExternalUnitCallableDeclarationPublication(t *testing.T) {
	for _, tc := range []struct {
		name, path, phase string
	}{
		{"target before staging", "target_alias_test.go", "before-stage"},
		{"target before rename", "target_alias_test.go", "before-rename"},
		{"helper before staging", "helper_alias_test.go", "before-stage"},
		{"helper before rename", "helper_alias_test.go", "before-rename"},
		{"wrapper before rename", "wrapper_alias_test.go", "before-rename"},
		{"transitive before rename", "word_test.go", "before-rename"},
		{"target body before staging", "addition_test.go", "before-stage"},
		{"target body before rename", "addition_test.go", "before-rename"},
		{"transitive body before rename", "delta_test.go", "before-rename"},
		{"typed initializer before rename", "initial_test.go", "before-rename"},
		{"helper body before rename", "want_test.go", "before-rename"},
		{"argument before rename", "arg_test.go", "before-rename"},
		{"local initializer before staging", "seed_test.go", "before-stage"},
		{"local initializer before rename", "seed_test.go", "before-rename"},
		{"local update before rename", "update_test.go", "before-rename"},
		{"table initializer before stage", "table_seed_test.go", "before-stage"},
		{"table initializer before rename", "table_seed_test.go", "before-rename"},
		{"uncaptured table initializer", "table_seed_test.go", "required-uncaptured"},
		{"uncaptured transitive table initializer", "base_test.go", "required-uncaptured"},
		{"uncaptured local initializer", "seed_test.go", "required-uncaptured"},
		{"uncaptured local update", "update_test.go", "required-uncaptured"},
		{"uncaptured body", "addition_test.go", "required-uncaptured"},
		{"uncaptured transitive body", "delta_test.go", "required-uncaptured"},
		{"uncaptured initializer", "initial_test.go", "required-uncaptured"},
		{"uncaptured helper", "want_test.go", "required-uncaptured"},
		{"uncaptured argument", "arg_test.go", "required-uncaptured"},
		{"unchanged with uncaptured unrelated", "word_test.go", "unchanged"},
		{"uncaptured helper alias", "helper_alias_test.go", "required-uncaptured"},
		{"uncaptured target alias", "target_alias_test.go", "required-uncaptured"},
		{"uncaptured wrapper alias", "wrapper_alias_test.go", "required-uncaptured"},
		{"uncaptured transitive alias", "word_test.go", "required-uncaptured"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			sources, captured := map[string]string{}, map[string][]byte{}
			for name, source := range map[string]string{
				"pilot_test.go": `package pilot_test
import "testing"
func TestPilot(t *testing.T) {
	verify := func(f func(HelperWord, HelperWord, uint64) (HelperWord, uint64), x, y, c uint64) {
		got, high := f(x, y, c)
		if got != wanted() || high != 0 { t.Errorf("got %d %d", got, high) }
	}
	x := seed()
	y := x
	y = update(y)
	verify(func(x uint64, y WrapperWord, c uint64) (uint64, WrapperWord) { return static(x, y, c) }, y, table[0].word, argument())
}
`,
				"table_test.go": `package pilot_test
type row = struct { word uint64 }
var table [2]row
func init() {
	table[0] = row{tableSeed}
	for i := 1; i < len(table); i++ {
		table[i].word = uint64(i)
	}
}
`,
				"table_seed_test.go":    "package pilot_test\nconst tableSeed uint64 = base\n",
				"base_test.go":          "package pilot_test\nconst base = 2\n",
				"target_test.go":        "package pilot_test\nfunc static(x, y, c uint64) (TargetWord, uint64) { return x + y + c + addition(), 0 }\n",
				"addition_test.go":      "package pilot_test\nfunc addition() uint64 { return delta() }\n",
				"delta_test.go":         "package pilot_test\nfunc delta() uint64 { return offset }\nconst offset uint64 = initial\n",
				"initial_test.go":       "package pilot_test\nconst initial uint64 = 0\n",
				"want_test.go":          "package pilot_test\nfunc wanted() uint64 { return 3 }\n",
				"arg_test.go":           "package pilot_test\nfunc argument() uint64 { return 0 }\n",
				"seed_test.go":          "package pilot_test\nfunc seed() uint64 { return 1 }\n",
				"update_test.go":        "package pilot_test\nfunc update(x uint64) uint64 { return x }\n",
				"helper_alias_test.go":  "package pilot_test\ntype HelperWord = Word\n",
				"target_alias_test.go":  "package pilot_test\ntype TargetWord = Word\n",
				"wrapper_alias_test.go": "package pilot_test\ntype WrapperWord = Word\n",
				"word_test.go":          "package pilot_test\ntype Word = uint64\n",
				"spare_test.go":         "package pilot_test\nfunc spare() uint64 { return 0 }\n",
			} {
				path := filepath.Join(root, name)
				sources[path] = source
				if (tc.phase == "required-uncaptured" && name == tc.path) || (tc.phase == "unchanged" && name == "spare_test.go") {
					continue
				}
				captured[path] = []byte(source)
			}
			fs := token.NewFileSet()
			p := checkedExternalUnitProofPackage(t, fs, sources)
			owner := &Package{Type: types.NewPackage("pilot", "pilot")}
			p.externalOwner = owner
			c := &Compiler{root: root, fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}, heapProfileName: heapMode, externalUnitCandidates: captured}
			c.checkExternalTests(p, false, false)
			if len(p.externalTables) != 1 {
				t.Fatal("missing fixed table initializer")
			}
			c.planExternalUnitProofs(p, c.externalUnitSizeofUses(p))
			if tc.phase == "required-uncaptured" {
				if p.externalUnitCallables != nil {
					t.Fatal("admitted a callable without its declaration and body sources")
				}
				return
			}
			if p.externalUnitCallables == nil || c.externalUnitInputs[filepath.Join(root, "spare_test.go")] != nil {
				t.Fatal("expected callable proof independent of the unreferenced file")
			}
			for _, name := range []string{"table_test.go", "table_seed_test.go", "base_test.go"} {
				if c.externalUnitInputs[filepath.Join(root, name)] == nil {
					t.Fatalf("callable proof omitted %s", name)
				}
			}
			path := filepath.Join(root, tc.path)
			changed := sources[path] + "// changed after parsing\n"
			if tc.path == "table_seed_test.go" {
				changed = "package pilot_test\nconst tableSeed uint64 = 3\n"
			}
			if strings.Contains(sources[path], "type ") {
				changed = sources[path][:strings.LastIndex(sources[path], "=")] + "= uint32\n"
			}
			checkExternalUnitProofPublication(t, c, path, changed, tc.phase)
		})
	}
}
