# Maintaining a hybrid Go/Rust project

The typed-IR backend can generate the ordinary Go code and link explicitly
selected handwritten Rust implementations in the same crate. The maintenance
workflow is opt-in: it does not change the original Go program, discover hand
code by filename, silently fall back to an override, or overwrite handwritten
source.

## Layout and first translation

Keep the Go module and user-owned Rust implementations under your control.
For example:

    app/
      go.mod
      main.go
      score.go
      manual/
        adapters.json
        score.rs
    generated/
      baseline/
      refreshed/
      try-score/
      promoted/

The output directories are separate new directories; do not edit the generated
copies of your hand code. Keep Cargo's target directory separate from these
directories so a later ownership comparison sees precisely the generated
source tree.

Maintenance supports existing ordinary v1 local function bodies and report/
regeneration for the existing v2/v3 local initializer and source-disposition
contracts. It uses the pinned effective Go 1.26.3 Linux/amd64 (v1) profile:
CGO disabled, no experiments, Go flags, GODEBUG or cache program, non-FIPS,
and cache-only module resolution. The actual metadata command uses the same
frozen effective profile. A manifest explicitly identifies a receiverless, nongeneric
original Go function, the whole original Go input file SHA-256, the handwritten
Rust file and SHA-256, and each checked argument's mode. The Rust file is
relative to the manifest directory. The normal typed verifier and Rust
function-pointer ABI wrapper remain authoritative. Results are owned values;
the existing `readonly_visible_bytes` input exposes only the sampled visible
read-only byte range. Existing manually owned initializer values retain their actual original
checked variable, owned result ABI, and current InitOrder position and
generated physical Store proof. An earlier unrelated initializer may change
that position without changing its logical identity or value contract.
The v2 report also records a versioned checked semantic witness for each
manual initializer, including actual checked expression types and constant
values. Changes in those semantics stale the contract even when the local
initializer text and outward result ABI are unchanged. Historical initializer
reports with no such witness are readable, but cannot be used for automatic
regeneration; establish an explicitly reviewed new baseline first.
Explicitly omitted v3 source declarations remain omitted, not generated.
Maintenance reports fixed dependency capsules only with their existing
complete explicit native/source/effect/provider authority; it does not
grant a new operation, change an omission, or authorize an external manual
provider. This mode does not extend the existing manual ABI.

    go2rust translate --backend typed-ir --source app --package . \
      --tests omit --postprocess none --manual-adapters manual/adapters.json \
      --manual-maintain --out generated/baseline

The command reports current manually owned and generated bodies and emits:

- `go2rust-manual-adapters.json`: existing exact typed manual ABI receipt.
- `go2rust-manual-maintenance.json`: stable original declaration IDs such as
  `go.func/v1:your.module/path#FoldSample`, actual checked deep signature
  fingerprints, original declaration/body/file fingerprints, compiler,
  checked entry package and selected source identity, and actual generated/manual
  body ownership. Previous generation comparison requires the same checked
  entry package, even when another command shares its manual declarations.
  Stable function contract rows cover the supported ordinary v1 ABI; other
  generated body owners are counted without claiming an adapter ABI. Report
  schema v2 separately describes actual manually owned initializer values
  and mixed initializer owners, explicitly omitted source declarations when
  present, and the existing fixed dependency capsule context if selected.
- `go2rust-generated-ownership.json`: complete generated file inventory and
  actual provenance of Go file counterparts, generated wrappers and copied
  manual snapshots. The user's original Rust remains separate and is never
  managed as generated output.

The crate can be built normally:

    cargo build --manifest-path generated/baseline/Cargo.toml \
      --locked --offline --target-dir build/baseline

Run the original Go oracle and the generated Rust program tests/differential
checks. A typed bridge is not behavioral equivalence.

## Regenerate safely

After editing Go or hand source, explicitly review and update any affected
existing manifest file digests. Use a fresh output path and the previous
managed generation:

    go2rust translate --backend typed-ir --source app --package . \
      --tests omit --postprocess none --manual-adapters manual/adapters.json \
      --manual-maintain --manual-previous generated/baseline \
      --out generated/refreshed

The previous directory is read-only input to comparison. Edited or unowned
files in it cause a refusal rather than copying or destroying them. The
report describes files changed, added and omitted from the fresh crate;
nothing is deleted from the old one. If a previous manual declaration is no longer reached, comparison
refuses rather than silently calling it promoted; review the retired override
and start a new explicit baseline. A prior maintained declaration's actual
effective checked Go file language version, signature or declaration/body
change is a stale contract even if someone
re-pins the whole Go file digest. Review the new Go behavior and typed ABI,
update the hand implementation/manifest deliberately, and start a new reviewed
baseline when the contract itself changes. Unrelated source edits do not
change a stable declaration ID. A checked type fingerprint does not prove
that arbitrary transitive Go changes preserve the behavior of hand Rust:
always rerun the relevant tests.

## Check whether a hand override can now be generated

With an ordinary v1 body manifest only, the same selected original source,
active manual manifest and pinned Go target settings, explicitly try one
stable ID in a separate new output. The previous active v1 generation must
be intact. v2/v3 and fixed dependency capsule maintenance currently supports
report and regeneration only; a different initializer, omitted declaration
or capsule policy requires an explicit reviewed new baseline, not an
automatic candidate or promotion.

    go2rust translate --backend typed-ir --source app --package . \
      --tests omit --postprocess none --manual-adapters manual/adapters.json \
      --manual-maintain --manual-previous generated/refreshed \
      --manual-candidate 'go.func/v1:your.module/path#FoldSample' \
      --out generated/try-score

This uses the same compiler pipeline with only that explicit manual body
selection removed in memory. The original manifest and Rust file do not
change. If the real original Go declaration cannot be lowered or emitted,
the command fails; it does not fall back to the hand implementation. A
success requires the actual checked original body to be reached and
generated, and is reported as a **candidate**, not promotion or behavioral
qualification. Build and test it against the same Go reference. The
candidate directory cannot serve as an active previous generation.

When the candidate is qualified and you decide to adopt it, explicitly remove
that entry from the active manifest. If it was the last manual entry, omit
`--manual-adapters` entirely. Keep the old hand Rust file; it is useful for
review and rollback. Generate a new ordinary active output with
`--manual-maintain --manual-previous generated/refreshed`, not
`--manual-candidate`, and run the same tests on that new output. No
automatic promotion, deletion, overwrite, or runtime fallback occurs.

The compiler's source/layout and ownership receipts only establish what
actually generated and linked. The Go/Rust differential checks establish
the particular behavioral claims. Keep both when updating a hybrid project.

## Explicit owned value-receiver methods (v4 body-only)

An ordinary concrete local value-receiver method can be selected with
`go2rust-manual-adapters/v4`. An adapter row for an original method
adds both `receiver_type` (its canonical local named receiver base, e.g.
`Meter`) and `receiver_mode: "value_receiver"` to the existing explicit
source, Rust file, digest and argument-mode fields. Ordinary function
entries remain unchanged. The stable method history key is
`go.method/v1:<package>#<receiver_type>.<function>`, independent of the
physical generated wrapper index. The actual checked receiver is a
separate owned ABI slot; its exact nominal layout and receiver mode
participate in the deep signature contract.

The generated wrapper exposes a `Receiver` alias before ordinary
`Arg0`, `Arg1`, etc. Handwritten Rust defines an owned invocation such
as `invoke(receiver: super::Receiver, value: super::Arg0) -> super::Result0`.
The ordinary compiler samples the receiver value before an actual later
argument call, as in Go; the method body receives a copy, not mutable
access to the caller's original receiver object. The original file's
other methods and functions can still be generated.

This first method scope accepts exact original nonpointer receiver
identity, direct checked ordinary MethodVal invocation, owned finite
receiver and result shape and the existing ordered argument modes.
Saved method values, promoted/embedded or pointer receivers, generic
methods, dynamic/interface and deferred uses are not silently admitted.
Method-aware maintenance emits the distinct `go2rust-manual-maintenance/v3`
report with exact receiver metadata and the `receipt-v3` manual asset
receipt. It supports report and fresh regeneration with the same selected
manual declarations only; candidate/promotion and initializer/omission/
capsule combinations are not supported in this first method profile.
To change the selected method ownership or migrate from an older report
schema, establish a separate reviewed new baseline. Compiler upgrades
within each supported profile preserve stable source/ABI contracts
rather than requiring the same executable hash.

## Explicit scoped pointer receivers (v5 body-only)

The separate `go2rust-manual-adapters/v5` body-only manifest also accepts
`receiver_mode: "pointer_receiver_readwrite_borrow"` for an actual
ordinary explicit `*T` method with the same canonical local named base
`receiver_type`. The first pointer scope requires an owned finite
referent, ordinary owned argument/result types, and a checked original
receiver body with no pointer/interior-address/capture/escape grant.
The call must be an actual immediate nonpromoted explicit-pointer
MethodVal; implicit address selection, retained or deferred methods,
dynamic/interface/generic dispatch and opaque resource types are not
admitted by this profile. Value receiver and ordinary body entries keep
their existing ABIs.

The generated ABI supplies an invocation-local
`Receiver<'a>` and separate owned `ReceiverValue` alias. Hand code uses
the safe `is_nil()`, `load()` and `store(value)` operations. A load
returns an owned copy; a store immediately changes the same original
Go Place visible through other aliases, not a deferred snapshot
writeback. Nil is not eagerly dereferenced by the wrapper. No raw
pointer/Place is exposed by the view, and the actual borrowed receiver
cannot outlive the call through its safe API. The wrapper uses a
higher-ranked lifetime function pointer to check the handwritten ABI.

The stable declaration key remains
`go.method/v1:<package>#<receiver_type>.<function>`; the checked pointer
mode and actual receiver contract are in the distinct typed ABI digest.
The resulting manual body receipt uses `receipt-v4`, explicitly
records the checked receiver mode and actual scoped receiver runtime,
and keeps the handwritten source separate from generated wrappers.
Maintenance uses `go2rust-manual-maintenance/v4` for the explicit v5
profile, with the same report/regeneration-only rule and no automatic
method promotion or profile migration. This scope does not grant
opaque native/file/resource handles or arbitrary escaping Go pointers.

## Explicit mediated fresh byte and checked error results (v6)

The first receiverless mediated result profile uses an explicit
`go2rust-manual-adapters/v6` manifest. A manually owned body may specify
the ordered result modes `["owned_fresh_bytes", "checked_error"]` for an
actual concrete Go signature returning unnamed `([]byte, error)`.
The original selected Go body must prove fresh allocation (or nil),
no returned input/global/pool alias, and only the admitted canonical
nil or `errors.New` error result. Ordinary older receiverless entries
can coexist in this explicit profile; methods, initializers, foreign
resource and dependency capsule scopes cannot.

The separate hand-owned Rust callable receives the same checked argument
aliases and returns `Result<(Result0, Result1), ResultFault>`. The
generated aliases are `FreshBytes`, a closed `CheckedError` descriptor
(no hand-provided source singleton in this first profile), and
`ManualResultFault`. Construct a nonnil result from fully initialized
backing bytes and explicit visible length: the backing length is Go
capacity, not the spare Rust allocation capacity. The generated checked
bridge consumes the descriptor once and supplies the usual Go slice
carrier. A nil slice and nonnil zero-length allocation remain different.
A host fault refuses qualification and never becomes a fabricated Go
error or a claim of Go panic/recover parity.

Fresh text errors require an independently reached ordinary call to
the same actual checked stock `errors.New` family in the selected
source package, and the existing canonical emitted error method key.
There is no invented provider call or inferred error translation. A
nil-only original source explicitly refuses a nonnil text descriptor.
No foreign host error, sentinel root, wrapped error, or borrowed result
is inferred from a message or an owned Rust allocation.

The generated adapter receipt v5 records the actual checked original
return ownership and existing error-family call site evidence and the
distinct runtime asset. The maintenance report v5 additionally records
the stable declaration identity, ordered result modes, deep checked ABI
and a body-relative checked-result semantic witness. Unrelated sibling
source edits can repin the source file without changing the selected
original function; changed checked constant values/types, body,
signature or effective language version require a reviewed new baseline.
Fresh outputs and previous immutable ownership rules remain unchanged.
This first result profile is report/regeneration only: automatic
candidate eligibility and explicit promotion remain supported only in
the already qualified earlier v1 ordinary body workflow.
