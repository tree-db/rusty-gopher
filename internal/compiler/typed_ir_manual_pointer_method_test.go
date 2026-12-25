package compiler

import (
	"testing"
)

// Actual Go checker source/ABI metadata. No application or Rust
// workload is executed by this unit.
func TestTypedIRManualPointerMethodStableContract(t *testing.T) {
	const pkgPath = "example.invalid/manualpointercontract"
	const source = `package sample
func (g *Gauge) Step(value uint32) uint32 {
	if g == nil { return value }
	g.N += value
	(*g).Items[0] = g.N
	return g.Items[0]
}
func (g Gauge) Read(value uint32) uint32 { return value }
func (g *Gauge) Address(value uint32) uint32 { return read(&g.N) }
func read(n *uint32) uint32 { return *n }
`
	const shape = `package sample
type Gauge struct { N uint32; Items [2]uint32 }
`
	const revised = `package sample
type Gauge struct { N uint32; Items [3]uint32 }
`
	modes := []typedIRManualArgMode{typedIRManualValueArg}
	first := typedIRMaintenanceCheckedTestProgramVersion(t, pkgPath, "method.go", source, shape, "go1.26")
	changed := typedIRMaintenanceCheckedTestProgramVersion(t, pkgPath, "method.go", source, revised, "go1.26")
	contract := func(p *IRProgram) typedIRManualContractRow {
		t.Helper()
		origin, err := typedIRManualPointerMethodOrigin(p, pkgPath, "Gauge", "Step")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := typedIRManualMaintenanceContractForOrigin(p, origin, modes); err == nil {
			t.Fatal("ordinary or value method path acquired pointer authority")
		}
		row, err := typedIRManualPointerMethodMaintenanceContractForOrigin(p, origin, modes)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	a, b := contract(first), contract(changed)
	if a.ID != "go.method/v1:"+pkgPath+"#Gauge.Step" ||
		a.ReceiverMode != typedIRManualPointerReceiverMode || a.ReceiverType != "Gauge" ||
		a.ID != b.ID || a.GoSHA256 != b.GoSHA256 || a.BodySHA256 != b.BodySHA256 ||
		a.DeclarationSHA256 != b.DeclarationSHA256 || a.SignatureSHA256 == "" ||
		a.SignatureSHA256 == b.SignatureSHA256 {
		t.Fatalf("different actual pointer method contract: %+v / %+v", a, b)
	}
	if _, err := typedIRManualPointerMethodOrigin(first, pkgPath, "Gauge", "Read"); err == nil {
		t.Fatal("pointer method lookup accepted a value method in the pointer method set")
	}
	address, err := typedIRManualPointerMethodOrigin(first, pkgPath, "Gauge", "Address")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := typedIRManualPointerMethodMaintenanceContractForOrigin(first, address, modes); err == nil {
		t.Fatal("manual pointer method contract admitted an original receiver interior address escape")
	}
}
