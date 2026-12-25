package compiler

import (
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestTypedIRPlainStringPanicScope(t *testing.T) {
	f := &IRFunction{
		Symbol: 2,
		Values: []IRValue{{}, {ID: 1, Type: 1}},
		Blocks: []IRBlock{{}, {ID: 1}},
	}
	i := IRInstr{Op: IRCall, Symbol: 1, Inputs: []IRValueID{1}}
	s := IRSymbol{ID: 1, Kind: IRSymbolBuiltin, Name: "panic", Object: types.Universe.Lookup("panic")}
	owner := types.NewPackage("example.com/plainpanic", "main")
	p := &IRProgram{
		Entry: 2,
		Packages: []IRPackage{{}, {ID: 1, Path: owner.Path(), Source: &Package{Type: owner}}},
		Types: []IRType{{}, {ID: 1, Go: types.Typ[types.String], Kind: IRTypeBasic, Basic: types.String}},
		Symbols: []IRSymbol{{}, s, {ID: 2, Kind: IRSymbolFunc, Name: "main"}},
		Functions: []*IRFunction{f},
		funcBySymbol: map[IRSymbolID]*IRFunction{2: f},
	}
	e := irRustEmitter{p: p, fn: f}
	code, err := e.plainStringPanicCall(i, s)
	if err != nil || !strings.Contains(code, "std::process::exit(2)") ||
		!strings.Contains(code, `go_panic_byte == b'\n'`) ||
		!strings.Contains(code, `go_panic_message.push(b'\t')`) {
		t.Fatalf("unexpected checked string panic: %q: %v", code, err)
	}
	p.Types[1].Go = types.Typ[types.UntypedString]
	if _, err = e.plainStringPanicCall(i, s); err != nil {
		t.Fatalf("default untyped string refused: %v", err)
	}
	p.Types[1].Go = types.NewNamed(types.NewTypeName(token.NoPos, nil, "Named", nil), types.Typ[types.String], nil)
	if _, err = e.plainStringPanicCall(i, s); err == nil || !strings.Contains(err.Error(), "exact ordinary string operand") {
		t.Fatalf("named string panic formatting not guarded: %v", err)
	}
	p.Types[1].Go = types.Typ[types.String]
	f.Blocks[1].Instrs = []IRInstr{{Op: IRDefer}}
	if _, err = e.plainStringPanicCall(i, s); err == nil || !strings.Contains(err.Error(), "unwind owner") {
		t.Fatalf("panic admitted despite actual defer: %v", err)
	}
	f.Blocks[1].Instrs = nil
	p.Symbols = append(p.Symbols, IRSymbol{ID: 3, Kind: IRSymbolBuiltin, Name: "recover", Object: types.Universe.Lookup("recover")})
	f.Blocks[1].Instrs = []IRInstr{{Op: IRCall, Symbol: 3}}
	if _, err = e.plainStringPanicCall(i, s); err == nil || !strings.Contains(err.Error(), "recover requires the unwind owner") {
		t.Fatalf("panic admitted despite recover: %v", err)
	}
	f.Blocks[1].Instrs = nil
	p.TestingPackage = types.NewPackage("testing", "testing")
	if _, err = e.plainStringPanicCall(i, s); err == nil {
		t.Fatal("panic admitted in testing scope")
	}
	p.TestingPackage = nil
	owner.SetImports([]*types.Package{types.NewPackage("fmt", "fmt")})
	if _, err = e.plainStringPanicCall(i, s); err == nil || !strings.Contains(err.Error(), "opaque imported package fmt") {
		t.Fatalf("panic admitted despite unowned imported package: %v", err)
	}
	owner.SetImports(nil)
	s.Object = nil
	if _, err = e.plainStringPanicCall(i, s); err == nil {
		t.Fatal("panic accepted without canonical builtin identity")
	}
}
