# Unmodified Random Numbers lesson, default Linux profile

The pinned Go by Example source runs unchanged in native Go and Go-free Rust debug and release. The global random outputs are checked for range, format, and real variation over repeated invocations accounting for the fact that they need not be the same across programs. This profile uses the native OS random source for global draws and makes no claim about Go's internal global generator stream.

The original fixed-seed rows match byte-for-byte. Independent seeded and shared-source PCG fixtures verify 130 more exact rows, and a separate witness distinguishes Go constant underflow (positive zero) from a true negative zero computed at run time. Six valid but unmodeled Go cases refuse atomically. See GBE-RANDOM-NUMBERS.md and verify-gbe-random-numbers.py at the repository root.
