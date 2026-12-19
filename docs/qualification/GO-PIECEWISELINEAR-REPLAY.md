# Original interpolation code and native tests

The complete canonical tree of
[chmorgan/piecewiselinear at 42582719](https://github.com/chmorgan/piecewiselinear/tree/42582719a5f7ffd725f59bf938d83cc79df2630d)
is archived unchanged. This fork retains the original
`github.com/sgreben/piecewiselinear` Go module name; the current upstream
main is not qualified by this replay.

`./scripts/verify/verify-go-piecewiselinear.sh` runs Go 1.26.3 / Rust 1.93.1 on Linux
amd64 v1. All three original Go files emit their respective Rust files.
Both normal include and unit/examples produce identical native source, with
all four original unit roots (32 subtests) and the original stdout Example.
Rust execution does not use Go or the original files. An intentionally
broken interpolator triggers both an original unit and the original Example.

The new compiler path is narrow: direct, captured `fmt.Println` statements
in original runnable Examples accept exact builtin binary64 operands,
alongside builtin integer/boolean/string operands. Arguments are evaluated
once, before formatting; potentially reordered side effects and traps
remain refused. The existing native shortest decimal renderer retains
Go's signs, exponent cutoffs, and nearest-even decimal midpoint choices.
Named and dynamic method dispatch, production float stdout, rebuilt fmt,
and the use of Println's results are not admitted by this path.

Independent replay compares 8,192 rows per Rust profile across evaluation,
range membership, full/partial integral and evenly spaced point generation.
It includes live array-backed inputs, IEEE bit equality for non-NaN results (NaN
payloads are normalized), signed zero, boundaries and returned slice
capacity. Another 131,072 raw binary64 values compare their exact printed
bytes under both native profiles to Go stdout, with all exponent classes
and dense cutoff/midpoint/special-value controls. The directed Example
also checks actual captured output and argument side-effect sequencing.
These are correctness replays, not performance comparisons.

The normal function-body order check runs before the captured formatter.
It refuses an address-backed scalar read next to a call that may mutate it,
even when neither operand can trap. The exact `fmt.Println(x, bump(&x))`
witness prints `2 2` on pinned Go with and without inlining, but both default
and pinned-heap translation refuse before emitting files. Moving the call
to its own statement keeps the Go-visible `2 2` result in both Rust profiles.

The replay verifies a private pristine copy of the three original Go files
and the whole pinned tree. The Go probe runs on a separate working copy,
and the optional proof export includes the verified pristine snapshot.
It fails rather than replace an existing output path or dangling symlink.
