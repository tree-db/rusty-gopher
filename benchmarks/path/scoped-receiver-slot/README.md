# Private stack slots for Path Clean

The exact candidate keeps a nonescaping lazy buffer record on the Rust stack. It changes only the admitted Path receiver and appends a private scoped-pointer helper. The public Path signatures, existing pointer implementation, explicit pointer callers, and callers that copy the whole record are unchanged. Go paths with other forms of escape still use the previous representation. The emitted Rust in this benchmark is the deterministic output of the measured old and new compilers, not a manually edited pilot.

| Pinned input group | Go ns/call | Earlier Rust ns/call | New Rust ns/call | Paired new/old | Rust wins | Rust allocs/call |
|---|---:|---:|---:|---:|---:|---:|
| Canonical paths | 19.04 | 102.41 | 81.21 | 0.818 | 18/18 | 1.222 → 0.222 |
| Original dirty inputs | 59.14 | 180.08 | 163.39 | 0.897 | 17/18 | 2.639 → 1.667 |
| Long clean | 534.41 | 3219.40 | 2945.10 | 0.920 | 14/18 | 1.000 → 0.000 |
| Malformed/raw | 118.81 | 362.70 | 327.22 | 0.901 | 16/18 | 2.649 → 1.753 |
| Empty/short | 14.61 | 68.14 | 50.92 | 0.825 | 18/18 | 2.100 → 1.200 |

The shorter cases gained most; long/malformed improvements were smaller. The canonical set shed one allocation per call, and long clean paths went from one to zero. Native Go remains faster in every measured group. There is no claim about overall translator performance, other workloads, or Go’s original allocation assertion in Rust.

Each arm uses the same fixed tapes and the same Clean work and checksum. Measurements are serial on CPU index 7 (Xeon Platinum 8573C, Go 1.26.3 and Rust 1.93.1), 18 balanced round orders. The timed Rust programs do not include the allocator observer. Go allocation bytes are allocator-rounded TotalAlloc; Rust records requested sizes, including realloc requests. Per-round wall/child CPU, ratio spread, allocation data, and exact identities are recorded under timing/ and results.json.

All three arms matched 8,270 Clean records. The candidate independently matched 18,461 stock Path records, including 145 original table rows, and 8 original semantic units plus 8 original examples passed Go-free Rust debug/release. The original allocation assertion was passed by Go and explicitly omitted by Rust. Safe example controls preserve argument order, backing aliasing and bounds-trap timing in both default and heap profiles. Both profiles emit unchanged public signatures and identical pre-existing pointer helpers.

The tapes and expected observations are the already tracked files in ../keyed-defaults/. Both complete measured output crates, and both default-output comparison crates, are tracked in sources/. This is the same host benchmark with unmodified Go toolchain source, and these timings are not a performance gate.

Run a fresh benchmark on Linux/amd64 with accessible CPU index 7 and the pinned toolchains:

    bash benchmarks/path/scoped-receiver-slot/replay.sh /path/to/new-output

The checked-in measurements remain unchanged. The replay uses the archived complete before/after generated sources and independently checks the original Go toolchain files and input answers.
