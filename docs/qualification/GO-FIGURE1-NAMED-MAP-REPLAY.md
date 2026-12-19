# Defined Go map types and value methods

The compiler now lowers definitions such as `type Intervals map[int]int`.
The Go checker still decides which concrete value method a call targets.
Rust uses the existing shared map handle and emits separate methods for
different Go type identities. Same-shape casts share this handle and
preserve nilness. No copying or new map runtime is required.

The supported shape is an ordinary defined package-scope map with exact
builtin scalar keys and values already modeled by the existing runtime.
This does not add support for floating keys, nested named maps, pointer
receivers or package-global named map initialization. It does not promise
Go's randomized iteration order. The runtime uses an initial canonical key
order and fetches the live values, as for unnamed maps. The new graph
receives the established effect/trap and dynamic-byte-capacity checks.

The replay uses the complete unchanged upstream tree of
[Figure1/go-intervals at `0109751545d5e`](https://github.com/Figure1/go-intervals/tree/0109751545d5e1e2b2a1d7eced892b2c7632b8c1).
The verifier reconstructs its Git tree identity from all five original
blobs. Upstream has no `go.mod`, so the verifier adds a separate module file
to its scratch copy. The two unchanged production Go files generate two
Rust counterparts. Both debug and release match 17,524 Go observations
of inserts, deletes, membership, overlap, exact map state, nil behavior,
large signed endpoint arithmetic and alias preservation. A dropped-write
mutant differs even after removing the nil-control row. A separate
Go/Rust probe checks two types with identical map shapes and distinct value
methods, plus casts through the ordinary map type.

All four original interval tests run unmodified and pass in Go. **No
original interval test is claimed in native Rust.** The original file has
a benchmark-only `math/rand` import, whose initialization is outside the
existing init-free import omission proof. An isolated diagnostic-only
copy without the benchmark import advances to test tables containing
nested map values. The replay does not change the original tests to
work around either blocker. The independent native driver uses all six
public production operations, not a rewrite of the interval algorithm.

Run `./scripts/verify/verify-figure1-named-map.sh [compiler]` using Go 1.26.3
Linux/amd64 and Rust 1.93.1. The pinned append-capacity profile is used by
the package's temporary deletion list. Set `FIGURE1_ARCHIVE` to a new
directory to save the entire generated Rust production crate.
