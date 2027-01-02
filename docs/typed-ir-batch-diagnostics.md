# Batch function diagnostics (experimental typed IR)

The ordinary translation path still stops at the original compiler
diagnostic. To collect independently checkable function failures in a
single investigation, request a fresh report path outside both the input
module and fresh output directory:

```sh
go2rust translate --backend typed-ir --source ./consumer --package . \
  --tests omit --postprocess none --out ./generated \
  --diagnostics ./failures.json --diagnostic-scope reachable
```

Use `--diagnostic-scope selected` to also try ordinary nongeneric,
receiverless functions in the selected checked local source packages
that are not in the known original demand graph. Selected scope adds an
explicit original declaration root to an independent scratch graph;
it does not claim that the declaration was reached in the original
program. Nothing is added to the ordinary build's graph.

For an existing selected failure report on an ordinary command, optionally
add `--diagnostic-startup-obligations` (with explicit `--package`,
`--tests omit --postprocess none --diagnostic-scope selected`, and no
alternate source, manual, resource, capsule, append or expanded archive
profile). This adds an optional `startup_obligations` field with its own
`go2rust-typed-ir-selected-startup-obligations/v1` schema. Without the
flag, existing report keys, limits and v1 schema are unchanged.
The table records actual selected metadata, checked physical source
import edges, bounded current physical symbol contacts when available,
and only already observed emitted startup spans. Metadata-only or
provisional observations do not prove absence of dynamic demand, own
an import, authorize a startup action, or change original failure.
Checked inherited `os.Stdin`, `os.Stdout` and `os.Stderr` identifiers
are separate source observations, including unentered declarations;
they are not reader/writer flow or startup/provider admission.
On the exact inherited-stream refusal at the first actual archived command
interface inventory attempt, the optional table may also contain a bounded
initial lowered graph observation with physical frames, type/symbol tables,
places and instruction contacts. It is not a completed dynamic graph, stock
preparation, startup action or emitter receipt. No source contact or absence
in that graph admits a stream or proves final dormancy.

On a normal translation refusal, the command retains its original
structured stderr error and exit status. It prints grouped diagnostic
rows to stdout and writes the JSON report exclusively to the requested
new path. It does not create a partial successful Rust project. On a
successful translation, the ordinary fresh output is emitted and no
failure report is created. Ordinary translations with no diagnostic flag
do not do the extra graph/body work.

Each declaration row includes stable checked identity, original file,
line/column, exact original source/region SHA-256, effective Go file
language version, and checked signature. The report distinguishes the existing local IR body checks from actual
Rust body-render refusals. When normal emission stops in a checked function,
the optional report records that exact original declaration / instance /
lexical frame and original refusal. In the first plain ordinary profile with
all source imports checked as generated local packages, the diagnostic pass
also renders each actual bound body separately using a fresh renderer
context. The first replay must match the original normal error exactly;
otherwise additional body claims are discarded. The `emission.bodies` rows
record `direct_emit_failure` or `body_render_checked` (not a Cargo pass).
A mapped error includes its exact source span; a renderer error without
a checked span retains the actual body owner but no invented location.
Additional profiles may provide the original body owner only. Nothing
is published after a normal refusal. These results do not extend manual
replacement eligibility.

The report distinguishes:

- **direct_failure:** an independent actual body/lexical frame lowering
  or local IR verification refusal, with the exact source error and stage.
- **dependency_blocked:** a locally checked body with a proved known
  dependency path to an independently failed original function. This
  is compile-body dependency evidence, not a runtime call trace.
- **local_ir_checked:** a local IR check succeeded; this is not a claim
  that the emitted Rust compiles or that indirect dependencies pass.
- **unprobed:** a declaration/instance not proved in this profile (such as
  an initializer, unobserved generic specialization, or an instance with
  an unproved local nominal type argument), or an incomplete checked graph.
- **not_selected:** not in the known original demand graph in reachable
  scope.
- **manual_selected:** an already explicitly selected checked local
  body adapter, not an attempted original-body probe.

An ordinary command using the compiler's authenticated module-archive
source profile can also request pre-emit diagnostics. Archived declaration
paths retain their checked `@modules/<module>@<version>/...` identity and
exact source hashes. The `archived_source_input` receipt describes the
selected module/Go.sum identity and original local source pins; it is
not a successful executable or a provider grant. Both the report and
generated output must be physically outside the actual module cache.
Manual adapter candidates are deliberately not granted under the archive
profile. Existing explicitly selected v1 hand bodies can be marked
`manual_selected`, without suggesting an automatic new replacement.
The output is an inventory of original source failures, not authorization
to edit cache files. Archive source-map compatibility is available for a
plain ordinary or fresh explicit v1 hand archive command using
`--rust-source-map`: the ordinary emitted v1 map is finalized after the
actual archive source receipt and covers the complete unchanged generated
crate, including the authored local Rust asset and generated ABI bridges
when present. It can be passed to `diagnose-rust` with its exact
caller-pinned map SHA to attribute actual Rust errors to archived source
function IDs and separate handwritten/bridge ownership. The combined
archive maintenance lifecycle holds its authenticated source closure fixed,
retains explicit v1 hand ownership and manages fresh outputs. Its optional
emitted v2 map covers the exact archive receipt and archive-v1 maintenance
report in the same acyclic ownership envelope. The active archive-v1
maintenance profile also supports pre-emit diagnostics on initial or
regenerated commands. The authenticated archive closure and any prior
physical generation are rechecked before retaining independent failure
rows; the report remains outside source, output, prior and actual module
cache. No automatic archive adapter contracts are suggested. Candidate
maintenance retains its separate fresh-output contract. Emitted mapping
and diagnostic reporting grant no new adapter or provider eligibility.

The original normal failure remains visible even when no independent
body accounts for it (e.g. a package/global/initializer/provider error).
A source/type-check failure produces no invented checked declarations.
An absent ordinary source root still reports its original source-stage
failure when the separate report destination is safe and fresh. An
existing symlinked output parent uses the same canonical physical
fresh output directory for diagnostics and ordinary publication; the stricter
maintenance output path must already be canonical.
Unknown/dynamic calls and incomplete coverage are explicitly reported;
the inventory is best effort, not a complete list of everything the
compiler could reject. This first mode excludes test, external/capsule,
append-profile, manual-candidate and later-version maintenance modes.
Existing explicit local v1 function adapters can stay active. Active v1
maintenance can collect failure batches directly during regeneration:

```sh
go2rust translate --backend typed-ir --source ./consumer --package . \
  --tests omit --postprocess none --out ./generated-next \
  --manual-maintain --manual-previous ./generated-old \
  --manual-adapters ./consumer/owned/manual.json \
  --diagnostics ./regeneration-failures.json --diagnostic-scope selected
```

The diagnostic path must also be outside the canonical previous managed
generation. Its exact ownership inventory, original Go source and original
handwritten inputs are checked before and after independent probes. If
maintenance setup itself fails, the original global refusal remains visible;
no unsupported body is invented and no previous output or hand file is
modified. Candidate selection and later maintenance ABIs have no batch
pre-emit support under this profile; the regular maintenance mode itself
remains unchanged.

The `override_candidates` array is an actionable **incomplete** list
of directly refused functions with an actual eligible concrete owner in
the known original demand graph that satisfy the existing checked local
manual ABI shape and pinned ordinary v1 profile. The actual known source
reference census must contain only proved ordinary direct calls. A
selected-only dormant failure, retained function value, deferred/callback
reference, or unsupported profile is not an actionable v1 override;
its checked declaration and independently diagnosed body still appear
in the inventory. Use the stable ID, exact source hash, signature hash
and argument modes when creating or editing a manual manifest. Write
the user-owned Rust implementation yourself and supply its exact path
and hash. No Rust body or hash is fabricated, and no automatic
replacement/admission occurs. Re-run the normal full translation and
qualify it against the original Go behavior.

### Concrete instance and batch ownership details

An actual statically resolved local deferred function or checked direct
Go invocation can be a known compile-body dependency (`direct_defer`,
`direct_go`, or `direct_go_method` for an actual sampled value receiver).
Their evaluated argument calls remain ordinary independent
edges. An indirect or otherwise unproved invocation is not assigned a known
target, and neither deferred nor concurrent use authorizes a manual adapter.
These are compile-time body dependencies, not execution or thread-safety
receipts.

One original method or generic declaration can have multiple observed
concrete instances. When the current checked graph proves their source,
receiver and portable concrete type arguments, the report independently
probes each in a fresh graph. The declaration's `instance_diagnostics`
array preserves every observed concrete identity, type argument display,
status, exact original failure and locally checked dependency evidence.
An instance that includes a function-local nominal type argument is
explicitly unprobed; no unobserved specialization is guessed. The parent
row reports a failure when at least one concrete instance fails, an
all-observed local check when all were independently checked, or an
unprobed result otherwise. A failure in one specialization is not
projected onto every specialization or a different declaration's
transitive dependency path. The legacy declaration-level `probe_eligible`
flag still describes ordinary body-probe eligibility; the manual contract
and `override_candidates` remain the narrower v1 replacement boundary.
The new concrete instance results do not authorize additional overrides.

The optional `override_batch_risks` array flags an existing selected
handwritten body when all of its observed checked direct reference
owners are included in the proposed replacement batch. The entry names
that existing override and the set of candidate IDs owning every such
reference. A combined replacement could remove the last reference and
make the old override unnecessary. Review the manifest in a separate
fresh qualification; keep all original handwritten source. This is
advisory one-hop evidence, not a full reachability proof, an automatic
manifest edit, or a guarantee that the candidate batch compiles.

This implementation rebuilds a fresh checked graph per independent
probe to avoid continuing after a partly mutated compiler state. It is
opt-in on failure while cost/coverage are measured. The separate
Rust diagnostic mode below handles downstream Cargo checks.

### Native formatter-domain diagnostics

Successful local IR lowering does not establish the final native
formatter's argument and returned-value family proof. If its actual
pending direct checked formatter call refuses, `interface_fmt` records
the exact original concrete function, block/instruction, formatter
call span and (where checked) the earlier failing argument producer
span. This is distinct from local lower, Rust emission and Cargo
results; an independently checked formatter site is not a successful
provider or compiled program.

For ordinary current checked local and authenticated archive graphs
without explicit manual, maintenance, resource, testing or capsule
effects, and without separate range-control ownership receipts, disposable
discovery/planner transactions independently reprove the selected graph's actual native formatting sites. The first
normal refusal must reproduce exactly before additional site claims are
retained. `failed_declarations` lists distinct checked function identities
for the detailed sites, without making them automatic replacement candidates.
The original normal refusal and source ownership are preserved;
if an exact original owner, current graph or independent proof is
unavailable, the report stays owner-only or global as appropriate.
The report does not prepare stock providers, publish a partial crate,
invent a replacement contract or claim to batch arbitrary interface and
provider stages.

## Downstream Rust compiler diagnostics

For a freshly generated ordinary executable crate, explicitly ask for
exact physical Rust function ranges at translation time. The input may
include explicitly selected local v1 manual bodies and ordinary or
archived v1 function maintenance (including separate generation,
regeneration and candidate output). The profile still excludes later maintenance ABIs,
test, append, external or capsule profiles, and formatting/fix
postprocessing.

```sh
go2rust translate --backend typed-ir --source ./consumer --package . \
  --tests omit --postprocess none --rust-source-map --out ./generated
go2rust diagnose-rust --generated ./generated --report ./rust-check.json
```

For a maintained crate, keep the same function-level manifest and
regeneration options, and add the map flag:

```sh
go2rust translate --backend typed-ir --source ./consumer --package . \
  --tests omit --postprocess none --manual-maintain \
  --manual-adapters ./consumer/owned/manual.json --manual-previous ./prior \
  --rust-source-map --out ./next
go2rust diagnose-rust --generated ./next --report ./next-rust-check.json
```

An emitted maintained crate uses `go2rust-rust-source-map/v2`, with
`scope: emitted`, to distinguish its complete outer ownership envelope.
Ordinary emitted maps and the legacy derived hand-only map remain v1.
An older v1-only reader deliberately refuses v2 before Cargo; rolling
back that reader independently requires restoring a compatible reader
to diagnose a v2 crate. Older ordinary-only v2 readers also refuse the
explicit archive-v1 maintenance report before Cargo. The current reader
requires the exact archive receipt and checks its original source roster
against the archived counterpart hashes; it does not reauthenticate the
module cache or broaden source/provider authority. If an older hand-only reader is necessary,
regenerate a separate fresh maintenance output without `--rust-source-map`
using the same original hand manifest. Never delete or retag an existing
artifact's ledgers to force compatibility.

The source map and maintenance ownership ledger are deliberately
acyclic. The map records the final maintenance report and every other
generated member except itself and the outer ownership marker. The outer
marker includes exactly those same rows plus the actual source-map
digest. Diagnosis requires the exact reconstructed outer ledger and
physical bytes. A missing or edited marker refuses before Cargo rather
than weakening the source map or falling back to a legacy receipt.
Generated candidate bodies remain candidates; neither mapping nor a
successful Cargo check replaces, removes, or promotes handwritten code.

The second command is an explicit check of a generated ordinary crate;
it launches pinned local Cargo and Rust 1.93.1 in a fresh isolated build
home/target, offline and locked, without running the application or Go.
It requires a fresh external report path and complete immutable generated
file ownership. Cargo checks a private, byte-exact, read-only snapshot,
not the live generated directory or its surrounding Cargo workspace.
The report records the original project and the actual checked snapshot;
both are checked for exact local byte consistency before and after checking. The Cargo package
identity is bound by actual metadata of that isolated snapshot.
The report preserves full raw Cargo stdout and stderr, process status,
and each structured diagnostic and its primary/secondary spans. A failed
or incomplete check exits nonzero and still retains its report.

Only exact validated physical primary spans map back to a stable checked
source declaration. Generated original body, generated ABI bridge and
handwritten adapter source are distinct ownership roles, even for the
same declaration. A hand Rust type error is not an invitation to replace
that override. Synthetic, cross-boundary, macro-expanded, unproved and
unmapped spans remain explicit; child/secondary spans are context, not
independent primary attribution. A changed or malformed map never
silently falls back to guesses. For an older active v1 maintenance crate
that has no source map, exact existing ownership and manual receipts can
establish only the handwritten snapshots and generated wrappers; ordinary
body ranges remain unmapped. No arbitrary dependency/build-script or
whole-backend diagnostic-completeness claim is made.

### Independently pinned source-map receipts

Local consistency alone cannot detect a changed generated file accompanied by
coherently edited ownership hashes and ranges. At translation time, keep the
source-map SHA256 separately from the generated tree, for example:

```sh
sha256sum ./generated/go2rust-rust-source-map.json > ./translation-map.sha256
go2rust diagnose-rust --generated ./generated --report ./rust-check-pinned.json \
  --expected-source-map-sha256 "$(cut -d ' ' -f1 ./translation-map.sha256)"
```

Keep the expected digest independently from the generated output and do not
recompute it from an output after an untrusted change. The report records
`source_map_sha256`, `expected_source_map_sha256` and `map_integrity`.
A mismatch exits 2 in source custody, before staging or starting any Cargo
process, and exposes no source map for attribution. Without a pin, the
report explicitly reports `local_consistency_only`. A matching caller pin
of an emitted receipt reports `caller_pinned_emitted`; it does not authenticate
where the caller actually got the expected digest. A legacy manual-only map
can also be pinned using its separately retained derived receipt digest
(the previous report's `source_map_sha256`), but explicitly reports
`caller_pinned_legacy_derived` and is never upgraded to emitted body ownership.
