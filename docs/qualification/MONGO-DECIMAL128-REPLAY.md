# MongoDB Decimal128's original formatter in native Rust

This is the unchanged one-file [MongoDB Go driver v2.6.0 formatter](https://github.com/mongodb/mongo-go-driver/blob/fd85a834c40ee76649b94e1816ca623befa7c4bb/internal/decimal128/decimal128.go).
The public [BSON Decimal128 String method](https://github.com/mongodb/mongo-go-driver/blob/fd85a834c40ee76649b94e1816ca623befa7c4bb/bson/decimal.go)
delegates to this function. This package only qualifies the formatter
leaf and its internal arithmetic, not BSON encoding, parsing, the driver,
or a TreeDB benchmark.

The archived Apache-2.0 license, module, sum and Go source are original
blobs from fd85a834c40ee76649b94e1816ca623befa7c4bb. The source is not
rewritten and the original package has no test files. The verifier
runs its normal Go test selection and reports that explicitly.

    ./scripts/verify/verify-mongo-decimal128.sh

The replay uses Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1. It hashes the
upstream input, independently regenerates the complete Rust archive in
default production mode, and byte-compares results from both Rust
profiles against the untouched Go implementation. The Rust stage runs
with no Go executable on PATH. The verification drivers are separate
test code, not adapted production source.

- Native output agrees on 18,122 nominal and 3,072 disjoint held-out
  128-bit inputs. The corpus covers both signs, zero, full exponent
  ends, coefficient/notation transitions, all combination fields,
  NaNs and infinities with payloads, and deterministic random raw bits.
  Twelve separately specified anchor outputs are also checked against
  Go itself.
- The exact standard unary strconv.Itoa(int) call can format a checked
  integer constant or a non-addressed local integer without obscuring
  the real sibling slice/bounds checks. It uses the same stack-digit
  routine as FormatInt; the combined probe checks both signed limits
  and that only one helper is emitted.
- Unqualified effectful, indexed, addressable and global arguments
  stay outside this scope. Separate counterexamples check a later
  helper's side effect before division and real Go byte-slice capacity;
  both are refused atomically, as are the four argument cases.

The full generated crate is in generated/mongo-decimal128-v2.6.0.

For composition with the padded-decimal compiler, pass the two pinned
compiler binaries and the checkout holding that upstream fixed-point
source to:

    python3 -I scripts/verify/verify-mongo-itoa-composition.py CANDIDATE PRIOR PADDED_CHECKOUT

This compares the regenerated fixed-point crate and its paired order
and byte-capacity diagnostics. It also times 800-addition controls with
and without Itoa and checks that their unrelated arithmetic emits
identical Rust. The timing ceiling catches recursive compiler rescans,
not general runtime performance regressions.
