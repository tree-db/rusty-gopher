# Full unchanged Switch with actual local time

The compiler combines scalar Print, typed scalar case dispatch, and a checked local clock. The original complete Go by Example source was unchanged. It ran in Go 1.26.3 and Go-free Rust 1.93.1 debug/release across eight real time-zone configurations, including normal unset local time, explicit UTC, named zones, and a non-hour offset. Exact static text and canonical %T are compared; each clock-dependent line is checked against the independent actual-time bracket of its own process, not another run's timestamp.

The clock verifier separately covers bounded timezone bytes, supported transition lookup, and conservative refusal of unsupported environment and file profiles. This does not claim a general Go time API, all possible time-zone rules, or arbitrary interface dispatch. Full Rust source, original Go and raw transcripts with per-run receipts are included.

Exact compiler source aebd282168bf2031fce0621c41d132f8274133e4 (tree f8010dcb03cb52cbbda8b6ba8bd3f81b8cdf53e0), SHA-256 in both receipts.
