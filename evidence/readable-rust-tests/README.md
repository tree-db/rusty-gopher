# Readable Rust tests, literal bytes, call sites and conditions

The two-file [Go example](go) is translated unchanged. Compare the
[original Rust emission](primes-test-before.rs.txt) and the
[complete new generated crate](generated). Both compare the same three
inputs. The new test needs one sibling import, one condition, one
literal diagnostic, and no failure flag or wrapper closure.

Qualification on Go 1.26.3 Linux/amd64 and Rust 1.93.1 debug and release:
- Twelve unchanged Go test roots (ten readable roots and two legacy-only
  helper/subtest controls) match test dispositions, exact markers, and
  diagnostic messages in the cases claimed by the verifier.
- Ordinary byte-string output covers all 256 byte values. Text messages
  exercise literal braces, UTF-8, NUL, backslashes, exact Error bytes and
  continuation. Malformed UTF-8 Fatal text retains its prior Rust Display
  behavior; that old diagnostic limitation relative to Go is not fixed here.
- Four additional unchanged cross-file Go tests preserve qualified
  paths where shortening could collide and use short sibling calls
  where proved safe. Condition and integer-argument replays match 96
  production output records, with short-circuit and cast mutations caught.
- The displayed example itself passes in Go and Go-free Rust debug and release.
  All four focused verifiers check exact legacy output compatibility.

Replays: `verify-readable-test-root.sh`, `verify-readable-string-literals.sh`,
`verify-readable-short-calls.sh`, and `verify-readable-scalar-condition.sh`.
Pass the prior and candidate compiler binaries and a fresh output directory.
