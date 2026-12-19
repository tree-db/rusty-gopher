# Go-Glob: original units and byte-string replay

Both original Go files from [Go-Glob at `51a8f68`](https://github.com/ryanuber/go-glob/tree/51a8f68e6c24dc43f1e371749c89a267de4ebc53)
translate file-for-file into a standalone [Rust crate](../../generated/go-glob).
It retains the unchanged algorithm, not a Rust rewrite of glob matching.
All four original unit roots pass in Go and native Rust debug and release.
Those units include patterns with one million wildcard characters.
The original `BenchmarkGlob` is explicitly excluded by `unit-examples`; no
performance comparison is claimed.

```sh
./scripts/verify/verify-go-glob.sh
```

The verifier uses Go 1.26.3 linux/amd64 v1 and Rust 1.93.1. It checks the
[complete original Go input](../../upstream/go-glob-51a8f68), all five vendored
blob contents, exact Go and Rust test identities, and two translations against
the tracked Rust tree. Rust runs offline and without Go on PATH.

## What the compiler now maps

- Genuine direct `strings.HasSuffix(string, string)` calls use Rust’s
  byte-slice `ends_with`. They do not assume that Go strings are UTF-8.
- Genuine direct `strings.Split(string, string)` calls use native byte
  windows and shared immutable string views. They preserve leading,
  trailing and consecutive separators. For an empty separator, the
  result is one field per Go UTF-8 decoding unit, preserving each original
  byte for malformed units. The result is a non-nil Go slice even with
  no fields, and exposes the exact Go capacity.
- An import alias is fine. Function values, unsupported operand ordering
  and unmodeled string-to-byte capacity still fail before publishing.
  The adapter does not port the Go `strings` package.

The independent corpus compares **28,449 records in each Rust profile**:
24,336 binary-safe `Glob` comparisons and 4,113 direct `Split` /
`HasSuffix` cases, checking raw data, nil, slice length and capacity.
A forced suffix-to-prefix mutation must disagree. Six valid-Go cases verify atomic rejection. Two isolate the graph-level
order fence when the only adapter call is in a statically skipped operand;
Go's observed prior write on a divide panic is checked explicitly. A
constant-folded array length containing unused closures, in contrast,
remains admissible and emits no native adapter.

Git tree `d4ddcb68faef5f526a7c49fc9b678454240f74c7`; the only uncopied file
is the [upstream README](https://github.com/ryanuber/go-glob/blob/51a8f68e6c24dc43f1e371749c89a267de4ebc53/README.md)
(blob `48f7fcb05a4437c24da687c7e5b725fd0d29f25f`), which is not a build input.
The two unchanged Go blobs are:
`glob.go` `e67db3be183f75c09bda284b21123a1c6d0138f3`,
`glob_test.go` `fa4edee2bb8565dcdf6d61efa3a5762d854c038c`.
The original [MIT license](../../upstream/go-glob-51a8f68/LICENSE) is included.

## Shared runtime ownership

A Rust crate may use both string and byte partition operations. The
generator defines the common byte-window helper once for its first
requester: search and string split, Cut, or byte split and replacement.
No helper is emitted if none of those operations is present.

Run `./scripts/verify/verify-byte-window-sharing.sh` to exercise separate mixed
`strings.Split` plus `bytes.Split` and `strings.Split` plus `bytes.Replace`
crates, and a byte-only control. Each compares 4,115 results to Go
in both Go-free Rust profiles, checking malformed bytes, empty and nil
inputs, field contents, and exact slice lengths and capacities.
