# Ordinary archived module source

A fresh ordinary typed-IR command can generate its selected dependencies as
Go source, without a manual adapter or a native dependency capsule. This first
production profile requires `--tests omit --postprocess none`, Go 1.26.3 SDK for
Linux/amd64/v1, `CGO_ENABLED=0`, `GOENV=off`, and no alternate source metadata,
Go flags, experiments, persistent configuration, or cache helper. Use a
canonical existing module cache; the translator does not fetch dependencies.
The selected main module declares a valid Go language version no later
than 1.26.3, without explicit compatibility `GODEBUG` overrides. Source
language selection and historical process defaults are separately checked.

Module archive authentication streams every regular ZIP member into the exact
Go H1 hash, with path, size, CRC, and case-fold collision checks. Compressed
and total uncompressed bytes are bounded at the Go module ZIP limit (500 MiB);
the ordinary archive profile still limits module/member counts, central-directory
metadata (32 MiB), and retained
selected Go source bytes. Only selected direct Go source candidates and original
module manifests are retained in memory. Every other member is represented by
its authenticated size and SHA-256. Confined reads of the complete extracted
selected package subtree must match that inventory, including inert binary
sidecars and nested directories. Unexpected native, embed and foreign build
inputs still refuse; this changes no legacy external-source bounds or provider
authority.

The ordinary Go driver selects the closed package graph. External owners must
have ordinary original Go files in a versioned module archive and corresponding
`go.sum` entries. No replacement, import remap, arbitrary external source
directory, opaque third-party owner or external initialization grant is
accepted. External files retain distinct `@modules/<module>@<version>/...`
source and Rust paths. The archive receipt and file manifest record the module
and byte identities; local and extracted sources and metadata are checked again
before publication. A donor whose actual original module file has no
go directive and whose Go-list module language is absent retains that raw
metadata, but its exact checked file language uses Go 1.26.3's pinned
default Go 1.16 rule. A separate receipt identifies the authenticated
implicit-language source and checked file versions.

For a historical main language, the effective defaults from the actual
Go driver must agree exactly with the pinned Go `internal/godebugs`
table. The first historical runtime emission profile permits pure generated
source and direct canonical `fmt.Print` / `fmt.Println` with concrete basic
operands only. It does not grant arbitrary stock operations, concurrency,
panic/recover, timer use, or process introspection. Selected-package absence
and the exact limited runtime/console effect proof are recorded per changed
setting before publication. Other old modules may proceed through ordinary
source/IR checking, but cannot emit until their compatibility effects are
proved; an explicit refusal is not a working application.

The normal production file inventory comes from the actual pinned Go driver.
Its canonical GoFiles and CompiledGoFiles orders must agree, and every visible
non-test Go file in the authenticated archive package must occur exactly once
as a selected or ignored production member. Actual ignored-test and internal/
external test names are checked against that same original member inventory
but never selected or emitted in the tests-omit profile. Hidden Go leaves
remain inert authenticated archive members. This avoids reconstructing the
driver's build/release/tool-tag decisions. Selected build-constraint comments
are parsed as selection metadata; the actual Go checker still supplies each
file's effective language version. Go-generate comments do not execute.
Other source pragmas, unsafe imports, and selected native/embed metadata are
not admitted by this selection proof.

For versioned dependency manifests, the authenticated original ZIP and cache
go.mod bytes must agree with the selected module pin. The exact Go 1.26.3
canonical module parser runs in a private cache-only, no-network scratch
directory over those captured bytes. Selected module path and declared Go
language must match. Requirements and retraction entries (including comments
and ranges) describe an already pinned selected version; they give no new
module selection or version-resolution authority. The pinned Go dependency
parser and MainModules-only replacement/exclusion lookup also prove that
versioned donor replace/exclude directives are inert; retain their parsed
counts without resolving, reading, or granting their destinations. Any
actual selected Module.Replace or import remap remains refused, and main
module replacement/exclusion policy is unchanged. Toolchain, GODEBUG, tool
and ignore directives remain explicit refusals under this measured profile.

If a selected-scope diagnostic fails during archive source admission, its
`archive_source_admission` census additionally reports each actual selected
dependency module's authentication/admission result and each original source
owner's source-preflight status. A failed module blocks its own source owners,
not independent modules or observation of actual selected foreign Go-list
metadata. The normal first source refusal remains unchanged. A failed
normal preflight never type-checks a partial graph or emits a crate; these
admission rows are not function coverage or native/handwritten provider contracts.
The optional nested `diagnostic_checked_source` census uses a disposable
Go-only checker for independently authenticated selected original Go source
owners. It requires exact actual driver Go/compiled file membership and
physical archive/local source bytes, checks dependency-closed available
packages, and records blocked source owners/dependencies explicitly. Checked
Go function declarations retain exact physical source and signature identity;
bodyless declarations remain unprobed, and selected assembly/foreign metadata,
build tags, unsafe imports and directives grant no native implementation.
No local IR or Rust body is checked by this section, no new manual adapter
contract is offered, and the original normal source refusal remains unchanged.

A complete selected checked-source roster can also carry separate source
observations. `source_calls` records physically exact call syntax in function
and method bodies and package var initializer expressions; known checked
source declaration targets remain separate from opaque calls, interface or
indirect dispatch, and lexical closures. `startup_roots` preserves actual
checked Go InitOrder assignments, explicit init declarations and authenticated
native package root order; opaque startup remains unprobed. The source-only
root observations also distinguish an actual Go checker constant RHS from an
exact checked `errors.New` constructor with a constant string and single error
result variable. These facts describe source eligibility only, not an
initialized error provider, emitted startup ownership, or an omission proof.
`source_references`
retains canonical checked source globals, read/write/derived-place/address
syntax, and source function or method values not already represented by a
call site. A syntactic read may still expose an implicitly addressed method
receiver or a mutated alias. None of these inventories proves runtime
reachability, absence of writes, bodyless implementation, or source effect
omission. A complete inventory means the stated source syntax was observed,
not that its execution or external effects were admitted.

The pinned executable driver adds a distinct implicit `runtime` linker root,
not a source import. The selected graph must be exactly the union of the main
explicit import closure and the canonical stock runtime closure; actual Go-list
`Deps` rows bind both the linker-inclusive main graph and runtime's own closure.
The native linker orders each ready queue by encoded Go task name. A
forwarding task can delay its importer even when the package has no
initializer body. A dependency without a task cannot. Ordinary archived
commands with independent source packages inspect their own Go exports
just as original unit tests inspect the exports selected by their launcher.
A single chain of source imports already fixes its projected order.
The runtime executes first and the main list skips completed shared tasks. The effective runtime-first
order and original source projection retain those independent ready queues,
with exact SDK source pins in a separate runtime-root receipt. Source custody alone grants no opaque startup authority. The
final prepared ordinary stock provider transaction must own every directly
imported opaque package by its existing checked startup-substitution proof,
including blank imports. An unowned import still refuses. Each actual emitted stock initialization
action identifies its canonical checked owner package; archive command emission
projects the action at that exact native node alongside the generated source
owner nodes, not merely before its first dependent source. Dependency consumers
must all follow the action, each physical action and source owner is emitted
once, and the actual Rust root statement spans are retained in a separate
stock-action receipt. No provider is admitted merely because an action exists.
This does not infer arbitrary opaque initialization effects or qualify an
unchanged third-party application.
It does not change what the ordinary loader does for ineligible profiles.

## Original unit tests with archived dependencies

Use `--backend typed-ir --tests unit --postprocess none` with the same pinned
SDK, cache-only profile, canonical module cache and a fresh output directory.
The actual Go test variants select the augmented local package and any local
external test package. A dependency used only in an original test is included
in that unit closure. Production mode selects its own closure, so a dependency
required only by a test need not be present in the production cache.

Every selected dependency contributes its original production sources. The
archive also authenticates donor test files as archive members. Those tests
are outside the selected original suite and have no generated counterparts.
Only the actual external variant's Go-driver mapping to the augmented local
package can change an import's metadata identity. It retains the canonical
package path and checked type identity. Other import remaps and module
replacements remain outside the archive profile.

The pinned Go test launcher supplies the native startup graph and defaults.
The compiler checks that graph against the actual selected source closure and
projects its dependency-first initialization order into the Rust unit harness.
The generated Go launcher is outside source custody. Rust runs the selected
local original test roots with the existing checked testing profile and stock
providers. The source receipt includes the local production and test file
hashes alongside the authenticated dependency origins. Source, module pins,
variant metadata and archive inventory are rechecked before publication.

Archived units use the ordinary original-test layout. With historical
runtime defaults the compiler also checks the selected test launcher's
effective defaults against the pinned Go table. In this profile tests can
use the standard `*testing.T` handle and direct serial `Fatal`, `Error`,
`Log`, `Fail` and `FailNow` calls with basic scalar arguments. Local helpers
can forward an original handle directly to a concrete `*testing.T` parameter.
Nil arguments and indirect calls through helper values are excluded. The ordinary
historical source restrictions still apply, including to uncalled functions.
Parallel tests, method values, panic and recovery stay outside the proof.
Explicit manual adapters, alternate source profiles and
readable layouts require separate admission. Run the generated unit suite with
`cargo test --locked --offline --test original_go`.

## Explicit archived function replacement

The same cache-only source profile with current runtime defaults also accepts an explicitly supplied ordinary
`go2rust-manual-adapters/v1` manifest with receiverless, nongeneric function
body entries. The original Go archive is still checked and authenticated:
use the actual package, exact `@modules/<module>@<version>/<file>.go` path,
source digest, function and existing argument ABI in the entry. A local
main-module function in the checked graph can also be selected. The manifest
and its independently supplied Rust source must remain canonical physical
files inside the main module, disjoint from the immutable original module
cache. No dependency source is changed or copied into an editable Go fork.

```sh
rusty-gopher translate --backend typed-ir --source . --package . \
  --tests omit --postprocess none --manual-adapters owned/manual.json --out ../rust
```

Only reached direct checked body replacements qualify. The original Go
declaration and ABI are verified; the generated Rust caller, adapter wrapper
and exact authored Rust source remain distinct. The normal archive origin
receipt and explicit manual adapter receipt are both preserved. The user's
Rust implementation still needs semantic qualification, not merely an ABI
match. Archive batch diagnostics can identify explicitly selected hand bodies
and other failed declarations, but do not recommend new archive adapter
contracts. A fresh archive command with an explicit v1 hand body may also
request `--rust-source-map`: the ordinary emitted v1 map owns the original
archive counterpart, the generated ABI bridges, the exact copied local hand
source and both original archive and manual receipts. `diagnose-rust` can
check this crate using the independently retained map digest and attribute
a Cargo type error to the exact archived declaration and handwritten source.
### Maintain archived v1 hand bodies across compiler regenerations

The same current-runtime, cache-only `GOENV=off` archive command can use
ordinary `--manual-maintain`, optionally with `--rust-source-map` and
an independent `--diagnostics` report for an active initial/regenerated
generation (not candidate mode).
The generated archive origin receipt is part of the complete managed output
ownership ledger. The report schema is explicitly `go2rust-manual-maintenance/archive-v1`;
its manual ABI remains ordinary v1. Older ordinary-only readers reject
this report schema even after the last hand body is promoted. Do not
retag it as ordinary v1. A previous active generation must have that exact current
archive receipt (same authenticated module versions, Go.mod/Go.sum inputs and
selected archive file paths/hashes). Local caller-only Go changes are allowed;
a changed archive selection, module upgrade or local/archive migration needs
a separate explicit requalification. Source, previous generation, new output
and the actual module cache must remain physically disjoint.

Use the ordinary v1 lifecycle with a fresh output at every step:

```sh
# Active hand selection (all following commands use fresh paths).
go2rust translate --backend typed-ir --source . --package . --tests omit --postprocess none \
  --manual-maintain --manual-adapters owned/manual.json --out ../active

# After a local caller-only source revision.
go2rust translate --backend typed-ir --source . --package . --tests omit --postprocess none \
  --manual-maintain --manual-previous ../active --manual-adapters owned/manual.json --out ../regenerated

# Test one original generated body independently of the active hand.
go2rust translate --backend typed-ir --source . --package . --tests omit --postprocess none \
  --manual-maintain --manual-previous ../regenerated --manual-adapters owned/manual.json \
  --manual-candidate 'go.func/v1:example.test/base#Scale' --out ../candidate

# After explicit review/qualification: remove that manifest entry or omit
# the manifest if none remain; do not use the candidate as the active prior.
go2rust translate --backend typed-ir --source . --package . --tests omit --postprocess none \
  --manual-maintain --manual-previous ../regenerated --out ../promoted
```

The candidate and every previous generated directory remain intact; the
original local authored Rust source must still exist unchanged when the
candidate is explicitly promoted. Compiler progress never silently removes
an adapter or modifies Go cache source. Add `--rust-source-map` to any
of these fresh generations to retain the emitted v2 map and exact archived
origin/maintenance receipts in the same acyclic ownership envelope. Pass
the map digest to `diagnose-rust --expected-source-map-sha256` to check the
crate with pinned Cargo and map a real handwritten error back to the stable
archived function ID. An older ordinary-only v2 reader refuses the explicit
archive-v1 report before Cargo. On initial or active regeneration, add
`--diagnostics ../failed.json --diagnostic-scope selected` to collect
independent checked original failures without a partially generated crate.
The report must be physically outside source, new output, previous active
generation and actual module cache. Existing hand owners remain selected;
no new archive adapter ABI or provider grant is inferred from the report.
Expanded manual schemas, candidate-maintenance pre-emit mode, and opaque
provider effects remain separate unqualified contracts here.

For the dedicated native-vs-Rust witness, use
`RG_ORDINARY_ARCHIVE_MANUAL_ONLY=1` with the replay command below and select
`^TestTypedIROrdinaryArchivedSourceReplay$`. It isolates a valid unsupported
selected donor body, a local explicit v1 hand replacement and generated
callers, with original native Go and isolated Go-free Rust debug/release.

## Reproduce the scoped qualification

From a clean ordinary Git checkout of the commit under test, use the repo's
existing Linux/amd64 Go **1.26.3** and Rust/Cargo **1.93.1** toolchain. Use a clone
rather than a linked worktree if Go does not stamp its VCS metadata. No new
workflow is required:

```sh
work=$(mktemp -d)
GOENV=off GOTOOLCHAIN=local CGO_ENABLED=0 go build -buildvcs=true -o "$work/go2rust" .
GOENV=off GOTOOLCHAIN=local CGO_ENABLED=0 \
  RG_ORDINARY_ARCHIVE_CLI="$work/go2rust" \
  RG_ORDINARY_ARCHIVE_EVIDENCE="$work/evidence" \
  go test -tags=rg_ordinary_archive_replay ./internal/compiler -count=1 -run '^TestTypedIR(OrdinaryArchivedSource(Production|Replay)|ArchivedStartupSchedule)$' -v
```

The authored command uses two distinct versioned modules and observes their
variable initialization, explicit `init` functions and command entry. It builds
and runs real native Go and Go-free Rust debug/release. The replay retains process
stdout, stderr and exit status; manifests; and rustc dependency records that name
all generated counterpart files, including the silent package. Go-valid blank
stock imports, including an independent opaque import, remain explicit final
refusals. A separate prepared startup qualification checks an initialized stock-free
archive with an actual main-only `math/bits` operation in the implicit runtime
bootstrap closure (`println` avoids `fmt`'s transitive real `iter` initializer),
plus an unowned blank `math/bits` import. The actual private `iter` startup
action is also qualified with transitive fmt and explicit `slices.SortFunc`
predecessors, including an independent later-sorting archive whose source
initializer runs after the actual native action rather than before the first
dependent main command. The former incomparable source startup becomes a positive
native-vs-Rust test, and a new external-module diamond with a silent package and
import-order twin checks the exact lexical-ready order. New historical
source cases use exactly mapped versioned donors with old and modern
loop-capture semantics, including a donor with no original go directive.
The native compiler's actual implicit `-lang=go1.16` is retained, and a
Go-valid historical panic(nil)/recover witness remains an explicit
translation refusal. The external-process replay
is compiled only with `rg_ordinary_archive_replay` and fails if its required inputs
are absent. The ordinary untagged compiler test checks canonical identity,
replacement refusal, and invalidation after a local or extracted source change. An explicitly requested Darwin/arm64 run with Rust
1.90.0 (`RG_ORDINARY_ARCHIVE_LOCAL_DARWIN=1`) is local feedback only, not this
Linux qualification.
