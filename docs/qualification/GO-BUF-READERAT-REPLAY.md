# Stateful `avvmoto/buf-readerat` replay

The complete unchanged [upstream Git tree at a17c8cb](https://github.com/avvmoto/buf-readerat/tree/a17c8cb89270182cddc7633ee61c5512292025bb)
has a buffered random-access reader with constructor-owned `io.ReaderAt`,
mutable byte storage, cache offsets and length, and a retained short-read
error. This is a stateful I/O wrapper, not a digest function or a manually
ported replacement. The compiler emits the one whole production file on its
normal CLI. The two original test files have their own generated counterparts.

Go runs the complete original package suite. For Rust, the verifier runs all
three original internal unit tests (`TestNew`, `TestReadAtAndRenewCache`,
`TestReadAt`) in one scoped translation and the unchanged external stdout
`ExampleBufReaderAt_readAt` in an explicit example-only translation. The unit
source view omits just the external example file; no test or production text
is edited. This avoids claiming general mixed-package test selection:
the example's original `log.Fatal` is supported in example mode. There is
no original benchmark in this pin.

## Narrow compiler support used here

- A named record may own an exact `io.ReaderAt` field, set at construction.
  This uses the already-emitted native opaque offset-reader handle, including
  the nil interface distinction; `ReadAt` uses the original byte window.
  It does not add arbitrary interface lowering, field rebinding, generic field
  promotion, local ReaderAt boxing, or unsound shared-reference stores.
- A narrowly proved getter can sit beside a direct read of the **same**
  receiver. Both operands must be effect-free integer expressions using
  resolved direct fields and acyclic direct pointer getters. Each getter
  has one return. No arbitrary call, bounds trap, mutable alias or separate
  nullable receiver is discharged by the proof; division must have a
  constant nonzero divisor or a divisor that itself necessarily first reads
  that receiver. Without those requirements the existing order checks still
  refuse the graph. Rust remains free to evaluate two side-effect-free
  expressions in its normal order when the only possible nil trap is on the
  same receiver. A proved pair remains admitted inside ordinary wrapper
  calls. The enclosing sibling checks keep the raw trap and memory-read
  facts, so an independent outer operand can still force refusal. The
  ReaderAt-specific checks share a nested visit set and reuse typed
  operand/pair results per function body. A blank type declaration emits
  no field and does not activate these graph checks.
- A direct dynamic string-to-byte conversion going into the typed
  `bytes.NewReader` constructor is contents-only on this admitted ReaderAt
  graph. The supported reader methods cannot reveal the saved buffer's
  capacity. Other dynamic byte conversions still use the capacity guard;
  the wider `WriterTo` surface is not added.
- The getter proof recognizes only the bare typed `len` and `cap` calls
  actually emitted by the builtin dispatcher. A parenthesized builtin
  that would fall into ordinary call emission is refused before output
  anywhere in this newly admitted graph. Parenthesized **methods** still
  work, as do bare builtins on parenthesized receivers and Go-folded
  constants. The separate positive fixture runs these forms in Rust.
- A potentially nil pointer dereference used to obtain the ReaderAt
  method receiver cannot compete with an independent bounds/division or
  other trap in its arguments. The two direct same-owner fields used by
  the original refill can only fail at the same nil owner and remain
  supported. Explicitly staged receivers/arguments and a plain nil
  interface keep their source behavior. The directed replay checks both
  actual Go trap payloads with optimization on and with fixture inlining
  off (then atomic rejection), and independently compares positive
  Rust/Go rows for a staged bounds trap, nil interface after an argument
  writes, and same-owner fields with live writes and nil handling.

## Exact replay

`./scripts/verify/verify-buf-readerat.sh` (or provide a built `go2rust` path as its first
argument) needs Go 1.26.3 linux/amd64, Rust 1.93.1, Python 3 and the normal
offline linker tools. The original source is frozen before verification;
the script checks every Git blob and reconstructs the canonical tree,
regenerates and byte-compares all three scopes, then checks file mappings.
The Go oracle uses the explicit `go1.26.3-linux-amd64-v1-heap` profile.
Native Rust debug/release run offline without Go or the original source
in their build environment.

Two deterministically generated independent workload tapes (4,096 reads
each) exercise repeated offsets, live backing mutations between reads,
cache boundaries/refill, bypass paths, section bounds, short reads,
end-of-file, equal-message distinct error values, negative and extreme
offsets, and retained error behavior. Each compared row records the full
destination including untouched sentinels, result bytes/count, error
identity or exact message, panic occurrence (not panic payload), and the
underlying callback count/order checksum. The independent calling glue in
Rust uses the native `ReaderAt::from_fn` to record the exact downstream
request chronology; it is not a claim that arbitrary Go callback adapters
transpile. A cached-copy result mutation must fail the unchanged
`TestReadAt`; the eighteen legal Go refusal controls each require status 2,
a scoped diagnostic and no partial output.

Set `READERAT_REPLAY_OUT=/new/dir` to save the verified upstream snapshot,
all generated Rust source crates and their file mappings, the complete
independent drivers, and the proof logs and result rows. The directory
must not already exist. These are correctness tests, not performance,
Go runtime compatibility outside this profile, or general thread safety.
