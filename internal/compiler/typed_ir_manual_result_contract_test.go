package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// This unit is about actual checked type identities and stable
// maintenance signatures only. It does not declare a provider or
// execute either a generated or handwritten application.
func TestTypedIRManualFreshBytesErrorResultContract(t *testing.T) {
	const source = `package sample
type ByteAlias = []byte
type ErrorAlias = error
func Plain(n int) int { return n }
func Fresh(n int) ([]byte, error) { return nil, nil }
func Alias(n int) (ByteAlias, ErrorAlias) { return nil, nil }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "sample.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("example.org/signatures", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	signature := func(name string) *types.Signature {
		t.Helper()
		obj, ok := pkg.Scope().Lookup(name).(*types.Func)
		if !ok {
			t.Fatalf("missing checked function %s", name)
		}
		return obj.Type().(*types.Signature)
	}
	args := []typedIRManualArgMode{typedIRManualValueArg}
	modes := []typedIRManualResultMode{typedIRManualOwnedFreshBytesResult, typedIRManualCheckedErrorResult}
	old, err := typedIRManualMaintenanceSignatureSHA(signature("Plain"), args)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := typedIRManualMaintenanceSignatureSHAWithResults(signature("Plain"), args, nil)
	if err != nil || legacy != old {
		t.Fatalf("changed ordinary result contract: %q, %v", legacy, err)
	}
	fresh, err := typedIRManualMaintenanceSignatureSHAWithResults(signature("Fresh"), args, modes)
	if err != nil || fresh == old || !typedIRManualCanonicalDigest(fresh) {
		t.Fatalf("unproved explicit fresh result contract: %q, %v", fresh, err)
	}
	alias, err := typedIRManualMaintenanceSignatureSHAWithResults(signature("Alias"), args, modes)
	if err != nil || alias != fresh {
		t.Fatalf("different actual canonical alias identity: %q, %v", alias, err)
	}
	if err := typedIRManualSignatureWithResultModes(signature("Fresh"), args, []typedIRManualResultMode{}); err == nil {
		t.Fatal("a present empty result mode list was treated as a legacy ABI")
	}
}
