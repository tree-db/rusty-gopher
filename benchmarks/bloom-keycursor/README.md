# Read-only byte cursors: LevelDB filter lookup

The production Go source advances a private slice header through a key. Previously the generated Rust repeatedly constructed shared-owner slice headers and independently reborrowed for individual reads. The compiler now proves when an entire scalar function can hold one read-only borrow and advance a local Rust slice instead. The arithmetic, tail handling, filter logic and public API are unchanged. This is a benchmark of one library lookup, not a whole database, alternate algorithm or index speed claim.

**Scope.** The typed AST must prove one byte-slice parameter, one scalar result and a cursor loop. The slice may be read at constant offsets, used with len and advanced by a positive constant suffix. Explicit cap/nil checks, writes, escaping aliases, other slice shapes, calls, globals, deferred work and mutable indices block the shortcut. Out-of-bounds access still traps with the original runtime's message and literal panic payload. A separate synthetic replay includes nil, zero length, tails, shifted starts, spare capacity, underlying sentinel bytes, external mutations visible to aliases and writable/cap-observing fallbacks. Against 88 tracked generated manifests on the parent tree, 147 distinct production input digests were checked; only the Bloom cursor function has even the requisite function-signature/loop shape. Both orphaned external-example producers are the original verifier's one-line package declarations.

**Workload.** Upstream golang/leveldb at `259d9253d71996b7778a3efb4144fe4892342b18`, one hashed source snapshot shared by native Go and both compilers. Each key width uses 256 precomputed keys and a ten-bit-per-key filter built over the first 128 outside timing. At zero width all keys equal; the nonempty cycle queries inserted and not-inserted keys (not all nonmembers must return false). The lookup receives matched windows with a one-byte starting offset, no spare capacity and a sentinel past the end. One pinned CPU, Go 1.26.3, Rust 1.93.1 release, nine timed rounds and three independent allocation-count rounds. Every lane produced the same observable result. Allocator events were zero in **all** tested cases for Go, before and after: this removes per-step bookkeeping, not heap allocations.

| Key bytes | Go ns/lookup | Generated before → after ns/lookup | Median paired after/before | After faster |
|---:|---:|---:|---:|---:|
|0|75.1|98.3 → 101.5|1.073|4/9|
|4|30.6|86.5 → 44.8|0.482|9/9|
|16|29.2|165.1 → 48.9|0.284|9/9|
|64|82.5|538.7 → 78.4|0.157|9/9|
|255|284.9|2,065 → 263|0.127|9/9|
|1,024|1,173.7|8,105 → 873|0.114|9/9|

The empty key does not traverse any chunks. Its median got slightly **worse**, with mixed rounds; we do not claim an empty-input win or native parity in general. The final measured compiler uses a literal panic payload on invalid windows, like the previous runtime. The checked-in rows correspond to that final version, not the earlier scratch upper bound or a different panic encoding.

```sh
python3 benchmarks/bloom-keycursor/run.py --before /absolute/base-compiler --after /absolute/new-compiler --out /new/directory --rounds 9
python3 -IB benchmarks/tools/check_paired.py --app-plan benchmarks/bloom-keycursor/verification-plan.json --paired-effects benchmarks/bloom-keycursor/recorded
bash benchmarks/bloom-keycursor/verify-cursor.sh /absolute/new-compiler
BLOOM_COMPILER=/absolute/new-compiler bash verify-leveldb-bloom.sh
```

Compiler tests and vet pass for the compiler package (`go test .`, `go vet .`). Three original package tests pass in Go and Go-free Rust debug/release; 4,096 filter records and 16,417 cast/header cases match, with refusal and mutation controls. The new focused replay matches 1,177 records per Rust profile. The repository's standalone oracle fixture is not an importable subpackage of the compiler module; use its dedicated verifier, rather than treating a recursive `go test ./...` result as compiler or corpus coverage.
