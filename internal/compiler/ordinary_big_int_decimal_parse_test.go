package compiler

import (
	"go/ast"
	"go/constant"
	"testing"
)

func TestOrdinaryBigIntDecimalParseKeepsTheExactProvider(t *testing.T) {
	// This is checked metadata only. No Go function or generated code is run.
	p := startupStrconvTestPackage(t, `package ordinary
import (
	stock "math/big"
	conv "strconv"
)
func number(x *stock.Int) (float64, bool) {
	v, err := conv.ParseFloat(x.String(), 64)
	return v, err == nil
}
`)
	p.ImportPath = p.Type.Path()
	c := &Compiler{
		pkgs: map[string]*Package{p.ImportPath: p},
		stockBigInt: true, standardLiteralStrconv: true,
		heapProfileName: heapMode, heapGoRoot: t.TempDir(), heapClasses: "checked-test-metadata",
	}
	q := c.prepareOrdinaryBigIntDecimalParse(p, nil)
	if q == nil || len(q.calls) != 1 || len(c.ordinaryBigIntDecimalParse) != 0 {
		t.Fatalf("expected one prepared site without activation: %#v", q)
	}
	var call *ast.CallExpr
	var site ordinaryBigIntDecimalParseSite
	for call, site = range q.calls {
	}
	scoped := q.sites()
	if !scoped[call] || len(scoped) != 1 {
		t.Fatal("lost actual outer ParseFloat call")
	}
	delete(scoped, call)
	if !q.sites()[call] {
		t.Fatal("caller could change prepared metadata")
	}
	program := &preparedNativeBigIntProgram{goRoot: c.heapGoRoot, program: &nativeBigIntProgram{
		calls: map[*ast.CallExpr]nativeBigIntCallProof{
			site.source: {pkg: p, provider: site.provider, target: site.method},
		},
	}}
	if !q.matchesNative(c, program) {
		t.Fatal("same checked call and canonical Int.String was not retained")
	}
	program.program.calls[site.source] = nativeBigIntCallProof{pkg: p, provider: site.provider}
	if q.matchesNative(c, program) {
		t.Fatal("missing exact method proof without losing package identity must still refuse")
	}
	bits := p.Info.Types[call.Args[1]]
	bits.Value = constant.MakeInt64(32)
	p.Info.Types[call.Args[1]] = bits
	if c.prepareOrdinaryBigIntDecimalParse(p, nil) != nil {
		t.Fatal("binary32 parsing facts must not activate the binary64 reader")
	}
}
