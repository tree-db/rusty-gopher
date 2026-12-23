# Generic typed IR compiler (experimental, issue #802)

The new route is a separate compiler backend, not a collection of package
recognizers. Existing translations remain on the legacy default route.

```sh
go2rust translate --backend typed-ir --source ./my-module --package . \
  --tests omit --out ./new-rust-directory --postprocess none
cd ./new-rust-directory
cargo build --locked --offline
```

Go's package selection, parser, type checker, object identities and source
positions are the front end. The typed intermediate representation has
explicit values, captured places, operations, and control-flow terminators.
A validation pass checks source identity, type/arity of storage and returns,
and dominance of value definitions before Rust emission. The Rust backend
consumes those semantic operations and never invokes the legacy emitter
on refusal.

The first executable slice is ordinary scalar control/data flow, including
local and zero-initialized package storage, direct calls and simple
non-capturing function values, multi-return, parallel assignment, basic
integer and boolean operations, raw byte strings, conditionals, loops,
integer range, switch and builtin print/println. Rust emission uses a
general CFG dispatch; structured readable reconstruction is a future
backend transformation, not an admission rule.

Initial restrictions are intentionally explicit: one canonical local main module
(uncompiled external source dependencies, local overlays and alternate module
files refuse, rather than
reading a different module or disk snapshot); no translated tests,
nonzero package initializers or init functions, foreign code, embedded
data, concurrency, general pointer/slice/map/struct memory, interfaces,
generic instantiation, captures, defer/recover, or direct external standard library imports (even a blank
import can execute package initialization). Floating-point conversions/formatting and logical panic handling are
not yet complete. The first differential gate checks successful ordinary
commands only. Go leaves some plain operand-read ordering unspecified;
byte-for-byte process comparisons exercise the pinned Go implementation,
not a claim that unspecified evaluation choices are universally identical. An unsupported semantic operation fails before publication;
there is no silent substitution, alternate AST-specific emitter or fallback.

Generated `go2rust-manifest.json` records each selected physical source hash
and its Rust counterpart. Each source file is rendered separately.
`go2rust-typed-ir.json` records the backend, selected files/functions,
blocks/operations and an explicit no-legacy-fallback receipt. The generic
differential runner copies all regular files in the selected local module
(excluding VCS metadata), records their paths and hashes in the supplied
evidence directory, and checks that one isolated physical snapshot throughout
the replay. The standard CI artifact retains only proof receipts and generated
counterparts, not the copied source directory. Select a module directory that
contains the intended replay inputs. It then compares actual Go and Go-free Rust debug/release
stdout, stderr and exit status and checks direct Rust source dependency
receipts. It accepts arbitrary local command module paths, with no
compiler-side fixture matching:

```sh
python3 scripts/verify/verify-typed-ir.py --binary ./go2rust \
  --source ./my-module --package . --evidence ./new-evidence
```
