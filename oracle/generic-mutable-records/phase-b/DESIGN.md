# Phase B: nonescaping inline primitive callbacks in test helpers

Without Phase B the whole unchanged Stack source package runs natively
with the explicit heap profile, but its original test file is refused. The
first previous issue was the first call of the shape
assert(t, func() bool { return st.Peek() == 0 }), not Stack storage or
method emission. The original test later calls Pop inside its thunk, so a
lowering that skips, precomputes, repeats, or reorders a callback is wrong
even if its Boolean answer appears plausible. The original external suite
is TestSimple and one stdout Example using int and string respectively.

## Typed discovery

Put the new feature in a distinct test-only file and keep the existing
callback ABI unchanged when no eligible FuncLit use is present. Run after
collectTestHelpers and before emitter order/capacity checks. At each direct
call under an active native unit-test root, resolve the existing typed helper
and designated formal by exact object identity. Initial surface:
- Nongeneric, nonvariadic ordinary helper with exactly two formals, active
  *testing.T and one func() bool. The helper's existing no-escape check must
  still be satisfied. A second or escaping use is rejected, including a
  method value, stored callback, forwarded callback or callback argument
  hidden in a helper closure.
- Exactly one syntactic invocation of the callback, no loop, go, defer,
  function literal, or arbitrary control transfer in the helper. Allow
  a conditional invocation (at most once). Never widen other callback types.
- Direct supplied literal func() bool { return <expr> }. No nested work,
  captures of the live testing handle, mutable binding assignments, stored
  closure/interface values, observed pointers, or declarations in the thunk.
- In the expression, allow exact builtin scalar constants, uncertified state
  only via typed supported scalar local reads, comparison/short-circuit/not,
  and directly compiled zero-argument ordinary pointer methods with exactly
  one admitted scalar result. The operand can capture an already admitted,
  non-rebound owned Ptr local, as used by the original stack suite. Mutating
  the shared object via Pop is intentional; taking or reassigning the outer
  binding or overlapping exclusive captures remains out. Calls into Go or
  capturing a slot/test handle/dynamic callback don't qualify.

Mark the helper formal on demand and consult emitTestHelperArgs only for this
typed marked path. Emit impl FnOnce() -> bool for the marked formal (existing
direct named function args still coerce), and emit a short Rust closure with
the existing checked scalar expression lowering and independent return
boundary. Preserve active test failure Cell semantics via rootUsesHelper;
never manually invoke the thunk at the caller or copy its result in advance.
Continue to apply existing sibling evaluation-order, alias/slice capacity and
grouped builtin guards. Keep the emitted graph unchanged for existing named
callback calls unless a selected admitted inline caller actually needs the
formal. No new Rust dependency, special upstream names, Go runtime, unsafe,
general function value or new production imports.

## Acceptance before claiming the original tests

- Pin the same fa8e326… licensed upstream package and prove both original
  Go test bytes remain unchanged. Try old exact compiler and capture the
  first callback refusal in stack_test.go; then select unit-examples with
  the exact new compiler and existing explicit heap profile. All production
  and test file matches must be in the selection ledger, including TestSimple
  and Example. Run Go-free Rust debug and release with exact original root
  names and stdout expectation.
- A separate trace must show no callback side effect when the helper takes
  a path that skips it, and exactly one side effect when called. Use a
  recognized zero-argument owned pointer method and an external state
  observation; no artificial global mutation support. Poison an unreachable
  thunk with a valid approved method trap and ensure it is not evaluated.
  Compare true/false and nil-receiver trap boundaries under pinned Go.
- Mutation checks: eagerly call the thunk or invert the predicate in generated
  Rust and prove an unchanged asserting test or differential control fails;
  don't substitute manually ported assertions.
- Negative controls must refuse before any crate or symlink appears: escaping
  or forwarded formal, callback stored or invoked twice, captured non-resolved
  or reassigned binding, nil function variable, variadic/argument-taking
  callback, mixed call/trap order. Use the existing certified test ABI for
  unaffected named callbacks; no claims for general Go function values.
- Re-run Phase A Go-free tape and direct/typed caller controls. Count this as a
  new full original suite only for the actual package, not fixed denominators.

## Qualified result

On Go 1.26.3 linux/amd64 and Rust 1.93.1 with the explicit
`go1.26.3-linux-amd64-v1-heap` profile, the actual CLI emits the unchanged
Stack production file and original test file at upstream fa8e326. Native
Go-free Rust debug and release run precisely the original `TestSimple` and
`Example`, including the dead-on-empty versus stored-zero checks and fixed
example stdout. Before this change the compiler refuses at
`stack/stack_test.go:19`. The separate, explicitly identified control runs
both a named and an inline argument through the same helper; it ensures a
skipped nil method is not invoked and observes a real Pop effect exactly once.
Changing the skip guard in a separate generated-Rust copy must make its
named test fail with a nil-pointer trap. Phase A's public Rust API, translated
Go client, and 16,656-record Go/Rust tape per profile remain verified.

Imported generic record methods in a literal require that the native record
dependency already be selected. The production `newStack` wrapper in the
supplementary control makes this explicit. The identical valid Go predicate
with Stack reachable only from a test import is still refused before output.
This change does not resolve test-only generic imports or implement first-class
closures, and it does not move the frozen stock/TreeDB cohorts.
