# Original circular geometry package and tests, native Rust

The whole original [golang/geo/s1 package at b8a198b](https://github.com/golang/geo/tree/b8a198b3c3177c46fe561c0de25393107c3e0124/s1)
translates without source edits: four production files, three same-package
test files, and the external output example all have individual Rust
counterparts. The manifest checks the source digests, and all 30 original
unit roots and the original example must pass in Go and in both Go-free
Rust profiles. The original source and Apache license are archived under
`upstream/geo-s1`; the replay uses inclusion mode with no test omissions.

Rust standard primitives implement exact-next-value and IEEE remainder
routing and fixed binary64 formatting. Typed test support admits independent
binary64 slice headers, writes confined to local pure-value constructors,
and by-value String methods proved to render only constants and fixed
decimal conversions. Go's nearest-even choice is preserved for shortest
test diagnostics at decimal midpoints; arbitrary user Format, Error,
String methods, pointer projections, and state changes are not newly
admitted as implied formatting callbacks.

**The five trig functions are a separate, explicit choice.** The
`--allow-host-trig` flag permits Rust host `sin`, `cos`, `tan`, `asin` and
`atan` on the actual package. No default Go bit-identity promise is weakened:
the graph refuses without the flag, and its float receipt labels the five
native operations as not Go-bit-identical. The observer compares 8,192
records per profile: 13 exact columns (NaN classification rather than
payloads) and two separately bounded trig-derived columns. The two
numeric paths measured at most three ULP here, against an eight-ULP
replay tolerance.
Treat that as measured scope, not a universal libm error bound.
A separate observer compares 100,007 shortest binary64 diagnostic rows,
including decimal midpoint ties, plus 33,552 exact raw inputs to the
remainder and next-value adapters (excluding NaN payload identity).

Run with Go 1.26.3 Linux/amd64 and Rust 1.93.1:

    ./scripts/verify/verify-geo-s1.sh [go2rust]

Set `GEO_S1_OUTPUT` to retain the complete generated Rust, test logs and
independent oracle example. No performance or all-of-S2 claim is implied.
