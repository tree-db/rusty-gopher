# Private byte append in default translation

Go's compiler and runtime may give the same `append` different capacities.
Without the explicit heap profile the translator still does not predict
capacity. It can now translate byte appends where the original program
cannot observe capacity or backing aliasing.

This proof follows one typed local, unnamed `[]byte` variable at a time.
It must start from `make([]byte, ...)` in its declaration or a nil
`var b []byte`, and can receive only a single exact `b = append(b, ...)`
update at each append site. The tail is explicit byte values or an exact
builtin string spread. Remaining uses are builtin `len(b)`, comparison
with nil, and an owned `string(b)` snapshot. There is no prediction about
cap or allocation; Rust copies the admitted raw bytes into private storage,
preserving nil on an empty append, length, and earlier string snapshots.
Non-UTF-8 and embedded NUL bytes stay intact.

A slice view, element access, address, returned slice, header copy,
arbitrary argument, non-self append, or slice spread is not part of this
proof. Neither are captured, deferred, concurrent, goto, or generic bodies.
Unsupported alias, capacity, and conflicting sibling evaluation still
reject instead of guessing. The explicit pinned heap-capacity path is
unchanged and remains the way to observe supported Go capacities.

## Real production gate

Both unchanged Go 1.26.3 `path` production files translate without
`--append-profile`, preserving all eight public functions. The Go
`path.Join` body, not an adapter for Join, thus lowers its two private
byte-buffer appends in place. Existing byte-search and raw-rune adapters are
unchanged. The original Go test table supplies 145 rows of an independent
18,461-row Go/Rust oracle; this is not a claim that the full original Go
test suite translates. The checked prior pinned build stays byte-identical.

[Replay](../../scripts/verify/verify-private-byte-append.sh) verifies stock file hashes,
deterministic no-profile output, three native Rust callers and the entire
oracle in debug and release with Go absent. It also checks private owner
snapshots/nil behavior and atomic refusals for outside-scope programs. A
supplied old compiler additionally checks exact previous default rejection
and byte-identical pinned output.
