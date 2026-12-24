package compiler

import (
	"fmt"
	"go/types"
)

// The future typed test loader seals the actual stock package object and its
// canonical T declaration from the same go/types graph. A name or import path
// alone is not authority for this opaque runtime representation.
func testingNamedOwner(p *IRProgram) *types.Named {
	if p == nil || p.TestingPackage == nil || p.TestingType == nil ||
		p.TestingPackage.Path() != "testing" {
		return nil
	}
	o := p.TestingType.Obj()
	if o == nil || o.Pkg() != p.TestingPackage || o.IsAlias() ||
		p.TestingPackage.Scope().Lookup("T") != o || p.TestingType.TypeParams().Len() != 0 {
		return nil
	}
	return p.TestingType
}

// The common test loader may provide exactly the stock testing import for
// an actually selected original test graph. This is not blanket external
// initialization elision: other stdlib imports and unsupported testing
// operations retain their own typed provider checks.
func (p *IRProgram) testingOwnsStandardImport(importer, imported *types.Package) bool {
	if testingNamedOwner(p) == nil || len(p.TestRoots) == 0 || importer == nil ||
		imported != p.TestingPackage || p.packageIDs[importer] == 0 {
		return false
	}
	for _, actual := range importer.Imports() {
		if actual == imported {
			return true
		}
	}
	return false
}

func testingActualHandle(p *IRProgram, t types.Type) bool {
	owner := testingNamedOwner(p)
	if owner == nil || t == nil {
		return false
	}
	ptr, ok := types.Unalias(t).(*types.Pointer)
	return ok && types.Identical(ptr.Elem(), owner)
}

func testingActualValue(p *IRProgram, t types.Type) bool {
	owner := testingNamedOwner(p)
	return owner != nil && t != nil && types.Identical(types.Unalias(t), owner)
}

// Use the actual Go method set, including promoted methods declared on the
// private stock testing.common. No same-name user function or synthetic
// receiver declaration can select this adapter.
func testingCanonicalMethod(p *IRProgram, fn *types.Func) *types.Selection {
	owner := testingNamedOwner(p)
	if owner == nil || fn == nil || fn.Pkg() != p.TestingPackage {
		return nil
	}
	s := types.NewMethodSet(types.NewPointer(owner)).Lookup(fn.Pkg(), fn.Name())
	if s == nil {
		return nil
	}
	selected, _ := s.Obj().(*types.Func)
	if selected == nil || selected.Origin() != fn.Origin() {
		return nil
	}
	return s
}

// The ordinary typed callable resolver has already obtained the real Go
// method-set selection and embedded prefix. Preserve its actual sampled *T
// handle instead of projecting unsupported stock testing.common internals.
func testingNativeReceiver(p *IRProgram, ref typedIRCallableRef) (types.Type, bool, error) {
	if !testingActualHandle(p, ref.ReceiverType) || ref.Selection == nil || ref.Origin == nil {
		return nil, false, nil
	}
	selection := testingCanonicalMethod(p, ref.Origin)
	if selection == nil || ref.DynamicInterface {
		return nil, false, nil
	}
	paths := selection.Index()
	if len(paths) == 0 || len(ref.ReceiverPath) != len(paths)-1 {
		return nil, true, fmt.Errorf("typed testing: canonical method receiver path mismatch")
	}
	for i, field := range ref.ReceiverPath {
		if paths[i] != field {
			return nil, true, fmt.Errorf("typed testing: canonical promoted receiver field mismatch")
		}
	}
	selected, _ := ref.Selection.Obj().(*types.Func)
	if selected == nil || selected.Origin() != ref.Origin.Origin() {
		return nil, true, fmt.Errorf("typed testing: method selection identity mismatch")
	}
	return types.NewPointer(testingNamedOwner(p)), true, nil
}

func (e irRustEmitter) testingOpaqueType(id IRTypeID) bool {
	if e.p == nil || id == 0 || int(id) >= len(e.p.Types) {
		return false
	}
	t := e.p.Types[id].Go
	return testingActualHandle(e.p, t) || testingActualValue(e.p, t)
}

func (e irRustEmitter) testingType(id IRTypeID) (string, bool, error) {
	if !e.testingOpaqueType(id) {
		return "", false, nil
	}
	t := e.p.Types[id].Go
	if testingActualHandle(e.p, t) {
		return "crate::go_testing::T", true, nil
	}
	return "", true, fmt.Errorf("typed testing: stock testing.T storage is opaque")
}

func (e irRustEmitter) testingZero(id IRTypeID) (string, bool, error) {
	t, handled, err := e.testingType(id)
	if !handled || err != nil {
		return "", handled, err
	}
	return "<" + t + ">::default()", true, nil
}

func (e irRustEmitter) testingValueType(id IRValueID) types.Type {
	if e.fn == nil || id == 0 || int(id) >= len(e.fn.Values) {
		return nil
	}
	t := e.fn.Values[id].Type
	if t == 0 || int(t) >= len(e.p.Types) {
		return nil
	}
	return e.p.Types[t].Go
}

// A generic source program may copy a *testing.T handle, but must not
// materialize or access the private ordinary Go testing struct. Test roots
// and Run create the runtime state through the actual harness.
func (e irRustEmitter) testingPrivatePlace(id IRPlaceID) bool {
	for id != 0 && e.fn != nil && int(id) < len(e.fn.Places) {
		p := e.fn.Places[id]
		if p.Type != 0 && int(p.Type) < len(e.p.Types) && testingActualValue(e.p, e.p.Types[p.Type].Go) {
			return true
		}
		if p.Kind == IRPlaceDeref && testingActualHandle(e.p, e.testingValueType(p.Base)) {
			return true
		}
		if p.Parent >= id {
			return true
		}
		id = p.Parent
	}
	return false
}

// These are semantic operations on the already authenticated stock method.
// Their arguments are the same ordinary Go formatting contract used by fmt,
// not a testing-specific formatter or a known-package diagnostic body.
func testingFormatMethod(name string) (runtime string, formatted, ok bool) {
	switch name {
	case "Log": return "log", false, true
	case "Logf": return "log", true, true
	case "Error": return "error", false, true
	case "Errorf": return "error", true, true
	case "Fatal": return "fatal", false, true
	case "Fatalf": return "fatal", true, true
	case "Skip": return "skip", false, true
	case "Skipf": return "skip", true, true
	}
	return "", false, false
}

func (e irRustEmitter) testingFormatOperands(i IRInstr) (string, bool, []IRValueID, bool, error) {
	if i.Op != IRCall || i.Symbol == 0 || int(i.Symbol) >= len(e.p.Symbols) {
		return "", false, nil, false, nil
	}
	fn, _ := e.p.Symbols[i.Symbol].Object.(*types.Func)
	if testingCanonicalMethod(e.p, fn) == nil {
		return "", false, nil, false, nil
	}
	runtime, formatted, ok := testingFormatMethod(fn.Name())
	if !ok {
		return "", false, nil, false, nil
	}
	sig, yes := fn.Type().(*types.Signature)
	want := 1
	if formatted { want = 2 }
	if !yes || !sig.Variadic() || sig.Params().Len() != want || sig.Results().Len() != 0 ||
		len(i.Inputs) != want+1 || len(i.Results) != 0 ||
		!testingActualHandle(e.p, e.testingValueType(i.Inputs[0])) {
		return "", false, nil, true, fmt.Errorf("typed testing: canonical format method signature mismatch")
	}
	pack := types.NewSlice(types.Universe.Lookup("any").Type())
	actualPack := e.testingValueType(i.Inputs[want])
	if actualPack == nil || !types.Identical(sig.Params().At(want-1).Type(), pack) || !types.Identical(actualPack, pack) {
		return "", false, nil, true, fmt.Errorf("typed testing: formatting requires the actual converted packed []any")
	}
	if formatted {
		actualFmt := e.testingValueType(i.Inputs[1])
		if actualFmt == nil || !types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
			!types.Identical(actualFmt, types.Typ[types.String]) {
			return "", false, nil, true, fmt.Errorf("typed testing: formatted method requires actual converted format string")
		}
	}
	return runtime, formatted, i.Inputs[1:], true, nil
}

// Called during D's generic interface method-root saturation, before its
// emission graph is frozen. The existing formatter proves the actual typed
// pack and any dynamic Stringer/Error/Formatter demands from this one site.
func testingNativeFormatPlan(q *typedIRInterfacePlanner, fn *IRFunction, i IRInstr) (bool, error) {
	if q == nil || fn == nil {
		return false, nil
	}
	if i.Op==IRDefer{return q.planDeferredTesting(fn,i)}
	e := irRustEmitter{p:q.program, fn:fn, interfaces:q}
	_, formatted, operands, handled, err := e.testingFormatOperands(i)
	if !handled || err != nil {
		return handled, err
	}
	plan, err := q.proveNativeFormatOperands(fn, i, formatted, operands)
	if err != nil { return true, err }
	if plan == nil { return true, fmt.Errorf("typed testing: missing shared Go formatter proof") }
	return true, nil
}

// Emission consumes the same actual proof row created during D's method-root
// saturation. No fallback formatting is permitted when an actual T method
// was not in that domain proof.
func (e irRustEmitter) testingFormattedMessage(i IRInstr, formatted bool, operands []IRValueID) (string, error) {
	if e.interfaces == nil || len(operands) == 0 {
		return "", fmt.Errorf("typed testing: missing actual shared formatter plan")
	}
	site := typedIRFmtSite{fn:e.fn,pack:operands[0],symbol:i.Symbol}
	if formatted {
		if len(operands) != 2 {
			return "", fmt.Errorf("typed testing: missing formatted operands")
		}
		site.format, site.pack = operands[0], operands[1]
	} else if len(operands) != 1 {
		return "", fmt.Errorf("typed testing: missing plain variadic pack")
	}
	pieces, ok := e.interfaces.fmtPieces[site]
	if !ok {
		return "", fmt.Errorf("typed testing: missing checked actual Go formatter domain")
	}
	plan, err := e.interfaces.nativeFormatContract(formatted)
	if err != nil {
		return "", err
	}
	if plan == nil {
		return "", fmt.Errorf("typed testing: missing native Go format keys")
	}
	keys := fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",
		irStdMethod(plan.errorMethod), irStdMethod(plan.stringer), irStdMethod(plan.formatter))
	pack := "&(" + e.value(site.pack) + ").to_vec()"
	if formatted {
		return "crate::go_fmt_scalar::render(" + pack + "," + typedIRFmtRustPieces(pieces) + "," + keys + ").expect(\"checked Go scalar fmt domain\")", nil
	}
	return "crate::go_interface_std::print_bytes(" + pack + ",true," + keys + ").expect(\"checked Go default formatter domain\")", nil
}

func (e irRustEmitter) testingInstruction(i IRInstr) (string, bool, error) {
	if i.Op==IRNativeReceiverGuard{
		if e.interfaces==nil||!e.interfaces.ownsDeferredTestingGuard(e.fn,i){
			return "",true,irUnsupported(i.Span,"missing exact deferred testing receiver formation guard receipt")
		}
		// A promoted method needs its embedded value receiver projection
		// at selection, before evaluating any actual call arguments.
		// The opaque T carrier cannot expose testing.common; this early
		// check preserves the selection boundary, not panic/recover parity.
		return fmt.Sprintf("assert!(!(%s).is_nil(), \"nil promoted deferred testing receiver\");\n",e.value(i.Inputs[0])),true,nil
	}
	if testingNamedOwner(e.p) == nil {
		return "", false, nil
	}
	if code,handled,err:=e.testingShortInstruction(i);handled||err!=nil{return code,handled,err}
	switch i.Op {
	case IRAddress, IRLoad, IRStore:
		for _, p := range i.Places {
			if e.testingPrivatePlace(p) {
				return "", true, fmt.Errorf("typed testing: opaque *testing.T contents cannot be directly addressed or accessed")
			}
		}
		return "", false, nil
	case IRNew:
		if i.Type != 0 && int(i.Type) < len(e.p.Types) && testingActualHandle(e.p, e.p.Types[i.Type].Go) {
			return "", true, fmt.Errorf("typed testing: *testing.T is allocated by the actual test runner or Run")
		}
		return "", false, nil
	case IRCall:
		// Continue below for one direct stock method.
	default:
		return "", false, nil
	}
	if i.Symbol == 0 || int(i.Symbol) >= len(e.p.Symbols) {
		return "", false, nil
	}
	fn, _ := e.p.Symbols[i.Symbol].Object.(*types.Func)
	if testingCanonicalMethod(e.p, fn) == nil {
		return "", false, nil
	}
	if len(i.Inputs) == 0 || !testingActualHandle(e.p, e.testingValueType(i.Inputs[0])) {
		return "", true, fmt.Errorf("typed testing: native method requires the actual sampled *testing.T receiver")
	}
	recv := "(" + e.value(i.Inputs[0]) + ")"
	site := fmt.Sprintf("crate::go_testing::Site { symbol: %d, file: %d, offset: %d }",
		e.fn.Symbol, i.Span.File, i.Span.Start)
	if method, formatted, operands, handled, err := e.testingFormatOperands(i); handled || err != nil {
		if err != nil { return "", true, err }
		message, err := e.testingFormattedMessage(i, formatted, operands)
		if err != nil { return "", true, err }
		return recv + "." + method + "(" + message + ", " + site + ");\n", true, nil
	}
	isResult := func(want types.Type) bool {
			if len(i.Results) != 1 { return false }
		t := e.testingValueType(i.Results[0])
		return t != nil && types.Identical(t, want)
	}
	bind := func(expr string, want types.Type) (string, bool, error) {
		if !isResult(want) {
			return "", true, fmt.Errorf("typed testing: result type/arity mismatch")
		}
		return e.value(i.Results[0]) + " = " + expr + ";\n", true, nil
	}
	one := len(i.Inputs) == 1
	void := len(i.Results) == 0
	switch fn.Name() {
	case "Name":
		if one { return bind(recv + ".name()", types.Typ[types.String]) }
	case "Failed":
		if one { return bind(recv + ".failed()", types.Typ[types.Bool]) }
	case "Skipped":
		if one { return bind(recv + ".skipped()", types.Typ[types.Bool]) }
	case "Fail":
		if one && void { return recv + ".fail();\n", true, nil }
	case "Helper":
		if one && void { return recv + ".helper(" + site + ");\n", true, nil }
	case "Run":
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
			!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) ||
			len(i.Inputs) != 3 {
			break
		}
		nameType := e.testingValueType(i.Inputs[1])
		if nameType == nil || !types.Identical(nameType, types.Typ[types.String]) {
			break
		}
		cbType := e.testingValueType(i.Inputs[2])
		if cbType == nil || !types.Identical(cbType, sig.Params().At(1).Type()) { break }
		// The actual formal and sampled callback types already agree.
		// Normalize only retained receiver metadata from the signature
		// interner, which Go's callable type identity deliberately ignores.
		cb := typedIRSignatureWithoutReceiver(cbType.Underlying())
		if cb == nil || cb.Variadic() || cb.Params().Len() != 1 ||
			cb.Results().Len() != 0 || !testingActualHandle(e.p, cb.Params().At(0).Type()) {
			break
		}
		call := fmt.Sprintf("%s.run(&(%s), { let __rg_callback = (%s).clone(); move |child| __rg_callback.call_or((child,), crate::go_callable::nil_call) })",
			recv, e.value(i.Inputs[1]), e.value(i.Inputs[2]))
		// A direct Go Run call is also a legal expression statement.
		// Discard only its bool result, not the actual sampled child
		// invocation or the test's state/report effects.
		if void { return "let _ = " + call + ";\n", true, nil }
		return bind(call, types.Typ[types.Bool])
	case "Cleanup":
		if len(i.Inputs) != 2 || !void || i.Callee != 0 || i.Closure != 0 {
			break
		}
		// The selected actual stock method declares func(), and
		// ordinary call lowering has already evaluated and converted
		// its argument. Sample that Func descriptor, not a later
		// read of the original Go variable or a rebuilt callback.
		sig, ok := fn.Type().(*types.Signature)
		callbackType := e.testingValueType(i.Inputs[1])
		if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 ||
			callbackType == nil || !types.Identical(callbackType, sig.Params().At(0).Type()) {
			break
		}
		// As for Run, the sampled callable ABI is receiverless even if
		// its canonical signature retained an unrelated method receiver.
		cb := typedIRSignatureWithoutReceiver(callbackType.Underlying())
		if cb == nil || cb.Variadic() || cb.Params().Len() != 0 || cb.Results().Len() != 0 {
			break
		}
		return recv + ".cleanup((" + e.value(i.Inputs[1]) + ").clone());\n", true, nil
	case "FailNow":
		if one && void { return recv + ".fail_now();\n", true, nil }
	case "SkipNow":
		if one && void { return recv + ".skip_now();\n", true, nil }
	default:
		return "", true, fmt.Errorf("typed testing: canonical method %s is not yet lowered", fn.Name())
	}
	return "", true, fmt.Errorf("typed testing: canonical method %s argument/result mismatch", fn.Name())
}
