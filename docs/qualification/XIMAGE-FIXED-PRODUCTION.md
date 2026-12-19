# Fixed-point arithmetic and literal padded decimals

[golang.org/x/image/math/fixed](https://github.com/golang/image/tree/e7e23ba50196f0b209e707121bd3fdfab8e7eea5/math/fixed)
provides fixed-point numbers, coordinates, and rectangles.
The [unchanged source and test files](../../upstream/ximage-fixed-e7e23ba5/SOURCE.md)
are pinned by Git blob and SHA-256. The original go.mod and BSD notice
are retained, together with the [full generated Rust](../../generated/ximage-fixed).

The direct `fmt.Sprintf` adapter supports canonical literal `%0Nd` widths
1 through 128 for builtin Go integers other than uintptr. The width is a minimum,
counts a negative sign, and does not truncate wider values. Arguments
are staged before formatting, and calls that would need unproved Go
call/trap order are refused. Dynamic widths, precision and other flags
are outside this new subset.

```sh
./scripts/verify/verify-ximage-fixed.sh [compiler] [prior-compiler]
```

`./scripts/verify/verify-padded-order-scaling.sh PREBUILT_GO2RUST` compares 400- and
800-addition expressions with and without padded formatting. It also
checks a long expression that actually invokes a padded formatter, and
one where formatting and the UTF-8 codec are both in the graph.
Unrelated generated arithmetic must be byte-identical. This is a
targeted check for accidental subtree rescans, not a general speed gate.

The verifier checks the original production crate and the native Go package
against 2,017 deterministic and 3,000 held-out inputs per Rust profile
(15,051 output records). It covers all 35 public functions/methods, both
integer widths, formatting, rounding, multiplication, points, and rectangles. It runs
the upstream nine tests in Go. The separate
[original-test replay](XIMAGE-FIXED-TESTS.md) now also qualifies all nine
in generated Rust without changing any original Go source.
