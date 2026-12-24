package compiler

import (
	"go/types"
	"testing"
)

// Real Go checker metadata only. This is independent of the
// ordinary mixed Rust method qualification and does not execute it.
func TestTypedIRManualValueMethodStableContract(t *testing.T) {
	const pkgPath = "example.invalid/manualmethodcontract"
	const source = `package sample
func Fold(x uint32) uint32 { return x }
func (g Gauge) Shift(value uint32) uint32 { return value }
func (g Other) Shift(value uint32) uint32 { return value }
func (g *Gauge) Pointer(value uint32) uint32 { return value }
`
	const firstTypes = `package sample
type Gauge struct { N uint32 }
type Other struct { N uint32 }
`
	const changedTypes = `package sample
type Gauge struct { N uint64 }
type Other struct { N uint32 }
`
	modes := []typedIRManualArgMode{typedIRManualValueArg}
	first, _ := typedIRMaintenanceTestProgram(t, pkgPath, "method.go", source, firstTypes)
	changed, _ := typedIRMaintenanceTestProgram(t, pkgPath, "method.go", source, changedTypes)
	contract := func(p *IRProgram, receiver string) typedIRManualContractRow {
		t.Helper()
		origin, err := typedIRManualValueMethodOrigin(p, pkgPath, receiver, "Shift")
		if err != nil {
			t.Fatal(err)
		}
		row, err := typedIRManualMaintenanceContractForOrigin(p, origin, modes)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	a, o, updated := contract(first, "Gauge"), contract(first, "Other"), contract(changed, "Gauge")
	if a.ID != "go.method/v1:"+pkgPath+"#Gauge.Shift" ||
		o.ID != "go.method/v1:"+pkgPath+"#Other.Shift" ||
		a.ReceiverType != "Gauge" || a.ReceiverMode != typedIRManualValueReceiverMode ||
		a.SignatureSHA256 == "" || a.SignatureSHA256 == o.SignatureSHA256 ||
		a.ID != updated.ID || a.GoSHA256 != updated.GoSHA256 ||
		a.BodySHA256 != updated.BodySHA256 || a.DeclarationSHA256 != updated.DeclarationSHA256 ||
		a.SignatureSHA256 == updated.SignatureSHA256 {
		t.Fatalf("different actual receiver declaration/layout contract: %+v / %+v / %+v", a, o, updated)
	}
	receiver := first.Packages[1].Source.Type.Scope().Lookup("Gauge").Type()
	pointer := types.NewMethodSet(types.NewPointer(receiver)).Lookup(first.Packages[1].Source.Type, "Pointer")
	if pointer == nil {
		t.Fatal("missing checked actual pointer method")
	}
	origin, _ := pointer.Obj().(*types.Func)
	if _, err := typedIRManualMaintenanceContractForOrigin(first, origin, modes); err == nil {
		t.Fatal("owned value method contract admitted a pointer receiver")
	}
}
