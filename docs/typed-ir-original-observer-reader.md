# Original TreeDB reader: maintained observer-only Go-to-Rust hybrid

This route translates checked original Go caller and selected startup/method
bodies while retaining separately owned Rust implementations of bounded
storage operations. It is an explicitly requested **observer-only** runnable
experiment, not a universal original Go startup, storage-format or dependency
equivalence claim. The compiler refuses unsupported active effects; unentered
original startup stays named as **NOT EXECUTED**.

## What is actually qualified

The original source is TreeDB commit
`2981ed978647a4c197912596e2581eec663cd9fd` under its pinned
Go 1.26.3 Linux/amd64 archive profile. The authentic original Go native reader
(reference run retained as artifact `17847394750`) produced 4,405 stderr rows,
2,013,481 bytes, SHA-256
`ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363`,
and empty stdout. The frozen 597-live-key database contains 11 files and 4
directories; 149 live values are nonnil empty values.

The historical bounded observer-only baseline and its actual caller-only
regeneration both compiled and ran detached Go-free Rust debug/release.
Both produced the full byte-exact retained Go transcript and independently
verified the per-item reference: point Get/Has of all 597 live keys, seven
misses, full forward and reverse scans, 199-key prefix scans in both
directions, checksum-on/off profiles, close and closed-API observations.
Both left the frozen database files and directory census unchanged.

| Evidence | Baseline | Caller-only regeneration |
|---|---|---|
| Exact source commit | `0d1e4880ae3b97cad733a9eab06f7e4cae0f21e2` | `18b49f9169e8928d09978480b63164c3e49f7b84` |
| Actual source artifact | `17878070968` | `17879099916` |
| Actual Go-free runtime artifact | `17878181943` | `17879033524` |
| Physical emitted crate | 179 files, 172 Rust | 180 files, 172 Rust |
| Actual checked source census | 387 rows | 387 rows |
| Selected hand declarations | 13 | 13 exact stable |
| User-owned hand/startup assets | 10 | all 10 physically identical |
| Selected generated original startup | 266 roots | same 266 |
| Original source roots not executed | 126 | same 126 |
| Original opaque owners not executed | 114 | same 114 |

The real caller-only revision adds and discards a local integer marker in the
original `main` body. It changes the Go caller from 3,919 to 3,981 bytes and
the original mapped generated counterpart
`src/go/cmd/readonly_full_probe/main.rs` from SHA
`dd0ca534a781dbb1877cbfaddbe36d6e631e78934039fd1702efc3d5b2498697`
to
`ed641fc1f05c9a17056f55eba888f422c5d83f5a83c3aa97488412c5b35b5347`.
The handwritten source/ABI/state contracts are stable and all hand bytes
are identical. The previous actual output remains immutable; regeneration
has a new source/ownership/physical receipt and no implicit promotion. This
is function-level ownership, not an edit of generated Rust.

The baseline source archive SHA is
`c8e6eb4ec86ea136950bd14b71fdd22c23f01390bc8f55633a284e5bddbb969b`;
its runtime archive SHA is
`e06bc0b291d4c8a29b085d495da4f7878878676aa027bfe8a9562cd1e95caa8e`.
The regenerated source archive SHA is
`776e5b2b3f918f2a64c822987d65ed86c41e388ce5c2d58c977e58d40638d10b`;
its runtime archive SHA is
`564d95455444677f3baf58ecbf09828facfe9b6027f8932281ca1c4d24826efb`.
These immutable historical artifacts and run receipts are not a claim that
a newer integrated compiler has already been qualified.

## Projected Has: historical independently qualified source and runtime

The separate projected-methods experiment qualified original
`readonly.DB.Has` and `internal/tree.Tree.Has` in actual generated Rust,
with an explicit checked raw `Tree.GetEntry` field-only lower provider.
The higher-level hand-written bool Has implementation is removed from
that experiment's effective hand assets; the lower provider returns a
real stored Flags/revision observation or a structurally proven missing
key. It does not fabricate a full Go leaf record or treat a stored
tombstone as a failed lookup. The generated original method owns the
nil, error-identity, and Flags logic.

The exact isolated qualification [#1102](https://github.com/tree-db/rusty-gopher/pull/1102)
ran at commit `a51345f49870b0d8468a5b592ab556dc8ef8eab5`.
Its independently verified historical source artifact is `17887180315`
(SHA-256 `e046b30dcfaf0a47e0c98fd1aad972cf409eb6882e9e13604ca35e53a70ca436`),
and its actual Go-free runtime artifact is `17886568057`
(SHA-256 `24c97bec55b2feb33aa197037ecab895b3b78fabcd8580ab8959bbd235abe160`).

| Exact historical projection qualification | Result |
|---|---|
| Generated original declarations | 12, up from 10 (DB.Has and Tree.Has) |
| Ordinary checked hand wrappers | 12, down from 13 |
| Separate raw lower hand boundary | 1 (GetEntry Flags projection); total logical hand boundaries remain 13 |
| Physical emitted crate | 178 files, 171 Rust |
| Separately owned hand/startup assets | 10; only reader and hand operations changed, other 8 byte-identical |
| Actual frozen user-root lower tests | 8 found and 8 missing across both checksum modes; one selected leaf record per lookup, no user value-record read |
| New Go-free debug and release applications | Each full 4,405-line, 2,013,481-byte retained native transcript, empty stdout, byte-exact database census |

The new provider rejects unproved nonmissing source error/host-format
equivalence instead of silently returning a miss. The frozen public
user-root qualification does **not** establish an actual persisted
tombstone on that root; raw tombstone Flags were covered by the separate
neutral projection control. Any authentic auxiliary stored-tombstone
component uses a distinct root identity and does not relabel the public
user root.

The maintained projected input assets live separately under
`testdata/typed_ir/treedb_readonly_original_projected_methods/`.
The clean integration qualifier
`scripts/verify/qualify-treedb-original-projected-has-maintained.py`
uses the actual ten corrected qualified input files, immutable prior
emitted source and prior runtime evidence. It builds the current integrated
compiler, emits a fresh candidate, and compares all nonreceipt physical
source bytes and stable checked source/hand ABI contracts. If those
physical sources differ, it records the exact differences and refuses
the equivalence claim. It does not execute the previous native or Rust
applications, their provider tests, or any current runtime merely to
repeat a previously verified workload. The historical runtime evidence
above is not a claim that the current integrated source-only gate has
already passed.

## Source ownership and replay

The maintained compiler accepts the explicit observer-only source/ABI
manifest, the checked original source archive, and the separate typed
handwritten resource descriptors. The observer-only regeneration request
additionally identifies the immutable previous output directory and exact
trusted previous primary/ownership SHA-256 pins, historical/current caller
source identity and explicitly changed generated declaration IDs. Compilation
rederives the actual current source, checked body/ABI, active observer
graph, generated source and all physical ownership rows. The prior output
is read-only evidence, never a place to write the next output.

The maintained fixture inputs live under
`testdata/typed_ir/treedb_readonly_original_owned_hybrid/` and the two
`testdata/typed_ir/archived_startup_*_host/` source directories. The
existing frozen original reader, storage decoder and native-transcript
checker fixtures remain separate. The original 13 hand operation
declarations include Open/Get/Has, iterator factories and lifecycle,
and concrete cursor operations; an included method-set declaration is
not a claim that every method was dynamically observed (Seek is not
directly exercised by the historical full reader). Unknown source error,
remote/WAL/version/layout/alias behavior outside this checked profile
remains explicit.

The integration qualification workflow
`.github/workflows/treedb-original-observer-maintained.yml` invokes a
fresh integrated compiler against the exact retained revised caller and
selected archive inputs. The source qualifier
`scripts/verify/qualify-treedb-original-observer-maintained.py`
authenticates historical archive bytes, selected export/source custody,
both prior actual crates and prior executed ELFs, then builds the new
compiler and emits a fresh revised crate. It does not execute the old
or revised Go application, repeat the previous source author, regenerate
the historical native reference, or execute either prior Rust binary.

The separate runtime verifier
`scripts/verify/verify-treedb-original-observer-only-rust.py` builds the
fresh emitted Rust binary target for debug and release using the exact
retained offline dependency closure. It supplies only the binary path as
argv, the frozen database as cwd, and an isolated Go-free environment.
The full previous native transcript and writer reference are compared
externally by the verifier; neither is input to the application.
Both runtime profiles must preserve the exact frozen database census.

The historical qualification workflows are preserved by their immutable
commits; their PR-specific guards are not normal main-CI proof. This new
integration qualification is separately guarded to the exact prospective
source/compiler, current normal compiler gate, and reviewed integration
branch, and emits independent current proof artifacts.

Historical original archive acquisition is fail-closed. Maintainer-only
durable evidence retention is partial; no suspected secret or unverified
archive is copied, and no public raw source archive or product release is
implied. Repeating source compilation after expiring source/cache artifacts
requires independently verified coextensive original source/module/SDK
custody or an explicitly qualified source rebind. Actual emitted source and
runtime evidence can be independently authenticated without replaying the
old native baseline.
