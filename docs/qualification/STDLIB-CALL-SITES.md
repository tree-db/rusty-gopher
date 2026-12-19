# Auditing which Rust standard-library adapters are actually used

`go2rust-stdlib-adapters.json` inventories the compatibility helpers bundled
into output. That can include helpers the source never called. To audit a
bounded set of actual calls, pass `--stdlib-calls`:

```sh
go2rust translate --source ./my-go-module --package . --tests unit-examples \
  --stdlib-calls --out ./translated
```

The new `go2rust-stdlib-call-sites.json` records one row per physical Go call
site and per-symbol counts. Each row has the caller package, module-relative
Go filename, physical line and byte column, called standard-library symbol,
and whether the replacement is a Rust primitive or a compatibility shim.
Coverage is explicit: `math/bits.Len64`, `math/bits.RotateLeft64` and
`math/bits.TrailingZeros8`;
`unicode/utf8.RuneCountInString`, `unicode.IsLetter`, `unicode.IsNumber`, and
`unicode.ToLower`; and `encoding/binary.LittleEndian.Uint16`, `Uint32`,
and `Uint64`. The endian reads use a checked Go slice shim backed by Rust's
little-endian primitive; BigEndian, writes, and bundled aliases are not
audited here. No row means no emitted call to an **audited** adapter, not
that the crate uses no standard-library adapters at all.

Sites are collected only from actual emitted Go source counterparts. Lowering
attempts that do not survive emission, unselected test roots, lookalike local
functions, and merely bundled wrappers do not contribute. Repeated emitted
instances of the same physical Go site count once. This is static emission
metadata, not a runtime call frequency or a Rust compiler reachability report.
The ledger is written only with a successful translation; normal output
without the flag is unchanged, and enabling it changes only the JSON ledger.

Run `./scripts/verify/verify-stdlib-call-sites.sh` for the independent replay on unchanged
`go-varint`, `uniseg`, and `sanitized_anchor_name` sources and their original
native tests. It also checks the removed-test and benchmark controls,
lookalike functions, relative positions, a user marker-shaped literal and
comment, failure/overwrite isolation, and output identity across source roots.
The focused Go unit tests verify internal discarded-fragment and duplicate
handling independently of the real package replays.

For unchanged GoMetro under its original `purego` tag, the three selected
production Go files contribute 18 rotation sites and 18 endian read sites
(14 `Uint64`, two `Uint32`, two `Uint16`). The separate totals are counts of
physical source sites, not calls per hash or loop iteration. Neither the
assembly variants nor GoMetro's unselected original tests contribute.
