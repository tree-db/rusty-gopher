package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// This separately authored typed control is not the unchanged ladder program
// or the official range4.go. It checks the admitted source shape and renderer.
const countedIntYieldControl = `package main

func sequence(bound int) func(func(int) bool) {
	return func(send func(int) bool) {
		for index := 0; index < bound; index++ {
			if !send(index) {
				return
			}
		}
	}
}

func main() {
	limit := 4
	for value := range sequence(limit) {
		limit = 0
		if value == 1 {
			continue
		}
		if value == 2 {
			break
		}
	}
	for range sequence(-1) {
		limit++
	}
	last := -1
	for last = range sequence(3) {
		break
	}
	println(limit, last)
}
`

func checkedCountedIntYieldControl(t *testing.T, source string) (*Compiler, *Package) {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "counted-yield.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	cfg := types.Config{}
	pkg, err := cfg.Check("example.invalid/counted-yield-check", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	return c, p
}

func TestCountedIntYieldClosedPlan(t *testing.T) {
	c, p := checkedCountedIntYieldControl(t, countedIntYieldControl)
	c.collectCountedIntYields()
	plan := c.countedIntYields
	if plan == nil || len(plan.decls) != 1 || len(plan.ranges) != 3 || !c.scopedIntYieldGraph() || c.scopedIntYield.active() {
		t.Fatal("expected one producer and its three closed direct range sites")
	}
	e := Emitter{c: c, p: p}
	seen := map[string]int{}
	for rangeSite, bound := range plan.ranges {
		left := "0i64..("
		if n, ok := intYieldConstant(p, bound); ok {
			switch n {
			case -1:
				if rangeSite.Key != nil {
					t.Fatal("negative-bound no-binding control acquired a key")
				}
				seen["negative"]++
			case 3:
				if rangeSite.Tok != token.ASSIGN {
					t.Fatal("assignment range control lost its local binding")
				}
				seen["assignment"]++
			default:
				t.Fatalf("unexpected bound %d", n)
			}
			if got, want := e.scopedIntYieldRange(rangeSite), left+e.eval(bound, types.Typ[types.Int])+")"; got != want {
				t.Fatalf("unexpected constant range: %q, want %q", got, want)
			}
			continue
		}
		id, ok := bound.(*ast.Ident)
		if !ok || id.Name != "limit" || p.Info.Uses[id] == nil || rangeSite.Tok != token.DEFINE {
			t.Fatal("plan did not retain the checked local input expression")
		}
		if got, want := e.scopedIntYieldRange(rangeSite), left+e.object(p.Info.Uses[id], id.Name)+")"; got != want {
			t.Fatalf("expected one local read before entering the range: %q, want %q", got, want)
		}
		seen["copy"]++
	}
	for _, required := range []string{"negative", "assignment", "copy"} {
		if seen[required] != 1 {
			t.Fatalf("missing single typed %s site: %v", required, seen)
		}
	}
}

func TestCountedIntYieldPlanNeedsAllUses(t *testing.T) {
	// A legal Go function-value reference is typed only. No generated
	// executable is built or run for this out-of-scope use.
	c, _ := checkedCountedIntYieldControl(t, countedIntYieldControl+"\nvar _ = sequence\n")
	c.collectCountedIntYields()
	if c.countedIntYields != nil || c.scopedIntYieldGraph() {
		t.Fatal("a referenced function value must keep the entire producer outside the closed plan")
	}
}

func TestCountedIntYieldOrderSeedReachesOnlyCheckedCallers(t *testing.T) {
	c, p := checkedCountedIntYieldControl(t, countedIntYieldControl+`
func direct() int { main(); return 1 }
func recursive(n int) int {
	if n > 0 { return hop(n-1) }
	return direct()
}
func hop(n int) int { return recursive(n) }
func detached() int { return 2 }
func opaque(f func() int) int { return f() }
`)
	c.collectCountedIntYields()
	if c.countedIntYields == nil {
		t.Fatal("missing counted-yield plan")
	}
	for name, want := range map[string]bool{
		"main": true, "direct": true, "recursive": true, "hop": true, "detached": false, "opaque": true,
	} {
		fn, ok := p.Type.Scope().Lookup(name).(*types.Func)
		got, known := c.countedIntYields.callees[fn]
		if !ok || !known || got != want {
			t.Errorf("%s: reachable=%v known=%v; want %v", name, got, known, want)
		}
	}
}
