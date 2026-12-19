# Direct standard slices.All and slices.Values ranges

Rusty Gopher recognizes only typed calls to the actual standard producer
directly in a range expression. A regular call to the returned iterator,
returning or storing a Seq/Seq2, assignment to preexisting range binders,
and arbitrary callbacks are outside this surface. Input is an unnamed
slice of builtin int or string. Values additionally accepts an anonymous
plain scalar row, optionally containing one flat scalar test-local record,
only directly inside a selected `*testing.T` unit body. Referent-bearing test
fields and all production records remain outside this adapter.

The compiler captures the Go slice header once. All yields its original
ascending index and value, Values directly yields the value, Backward
retains its existing descending index and value. This is a loop lowering,
not a new closure runtime. One value is cloned per used iteration, with
no borrow across the body and no whole-slice copy. Graph-level order and
capacity checks remain in force, and the profile pins Go 1.26.3 linux/amd64
producer/declaration source bytes. The opt-in call ledger marks only actual
emitted standard sites.

## Reproduction

Pass an existing compiler, the pinned toolchains and (for the first
command) a read-only checkout of [kwj/project-euler at 2c3ab97f](
https://github.com/kwj/project-euler/tree/2c3ab97f3a99e68974d5c6ceec8cb6d7b02dbfb9).
The script verifies the full package inventories, all pinned Go source
hashes, Go originals, manifests, attempted sites, deterministic output,
and native debug/release with Go off PATH. Set `RG_EULER_KEEP_WORK=1`
to retain the pristine generated crates and all logs.

```sh
bash oracle/slices-forward-range/qualify-euler.sh /path/to/go2rust /path/to/project-euler
bash oracle/slices-forward-range/qualify-controls.sh /path/to/go2rust
```

Package targets are full unchanged production p0031, p0076 and p0078.
Only p0078's entire original unit file is a native test target; p0031/p0076
unit rows also need a separate local record containing a []int field.
The unchanged stock slices package and arbitrary iterator values are
not coverage claims from this feature.

The [three complete generated Euler crates](../../generated/euler-forward) and
[licensed pinned input slice](../../upstream/project-euler-forward) are also in this
repository. The replay accepts that input directory in place of a full
upstream checkout. See the snapshot README for checksums and exact coverage.
