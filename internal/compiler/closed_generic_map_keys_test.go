package compiler

import (
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestClosedGenericMapKeysProofBoundaries(t *testing.T) {
	// All source below is ordinary valid Go. This test checks typed
	// planning and binding only; it never emits or executes the program.
	const source = `package admission
import (
	"cmp"
	ordered "slices"
)

type definedMap map[string]int
type definedStringMap map[string]string
type definedIntMap map[int]int
type namedKey string

func RankCollected[M ~map[K]V, K cmp.Ordered, V any](table M) []K {
	keys := TakeVisibleKeys(table)
	ordered.Sort(keys)
	return keys
}

func TakeVisibleKeys[M ~map[K]V, K cmp.Ordered, V any](table M) []K {
	keys := make([]K, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	return keys
}

func examine(exact map[string]int, otherKey map[int]int, otherValue map[string]uint64, named definedMap,
	stringPair map[string]string, namedStrings definedStringMap, namedInts definedIntMap,
	namedKeys map[namedKey]string, wrongPair map[int]string) {
	_ = TakeVisibleKeys(exact)
	_ = RankCollected(exact)
	_ = TakeVisibleKeys(otherKey)
	_ = TakeVisibleKeys(otherValue)
	_ = TakeVisibleKeys[map[string]int, string, int](named)
	_ = RankCollected(stringPair)
	_ = RankCollected(otherKey)
	_ = RankCollected[map[string]string, string, string](nil)
	_ = RankCollected[map[int]int, int, int](nil)
	_ = TakeVisibleKeys(stringPair)
	_ = RankCollected[map[string]string, string, string](namedStrings)
	_ = RankCollected[map[int]int, int, int](namedInts)
	_ = RankCollected(namedKeys)
	_ = RankCollected(wrongPair)
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "map-keys-admission.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:      map[*ast.Ident]types.Object{},
		Uses:      map[*ast.Ident]types.Object{},
		Types:     map[ast.Expr]types.TypeAndValue{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := cfg.Check("example.invalid/key-collection-admission", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
		Type: pkg, Files: []*ast.File{file}, Info: info}
	roots := map[string]*ast.FuncDecl{}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			roots[fn.Name.Name] = fn
		}
	}
	rank, collect := roots["RankCollected"], roots["TakeVisibleKeys"]
	rankFn := info.Defs[rank.Name].(*types.Func).Origin()
	collectFn := info.Defs[collect.Name].(*types.Func).Origin()
	makeSlice := collect.Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	rangeKeys := collect.Body.List[1].(*ast.RangeStmt)
	appendStmt := rangeKeys.Body.List[0].(*ast.AssignStmt)
	appendKey := appendStmt.Rhs[0].(*ast.CallExpr)
	newCompiler := func() *Compiler {
		c := &Compiler{fs: fset, pkgs: map[string]*Package{pkg.Path(): p},
			genericContext: types.NewContext(), genericCalls: map[*ast.CallExpr]*genericSpec{}}
		c.collectClosedGenericMapKeys()
		return c
	}
	c := newCompiler()
	if plan := c.closedGenericMapKeys[collectFn]; plan == nil || plan.appendKey != appendKey {
		t.Fatal("renamed collector did not admit the exact reserved append")
	}
	if plan := c.closedGenericMapKeys[rankFn]; plan == nil || plan.child != collectFn || plan.sort == nil {
		t.Fatal("renamed wrapper did not prove the collector and the stock sort")
	}

	// Change only the already checked binder facts or the scratch AST.
	// A failed plan must not leave the wrapper or a raw append admitted.
	length, capacity := makeSlice.Args[1], makeSlice.Args[2]
	lenArg := capacity.(*ast.CallExpr).Args[0].(*ast.Ident)
	initialLength, initialMap, initialBody := info.Types[length], info.Uses[lenArg], rangeKeys.Body.List
	for _, tc := range []struct {
		name string
		edit func() func()
	}{
		{"insufficient_reservation", func() func() {
			makeSlice.Args[2] = length
			return func() { makeSlice.Args[2] = capacity }
		}},
		{"nonzero_initial_length", func() func() {
			changed := initialLength
			changed.Value = constant.MakeInt64(1)
			info.Types[length] = changed
			return func() { info.Types[length] = initialLength }
		}},
		{"different_map_same_type", func() func() {
			info.Uses[lenArg] = types.NewVar(lenArg.Pos(), pkg, "otherTable", initialMap.Type())
			return func() { info.Uses[lenArg] = initialMap }
		}},
		{"multiple_appends", func() func() {
			rangeKeys.Body.List = []ast.Stmt{appendStmt, appendStmt}
			return func() { rangeKeys.Body.List = initialBody }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			undo := tc.edit()
			defer undo()
			c := newCompiler()
			if len(c.closedGenericMapKeys) != 0 {
				t.Fatal("unproved reserve left an admitted collector or wrapper")
			}
		})
	}

	// Each concrete use has a real Go instantiation from the checked
	// example. The assertions exercise the binder, not the translator.
	calls := roots["examine"].Body.List
	for index, tc := range []struct {
		name string
		want string
	}{
		{"exact_collector", "map[string]int"},
		{"exact_wrapper", "map[string]int"},
		{"direct_unsorted_int_collector_still_refuses", ""},
		{"wrong_value_type", ""},
		{"defined_map_even_with_explicit_plain_parameters", ""},
		{"ordered_string_pair", "map[string]string"},
		{"ordered_int_pair", "map[int]int"},
		{"typed_nil_string_pair", "map[string]string"},
		{"typed_nil_int_pair", "map[int]int"},
		{"direct_unsorted_string_pair_refuses", ""},
		{"defined_string_map_even_with_explicit_plain_parameters", ""},
		{"defined_int_map_even_with_explicit_plain_parameters", ""},
		{"defined_key", ""},
		{"wrong_ordered_pair", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newCompiler()
			all := map[*types.Func]*genericDecl{
				collectFn: c.initGenericDecl(p, collect),
				rankFn:    c.initGenericDecl(p, rank),
			}
			call := calls[index].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			id := genericCallee(call.Fun)
			fn := info.Uses[id].(*types.Func).Origin()
			ins, checked := info.Instances[id]
			if !checked {
				t.Fatal("fixture missing a valid Go instantiation")
			}
			rejected := func() (out any) {
				defer func() { out = recover() }()
				c.bindClosedGenericMapKeys(p, call, all[fn], all, ins, true)
				return nil
			}()
			if tc.want == "" {
				diagnostic, ok := rejected.(Reject)
				if !ok || diagnostic.Code != "unsupported" || !strings.HasPrefix(diagnostic.Detail, closedGenericMapKeysFeature) {
					t.Fatalf("wrong concrete type did not reach the precise admission guard: %#v", rejected)
				}
				if c.closedGenericMapKeysOrder || len(c.genericCalls) != 0 ||
					len(all[collectFn].specs) != 0 || len(all[rankFn].specs) != 0 {
					t.Fatal("unsupported map type left an active specialization")
				}
				return
			}
			spec := c.genericCalls[call]
			if rejected != nil || spec == nil || len(spec.TypeArgs) != 3 || spec.TypeArgs[0] != tc.want ||
				!spec.TestOnly || !c.closedGenericMapKeysOrder || !types.Identical(spec.signature, ins.Type) {
				t.Fatalf("exact typed call did not bind: %#v", rejected)
			}
			if fn == rankFn && (spec.mapKeysChild == nil || len(all[collectFn].specs) != 1 ||
				sortedSpecs(all[collectFn])[0] != spec.mapKeysChild ||
				!types.Identical(spec.signature, spec.mapKeysChild.signature) ||
				spec.mapKeysChild.TypeArgs[0] != tc.want) {
				t.Fatal("exact wrapper did not bind its collected specialization")
			}
		})
	}
}
