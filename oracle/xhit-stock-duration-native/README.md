# Stock Duration and private read-only maps: native xhit replay

Pinned xhit/go-str2duration/v2 017325bfda0895fe02177e4ebb07962e58735bbf.
Both unchanged Go files are replayed. Native Go and Go-free Rust
debug/release pass TestParseDuration, TestParseString and TestString.
The two Rust oracle streams match the included Go stream across 2,802
rows each, including signed extrema, invalid input/malformed bytes,
and mu/micro-sign cases. The intentional failure reproduces the exact
quoted diagnostic. A separate read-only map probe exercises single
evaluation, raw string keys, shadowing, and present-zero versus absent.

Scopes: exact stock time.Duration and six constants, direct String
and bare supported tests formatting, no clocks. The private constant
string-to-int64 table is admitted only with all uses proven read-only
direct indexing. Eight negative controls refuse atomically; a lookalike
does not activate the stock adapter.

    python3 -I verify-stock-duration.py COMPILER COMPILER_SHA UPSTREAM OUT --baseline OLD
