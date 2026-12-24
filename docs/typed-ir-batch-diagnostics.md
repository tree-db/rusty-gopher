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

On a normal translation refusal, the command retains its original
structured stderr error and exit status. It prints grouped diagnostic
rows to stdout and writes the JSON report exclusively to the requested
new path. It does not create a partial successful Rust project. On a
successful translation, the ordinary fresh output is emitted and no
failure report is created. Ordinary translations with no diagnostic flag
do not do the extra graph/body work.

Each declaration row includes stable checked identity, original file,
line/column, exact original source/region SHA-256, effective Go file
language version, and checked signature. The report distinguishes:

- **direct_failure:** an independent actual body/lexical frame lowering
  or local IR verification refusal, with the exact source error and stage.
- **dependency_blocked:** a locally checked body with a proved known
  dependency path to an independently failed original function. This
  is compile-body dependency evidence, not a runtime call trace.
- **local_ir_checked:** a local IR check succeeded; this is not a claim
  that the emitted Rust compiles or that indirect dependencies pass.
- **unprobed:** methods, generics, initializers or other declarations not
  proved in this first body profile, or an incomplete checked graph.
- **not_selected:** not in the known original demand graph in reachable
  scope.
- **manual_selected:** an already explicitly selected checked local
  body adapter, not an attempted original-body probe.

The original normal failure remains visible even when no independent
body accounts for it (e.g. a package/global/initializer/provider error).
A source/type-check failure produces no invented checked declarations.
An absent ordinary source root still reports its original source-stage
failure when the separate report destination is safe and fresh. An
existing symlinked output parent uses the same canonical physical
fresh output directory for diagnostics and ordinary publication.
Unknown/dynamic calls and incomplete coverage are explicitly reported;
the inventory is best effort, not a complete list of everything the
compiler could reject. This first mode excludes test, external/capsule,
append-profile and maintenance modes. Existing explicit local v1
function adapters can stay active.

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

This implementation rebuilds a fresh checked graph per independent
probe to avoid continuing after a partly mutated compiler state. It is
opt-in on failure while cost/coverage are measured. This report does
not yet map downstream Cargo compiler diagnostics back to Go functions.
