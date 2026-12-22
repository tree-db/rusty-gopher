# String range assigning to a map index (#584)

The pinned Go 1.26.3 original is [test/fixedbugs/issue9691.go](https://github.com/golang/go/blob/2dc996f71b0ebafb77e64433e58333e049488a3c/test/fixedbugs/issue9691.go).
It uses a map index as a range destination and subsequently mutates the byte
slice that supplied the string key. Main `0d8ee344` passes stock testdir and
direct Go but refuses unchanged line 15:6 before producing Rust. This
standalone nested original does not change any frozen testdir denominator.
It does not resolve the mixed returned-channel graph in #578.

The admitted shape is an ordinary, non-generic string range over a stable
local or constant. Exactly one destination is an indexed local, unnamed map.
Any companion destination is a plain local of the exact iteration type
(`int` offset or `rune` value), or blank. Keys are simple builtin int/string
local reads, constants, or owning conversions from a plain local byte slice.
Effectful keys, two indexed targets, pointer targets, and other collection
ranges remain outside this arm. Every iteration snapshots the old map handle
and key before writes; the range operand itself is evaluated once.

Replay on Linux/amd64/v1, Go 1.26.3, Rust 1.93.1:
```sh
w=$(mktemp -d)
CGO_ENABLED=0 GOAMD64=v1 go build -p 2 -trimpath -buildvcs=false -o "$w/go2rust" .
python3 -IB scripts/verify/official-map-range/verify.py \
  "$w/go2rust" "$(git rev-parse HEAD)" "$w/receipt"
```

Gate: exact stock Go testdir, direct Go, Go-free Rust debug/release, mapped
Rust leaf linked and poison-tested in both profiles. Independent controls
cover old-index ordering, UTF-8 byte offsets, rebinding the source string,
alias-visible stores, immutable copied keys, and zero iterations. On a
nonempty range with a nil map, the normal `Map::put` path must panic at the
write before the loop body. The panic control checks reason and observable
order, not identical exit codes, backtraces or source locations. All synthetic
controls remain separate from the one original program.
