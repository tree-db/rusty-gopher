package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// These are ordinary, fully paired Go programs. Parse and type-check the
// source, then inspect only the closed plan: do not emit or execute a target.
func TestClosedLiteralExchangeAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, body                    string
		wantPairs, wantArgs, wantSend int
	}{
		{"direct literal", `
	out := make(chan int)
	go func(dst chan<- int, value int) {
		dst <- value + 2
	}(out, 17)
	<-out
`, 1, 2, 0},
		{"immutable callable", `
	out := make(chan int)
	seed := 4
	publish := func(first int, dst chan<- int, second int) {
		dst <- first
		dst <- first + second
		dst <- first - second
	}
	go publish(seed+1, out, 2)
	<-out
	<-out
	<-out
`, 3, 3, 1},
		{"benign scalar capture", `
	out := make(chan int)
	captured := 17
	go func(dst chan<- int) {
		dst <- captured
	}(out)
	<-out
`, 0, 0, 0},
		{"benign callable reassignment", `
	out := make(chan int)
	publish := func(dst chan<- int) {
		dst <- 1
	}
	publish = func(dst chan<- int) {
		dst <- 2
	}
	go publish(out)
	<-out
`, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "main.go", "package main\nfunc main() {"+tc.body+"}\n",
				parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{},
				Defs:  map[*ast.Ident]types.Object{},
				Uses:  map[*ast.Ident]types.Object{},
			}
			config := types.Config{}
			pkg, err := config.Check("example.invalid/literal-exchange", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatalf("expected a valid Go fixture: %v", err)
			}
			main := file.Decls[0].(*ast.FuncDecl)
			a := &boundedChannels{
				e:     Emitter{c: &Compiler{fs: fs}, p: &Package{Type: pkg, Info: info, Files: []*ast.File{file}}},
				funcs: map[*types.Func]*ast.FuncDecl{info.Defs[main.Name].(*types.Func): main},
			}
			plan, ok := a.proveClosedLiteralExchange(main)
			if tc.wantPairs == 0 {
				if ok || plan != nil {
					t.Fatal("unsupported callable identity or capture received a plan")
				}
				return
			}
			if !ok || plan == nil {
				t.Fatal("expected the closed literal plan")
			}
			if len(plan.transfers) != tc.wantPairs || len(plan.args) != tc.wantArgs || plan.senderIndex != tc.wantSend ||
				plan.args[plan.senderIndex] != "_g_lit_sender" {
				t.Fatalf("wrong transfer or argument proof: %+v", plan)
			}
			for _, transfer := range plan.transfers {
				if transfer.send == "" || transfer.print {
					t.Fatalf("expected a real send with a discard receiver: %+v", transfer)
				}
			}
		})
	}
}

func TestClosedLiteralExchangePairingCounts(t *testing.T) {
	// Test only the integer admission predicate, not source programs.
	accepted := map[[2]int]bool{{1, 1}: true, {2, 2}: true, {3, 3}: true}
	for sends := 0; sends <= 4; sends++ {
		for receives := 0; receives <= 4; receives++ {
			if got, want := checkClosedLiteralTransferCount(sends, receives), accepted[[2]int{sends, receives}]; got != want {
				t.Errorf("pairs (%d, %d): got %t, want %t", sends, receives, got, want)
			}
		}
	}
}
