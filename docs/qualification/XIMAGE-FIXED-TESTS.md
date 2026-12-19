# Original x/image fixed-point tests

The two pinned upstream Go files at
[golang/image e7e23ba5](https://github.com/golang/image/tree/e7e23ba50196f0b209e707121bd3fdfab8e7eea5/math/fixed)
are translated as a package with default included tests. None of the
original roots is omitted. All nine tests run under Go 1.26.3 and
Go-free Rust debug and release with the same input calculations. Three
tests consume explicit seeds 1, 2, and 3 and run 10,000 iterations
each. The production Rust output (tests omitted) stays byte-identical
to the earlier production receipt.

The only RNG admitted here is a typed, explicitly seeded, nonescaping
local `rand.New(rand.NewSource(seed))` followed by direct `Uint32()`
calls. Native Rust preserves the Go seed normalization, feedback
register, and extraction of the returned word. The compiler verifies
the Go 1.26.3 `rng.go` and `rand.go` hashes and extracts its 607-word
seed vector from checked `rng.go`. It does **not** support global
`rand.Seed`, global randomness, wall time, arbitrary sources,
receiver aliases, or additional methods. In particular it does not
pretend global Go 1.26 seeding has the local deterministic semantics.

Tests also use constant-literal read-only binary64 tables, the stock
amd64 cast semantics for package-local named signed-32 and signed-64
types in tests, and checked diagnostics. Test diagnostics can render
`%#0Nx` for an exact builtin unsigned word (the prefix does not use
the digit width); a narrow purity proof permits local by-value scalar
`String()` methods with only primitive calculations, control flow,
and literal formatting. Arbitrary formatting methods and runtime
effects are not admitted by that proof.

```sh
./scripts/verify/verify-ximage-fixed-tests.sh [compiler] [pre-legacy-compiler]
```

The replay independently compares 35,000 raw seeded words per Rust
profile against the stock Go library, spanning negative and extreme
seeds and multiple feedback-register wraps. It demonstrates that one
broken generated multiplication fails a real unmodified original test,
and checks that unsupported global/aliased RNGs, unmodeled byte
capacity, and unproved evaluation order are rejected before writing
an output crate. It does not claim allocation or speed parity.

The random-vector algorithm and table are from the Go Authors' BSD
`math/rand` sources; see [the Go license](../../licenses/go-1.26.3/LICENSE).
