# GoMetro native original-test replay

All three production files and both test files selected by upstream’s original
purego tag at [dgryski/go-metro 5059e0b](https://github.com/dgryski/go-metro/tree/5059e0b1da032295aa5b417ce83a3c11473ce40e)
are unmodified. The generated Rust runs all four original unit tests, including
the test that compares the implementation to the package’s reference hash over
every length through 300, eight start offsets and four seeds, and then 20,000
seeded random draws. No benchmark workload or assembly implementation port
is claimed.

```bash
./scripts/verify/verify-native-pcg-metro.sh          # pinned Go1.26.3 amd64 and Rust1.93.1
# Or supply existing binaries:
./scripts/verify/verify-native-pcg-metro.sh ./go2rust ./pre-change-go2rust
```

The test unlocks four reusable capabilities:

* An exact, nonescaping short-declared local `r := rand.New(rand.NewPCG(high, low))`
  from the opaque typed standard library, with `Uint64` and `IntN`. It has no
  implicit seed / global source; nil, reassigning or exposing the handle, custom
  sources and other methods still fail closed. The native u128 state transition,
  DXSM output and rejection-based bounded selection are pinned to Go 1.26.3.
  Seed and draw effects still participate in call/trap order checks.
* A private baseline `_test.go` byte fixture initialized from a constant string
  may be consumed through the existing typed read-only proof, including exact
  diagnostic formatting. Mutation, escape, and unproven consumers fail closed.
* Direct same-package string-conversion consumers may prove their original
  byte capacity unobservable: neither the header nor its aliases escape, `cap`
  is forbidden, and explicit two-index reslice highs must be bounded by a checked
  `len` guard for the same header with no intervening write to it. A default
  high is already `len`; a three-index reslice is not newly supported.
* Exact test `%#v` for builtin byte slices and test `%#x` for builtin unsigned
  integers. Go nil and concrete empty byte slices have distinct diagnostic text.

The replay verifies unchanged source hashes, deterministic emission, five source
counterparts, Go-free Rust debug/release, and 3,281 PCG-generated rows in each
profile against an independent integer oracle and native Go, including two streams,
a rejection-heavy bound, powers of two and signed maximum bound. It also tests
a refused escape and unmodeled capacity, and an intentional failing test to verify
actual diagnostic text. It does not measure parity with Go's assembler or claim
an allocation guarantee.
