package compiler

// Explicit first manual fresh-byte / checked-error result ABI. This
// leaf only authenticates actual checked Go type identity and defines
// its deep maintenance contract. It cannot select a declaration,
// prove original return aliases/error provenance, bind a stock
// provider, authorize execution, or infer a new result mode from a
// type. The original nil result-mode path remains the legacy ABI.
import (
	"encoding/json"
	"fmt"
	"go/types"
)

type typedIRManualResultMode string

const (
	typedIRManualOwnedFreshBytesResult typedIRManualResultMode = "owned_fresh_bytes"
	typedIRManualCheckedErrorResult    typedIRManualResultMode = "checked_error"
)

func typedIRManualFreshBytesErrorModes(results []typedIRManualResultMode) bool {
	return len(results) == 2 &&
		results[0] == typedIRManualOwnedFreshBytesResult &&
		results[1] == typedIRManualCheckedErrorResult
}

// Deliberately require the universe error type, not an interface that
// happens to have a method called Error, and not arbitrary named types
// with similar underlying layouts. Canonical aliases preserve the
// actual Go type identity. Authenticate the actual error method shape
// used by the generated bridge's separately checked method key.
func typedIRManualCanonicalCheckedError(t types.Type) bool {
	obj, ok := types.Universe.Lookup("error").(*types.TypeName)
	if !ok || obj == nil || obj.Pkg() != nil || obj.Parent() != types.Universe ||
		t == nil || !types.Identical(t, obj.Type()) {
		return false
	}
	named, ok := types.Unalias(obj.Type()).(*types.Named)
	if !ok || named.Obj() != obj || named.Origin() != named ||
		typedIRParamLen(named.TypeParams()) != 0 {
		return false
	}
	iface, ok := named.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	iface.Complete()
	if !iface.IsMethodSet() || iface.NumEmbeddeds() != 0 || iface.NumMethods() != 1 {
		return false
	}
	method := iface.Method(0)
	if method == nil || method.Name() != "Error" {
		return false
	}
	sig, ok := method.Type().(*types.Signature)
	return ok && !sig.Variadic() && typedIRParamLen(sig.TypeParams()) == 0 &&
		typedIRParamLen(sig.RecvTypeParams()) == 0 &&
		sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}

// A nil result array is the existing, unchanged ordinary manual
// signature. A present but empty array is not an implicit fallback.
// The first new profile has precisely one anonymous []byte result and
// one anonymous canonical error result, in this order. All prior
// argument modes and concrete receiverless restrictions are retained.
func typedIRManualSignatureWithResultModes(sig *types.Signature, args []typedIRManualArgMode, results []typedIRManualResultMode) error {
	if results == nil {
		return typedIRManualSignature(sig, args)
	}
	if !typedIRManualFreshBytesErrorModes(results) || args == nil ||
		sig == nil || sig.Recv() != nil || sig.Variadic() ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 ||
		sig.Params().Len() != len(args) || sig.Results().Len() != 2 {
		return fmt.Errorf("manual result ABI needs explicit ordered fresh bytes and checked error in an ordinary concrete function")
	}
	for j, mode := range args {
		t := sig.Params().At(j).Type()
		switch mode {
		case typedIRManualValueArg:
			if !typedIRManualValueType(t, map[types.Type]bool{}) {
				return fmt.Errorf("unproved manual value argument %d", j)
			}
		case typedIRManualVisibleBytesArg:
			if !typedIRManualVisibleBytes(t) {
				return fmt.Errorf("manual visible byte argument %d is not checked []byte", j)
			}
		default:
			return fmt.Errorf("unsupported manual adapter argument mode %d", j)
		}
	}
	bytes, failure := sig.Results().At(0), sig.Results().At(1)
	if bytes.Name() != "" || failure.Name() != "" ||
		!types.Identical(bytes.Type(), types.NewSlice(types.Typ[types.Uint8])) ||
		!typedIRManualCanonicalCheckedError(failure.Type()) {
		return fmt.Errorf("unproved manual fresh []byte and canonical error result identity")
	}
	return nil
}

// The stable Go declaration ID remains independent of the ABI hash.
// The hash records explicit ordered argument and result modes, deep
// original checked argument types, the actual canonical Go result
// identities, and the exact new descriptor protocol. The first
// checked-error contract has no manual singleton role or foreign
// error family; a later explicit role set requires a new checked
// contract, not a silent enlargement of this one.
func typedIRManualMaintenanceSignatureSHAWithResults(sig *types.Signature, args []typedIRManualArgMode, results []typedIRManualResultMode) (string, error) {
	if results == nil {
		return typedIRManualMaintenanceSignatureSHA(sig, args)
	}
	if err := typedIRManualSignatureWithResultModes(sig, args, results); err != nil {
		return "", err
	}
	argShapes := make([]any, 0, len(args))
	for j, mode := range args {
		shape, err := typedIRManualMaintenanceType(sig.Params().At(j).Type(),
			mode == typedIRManualVisibleBytesArg, map[types.Type]bool{})
		if err != nil {
			return "", err
		}
		argShapes = append(argShapes, []any{string(mode), shape})
	}
	// These canonical type shapes are justified by the checked exact
	// identities above. No strings in a manifest substitute for them.
	byteShape := []any{"slice", []any{"basic", "uint8"}}
	errorMethod := []any{"Error", []any{"signature", []any{}, []any{[]any{"basic", "string"}}}}
	errorShape := []any{"universe-defined", "error", []any{"interface", []any{errorMethod}}}
	resultShapes := []any{
		[]any{string(results[0]), byteShape, "nil-or-independent-initialized-backing/v1"},
		[]any{string(results[1]), errorShape, "nil-or-fresh-canonical-errors-new/v1", []any{}},
	}
	raw, err := json.Marshal([]any{
		"go2rust.manual-function-contract/v2", argShapes, resultShapes,
		"whole-hand-result-explicit-contract-fault/v1",
	})
	if err != nil {
		return "", err
	}
	return typedIRManualDigest(raw), nil
}
